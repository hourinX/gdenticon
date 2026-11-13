// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package mouth

import (
	"crypto/sha256"
	"encoding/binary"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// source provides stable samples inside the independent mouth Seed domain.
type source [sha256.Size]byte

// Generate resolves one deterministic mouth relative to established facial guides.
func Generate(entropy [sha256.Size]byte, style Style, layout Layout) (Geometry, Params) {
	random := source(entropy)
	params := generateParams(random, style, layout)
	anchor := gdenticon.Point{X: layout.Center.X + params.OffsetX, Y: layout.Center.Y + params.OffsetY}
	return Geometry{Anchor: anchor, Path: buildPath(anchor, params)}, params
}

// generateParams maps Style and Seed onto a restrained mouth parameter space.
func generateParams(random source, style Style, layout Layout) Params {
	shape := Shape(random.choice(0, 4))
	width := layout.FaceWidth * between(random, 1, 0.105, 0.165)
	heightRatio := between(random, 2, 0.16, 0.28)
	curvature := between(random, 3, 0.10, 0.23)
	if shape == SlightOpen {
		heightRatio = between(random, 2, 0.24, 0.38)
	}
	if shape == SoftSurprise {
		width = layout.FaceWidth * between(random, 1, 0.070, 0.105)
		heightRatio = between(random, 2, 0.62, 0.90)
	}
	if style == StyleMoe {
		width = layout.FaceWidth * between(random, 1, 0.085, 0.145)
		curvature = between(random, 3, 0.13, 0.29)
		if shape == SlightOpen {
			heightRatio = between(random, 2, 0.30, 0.46)
		}
		if shape == SoftSurprise {
			width = layout.FaceWidth * between(random, 1, 0.065, 0.095)
			heightRatio = between(random, 2, 0.72, 1.02)
		}
	}
	return Params{
		Shape:       shape,
		OffsetX:     layout.FaceWidth * between(random, 4, -0.006, 0.006),
		OffsetY:     layout.HeadHeight * between(random, 5, -0.005, 0.006),
		Width:       width,
		Height:      width * heightRatio,
		Curvature:   curvature,
		Tilt:        between(random, 6, -0.045, 0.045),
		Thickness:   layout.FaceWidth * between(random, 7, 0.0040, 0.0065),
		LineColor:   warmLineColor(layout.LineColor, between(random, 8, 0.12, 0.24)),
		CavityColor: color.RGBA{R: 103, G: 52, B: 61, A: 255},
	}
}

// buildPath dispatches to the selected mouth topology.
func buildPath(anchor gdenticon.Point, params Params) gdenticon.Path {
	switch params.Shape {
	case SlightOpen:
		return openPath(anchor, params, false)
	case SoftSurprise:
		return openPath(anchor, params, true)
	case SoftSmile:
		return closedPath(anchor, params, true)
	default:
		return closedPath(anchor, params, false)
	}
}

// closedPath builds one tapered, subtly asymmetric closed-mouth line.
func closedPath(anchor gdenticon.Point, params Params, smiling bool) gdenticon.Path {
	half := params.Width / 2
	left := gdenticon.Point{X: anchor.X - half, Y: anchor.Y - params.Tilt*params.Height/2}
	right := gdenticon.Point{X: anchor.X + half, Y: anchor.Y + params.Tilt*params.Height/2}
	bend := params.Height * params.Curvature
	if smiling {
		bend = params.Height * (0.45 + params.Curvature)
	}
	var path gdenticon.Path
	path.MoveTo(left)
	path.CubicTo(
		gdenticon.Point{X: anchor.X - half*0.34, Y: anchor.Y + bend*0.82},
		gdenticon.Point{X: anchor.X + half*0.24, Y: anchor.Y + bend}, right,
	)
	path.CubicTo(
		gdenticon.Point{X: anchor.X + half*0.28, Y: anchor.Y + bend + params.Thickness},
		gdenticon.Point{X: anchor.X - half*0.30, Y: anchor.Y + bend + params.Thickness*0.85}, left,
	)
	path.Close()
	return path
}

// openPath builds an irregular small cavity from independent upper and lower boundaries.
func openPath(anchor gdenticon.Point, params Params, surprise bool) gdenticon.Path {
	halfWidth := params.Width / 2
	halfHeight := params.Height / 2
	left := gdenticon.Point{X: anchor.X - halfWidth, Y: anchor.Y - params.Tilt*params.Height/2}
	right := gdenticon.Point{X: anchor.X + halfWidth, Y: anchor.Y + params.Tilt*params.Height/2}
	topY := anchor.Y - halfHeight*0.48
	bottomY := anchor.Y + halfHeight
	if surprise {
		halfWidth *= 0.78
		left.X = anchor.X - halfWidth
		right.X = anchor.X + halfWidth
		topY = anchor.Y - halfHeight*0.70
		bottomY = anchor.Y + halfHeight*0.92
	}
	var path gdenticon.Path
	path.MoveTo(left)
	path.CubicTo(
		gdenticon.Point{X: anchor.X - halfWidth*0.30, Y: topY},
		gdenticon.Point{X: anchor.X + halfWidth*0.34, Y: topY*0.98 + anchor.Y*0.02}, right,
	)
	path.CubicTo(
		gdenticon.Point{X: anchor.X + halfWidth*0.54, Y: bottomY},
		gdenticon.Point{X: anchor.X - halfWidth*0.46, Y: bottomY*1.01 - anchor.Y*0.01}, left,
	)
	path.Close()
	return path
}

// warmLineColor shifts the shared facial line color toward a restrained warm tone.
func warmLineColor(base color.RGBA, amount float64) color.RGBA {
	accent := color.RGBA{R: 132, G: 61, B: 70, A: 255}
	channel := func(left, right uint8) uint8 {
		return uint8(math.Round(float64(left)*(1-amount) + float64(right)*amount))
	}
	return color.RGBA{R: channel(base.R, accent.R), G: channel(base.G, accent.G), B: channel(base.B, accent.B), A: 255}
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
