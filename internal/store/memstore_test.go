package store

import (
	"errors"
	"strings"
	"testing"

	"github.com/andrey-backend-dev/notifier/internal/notify"
)

func TestMemStoreLoadMissing(t *testing.T) {
	s := NewMemStore()

	_, err := s.Load(42)

	if !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("ожидали ErrNotFound, получили %v", err)
	}
	if !strings.Contains(err.Error(), "42") {
		t.Errorf("в сообщении нет идентификатора: %v", err)
	}
}

func TestMemStoreSaveAssignsID(t *testing.T) {
	s := NewMemStore()
	n := &notify.Notification{Recipient: "Vasya"}

	id, err := s.Save(n)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if id == 0 || n.ID != id {
		t.Errorf("id = %d, n.ID = %d: want the same non-zero id", id, n.ID)
	}

	if got, _ := s.Load(id); got != *n {
		t.Errorf("loaded %+v, want %+v", got, *n)
	}
}

func TestMemStoreSaveUpdatesExisting(t *testing.T) {
	s := NewMemStore()
	n := &notify.Notification{Status: notify.StatusCreated}
	id, _ := s.Save(n)

	n.Status = notify.StatusDelivering
	if _, err := s.Save(n); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n.ID != id {
		t.Errorf("n.ID = %d, want %d (id must not change)", n.ID, id)
	}

	if got, _ := s.Load(id); got.Status != notify.StatusDelivering {
		t.Errorf("loaded status = %v, want %v", got.Status, notify.StatusDelivering)
	}
}

func TestMemStoreSaveDeliveredAgain(t *testing.T) {
	s := NewMemStore()
	n := &notify.Notification{Status: notify.StatusDelivered}
	if _, err := s.Save(n); err != nil {
		t.Fatalf("first save: %v", err)
	}

	_, err := s.Save(n)

	if !errors.Is(err, notify.ErrAlreadySent) {
		t.Errorf("err = %v, want ErrAlreadySent", err)
	}
}
