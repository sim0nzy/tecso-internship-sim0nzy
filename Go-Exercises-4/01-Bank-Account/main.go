package main

import (
	"errors"
	"fmt"
)

type Account struct {
	Owner   string
	Balance int
}

func (a *Account) Deposit(amount int) error {
	if amount <= 0 {
		return errors.New("invalid deposit amount")
	}

	a.Balance += amount
	return nil
}

func (a *Account) Withdraw(amount int) error {
	if amount <= 0 {
		return errors.New("invalid withdrawal amount")
	}

	if amount > a.Balance {
		return errors.New("insufficient balance")
	}

	a.Balance -= amount
	return nil
}

func main() {
	acc := Account{
		Owner:   "Sara",
		Balance: 1000000,
	}

	fmt.Println("Owner:", acc.Owner)
	fmt.Println("Initial balance:", acc.Balance)

	if err := acc.Deposit(500000); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("After deposit:", acc.Balance)

	if err := acc.Withdraw(250000); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("After withdrawal:", acc.Balance)

	if err := acc.Withdraw(2000000); err != nil {
		fmt.Println("Error:", err)
	}

	if err := acc.Deposit(-100); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("Final balance:", acc.Balance)
}
