# Execution tracing and the flight recorder

> **Level:** Advanced · **Reading time:** ~25 min · **Status:** written · **Requires:** Go 1.25+
>
> Part of [03.pro](../../README.md) › [07.performance](../README.md)

## Goal

By the end of this lesson you can explain **Execution tracing and the flight recorder** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[5. Execution tracing and the flight recorder](../README.md#5-execution-tracing-and-the-flight-recorder)**.

## What it covers

- Profiles vs traces
- Getting a trace
- A traced program with tasks, regions and logs
- What `go tool trace` shows
- What to look for in a trace
- The flight recorder (Go 1.25+)
- Reading traces programmatically
- Tracing edge cases

## Prerequisites

- [Block and mutex profiles](../04.block-and-mutex-profiles/README.md)

## Practice

Solve the questions in [5.9 Practice](../README.md#59-practice), then the topic's [practice questions](../README.md#15-practice-questions), and check yourself against the [summary](../README.md#14-summary).

---

[← Block and mutex profiles](../04.block-and-mutex-profiles/README.md) | [↑ Performance](../README.md) | [Reducing allocations →](../06.reducing-allocations/README.md)
