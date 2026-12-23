package main

import (
	"fmt"
	"slices"
)

func main() {
	original := []int{1, 2, 3, 4, 5}
	part := original[1:3]

	fmt.Println("part:", part, "len", len(part), "cap", cap(part))

	part[0] = 99
	fmt.Println("after part[0] = 99:", original)

	part = append(part, 100)
	fmt.Println("after append(part, 100):", original)

	safe := make([]int, 2)
	copy(safe, original[1:3])
	safe[0] = -1
	fmt.Println("copy:", original, safe)

	clone := slices.Clone(original[1:3])
	clone = append(clone, 7)
	fmt.Println("clone:", original, clone)

	limited := original[1:3:3]
	fmt.Println("limited cap:", cap(limited))

	limited = append(limited, 555)
	fmt.Println("full slice expr:", original, limited)
}
