package main

import "fmt"

type person struct {
	first string
	last  string
	age   int
}

type secretAgent struct {
	person
	lkt bool
}

func main() {

	sa1 := secretAgent{
		person: person{
			first: "James",
			last:  "Bond",
			age:   32,
		},
		lkt: true,
	}

	p2 := person{
		first: "Lucas",
		last:  "Andrada",
		age:   39,
	}

	fmt.Println(sa1)
	fmt.Println(p2)
	fmt.Println(sa1.first, sa1.last, sa1.age, sa1.lkt)
	fmt.Println(p2.first, p2.last, p2.age)

}
