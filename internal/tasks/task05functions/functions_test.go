package task05functions

import "testing"

func TestAdd(t *testing.T) {
	if got, want := Add(12, 30), 42; got != want {
		t.Fatalf("Add(12, 30) = %d, want %d", got, want)
	}
}
