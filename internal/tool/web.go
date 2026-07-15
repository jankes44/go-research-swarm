package tool

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

type WebSearchTool struct {
	provider string
}

func NewWebSearchTool(provider string) *WebSearchTool {
	if provider == "" {
		provider = "duckduckgo"
	}
	return &WebSearchTool{provider: provider}
}

func (t *WebSearchTool) Name() string {
	return "web_search"
}

func (t *WebSearchTool) Description() string {
	return "Search the web for information about a topic. Returns a list of relevant results."
}

func (t *WebSearchTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"query": {
			Type:        "string",
			Description: "The search query",
			Required:    true,
		},
		"limit": {
			Type:        "integer",
			Description: "Maximum number of results (default: 5)",
			Required:    false,
		},
	}
}

func (t *WebSearchTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	query, ok := args["query"].(string)
	if !ok {
		return "", fmt.Errorf("query parameter must be a string")
	}

	limit := 5
	if l, ok := args["limit"].(float64); ok {
		limit = int(l)
	}

	if t.provider == "duckduckgo" {
		return t.searchDuckDuckGo(ctx, query, limit)
	}

	return "", fmt.Errorf("unknown search provider: %s", t.provider)
}

func (t *WebSearchTool) searchDuckDuckGo(ctx context.Context, query string, limit int) (string, error) {
	searchURL := fmt.Sprintf("https://duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Parse HTML to extract results
	results := extractDuckDuckGoResults(string(body), limit)
	return formatSearchResults(results), nil
}

func extractDuckDuckGoResults(html string, limit int) []map[string]string {
	results := []map[string]string{}
	
	// Simple regex-based extraction (more robust parsing would use html.Parse)
	// Look for result divs with class "result"
	re := regexp.MustCompile(`<a class="result__url" href="([^"]+)">([^<]+)</a>.*?<a class="result__a" href="([^"]+)">([^<]+)</a>`)
	matches := re.FindAllStringSubmatch(html, limit*2)

	for _, match := range matches {
		if len(match) >= 5 && len(results) < limit {
			results = append(results, map[string]string{
				"title": match[4],
				"url":   match[3],
				"snippet": "",
			})
		}
	}

	if len(results) == 0 {
		results = append(results, map[string]string{
			"title": "DuckDuckGo Search Results",
			"url": fmt.Sprintf("https://duckduckgo.com/?q=%s", url.QueryEscape(strings.TrimSpace(html))),
			"snippet": "Search completed - see URL for results",
		})
	}

	return results
}

func formatSearchResults(results []map[string]string) string {
	if len(results) == 0 {
		return "No search results found"
	}

	output := "Search Results:\n"
	for i, result := range results {
		output += fmt.Sprintf("%d. %s\n   URL: %s\n", i+1, result["title"], result["url"])
		if result["snippet"] != "" {
			output += fmt.Sprintf("   %s\n", result["snippet"])
		}
	}
	return output
}

type FetchURLTool struct{}

func NewFetchURLTool() *FetchURLTool {
	return &FetchURLTool{}
}

func (t *FetchURLTool) Name() string {
	return "fetch_url"
}

func (t *FetchURLTool) Description() string {
	return "Fetch and extract text content from a URL"
}

func (t *FetchURLTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"url": {
			Type:        "string",
			Description: "The URL to fetch",
			Required:    true,
		},
	}
}

func (t *FetchURLTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	urlStr, ok := args["url"].(string)
	if !ok {
		return "", fmt.Errorf("url parameter must be a string")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	// Check if HTML
	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "text/html") || strings.Contains(contentType, "text/plain") {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		text := extractTextFromHTML(string(body))
		if len(text) > 5000 {
			text = text[:5000] + "... (truncated)"
		}
		return text, nil
	}

	return "URL does not contain HTML/text content", nil
}

func extractTextFromHTML(htmlStr string) string {
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		return htmlStr
	}

	text := extractText(doc)
	// Clean up whitespace
	text = strings.Join(strings.Fields(text), " ")
	return text
}

func extractText(n *html.Node) string {
	var result string
	if n.Type == html.TextNode {
		result = n.Data
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		result += extractText(c)
	}
	return result
}
