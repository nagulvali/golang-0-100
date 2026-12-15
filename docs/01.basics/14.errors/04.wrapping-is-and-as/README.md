# Wrapping, errors.Is and errors.As

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../README.md) › [14.errors](../README.md)

## Goal

By the end of this lesson you can explain **Wrapping, errors.Is and errors.As** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Wrapping, errors.Is and errors.As](../README.md#4-wrapping-errorsis-and-errorsas)**.

## What it covers

- Why wrap
- `fmt.Errorf` with `%w` (Go 1.13+)
- `%w` vs `%v`
- How `errors.Is` walks the chain
- `errors.As`: get a typed error out of the chain
- `errors.AsType` (Go 1.26+)
- Wrapping several errors: multiple `%w` and `errors.Join` (Go 1.20+)
- Edge cases you should know
- Writing good wrap messages
- Putting it all together
- Common mistakes

## Prerequisites

- [Custom error types](../03.custom-error-types/README.md)

## Practice

Solve the questions in [4.12 Practice](../README.md#412-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Custom error types](../03.custom-error-types/README.md) | [↑ Errors](../README.md) | [Creating packages →](../../15.packages-and-modules/01.creating-packages/README.md)
