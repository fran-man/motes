package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/gif"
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
	"motes/internal/script"
)

func runNew(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	out := flags.String("o", "", "project file to create")
	pos, err := parseArgs(flags, args, "sprite|tileset", "NAME", "WxH")
	if err != nil {
		return err
	}
	kind := pos[0]
	if kind != project.KindSprite && kind != project.KindTileset {
		return usagef("cannot create %q, expected %q or %q", kind, project.KindSprite, project.KindTileset)
	}
	width, height, err := parseSize(pos[2])
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("-o FILE is required")
	}

	p, err := project.New(kind, pos[1], width, height)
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
	return writeOutputs(stdout, p, *out, *columns)
}

func runBuild(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	out := flags.String("o", "", "output directory")
	pos, err := parseArgs(flags, args, "SCRIPT")
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("-o DIR is required")
	}

	source, err := os.ReadFile(pos[0])
	if err != nil {
		return err
	}
	// The whole script runs before anything is written, so a mistake leaves the
	// previous outputs alone.
	p, err := script.Run(source)
	if err != nil {
		return fmt.Errorf("%s: %w", pos[0], err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	projectPath := filepath.Join(*out, "project.json")
	if err := p.Save(projectPath); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", projectPath)
	return writeOutputs(stdout, p, *out, render.DefaultColumns)
}

// writeOutputs writes the files compiled from a project: the sheet, its JSON
// and an enlarged preview.
func writeOutputs(stdout io.Writer, p *project.Project, dir string, columns int) error {
	metadata, err := json.MarshalIndent(render.SheetMetadata(p, columns), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sheet := render.Sheet(p, columns)
	imagePath := filepath.Join(dir, render.SheetImageName)
	if err := writePNG(imagePath, sheet); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", imagePath)
	jsonPath := filepath.Join(dir, "sheet.json")
	if err := os.WriteFile(jsonPath, append(metadata, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", jsonPath)

	// The preview is scaled down as needed to stay within the size limit.
	previewPath := filepath.Join(dir, "preview.png")
	size := sheet.Bounds().Size()
	scale := min(preview.DefaultScale, preview.MaxSide/max(size.X, size.Y))
	if scale < 1 {
		fmt.Fprintf(stdout, "skipped %s: the sheet is over %d pixels on one side\n", previewPath, preview.MaxSide)
		return nil
	}
	big, err := preview.Upscale(sheet, preview.Options{
		Scale: scale,
		Grid:  scale >= 2,
		Frame: image.Pt(p.Frame.Width, p.Frame.Height),
	})
	if err != nil {
		return err
	}
	if err := writePNG(previewPath, big); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "wrote", previewPath)
	return nil
}

func runPreview(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("preview", flag.ContinueOnError)
	out := flags.String("o", "", "file to write: a GIF with --animation, otherwise a PNG")
	scale := flags.Int("scale", preview.DefaultScale, "output pixels per sprite pixel")
	grid := flags.Bool("grid", false, "draw lines between pixels and between frames")
	frameName := flags.String("frame", "", "preview one frame instead of the whole sheet")
	animationName := flags.String("animation", "", "preview an animation as a moving GIF")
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
	if *frameName != "" && *animationName != "" {
		return usagef("--frame and --animation can't be used together")
	}
	// Catch a mismatched extension, or we'd write a PNG called walk.gif.
	isGIF := strings.EqualFold(filepath.Ext(*out), ".gif")
	if *animationName != "" && !isGIF {
		return usagef("--animation writes a GIF, so -o must end in .gif")
	}
	if *animationName == "" && isGIF {
		return usagef("a .gif preview needs --animation NAME")
	}

	p, err := project.Load(pos[0])
	if err != nil {
		return err
	}
	opts := preview.Options{
		Scale: *scale,
		Grid:  *grid,
		Frame: image.Pt(p.Frame.Width, p.Frame.Height),
	}

	// Encode in memory first, so that a failure leaves no file behind.
	var buf bytes.Buffer
	var summary string
	if *animationName != "" {
		summary, err = encodeAnimation(&buf, p, *animationName, opts)
	} else {
		summary, err = encodeStill(&buf, p, *frameName, opts)
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %s (%s)\n", *out, summary)
	return nil
}

// encodeStill writes a PNG of one frame, or of the whole sheet if frameName is
// empty. It returns a short description of the result.
func encodeStill(w io.Writer, p *project.Project, frameName string, opts preview.Options) (string, error) {
	img := render.Sheet(p, render.DefaultColumns)
	if frameName != "" {
		f, err := p.FindFrame(frameName)
		if err != nil {
			return "", err
		}
		img = render.Frame(p, f)
	}
	big, err := preview.Upscale(img, opts)
	if err != nil {
		return "", err
	}
	size := big.Bounds().Size()
	return fmt.Sprintf("%dx%d", size.X, size.Y), png.Encode(w, big)
}

// encodeAnimation writes a looping GIF of one animation. It returns a short
// description of the result.
func encodeAnimation(w io.Writer, p *project.Project, name string, opts preview.Options) (string, error) {
	animation, err := p.FindAnimation(name)
	if err != nil {
		return "", err
	}
	var images []*image.NRGBA
	for _, frameName := range animation.Frames {
		f, err := p.FindFrame(frameName)
		if err != nil {
			return "", err
		}
		images = append(images, render.Frame(p, f))
	}
	g, err := preview.Animate(images, animation.FPS, opts)
	if err != nil {
		return "", err
	}
	size := g.Image[0].Bounds().Size()
	return fmt.Sprintf("%dx%d, %d frames", size.X, size.Y, len(g.Image)), gif.EncodeAll(w, g)
}

func runTile(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("tile", flag.ContinueOnError)
	out := flags.String("o", "", "PNG file to write")
	frameName := flags.String("frame", "", "frame to repeat")
	repeat := flags.String("repeat", "3x3", "copies across and down, as COLUMNSxROWS")
	scale := flags.Int("scale", preview.DefaultScale, "output pixels per sprite pixel")
	grid := flags.Bool("grid", false, "draw lines between pixels and between tiles")
	pos, err := parseArgs(flags, args, "PROJECT")
	if err != nil {
		return err
	}
	if *frameName == "" {
		return usagef("--frame NAME is required")
	}
	if *out == "" {
		return usagef("-o FILE is required")
	}
	if strings.EqualFold(filepath.Ext(*out), ".gif") {
		return usagef("tile writes a PNG, so -o must not end in .gif")
	}
	columns, rows, err := parseRepeat(*repeat)
	if err != nil {
		return err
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
	f, err := p.FindFrame(*frameName)
	if err != nil {
		return err
	}

	// Check the size before building the tiled image, so that a huge --repeat
	// is an error rather than running out of memory. Each tile is at least one
	// pixel, so the first test also keeps the multiplication from overflowing.
	if columns > preview.MaxSide || rows > preview.MaxSide {
		return fmt.Errorf("--repeat %s is too large, the preview can be at most %d pixels per side", *repeat, preview.MaxSide)
	}
	frame := image.Pt(p.Frame.Width, p.Frame.Height)
	if err := preview.CheckSize(image.Pt(columns*frame.X, rows*frame.Y), *scale); err != nil {
		return err
	}
	big, err := preview.Upscale(render.Tile(p, f, columns, rows), preview.Options{
		Scale: *scale,
		Grid:  *grid,
		Frame: frame, // puts the strong grid lines between tiles
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := writePNG(*out, big); err != nil {
		return err
	}
	size := big.Bounds().Size()
	fmt.Fprintf(stdout, "wrote %s (%dx%d)\n", *out, size.X, size.Y)
	return nil
}

// parseRepeat parses "3x2" as 3 columns and 2 rows.
func parseRepeat(s string) (columns, rows int, err error) {
	columns, rows, err = parseSize(s)
	if err != nil {
		return 0, 0, usagef("--repeat %q is not in the form COLUMNSxROWS, for example 3x3", s)
	}
	if columns < 1 || rows < 1 {
		return 0, 0, usagef("--repeat %q needs at least 1 column and 1 row", s)
	}
	return columns, rows, nil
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
		printFrame(stdout, f)
	}
	return nil
}

// printFrame prints a frame's rows with row and column numbers. Both count from
// 0, to match error messages. Above the column digits, each multiple of ten is
// marked: a 1 at column 10, a 2 at column 20, and so on.
func printFrame(w io.Writer, f project.Frame) {
	width := len(f.Rows[0])
	var tens, ones strings.Builder
	for x := range width {
		if x%10 == 0 {
			tens.WriteString(strconv.Itoa(x / 10))
		} else {
			tens.WriteByte(' ')
		}
		ones.WriteString(strconv.Itoa(x % 10))
	}
	fmt.Fprintln(w, "frame", f.Name)
	fmt.Fprintln(w, "    "+strings.TrimRight(tens.String(), " "))
	fmt.Fprintln(w, "    "+ones.String())
	for y, row := range f.Rows {
		fmt.Fprintf(w, "%2d  %s\n", y, row)
	}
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
