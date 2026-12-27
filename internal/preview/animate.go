package preview

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"
)

// DefaultFPS is used when an animation doesn't give a usable speed.
const DefaultFPS = 8

// background sits behind GIF previews. GIF pixels are either solid or fully
// see-through, so the faint grid needs something solid to blend with. Light
// grey keeps both dark outlines and white pixels visible.
var background = color.NRGBA{R: 200, G: 200, B: 200, A: 255}

// Animate enlarges each frame and joins them into a GIF that loops forever.
func Animate(frames []*image.NRGBA, fps float64, opts Options) (*gif.GIF, error) {
	out := &gif.GIF{LoopCount: 0} // 0 means forever
	for _, frame := range frames {
		flat := image.NewNRGBA(frame.Bounds())
		draw.Draw(flat, flat.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
		draw.Draw(flat, flat.Bounds(), frame, frame.Bounds().Min, draw.Over)

		big, err := Upscale(flat, opts)
		if err != nil {
			return nil, err
		}
		img, err := toPaletted(big)
		if err != nil {
			return nil, err
		}
		out.Image = append(out.Image, img)
		out.Delay = append(out.Delay, frameDelay(fps))
	}
	return out, nil
}

// frameDelay converts fps to GIF's unit, hundredths of a second. The result is
// approximate: 8 fps is 12.5, which has to round to 13.
func frameDelay(fps float64) int {
	if fps <= 0 {
		fps = DefaultFPS
	}
	// Many viewers slow down delays below 2, and the file format stops at 65535.
	return int(min(max(math.Round(100/fps), 2), 65535))
}

// toPaletted converts an image to the indexed colours GIF needs, exactly. A
// sprite has at most 90 colours plus the background, and the grid adds one
// blended version of each, so the total stays under GIF's limit of 256.
func toPaletted(src *image.NRGBA) (*image.Paletted, error) {
	b := src.Bounds()
	dst := image.NewPaletted(b, nil)
	index := map[color.NRGBA]uint8{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			i, seen := index[c]
			if !seen {
				if len(dst.Palette) == 256 {
					return nil, fmt.Errorf("frame has more than 256 colours, too many for a GIF")
				}
				i = uint8(len(dst.Palette))
				index[c] = i
				dst.Palette = append(dst.Palette, c)
			}
			dst.SetColorIndex(x, y, i)
		}
	}
	return dst, nil
}
