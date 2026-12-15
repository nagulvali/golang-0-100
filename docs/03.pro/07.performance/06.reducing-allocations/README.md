# Reducing allocations

> **Level:** Advanced · **Reading time:** ~25 min · **Status:** written
>
> Part of [03.pro](../../README.md) › [07.performance](../README.md)

## Goal

By the end of this lesson you can explain **Reducing allocations** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[6. Reducing allocations](../README.md#6-reducing-allocations)**.

## What it covers

- Why allocations cost time
- Seeing what escapes: `-gcflags=-m`
- Measuring, not guessing: `testing.AllocsPerRun`
- The techniques
- `sync.Pool`
- Reducing GC work without reducing allocations
- Edge cases and warnings

## Prerequisites

- [Execution tracing and the flight recorder](../05.tracing-and-flight-recorder/README.md)

## Practice

Solve the questions in [6.8 Practice](../README.md#68-practice), then the topic's [practice questions](../README.md#15-practice-questions), and check yourself against the [summary](../README.md#14-summary).

---

[← Execution tracing and the flight recorder](../05.tracing-and-flight-recorder/README.md) | [↑ Performance](../README.md) | [Inlining and bounds checks →](../07.inlining-and-bounds-checks/README.md)
