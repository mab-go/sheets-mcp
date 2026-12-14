package main

import (
	"fmt"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/hand"
)

// headSeed is the seed of the hand that writes the heads, the same every run.
const headSeed = 0x5eed1ed9

// ruling draws the ruling, in violet: the boxhead's top rule and the double rule
// under the heads, a rule under each row, and the columns' rules, on both pages.
func (s *scene) ruling() {
	bottom := rowY(rows)
	for _, p := range pages {
		for _, y := range []float64{headTop, rowTop - 4, rowTop} {
			s.d.Line(pt(p[0], y), pt(p[1], y), violet, draw.Thin)
		}
		for r := 1; r <= rows; r++ {
			w := draw.Hair
			if r == rows {
				w = draw.Thin
			}
			s.d.Line(pt(p[0], rowY(r)), pt(p[1], rowY(r)), violet, w)
		}
	}
	for _, c := range columns {
		s.d.Line(pt(c.x0, headTop), pt(c.x0, bottom), violet, draw.Hair)
		s.d.Line(pt(c.x1, headTop), pt(c.x1, bottom), violet, draw.Hair)
	}
}

// letters sets the columns' letters over the boxhead, and the rows' numbers down the
// stub, the heads' row first, faint, as a sheet addresses its cells.
func (s *scene) letters() {
	for i, c := range columns[1:] {
		t := s.mono(string(rune('A'+i)), 11, (c.x0+c.x1)/2, letterY)
		t.Faint = true
		s.setCentered(t)
	}
	stub := (columns[0].x0 + columns[0].x1) / 2
	for r := -1; r < rows; r++ {
		y := rowY(r) + 21
		if r < 0 {
			y = headBase
		}
		t := s.mono(fmt.Sprint(r+2), 11, stub, y)
		t.Faint = true
		s.setCentered(t)
	}
}

// heads writes each column's head once, by hand, in the boxhead.
func (s *scene) heads() {
	h := hand.New(headSeed)
	h.Waver, h.Overshoot = 1.6, 2.5
	for _, c := range columns[1:] {
		strokes, err := h.Word(c.head, c.x0+7, headBase, 12)
		if err != nil {
			s.fail(err)
			return
		}
		for _, st := range strokes {
			s.d.Polyline(st, draw.Ink, 1.5, "")
		}
	}
}

// figures sets each row's entries in the mono face, figures flush right.
func (s *scene) figures() {
	for r, row := range entries {
		y := rowY(r) + 21
		for i, v := range row {
			c := columns[i+1]
			if c.numeric {
				s.setRight(s.mono(v, 13, c.x1-7, y))
				continue
			}
			s.set(s.mono(v, 13, c.x0+7, y))
		}
	}
}

// erasure draws the cleared value: rubbed out of its cell, a few crumbs of the eraser
// left, the cell's rules still standing.
func (s *scene) erasure() {
	c, y := columns[status], rowY(clearedRow)
	s.d.Polygon(box(c.x0+5, y+5, c.x1-6, y+rowH-5), draw.Ink, "", 0, shade(0.07))
	s.d.Polygon(box(c.x0+12, y+9, c.x1-20, y+rowH-9), draw.Ink, "", 0, shade(0.05))
	for _, p := range []draw.Point{{X: c.x1 - 22, Y: y + 27}, {X: c.x1 - 16, Y: y + 25}, {X: c.x1 - 30, Y: y + 28.5}} {
		s.d.Polygon(draw.Circle(p, 1.4, 8), draw.Ink, "", 0, shade(0.3))
	}
}

// ticks ticks, in the margin, the rows a lookup found: STATUS Active.
func (s *scene) ticks() {
	for r, row := range entries {
		if len(row) < status || row[status-1] != "Active" {
			continue
		}
		y := rowY(r) + 17
		s.d.Polyline([]draw.Point{pt(15, y-2), pt(19.5, y+3), pt(27, y-8)}, violet, 2.2, "")
	}
}
