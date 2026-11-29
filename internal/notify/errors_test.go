package notify

import (
	"testing"
)

func TestValidate(t *testing.T) {
	notification := Notification{}
	err := notification.Validate()
	var errors []error

	switch errType := err.(type) {
	case interface{ Unwrap() []error }:
		errors = errType.Unwrap()
	default:
		t.Fatal("expected joinError type")
	}

	if len(errors) != 4 {
		t.Fatalf("expected 4 errors to be returned, actual: %d", len(errors))
	}
}

func TestValidationFields(t *testing.T) {
	notification := Notification{}
	err := notification.Validate()

	if fields := ValidationFields(err); len(fields) != 4 {
		t.Fatalf("Expected 4 fields to be retrieved from error, actual: %d", len(fields))
	}
}
