package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func Env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func Client(fallback string) (*http.Client, error) {
	duration, err := time.ParseDuration(Env("UPSTREAM_TIMEOUT", fallback))
	if err != nil || duration <= 0 {
		return nil, fmt.Errorf("UPSTREAM_TIMEOUT должен быть положительной длительностью")
	}
	return &http.Client{Timeout: duration, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

func Run(address string, handler http.Handler) error {
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	slog.Info("server started", "address", address)
	return server.ListenAndServe()
}
