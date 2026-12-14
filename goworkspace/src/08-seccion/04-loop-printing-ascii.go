package main

import "fmt"

func main() {

	for i := 33; i <= 122; i++ {
		// %v ==> the value in a default format
		// #x ==> base 16, with lower-case letters for a-f
		// #U ==> Unicode format: U+1234; same as "U+%04X"
		fmt.Printf("%v\t%#x\t%#U\n", i, i, i)
	}

}
