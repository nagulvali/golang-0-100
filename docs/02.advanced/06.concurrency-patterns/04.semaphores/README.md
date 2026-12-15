# Semaphores

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Semaphores** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Semaphores](../README.md#4-semaphores)**.

## What it covers

- The idea
- A buffered channel is a semaphore
- A semaphore type with timeouts and `TryAcquire`
- Weighted semaphores: `golang.org/x/sync/semaphore`
- Other ways to limit concurrency
- Semaphore edge cases

## Prerequisites

- [Worker pools](../03.worker-pools/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Worker pools](../03.worker-pools/README.md) | [↑ Concurrency patterns](../README.md) | [Rate limiting →](../05.rate-limiting/README.md)
