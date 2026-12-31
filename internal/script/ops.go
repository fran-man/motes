package script

import (
	"errors"
	"fmt"
	"image"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"motes/internal/project"
	"motes/internal/raster"
)

const (
	// defaultFPS is used by "animation" lines that don't give one.
	defaultFPS = 8

	transparent = byte(project.Transparent)

	// These usages are constants because their ops quote them too.
	frameUsage     = "frame NAME [copy OTHER]"
	animationUsage = "animation NAME FRAME ... [fps=N] [loop]"
	copyUsage      = "copy REGION | copy X Y W H"
	bezierUsage    = "bezier X0 Y0 CX CY [CX2 CY2] X1 Y1 COLOUR"
)

func opNew(s *state, args []string) error {
	if s.project != nil {
		return errors.New("a script can only have one new line")
	}
	kind, name := args[0], args[1]
	if kind != project.KindSprite && kind != project.KindTileset {
		return fmt.Errorf("cannot create %q, expected %q or %q", kind, project.KindSprite, project.KindTileset)
	}
	w, h, _ := strings.Cut(args[2], "x")
	size, err := ints(w, h)
	if err != nil {
		return fmt.Errorf("size %q is not in the form WxH, for example 16x16", args[2])
	}
	p, err := project.New(kind, name, size[0], size[1])
	if err != nil {
		return err
	}
	p.Frames = nil // the script names its own frames
	s.project = p
	return nil
}

func opPalette(s *state, args []string) error {
	for _, arg := range args {
		key, value, ok := cutEntry(arg)
		if !ok {
			return fmt.Errorf("%q is not in the form CHAR=#rrggbb", arg)
		}
		if key == string(project.Transparent) {
			return fmt.Errorf("%q is always transparent and can't be given a colour", key)
		}
		if err := project.CheckColour(key, value); err != nil {
			return err
		}
		// Pixels store the character, so changing a colour would silently
		// repaint everything already drawn with it.
		if old := s.project.Legend[key]; old != nil && !strings.EqualFold(*old, value) {
			return fmt.Errorf("%q is already %s, use another character for %s", key, *old, value)
		}
		s.project.Legend[key] = &value
	}
	return nil
}

// cutEntry splits "k=#1a1c2c" into "k" and "#1a1c2c". The key is the first
// character, so that "=" can itself be a key.
func cutEntry(s string) (key, value string, ok bool) {
	if len(s) < 3 || s[1] != '=' {
		return "", "", false
	}
	return s[:1], s[2:], true
}

// colour checks that a colour argument is "." or a character in the legend.
func (s *state) colour(arg string) (byte, error) {
	if _, ok := s.project.Legend[arg]; ok {
		return arg[0], nil
	}
	keys := slices.Sorted(maps.Keys(s.project.Legend))
	return 0, fmt.Errorf("colour %q is not in the legend (%s), add it with palette", arg, strings.Join(keys, " "))
}

func opFrame(s *state, args []string) error {
	name := args[0]
	if _, err := s.findFrame(name); err == nil {
		return fmt.Errorf("frame %s already exists", name)
	}
	f := &frame{name: name}
	switch {
	case len(args) == 1:
		f.grid = raster.New(s.project.Frame.Width, s.project.Frame.Height, transparent)
	case len(args) == 3 && args[1] == "copy":
		from, err := s.findFrame(args[2])
		if err != nil {
			return err
		}
		f.grid = from.grid.Clone()
		if regions := s.project.Regions[from.name]; regions != nil {
			s.project.Regions[name] = maps.Clone(regions)
		}
	default:
		return errors.New("expected: " + frameUsage)
	}
	s.frames = append(s.frames, f)
	s.current = f
	return nil
}

// point parses a pixel position, which must be inside the frame.
func (s *state) point(x, y string) (image.Point, error) {
	n, err := ints(x, y)
	if err != nil {
		return image.Point{}, err
	}
	p := image.Pt(n[0], n[1])
	if b := s.current.grid.Bounds(); !p.In(b) {
		return p, fmt.Errorf("%d,%d is outside the %dx%d frame", p.X, p.Y, b.Dx(), b.Dy())
	}
	return p, nil
}

