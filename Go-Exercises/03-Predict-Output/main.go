package main

import "fmt"

func main() {
	// Integer and floating-point division
	fmt.Println(7/2, 7.0/2, 7%3)

	// String length in bytes
	fmt.Println(len("Go"), len("گو"))

	// Integer overflow
	var b uint8 = 250
	b += 10
	fmt.Println(b)

	// Formatted output
	fmt.Printf("[%6.1f]\n", 2.25)
}
