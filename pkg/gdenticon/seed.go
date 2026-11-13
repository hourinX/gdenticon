package gdenticon

import (
	"crypto/sha256"
	"encoding/binary"
)

// SeedUnit returns a deterministic fraction in [0,1) for a nonnegative slot.
func SeedUnit(seed [32]byte, slot int) float64 {
	if block := slot / 8; block > 0 {
		var input [40]byte
		copy(input[:], seed[:])
		binary.BigEndian.PutUint64(input[32:], uint64(block))
		seed = sha256.Sum256(input[:])
	}
	return float64(binary.BigEndian.Uint32(seed[(slot%8)*4:])) / (1 << 32)
}
