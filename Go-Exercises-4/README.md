# Go Exercises 4

## Structs, Methods and Pointers

This collection contains seven practical Go exercises
completed as part of the Tecso Internship Go Training
Program.

## Exercises

| No. | Exercise | Description |
| --- | --- | --- |
| 01 | Bank Account | Deposit, withdrawal and error handling |
| 02 | Fix Receiver Bug | Value and pointer receiver behavior |
| 03 | Account String | Custom String method and number formatting |
| 04 | Map Pointer | Updating struct values stored in maps |
| 05 | Audit Embedding | Struct embedding and audit metadata |
| 06 | Int Stack | Zero-value-ready LIFO stack |
| 07 | Point Methods | Value-based addition and pointer-based movement |

## Project Structure

Go-Exercises-4/
├── 01-Bank-Account/
├── 02-Fix-Receiver-Bug/
├── 03-Account-String/
├── 04-Map-Pointer/
├── 05-Audit-Embedding/
├── 06-Int-Stack/
├── 07-Point-Methods/
└── README.md
## Requirements

- Go 1.26.8 or later
- No external dependencies

## Running the Exercises

Run the following commands from the repository root.

### 01 - Bank Account

```bash
(cd Go-Exercises-4/01-Bank-Account && go run .)
```

Implements an Account struct with Deposit and Withdraw
methods. Invalid amounts and insufficient balances
are handled using errors.

Expected output:

Owner: Sara
Initial balance: 1000000
After deposit: 1500000
After withdrawal: 1250000
Error: insufficient balance
Error: invalid deposit amount
Final balance: 1250000
### 02 - Fix Receiver Bug

```bash
(cd Go-Exercises-4/02-Fix-Receiver-Bug && go run .)
```

Demonstrates why a value receiver modifies a copy
while a pointer receiver modifies the original value.

Expected output:

Initial balance: 1000
Inside DepositCopy: 1500
After DepositCopy: 1000
After Deposit: 1500
#### Staticcheck Analysis

Staticcheck was run on a reconstructed buggy version of Exercise 02 without the debug print.

```text
main.go:12:2: ineffective assignment to field Account.Balance (SA4005)
```

The value receiver modifies a copy of the account. Using a pointer receiver fixes the issue by modifying the original account.

### 03 - Account String

```bash
(cd Go-Exercises-4/03-Account-String && go run .)
```

Implements a custom String method and formats
account balances using thousands separators.

Expected output:

Sara: 1,250,000 Toman
### 04 - Map Pointer

```bash
(cd Go-Exercises-4/04-Map-Pointer && go run .)
```

Demonstrates two approaches to updating structs
stored in maps:

- Copy, modify and assign back.
- Store pointers directly in the map.

Expected output:

Solution 1
Before: {3 4}
After: {6 8}

Solution 2
Before: {3 4}
After: {6 8}
### 05 - Audit Embedding

```bash
(cd Go-Exercises-4/05-Audit-Embedding && go run .)
```

Embeds an Audit struct inside Account and Task.
Both structs reuse the Stamp method to record
creation metadata.

Example output:

Account
Owner: Sara
Balance: 1250000
Created by: Admin
Created at: <current timestamp>

Task
ID: 1
Title: Deploy
Created by: Manager
Created at: <current timestamp>
### 06 - Int Stack

```bash
(cd Go-Exercises-4/06-Int-Stack && go run .)
```

Implements a LIFO stack with Push, Pop and Len.
The zero value is usable without a constructor.
Popping an empty stack returns false without panicking.

Expected output:

Initial length: 0
Stack length: 3
Popped: 30
Popped: 20
Popped: 10
Empty pop: 0 false
Final length: 0
### 07 - Point Methods

```bash
(cd Go-Exercises-4/07-Point-Methods && go run .)
```

Demonstrates the difference between returning
a new Point and modifying an existing Point
through a pointer receiver.

Expected output:

Point P: {3 4}
Point Q: {2 5}
After Add: {5 9}
Original P: {3 4}
After Move: {13 24}
## Concepts Covered

- Structs and methods
- Value receivers
- Pointer receivers
- Error handling
- Stringer interface
- Struct embedding
- Maps and pointers
- Zero-value usability
- Stack data structure
- LIFO operations
- Mutable and immutable-style operations

## Validation

All seven exercises share a single Go module.

Run the following commands from Go-Exercises-4:

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./...
staticcheck ./...
```
## Author

Sim0nZy

Tecso Internship - Go Training Program
