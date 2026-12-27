package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if want := "frame frame_0\n" + strings.Repeat("........\n", 10); stdout != want {
		t.Errorf("show printed:\n%s", stdout)
	}

	// Creating it again must not replace the existing artwork.
	_, stderr := motes(t, exitError, "new", "sprite", "hero", "8x10", "-o", file)
	if !strings.Contains(stderr, "already exists") {
		t.Errorf("unexpected error: %s", stderr)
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
		{"command help", exitOK, []string{"render", "-h"}},
		{"malformed project", exitError, []string{"render", "../../testdata/malformed.json", "-o", out}},
		{"missing file", exitError, []string{"show", "nope.json"}},
		{"missing frame", exitError, []string{"show", golden, "--frame", "nope"}},
		{"size out of range", exitError, []string{"new", "sprite", "x", "100x100", "-o", out}},
		{"no command", exitUsage, nil},
		{"unknown command", exitUsage, []string{"build"}},
		{"unknown flag", exitUsage, []string{"show", golden, "--nope"}},
		{"missing -o", exitUsage, []string{"render", golden}},
		{"missing argument", exitUsage, []string{"show"}},
		{"bad size", exitUsage, []string{"new", "sprite", "x", "16", "-o", out}},
		{"zero columns", exitUsage, []string{"render", golden, "-o", out, "--columns", "0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { motes(t, tt.code, tt.args...) })
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a failed command still wrote output")
	}
}
