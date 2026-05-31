package task04loops

import (
	"bytes"
	"slices"
	"testing"
)

func TestNumbersFromOneToFive(t *testing.T) {
	want := []int{1, 2, 3, 4, 5}
	if got := NumbersFromOneToFive(); !slices.Equal(got, want) {
		t.Fatalf("NumbersFromOneToFive() = %v, want %v", got, want)
	}
}

func TestPrintNumbers(t *testing.T) {
	var output bytes.Buffer

	if err := PrintNumbers(&output); err != nil {
		t.Fatalf("PrintNumbers() returned error: %v", err)
	}

	if got, want := output.String(), "1\n2\n3\n4\n5\n"; got != want {
		t.Fatalf("PrintNumbers() output = %q, want %q", got, want)
	}
}
