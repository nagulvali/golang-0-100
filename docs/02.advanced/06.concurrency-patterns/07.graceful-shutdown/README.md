# Graceful shutdown

> **Level:** Intermediate · **Reading time:** ~25 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Graceful shutdown** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[7. Graceful shutdown](../README.md#7-graceful-shutdown)**.

## What it covers

- The idea
- `signal.NotifyContext`: a signal becomes a canceled context
- Shutting down an HTTP server
- Draining a worker pool
- Putting it together: the shutdown order
- Graceful shutdown edge cases

## Prerequisites

- [Pub/sub](../06.pub-sub/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Pub/sub](../06.pub-sub/README.md) | [↑ Concurrency patterns](../README.md) | [Parallel tests →](../../07.advanced-testing/01.parallel-tests/README.md)
