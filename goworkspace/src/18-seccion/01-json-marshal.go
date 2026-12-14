package main

import (
	"encoding/json"
	"fmt"
)

// Para que los atributos sean accesibles deben comenzar con Mayuscula
type person struct {
	First string
	Last  string
	Age   int
}

func main() {

	p1 := person{
		First: "Lucas",
		Last:  "Andrada",
		Age:   39,
	}

	p2 := person{
		First: "German",
		Last:  "Scotani",
		Age:   38,
	}

	people := []person{p1, p2}
	fmt.Println(people)

	bs, err := json.Marshal(people)

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(bs))

}
