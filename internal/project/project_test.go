package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goldenPath = "../../testdata/slime.json"

func TestLoadGolden(t *testing.T) {
	p, err := Load(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "slime" || len(p.Frames) != 2 || len(p.Animations["idle"].Frames) != 2 {
		t.Errorf("loaded unexpected project: %+v", p)
	}
}

// The golden file is laid out the way Save writes it, so loading and saving
// must reproduce it exactly. This covers regions and every other field.
func TestSaveRoundTrip(t *testing.T) {
	p, err := Load(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.json")
	if err := p.Save(out); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(goldenPath)
	got, _ := os.ReadFile(out)
	if string(got) != string(want) {
		t.Errorf("round trip changed the file:\n%s", got)
	}
}

// Every problem is reported at once, not just the first.
func TestLoadMalformed(t *testing.T) {
	_, err := Load("../../testdata/malformed.json")
	if err == nil {
		t.Fatal("malformed project was accepted")
	}
	for _, want := range []string{
		"frame idle_0 row 3 has 15 characters, expected 16",
		"frame idle_0 row 5 column 9 uses 'z', which is not in the legend",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error is missing %q, got:\n%v", want, err)
		}
	}
}

func TestValidate(t *testing.T) {
	red := "#b13e53"
	bad := "red"
	// addColours fills the legend up to n colours.
	addColours := func(p *Project, n int) {
		for c := byte('!'); len(p.Legend) < n+1; c++ { // +1 for "."
			if validKey(string(rune(c))) && c != '.' {
				p.Legend[string(rune(c))] = &red
			}
		}
	}
	tests := []struct {
		name string
		edit func(p *Project)
		want string // empty means valid
	}{
		{"blank project", func(p *Project) {}, ""},
		{"tileset", func(p *Project) { p.Kind = KindTileset }, ""},
		{"full legend", func(p *Project) { addColours(p, MaxColours) }, ""},
		{"legend over cap", func(p *Project) { addColours(p, MaxColours+1) }, "legend has 91 colours, the maximum is 90"},
		{"every kind of name character", func(p *Project) { p.Name = "Big_slime-2" }, ""},
		{"name with a space", func(p *Project) { p.Name = "big slime" }, `name "big slime" can only use letters`},
		{"name with a dot", func(p *Project) { p.Name = "slime.v2" }, "can only use letters"},
		{"name with a path", func(p *Project) { p.Name = "../hero" }, "can only use letters"},
		{"name with a non-ASCII letter", func(p *Project) { p.Name = "h\u00e9ro" }, "can only use letters"},
		{"unknown kind", func(p *Project) { p.Kind = "sheet" }, `kind is "sheet"`},
		{"too small", func(p *Project) { p.Frame.Width = 4 }, "frame size is 4x8"},
		{"too large", func(p *Project) { p.Frame.Height = 129 }, "frame size is 8x129"},
		{"dot with colour", func(p *Project) { p.Legend["."] = &red }, `legend "." must be null`},
		{"null colour", func(p *Project) { p.Legend["r"] = nil }, `legend "r" is null`},
		{"bad colour", func(p *Project) { p.Legend["r"] = &bad }, `colour "red" is not in the form #rrggbb`},
		{"long key", func(p *Project) { p.Legend["rr"] = &red }, `legend key "rr"`},
		{"missing row", func(p *Project) { p.Frames[0].Rows = p.Frames[0].Rows[1:] }, "frame frame_0 has 7 rows, expected 8"},
		{"duplicate frame", func(p *Project) { p.Frames = append(p.Frames, p.Frames[0]) }, "frame name frame_0 is used more than once"},
		{"no frames", func(p *Project) { p.Frames = nil }, "project has no frames"},
		{"dangling animation", func(p *Project) { p.Animations["run"] = Animation{Frames: []string{"run_0"}} }, `animation run uses frame "run_0"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := New(KindSprite, "test", 8, 8)
			if err != nil {
				t.Fatal(err)
			}
			tt.edit(p)
			checkError(t, p.Validate(), tt.want)
		})
	}
}

func TestLargestSizeIsValid(t *testing.T) {
	p, err := New(KindSprite, "test", MaxSize, MaxSize)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Validate(); err != nil {
		t.Errorf("%dx%d frame is invalid: %v", MaxSize, MaxSize, err)
	}
}

func TestParseErrors(t *testing.T) {
	header := `"format": "motes-project", "version": 1`
	tests := []struct{ name, json, want string }{
		{"syntax error", "{\n" + header + ",\n\"name\": oops}", "invalid JSON at line 3"},
		{"truncated", "{" + header, "invalid JSON"},
		{"wrong format", `{"format": "other"}`, `format is "other"`},
		{"newer version", `{"format": "motes-project", "version": 2, "layers": []}`, "version is 2, but this motes only supports version 1; rebuild from your script if possible"},
		{"unknown field", fmt.Sprintf(`{%s, "animation": {}}`, header), `unknown field "animation"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.json))
			checkError(t, err, tt.want)
		})
	}
}

func checkError(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Errorf("unexpected error: %v", err)
	case want != "" && err == nil:
		t.Errorf("no error, want %q", want)
	case want != "" && !strings.Contains(err.Error(), want):
		t.Errorf("error %q does not contain %q", err, want)
	}
}

// The example in "motes help format" must be a project that motes accepts.
func TestFormatHelpExample(t *testing.T) {
	if _, err := Parse([]byte(formatExample)); err != nil {
		t.Errorf("example is not valid: %v", err)
	}
	if !strings.Contains(FormatHelp(), formatExample) {
		t.Error("help does not include the example")
	}
}
