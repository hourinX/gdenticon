// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package nose

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style selects one internal Anime nose parameter distribution.
type Style uint8

const (
	StyleStandard Style = 1 // nose style: restrained modern Japanese animation
	StyleMoe      Style = 2 // nose style: highly simplified moe animation
)

// Layout supplies established facial coordinates and relative scales.
type Layout struct {
	Center     gdenticon.Point
	EyeWidth   float64
	FaceWidth  float64
	HeadHeight float64
	SkinColor  color.RGBA
}

// Params contains deterministic nose traits for one character.
type Params struct {
	OffsetX       float64
	OffsetY       float64
	MarkLength    float64
	MarkThickness float64
	MarkTilt      float64
	ShadowWidth   float64
	ShadowHeight  float64
	ShadowSide    float64
	ShadowVisible bool
	MarkColor     color.RGBA
	ShadowColor   color.RGBA
}

// Geometry contains the nose anchor, tip mark and optional local shadow.
type Geometry struct {
	Anchor gdenticon.Point
	Mark   gdenticon.Path
	Shadow gdenticon.Path
}
