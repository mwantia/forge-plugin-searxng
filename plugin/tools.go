package plugin

import (
	"context"
	"fmt"
	"strings"

	"github.com/mwantia/forge-sdk/pkg/data"
	"github.com/mwantia/forge-sdk/pkg/plugins"
)

type SearXNGToolsPlugin struct {
	plugins.UnimplementedToolsPlugin
	driver *SearXNGDriver
}

func (p *SearXNGToolsPlugin) GetLifecycle() plugins.Lifecycle {
	return p.driver
}

func (p *SearXNGToolsPlugin) System(_ context.Context) (string, error) {
	prompt := data.NewPrompt()
	prompt.Section(`
SearXNG metasearch: privacy-respecting web search and page-fetch. Use when the user asks about current events, external documentation, or anything outside the model's training cutoff or local context.

Workflow: web_search to discover candidate URLs, then web_fetch on the one or two most promising results to read the actual page. Never cite search snippets as authoritative — they are previews, not source text.
	`)
	prompt.Sectionf(`
Default result cap: %d (configurable via num_results, but stay under unless the user asked for breadth).
	`, p.driver.config.MaxResults)

	return prompt.String(), nil
}

func (p *SearXNGToolsPlugin) ListTools(_ context.Context, filter plugins.ListToolsFilter) (*plugins.ListToolsResponse, error) {
	tools := make([]plugins.ToolDefinition, 0, len(toolDefinitions))
	for _, definition := range toolDefinitions {
		if plugins.MatchesToolsFilter(definition, filter) {
			tools = append(tools, definition)
		}
	}

	return &plugins.ListToolsResponse{
		Tools: toolDefinitions,
	}, nil
}

func (p *SearXNGToolsPlugin) GetTool(_ context.Context, name string) (*plugins.ToolDefinition, error) {
	for _, definition := range toolDefinitions {
		if strings.EqualFold(name, definition.Name) {
			return &definition, nil
		}
	}

	return nil, fmt.Errorf("tool definition with name %q not found", name)
}

func (p *SearXNGToolsPlugin) Validate(_ context.Context, req plugins.ExecuteRequest) (*plugins.ValidateResponse, error) {
	for _, definition := range toolDefinitions {
		if strings.EqualFold(req.Tool, definition.Name) {
			return plugins.ValidateAgainstDefinition(definition, req), nil
		}
	}

	return &plugins.ValidateResponse{
		Valid:  false,
		Errors: []string{fmt.Sprintf("unknown tool %q", req.Tool)},
	}, nil
}

func (p *SearXNGToolsPlugin) Execute(ctx context.Context, req plugins.ExecuteRequest) (*plugins.ExecuteResponse, error) {
	switch req.Tool {
	case "web_search":
		return p.ExecuteSearch(ctx, req.Arguments)
	case "web_fetch":
		return p.ExecuteFetch(ctx, req.Arguments)
	default:
		return &plugins.ExecuteResponse{
			Result:  fmt.Sprintf("unknown tool: %s", req.Tool),
			IsError: true,
		}, nil
	}
}
