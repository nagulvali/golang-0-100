# Context

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Context** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[13. Context](../README.md#13-context)**.

## What it covers

- Why `context` exists
- `WithCancel` and the `Done` channel
- Timeouts and deadlines
- Cancellation flows down the tree
- Saying *why*: `WithCancelCause` and `Cause` (Go 1.20+)
- Checking the context inside long work
- `WithValue`: request-scoped data only
- `AfterFunc` and `WithoutCancel` (Go 1.21+)
- A realistic example: fan out with a shared timeout
- Context in HTTP servers and tests
- The rules of context
- Common mistakes

## Prerequisites

- [Atomics](../12.atomics/README.md)

## Practice

Solve the questions in [13.13 Practice](../README.md#1313-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Atomics](../12.atomics/README.md) | [↑ Concurrency](../README.md) | [errgroup →](../14.errgroup/README.md)
