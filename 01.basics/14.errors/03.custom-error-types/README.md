# Custom error types

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../README.md) › [14.errors](../README.md)

## Goal

By the end of this lesson you can explain **Custom error types** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Custom error types](../README.md#3-custom-error-types)**.

## What it covers

- Why a custom type
- Pointer or value receiver?
- Real example from the standard library: `*fs.PathError`
- Letting custom errors wrap a cause: `Unwrap`
- Custom matching: an `Is` method
- Behaviour instead of types
- Sentinel or custom type? A decision table
- Common mistakes

## Prerequisites

- [Sentinel errors](../02.sentinel-errors/README.md)

## Practice

Solve the questions in [3.9 Practice](../README.md#39-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Sentinel errors](../02.sentinel-errors/README.md) | [↑ Errors](../README.md) | [Wrapping, errors.Is and errors.As →](../04.wrapping-is-and-as/README.md)
