package main

import "fmt"

func main() {

	fmt.Println(4 * 3 * 2 * 1)

	n := factorial(4)
	fmt.Println(n)

	z := loopFact(4)
	fmt.Println(z)

}

// usando recursion
func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

// usando loop
func loopFact(n int) int {
	total := 1
	for ; n > 0; n-- {
		total *= n
	}
	return total
}
