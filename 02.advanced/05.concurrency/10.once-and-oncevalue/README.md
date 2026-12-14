# Once and OnceValue

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Once and OnceValue** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[10. Once and OnceValue](../README.md#10-once-and-oncevalue)**.

## What it covers

- `sync.Once`: run something exactly once
- `sync.OnceFunc`, `OnceValue`, `OnceValues` (Go 1.21+)
- Panics inside the once-function
- `Once` does not retry on error
- One computation per key
- Calling `Do` from inside `f` deadlocks
- `Once` vs `init()` vs a plain variable
- Common mistakes

## Prerequisites

- [Mutex and RWMutex](../09.mutex-and-rwmutex/README.md)

## Practice

Solve the questions in [10.9 Practice](../README.md#109-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Mutex and RWMutex](../09.mutex-and-rwmutex/README.md) | [↑ Concurrency](../README.md) | [sync.Map, sync.Pool and sync.Cond →](../11.sync-map-pool-cond/README.md)
