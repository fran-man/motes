// Package raster draws onto a grid of pixels, where each pixel is one legend
// character. Anything drawn outside the grid is ignored; callers that want that
// to be an error check the coordinates first.
package raster

import (
	"image"
	"math"
	"slices"
)

// Grid is one frame being drawn, addressed as g[y][x].
type Grid [][]byte

// New returns a grid with every pixel set to c.
func New(width, height int, c byte) Grid {
	g := make(Grid, height)
	for y := range g {
		g[y] = slices.Repeat([]byte{c}, width)
	}
	return g
}

// Clone returns a copy that shares no pixels with g.
func (g Grid) Clone() Grid {
	out := make(Grid, len(g))
	for y, row := range g {
		out[y] = slices.Clone(row)
	}
	return out
}

// Rows returns the grid as the text rows of a project frame.
func (g Grid) Rows() []string {
	rows := make([]string, len(g))
	for y, row := range g {
		rows[y] = string(row)
	}
	return rows
}

// Bounds is the rectangle covering the whole grid.
func (g Grid) Bounds() image.Rectangle {
	if len(g) == 0 {
		return image.Rectangle{}
	}
	return image.Rect(0, 0, len(g[0]), len(g))
}

// Set colours one pixel.
func (g Grid) Set(x, y int, c byte) {
	if image.Pt(x, y).In(g.Bounds()) {
		g[y][x] = c
	}
}

// Rect draws a rectangle, either solid or as a one pixel outline.
func (g Grid) Rect(r image.Rectangle, c byte, filled bool) {
	clipped := r.Intersect(g.Bounds())
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			if filled || x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1 {
				g[y][x] = c
			}
		}
	}
}

// Replace recolours every pixel of one colour inside r with another.
func (g Grid) Replace(r image.Rectangle, from, to byte) {
	r = r.Intersect(g.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if g[y][x] == from {
				g[y][x] = to
			}
		}
	}
}

// Ellipse draws the largest ellipse that fits in r, either solid or as a one
// pixel outline. A circle is an ellipse in a square.
func (g Grid) Ellipse(r image.Rectangle, c byte, filled bool) {
	w, h := r.Dx(), r.Dy()
	// A pixel belongs when its centre is inside the ellipse. Measuring from the
	// middle of r in half pixels keeps this exact, in whole numbers.
	inside := func(p image.Point) bool {
		dx, dy := 2*(p.X-r.Min.X)+1-w, 2*(p.Y-r.Min.Y)+1-h
		return p.In(r) && dx*dx*h*h+dy*dy*w*w <= w*w*h*h
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p := image.Pt(x, y)
			edge := slices.ContainsFunc(neighbours, func(step image.Point) bool {
				return !inside(p.Add(step))
			})
			if inside(p) && (filled || edge) {
				g.Set(x, y, c)
			}
		}
	}
}

// Line draws from one point to another, including both, using Bresenham's
// algorithm.
func (g Grid) Line(from, to image.Point, c byte) {
	dx, stepX := abs(to.X-from.X), sign(to.X-from.X)
	dy, stepY := -abs(to.Y-from.Y), sign(to.Y-from.Y)
	// err tracks how far the drawn pixels have strayed from the true line.
	err := dx + dy
	x, y := from.X, from.Y
	for {
		g.Set(x, y, c)
		if x == to.X && y == to.Y {
			return
		}
		twice := 2 * err
		if twice >= dy {
			err += dy
			x += stepX
		}
		if twice <= dx {
			err += dx
			y += stepY
		}
	}
}

// neighbours are the steps to the pixels up, down, left and right of one.
var neighbours = []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}}

// Curve returns the pixels of a Bezier curve, in order from the first control
// point to the last. Three points make a quadratic curve and four a cubic. The
// pixels join up in a line one pixel wide, with no doubled corners.
func Curve(control []image.Point) []image.Point {
	// Sample closely enough that no step skips a pixel.
	length := 0
	for i := 1; i < len(control); i++ {
		length += abs(control[i].X-control[i-1].X) + abs(control[i].Y-control[i-1].Y)
	}
	steps := max(1, 4*len(control)*length)

	// Collect each pixel the curve passes through, noting how close to the
	// pixel's centre it comes.
	var path []image.Point
	var miss []float64
	for i := range steps + 1 {
		x, y := bezier(control, float64(i)/float64(steps))
		p := image.Pt(int(math.Floor(x+0.5)), int(math.Floor(y+0.5)))
		d := math.Hypot(x-float64(p.X), y-float64(p.Y))
		if last := len(path) - 1; last >= 0 && path[last] == p {
			miss[last] = min(miss[last], d)
		} else {
			path, miss = append(path, p), append(miss, d)
		}
	}

	// A pixel whose two neighbours already touch at a corner only thickens the
	// line. Drop those one at a time, starting with the furthest from the curve,
	// so the result doesn't depend on which end the curve was drawn from.
	for {
		worst := -1
		for i := 1; i < len(path)-1; i++ {
			across := path[i+1].Sub(path[i-1])
			if abs(across.X) == 1 && abs(across.Y) == 1 && (worst < 0 || miss[i] > miss[worst]) {
				worst = i
			}
		}
		if worst < 0 {
			return path
		}
		path = slices.Delete(path, worst, worst+1)
		miss = slices.Delete(miss, worst, worst+1)
	}
}

// bezier is the point a fraction t along a curve, found by de Casteljau's
// method: repeatedly move each point towards the next until one is left.
func bezier(control []image.Point, t float64) (x, y float64) {
	var xs, ys [4]float64
	for i, p := range control {
		xs[i], ys[i] = float64(p.X), float64(p.Y)
	}
	for n := len(control) - 1; n > 0; n-- {
		for i := range n {
			xs[i] += (xs[i+1] - xs[i]) * t
			ys[i] += (ys[i+1] - ys[i]) * t
		}
	}
	return xs[0], ys[0]
}

// Fill flood fills from a point: it recolours that pixel, and every pixel of
// the same colour joined to it up, down, left or right.
func (g Grid) Fill(x, y int, c byte) {
	start := image.Pt(x, y)
	if !start.In(g.Bounds()) || g[y][x] == c {
		return
	}
	old := g[y][x]
	g[y][x] = c
	stack := []image.Point{start}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, step := range neighbours {
			n := p.Add(step)
			if n.In(g.Bounds()) && g[n.Y][n.X] == old {
				g[n.Y][n.X] = c
				stack = append(stack, n)
			}
		}
	}
}

// Outline colours every blank pixel that touches a drawn one up, down, left or
// right. Drawn pixels are left as they are.
func (g Grid) Outline(blank, c byte) {
	// Look at the grid as it was, so the outline doesn't grow from itself.
	before := g.Clone()
	bounds := g.Bounds()
	for y, row := range before {
		for x, pixel := range row {
			if pixel == blank {
				continue
			}
			for _, step := range neighbours {
				n := image.Pt(x, y).Add(step)
				if n.In(bounds) && before[n.Y][n.X] == blank {
					g[n.Y][n.X] = c
				}
			}
		}
	}
}

func abs(n int) int { return max(n, -n) }

func sign(n int) int { return min(max(n, -1), 1) }
