// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

// grid draws a size×size field of cells from e. With mirror set, only the left
// half is drawn and each cell is reflected onto its opposite column; an odd size
// therefore spends bits on the centre column once, not twice.
func grid(e *entropy, size int, mirror bool) []bool {
	cells := make([]bool, size*size)
	fillGrid(cells, e, size, mirror)
	return cells
}

// fillGrid draws a size×size field into cells, which must have room for size*size
// cells. Every cell is overwritten, so cells may be a buffer reused across
// candidates as well as a freshly allocated one.
func fillGrid(cells []bool, e *entropy, size int, mirror bool) {
	cols := size
	if mirror {
		cols = (size + 1) / 2
	}

	for row := range size {
		base := row * size
		bits := e.Bits(uint8(cols))
		for col := range cols {
			filled := bits>>(uint(cols-1-col))&1 != 0
			cells[base+col] = filled
			if mirror {
				cells[base+size-1-col] = filled
			}
		}
	}
}
