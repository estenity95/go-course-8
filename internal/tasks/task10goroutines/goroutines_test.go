package task10goroutines

import (
	"slices"
	"testing"
)

func TestRunTasks(t *testing.T) {
	got := RunTasks([]int{2, 3, 4})
	want := []Result{
		{TaskID: 1, Value: 4},
		{TaskID: 2, Value: 9},
		{TaskID: 3, Value: 16},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("RunTasks() = %v, want %v", got, want)
	}
}

func TestRunTasksEmptyInput(t *testing.T) {
	if got := RunTasks(nil); len(got) != 0 {
		t.Fatalf("RunTasks(nil) = %v, want empty slice", got)
	}
}
