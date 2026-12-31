# Motes: Spec v0.2

A small, headless pixel art tool for AI agents. It makes sprites, animation frames and sprite sheets for 2D games. It has no GUI and no scripting API. It is a single Go binary that reads and writes plain text, so an agent can draw, check the result and iterate.

Inspired by Sculta (a headless 3D engine for agents) and by GIMP's XCF idea: an editable source file, separate from the exported output.

---

## 1. Goals

- Make pixel art sprites and animation frames without GIMP.
- Let an agent work in text: write a script, build it, preview it, adjust, repeat.
- Keep a source file (the project) that is editable and diffable in git.
- Export a generic output: a PNG sprite sheet, not tied to any game engine.
- Frame sizes from 8x8 to 128x128, with sheets of any number of frames.

## 2. Non-goals

- No GUI and no interactive editor.
- No engine-specific formats (no Godot `.tres`, no Unity). Godot can load the generic PNG.
- No colour depth beyond the legend cap of 90 colours per sprite (section 4).
- No layers, MCP server or tileset packing in phase 1 (see section 9).

---

## 3. Core concepts

| Concept | What it is |
|---|---|
| **Project** | A JSON file. The source of truth for pixels, frame names, animations, regions and legend. |
| **Script** | An optional text recipe of operations that builds a project. Kept if you want a record of how it was made. |
| **Sprite** | A project of kind `sprite`: a fixed frame size and any number of named frames. |
| **Tileset** | A project of kind `tileset`. Like a sprite, but its tiles are meant to repeat seamlessly. |
| **Frame** | One image of the project's fixed width and height, stored as text rows. |
| **Animation** | A named, ordered list of frames, with `fps` and `loop` hints. |
| **Legend** | A map from single characters to colours. Each project has its own legend. |
| **Region** | A named rectangle inside one frame ("head", "left-leg"), saved in the project (section 4). |

**Source of truth:** the project file holds the result. A script, if you use one, is the recipe that builds the project. `build` regenerates the project from its script, so for a script-built project, edit the script, not the JSON. A project made with `motes new`, or written by hand, has no script; its JSON is edited directly. The sheet PNG is output, rebuilt on demand.

---

## 4. Project file format

Plain JSON. Pixels are stored as rows of text, one character per pixel. An agent can read a sprite straight from the file, and git diffs show exactly which pixels changed.

```json
{
  "format": "motes-project",
  "version": 1,
  "name": "hero",
  "kind": "sprite",
  "frame": { "width": 16, "height": 16 },
  "legend": {
    ".": null,
    "k": "#1a1c2c",
    "s": "#f4b183",
    "r": "#b13e53"
  },
  "frames": [
    {
      "name": "idle_0",
      "rows": [
        "................",
        "....kkkkkk......",
        "...ksssssk......",
        "...ksksssk......",
        "...ksssssk......",
        "....kkkkkk......",
        "................",
        "................",
        "................",
        "................",
        "................",
        "................",
        "................",
        "................",
        "................",
        "................"
      ]
    }
  ],
  "animations": {
    "idle": { "frames": ["idle_0"], "fps": 6, "loop": true }
  },
  "regions": {
    "idle_0": { "head": { "x": 4, "y": 1, "w": 6, "h": 6 } }
  }
}
```

Rules:

- `format` is always `"motes-project"`. `version` is the format version (currently `1`), not the tool's version.
- A project with any other `version` is rejected; there are no migrations. The script is the source of truth, so the error says to rebuild from your script if possible.
- `rows` has exactly `frame.height` entries, each exactly `frame.width` characters. Anything else is an error.
- `.` means transparent and its legend value is `null`. A pixel is either fully transparent or one solid colour. There is no partial transparency.
- Every other character must appear in `legend` with a hex colour. Colours are free; nothing is restricted to a fixed palette.
- The legend has at most 90 entries in phase 1. Legend characters are `a-z`, `A-Z`, `0-9`, plus any printable ASCII symbol except a space, `"` and `\`. Going over the cap is a clear error.
- `name` is used for output filenames. It may use only letters, digits, `_` and `-`, and cannot be empty.
- Frame names are unique within the project.
- `animations` lists frames in playing order. This repeats information from the script on purpose, so an agent reading only the file can see the order.
- `regions` is keyed by frame name, then region name. A region belongs to the frame it was defined in. Frames with no regions are omitted.
- `fps` and `loop` are advisory: they record the rhythm the sprite was drawn for. `preview --animation` uses `fps` for GIF speed (8 if missing or unusable), and GIF previews always loop. The game decides the real timing and looping.

---

## 5. Script format

A line-based text file. One operation per line. Words are separated by spaces. A `#` at the start of a word starts a comment, so the `#` in `k=#1a1c2c` does not.

