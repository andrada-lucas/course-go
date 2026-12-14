package main

import "fmt"

// type person struct {
// 	first string
// 	last  string
// 	age   int
// }

func main() {

	// Cuando no se desea crear un type se utilizan los anonymous.
	p1 := struct {
		first string
		last  string
		age   int
	}{
		first: "James",
		last:  "Bond",
		age:   32,
	}

	fmt.Println(p1)

}
