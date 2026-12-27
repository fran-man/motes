package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"motes/internal/preview"
	"motes/internal/project"
	"motes/internal/render"
)

func runNew(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	out := flags.String("o", "", "project file to create")
	pos, err := parseArgs(flags, args, "sprite", "NAME", "WxH")
	if err != nil {
		return err
	}
	if pos[0] != project.KindSprite {
		return usagef("cannot create %q, only %q is supported", pos[0], project.KindSprite)
	}
	width, height, err := parseSize(pos[2])
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("-o FILE is required")
	}

	p, err := project.New(pos[1], width, height)
	if err != nil {
		return err
	}
	// A project file is the only copy of the artwork, so never replace one.
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s already exists, delete it first to start again", *out)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := p.Save(*out); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", *out)
	return nil
}

func runRender(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("render", flag.ContinueOnError)
	out := flags.String("o", "", "output directory")
	columns := flags.Int("columns", render.DefaultColumns, "frames per sheet row")
	pos, err := parseArgs(flags, args, "PROJECT")
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("-o DIR is required")
	}
	if *columns < 1 {
		return usagef("--columns must be at least 1")
	}

	p, err := project.Load(pos[0])
	if err != nil {
		return err
	}
	metadata, err := json.MarshalIndent(render.SheetMetadata(p, *columns), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	imagePath := filepath.Join(*out, render.SheetImageName)
	if err := writePNG(imagePath, render.Sheet(p, *columns)); err != nil {
		return err
	}
	jsonPath := filepath.Join(*out, "sheet.json")
	if err := os.WriteFile(jsonPath, append(metadata, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", imagePath)
	fmt.Fprintln(stdout, "wrote", jsonPath)
	return nil
}

func runPreview(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("preview", flag.ContinueOnError)
	out := flags.String("o", "", "PNG file to write")
	scale := flags.Int("scale", preview.DefaultScale, "output pixels per sprite pixel")
	grid := flags.Bool("grid", false, "draw a faint line between pixels")
	frameName := flags.String("frame", "", "preview one frame instead of the whole sheet")
	pos, err := parseArgs(flags, args, "PROJECT")
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("-o FILE is required")
	}
	if *scale < 1 {
		return usagef("--scale must be at least 1")
	}
	if *grid && *scale < 2 {
		return usagef("--grid needs --scale 2 or more")
	}

	p, err := project.Load(pos[0])
	if err != nil {
		return err
	}
	var img *image.NRGBA
	if *frameName == "" {
		img = render.Sheet(p, render.DefaultColumns)
	} else {
		f, err := p.FindFrame(*frameName)
		if err != nil {
			return err
		}
		img = render.Frame(p, f)
	}
	big, err := preview.Upscale(img, *scale, *grid)
	if err != nil {
		return err
	}
	if err := writePNG(*out, big); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %s (%dx%d)\n", *out, big.Bounds().Dx(), big.Bounds().Dy())
	return nil
}

func runShow(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("show", flag.ContinueOnError)
	frameName := flags.String("frame", "", "show one frame instead of all of them")
	pos, err := parseArgs(flags, args, "PROJECT")
	if err != nil {
		return err
	}
	p, err := project.Load(pos[0])
	if err != nil {
		return err
	}
	frames := p.Frames
	if *frameName != "" {
		f, err := p.FindFrame(*frameName)
		if err != nil {
			return err
		}
		frames = []project.Frame{f}
	}
	for i, f := range frames {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintln(stdout, "frame", f.Name)
		fmt.Fprintln(stdout, strings.Join(f.Rows, "\n"))
	}
	return nil
}

// parseSize parses "16x16". It only checks the shape of the argument; whether
// the size is allowed is up to project validation.
func parseSize(s string) (width, height int, err error) {
	w, h, _ := strings.Cut(s, "x")
	width, errW := strconv.Atoi(w)
	height, errH := strconv.Atoi(h)
	if errW != nil || errH != nil {
		return 0, 0, usagef("size %q is not in the form WxH, for example 16x16", s)
	}
	return width, height, nil
}

func writePNG(path string, img image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
