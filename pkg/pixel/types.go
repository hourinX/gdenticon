// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package pixel

import (
	"image/color"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

type DigestFunc = gdenticon.DigestFunc
type ColorFunc = gdenticon.ColorFunc
type Format = gdenticon.Format
type WriteOptions = gdenticon.WriteOptions

const (
	FormatDefault = gdenticon.FormatDefault
	FormatPNG     = gdenticon.FormatPNG
	FormatSVG     = gdenticon.FormatSVG
	FormatJPEG    = gdenticon.FormatJPEG
	FormatGIF     = gdenticon.FormatGIF
	FormatBMP     = gdenticon.FormatBMP
	FormatTIFF    = gdenticon.FormatTIFF

	DefaultFormat    = gdenticon.DefaultFormat
	DefaultImageSize = gdenticon.DefaultImageSize
	MaxImageSize     = gdenticon.MaxImageSize
)

var (
	MD5      = gdenticon.MD5
	SHA256   = gdenticon.SHA256
	HueColor = gdenticon.HueColor
	HexOf    = gdenticon.HexOf
)

type PatternStyle int

const (
	PatternDefault PatternStyle = iota
	PatternClassic
	PatternBalanced
)

type GenerateOptions struct {
	GridSize   int
	Mirror     bool
	Style      PatternStyle
	Digest     DigestFunc
	Foreground ColorFunc
	Background color.Color
	Format     Format
}

const (
	DefaultGridSize = 5
	DefaultMirror   = true
	DefaultStyle    = PatternBalanced
	MaxGridSize     = 64
)

var DefaultBackground = gdenticon.DefaultBackground

type Icon struct {
	GridSize   int
	Filled     []bool
	Background color.Color
	Foreground color.Color
	Format     Format
}
