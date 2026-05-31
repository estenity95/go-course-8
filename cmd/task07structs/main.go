package main

import (
	"fmt"

	"github.com/estenity95/go-course-8/internal/tasks/task07structs"
)

func main() {
	person := task07structs.NewPerson("Alice", 30, "Moscow")
	fmt.Println(task07structs.FormatPerson(person))
}
