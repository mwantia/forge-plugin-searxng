package searxng

import (
	"github.com/mwantia/forge-plugin-searxng/plugin"
	"github.com/mwantia/forge-sdk/pkg/plugins"
)

func init() {
	plugins.Register(plugin.PluginName, plugin.PluginDescription, plugin.NewSearXNGDriver)
}
