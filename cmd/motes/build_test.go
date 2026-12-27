package main

import (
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
	// The project and the sheet are the only things build writes.
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 2 {
		t.Errorf("build wrote %v, want only project.json and sheet.png", left)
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
