# Rate limiting

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Rate limiting** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[5. Rate limiting](../README.md#5-rate-limiting)**.

## What it covers

- Rate vs concurrency
- The simplest limiter: a ticker
- Allowing bursts: a hand-made token bucket
- The real thing: `golang.org/x/time/rate`
- Per-client limits and HTTP middleware
- Rate limiting algorithms
- Rate limiting edge cases

## Prerequisites

- [Semaphores](../04.semaphores/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Semaphores](../04.semaphores/README.md) | [↑ Concurrency patterns](../README.md) | [Pub/sub →](../06.pub-sub/README.md)
