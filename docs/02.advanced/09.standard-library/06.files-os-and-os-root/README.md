# Files, os and os.Root

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **Files, os and os.Root** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[6. Files, os and os.Root](../README.md#6-files-os-and-osroot)**.

## What it covers

- Whole-file helpers: `os.ReadFile` and `os.WriteFile`
- Opening files: `Open`, `Create`, `OpenFile`
- Working with an `*os.File`
- File information: `Stat`, `Lstat` and `FileMode`
- Checking whether a file exists
- Directories
- Writing a file atomically
- `os.Root`: safe access inside one directory (Go 1.24+)
- Environment variables
- Process information and exiting
- Common mistakes

## Prerequisites

- [io fundamentals](../05.io-fundamentals/README.md)

## Practice

Solve the questions in [6.12 Practice](../README.md#612-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← io fundamentals](../05.io-fundamentals/README.md) | [↑ Standard library](../README.md) | [Paths and io/fs →](../07.paths-and-io-fs/README.md)
