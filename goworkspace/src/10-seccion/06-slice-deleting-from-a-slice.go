package main

import "fmt"

func main() {
	x := []int{4, 5, 7, 8, 42}
	fmt.Println(x)

	x = append(x, 77, 88, 88, 1014)
	fmt.Println(x)

	y := []int{234, 456, 678, 987}
	x = append(x, y...)
	fmt.Println(x)

	// deleting
	x = append(x[:2], x[4:]...)
	// append desde la posicion 0 hasta 1 + append desde la posicion 4 hasta el final.
	// no append los values 7 Y 8
	fmt.Println(x)
}
