// Package preview enlarges pixel art so it is easy to look at. It works on any
// image and knows nothing about projects.
package preview

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

const (
	DefaultScale = 8

	// maxSide limits the output's width and height, so a mistyped scale gives
	// an error instead of using up all the memory.
	maxSide = 8192
)

// gridColour is a half-transparent mid grey, which shows up faintly on both
// dark and light pixels.
var gridColour = color.NRGBA{R: 128, G: 128, B: 128, A: 128}

// Upscale enlarges src by a whole number, turning each pixel into a
// scale x scale block. Transparent pixels stay transparent.
//
// With grid set, a line one output pixel wide is drawn along the left and top
// of each block, except at the image's outer edge. The size doesn't change.
func Upscale(src *image.NRGBA, scale int, grid bool) (*image.NRGBA, error) {
	if scale < 1 {
		return nil, fmt.Errorf("scale is %d, expected at least 1", scale)
	}
	if grid && scale < 2 {
		return nil, fmt.Errorf("a grid needs a scale of at least 2, or it would cover the image")
	}
	b := src.Bounds()
	if longest := max(b.Dx(), b.Dy()); scale > maxSide/longest {
		return nil, fmt.Errorf("scale %d is too large for a %dx%d image, the preview can be at most %d pixels per side", scale, b.Dx(), b.Dy(), maxSide)
	}

	w, h := b.Dx()*scale, b.Dy()*scale
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			// Integer division finds the source pixel this block belongs to.
			dst.SetNRGBA(x, y, src.NRGBAAt(b.Min.X+x/scale, b.Min.Y+y/scale))
		}
	}

	if grid {
		line := image.NewUniform(gridColour)
		for x := scale; x < w; x += scale {
			draw.Draw(dst, image.Rect(x, 0, x+1, h), line, image.Point{}, draw.Over)
		}
		for y := scale; y < h; y += scale {
			draw.Draw(dst, image.Rect(0, y, w, y+1), line, image.Point{}, draw.Over)
		}
	}
	return dst, nil
}