// rect parses X Y W H, which must lie entirely inside the frame.
func (s *state) rect(args []string) (image.Rectangle, error) {
	n, err := ints(args...)
	if err != nil {
		return image.Rectangle{}, err
	}
	x, y, w, h := n[0], n[1], n[2], n[3]
	b := s.current.grid.Bounds()
	if w < 1 || h < 1 {
		return image.Rectangle{}, fmt.Errorf("size is %dx%d, expected each side to be at least 1", w, h)
	}
	// Subtract rather than add, so that huge numbers can't overflow.
	if x < 0 || y < 0 || w > b.Dx()-x || h > b.Dy()-y {
		return image.Rectangle{}, fmt.Errorf("a %dx%d rectangle at %d,%d does not fit in the %dx%d frame", w, h, x, y, b.Dx(), b.Dy())
	}
	return image.Rect(x, y, x+w, y+h), nil
}

func opSet(s *state, args []string) error {
	p, err := s.point(args[0], args[1])
	if err != nil {
		return err
	}
	c, err := s.colour(args[2])
	if err != nil {
		return err
	}
	s.current.grid.Set(p.X, p.Y, c)
	return nil
}

func opRect(s *state, args []string) error {
	r, err := s.rect(args[:4])
	if err != nil {
		return err
	}
	c, err := s.colour(args[4])
	if err != nil {
		return err
	}
	filled, err := filledOption(args[5:])
	if err != nil {
		return err
	}
	s.current.grid.Rect(r, c, filled)
	return nil
}

// filledOption reads the optional last argument of a shape, which is solid
// unless it says "outline".
func filledOption(args []string) (bool, error) {
	if len(args) == 0 || args[0] == "fill" {
		return true, nil
	}
	if args[0] == "outline" {
		return false, nil
	}
	return false, fmt.Errorf("%q should be fill or outline", args[0])
}

func opCircle(s *state, args []string) error {
	centre, err := s.point(args[0], args[1])
	if err != nil {
		return err
	}
	n, err := ints(args[2])
	if err != nil {
		return err
	}
	radius := n[0]
	if radius < 0 {
		return fmt.Errorf("radius is %d, expected 0 or more", radius)
	}
	// Subtract rather than add, so that a huge radius can't overflow.
	b := s.current.grid.Bounds()
	if radius > centre.X || radius > centre.Y || radius >= b.Dx()-centre.X || radius >= b.Dy()-centre.Y {
		return fmt.Errorf("a circle of radius %d at %d,%d does not fit in the %dx%d frame", radius, centre.X, centre.Y, b.Dx(), b.Dy())
	}
	c, err := s.colour(args[3])
	if err != nil {
		return err
	}
	filled, err := filledOption(args[4:])
	if err != nil {
		return err
	}
	box := image.Rectangle{Min: centre, Max: centre.Add(image.Pt(1, 1))}.Inset(-radius)
	s.current.grid.Ellipse(box, c, filled)
	return nil
}

func opEllipse(s *state, args []string) error {
	r, err := s.rect(args[:4])
	if err != nil {
		return err
	}
	c, err := s.colour(args[4])
	if err != nil {
		return err
	}
	filled, err := filledOption(args[5:])
	if err != nil {
		return err
	}
	s.current.grid.Ellipse(r, c, filled)
	return nil
}

func opLine(s *state, args []string) error {
	from, err := s.point(args[0], args[1])
	if err != nil {
		return err
	}
	to, err := s.point(args[2], args[3])
	if err != nil {
		return err
	}
	c, err := s.colour(args[4])
	if err != nil {
		return err
	}
	s.current.grid.Line(from, to, c)
	return nil
}

// maxControl is how far from 0,0 a bezier control point may be, either way.
const maxControl = 4 * project.MaxSize

