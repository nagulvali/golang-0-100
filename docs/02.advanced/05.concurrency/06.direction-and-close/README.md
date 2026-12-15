# Direction and close

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Direction and close** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[6. Direction and close](../README.md#6-direction-and-close)**.

## What it covers

- Directional channel types
- `close`: "no more values will be sent"
- The rules of closing
- Who closes? The sender
- Many senders: close after `Wait`, in its own goroutine
- Closing as a broadcast
- You do not have to close channels
- Safe "close once" when several parties might close
- Return receive-only channels from your APIs
- Common mistakes

## Prerequisites

- [Buffered channels](../05.buffered-channels/README.md)

## Practice

Solve the questions in [6.11 Practice](../README.md#611-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Buffered channels](../05.buffered-channels/README.md) | [↑ Concurrency](../README.md) | [Select and timeouts →](../07.select-and-timeouts/README.md)
