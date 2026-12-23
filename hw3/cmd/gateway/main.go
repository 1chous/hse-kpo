package main

import (
	"log/slog"
	"os"

	"github.com/1chous/kpo/hw3/internal/adapters/httpapi"
	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	client, err := server.Client("12s")
	if err != nil {
		return err
	}
	store, err := httpapi.NewClient(server.Env("STORE_URL", "http://localhost:8081"), "Store", client)
	if err != nil {
		return err
	}
	analyze, err := httpapi.NewClient(server.Env("ANALYZE_URL", "http://localhost:8082"), "Analyze", client)
	if err != nil {
		return err
	}
	service := application.NewGateway(httpapi.StoreClient{Client: store}, httpapi.AnalysisClient{Client: analyze})
	return server.Run(server.Env("HTTP_ADDR", ":8080"), httpapi.GatewayHandler(service, server.Env("WEB_DIR", "web")))
}
