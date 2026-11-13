// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package eyes

import (
	"crypto/sha256"
	"encoding/binary"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// source provides stable samples inside the independent eyes Seed domain.
type source [sha256.Size]byte

// upperLidGeometry is the shared source for visible ink and the opening ceiling.
type upperLidGeometry struct {
	frontInner gdenticon.CubicBezier
	frontOuter gdenticon.CubicBezier
	backInner  gdenticon.CubicBezier
	backOuter  gdenticon.CubicBezier
	wingTip    gdenticon.Point
}

var irisPalettes = [...][4]color.RGBA{ // eye palette: outer, base, shadow and light colors
	{{R: 48, G: 68, B: 91, A: 255}, {R: 73, G: 145, B: 183, A: 255}, {R: 40, G: 77, B: 112, A: 255}, {R: 122, G: 205, B: 222, A: 255}},
	{{R: 76, G: 42, B: 53, A: 255}, {R: 174, G: 75, B: 95, A: 255}, {R: 100, G: 39, B: 62, A: 255}, {R: 235, G: 142, B: 151, A: 255}},
	{{R: 56, G: 66, B: 45, A: 255}, {R: 112, G: 151, B: 82, A: 255}, {R: 58, G: 91, B: 55, A: 255}, {R: 174, G: 211, B: 121, A: 255}},
	{{R: 71, G: 51, B: 40, A: 255}, {R: 166, G: 112, B: 67, A: 255}, {R: 96, G: 57, B: 42, A: 255}, {R: 226, G: 174, B: 105, A: 255}},
	{{R: 62, G: 48, B: 86, A: 255}, {R: 132, G: 99, B: 177, A: 255}, {R: 75, G: 54, B: 114, A: 255}, {R: 192, G: 158, B: 224, A: 255}},
}

// Generate resolves character-level parameters and coordinated mirrored eyes.
func Generate(entropy [sha256.Size]byte, style Style, layout Layout) Pair {
	random := source(entropy)
	params := generateParams(random, style, layout)
	leftCenter := gdenticon.Point{X: layout.Center.X - (params.Gap+params.Width)/2, Y: layout.Center.Y}
	rightCenter := gdenticon.Point{X: layout.Center.X + (params.Gap+params.Width)/2, Y: layout.Center.Y}
	return Pair{
		Params: params,
		Left:   buildEye(leftCenter, -1, params),
		Right:  buildEye(rightCenter, 1, params),
	}
}

// generateParams maps Style and Seed onto a bounded eye parameter space.
func generateParams(random source, style Style, layout Layout) Params {
	width := between(random, 0, layout.FaceWidth*0.275, layout.FaceWidth*0.315)
	height := between(random, 1, layout.HeadHeight*0.165, layout.HeadHeight*0.195)
	gap := between(random, 2, layout.FaceWidth*0.125, layout.FaceWidth*0.170)
	middleThickness := between(random, 17, height*0.105, height*0.145)
	innerThickness := middleThickness * between(random, 6, 0.42, 0.58)
	outerThickness := middleThickness * between(random, 18, 0.72, 0.92)
	lowerThickness := between(random, 7, height*0.025, height*0.045)
	irisWidth := width * between(random, 8, 0.46, 0.54)
	irisHeight := height * between(random, 9, 1.18, 1.38)
	eyeAperture := height * between(random, 27, 0.88, 1.02)
	lowerLidDepth := width * between(random, 30, 0.090, 0.120)
	irisVisibility := between(random, 28, 0.82, 0.92)
	lashCount := 1 + random.choice(14, 2)
	textureCount := 1 + random.choice(16, 2)
	if style == StyleMoe {
		width = between(random, 0, layout.FaceWidth*0.295, layout.FaceWidth*0.340)
		height = between(random, 1, layout.HeadHeight*0.205, layout.HeadHeight*0.245)
		gap = between(random, 2, layout.FaceWidth*0.105, layout.FaceWidth*0.145)
		middleThickness = between(random, 17, height*0.125, height*0.175)
		innerThickness = middleThickness * between(random, 6, 0.44, 0.60)
		outerThickness = middleThickness * between(random, 18, 0.74, 0.94)
		lowerThickness = between(random, 7, height*0.030, height*0.055)
		irisWidth = width * between(random, 8, 0.54, 0.63)
		irisHeight = height * between(random, 9, 1.22, 1.44)
		eyeAperture = height * between(random, 27, 0.98, 1.16)
		lowerLidDepth = width * between(random, 30, 0.105, 0.140)
		irisVisibility = between(random, 28, 0.88, 0.98)
		lashCount = 1 + random.choice(14, 2)
		textureCount = 2 + random.choice(16, 2)
	}
	palette := irisPalettes[random.choice(15, len(irisPalettes))]
	return Params{
		Width: width, Height: height, EyeAperture: eyeAperture, LowerLidDepth: lowerLidDepth, IrisVisibility: irisVisibility, Gap: gap,
		Tilt:              between(random, 3, -height*0.11, height*0.11),
		UpperTransition:   between(random, 4, 0.58, 0.66),
		InnerUpperCurve:   between(random, 19, 0.35, 0.62),
		OuterUpperCurve:   between(random, 20, 0.90, 1.18),
		LowerCurve:        between(random, 5, 0.72, 0.98),
		InnerThickness:    innerThickness,
		MiddleThickness:   middleThickness,
		OuterThickness:    outerThickness,
		LowerThickness:    lowerThickness,
		OuterWingLength:   between(random, 21, width*0.105, width*0.150),
		OuterWingLift:     between(random, 22, -height*0.030, height*0.010),
		UpperVisibleStart: between(random, 26, 0.045, 0.080),
		LowerLashCount:    1 + random.choice(29, 2),
		IrisWidth:         irisWidth, IrisHeight: irisHeight,
		IrisOffsetX: between(random, 10, -width*0.025, width*0.025),
		IrisOffsetY: between(random, 11, -height*0.025, height*0.025),
		PupilScale:  between(random, 12, 0.28, 0.36), LashCount: lashCount, TextureCount: textureCount,
		HighlightVariant:  random.choice(13, 3),
		ScleraColor:       color.RGBA{R: 250, G: 249, B: 247, A: 255},
		ScleraShadowColor: color.RGBA{R: 232, G: 226, B: 230, A: 255},
		LineColor:         color.RGBA{R: 55, G: 43, B: 50, A: 255},
		LowerLineColor:    color.RGBA{R: 151, G: 116, B: 123, A: 255},
		LowerShadeColor:   color.RGBA{R: 240, G: 205, B: 194, A: 255},
		IrisOuterColor:    palette[0], IrisBaseColor: palette[1], IrisShadowColor: palette[2], IrisLightColor: palette[3],
		PupilColor: color.RGBA{R: 31, G: 24, B: 31, A: 255},
	}
}

// buildEye builds one eye while mirroring only its anatomical orientation.
func buildEye(center gdenticon.Point, outward float64, params Params) Geometry {
	inner := gdenticon.Point{X: center.X - outward*params.Width/2, Y: center.Y + params.Tilt/2}
	outer := gdenticon.Point{X: center.X + outward*params.Width/2, Y: center.Y + params.Height*0.015 - params.Tilt/2}
	lid := buildUpperLidGeometry(inner, outer, center, outward, params)
	lowerLid := buildLowerLidGeometry(inner, outer, center, outward, params)
	opening := openingPath(lid, lowerLid, inner, outer, center, outward, params)
	openingHeight := openingVerticalSpan(lid, lowerLid, params)
	irisCenter := gdenticon.Point{
		X: center.X + params.IrisOffsetX,
		Y: center.Y + openingHeight*0.33 + params.IrisOffsetY,
	}
	irisHeight := openingHeight * params.IrisVisibility
	irisOuter := gdenticon.EllipsePath(irisCenter, params.IrisWidth/2, irisHeight/2)
	irisBase := gdenticon.EllipsePath(irisCenter, params.IrisWidth*0.44, irisHeight*0.46)
	pupil := gdenticon.EllipsePath(irisCenter, params.IrisWidth*params.PupilScale/2, irisHeight*params.PupilScale/2)
	resolvedParams := params
	resolvedParams.IrisHeight = irisHeight
	return Geometry{
		Center:      center,
		OpeningPath: opening,
		UpperFront:  [2]gdenticon.CubicBezier{lid.frontInner, lid.frontOuter},
		UpperBack:   [2]gdenticon.CubicBezier{lid.backInner, lid.backOuter},
		LowerBase:   lowerLid,
		UpperInk:    upperInkPaths(lid, outward, params),
		LowerLines:  lowerLinePaths(lowerLid, params),
		ScleraShade: upperScleraShadePaths(lid, params),
		LowerShade:  lowerSkinShadePath(lowerLid, params),
		IrisOuter:   irisOuter, IrisBase: irisBase,
		IrisShadow: irisBandPath(irisCenter, params.IrisWidth*0.44, irisHeight*0.46, -0.15),
		IrisLight:  irisBandPath(irisCenter, params.IrisWidth*0.38, irisHeight*0.40, 0.48),
		Pupil:      pupil,
		Textures:   texturePaths(irisCenter, resolvedParams, outward),
		Highlights: highlightPaths(irisCenter, resolvedParams, outward),
	}
}

// buildLowerLidGeometry creates the independent shallow lower aperture curve.
func buildLowerLidGeometry(inner, outer, center gdenticon.Point, outward float64, params Params) gdenticon.CubicBezier {
	baseline := center.Y + params.EyeAperture*params.LowerCurve*0.70
	innerLower := gdenticon.Point{X: inner.X + outward*params.Width*0.140, Y: baseline - params.EyeAperture*0.055}
	outerLower := gdenticon.Point{X: outer.X - outward*params.Width*0.125, Y: baseline - params.EyeAperture*0.070}
	return gdenticon.CubicBezier{
		Start:    innerLower,
		Control1: gdenticon.Point{X: center.X - outward*params.Width*0.20, Y: baseline + params.LowerLidDepth},
		Control2: gdenticon.Point{X: center.X + outward*params.Width*0.22, Y: baseline + params.LowerLidDepth},
		End:      outerLower,
	}
}

// buildUpperLidGeometry creates one smooth lid and its variable-thickness underside.
func buildUpperLidGeometry(inner, outer, center gdenticon.Point, outward float64, params Params) upperLidGeometry {
	archHeight := params.Width * (0.075 + params.InnerUpperCurve*0.050)
	archY := center.Y - archHeight
	front := gdenticon.CubicBezier{
		Start:    inner,
		Control1: gdenticon.Point{X: inner.X + outward*params.Width*0.30, Y: archY},
		Control2: gdenticon.Point{X: outer.X - outward*params.Width*0.31, Y: archY - params.Height*0.018*params.OuterUpperCurve},
		End:      outer,
	}
	frontInner, frontOuter := splitCubic(front, params.UpperTransition)
	innerBack := gdenticon.Point{X: inner.X + outward*params.Width*0.008, Y: inner.Y + params.InnerThickness}
	outerBack := gdenticon.Point{X: outer.X - outward*params.Width*0.012, Y: outer.Y + params.OuterThickness}
	back := gdenticon.CubicBezier{
		Start:    innerBack,
		Control1: gdenticon.Point{X: innerBack.X + outward*params.Width*0.30, Y: archY + params.MiddleThickness*0.58},
		Control2: gdenticon.Point{X: outerBack.X - outward*params.Width*0.31, Y: archY + params.MiddleThickness*0.82},
		End:      outerBack,
	}
	backInner, backOuter := splitCubic(back, params.UpperTransition)
	return upperLidGeometry{
		frontInner: frontInner,
		frontOuter: frontOuter,
		backInner:  backInner,
		backOuter:  backOuter,
		wingTip: gdenticon.Point{
			X: outer.X + outward*params.OuterWingLength,
			Y: outer.Y + params.OuterWingLift*0.30,
		},
	}
}

// splitCubic divides one cubic curve while preserving exact tangent continuity.
func splitCubic(curve gdenticon.CubicBezier, amount float64) (gdenticon.CubicBezier, gdenticon.CubicBezier) {
	p01 := interpolatePoint(curve.Start, curve.Control1, amount)
	p12 := interpolatePoint(curve.Control1, curve.Control2, amount)
	p23 := interpolatePoint(curve.Control2, curve.End, amount)
	p012 := interpolatePoint(p01, p12, amount)
	p123 := interpolatePoint(p12, p23, amount)
	middle := interpolatePoint(p012, p123, amount)
	return gdenticon.CubicBezier{Start: curve.Start, Control1: p01, Control2: p012, End: middle},
		gdenticon.CubicBezier{Start: middle, Control1: p123, Control2: p23, End: curve.End}
}

// openingPath derives its ceiling directly from the upper ink underside.
func openingPath(lid upperLidGeometry, lowerLid gdenticon.CubicBezier, inner, outer, center gdenticon.Point, outward float64, params Params) gdenticon.Path {
	openingInner := cubicTail(lid.backInner, params.UpperVisibleStart)
	innerTop := openingInner.Start
	outerTop := lid.backOuter.End
	var path gdenticon.Path
	path.MoveTo(innerTop)
	appendCubic(&path, openingInner)
	appendCubic(&path, lid.backOuter)
	path.CubicTo(
		gdenticon.Point{X: outerTop.X - outward*params.Width*0.010, Y: outerTop.Y + params.Height*0.13},
		gdenticon.Point{X: lowerLid.End.X + outward*params.Width*0.025, Y: lowerLid.End.Y - params.Height*0.06}, lowerLid.End,
	)
	appendReverseCubic(&path, lowerLid)
	path.CubicTo(
		gdenticon.Point{X: lowerLid.Start.X - outward*params.Width*0.030, Y: lowerLid.Start.Y - params.Height*0.03},
		gdenticon.Point{X: innerTop.X - outward*params.Width*0.010, Y: innerTop.Y + params.Height*0.06}, innerTop,
	)
	path.Close()
	return path
}

// openingVerticalSpan measures the usable vertical space of the final opening.
func openingVerticalSpan(lid upperLidGeometry, lowerLid gdenticon.CubicBezier, params Params) float64 {
	upperY := lid.backInner.Start.Y
	for _, curve := range [...]gdenticon.CubicBezier{lid.backInner, lid.backOuter} {
		for index := range 33 {
			point := curve.PointAt(float64(index) / 32)
			upperY = math.Min(upperY, point.Y)
		}
	}
	lowerY := lowerLid.Start.Y
	for index := range 33 {
		lowerY = math.Max(lowerY, lowerLid.PointAt(float64(index)/32).Y)
	}
	return math.Max(params.Height*0.45, lowerY-upperY)
}

// upperInkPaths fills the space between shared front and back lid boundaries.
func upperInkPaths(lid upperLidGeometry, outward float64, params Params) []gdenticon.Path {
	visibleFront := cubicTail(lid.frontInner, params.UpperVisibleStart)
	visibleBack := cubicTail(lid.backInner, params.UpperVisibleStart)
	visibleBack.Start = visibleFront.Start
	visibleBack.Control1 = interpolatePoint(visibleBack.Start, visibleBack.Control1, 0.35)
	var path gdenticon.Path
	path.MoveTo(visibleFront.Start)
	appendCubic(&path, visibleFront)
	appendCubic(&path, lid.frontOuter)
	path.CubicTo(
		gdenticon.Point{X: lid.frontOuter.End.X + outward*params.OuterWingLength*0.30, Y: lid.frontOuter.End.Y - params.OuterThickness*0.06},
		gdenticon.Point{X: lid.wingTip.X - outward*params.OuterWingLength*0.18, Y: lid.wingTip.Y - params.OuterThickness*0.03}, lid.wingTip,
	)
	path.CubicTo(
		gdenticon.Point{X: lid.wingTip.X - outward*params.OuterWingLength*0.22, Y: lid.wingTip.Y + params.OuterThickness*0.08},
		gdenticon.Point{X: lid.backOuter.End.X + outward*params.OuterWingLength*0.24, Y: lid.backOuter.End.Y - params.OuterThickness*0.04}, lid.backOuter.End,
	)
	appendReverseCubic(&path, lid.backOuter)
	appendReverseCubic(&path, visibleBack)
	path.Close()
	return append([]gdenticon.Path{path}, secondaryInkPaths(lid.frontOuter, params)...)
}

// cubicTail returns the portion of curve from t through its original end.
func cubicTail(curve gdenticon.CubicBezier, t float64) gdenticon.CubicBezier {
	p01 := interpolatePoint(curve.Start, curve.Control1, t)
	p12 := interpolatePoint(curve.Control1, curve.Control2, t)
	p23 := interpolatePoint(curve.Control2, curve.End, t)
	p012 := interpolatePoint(p01, p12, t)
	p123 := interpolatePoint(p12, p23, t)
	p0123 := interpolatePoint(p012, p123, t)
	return gdenticon.CubicBezier{Start: p0123, Control1: p123, Control2: p23, End: curve.End}
}

// interpolatePoint linearly interpolates two normalized geometry points.
func interpolatePoint(start, end gdenticon.Point, amount float64) gdenticon.Point {
	return gdenticon.Point{
		X: start.X + (end.X-start.X)*amount,
		Y: start.Y + (end.Y-start.Y)*amount,
	}
}

// appendCubic appends one cubic in its forward direction.
func appendCubic(path *gdenticon.Path, curve gdenticon.CubicBezier) {
	path.CubicTo(curve.Control1, curve.Control2, curve.End)
}

// appendReverseCubic appends one cubic in its reverse direction.
func appendReverseCubic(path *gdenticon.Path, curve gdenticon.CubicBezier) {
	path.CubicTo(curve.Control2, curve.Control1, curve.Start)
}

// lowerLinePaths derives the visible lid and lashes from one shared lower curve.
func lowerLinePaths(lowerLid gdenticon.CubicBezier, params Params) []gdenticon.Path {
	visible := cubicSegment(lowerLid, 0.14, 0.86)
	paths := []gdenticon.Path{cubicRibbon(visible, params.LowerThickness)}
	return append(paths, lowerLashPaths(lowerLid, params)...)
}

// upperScleraShadePaths creates a restrained shadow immediately below the upper lid.
func upperScleraShadePaths(lid upperLidGeometry, params Params) []gdenticon.Path {
	inner := cubicTail(lid.backInner, params.UpperVisibleStart)
	thickness := params.Height * 0.035
	return []gdenticon.Path{cubicRibbon(inner, thickness), cubicRibbon(lid.backOuter, thickness)}
}

// lowerSkinShadePath creates a thin warm transition on the skin side of the lower lid.
func lowerSkinShadePath(lowerLid gdenticon.CubicBezier, params Params) gdenticon.Path {
	offset := params.LowerThickness * 1.8
	shifted := lowerLid
	shifted.Start.Y += offset
	shifted.Control1.Y += offset
	shifted.Control2.Y += offset
	shifted.End.Y += offset
	return cubicRibbon(cubicSegment(shifted, 0.18, 0.84), params.LowerThickness*2.2)
}

// cubicSegment returns the portion of a cubic curve between two unit positions.
func cubicSegment(curve gdenticon.CubicBezier, start, end float64) gdenticon.CubicBezier {
	_, tail := splitCubic(curve, start)
	segment, _ := splitCubic(tail, (end-start)/(1-start))
	return segment
}

// cubicRibbon creates a thin filled curve whose endpoints taper to zero width.
func cubicRibbon(curve gdenticon.CubicBezier, thickness float64) gdenticon.Path {
	half := thickness / 2
	var path gdenticon.Path
	path.MoveTo(curve.Start)
	path.CubicTo(
		gdenticon.Point{X: curve.Control1.X, Y: curve.Control1.Y - half},
		gdenticon.Point{X: curve.Control2.X, Y: curve.Control2.Y - half}, curve.End,
	)
	path.CubicTo(
		gdenticon.Point{X: curve.Control2.X, Y: curve.Control2.Y + half},
		gdenticon.Point{X: curve.Control1.X, Y: curve.Control1.Y + half}, curve.Start,
	)
	path.Close()
	return path
}

// lowerLashPaths creates short tapered lashes rooted on the lower-lid tangent.
func lowerLashPaths(lowerLid gdenticon.CubicBezier, params Params) []gdenticon.Path {
	paths := make([]gdenticon.Path, params.LowerLashCount)
	for index := range paths {
		t := 0.68 + float64(index)*0.12
		root := lowerLid.PointAt(t)
		tangent := lowerLid.TangentAt(t)
		magnitude := math.Hypot(tangent.X, tangent.Y)
		if magnitude == 0 {
			continue
		}
		tangent.X /= magnitude
		tangent.Y /= magnitude
		length := params.Width * (0.025 + float64(index)*0.008)
		tip := gdenticon.Point{X: root.X + tangent.X*length, Y: root.Y + params.Height*(0.025+float64(index)*0.010)}
		halfBase := params.LowerThickness * 0.55
		normal := gdenticon.Point{X: -tangent.Y, Y: tangent.X}
		var path gdenticon.Path
		path.MoveTo(gdenticon.Point{X: root.X + normal.X*halfBase, Y: root.Y + normal.Y*halfBase})
		path.QuadraticTo(gdenticon.Point{X: root.X + tangent.X*length*0.55, Y: root.Y + params.Height*0.012}, tip)
		path.QuadraticTo(gdenticon.Point{X: root.X + tangent.X*length*0.35, Y: root.Y + params.Height*0.018}, gdenticon.Point{X: root.X - normal.X*halfBase, Y: root.Y - normal.Y*halfBase})
		path.Close()
		paths[index] = path
	}
	return paths
}

// irisBandPath creates one hard-edged cel-shaded iris color region.
func irisBandPath(center gdenticon.Point, radiusX, radiusY, offset float64) gdenticon.Path {
	y := center.Y + radiusY*offset
	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{X: center.X - radiusX, Y: y})
	path.CubicTo(
		gdenticon.Point{X: center.X - radiusX*0.45, Y: y - radiusY*0.12},
		gdenticon.Point{X: center.X + radiusX*0.45, Y: y + radiusY*0.08},
		gdenticon.Point{X: center.X + radiusX, Y: y},
	)
	path.LineTo(gdenticon.Point{X: center.X + radiusX, Y: center.Y - radiusY})
	path.LineTo(gdenticon.Point{X: center.X - radiusX, Y: center.Y - radiusY})
	path.Close()
	if offset > 0 {
		path = gdenticon.TransformPath(path, center, 0.88, -0.58)
	}
	return path
}

