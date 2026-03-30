package main

import (
	"github.com/mwantia/forge-plugin-searxng/internal/searxng"
	"github.com/mwantia/forge-sdk/pkg/plugins/grpc"
)

func main() {
	grpc.Serve(searxng.NewSearXNGDriver)
}
