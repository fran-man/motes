package main

import (
	"bytes"
	"fmt"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"motes/internal/project"
)

const golden = "../../testdata/slime.json"

// motes runs a command line in-process and checks its exit code.
func motes(t *testing.T, wantCode int, args ...string) (stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	if code := run(args, &out, &errOut); code != wantCode {
		t.Fatalf("motes %v: exit code %d, want %d\n%s", args, code, wantCode, errOut.String())
	}
	return out.String(), errOut.String()
}

func pngSize(t *testing.T, path string) (w, h int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height
}

func TestRenderGolden(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out") // render should create it
	motes(t, exitOK, "render", golden, "-o", dir)

	got, err := os.ReadFile(filepath.Join(dir, "sheet.json"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../testdata/slime.sheet.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("sheet.json differs from the golden file, got:\n%s", got)
	}
	if w, h := pngSize(t, filepath.Join(dir, "sheet.png")); w != 32 || h != 16 {
		t.Errorf("sheet.png is %dx%d, want 32x16", w, h)
	}
}

func TestNewRenderPreviewShow(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hero.json")
	out := filepath.Join(dir, "preview.png")

	motes(t, exitOK, "new", "sprite", "hero", "8x10", "-o", file)
	motes(t, exitOK, "render", file, "-o", dir)
	motes(t, exitOK, "preview", file, "-o", out, "--scale", "4", "--grid", "--frame", "frame_0")
	if w, h := pngSize(t, out); w != 32 || h != 40 {
		t.Errorf("preview is %dx%d, want 32x40", w, h)
	}
	stdout, _ := motes(t, exitOK, "show", file)
	want := "frame frame_0\n    0\n    01234567\n"
	for y := range 10 {
		want += fmt.Sprintf(" %d  ........\n", y)
	}
	if stdout != want {
		t.Errorf("show printed:\n%s\nwant:\n%s", stdout, want)
	}

	// Creating it again must not replace the existing artwork.
	_, stderr := motes(t, exitError, "new", "sprite", "hero", "8x10", "-o", file)
	if !strings.Contains(stderr, "already exists") {
		t.Errorf("unexpected error: %s", stderr)
	}
}

func TestPreviewAnimation(t *testing.T) {
	// preview should create the missing folders.
	out := filepath.Join(t.TempDir(), "a", "b", "idle.gif")
	motes(t, exitOK, "preview", golden, "-o", out, "--animation", "idle", "--scale", "2", "--grid")
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != 2 || g.Config.Width != 32 || g.Delay[0] != 25 { // 4 fps
		t.Errorf("got %d frames, width %d, delay %d; want 2, 32, 25", len(g.Image), g.Config.Width, g.Delay[0])
	}
}

func TestNewTileset(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ground.json")
	motes(t, exitOK, "new", "tileset", "ground", "8x10", "-o", file)

	p, err := project.Load(file)
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != project.KindTileset || p.Frame != (project.Size{Width: 8, Height: 10}) {
		t.Errorf("got kind %q and size %+v", p.Kind, p.Frame)
	}
	if len(p.Frames) != 1 || p.Frames[0].Name != "frame_0" || p.Frames[0].Rows[9] != "........" {
		t.Errorf("expected one blank frame_0, got %+v", p.Frames)
	}

	// Creating it again must not replace the existing artwork.
	_, stderr := motes(t, exitError, "new", "tileset", "ground", "8x10", "-o", file)
	if !strings.Contains(stderr, "already exists") {
		t.Errorf("unexpected error: %s", stderr)
	}
}

func TestShowColumnNumbers(t *testing.T) {
	stdout, _ := motes(t, exitOK, "show", golden, "--frame", "idle_0")
	if want := "    0         1\n    0123456789012345\n 0  ......"; !strings.Contains(stdout, want) {
		t.Errorf("show printed:\n%s", stdout)
	}
}

func TestExitCodes(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	tests := []struct {
		name string
		code int
		args []string
	}{
		{"help", exitOK, []string{"help"}},
		{"format help", exitOK, []string{"help", "format"}},
		{"unknown help topic", exitUsage, []string{"help", "nope"}},
		{"missing animation", exitError, []string{"preview", golden, "-o", out + ".gif", "--animation", "nope"}},
		{"animation to png", exitUsage, []string{"preview", golden, "-o", out + ".png", "--animation", "idle"}},
		{"gif without animation", exitUsage, []string{"preview", golden, "-o", out + ".gif"}},
		{"frame and animation", exitUsage, []string{"preview", golden, "-o", out + ".gif", "--frame", "idle_0", "--animation", "idle"}},
		{"command help", exitOK, []string{"render", "-h"}},
		{"malformed project", exitError, []string{"render", "../../testdata/malformed.json", "-o", out}},
		{"missing file", exitError, []string{"show", "nope.json"}},
		{"missing frame", exitError, []string{"show", golden, "--frame", "nope"}},
		{"size out of range", exitError, []string{"new", "sprite", "x", "100x100", "-o", out}},
		{"no command", exitUsage, nil},
		{"unknown command", exitUsage, []string{"bake"}},
		{"unknown flag", exitUsage, []string{"show", golden, "--nope"}},
		{"missing -o", exitUsage, []string{"render", golden}},
		{"missing argument", exitUsage, []string{"show"}},
		{"bad size", exitUsage, []string{"new", "sprite", "x", "16", "-o", out}},
		{"zero columns", exitUsage, []string{"render", golden, "-o", out, "--columns", "0"}},
		{"unknown kind", exitUsage, []string{"new", "map", "x", "16x16", "-o", out}},
		{"tileset size out of range", exitError, []string{"new", "tileset", "x", "4x4", "-o", out}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { motes(t, tt.code, tt.args...) })
	}
	if left, _ := filepath.Glob(out + "*"); len(left) > 0 {
		t.Errorf("a failed command still wrote output: %v", left)
	}
}
