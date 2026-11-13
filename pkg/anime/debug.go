// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"image"
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/anime/construction"
	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

var cranialGuideColor = color.RGBA{R: 158, G: 158, B: 164, A: 255} // debug guide color: cranial reference, gray
var centerGuideColor = color.RGBA{R: 216, G: 62, B: 62, A: 255}    // debug guide color: facial center, red
var eyeGuideColor = color.RGBA{R: 52, G: 112, B: 214, A: 255}      // debug guide color: eye baseline, blue
var noseGuideColor = color.RGBA{R: 49, G: 151, B: 87, A: 255}      // debug guide color: nose baseline, green
var mouthGuideColor = color.RGBA{R: 224, G: 142, B: 37, A: 255}    // debug guide color: mouth baseline, orange

// RenderDebug rasterizes one formal head and overlays its construction guides.
func RenderDebug(avatar Avatar, size int) *image.RGBA {
	result := RenderAvatar(avatar, size)
	drawDashedGuide(result, avatar.Construction.Cranial, cranialGuideColor)
	drawDashedGuide(result, avatar.Construction.CenterLine, centerGuideColor)
	drawDashedGuide(result, avatar.Construction.Eyes, eyeGuideColor)
	drawDashedGuide(result, avatar.Construction.Nose, noseGuideColor)
	drawDashedGuide(result, avatar.Construction.Mouth, mouthGuideColor)
	drawGuideAnchor(result, avatar.Construction.EyeCenter, eyeGuideColor)
	drawGuideAnchor(result, avatar.Construction.NoseCenter, noseGuideColor)
	drawGuideAnchor(result, avatar.Construction.MouthCenter, mouthGuideColor)
	drawGuideAnchor(result, avatar.Construction.ChinCenter, centerGuideColor)
	return result
}

// drawDashedGuide renders sampled guide points without changing their geometry.
func drawDashedGuide(destination *image.RGBA, curve construction.Curve, fill color.Color) {
	radius := 1.15 / float64(destination.Bounds().Dx())
	for index, point := range curve.Points {
		if index%8 >= 5 {
			continue
		}
		gdenticon.FillPath(destination, gdenticon.EllipsePath(point, radius, radius), fill)
	}
}

// drawGuideAnchor marks one reusable facial-layout intersection.
func drawGuideAnchor(destination *image.RGBA, point gdenticon.Point, fill color.Color) {
	radius := 2.1 / float64(destination.Bounds().Dx())
	gdenticon.FillPath(destination, gdenticon.EllipsePath(point, radius, radius), fill)
}
