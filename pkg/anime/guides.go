// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import "github.com/hourinX/gdenticon/v2/pkg/anime/construction"

const standardEyeBaseline = 0.470     // Standard facial baseline: eye height relative to the complete head
const standardNoseBaseline = 0.640    // Standard facial baseline: nose height relative to the complete head
const standardMouthBaseline = 0.770   // Standard facial baseline: mouth height relative to the complete head
const moeEyeBaseline = 0.490          // Moe facial baseline: eye height relative to the complete head
const moeNoseBaseline = 0.635         // Moe facial baseline: nose height relative to the complete head
const moeMouthBaseline = 0.750        // Moe facial baseline: mouth height relative to the complete head
const facialBaselineVariation = 0.012 // facial layout variation: maximum deterministic displacement from a baseline

// buildHeadConstruction derives front-view construction guides independently
// from the visible head outline while sharing its resolved dimensions.
func buildHeadConstruction(root seed, style Style, head HeadParams) HeadConstruction {
	cranial := root.derive("head/construction/cranium")
	face := root.derive("head/construction/face")
	eyeRatio := aroundBaseline(face, 0, standardEyeBaseline)
	noseRatio := aroundBaseline(face, 1, standardNoseBaseline)
	mouthRatio := aroundBaseline(face, 2, standardMouthBaseline)
	if style == StyleMoe {
		eyeRatio = aroundBaseline(face, 0, moeEyeBaseline)
		noseRatio = aroundBaseline(face, 1, moeNoseBaseline)
		mouthRatio = aroundBaseline(face, 2, moeMouthBaseline)
	}
	return construction.Build(construction.Model{
		CenterX:           head.CenterX,
		TopY:              head.TopY,
		Height:            head.TotalHeight,
		CranialWidth:      head.CranialWidth,
		TempleWidth:       head.TempleWidth,
		CheekWidth:        head.CheekWidth,
		JawWidth:          head.JawWidth,
		ChinWidth:         head.ChinWidth,
		JawTransition:     head.JawTransition,
		ChinLength:        head.ChinLength,
		CranialGuideRatio: sample(cranial, 0, 0.315, 0.345),
		EyeRatio:          eyeRatio,
		NoseRatio:         noseRatio,
		MouthRatio:        mouthRatio,
		Depth:             head.CranialWidth * 0.42,
	}, construction.Pose{})
}

// aroundBaseline applies bounded Identifier variation without changing the
// style's anatomical reference proportion.
func aroundBaseline(source seed, index uint32, baseline float64) float64 {
	return sample(source, index, baseline-facialBaselineVariation, baseline+facialBaselineVariation)
}
