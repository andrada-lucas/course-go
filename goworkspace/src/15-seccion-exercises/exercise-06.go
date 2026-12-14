package main

import (
	"fmt"
)

func main() {

	// declare func Anonymous
	func() {
		fmt.Println("Anonymous func ran")
		for i := 0; i < 100; i++ {
			fmt.Println(i)
		}
		fmt.Println("Stop")
	}()

}
