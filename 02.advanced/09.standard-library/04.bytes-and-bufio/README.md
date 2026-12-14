# Bytes and bufio

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **Bytes and bufio** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[4. Bytes and bufio](../README.md#4-bytes-and-bufio)**.

## What it covers

- Package `bytes`: the strings API for `[]byte`
- `bytes.Buffer`: a growable read/write buffer
- Why `bufio` exists
- `bufio.Writer` and the `Flush` you must not forget
- `bufio.Reader`
- `bufio.Scanner`: the easy way to read lines, words or records
- Common mistakes

## Prerequisites

- [Unicode and UTF-8](../03.unicode-and-utf8/README.md)

## Practice

Solve the questions in [4.8 Practice](../README.md#48-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← Unicode and UTF-8](../03.unicode-and-utf8/README.md) | [↑ Standard library](../README.md) | [io fundamentals →](../05.io-fundamentals/README.md)
