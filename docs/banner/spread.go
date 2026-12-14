package main

import (
	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

// The spread's colors, besides the sheet's ink and paper.
const (
	violet     = "#5b4b7a" // the cloth and the ruling: a copying ink's violet
	violetDark = "#43385c" // the cloth's corners
	leaf       = "#fbf7ec" // the top leaf
	leafEdge   = "#e6dcc2" // the edges of the leaves under it
	steel      = "#cdd0ca" // the ruler and the nib
	holder     = "#3a3330" // the pen's holder
	cut        = "#dcd3e6" // the cloth cut through, under its hatching
)

// The spread, seen from above, in its own units, y down: spreadW by spreadH, the
// spine down its middle.
const (
	spreadW, spreadH = 1060.0, 420.0
	spine            = spreadW / 2
	corner           = 52.0 // a cloth corner's legs
	blockIn          = 10.0 // how far the leaves sit in from the boards' edges
	leafIn           = 6.0  // how far the top leaf sits in from the leaves under it
)

// The ruling, down the page: the column letters' baseline, the boxhead's top rule, the
// heads' baseline, the double rule under the heads, and the rows.
const (
	letterY  = 40.0
	headTop  = 48.0
	headBase = 74.0
	rowTop   = 88.0
	rowH     = 32.0
	rows     = 9
)

// column is one of the sheet's columns: its head, written once, where it is ruled
// across the spread, and whether its figures are set flush right.
type column struct {
	head    string
	x0, x1  float64
	numeric bool
}

// columns are ruled as one sheet across both pages. The first is the stub, which
// numbers the rows; the gutter falls between BATHS and STATUS.
var columns = []column{
	{"", 30, 62, false},
	{"ADDRESS", 62, 290, false},
	{"PRICE", 290, 370, true},
	{"BEDS", 370, 438, true},
	{"BATHS", 438, 506, true},
	{"STATUS", 554, 674, false},
	{"NOTES", 674, 874, false},
	{"UPDATED", 874, 1030, false},
}

// pages are where each page's ruling runs, across.
var pages = [2][2]float64{{30, 506}, {554, 1030}}

// entries are the rows' figures, one to a column after the stub. The fourth row's
// STATUS was cleared; the eighth row is being written; the ninth is still empty.
var entries = [rows][]string{
	{"123 4th Ave SW", "1450", "2", "1", "Active", "", "2025-03-15"},
	{"456 Centre St NE", "1800", "3", "1", "Contacted", "Called Tue", "2025-03-12"},
	{"88 Elbow Dr", "1250", "1", "1", "Active", "Pets ok", "2025-03-10"},
	{"19 Kensington Rd", "2100", "3", "2", "", "", "2025-03-09"},
	{"702 9th St SE", "1600", "2", "1", "Active", "Parking", "2025-03-08"},
	{"31 Bow Trail", "1375", "2", "1", "Viewed", "Sat 10am", "2025-03-06"},
	{"5 Riverfront Ave", "1950", "2", "2", "Active", "", "2025-03-04"},
	{"240 Spruce Dr", "1700", "3"},
	{},
}

// The rows the drawing marks: the cleared value's, the one the ruler holds down to,
// and the one being written. Rows count from 0, under the heads.
const (
	clearedRow = 3
	rulerRow   = 5
	nextRow    = 7
	status     = 5 // STATUS's place in columns
)

// rowY returns the top of row r.
func rowY(r int) float64 { return rowTop + float64(float64(r)*rowH) }

// spread draws the ledger open flat, from above, with section A-A under it and the
// keynotes at its right.
func spread(faces *lettering.Faces) (*draw.Drawing, error) {
	s := &scene{faces: faces}
	s.boards()
	s.leaves()
	s.ruling()
	s.letters()
	s.heads()
	s.figures()
	s.erasure()
	s.ticks()
	s.gutter()
	s.ruler()
	s.pen()
	s.section()
	s.keynotes()
	return &s.d, s.err
}

// boards draws the cloth boards, with darker cloth at their outer corners.
func (s *scene) boards() {
	s.d.Polygon(box(0, 0, spreadW, spreadH), violet, draw.Ink, draw.Thick, "")
	for _, c := range []draw.Point{{X: 0, Y: 0}, {X: spreadW, Y: 0}, {X: 0, Y: spreadH}, {X: spreadW, Y: spreadH}} {
		sx, sy := corner, corner
		if c.X > 0 {
			sx = -corner
		}
		if c.Y > 0 {
			sy = -corner
		}
		s.d.Polygon([]draw.Point{c, pt(c.X+sx, c.Y), pt(c.X, c.Y+sy)}, violetDark, draw.Ink, draw.Thin, "")
	}
}

// leaves draws each page block: the leaves' edges, stepped in along the fore-edges,
// and the top leaf.
func (s *scene) leaves() {
	for _, side := range []float64{-1, 1} {
		fore := spine + float64(side*(spine-blockIn))
		fold := spine + float64(side*3)
		s.d.Polygon(span(fore, fold, blockIn-2, spreadH-blockIn+2), leafEdge, draw.Ink, draw.Thin, "")
		for _, in := range []float64{2, 4} {
			f := fore - float64(side*in)
			top, bottom := blockIn-2+in, spreadH-blockIn+2-in
			s.d.Polyline([]draw.Point{pt(fold, top), pt(f, top), pt(f, bottom), pt(fold, bottom)}, draw.Ink, 0.5, "")
		}
		f := fore - float64(side*leafIn)
		s.d.Polygon(span(f, fold, blockIn+4, spreadH-blockIn-4), leaf, draw.Ink, draw.Hair, "")
	}
}

// gutter draws the shadow in the fold, deepest at the spine, and the fold itself.
func (s *scene) gutter() {
	for _, side := range []float64{-1, 1} {
		for i := 1; i <= 12; i++ {
			x := spine + float64(side*float64(4*i))
			s.d.Polygon(span(x, spine, blockIn+4, spreadH-blockIn-4), draw.Ink, "", 0, shade(0.012))
		}
	}
	s.d.Line(pt(spine, blockIn-2), pt(spine, spreadH-blockIn+2), draw.Ink, draw.Thin)
}
