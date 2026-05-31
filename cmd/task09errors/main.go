package main

import (
	"errors"
	"fmt"

	"github.com/estenity95/go-course-8/internal/tasks/task09errors"
)

func main() {
	result, err := task09errors.Divide(10, 2)
	if err != nil {
		fmt.Printf("division failed: %v\n", err)
		return
	}

	fmt.Println(result)

	result, err = task09errors.Divide(10, 0)
	if errors.Is(err, task09errors.ErrDivisionByZero) {
		fmt.Println("cannot divide by zero")
		return
	}
	if err != nil {
		fmt.Printf("division failed: %v\n", err)
		return
	}

	fmt.Println(result)
}
