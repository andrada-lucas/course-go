package main

import "fmt"

var x int

type person struct {
	first string
	last  string
	age   int
}

type foo int

var y foo

const bar = 43

//const bar int = 43
//cannot use bar (type int) as type foo in assignment
func main() {

	y = 42
	fmt.Printf("%T\n", y)
	fmt.Printf("%T\n", int(y))

	fmt.Printf("%T\n", bar)
	fmt.Println(bar)

	y = bar

}
