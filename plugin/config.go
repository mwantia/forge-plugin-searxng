package plugin

type SearXngConfig struct {
	Address          string `mapstructure:"address"`
	MaxResults       int    `mapstructure:"max_results"`
	MaxBodyBytes     int64  `mapstructure:"max_body_bytes"`
	MaxContentLength int    `mapstructure:"max_content_length"`

	Http SearXngHttpConfig `mapstructure:"http"`
}

type SearXngHttpConfig struct {
	Timeout   string                     `mapstructure:"timeout"`
	UserAgent string                     `mapstructure:"user_agent"`
	Transport SearXngHttpTransportConfig `mapstructure:"transport"`
}

type SearXngHttpTransportConfig struct {
	Timeout string `mapstructure:"timeout"`
}

func NewDefaultConfig() SearXngConfig {
	return SearXngConfig{
		Address:          "http://localhost:8080",
		MaxResults:       10,
		MaxBodyBytes:     5 * 1024 * 1024,
		MaxContentLength: 50000,
		Http: SearXngHttpConfig{
			Timeout:   "30s",
			UserAgent: "forge-searxng/0.1",
			Transport: SearXngHttpTransportConfig{
				Timeout: "10s",
			},
		},
	}
}
