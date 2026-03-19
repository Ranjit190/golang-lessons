package main

import "fmt"

// func add(a, b int) int {

// 	return a + b
// }

// // function can return multiple values
// func swap(a, b string) (string, string) {
// 	return b, a
// }

func printNumber(num *int) {
	*num = 5
	fmt.Println("inside function", *num)
}
func main() {

	// var numbers = []int{1, 2, 3, 4, 5}

	// for _, num := range numbers {
	// 	println(num)
	// }

	// fmt.Println(add(2, 3))

	// a, b := swap("hello", "world")

	// fmt.Println(a, b)
	num := 10
	fmt.Printf("Before: %d\n", num)
	printNumber(&num)
	fmt.Printf("After: %d\n", num)

}
