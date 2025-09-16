package randomstrings

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateRandomBytes(s int) ([]byte, error) {
	b := make([]byte, s)
	_,err := rand.Read(b)
	return b, err
}

func GenerateRandomString(s int) (string, error) {
	b, err := GenerateRandomBytes(s)
	return base64.URLEncoding.EncodeToString(b), err
}


