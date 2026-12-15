package main

import "fmt"

type Status int

const (
	Todo Status = iota
	Blocked
	InProgress
	Done
)

func (s Status) String() string {
	switch s {
	case Todo:
		return "Todo"
	case Blocked:
		return "Blocked"
	case InProgress:
		return "InProgress"
	case Done:
		return "Done"
	default:
		return "Unknown"
	}
}

func main() {
	task1 := Todo
	task2 := InProgress
	task3 := Done

	fmt.Printf("%d %d %d %T\n", task1, task2, task3, task1)
	fmt.Println(task1, task2, task3)
}

// Database compatibility:
// Inserting Blocked in the middle of the iota constants
// shifts the numeric values of InProgress and Done.
// Existing database records would be interpreted incorrectly.
// To prevent this, use explicit numeric values for persistent
// statuses or migrate the existing database records.
