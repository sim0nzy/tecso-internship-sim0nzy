package main

import "fmt"

func dedupe(items []string) []string {
	seen := map[string]bool{}
	result := []string{}

	for _, item := range items {
		if !seen[item] {
			result = append(result, item)
			seen[item] = true
		}
	}

	return result
}

func main() {
	items := []string{"go", "rust", "go", "python", "rust", "go"}

	fmt.Println(dedupe(items))
}
