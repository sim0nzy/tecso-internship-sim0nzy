package main

import "fmt"

func counter() (func() int, func()) {
	count := 0

	inc := func() int {
		count++
		return count
	}

	reset := func() {
		count = 0
	}

	return inc, reset
}

func main() {
	inc, reset := counter()

	fmt.Println(inc())
	fmt.Println(inc())
	fmt.Println(inc())

	reset()
	fmt.Println("Counter reset")

	fmt.Println(inc())
	fmt.Println(inc())

	reset()
	fmt.Println("Counter reset")

	fmt.Println(inc())
}
