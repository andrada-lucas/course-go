package main

import "fmt"

func main() {

	switch {
	case false:
		fmt.Println("This should not print")
	case (2 == 4):
		fmt.Println("This should not print2")
	case (3 == 3):
		fmt.Println("Prints")
		fallthrough
	case (4 == 4):
		fmt.Println("also true, does it print?")
		fallthrough
	case (7 == 9):
		fmt.Println("not true 1")
		fallthrough
	case (11 == 14):
		fmt.Println("not true 2")
		fallthrough
	case (15 == 15):
		fmt.Println("true 15")
		fallthrough
	default:
		fmt.Println("this is defalt")
	}

	fmt.Println("---------------------")

	switch {
	case false:
		fmt.Println("This should not print")
	case (2 == 4):
		fmt.Println("This should not print2")
	default:
		fmt.Println("this is defalt")
	}

	fmt.Println("---------------------")

	n := "Bond"
	switch n {
	case "Lucas":
		fmt.Println("Miss Lucas")
	case "Bond":
		fmt.Println("Bond james")
	default:
		fmt.Println("this is defalt")
	}

	fmt.Println("---------------------")

	s := "Bond"
	switch s {
	case "Lucas", "Bond", "Dr no":
		fmt.Println("Miss Lucas or Bond or Dr no")
	case "Q":
		fmt.Println("This is q")
	default:
		fmt.Println("this is defalt")
	}
}