// texturePaths creates a restrained set of tapered curved iris accents.
func texturePaths(center gdenticon.Point, params Params, outward float64) []gdenticon.Path {
	paths := make([]gdenticon.Path, params.TextureCount)
	for index := range paths {
		fraction := (float64(index)+1)/float64(params.TextureCount+1) - 0.5
		root := gdenticon.Point{X: center.X + outward*params.IrisWidth*fraction*0.22, Y: center.Y + params.IrisHeight*0.08}
		tip := gdenticon.Point{X: center.X + outward*params.IrisWidth*fraction*0.48, Y: center.Y + params.IrisHeight*0.34}
		width := params.IrisWidth * 0.018
		var path gdenticon.Path
		path.MoveTo(gdenticon.Point{X: root.X - width, Y: root.Y})
		path.CubicTo(
			gdenticon.Point{X: root.X, Y: root.Y + params.IrisHeight*0.10},
			gdenticon.Point{X: tip.X - width, Y: tip.Y - params.IrisHeight*0.08}, tip,
		)
		path.CubicTo(
			gdenticon.Point{X: tip.X + width*0.35, Y: tip.Y - params.IrisHeight*0.07},
			gdenticon.Point{X: root.X + width, Y: root.Y + params.IrisHeight*0.08},
			gdenticon.Point{X: root.X - width, Y: root.Y},
		)
		path.Close()
		paths[index] = path
	}
	return paths
}

