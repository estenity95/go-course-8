package task04loops

import (
	"fmt"
	"io"
)

func NumbersFromOneToFive() []int {
	numbers := make([]int, 0, 5)
	for number := 1; number <= 5; number++ {
		numbers = append(numbers, number)
	}

	return numbers
}

func PrintNumbers(w io.Writer) error {
	for _, number := range NumbersFromOneToFive() {
		if _, err := fmt.Fprintln(w, number); err != nil {
			return err
		}
	}

	return nil
}
