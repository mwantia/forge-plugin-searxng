package plugin

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/go-hclog"
	"github.com/mitchellh/mapstructure"
	"github.com/mwantia/forge-sdk/pkg/plugins"
)

const (
	PluginName        = "searxng"
	PluginAuthor      = "forge"
	PluginVersion     = "1.0.0"
	PluginDescription = "SearXNG metasearch engine and readability fetch-plugin for privacy-respecting web search"
)

type SearXNGDriver struct {
	plugins.UnimplementedDriver

	logger hclog.Logger
	config SearXngConfig
	client *http.Client
}

func NewSearXNGDriver(log hclog.Logger) plugins.Driver {
	return &SearXNGDriver{
		logger: log.Named(PluginName),
		config: NewDefaultConfig(),
	}
}

func (d *SearXNGDriver) GetPluginInfo() plugins.PluginInfo {
	return plugins.PluginInfo{
		Name:        PluginName,
		Author:      PluginAuthor,
		Version:     PluginVersion,
		Description: PluginDescription,
	}
}

func (d *SearXNGDriver) ProbePlugin(ctx context.Context) (bool, error) {
	url := fmt.Sprintf("%s/healthz", d.config.Address)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("failed to build probe request: %w", err)
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("probe request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return false, fmt.Errorf("authentication failed: check api_key")
	}
	return resp.StatusCode == http.StatusOK, nil
}

func (d *SearXNGDriver) GetCapabilities(ctx context.Context) (*plugins.DriverCapabilities, error) {
	return &plugins.DriverCapabilities{
		Types: []string{plugins.PluginTypeTools},
		Tools: &plugins.ToolsCapabilities{
			SupportsAsyncExecution: false,
		},
	}, nil
}

func (d *SearXNGDriver) OpenDriver(ctx context.Context) error {
	return nil
}

func (d *SearXNGDriver) CloseDriver(ctx context.Context) error {
	return nil
}

func (d *SearXNGDriver) ConfigDriver(ctx context.Context, config plugins.PluginConfig) error {
	if err := mapstructure.Decode(config.ConfigMap, d.config); err != nil {
		return fmt.Errorf("failed to decode config: %w", err)
	}

	timeout, err := time.ParseDuration(d.config.Http.Timeout)
	if err != nil {
		return fmt.Errorf("invalid timeout %q: %w", d.config.Http.Timeout, err)
	}

	transportTimeout, err := time.ParseDuration(d.config.Http.Transport.Timeout)
	if err != nil {
		return fmt.Errorf("invalid transport timeout %q: %w", d.config.Http.Transport.Timeout, err)
	}

	d.client = &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:          20,
			IdleConnTimeout:       30 * time.Second,
			ResponseHeaderTimeout: transportTimeout,
		},
	}
	d.logger.Info("SearXNG configured",
		"address", d.config.Address,
		"timeout", timeout,
		"max_results", d.config.MaxResults,
		"max_body_bytes", d.config.MaxBodyBytes,
		"max_content_length", d.config.MaxContentLength,
	)
	return nil
}

func (d *SearXNGDriver) GetToolsPlugin(ctx context.Context) (plugins.ToolsPlugin, error) {
	return &SearXNGToolsPlugin{driver: d}, nil
}
