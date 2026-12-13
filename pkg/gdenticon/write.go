// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"fmt"
	"image/gif"
	"image/jpeg"
	"io"
	"strconv"
	"sync"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

const defaultJPEGQuality = 90 // default JPEG setting: encoder quality

// Write encodes icon into w using the format selected when it was generated.
// It does not create or close w.
func Write(w io.Writer, icon Icon, opts WriteOptions) error {
	if opts.Size == 0 {
		opts.Size = DefaultImageSize
	}
	switch icon.Format {
	case FormatPNG:
		return writePNG(w, icon, opts)
	case FormatSVG:
		return writeSVG(w, icon, opts)
	case FormatJPEG:
		return writeJPEG(w, icon, opts)
	case FormatGIF:
		return writeGIF(w, icon, opts)
	case FormatBMP:
		return writeBMP(w, icon, opts)
	case FormatTIFF:
		return writeTIFF(w, icon, opts)
	default:
		return fmt.Errorf("unsupported image format %q", icon.Format)
	}
}

// writeJPEG encodes icon as JPEG.
func writeJPEG(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateRaster(icon, opts.Size, FormatJPEG); err != nil {
		return err
	}
	quality := opts.JPEGQuality
	if quality == 0 {
		quality = defaultJPEGQuality
	}
	if quality < 1 || quality > 100 {
		return fmt.Errorf("JPEG quality must be between 1 and 100, got %d", quality)
	}
	return jpeg.Encode(w, rasterRGBA(icon, opts.Size), &jpeg.Options{Quality: quality})
}

// writeGIF encodes icon as GIF.
func writeGIF(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateRaster(icon, opts.Size, FormatGIF); err != nil {
		return err
	}
	return gif.Encode(w, rasterPaletted(icon, opts.Size), nil)
}

// writeBMP encodes icon as BMP.
func writeBMP(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateRaster(icon, opts.Size, FormatBMP); err != nil {
		return err
	}
	if iconColoursOpaque(icon) {
		return bmp.Encode(w, rasterPaletted(icon, opts.Size))
	}
	return bmp.Encode(w, rasterNRGBA(icon, opts.Size))
}

// writeTIFF encodes icon as TIFF.
func writeTIFF(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateRaster(icon, opts.Size, FormatTIFF); err != nil {
		return err
	}
	if iconColoursOpaque(icon) {
		return tiff.Encode(w, rasterPaletted(icon, opts.Size), nil)
	}
	return tiff.Encode(w, rasterNRGBA(icon, opts.Size), nil)
}

func iconColoursOpaque(icon Icon) bool {
	_, _, _, backgroundAlpha := icon.Background.RGBA()
	_, _, _, foregroundAlpha := icon.Foreground.RGBA()
	return backgroundAlpha == 0xffff && foregroundAlpha == 0xffff
}

// svgBuffers pools the output buffer used by writeSVG. Buffers that grew past
// the retained size limit are dropped so one large icon does not pin memory.
var svgBuffers = sync.Pool{New: func() any { b := make([]byte, 0, 1024); return &b }}

const svgBufferRetain = 1 << 16

// writeSVG encodes icon as SVG. The output is assembled in one buffer so each
// cell costs appends rather than a formatted write.
func writeSVG(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateSVG(icon, opts.Size); err != nil {
		return err
	}
	size := opts.Size
	gridSize := icon.GridSize

	var edges [MaxGridSize + 1]int
	for i := 0; i <= gridSize; i++ {
		edges[i] = edge(size, gridSize, i)
	}

	var foreground [9]byte
	fill := appendHexColor(foreground[:0], icon.Foreground)

	pooled := svgBuffers.Get().(*[]byte)
	buf := (*pooled)[:0]
	buf = append(buf, `<svg xmlns="http://www.w3.org/2000/svg" width="`...)
	buf = strconv.AppendInt(buf, int64(size), 10)
	buf = append(buf, `" height="`...)
	buf = strconv.AppendInt(buf, int64(size), 10)
	buf = append(buf, `" viewBox="0 0 `...)
	buf = strconv.AppendInt(buf, int64(size), 10)
	buf = append(buf, ' ')
	buf = strconv.AppendInt(buf, int64(size), 10)
	buf = append(buf, `">`...)
	buf = append(buf, `<rect width="100%" height="100%" fill="`...)
	buf = appendHexColor(buf, icon.Background)
	buf = append(buf, `"/>`...)

	for row := range gridSize {
		for col := range gridSize {
			if !icon.Filled[row*gridSize+col] {
				continue
			}
			buf = append(buf, `<rect x="`...)
			buf = strconv.AppendInt(buf, int64(edges[col]), 10)
			buf = append(buf, `" y="`...)
			buf = strconv.AppendInt(buf, int64(edges[row]), 10)
			buf = append(buf, `" width="`...)
			buf = strconv.AppendInt(buf, int64(edges[col+1]-edges[col]), 10)
			buf = append(buf, `" height="`...)
			buf = strconv.AppendInt(buf, int64(edges[row+1]-edges[row]), 10)
			buf = append(buf, `" fill="`...)
			buf = append(buf, fill...)
			buf = append(buf, `"/>`...)
		}
	}
	buf = append(buf, "</svg>\n"...)

	_, err := w.Write(buf)
	if cap(buf) <= svgBufferRetain {
		*pooled = buf[:0]
		svgBuffers.Put(pooled)
	}
	return err
}
