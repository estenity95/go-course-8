package task08pointers

import (
	"errors"
	"testing"
)

func TestChangeValue(t *testing.T) {
	number := 10

	if err := ChangeValue(&number, 25); err != nil {
		t.Fatalf("ChangeValue() returned error: %v", err)
	}

	if number != 25 {
		t.Fatalf("number = %d, want 25", number)
	}
}

func TestChangeValueNilPointer(t *testing.T) {
	if err := ChangeValue(nil, 25); !errors.Is(err, ErrNilPointer) {
		t.Fatalf("ChangeValue(nil, 25) error = %v, want %v", err, ErrNilPointer)
	}
}
