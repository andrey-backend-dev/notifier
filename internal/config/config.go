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
	httpUrlDefault           = "localhost:8080"
	sendTimeoutDefault       = "5s"
	logLevelDefault          = "INFO"
)

var (
	logger = slog.Default()
)

type Config struct {
	HttpUrl     string
	DbUrl       string
	SendTimeout time.Duration
	LogLevel    slog.Level
}

func Load() (*Config, error) {
	httpUrl := loadHttpUrl()

	dbUrl, err := loadDbUrl()
	if err != nil {
		return nil, err
	}

	sendTimeout := loadSendTimeout()

	logLevel := loadLogLevel()

	return &Config{
		HttpUrl:     httpUrl,
		DbUrl:       dbUrl,
		SendTimeout: sendTimeout,
		LogLevel:    logLevel,
	}, nil
}

func loadLogLevel() slog.Level {
	logLevelStr, ok := os.LookupEnv("log_level")
	if !ok {
		logger.Warn(envPropertyWarnMsg, slog.String("property", "log_level"), slog.String("default", logLevelDefault))
		logLevelStr = logLevelDefault
	}

	logLevel, err := parseLogLevel(logLevelStr)
	if err != nil {
		logger.Error(envPropertyParseErrorMsg, slog.String("property", "log_level"), slog.String("value", logLevelStr), slog.String("default", logLevelDefault))
		logLevel, _ = parseLogLevel(logLevelDefault)
	}
	return logLevel
}

func loadSendTimeout() time.Duration {
	sendTimeoutStr, ok := os.LookupEnv("send_timeout")
	if !ok {
		logger.Warn(envPropertyWarnMsg, slog.String("property", "send_timeout"), slog.String("default", sendTimeoutDefault))
		sendTimeoutStr = sendTimeoutDefault
	}

	sendTimeout, err := time.ParseDuration(sendTimeoutStr)
	if err != nil {
		logger.Error(envPropertyParseErrorMsg, slog.String("property", "send_timeout"), slog.String("value", sendTimeoutStr), slog.String("default", sendTimeoutDefault))
		sendTimeout, _ = time.ParseDuration(sendTimeoutDefault)
	}
	return sendTimeout
}

func loadHttpUrl() string {
	httpUrl, ok := os.LookupEnv("http_url")
	if !ok {
		logger.Warn(envPropertyWarnMsg, slog.String("property", "http_url"), slog.String("default", httpUrlDefault))
		httpUrl = httpUrlDefault
	}
	return httpUrl
}

func loadDbUrl() (string, error) {
	dbUrl, ok := os.LookupEnv("db_url")
	if !ok {
		return "", errors.New("config load: db_url is not defined")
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
