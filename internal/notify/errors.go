package notify

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound    = errors.New("уведомление не найдено")
	ErrAlreadySent = errors.New("уведомление уже отправлено")
	ErrRateLimited = errors.New("превышен лимит запросов")
)

type ValidationError struct {
	Field  string
	Reason string
}

func NewValidationError(field string, reason string) error {
	return &ValidationError{Field: field, Reason: reason}
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("поле %s: %s", e.Field, e.Reason)
}

func (n *Notification) Validate() error {
	var errs []error

	if n.Recipient == "" {
		errs = append(errs, NewValidationError("recipient", "empty"))
	}
	if n.Body == "" {
		errs = append(errs, NewValidationError("body", "empty"))
	}
	if !n.Status.Valid() {
		errs = append(errs, NewValidationError("status", "unknown"))
	}
	if _, err := ParseChannels(n.Channel); err != nil {
		errs = append(errs, NewValidationError("channel", "unparseable"))
	}

	return errors.Join(errs...)
}

func ValidationFields(err error) (result []string) {
	var errs []error

	switch errType := err.(type) {
	case *ValidationError:
		return []string{errType.Field}
	case interface{ Unwrap() []error }:
		errs = errType.Unwrap()
	default:
		return []string{}
	}

	for _, iErr := range errs {
		result = append(result, ValidationFields(iErr)...)
	}

	return
}
