package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// newID membuat ID acak untuk entitas.
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }
