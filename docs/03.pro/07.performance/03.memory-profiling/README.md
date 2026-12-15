# Memory profiling

> **Level:** Advanced · **Reading time:** ~25 min · **Status:** written
>
> Part of [03.pro](../../README.md) › [07.performance](../README.md)

## Goal

By the end of this lesson you can explain **Memory profiling** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Memory profiling](../README.md#3-memory-profiling)**.

## What it covers

- Two questions about memory
- How the heap profile works
- Allocation profile of a benchmark
- Finding memory that stays alive
- Watching a heap grow: compare two profiles
- The goroutine and goroutineleak profiles
- Numbers without a profile: MemStats, runtime/metrics, gctrace
- Memory profiling edge cases

## Prerequisites

- [CPU profiling](../02.cpu-profiling/README.md)

## Practice

Solve the questions in [3.9 Practice](../README.md#39-practice), then the topic's [practice questions](../README.md#15-practice-questions), and check yourself against the [summary](../README.md#14-summary).

---

[← CPU profiling](../02.cpu-profiling/README.md) | [↑ Performance](../README.md) | [Block and mutex profiles →](../04.block-and-mutex-profiles/README.md)
