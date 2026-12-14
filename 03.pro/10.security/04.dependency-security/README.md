# Dependency security

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [10.security](../README.md)

## Goal

By the end of this lesson you can understand what your modules protect you from, find vulnerabilities you actually call with `govulncheck`, and update dependencies safely.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Dependency security](../README.md#4-dependency-security)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- The threats
- `go.mod`, `go.sum` and the checksum database
- Know what you depend on
- `govulncheck`: known vulnerabilities that you actually call
- Updating dependencies safely
- Choosing dependencies
- Pinning, vendoring and reproducible builds
- The toolchain is a dependency too
- A CI pipeline for dependency security
- When a vulnerability is announced
- Common mistakes

## Prerequisites

- [Secrets handling](../03.secrets-handling/README.md)

## Practice

Solve the questions in [4.12 Practice](../README.md#412-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Secrets handling](../03.secrets-handling/README.md) | [↑ Security](../README.md) | [Key-value store with a WAL →](../../11.projects/01.key-value-store-with-wal/README.md)
