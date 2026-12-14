# WaitGroup and wg.Go

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **WaitGroup and wg.Go** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. WaitGroup and wg.Go](../README.md#3-waitgroup-and-wggo)**.

## What it covers

- What a `sync.WaitGroup` is
- The classic pattern: `Add`, `go`, `defer Done`, `Wait`
- `wg.Go` (Go 1.25+)
- Rule 1: call `Add` before starting the goroutine
- Rule 2: never copy a WaitGroup
- Rule 3: the counter must never go negative
- More facts about WaitGroup
- Recursive work: goroutines that start goroutines
- Limiting concurrency with a semaphore
- Waiting with a timeout
- Common mistakes

## Prerequisites

- [Goroutines](../02.goroutines/README.md)

## Practice

Solve the questions in [3.12 Practice](../README.md#312-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Goroutines](../02.goroutines/README.md) | [↑ Concurrency](../README.md) | [Channels →](../04.channels/README.md)
