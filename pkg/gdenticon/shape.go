// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import "image/color"

type Shape struct {
	Path Path
	Clip *Path
	Fill color.NRGBA
}

func NewShape(path Path, fill color.RGBA) Shape {
	return Shape{Path: path, Fill: color.NRGBA{R: fill.R, G: fill.G, B: fill.B, A: fill.A}}
}

func NewClippedShape(path, clip Path, fill color.RGBA) Shape {
	return Shape{Path: path, Clip: &clip, Fill: color.NRGBA{R: fill.R, G: fill.G, B: fill.B, A: fill.A}}
}
