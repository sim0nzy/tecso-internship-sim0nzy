package main

import "fmt"

func firstTwoBug(s []int) []int {
	return s[:2]
}

func firstTwo(s []int) []int {
	return s[:2:2]
}

func main() {
	fmt.Println("Before fixing the bug:")

	original := []int{10, 20, 30, 40, 50}
	result := firstTwoBug(original)

	result = append(result, 99)

	fmt.Println("Original:", original)
	fmt.Println("Result:", result)

	fmt.Println("\nAfter fixing the bug:")

	original = []int{10, 20, 30, 40, 50}
	result = firstTwo(original)

	result = append(result, 99)

	fmt.Println("Original:", original)
	fmt.Println("Result:", result)
}
