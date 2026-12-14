# Anti-patterns

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [09.idiomatic-go](../README.md)

## Goal

By the end of this lesson you can recognise the patterns that make Go code harder to read, test and change, and replace them with idiomatic designs.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[7. Anti-patterns](../README.md#7-anti-patterns)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Overview
- Interface pollution
- Getters and setters for everything
- Grab-bag packages
- `init()` and global state
- Panicking instead of returning errors
- Ignoring errors
- Bad wrapping
- Logging and returning the same error
- Fire-and-forget goroutines
- Context misuse
- Typed nil pointer returned as an `error`
- Unnecessary pointers
- `defer` inside a loop
- String concatenation in a loop
- `time.Sleep` for synchronisation
- Embedding to "inherit"
- `map[string]any` instead of structs
- Boolean parameters
- Deep nesting and `else` after `return`
- Premature abstraction
- Surprising slice sharing
- Comparing errors with `==` or by text
- Copying locks
- How to find anti-patterns in a codebase

## Prerequisites

- [API design and versioning](../06.api-design-and-versioning/README.md)

## Practice

Solve the questions in [7.26 Practice](../README.md#726-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← API design and versioning](../06.api-design-and-versioning/README.md) | [↑ Idiomatic Go](../README.md) | [Secure coding →](../../10.security/01.secure-coding/README.md)
