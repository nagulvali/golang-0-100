# errgroup

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **errgroup** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[14. errgroup](../README.md#14-errgroup)**.

## What it covers

- What `errgroup` adds
- First error wins
- `WithContext`: cancel the rest on the first failure
- Limiting concurrency: `SetLimit` and `TryGo`
- Collecting results
- A pipeline with errgroup
- errgroup vs WaitGroup vs collecting all errors
- Panics and reuse
- Common mistakes

## Prerequisites

- [Context](../13.context/README.md)

## Practice

Solve the questions in [14.10 Practice](../README.md#1410-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Context](../13.context/README.md) | [↑ Concurrency](../README.md) | [Deadlocks and races →](../15.deadlocks-and-races/README.md)
