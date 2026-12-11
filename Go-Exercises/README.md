# Go Fundamentals Exercises

Seven beginner-level Go exercises completed during my internship at Tecso.

## Exercises

| Exercise | Description |
|---|---|
| 01 - Introduction | Variables and formatted output |
| 02 - Zero Value | Default values and nil |
| 03 - Predict Output | Arithmetic, UTF-8, overflow and rounding |
| 04 - Temperature Converter | Command-line arguments and error handling |
| 05 - Cross Compilation | Building for Linux, Windows and macOS |
| 06 - Task Status | Custom types, constants and iota |
| 07 - Task Table | Formatted output and column alignment |

## Requirements

- Go 1.26.8
- Terminal

## Running the Exercises

Each exercise is an independent Go module.

Enter the exercise directory and run:

`bash
go run .
```

For the temperature converter:

`bash
cd 04-Temperature-Converter
go run . 36.6
```

Expected output:

36.6°C = 97.9°F
## Exercise 05 - Cross Compilation

From the Go-Exercises directory:

`bash
cd 05-Cross-Compilation
```

### Linux AMD64

`bash
GOOS=linux GOARCH=amd64 go build -o temp
```

### Windows AMD64

`bash
GOOS=windows GOARCH=amd64 go build -o temp.exe
```

### macOS Apple Silicon

`bash
GOOS=darwin GOARCH=arm64 go build -o temp-mac
```

### Verify Executables

`bash
file temp temp.exe temp-mac
ls -lh temp temp.exe temp-mac
```

### Run on Linux

`bash
./temp 36.6
```

Windows and macOS binaries were verified using the file command but were not executed on their target operating systems.

## Validation

`bash
go fmt ./...
go vet ./...
go build ./...
```

Run these commands inside each exercise directory.

## Learning Objectives

- Variables and constants
- Data types and type conversion
- Zero values
- Error handling
- Formatted output
- Cross-platform compilation
