package main

import "fmt"

func main() {

	s := struct {
		first     string
		friends   map[string]int
		favDrinks []string
	}{
		first: "James",
		friends: map[string]int{
			"Andrada": 888,
			"A":       999,
			"B":       777,
		},
		favDrinks: []string{
			"ipa beer",
			"vino tinto",
			"fernet",
		},
	}

	fmt.Println(s.first)
	fmt.Println(s.friends)
	fmt.Println(s.favDrinks)

	for k, v := range s.friends {
		fmt.Println(k, v)
	}

	for i, val := range s.favDrinks {
		fmt.Println(i, val)
	}

}
