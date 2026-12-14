package main

import "fmt"

func main() {
	a := incrementor()
	b := incrementor()
	fmt.Printf("%T\n", a)
	fmt.Println(a())
	fmt.Println(a())
	fmt.Println(a())
	fmt.Println(a())
	fmt.Printf("%T\n", b)
	fmt.Println(b())
	fmt.Println(b())

}

func incrementor() func() int {
	var x int
	return func() int {
		x++
		return x
	}
}
