package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	// Base62Alphabet contains the 62 alphanumeric characters used for short codes.
	Base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// DefaultShortCodeLength is the default length for generated short codes.
	DefaultShortCodeLength = 7
)

// Base62Generator implements domain.ShortCodeGenerator using crypto/rand.
type Base62Generator struct{}

// NewBase62Generator creates a new Base62Generator.
func NewBase62Generator() *Base62Generator {
	return &Base62Generator{}
}

// Generate creates a cryptographically secure random Base62 short code of specified length.
func (g *Base62Generator) Generate(length int) (string, error) {
	if length <= 0 {
		length = DefaultShortCodeLength
	}

	alphabetLen := big.NewInt(int64(len(Base62Alphabet)))
	result := make([]byte, length)

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", fmt.Errorf("failed to generate random index: %w", err)
		}
		result[i] = Base62Alphabet[num.Int64()]
	}

	return string(result), nil
}
