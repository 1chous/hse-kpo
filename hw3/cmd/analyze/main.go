package main

import (
	"log/slog"
	"os"

	"github.com/1chous/kpo/hw3/internal/adapters/disk"
	"github.com/1chous/kpo/hw3/internal/adapters/httpapi"
	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("analyze stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	repository, err := disk.NewReports(server.Env("DATA_DIR", "data/analyze"))
	if err != nil {
		return err
	}
	client, err := server.Client("4s")
	if err != nil {
		return err
	}
	store, err := httpapi.NewClient(server.Env("STORE_URL", "http://localhost:8081"), "Store", client)
	if err != nil {
		return err
	}
	service := application.NewAnalysis(httpapi.StoreClient{Client: store}, repository)
	return server.Run(server.Env("HTTP_ADDR", ":8082"), httpapi.AnalysisHandler(service))
}
