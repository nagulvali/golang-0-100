# Runes and bytes

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [04.strings-runes-bytes](../README.md)

## Goal

By the end of this lesson you can explain **Runes and bytes** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[2. Runes and bytes](../README.md#2-runes-and-bytes)**.

- [2.1 byte and rune](../README.md#21-byte-and-rune)
- [2.2 Rune literals and escapes](../README.md#22-rune-literals-and-escapes)
- [2.3 Converting between string, []byte and []rune](../README.md#23-converting-between-string-byte-and-rune)
- [2.4 The unicode/utf8 package](../README.md#24-the-unicodeutf8-package)
- [2.5 The unicode package](../README.md#25-the-unicode-package)
- [2.6 Modifying text](../README.md#26-modifying-text)
- [2.7 Printing bytes and runes](../README.md#27-printing-bytes-and-runes)
- [2.8 The bytes package](../README.md#28-the-bytes-package)

## Key points

- `byte` is an alias of `uint8`, `rune` is an alias of `int32`; both are numbers.
- Rune literals use single quotes: `'a'`, `'\n'`, `'\u00e9'`, `'世'`.
- `[]byte(s)`, `[]rune(s)`, `string(b)` and `string(rs)` copy data.
- `unicode/utf8` counts, validates, encodes and decodes; `unicode` classifies runes.
- Reverse or edit text via `[]rune`, never by bytes.
- `bytes` mirrors `strings` for `[]byte` data.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Strings and UTF-8](../01.strings-and-utf8/README.md)

## Further reading

- [package unicode/utf8](https://pkg.go.dev/unicode/utf8)
- [package unicode](https://pkg.go.dev/unicode)
- [package bytes](https://pkg.go.dev/bytes)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Strings and UTF-8](../01.strings-and-utf8/README.md) | [↑ Strings, runes and bytes](../README.md) | [The strings package →](../03.strings-package/README.md)
