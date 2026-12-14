package main

import "fmt"

func main() {
	foo()

	// declare func Anonymous
	func() {
		fmt.Println("Anonymous func ran")
	}()

	// declare func Anonymous with param
	i := 42
	func(x int) {
		fmt.Println("The meaning of life:", x)
	}(i)

}

func foo() {
	fmt.Println("foo ran")
}
