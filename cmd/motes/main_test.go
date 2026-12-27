package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	module "motes"
	"motes/internal/project"
)

const (
	golden  = "../../testdata/slime.json"
	tileset = "../../testdata/ground.json"
)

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

func TestTile(t *testing.T) {
	// tile should create the missing folders.
	out := filepath.Join(t.TempDir(), "a", "b", "tiled.png")

	// The defaults are 3x3 at scale 8.
	motes(t, exitOK, "tile", tileset, "--frame", "stone", "-o", out)
	if w, h := pngSize(t, out); w != 192 || h != 192 {
		t.Errorf("default tile preview is %dx%d, want 192x192", w, h)
	}

	motes(t, exitOK, "tile", tileset, "--frame", "stone", "-o", out, "--repeat", "3x2", "--scale", "4")
	p, err := project.Load(tileset)
	if err != nil {
		t.Fatal(err)
	}
	f, err := p.FindFrame("stone")
	if err != nil {
		t.Fatal(err)
	}
	// With no grid, every output pixel comes straight from the text rows.
	img := readPNG(t, out)
	if got, want := img.Bounds().Size(), image.Pt(96, 64); got != want {
		t.Fatalf("tile preview is %v, want %v", got, want)
	}
	colours := p.Colours()
	for y := range 64 {
		for x := range 96 {
			want := colours[rune(f.Rows[y/4%8][x/4%8])]
			if got := color.NRGBAModel.Convert(img.At(x, y)); got != want {
				t.Fatalf("pixel %d,%d is %v, want %v", x, y, got, want)
			}
		}
	}

	// The grid keeps the size, with strong lines only between tiles.
	motes(t, exitOK, "tile", tileset, "--frame", "stone", "-o", out, "--scale", "4", "--grid")
	img = readPNG(t, out)
	magenta := color.NRGBA{R: 255, B: 255, A: 255}
	for x, isTileEdge := range map[int]bool{4: false, 32: true, 64: true} {
		if got := color.NRGBAModel.Convert(img.At(x, 1)) == magenta; got != isTileEdge {
			t.Errorf("column %d: tile line = %v, want %v", x, got, isTileEdge)
		}
	}

	// Sprites can be tiled too.
	motes(t, exitOK, "tile", golden, "--frame", "idle_0", "-o", out, "--repeat", "2x1", "--scale", "1")
	if w, h := pngSize(t, out); w != 32 || h != 16 {
		t.Errorf("tiled sprite is %dx%d, want 32x16", w, h)
	}
}

func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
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
		{"build without -o", exitUsage, []string{"build", "../../testdata/hero.motes"}},
		{"build without script", exitUsage, []string{"build", "-o", out}},
		{"build missing script", exitError, []string{"build", "nope.motes", "-o", out}},
		{"unknown flag", exitUsage, []string{"show", golden, "--nope"}},
		{"missing -o", exitUsage, []string{"render", golden}},
		{"missing argument", exitUsage, []string{"show"}},
		{"bad size", exitUsage, []string{"new", "sprite", "x", "16", "-o", out}},
		{"zero columns", exitUsage, []string{"render", golden, "-o", out, "--columns", "0"}},
		{"unknown kind", exitUsage, []string{"new", "map", "x", "16x16", "-o", out}},
		{"tileset size out of range", exitError, []string{"new", "tileset", "x", "4x4", "-o", out}},
		{"tile without frame", exitUsage, []string{"tile", tileset, "-o", out}},
		{"tile without -o", exitUsage, []string{"tile", tileset, "--frame", "grass"}},
		{"tile without project", exitUsage, []string{"tile", "--frame", "grass", "-o", out}},
		{"tile to gif", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out + ".gif"}},
		{"tile missing frame", exitError, []string{"tile", tileset, "--frame", "nope", "-o", out}},
		{"tile missing file", exitError, []string{"tile", "nope.json", "--frame", "grass", "-o", out}},
		{"repeat not WxH", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out, "--repeat", "3"}},
		{"repeat zero columns", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out, "--repeat", "0x3"}},
		{"repeat negative rows", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out, "--repeat", "3x-1"}},
		{"repeat too large", exitError, []string{"tile", tileset, "--frame", "grass", "-o", out, "--repeat", "200x1"}},
		{"repeat overflows", exitError, []string{"tile", tileset, "--frame", "grass", "-o", out, "--repeat", "4611686018427387904x1"}},
		{"tile scale too large", exitError, []string{"tile", tileset, "--frame", "grass", "-o", out, "--scale", "1000"}},
		{"tile zero scale", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out, "--scale", "0"}},
		{"tile grid too small", exitUsage, []string{"tile", tileset, "--frame", "grass", "-o", out, "--scale", "1", "--grid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { motes(t, tt.code, tt.args...) })
	}
	if left, _ := filepath.Glob(out + "*"); len(left) > 0 {
		t.Errorf("a failed command still wrote output: %v", left)
	}
}

func TestVersionFlag(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"--version"}, &stdout, &stderr)
	if want := "motes " + module.Version + "\n"; code != exitOK || stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("--version: code %d, stdout %q, stderr %q; want %q", code, stdout.String(), stderr.String(), want)
	}
}
