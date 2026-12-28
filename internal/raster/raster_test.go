package raster

import (
	"image"
	"slices"
	"testing"
)

func check(t *testing.T, g Grid, want ...string) {
	t.Helper()
	if got := g.Rows(); !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestRect(t *testing.T) {
	g := New(5, 4, '.')
	g.Rect(image.Rect(0, 0, 4, 4), 'k', false)
	check(t, g, "kkkk.", "k..k.", "k..k.", "kkkk.")

	// An outline hanging off the grid doesn't gain edges where it is clipped.
	g = New(4, 3, '.')
	g.Rect(image.Rect(2, 1, 8, 8), 'k', false)
	check(t, g, "....", "..kk", "..k.")

	g = New(4, 3, '.')
	g.Rect(image.Rect(1, 1, 3, 3), 's', true)
	check(t, g, "....", ".ss.", ".ss.")
}

func TestLine(t *testing.T) {
	g := New(5, 3, '.')
	g.Line(image.Pt(0, 0), image.Pt(4, 2), 'k')
	check(t, g, "k....", ".kk..", "...kk")

	// Backwards and vertical, and a single point.
	g = New(3, 3, '.')
	g.Line(image.Pt(0, 2), image.Pt(0, 0), 'k')
	g.Line(image.Pt(2, 1), image.Pt(2, 1), 'r')
	check(t, g, "k..", "k.r", "k..")
}

func TestFill(t *testing.T) {
	// The diagonal wall holds, because fill doesn't move diagonally.
	g := New(3, 3, '.')
	g.Line(image.Pt(0, 2), image.Pt(2, 0), 'k')
	g.Fill(0, 0, 'g')
	check(t, g, "ggk", "gk.", "k..")

	g.Fill(0, 0, 'g') // already that colour
	g.Fill(9, 9, 'r') // off the grid
	check(t, g, "ggk", "gk.", "k..")
}

func TestOutline(t *testing.T) {
	// No corners, one pixel wide, and it stops at the edge.
	g := New(5, 4, '.')
	g.Rect(image.Rect(0, 1, 2, 3), 's', true)
	g.Outline('.', 'k')
	check(t, g, "kk...", "ssk..", "ssk..", "kk...")

	// A hole is outlined from the inside, and an empty grid stays empty.
	g = New(5, 5, '.')
	g.Rect(image.Rect(1, 1, 4, 4), 's', false)
	g.Outline('.', 'k')
	check(t, g, ".kkk.", "ksssk", "ksksk", "ksssk", ".kkk.")

	g = New(2, 2, '.')
	g.Outline('.', 'k')
	check(t, g, "..", "..")
}

func TestReplace(t *testing.T) {
	// Only the chosen colour, only inside the rectangle, joined up or not.
	g := New(4, 2, 'k')
	g.Set(1, 0, 's')
	g.Replace(image.Rect(0, 0, 3, 9), 'k', 'r')
	check(t, g, "rsrk", "rrrk")
}

func TestEllipse(t *testing.T) {
	g := New(5, 5, '.')
	g.Ellipse(image.Rect(0, 0, 5, 5), 's', true)
	check(t, g, ".sss.", "sssss", "sssss", "sssss", ".sss.")

	g = New(8, 8, '.')
	g.Ellipse(image.Rect(0, 0, 8, 8), 'k', false)
	check(t, g, "..kkkk..", ".k....k.", "k......k", "k......k", "k......k", "k......k", ".k....k.", "..kkkk..")
}

func TestCurve(t *testing.T) {
	draw := func(control ...image.Point) Grid {
		g := New(8, 5, '.')
		for _, p := range Curve(control) {
			g.Set(p.X, p.Y, 'k')
		}
		return g
	}
	// An arch, from either end.
	arch := []string{"........", "..kkk...", ".k...k..", "k.....k.", "........"}
	check(t, draw(image.Pt(0, 3), image.Pt(3, -1), image.Pt(6, 3)), arch...)
	check(t, draw(image.Pt(6, 3), image.Pt(3, -1), image.Pt(0, 3)), arch...)
}

// Every curve starts and ends on its end points, and each pixel touches the
// next without the line ever being two thick at a corner.
func TestCurveJoinsUp(t *testing.T) {
	curves := [][]image.Point{
		{{0, 0}, {0, 0}, {0, 0}},
		{{0, 0}, {7, 0}, {7, 7}},
		{{0, 15}, {5, -20}, {10, 35}, {15, 0}},
		{{0, 0}, {63, 63}, {0, 63}, {63, 0}},
		{{2, 2}, {20, 2}, {2, 2}},
	}
	for _, control := range curves {
		path := Curve(control)
		if path[0] != control[0] || path[len(path)-1] != control[len(control)-1] {
			t.Errorf("%v: runs from %v to %v", control, path[0], path[len(path)-1])
		}
		for i := 1; i < len(path); i++ {
			d := path[i].Sub(path[i-1])
			if max(abs(d.X), abs(d.Y)) != 1 {
				t.Errorf("%v: gap or repeat between %v and %v", control, path[i-1], path[i])
			}
			if i > 1 {
				if a := path[i].Sub(path[i-2]); abs(a.X) == 1 && abs(a.Y) == 1 {
					t.Errorf("%v: doubled corner at %v", control, path[i-1])
				}
			}
		}
	}
}
