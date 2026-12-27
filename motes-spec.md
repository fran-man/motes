# Motes: Spec v0.2

A small, headless pixel art tool built for AI agents. It makes sprites, animation frames, and sprite sheets for 2D games. It has no GUI and no scripting API to fight. It is a single Go binary that reads and writes plain text, so an agent can draw, check the result, and iterate quickly.

Inspired by Sculta (a headless 3D engine for agents) and by GIMP's XCF idea: an editable source file that is separate from the exported output.

---

## 1. Goals

- Make pixel art sprites and animation frames without GIMP.
- Let an agent work in text: write a script, run it, look at the preview, adjust, repeat.
- Keep a source file (project) that is editable and diffable in git.
- Export a generic output: a PNG sprite sheet. Not tied to any game engine.
- Support sizes from 8x8 up to 64x64 frames, with sheets of many frames.

## 2. Non-goals (for now)

- No GUI, no interactive editor.
- No engine-specific formats (no Godot `.tres`, no Unity). Godot can load the generic output.
- No full colour depth. Phase 1 uses free colour with a legend capped at about 90 colours per sprite.
- No layers in phase 1. Planned for phase 2.
- No MCP server in phase 1. Planned for phase 3.

---

## 3. Core concepts

| Concept | What it is |
|---|---|
| **Project** | A JSON file. The source of truth: the pixels, frame names, animations, and palette legend. It holds no record of how it was made. |
| **Script** | An optional text recipe of operations that builds or edits a project. Kept only if you want a record of how a sprite was made. |
| **Sprite** | A project of kind `sprite`. Has a fixed frame size and any number of named frames. |
| **Frame** | One image of fixed width and height, stored as text rows. |
| **Animation** | A named ordered list of frames, with fps and loop flag. |
| **Legend** | A map from single characters to colours. Each sprite defines its own legend. |
| **Region** | A named rectangle inside a frame ("head", "left-leg"). Used to refer to parts of an image without raw coordinates. |
| **Tileset** | A project of kind `tileset`. Same as a sprite, but tiles are meant to repeat seamlessly. Edge checks are available. |

**Rule:** the project file is the truth. The script is a recipe that produced it. The sheet PNG is compiled output, rebuilt on demand.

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
        "....kkkkkk......"
      ]
    }
  ],
  "animations": {
    "idle": { "frames": ["idle_0"], "fps": 6, "loop": true }
  },
  "regions": {
    "idle_0": { "head": { "x": 3, "y": 1, "w": 6, "h": 5 } }
  }
}
```

Rules:

- `rows` must have exactly `frame.height` entries, each exactly `frame.width` characters. Anything else is an error.
- `.` is reserved for transparent by convention. Its legend value is `null`. Phase 1 has exactly two transparency states: fully see-through or solid.
- Every other character must appear in `legend` with a hex colour. Colours are free. Nothing is restricted to a fixed palette.
- A legend has at most about 90 entries in phase 1. The characters are `a-z A-Z 0-9` and a small set of symbols. Going over the cap is a clear error.
- `name` names the output files, so it can only use letters `a-z` and `A-Z`, digits, `_` and `-`, and can't be empty.
- Frame names are unique within the project.
- `animations` lists the frames in order, so an agent arriving cold can see which frame follows which without a script. This is deliberate redundancy.
- `fps` and `loop` are advisory hints only. They record the rhythm the sprite was drawn for, so a later agent doesn't have to guess. The tool uses `fps` to set the speed of an animated GIF preview (8 if there is no usable value). GIF previews always loop, whatever `loop` says. Nothing is bound to how the game plays the animation. The engine or game code decides the real timing and looping.

---

## 5. Script format

A line-based text file. One operation per line. Words are separated by spaces. A `#` at the start of a word starts a comment, so the `#` in `k=#1a1c2c` doesn't.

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
| `palette` | char=#hex ... | Adds to the legend. Can appear anywhere after `new`. A character can't be given a second, different colour. |
| `frame` | name [copy OTHER] | Starts a blank frame, or a copy of an earlier one including its regions. Later drawing goes to this frame. |
| `set` | x y colour | One pixel. |
| `rect` | x y w h colour [fill\|outline] | Default is fill. |
| `line` | x0 y0 x1 y1 colour | Bresenham line, including both ends. |
| `fill` | x y colour | Flood fill, 4-connected, stops at a different colour. |
| `region` | name x y w h | Names a rectangle in the current frame. Reusing a name replaces it. |
| `copy` | region-name | Copies a region of the current frame into the clipboard. **Proposed, not built yet:** also accepts a raw rectangle, `copy x y w h`, so a temporary selection needs no saved region. |
| `paste` | x y [flip-h\|flip-v] | Pastes the clipboard with its top left corner at x, y. |
| `shift` | dx dy [region-name] | Moves the whole frame, or one region. |
| `animation` | name frame ... [fps=N] [loop] | Frames in playing order, which must already exist. `fps` defaults to 8; without `loop`, loop is false. |

