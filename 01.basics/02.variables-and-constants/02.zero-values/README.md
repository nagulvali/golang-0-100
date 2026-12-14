# Zero values

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [02.variables-and-constants](../README.md)

## Goal

By the end of this lesson you can explain **Zero values** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[2. Zero values](../README.md#2-zero-values)**.

- [2.1 The zero value of every type](../README.md#21-the-zero-value-of-every-type)
- [2.2 Which nil values are safe to use](../README.md#22-which-nil-values-are-safe-to-use)
- [2.3 Making the zero value useful](../README.md#23-making-the-zero-value-useful)
- [2.4 Zero value or "not set"?](../README.md#24-zero-value-or-not-set)

## Key points

- Every variable starts at its type's zero value: `0`, `false`, `""`, `nil`, or a struct/array of zero values.
- Nil slices can be read and appended to; nil maps can be read but writing panics.
- Dereferencing a nil pointer or calling a nil func panics; nil channels block forever.
- A nil slice and an empty slice both print as `[]`; compare with `nil` to tell them apart.
- Design types so the zero value is ready to use, like `sync.Mutex` and `strings.Builder`.
- To tell "not set" from zero, use comma-ok, pointers, or an explicit flag.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Variables](../01.variables/README.md)

## Further reading

- [Go spec: The zero value](https://go.dev/ref/spec#The_zero_value)
- [Effective Go: Allocation with new](https://go.dev/doc/effective_go#allocation_new)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Variables](../01.variables/README.md) | [↑ Variables and constants](../README.md) | [Constants and iota →](../03.constants-and-iota/README.md)
