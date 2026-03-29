package main

import "fmt"

func printData[T comparable](data []T) {
	for _, item := range data {
		fmt.Println(item)
	}
}
func main() {
	st := []string{"Hello", "World", "Generics"}
	printData(st)
	fl := []float64{3.14, 2.718, 1.618}
	printData(fl)
	d := []int{1, 2, 3, 4, 5}
	printData(d)

}