Rules:

- A colour is a legend character defined by an earlier `palette`, or `.` for transparent. There are no inline hex colours. `#` can't be used as a legend character in a script, since it starts a comment.
- `set`, `rect`, `line`, `fill` and `region` must stay inside the frame; anything outside is an error. `paste` and `shift` may go over the edge, and what falls outside is lost.
- Transparent pixels in the clipboard, or in a region being moved, leave what is underneath them.
- `shift` leaves transparent space behind. Regions that move with their pixels are trimmed to the frame, and dropped if they leave it. Shifting the whole frame moves all its regions; shifting one region moves only that region's rectangle.
- The clipboard lasts for the whole script run, across frames. It is never saved in the project.
- Frames go into the project in the order they are declared. There is no automatic `frame_0`, so a script needs at least one `frame`.
- A script stops at the first mistake, reports it with its line number (`hero.motes: line 7: set: 16,0 is outside the 16x16 frame`), and writes nothing.

Regions are referred to by name after they are defined, so the agent does not juggle raw coordinates.

**Regions are saved.** Every region defined with `region` is written into the project's `regions` map for each frame it was defined in. A region that is only a helper (for example, one defined to mirror a shape and then never used for art) ends up in the output. A temporary selection should not need a saved region. Proposed: `copy x y w h` with a raw rectangle (see the table above), so mirroring a shape is `copy x y w h` followed by `paste x y flip-h`, with no region left behind. A mirror operation could come later if that proves clumsy.

**Proposed, not built yet:** a worked example in `motes help script` showing a symmetric sprite built with `copy` and `paste flip-h`.

### Phase 2 operations

