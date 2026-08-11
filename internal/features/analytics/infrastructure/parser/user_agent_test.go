package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashIP(t *testing.T) {
	ip1 := "192.0.2.1"
	hash1 := HashIP(ip1)
	assert.Len(t, hash1, 64)
	assert.Equal(t, hash1, HashIP(ip1), "Hashing same IP must be deterministic")

	ip2 := "203.0.113.195"
	hash2 := HashIP(ip2)
	assert.NotEqual(t, hash1, hash2)

	assert.Equal(t, "unknown", HashIP(""))
}

func TestExtractRefererDomain(t *testing.T) {
	testCases := []struct {
		referer  string
		expected string
	}{
		{"https://twitter.com/post/123", "twitter.com"},
		{"http://news.ycombinator.com:8080/item?id=1", "news.ycombinator.com"},
		{"https://sub.domain.co.uk/page", "sub.domain.co.uk"},
		{"", "Direct / Unknown"},
		{"invalid-url", "Direct / Unknown"},
	}

	for _, tc := range testCases {
		res := ExtractRefererDomain(tc.referer)
		assert.Equal(t, tc.expected, res)
	}
}

func TestParseUserAgent(t *testing.T) {
	t.Run("Chrome on Windows", func(t *testing.T) {
		ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
		browser, os, device := ParseUserAgent(ua)
		assert.Equal(t, "Chrome", browser)
		assert.Equal(t, "Windows", os)
		assert.Equal(t, "desktop", device)
	})

	t.Run("Safari on iPhone (Mobile)", func(t *testing.T) {
		ua := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1"
		browser, os, device := ParseUserAgent(ua)
		assert.Equal(t, "Safari", browser)
		assert.Equal(t, "iOS", os)
		assert.Equal(t, "mobile", device)
	})

	t.Run("Firefox on Linux", func(t *testing.T) {
		ua := "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/119.0"
		browser, os, device := ParseUserAgent(ua)
		assert.Equal(t, "Firefox", browser)
		assert.Equal(t, "Linux", os)
		assert.Equal(t, "desktop", device)
	})

	t.Run("Googlebot Crawler", func(t *testing.T) {
		ua := "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
		browser, _, device := ParseUserAgent(ua)
		assert.Equal(t, "Bot / Crawler", browser)
		assert.Equal(t, "bot", device)
	})
}
