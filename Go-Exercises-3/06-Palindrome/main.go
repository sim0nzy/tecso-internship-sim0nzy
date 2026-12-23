package main

import (
	"fmt"
	"strings"
)

func isPalindrome(s string) bool {
	s = strings.ReplaceAll(s, " ", "")
	chars := []rune(s)

	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		if chars[i] != chars[j] {
			return false
		}
	}

	return true
}

func main() {
	words := []string{"شاه هاش", "گرگ", "سلام", "level", "go"}

	for _, word := range words {
		fmt.Println(word, ":", isPalindrome(word))
	}
}