`circle`, `ellipse`, `bezier` (rasterised onto the grid), `outline` (auto-draws a dark border around a sprite's shape), `recolour` (swap one colour for another across a frame or region), `layer` (see section 9).

---

## 6. Command line

One binary, `motes`. Every command is non-interactive and uses plain text output, with clear exit codes.

| Command | Purpose |
|---|---|
| `motes new sprite\|tileset NAME WxH -o FILE` | Create a project of that kind with one blank frame, `frame_0`. Never overwrites an existing file. |
| `motes build SCRIPT -o DIR` | Run a script. Writes `<name>.json` and `<name>.png`, replacing any already in `DIR`. |
| `motes render PROJECT -o DIR` | Rebuild outputs from a project file (no script needed): the sheet, `<name>.png`. `--columns` sets the frames per sheet row (default 8). |
| `motes preview PROJECT -o FILE [--scale 8] [--grid] [--frame NAME \| --animation NAME]` | Upscaled PNG of the whole sheet, or of one frame with `--frame`. With `--animation`, a looping GIF instead, and `FILE` must end in `.gif`. Default scale 8. `--grid` draws faint lines between pixels and strong ones between frames. Creates missing output folders. |
| `motes tile PROJECT --frame NAME -o FILE [--repeat 3x3] [--scale 8] [--grid]` | PNG of one frame repeated in a grid of columns x rows and upscaled, for checking seams. Works on sprites and tilesets. `--repeat` defaults to 3x3, each side at least 1. `--grid` is off by default because lines hide seams; it draws faint lines between pixels and strong ones between tiles. Each output side can be at most 8192 pixels. Creates missing output folders. |
| `motes verify PROJECT --frame NAME` | Seam check. Compares the left and right columns, and the top and bottom rows. Lists any mismatched pixels. **Rule under review, not built yet:** edges that meet when a tile repeats should continue the pattern, not match, so comparing them for equality is probably wrong. To be rethought after using `tile` on real examples. |
| `motes show PROJECT [--frame NAME]` | Prints frames as text rows, so the agent can read them without a PNG. Rows and columns are numbered from 0, to match error messages. |
| `motes --version` | Prints the version of the binary, such as `motes 0.1.0`. It comes from the `VERSION` file at the time of the build. |
| `motes help format` | Explains the project file: a complete example, the rules and the limits. |
| `motes help script` | **Proposed, not built yet.** Explains the script format: every operation with its arguments, a short complete example, and the rules. Must exist in the binary, not only in `SKILL.md`, since an agent may only have `motes help`. |
| `motes help TOPIC` / `motes COMMAND -h` | **Proposed, not built yet.** `help` takes a topic (`format`, `script`, or a command name such as `build`), so `motes help build` explains that command's arguments, flags, output files and an example. `-h` on any command prints the same text. An unknown topic lists the valid ones. |

The typical loop for an agent:

1. Write or edit a script.
2. `motes build` it.
3. Make a picture with `motes preview` and look at it.
4. Adjust and repeat.

Iterating directly on a project file with `set`, `show`, and `render` is also allowed.

---

## 7. Outputs

`build` and `render` write to an output directory, naming files after the project's `name`. Neither makes an enlarged picture; use `motes preview` for that.

- `<name>.json`: the source of truth. Only `build` writes it, and it overwrites one already there, so hand edits to a built project are lost on the next build.
- `<name>.png`: the sheet, with all frames packed into a grid. Default is no padding, with frames in order, left to right and top to bottom. Column count is configurable.

There is no metadata file for now: the target is Godot, which manages animations itself. Frames are on the sheet in project order, each the size of one frame.

---

## 8. Agent documentation

A `SKILL.md` ships with the tool. It covers the commands, the script ops, the project format, and the iterate-and-preview loop. This is what the agent reads first. If the tool is hard to explain in this file, the tool is too complicated.

---

## 9. Phases

**Phase 1 (current focus)**
- Project JSON read and write, with validation.
- Script parser and the Phase 1 operations.
- Sprite and tileset kinds, with frames and animations.
- `build`, `render`, `preview`, `tile`, `verify`, `show`, `new`.
- `motes help script` and per-command help (`motes help build`, `-h`), so the binary documents itself.
- `copy` with a raw rectangle, so temporary selections don't get saved into projects.
- PNG sheet output.
- Single layer.
- `SKILL.md`.
- Sizes from 8x8 to 64x64, with sheets of any count.

**Phase 2**
- Shapes: circle, ellipse, bezier, outline.
- Recolour.
- Layers: each layer is its own rows grid. Compose in order. Layers are added to the project format as an optional list, so phase 1 projects still load.
- Palette swap helpers.

**Phase 3**
- MCP server, keeping a canvas open between calls.
- Colour depth beyond about 90 colours: two-character codes or a numbered 256-colour palette. The legend format is designed so this can be added without breaking projects.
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
- Tests with small golden files: a known script produces a known PNG and JSON.
- Errors are specific and machine-readable where possible (for example: `frame idle_0 row 3 has 15 characters, expected 16`).

---

## 11. Open questions

1. **Name.** Settled on "Motes" (the binary and project format are named `motes`). Clashes with existing repos are acceptable for a hobby project and can be renamed later.
2. **Sheet layout.** Fixed column count, or pack by height?
3. **Animation metadata.** Is fps and loop enough, or do we need per-frame durations and named events?
4. **Project versioning.** Bump `version` when the format changes, and write a migration on load?
