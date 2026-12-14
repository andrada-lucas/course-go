package main

import "fmt"

type person struct {
	first string
	last  string
}
type secretAgent struct {
	person
	ltk bool
}

// declare method
func (s secretAgent) speak() {
	fmt.Println("I am", s.first, s.last)
}

func main() {

	sa1 := secretAgent{
		person: person{
			first: "Lucas",
			last:  "Andrada",
		},
		ltk: true,
	}

	sa2 := secretAgent{
		person: person{
			first: "German",
			last:  "Scotani",
		},
		ltk: false,
	}

	fmt.Println(sa1)
	sa1.speak() // method

	fmt.Println(sa2)
	sa2.speak() // method
}
