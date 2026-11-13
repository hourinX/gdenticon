// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package hair

import (
	"crypto/sha256"
	"encoding/binary"
	"image/color"
	"math"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// source provides stable samples inside the independent hair Seed domain.
type source [sha256.Size]byte

var hairPalettes = [...]color.RGBA{ // hair palette: restrained natural and anime colors
	{R: 42, G: 39, B: 45, A: 255},
	{R: 69, G: 47, B: 42, A: 255},
	{R: 113, G: 78, B: 52, A: 255},
	{R: 190, G: 151, B: 82, A: 255},
	{R: 126, G: 125, B: 137, A: 255},
	{R: 69, G: 72, B: 113, A: 255},
	{R: 91, G: 67, B: 119, A: 255},
}

// Generate resolves hairstyle architecture and the first-stage Hair Cap.
func Generate(entropy [sha256.Size]byte, style Style, layout Layout) Result {
	random := source(entropy)
	params := generateParams(random, style, layout)
	return Result{Params: params, Geometry: Geometry{Cap: buildCap(layout, params)}}
}

// generateParams maps Style and Seed onto topology-constrained hair parameters.
func generateParams(random source, style Style, layout Layout) Params {
	params := Params{
		Topology:        Topology(random.choice(0, 4)),
		TopVolume:       layout.HeadHeight * between(random, 1, 0.045, 0.075),
		SideVolume:      layout.CranialWidth * between(random, 2, 0.025, 0.055),
		HairlineRatio:   between(random, 3, 0.275, 0.330),
		PartingOffset:   layout.ForeheadWidth * between(random, 4, -0.18, 0.18),
		CrownBias:       layout.CranialWidth * between(random, 5, -0.055, 0.055),
		Density:         between(random, 6, 0.72, 0.96),
		StrandVariation: between(random, 7, 0.08, 0.22),
		Curvature:       between(random, 8, 0.72, 0.96),
		BaseColor:       hairPalettes[random.choice(9, len(hairPalettes))],
	}
	if style == StyleMoe {
		params.TopVolume = layout.HeadHeight * between(random, 1, 0.065, 0.100)
		params.SideVolume = layout.CranialWidth * between(random, 2, 0.045, 0.075)
		params.HairlineRatio = between(random, 3, 0.285, 0.345)
		params.Density = between(random, 6, 0.82, 1.00)
		params.StrandVariation = between(random, 7, 0.05, 0.16)
		params.Curvature = between(random, 8, 0.84, 1.04)
	}
	return params
}

// buildCap constructs the volumetric outer crown and continuous inner hairline.
func buildCap(layout Layout, params Params) gdenticon.Path {
	cx := layout.CenterX
	top := layout.TopY
	outerHalf := layout.CranialWidth/2 + params.SideVolume
	rootHalf := layout.ForeheadWidth * 0.47
	outerSideY := top + layout.HeadHeight*0.235
	hairlineSideY := top + layout.HeadHeight*params.HairlineRatio
	parting := gdenticon.Point{
		X: cx + params.PartingOffset,
		Y: top + layout.HeadHeight*(params.HairlineRatio-0.055-0.018*params.Curvature),
	}
	crown := gdenticon.Point{X: cx + params.CrownBias, Y: top - params.TopVolume}
	leftRoot := gdenticon.Point{X: cx - rootHalf, Y: hairlineSideY}
	rightRoot := gdenticon.Point{X: cx + rootHalf, Y: hairlineSideY}
	var path gdenticon.Path
	path.MoveTo(leftRoot)
	path.CubicTo(
		gdenticon.Point{X: cx - outerHalf*1.02, Y: outerSideY},
		gdenticon.Point{X: cx - outerHalf*0.98, Y: top + params.TopVolume*0.20}, crown,
	)
	path.CubicTo(
		gdenticon.Point{X: cx + outerHalf*0.52, Y: top - params.TopVolume*0.98},
		gdenticon.Point{X: cx + outerHalf*1.01, Y: top + params.TopVolume*0.22}, rightRoot,
	)
	path.CubicTo(
		gdenticon.Point{X: cx + rootHalf*0.62, Y: hairlineSideY - layout.HeadHeight*0.020},
		gdenticon.Point{X: parting.X + rootHalf*0.28, Y: parting.Y}, parting,
	)
	path.CubicTo(
		gdenticon.Point{X: parting.X - rootHalf*0.28, Y: parting.Y},
		gdenticon.Point{X: cx - rootHalf*0.62, Y: hairlineSideY - layout.HeadHeight*0.020}, leftRoot,
	)
	path.Close()
	return path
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
