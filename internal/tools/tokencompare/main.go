// Command tokencompare measures how many tokens sheets-mcp's TOON responses
// take compared with JSON encodings of the same data.
//
// It builds deterministic, synthetic Sheets data shaped like sheets_get
// responses, encodes each dataset with the production TOON encoder and with
// encoding/json, and counts every payload with the Anthropic count_tokens API.
// Run it with `make tokens:compare` (requires ANTHROPIC_API_KEY).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mab-go/sheets-mcp/internal/toon"
)

const (
	countTokensURL = "https://api.anthropic.com/v1/messages/count_tokens"
	spreadsheetID  = "1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdEF"
)

func main() {
	model := flag.String("model", "claude-opus-5-5", "model whose tokenizer counts the payloads")
	flag.Parse()

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: ANTHROPIC_API_KEY is not set")
		os.Exit(1)
	}

	c := &counter{
		client: &http.Client{Timeout: 30 * time.Second},
		apiKey: apiKey,
		model:  *model,
	}
	if err := run(context.Background(), c, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// run encodes every dataset, counts each encoding, and writes a table to w.
func run(ctx context.Context, c *counter, w io.Writer) error {
	// count_tokens includes a fixed per-message wrapper; measure it once with a
	// one-character message and subtract it so the table shows payload tokens.
	overhead, err := c.count(ctx, ".")
	if err != nil {
		return err
	}
	overhead-- // the "." itself

	if _, err := fmt.Fprintf(w, "model: %s (payload tokens; per-message overhead of %d removed)\n\n", c.model, overhead); err != nil {
		return err
	}

	// tabwriter buffers rows and reports any write error from Flush.
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	_, _ = fmt.Fprintln(tw, "dataset\trows\tcols\tTOON\tJSON keyed\tsaved\tJSON keyed, indented\tsaved\tJSON arrays\tsaved\t")

	for _, d := range datasets() {
		payloads, err := d.encode()
		if err != nil {
			return fmt.Errorf("%s: %w", d.name, err)
		}

		counts := make([]int, len(payloads))
		for i, p := range payloads {
			n, err := c.count(ctx, p)
			if err != nil {
				return fmt.Errorf("%s: %w", d.name, err)
			}
			counts[i] = n - overhead
		}

		t := counts[0]
		_, _ = fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%s\t%d\t%s\t%d\t%s\t\n",
			d.name, len(d.rows), len(d.headers), t,
			counts[1], saved(t, counts[1]),
			counts[2], saved(t, counts[2]),
			counts[3], saved(t, counts[3]))
	}

	return tw.Flush()
}

// saved formats how much smaller toon is than other, as a percentage of other.
func saved(toonTokens, other int) string {
	return fmt.Sprintf("%.0f%%", 100*float64(other-toonTokens)/float64(other))
}

// counter calls the Anthropic count_tokens endpoint.
type counter struct {
	client *http.Client
	apiKey string
	model  string
}

