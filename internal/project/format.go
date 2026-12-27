package project

import (
	_ "embed"
	"fmt"
)

// formatExample is a real project file, so a test can check that it loads.
//
//go:embed format_example.json
var formatExample string

// FormatHelp describes the project file for someone who has never seen one. The
// limits come from the constants that Validate uses, so the two can't disagree.
func FormatHelp() string {
	return fmt.Sprintf(`A motes project is a JSON file. The pixels are rows of text, with one character
per pixel. This is a complete example:

%s
Rules:
  format      always %q
  version     always %d
  name        letters a-z and A-Z, digits, "_" and "-"; names the output files
  kind        %q or %q
  frame       size of every frame; width and height are each %d to %d
  legend      the colour for each character, written "#rrggbb"; up to %d colours
              %q is always transparent, and is the only one that can be null
              keys are one printable ASCII character, but not a space, a double
              quote or a backslash; upper and lower case are different
  frames      at least one, with unique names; each has exactly "height" rows
              of exactly "width" characters
  animations  optional; frame names in playing order; fps and loop are hints,
              and fps sets the speed of a GIF preview
  regions     optional; named rectangles, listed by frame; saved by "motes build"

Unknown fields are errors. Rows and columns in messages count from 0, starting
at the top left.
`,
		formatExample, Format, Version, KindSprite, KindTileset,
		MinSize, MaxSize, MaxColours, string(Transparent))
}
