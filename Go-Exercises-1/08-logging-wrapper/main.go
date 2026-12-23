package main

import "fmt"

func logged(name string, f func(int) int) func(int) int {
	return func(n int) int {
		fmt.Println(name, "input:", n)

		result := f(n)

		fmt.Println(name, "output:", result)

		return result
	}
}

func main() {
	inc := logged("inc", func(n int) int {
		return n + 1
	})

	square := logged("square", func(n int) int {
		return n * n
	})

	result := square(inc(3))

	fmt.Println("Final result:", result)
}
