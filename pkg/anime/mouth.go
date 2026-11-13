// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import "github.com/hourinX/gdenticon/v2/pkg/anime/mouth"

// buildMouth derives one restrained mouth from its independent Seed domain and facial guides.
func buildMouth(root seed, style Style, head HeadParams, guides HeadConstruction, eyeGeometry EyesGeometry) MouthGeometry {
	entropy := [32]byte(root.derive("mouth"))
	geometry, params := mouth.Generate(entropy, mouth.Style(style), mouth.Layout{
		Center:     guides.MouthCenter,
		FaceWidth:  head.CheekWidth,
		HeadHeight: head.TotalHeight,
		LineColor:  eyeGeometry.Params.LineColor,
	})
	return MouthGeometry{Geometry: geometry, Params: params}
}
