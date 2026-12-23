# Go Exercises 3 - Slices, Maps, and Strings

## Overview

This directory contains seven practical exercises from
Session 07 of the Tecso Internship Go Training Program.

The exercises demonstrate slice manipulation, maps,
Unicode processing, string operations, sorting,
and shared backing array behavior.

## Requirements

- Go 1.23 or later
- No external dependencies
- Go standard library only

## Project Structure

Go-Exercises-3/
├── 01-Grade-Statistics/
│   └── main.go
├── 02-Predict-Output/
│   └── main.go
├── 03-Persian-Letter-Count/
│   └── main.go
├── 04-Remove-Duplicates/
│   └── main.go
├── 05-Team-Grouping/
│   └── main.go
├── 06-Palindrome/
│   └── main.go
├── 07-Fix-Slice-Bug/
│   └── main.go
└── README.md
## Exercise Summary

| No. | Exercise | Main Concepts |
| --- | --- | --- |
| 01 | Grade Statistics | Slices, loops, min, max |
| 02 | Predict Output | Length, capacity, copy, clone |
| 03 | Persian Letter Count | Maps, runes, sorting |
| 04 | Remove Duplicates | Maps, slices, append |
| 05 | Team Grouping | Maps, string parsing, sorting |
| 06 | Palindrome | Unicode, strings, two pointers |
| 07 | Fix Slice Bug | Shared arrays, capacity control |

## Exercise 01 - Grade Statistics

Calculates the average, minimum, and maximum grades.
Collects grades above the average into a new slice.

### Run

`bash
go run Go-Exercises-3/01-Grade-Statistics/main.go
```
### Expected Output

Average: 14.71
Minimum: 8
Maximum: 20
Above average: [17 19 15.5 20]
## Exercise 02 - Predict Output

Demonstrates how slices share underlying arrays
and how their length and capacity affect append.

Also demonstrates independent copies using copy
and slices.Clone, and capacity limitation using
a full slice expression.

### Run

`bash
go run Go-Exercises-3/02-Predict-Output/main.go
```
### Expected Output

part: [2 3] len 2 cap 4
after part[0] = 99: [1 99 3 4 5]
after append(part, 100): [1 99 3 100 5]
copy: [1 99 3 100 5] [-1 3]
clone: [1 99 3 100 5] [99 3 7]
limited cap: 2
full slice expr: [1 99 3 100 5] [99 3 555]
### Explanation

- Slicing does not copy the underlying array.
- Modifying a shared element affects the original.
- Append may reuse the underlying array.
- Copy and Clone create independent element storage.
- A full slice expression limits capacity.
- Appending beyond the limited capacity allocates
  a new underlying array.

## Exercise 03 - Persian Letter Count

Counts Persian Unicode characters using map[rune]int.

Spaces are excluded from the count.
Characters are sorted by descending frequency.
Equal frequencies are sorted by Unicode code point.

### Run

`bash
go run Go-Exercises-3/03-Persian-Letter-Count/main.go
```
### Input

سلام بر سارا و علی
### Expected Output

ا: 3
ر: 2
س: 2
ل: 2
ب: 1
ع: 1
م: 1
و: 1
ی: 1
## Exercise 04 - Remove Duplicates

Implements a reusable dedupe function that removes
duplicate strings while preserving their original order.

Uses map[string]bool to track previously seen elements.

### Run

`bash
go run Go-Exercises-3/04-Remove-Duplicates/main.go
```
### Input

[]string{"go", "rust", "go", "python", "rust", "go"}
### Expected Output

[go rust python]
## Exercise 05 - Team Grouping

Groups team members using map[string][]string.

Uses strings.Cut to separate names and team names.
Entries without a separator are rejected.
Team names are sorted alphabetically before printing.

### Run

`bash
go run Go-Exercises-3/05-Team-Grouping/main.go
```
### Expected Output

Invalid input: broken
Team         Members
--------------------------------
backend      sara, ali
devops       mina
frontend     reza, nima
## Exercise 06 - Palindrome

Implements a Unicode-aware palindrome checker.

The function removes ordinary spaces, converts
the input into runes, and compares characters
from both ends of the string.

The comparison is case-sensitive.

### Run

`bash
go run Go-Exercises-3/06-Palindrome/main.go
```
### Expected Output

```text
سلام : false
کرک : true
شاهراه : false
level : true
go : false
```

## Exercise 07 - Fix Slice Bug

Demonstrates unintended modification of an original
slice when appending to a shared backing array.

### Incorrect Implementation

func firstTwoBug(s []int) []int {
    return s[:2]
}
### Corrected Implementation

func firstTwo(s []int) []int {
    return s[:2:2]
}
The corrected implementation limits the returned
slice capacity to two elements.

Appending another element therefore allocates
a new underlying array.

The returned slice still shares existing elements
with the original until a new allocation occurs.

### Run

`bash
go run Go-Exercises-3/07-Fix-Slice-Bug/main.go
```
### Expected Output

Before fixing the bug:
Original: [10 20 99 40 50]
Result: [10 20 99]

After fixing the bug:
Original: [10 20 30 40 50]
Result: [10 20 99]
## Standard Library Packages

| Package | Purpose |
| --- | --- |
| fmt | Formatted output |
| slices | Statistics, cloning, and sorting |
| maps | Accessing map keys |
| strings | String parsing and manipulation |
| cmp | Comparing values during sorting |

## Build Instructions

Navigate to the desired exercise directory.

`bash
go build main.go
```
## Code Quality and Validation

The following commands can be executed independently
inside each exercise directory:

`bash
go fmt main.go
go vet main.go
go build main.go
go test main.go
```
Optional static analysis:

staticcheck main.go
The go test command checks compilation but does not
provide unit test coverage without test files.

## Learning Outcomes

- Creating and manipulating slices
- Understanding slice length and capacity
- Understanding shared backing arrays
- Creating independent slice copies
- Working with maps
- Removing duplicate elements
- Grouping and sorting data
- Processing Unicode characters
- Working with runes
- Implementing reusable functions
- Preventing unintended slice modifications

## Notes

- Each exercise is an independent Go program.
- Run commands assume the repository root.
- Only standard library packages are used.
- Map iteration order is not guaranteed.
- Sorting is used to ensure deterministic output.
- Expected outputs are based on the implementations.

## Author

Sim0nZy

Tecso Internship - Go Training Program
