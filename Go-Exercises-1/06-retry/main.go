package main

import (
	"errors"
	"fmt"
)

func retry(times int, f func() error) error {
	if times <= 0 {
		return errors.New("invalid retry count")
	}

	var lastErr error

	for i := 0; i < times; i++ {
		lastErr = f()

		if lastErr == nil {
			return nil
		}
	}

	return lastErr
}

func main() {
	attempts := 0

	flaky := func() error {
		attempts++

		fmt.Println("Attempt:", attempts)

		if attempts <= 2 {
			return errors.New("connection failed")
		}

		return nil
	}

	err := retry(5, flaky)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Success!")
	}
}
