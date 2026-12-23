package main

import "fmt"

type Rect struct {
	W float64
	H float64
}

func (r *Rect) Scale(f float64) {
	r.W *= f
	r.H *= f
}

func main() {
	// Solution 1: Copy and assign back.
	rects := map[string]Rect{
		"a": {W: 3, H: 4},
	}

	fmt.Println("Solution 1")
	fmt.Println("Before:", rects["a"])

	r := rects["a"]
	r.Scale(2)
	rects["a"] = r

	fmt.Println("After:", rects["a"])

	// Solution 2: Store pointers.
	pointers := map[string]*Rect{
		"a": {W: 3, H: 4},
	}

	fmt.Println("\nSolution 2")
	fmt.Println("Before:", *pointers["a"])

	pointers["a"].Scale(2)

	fmt.Println("After:", *pointers["a"])
}
