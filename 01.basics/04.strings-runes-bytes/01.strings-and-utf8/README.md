# Strings and UTF-8

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [04.strings-runes-bytes](../README.md)

## Goal

By the end of this lesson you can explain **Strings and UTF-8** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[1. Strings and UTF-8](../README.md#1-strings-and-utf-8)**.

- [1.1 A string is a read-only slice of bytes](../README.md#11-a-string-is-a-read-only-slice-of-bytes)
- [1.2 String literals](../README.md#12-string-literals)
- [1.3 How UTF-8 works](../README.md#13-how-utf-8-works)
- [1.4 len, indexing and slicing work on bytes](../README.md#14-len-indexing-and-slicing-work-on-bytes)
- [1.5 Looping over a string](../README.md#15-looping-over-a-string)
- [1.6 Invalid UTF-8](../README.md#16-invalid-utf-8)
- [1.7 Comparing and concatenating](../README.md#17-comparing-and-concatenating)
- [1.8 Strings share memory](../README.md#18-strings-share-memory)
- [1.9 What a rune is not: characters and normalisation](../README.md#19-what-a-rune-is-not-characters-and-normalisation)

## Key points

- A string is an immutable sequence of bytes, usually UTF-8; its zero value is `""`.
- Interpreted literals `"..."` support escapes; raw literals use backticks and do not.
- UTF-8 uses 1 to 4 bytes per code point; ASCII is 1 byte.
- `len`, `s[i]` and `s[i:j]` work in bytes; `for i, r := range s` decodes runes and yields byte offsets.
- Invalid UTF-8 decodes as `U+FFFD`; check with `utf8.ValidString`.
- Substrings share memory with the original; use `strings.Clone` to keep a small piece of a big string.
- A rune is a code point, not a user-visible character: accents, flags and emoji can be several runes.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Type conversion](../../03.basic-types/05.type-conversion/README.md)

## Further reading

- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [Go spec: String literals](https://go.dev/ref/spec#String_literals)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Type conversion](../../03.basic-types/05.type-conversion/README.md) | [↑ Strings, runes and bytes](../README.md) | [Runes and bytes →](../02.runes-and-bytes/README.md)
