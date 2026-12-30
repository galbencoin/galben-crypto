// Package crypto provides the SHA3 digests shared by every Galben module.
// Keeping both functions here fixes a single hash implementation for the
// whole protocol.
package crypto

import "crypto/sha3"

// SHA3Sum384 returns the SHA3-384 digest of data. Addresses, transaction
// identifiers and activity proofs use this size.
func SHA3Sum384(data []byte) [48]byte {
	return sha3.Sum384(data)
}

// SHA3Sum512 returns the SHA3-512 digest of data. Block hashes, proof of work
// and Merkle trees use this size.
func SHA3Sum512(data []byte) [64]byte {
	return sha3.Sum512(data)
}
