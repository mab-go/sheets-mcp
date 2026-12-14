package main

import (
	"math"

	"github.com/mab-go/pinax/draw"
)

// ruler draws a steel rule laid across the spread along the top of rulerRow, holding
// the row above it, one a lookup found, with its shadow and its graduations.
func (s *scene) ruler() {
	const x0, x1, deep = -40.0, spreadW + 40, 22.0
	y0, y1 := rowY(rulerRow), rowY(rulerRow)+deep
	s.d.Polygon(box(x0+6, y1, x1+4, y1+4), draw.Ink, "", 0, shade(0.16))
	s.d.Polygon(box(x0, y0, x1, y1), steel, draw.Ink, draw.Thin, "")
	for i := 0; i <= 112; i++ {
		x := x0 + 10 + float64(float64(i)*10)
		l := 4.0
		if i%5 == 0 {
			l = 8
		}
		s.d.Line(pt(x, y0), pt(x, y0+l), draw.Ink, 0.6)
	}
}

// pen draws a dip pen put down with its nib at the next cell to write, nextRow's
// BATHS, and its shadow: profiles along its length, nib first, each a distance along
// and a half width across.
func (s *scene) pen() {
	nib := pt(columns[4].x0+10, rowY(nextRow)+19)
	tail := pt(nib.X+312, nib.Y+67)
	dx, dy := tail.X-nib.X, tail.Y-nib.Y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	outline := func(profile [][2]float64, ox, oy float64) []draw.Point {
		ps := make([]draw.Point, 0, 2*len(profile))
		for _, p := range profile {
			q := along(nib, tail, p[0], p[1])
			ps = append(ps, pt(q.X+ox, q.Y+oy))
		}
		for i := len(profile) - 1; i >= 0; i-- {
			q := along(nib, tail, profile[i][0], -profile[i][1])
			ps = append(ps, pt(q.X+ox, q.Y+oy))
		}
		return ps
	}
	body := [][2]float64{{22, 3.6}, {34, 5.2}, {l - 60, 4.6}, {l, 3.2}}
	point := [][2]float64{{0, 0.3}, {10, 2.6}, {24, 3.4}}
	s.d.Polygon(outline(body, 5, 4), draw.Ink, "", 0, shade(0.18))
	s.d.Polygon(outline(point, 0, 0), steel, draw.Ink, draw.Thin, "")
	s.d.Polygon(outline(body, 0, 0), holder, draw.Ink, draw.Thin, "")
	s.d.Line(along(nib, tail, 2, 0), along(nib, tail, 13, 0), draw.Ink, 0.5)
}
