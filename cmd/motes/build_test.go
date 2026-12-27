package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"motes/internal/project"
)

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
