package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type user struct {
	First   string   `json:"First"`
	Last    string   `json:"Last"`
	Age     int      `json:"Age"`
	Sayings []string `json:"Sayings"`
}

func main() {

	u1 := user{
		First: "Lucas",
		Last:  "Andrada",
		Age:   39,
		Sayings: []string{
			"holaaaaaa",
			"Iron maiden",
			"Hermetica",
		},
	}

	u2 := user{
		First: "German",
		Last:  "Andrada",
		Age:   40,
		Sayings: []string{
			"Megated",
			"Alma fuerte",
			"v8",
		},
	}
	u3 := user{
		First: "LuGe",
		Last:  "Scotani",
		Age:   40,
		Sayings: []string{
			"Carcas",
			"Malon",
			"Divididos",
		},
	}

	users := []user{u1, u2, u3}
	fmt.Println(users)

	err := json.NewEncoder(os.Stdout).Encode(users)
	if err != nil {
		fmt.Println("We did something wrong and here's the error:", err)

	}
}
