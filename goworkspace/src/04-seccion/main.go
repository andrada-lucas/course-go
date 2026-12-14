package main

import "fmt"

func main() {
	fmt.Println("Hello")

	n, _ := fmt.Println("Hello, playground", 42, true)
	fmt.Println(n)
}
