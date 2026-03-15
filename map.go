package main

import (
	"fmt"
	"maps"
)

func main() {
	// data := make(map[string]string)
	// data["name"] = "Alice"
	// data["age"] = "nighty"

	// fmt.Println(data)
	// println(data["name"])

	// println(data["kas"])
	// delete(data, "age")
	// fmt.Println(data)
	// clear(data)
	// fmt.Println(data)
	// // intialization
	// datamap := map[string]string{"name": "Rahul munda", "father": "Ramesh munda"}
	// fmt.Println(datamap)
	m := map[string]int{"price": 100, "quantity": 5}
	m1 := map[string]int{"price": 200, "quantity": 10}

	fmt.Println(maps.Equal(m, m1))

	v, ok := m["price"]

	fmt.Println(ok) // VALUE existence
	fmt.Println(v)
	println(m["price"])
}
