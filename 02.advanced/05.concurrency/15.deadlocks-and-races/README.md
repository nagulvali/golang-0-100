# Deadlocks and races

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Deadlocks and races** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[15. Deadlocks and races](../README.md#15-deadlocks-and-races)**.

## What it covers

- Four kinds of concurrency bugs
- Data race vs race condition
- The Go memory model in one table
- Races can corrupt values, not just lose updates
- The race detector in practice
- Deadlocks the runtime catches, and those it does not
- The classic deadlock patterns
- Finding a hang: dump all goroutines
- Livelock and starvation
- Testing concurrent code deterministically with `testing/synctest` (Go 1.25+)
- Common mistakes

## Prerequisites

- [errgroup](../14.errgroup/README.md)

## Practice

Solve the questions in [15.12 Practice](../README.md#1512-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← errgroup](../14.errgroup/README.md) | [↑ Concurrency](../README.md) | [Goroutine leaks →](../16.goroutine-leaks/README.md)
