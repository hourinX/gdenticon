// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"image"
	"image/color"
)

const minPalettedCopyWidth = 8 // indexed fill threshold: shortest row worth copying

// rasterLayout contains the pixel coordinates shared by all raster backends.
// Computing them once also guarantees that every backend paints identical
// cell rectangles when the image size is not divisible by the grid size.
type rasterLayout struct {
	edges []int
}

// newRasterLayout calculates every grid line in the output image.
func newRasterLayout(size, gridSize int) rasterLayout {
	edges := make([]int, gridSize+1)
	for i := range edges {
		edges[i] = edge(size, gridSize, i)
	}
	return rasterLayout{edges: edges}
}

// cell returns the pixel rectangle of the cell at col, row.
func (l rasterLayout) cell(col, row int) image.Rectangle {
	return image.Rect(
		l.edges[col], l.edges[row],
		l.edges[col+1], l.edges[row+1],
	)
}

// walkFilledRects calls paint once for every filled logical cell.
func (l rasterLayout) walkFilledRects(icon Icon, paint func(image.Rectangle)) {
	for row := range icon.GridSize {
		for col := range icon.GridSize {
			if icon.Filled[row*icon.GridSize+col] {
				paint(l.cell(col, row))
			}
		}
	}
}

// rasterNRGBA paints icon into a non-alpha-premultiplied image.
func rasterNRGBA(icon Icon, size int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, size, size))
	background := color.NRGBAModel.Convert(icon.Background).(color.NRGBA)
	foreground := color.NRGBAModel.Convert(icon.Foreground).(color.NRGBA)
	fillNRGBA(m, m.Bounds(), background)

	newRasterLayout(size, icon.GridSize).walkFilledRects(icon, func(rect image.Rectangle) {
		fillNRGBA(m, rect, foreground)
	})
	return m
}

// rasterRGBA paints icon into an alpha-premultiplied image. The standard JPEG
// encoder has a specialized path for this concrete image type.
func rasterRGBA(icon Icon, size int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, size, size))
	background := color.RGBAModel.Convert(icon.Background).(color.RGBA)
	foreground := color.RGBAModel.Convert(icon.Foreground).(color.RGBA)
	fillRGBA(m, m.Bounds(), background)

	newRasterLayout(size, icon.GridSize).walkFilledRects(icon, func(rect image.Rectangle) {
		fillRGBA(m, rect, foreground)
	})
	return m
}

// rasterPaletted paints icon into a two-colour indexed image. Palette index 0
// is always the background and index 1 is always the foreground, even when
// the two colours happen to have equal values.
func rasterPaletted(icon Icon, size int) *image.Paletted {
	m := image.NewPaletted(image.Rect(0, 0, size, size), color.Palette{
		icon.Background,
		icon.Foreground,
	})

	newRasterLayout(size, icon.GridSize).walkFilledRects(icon, func(rect image.Rectangle) {
		if rect.Dx() < minPalettedCopyWidth || rect.Dy() < 2 {
			for y := rect.Min.Y; y < rect.Max.Y; y++ {
				row := m.Pix[m.PixOffset(rect.Min.X, y):m.PixOffset(rect.Max.X, y)]
				for x := range row {
					row[x] = 1
				}
			}
			return
		}
		fillPaletted(m, rect, 1)
	})
	return m
}

// fillPaletted paints rect with one palette index by filling its first row and
// copying it to the remaining rows. Callers handle narrow rectangles directly.
func fillPaletted(m *image.Paletted, rect image.Rectangle, index uint8) {
	if rect.Empty() {
		return
	}
	width, height := rect.Dx(), rect.Dy()
	offset := m.PixOffset(rect.Min.X, rect.Min.Y)
	first := m.Pix[offset : offset+width]
	first[0] = index
	for filled := 1; filled < len(first); {
		filled += copy(first[filled:], first[:filled])
	}
	for row := 1; row < height; row++ {
		start := offset + row*m.Stride
		copy(m.Pix[start:start+width], first)
	}
}

// fillNRGBA paints rect with a non-alpha-premultiplied colour.
func fillNRGBA(m *image.NRGBA, rect image.Rectangle, c color.NRGBA) {
	if rect.Empty() {
		return
	}
	fillFourChannel(m.Pix, m.PixOffset(rect.Min.X, rect.Min.Y), m.Stride, rect.Dx(), rect.Dy(), [4]byte{c.R, c.G, c.B, c.A})
}

// fillRGBA paints rect with an alpha-premultiplied colour.
func fillRGBA(m *image.RGBA, rect image.Rectangle, c color.RGBA) {
	if rect.Empty() {
		return
	}
	fillFourChannel(m.Pix, m.PixOffset(rect.Min.X, rect.Min.Y), m.Stride, rect.Dx(), rect.Dy(), [4]byte{c.R, c.G, c.B, c.A})
}

// fillFourChannel fills the first row by doubling a single pixel, then copies
// that row while respecting the image stride.
func fillFourChannel(pix []byte, offset, stride, width, height int, pixel [4]byte) {
	rowBytes := width * 4
	first := pix[offset : offset+rowBytes]
	copy(first, pixel[:])
	for filled := len(pixel); filled < len(first); {
		filled += copy(first[filled:], first[:filled])
	}
	for row := 1; row < height; row++ {
		start := offset + row*stride
		copy(pix[start:start+rowBytes], first)
	}
}

// edge returns the pixel coordinate of grid line i. The cell size is rounded
// rather than truncated, because truncating throws away up to a whole cell: at
// 16 pixels that leaves the pattern filling barely half the image. Lines past
// the middle are derived from their opposite by subtraction rather than by
// dividing again, so a cell and the cell it mirrors onto cover matching pixels.
func edge(size, gridSize, i int) int {
	if i > gridSize/2 {
		return size - edge(size, gridSize, gridSize-i)
	}
	cell := (2*size + gridSize + 1) / (2 * (gridSize + 1))
	if room := size / gridSize; cell > room {
		cell = room
	}
	return (size-gridSize*cell)/2 + i*cell
}
