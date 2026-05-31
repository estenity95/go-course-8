package main

import (
	"fmt"
	"os"

	"github.com/estenity95/go-course-8/internal/tasks/task01hello"
)

func main() {
	if err := task01hello.PrintHello(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "failed to print hello: %v\n", err)
		os.Exit(1)
	}
}
