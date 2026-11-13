// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"fmt"
)

// Generate validates and resolves an Anime generation request without drawing
// an image. The same identifier and options always produce the same Avatar.
func Generate(identifier string, opts GenerateOptions) (Avatar, error) {
	if identifier == "" {
		return Avatar{}, fmt.Errorf("identifier must not be empty")
	}

	style := opts.Style
	if style == StyleDefault {
		style = DefaultStyle
	}
	if style != StyleStandard && style != StyleMoe {
		return Avatar{}, fmt.Errorf("unsupported anime style %d", style)
	}

	format := opts.Format
	if format == FormatDefault {
		format = DefaultFormat
	}
	if !supportedFormat(format) {
		return Avatar{}, fmt.Errorf("unsupported image format %q", format)
	}

	root := newRootSeed(identifier)
	headParams := generateHeadParams(root, style)
	head := HeadGeometry{Params: headParams, Outline: BuildHeadPath(headParams)}
	construction := buildHeadConstruction(root, style, headParams)
	eyeGeometry := buildEyes(root, style, headParams, construction)
	return Avatar{
		Style:        style,
		Format:       format,
		Head:         head,
		Construction: construction,
		Eyes:         eyeGeometry,
		Eyebrows:     buildEyebrows(root, style, eyeGeometry),
		Nose:         buildNose(root, style, headParams, construction, eyeGeometry),
		Mouth:        buildMouth(root, style, headParams, construction, eyeGeometry),
		Hair:         buildHair(root, style, headParams),
		seed:         root,
	}, nil
}

// supportedFormat reports whether the shared project encoders recognize format.
func supportedFormat(format Format) bool {
	switch format {
	case FormatPNG, FormatSVG, FormatJPEG, FormatGIF, FormatBMP, FormatTIFF:
		return true
	default:
		return false
	}
}
