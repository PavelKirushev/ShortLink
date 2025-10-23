package utils

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateShortID() string {
	bytes := make([]byte, 4)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
