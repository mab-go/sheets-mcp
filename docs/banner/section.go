package main

import (
	"math"

	"github.com/mab-go/pinax/draw"
)

// Section A-A, across the spread and through the spine, drawn under the plan: the
// cutting plane's height on the plan, the boards' top in the section, the boards'
// and the leaves' thickness, and how far from the fold, and how deep, the leaves curl
// down into it.
const (
	cutY     = 150.0
	sectionY = 500.0
	board    = 9.0
	thick    = 30.0
	curl     = 90.0
	dip      = 24.0
)

// hatching is the cloth cut through, in section.
const hatching = `<pattern id="hatch" patternUnits="userSpaceOnUse" width="5" height="5"` +
	` patternTransform="rotate(45)"><rect width="5" height="5" fill="` + cut + `"/>` +
	`<line x1="0" y1="0" x2="0" y2="5" stroke="` + draw.Ink + `" stroke-width="0.7"/></pattern>` + "\n"

// section draws the cutting plane's ends on the plan, the section under it, the lines
// of projection between them, and its name.
func (s *scene) section() {
	s.cuttingPlane()
	for _, side := range []float64{-1, 1} {
		s.half(side)
	}
	s.backstrip()
	for _, x := range []float64{0, spine, spreadW} {
		s.d.Polyline([]draw.Point{pt(x, spreadH+8), pt(x, sectionY-thick-10)}, draw.Ink, draw.Hair, draw.CenterLine)
	}
	t := s.mono("SECTION A-A", 13, spine, sectionY+46)
	t.Tracking = 1.5
	s.setCentered(t)
}

// cuttingPlane draws the plane's two ends, outside the boards, each with an arrow
// looking down the sheet, toward the section, and its letter.
func (s *scene) cuttingPlane() {
	for _, x := range []float64{-58, spreadW + 58} {
		in := x + 46
		if x > 0 {
			in = x - 46
		}
		s.d.Line(pt(x, cutY), pt(in, cutY), draw.Ink, draw.Thick)
		s.d.Line(pt(x, cutY), pt(x, cutY+16), draw.Ink, draw.Thin)
		s.d.Polygon(draw.Arrowhead(pt(x, cutY+30), pt(x, cutY), 14, 10), draw.Ink, "", 0, "")
		s.setCentered(s.mono("A", 15, x, cutY-9))
	}
}

// half draws one side of the section, side -1 the left: the board, hatched, and the
// leaves on it, the top one curling down into the fold.
func (s *scene) half(side float64) {
	s.d.Polygon(span(spine+float64(side*7), spine+float64(side*spine), sectionY, sectionY+board),
		"url(#hatch)", draw.Ink, draw.Thin, "")
	fore, fold := spine+float64(side*(spine-blockIn)), spine+float64(side*2)
	across := func(depth float64) []draw.Point {
		ps := make([]draw.Point, 0, 65)
		for i := 0; i <= 64; i++ {
			x := fore + float64((fold-fore)*float64(i)/64)
			top := leafTop(x)
			ps = append(ps, pt(x, top+float64((sectionY-top)*depth)))
		}
		return ps
	}
	s.d.Polygon(append(across(0), pt(fold, sectionY), pt(fore, sectionY)), leaf, draw.Ink, draw.Thin, "")
	for _, depth := range []float64{0.25, 0.5, 0.75} {
		s.d.Polyline(across(depth), draw.Ink, 0.5, "")
	}
}

// leafTop returns the height, in the section, of the top leaf x across: level, until
// it curls down into the fold.
func leafTop(x float64) float64 {
	level := sectionY - thick
	d := math.Abs(spine - x)
	if d >= curl {
		return level
	}
	t := 1 - d/curl
	return level + float64(dip*float64(t*t))
}

// backstrip draws the spine, bent round under the fold, hatched: the lower halves of
// two circles, joined.
func (s *scene) backstrip() {
	c := pt(spine, sectionY+4)
	outer, inner := draw.Circle(c, 13, 32), draw.Circle(c, 6, 32)
	ps := make([]draw.Point, 0, 34)
	ps = append(ps, outer[:17]...)
	for i := 16; i >= 0; i-- {
		ps = append(ps, inner[i])
	}
	s.d.Polygon(ps, "url(#hatch)", draw.Ink, draw.Thin, "")
}
