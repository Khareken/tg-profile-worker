package main

import (
	"log/slog"
	"os"

	"github.com/Khareken/tg-profile-worker/pkg/config"
	"github.com/Khareken/tg-profile-worker/pkg/logger"
)

func main() {
	cfg, err := config.Load("config/config.yml")
	if err != nil {
		slog.Error("config load err", "error", err)
		os.Exit(1)
	}

	log := logger.New(cfg.Log.Level)
	log.Info("worker starting", slog.Duration("http_timeout", cfg.HTTP.Timeout),
		slog.String("user_agent", cfg.HTTP.UserAgent))
}