// highlightPaths builds a coordinated non-concentric highlight pattern.
func highlightPaths(center gdenticon.Point, params Params, outward float64) []gdenticon.Path {
	mainCenter := gdenticon.Point{X: center.X - outward*params.IrisWidth*0.16, Y: center.Y - params.IrisHeight*0.06}
	main := organicSpot(mainCenter, params.IrisWidth*0.12, params.IrisHeight*0.115, outward)
	secondaryCenter := gdenticon.Point{X: center.X + outward*params.IrisWidth*0.16, Y: center.Y + params.IrisHeight*0.18}
	secondary := organicSpot(secondaryCenter, params.IrisWidth*0.055, params.IrisHeight*0.045, -outward)
	if params.HighlightVariant == 0 {
		return []gdenticon.Path{main}
	}
	return []gdenticon.Path{main, secondary}
}

// organicSpot creates one asymmetric closed cubic highlight.
func organicSpot(center gdenticon.Point, radiusX, radiusY, direction float64) gdenticon.Path {
	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{X: center.X - radiusX, Y: center.Y})
	path.CubicTo(
		gdenticon.Point{X: center.X - radiusX*0.75, Y: center.Y - radiusY},
		gdenticon.Point{X: center.X + radiusX*0.45, Y: center.Y - radiusY*0.85},
		gdenticon.Point{X: center.X + radiusX, Y: center.Y - radiusY*0.10*direction},
	)
	path.CubicTo(
		gdenticon.Point{X: center.X + radiusX*0.65, Y: center.Y + radiusY*0.90},
		gdenticon.Point{X: center.X - radiusX*0.45, Y: center.Y + radiusY},
		gdenticon.Point{X: center.X - radiusX, Y: center.Y},
	)
	path.Close()
	return path
}

