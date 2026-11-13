// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package nose

import (
	"crypto/sha256"
	"encoding/binary"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// source provides stable samples inside the independent nose Seed domain.
type source [sha256.Size]byte

// Generate resolves a minimal nose relative to established facial guides.
func Generate(entropy [sha256.Size]byte, style Style, layout Layout) (Geometry, Params) {
	random := source(entropy)
	params := generateParams(random, style, layout)
	anchor := gdenticon.Point{X: layout.Center.X + params.OffsetX, Y: layout.Center.Y + params.OffsetY}
	return Geometry{
		Anchor: anchor,
		Mark:   tipMarkPath(anchor, params),
		Shadow: shadowPath(anchor, params),
	}, params
}

// generateParams maps Style and Seed onto a restrained nose parameter space.
func generateParams(random source, style Style, layout Layout) Params {
	markLength := layout.EyeWidth * between(random, 0, 0.055, 0.095)
	shadowWidth := layout.EyeWidth * between(random, 1, 0.075, 0.135)
	shadowVisible := true
	if style == StyleMoe {
		markLength = layout.EyeWidth * between(random, 0, 0.035, 0.065)
		shadowWidth = layout.EyeWidth * between(random, 1, 0.045, 0.085)
		shadowVisible = random.unit(8) >= 0.42
	}
	side := 1.0
	if random.unit(2) < 0.5 {
		side = -1
	}
	return Params{
		OffsetX:       layout.FaceWidth * between(random, 3, -0.0045, 0.0045),
		OffsetY:       layout.HeadHeight * between(random, 4, -0.004, 0.006),
		MarkLength:    markLength,
		MarkThickness: layout.EyeWidth * between(random, 5, 0.010, 0.018),
		MarkTilt:      between(random, 6, -0.38, 0.38),
		ShadowWidth:   shadowWidth,
		ShadowHeight:  layout.EyeWidth * between(random, 7, 0.025, 0.050),
		ShadowSide:    side,
		ShadowVisible: shadowVisible,
		MarkColor:     blend(layout.SkinColor, color.RGBA{R: 110, G: 68, B: 70, A: 255}, 0.34),
		ShadowColor:   blend(layout.SkinColor, color.RGBA{R: 184, G: 108, B: 103, A: 255}, 0.24),
	}
}

// tipMarkPath builds one short curved stroke with tapered endpoints.
func tipMarkPath(anchor gdenticon.Point, params Params) gdenticon.Path {
	dx := params.MarkLength / math.Sqrt(1+params.MarkTilt*params.MarkTilt)
	dy := dx * params.MarkTilt
	start := gdenticon.Point{X: anchor.X - dx/2, Y: anchor.Y - dy/2}
	end := gdenticon.Point{X: anchor.X + dx/2, Y: anchor.Y + dy/2}
	curve := params.MarkThickness * 1.4
	var path gdenticon.Path
	path.MoveTo(start)
	path.CubicTo(
		gdenticon.Point{X: start.X + dx*0.32, Y: start.Y + dy*0.25 - curve},
		gdenticon.Point{X: end.X - dx*0.28, Y: end.Y - dy*0.25 - curve*0.55}, end,
	)
	path.CubicTo(
		gdenticon.Point{X: end.X - dx*0.30, Y: end.Y - dy*0.22 + params.MarkThickness*0.35},
		gdenticon.Point{X: start.X + dx*0.28, Y: start.Y + dy*0.22 + params.MarkThickness*0.45}, start,
	)
	path.Close()
	return path
}

// shadowPath builds one asymmetric low-contrast nose-tip shadow.
func shadowPath(anchor gdenticon.Point, params Params) gdenticon.Path {
	if !params.ShadowVisible {
		return gdenticon.Path{}
	}
	center := gdenticon.Point{
		X: anchor.X + params.ShadowSide*params.ShadowWidth*0.36,
		Y: anchor.Y + params.ShadowHeight*0.82,
	}
	rx, ry := params.ShadowWidth/2, params.ShadowHeight/2
	var path gdenticon.Path
	path.MoveTo(gdenticon.Point{X: center.X - rx, Y: center.Y})
	path.CubicTo(
		gdenticon.Point{X: center.X - rx*0.55, Y: center.Y - ry*0.80},
		gdenticon.Point{X: center.X + rx*0.70, Y: center.Y - ry*0.45},
		gdenticon.Point{X: center.X + rx, Y: center.Y + ry*0.10},
	)
	path.CubicTo(
		gdenticon.Point{X: center.X + rx*0.55, Y: center.Y + ry},
		gdenticon.Point{X: center.X - rx*0.45, Y: center.Y + ry*0.72},
		gdenticon.Point{X: center.X - rx, Y: center.Y},
	)
	path.Close()
	return path
}

// blend linearly combines two opaque colors.
func blend(base, accent color.RGBA, amount float64) color.RGBA {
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

// between maps one deterministic sample into the supplied interval.
func between(s source, index uint32, minimum, maximum float64) float64 {
	return minimum + (maximum-minimum)*s.unit(index)
}
