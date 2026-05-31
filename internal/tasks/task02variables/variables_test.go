package task02variables

import "testing"

func TestSampleVariables(t *testing.T) {
	got := SampleVariables()

	if got.Number != 42 {
		t.Fatalf("Number = %d, want 42", got.Number)
	}

	if got.Text != "Go" {
		t.Fatalf("Text = %q, want %q", got.Text, "Go")
	}

	if !got.Active {
		t.Fatal("Active = false, want true")
	}
}

func TestFormatVariables(t *testing.T) {
	values := Variables{
		Number: 10,
		Text:   "Course",
		Active: false,
	}

	want := "Number: 10\nText: Course\nActive: false"
	if got := FormatVariables(values); got != want {
		t.Fatalf("FormatVariables() = %q, want %q", got, want)
	}
}
