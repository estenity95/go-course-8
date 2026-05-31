package main

import (
	"fmt"
	"os"

	"github.com/estenity95/go-course-8/internal/tasks/task04loops"
)

func main() {
	if err := task04loops.PrintNumbers(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "failed to print numbers: %v\n", err)
		os.Exit(1)
	}
}
