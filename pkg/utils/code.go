package utils

import "fmt"

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = int64(len(alphabet))

const permanentCodePrefixes = "hijklmnopqrstuvwxyz"

func EncodeBase62(val int64) (string, error) {
	if val <= 0 {
		return "", fmt.Errorf("invalid code_int %d: must be positive", val)
	}

	prefix_idx := int(val % int64(len(permanentCodePrefixes)))
	prefix := permanentCodePrefixes[prefix_idx]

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
