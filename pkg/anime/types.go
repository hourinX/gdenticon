// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"github.com/hourinX/gdenticon/v2/pkg/anime/construction"
	"github.com/hourinX/gdenticon/v2/pkg/anime/eyebrows"
	"github.com/hourinX/gdenticon/v2/pkg/anime/eyes"
	"github.com/hourinX/gdenticon/v2/pkg/anime/hair"
	"github.com/hourinX/gdenticon/v2/pkg/anime/mouth"
	"github.com/hourinX/gdenticon/v2/pkg/anime/nose"
	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

// Style identifies an Anime rendering family.
type Style uint8

const (
	StyleDefault  Style = iota // anime style: resolve to DefaultStyle
	StyleStandard              // anime style: standard Japanese TV animation
	StyleMoe                   // anime style: moe-oriented Japanese animation
)

const DefaultStyle = StyleStandard // default anime setting: rendering family

// Format identifies the eventual encoded Anime image type.
type Format = gdenticon.Format

const (
	FormatDefault = gdenticon.FormatDefault // anime format: resolve to DefaultFormat
	FormatPNG     = gdenticon.FormatPNG     // anime format: Portable Network Graphics
	FormatSVG     = gdenticon.FormatSVG     // anime format: Scalable Vector Graphics
	FormatJPEG    = gdenticon.FormatJPEG    // anime format: Joint Photographic Experts Group
	FormatGIF     = gdenticon.FormatGIF     // anime format: Graphics Interchange Format
	FormatBMP     = gdenticon.FormatBMP     // anime format: Windows Bitmap
	FormatTIFF    = gdenticon.FormatTIFF    // anime format: Tagged Image File Format
)

const DefaultFormat = gdenticon.DefaultFormat // default anime setting: encoded image type

// GenerateOptions selects the Anime style and eventual output format.
type GenerateOptions struct {
	Style  Style
	Format Format
}

// HeadConstruction contains projected guides used by later facial layout.
type HeadConstruction = construction.Guides

// EyesGeometry contains the deterministic layered eye paths for one character.
type EyesGeometry = eyes.Pair

// EyebrowsGeometry contains deterministic filled eyebrow paths for one character.
type EyebrowsGeometry = eyebrows.Pair

// NoseGeometry contains one deterministic nose and its rendering parameters.
type NoseGeometry struct {
	Geometry nose.Geometry
	Params   nose.Params
}

// MouthGeometry contains one deterministic mouth and its rendering parameters.
type MouthGeometry struct {
	Geometry mouth.Geometry
	Params   mouth.Params
}

// HairGeometry contains deterministic hair parameters and completed layers.
type HairGeometry = hair.Result

// Avatar contains the resolved Anime generation configuration and geometry.
type Avatar struct {
	Style        Style
	Format       Format
	Head         HeadGeometry
	Construction HeadConstruction
	Eyes         EyesGeometry
	Eyebrows     EyebrowsGeometry
	Nose         NoseGeometry
	Mouth        MouthGeometry
	Hair         HairGeometry
	seed         seed
}
