// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package anime

import (
	"crypto/sha256"
	"encoding/binary"
)

const seedNamespace = "gdenticon/anime/v1" // anime seed setting: algorithm version namespace

// seed stores deterministic entropy without retaining the source Identifier.
type seed [sha256.Size]byte

// newRootSeed derives the versioned Anime root Seed from identifier.
func newRootSeed(identifier string) seed {
	data := make([]byte, 0, len(seedNamespace)+1+len(identifier))
	data = append(data, seedNamespace...)
	data = append(data, 0)
	data = append(data, identifier...)
	return seed(sha256.Sum256(data))
}

// derive returns an independent deterministic Seed for domain.
func (s seed) derive(domain string) seed {
	data := make([]byte, 0, len(s)+1+len(domain))
	data = append(data, s[:]...)
	data = append(data, 0)
	data = append(data, domain...)
	return seed(sha256.Sum256(data))
}

// unit returns a deterministic value in the half-open interval [0, 1).
func (s seed) unit(index uint32) float64 {
	var counter [4]byte
	binary.BigEndian.PutUint32(counter[:], index)
	data := make([]byte, 0, len(s)+len(counter))
	data = append(data, s[:]...)
	data = append(data, counter[:]...)
	digest := sha256.Sum256(data)
	value := binary.BigEndian.Uint64(digest[:8]) >> 11
	return float64(value) / float64(uint64(1)<<53)
}

// choice returns a deterministic index in [0, count).
func (s seed) choice(index uint32, count int) int {
	if count <= 0 {
		panic("anime seed choice count must be positive")
	}
	return int(s.unit(index) * float64(count))
}
