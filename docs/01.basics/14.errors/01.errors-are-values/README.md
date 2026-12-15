# Errors are values

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../README.md) › [14.errors](../README.md)

## Goal

By the end of this lesson you can explain **Errors are values** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Errors are values](../README.md#1-errors-are-values)**.

## What it covers

- The `error` interface
- Creating errors: `errors.New` and `fmt.Errorf`
- The `if err != nil` pattern
- Conventions
- What can you do with an error?
- Errors vs panics
- Exiting from `main` with an error
- Errors from deferred `Close`
- Gotcha: the typed nil error
- Gotcha: shadowing `err`
- Gotcha: ignoring errors silently
- Combining errors with `errors.Join` (Go 1.20+)

## Prerequisites

- [Common standard library interfaces](../../13.interfaces/05.common-stdlib-interfaces/README.md)

## Practice

Solve the questions in [1.13 Practice](../README.md#113-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Common standard library interfaces](../../13.interfaces/05.common-stdlib-interfaces/README.md) | [↑ Errors](../README.md) | [Sentinel errors →](../02.sentinel-errors/README.md)
