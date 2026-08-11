package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
)

// HashIP creates a privacy-safe one-way SHA-256 representation of an IP address.
func HashIP(ip string) string {
	clean := strings.TrimSpace(ip)
	if clean == "" {
		return "unknown"
	}
	hash := sha256.Sum256([]byte(clean))
	return hex.EncodeToString(hash[:])
}

// ExtractRefererDomain extracts the base domain from a referer URL.
func ExtractRefererDomain(referer string) string {
	clean := strings.TrimSpace(referer)
	if clean == "" {
		return "Direct / Unknown"
	}

	parsed, err := url.Parse(clean)
	if err != nil || parsed.Host == "" {
		return "Direct / Unknown"
	}

	host := strings.ToLower(parsed.Host)
	// Strip port if present
	if idx := strings.IndexByte(host, ':'); idx != -1 {
		host = host[:idx]
	}

	return host
}

// ParseUserAgent extracts browser, OS, and device type from User-Agent string without external dependencies.
func ParseUserAgent(ua string) (browser string, os string, deviceType string) {
	lowerUA := strings.ToLower(ua)
	if lowerUA == "" {
		return "Unknown", "Unknown", "desktop"
	}

	// 1. Device Type
	if strings.Contains(lowerUA, "bot") || strings.Contains(lowerUA, "crawler") || strings.Contains(lowerUA, "spider") {
		deviceType = "bot"
	} else if strings.Contains(lowerUA, "tablet") || strings.Contains(lowerUA, "ipad") {
		deviceType = "tablet"
	} else if strings.Contains(lowerUA, "mobile") || strings.Contains(lowerUA, "android") || strings.Contains(lowerUA, "iphone") {
		deviceType = "mobile"
	} else {
		deviceType = "desktop"
	}

	// 2. OS
	if strings.Contains(lowerUA, "iphone") || strings.Contains(lowerUA, "ipad") || strings.Contains(lowerUA, "ios") {
		os = "iOS"
	} else if strings.Contains(lowerUA, "android") {
		os = "Android"
	} else if strings.Contains(lowerUA, "windows") {
		os = "Windows"
	} else if strings.Contains(lowerUA, "macintosh") || strings.Contains(lowerUA, "mac os") {
		os = "macOS"
	} else if strings.Contains(lowerUA, "linux") {
		os = "Linux"
	} else {
		os = "Other"
	}

	// 3. Browser
	if strings.Contains(lowerUA, "edg/") || strings.Contains(lowerUA, "edge/") {
		browser = "Edge"
	} else if strings.Contains(lowerUA, "opr/") || strings.Contains(lowerUA, "opera") {
		browser = "Opera"
	} else if strings.Contains(lowerUA, "chrome") && !strings.Contains(lowerUA, "chromium") {
		browser = "Chrome"
	} else if strings.Contains(lowerUA, "firefox") {
		browser = "Firefox"
	} else if strings.Contains(lowerUA, "safari") && !strings.Contains(lowerUA, "chrome") {
		browser = "Safari"
	} else if deviceType == "bot" {
		browser = "Bot / Crawler"
	} else {
		browser = "Other"
	}

	return browser, os, deviceType
}
