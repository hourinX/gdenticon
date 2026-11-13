// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyes

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style selects one internal Anime eye parameter distribution.
type Style uint8

const (
	StyleStandard Style = 1 // eye style: standard Japanese TV animation
	StyleMoe      Style = 2 // eye style: moe-oriented Japanese animation
)

// Layout supplies facial coordinates resolved by the construction system.
type Layout struct {
	Center     gdenticon.Point
	FaceWidth  float64
	HeadHeight float64
}

// Params contains character-level eye traits shared by both eyes.
type Params struct {
	Width             float64
	Height            float64
	EyeAperture       float64
	LowerLidDepth     float64
	IrisVisibility    float64
	Gap               float64
	Tilt              float64
	UpperTransition   float64
	InnerUpperCurve   float64
	OuterUpperCurve   float64
	LowerCurve        float64
	InnerThickness    float64
	MiddleThickness   float64
	OuterThickness    float64
	LowerThickness    float64
	OuterWingLength   float64
	OuterWingLift     float64
	UpperVisibleStart float64
	LowerLashCount    int
	IrisWidth         float64
	IrisHeight        float64
	IrisOffsetX       float64
	IrisOffsetY       float64
	PupilScale        float64
	LashCount         int
	TextureCount      int
	HighlightVariant  int
	ScleraColor       color.RGBA
	ScleraShadowColor color.RGBA
	LineColor         color.RGBA
	LowerLineColor    color.RGBA
	LowerShadeColor   color.RGBA
	IrisOuterColor    color.RGBA
	IrisBaseColor     color.RGBA
	IrisShadowColor   color.RGBA
	IrisLightColor    color.RGBA
	PupilColor        color.RGBA
}

// Geometry contains ordered paths for one procedurally constructed eye.
type Geometry struct {
	Center      gdenticon.Point
	OpeningPath gdenticon.Path
	UpperFront  [2]gdenticon.CubicBezier
	UpperBack   [2]gdenticon.CubicBezier
	LowerBase   gdenticon.CubicBezier
	UpperInk    []gdenticon.Path
	LowerLines  []gdenticon.Path
	ScleraShade []gdenticon.Path
	LowerShade  gdenticon.Path
	IrisOuter   gdenticon.Path
	IrisBase    gdenticon.Path
	IrisShadow  gdenticon.Path
	IrisLight   gdenticon.Path
	Pupil       gdenticon.Path
	Textures    []gdenticon.Path
	Highlights  []gdenticon.Path
}

// Pair contains shared parameters and coordinated left and right geometry.
type Pair struct {
	Params Params
	Left   Geometry
	Right  Geometry
}
