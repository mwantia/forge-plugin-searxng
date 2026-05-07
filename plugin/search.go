package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mwantia/forge-sdk/pkg/plugins"
)

type SearXNGResponse struct {
	Query           string          `json:"query"`
	NumberOfResults int             `json:"number_of_results"`
	Results         []SearXNGResult `json:"results"`
}

type SearXNGResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
	Engine  string `json:"engine"`
}

type SearXNGResultEntry struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
	Engine  string `json:"engine"`
}

func (p *SearXNGToolsPlugin) ExecuteSearch(ctx context.Context, args map[string]any) (*plugins.ExecuteResponse, error) {
	query, ok := args["query"].(string)
	if !ok || query == "" {
		return &plugins.ExecuteResponse{
			Result:  "query is required",
			IsError: true,
		}, nil
	}

	max := p.driver.config.MaxResults
	if n, ok := args["num_results"]; ok {
		switch v := n.(type) {
		case float64:
			max = int(v)
		case int:
			max = v
		case string:
			if i, err := strconv.Atoi(v); err == nil {
				max = i
			}
		}
	}

	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "json")

	if cats, ok := args["categories"].(string); ok && cats != "" {
		params.Set("categories", cats)
	}
	if lang, ok := args["language"].(string); ok && lang != "" {
		params.Set("language", lang)
	} else {
		params.Set("language", "en")
	}
	if time, ok := args["time_range"].(string); ok && time != "" {
		params.Set("time_range", time)
	}

	url := p.driver.config.Address + "/search?" + params.Encode()
	p.driver.logger.Debug("Executing SearXNG 'web_search'", "url", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("failed to build request: %v", err),
			IsError: true,
		}, nil
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.driver.client.Do(req)
	if err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("search request failed: %v", err),
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("search returned status %d", resp.StatusCode),
			IsError: true,
		}, nil
	}

	var parsed SearXNGResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("failed to parse response: %v", err),
			IsError: true,
		}, nil
	}

	results := parsed.Results
	if max > 0 && len(results) > max {
		results = results[:max]
	}

	entries := make([]SearXNGResultEntry, 0, len(results))
	for _, r := range results {
		entries = append(entries, SearXNGResultEntry(r))
	}

	p.driver.logger.Debug("SearXNG 'web_search' completed", "query", query, "results", len(entries))

	return &plugins.ExecuteResponse{
		Result: map[string]any{
			"query":             query,
			"number_of_results": parsed.NumberOfResults,
			"results":           entries,
		},
	}, nil
}