// opBezier draws a curve. Control points may be outside the frame, since they
// aren't drawn, but every pixel of the curve must be inside.
func opBezier(s *state, args []string) error {
	last := len(args) - 1 // the colour
	if last%2 != 0 {
		return errors.New("expected: " + bezierUsage)
	}
	n, err := ints(args[:last]...)
	if err != nil {
		return err
	}
	control := make([]image.Point, last/2)
	for i := range control {
		p := image.Pt(n[2*i], n[2*i+1])
		if p.X < -maxControl || p.X > maxControl || p.Y < -maxControl || p.Y > maxControl {
			return fmt.Errorf("%d,%d is too far away, a point can be at most %d from 0,0", p.X, p.Y, maxControl)
		}
		control[i] = p
	}
	c, err := s.colour(args[last])
	if err != nil {
		return err
	}
	path := raster.Curve(control)
	b := s.current.grid.Bounds()
	for _, p := range path {
		if !p.In(b) {
			return fmt.Errorf("the curve leaves the %dx%d frame at %d,%d", b.Dx(), b.Dy(), p.X, p.Y)
		}
	}
	for _, p := range path {
		s.current.grid.Set(p.X, p.Y, c)
	}
	return nil
}

func opFill(s *state, args []string) error {
	p, err := s.point(args[0], args[1])
	if err != nil {
		return err
	}
	c, err := s.colour(args[2])
	if err != nil {
		return err
	}
	s.current.grid.Fill(p.X, p.Y, c)
	return nil
}

func opOutline(s *state, args []string) error {
	c, err := s.colour(args[0])
	if err != nil {
		return err
	}
	if c == transparent {
		return errors.New(`an outline needs a colour, not "."`)
	}
	s.current.grid.Outline(transparent, c)
	return nil
}

func opRecolour(s *state, args []string) error {
	from, err := s.colour(args[0])
	if err != nil {
		return err
	}
	to, err := s.colour(args[1])
	if err != nil {
		return err
	}
	area := s.current.grid.Bounds()
	if len(args) == 3 {
		if area, err = s.region(args[2]); err != nil {
			return err
		}
	}
	s.current.grid.Replace(area, from, to)
	return nil
}

func opRegion(s *state, args []string) error {
	r, err := s.rect(args[1:])
	if err != nil {
		return err
	}
	s.setRegion(args[0], r)
	return nil
}

// setRegion records a region of the current frame, replacing any with the same
// name.
func (s *state) setRegion(name string, r image.Rectangle) {
	all := s.project.Regions
	if all[s.current.name] == nil {
		all[s.current.name] = map[string]project.Region{}
	}
	all[s.current.name][name] = project.Region{X: r.Min.X, Y: r.Min.Y, W: r.Dx(), H: r.Dy()}
}

// region finds a region of the current frame.
func (s *state) region(name string) (image.Rectangle, error) {
	regions := s.project.Regions[s.current.name]
	if r, ok := regions[name]; ok {
		return image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), nil
	}
	if len(regions) == 0 {
		return image.Rectangle{}, fmt.Errorf("no region named %q, frame %s has none", name, s.current.name)
	}
	names := slices.Sorted(maps.Keys(regions))
	return image.Rectangle{}, fmt.Errorf("no region named %q in frame %s (regions: %s)", name, s.current.name, strings.Join(names, ", "))
}

// cut returns a copy of the pixels in r, which must be inside the grid.
func cut(g raster.Grid, r image.Rectangle) raster.Grid {
	out := make(raster.Grid, r.Dy())
	for y := range out {
		out[y] = slices.Clone(g[r.Min.Y+y][r.Min.X:r.Max.X])
	}
	return out
}

// stamp draws src onto g with its top left corner at "at". Transparent pixels
// leave what is underneath, and anything outside g is dropped.
func stamp(g, src raster.Grid, at image.Point) {
	for y, row := range src {
		for x, c := range row {
			if c != transparent {
				g.Set(at.X+x, at.Y+y, c)
			}
		}
	}
}

// rotate returns g turned 90 degrees clockwise, so its width and height swap.
// g must not be empty.
func rotate(g raster.Grid) raster.Grid {
	out := make(raster.Grid, len(g[0]))
	for y := range out {
		out[y] = make([]byte, len(g))
		for x := range out[y] {
			out[y][x] = g[len(g)-1-x][y]
		}
	}
	return out
}

