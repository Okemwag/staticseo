package analyzer

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// RobotsTxtResult contains robots.txt analysis
type RobotsTxtResult struct {
	Found        bool
	Content      string
	Rules        []RobotRule
	Sitemaps     []string
	BlockedPaths []string
	AllowedPaths []string
	CrawlDelay   int
	HasWildcards bool
	Issues       []string
}

// RobotRule represents a single robots.txt rule
type RobotRule struct {
	UserAgent string
	Type      string // "allow" or "disallow"
	Path      string
	Line      int
}

// ViewportResult contains mobile viewport analysis
type ViewportResult struct {
	URL              string
	HasViewport      bool
	ViewportContent  string
	Width            string
	InitialScale     string
	UserScalable     string
	IsMobileFriendly bool
	Issues           []string
}

// RobotsTxtParser parses and analyzes robots.txt files
type RobotsTxtParser struct{}

// NewRobotsTxtParser creates a new robots.txt parser
func NewRobotsTxtParser() *RobotsTxtParser {
	return &RobotsTxtParser{}
}

// Parse parses robots.txt content
func (rp *RobotsTxtParser) Parse(content string) *RobotsTxtResult {
	result := &RobotsTxtResult{
		Found:        true,
		Content:      content,
		Rules:        []RobotRule{},
		Sitemaps:     []string{},
		BlockedPaths: []string{},
		AllowedPaths: []string{},
		Issues:       []string{},
	}

	if content == "" {
		result.Found = false
		return result
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	currentUserAgent := "*"
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse directive
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			result.Issues = append(result.Issues, fmt.Sprintf("Line %d: Invalid format", lineNum))
			continue
		}

		directive := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch directive {
		case "user-agent":
			currentUserAgent = value
		case "disallow":
			if value != "" {
				rule := RobotRule{
					UserAgent: currentUserAgent,
					Type:      "disallow",
					Path:      value,
					Line:      lineNum,
				}
				result.Rules = append(result.Rules, rule)
				result.BlockedPaths = append(result.BlockedPaths, value)

				// Check for wildcards
				if strings.Contains(value, "*") || strings.Contains(value, "$") {
					result.HasWildcards = true
				}
			}
		case "allow":
			rule := RobotRule{
				UserAgent: currentUserAgent,
				Type:      "allow",
				Path:      value,
				Line:      lineNum,
			}
			result.Rules = append(result.Rules, rule)
			result.AllowedPaths = append(result.AllowedPaths, value)
		case "sitemap":
			result.Sitemaps = append(result.Sitemaps, value)
		case "crawl-delay":
			// Parse crawl delay
			var delay int
			fmt.Sscanf(value, "%d", &delay)
			result.CrawlDelay = delay
		}
	}

	// Analyze for common issues
	rp.analyzeIssues(result)

	return result
}

func (rp *RobotsTxtParser) analyzeIssues(result *RobotsTxtResult) {
	// Check for blocking important paths
	importantPaths := []string{"/", "/css", "/js", "/images"}
	for _, blocked := range result.BlockedPaths {
		for _, important := range importantPaths {
			if blocked == important || strings.HasPrefix(blocked, important+"/") {
				result.Issues = append(result.Issues,
					fmt.Sprintf("Blocking '%s' may prevent proper rendering", blocked))
			}
		}
	}

	// Check for no sitemap
	if len(result.Sitemaps) == 0 {
		result.Issues = append(result.Issues, "No sitemap directive found")
	}

	// Check for very long crawl delay
	if result.CrawlDelay > 10 {
		result.Issues = append(result.Issues,
			fmt.Sprintf("Crawl-delay of %d seconds is very high", result.CrawlDelay))
	}

	// Check for blocking all bots
	for _, rule := range result.Rules {
		if rule.UserAgent == "*" && rule.Type == "disallow" && rule.Path == "/" {
			result.Issues = append(result.Issues, "Disallowing all bots from entire site!")
		}
	}
}

