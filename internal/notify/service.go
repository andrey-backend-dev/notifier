package notify

import (
	"errors"
	"fmt"
)

type Store interface {
	Save(notification *Notification) (uint64, error)
}

type Auditor interface {
	EntityChangeEvent(e fmt.Stringer, field string, oldValue any, newValue any)
}

type auditorNop struct{}

func (a *auditorNop) EntityChangeEvent(e fmt.Stringer, field string, oldValue any, newValue any) {}

type Service struct {
	store   Store
	auditor Auditor
}

func NewService(store Store, auditor Auditor) (*Service, error) {
	if store == nil {
		return nil, errors.New("store is not defined")
	}

	if auditor == nil {
		auditor = &auditorNop{}
	}

	return &Service{store: store, auditor: auditor}, nil
}

func (s *Service) ChangeStatus(n *Notification, status Status) error {
	prevStatus := n.Status
	n.Status = status

	if _, err := s.store.Save(n); err != nil {
		n.Status = prevStatus
		return fmt.Errorf("change status of notification %d: %w", n.ID, err)
	}

	s.auditor.EntityChangeEvent(n, "status", prevStatus, status)

	return nil
}
