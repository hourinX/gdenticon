// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package hair

import (
	"image"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// RenderCap draws only the completed first-stage Hair Cap layer.
func RenderCap(destination *image.RGBA, result Result) {
	gdenticon.FillPath(destination, result.Geometry.Cap, result.Params.BaseColor)
}
