package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: temp <celsius>")
		os.Exit(2)
	}

	c, err := strconv.ParseFloat(os.Args[1], 64)

	if err != nil {
		fmt.Fprintf(os.Stderr, "%q is not a number\n", os.Args[1])
		os.Exit(1)
	}

	f := c*9/5 + 32

	fmt.Printf("%.1f°C = %.1f°F\n", c, f)
}
