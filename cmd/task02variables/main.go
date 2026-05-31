package main

import (
	"fmt"

	"github.com/estenity95/go-course-8/internal/tasks/task02variables"
)

func main() {
	values := task02variables.SampleVariables()
	fmt.Println(task02variables.FormatVariables(values))
}
