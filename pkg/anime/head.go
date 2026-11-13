// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"image"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// headProfile identifies a bounded structural bias inside one Anime style.
type headProfile uint8

const (
	headProfileRound   headProfile = iota // head profile: shorter and rounder jaw
	headProfileOval                       // head profile: balanced oval proportions
	headProfileLong                       // head profile: longer and narrower proportions
	headProfileSquare                     // head profile: wider jaw and chin
	headProfileTapered                    // head profile: stronger lower-face taper
)

// HeadParams contains the constrained geometry used to build one complete head.
type HeadParams struct {
	Style           Style
	CenterX         float64
	TopY            float64
	TotalHeight     float64
	CranialWidth    float64
	ForeheadWidth   float64
	TempleWidth     float64
	CheekWidth      float64
	JawWidth        float64
	JawTransition   float64
	ChinWidth       float64
	ChinLength      float64
	ChinRoundness   float64
	CranialFullness float64
	CheekFullness   float64
}

// HeadGeometry contains the resolved parameters and closed head outline.
type HeadGeometry struct {
	Params  HeadParams
	Outline gdenticon.Path
}

// generateHeadParams deterministically resolves a complete head from root and style.
func generateHeadParams(root seed, style Style) HeadParams {
	cranium := root.derive("head/cranium")
	faceSide := root.derive("head/face-side")
	jaw := root.derive("head/jaw")
	chin := root.derive("head/chin")

	if style == StyleMoe {
		params := HeadParams{
			Style:           style,
			CenterX:         0.5,
			TopY:            0.105,
			TotalHeight:     sample(cranium, 0, 0.480, 0.515),
			CranialWidth:    sample(cranium, 1, 0.485, 0.535),
			ForeheadWidth:   sample(cranium, 2, 0.455, 0.510),
			TempleWidth:     sample(faceSide, 0, 0.440, 0.495),
			CheekWidth:      sample(faceSide, 1, 0.425, 0.485),
			JawWidth:        sample(jaw, 0, 0.350, 0.415),
			JawTransition:   sample(jaw, 1, 0.735, 0.775),
			ChinWidth:       sample(chin, 0, 0.190, 0.245),
			ChinLength:      sample(chin, 1, 0.025, 0.038),
			ChinRoundness:   sample(chin, 2, 0.72, 0.94),
			CranialFullness: sample(cranium, 3, 0.90, 1.00),
			CheekFullness:   sample(faceSide, 2, 0.82, 0.98),
		}
		params = applyHeadProfile(params, headProfile(root.derive("head/profile").choice(0, 3)))
		return constrainHead(params)
	}

	params := HeadParams{
		Style:           style,
		CenterX:         0.5,
		TopY:            0.105,
		TotalHeight:     sample(cranium, 0, 0.510, 0.550),
		CranialWidth:    sample(cranium, 1, 0.410, 0.465),
		ForeheadWidth:   sample(cranium, 2, 0.385, 0.445),
		TempleWidth:     sample(faceSide, 0, 0.390, 0.435),
		CheekWidth:      sample(faceSide, 1, 0.380, 0.425),
		JawWidth:        sample(jaw, 0, 0.325, 0.385),
		JawTransition:   sample(jaw, 1, 0.730, 0.770),
		ChinWidth:       sample(chin, 0, 0.155, 0.210),
		ChinLength:      sample(chin, 1, 0.028, 0.043),
		ChinRoundness:   sample(chin, 2, 0.45, 0.84),
		CranialFullness: sample(cranium, 3, 0.80, 0.96),
		CheekFullness:   sample(faceSide, 2, 0.58, 0.82),
	}
	params = applyHeadProfile(params, headProfile(root.derive("head/profile").choice(0, 5)))
	return constrainHead(params)
}

