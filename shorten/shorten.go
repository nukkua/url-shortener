package shorten

import (
	"crypto/sha256"
	"encoding/base64"
)

func Encode(url string) string {
	h := sha256.Sum256([]byte(url)) // create the sha256 sum with the []byte type
	return base64.URLEncoding.EncodeToString(h[:6])[:8] // base64.URLEncoding.EncodeToString()
}