```
new sprite hero 16x16
palette k=#1a1c2c s=#f4b183 r=#b13e53

frame idle_0
rect 0 0 16 16 .                 # clear to transparent
rect 4 1 6 6 k outline           # hollow box
rect 5 2 4 4 s                   # filled body
set 6 3 k                        # single pixel
line 4 7 11 7 r

region head 4 1 6 6              # name an area in this frame

frame idle_1 copy idle_0         # new frame starting from another
shift 0 -1 head                  # nudge the head up

animation idle idle_0 idle_1 fps=6 loop
```

### Phase 1 operations

| Op | Arguments | Notes |
|---|---|---|
| `new sprite` / `new tileset` | name WxH | Starts a project. Must be the first operation, and appear once. |
| `palette` | char=#hex ... | Adds to the legend. Can appear anywhere after `new`. A character cannot get a second, different colour. |
| `frame` | name [copy OTHER] | Starts a new blank frame, or a copy of an earlier frame including its regions. Later drawing ops act on this frame. |
| `set` | x y colour | One pixel. |
| `rect` | x y w h colour [fill\|outline] | Default is fill. |
| `line` | x0 y0 x1 y1 colour | Bresenham line, including both ends. |
| `fill` | x y colour | Flood fill, 4-connected, stops at a different colour. |
| `region` | name x y w h | Names a rectangle in the current frame. Reusing a name in the same frame replaces it. |
| `copy` | region-name, or x y w h | Copies a region, or a raw rectangle, of the current frame to the clipboard. A raw rectangle saves no region. |
| `paste` | x y [flip-h\|flip-v\|rotate-90] | Pastes the clipboard with its top-left corner at x, y. `rotate-90` turns it clockwise first, so its width and height swap. |
| `shift` | dx dy [region-name] | Moves the whole frame, or only the named region. |
| `animation` | name frame ... [fps=N] [loop] | Frames in playing order; they must already exist. `fps` defaults to 8. Without `loop`, the animation does not loop. |

Coordinates start at 0 in the top-left corner. In `x y w h`, `x` and `y` are the top-left corner and `w` and `h` are width and height.

Rules:

- A colour is a legend character defined by an earlier `palette`, or `.` for transparent. There are no inline hex colours. `#` cannot be a legend character in a script, because it starts a comment.
- `set`, `rect`, `circle`, `ellipse`, `line`, `fill`, `region` and `copy x y w h` must stay inside the frame, as must every pixel of a `bezier`; anything outside is an error.
- `paste` and `shift` may go past the frame edge. The part outside is lost.
- Transparent pixels in the clipboard leave what is underneath them unchanged when pasted.
- `shift` leaves transparent space where the pixels were. Shifting the whole frame moves all its regions. Shifting one region moves only that region's pixels and rectangle. A region moved partly outside the frame is trimmed to the frame; one moved fully outside is deleted.
- The clipboard lasts for the whole script run, across frames. It is never saved in the project.
- Frames appear in the project in the order they are declared. A script creates no frame automatically, so it needs at least one `frame`. (`motes new` is different: it creates a blank `frame_0`.)
- A script stops at the first mistake, reports it with its line number (`hero.motes: line 7: set: 16,0 is outside the 16x16 frame`), and writes nothing.

Regions are referred to by name after they are defined, so the agent does not juggle raw coordinates.

**Regions are saved.** Every `region` is written to the project's `regions` for the frame it was defined in, even if it is only a helper used for copying or shifting. To select an area without saving a region, use `copy x y w h`.

A symmetric sprite is its left half, then `copy x y w h` and `paste x y flip-h`. A worked example is in `internal/script/symmetric_example.motes`; `motes help script` includes it.

### Phase 2 operations

| Op | Arguments | Notes |
|---|---|---|
| `circle` | cx cy r colour [fill\|outline] | Centred on a pixel, so 2r+1 pixels across. Default is fill. |
| `ellipse` | x y w h colour [fill\|outline] | The ellipse that fits in the rectangle, so it can be an even or odd number of pixels across. Default is fill. |
| `bezier` | x0 y0 cx cy [cx2 cy2] x1 y1 colour | A one pixel curve from x0,y0 to x1,y1 with one control point (quadratic) or two (cubic). Control points may be up to 512 from 0,0, outside the frame; every pixel of the curve must be inside it. |
| `outline` | colour | Colours every transparent pixel that touches a coloured one up, down, left or right, in the current frame. The colour cannot be `.`. |
| `recolour` | from to [region-name] | Changes every pixel of one colour to another, in the current frame or one of its regions. Either colour may be `.`. The legend is unchanged. |

*Not built:* `layer` (section 9).

---

## 6. Command line

One binary, `motes`. Every command is non-interactive, prints plain text and uses clear exit codes. Commands marked *not built* are planned only.

| Command | Purpose |
|---|---|
| `motes new sprite\|tileset NAME WxH -o FILE` | Creates a project with one blank frame, `frame_0`. Never overwrites an existing file. |
| `motes build SCRIPT -o DIR` | Runs a script. Writes `<name>.json` and `<name>.png` into `DIR`, replacing any already there. |
| `motes render PROJECT -o DIR [--columns N]` | Writes `<name>.png` from a project file. No script needed, and the JSON is not rewritten. `--columns` sets frames per sheet row (default 8). |
| `motes preview PROJECT -o FILE [--scale 8] [--grid] [--frame NAME \| --animation NAME]` | Upscaled PNG of the whole sheet, or of one frame with `--frame`. With `--animation`, a looping GIF instead; `FILE` must end in `.gif`. `--grid` draws faint lines between pixels and strong lines between frames. Creates missing output folders. |
| `motes tile PROJECT --frame NAME -o FILE [--repeat 3x3] [--scale 8] [--grid]` | PNG of one frame repeated in a grid of columns x rows, upscaled, for checking seams. Works on sprites and tilesets. `--repeat` defaults to 3x3, each side at least 1. `--grid` is off by default because lines hide seams; when on, it draws faint lines between pixels and strong lines between tiles. Each output side is at most 8192 pixels. Creates missing output folders. |
| `motes show PROJECT [--frame NAME]` | Prints frames as text rows, so an agent can read them without a PNG. Rows and columns are numbered from 0, to match error messages. |
| `motes verify PROJECT --frame NAME` | *Not built.* Planned seam check. See the note below. |
| `motes --version` | Prints the binary's version, such as `motes 0.1.0`, from the `VERSION` file at build time. |
| `motes help format` | Explains the project file: a complete example, the rules and the limits. |
| `motes help script` | Explains the script format: every operation with its arguments, a short example and the rules. It must be in the binary, not only in `SKILL.md`, since an agent may have only `motes help`. |
| `motes help TOPIC` / `motes COMMAND -h` | `TOPIC` is `format`, `script` or a command name such as `build`. `-h` on any command prints the same text. An unknown topic lists the valid ones. |

**`verify` rule (under review):** the planned check compares the left and right columns, and the top and bottom rows, for equality. That is probably wrong: edges that meet when a tile repeats should continue a pattern, not match. Rethink it after using `tile` on real examples.

The typical loop for an agent:

1. Write or edit a script.
2. `motes build` it.
3. `motes preview` it and look at the result.
4. Adjust and repeat.

For a project with no script, edit its JSON rows directly, then use `render`, `show` and `preview`. `set` is a script operation only; there is no `motes set` command.

---

## 7. Outputs

`build` and `render` write to an output directory, naming files after the project's `name`. Neither makes an enlarged picture; use `motes preview` for that.

- `<name>.json`: written by `build` only. It overwrites any existing file, so hand edits to a script-built project are lost on the next build.
- `<name>.png`: the sheet. Frames are packed into a grid with no padding, in project order, left to right and top to bottom. Each cell is exactly one frame's size. The column count is set by `--columns` (default 8) on `render`. `build` has no `--columns` and always uses 8.

There is no metadata file for now. The target is Godot, which manages animations itself.

---

## 8. Agent documentation

A `SKILL.md` ships with the tool, and is the first thing an agent reads. It is a short outline: what the tool is for, the preview loop, a few things worth knowing, and a request to report possible improvements. For the details it sends the agent to the binary's own help (section 6), which must cover the script format, the project format and every command, so the tool can be used from `motes help` alone.

---

## 9. Phases

**Phase 1 (current focus)**
- Project JSON read and write, with validation.
- Script parser and the phase 1 operations (section 5).
- Sprite and tileset kinds, with frames, animations and regions.
- Commands: `new`, `build`, `render`, `preview`, `tile`, `show`, `help`.
- PNG sheet output, single layer.
- Built-in help for the script format and for each command (section 6).
- `SKILL.md`.

**Phase 2**
- Shapes: circle, ellipse, bezier, outline (built).
- Recolour (built).
- Layers: each layer is its own rows grid, composed in order. Layers are an optional list in the project format, so phase 1 projects still load.
- `verify`, once its rule is settled.

**Phase 3**
- MCP server, keeping a canvas open between calls.
- Colour depth beyond the legend cap: two-character codes or a numbered 256-colour palette. The legend format is designed so this can be added without breaking projects.
- Tileset packing helpers.

---

## 10. Implementation notes (Go)

- Standard library only where possible: `image`, `image/png`, `image/draw`, `encoding/json`, `flag` (or a small CLI library if the subcommands get messy).
- One binary, a few megabytes. Built with `go build`.
- Layout suggestion:
  - `cmd/motes/`: entry point and subcommands.
  - `internal/project/`: project types, load, save, validate.
  - `internal/script/`: parser and operations.
  - `internal/raster/`: drawing primitives (rect, line, fill, shapes).
  - `internal/render/`: sheet packing, preview, tile preview.
  - `internal/verify/`: seam checks.
- Tests use small golden files: a known script produces a known PNG and JSON.
- Errors are specific and machine-readable where possible, for example: `frame idle_0 row 3 has 15 characters, expected 16`.

---

## 11. Open questions

1. **Padding.** Is sheet padding an option? If so, what is its flag?
2. **Animation metadata.** Are `fps` and `loop` enough, or do we need per-frame durations and named events?
