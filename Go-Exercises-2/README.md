# Go Exercises 2 - Loops and Numerical Operations

## Overview

This directory contains five practical Go exercises
focused on loops, conditional statements, arithmetic
operations, and basic numerical algorithms.

## Requirements

- Go installed
- Linux, macOS, or Windows
- No external dependencies

## Exercises

| No. | Exercise | Description |
| --- | --- | --- |
| 01 | Sum of Numbers | Calculate the sum of integers from 1 to 100 |
| 02 | Even and Odd Numbers | Separate even and odd integers |
| 03 | Count Positive, Negative and Zero | Classify and count integers |
| 04 | Prime Number Check | Determine whether an integer is prime |
| 05 | Reverse a Number | Reverse the digits of a positive integer |

## Exercise 01 - Sum of Numbers

Calculates the sum of all integers from 1 to 100
using a for loop and an accumulator.

### Expected Result

5050
## Exercise 02 - Even and Odd Numbers

Uses the modulo operator and conditional statements
to separate even and odd numbers from 1 to 100.

### Expected Result

Even: 2, 4, 6, ..., 100
Odd: 1, 3, 5, ..., 99
## Exercise 03 - Count Positive, Negative and Zero

Iterates through integers from -10 to 10 and
counts positive numbers, negative numbers, and zero.

### Expected Result

Positive: 10
Negative: 10
Zero: 1
## Exercise 04 - Prime Number Check

Accepts an integer and checks whether it is prime
using divisibility, conditional statements, and
a for loop.

Numbers less than or equal to 1 are not prime.

### Example Results

| Input | Result |
| --- | --- |
| 7 | Prime |
| 12 | Not prime |
| 1 | Not prime |
| 2 | Prime |

## Exercise 05 - Reverse a Number

Accepts a positive integer and reverses its digits
using modulo and integer division.

### Example Results

| Input | Reversed |
| --- | --- |
| 12345 | 54321 |
| 987 | 789 |
| 120 | 21 |
| 5 | 5 |

Leading zeros in the reversed integer are discarded.

## Running the Exercises

Navigate to the desired exercise directory and run:

go run main.go
## Building the Programs

From the desired exercise directory:

go build main.go
## Code Quality and Validation

The following commands can be executed inside
each exercise directory:

go fmt main.go
go vet main.go
go build main.go
go test main.go
## Learning Outcomes

- Using for loops
- Working with conditional statements
- Understanding arithmetic operators
- Using modulo and integer division
- Implementing numerical algorithms
- Reading user input
- Using counters and accumulators
- Controlling loops with break

## Notes

- Each exercise is an independent Go program.
- Only the Go standard library is required.
- Example results describe the expected behavior.
- Programs should be executed independently.

## Author

Sim0nZy

Tecso Internship - Go Training Program
