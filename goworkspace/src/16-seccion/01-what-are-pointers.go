package main

import "fmt"

func main() {
	a := 42
	fmt.Println(a)
	fmt.Println(&a) // & retorna la direccion en memoria

	fmt.Printf("%T\n", a)
	fmt.Printf("%T\n", &a) // *int

	b := &a
	fmt.Println(b)
	fmt.Println(*b) // * retorna el valor en la direccion de memoria
	fmt.Println(*&a)

	*b = 43
	fmt.Println(a)
}
