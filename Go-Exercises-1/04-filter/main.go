package main

import "fmt"

func filter(nums []int, keep func(int) bool) []int {
	out := make([]int, 0)

	for _, n := range nums {
		if keep(n) {
			out = append(out, n)
		}
	}

	return out
}

func main() {
	nums := []int{3, 8, 12, 15, 4, 21, 10}

	even := filter(nums, func(n int) bool {
		return n%2 == 0
	})

	greater := filter(nums, func(n int) bool {
		return n > 10
	})

	empty := filter(nums, func(n int) bool {
		return n > 100
	})

	fmt.Println("Original:", nums)
	fmt.Println("Even numbers:", even)
	fmt.Println("Greater than 10:", greater)
	fmt.Println("Empty result:", empty)
}
