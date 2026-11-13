// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package mouth

import (
	"image"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Render draws one mouth using line or cavity color according to its topology.
func Render(destination *image.RGBA, geometry Geometry, params Params) {
	fill := params.LineColor
	if params.Shape == SlightOpen || params.Shape == SoftSurprise {
		fill = params.CavityColor
	}
	gdenticon.FillPath(destination, geometry.Path, fill)
}