// IsPathBlocked checks if a path is blocked for a user agent
func (rp *RobotsTxtParser) IsPathBlocked(result *RobotsTxtResult, path, userAgent string) bool {
	// Find most specific matching rule
	var matchedRule *RobotRule
	matchLength := 0

	for i := range result.Rules {
		rule := &result.Rules[i]

		// Check user agent
		if rule.UserAgent != "*" && !strings.EqualFold(rule.UserAgent, userAgent) {
			continue
		}

		// Check path match
		if rp.pathMatches(path, rule.Path) {
			if len(rule.Path) > matchLength {
				matchedRule = rule
				matchLength = len(rule.Path)
			}
		}
	}

	if matchedRule != nil {
		return matchedRule.Type == "disallow"
	}
	return false
}

func (rp *RobotsTxtParser) pathMatches(path, pattern string) bool {
	// Handle wildcards
	if strings.Contains(pattern, "*") {
		regexPattern := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
		if strings.HasSuffix(pattern, "$") {
			regexPattern = strings.TrimSuffix(regexPattern, `\$`) + "$"
		}
		matched, _ := regexp.MatchString("^"+regexPattern, path)
		return matched
	}

	// Handle end-of-string anchor
	if strings.HasSuffix(pattern, "$") {
		return path == strings.TrimSuffix(pattern, "$")
	}

	// Simple prefix match
	return strings.HasPrefix(path, pattern)
}

// ParseViewport parses viewport meta tag content
func ParseViewport(content string) *ViewportResult {
	result := &ViewportResult{
		HasViewport:      content != "",
		ViewportContent:  content,
		IsMobileFriendly: false,
		Issues:           []string{},
	}

	if content == "" {
		result.Issues = append(result.Issues, "No viewport meta tag")
		return result
	}

	// Parse viewport properties
	props := strings.Split(content, ",")
	for _, prop := range props {
		parts := strings.SplitN(strings.TrimSpace(prop), "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(strings.ToLower(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch key {
		case "width":
			result.Width = value
		case "initial-scale":
			result.InitialScale = value
		case "user-scalable":
			result.UserScalable = value
		}
	}

	// Analyze mobile-friendliness
	result.IsMobileFriendly = analyzeMobileFriendliness(result)

	return result
}

func analyzeMobileFriendliness(result *ViewportResult) bool {
	// Check for device-width or numeric width
	hasProperWidth := result.Width == "device-width" ||
		strings.Contains(result.Width, "device-width")

	if !hasProperWidth && result.Width != "" {
		result.Issues = append(result.Issues,
			fmt.Sprintf("Fixed width '%s' may cause horizontal scrolling", result.Width))
	}

	// Check for disabled zooming
	if strings.ToLower(result.UserScalable) == "no" ||
		result.UserScalable == "0" {
		result.Issues = append(result.Issues,
			"user-scalable=no prevents zooming, affecting accessibility")
	}

	// Check initial scale
	if result.InitialScale != "" && result.InitialScale != "1" && result.InitialScale != "1.0" {
		result.Issues = append(result.Issues,
			fmt.Sprintf("initial-scale=%s may cause unexpected zoom", result.InitialScale))
	}

	// Mobile friendly if has device-width and no major issues
	return hasProperWidth && len(result.Issues) == 0
}

