package main

import "fmt"

func main() {
	var active bool
	var name string
	var price float64
	var age int
	var nums []int
	fmt.Printf("%v\n %q\n %v\n %v\n %v\n", active, name, price, age, nums)
	fmt.Printf("%v\n", nums == nil)
}
