package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"motes/internal/project"
)

func sameFile(t *testing.T, got, want string) {
	t.Helper()
	g, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	w, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(g) != string(w) {
		t.Errorf("%s differs from %s, got:\n%s", filepath.Base(got), want, g)
	}
}

func TestBuildGolden(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out") // build should create it
	motes(t, exitOK, "build", "../../testdata/hero.motes", "-o", dir)
	sameFile(t, filepath.Join(dir, "project.json"), "../../testdata/hero.project.json")
	sameFile(t, filepath.Join(dir, "sheet.json"), "../../testdata/hero.sheet.json")

	// Every pixel of the sheet comes from the golden text rows.
	p, err := project.Load("../../testdata/hero.project.json")
	if err != nil {
		t.Fatal(err)
	}
	img := readPNG(t, filepath.Join(dir, "sheet.png"))
	colours := p.Colours()
	for i, f := range p.Frames {
		for y, row := range f.Rows {
			for x, ch := range row {
				if got := color.NRGBAModel.Convert(img.At(i*16+x, y)); got != colours[ch] {
					t.Fatalf("frame %s pixel %d,%d is %v, want %v", f.Name, x, y, got, colours[ch])
				}
			}
		}
	}
	if w, h := pngSize(t, filepath.Join(dir, "preview.png")); w != 384 || h != 128 {
		t.Errorf("preview.png is %dx%d, want 384x128", w, h)
	}
}

func TestBuildErrorWritesNothing(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "bad.motes")
	if err := os.WriteFile(file, []byte("new sprite x 8x8\nframe a\nset 9 9 .\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	_, stderr := motes(t, exitError, "build", file, "-o", out)
	if want := "bad.motes: line 3: set: 9,9 is outside"; !strings.Contains(stderr, want) {
		t.Errorf("error is %q, want it to contain %q", stderr, want)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("a failed build created %s", out)
	}
}

func TestRenderPreview(t *testing.T) {
	dir := t.TempDir()
	motes(t, exitOK, "render", golden, "-o", dir)
	if w, h := pngSize(t, filepath.Join(dir, "preview.png")); w != 256 || h != 128 {
		t.Errorf("preview.png is %dx%d, want 256x128", w, h)
	}
	if _, err := os.Stat(filepath.Join(dir, "project.json")); !os.IsNotExist(err) {
		t.Error("render wrote project.json")
	}

	// The preview follows the sheet's layout.
	motes(t, exitOK, "render", golden, "-o", dir, "--columns", "1")
	if w, h := pngSize(t, filepath.Join(dir, "preview.png")); w != 128 || h != 256 {
		t.Errorf("preview.png is %dx%d, want 128x256", w, h)
	}
}

func TestPreviewShrinksToFit(t *testing.T) {
	p, err := project.New(project.KindSprite, "tall", 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 20; i++ {
		p.Frames = append(p.Frames, project.Frame{Name: fmt.Sprint("f", i), Rows: p.Frames[0].Rows})
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "tall.json")
	if err := p.Save(file); err != nil {
		t.Fatal(err)
	}
	// The sheet is 8x1280, so the largest scale that fits is 6.
	motes(t, exitOK, "render", file, "-o", dir, "--columns", "1")
	if w, h := pngSize(t, filepath.Join(dir, "preview.png")); w != 48 || h != 7680 {
		t.Errorf("preview.png is %dx%d, want 48x7680", w, h)
	}
}
