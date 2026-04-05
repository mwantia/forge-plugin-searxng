package searxng

import "github.com/mwantia/forge-sdk/pkg/plugins"

var toolDefinitions = map[string]plugins.ToolDefinition{
	"web_search": {
		Name:        "web_search",
		Description: "Search the web using SearXNG and return a list of results with titles, URLs, and content snippets",
		Tags:        []string{"searxng", "web", "search"},
		Annotations: plugins.ToolAnnotations{
			ReadOnly:   true,
			Idempotent: false,
			CostHint:   plugins.ToolCostCheap,
		},
		Parameters: plugins.ToolParameters{
			Type: "object",
			Properties: map[string]plugins.ToolProperty{
				"query":       {Type: "string", Description: "The search query"},
				"num_results": {Type: "integer", Description: "Maximum number of results to return (defaults to plugin max_results setting)"},
				"categories":  {Type: "string", Description: "Comma-separated list of search categories (e.g. 'general,news,images')"},
				"language":    {Type: "string", Description: "Language code for results (e.g. 'en', 'de'). Defaults to 'en'."},
			},
			Required: []string{"query"},
		},
	},
	"web_fetch": {
		Name:        "web_fetch",
		Description: "Fetch the content of a web page and return its text",
		Tags:        []string{"searxng", "web", "fetch"},
		Annotations: plugins.ToolAnnotations{
			ReadOnly:   true,
			Idempotent: false,
			CostHint:   plugins.ToolCostCheap,
		},
		Parameters: plugins.ToolParameters{
			Type: "object",
			Properties: map[string]plugins.ToolProperty{
				"url": {Type: "string", Description: "The URL to fetch"},
			},
			Required: []string{"url"},
		},
	},
}
