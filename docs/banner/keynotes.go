package main

import (
	"fmt"
	"math"

	"github.com/mab-go/pinax/draw"
)

// balloonR is a keynote balloon's radius.
const balloonR = 11.0

// note is one keynote: its balloon on the plan, the point its leader marks, and the
// request it lists, asked in words.
type note struct {
	at, to draw.Point
	text   string
}

// notes are requests a person might make of the sheet, each keyed to where the spread
// answers it: the heads, the rows a lookup found, the cleared value, and the next row.
var notes = []note{
	{pt(132, -34), pt(132, 60), "WHAT ARE THE COLUMNS?"},
	{pt(-44, 330), pt(16, rowY(6)+15), "WHICH ROWS ARE ACTIVE?"},
	{pt(648, -34), pt(648, rowY(clearedRow)+16), "CLEAR THAT STATUS."},
	{pt(spreadW+40, rowY(nextRow)+16), pt(1000, rowY(nextRow)+16), "ADD 240 SPRUCE DR."},
}

// keynotes draws each note's balloon and leader on the plan, and the list of notes at
// the plan's right.
func (s *scene) keynotes() {
	for i, n := range notes {
		s.leader(n.at, n.to)
		s.balloon(i+1, n.at)
	}
	x, y := spreadW+130, 6.0
	t := s.mono("KEYNOTES", 13, x, y)
	t.Tracking = 2
	s.set(t)
	s.d.Line(pt(x, y+9), pt(x+250, y+9), draw.Ink, draw.Hair)
	for i, n := range notes {
		cy := y + 40 + float64(float64(i)*36)
		s.balloon(i+1, pt(x+balloonR, cy))
		s.set(s.mono(n.text, 13, x+32, cy+4.5))
	}
}

// balloon draws a keynote's balloon, numbered n, at c.
func (s *scene) balloon(n int, c draw.Point) {
	s.d.Polygon(draw.Circle(c, balloonR, 48), draw.Paper, draw.Ink, draw.Thin, "")
	s.setCentered(s.mono(fmt.Sprint(n), 12, c.X, c.Y+4.3))
}

// leader draws a leader from the edge of a balloon at c to p, with a dot at p.
func (s *scene) leader(c, p draw.Point) {
	dx, dy := p.X-c.X, p.Y-c.Y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	from := pt(c.X+float64(balloonR*dx/l), c.Y+float64(balloonR*dy/l))
	s.d.Line(from, p, draw.Ink, draw.Hair)
	s.d.Polygon(draw.Circle(p, 2.2, 12), draw.Ink, "", 0, "")
}
