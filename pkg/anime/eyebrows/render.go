// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyebrows

import (
	"image"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

var controlLineColor = color.RGBA{R: 45, G: 116, B: 210, A: 255} // eyebrow debug color: control polygon, blue
var anchorColor = color.RGBA{R: 218, G: 55, B: 67, A: 255}       // eyebrow debug color: anchors, red
var controlColor = color.RGBA{R: 47, G: 157, B: 87, A: 255}      // eyebrow debug color: controls, green

// Render draws both filled eyebrows.
func Render(destination *image.RGBA, pair Pair) {
	gdenticon.FillPath(destination, pair.Left.Shape, pair.Params.Color)
	gdenticon.FillPath(destination, pair.Right.Shape, pair.Params.Color)
}

// RenderControlDebug draws eyebrows with their local Bezier anchors and handles.
func RenderControlDebug(destination *image.RGBA, pair Pair) {
	Render(destination, pair)
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		drawDebugLine(destination, geometry.Base.Start, geometry.Base.Control1, controlLineColor)
		drawDebugLine(destination, geometry.Base.Control1, geometry.Base.Control2, controlLineColor)
		drawDebugLine(destination, geometry.Base.Control2, geometry.Base.End, controlLineColor)
		drawDebugPoint(destination, geometry.Base.Start, anchorColor, 2.4)
		drawDebugPoint(destination, geometry.Base.End, anchorColor, 2.4)
		drawDebugPoint(destination, geometry.Base.Control1, controlColor, 1.8)
		drawDebugPoint(destination, geometry.Base.Control2, controlColor, 1.8)
	}
}

// drawDebugLine draws one thin normalized quadrilateral between two points.
func drawDebugLine(destination *image.RGBA, start, end gdenticon.Point, fill color.Color) {
	dx, dy := end.X-start.X, end.Y-start.Y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	half := 0.65 / float64(destination.Bounds().Dx())
	nx, ny := -dy/length*half, dx/length*half
	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{X: start.X + nx, Y: start.Y + ny})
	path.LineTo(gdenticon.Point{X: end.X + nx, Y: end.Y + ny})
	path.LineTo(gdenticon.Point{X: end.X - nx, Y: end.Y - ny})
	path.LineTo(gdenticon.Point{X: start.X - nx, Y: start.Y - ny})
	path.Close()
	gdenticon.FillPath(destination, path, fill)
}

// drawDebugPoint marks one normalized Bezier anchor or control point.
func drawDebugPoint(destination *image.RGBA, point gdenticon.Point, fill color.Color, pixels float64) {
	radius := pixels / float64(destination.Bounds().Dx())
	gdenticon.FillPath(destination, gdenticon.EllipsePath(point, radius, radius), fill)
}
