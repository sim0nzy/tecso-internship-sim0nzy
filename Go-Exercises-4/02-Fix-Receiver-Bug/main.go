package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

// Incorrect: modifies a copy.
func (a Account) DepositCopy(x int) {
	a.Balance += x
	fmt.Println("Inside DepositCopy:", a.Balance)
}

// Correct: modifies the original.
func (a *Account) Deposit(x int) {
	a.Balance += x
}

func main() {
	acc := Account{
		Owner:   "Sara",
		Balance: 1000,
	}

	fmt.Println("Initial balance:", acc.Balance)

	acc.DepositCopy(500)
	fmt.Println("After DepositCopy:", acc.Balance)

	acc.Deposit(500)
	fmt.Println("After Deposit:", acc.Balance)
}
