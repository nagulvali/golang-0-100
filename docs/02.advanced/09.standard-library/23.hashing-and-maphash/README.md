# Hashing and hash/maphash

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **Hashing and hash/maphash** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[23. Hashing and hash/maphash](../README.md#23-hashing-and-hashmaphash)**.

## What it covers

- The `hash` interfaces
- Checksums: CRC-32, CRC-64 and Adler-32
- FNV: a simple stable hash
- `hash/maphash`: fast, seeded hashing for in-memory structures
- `maphash.Hasher` and `ComparableHasher` (Go 1.27+)
- Choosing a hash
- Common mistakes

## Prerequisites

- [The uuid package](../22.uuid/README.md)

## Practice

Solve the questions in [23.8 Practice](../README.md#238-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← The uuid package](../22.uuid/README.md) | [↑ Standard library](../README.md) | [unique and weak →](../24.unique-and-weak/README.md)
