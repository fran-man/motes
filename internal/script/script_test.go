package script

import (
	"slices"
	"strings"
	"testing"

	"motes/internal/project"
)

const header = "new sprite t 8x8\npalette k=#000000 r=#ff0000\nframe a\n"

var blank = strings.Repeat("........\n", 8)

// rows runs a script and returns the rows of its last frame.
func rows(t *testing.T, body string) []string {
	t.Helper()
	p, err := Run([]byte(header + body))
	if err != nil {
		t.Fatal(err)
	}
	return p.Frames[len(p.Frames)-1].Rows
}

// top pads the given rows with blank ones to make a whole 8x8 frame.
func top(given ...string) []string {
	for len(given) < 8 {
		given = append(given, "........")
	}
	return given
}

func TestOps(t *testing.T) {
	const shape = "set 0 0 k\nset 1 0 r\nset 0 1 r\nregion c 0 0 2 2\n"
	tests := []struct {
		name, body string
		want       []string
	}{
		{"blank frame", "", strings.Fields(blank)},
		{"comments and CRLF", "# c\r\n\r\nset 0 0 k # c\r\n", top("k.......")},
		{"erase with .", "rect 0 0 2 1 k\nset 0 0 .", top(".k......")},
		{"paste flip-h", shape + "frame b\nframe c copy a\ncopy c\nframe d\npaste 3 0 flip-h", top("...rk...", "....r...")},
		{"paste flip-v", shape + "copy c\nframe b\npaste 3 0 flip-v", top("...r....", "...kr...")},
		{"paste rotate-90", shape + "set 2 0 k\ncopy 0 0 3 2\nframe b\npaste 3 0 rotate-90", top("...rk...", "....r...", "....k...")},
		{"paste leaves the clipboard unrotated", shape + "copy c\nframe b\npaste 0 0 rotate-90\npaste 3 0", top("rk.kr...", ".r.r....")},
		{"paste keeps what is under transparency", shape + "copy c\nframe b\nrect 0 0 8 8 k\npaste 0 0",
			append([]string{"krkkkkkk", "rkkkkkkk"}, slices.Repeat([]string{"kkkkkkkk"}, 6)...)},
		{"copy a rectangle", shape + "copy 0 0 2 2\nframe b\npaste 3 0", top("...kr...", "...r....")},
		{"paste off the edge", shape + "copy c\nframe b\npaste -1 0\npaste 7 7", append(top("r.......")[:7], ".......k")},
		{"shift all", shape + "shift 2 1", top("........", "..kr....", "..r.....")},
		{"shift off the frame", shape + "shift -1 0", top("r.......")},
		{"shift huge", shape + "shift 9223372036854775807 0", top()},
		{"shift region only", shape + "set 7 7 k\nshift 1 0 c", append(top(".kr.....", ".r......")[:7], ".......k")},
		{"region moves with shift", shape + "shift 2 0 c\ncopy c\nframe b\npaste 0 0", top("kr......", "r.......")},
		{"copied frame keeps regions", shape + "frame b copy a\ncopy c\nframe d\npaste 0 0", top("kr......", "r.......")},
		{"copy is independent", "frame b copy a\nset 0 0 k\nframe c copy a", top()},
		{"outline", "set 1 1 r\noutline k", top(".k......", "krk.....", ".k......")},
		{"recolour", "set 0 0 k\nset 4 0 k\nset 1 0 r\nrecolour k r", top("rr..r...")},
		{"recolour a region", "set 0 0 k\nset 4 0 k\nregion c 0 0 2 1\nrecolour k r c", top("r...k...")},
		{"recolour to and from .", "set 0 0 k\nrecolour . r\nrecolour k .", append([]string{".rrrrrrr"}, slices.Repeat([]string{"rrrrrrrr"}, 7)...)},
		{"circle", "circle 2 2 2 k", top(".kkk....", "kkkkk...", "kkkkk...", "kkkkk...", ".kkk....")},
		{"circle outline", "circle 5 2 2 k outline", top("....kkk.", "...k...k", "...k...k", "...k...k", "....kkk.")},
		{"circle of radius 0", "circle 7 0 0 k", top(".......k")},
		{"ellipse", "ellipse 1 1 6 3 k", top("........", "..kkkk..", ".kkkkkk.", "..kkkk..")},
		{"ellipse outline", "ellipse 0 0 6 3 k outline", top(".kkkk...", "k....k..", ".kkkk...")},
		{"ellipse an even size across", "ellipse 0 0 4 4 k", top(".kk.....", "kkkk....", "kkkk....", ".kk.....")},
		{"ellipse one pixel wide", "ellipse 0 0 1 3 k", top("k.......", "k.......", "k.......")},
		{"bezier", "bezier 0 3 3 -1 6 3 k", top("........", "..kkk...", ".k...k..", "k.....k.")},
		{"cubic bezier", "bezier 0 3 0 0 7 0 7 3 k", top("........", ".kkkkkk.", "k......k", "k......k")},
		{"equals as a key", "palette ==#ffffff\nset 0 0 =", top("=.......")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rows(t, tt.body); !slices.Equal(got, tt.want) {
				t.Errorf("got %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestProject(t *testing.T) {
	p, err := Run([]byte("new tileset g 8x8\nframe a\nframe loop\nregion c 6 6 2 2\nshift 1 1\nanimation x a loop a fps=2.5\nanimation y a\n"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != project.KindTileset {
		t.Errorf("kind is %q", p.Kind)
	}
	x, y := p.Animations["x"], p.Animations["y"]
	if !slices.Equal(x.Frames, []string{"a", "loop", "a"}) || x.FPS != 2.5 || x.Loop || y.FPS != 8 || y.Loop {
		t.Errorf("animations are %+v and %+v", x, y)
	}
	// Shifting trims a region that ends up partly off the frame.
	if got, want := p.Regions["loop"]["c"], (project.Region{X: 7, Y: 7, W: 1, H: 1}); got != want {
		t.Errorf("region is %+v, want %+v", got, want)
	}
}

func TestCopyRectangleSavesNoRegion(t *testing.T) {
	p, err := Run([]byte(header + "copy 0 0 2 2\npaste 4 4"))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Regions) != 0 {
		t.Errorf("regions are %+v, want none", p.Regions)
	}
}

func TestSymmetricExample(t *testing.T) {
	p, err := Run([]byte(SymmetricExample))
	if err != nil {
		t.Fatal(err)
	}
	for y, row := range p.Frames[0].Rows {
		mirrored := []byte(row)
		slices.Reverse(mirrored)
		if row != string(mirrored) {
			t.Errorf("row %d is not symmetric: %q", y, row)
		}
	}
	if len(p.Regions) != 0 {
		t.Errorf("regions are %+v, want none", p.Regions)
	}
}

func TestErrors(t *testing.T) {
	// The first line after the header is line 4.
	tests := []struct{ body, want string }{
		{"blob", `line 4: unknown operation "blob"`},
		{"\n# c\nset 0 0", "line 6: set: wrong number of arguments, expected: set X Y COLOUR"},
		{"new sprite u 8x8", "line 4: new: a script can only have one new line"},
		{"set 8 0 k", "line 4: set: 8,0 is outside the 8x8 frame"},
		{"set a 0 k", `line 4: set: "a" is not a whole number`},
		{"set 0 0 z", `line 4: set: colour "z" is not in the legend`},
		{"rect 4 0 5 1 k", "does not fit in the 8x8 frame"},
		{"rect 1 0 9223372036854775807 1 k", "does not fit"},
		{"rect 0 0 0 1 k", "at least 1"},
		{"rect 0 0 1 1 k solid", `"solid" should be fill or outline`},
		{"line 0 0 0 8 k", "line 4: line: 0,8 is outside"},
		{"fill 0 -1 k", "line 4: fill: 0,-1 is outside"},
		{"outline .", `line 4: outline: an outline needs a colour, not "."`},
		{"outline z", `line 4: outline: colour "z" is not in the legend`},
		{"recolour k z", `line 4: recolour: colour "z" is not in the legend`},
		{"recolour z k", `line 4: recolour: colour "z" is not in the legend`},
		{"recolour k r nope", "line 4: recolour: no region named"},
		{"circle 1 4 2 k", "line 4: circle: a circle of radius 2 at 1,4 does not fit in the 8x8 frame"},
		{"circle 4 6 2 k", "does not fit"},
		{"circle 4 4 9223372036854775807 k", "does not fit"},
		{"circle 8 4 1 k", "line 4: circle: 8,4 is outside"},
		{"circle 4 4 -1 k", "radius is -1, expected 0 or more"},
		{"circle 4 4 1 k solid", `"solid" should be fill or outline`},
		{"ellipse 4 0 5 1 k", "line 4: ellipse: a 5x1 rectangle at 4,0 does not fit"},
		{"ellipse 0 0 0 1 k", "at least 1"},
		{"ellipse 0 0 2 2 k solid", `"solid" should be fill or outline`},
		{"bezier 0 0 1 1 2 2 3 k", "expected: bezier X0 Y0 CX CY [CX2 CY2] X1 Y1 COLOUR"},
		{"bezier 0 0 1 1 k", "wrong number of arguments"},
		{"bezier 0 0 a 1 2 2 k", `"a" is not a whole number`},
		{"bezier 0 0 4 -9 7 0 k", "line 4: bezier: the curve leaves the 8x8 frame at"},
		{"bezier 0 0 4 4 8 0 k", "the curve leaves the 8x8 frame"},
		{"bezier 0 0 9223372036854775807 0 7 0 k", "too far away"},
		{"bezier 0 0 4 4 7 0 z", `colour "z" is not in the legend`},
		{"region x 0 0 9 9", "line 4: region: a 9x9 rectangle"},
		{"copy head", `line 4: copy: no region named "head", frame a has none`},
		{"region h 0 0 1 1\nframe b\ncopy h", "line 6: copy: no region named"},
		{"copy 0 0", "line 4: copy: expected: copy REGION | copy X Y W H"},
		{"copy 0 0 8", "expected: copy REGION | copy X Y W H"},
		{"copy 4 0 5 1", "line 4: copy: a 5x1 rectangle at 4,0 does not fit"},
		{"copy", "wrong number of arguments, expected: copy REGION | copy X Y W H"},
		{"shift 0 1 nope", "line 4: shift: no region named"},
		{"paste 0 0", "line 4: paste: nothing has been copied yet"},
		{"region h 0 0 1 1\ncopy h\npaste 0 0 flip", `"flip" should be flip-h, flip-v or rotate-90`},
		{"frame a", "line 4: frame: frame a already exists"},
		{"frame b copy z", `line 4: frame: no frame named "z" (frames so far: a)`},
		{"frame b like a", "line 4: frame: expected: frame NAME [copy OTHER]"},
		{"palette k=#111111", `line 4: palette: "k" is already #000000`},
		{"palette .=#111111", "always transparent"},
		{"palette g=green", `colour "green" is not in the form #rrggbb`},
		{"palette gg", "not in the form CHAR=#rrggbb"},
		{`palette "=#111111`, "legend key"},
		{"animation i b", `line 4: animation: no frame named "b"`},
		{"animation i fps=2", "has no frames"},
		{"animation i a fps=0", "needs a number above 0"},
		{"animation i a fps=NaN", "needs a number above 0"},
		{"animation i a\nanimation i a", "line 5: animation: animation i already exists"},
	}
	for _, tt := range tests {
		_, err := Run([]byte(header + tt.body))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want %q", tt.body, err, tt.want)
		}
	}

	whole := []struct{ source, want string }{
		{"", "script is empty"},
		{"new sprite t 8x8", "script has no frames"},
		{"frame a", `line 1: the script must start with "new"`},
		{"new sprite t 8x8\nset 0 0 .", "line 2: set: there is no frame yet"},
		{"new map t 8x8", `line 1: new: cannot create "map"`},
		{"new sprite t 8", "line 1: new: size"},
		{"new sprite t 4x4", "line 1: new: frame size is 4x4"},
	}
	for _, tt := range whole {
		_, err := Run([]byte(tt.source))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want %q", tt.source, err, tt.want)
		}
	}
}
