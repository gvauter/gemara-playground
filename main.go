package main

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"

	"github.com/gvauter/gemara-playground/internal/api"
	"github.com/gvauter/gemara-playground/internal/config"
)

func main() {
	cfg := config.Load()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	var frontendFS fs.FS
	if info, err := os.Stat("frontend/dist"); err == nil && info.IsDir() {
		frontendFS = os.DirFS("frontend/dist")
		slog.Info("serving frontend from frontend/dist")
	} else {
		slog.Info("no frontend/dist found, running in API-only mode")
	}

	server := api.NewServer(cfg, frontendFS)

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	slog.Info("starting gemara-playground", "addr", addr)
	if err := http.ListenAndServe(addr, server); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
