package notify

import (
	"errors"
	"fmt"
	"testing"
)

type testStore struct {
	err   error
	saved []Notification // копии на момент вызова Save
}

func (s *testStore) Save(notification *Notification) (uint64, error) {
	s.saved = append(s.saved, *notification)
	return notification.ID, s.err
}

type auditCall struct {
	entity   fmt.Stringer
	field    string
	oldValue any
	newValue any
}

type spyAuditor struct {
	calls []auditCall
}

func (a *spyAuditor) EntityChangeEvent(e fmt.Stringer, field string, oldValue any, newValue any) {
	a.calls = append(a.calls, auditCall{e, field, oldValue, newValue})
}

func newTestService(t *testing.T, store Store, auditor Auditor) *Service {
	t.Helper()

	s, err := NewService(store, auditor)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	return s
}

func TestNewService(t *testing.T) {
	s, err := NewService(&testStore{}, &auditorNop{})

	if err != nil {
		t.Fatalf("error should not be occured: %v", err)
	}

	if s == nil {
		t.Fatal("service should not be nil")
	}
}

func TestNewServiceWithNilStore(t *testing.T) {
	s, err := NewService(nil, &auditorNop{})

	if err == nil {
		t.Fatal("error should be occured")
	}

	if s != nil {
		t.Fatal("service should be nil")
	}
}

func TestNewServiceWithNilAuditor(t *testing.T) {
	s, err := NewService(&testStore{}, nil)

	if err != nil {
		t.Fatalf("error should not be occured: %v", err)
	}

	if s == nil {
		t.Fatal("service should not be nil")
	}

	if _, ok := s.auditor.(*auditorNop); !ok {
		t.Fatal("auditor should be auditorNop type")
	}
}

func TestChangeStatus(t *testing.T) {
	store := &testStore{}
	auditor := &spyAuditor{}
	s := newTestService(t, store, auditor)
	n := &Notification{ID: 1, Status: StatusDelivering}

	if err := s.ChangeStatus(n, StatusDelivered); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n.Status != StatusDelivered {
		t.Errorf("status = %v, want %v", n.Status, StatusDelivered)
	}

	if len(store.saved) != 1 || store.saved[0].Status != StatusDelivered {
		t.Errorf("saved = %+v, want one save with status %v", store.saved, StatusDelivered)
	}

	want := auditCall{entity: n, field: "status", oldValue: StatusDelivering, newValue: StatusDelivered}
	if len(auditor.calls) != 1 || auditor.calls[0] != want {
		t.Errorf("audit calls = %+v, want [%+v]", auditor.calls, want)
	}
}

func TestChangeStatusStoreError(t *testing.T) {
	errSave := errors.New("save failed")
	auditor := &spyAuditor{}
	s := newTestService(t, &testStore{err: errSave}, auditor)
	n := &Notification{ID: 1, Status: StatusDelivering}

	err := s.ChangeStatus(n, StatusDelivered)

	if !errors.Is(err, errSave) {
		t.Fatalf("err = %v, want %v", err, errSave)
	}

	if n.Status != StatusDelivering {
		t.Errorf("status = %v, want rollback to %v", n.Status, StatusDelivering)
	}

	if len(auditor.calls) != 0 {
		t.Errorf("audit calls = %+v, want none", auditor.calls)
	}
}