// secondaryInkPaths creates optional lash branches whose roots overlap the main ink mass.
func secondaryInkPaths(outerCurve gdenticon.CubicBezier, params Params) []gdenticon.Path {
	paths := make([]gdenticon.Path, params.LashCount)
	for index := range paths {
		t := 0.72 + 0.16*float64(index+1)/float64(params.LashCount+1)
		root := outerCurve.PointAt(t)
		tangent := outerCurve.TangentAt(t)
		magnitude := math.Hypot(tangent.X, tangent.Y)
		if magnitude == 0 {
			continue
		}
		tangent.X /= magnitude
		tangent.Y /= magnitude
		length := params.Width * (0.045 + float64(index)*0.012)
		tip := gdenticon.Point{
			X: root.X + tangent.X*length,
			Y: root.Y + tangent.Y*length - params.Height*(0.035+float64(index)*0.025),
		}
		halfBase := params.OuterThickness * (0.16 + float64(index)*0.04)
		normal := gdenticon.Point{X: -tangent.Y, Y: tangent.X}
		baseA := gdenticon.Point{X: root.X + normal.X*halfBase, Y: root.Y + normal.Y*halfBase}
		baseB := gdenticon.Point{X: root.X - normal.X*halfBase, Y: root.Y - normal.Y*halfBase}
		var path gdenticon.Path
		path.MoveTo(baseA)
		path.CubicTo(
			gdenticon.Point{X: root.X + tangent.X*length*0.46 + normal.X*halfBase*0.55, Y: root.Y + tangent.Y*length*0.46 + normal.Y*halfBase*0.55},
			gdenticon.Point{X: tip.X - tangent.X*length*0.18, Y: tip.Y - tangent.Y*length*0.18}, tip,
		)
		path.CubicTo(
			gdenticon.Point{X: tip.X - tangent.X*length*0.22, Y: tip.Y - tangent.Y*length*0.22},
			gdenticon.Point{X: root.X + tangent.X*length*0.30 - normal.X*halfBase*0.55, Y: root.Y + tangent.Y*length*0.30 - normal.Y*halfBase*0.55}, baseB,
		)
		path.Close()
		paths[index] = path
	}
	return paths
}

// unit returns a deterministic floating-point sample in [0, 1).
func (s source) unit(index uint32) float64 {
	var counter [4]byte
	binary.BigEndian.PutUint32(counter[:], index)
	data := append(append(make([]byte, 0, len(s)+len(counter)), s[:]...), counter[:]...)
	digest := sha256.Sum256(data)
	value := binary.BigEndian.Uint64(digest[:8]) >> 11
	return float64(value) / float64(uint64(1)<<53)
}

// choice returns a deterministic integer in [0, count).
func (s source) choice(index uint32, count int) int {
	return int(math.Floor(s.unit(index) * float64(count)))
}

// between maps one deterministic sample into the supplied interval.
func between(s source, index uint32, minimum, maximum float64) float64 {
	return minimum + (maximum-minimum)*s.unit(index)
}
