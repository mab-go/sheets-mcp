// Command banner draws sheets-mcp's banner with Pinax: a ledger lying open, seen from
// above, its two pages ruled as one sheet, the column heads written once over rows of
// entries. Four requests, asked in words, are keyed to where the spread answers them in
// rows: the heads, the rows a lookup found, a value rubbed out with its rules left
// standing, and a pen at the next row. Asked in words. Answered in rows.
//
// It writes banner.svg, for the top of the repository's README, social.svg, for its
// social preview, and mark.svg, the spread in small, into the directory -out names.
// With -check it writes nothing, and fails if any file there differs from what it
// would write.
package main

import (
	"github.com/mab-go/pinax"
	"github.com/mab-go/pinax/lettering"
)

func main() {
	pinax.Main(
		pinax.File{Name: "banner.svg", Draw: func() ([]byte, error) { return sheet(1680, 720) }},
		pinax.File{Name: "social.svg", Draw: func() ([]byte, error) { return sheet(1280, 640) }},
		pinax.File{Name: "mark.svg", Draw: func() ([]byte, error) { return pinax.Mark("sheets-mcp", mark()), nil }},
	)
}

// block is what the title block says: the motto, the exchange as a person sees it,
// and in the cells, the exchange as it crosses the wire.
var block = pinax.TitleBlock{
	Name: "SHEETS-MCP",
	Note: "Asked in words. Answered in rows.",
	Cells: [3]pinax.Cell{
		{Caption: "IN", Value: "JSON"},
		{Caption: "OUT", Value: "TOON"},
		{Caption: "TOOLS", Value: "seven"},
	},
}

// title describes the drawing, for screen readers.
const title = "sheets-mcp: Asked in words. Answered in rows. A ledger lying open, seen from" +
	" above, its two pages ruled as one sheet, the column heads written once over rows of" +
	" entries. Four requests, asked in words, are keyed to where the spread answers them:" +
	" the heads, ticks by the rows a lookup found, a value rubbed out with its rules left" +
	" standing, and a pen at the next row."

// sheet returns the spread on a sheet w by h, as large as it goes.
func sheet(w, h float64) ([]byte, error) {
	faces, err := lettering.Standard()
	if err != nil {
		return nil, err
	}
	d, err := spread(faces)
	if err != nil {
		return nil, err
	}
	return pinax.Page{
		Width:  w,
		Height: h,
		Title:  title,
		Faces:  faces,
		Defs:   hatching,
		Body:   d.SVG(pinax.Fit(d, w, h)),
		Block:  block,
	}.SVG()
}
