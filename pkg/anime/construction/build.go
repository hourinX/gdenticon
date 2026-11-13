// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package construction

import (
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

const guideSamples = 65 // construction sampling: points per projected guide

// point3 is one coordinate in the local three-dimensional head model.
type point3 struct {
	x float64
	y float64
	z float64
}

// Build projects one local head model into reusable two-dimensional guides.
func Build(model Model, pose Pose) Guides {
	center := buildCenterCurve(model, pose)
	cranial := buildLatitudeCurve(model, pose, model.CranialGuideRatio)
	eyes := buildLatitudeCurve(model, pose, model.EyeRatio)
	nose := buildLatitudeCurve(model, pose, model.NoseRatio)
	mouth := buildLatitudeCurve(model, pose, model.MouthRatio)
	middle := guideSamples / 2
	return Guides{
		Pose:        pose,
		CenterLine:  center,
		Cranial:     cranial,
		Eyes:        eyes,
		Nose:        nose,
		Mouth:       mouth,
		EyeCenter:   eyes.Points[middle],
		NoseCenter:  nose.Points[middle],
		MouthCenter: mouth.Points[middle],
		ChinCenter:  center.Points[len(center.Points)-1],
	}
}

// buildCenterCurve samples the visible front meridian of the head surface.
func buildCenterCurve(model Model, pose Pose) Curve {
	points := make([]gdenticon.Point, guideSamples)
	for index := range points {
		ratio := float64(index) / float64(len(points)-1)
		y := model.TopY + model.Height*ratio
		if pose == (Pose{}) {
			points[index] = gdenticon.Point{X: model.CenterX, Y: y}
			continue
		}
		points[index] = project(model, pose, point3{y: y, z: model.Depth * surfaceDepth(ratio)})
	}
	return Curve{Points: points, Path: curvePath(points)}
}

// buildLatitudeCurve samples one horizontal circle on the local head surface.
func buildLatitudeCurve(model Model, pose Pose, ratio float64) Curve {
	halfWidth := widthAt(model, ratio) / 2
	points := make([]gdenticon.Point, guideSamples)
	for index := range points {
		u := -1 + 2*float64(index)/float64(len(points)-1)
		y := model.TopY + model.Height*ratio
		z := model.Depth * surfaceDepth(ratio) * math.Sqrt(math.Max(0, 1-u*u))
		points[index] = project(model, pose, point3{x: u * halfWidth, y: y, z: z})
	}
	return Curve{Points: points, Path: curvePath(points)}
}

// widthAt interpolates the outer head width at one vertical ratio.
func widthAt(model Model, ratio float64) float64 {
	chinStart := 1 - model.ChinLength/model.Height
	sections := [...]struct {
		ratio float64
		width float64
	}{
		{ratio: 0, width: 0},
		{ratio: model.CranialGuideRatio, width: model.CranialWidth},
		{ratio: 0.45, width: model.TempleWidth},
		{ratio: 0.58, width: model.CheekWidth},
		{ratio: model.JawTransition, width: model.JawWidth},
		{ratio: chinStart, width: model.ChinWidth},
		{ratio: 1, width: 0},
	}
	for index := 1; index < len(sections); index++ {
		if ratio > sections[index].ratio {
			continue
		}
		left, right := sections[index-1], sections[index]
		span := right.ratio - left.ratio
		if span <= 0 {
			return right.width
		}
		amount := (ratio - left.ratio) / span
		return left.width + (right.width-left.width)*amount
	}
	return 0
}

// surfaceDepth returns a smooth front-surface depth for a vertical ratio.
func surfaceDepth(ratio float64) float64 {
	vertical := (ratio - 0.48) / 0.58
	return math.Sqrt(math.Max(0, 1-vertical*vertical))
}

// project rotates and weak-perspective projects one local three-dimensional point.
func project(model Model, pose Pose, point point3) gdenticon.Point {
	point.x, point.z = rotate(point.x, point.z, pose.Yaw)
	relativeY := point.y - (model.TopY + model.Height*0.48)
	relativeY, point.z = rotate(relativeY, point.z, pose.Pitch)
	point.x, relativeY = rotate(point.x, relativeY, pose.Roll)
	const focalLength = 3.2
	scale := focalLength / (focalLength - point.z)
	return gdenticon.Point{
		X: model.CenterX + point.x*scale,
		Y: model.TopY + model.Height*0.48 + relativeY*scale,
	}
}

// rotate applies one two-dimensional rotation used by the three pose axes.
func rotate(first, second, angle float64) (float64, float64) {
	cosine, sine := math.Cos(angle), math.Sin(angle)
	return first*cosine + second*sine, -first*sine + second*cosine
}

// curvePath converts ordered samples to a smooth Catmull-Rom cubic path.
func curvePath(points []gdenticon.Point) gdenticon.Path {
	var path gdenticon.Path
	if len(points) == 0 {
		return path
	}
	path.MoveTo(points[0])
	for index := 0; index < len(points)-1; index++ {
		p0 := points[max(0, index-1)]
		p1 := points[index]
		p2 := points[index+1]
		p3 := points[min(len(points)-1, index+2)]
		path.CubicTo(
			gdenticon.Point{X: p1.X + (p2.X-p0.X)/6, Y: p1.Y + (p2.Y-p0.Y)/6},
			gdenticon.Point{X: p2.X - (p3.X-p1.X)/6, Y: p2.Y - (p3.Y-p1.Y)/6},
			p2,
		)
	}
	return path
}
