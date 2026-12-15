# Mutex and RWMutex

> **Level:** Intermediate · **Reading time:** ~25 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Mutex and RWMutex** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[9. Mutex and RWMutex](../README.md#9-mutex-and-rwmutex)**.

## What it covers

- The problem: a data race
- `sync.Mutex`: one goroutine at a time
- The idiomatic shape: mutex next to the data, `defer Unlock`
- Keep critical sections short
- Mutexes are not re-entrant
- Never copy a mutex, and never leak protected data
- Maps are not safe for concurrent writes
- `sync.RWMutex`: many readers or one writer
- RWMutex rules and traps
- Several mutexes: always lock in the same order
- Fairness and starvation mode
- Mutex or channel?
- Common mistakes

## Prerequisites

- [Nil channels](../08.nil-channels/README.md)

## Practice

Solve the questions in [9.14 Practice](../README.md#914-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Nil channels](../08.nil-channels/README.md) | [↑ Concurrency](../README.md) | [Once and OnceValue →](../10.once-and-oncevalue/README.md)
