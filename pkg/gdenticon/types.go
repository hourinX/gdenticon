// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import "image/color"

// DigestFunc derives a digest from an identifier.
type DigestFunc func(string) []byte

// ColorFunc derives a colour from the digest of an identifier.
type ColorFunc func([]byte) color.Color

// Format selects the encoded image type written for an icon.
type Format string

const (
	FormatDefault Format = ""     // generation setting: whichever format DefaultFormat names
	FormatPNG     Format = "png"  // generation setting: PNG image
	FormatSVG     Format = "svg"  // generation setting: SVG image
	FormatJPEG    Format = "jpeg" // generation setting: JPEG image
	FormatGIF     Format = "gif"  // generation setting: GIF image
	FormatBMP     Format = "bmp"  // generation setting: BMP image
	FormatTIFF    Format = "tiff" // generation setting: TIFF image
)

const (
	DefaultFormat    = FormatPNG // default generation setting: encoded image type
	DefaultImageSize = 256       // default write setting: output side length
	MaxImageSize     = 4096      // write limit: largest raster output side, in pixels
)

var DefaultBackground color.Color = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

// WriteOptions holds settings shared by image writers.
type WriteOptions struct {
	Size        int // output side length; zero uses DefaultImageSize
	JPEGQuality int // JPEG quality from 1 to 100; zero uses 90
}

// Extension returns the conventional file extension for f.
func (f Format) Extension() string {
	return "." + string(f)
}
