package main

import "fmt"

func main() {
	// Output: 3 3.5 1
	// Integer division truncates the decimal part.
	// Floating-point division preserves it.
	// Modulo returns the remainder.
	fmt.Println(7/2, 7.0/2, 7%3)

	// Output: 2 4
	// len counts bytes, not characters.
	// Each of these Persian letters uses two UTF-8 bytes.
	fmt.Println(len("Go"), len("گو"))

	// Output: 4
	// uint8 ranges from 0 to 255.
	// 250 + 10 = 260, which wraps to 4 (260 - 256).
	var b uint8 = 250
	b += 10
	fmt.Println(b)

	// Output: [   2.2]
	// 2.25 rounds to 2.2 using round-to-even.
	// Width 6 adds three leading spaces.
	fmt.Printf("[%6.1f]\n", 2.25)
}
