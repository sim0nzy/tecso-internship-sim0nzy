package main

import (
	"fmt"
	"time"
)

func timer(name string) func() {
	start := time.Now()

	return func() {
		fmt.Println(name, "took", time.Since(start))
	}
}

func work() {
	defer timer("Work")()

	fmt.Println("Work started")

	time.Sleep(2 * time.Second)

	fmt.Println("Work finished")
}

func main() {
	work()
}