// BuildHeadPath constructs a closed head outline from six cubic curve regions.
func BuildHeadPath(params HeadParams) gdenticon.Path {
	cx := params.CenterX
	top := params.TopY
	bottom := top + params.TotalHeight
	craniumY := top + params.TotalHeight*0.340
	templeY := top + params.TotalHeight*0.450
	cheekY := top + params.TotalHeight*0.580
	jawY := top + params.TotalHeight*params.JawTransition
	chinStartY := bottom - params.ChinLength

	cranial := params.CranialWidth / 2
	temple := params.TempleWidth / 2
	cheek := params.CheekWidth / 2
	jaw := params.JawWidth / 2
	chin := params.ChinWidth / 2
	topControlY := top + (craniumY-top)*(0.43+0.04*(1-params.CranialFullness))

	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{X: cx, Y: top})
	path.CubicTo(
		gdenticon.Point{X: cx - cranial*0.58, Y: top - 0.002},
		gdenticon.Point{X: cx - cranial, Y: topControlY},
		gdenticon.Point{X: cx - cranial, Y: craniumY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx - cranial, Y: craniumY + 0.030},
		gdenticon.Point{X: cx - temple, Y: templeY - 0.024},
		gdenticon.Point{X: cx - temple, Y: templeY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx - temple, Y: templeY + 0.026},
		gdenticon.Point{X: cx - cheek, Y: cheekY - 0.020*params.CheekFullness},
		gdenticon.Point{X: cx - cheek, Y: cheekY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx - cheek, Y: cheekY + 0.034},
		gdenticon.Point{X: cx - jaw*1.06, Y: jawY - 0.018},
		gdenticon.Point{X: cx - jaw, Y: jawY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx - jaw*0.95, Y: jawY + 0.030},
		gdenticon.Point{X: cx - chin*1.16, Y: chinStartY - 0.008},
		gdenticon.Point{X: cx - chin, Y: chinStartY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx - chin*(0.76-params.ChinRoundness*0.16), Y: bottom - 0.002},
		gdenticon.Point{X: cx - chin*0.25, Y: bottom},
		gdenticon.Point{X: cx, Y: bottom},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + chin*0.25, Y: bottom},
		gdenticon.Point{X: cx + chin*(0.76-params.ChinRoundness*0.16), Y: bottom - 0.002},
		gdenticon.Point{X: cx + chin, Y: chinStartY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + chin*1.16, Y: chinStartY - 0.008},
		gdenticon.Point{X: cx + jaw*0.95, Y: jawY + 0.030},
		gdenticon.Point{X: cx + jaw, Y: jawY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + jaw*1.06, Y: jawY - 0.018},
		gdenticon.Point{X: cx + cheek, Y: cheekY + 0.034},
		gdenticon.Point{X: cx + cheek, Y: cheekY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + cheek, Y: cheekY - 0.020*params.CheekFullness},
		gdenticon.Point{X: cx + temple, Y: templeY + 0.026},
		gdenticon.Point{X: cx + temple, Y: templeY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + temple, Y: templeY - 0.024},
		gdenticon.Point{X: cx + cranial, Y: craniumY + 0.030},
		gdenticon.Point{X: cx + cranial, Y: craniumY},
	)
	path.CubicTo(
		gdenticon.Point{X: cx + cranial, Y: topControlY},
		gdenticon.Point{X: cx + cranial*0.58, Y: top - 0.002},
		gdenticon.Point{X: cx, Y: top},
	)
	path.Close()
	return path
}

// RenderHead rasterizes one head with a fixed neutral fill and thin outline.
func RenderHead(geometry HeadGeometry, size int) *image.RGBA {
	if size <= 0 {
		size = 256
	}
	imageBounds := image.Rect(0, 0, size, size)
	result := image.NewRGBA(imageBounds)
	background := color.RGBA{R: 248, G: 247, B: 245, A: 255}
	outline := color.RGBA{R: 67, G: 61, B: 66, A: 255}
	fill := color.RGBA{R: 245, G: 220, B: 203, A: 255}
	gdenticon.FillPath(result, fullCanvasPath(), background)
	gdenticon.FillPath(result, geometry.Outline, outline)
	inner := gdenticon.TransformPath(geometry.Outline, gdenticon.Point{X: .5, Y: .43}, 0.988, 0.992)
	gdenticon.FillPath(result, inner, fill)
	return result
}

