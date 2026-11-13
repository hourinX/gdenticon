// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/anime/nose"
)

// buildNose derives minimal nose geometry from its independent Seed domain and facial guides.
func buildNose(root seed, style Style, head HeadParams, guides HeadConstruction, eyeGeometry EyesGeometry) NoseGeometry {
	entropy := [32]byte(root.derive("nose"))
	geometry, params := nose.Generate(entropy, nose.Style(style), nose.Layout{
		Center:     guides.NoseCenter,
		EyeWidth:   eyeGeometry.Params.Width,
		FaceWidth:  head.CheekWidth,
		HeadHeight: head.TotalHeight,
		SkinColor:  color.RGBA{R: 245, G: 220, B: 203, A: 255},
	})
	return NoseGeometry{Geometry: geometry, Params: params}
}
