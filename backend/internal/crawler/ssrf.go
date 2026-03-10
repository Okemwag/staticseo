package crawler

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Private and reserved IP ranges that should be blocked
var privateIPBlocks []*net.IPNet

func init() {
	// Initialize private/reserved IP blocks
	cidrBlocks := []string{
		// IPv4 private ranges
		"127.0.0.0/8",        // Loopback
		"10.0.0.0/8",         // Private Class A
		"172.16.0.0/12",      // Private Class B
		"192.168.0.0/16",     // Private Class C
		"169.254.0.0/16",     // Link-local
		"0.0.0.0/8",          // Current network
		"100.64.0.0/10",      // Shared address space (CGNAT)
		"192.0.0.0/24",       // IETF Protocol Assignments
		"192.0.2.0/24",       // TEST-NET-1
		"198.51.100.0/24",    // TEST-NET-2
		"203.0.113.0/24",     // TEST-NET-3
		"224.0.0.0/4",        // Multicast
		"240.0.0.0/4",        // Reserved for future use
		"255.255.255.255/32", // Broadcast

		// IPv6 private/reserved ranges
		"::1/128",       // Loopback
		"fc00::/7",      // Unique local address
		"fe80::/10",     // Link-local
		"ff00::/8",      // Multicast
		"::ffff:0:0/96", // IPv4-mapped (to catch IPv4 through IPv6)
	}

	for _, cidr := range cidrBlocks {
		_, block, err := net.ParseCIDR(cidr)
		if err == nil {
			privateIPBlocks = append(privateIPBlocks, block)
		}
	}
}

// IsPrivateIP checks if an IP address is in a private/reserved range
func IsPrivateIP(ip net.IP) bool {
	if ip == nil {
		return true // Treat nil as private (block it)
	}

	// Check if IP is unspecified (0.0.0.0 or ::)
	if ip.IsUnspecified() {
		return true
	}

	// Check if IP is loopback
	if ip.IsLoopback() {
		return true
	}

	// Check if IP is link-local unicast
	if ip.IsLinkLocalUnicast() {
		return true
	}

	// Check if IP is link-local multicast
	if ip.IsLinkLocalMulticast() {
		return true
	}

	// Check against our CIDR blocks
	for _, block := range privateIPBlocks {
		if block.Contains(ip) {
			return true
		}
	}

	return false
}

// ValidateURL checks if a URL is safe to fetch (not pointing to internal resources)
func ValidateURL(urlStr string) error {
	// Parse the URL
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Only allow http and https schemes
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported scheme: %s", scheme)
	}

	// Get the hostname
	hostname := parsed.Hostname()
	if hostname == "" {
		return fmt.Errorf("empty hostname")
	}

	// Block localhost variants
	lowercaseHost := strings.ToLower(hostname)
	if lowercaseHost == "localhost" || strings.HasSuffix(lowercaseHost, ".localhost") {
		return fmt.Errorf("localhost access is not allowed")
	}

	// Resolve the hostname to IP addresses
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return fmt.Errorf("failed to resolve hostname: %w", err)
	}

	if len(ips) == 0 {
		return fmt.Errorf("hostname resolved to no IP addresses")
	}

	// Check all resolved IPs - block if any is private
	for _, ip := range ips {
		if IsPrivateIP(ip) {
			// This should not happen for public IPs like 23.42.246.13
			// Let's add more context
			return fmt.Errorf("access to internal IP %s is not allowed (hostname: %s)", ip.String(), hostname)
		}
	}

	return nil
}

// ValidateIPAddress checks if an IP address string is safe
func ValidateIPAddress(ipStr string) error {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return fmt.Errorf("invalid IP address: %s", ipStr)
	}

	if IsPrivateIP(ip) {
		return fmt.Errorf("access to internal IP %s is not allowed", ipStr)
	}

	return nil
}

// ValidateURLBasic performs basic URL validation without DNS resolution
// This is less strict but avoids false positives
func ValidateURLBasic(urlStr string) error {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Only allow http and https schemes
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported scheme: %s", scheme)
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return fmt.Errorf("empty hostname")
	}

	// Block obvious localhost variants
	lowercaseHost := strings.ToLower(hostname)
	if lowercaseHost == "localhost" || strings.HasSuffix(lowercaseHost, ".localhost") {
		return fmt.Errorf("localhost access is not allowed")
	}

	// If hostname is an IP address, check if it's private
	if ip := net.ParseIP(hostname); ip != nil {
		if IsPrivateIP(ip) {
			return fmt.Errorf("access to internal IP %s is not allowed", ip.String())
		}
	}

	return nil
}
