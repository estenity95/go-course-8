package main

import (
	"fmt"
	"os"

	"github.com/estenity95/go-course-8/internal/tasks/task08pointers"
)

func main() {
	number := 10

	if err := task08pointers.ChangeValue(&number, 25); err != nil {
		fmt.Fprintf(os.Stderr, "failed to change value: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(number)
}
