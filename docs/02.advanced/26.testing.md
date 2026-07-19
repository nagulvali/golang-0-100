# Testing in Go

## Introduction

Testing is the discipline of proving that software behaves correctly, reliably, and safely. In Go, testing is not an afterthought; it is a first-class part of the language and ecosystem. The standard library includes a powerful testing framework, and Go teams commonly rely on tests to build confidence, prevent regressions, and enable rapid change.

This guide covers the full testing journey in Go: unit tests, table-driven tests, subtests, helpers, integration tests, examples, fuzzing, test organization, and the mindset behind quality engineering.

## Why this topic matters

Testing matters because software without tests becomes fragile. Good tests help you:

- verify correctness
- catch regressions early
- document intended behavior
- support refactoring safely
- improve maintainability

In professional Go development, tests are a core part of delivery, not a bonus feature.

## Learning objectives

By the end of this topic, you should be able to:

- understand the purpose of different test levels
- write unit tests using the standard `testing` package
- structure tests clearly with helpers and table-driven cases
- use subtests and parallel tests appropriately
- create example tests and fuzz tests
- design tests that are reliable, readable, and maintainable

## Prerequisites

Before learning testing deeply, make sure you are comfortable with:

- basic Go syntax and functions
- packages and modules
- control flow and error handling
- functions that return values and errors

## What is testing?

Testing is the process of checking whether a program behaves as intended under defined conditions. The goal is not merely to make code run; the goal is to make it run correctly, predictably, and safely over time.

There are several kinds of tests:

- unit tests: verify a small piece of behavior
- integration tests: verify interaction between components
- end-to-end tests: verify a complete flow through the system
- regression tests: protect against known bugs
- performance tests: assess speed and memory usage

## The Go testing model

Go has a built-in testing framework in the `testing` package. A test file usually ends with `_test.go` and contains functions named `TestXxx`.

```go
package mathutil

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Fatalf("Add(2, 3) = %d, want %d", got, want)
	}
}
```

The `testing.T` type provides methods such as:

- `t.Errorf` for reporting failures
- `t.Fatalf` for fatal failures
- `t.Helper` to mark helper functions
- `t.Run` for subtests
- `t.Parallel` for parallel execution

## Writing your first test

A simple test should focus on one behavior and use clear expectations.

```go
func TestIsEven(t *testing.T) {
	if !IsEven(4) {
		t.Fatal("expected 4 to be even")
	}
}
```

## Table-driven tests

Table-driven tests are one of the most idiomatic patterns in Go. They let you test many cases with one function.

```go
func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{name: "positive", a: 2, b: 3, want: 5},
		{name: "negative", a: -2, b: 1, want: -1},
		{name: "zero", a: 0, b: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Add(tt.a, tt.b); got != tt.want {
				t.Fatalf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
```

This pattern makes tests readable and easy to extend.

## Subtests

Subtests let you organize related cases and report them clearly.

```go
func TestPasswordValidation(t *testing.T) {
	t.Run("short password", func(t *testing.T) {
		if ValidatePassword("abc") {
			t.Fatal("expected invalid password")
		}
	})

	t.Run("strong password", func(t *testing.T) {
		if !ValidatePassword("Abc123!@#") {
			t.Fatal("expected valid password")
		}
	})
}
```

## Test helpers

Helpers reduce duplication and keep tests focused.

```go
func assertEqual(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
```

Use `t.Helper` so the test framework reports the correct call site.

## Error handling in tests

Tests should verify both success and failure behavior.

```go
func TestReadConfig(t *testing.T) {
	_, err := ReadConfig("missing.json")
	if err == nil {
		t.Fatal("expected an error")
	}
}
```

When testing functions that return errors, check both the error and the value.

## Testing boundaries

Good tests make boundaries explicit:

- test public behavior, not implementation details
- avoid over-mocking
- keep tests independent
- prefer deterministic inputs

## Integration tests

Integration tests check how multiple components work together. They are slower and more complex, but they test real behavior.

Common examples:

- database interaction
- HTTP handlers
- message queue consumers
- full API flows

## Examples as documentation

Go also supports example tests. They are executable examples that can be shown in documentation.

```go
func ExampleAdd() {
	fmt.Println(Add(2, 3))
	// Output: 5
}
```

Example tests are valuable because they act as living documentation.

## Fuzz testing

Fuzzing automatically generates inputs to discover crashing or unexpected behavior.

```go
func FuzzParseInt(f *testing.F) {
	for _, seed := range []string{"0", "1", "42", "-1"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		_, _ = strconv.Atoi(s)
	})
}
```

Fuzzing is especially useful for parsers, serializers, and input-handling code.

## Test organization

A common structure is:

- `*_test.go` files beside the code under test
- one file per package or concern
- separate tests for edge cases and integration scenarios

## Running tests

Use the `go test` command:

```bash
go test ./...
```

Useful flags:

- `-run` to run matching tests
- `-v` for verbose output
- `-count=1` to disable caching
- `-race` to detect data races

## Testing philosophy

A strong testing mindset includes:

- writing tests before or alongside implementation
- keeping tests small and focused
- avoiding brittle assertions
- testing real behavior, not private internals
- improving tests whenever requirements change

## Common mistakes

- writing tests that depend on each other
- testing implementation details rather than behavior
- using random or time-dependent data without control
- creating overly large test functions
- ignoring edge cases and error paths

## Best practices

- test one behavior at a time
- use descriptive test names
- prefer table-driven tests for similar cases
- keep tests deterministic
- use helpers and subtests to improve readability
- separate fast unit tests from slower integration tests

## Practical exercises

Try these exercises:

1. write tests for a function that validates email input
2. convert a long test into a table-driven test
3. add subtests for several edge cases
4. create an example test for a public function
5. add a fuzz test for a parser or formatter

## Recommended learning order

1. learn the basics of `testing.T`
2. write simple unit tests
3. move to table-driven tests and subtests
4. add helper functions and error-case coverage
5. explore examples, fuzzing, and integration tests

## Related topics

- benchmarking
- profiling
- race conditions
- interfaces
- error handling

## Real-world relevance

Testing is central to:

- backend services
- CLI tools
- libraries and APIs
- distributed systems
- critical business workflows

## Summary

Testing is one of the most important practices in serious Go development. The standard library provides a simple but powerful model, and the idiomatic patterns in Go encourage tests that are readable, maintainable, and effective. Mastering testing gives you confidence to build and evolve software safely.

The key ideas to remember are:

- tests should verify behavior clearly
- table-driven tests are highly idiomatic
- subtests and helpers improve organization
- examples and fuzzing expand the value of tests
- good tests improve confidence and reduce risk

Testing is not just about catching bugs; it is about building trust in your software.
