package main

import (
	"fmt"

	"github.com/estenity95/go-course-8/internal/tasks/task10goroutines"
)

func main() {
	results := task10goroutines.RunTasks([]int{2, 3, 4})
	for _, result := range results {
		fmt.Printf("task %d: %d\n", result.TaskID, result.Value)
	}
}
