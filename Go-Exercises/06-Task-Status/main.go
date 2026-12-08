package main

import "fmt"

type Status int

func main() {
	const (
		Todo Status = iota
		Blocked
		InProgress
		Done
	)
	task1 := Todo
	task2 := InProgress
	task3 := Done
	fmt.Printf("%d %d %d %T\n", task1, task2, task3, task1)
}
