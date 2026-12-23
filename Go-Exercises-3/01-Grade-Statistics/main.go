package main

import (
	"fmt"
	"slices"
)

func main() {
	grades := []float64{17, 12.5, 19, 8, 15.5, 20, 11}
	sum := 0.0

	for _, grade := range grades {
		sum += grade
	}

	average := sum / float64(len(grades))
	lowest := slices.Min(grades)
	highest := slices.Max(grades)
	aboveAverage := []float64{}

	for _, grade := range grades {
		if grade > average {
			aboveAverage = append(aboveAverage, grade)
		}
	}

	fmt.Printf("Average: %.2f\n", average)
	fmt.Println("Minimum:", lowest)
	fmt.Println("Maximum:", highest)
	fmt.Println("Above average:", aboveAverage)
}
