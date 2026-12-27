package render

import (
	"image"
	"testing"

	"motes/internal/project"
)

// Check every pixel of the sheet against the text rows it came from.
func TestSheetPixels(t *testing.T) {
	p, err := project.Load("../../testdata/slime.json")
	if err != nil {
		t.Fatal(err)
	}
	sheet := Sheet(p, DefaultColumns)
	if got, want := sheet.Bounds(), image.Rect(0, 0, 32, 16); got != want {
		t.Fatalf("sheet is %v, want %v", got, want)
	}
	colours := p.Colours()
	for i, f := range p.Frames {
		for y, row := range f.Rows {
			for x, ch := range row {
				if got := sheet.NRGBAAt(i*16+x, y); got != colours[ch] {
					t.Fatalf("frame %s pixel %d,%d is %v, want %v", f.Name, x, y, got, colours[ch])
				}
			}
		}
	}
}

func TestSheetWraps(t *testing.T) {
	p, err := project.New(project.KindSprite, "test", 8, 10)
	if err != nil {
		t.Fatal(err)
	}
	rows := p.Frames[0].Rows
	p.Frames = append(p.Frames, project.Frame{Name: "b", Rows: rows}, project.Frame{Name: "c", Rows: rows})

	if got, want := Sheet(p, 2).Bounds(), image.Rect(0, 0, 16, 20); got != want {
		t.Errorf("sheet is %v, want %v", got, want)
	}
	if got, want := SheetMetadata(p, 2).Frames["c"], (Rect{X: 0, Y: 10, W: 8, H: 10}); got != want {
		t.Errorf("third frame is at %+v, want %+v", got, want)
	}
}
