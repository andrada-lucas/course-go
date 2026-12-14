package main

import "fmt"

func main() {
	bd := 1982
	for {
		if bd > 2022 {
			break
		}
		fmt.Println(bd)
		bd++
	}
}
