package shortcode

import (
	"crypto/rand"
	"errors"
	"math/big"
)

var ErrInvalidLength = errors.New("length must be between 4 and 10")

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func isValid(code string) bool {
	if len(code) < 4 && len(code) > 10 {
		return false
	}

	for _, r := range code {
		isDigit := r >= '0' && r <= 9
		isChar := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !isDigit && !isChar {
			return false
		}
	}

	return true
}

func Generate(length int) (string, error) {
	if length < 4 || length > 10 {
		return "", ErrInvalidLength
	}

	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		code[i] = alphabet[n.Int64()]
	}
	return string(code), nil
}
