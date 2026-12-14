package main

import (
	"strings"

	"github.com/mab-go/pinax/draw"
)

// mark is the spread in small, on the mark's tile, MarkTile across: the violet boards,
// two pages, the boxhead's violet band across both, and three ruled rows of short
// figures. At 16 pixels it is a violet frame round two pale pages under one band.
func mark() string {
	id := draw.Frame{S: 1}
	var b strings.Builder
	add := func(s string) { b.WriteString(s + "\n") }

	add(draw.Polygon(box(10, 22, 110, 98), id, violet, draw.Ink, 2.6, ""))
	add(draw.Polygon(box(16, 27, 59, 93), id, leaf, draw.Ink, 1.1, ""))
	add(draw.Polygon(box(61, 27, 104, 93), id, leaf, draw.Ink, 1.1, ""))
	add(draw.Polygon(box(20, 34, 57, 44), id, violet, "", 0, ""))
	add(draw.Polygon(box(63, 34, 100, 44), id, violet, "", 0, ""))
	for _, y := range []float64{56, 68, 80} {
		add(draw.Polyline([]draw.Point{pt(20, y), pt(57, y)}, id, violet, 1.2, ""))
		add(draw.Polyline([]draw.Point{pt(63, y), pt(100, y)}, id, violet, 1.2, ""))
	}
	for _, f := range [][4]float64{
		{22, 48, 44, 52}, {22, 60, 38, 64}, {22, 72, 47, 76},
		{66, 48, 84, 52}, {66, 60, 90, 64}, {66, 72, 80, 76},
	} {
		add(draw.Polygon(box(f[0], f[1], f[2], f[3]), id, draw.Ink, "", 0, ""))
	}
	add(draw.Polyline([]draw.Point{pt(60, 27), pt(60, 93)}, id, draw.Ink, 1.1, ""))
	return b.String()
}
