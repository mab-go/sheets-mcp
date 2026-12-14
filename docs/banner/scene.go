package main

import (
	"fmt"
	"math"

	"github.com/mab-go/pinax/draw"
	"github.com/mab-go/pinax/lettering"
)

// The output must be the same bytes on every CPU, and Go may fuse x + y*z into one
// instruction, which rounds differently, where the CPU has one. So every product or
// quotient that may reach a sum or a difference is rounded where it is computed, as
// float64(y*z), and lengths are measured with math.Sqrt, never math.Hypot.

// scene is the drawing as it is drawn: the faces its lettering is set in, and the
// first error any of its lettering met.
type scene struct {
	d     draw.Drawing
	faces *lettering.Faces
	err   error
}

// fail keeps err, unless an earlier error is already kept.
func (s *scene) fail(err error) {
	if s.err == nil {
		s.err = err
	}
}

// mono returns str in the mono face, size tall, its baseline starting at (x, y).
func (s *scene) mono(str string, size, x, y float64) lettering.Text {
	return lettering.Text{Face: s.faces.Mono, S: str, Size: size, X: x, Y: y}
}

// width returns how wide t is set, less the tracking after its last glyph, which
// leaves no ink.
func (s *scene) width(t lettering.Text) float64 {
	w, err := t.Face.Width(t.S, t.Size, t.Tracking)
	if err != nil {
		s.fail(fmt.Errorf("set %q: %w", t.S, err))
		return 0
	}
	if t.S != "" {
		w -= t.Tracking
	}
	return w
}

// set records t laid flat on the drawing, its X where it starts.
func (s *scene) set(t lettering.Text) {
	if t.S == "" {
		return
	}
	shape, err := t.Shape()
	if err != nil {
		s.fail(err)
		return
	}
	w := s.width(t)
	s.d.Add(func(f draw.Frame) string { return shape.Path(draw.Affine{A: 1, D: 1}.Then(f)) },
		draw.Point{X: t.X, Y: t.Y - float64(t.Size*0.72)}, draw.Point{X: t.X + w, Y: t.Y})
}

// setCentered records t centered on its X.
func (s *scene) setCentered(t lettering.Text) {
	t.X -= float64(s.width(t) / 2)
	s.set(t)
}

// setRight records t ending at its X.
func (s *scene) setRight(t lettering.Text) {
	t.X -= s.width(t)
	s.set(t)
}

// box returns the rectangle from (x0, y0) to (x1, y1).
func box(x0, y0, x1, y1 float64) []draw.Point {
	return []draw.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
}

// span returns the rectangle from x0 to x1, either way round, and y0 to y1.
func span(x0, x1, y0, y1 float64) []draw.Point {
	return box(math.Min(x0, x1), y0, math.Max(x0, x1), y1)
}

// pt returns the point (x, y).
func pt(x, y float64) draw.Point { return draw.Point{X: x, Y: y} }

// along returns the point s along the line from a toward b, and n to its right.
func along(a, b draw.Point, s, n float64) draw.Point {
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	ux, uy := dx/l, dy/l
	return draw.Point{
		X: a.X + float64(ux*s) - float64(uy*n),
		Y: a.Y + float64(uy*s) + float64(ux*n),
	}
}

// shade is a fill's opacity, written as Polygon's attrs.
func shade(opacity float64) string { return fmt.Sprintf(` fill-opacity="%g"`, opacity) }
