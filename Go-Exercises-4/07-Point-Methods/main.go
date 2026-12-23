package main

import "fmt"

type Point struct {
	X int
	Y int
}

// Returns a new point.
func (p Point) Add(q Point) Point {
	return Point{
		X: p.X + q.X,
		Y: p.Y + q.Y,
	}
}

// Modifies the original point.
func (p *Point) Move(dx, dy int) {
	p.X += dx
	p.Y += dy
}

func main() {
	p := Point{X: 3, Y: 4}
	q := Point{X: 2, Y: 5}

	fmt.Println("Point P:", p)
	fmt.Println("Point Q:", q)

	result := p.Add(q)

	fmt.Println("After Add:", result)
	fmt.Println("Original P:", p)

	p.Move(10, 20)

	fmt.Println("After Move:", p)
}
