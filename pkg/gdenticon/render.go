// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"image"
	"image/color"
)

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

// raster paints icon into the general-purpose NRGBA backend used by the
// existing encoders. Format-specific writers can select a different backend
// without duplicating the grid geometry.
func raster(icon Icon, size int) *image.NRGBA {
	return rasterNRGBA(icon, size)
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
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			row := m.Pix[m.PixOffset(rect.Min.X, y):m.PixOffset(rect.Max.X, y)]
			for x := range row {
				row[x] = 1
			}
		}
	})
	return m
}

func fillNRGBA(m *image.NRGBA, rect image.Rectangle, c color.NRGBA) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			offset := m.PixOffset(x, y)
			m.Pix[offset+0] = c.R
			m.Pix[offset+1] = c.G
			m.Pix[offset+2] = c.B
			m.Pix[offset+3] = c.A
		}
	}
}

func fillRGBA(m *image.RGBA, rect image.Rectangle, c color.RGBA) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			offset := m.PixOffset(x, y)
			m.Pix[offset+0] = c.R
			m.Pix[offset+1] = c.G
			m.Pix[offset+2] = c.B
			m.Pix[offset+3] = c.A
		}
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
