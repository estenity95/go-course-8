package task01hello

import (
	"fmt"
	"io"
)

func Hello() string {
	return "Hello, World!"
}

func PrintHello(w io.Writer) error {
	_, err := fmt.Fprintln(w, Hello())
	return err
}
