package crawler

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Sitemap represents a sitemap XML structure
type Sitemap struct {
	URLs []SitemapURL `xml:"url"`
}

// SitemapURL represents a URL entry in sitemap
type SitemapURL struct {
	Loc        string  `xml:"loc"`
	LastMod    string  `xml:"lastmod"`
	ChangeFreq string  `xml:"changefreq"`
	Priority   float64 `xml:"priority"`
}

// SitemapIndex represents a sitemap index file
type SitemapIndex struct {
	Sitemaps []SitemapRef `xml:"sitemap"`
}

// SitemapRef represents a sitemap reference in index
type SitemapRef struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

// FetchSitemaps discovers and fetches all URLs from sitemaps
func FetchSitemaps(baseURL string) ([]string, error) {
	// Try common sitemap locations
	sitemapURLs := []string{
		baseURL + "/sitemap.xml",
		baseURL + "/sitemap_index.xml",
		baseURL + "/sitemap-index.xml",
	}

	var allURLs []string
	visited := make(map[string]bool)

	for _, sitemapURL := range sitemapURLs {
		urls, err := fetchSitemap(sitemapURL, visited)
		if err != nil {
			// Silently continue to next location
			continue
		}
		if len(urls) > 0 {
			allURLs = append(allURLs, urls...)
			break // Found a valid sitemap, stop trying
		}
	}

	if len(allURLs) == 0 {
		return nil, fmt.Errorf("no sitemaps found at common locations")
	}

	return allURLs, nil
}

func fetchSitemap(sitemapURL string, visited map[string]bool) ([]string, error) {
	if visited[sitemapURL] {
		return nil, nil
	}
	visited[sitemapURL] = true

	if err := ValidateURL(sitemapURL); err != nil {
		return nil, fmt.Errorf("unsafe sitemap URL %s: %w", sitemapURL, err)
	}

	client := &http.Client{
		Timeout: 5 * time.Second, // Reduced to 5s for faster failure
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Get(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", sitemapURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sitemap %s returned status %d", sitemapURL, resp.StatusCode)
	}

	// Limit body size to prevent memory issues
	limitedReader := io.LimitReader(resp.Body, 10*1024*1024) // 10MB max
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read sitemap body: %w", err)
	}

	// Try parsing as sitemap index first
	var sitemapIndex SitemapIndex
	if err := xml.Unmarshal(body, &sitemapIndex); err == nil && len(sitemapIndex.Sitemaps) > 0 {
		// This is a sitemap index, fetch all child sitemaps
		var allURLs []string
		for _, ref := range sitemapIndex.Sitemaps {
			urls, err := fetchSitemap(ref.Loc, visited)
			if err != nil {
				continue
			}
			allURLs = append(allURLs, urls...)
		}
		return allURLs, nil
	}

	// Parse as regular sitemap
	var sitemap Sitemap
	if err := xml.Unmarshal(body, &sitemap); err != nil {
		return nil, err
	}

	urls := make([]string, 0, len(sitemap.URLs))
	for _, url := range sitemap.URLs {
		if url.Loc != "" {
			urls = append(urls, strings.TrimSpace(url.Loc))
		}
	}

	return urls, nil
}
