package main

import "fmt"

func partA() {
	defer fmt.Print(1)
	defer fmt.Print(2)
	fmt.Print(3)
}

func partB() {
	for i := range 4 {
		if i == 2 {
			continue
		}
		fmt.Print(i)
	}
}

func partC() {
	for i, r := range "Go!" {
		fmt.Print(i, string(r), " ")
	}
}

func main() {
	fmt.Print("A: ")
	partA()
	fmt.Println()

	fmt.Print("B: ")
	partB()
	fmt.Println()

	fmt.Print("C: ")
	partC()
	fmt.Println()
}
