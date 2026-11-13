// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"image"

	"github.com/hourinX/gdenticon/v2/pkg/anime/eyebrows"
	"github.com/hourinX/gdenticon/v2/pkg/anime/eyes"
	"github.com/hourinX/gdenticon/v2/pkg/anime/hair"
	"github.com/hourinX/gdenticon/v2/pkg/anime/mouth"
	"github.com/hourinX/gdenticon/v2/pkg/anime/nose"
)

// RenderAvatar rasterizes every completed formal Anime layer without guides.
func RenderAvatar(avatar Avatar, size int) *image.RGBA {
	result := RenderHead(avatar.Head, size)
	hair.RenderCap(result, avatar.Hair)
	eyes.Render(result, avatar.Eyes)
	eyebrows.Render(result, avatar.Eyebrows)
	nose.Render(result, avatar.Nose.Geometry, avatar.Nose.Params)
	mouth.Render(result, avatar.Mouth.Geometry, avatar.Mouth.Params)
	return result
}
