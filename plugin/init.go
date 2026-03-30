package plugin

import (
	"github.com/mwantia/forge-plugin-searxng/internal/searxng"
	"github.com/mwantia/forge-sdk/pkg/plugins"
)

func init() {
	plugins.Register(searxng.PluginName, searxng.PluginDescription, searxng.NewSearXNGDriver)
}
