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

	plain, err := Upscale(src, 4, false)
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
	grid, err := Upscale(src, 4, true)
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
		if _, err := Upscale(src, scale, false); err == nil {
			t.Errorf("scale %d was accepted", scale)
		}
	}
}
