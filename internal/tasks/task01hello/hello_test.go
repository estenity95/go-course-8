package task01hello

import (
	"bytes"
	"testing"
)

func TestHello(t *testing.T) {
	if got, want := Hello(), "Hello, World!"; got != want {
		t.Fatalf("Hello() = %q, want %q", got, want)
	}
}

func TestPrintHello(t *testing.T) {
	var output bytes.Buffer

	if err := PrintHello(&output); err != nil {
		t.Fatalf("PrintHello() returned error: %v", err)
	}

	if got, want := output.String(), "Hello, World!\n"; got != want {
		t.Fatalf("PrintHello() output = %q, want %q", got, want)
	}
}
