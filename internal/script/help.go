package script

import (
	"fmt"

	"motes/internal/project"
)

// animationExample is shown in the help. A test checks that it runs.
const animationExample = `new sprite slime 8x8
palette k=#1a1c2c g=#38b764

frame idle_0
rect 1 3 6 5 g
rect 1 3 6 5 k outline
region eyes 2 4 4 2
set 2 4 k
set 5 4 k

frame idle_1 copy idle_0         # copies the pixels and the regions
shift 0 1 eyes                   # move only the eyes down

animation idle idle_0 idle_1 fps=4 loop
`

// Help describes the script format for someone who has never seen it.
func Help() string {
	return fmt.Sprintf(`A motes script is a text recipe that builds a project:

  motes build hero.motes -o out

It writes out/NAME.json and out/NAME.png, where NAME comes from the "new" line,
replacing any already there. Edit the script, not the JSON it builds.

Write one operation per line, with words separated by spaces. A "#" at the start
of a word starts a comment.

Operations (words in capitals are yours to fill in, [ ] marks an optional one):

  new sprite|tileset NAME WxH
      Starts the project. Must be the first operation, and appear only once.
      NAME uses letters, digits, "_" and "-". Width and height are %d to %d.
  palette CHAR=#rrggbb ...
      Adds colours to the legend, up to %d. CHAR is one printable ASCII
      character, but not a space, a double quote, a backslash or ".". Don't use
      "#": it can't be written as a colour, since it starts a comment. A
      character can't be given a second, different colour.
  %s
      Starts a new blank frame, or a copy of an earlier one with its regions.
      The drawing operations below act on this frame.
  set X Y COLOUR
      Sets one pixel.
  rect X Y W H COLOUR [fill|outline]
      Draws a rectangle, filled unless you say outline.
  circle CX CY R COLOUR [fill|outline]
      Draws a circle of radius R around the pixel CX,CY, filled unless you say
      outline. It is 2R+1 pixels across, so R=1 gives a 3x3 square.
  ellipse X Y W H COLOUR [fill|outline]
      Draws the ellipse that fits in a rectangle, given as for rect. Use it,
      with W equal to H, for a circle an even number of pixels across.
  line X0 Y0 X1 Y1 COLOUR
      Draws a line, including both ends.
  %s
      Draws a curve from X0,Y0 to X1,Y1, one pixel wide. It bends towards the
      control point CX,CY without reaching it; give a second one for an S shape
      or a fuller bend. Control points may be outside the frame.
  fill X Y COLOUR
      Flood fills from X,Y through touching pixels (not diagonals) of the same
      colour.
  outline COLOUR
      Draws a one pixel border around the shape: every transparent pixel that
      touches a coloured one up, down, left or right. Holes get a border inside
      them. Where the shape meets the frame edge there is no room for one.
  recolour FROM TO [REGION]
      Changes every pixel of colour FROM to colour TO, in the whole frame or in
      one region. Either may be ".". The legend is not changed.
  region NAME X Y W H
      Names a rectangle of this frame. It is saved in the project. Reusing a
      name in the same frame replaces it.
  %s
      Copies a saved region, or any rectangle, of this frame to the clipboard.
      The second form saves no region.
  paste X Y [flip-h|flip-v|rotate-90]
      Pastes the clipboard with its top left corner at X,Y. Transparent pixels
      leave what is underneath. "rotate-90" turns it clockwise first, so a W by
      H clipboard covers H by W pixels.
  shift DX DY [REGION]
      Moves the whole frame, or only one region, leaving transparency behind.
      Regions that are moved keep up with their pixels.
  %s
      Names a list of frames in playing order. The frames must already exist.
      fps defaults to %d, and without "loop" the animation doesn't loop.

Rules:
  A COLOUR is a character from an earlier "palette" line, or "." for
  transparent. There are no inline hex colours.
  Coordinates start at 0,0 in the top left corner. W and H are width and height.
  "set", "rect", "circle", "ellipse", "line", "fill", "region" and
  "copy X Y W H" must stay inside the frame, as must every pixel of a
  "bezier". "paste" and "shift" may go past the edge; what is outside is lost.
  A script needs at least one "frame". Frames keep the order they are declared.
  The clipboard lasts for the whole script, across frames.
  The script stops at the first mistake, gives its line number and writes
  nothing.

Example: a symmetric sprite, made by drawing one half and mirroring it.

%s
Example: regions and an animation.

%s`,
		project.MinSize, project.MaxSize, project.MaxColours,
		frameUsage, bezierUsage, copyUsage, animationUsage, defaultFPS,
		SymmetricExample, animationExample)
}
