package task06slices

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		want    int
	}{
		{name: "several numbers", numbers: []int{2, 4, 6, 8}, want: 20},
		{name: "empty slice", numbers: []int{}, want: 0},
		{name: "with negative", numbers: []int{-2, 5, 7}, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.numbers); got != tt.want {
				t.Fatalf("Sum(%v) = %d, want %d", tt.numbers, got, tt.want)
			}
		})
	}
}
