package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateRefreshToken() string {
	// Note that no error handling is necessary, as Read always succeeds.
	key := make([]byte, 32)
	rand.Read(key)

	return hex.EncodeToString(key)
}