// AnalyzeRobotsTxt generates robots.txt findings
func AnalyzeRobotsTxt(robotsResult *RobotsTxtResult, pages []PageResult) []RawFinding {
	var findings []RawFinding

	if robotsResult == nil || !robotsResult.Found {
		findings = append(findings, RawFinding{
			Category:      "technical",
			Code:          "missing_robots_txt",
			Severity:      "medium",
			Title:         "Missing robots.txt file",
			Description:   "A robots.txt file helps control how search engines crawl your site.",
			Evidence:      map[string]interface{}{"path": "/robots.txt"},
			AffectedCount: 1,
			SampleURLs:    []string{},
			ImpactScore:   5,
			EffortScore:   1,
		})
		return findings
	}

	// Check for issues
	if len(robotsResult.Issues) > 0 {
		findings = append(findings, RawFinding{
			Category:      "technical",
			Code:          "robots_txt_issues",
			Severity:      "high",
			Title:         "robots.txt has configuration issues",
			Description:   "Your robots.txt may be blocking important resources or has configuration problems.",
			Evidence:      map[string]interface{}{"issues": robotsResult.Issues},
			AffectedCount: len(robotsResult.Issues),
			SampleURLs:    []string{},
			ImpactScore:   7,
			EffortScore:   2,
		})
	}

	// Check pages blocked by robots.txt
	parser := NewRobotsTxtParser()
	blockedPages := []string{}

	for _, page := range pages {
		if page.StatusCode == 200 {
			// Extract path from URL
			path := extractPath(page.URL)
			if parser.IsPathBlocked(robotsResult, path, "Googlebot") {
				blockedPages = append(blockedPages, page.URL)
			}
		}
	}

	if len(blockedPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "technical",
			Code:          "pages_blocked_by_robots",
			Severity:      "critical",
			Title:         "Live pages blocked by robots.txt",
			Description:   "These accessible pages are being blocked from search engine crawlers.",
			Evidence:      map[string]interface{}{"blocked_by": "robots.txt"},
			AffectedCount: len(blockedPages),
			SampleURLs:    getSampleURLs(blockedPages, 5),
			ImpactScore:   9,
			EffortScore:   2,
		})
	}

	return findings
}

// AnalyzeMobileViewport generates mobile viewport findings
func AnalyzeMobileViewport(viewportResults []ViewportResult) []RawFinding {
	var findings []RawFinding

	missingViewport := []string{}
	notMobileFriendly := []string{}
	accessibilityIssues := []string{}

	for _, vp := range viewportResults {
		if !vp.HasViewport {
			missingViewport = append(missingViewport, vp.URL)
		} else if !vp.IsMobileFriendly {
			notMobileFriendly = append(notMobileFriendly, vp.URL)
		}

		// Check for accessibility issues (disabled zoom)
		if strings.ToLower(vp.UserScalable) == "no" || vp.UserScalable == "0" {
			accessibilityIssues = append(accessibilityIssues, vp.URL)
		}
	}

	if len(missingViewport) > 0 {
		findings = append(findings, RawFinding{
			Category:      "mobile",
			Code:          "missing_viewport",
			Severity:      "critical",
			Title:         "Pages missing mobile viewport meta tag",
			Description:   "Mobile viewport is essential for responsive design and mobile SEO.",
			Evidence:      map[string]interface{}{"expected": "width=device-width, initial-scale=1"},
			AffectedCount: len(missingViewport),
			SampleURLs:    getSampleURLs(missingViewport, 5),
			ImpactScore:   9,
			EffortScore:   1,
		})
	}

	if len(notMobileFriendly) > 0 {
		findings = append(findings, RawFinding{
			Category:      "mobile",
			Code:          "not_mobile_friendly",
			Severity:      "high",
			Title:         "Pages with improper mobile viewport configuration",
			Description:   "Viewport is present but may cause mobile usability issues.",
			Evidence:      map[string]interface{}{"best_practice": "width=device-width"},
			AffectedCount: len(notMobileFriendly),
			SampleURLs:    getSampleURLs(notMobileFriendly, 5),
			ImpactScore:   7,
			EffortScore:   2,
		})
	}

	if len(accessibilityIssues) > 0 {
		findings = append(findings, RawFinding{
			Category:      "accessibility",
			Code:          "zoom_disabled",
			Severity:      "medium",
			Title:         "Pages with disabled zoom (user-scalable=no)",
			Description:   "Disabling zoom creates accessibility barriers for users with vision impairments.",
			Evidence:      map[string]interface{}{"issue": "user-scalable=no or maximum-scale=1"},
			AffectedCount: len(accessibilityIssues),
			SampleURLs:    getSampleURLs(accessibilityIssues, 5),
			ImpactScore:   6,
			EffortScore:   1,
		})
	}

	return findings
}

func extractPath(urlStr string) string {
	// Simple path extraction
	if idx := strings.Index(urlStr, "://"); idx != -1 {
		rest := urlStr[idx+3:]
		if pathIdx := strings.Index(rest, "/"); pathIdx != -1 {
			return rest[pathIdx:]
		}
	}
	return "/"
}
