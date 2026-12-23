package main

import "fmt"

func main() {
	positive, negative, zero := 0, 0, 0

	for i := -10; i <= 10; i++ {
		if i > 0 {
			positive++
		} else if i < 0 {
			negative++
		} else {
			zero++
		}
	}

	fmt.Println("Positive:", positive)
	fmt.Println("Negative:", negative)
	fmt.Println("Zero:", zero)
}
