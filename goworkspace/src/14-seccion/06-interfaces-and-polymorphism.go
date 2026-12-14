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
	fmt.Println("I am", s.first, s.last, " - the secretAgent speak")
}

func (p person) speak() {
	fmt.Println("I am", p.first, p.last, " - the person speak")
}

// declare interface
type human interface {
	speak()
}

func bar(h human) {
	switch h.(type) {
	case person:
		fmt.Println("I was passed into bar ---- ", h.(person).first)
	case secretAgent:
		fmt.Println("I was passed into bar ---- ", h.(secretAgent).first)
	}
	fmt.Println("I was passed into bar", h)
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

	p1 := person{
		first: "Dr.",
		last:  "yes",
	}

	fmt.Println(sa1)
	sa1.speak() // method

	fmt.Println(sa2)
	sa2.speak() // method

	fmt.Println(p1)

	bar(sa1)
	bar(sa2)
	bar(p1)

}
