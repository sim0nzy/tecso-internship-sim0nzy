package main

import (
	"errors"
	"fmt"
)

func safeDiv(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("division by zero")
	}

	return a / b, a % b, nil
}

func main() {
	for _, b := range []int{3, 5, 0} {
		result, remainder, err := safeDiv(10, b)

		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		fmt.Println("Division:", 10, "/", b)
		fmt.Println("Result:", result)
		fmt.Println("Remainder:", remainder)
		fmt.Println()
	}
}
