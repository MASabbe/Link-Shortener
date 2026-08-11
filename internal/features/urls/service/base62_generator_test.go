package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBase62Generator(t *testing.T) {
	gen := NewBase62Generator()

	t.Run("Default Length Generation", func(t *testing.T) {
		code, err := gen.Generate(0)
		require.NoError(t, err)
		assert.Len(t, code, DefaultShortCodeLength)

		for _, char := range code {
			assert.True(t, strings.ContainsRune(Base62Alphabet, char), "Character %c must be in Base62 alphabet", char)
		}
	})

	t.Run("Custom Length Generation", func(t *testing.T) {
		lengths := []int{5, 8, 10, 16}
		for _, l := range lengths {
			code, err := gen.Generate(l)
			require.NoError(t, err)
			assert.Len(t, code, l)
		}
	})

	t.Run("Collision Resistance Across Consecutive Calls", func(t *testing.T) {
		seen := make(map[string]bool)
		for i := 0; i < 1000; i++ {
			code, err := gen.Generate(7)
			require.NoError(t, err)
			assert.False(t, seen[code], "Collision detected on code: %s", code)
			seen[code] = true
		}
	})
}
