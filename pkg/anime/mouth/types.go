// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package mouth

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style selects one internal Anime mouth parameter distribution.
type Style uint8

const (
	StyleStandard Style = 1 // mouth style: standard Japanese TV animation
	StyleMoe      Style = 2 // mouth style: simplified moe animation
)

// Shape identifies one restrained mouth topology.
type Shape uint8

const (
	Neutral      Shape = iota // mouth shape: naturally closed
	SoftSmile                 // mouth shape: subtly smiling
	SlightOpen                // mouth shape: slightly open
	SoftSurprise              // mouth shape: small rounded surprise
)

// Layout supplies established facial coordinates and relative scales.
type Layout struct {
	Center     gdenticon.Point
	FaceWidth  float64
	HeadHeight float64
	LineColor  color.RGBA
}

// Params contains deterministic mouth traits for one character.
type Params struct {
	Shape       Shape
	OffsetX     float64
	OffsetY     float64
	Width       float64
	Height      float64
	Curvature   float64
	Tilt        float64
	Thickness   float64
	LineColor   color.RGBA
	CavityColor color.RGBA
}

// Geometry contains the resolved mouth anchor and visible path.
type Geometry struct {
	Anchor gdenticon.Point
	Path   gdenticon.Path
}
