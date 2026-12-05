package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// Base62 alphabet
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = int64(len(alphabet))

const tempCodePrefixes = "abcdefg"
const permanentCodePrefixes = "hijklmnopqrstuvwxyz"

func EncodeBase62(val int64) (string, error) {
	if val <= 0 {
		return "", fmt.Errorf("invalid val %d: must be positive", val)
	}

	prefixIdx := val % int64(len(permanentCodePrefixes))
	prefix := permanentCodePrefixes[prefixIdx]

	var buf []byte
	for val > 0 {
		remainder := val % base
		buf = append(buf, alphabet[remainder])
		val /= base
	}

	// Reverse remainders into most-significant-first order
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(prefix) + string(buf), nil
}

func GenerateRandomCode(bodyLen int) (string, error) {
	if bodyLen <= 0 {
		return "", fmt.Errorf("invalid bodyLen %d: must be positive", bodyLen)
	}

	prefixIdx, err := rand.Int(rand.Reader, big.NewInt(int64(len(tempCodePrefixes))))
	if err != nil {
		return "", err
	}

	buf := make([]byte, 1+bodyLen)
	buf[0] = tempCodePrefixes[prefixIdx.Int64()]

	alphabetLen := big.NewInt(base)
	for i := 1; i <= bodyLen; i++ {
		idx, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		buf[i] = alphabet[idx.Int64()]
	}

	return string(buf), nil
}

type CodeSource int

const (
	CodeSourceUnknown = iota
	CodeSourceTemp
	CodeSourcePermanent
)

func ClassifyCode(code string) CodeSource {
	if code == "" {
		return CodeSourceUnknown
	}

	first := code[0]
	switch {
	case strings.IndexByte(tempCodePrefixes, first) >= 0:
		return CodeSourceTemp
	case strings.IndexByte(permanentCodePrefixes, first) >= 0:
		return CodeSourcePermanent
	default:
		return CodeSourceUnknown
	}
}
