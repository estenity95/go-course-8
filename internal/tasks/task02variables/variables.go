package task02variables

import "fmt"

type Variables struct {
	Number int
	Text   string
	Active bool
}

func SampleVariables() Variables {
	number := 42
	text := "Go"
	active := true

	return Variables{
		Number: number,
		Text:   text,
		Active: active,
	}
}

func FormatVariables(values Variables) string {
	return fmt.Sprintf("Number: %d\nText: %s\nActive: %t", values.Number, values.Text, values.Active)
}
