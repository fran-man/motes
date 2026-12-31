package main

// The longer text for each command, shown by "motes help COMMAND" and
// "motes COMMAND -h" below the command's usage line.

const newHelp = `Creates a project file with one blank frame, "frame_0". Use it to draw by
editing the JSON rows; "motes help format" explains them.

  NAME    letters, digits, "_" and "-"; names the output files
  WxH     frame size, such as 16x16; each side is 8 to 128
  -o      project file to create; its folder must exist

It never overwrites an existing file.
`

const buildHelp = `Runs a script and writes NAME.json and NAME.png into DIR, where NAME comes from
the script's "new" line. "motes help script" explains scripts.

  -o      output folder, created if missing

Existing files of those names are replaced, so hand edits to a built project are
lost on the next build. If the script has a mistake, nothing is written.
`

const renderHelp = `Writes NAME.png, the sprite sheet, from a project file. The project is not
changed. Frames are packed in project order, left to right and top to bottom,
with no padding.

  -o         output folder, created if missing
  --columns  frames per sheet row (default 8)
`

const previewHelp = `Writes an enlarged picture to look at.

  -o           file to write, replacing any there
  --scale      output pixels per sprite pixel (default 8)
  --grid       faint lines between pixels, strong lines between frames; needs a
               scale of 2 or more
  --frame      one frame instead of the whole sheet
  --animation  a looping GIF of one animation; FILE must end in .gif

The GIF's speed is the animation's "fps". Each output side is at most 8192
pixels.
`

const tileHelp = `Writes a PNG of one frame repeated in a grid, for checking that its edges join.
It works on sprites and tilesets.

  --frame   the frame to repeat
  -o        PNG file to write, replacing any there
  --repeat  copies across and down, as COLUMNSxROWS (default 3x3)
  --scale   output pixels per sprite pixel (default 8)
  --grid    faint lines between pixels, strong lines between tiles; off by
            default because lines hide seams; needs a scale of 2 or more

Each output side is at most 8192 pixels.
`

const showHelp = `Prints frames as text rows, with row and column numbers counted from 0, so you
can read pixels without a picture. Above the column digits, each ten is marked.

  --frame   one frame instead of all of them
`
