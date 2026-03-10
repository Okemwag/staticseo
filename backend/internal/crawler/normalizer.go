package crawler

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"
)

// NormalizeURL normalizes a URL for consistent comparison and storage
func NormalizeURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	// Ensure scheme
	if u.Scheme == "" {
		u.Scheme = "https"
	}

	// Normalize scheme to lowercase
	u.Scheme = strings.ToLower(u.Scheme)

	// Normalize host to lowercase
	u.Host = strings.ToLower(u.Host)

	// Remove default ports
	host := u.Host
	if (u.Scheme == "http" && strings.HasSuffix(host, ":80")) ||
		(u.Scheme == "https" && strings.HasSuffix(host, ":443")) {
		u.Host = strings.TrimSuffix(host, ":80")
		u.Host = strings.TrimSuffix(u.Host, ":443")
	}

	// Remove trailing slash from path (except for root)
	if u.Path != "/" {
		u.Path = strings.TrimSuffix(u.Path, "/")
	}

	// Remove fragment
	u.Fragment = ""

	// Sort query parameters for consistency
	if u.RawQuery != "" {
		query := u.Query()
		u.RawQuery = query.Encode()
	}

	return u.String(), nil
}

// HashURL generates a SHA-256 hash of a URL for indexing
func HashURL(normalizedURL string) string {
	hash := sha256.Sum256([]byte(normalizedURL))
	return fmt.Sprintf("%x", hash)
}

// IsSameDomain checks if two URLs are on the same domain
func IsSameDomain(url1, url2 string) bool {
	u1, err1 := url.Parse(url1)
	u2, err2 := url.Parse(url2)

	if err1 != nil || err2 != nil {
		return false
	}

	return strings.EqualFold(u1.Host, u2.Host)
}

// IsSubdomainOf checks if url1 is a subdomain of url2
func IsSubdomainOf(url1, url2 string) bool {
	u1, err1 := url.Parse(url1)
	u2, err2 := url.Parse(url2)

	if err1 != nil || err2 != nil {
		return false
	}

	host1 := strings.ToLower(u1.Host)
	host2 := strings.ToLower(u2.Host)

	return host1 == host2 || strings.HasSuffix(host1, "."+host2)
}

// ResolveReference resolves a relative URL against a base URL
func ResolveReference(baseURL, relativeURL string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	rel, err := url.Parse(relativeURL)
	if err != nil {
		return "", err
	}

	resolved := base.ResolveReference(rel)
	return NormalizeURL(resolved.String())
}
