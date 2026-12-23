package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	items := []string{
		"sara:backend",
		"reza:frontend",
		"ali:backend",
		"mina:devops",
		"broken",
		"nima:frontend",
	}

	teams := map[string][]string{}

	for _, item := range items {
		name, team, found := strings.Cut(item, ":")

		if !found {
			fmt.Println("Invalid input:", item)
			continue
		}

		teams[team] = append(teams[team], name)
	}

	fmt.Printf("%-12s %s\n", "Team", "Members")
	fmt.Println("-----------------------------")

	for _, team := range slices.Sorted(maps.Keys(teams)) {
		fmt.Printf("%-12s %s\n", team, strings.Join(teams[team], ", "))
	}
}
