// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import "github.com/hourinX/gdenticon/v2/pkg/anime/hair"

// buildHair resolves the independent deterministic Hair Cap domain.
func buildHair(root seed, style Style, head HeadParams) HairGeometry {
	entropy := [32]byte(root.derive("hair"))
	return hair.Generate(entropy, hair.Style(style), hair.Layout{
		CenterX:       head.CenterX,
		TopY:          head.TopY,
		HeadHeight:    head.TotalHeight,
		CranialWidth:  head.CranialWidth,
		ForeheadWidth: head.ForeheadWidth,
		TempleWidth:   head.TempleWidth,
	})
}
