package main

import "fmt"

func main() {
	var number int
	isPrime := true

	fmt.Print("Enter number: ")
	fmt.Scan(&number)

	if number <= 1 {
		isPrime = false
	} else {
		for i := 2; i < number; i++ {
			if number%i == 0 {
				isPrime = false
				break
			}
		}
	}

	if isPrime {
		fmt.Println("Prime number")
	} else {
		fmt.Println("Not a prime number")
	}
}
