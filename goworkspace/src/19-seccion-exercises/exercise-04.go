package main

import (
	"fmt"
	"sort"
)

func main() {

	xi := []int{4, 8, 12, 45, 89, 90, 1, 3, 5}
	xs := []string{"xxx", "ggg", "kkk", "aaa", "eee", "sss", "bbb"}

	fmt.Println(xi)
	sort.Ints(xi)
	fmt.Println(xi)

	fmt.Println(xs)
	sort.Strings(xs)
	fmt.Println(xs)

}
