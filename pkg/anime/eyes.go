// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import "github.com/hourinX/gdenticon/v2/pkg/anime/eyes"

// buildEyes derives layered eye geometry from its independent Seed domain and
// the established facial construction system.
func buildEyes(root seed, style Style, head HeadParams, guides HeadConstruction) EyesGeometry {
	entropy := [32]byte(root.derive("eyes"))
	return eyes.Generate(entropy, eyes.Style(style), eyes.Layout{
		Center:     guides.EyeCenter,
		FaceWidth:  head.CheekWidth,
		HeadHeight: head.TotalHeight,
	})
}
