package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sharedDomain "link-shortener/internal/shared/domain"
)

func TestValidateCustomAlias(t *testing.T) {
	t.Run("Valid Custom Aliases", func(t *testing.T) {
		valid := []string{
			"my-link",
			"promo_2026",
			"LaunchDay",
			"abc",
			"cool-project_123",
			strings.Repeat("a", 64),
		}
		for _, alias := range valid {
			err := ValidateCustomAlias(alias)
			require.NoError(t, err, "Alias should be valid: %s", alias)
		}
	})

	t.Run("Invalid Lengths", func(t *testing.T) {
		tooShort := "ab"
		err := ValidateCustomAlias(tooShort)
		require.Error(t, err)

		tooLong := strings.Repeat("a", 65)
		err = ValidateCustomAlias(tooLong)
		require.Error(t, err)
	})

	t.Run("Invalid Characters", func(t *testing.T) {
		invalid := []string{
			"my link",      // space
			"promo@2026",   // @
			"launch/day",   // slash
			"link.html",    // dot
			"link?query=1", // query
			"link#tag",     // hash
		}
		for _, alias := range invalid {
			err := ValidateCustomAlias(alias)
			require.Error(t, err, "Alias with invalid characters should fail: %s", alias)
			var appErr *sharedDomain.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, sharedDomain.CodeInvalidInput, appErr.Code())
		}
	})

	t.Run("Reserved System Keywords", func(t *testing.T) {
		reserved := []string{
			"api",
			"v1",
			"auth",
			"users",
			"urls",
			"health",
			"ready",
			"admin",
			"docs",
			"swagger",
			"login",
			"register",
			"dashboard",
		}
		for _, alias := range reserved {
			err := ValidateCustomAlias(alias)
			require.Error(t, err, "Reserved alias should fail: %s", alias)
			assert.Contains(t, err.Error(), "reserved system keyword")
		}
	})
}
