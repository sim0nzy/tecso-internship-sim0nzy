# Go Exercises 1 - Control Flow and Functions

## Overview

This directory contains eight practical exercises from
Session 06 of the Tecso Internship Go training program.

The exercises focus on control flow, functions, error
handling, closures, higher-order functions, and defer.

## Requirements

- Go 1.22 or later
- Linux, macOS, or Windows
- No external dependencies

## Exercises

| No. | Exercise | Description |
| --- | --- | --- |
| 01 | [FizzBuzz](01-fizzbuzz/) | Loops and expressionless switch |
| 02 | [Predict Output](02-predict-output/) | Defer, continue, and range |
| 03 | [Safe Division](03-safe-division/) | Multiple return values and error handling |
| 04 | [Filter](04-filter/) | Higher-order functions and slice filtering |
| 05 | [Resettable Counter](05-resettable-counter/) | Closures and shared state |
| 06 | [Retry](06-retry/) | Retry logic and error propagation |
| 07 | [Timer](07-timer/) | Execution time measurement using defer |
| 08 | [Logging Wrapper](08-logging-wrapper/) | Function wrapping and logging |

## Exercise 01 - FizzBuzz

Prints numbers from 1 to 15 using an expressionless
switch statement.

### Run

cd Go-Exercises-1/01-fizzbuzz
go run .
### Expected Output

1 2 Fizz 4 Buzz Fizz 7 8 Fizz Buzz 11 Fizz 13 14 FizzBuzz
## Exercise 02 - Predict Output

Demonstrates deferred execution, loop control,
and string iteration.

### Run

cd Go-Exercises-1/02-predict-output
go run .
### Expected Output

A: 321
B: 013
C: 0G 1o 2!
### Explanation

- Deferred functions execute in reverse order.
- Continue skips the current loop iteration.
- Range over a string returns byte indices and runes.

## Exercise 03 - Safe Division

Returns the quotient, remainder, and an error.
Division by zero is handled explicitly.

### Run

cd Go-Exercises-1/03-safe-division
go run .
### Expected Output

Division: 10 / 3
Result: 3
Remainder: 1

Division: 10 / 5
Result: 2
Remainder: 0

Error: division by zero
## Exercise 04 - Filter

Accepts a slice and a predicate function.
Returns elements that satisfy the given condition.

### Run

cd Go-Exercises-1/04-filter
go run .
### Expected Output

Original: [3 8 12 15 4 21 10]
Even numbers: [8 12 4 10]
Greater than 10: [12 15 21]
Empty result: []
## Exercise 05 - Resettable Counter

Returns two closures that share the same counter.
One increments the counter and the other resets it.

### Run

cd Go-Exercises-1/05-resettable-counter
go run .
### Expected Output

1
2
3
Counter reset
1
2
Counter reset
1
## Exercise 06 - Retry

Retries an operation until it succeeds or reaches
the maximum number of attempts.

Returns the last error if all attempts fail.
Invalid retry counts are rejected.

### Run

cd Go-Exercises-1/06-retry
go run .
### Expected Output

Attempt: 1
Attempt: 2
Attempt: 3
Success!
## Exercise 07 - Timer

Uses a closure and defer to measure the execution
time of a function.

### Run

cd Go-Exercises-1/07-timer
go run .
### Example Output

Work started
Work finished
Work took 2.001s
The measured duration may vary between executions.

## Exercise 08 - Logging Wrapper

Wraps a function to log its input and output
without changing its original behavior.

### Run

cd Go-Exercises-1/08-logging-wrapper
go run .
### Expected Output

inc input: 3
inc output: 4
square input: 4
square output: 16
Final result: 16
## Code Quality and Validation

The following commands can be executed independently
inside each exercise directory:

go fmt ./...
go vet ./...
go build ./...
go test ./...
Optional static analysis:

staticcheck ./...
## Learning Outcomes
- Using switch and loop statements
- Understanding deferred execution
- Handling errors explicitly
- Returning multiple values from functions
- Passing functions as arguments
- Returning functions from functions
- Managing shared state using closures
- Implementing retry mechanisms
- Measuring execution time
- Implementing reusable function wrappers

## Notes

- Each exercise is an independent Go program.
- All run commands assume the repository root
  as the starting directory.
- Expected outputs are based on the implementations.
- Execution times may vary depending on the system.

## Author

Sim0nZy

Tecso Internship - Go Training Program
