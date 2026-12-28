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
