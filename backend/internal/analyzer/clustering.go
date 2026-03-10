package analyzer

import (
	"strings"
)

// ClusterTemplates groups similar pages into templates
func ClusterTemplates(pages []PageResult) map[string][]string {
	clusters := make(map[string][]string)

	for i := range pages {
		page := &pages[i]
		if page.StatusCode != 200 {
			continue
		}

		// Simple rule-based clustering by URL patterns
		cluster := identifyTemplate(page.URL)
		page.TemplateCluster = cluster
		clusters[cluster] = append(clusters[cluster], page.URL)
	}

	return clusters
}

func identifyTemplate(url string) string {
	urlLower := strings.ToLower(url)

	// Common patterns
	if strings.Contains(urlLower, "/blog/") || strings.Contains(urlLower, "/posts/") {
		return "blog_post"
	}
	if strings.Contains(urlLower, "/product/") || strings.Contains(urlLower, "/products/") {
		return "product"
	}
	if strings.Contains(urlLower, "/category/") || strings.Contains(urlLower, "/categories/") {
		return "category"
	}
	if strings.Contains(urlLower, "/tag/") || strings.Contains(urlLower, "/tags/") {
		return "tag"
	}
	if strings.Contains(urlLower, "/about") {
		return "about"
	}
	if strings.Contains(urlLower, "/contact") {
		return "contact"
	}

	// Check if it's homepage
	if !strings.Contains(urlLower, "/") || urlLower == "/" {
		return "homepage"
	}

	// Default to generic page
	return "page"
}
