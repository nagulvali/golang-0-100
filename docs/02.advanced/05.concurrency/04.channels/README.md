# Channels

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Channels** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Channels](../README.md#4-channels)**.

## What it covers

- What a channel is
- Unbuffered channels are a handshake
- The memory guarantee
- Blocking forever = deadlock
- Workers sending results back
- Generators: a goroutine that produces values
- Channels of channels: request and reply
- `chan struct{}` for signals
- Under the hood
- Common mistakes

## Prerequisites

- [WaitGroup and wg.Go](../03.waitgroup-and-wg-go/README.md)

## Practice

Solve the questions in [4.11 Practice](../README.md#411-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← WaitGroup and wg.Go](../03.waitgroup-and-wg-go/README.md) | [↑ Concurrency](../README.md) | [Buffered channels →](../05.buffered-channels/README.md)