// opCopy takes a saved region by name, or a raw rectangle that saves nothing.
func opCopy(s *state, args []string) error {
	var r image.Rectangle
	var err error
	switch len(args) {
	case 1:
		r, err = s.region(args[0])
	case 4:
		r, err = s.rect(args)
	default:
		return errors.New("expected: " + copyUsage)
	}
	if err != nil {
		return err
	}
	s.clipboard = cut(s.current.grid, r)
	return nil
}

// offset parses two numbers that may be negative or beyond the frame. They are
// limited to a little more than the largest frame, which changes nothing
// visible and keeps later sums from overflowing.
func offset(x, y string) (image.Point, error) {
	n, err := ints(x, y)
	if err != nil {
		return image.Point{}, err
	}
	limit := func(v int) int { return min(max(v, -2*project.MaxSize), 2*project.MaxSize) }
	return image.Pt(limit(n[0]), limit(n[1])), nil
}

func opPaste(s *state, args []string) error {
	at, err := offset(args[0], args[1])
	if err != nil {
		return err
	}
	if s.clipboard == nil {
		return errors.New("nothing has been copied yet")
	}
	// Transform a copy, so the clipboard can be pasted again as it was.
	src := s.clipboard.Clone()
	if len(args) == 3 {
		switch args[2] {
		case "flip-h":
			for _, row := range src {
				slices.Reverse(row)
			}
		case "flip-v":
			slices.Reverse(src)
		case "rotate-90":
			src = rotate(src)
		default:
			return fmt.Errorf("%q should be flip-h, flip-v or rotate-90", args[2])
		}
	}
	stamp(s.current.grid, src, at)
	return nil
}

// opShift moves a region, or the whole frame. The space left behind becomes
// transparent and pixels pushed off the frame are lost. Region rectangles move
// with their pixels, so that a later copy still finds them.
func opShift(s *state, args []string) error {
	d, err := offset(args[0], args[1])
	if err != nil {
		return err
	}
	g := s.current.grid
	area := g.Bounds()
	var moving []string // the regions that move
	if len(args) == 3 {
		if area, err = s.region(args[2]); err != nil {
			return err
		}
		moving = []string{args[2]}
	} else {
		moving = slices.Collect(maps.Keys(s.project.Regions[s.current.name]))
	}

	pixels := cut(g, area)
	g.Rect(area, transparent, true)
	stamp(g, pixels, area.Min.Add(d))

	for _, name := range moving {
		r, err := s.region(name)
		if err != nil {
			return err
		}
		// A region that ends up partly off the frame is trimmed to fit, and one
		// that leaves it altogether is forgotten.
		if r = r.Add(d).Intersect(g.Bounds()); r.Empty() {
			delete(s.project.Regions[s.current.name], name)
		} else {
			s.setRegion(name, r)
		}
	}
	if len(s.project.Regions[s.current.name]) == 0 {
		delete(s.project.Regions, s.current.name)
	}
	return nil
}

func opAnimation(s *state, args []string) error {
	name, rest := args[0], args[1:]
	if _, ok := s.project.Animations[name]; ok {
		return fmt.Errorf("animation %s already exists", name)
	}
	a := project.Animation{FPS: defaultFPS}

	// The options come after the frame names, so take them off the end.
	for len(rest) > 0 {
		last := rest[len(rest)-1]
		if value, ok := strings.CutPrefix(last, "fps="); ok {
			fps, err := strconv.ParseFloat(value, 64)
			if err != nil || !(fps > 0) || math.IsInf(fps, 1) {
				return fmt.Errorf("%q needs a number above 0", last)
			}
			a.FPS = fps
		} else if last == "loop" {
			a.Loop = true
		} else {
			break
		}
		rest = rest[:len(rest)-1]
	}
	if len(rest) == 0 {
		return fmt.Errorf("animation %s has no frames, expected: %s", name, animationUsage)
	}
	for _, frameName := range rest {
		if _, err := s.findFrame(frameName); err != nil {
			return err
		}
		a.Frames = append(a.Frames, frameName)
	}
	s.project.Animations[name] = a
	return nil
}
