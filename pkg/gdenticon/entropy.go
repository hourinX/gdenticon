// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"crypto/sha256"
	"encoding/binary"
	"sync"
)

// entropy reads bits from a digest, most significant bit first. Whole bytes are
// staged into a word so grids can consume a row of bits per call.
type entropy struct {
	seed    []byte
	block   []byte
	next    []byte
	index   int
	word    uint64
	have    uint8
	counter uint64
}

// sha256Pool reuses SHA-256 state for the short domain-separation hash, which is
// far cheaper to reset than to allocate.
var sha256Pool = sync.Pool{New: func() any { return sha256.New() }}

func newEntropy(seed []byte) *entropy {
	return &entropy{seed: seed, block: seed}
}

// Bits consumes n bits, at most 64, returning the first bit in the most
// significant position of the result.
func (e *entropy) Bits(n uint8) uint64 {
	var bits uint64
	for n > 0 {
		if e.have == 0 {
			e.refill()
		}
		take := n
		if take > e.have {
			take = e.have
		}
		bits = bits<<take | e.word>>(64-take)
		e.word <<= take
		e.have -= take
		n -= take
	}
	return bits
}

// refill stages whole bytes into the word until it is full or the block ends.
func (e *entropy) refill() {
	for e.have <= 56 {
		if e.index == len(e.block) {
			e.extend()
		}
		e.word |= uint64(e.block[e.index]) << (56 - e.have)
		e.index++
		e.have += 8
	}
}

// extend replaces the block with the next counter-mode one, so the stream never
// runs dry however many bits a grid asks for. The digest buffer is reused,
// because large grids extend the stream many times per candidate.
func (e *entropy) extend() {
	e.counter++
	var c [8]byte
	binary.BigEndian.PutUint64(c[:], e.counter)

	h := sha256.New()
	h.Write(e.seed)
	h.Write(c[:])
	e.next = h.Sum(e.next[:0])
	e.block = e.next
	e.index = 0
}
