package main

import (
	"encoding/json"
	"fmt"
)

type user struct {
	First string
	Age   int
}

func main() {

	u1 := user{
		First: "German",
		Age:   38,
	}
	u2 := user{
		First: "Lucas",
		Age:   39,
	}
	u3 := user{
		First: "Andrada-Scotani",
		Age:   40,
	}
	users := []user{u1, u2, u3}

	fmt.Println(users)

	bs, err := json.Marshal(users)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(bs))

}
