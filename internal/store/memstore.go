package store

import (
	"fmt"

	"github.com/andrey-backend-dev/notifier/internal/notify"
)

var (
	sequence uint64
)

type MemStore struct {
	items map[uint64]notify.Notification
}

func NewMemStore() MemStore {
	return MemStore{items: make(map[uint64]notify.Notification)}
}

func (m MemStore) Save(notification *notify.Notification) (uint64, error) {
	if notification.ID == 0 {
		sequence++
		notification.ID = sequence
	}

	if old, ok := m.items[notification.ID]; ok && old.Status == notify.StatusDelivered {
		return notification.ID, fmt.Errorf("%w: id=%d", notify.ErrAlreadySent, notification.ID)
	}

	m.items[notification.ID] = *notification

	return notification.ID, nil
}

func (m MemStore) Load(id uint64) (notify.Notification, error) {
	if v, ok := m.items[id]; ok {
		return v, nil
	}
	return notify.Notification{}, fmt.Errorf("%w: id=%d", notify.ErrNotFound, id)
}

func (m MemStore) Delete(id uint64) error {
	if _, ok := m.items[id]; !ok {
		return fmt.Errorf("%w: id=%d", notify.ErrNotFound, id)
	}

	delete(m.items, id)

	return nil
}
