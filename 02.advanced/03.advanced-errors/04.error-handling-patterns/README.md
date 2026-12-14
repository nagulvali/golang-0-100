# Error handling patterns

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [03.advanced-errors](../README.md)

## Goal

By the end of this lesson you can explain **Error handling patterns** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Error handling patterns](../README.md#4-error-handling-patterns)**.

## What it covers

- Add context, once per layer
- `%w` or `%v`?
- Three ways to let callers inspect errors
- Handle an error once
- Structured error types like `os.PathError`
- Annotate every error from a function with `defer`
- Do not lose the error from `Close`
- The sticky error pattern (`errWriter`)
- Retrying temporary failures
- The typed nil trap
- Other rules of thumb

## Prerequisites

- [Panic vs error](../03.panic-vs-error/README.md)

## Practice

Solve the questions in [4.12 Practice](../README.md#412-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Panic vs error](../03.panic-vs-error/README.md) | [↑ Advanced errors](../README.md) | [Errors across boundaries →](../05.errors-across-boundaries/README.md)