// count returns the input token count of a single user message containing text.
func (c *counter) count(ctx context.Context, text string) (int, error) {
	body, err := json.Marshal(map[string]any{
		"model":    c.model,
		"messages": []map[string]string{{"role": "user", "content": text}},
	})
	if err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, countTokensURL, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("count_tokens: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var out struct {
		InputTokens int `json:"input_tokens"`
		Error       *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, fmt.Errorf("count_tokens: decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Error != nil {
		msg := resp.Status
		if out.Error != nil {
			msg = out.Error.Message
		}
		return 0, fmt.Errorf("count_tokens: %s", msg)
	}

	return out.InputTokens, nil
}

// dataset is one synthetic sheet: a header row plus data rows, with cell values
// typed the way the Sheets read path returns them (float64 numbers, strings).
type dataset struct {
	name    string
	sheet   string
	headers []string
	rows    [][]any
}

// encode returns the dataset as a sheets_get response in four encodings:
// TOON (production encoder), compact JSON with keyed row objects, indented
// JSON with keyed row objects, and compact JSON with a header array plus
// row arrays.
func (d dataset) encode() ([]string, error) {
	rng := fmt.Sprintf("%s!A1:%s%d", d.sheet, columnLetter(len(d.headers)-1), len(d.rows)+1)

	t, err := toon.EncodeToolResponse([]toon.Field{
		{Key: "spreadsheet_id", Value: spreadsheetID},
		{Key: "sheet", Value: d.sheet},
		{Key: "range", Value: rng},
		{Key: "headers_detected", Value: true},
		{Key: "row_count", Value: len(d.rows)},
	}, d.headers, d.rows)
	if err != nil {
		return nil, err
	}

	type meta struct {
		SpreadsheetID   string `json:"spreadsheet_id"`
		Sheet           string `json:"sheet"`
		Range           string `json:"range"`
		HeadersDetected bool   `json:"headers_detected"`
		RowCount        int    `json:"row_count"`
	}
	m := meta{spreadsheetID, d.sheet, rng, true, len(d.rows)}

	keyedRows := make([]orderedRow, len(d.rows))
	for i, row := range d.rows {
		keyedRows[i] = orderedRow{keys: d.headers, vals: row}
	}
	keyed := struct {
		meta
		Rows []orderedRow `json:"rows"`
	}{m, keyedRows}
	arrays := struct {
		meta
		Headers []string `json:"headers"`
		Rows    [][]any  `json:"rows"`
	}{m, d.headers, d.rows}

	compact, err := json.Marshal(keyed)
	if err != nil {
		return nil, err
	}
	indented, err := json.MarshalIndent(keyed, "", "  ")
	if err != nil {
		return nil, err
	}
	arr, err := json.Marshal(arrays)
	if err != nil {
		return nil, err
	}

	return []string{t, string(compact), string(indented), string(arr)}, nil
}

// orderedRow marshals as a JSON object whose keys keep the sheet's column order.
type orderedRow struct {
	keys []string
	vals []any
}

// MarshalJSON implements json.Marshaler.
func (r orderedRow) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range r.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		var v any = ""
		if i < len(r.vals) {
			v = r.vals[i]
		}
		vb, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// columnLetter converts a 0-based column index to a spreadsheet column letter.
func columnLetter(index int) string {
	result := ""
	for {
		result = string(rune('A'+index%26)) + result
		index = index/26 - 1
		if index < 0 {
			return result
		}
	}
}

// datasets returns the synthetic sheets to measure. Values come from fixed
// arithmetic, so every run encodes identical payloads.
func datasets() []dataset {
	rentals := rentalRows(50)
	return []dataset{
		{name: "rentals", sheet: "Rentals", headers: rentalHeaders, rows: rentals},
		{name: "rentals (5 rows)", sheet: "Rentals", headers: rentalHeaders, rows: rentals[:5]},
		{name: "budget", sheet: "Budget", headers: []string{"Date", "Category", "Payee", "Amount", "Account"}, rows: budgetRows(200)},
		{name: "contacts", sheet: "Contacts", headers: []string{"Name", "Email", "Phone", "Company", "City", "Role"}, rows: contactRows(100)},
	}
}

var rentalHeaders = []string{"Address", "Price", "Beds", "Baths", "Status", "Notes", "Link", "Updated"}

func rentalRows(n int) [][]any {
	streets := []string{"4th Ave SW", "Centre St NE", "17th Ave SE", "Kensington Rd NW", "Macleod Trl S", "Edmonton Trl NE", "Crowchild Trl NW", "Bow Trl SW"}
	statuses := []string{"Active", "Contacted", "Viewing booked", "Applied", "Rejected"}
	notes := []string{"Called Tuesday, no answer", "Pet friendly", "Parking extra", "Near C-Train", "Landlord replied"}
	baths := []float64{1, 1, 1.5, 2}

	rows := make([][]any, n)
	for i := range rows {
		note := ""
		if i%3 != 0 {
			note = notes[(i*7)%len(notes)]
		}
		rows[i] = []any{
			fmt.Sprintf("%d %s", 100+(i*37)%900, streets[i%len(streets)]),
			float64(1200 + (i*53)%1400),
			float64(1 + i%4),
			baths[i%len(baths)],
			statuses[(i*3)%len(statuses)],
			note,
			fmt.Sprintf("https://listings.example.com/l/%d", 10400+i*17),
			fmt.Sprintf("2025-03-%02d", 1+(i*11)%28),
		}
	}
	return rows
}

func budgetRows(n int) [][]any {
	categories := []string{"Groceries", "Rent", "Utilities", "Transit", "Dining", "Entertainment", "Health", "Gifts"}
	payees := []string{"Co-op", "Safeway", "ENMAX", "Calgary Transit", "Starbucks", "Cineplex", "Shoppers Drug Mart", "Amazon"}
	accounts := []string{"Chequing", "Visa", "Mastercard"}

	rows := make([][]any, n)
	for i := range rows {
		rows[i] = []any{
			fmt.Sprintf("2025-%02d-%02d", 1+(i/17)%12, 1+(i*5)%28),
			categories[(i*3)%len(categories)],
			payees[(i*5)%len(payees)],
			float64((i*1237)%25000+150) / 100,
			accounts[i%len(accounts)],
		}
	}
	return rows
}

func contactRows(n int) [][]any {
	first := []string{"Avery", "Jordan", "Priya", "Mateo", "Hana", "Samuel", "Chloe", "Wei", "Fatima", "Liam"}
	last := []string{"Nguyen", "Okafor", "Martin", "Kowalski", "Singh", "Tremblay", "Garcia", "Chen", "Haddad", "Murphy"}
	companies := []string{"Prairie Analytics", "Bow River Dental", "Northwind Logistics", "Foothills Realty", "Chinook Design Co."}
	cities := []string{"Calgary", "Edmonton", "Red Deer", "Lethbridge", "Banff"}
	roles := []string{"Owner", "Office manager", "Accountant", "Project lead", "Sales"}

	rows := make([][]any, n)
	for i := range rows {
		f, l := first[i%len(first)], last[(i*3)%len(last)]
		rows[i] = []any{
			f + " " + l,
			strings.ToLower(f+"."+l) + "@example.com",
			fmt.Sprintf("(403) 555-%04d", (i*733)%10000),
			companies[(i*7)%len(companies)],
			cities[(i*2)%len(cities)],
			roles[(i*3)%len(roles)],
		}
	}
	return rows
}
