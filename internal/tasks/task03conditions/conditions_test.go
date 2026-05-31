package task03conditions

import "testing"

func TestParity(t *testing.T) {
	tests := []struct {
		name   string
		number int
		want   string
	}{
		{name: "even", number: 8, want: "even"},
		{name: "odd", number: 7, want: "odd"},
		{name: "zero", number: 0, want: "even"},
		{name: "negative odd", number: -3, want: "odd"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Parity(tt.number); got != tt.want {
				t.Fatalf("Parity(%d) = %q, want %q", tt.number, got, tt.want)
			}
		})
	}
}

func TestDescribeParity(t *testing.T) {
	if got, want := DescribeParity(10), "10 is even"; got != want {
		t.Fatalf("DescribeParity(10) = %q, want %q", got, want)
	}
}
