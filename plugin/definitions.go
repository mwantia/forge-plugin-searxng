package plugin

import "github.com/mwantia/forge-sdk/pkg/plugins"

var toolDefinitions = []plugins.ToolDefinition{
	{
		Name:        "web_search",
		Description: "Search the web using SearXNG and return a list of results with titles, URLs, and content snippets",
		Tags:        []string{"searxng", "web", "search"},
		Annotations: plugins.ToolAnnotations{
			ReadOnly:   true,
			Idempotent: false,
			CostHint:   plugins.ToolCostCheap,
			System: `
Returns ranked URL/title/snippet triples — not full page text. Treat snippets as a discovery aid only; follow up with web_fetch on the returned results that actually look on-topic before answering.
Tune the querylike a search engine power user (quoted phrases, site: filters, year qualifiers) instead of pasting the user's full sentence verbatim. 
Use categories="news" for time-sensitive queries; default general otherwise. Avoid running the same query repeatedly — refine terms instead.
`,
		},
		Parameters: plugins.ToolParameters{
			Type: "object",
			Properties: map[string]plugins.ToolProperty{
				"query":       {Type: "string", Description: "The search query"},
				"num_results": {Type: "integer", Description: "Maximum number of results to return (defaults to plugin max_results setting)"},
				"categories":  {Type: "string", Description: "Comma-separated list of search categories (e.g. 'general,news,science')", Enum: []string{"general", "news", "it", "science"}},
				"time_range":  {Type: "string", Description: "Time range of search for engines to limit searches to the specified last time (e.g. 'last day, last week').", Enum: []string{"day", "week", "month", "year"}},
				"language":    {Type: "string", Description: "Language code for results (e.g. 'en', 'de'). Defaults to 'en'.", Enum: []string{"de", "en"}},
			},
			Required: []string{"query"},
		},
	},
	{
		Name:        "web_fetch",
		Description: "Fetch the main readable content of a web page, stripped of navigation, ads, and boilerplate",
		Tags:        []string{"searxng", "web", "fetch"},
		Annotations: plugins.ToolAnnotations{
			ReadOnly:   true,
			Idempotent: false,
			CostHint:   plugins.ToolCostCheap,
			System: `
Returns: title (when available), content (article/main text, boilerplate stripped), truncated (true if content exceeded the configured limit). Use for actually reading a page that web_search surfaced. 
If truncated=true, the content was cut — work with what you have unless the missing section is critical. Idempotency is "false" because page contents change; don't re-fetch within a turn unless the user asked for the latest version.
Pass full https:// URLs only; do not invent or guess URLs the user didn't supply or web_search didn't return.
`,
		},
		Parameters: plugins.ToolParameters{
			Type: "object",
			Properties: map[string]plugins.ToolProperty{
				"url": {Type: "string", Description: "The full URL to fetch (must be https:// or http://)"},
			},
			Required: []string{"url"},
		},
	},
}
