package project

import (
	"encoding/hex"
	"errors"
	"fmt"
	"image/color"
	"maps"
	"regexp"
	"slices"
	"unicode/utf8"
)

const (
	// MinSize and MaxSize bound frame width and height (spec section 1).
	MinSize = 8
	MaxSize = 128

	// MaxColours is the legend cap. "." is not a colour, so it doesn't count.
	MaxColours = 90
)

// validName limits project names to what is safe in a file name on every system,
// since "build" and "render" name their files after the project.
var validName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Validate checks the whole project and reports every problem it finds, one
// per line, so an agent can fix them all in one go.
//
// Rows and columns in messages count from 0, to match region coordinates.
func (p *Project) Validate() error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if p.Format != Format {
		add("format is %q, expected %q", p.Format, Format)
	}
	if p.Version != Version {
		add("version is %d, expected %d", p.Version, Version)
	}
	if p.Name == "" {
		add("name is empty")
	} else if !validName.MatchString(p.Name) {
		add("name %q can only use letters a-z and A-Z, digits, \"_\" and \"-\"", p.Name)
	}
	if p.Kind != KindSprite && p.Kind != KindTileset {
		add("kind is %q, expected %q or %q", p.Kind, KindSprite, KindTileset)
	}

	errs = append(errs, p.validateSize()...)
	errs = append(errs, p.validateLegend()...)
	errs = append(errs, p.validateFrames()...)
	errs = append(errs, p.validateAnimations()...)
	return errors.Join(errs...) // nil when errs is empty
}

func (p *Project) validateSize() []error {
	w, h := p.Frame.Width, p.Frame.Height
	if w < MinSize || w > MaxSize || h < MinSize || h > MaxSize {
		return []error{fmt.Errorf("frame size is %dx%d, expected each side to be %d to %d", w, h, MinSize, MaxSize)}
	}
	return nil
}

func (p *Project) validateLegend() []error {
	var errs []error
	colours := 0
	// Maps iterate in random order, so sort for stable error output.
	for _, key := range slices.Sorted(maps.Keys(p.Legend)) {
		value := p.Legend[key]
		if key == string(Transparent) {
			if value != nil {
				errs = append(errs, fmt.Errorf("legend %q must be null, it is reserved for transparent", key))
			}
			continue
		}
		colours++
		if value == nil {
			if !validKey(key) {
				errs = append(errs, keyError(key))
			}
			errs = append(errs, fmt.Errorf("legend %q is null, only %q can be transparent", key, string(Transparent)))
		} else if err := CheckColour(key, *value); err != nil {
			errs = append(errs, err)
		}
	}
	if colours > MaxColours {
		errs = append(errs, fmt.Errorf("legend has %d colours, the maximum is %d", colours, MaxColours))
	}
	return errs
}

// CheckColour reports what is wrong with one legend colour, if anything.
func CheckColour(key, value string) error {
	var keyErr error
	if !validKey(key) {
		keyErr = keyError(key)
	}
	_, valueErr := parseHex(value)
	if valueErr != nil {
		valueErr = fmt.Errorf("legend %q: %w", key, valueErr)
	}
	return errors.Join(keyErr, valueErr)
}

// validKey allows printable ASCII, minus the characters that would make rows
// hard to read: space is invisible, and " and \ need escaping in JSON.
func validKey(key string) bool {
	return len(key) == 1 && key[0] > ' ' && key[0] <= '~' && key != `"` && key != `\`
}

func keyError(key string) error {
	return fmt.Errorf("legend key %q must be one printable ASCII character, not a space, quote or backslash", key)
}

func (p *Project) validateFrames() []error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if len(p.Frames) == 0 {
		add("project has no frames")
	}
	seen := map[string]bool{}
	for i, f := range p.Frames {
		if f.Name == "" {
			add("frame at index %d has no name", i)
		} else if seen[f.Name] {
			add("frame name %s is used more than once", f.Name)
		}
		seen[f.Name] = true

		if len(f.Rows) != p.Frame.Height {
			add("frame %s has %d rows, expected %d", f.Name, len(f.Rows), p.Frame.Height)
		}
		for y, row := range f.Rows {
			// Count characters, not bytes, so a stray "é" isn't counted twice.
			if n := utf8.RuneCountInString(row); n != p.Frame.Width {
				add("frame %s row %d has %d characters, expected %d", f.Name, y, n, p.Frame.Width)
			}
			// Report each unknown character once per row, where it first appears.
			reported := map[rune]bool{}
			for x, ch := range []rune(row) {
				if _, ok := p.Legend[string(ch)]; ok || ch == Transparent || reported[ch] {
					continue
				}
				reported[ch] = true
				add("frame %s row %d column %d uses %q, which is not in the legend", f.Name, y, x, ch)
			}
		}
	}
	return errs
}

// validateAnimations checks that every referenced frame exists. FPS and loop
// are only hints, so any value is accepted.
func (p *Project) validateAnimations() []error {
	exists := map[string]bool{}
	for _, f := range p.Frames {
		exists[f.Name] = true
	}
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(p.Animations)) {
		frames := p.Animations[name].Frames
		if len(frames) == 0 {
			errs = append(errs, fmt.Errorf("animation %s has no frames", name))
		}
		for _, frame := range frames {
			if !exists[frame] {
				errs = append(errs, fmt.Errorf("animation %s uses frame %q, which does not exist", name, frame))
			}
		}
	}
	return errs
}

// Colours returns the legend as a lookup from row character to colour. The
// project must already be valid. "." is always present and fully transparent.
func (p *Project) Colours() map[rune]color.NRGBA {
	colours := map[rune]color.NRGBA{Transparent: {}}
	for key, value := range p.Legend {
		if value == nil {
			continue
		}
		ch, _ := utf8.DecodeRuneInString(key)
		colours[ch], _ = parseHex(*value) // checked by Validate
	}
	return colours
}

// parseHex parses "#rrggbb" into a solid colour.
func parseHex(s string) (color.NRGBA, error) {
	if len(s) == 7 && s[0] == '#' {
		if b, err := hex.DecodeString(s[1:]); err == nil {
			return color.NRGBA{R: b[0], G: b[1], B: b[2], A: 255}, nil
		}
	}
	return color.NRGBA{}, fmt.Errorf("colour %q is not in the form #rrggbb", s)
}
