package main

import "fmt"

type IntStack struct {
	items []int
}

func (s *IntStack) Push(v int) {
	s.items = append(s.items, v)
}

func (s *IntStack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}

	last := len(s.items) - 1
	value := s.items[last]
	s.items = s.items[:last]

	return value, true
}

func (s *IntStack) Len() int {
	return len(s.items)
}

func main() {
	var s IntStack

	fmt.Println("Initial length:", s.Len())

	s.Push(10)
	s.Push(20)
	s.Push(30)

	fmt.Println("Stack length:", s.Len())

	for s.Len() > 0 {
		value, ok := s.Pop()

		if ok {
			fmt.Println("Popped:", value)
		}
	}

	value, ok := s.Pop()

	fmt.Println("Empty pop:", value, ok)
	fmt.Println("Final length:", s.Len())
}
