package main

import (
	"log/slog"
	"os"

	"github.com/andrey-backend-dev/notifier/internal/audit"
	"github.com/andrey-backend-dev/notifier/internal/notify"
	"github.com/andrey-backend-dev/notifier/internal/store"
)

var version = "0.2"

func main() {
	logger := slog.Default()
	logger.Info("Notifier Init", slog.String("version", version))

	st := store.NewMemStore()
	auditor := audit.NewAuditorLogger(nil) // when nil, it means logger by default
	service, err := notify.NewService(st, auditor)

	if err != nil {
		logger.Error("create service", "err", err)
		os.Exit(2)
	}

	n := &notify.Notification{Recipient: "Vasya"}
	st.Save(n)
	service.ChangeStatus(n, notify.StatusDelivered)
}
