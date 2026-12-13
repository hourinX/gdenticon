// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
)

const DefaultDigest = "md5" // digest used when a caller names none

// MD5 returns the MD5 digest of id.
func MD5(id string) []byte { sum := md5.Sum([]byte(id)); return sum[:] }

// SHA1 returns the SHA-1 digest of id.
func SHA1(id string) []byte { sum := sha1.Sum([]byte(id)); return sum[:] }

// SHA224 returns the SHA-224 digest of id.
func SHA224(id string) []byte { sum := sha256.Sum224([]byte(id)); return sum[:] }

// SHA256 returns the SHA-256 digest of id.
func SHA256(id string) []byte { sum := sha256.Sum256([]byte(id)); return sum[:] }

// SHA384 returns the SHA-384 digest of id.
func SHA384(id string) []byte { sum := sha512.Sum384([]byte(id)); return sum[:] }

// SHA512 returns the SHA-512 digest of id.
func SHA512(id string) []byte { sum := sha512.Sum512([]byte(id)); return sum[:] }

// SHA512_224 returns the SHA-512/224 digest of id.
func SHA512_224(id string) []byte { sum := sha512.Sum512_224([]byte(id)); return sum[:] }

// SHA512_256 returns the SHA-512/256 digest of id.
func SHA512_256(id string) []byte { sum := sha512.Sum512_256([]byte(id)); return sum[:] }

// SHA3_224 returns the SHA3-224 digest of id.
func SHA3_224(id string) []byte { sum := sha3.Sum224([]byte(id)); return sum[:] }

// SHA3_256 returns the SHA3-256 digest of id.
func SHA3_256(id string) []byte { sum := sha3.Sum256([]byte(id)); return sum[:] }

// SHA3_384 returns the SHA3-384 digest of id.
func SHA3_384(id string) []byte { sum := sha3.Sum384([]byte(id)); return sum[:] }

// SHA3_512 returns the SHA3-512 digest of id.
func SHA3_512(id string) []byte { sum := sha3.Sum512([]byte(id)); return sum[:] }

var digests = map[string]DigestFunc{
	DefaultDigest: MD5,
	"sha1":        SHA1,
	"sha224":      SHA224,
	"sha256":      SHA256,
	"sha384":      SHA384,
	"sha512":      SHA512,
	"sha512-224":  SHA512_224,
	"sha512-256":  SHA512_256,
	"sha3-224":    SHA3_224,
	"sha3-256":    SHA3_256,
	"sha3-384":    SHA3_384,
	"sha3-512":    SHA3_512,
}

// Digest returns the digest function registered under name.
func Digest(name string) (DigestFunc, bool) {
	fn, ok := digests[name]
	return fn, ok
}