// constrainHead enforces relationships between adjacent head regions.
func constrainHead(params HeadParams) HeadParams {
	if params.Style == StyleMoe {
		params.TotalHeight = clamp(params.TotalHeight, 0.465, 0.535)
		params.CranialWidth = clamp(params.CranialWidth, 0.475, 0.550)
		params.JawTransition = clamp(params.JawTransition, 0.700, 0.785)
		params.ChinLength = clamp(params.ChinLength, 0.024, 0.042)
	} else {
		params.TotalHeight = clamp(params.TotalHeight, 0.490, 0.570)
		params.CranialWidth = clamp(params.CranialWidth, 0.400, 0.475)
		params.JawTransition = clamp(params.JawTransition, 0.695, 0.780)
		params.ChinLength = clamp(params.ChinLength, 0.026, 0.047)
	}
	params.ForeheadWidth = clamp(params.ForeheadWidth, params.CranialWidth*0.98, params.CranialWidth*0.995)
	params.TempleWidth = clamp(params.TempleWidth, params.CranialWidth*0.985, params.CranialWidth*0.998)
	params.CheekWidth = clamp(params.CheekWidth, params.TempleWidth*0.965, params.TempleWidth*0.995)
	params.JawWidth = clamp(params.JawWidth, params.CheekWidth*0.68, params.CheekWidth*0.88)
	params.ChinWidth = clamp(params.ChinWidth, params.JawWidth*0.45, params.JawWidth*0.66)
	maxChinLength := params.TotalHeight * (1 - params.JawTransition) * 0.42
	params.ChinLength = math.Min(params.ChinLength, maxChinLength)
	return params
}

// applyHeadProfile biases continuous parameters toward one natural silhouette family.
func applyHeadProfile(params HeadParams, profile headProfile) HeadParams {
	if params.Style == StyleMoe {
		switch profile {
		case headProfileRound:
			params.TotalHeight -= 0.020
			params.CranialWidth += 0.012
			params.CheekWidth += 0.016
			params.JawWidth += 0.022
			params.ChinWidth += 0.020
			params.JawTransition += 0.012
		case headProfileOval:
			params.JawWidth += 0.010
			params.ChinWidth += 0.010
		case headProfileLong:
			params.TotalHeight += 0.016
			params.CranialWidth -= 0.010
			params.JawWidth -= 0.012
			params.ChinWidth -= 0.010
		}
		return params
	}

	switch profile {
	case headProfileRound:
		params.TotalHeight -= 0.025
		params.CranialWidth += 0.015
		params.CheekWidth += 0.015
		params.JawWidth += 0.025
		params.ChinWidth += 0.020
		params.JawTransition += 0.015
	case headProfileOval:
		params.JawWidth += 0.008
		params.ChinWidth += 0.008
	case headProfileLong:
		params.TotalHeight += 0.025
		params.CranialWidth -= 0.015
		params.CheekWidth -= 0.008
		params.ChinLength += 0.005
		params.JawTransition -= 0.005
	case headProfileSquare:
		params.TotalHeight -= 0.005
		params.JawWidth += 0.035
		params.ChinWidth += 0.030
		params.JawTransition -= 0.020
	case headProfileTapered:
		params.TotalHeight += 0.005
		params.CranialWidth += 0.010
		params.CheekWidth += 0.010
		params.JawWidth -= 0.025
		params.ChinWidth -= 0.020
		params.JawTransition -= 0.015
	}
	return params
}

// sample maps one deterministic domain sample into [minimum, maximum].
func sample(source seed, index uint32, minimum, maximum float64) float64 {
	return minimum + (maximum-minimum)*source.unit(index)
}

// clamp restricts value to [minimum, maximum].
func clamp(value, minimum, maximum float64) float64 {
	return math.Max(minimum, math.Min(maximum, value))
}

// fullCanvasPath returns a normalized rectangle covering the output image.
func fullCanvasPath() gdenticon.Path {
	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{})
	path.LineTo(gdenticon.Point{X: 1})
	path.LineTo(gdenticon.Point{X: 1, Y: 1})
	path.LineTo(gdenticon.Point{Y: 1})
	path.Close()
	return path
}
