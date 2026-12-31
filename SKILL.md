---
name: motes-pixel-art
description: Make pixel art sprites, animation frames, tilesets and sprite sheets for 2D games with the motes command line tool. Use when asked to draw or edit pixel art, a sprite, a tile or a sprite sheet.
---

# Motes

Motes is a headless pixel art tool. You write a text script, build it into a
sprite, look at the picture and adjust. Frames are 8x8 to 128x128 pixels.

If `motes` is not installed, build it from its repository with
`go build ./cmd/motes`.

## Read the help first

This page is only an outline. The binary has the details, and matches the
version you are running:

- `motes help` lists the commands.
- `motes help script` explains every script operation and the rules, with
  examples. Read it before writing a script.
- `motes help format` explains the project JSON. Read it before editing one.
- `motes help COMMAND`, such as `motes help preview`, explains a command's flags.

## The loop

1. Write or edit a script, such as `hero.motes`.
2. `motes build hero.motes -o out`
3. `motes preview out/NAME.json -o out/big.png --scale 16 --grid`, where `NAME`
   is the name on the script's `new` line.
4. Open the PNG and look at it. Adjust the script and repeat.

`motes show` prints the pixels as text, `motes preview --animation` makes a GIF
and `motes tile` checks that a tile's edges join.

## Worth knowing

- With a script, edit the script, never the JSON it builds: `build` replaces it.
- Without one, make a project with `motes new` and edit its JSON rows.
- For a symmetric sprite, draw one half, then `copy` it and `paste` it with
  `flip-h`.
- To stand a horizontal part on its side, `copy` it and `paste` it with
  `rotate-90`, which turns it clockwise.

## Report improvements

When you finish a task, tell the user about anything that could make this skill
or the tool better next time: something here or in the help that was wrong,
unclear or missing, an error message that didn't help, or an operation you had
to work around. Say what you were doing and what would have helped. If you
noticed nothing, say nothing. Don't edit this skill unless the user asks.
