// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package construction

import "github.com/hourinX/gdenticon/v2/pkg/gdenticon"

// Pose describes deterministic head rotation in radians.
type Pose struct {
	Yaw   float64
	Pitch float64
	Roll  float64
}

// Model describes the local head surface and guide heights.
type Model struct {
	CenterX           float64
	TopY              float64
	Height            float64
	CranialWidth      float64
	TempleWidth       float64
	CheekWidth        float64
	JawWidth          float64
	ChinWidth         float64
	JawTransition     float64
	ChinLength        float64
	CranialGuideRatio float64
	EyeRatio          float64
	NoseRatio         float64
	MouthRatio        float64
	Depth             float64
}

// Curve contains projected points and their corresponding cubic path.
type Curve struct {
	Points []gdenticon.Point
	Path   gdenticon.Path
}

// Guides contains the projected construction system used by facial layout.
type Guides struct {
	Pose        Pose
	CenterLine  Curve
	Cranial     Curve
	Eyes        Curve
	Nose        Curve
	Mouth       Curve
	EyeCenter   gdenticon.Point
	NoseCenter  gdenticon.Point
	MouthCenter gdenticon.Point
	ChinCenter  gdenticon.Point
}
