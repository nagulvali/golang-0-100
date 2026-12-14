# Project layout

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [09.idiomatic-go](../README.md)

## Goal

By the end of this lesson you can choose a layout that fits the project, from a single package to `cmd/` and `internal/`, and break import cycles.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Project layout](../README.md#4-project-layout)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- The rules that are real
- Start small: a single package
- A library
- One or more commands: `cmd/`
- `internal/` in practice
- What about `pkg/`?
- A server project
- Package by feature, not by layer
- Breaking import cycles
- Tests, fixtures and generated code
- Multiple modules in one repository
- Tool dependencies
- Decision table
- Common mistakes

## Prerequisites

- [Code review comments](../03.code-review-comments/README.md)

## Practice

Solve the questions in [4.15 Practice](../README.md#415-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Code review comments](../03.code-review-comments/README.md) | [↑ Idiomatic Go](../README.md) | [Writing documentation →](../05.writing-documentation/README.md)
