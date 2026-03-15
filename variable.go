package main

import (
	"fmt"
	"slices"
)

const (
	host  = 8080
	name2 = "GOLANG"
)

func main() {
	// var name string = "John"
	// println(name)

	// age := 30
	// println(age)
	// println(host, name2)
	// loop

	// for i := 0; i < 5; i++ {
	// 	println(i)
	// }

	//  i:= 0
	// for i < 5 {
	// 	println(i)
	// 	i++
	// }

	// age := 80

	if age := 80; age >= 18 {
		println("You are an adult.")
	} else if age >= 13 {
		println("You are a teenager.")
	} else {
		println("You are a child.")
	}

	// function with switch case

	// whoAmI := func(i interface{}) {
	// 	switch i.(type) {
	// 	case int:
	// 		println("I am an integer.")
	// 	case string:
	// 		println("I am a string.")
	// 	default:
	// 		println("I am something else.")
	// 	}
	// }

	// whoAmI(15)

	// array

	var num [4]int
	println(len(num))
	for i := range 4 {
		num[i] = i * 2
	}

	for i := range num {
		println(num[i])
	}

	var test [2]float32
	test[0] = 3.14
	fmt.Println(test)

	var d [2][2]int = [2][2]int{{1, 2}, {2, 4}}
	fmt.Println(d)

	// slice
	var s []int = make([]int, 0, 5)
	s = append(s, 1)
	s = append(s, 2)
	s = append(s, 3)
	s = append(s, 4)
	s = append(s, 5)
	println(cap(s))
	fmt.Println(s)
	// fmt.Println(s[2:5])
	num1 := []int{1, 2, 3, 4, 5}
	num2 := []int{1, 2, 3, 4, 5}
	fmt.Println(slices.Equal(num1, num2))

	numbers := []int{0, 42, 8}
	nymbers2 := []int{0, 42, 8}
	fmt.Println(slices.Equal(numbers, nymbers2))
	fmt.Println(slices.Equal(numbers, []int{10}))

	var s1 []int = []int{}

	s1 = append(s1, 1, 2, 3)
	fmt.Println(cap(s1))
	println(len(s1))
	fmt.Println(s1)
}
