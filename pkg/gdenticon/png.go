// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"bufio"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image/color"
	"io"
	"sync"
)

// pngSignature opens every PNG stream.
var pngSignature = [...]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// pngWorkspace holds the state reused between PNG encodes. Compressor state is
// expensive to allocate, and rows can be packed straight from the icon grid.
type pngWorkspace struct {
	zw     *zlib.Writer
	bw     *bufio.Writer
	chunks pngChunker
	idat   idatWriter
	head   [8]byte
	tail   [4]byte
	row    []byte
	blank  []byte
	cols   []int
	edges  []int
}

var pngWorkspaces = sync.Pool{New: func() any { return &pngWorkspace{} }}

// writePNG encodes icon as PNG. The output is byte-identical to the standard
// library's encoder for the two-colour indexed images this package produces:
// bit depth 1, no row filters, and the default zlib level.
func writePNG(w io.Writer, icon Icon, opts WriteOptions) error {
	if err := validateRaster(icon, opts.Size, FormatPNG); err != nil {
		return err
	}
	size := opts.Size

	ws := pngWorkspaces.Get().(*pngWorkspace)
	defer pngWorkspaces.Put(ws)

	ws.chunks = pngChunker{w: w, ws: ws}
	if err := writeAll(w, pngSignature[:]); err != nil {
		return err
	}
	if err := writePNGHead(&ws.chunks, icon, size); err != nil {
		return err
	}

	ws.idat = idatWriter{chunks: &ws.chunks}
	if ws.bw == nil {
		ws.bw = bufio.NewWriterSize(&ws.idat, 1<<15)
	} else {
		ws.bw.Reset(&ws.idat)
	}
	if ws.zw == nil {
		zw, err := zlib.NewWriterLevel(ws.bw, zlib.DefaultCompression)
		if err != nil {
			return err
		}
		ws.zw = zw
	} else {
		ws.zw.Reset(ws.bw)
	}

	if err := writePNGRows(ws, icon, size); err != nil {
		return err
	}
	if err := ws.zw.Close(); err != nil {
		return err
	}
	if err := ws.bw.Flush(); err != nil {
		return err
	}
	if ws.idat.err != nil {
		return ws.idat.err
	}
	return ws.chunks.write("IEND", nil)
}

// writePNGHead writes the IHDR, PLTE and, when needed, tRNS chunks.
func writePNGHead(chunks *pngChunker, icon Icon, size int) error {
	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:4], uint32(size))
	binary.BigEndian.PutUint32(ihdr[4:8], uint32(size))
	ihdr[8] = 1 // bit depth
	ihdr[9] = 3 // indexed colour
	if err := chunks.write("IHDR", ihdr[:]); err != nil {
		return err
	}

	background := color.NRGBAModel.Convert(icon.Background).(color.NRGBA)
	foreground := color.NRGBAModel.Convert(icon.Foreground).(color.NRGBA)
	plte := [6]byte{
		background.R, background.G, background.B,
		foreground.R, foreground.G, foreground.B,
	}
	if err := chunks.write("PLTE", plte[:]); err != nil {
		return err
	}

	last := -1
	if background.A != 0xff {
		last = 0
	}
	if foreground.A != 0xff {
		last = 1
	}
	if last >= 0 {
		trns := [2]byte{background.A, foreground.A}
		if err := chunks.write("tRNS", trns[:last+1]); err != nil {
			return err
		}
	}
	return nil
}

// writePNGRows packs each distinct cell row once and feeds it to the compressor
// as often as the layout paints it.
func writePNGRows(ws *pngWorkspace, icon Icon, size int) error {
	gridSize := icon.GridSize
	if cap(ws.edges) < gridSize+1 {
		ws.edges = make([]int, gridSize+1)
	} else {
		ws.edges = ws.edges[:gridSize+1]
	}
	edges := ws.edges
	for i := range edges {
		edges[i] = edge(size, gridSize, i)
	}

	rowBytes := 1 + (size+7)/8
	if cap(ws.row) < rowBytes {
		ws.row = make([]byte, rowBytes)
	} else {
		ws.row = ws.row[:rowBytes]
	}
	if cap(ws.blank) < rowBytes {
		ws.blank = make([]byte, rowBytes)
	} else {
		ws.blank = ws.blank[:rowBytes]
		clear(ws.blank)
	}
	if cap(ws.cols) < size {
		ws.cols = make([]int, size)
	} else {
		ws.cols = ws.cols[:size]
	}

	// Cells are centred, so the left and right margins paint the background.
	cols := ws.cols
	for x := range cols {
		cols[x] = -1
	}
	for c := range gridSize {
		for x := edges[c]; x < edges[c+1]; x++ {
			cols[x] = c
		}
	}

	// The rows above and below the grid are background too.
	for y := 0; y < edges[0]; y++ {
		if _, err := ws.zw.Write(ws.blank); err != nil {
			return err
		}
	}

	for row := range gridSize {
		pattern := ws.row
		clear(pattern) // byte 0 is the filter type, which stays 0
		base := row * gridSize

		var bits byte
		at := 1
		for x := range size {
			bits <<= 1
			if cell := cols[x]; cell >= 0 && icon.Filled[base+cell] {
				bits |= 1
			}
			if x&7 == 7 {
				pattern[at] = bits
				at++
				bits = 0
			}
		}
		if remainder := size & 7; remainder != 0 {
			pattern[at] = bits << uint(8-remainder)
		}

		for y := edges[row]; y < edges[row+1]; y++ {
			if _, err := ws.zw.Write(pattern); err != nil {
				return err
			}
		}
	}

	for y := edges[gridSize]; y < size; y++ {
		if _, err := ws.zw.Write(ws.blank); err != nil {
			return err
		}
	}
	return nil
}

// pngChunker writes chunks with their CRCs, reusing the workspace's header and
// footer buffers so chunking allocates nothing per call.
type pngChunker struct {
	w  io.Writer
	ws *pngWorkspace
}

func (c *pngChunker) write(name string, data []byte) error {
	head := c.ws.head[:]
	binary.BigEndian.PutUint32(head[0:4], uint32(len(data)))
	copy(head[4:8], name)

	crc := crc32.Update(0, crc32.IEEETable, head[4:8])
	crc = crc32.Update(crc, crc32.IEEETable, data)
	tail := c.ws.tail[:]
	binary.BigEndian.PutUint32(tail, crc)

	if err := writeAll(c.w, head); err != nil {
		return err
	}
	if err := writeAll(c.w, data); err != nil {
		return err
	}
	return writeAll(c.w, tail)
}

// idatWriter turns each write from the compressor into an IDAT chunk.
type idatWriter struct {
	chunks *pngChunker
	err    error
}

func (c *idatWriter) Write(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	if err := c.chunks.write("IDAT", p); err != nil {
		c.err = err
		return 0, err
	}
	return len(p), nil
}

// writeAll writes p completely, reporting a stalled writer as ErrShortWrite.
func writeAll(w io.Writer, p []byte) error {
	for len(p) > 0 {
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		p = p[n:]
	}
	return nil
}
