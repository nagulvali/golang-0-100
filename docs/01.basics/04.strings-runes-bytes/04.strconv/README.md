# strconv

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [04.strings-runes-bytes](../README.md)

## Goal

By the end of this lesson you can explain **strconv** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[4. strconv](../README.md#4-strconv)**.

- [4.1 Itoa and Atoi](../README.md#41-itoa-and-atoi)
- [4.2 ParseInt and ParseUint](../README.md#42-parseint-and-parseuint)
- [4.3 ParseFloat and ParseBool](../README.md#43-parsefloat-and-parsebool)
- [4.4 Handling errors](../README.md#44-handling-errors)
- [4.5 Formatting numbers](../README.md#45-formatting-numbers)
- [4.6 Quoting](../README.md#46-quoting)
- [4.7 Append functions](../README.md#47-append-functions)
- [4.8 strconv or fmt?](../README.md#48-strconv-or-fmt)

## Key points

- `Itoa` and `Atoi` convert `int` to and from decimal strings.
- `ParseInt(s, base, bitSize)` and `ParseUint` give full control; base 0 detects `0x`, `0o`, `0b` prefixes.
- `ParseFloat` accepts `inf`, `nan`, hex floats, but not `"1,5"`.
- Errors are `*strconv.NumError` wrapping `ErrSyntax` or `ErrRange`; check them with `errors.Is`.
- `FormatInt`, `FormatFloat` and the `Append*` functions format without `fmt`.
- `Quote` and `Unquote` convert between strings and Go string literals.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [The strings package](../03.strings-package/README.md)

## Further reading

- [package strconv](https://pkg.go.dev/strconv)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← The strings package](../03.strings-package/README.md) | [↑ Strings, runes and bytes](../README.md) | [Printing with fmt →](../../05.input-and-output/01.printing-with-fmt/README.md)
