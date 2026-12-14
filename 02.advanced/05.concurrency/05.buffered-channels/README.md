# Buffered channels

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Buffered channels** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[5. Buffered channels](../README.md#5-buffered-channels)**.

## What it covers

- A channel with a queue
- Unbuffered vs buffered
- Producer and consumer at different speeds
- Capacity 1 for a single result: avoid a stuck sender
- A buffered channel as a semaphore
- A worker pool fed by a buffered queue
- Choosing a buffer size
- `len` and `cap` are snapshots
- Common mistakes

## Prerequisites

- [Channels](../04.channels/README.md)

## Practice

Solve the questions in [5.10 Practice](../README.md#510-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Channels](../04.channels/README.md) | [↑ Concurrency](../README.md) | [Direction and close →](../06.direction-and-close/README.md)
