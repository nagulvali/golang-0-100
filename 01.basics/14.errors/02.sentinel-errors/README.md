# Sentinel errors

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../README.md) › [14.errors](../README.md)

## Goal

By the end of this lesson you can explain **Sentinel errors** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Sentinel errors](../README.md#2-sentinel-errors)**.

## What it covers

- What a sentinel error is
- Sentinels in the standard library
- `==` vs `errors.Is`
- Gotcha: every `errors.New` call is a new, different error
- Constant sentinels (optional trick)
- When to use sentinels, and when not to
- Common mistakes

## Prerequisites

- [Errors are values](../01.errors-are-values/README.md)

## Practice

Solve the questions in [2.8 Practice](../README.md#28-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Errors are values](../01.errors-are-values/README.md) | [↑ Errors](../README.md) | [Custom error types →](../03.custom-error-types/README.md)
