// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import "sync"

const (
	maxAttempts         = 32  // balancedGrid: candidates drawn before the least bad is kept
	minFragmentedBlocks = 4   // degenerate: block count below which "fragmented" means nothing
	minBandSize         = 3   // degenerate: smallest grid the density band applies to
	minDensityPermille  = 320 // degenerate: least acceptable fill, in thousandths of the grid
	maxDensityPermille  = 680 // degenerate: most acceptable fill, in thousandths of the grid
)

// balancedGrid draws a grid, redrawing while the candidate falls outside the
// accepted band. If no candidate fits, the least bad one is kept rather than the
// last one drawn, so the result never depends on where the redraw happened to
// stop. The pickiest grid accepts under two thirds of what it can draw, so all
// maxAttempts draws failing has probability below 1e-14.
func balancedGrid(e *entropy, size int, mirror bool) []bool {
	return balancedGridWithin(e, size, mirror, maxAttempts)
}

// balancedGridWithin draws within an explicit attempt budget. Candidate buffers
// and connectivity scratch are reused between attempts; the returned grid is
// always the accepted candidate itself or a copy of the least bad one.
func balancedGridWithin(e *entropy, size int, mirror bool, attempts int) []bool {
	if attempts < 1 {
		return nil
	}

	scratch := blockScratchPool.Get().(*blockScratch)
	defer blockScratchPool.Put(scratch)
	cells := make([]bool, size*size)
	var best []bool
	bestPenalty := 0

	for range attempts {
		fillGrid(cells, e, size, mirror)
		metrics := measureGrid(cells, size, scratch)
		total := len(cells)

		if !degenerateMetrics(metrics, total, size) {
			return cells
		}
		penalty := penaltyMetrics(metrics, total, size)
		if best == nil || penalty < bestPenalty {
			if best == nil {
				best = make([]bool, total)
			}
			copy(best, cells)
			bestPenalty = penalty
		}
	}
	return best
}

// gridMetrics holds the structural measures of one candidate grid.
type gridMetrics struct {
	filled int // cells painted with the foreground
	blocks int // 4-connected foreground blocks
}

// blockScratch reuses the traversal marks and stack between candidates. The
// marks carry a generation stamp instead of being cleared, so measuring a grid
// costs one pass over the cells rather than a pass plus a reset.
type blockScratch struct {
	marks []uint8
	stamp uint8
	stack []uint32
}

// blockScratchPool reuses traversal storage between generations, so large grids
// do not allocate their visited marks on every icon.
var blockScratchPool = sync.Pool{New: func() any { return &blockScratch{} }}

// nodeColShift packs a grid cell's column above its index, keeping the stack
// entry four bytes wide and avoiding a division per visited cell.
const nodeColShift = 16

func packNode(at, col int) uint32 {
	return uint32(at) | uint32(col)<<nodeColShift
}

func unpackNode(node uint32) (at, col int) {
	return int(node & 0xffff), int(node >> nodeColShift)
}

// measureGrid counts filled cells and 4-connected blocks of filled cells in one
// pass. It reports the same numbers as filledCells and blocks together.
func measureGrid(cells []bool, size int, scratch *blockScratch) gridMetrics {
	if cap(scratch.marks) < len(cells) {
		scratch.marks = make([]uint8, len(cells))
		scratch.stamp = 0
	} else {
		scratch.marks = scratch.marks[:len(cells)]
	}
	scratch.stamp++
	if scratch.stamp == 0 {
		clear(scratch.marks)
		scratch.stamp = 1
	}
	marks, stamp := scratch.marks, scratch.stamp
	stack := scratch.stack[:0]
	metrics := gridMetrics{}

	for row := range size {
		base := row * size
		for col := range size {
			start := base + col
			if !cells[start] {
				continue
			}
			metrics.filled++
			if marks[start] == stamp {
				continue
			}
			metrics.blocks++

			marks[start] = stamp
			stack = append(stack, packNode(start, col))
			for len(stack) > 0 {
				node := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				at, atCol := unpackNode(node)

				if at >= size {
					if next := at - size; cells[next] && marks[next] != stamp {
						marks[next] = stamp
						stack = append(stack, packNode(next, atCol))
					}
				}
				if at+size < len(cells) {
					if next := at + size; cells[next] && marks[next] != stamp {
						marks[next] = stamp
						stack = append(stack, packNode(next, atCol))
					}
				}
				if atCol > 0 {
					if next := at - 1; cells[next] && marks[next] != stamp {
						marks[next] = stamp
						stack = append(stack, packNode(next, atCol-1))
					}
				}
				if atCol+1 < size {
					if next := at + 1; cells[next] && marks[next] != stamp {
						marks[next] = stamp
						stack = append(stack, packNode(next, atCol+1))
					}
				}
			}
		}
	}

	scratch.stack = stack[:0]
	return metrics
}

// degenerate reports whether cells falls outside the band of patterns that read
// as an identicon: blank, solid, too sparse, too dense, or split into blocks
// averaging under two cells each.
func degenerate(cells []bool, size int) bool {
	var scratch blockScratch
	return degenerateMetrics(measureGrid(cells, size, &scratch), len(cells), size)
}

// degenerateMetrics reports whether a measured candidate is degenerate.
func degenerateMetrics(metrics gridMetrics, total, size int) bool {
	if metrics.filled == 0 || metrics.filled == total {
		return true
	}

	if size >= minBandSize {
		if permille := metrics.filled * 1000 / total; permille < minDensityPermille || permille > maxDensityPermille {
			return true
		}
	}

	return metrics.blocks >= minFragmentedBlocks && metrics.blocks*2 > metrics.filled
}

// visualPenalty scores distance outside the accepted band in thousandths.
func visualPenalty(cells []bool, size int) int {
	var scratch blockScratch
	return penaltyMetrics(measureGrid(cells, size, &scratch), len(cells), size)
}

// penaltyMetrics scores a measured candidate's distance outside the band.
func penaltyMetrics(metrics gridMetrics, total, size int) int {
	if metrics.filled == 0 || metrics.filled == total {
		return 2 * 1000
	}

	penalty := 0
	if size >= minBandSize {
		permille := metrics.filled * 1000 / total
		switch {
		case permille < minDensityPermille:
			penalty += minDensityPermille - permille
		case permille > maxDensityPermille:
			penalty += permille - maxDensityPermille
		}
	}

	if metrics.blocks >= minFragmentedBlocks && metrics.blocks*2 > metrics.filled {
		penalty += (metrics.blocks*2 - metrics.filled) * 1000 / metrics.filled
	}
	return penalty
}

// filledCells counts the filled cells of a grid.
func filledCells(cells []bool) int {
	filled := 0
	for _, cell := range cells {
		if cell {
			filled++
		}
	}
	return filled
}

// blocks counts the 4-connected blocks of filled cells.
func blocks(cells []bool, size int) int {
	var scratch blockScratch
	return measureGrid(cells, size, &scratch).blocks
}
