package crawler

import (
	"strings"

	"golang.org/x/net/html"
)

// PageData contains extracted data from an HTML page
type PageData struct {
	Title           string
	MetaDescription string
	H1              string
	CanonicalURL    string
	RobotsMeta      string
	Links           []Link
}

// Link represents a link found on a page
type Link struct {
	URL        string
	Rel        string
	AnchorText string
}

// ParseHTML extracts metadata and links from HTML
func ParseHTML(htmlContent []byte, baseURL string) (*PageData, error) {
	doc, err := html.Parse(strings.NewReader(string(htmlContent)))
	if err != nil {
		return nil, err
	}

	data := &PageData{
		Links: []Link{},
	}

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "title":
				if n.FirstChild != nil {
					data.Title = strings.TrimSpace(n.FirstChild.Data)
				}
			case "meta":
				parseMeta(n, data)
			case "h1":
				if data.H1 == "" && n.FirstChild != nil {
					data.H1 = strings.TrimSpace(n.FirstChild.Data)
				}
			case "a":
				link := parseLink(n, baseURL)
				if link.URL != "" {
					data.Links = append(data.Links, link)
				}
			case "link":
				parseHeadLink(n, data)
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return data, nil
}

func parseMeta(n *html.Node, data *PageData) {
	var name, content string
	for _, attr := range n.Attr {
		switch attr.Key {
		case "name":
			name = strings.ToLower(attr.Val)
		case "content":
			content = attr.Val
		}
	}

	switch name {
	case "description":
		data.MetaDescription = content
	case "robots":
		data.RobotsMeta = content
	}
}

func parseLink(n *html.Node, baseURL string) Link {
	link := Link{}
	var href string

	for _, attr := range n.Attr {
		switch attr.Key {
		case "href":
			href = attr.Val
		case "rel":
			link.Rel = attr.Val
		}
	}

	// Get anchor text
	if n.FirstChild != nil {
		link.AnchorText = strings.TrimSpace(n.FirstChild.Data)
	}

	// Resolve relative URLs
	if href != "" {
		resolved, err := ResolveReference(baseURL, href)
		if err == nil {
			link.URL = resolved
		}
	}

	return link
}

func parseHeadLink(n *html.Node, data *PageData) {
	var rel, href string
	for _, attr := range n.Attr {
		switch attr.Key {
		case "rel":
			rel = strings.ToLower(attr.Val)
		case "href":
			href = attr.Val
		}
	}

	if rel == "canonical" && href != "" {
		data.CanonicalURL = href
	}
}

// ExtractText extracts visible text from HTML (for content analysis)
func ExtractText(htmlContent []byte) string {
	doc, err := html.Parse(strings.NewReader(string(htmlContent)))
	if err != nil {
		return ""
	}

	var text strings.Builder
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
			text.WriteString(" ")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return strings.TrimSpace(text.String())
}
