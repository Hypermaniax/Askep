package pengguna

import (
	"crypto/rand"
	"fmt"
)

const (
	temporaryPasswordLength   = 16
	temporaryPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
)

func generateTemporaryPassword() (string, error) {
	alphabetLen := len(temporaryPasswordAlphabet)
	limit := 256 - (256 % alphabetLen)
	result := make([]byte, 0, temporaryPasswordLength)
	buffer := make([]byte, temporaryPasswordLength*2)
	for len(result) < temporaryPasswordLength {
		if _, err := rand.Read(buffer); err != nil {
			return "", fmt.Errorf("membuat password sementara: %w", err)
		}
		for _, randomByte := range buffer {
			if int(randomByte) >= limit {
				continue
			}
			result = append(result, temporaryPasswordAlphabet[int(randomByte)%alphabetLen])
			if len(result) == temporaryPasswordLength {
				break
			}
		}
	}
	return string(result), nil
}
