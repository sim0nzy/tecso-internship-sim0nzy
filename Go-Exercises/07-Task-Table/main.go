package main

import "fmt"

func main() {
	fmt.Printf("%-4s%-20s%8s\n", "ID", "Title", "Progress")
	fmt.Printf("%-4d%-20s%7.1f%%\n", 1, "Write README", 100.0)
	fmt.Printf("%-4d%-20s%7.1f%%\n", 2, "Add tests", 37.5)
	fmt.Printf("%-4d%-20s%7.1f%%\n", 12, "Deploy to staging", 0.0)
}
