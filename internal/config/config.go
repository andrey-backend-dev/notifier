package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

const (
	envPropertyWarnMsg       = "env property is not defined, default value will be used"
	envPropertyParseErrorMsg = "env property can't be parsed"
	sendTimeoutDefault       = "5s"
	logLevelDefault          = "info"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	SendTimeout time.Duration
	LogLevel    slog.Level
}

func Load() (Config, error) {
	errs := make([]error, 0, 4)

	httpAddr, err := loadHttpAddr()
	if err != nil {
		errs = append(errs, err)
	}

	dbURL, err := loadDatabase()
	if err != nil {
		errs = append(errs, err)
	}

	sendTimeout, err := loadSendTimeout()
	if err != nil {
		errs = append(errs, err)
	}

	logLevel, err := loadLogLevel()
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return Config{
		HTTPAddr:    httpAddr,
		DatabaseURL: dbURL,
		SendTimeout: sendTimeout,
		LogLevel:    logLevel,
	}, nil
}

func loadLogLevel() (slog.Level, error) {
	logLevelStr, ok := os.LookupEnv("LOG_LEVEL")
	if !ok {
		logLevelStr = logLevelDefault
	}

	logLevel, err := parseLogLevel(logLevelStr)
	if err != nil {
		return 0, fmt.Errorf("config load: %w", err)
	}

	return logLevel, nil
}

func loadSendTimeout() (time.Duration, error) {
	sendTimeoutStr, ok := os.LookupEnv("SEND_TIMEOUT")
	if !ok {
		sendTimeoutStr = sendTimeoutDefault
	}

	sendTimeout, err := time.ParseDuration(sendTimeoutStr)
	if err != nil {
		return 0, fmt.Errorf("config load: %w", err)
	}

	if sendTimeout < 0 {
		return 0, errors.New("config load: SEND_TIMEOUT can't be negative")
	}

	return sendTimeout, nil
}

func loadHttpAddr() (string, error) {
	httpAddr, ok := os.LookupEnv("HTTP_ADDR")
	if !ok {
		return "", errors.New("config load: HTTP_ADDR is not defined")
	}

	return httpAddr, nil
}

func loadDatabase() (string, error) {
	dbUrl, ok := os.LookupEnv("DATABASE_URL")
	if !ok {
		return "", errors.New("config load: DATABASE_URL is not defined")
	}
	return dbUrl, nil
}

func parseLogLevel(logLevel string) (slog.Level, error) {
	switch logLevel {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("log level %q does not exist", logLevel)
	}
}
