# Shadowing

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [02.variables-and-constants](../README.md)

## Goal

By the end of this lesson you can explain **Shadowing** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[4. Shadowing](../README.md#4-shadowing)**.

- [4.1 What shadowing is](../README.md#41-what-shadowing-is)
- [4.2 The classic `err` bug](../README.md#42-the-classic-err-bug)
- [4.3 Shadowing package-level variables](../README.md#43-shadowing-package-level-variables)
- [4.4 Shadowing in loops and closures](../README.md#44-shadowing-in-loops-and-closures)
- [4.5 Named results and shadowing](../README.md#45-named-results-and-shadowing)
- [4.6 Finding shadowing with tools](../README.md#46-finding-shadowing-with-tools)

## Key points

- Declaring an existing name in an inner block creates a new variable that hides the outer one.
- `:=` instead of `=` inside an `if` or loop is the classic shadowing bug, especially with `err`.
- Package variables, imported package names and builtins can all be shadowed.
- Since Go 1.22 each loop iteration has its own loop variable, so `v := v` is no longer needed.
- Bare `return` with shadowed named results is a compile error.
- Find shadowing with the `shadow` vet analyzer or your linter.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Constants and iota](../03.constants-and-iota/README.md)

## Further reading

- [Go spec: Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [Fixing for loops in Go 1.22](https://go.dev/blog/loopvar-preview)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Constants and iota](../03.constants-and-iota/README.md) | [↑ Variables and constants](../README.md) | [Integers and overflow →](../../03.basic-types/01.integers-and-overflow/README.md)
