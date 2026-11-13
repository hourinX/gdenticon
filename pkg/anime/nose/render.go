// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package nose

import (
	"image"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Render draws the optional shadow followed by the nose-tip mark.
func Render(destination *image.RGBA, geometry Geometry, params Params) {
	if len(geometry.Shadow.Commands) > 0 {
		gdenticon.FillPath(destination, geometry.Shadow, params.ShadowColor)
	}
	gdenticon.FillPath(destination, geometry.Mark, params.MarkColor)
}
