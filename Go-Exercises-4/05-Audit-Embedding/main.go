package main

import (
	"fmt"
	"time"
)

type Audit struct {
	CreatedBy string
	CreatedAt time.Time
}

func (a *Audit) Stamp(user string, at time.Time) {
	a.CreatedBy = user
	a.CreatedAt = at
}

type Account struct {
	Audit
	Owner   string
	Balance int
}

type Task struct {
	Audit
	ID    int
	Title string
}

func main() {
	now := time.Now()

	acc := Account{
		Owner:   "Sara",
		Balance: 1250000,
	}

	task := Task{
		ID:    1,
		Title: "Deploy",
	}

	acc.Stamp("Admin", now)
	task.Stamp("Manager", now)

	fmt.Println("Account")
	fmt.Println("Owner:", acc.Owner)
	fmt.Println("Balance:", acc.Balance)
	fmt.Println("Created by:", acc.CreatedBy)
	fmt.Println("Created at:", acc.CreatedAt.Format(time.DateTime))

	fmt.Println("\nTask")
	fmt.Println("ID:", task.ID)
	fmt.Println("Title:", task.Title)
	fmt.Println("Created by:", task.CreatedBy)
	fmt.Println("Created at:", task.CreatedAt.Format(time.DateTime))
}
