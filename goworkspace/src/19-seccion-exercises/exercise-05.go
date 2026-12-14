package main

import (
	"fmt"
	"sort"
)

type user struct {
	First   string   `json:"First"`
	Last    string   `json:"Last"`
	Age     int      `json:"Age"`
	Sayings []string `json:"Sayings"`
}

type ByAge []user

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

type ByLast []user

func (l ByLast) Len() int           { return len(l) }
func (l ByLast) Swap(i, j int)      { l[i], l[j] = l[j], l[i] }
func (l ByLast) Less(i, j int) bool { return l[i].Last < l[j].Last }

func main() {

	u1 := user{
		First: "Lucas",
		Last:  "Andrada",
		Age:   25,
		Sayings: []string{
			"Zzzz",
			"Iron maiden",
			"Hermetica",
		},
	}

	u2 := user{
		First: "German",
		Last:  "Scotani",
		Age:   40,
		Sayings: []string{
			"Megated",
			"Alma fuerte",
			"v8",
		},
	}
	u3 := user{
		First: "LuGe",
		Last:  "Otro",
		Age:   37,
		Sayings: []string{
			"Carcas",
			"Malon",
			"Divididos",
		},
	}

	users := []user{u1, u2, u3}
	for _, u := range users {
		fmt.Println(u.First, u.Last, u.Age)
		sort.Strings(u.Sayings)
		for _, s := range u.Sayings {
			fmt.Println("\t", s)
		}
	}

	fmt.Println("-------------------------")

	sort.Sort(ByAge(users))
	for _, u := range users {
		fmt.Println(u.First, u.Last, u.Age)
		for _, s := range u.Sayings {
			fmt.Println("\t", s)
		}
	}

	fmt.Println("-------------------------")

	sort.Sort(ByLast(users))
	for _, u := range users {
		fmt.Println(u.First, u.Last, u.Age)
		for _, s := range u.Sayings {
			fmt.Println("\t", s)
		}
	}

}
