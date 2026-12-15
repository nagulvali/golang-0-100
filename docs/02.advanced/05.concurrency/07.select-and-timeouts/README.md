# Select and timeouts

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Select and timeouts** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[7. Select and timeouts](../README.md#7-select-and-timeouts)**.

## What it covers

- `select`: wait on several channel operations
- Random choice is fair
- `default`: non-blocking send and receive
- Timeouts with `time.After`
- Timers: `time.NewTimer`, `Stop`, `Reset`
- One deadline for the whole loop, not per iteration
- `break` inside `select` and labelled loops
- Tickers: repeating events
- Priority between cases
- `select {}` blocks forever
- The `for`-`select` loop: the shape of a long-running goroutine
- Edge cases
- Common mistakes

## Prerequisites

- [Direction and close](../06.direction-and-close/README.md)

## Practice

Solve the questions in [7.14 Practice](../README.md#714-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Direction and close](../06.direction-and-close/README.md) | [↑ Concurrency](../README.md) | [Nil channels →](../08.nil-channels/README.md)
