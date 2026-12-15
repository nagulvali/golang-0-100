# io fundamentals

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **io fundamentals** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[5. io fundamentals](../README.md#5-io-fundamentals)**.

## What it covers

- The core interfaces
- The `Read` contract (read this twice)
- Helpers you should use instead of raw `Read` loops
- Composing readers and writers
- `io.Pipe`: connect a writer to a reader in memory
- Writing your own Reader and Writer
- Seeking
- Closing: who closes what
- Common errors in package `io`
- Common mistakes

## Prerequisites

- [Bytes and bufio](../04.bytes-and-bufio/README.md)

## Practice

Solve the questions in [5.11 Practice](../README.md#511-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← Bytes and bufio](../04.bytes-and-bufio/README.md) | [↑ Standard library](../README.md) | [Files, os and os.Root →](../06.files-os-and-os-root/README.md)
