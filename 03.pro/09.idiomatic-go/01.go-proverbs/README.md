# Go proverbs

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [09.idiomatic-go](../README.md)

## Goal

By the end of this lesson you can turn the Go proverbs into concrete habits: share by communicating, useful zero values, small interfaces, errors as values, and when not to panic.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Go proverbs](../README.md#1-go-proverbs)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Share memory by communicating
- Concurrency is not parallelism
- Channels orchestrate; mutexes serialize
- The bigger the interface, the weaker the abstraction
- Make the zero value useful
- `interface{}` says nothing
- Gofmt's style is no one's favorite, yet gofmt is everyone's favorite
- A little copying is better than a little dependency
- Syscall and cgo must always be guarded with build tags
- Cgo is not Go
- With the unsafe package there are no guarantees
- Clear is better than clever
- Reflection is never clear
- Errors are values
- Don't just check errors, handle them gracefully
- Design the architecture, name the components, document the details
- Documentation is for users
- Don't panic
- More sayings you will hear in reviews
- Common mistakes

## Prerequisites

- [Makefiles and task runners](../../08.tooling/08.makefiles-and-task-runners/README.md)

## Practice

Solve the questions in [1.21 Practice](../README.md#121-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Makefiles and task runners](../../08.tooling/08.makefiles-and-task-runners/README.md) | [↑ Idiomatic Go](../README.md) | [Naming →](../02.naming/README.md)
