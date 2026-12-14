package main

import (
	"fmt"
)

func main() {
	x := make([]string, 5, 5)
	x = []string{"one", "two", "three", "four"} // 4 elemtns
	fmt.Println(x)
	fmt.Println(len(x))
	fmt.Println(cap(x)) // print 4 instead of 5

	x = append(x, "five") // supera la capacidad de 4
	//instancia un nuevo array con capacidad de 8
	fmt.Println(len(x))
	fmt.Println(cap(x))
}
