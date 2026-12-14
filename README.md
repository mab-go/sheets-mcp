![sheets-mcp: Asked in words. Answered in rows. A ledger lying open, seen from above,
its two pages ruled as one sheet, the column heads written once over rows of entries.
Four requests, asked in words, are keyed to where the spread answers them: the heads,
ticks by the rows a lookup found, a value rubbed out with its rules left standing, and
a pen at the next row.](docs/banner/banner.svg)

# sheets-mcp

<p align="center">
  <a href="https://github.com/mab-go/sheets-mcp/actions"><img src="https://img.shields.io/github/check-runs/mab-go/sheets-mcp/main?style=flat&labelColor=555555&label=checks" alt="Build Status" /></a>
  <a href="https://goreportcard.com/report/github.com/mab-go/sheets-mcp"><img src="https://goreportcard.com/badge/github.com/mab-go/sheets-mcp?cachebuster=5000" alt="Go Report Card" /></a>
  <a href="https://pkg.go.dev/github.com/mab-go/sheets-mcp"><img src="https://img.shields.io/badge/-reference-00ADD8?style=flat&logo=go&logoColor=white&labelColor=555555" alt="Go Reference" /></a>
  <a href="https://deepwiki.com/mab-go/sheets-mcp"><img src="https://img.shields.io/badge/DeepWiki-sheets--mcp-blue?style=flat&logoColor=white&labelColor=555555" alt="Ask DeepWiki"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/mab-go/sheets-mcp" alt="License: MIT" /></a>
</p>

A purpose-built MCP server for Google Sheets. Sheets MCP gives any
MCP-compatible AI client conversational read/write access to your spreadsheets.
Find sheets by name, read ranges, look up rows, append data, and update cells.

> **Note:** sheets-mcp is an independent, unofficial project. It is not
> affiliated with, endorsed by, or sponsored by Google LLC. Google Sheets and
> Google Drive are trademarks of Google LLC, used here only to identify the
> services this server works with.

