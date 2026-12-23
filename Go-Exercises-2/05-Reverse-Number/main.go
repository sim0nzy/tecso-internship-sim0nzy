package main

import "fmt"

func main() {
	var number int
	reversed := 0

	fmt.Print("Enter a positive number: ")
	fmt.Scan(&number)

	for number > 0 {
		digit := number % 10
		reversed = reversed*10 + digit
		number = number / 10
	}

	fmt.Println("Reversed:", reversed)
}
