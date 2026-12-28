// Package project defines the motes project file: its types, and how it is
// loaded, saved and validated. The project file is the source of truth for a
// sprite; everything else motes writes can be rebuilt from it.
package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

const (
	Format  = "motes-project"
	Version = 1

	KindSprite  = "sprite"
	KindTileset = "tileset"

	// Transparent is the reserved character for a see-through pixel.
	Transparent = '.'
)

// Project mirrors the JSON file, field for field.
type Project struct {
	Format  string `json:"format"`
	Version int    `json:"version"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Frame   Size   `json:"frame"`

	// Legend maps a single character to "#rrggbb". The values are pointers so
	// that JSON null (used by ".") is distinct from an empty string.
	Legend map[string]*string `json:"legend"`

	Frames     []Frame              `json:"frames"`
	Animations map[string]Animation `json:"animations"`

	// Regions is frame name -> region name -> rectangle. It is loaded and
	// saved, but nothing uses or validates it yet.
	Regions map[string]map[string]Region `json:"regions"`
}

// Size is the size shared by every frame in the project.
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Frame is one image: one string per row, one character per pixel.
type Frame struct {
	Name string   `json:"name"`
	Rows []string `json:"rows"`
}

// Animation is an ordered list of frame names. FPS and Loop are advisory
// hints that record the intended rhythm. The only one motes uses is FPS, to set
// the speed of an animated preview.
type Animation struct {
	Frames []string `json:"frames"`
	FPS    float64  `json:"fps"`
	Loop   bool     `json:"loop"`
}

// Region is a named rectangle inside a frame.
type Region struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// New returns a project of the given kind with a single blank frame named
// "frame_0".
func New(kind, name string, width, height int) (*Project, error) {
	p := &Project{
		Format:     Format,
		Version:    Version,
		Name:       name,
		Kind:       kind,
		Frame:      Size{Width: width, Height: height},
		Legend:     map[string]*string{string(Transparent): nil},
		Animations: map[string]Animation{},
		Regions:    map[string]map[string]Region{},
	}
	// Check the size before allocating rows from it.
	if err := errors.Join(p.validateSize()...); err != nil {
		return nil, err
	}
	rows := make([]string, height)
	for y := range rows {
		rows[y] = strings.Repeat(string(Transparent), width)
	}
	p.Frames = []Frame{{Name: "frame_0", Rows: rows}}
	return p, p.Validate()
}

// Load reads and validates a project file.
func Load(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	p, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return p, nil
}

// Parse decodes and validates project JSON.
func Parse(data []byte) (*Project, error) {
	// First pass: read only the header. This also catches malformed JSON, and
	// means a file from a newer motes is reported as an unsupported version
	// rather than as a confusing complaint about some field we don't know.
	var header struct {
		Format  string `json:"format"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return nil, describeJSONError(data, err)
	}
	if header.Format != Format {
		return nil, fmt.Errorf("format is %q, expected %q", header.Format, Format)
	}
	if header.Version != Version {
		return nil, fmt.Errorf("version is %d, but this motes only supports version %d; rebuild from your script if possible", header.Version, Version)
	}

	// Second pass: the whole file. Unknown fields are errors, because a typo
	// like "animation" would otherwise be ignored, then lost on the next save.
	var p Project
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, describeJSONError(data, err)
	}

	// Treat a missing section as empty, so it is written back as {} not null.
	if p.Animations == nil {
		p.Animations = map[string]Animation{}
	}
	if p.Regions == nil {
		p.Regions = map[string]map[string]Region{}
	}
	return &p, p.Validate()
}

// describeJSONError adds a line number to syntax errors, since Go only gives a
// byte offset and these files are often written by hand.
func describeJSONError(data []byte, err error) error {
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		line := 1 + bytes.Count(data[:syntax.Offset], []byte("\n"))
		return fmt.Errorf("invalid JSON at line %d: %w", line, err)
	}
	return fmt.Errorf("invalid project: %w", err)
}

// Save validates the project and writes it as indented JSON. Each pixel row
// lands on its own line, which keeps git diffs readable.
func (p *Project) Save(path string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	// By default Go writes <, > and & as \u003c etc. Those are valid legend
	// characters, and escaping them would knock the pixel rows out of line.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// FindAnimation returns the named animation's details, or an error listing the
// names that exist.
func (p *Project) FindAnimation(name string) (Animation, error) {
	if a, ok := p.Animations[name]; ok {
		return a, nil
	}
	if len(p.Animations) == 0 {
		return Animation{}, fmt.Errorf("no animation named %q, the project has none", name)
	}
	names := slices.Sorted(maps.Keys(p.Animations))
	return Animation{}, fmt.Errorf("no animation named %q (animations: %s)", name, strings.Join(names, ", "))
}

// FindFrame returns the named frame, or an error listing the names that exist.
func (p *Project) FindFrame(name string) (Frame, error) {
	names := make([]string, len(p.Frames))
	for i, f := range p.Frames {
		if f.Name == name {
			return f, nil
		}
		names[i] = f.Name
	}
	return Frame{}, fmt.Errorf("no frame named %q (frames: %s)", name, strings.Join(names, ", "))
}
