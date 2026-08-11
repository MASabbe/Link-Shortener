package domain

import (
	"regexp"
	"strings"

	"link-shortener/internal/shared/domain"
)

var (
	// aliasRegex permits alphanumeric, dashes, and underscores between 3 and 64 characters.
	aliasRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,64}$`)

	// ReservedAliases contains system routes and prefixes that cannot be claimed as short URL aliases.
	ReservedAliases = map[string]bool{
		"api":         true,
		"v1":          true,
		"v2":          true,
		"auth":        true,
		"users":       true,
		"urls":        true,
		"redirects":   true,
		"analytics":   true,
		"health":      true,
		"healthz":     true,
		"ready":       true,
		"readyz":      true,
		"admin":       true,
		"administrator": true,
		"docs":        true,
		"swagger":     true,
		"static":      true,
		"assets":      true,
		"login":       true,
		"register":    true,
		"logout":      true,
		"signup":      true,
		"signin":      true,
		"dashboard":   true,
		"metrics":     true,
		"ping":        true,
		"favicon.ico": true,
		"robots.txt":  true,
		"sitemap.xml": true,
		"app":         true,
		"short":       true,
		"root":        true,
	}
)

// ValidateCustomAlias validates custom alias syntax, character set, length, and reserved keywords.
func ValidateCustomAlias(alias string) error {
	clean := strings.TrimSpace(alias)
	if clean == "" {
		return domain.NewValidationError("Custom alias cannot be empty", nil)
	}

	if IsReservedAlias(clean) {
		return domain.NewValidationError("The specified alias is a reserved system keyword and cannot be used", nil)
	}

	if len(clean) < 3 || len(clean) > 64 {
		return domain.NewValidationError("Custom alias must be between 3 and 64 characters long", nil)
	}

	if !aliasRegex.MatchString(clean) {
		return domain.NewValidationError("Custom alias may only contain alphanumeric characters, underscores, and dashes", nil)
	}

	return nil
}

// IsReservedAlias checks if a word is in the reserved aliases list.
func IsReservedAlias(alias string) bool {
	lower := strings.ToLower(strings.TrimSpace(alias))
	return ReservedAliases[lower]
}
