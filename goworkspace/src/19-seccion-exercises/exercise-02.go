package main

import (
	"encoding/json"
	"fmt"
)

type person struct {
	First   string   `json:"First"`
	Last    string   `json:"Last"`
	Age     int      `json:"Age"`
	Sayings []string `json:"Sayings"`
}

func main() {

	s := `[{"First":"German", "Last": "Andrada","Age":38, "Sayings":["hola", "como", "estas"]},{"First":"Lucas", "Last": "Andrada","Age":39, "Sayings":["bien", "y", "vos"]},{"First":"Andrada-Scotani", "Last": "Andrada","Age":40, "Sayings":["todo", "en", "orden"]}]`

	var people []person

	err := json.Unmarshal([]byte(s), &people)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(people)

	for i, person := range people {
		fmt.Println("Person #", i)
		fmt.Println("\t", person.First, person.Last, person.Age)

		for _, saying := range person.Sayings {
			fmt.Println("\t\t", saying)
		}

	}
}
