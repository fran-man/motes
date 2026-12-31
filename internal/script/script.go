// Package script runs a motes script (spec section 5): a text recipe, one
// operation per line, that builds a project.
package script

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"motes/internal/project"
	"motes/internal/raster"
)

// Error is a mistake on one line of a script.
type Error struct {
	Line int // counts from 1, as editors do
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

func (e *Error) Unwrap() error { return e.Err }

// op is one operation. args counts the arguments after its name; a max of -1
// means there is no limit.
type op struct {
	usage    string
	min, max int
	frame    bool // needs a current frame
	run      func(s *state, args []string) error
}

var ops = map[string]op{
	"new":       {"new sprite|tileset NAME WxH", 3, 3, false, opNew},
	"palette":   {"palette CHAR=#rrggbb ...", 1, -1, false, opPalette},
	"frame":     {frameUsage, 1, 3, false, opFrame},
	"set":       {"set X Y COLOUR", 3, 3, true, opSet},
	"rect":      {"rect X Y W H COLOUR [fill|outline]", 5, 6, true, opRect},
	"circle":    {"circle CX CY R COLOUR [fill|outline]", 4, 5, true, opCircle},
	"ellipse":   {"ellipse X Y W H COLOUR [fill|outline]", 5, 6, true, opEllipse},
	"line":      {"line X0 Y0 X1 Y1 COLOUR", 5, 5, true, opLine},
	"bezier":    {bezierUsage, 7, 9, true, opBezier},
	"fill":      {"fill X Y COLOUR", 3, 3, true, opFill},
	"outline":   {"outline COLOUR", 1, 1, true, opOutline},
	"recolour":  {"recolour FROM TO [REGION]", 2, 3, true, opRecolour},
	"region":    {"region NAME X Y W H", 5, 5, true, opRegion},
	"copy":      {copyUsage, 1, 4, true, opCopy},
	"paste":     {"paste X Y [flip-h|flip-v|rotate-90]", 2, 3, true, opPaste},
	"shift":     {"shift DX DY [REGION]", 2, 3, true, opShift},
	"animation": {animationUsage, 2, -1, false, opAnimation},
}

// frame is a frame still being drawn. Its regions live in the project.
type frame struct {
	name string
	grid raster.Grid
}

// state is everything a script has built up so far.
type state struct {
	project   *project.Project // nil until "new"
	frames    []*frame
	current   *frame      // the frame drawing ops apply to
	clipboard raster.Grid // nil until "copy"; lasts for the whole script
}

// Run carries out a script and returns the project it describes. It stops at
// the first mistake, since later lines depend on earlier ones.
func Run(source []byte) (*project.Project, error) {
	s := &state{}
	for i, line := range strings.Split(string(source), "\n") {
		fields := stripComment(strings.Fields(line))
		if len(fields) == 0 {
			continue
		}
		if err := s.do(fields[0], fields[1:]); err != nil {
			return nil, &Error{Line: i + 1, Err: err}
		}
	}
	if s.project == nil {
		return nil, errors.New("script is empty, it must start with: " + ops["new"].usage)
	}
	if len(s.frames) == 0 {
		return nil, errors.New("script has no frames, add one with: " + frameUsage)
	}
	for _, f := range s.frames {
		s.project.Frames = append(s.project.Frames, project.Frame{Name: f.name, Rows: f.grid.Rows()})
	}
	return s.project, s.project.Validate()
}

// stripComment drops a comment. It starts at a word beginning with "#", so the
// colour in "k=#1a1c2c" is not one.
func stripComment(fields []string) []string {
	for i, field := range fields {
		if strings.HasPrefix(field, "#") {
			return fields[:i]
		}
	}
	return fields
}

func (s *state) do(name string, args []string) error {
	o, ok := ops[name]
	if !ok {
		return fmt.Errorf("unknown operation %q", name)
	}
	if s.project == nil && name != "new" {
		return fmt.Errorf("the script must start with %q, not %q", "new", name)
	}
	if len(args) < o.min || (o.max >= 0 && len(args) > o.max) {
		return fmt.Errorf("%s: wrong number of arguments, expected: %s", name, o.usage)
	}
	if o.frame && s.current == nil {
		return fmt.Errorf("%s: there is no frame yet, add a %q line first", name, "frame NAME")
	}
	if err := o.run(s, args); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (s *state) findFrame(name string) (*frame, error) {
	names := make([]string, len(s.frames))
	for i, f := range s.frames {
		if f.name == name {
			return f, nil
		}
		names[i] = f.name
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no frame named %q, there are none yet", name)
	}
	return nil, fmt.Errorf("no frame named %q (frames so far: %s)", name, strings.Join(names, ", "))
}

// ints parses each argument as a whole number.
func ints(args ...string) ([]int, error) {
	out := make([]int, len(args))
	for i, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			return nil, fmt.Errorf("%q is not a whole number", a)
		}
		out[i] = n
	}
	return out, nil
}
