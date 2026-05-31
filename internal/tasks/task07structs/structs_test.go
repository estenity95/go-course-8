package task07structs

import "testing"

func TestNewPerson(t *testing.T) {
	got := NewPerson("Alice", 30, "Moscow")

	if got.Name != "Alice" {
		t.Fatalf("Name = %q, want %q", got.Name, "Alice")
	}

	if got.Age != 30 {
		t.Fatalf("Age = %d, want 30", got.Age)
	}

	if got.City != "Moscow" {
		t.Fatalf("City = %q, want %q", got.City, "Moscow")
	}
}

func TestFormatPerson(t *testing.T) {
	person := NewPerson("Alice", 30, "Moscow")
	want := "Alice is 30 years old and lives in Moscow"

	if got := FormatPerson(person); got != want {
		t.Fatalf("FormatPerson() = %q, want %q", got, want)
	}
}
