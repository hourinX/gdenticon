// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import "github.com/hourinX/gdenticon/v2/pkg/anime/eyebrows"

// buildEyebrows derives eyebrow geometry from its independent Seed domain and established eyes.
func buildEyebrows(root seed, style Style, eyeGeometry EyesGeometry) EyebrowsGeometry {
	entropy := [32]byte(root.derive("eyebrows"))
	return eyebrows.Generate(entropy, eyebrows.Style(style), eyeGeometry)
}
