# fmt in depth

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **fmt in depth** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[1. fmt in depth](../README.md#1-fmt-in-depth)**.

## What it covers

- The three families of functions
- The general verbs: `%v`, `%+v`, `%#v`, `%T`, `%%`
- Verbs for each kind of value
- Width, precision and flags
- Explicit argument indexes
- What happens when the format is wrong
- How fmt decides what to print: the interface chain
- The infinite recursion trap in `String()`
- Value vs pointer receivers and printing
- `Errorf` and `%w`
- Scanning: reading formatted input
- Performance notes
- Common mistakes

## Prerequisites

- [Publishing a module](../../08.modules-in-depth/11.publishing-a-module/README.md)

## Practice

Solve the questions in [1.14 Practice](../README.md#114-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← Publishing a module](../../08.modules-in-depth/11.publishing-a-module/README.md) | [↑ Standard library](../README.md) | [strings: Builder, Cut and CutLast →](../02.strings-builder-cut-cutlast/README.md)
