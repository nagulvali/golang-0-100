# Type conversion

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [03.basic-types](../README.md)

## Goal

By the end of this lesson you can explain **Type conversion** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[5. Type conversion](../README.md#5-type-conversion)**.

- [5.1 Conversions are always explicit](../README.md#51-conversions-are-always-explicit)
- [5.2 Integer to integer](../README.md#52-integer-to-integer)
- [5.3 Float to integer and back](../README.md#53-float-to-integer-and-back)
- [5.4 Numbers and strings](../README.md#54-numbers-and-strings)
- [5.5 Named types and conversion](../README.md#55-named-types-and-conversion)
- [5.6 Constants and conversion](../README.md#56-constants-and-conversion)
- [5.7 Conversion quick reference](../README.md#57-conversion-quick-reference)

## Key points

- Every conversion is explicit `T(x)`, even from `int32` to `int64`.
- Integer conversions keep the low bits and never fail.
- Float to integer truncates toward zero; out-of-range results are implementation-dependent.
- `string(65)` is `"A"`; use `strconv.Itoa` for digits.
- Named types convert to and from their underlying type, but never assign implicitly.
- Constant conversions must be exact and in range, or the code does not compile.

## Practice

- Check the [Common mistakes](../README.md#6-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#8-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Operators and precedence](../04.operators-and-precedence/README.md)

## Further reading

- [Go spec: Conversions](https://go.dev/ref/spec#Conversions)
- [package strconv](https://pkg.go.dev/strconv)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Operators and precedence](../04.operators-and-precedence/README.md) | [↑ Basic types](../README.md) | [Strings and UTF-8 →](../../04.strings-runes-bytes/01.strings-and-utf8/README.md)
