package main

import (
	"fmt"

	"github.com/estenity95/go-course-8/internal/tasks/task05functions"
)

func main() {
	a, b := 12, 30
	result := task05functions.Add(a, b)

	fmt.Printf("%d + %d = %d\n", a, b, result)
}
