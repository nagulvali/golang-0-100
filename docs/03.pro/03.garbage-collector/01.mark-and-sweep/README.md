# Mark and sweep

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [03.garbage-collector](../README.md)

## Goal

By the end of this lesson you can explain **Mark and sweep** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Mark and sweep](../README.md#1-mark-and-sweep)**.

## What it covers

- What "garbage" means
- The algorithm: mark, then sweep
- The tri-color abstraction
- Concurrent marking and the write barrier
- The phases of one GC cycle
- What kind of GC Go has (and does not have)
- Watching the GC: `gctrace`
- Reading GC numbers from code: `runtime/metrics`
- `runtime.GC()` and friends
- Edge cases
- Common mistakes

## Prerequisites

- [The memory model](../../02.memory/04.the-memory-model/README.md)

## Practice

Solve the questions in [1.12 Practice](../README.md#112-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← The memory model](../../02.memory/04.the-memory-model/README.md) | [↑ Garbage collector](../README.md) | [The Green Tea GC →](../02.green-tea-gc/README.md)
