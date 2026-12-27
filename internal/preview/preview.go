// Package preview enlarges pixel art so it is easy to look at, as a still image
// or an animated GIF. It works on any image and knows nothing about projects.
package preview

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

const (
	DefaultScale = 8

	// MaxSide limits the output's width and height, so a mistyped scale gives
	// an error instead of using up all the memory.
	MaxSide = 8192
)

var (
	// gridColour is a half-transparent mid grey, which shows up faintly on both
	// dark and light pixels.
	gridColour = color.NRGBA{R: 128, G: 128, B: 128, A: 128}

	// frameColour is a solid magenta, chosen because sprites rarely use it.
	frameColour = color.NRGBA{R: 255, G: 0, B: 255, A: 255}
)

// Options controls how an image is enlarged.
type Options struct {
	Scale int  // output pixels per source pixel
	Grid  bool // draw faint lines between pixels, and strong ones between frames

	// Frame is the size of one frame in source pixels. It tells the grid where
	// the frame boundaries are. Zero means don't mark any.
	Frame image.Point
}

// Upscale enlarges src by a whole number, turning each pixel into a
// scale x scale block. Transparent pixels stay transparent.
//
// Grid lines run along the left and top of a block, never on the image's outer
// edge, and don't change the size of the output.
func Upscale(src *image.NRGBA, opts Options) (*image.NRGBA, error) {
	scale := opts.Scale
	if scale < 1 {
		return nil, fmt.Errorf("scale is %d, expected at least 1", scale)
	}
	if opts.Grid && scale < 2 {
		return nil, fmt.Errorf("a grid needs a scale of at least 2, or it would cover the image")
	}
	b := src.Bounds()
	if err := CheckSize(b.Size(), scale); err != nil {
		return nil, err
	}

	w, h := b.Dx()*scale, b.Dy()*scale
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			// Integer division finds the source pixel this block belongs to.
			dst.SetNRGBA(x, y, src.NRGBAAt(b.Min.X+x/scale, b.Min.Y+y/scale))
		}
	}
	if opts.Grid {
		drawLines(dst, image.Pt(scale, scale), 1, gridColour)
		// Frame lines get thicker at large scales so they stay easy to spot.
		drawLines(dst, opts.Frame.Mul(scale), max(1, scale/8), frameColour)
	}
	return dst, nil
}

// CheckSize reports whether an image of the given size is still within MaxSide
// after enlarging it by scale. Upscale does this itself; call it first to avoid
// building a huge source image that would only be rejected.
func CheckSize(size image.Point, scale int) error {
	// Divide rather than multiply, so a huge scale can't overflow.
	if longest := max(size.X, size.Y); scale > MaxSide/longest {
		return fmt.Errorf("scale %d is too large for a %dx%d image, the preview can be at most %d pixels per side", scale, size.X, size.Y, MaxSide)
	}
	return nil
}

// drawLines draws a grid whose cells are the given size, skipping the outer
// edge. A cell size of zero draws nothing.
func drawLines(dst *image.NRGBA, cell image.Point, thickness int, c color.NRGBA) {
	if cell.X < 1 || cell.Y < 1 {
		return
	}
	line := image.NewUniform(c)
	b := dst.Bounds()
	for x := cell.X; x < b.Max.X; x += cell.X {
		draw.Draw(dst, image.Rect(x, 0, x+thickness, b.Max.Y), line, image.Point{}, draw.Over)
	}
	for y := cell.Y; y < b.Max.Y; y += cell.Y {
		// Draw between the vertical lines, not across them. A see-through
		// colour applied twice would make a darker dot at every crossing.
		for x := 0; x < b.Max.X; x += cell.X {
			left := x
			if x > 0 {
				left += thickness
			}
			draw.Draw(dst, image.Rect(left, y, x+cell.X, y+thickness), line, image.Point{}, draw.Over)
		}
	}
}
