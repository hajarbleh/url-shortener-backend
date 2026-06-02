package shortcode

import (
	"crypto/rand"
	"math/big"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

const DefaultRandomLength = 6

// Random generates a cryptographically random base62 string of the given length.
func Random(length int) (string, error) {
	buf := make([]byte, length)
	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		buf[i] = alphabet[n.Int64()]
	}
	return string(buf), nil
}

// Encode converts an auto-increment ID to a base62 short code.
// ID 1 → "1", ID 1_000_000 → "4c92"
func Encode(id uint) string {
	if id == 0 {
		return string(alphabet[0])
	}

	buf := make([]byte, 0, 8)
	for id > 0 {
		buf = append(buf, alphabet[id%62])
		id /= 62
	}

	// reverse
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf)
}
