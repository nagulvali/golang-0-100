# Integers and overflow

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [03.basic-types](../README.md)

## Goal

By the end of this lesson you can explain **Integers and overflow** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[1. Integers and overflow](../README.md#1-integers-and-overflow)**.

Start with [The basic types at a glance](../README.md#0-the-basic-types-at-a-glance), then:

- [1.1 Integer types and ranges](../README.md#11-integer-types-and-ranges)
- [1.2 Integer literals](../README.md#12-integer-literals)
- [1.3 Which integer type should I use?](../README.md#13-which-integer-type-should-i-use)
- [1.4 Overflow wraps around](../README.md#14-overflow-wraps-around)
- [1.5 Division and remainder](../README.md#15-division-and-remainder)
- [1.6 Unsigned pitfalls](../README.md#16-unsigned-pitfalls)
- [1.7 Detecting and avoiding overflow](../README.md#17-detecting-and-avoiding-overflow)

## Key points

- Sizes: `int8`...`int64`, `uint8`...`uint64`; `int`/`uint` are 64-bit on 64-bit platforms. `byte` = `uint8`, `rune` = `int32`.
- Literals: decimal, `0x`, `0o`, `0b`, `_` separators; a bare leading `0` means octal.
- Run-time overflow wraps silently; constant overflow is a compile error.
- `/` truncates toward zero; `%` takes the sign of the dividend; dividing by a zero variable panics.
- Unsigned `0 - 1` wraps to the max value, so use `int` by default.
- Check overflow yourself, or use `math/bits` and `math/big`.

## Practice

- Check the [Common mistakes](../README.md#6-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#8-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Shadowing](../../02.variables-and-constants/04.shadowing/README.md)

## Further reading

- [Go spec: Numeric types](https://go.dev/ref/spec#Numeric_types)
- [Go spec: Integer overflow](https://go.dev/ref/spec#Integer_overflow)
- [package math/bits](https://pkg.go.dev/math/bits)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Shadowing](../../02.variables-and-constants/04.shadowing/README.md) | [↑ Basic types](../README.md) | [Floats and complex →](../02.floats-and-complex/README.md)
