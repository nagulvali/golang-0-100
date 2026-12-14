# Unicode and UTF-8

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **Unicode and UTF-8** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[3. Unicode and UTF-8](../README.md#3-unicode-and-utf-8)**.

## What it covers

- The mental model in one picture
- `unicode/utf8`: encoding and decoding by hand
- Invalid UTF-8 and `utf8.RuneError`
- Working at rune boundaries: truncating and reversing safely
- The `unicode` package: classifying runes
- Case mapping and case folding
- Unicode tables, versions and categories
- Beyond runes: graphemes, normalization and width
- UTF-16 (`unicode/utf16`)
- Common mistakes

## Prerequisites

- [strings: Builder, Cut and CutLast](../02.strings-builder-cut-cutlast/README.md)

## Practice

Solve the questions in [3.11 Practice](../README.md#311-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← strings: Builder, Cut and CutLast](../02.strings-builder-cut-cutlast/README.md) | [↑ Standard library](../README.md) | [Bytes and bufio →](../04.bytes-and-bufio/README.md)
