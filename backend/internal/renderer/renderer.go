package renderer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

// Renderer handles headless Chrome operations for JavaScript rendering
type Renderer struct {
	logger         *zap.Logger
	timeout        time.Duration
	waitTime       time.Duration
	userAgent      string
	viewportWidth  int64
	viewportHeight int64
}

// Config contains renderer configuration
type Config struct {
	Timeout        time.Duration
	WaitTime       time.Duration
	UserAgent      string
	ViewportWidth  int64
	ViewportHeight int64
}

// DefaultConfig returns sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Timeout:        30 * time.Second,
		WaitTime:       3 * time.Second,
		UserAgent:      "RankPulse-Bot/1.0 (compatible; Chromedp renderer)",
		ViewportWidth:  1920,
		ViewportHeight: 1080,
	}
}

// NewRenderer creates a new renderer instance
func NewRenderer(logger *zap.Logger) *Renderer {
	cfg := DefaultConfig()
	return &Renderer{
		logger:         logger,
		timeout:        cfg.Timeout,
		waitTime:       cfg.WaitTime,
		userAgent:      cfg.UserAgent,
		viewportWidth:  cfg.ViewportWidth,
		viewportHeight: cfg.ViewportHeight,
	}
}

// NewRendererWithConfig creates a renderer with custom config
func NewRendererWithConfig(logger *zap.Logger, cfg *Config) *Renderer {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	return &Renderer{
		logger:         logger,
		timeout:        cfg.Timeout,
		waitTime:       cfg.WaitTime,
		userAgent:      cfg.UserAgent,
		viewportWidth:  cfg.ViewportWidth,
		viewportHeight: cfg.ViewportHeight,
	}
}

// RenderResult contains rendered page data
type RenderResult struct {
	URL                string
	FinalURL           string
	HTML               string
	Title              string
	Screenshot         []byte
	StatusCode         int
	RenderTimeMs       int64
	DOMContentLoadedMs int64
	ResourceCount      int
	Errors             []string
	ConsoleMessages    []string
	PerformanceMetrics *PerformanceMetrics
}

// PerformanceMetrics contains Core Web Vitals-like metrics
type PerformanceMetrics struct {
	TTFB           float64 // Time to First Byte (ms)
	FCP            float64 // First Contentful Paint (ms)
	LCP            float64 // Largest Contentful Paint (ms)
	DOMInteractive float64 // DOM Interactive (ms)
	DOMComplete    float64 // DOM Complete (ms)
	LoadEventEnd   float64 // Load Event End (ms)
}

// Render renders a page with headless Chrome (legacy API)
func (r *Renderer) Render(url string) (*RenderResult, error) {
	return r.RenderPage(context.Background(), url)
}

// RenderPage renders a JavaScript-heavy page and returns the full DOM
func (r *Renderer) RenderPage(ctx context.Context, url string) (*RenderResult, error) {
	result := &RenderResult{
		URL:             url,
		Errors:          []string{},
		ConsoleMessages: []string{},
	}

	start := time.Now()

	// Create allocator context with options
	allocCtx, cancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
			chromedp.Flag("disable-extensions", true),
			chromedp.UserAgent(r.userAgent),
		)...,
	)
	defer cancel()

	// Create browser context with timeout
	browserCtx, cancel := chromedp.NewContext(allocCtx,
		chromedp.WithLogf(func(format string, args ...interface{}) {
			r.logger.Debug(fmt.Sprintf(format, args...))
		}),
	)
	defer cancel()

	// Set overall timeout
	browserCtx, cancel = context.WithTimeout(browserCtx, r.timeout)
	defer cancel()

	var html string
	var title string
	var finalURL string
	var screenshot []byte

	// Track network events
	resourceCount := 0
	var statusCode int

	// Listen to network events
	chromedp.ListenTarget(browserCtx, func(ev interface{}) {
		switch e := ev.(type) {
		case *network.EventResponseReceived:
			resourceCount++
			// Capture main document status code
			if e.Type == network.ResourceTypeDocument {
				statusCode = int(e.Response.Status)
			}
		case *network.EventLoadingFailed:
			result.Errors = append(result.Errors, e.ErrorText)
		case *page.EventJavascriptDialogOpening:
			// Dismiss any dialogs
			go chromedp.Run(browserCtx, page.HandleJavaScriptDialog(true))
		}
	})

	// Execute rendering
	err := chromedp.Run(browserCtx,
		// Set viewport
		emulation.SetDeviceMetricsOverride(r.viewportWidth, r.viewportHeight, 1.0, false),

		// Navigate
		chromedp.Navigate(url),

		// Wait for network idle and body
		chromedp.WaitReady("body"),

		// Additional wait for JS execution
		chromedp.Sleep(r.waitTime),

		// Get final URL (after redirects)
		chromedp.Location(&finalURL),

		// Get title
		chromedp.Title(&title),

		// Get rendered HTML
		chromedp.ActionFunc(func(ctx context.Context) error {
			node, err := dom.GetDocument().Do(ctx)
			if err != nil {
				return err
			}
			html, err = dom.GetOuterHTML().WithNodeID(node.NodeID).Do(ctx)
			return err
		}),

		// Capture screenshot
		chromedp.CaptureScreenshot(&screenshot),
	)

	if err != nil {
		return nil, fmt.Errorf("render failed: %w", err)
	}

	result.HTML = html
	result.Title = title
	result.FinalURL = finalURL
	result.Screenshot = screenshot
	result.StatusCode = statusCode
	result.RenderTimeMs = time.Since(start).Milliseconds()
	result.ResourceCount = resourceCount

	// Extract performance metrics
	result.PerformanceMetrics = r.extractPerformanceMetrics(browserCtx)

	r.logger.Info("page rendered",
		zap.String("url", url),
		zap.String("final_url", finalURL),
		zap.Int("status", statusCode),
		zap.Int64("render_time_ms", result.RenderTimeMs),
		zap.Int("resources", resourceCount),
	)

	return result, nil
}

