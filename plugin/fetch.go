package plugin

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	readability "github.com/go-shiori/go-readability"
	"github.com/mwantia/forge-sdk/pkg/plugins"
	"golang.org/x/net/html"
)

func (p *SearXNGToolsPlugin) ExecuteFetch(ctx context.Context, args map[string]any) (*plugins.ExecuteResponse, error) {
	rawURL, ok := args["url"].(string)
	if !ok || rawURL == "" {
		return &plugins.ExecuteResponse{
			Result:  "url is required",
			IsError: true,
		}, nil
	}

	p.driver.logger.Debug("Executing SearXNG 'web_fetch'", "url", rawURL)

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("invalid URL: %v", err),
			IsError: true,
		}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("failed to build request: %v", err),
			IsError: true,
		}, nil
	}
	req.Header.Set("User-Agent", p.driver.config.Http.UserAgent)

	resp, err := p.driver.client.Do(req)
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("fetch failed: %v", err),
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	maxBytes := p.driver.config.MaxBodyBytes
	if maxBytes <= 0 {
		maxBytes = 5 * 1024 * 1024
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("failed to read response: %v", err),
			IsError: true,
		}, nil
	}

	contentType := resp.Header.Get("Content-Type")
	var title, content string
	if strings.Contains(contentType, "text/html") {
		title, content = p.extractReadableContent(body, parsedURL)
	} else {
		content = string(body)
	}

	truncated := false
	if max := p.driver.config.MaxContentLength; max > 0 && len(content) > max {
		content = content[:max]
		truncated = true
	}

	p.driver.logger.Debug("SearXNG 'web_fetch' completed", "url", rawURL, "status", resp.StatusCode, "bytes", len(content), "truncated", truncated)

	result := map[string]any{
		"url":          rawURL,
		"status_code":  resp.StatusCode,
		"content_type": contentType,
		"content":      content,
		"truncated":    truncated,
	}
	if title != "" {
		result["title"] = title
	}

	return &plugins.ExecuteResponse{
		Result: result,
	}, nil
}

func (p *SearXNGToolsPlugin) extractReadableContent(body []byte, baseURL *url.URL) (title, content string) {
	article, err := readability.FromReader(bytes.NewReader(body), baseURL)
	if err != nil {
		return "", p.extractFetchContent(string(body))
	}
	return article.Title, article.TextContent
}

// extractFetchContent is a fallback naive text extractor used when go-readability fails.
func (p *SearXNGToolsPlugin) extractFetchContent(body string) string {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return body
	}

	var buf strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head", "noscript":
				return
			}
		}
		if n.Type == html.TextNode {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				buf.WriteString(text)
				buf.WriteByte('\n')
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return buf.String()
}
