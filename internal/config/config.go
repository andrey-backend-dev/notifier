package config

import (
	"errors"
	"fmt"
	"log/slog"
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

func Load(loadEnvProperty func(key string) (string, bool)) (Config, error) {
	errs := make([]error, 0, 4)

	httpAddr, err := loadHttpAddr(loadEnvProperty)
	if err != nil {
		errs = append(errs, err)
	}

	dbURL, err := loadDatabase(loadEnvProperty)
	if err != nil {
		errs = append(errs, err)
	}

	sendTimeout, err := loadSendTimeout(loadEnvProperty)
	if err != nil {
		errs = append(errs, err)
	}

	logLevel, err := loadLogLevel(loadEnvProperty)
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

func loadLogLevel(loadEnvProperty func(key string) (string, bool)) (slog.Level, error) {
	logLevelStr, ok := loadEnvProperty("LOG_LEVEL")
	if !ok {
		logLevelStr = logLevelDefault
	}

	logLevel, err := parseLogLevel(logLevelStr)
	if err != nil {
		return 0, fmt.Errorf("config load: %w", err)
	}

	return logLevel, nil
}

func loadSendTimeout(loadEnvProperty func(key string) (string, bool)) (time.Duration, error) {
	sendTimeoutStr, ok := loadEnvProperty("SEND_TIMEOUT")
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

func loadHttpAddr(loadEnvProperty func(key string) (string, bool)) (string, error) {
	httpAddr, ok := loadEnvProperty("HTTP_ADDR")
	if !ok {
		return "", errors.New("config load: HTTP_ADDR is not defined")
	}

	return httpAddr, nil
}

func loadDatabase(loadEnvProperty func(key string) (string, bool)) (string, error) {
	dbUrl, ok := loadEnvProperty("DATABASE_URL")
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
