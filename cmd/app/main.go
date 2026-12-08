package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/andrey-backend-dev/notifier/internal/audit"
	"github.com/andrey-backend-dev/notifier/internal/config"
	"github.com/andrey-backend-dev/notifier/internal/notify"
	"github.com/andrey-backend-dev/notifier/internal/store"
	"github.com/joho/godotenv"
)

var version = "0.2"

func main() {
	cwd, err := os.Getwd()
	fmt.Println(cwd)

	godotenv.Load()
	logger := slog.Default()
	logger.Info("Notifier Init", slog.String("version", version))

	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		logger.Error("main init", "err", err)
		os.Exit(2)
	}
	slog.SetLogLoggerLevel(cfg.LogLevel)

	st := store.NewMemStore()
	auditor := audit.NewAuditorLogger(nil) // when nil, it means logger by default

	_, err = notify.NewService(st, auditor) // _ while service is not used
	if err != nil {
		logger.Error("main init", "err", err)
		os.Exit(2)
	}
}
