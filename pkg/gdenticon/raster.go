// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/vector"
)

func FillPathClipped(dst *image.RGBA, path, clip Path, fill color.Color) {
	bounds := dst.Bounds()
	shapeMask := rasterizePath(path, bounds)
	clipMask := rasterizePath(clip, bounds)
	for index := range shapeMask.Pix {
		shapeMask.Pix[index] = uint8(uint16(shapeMask.Pix[index]) * uint16(clipMask.Pix[index]) / 255)
	}
	draw.DrawMask(dst, bounds, image.NewUniform(fill), image.Point{}, shapeMask, bounds.Min, draw.Over)
}

func rasterizePath(path Path, bounds image.Rectangle) *image.Alpha {
	mask := image.NewAlpha(bounds)
	raster := newRasterizer(path, bounds)
	raster.Draw(mask, bounds, image.Opaque, image.Point{})
	return mask
}

func FillPath(dst *image.RGBA, path Path, fill color.Color) {
	bounds := dst.Bounds()
	raster := newRasterizer(path, bounds)
	raster.Draw(dst, bounds, image.NewUniform(fill), image.Point{})
}

func newRasterizer(path Path, bounds image.Rectangle) *vector.Rasterizer {
	width, height := float32(bounds.Dx()), float32(bounds.Dy())
	raster := vector.NewRasterizer(bounds.Dx(), bounds.Dy())
	for _, command := range path.Commands {
		switch command.Kind {
		case PathMove:
			raster.MoveTo(float32(command.P1.X)*width, float32(command.P1.Y)*height)
		case PathLine:
			raster.LineTo(float32(command.P1.X)*width, float32(command.P1.Y)*height)
		case PathQuadratic:
			raster.QuadTo(
				float32(command.P1.X)*width,
				float32(command.P1.Y)*height,
				float32(command.P2.X)*width,
				float32(command.P2.Y)*height,
			)
		case PathCubic:
			raster.CubeTo(
				float32(command.P1.X)*width,
				float32(command.P1.Y)*height,
				float32(command.P2.X)*width,
				float32(command.P2.Y)*height,
				float32(command.P3.X)*width,
				float32(command.P3.Y)*height,
			)
		case PathClose:
			raster.ClosePath()
		}
	}
	return raster
}
