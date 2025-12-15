package hash

import (
	"encoding/hex"
	"hash"

	"lukechampine.com/blake3"
)

const DeleftHashSize = 32

func HashString(bytes []byte) string {
	var h hash.Hash
	h = blake3.New(DeleftHashSize, nil)

	h.Write(bytes)

	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}
