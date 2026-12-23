# ZyAuth

A simple command-line authentication system written in Go
as part of the Tecso Internship program.

## Features

- User registration and login
- Automatic login after registration
- User profile display
- Manager, Admin, and User roles
- Active and inactive account verification
- Empty and duplicate username validation
- Password confirmation
- Invalid input handling
- Graceful EOF handling
- Logout and exit functionality

## Requirements

- Go
- Terminal

## How to Run

From the repository root:

```bash
cd ZyAuth
go run .
```

## Demo Accounts

All predefined accounts use fictional data for testing.

| Username | Role | Status |
| --- | --- | --- |
| manager | Manager | Active |
| admin1 | Admin | Active |
| admin2 | Admin | Active |
| user | User | Inactive |

## Code Quality

```bash
gofmt -w main.go
go vet ./...
go build ./...
```

## Limitations

- Account data is stored in memory.
- Only one newly registered account can be stored at a time.
- Registered data is lost when the program exits.
- Passwords are stored and compared as plain text.
- Roles are informational only.
- This project is not intended for production use.

## AI Assistance

AI was used to assist with debugging, input handling,
menu navigation, username validation, and documentation.

The program was manually reviewed and tested during development.

## Author

Simon (Sim0nZy)
