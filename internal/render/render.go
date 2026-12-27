// Package render turns a project into images. It expects projects that have already been validated, and does no file
// access itself.
package render

import (
	"image"
	"image/draw"

	"motes/internal/project"
)

// DefaultColumns is how many frames go on each row of a sheet.
const DefaultColumns = 8

// SheetImageName is the sheet's file name.
const SheetImageName = "sheet.png"

// Frame draws a single frame at its actual size. When layers arrive, this is
// where they would be flattened; the rest of the package needn't know.
func Frame(p *project.Project, f project.Frame) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, p.Frame.Width, p.Frame.Height))
	colours := p.Colours()
	for y, row := range f.Rows {
		for x, ch := range []rune(row) {
			img.SetNRGBA(x, y, colours[ch])
		}
	}
	return img
}

// Tile draws one frame repeated in a grid of columns x rows, edge to edge, at
// its actual size. The caller must keep the result to a sensible size.
func Tile(p *project.Project, f project.Frame, columns, rows int) *image.NRGBA {
	tile := Frame(p, f)
	size := tile.Bounds().Size()
	img := image.NewNRGBA(image.Rect(0, 0, columns*size.X, rows*size.Y))
	for y := range rows {
		for x := range columns {
			at := image.Pt(x*size.X, y*size.Y)
			draw.Draw(img, tile.Bounds().Add(at), tile, image.Point{}, draw.Src)
		}
	}
	return img
}

// frameRect is where frame number i sits on the sheet.
func frameRect(p *project.Project, i, columns int) image.Rectangle {
	w, h := p.Frame.Width, p.Frame.Height
	x, y := (i%columns)*w, (i/columns)*h
	return image.Rect(x, y, x+w, y+h)
}

// Sheet packs every frame into a grid, left to right then top to bottom, with
// no padding. A sheet with fewer frames than columns is only as wide as needed.
func Sheet(p *project.Project, columns int) *image.NRGBA {
	var bounds image.Rectangle
	for i := range p.Frames {
		bounds = bounds.Union(frameRect(p, i, columns))
	}
	sheet := image.NewNRGBA(bounds)
	for i, f := range p.Frames {
		draw.Draw(sheet, frameRect(p, i, columns), Frame(p, f), image.Point{}, draw.Src)
	}
	return sheet
}
