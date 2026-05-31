package task03conditions

import "fmt"

func Parity(number int) string {
	if number%2 == 0 {
		return "even"
	}

	return "odd"
}

func DescribeParity(number int) string {
	return fmt.Sprintf("%d is %s", number, Parity(number))
}
