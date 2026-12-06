package audit

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

type stubEntity string

func (e stubEntity) String() string { return string(e) }

func TestNewAuditorLogger(t *testing.T) {
	logger := slog.Default()
	a := NewAuditorLogger(logger)

	if logger != a.logger {
		t.Fatal("loggers should be equal")
	}
}

func TestNewAuditorLoggerWithNilLogger(t *testing.T) {
	a := NewAuditorLogger(nil)

	if a.logger == nil {
		t.Fatal("logger should not be nil")
	}
}

func TestEntityChangeEvent(t *testing.T) {
	var buf bytes.Buffer
	a := NewAuditorLogger(slog.New(slog.NewTextHandler(&buf, nil)))

	a.EntityChangeEvent(stubEntity("order#1"), "status", "created", "paid")

	got := buf.String()
	for _, want := range []string{"order#1", "field=status", "oldValue=created", "newValue=paid"} {
		if !strings.Contains(got, want) {
			t.Errorf("log %q does not contain %q", got, want)
		}
	}
}
