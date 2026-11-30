package auth

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const (
	verificationCodeLength  = 6
	verificationMaxAttempts = 5
)

func generateVerificationCode() (string, error) {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(verificationCodeLength), nil)

	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", err
	}

	code := n.String()
	if pad := verificationCodeLength - len(code); pad > 0 {
		code = strings.Repeat("0", pad) + code
	}
	return code, nil
}

func isVerificationCodeFormat(code string) bool {
	if len(code) != verificationCodeLength {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
