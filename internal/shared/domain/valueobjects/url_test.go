package valueobjects

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/shared/domain"
)

func TestValidateDestinationURL(t *testing.T) {
	t.Run("Valid URLs", func(t *testing.T) {
		validURLs := []string{
			"https://example.com",
			"http://example.com/path?query=1#frag",
			"https://github.com/gin-gonic/gin",
			"https://sub.domain.co.uk:8443/api/test",
		}
		for _, u := range validURLs {
			cleaned, err := ValidateDestinationURL(u)
			require.NoError(t, err, "URL should be valid: %s", u)
			assert.NotEmpty(t, cleaned)
		}
	})

	t.Run("Empty or too long URL", func(t *testing.T) {
		_, err := ValidateDestinationURL("")
		assert.Error(t, err)

		longURL := "https://example.com/" + strings.Repeat("a", 2050)
		_, err = ValidateDestinationURL(longURL)
		assert.Error(t, err)
	})

	t.Run("Unsupported schemes", func(t *testing.T) {
		invalidSchemes := []string{
			"ftp://example.com",
			"javascript:alert(1)",
			"file:///etc/passwd",
			"data:text/html,test",
		}
		for _, u := range invalidSchemes {
			_, err := ValidateDestinationURL(u)
			assert.Error(t, err, "Scheme should be rejected: %s", u)
		}
	})

	t.Run("SSRF Loopback & Private IPs Blocked", func(t *testing.T) {
		ssrfURLs := []string{
			"http://localhost/admin",
			"http://127.0.0.1:8080/secret",
			"http://127.0.0.2",
			"http://10.0.0.1/internal",
			"http://192.168.1.1/router",
			"http://172.16.0.5/service",
			"http://169.254.169.254/latest/meta-data/", // AWS metadata
			"http://metadata.google.internal/computeMetadata/v1/",
			"http://0.0.0.0",
			"http://[::1]/admin",
		}
		for _, u := range ssrfURLs {
			_, err := ValidateDestinationURL(u)
			require.Error(t, err, "SSRF destination should be blocked: %s", u)
			var appErr *domain.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, domain.CodeSSRFBlocked, appErr.Code(), "Error code should be SSRF_DETECTED for: %s", u)
		}
	})
}
