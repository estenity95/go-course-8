package task09errors

import (
	"errors"
	"testing"
)

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("Divide(10, 2) returned error: %v", err)
	}

	if got != 5 {
		t.Fatalf("Divide(10, 2) = %v, want 5", got)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)
	if !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("Divide(10, 0) error = %v, want %v", err, ErrDivisionByZero)
	}
}
