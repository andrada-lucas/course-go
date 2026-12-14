package main

import "fmt"

func main() {
	foo()

	bar("Lucas")

	s1 := woo("German")
	fmt.Println(s1)

	x, y := mouse("Ian", "Fleming")
	fmt.Println(x)
	fmt.Println(y)
}

// func (r receiver) identifier(parameters) (return(s)) { ... }
func foo() {
	fmt.Println("Hello from foo")
}

func bar(s string) {
	fmt.Println("Hello, ", s)
}

func woo(st string) string {
	return fmt.Sprint("Hello from woo, ", st)
}

func mouse(fn string, ln string) (string, bool) {
	a := fmt.Sprint(fn, " ", ln, `, says "Hellos"`)
	b := true
	return a, b
}
