package task07structs

import "fmt"

type Person struct {
	Name string
	Age  int
	City string
}

func NewPerson(name string, age int, city string) Person {
	return Person{
		Name: name,
		Age:  age,
		City: city,
	}
}

func FormatPerson(person Person) string {
	return fmt.Sprintf("%s is %d years old and lives in %s", person.Name, person.Age, person.City)
}
