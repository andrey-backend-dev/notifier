package audit

import (
	"fmt"
	"log/slog"
)

const (
	eventMsg string = "audit event occurred"
)

type AuditorLogger struct {
	logger *slog.Logger
}

func NewAuditorLogger(logger *slog.Logger) *AuditorLogger {
	if logger == nil {
		return &AuditorLogger{logger: slog.Default()}
	}

	return &AuditorLogger{logger: logger}
}

func (a *AuditorLogger) EntityChangeEvent(e fmt.Stringer, field string, oldValue any, newValue any) {
	a.logger.Info(eventMsg,
		slog.String("eventType", "change"),
		slog.String("entity", e.String()),
		slog.String("field", field),
		slog.Any("oldValue", oldValue),
		slog.Any("newValue", newValue))
}
