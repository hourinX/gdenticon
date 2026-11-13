// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyebrows

import (
	"crypto/sha256"
	"encoding/binary"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/anime/eyes"
	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// source provides stable samples inside the independent eyebrows Seed domain.
type source [sha256.Size]byte

// Generate resolves one coordinated eyebrow pair relative to established eyes.
func Generate(entropy [sha256.Size]byte, style Style, eyePair eyes.Pair) Pair {
	random := source(entropy)
	params := generateParams(random, style, eyePair.Params.LineColor)
	return Pair{
		Params: params,
		Left:   buildBrow(eyePair.Left, -1, eyePair.Params, params),
		Right:  buildBrow(eyePair.Right, 1, eyePair.Params, params),
	}
}

// generateParams maps Style and Seed onto a bounded eyebrow parameter space.
func generateParams(random source, style Style, lineColor color.RGBA) Params {
	params := Params{
		LengthRatio:    between(random, 0, 0.96, 1.10),
		GapRatio:       between(random, 1, 0.18, 0.34),
		HorizontalBias: between(random, 2, -0.035, 0.035),
		ArchRatio:      between(random, 3, 0.075, 0.145),
		PeakBias:       between(random, 8, -0.22, 0.22),
		TiltRatio:      between(random, 4, -0.018, 0.018),
		ThicknessRatio: between(random, 5, 0.075, 0.115),
		InnerScale:     between(random, 6, 0.82, 1.08),
		Color:          deriveColor(lineColor, between(random, 7, 1.08, 1.38)),
	}
	if style == StyleMoe {
		params.LengthRatio = between(random, 0, 0.86, 1.02)
		params.GapRatio = between(random, 1, 0.12, 0.27)
		params.ArchRatio = between(random, 3, 0.085, 0.165)
		params.PeakBias = between(random, 8, -0.28, 0.28)
		params.TiltRatio = between(random, 4, -0.022, 0.022)
		params.ThicknessRatio = between(random, 5, 0.085, 0.130)
	}
	return params
}

// deriveColor keeps eyebrow color in the eye-line family with bounded lightness variation.
func deriveColor(source color.RGBA, scale float64) color.RGBA {
	channel := func(value uint8) uint8 {
		return uint8(math.Min(255, math.Round(float64(value)*scale)))
	}
	return color.RGBA{R: channel(source.R), G: channel(source.G), B: channel(source.B), A: 255}
}

// buildBrow derives eyebrow anchors from one eye's upper-lid geometry.
func buildBrow(eye eyes.Geometry, outward float64, eyeParams eyes.Params, params Params) Geometry {
	topY := upperLidTop(eye)
	length := eyeParams.Width * params.LengthRatio
	center := gdenticon.Point{
		X: eye.Center.X + outward*eyeParams.Width*params.HorizontalBias,
		Y: topY - eyeParams.Height*params.GapRatio,
	}
	eyeTilt := (eye.UpperFront[0].Start.Y - eye.UpperFront[1].End.Y) / eyeParams.Height
	browTilt := clamp(eyeTilt*0.68+params.TiltRatio, -0.075, 0.075)
	inner := gdenticon.Point{X: center.X - outward*length/2, Y: center.Y + eyeParams.Height*browTilt/2}
	outer := gdenticon.Point{X: center.X + outward*length/2, Y: center.Y - eyeParams.Height*browTilt/2}
	arch := eyeParams.Height * params.ArchRatio
	innerHandle := 0.29 + params.PeakBias*0.10
	outerHandle := 0.29 - params.PeakBias*0.10
	base := gdenticon.CubicBezier{
		Start:    inner,
		Control1: gdenticon.Point{X: inner.X + outward*length*innerHandle, Y: center.Y - arch*(0.86-params.PeakBias*0.20)},
		Control2: gdenticon.Point{X: outer.X - outward*length*outerHandle, Y: center.Y - arch*(1.08+params.PeakBias*0.20)},
		End:      outer,
	}
	thickness := eyeParams.Height * params.ThicknessRatio
	return Geometry{Center: center, Base: base, Shape: eyebrowShape(base, thickness, params.InnerScale)}
}

// clamp confines a generated value to the supplied inclusive interval.
func clamp(value, minimum, maximum float64) float64 {
	return math.Max(minimum, math.Min(maximum, value))
}

// upperLidTop returns the visible eye body's highest point without using lash tips.
func upperLidTop(eye eyes.Geometry) float64 {
	top := eye.UpperFront[0].Start.Y
	for _, curve := range eye.UpperFront {
		for index := range 33 {
			top = math.Min(top, curve.PointAt(float64(index)/32).Y)
		}
	}
	return top
}

// eyebrowShape builds a filled brow with a substantial head and tapered tail.
func eyebrowShape(base gdenticon.CubicBezier, thickness, innerScale float64) gdenticon.Path {
	innerTop := gdenticon.Point{X: base.Start.X, Y: base.Start.Y - thickness*innerScale*0.45}
	innerBottom := gdenticon.Point{X: base.Start.X, Y: base.Start.Y + thickness*innerScale*0.55}
	var path gdenticon.Path
	path.MoveTo(innerTop)
	path.CubicTo(
		gdenticon.Point{X: base.Control1.X, Y: base.Control1.Y - thickness*0.48},
		gdenticon.Point{X: base.Control2.X, Y: base.Control2.Y - thickness*0.28}, base.End,
	)
	path.CubicTo(
		gdenticon.Point{X: base.Control2.X, Y: base.Control2.Y + thickness*0.30},
		gdenticon.Point{X: base.Control1.X, Y: base.Control1.Y + thickness*0.52}, innerBottom,
	)
	path.Close()
	return path
}

// unit returns a deterministic floating-point sample in [0, 1).
func (s source) unit(index uint32) float64 {
	var counter [4]byte
	binary.BigEndian.PutUint32(counter[:], index)
	data := append(append(make([]byte, 0, len(s)+len(counter)), s[:]...), counter[:]...)
	digest := sha256.Sum256(data)
	value := binary.BigEndian.Uint64(digest[:8]) >> 11
	return float64(value) / float64(uint64(1)<<53)
}

// between maps one deterministic sample into the supplied interval.
func between(s source, index uint32, minimum, maximum float64) float64 {
	return minimum + (maximum-minimum)*s.unit(index)
}
