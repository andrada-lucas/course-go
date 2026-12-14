package main

import "fmt"

func main() {
	x := []int{4, 5, 7, 8, 42}
	fmt.Println(x[1])
	fmt.Println(x)

	fmt.Println(x[1:])  // desde la posicion 1 hasta len(x)
	fmt.Println(x[1:3]) // desde la posicion 1 hasta 3, la posicion 3 no incluye

	for i, v := range x {
		fmt.Println(i, v)
	}

	for i := 0; i <= 4; i++ {
		fmt.Println(i, x[i])
	}
}
