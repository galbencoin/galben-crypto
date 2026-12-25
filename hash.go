package crypto

import "crypto/sha3"

func SHA3Sum384(data []byte) [48]byte {
	return sha3.Sum384(data)
}

func SHA3Sum512(data []byte) [64]byte {
	return sha3.Sum512(data)
}
