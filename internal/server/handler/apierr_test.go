package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/mab-go/sheets-mcp/internal/auth"
	"github.com/mab-go/sheets-mcp/internal/sheets"

	"github.com/mark3labs/mcp-go/mcp"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
)

func TestMapAPIError_GoogleAPIHTTPStatuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		code     int
		message  string
		wantSubs []string // substrings that must appear in tool error text
	}{
		{
			name:     "401",
			code:     http.StatusUnauthorized,
			message:  "unauthorized",
			wantSubs: []string{"sheets-mcp auth", "authentication"},
		},
		{
			name:     "403",
			code:     http.StatusForbidden,
			message:  "forbidden",
			wantSubs: []string{"403", "Share"},
		},
		{
			name:     "404",
			code:     http.StatusNotFound,
			message:  "not found",
			wantSubs: []string{"404", "spreadsheet"},
		},
		{
			name:     "400 parse range",
			code:     http.StatusBadRequest,
			message:  "Unable to parse range: Sheet1!X",
			wantSubs: []string{"400", "range"},
		},
		{
			name:     "429",
			code:     http.StatusTooManyRequests,
			message:  "rate",
			wantSubs: []string{"429", "rate"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := &googleapi.Error{Code: tt.code, Message: tt.message}
			err := fmt.Errorf("wrapped: %w", g)
			res, ok := mapAPIError(err)
			if !ok || res == nil {
				t.Fatalf("mapAPIError: ok=%v res=%v", ok, res)
			}
			text := textContentString(t, res)
			for _, sub := range tt.wantSubs {
				if !strings.Contains(text, sub) {
					t.Errorf("tool error text %q should contain %q", text, sub)
				}
			}
		})
	}
}

func TestMapAPIError_WrappedGoogleAPIError(t *testing.T) {
	t.Parallel()
	inner := &googleapi.Error{Code: http.StatusNotFound, Message: "missing"}
	err := fmt.Errorf("read range %q: %w", "Sheet1!A1", inner)
	res, ok := mapAPIError(err)
	if !ok || res == nil {
		t.Fatalf("expected mapped tool error, got ok=%v res=%v", ok, res)
	}
	if text := textContentString(t, res); !strings.Contains(text, "404") {
		t.Errorf("expected 404 in message: %q", text)
	}
}

func TestMapAPIError_NonAPIError(t *testing.T) {
	t.Parallel()
	_, ok := mapAPIError(errors.New("something else"))
	if ok {
		t.Fatal("expected not mapped")
	}
}

func TestMapAPIError_UnknownGoogleAPICode(t *testing.T) {
	t.Parallel()
	g := &googleapi.Error{Code: http.StatusInternalServerError, Message: "oops"}
	_, ok := mapAPIError(g)
	if ok {
		t.Fatal("expected 500 not mapped to tool error")
	}
}

func TestMapAPIError_OAuthRetrieveError(t *testing.T) {
	t.Parallel()
	re := &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	res, ok := mapAPIError(re)
	if !ok || res == nil {
		t.Fatalf("expected mapped tool error, got ok=%v", ok)
	}
	text := textContentString(t, res)
	if !strings.Contains(text, "sheets-mcp auth") {
		t.Errorf("expected auth hint: %q", text)
	}
}

// TestMapAPIError_TokenError checks token failures, as the HTTP client wraps
// them, become tool errors that tell the user to re-authenticate.
func TestMapAPIError_TokenError(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		cause    error
		wantSubs []string
	}{
		{"no stored token", errors.New("no stored token"),
			[]string{"no stored token", "sheets-mcp auth", "restart"}},
		{"refresh token rejected", &oauth2.RetrieveError{ErrorCode: "invalid_grant"},
			[]string{"expired or was revoked", "sheets-mcp auth", "restart"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := &url.Error{Op: "Get", URL: "https://sheets.googleapis.com/", Err: &sheets.TokenError{Err: tc.cause}}
			res, ok := mapAPIError(err)
			if !ok || res == nil {
				t.Fatalf("expected mapped tool error, got ok=%v", ok)
			}
			text := textContentString(t, res)
			for _, sub := range tc.wantSubs {
				if !strings.Contains(text, sub) {
					t.Errorf("tool error %q missing %q", text, sub)
				}
			}
		})
	}
}

// TestSheetsGet_NoToken checks that a server started without a token answers a
// tool call with an auth tool error, not a protocol error, and without
// contacting Google (the token source fails before any request is sent).
func TestSheetsGet_NoToken(t *testing.T) {
	t.Parallel()

	cfg := &auth.Config{ClientID: "id", ClientSecret: "secret"}
	client, err := sheets.NewClient(cfg, nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	h := NewSheetsHandler(client, cfg)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"spreadsheet_id": "abc123", "sheet": "Sheet1"}
	res, err := h.SheetsGet(context.Background(), req)
	if err != nil {
		t.Fatalf("expected tool error, got protocol error: %v", err)
	}
	if res == nil || !res.IsError {
		t.Fatalf("expected IsError result, got %+v", res)
	}
	if text := textContentString(t, res); !strings.Contains(text, "sheets-mcp auth") {
		t.Errorf("expected auth hint: %q", text)
	}
}

func textContentString(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("no content")
	}
	tc, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	return tc.Text
}
