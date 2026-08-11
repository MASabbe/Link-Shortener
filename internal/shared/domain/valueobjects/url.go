package valueobjects

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"link-shortener/internal/shared/domain"
)

const (
	// MaxURLLength is the maximum allowed character length for destination URLs.
	MaxURLLength = 2048
)

// Private and reserved IP blocks for SSRF prevention
var privateIPBlocks []*net.IPNet

func init() {
	cidrs := []string{
		"127.0.0.0/8",          // IPv4 loopback
		"10.0.0.0/8",           // RFC1918 private
		"172.16.0.0/12",        // RFC1918 private
		"192.168.0.0/16",       // RFC1918 private
		"169.254.0.0/16",       // IPv4 link-local / Cloud metadata (AWS, GCP, Azure)
		"0.0.0.0/8",            // Broadcast / Current network
		"::1/128",              // IPv6 loopback
		"fc00::/7",             // IPv6 unique local
		"fe80::/10",            // IPv6 link-local
	}

	for _, cidr := range cidrs {
		_, block, err := net.ParseCIDR(cidr)
		if err == nil {
			privateIPBlocks = append(privateIPBlocks, block)
		}
	}
}

// ValidateDestinationURL validates the destination URL for syntax, scheme, length, and SSRF vulnerabilities.
func ValidateDestinationURL(rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", domain.NewValidationError("Destination URL cannot be empty", nil)
	}

	if len(trimmed) > MaxURLLength {
		return "", domain.NewValidationError(fmt.Sprintf("Destination URL exceeds maximum length of %d characters", MaxURLLength), nil)
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return "", domain.NewValidationError("Invalid destination URL format", err.Error())
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", domain.NewValidationError("Destination URL must use http or https scheme", nil)
	}

	host := parsed.Hostname()
	if host == "" {
		return "", domain.NewValidationError("Destination URL must contain a valid host", nil)
	}

	// Check for dangerous hostnames (SSRF prevention)
	lowerHost := strings.ToLower(host)
	if lowerHost == "localhost" || lowerHost == "metadata.google.internal" || strings.HasSuffix(lowerHost, ".localhost") {
		return "", domain.NewSSRFError("Destination URL cannot point to localhost or internal services")
	}

	// If host is an IP address, check against private and link-local ranges
	ip := net.ParseIP(host)
	if ip != nil {
		if isPrivateIP(ip) {
			return "", domain.NewSSRFError("Destination URL cannot point to private or loopback IP addresses")
		}
	}

	return parsed.String(), nil
}

func isPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, block := range privateIPBlocks {
		if block.Contains(ip) {
			return true
		}
	}
	return false
}