Responses use [TOON](https://github.com/toon-format/toon-go) (Token-Oriented
Object Notation). Field names appear once per response rather than on every row,
so a read takes 30–46% fewer tokens than the same rows as compact JSON objects
(46–59% fewer than indented JSON). The seven tool definitions add about 1,500
tokens to the context. See [Token usage](#token-usage) for how these numbers
were measured.

Sheets MCP is distributed as a single compiled binary, works over stdio
transport, and uses OAuth authentication against your personal Google account.

---

## Tools

| Tool            | What it does                                                       |
|-----------------|--------------------------------------------------------------------|
| `sheets_find`   | Search for spreadsheets by name                                    |
| `sheets_info`   | Get sheet/tab names, dimensions, and header rows for a spreadsheet |
| `sheets_get`    | Read a range; returns keyed objects when headers are detected      |
| `sheets_update` | Write values to a range (overwrites existing content)              |
| `sheets_append` | Append rows after the last row of data                             |
| `sheets_lookup` | Find rows where a column matches a value                           |
| `sheets_clear`  | Clear all values in a range without deleting cells or structure    |

`sheets_get` auto-detects whether the first row is headers and returns rows as
keyed objects when it is. Every response includes a `headers_detected` flag, and
you can override the heuristic with an explicit `headers` parameter if needed.
`sheets_lookup` uses the same auto-detection and optional `headers` override.

`sheets_lookup` supports `exact`, `contains` (default), and `prefix` match
modes, plus a `return_columns` parameter to narrow responses to only the
columns you need.

---

## Requirements

- Go (current stable)
- Linux with `xdg-open` (developed and tested on Ubuntu). Windows builds are
  also published but untested; see [Windows (untested)](#windows-untested).
- A Google account (a personal Gmail account works; Google Workspace is not
  required)
- An MCP-compatible client (e.g., Claude Desktop, Claude Code)

---

## Installation

```bash
go install github.com/mab-go/sheets-mcp/cmd/sheets-mcp@latest
```

Or build from source:

```bash
git clone https://github.com/mab-go/sheets-mcp
cd sheets-mcp
make build
```

> **Note:** Pre-built binaries for Linux and Windows are attached to each
> tagged [GitHub Release](https://github.com/mab-go/sheets-mcp/releases). The
> Windows build is untested; see [Windows (untested)](#windows-untested).

---

## Setup

### 1. Create a GCP project and OAuth credentials

See **`docs/SETUP.md`** for a step-by-step walkthrough (about 15 minutes,
one-time).

The short version: create a GCP project, enable the Google Sheets and Drive
APIs, create a Desktop OAuth client, and note your client ID and secret.

### 2. Create the config file

```bash
mkdir -p ~/.config/sheets-mcp
```

Create `~/.config/sheets-mcp/config.json`:

```json
{
  "client_id": "YOUR_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET",
  "default_spreadsheet": "",
  "allowed_spreadsheets": []
}
```

`default_spreadsheet` is optional — set it to a spreadsheet ID if you want tool
calls to work without specifying one explicitly.

`allowed_spreadsheets` is optional — when non-empty, the server restricts all
access to only the listed spreadsheet IDs.

### 3. Authenticate

```bash
sheets-mcp auth
```

This opens a browser window for Google's OAuth consent flow. After you approve,
the token is stored at `~/.config/sheets-mcp/token.json`.

### 4. Register with your MCP client

**Claude Desktop:** Add to `claude_desktop_config.json` (on Linux, typically
`~/.config/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "sheets": {
      "command": "/home/YOUR_USERNAME/go/bin/sheets-mcp",
      "args": ["serve"]
    }
  }
}
```

Restart Claude Desktop. sheets-mcp will appear in the tools list.

**Claude Code:**

```bash
claude mcp add --scope user sheets -- /home/YOUR_USERNAME/go/bin/sheets-mcp serve
```

### Windows (untested)

Windows builds are published but have not been tested. The steps above apply,
with two differences:

- The config file goes in `%APPDATA%\sheets-mcp\config.json`, not
  `~/.config/sheets-mcp/`. `sheets-mcp auth` stores the token next to it.
- Claude Desktop's config file is `%APPDATA%\Claude\claude_desktop_config.json`.
  Set `command` to the full path of `sheets-mcp.exe`, with backslashes escaped
  (for example, `"C:\\Users\\YOU\\sheets-mcp\\sheets-mcp.exe"`).

---

## CLI Reference

```
sheets-mcp serve          # Start MCP server (stdio) — used by MCP clients
sheets-mcp auth           # Run OAuth flow
sheets-mcp auth --status  # Check token state without triggering a flow
sheets-mcp auth --revoke  # Revoke and delete stored token
sheets-mcp version        # Print version and exit
```

---

## Re-authentication

Google's OAuth tokens for apps in Testing mode expire after 7 days of
inactivity. If Claude reports an authentication error, run:

```bash
sheets-mcp auth
```

Then restart your MCP client (or reconnect the server) so it picks up the new
token. `sheets-mcp serve` never opens the sign-in page itself; without a valid
token it still starts, and its tools return this authentication error.

This is a Google limitation for unverified apps — see `docs/SETUP.md` for
details.

---

## Token usage

These counts use the Claude Opus 5.5 tokenizer (Anthropic's `count_tokens` API)
on synthetic `sheets_get` responses. "Saved" is how much smaller the TOON
response is than the same data as JSON with one keyed object per row.

| Sheet    | Rows × cols | TOON  | Compact JSON | Saved | Indented JSON | Saved |
|----------|-------------|-------|--------------|-------|---------------|-------|
| Rentals  | 5 × 8       | 370   | 529          | 30%   | 684           | 46%   |
| Rentals  | 50 × 8      | 2,708 | 4,532        | 40%   | 5,902         | 54%   |
| Contacts | 100 × 6     | 5,010 | 7,594        | 34%   | 9,714         | 48%   |
| Budget   | 200 × 5     | 5,727 | 10,512       | 46%   | 14,132        | 59%   |

TOON's advantage comes from not repeating field names on every row. JSON that
also avoids that (a header array plus one value array per row) comes within
2–7% of TOON, but rows lose their column names. Older tokenizers show smaller
savings: with Claude Sonnet 4.6, TOON saves 19–34% versus compact JSON.

The seven tool definitions add roughly 1,460 tokens. `make tokens` reports about
1,800 because it also counts the tool-use preamble the API adds whenever any
tools are present.

To reproduce, set `ANTHROPIC_API_KEY` and run `make tokens:compare` (responses)
or `make tokens` (tool definitions; also needs `jq` and a configured
sheets-mcp). Set `TOKEN_MODEL` to count with a different model.

---

## What This Doesn't Do

By design, sheets-mcp focuses on data access only:

- No formatting (bold, colors, borders, conditional formatting)
- No charts or pivot tables
- No creating new spreadsheets (operates on existing ones only)
- No adding or deleting sheets, columns, or rows
- No real-time or push updates

Writing formulas works naturally — any string starting with `=` is written as-is
by the Sheets API.

