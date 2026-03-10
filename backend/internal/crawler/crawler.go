package crawler

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Crawler performs website crawling with BFS
type Crawler struct {
	httpClient        *HTTPClient
	robotsValidator   *RobotsValidator
	logger            *zap.Logger
	baseURL           string
	crawlLimit        int
	includeSubdomains bool
}

// CrawlConfig contains crawler configuration
type CrawlConfig struct {
	BaseURL           string
	UserAgent         string
	CrawlLimit        int
	IncludeSubdomains bool
	RequestsPerSecond int
}

// CrawledPage represents a crawled page result
type CrawledPage struct {
	URL             string
	URLHash         string
	StatusCode      int
	ContentType     string
	Title           string
	MetaDescription string
	H1              string
	CanonicalURL    string
	RobotsMeta      string
	XRobotsTag      string
	ResponseMs      int64
	HTMLHash        string
	Links           []Link
	Depth           int
}

// NewCrawler creates a new crawler instance
func NewCrawler(cfg CrawlConfig, logger *zap.Logger) (*Crawler, error) {
	httpClient := NewHTTPClient(cfg.UserAgent, cfg.RequestsPerSecond, 3)

	robotsValidator, err := NewRobotsValidator(cfg.BaseURL, cfg.UserAgent)
	if err != nil {
		logger.Warn("failed to load robots.txt, allowing all URLs", zap.Error(err))
		robotsValidator, _ = NewRobotsValidator(cfg.BaseURL, cfg.UserAgent)
	}

	return &Crawler{
		httpClient:        httpClient,
		robotsValidator:   robotsValidator,
		logger:            logger,
		baseURL:           cfg.BaseURL,
		crawlLimit:        cfg.CrawlLimit,
		includeSubdomains: cfg.IncludeSubdomains,
	}, nil
}

// Crawl performs a BFS crawl starting from seed URLs
func (c *Crawler) Crawl(ctx context.Context, seedURLs []string) ([]*CrawledPage, error) {
	visited := make(map[string]bool)
	queue := make([]string, 0)
	depthMap := make(map[string]int)
	var results []*CrawledPage

	// Add seed URLs to queue
	for _, url := range seedURLs {
		normalized, err := NormalizeURL(url)
		if err != nil {
			continue
		}
		if !visited[normalized] {
			queue = append(queue, normalized)
			depthMap[normalized] = 0
			visited[normalized] = true
		}
	}

	c.logger.Info("starting crawl", zap.Int("seed_urls", len(queue)), zap.Int("limit", c.crawlLimit))

	progressInterval := 10 // Log every 10 pages
	for len(queue) > 0 && len(results) < c.crawlLimit {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
		}

		// Dequeue
		currentURL := queue[0]
		queue = queue[1:]
		depth := depthMap[currentURL]

		// Check if URL is allowed
		if !c.robotsValidator.IsAllowed(currentURL) {
			c.logger.Debug("URL blocked by robots.txt", zap.String("url", currentURL))
			continue
		}

		// Check domain restrictions
		if !c.shouldCrawlURL(currentURL) {
			continue
		}

		// Crawl the page
		page, err := c.crawlPage(ctx, currentURL, depth)
		if err != nil {
			c.logger.Warn("failed to crawl page", zap.String("url", currentURL), zap.Error(err))
			continue
		}

		results = append(results, page)

		// Log progress periodically
		if len(results)%progressInterval == 0 || len(results) == c.crawlLimit {
			c.logger.Info("crawl progress",
				zap.Int("pages_crawled", len(results)),
				zap.Int("queue_size", len(queue)),
				zap.Int("limit", c.crawlLimit))
		}

		// Add discovered links to queue (if we haven't hit limit)
		if len(results) < c.crawlLimit {
			for _, link := range page.Links {
				if !visited[link.URL] && c.shouldCrawlURL(link.URL) {
					visited[link.URL] = true
					queue = append(queue, link.URL)
					depthMap[link.URL] = depth + 1
				}
			}
		}

		c.logger.Debug("crawled page",
			zap.String("url", currentURL),
			zap.Int("status", page.StatusCode),
			zap.Int("links_found", len(page.Links)),
			zap.Int("progress", len(results)))
	}

	c.logger.Info("crawl completed", zap.Int("pages_crawled", len(results)))
	return results, nil
}

func (c *Crawler) crawlPage(ctx context.Context, url string, depth int) (*CrawledPage, error) {
	startTime := time.Now()

	resp, err := c.httpClient.Get(ctx, url)
	if err != nil {
		return nil, err
	}

	responseMs := time.Since(startTime).Milliseconds()

	page := &CrawledPage{
		URL:         url,
		URLHash:     HashURL(url),
		StatusCode:  resp.StatusCode,
		ContentType: resp.ContentType,
		XRobotsTag:  resp.Headers.Get("X-Robots-Tag"),
		ResponseMs:  responseMs,
		Depth:       depth,
		Links:       []Link{},
	}

	// Only parse HTML content
	if resp.StatusCode == 200 && strings.Contains(resp.ContentType, "text/html") {
		pageData, err := ParseHTML(resp.Body, url)
		if err != nil {
			c.logger.Warn("failed to parse HTML", zap.String("url", url), zap.Error(err))
		} else {
			page.Title = pageData.Title
			page.MetaDescription = pageData.MetaDescription
			page.H1 = pageData.H1
			page.CanonicalURL = pageData.CanonicalURL
			page.RobotsMeta = pageData.RobotsMeta
			page.Links = pageData.Links

			// Compute HTML hash for duplicate detection
			hash := sha256.Sum256(resp.Body)
			page.HTMLHash = fmt.Sprintf("%x", hash)
		}
	}

	return page, nil
}

func (c *Crawler) shouldCrawlURL(url string) bool {
	// Must be same domain or subdomain (if allowed)
	if c.includeSubdomains {
		return IsSubdomainOf(url, c.baseURL)
	}
	return IsSameDomain(url, c.baseURL)
}