// extractPerformanceMetrics extracts performance timing from the page
func (r *Renderer) extractPerformanceMetrics(ctx context.Context) *PerformanceMetrics {
	metrics := &PerformanceMetrics{}

	// Extract navigation timing metrics
	chromedp.Run(ctx,
		chromedp.Evaluate(`performance.timing.responseStart - performance.timing.navigationStart`, &metrics.TTFB),
		chromedp.Evaluate(`performance.timing.domInteractive - performance.timing.navigationStart`, &metrics.DOMInteractive),
		chromedp.Evaluate(`performance.timing.domComplete - performance.timing.navigationStart`, &metrics.DOMComplete),
		chromedp.Evaluate(`performance.timing.loadEventEnd - performance.timing.navigationStart`, &metrics.LoadEventEnd),
	)

	// Try to get FCP from Paint Timing API
	var fcp float64
	err := chromedp.Run(ctx,
		chromedp.Evaluate(`(performance.getEntriesByName('first-contentful-paint')[0] || {}).startTime || 0`, &fcp),
	)
	if err == nil {
		metrics.FCP = fcp
	}

	// Try to get LCP from PerformanceObserver
	var lcp float64
	err = chromedp.Run(ctx,
		chromedp.Evaluate(`
			(function() {
				const entries = performance.getEntriesByType('largest-contentful-paint');
				return entries.length > 0 ? entries[entries.length - 1].startTime : 0;
			})()
		`, &lcp),
	)
	if err == nil {
		metrics.LCP = lcp
	}

	return metrics
}

// RenderMultiple renders multiple pages with concurrency control
func (r *Renderer) RenderMultiple(ctx context.Context, urls []string, concurrency int) []*RenderResult {
	results := make([]*RenderResult, len(urls))
	sem := make(chan struct{}, concurrency)
	done := make(chan struct{})

	for i, url := range urls {
		go func(idx int, u string) {
			sem <- struct{}{} // Acquire
			defer func() {
				<-sem // Release
				if idx == len(urls)-1 {
					close(done)
				}
			}()

			result, err := r.RenderPage(ctx, u)
			if err != nil {
				results[idx] = &RenderResult{
					URL:    u,
					Errors: []string{err.Error()},
				}
			} else {
				results[idx] = result
			}
		}(i, url)
	}

	// Wait for all to complete
	<-done

	return results
}

// IsJSRequired checks if a page likely needs JavaScript rendering
func IsJSRequired(html string) bool {
	htmlLower := strings.ToLower(html)

	// Common SPA framework indicators
	spaIndicators := []string{
		"<div id=\"root\"></div>",
		"<div id=\"app\"></div>",
		"<div id=\"__next\">",
		"window.__nuxt__",
		"window.__initial_state__",
		"data-reactroot",
		"ng-app",
		"v-cloak",
		"data-v-",
	}

	for _, indicator := range spaIndicators {
		if strings.Contains(htmlLower, indicator) {
			return true
		}
	}

	// Check if body is mostly empty (SPA with client-side rendering)
	bodyStart := strings.Index(htmlLower, "<body")
	bodyEnd := strings.Index(htmlLower, "</body>")
	if bodyStart > 0 && bodyEnd > bodyStart {
		bodyContent := html[bodyStart:bodyEnd]
		visibleText := stripTags(bodyContent)
		visibleTextLen := len(strings.TrimSpace(visibleText))

		// Count script tags
		scriptCount := strings.Count(strings.ToLower(bodyContent), "<script")

		// If body has many scripts but very little visible content, likely SPA
		if scriptCount > 2 && visibleTextLen < 200 {
			return true
		}
	}

	return false
}

// stripTags removes HTML tags (simple implementation)
func stripTags(html string) string {
	var result strings.Builder
	inTag := false

	for _, r := range html {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// ExtractStructuredData extracts JSON-LD from rendered HTML
func ExtractStructuredData(html string) []string {
	var jsonLDBlocks []string

	// Find all JSON-LD script blocks
	htmlLower := strings.ToLower(html)
	searchStart := 0

	for {
		startTag := strings.Index(htmlLower[searchStart:], `<script type="application/ld+json">`)
		if startTag == -1 {
			break
		}
		startTag += searchStart

		endTag := strings.Index(htmlLower[startTag:], `</script>`)
		if endTag == -1 {
			break
		}
		endTag += startTag

		// Extract content
		contentStart := startTag + len(`<script type="application/ld+json">`)
		jsonContent := strings.TrimSpace(html[contentStart:endTag])
		if jsonContent != "" {
			jsonLDBlocks = append(jsonLDBlocks, jsonContent)
		}

		searchStart = endTag
	}

	return jsonLDBlocks
}
