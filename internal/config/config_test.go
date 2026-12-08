package config

import "testing"

func TestLoad(t *testing.T) {
	envMap := make(map[string]string)
	envMap["HTTP_ADDR"] = "1234"
	envMap["DATABASE_URL"] = "1234"
	envMap["SEND_TIMEOUT"] = "1s"
	envMap["LOG_LEVEL"] = "info"

	_, err := Load(func(key string) (string, bool) {
		v, ok := envMap[key]
		return v, ok
	})

	if err != nil {
		t.Fatal("error should be nil")
	}
}

func TestLoadHTTPAddrError(t *testing.T) {
	envMap := make(map[string]string)
	envMap["DATABASE_URL"] = "1234"
	envMap["SEND_TIMEOUT"] = "1s"
	envMap["LOG_LEVEL"] = "info"

	_, err := Load(func(key string) (string, bool) {
		v, ok := envMap[key]
		return v, ok
	})

	if err == nil {
		t.Fatal("error should not be nil")
	}
}

func TestLoadDatabaseURLError(t *testing.T) {
	envMap := make(map[string]string)
	envMap["HTTP_ADDR"] = "1234"
	envMap["SEND_TIMEOUT"] = "1s"
	envMap["LOG_LEVEL"] = "info"

	_, err := Load(func(key string) (string, bool) {
		v, ok := envMap[key]
		return v, ok
	})

	if err == nil {
		t.Fatal("error should not be nil")
	}
}

func TestLoadSendTimeoutError(t *testing.T) {
	envMap := make(map[string]string)
	envMap["HTTP_ADDR"] = "1234"
	envMap["DATABASE_URL"] = "1234"
	envMap["SEND_TIMEOUT"] = "-1s"
	envMap["LOG_LEVEL"] = "info"

	_, err := Load(func(key string) (string, bool) {
		v, ok := envMap[key]
		return v, ok
	})

	if err == nil {
		t.Fatal("error should not be nil")
	}
}

func TestLoadLogLevelError(t *testing.T) {
	envMap := make(map[string]string)
	envMap["HTTP_ADDR"] = "1234"
	envMap["DATABASE_URL"] = "1234"
	envMap["SEND_TIMEOUT"] = "1s"
	envMap["LOG_LEVEL"] = "something"

	_, err := Load(func(key string) (string, bool) {
		v, ok := envMap[key]
		return v, ok
	})

	if err == nil {
		t.Fatal("error should not be nil")
	}
}
