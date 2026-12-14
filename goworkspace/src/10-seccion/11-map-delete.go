package main

import "fmt"

func main() {

	m := map[string]int{
		"James":           32,
		"Miss Moneypenny": 27,
	}
	fmt.Println(m)

	delete(m, "James")
	fmt.Println(m)

	delete(m, "Ian Fleming")
	fmt.Println(m)
	// No retorna error si una key no existe
	// tanto en una busqueda como en la eliminacion

	// con ok ==> Validamos que exista la key para hacer el delete
	if v, ok := m["Miss Moneypenny"]; ok {
		fmt.Println("Value: ", v)
		delete(m, "Miss Moneypenny")
	}
	fmt.Println(m)

}
