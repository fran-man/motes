package preview

import (
	"image"
	"image/color"
	"testing"
)

func TestUpscale(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(1, 0, red) // left pixel transparent, right pixel red

	plain, err := Upscale(src, Options{Scale: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := plain.Bounds(), image.Rect(0, 0, 8, 4); got != want {
		t.Fatalf("preview is %v, want %v", got, want)
	}
	for y := range 4 {
		for x := range 8 {
			if got, want := plain.NRGBAAt(x, y), src.NRGBAAt(x/4, 0); got != want {
				t.Errorf("pixel %d,%d is %v, want %v", x, y, got, want)
			}
		}
	}

	// The grid changes only the column where the two pixels meet.
	grid, err := Upscale(src, Options{Scale: 4, Grid: true})
	if err != nil {
		t.Fatal(err)
	}
	for x := range 8 {
		changed := grid.NRGBAAt(x, 2) != plain.NRGBAAt(x, 2)
		if changed != (x == 4) {
			t.Errorf("column %d: changed by grid = %v", x, changed)
		}
	}
}

func TestUpscaleRejectsBadScale(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for _, scale := range []int{-1, 0, 1 << 40} {
		if _, err := Upscale(src, Options{Scale: scale}); err == nil {
			t.Errorf("scale %d was accepted", scale)
		}
	}
}

// The grid marks where one frame ends and the next begins, and blends once at
// crossings instead of drawing a darker dot there.
func TestGridLines(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 2)) // two 2x2 frames
	img, err := Upscale(src, Options{Scale: 4, Grid: true, Frame: image.Pt(2, 2)})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"frame boundary", 8, 1, frameColour},
		{"pixel boundary", 4, 1, gridColour},
		{"pixel line crossing", 4, 4, gridColour},
		{"inside a pixel", 5, 1, color.NRGBA{}},
		{"outer edge", 0, 1, color.NRGBA{}},
	} {
		if got := img.NRGBAAt(tt.x, tt.y); got != tt.want {
			t.Errorf("%s is %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A frame using the full 90 colours must still fit in a GIF with the grid on.
func TestAnimateManyColours(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for i := range 90 {
		src.SetNRGBA(i%16, i/16, color.NRGBA{R: uint8(i * 2), G: 100, B: 50, A: 255})
	}
	g, err := Animate([]*image.NRGBA{src, src}, 10, Options{Scale: 4, Grid: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != 2 || g.LoopCount != 0 {
		t.Errorf("got %d frames and loop count %d, want 2 and 0", len(g.Image), g.LoopCount)
	}
	if got, want := g.Image[0].At(2, 2), src.At(0, 0); got != want {
		t.Errorf("colour changed from %v to %v", want, got)
	}
}

func TestFrameDelay(t *testing.T) {
	for _, tt := range []struct {
		fps  float64
		want int
	}{
		{10, 10}, {8, 13}, {0, 13}, {-1, 13}, {1000, 2}, {0.0001, 65535},
	} {
		if got := frameDelay(tt.fps); got != tt.want {
			t.Errorf("%v fps gives a delay of %d, want %d", tt.fps, got, tt.want)
		}
	}
}
