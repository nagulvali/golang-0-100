# The strings package

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [04.strings-runes-bytes](../README.md)

## Goal

By the end of this lesson you can explain **The strings package** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[3. The strings package](../README.md#3-the-strings-package)**.

- [3.1 Searching](../README.md#31-searching)
- [3.2 Splitting and joining](../README.md#32-splitting-and-joining)
- [3.3 Cutting](../README.md#33-cutting)
- [3.4 Trimming](../README.md#34-trimming)
- [3.5 Changing case and comparing](../README.md#35-changing-case-and-comparing)
- [3.6 Replacing and mapping](../README.md#36-replacing-and-mapping)
- [3.7 Building strings efficiently](../README.md#37-building-strings-efficiently)
- [3.8 Iterators](../README.md#38-iterators)
- [3.9 strings.Reader](../README.md#39-stringsreader)
- [3.10 strings package cheat sheet](../README.md#310-strings-package-cheat-sheet)

## Key points

- Every `strings` function returns a new string; none modifies its input.
- `Index*` returns byte offsets or -1; `Cut` (and `CutPrefix`, `CutSuffix`, `CutLast` in Go 1.27) is usually simpler.
- `Split("", ",")` returns `[""]`; `Fields` never returns empty strings.
- `Trim`/`TrimLeft`/`TrimRight` take a set of characters; `TrimPrefix`/`TrimSuffix` take an exact string.
- Build strings in loops with `strings.Builder`, not `+=`.
- Go 1.24 added iterators: `Lines`, `SplitSeq`, `FieldsSeq` and friends.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Runes and bytes](../02.runes-and-bytes/README.md)

## Further reading

- [package strings](https://pkg.go.dev/strings)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Runes and bytes](../02.runes-and-bytes/README.md) | [↑ Strings, runes and bytes](../README.md) | [strconv →](../04.strconv/README.md)
