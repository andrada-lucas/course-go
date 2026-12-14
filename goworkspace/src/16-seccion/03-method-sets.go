package main

import (
	"fmt"
	"math"
)

type circle struct {
	radius float64
}
type shape interface {
	area() float64
}

// Ejemplo 1 - Cuando un receptor NO es un puntero y el valor es un puntero
// Funciona con exito
// func (c circle) area() float64 {
// 	return math.Pi * c.radius * c.radius
// }

// Ejemplo 2 - Cuando un receptor es un puntero y el valor es un puntero
// Funciona con exito
// func (c *circle) area() float64 {
// 	return math.Pi * c.radius * c.radius
// }

// Ejemplo 3 - Cuando un receptor es un puntero y el valor NO es un puntero
// NO Funciona
func (c *circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func info(s shape) {
	fmt.Println(s.area())
}

func main() {

	c := circle{
		radius: 5,
	}

	// Ejemplo 1 y 2
	fmt.Printf("%T\n", &c)
	info(&c) // hagamos de c un punto &c - se ejecuta con exito

	// Ejmplo 3
	info(c)
	// error:
	//cannot use c (type circle) as type shape in argument to info:
	//circle does not implement shape (area method has pointer receiver)

}
