package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	text := "سلام بر سارا و علی"
	counts := map[rune]int{}

	for _, char := range text {
		if char != ' ' {
			counts[char]++
		}
	}

	chars := slices.Collect(maps.Keys(counts))

	slices.SortFunc(chars, func(a, b rune) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})

	for _, char := range chars {
		fmt.Printf("%c: %d\n", char, counts[char])
	}
}
