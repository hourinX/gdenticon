// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyes

import (
	"image"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

var highlightColor = color.RGBA{R: 255, G: 253, B: 250, A: 245}    // eye highlight color: warm white reflection
var controlLineColor = color.RGBA{R: 45, G: 116, B: 210, A: 255}   // eye debug color: Bezier control polygon, blue
var anchorColor = color.RGBA{R: 218, G: 55, B: 67, A: 255}         // eye debug color: Bezier anchors, red
var controlColor = color.RGBA{R: 47, G: 157, B: 87, A: 255}        // eye debug color: Bezier controls, green
var openingDebugColor = color.RGBA{R: 205, G: 226, B: 244, A: 255} // eye debug color: hidden opening fill, pale blue

// Render draws both eyes using their explicit occlusion order.
func Render(destination *image.RGBA, pair Pair) {
	renderEye(destination, pair.Left, pair.Params)
	renderEye(destination, pair.Right, pair.Params)
}

// RenderConnectedInnerDebug recreates the former shared-inner-anchor ink for comparison.
func RenderConnectedInnerDebug(destination *image.RGBA, pair Pair) {
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		renderInterior(destination, geometry, pair.Params)
		var path gdenticon.Path
		path.MoveTo(geometry.UpperFront[0].Start)
		path.CubicTo(geometry.UpperFront[0].Control1, geometry.UpperFront[0].Control2, geometry.UpperFront[0].End)
		path.CubicTo(geometry.UpperFront[1].Control1, geometry.UpperFront[1].Control2, geometry.UpperFront[1].End)
		path.LineTo(geometry.UpperBack[1].End)
		path.CubicTo(geometry.UpperBack[1].Control2, geometry.UpperBack[1].Control1, geometry.UpperBack[1].Start)
		path.CubicTo(geometry.UpperBack[0].Control2, geometry.UpperBack[0].Control1, geometry.UpperBack[0].Start)
		path.Close()
		gdenticon.FillPath(destination, path, pair.Params.LineColor)
		for _, line := range geometry.LowerLines {
			gdenticon.FillPath(destination, line, pair.Params.LineColor)
		}
	}
}

// RenderLineArt draws only the open visible eyelid and integrated lash topology.
func RenderLineArt(destination *image.RGBA, pair Pair) {
	renderLineArt(destination, pair.Left, pair.Params)
	renderLineArt(destination, pair.Right, pair.Params)
}

// RenderScleraOnly draws skin transitions, eye whites and lids without iris details.
func RenderScleraOnly(destination *image.RGBA, pair Pair) {
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		gdenticon.FillPath(destination, geometry.LowerShade, pair.Params.LowerShadeColor)
		gdenticon.FillPath(destination, geometry.OpeningPath, pair.Params.ScleraColor)
		for _, shade := range geometry.ScleraShade {
			gdenticon.FillPathClipped(destination, shade, geometry.OpeningPath, pair.Params.ScleraShadowColor)
		}
		renderLineArt(destination, geometry, pair.Params)
	}
}

// RenderUpperInk draws only the primary upper-lid and lash silhouettes.
func RenderUpperInk(destination *image.RGBA, pair Pair) {
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		for _, ink := range geometry.UpperInk {
			gdenticon.FillPath(destination, ink, pair.Params.LineColor)
		}
	}
}

// RenderOpeningDebug draws only the hidden closed opening used by clipping.
func RenderOpeningDebug(destination *image.RGBA, pair Pair) {
	gdenticon.FillPath(destination, pair.Left.OpeningPath, openingDebugColor)
	gdenticon.FillPath(destination, pair.Right.OpeningPath, openingDebugColor)
}

// RenderLowerLines draws only the independent discontinuous lower-lid hints.
func RenderLowerLines(destination *image.RGBA, pair Pair) {
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		for _, line := range geometry.LowerLines {
			gdenticon.FillPath(destination, line, pair.Params.LowerLineColor)
		}
	}
}

// RenderControlDebug draws upper-lid control polygons, controls and anchors.
func RenderControlDebug(destination *image.RGBA, pair Pair) {
	RenderUpperInk(destination, pair)
	for _, geometry := range []Geometry{pair.Left, pair.Right} {
		for _, curve := range geometry.UpperFront {
			drawDebugLine(destination, curve.Start, curve.Control1, controlLineColor)
			drawDebugLine(destination, curve.Control1, curve.Control2, controlLineColor)
			drawDebugLine(destination, curve.Control2, curve.End, controlLineColor)
			drawDebugPoint(destination, curve.Start, anchorColor, 2.4)
			drawDebugPoint(destination, curve.End, anchorColor, 2.4)
			drawDebugPoint(destination, curve.Control1, controlColor, 1.8)
			drawDebugPoint(destination, curve.Control2, controlColor, 1.8)
		}
	}
}

// renderEye draws sclera, clipped iris layers, lids and lashes in order.
func renderEye(destination *image.RGBA, geometry Geometry, params Params) {
	renderInterior(destination, geometry, params)
	renderLineArt(destination, geometry, params)
}

// renderInterior draws the clipped eye-white, iris, pupil and reflections.
func renderInterior(destination *image.RGBA, geometry Geometry, params Params) {
	gdenticon.FillPath(destination, geometry.LowerShade, params.LowerShadeColor)
	gdenticon.FillPath(destination, geometry.OpeningPath, params.ScleraColor)
	for _, shade := range geometry.ScleraShade {
		gdenticon.FillPathClipped(destination, shade, geometry.OpeningPath, params.ScleraShadowColor)
	}
	gdenticon.FillPathClipped(destination, geometry.IrisOuter, geometry.OpeningPath, params.IrisOuterColor)
	gdenticon.FillPathClipped(destination, geometry.IrisBase, geometry.OpeningPath, params.IrisBaseColor)
	gdenticon.FillPathClipped(destination, geometry.IrisShadow, geometry.OpeningPath, params.IrisShadowColor)
	gdenticon.FillPathClipped(destination, geometry.IrisLight, geometry.OpeningPath, params.IrisLightColor)
	gdenticon.FillPathClipped(destination, geometry.Pupil, geometry.OpeningPath, params.PupilColor)
	for _, texture := range geometry.Textures {
		gdenticon.FillPathClipped(destination, texture, geometry.OpeningPath, params.IrisShadowColor)
	}
	for _, highlight := range geometry.Highlights {
		gdenticon.FillPathClipped(destination, highlight, geometry.OpeningPath, highlightColor)
	}
}

// renderLineArt draws only visible ink and never outlines the hidden opening.
func renderLineArt(destination *image.RGBA, geometry Geometry, params Params) {
	for _, ink := range geometry.UpperInk {
		gdenticon.FillPath(destination, ink, params.LineColor)
	}
	for _, line := range geometry.LowerLines {
		gdenticon.FillPath(destination, line, params.LowerLineColor)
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
