package utils

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func GenerateID(prefix string, length int) string {
	if length < 1 {
		length = 6
	}
	// bytes length is half hex length rounded up
	numBytes := (length + 1) / 2
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	id := strings.ToUpper(hex.EncodeToString(b))
	if len(id) > length {
		id = id[:length]
	}
	return prefix + id
}
