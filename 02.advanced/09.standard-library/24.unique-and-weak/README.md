# unique and weak

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.24+
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **unique and weak** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[24. unique and weak](../README.md#24-unique-and-weak)**.

## What it covers

- `unique`: interning values
- A realistic interning example
- `weak`: pointers that do not keep objects alive
- `runtime.AddCleanup`: react when an object dies
- Putting them together: a cache that never leaks
- Common mistakes

## Prerequisites

- [Hashing and hash/maphash](../23.hashing-and-maphash/README.md)

## Practice

Solve the questions in [24.7 Practice](../README.md#247-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← Hashing and hash/maphash](../23.hashing-and-maphash/README.md) | [↑ Standard library](../README.md) | [Concurrent web crawler →](../../10.projects/01.concurrent-web-crawler/README.md)
