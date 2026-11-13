// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyebrows

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style selects one internal Anime eyebrow parameter distribution.
type Style uint8

const (
	StyleStandard Style = 1 // eyebrow style: standard Japanese TV animation
	StyleMoe      Style = 2 // eyebrow style: moe-oriented Japanese animation
)

// Params contains character-level eyebrow traits shared by both sides.
type Params struct {
	LengthRatio    float64
	GapRatio       float64
	HorizontalBias float64
	ArchRatio      float64
	PeakBias       float64
	TiltRatio      float64
	ThicknessRatio float64
	InnerScale     float64
	Color          color.RGBA
}

// Geometry contains one eyebrow base curve and its filled visible silhouette.
type Geometry struct {
	Center gdenticon.Point
	Base   gdenticon.CubicBezier
	Shape  gdenticon.Path
}

// Pair contains shared parameters and coordinated left and right eyebrows.
type Pair struct {
	Params Params
	Left   Geometry
	Right  Geometry
}
