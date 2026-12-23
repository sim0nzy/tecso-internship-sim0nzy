package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Account struct {
	Owner   string
	Balance int
}

func formatBalance(amount int) string {
	s := strconv.Itoa(amount)
	sign := ""

	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}

	result := ""

	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += ","
		}

		result += string(s[i])
	}

	return sign + result
}

func (a Account) String() string {
	return fmt.Sprintf(
		"%s: %s Toman",
		a.Owner,
		formatBalance(a.Balance),
	)
}

func main() {
	acc := Account{
		Owner:   "Sara",
		Balance: 1250000,
	}

	fmt.Println(acc)
}
