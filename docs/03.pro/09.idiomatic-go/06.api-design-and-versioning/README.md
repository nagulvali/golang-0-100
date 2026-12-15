# API design and versioning

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [09.idiomatic-go](../README.md)

## Goal

By the end of this lesson you can design APIs that are hard to misuse and evolve them without breaking callers, including semantic import versioning.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[6. API design and versioning](../README.md#6-api-design-and-versioning)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Principles
- Accept interfaces, return concrete types
- Configuration: three patterns
- Design types whose misuse does not compile
- Errors are part of the API
- Slices, maps and ownership
- Concurrency in APIs
- Generic APIs
- What is a breaking change?
- Growing without breaking
- Deprecating and moving callers forward
- Versioning: semantic import versioning
- Checking compatibility with tools
- API design checklist

## Prerequisites

- [Writing documentation](../05.writing-documentation/README.md)

## Practice

Solve the questions in [6.15 Practice](../README.md#615-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Writing documentation](../05.writing-documentation/README.md) | [↑ Idiomatic Go](../README.md) | [Anti-patterns →](../07.anti-patterns/README.md)
