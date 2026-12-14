package main

import "fmt"

// callback: pasar una func como parametros

func main() {
	ii := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	all := sum(ii...)
	fmt.Println("All numbers", all)

	evenNumbers := even(sum, ii...)
	fmt.Println("Even numbers", evenNumbers)

	oddNumbers := odd(sum, ii...)
	fmt.Println("Odd numbers", oddNumbers)
}

func sum(xi ...int) int {
	total := 0
	for _, v := range xi {
		total += v
	}
	return total
}

// se envia la func sum como parametro
// retorna la suma de los numeros pares
func even(f func(xi ...int) int, vi ...int) int {
	var yi []int
	for _, v := range vi {
		if v%2 == 0 {
			yi = append(yi, v)
		}
	}
	return f(yi...)
}

// se envia la func sum como parametro
// retorna la suma de los numeros impares
func odd(f func(xi ...int) int, vi ...int) int {
	var yi []int
	for _, v := range vi {
		if v%2 != 0 {
			yi = append(yi, v)
		}
	}
	return f(yi...)
}
