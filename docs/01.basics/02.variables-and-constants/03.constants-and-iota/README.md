# Constants and iota

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [02.variables-and-constants](../README.md)

## Goal

By the end of this lesson you can explain **Constants and iota** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[3. Constants and iota](../README.md#3-constants-and-iota)**.

- [3.1 Declaring constants](../README.md#31-declaring-constants)
- [3.2 What can be a constant](../README.md#32-what-can-be-a-constant)
- [3.3 Typed and untyped constants](../README.md#33-typed-and-untyped-constants)
- [3.4 Constants are exact and huge](../README.md#34-constants-are-exact-and-huge)
- [3.5 iota: Go's enum counter](../README.md#35-iota-gos-enum-counter)
- [3.6 iota patterns](../README.md#36-iota-patterns)
- [3.7 Enums with a String method](../README.md#37-enums-with-a-string-method)

## Key points

- Constants are compile-time values of basic kinds only: bool, rune, integer, float, complex, string.
- Untyped constants are exact, can be enormous, and adapt to the type the context needs.
- Typed constants follow strict type rules; constant overflow is a compile error.
- `iota` counts lines (ConstSpecs) from 0 in each `const` block; blank names still count.
- Implicit repetition copies the expression above, which makes `iota` enums, bit flags and size tables short.
- Enums are a named type + constants + a `String()` method, and they are open: handle unknown values.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Zero values](../02.zero-values/README.md)

## Further reading

- [Go spec: Constants](https://go.dev/ref/spec#Constants)
- [Go spec: Iota](https://go.dev/ref/spec#Iota)
- [The Go Blog: Constants](https://go.dev/blog/constants)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Zero values](../02.zero-values/README.md) | [↑ Variables and constants](../README.md) | [Shadowing →](../04.shadowing/README.md)
