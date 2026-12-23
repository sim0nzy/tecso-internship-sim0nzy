package main

import "fmt"

func main() {
	fmt.Println("Even numbers:")

	for i := 1; i <= 100; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}

	fmt.Println("Odd numbers:")

	for i := 1; i <= 100; i++ {
		if i%2 == 1 {
			fmt.Println(i)
		}
	}
}
