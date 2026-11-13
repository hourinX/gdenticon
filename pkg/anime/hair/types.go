// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package hair

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style selects one internal Anime hair parameter distribution.
type Style uint8

const (
	StyleStandard Style = 1 // hair style: standard Japanese TV animation
	StyleMoe      Style = 2 // hair style: simplified and fuller moe animation
)

// Topology identifies one future programmatic hairstyle rule family.
type Topology uint8

const (
	ShortLayered  Topology = iota // hair topology: short staggered layers
	MediumLayered                 // hair topology: medium neck-length layers
	StraightBangs                 // hair topology: structured straight fringe
	SideParted                    // hair topology: directional side part
)

// Layout supplies the established skull dimensions used by Hair Cap.
type Layout struct {
	CenterX       float64
	TopY          float64
	HeadHeight    float64
	CranialWidth  float64
	ForeheadWidth float64
	TempleWidth   float64
}

// Params contains deterministic topology and Hair Cap traits.
type Params struct {
	Topology        Topology
	TopVolume       float64
	SideVolume      float64
	HairlineRatio   float64
	PartingOffset   float64
	CrownBias       float64
	Density         float64
	StrandVariation float64
	Curvature       float64
	BaseColor       color.RGBA
}

// Geometry contains the completed first-stage Hair Cap path.
type Geometry struct {
	Cap gdenticon.Path
}

// Result contains deterministic Hair parameters and completed geometry layers.
type Result struct {
	Params   Params
	Geometry Geometry
}
