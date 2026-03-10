package crawler

import (
	"bufio"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RobotsValidator validates URLs against robots.txt rules
type RobotsValidator struct {
	baseURL         string
	disallowedPaths []string
	userAgent       string
	crawlDelay      time.Duration
}

// NewRobotsValidator creates a new robots.txt validator
func NewRobotsValidator(baseURL, userAgent string) (*RobotsValidator, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	robotsURL := fmt.Sprintf("%s://%s/robots.txt", u.Scheme, u.Host)

	validator := &RobotsValidator{
		baseURL:         baseURL,
		disallowedPaths: []string{},
		userAgent:       userAgent,
		crawlDelay:      time.Millisecond * 100, // default
	}

	// Fetch and parse robots.txt
	if err := validator.fetch(robotsURL); err != nil {
		// If robots.txt doesn't exist or fails, allow all (per spec)
		return validator, nil
	}

	return validator, nil
}

func (r *RobotsValidator) fetch(robotsURL string) error {
	if err := ValidateURL(robotsURL); err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(robotsURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// No robots.txt means allow all
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("robots.txt returned status %d", resp.StatusCode)
	}

	return r.parse(resp)
}

func (r *RobotsValidator) parse(resp *http.Response) error {
	scanner := bufio.NewScanner(resp.Body)
	var relevantUserAgent bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		directive := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch directive {
		case "user-agent":
			// Check if this block applies to us
			relevantUserAgent = value == "*" || strings.Contains(strings.ToLower(r.userAgent), strings.ToLower(value))
		case "disallow":
			if relevantUserAgent && value != "" {
				r.disallowedPaths = append(r.disallowedPaths, value)
			}
		case "crawl-delay":
			if relevantUserAgent {
				// Parse crawl delay if specified
				var delay float64
				fmt.Sscanf(value, "%f", &delay)
				if delay > 0 {
					r.crawlDelay = time.Duration(delay * float64(time.Second))
				}
			}
		}
	}

	return scanner.Err()
}

// IsAllowed checks if a URL is allowed by robots.txt
func (r *RobotsValidator) IsAllowed(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	path := u.Path
	if path == "" {
		path = "/"
	}

	for _, disallowed := range r.disallowedPaths {
		if strings.HasPrefix(path, disallowed) {
			return false
		}
	}

	return true
}

// GetCrawlDelay returns the crawl delay specified in robots.txt
func (r *RobotsValidator) GetCrawlDelay() time.Duration {
	return r.crawlDelay
}
