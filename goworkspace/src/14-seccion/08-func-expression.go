package main

import "fmt"

func main() {

	// declare func expression
	f := func() {
		fmt.Println("My first func expression")
	}
	f()

	// declare func expression with param
	i := 1982
	g := func(x int) {
		fmt.Println("I was born in:", x)
	}
	g(i)

}
