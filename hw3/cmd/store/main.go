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
		slog.Error("store stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	repository, err := disk.NewArtifacts(server.Env("DATA_DIR", "data/store"))
	if err != nil {
		return err
	}
	return server.Run(server.Env("HTTP_ADDR", ":8081"), httpapi.StoreHandler(application.NewStore(repository)))
}
