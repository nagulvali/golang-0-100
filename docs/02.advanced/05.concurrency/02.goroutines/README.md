# Goroutines

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Goroutines** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Goroutines](../README.md#2-goroutines)**.

## What it covers

- The `go` statement
- Waiting for a goroutine
- Arguments are evaluated when the `go` statement runs
- Goroutines in a loop (and the Go 1.22 fix)
- Getting results back
- Goroutines are cheap
- Under the hood: the scheduler
- Goroutines have no identity and cannot be killed
- A panic in any goroutine crashes the whole program
- `runtime.Goexit`
- No ordering unless you create it
- Common mistakes

## Prerequisites

- [Concurrency vs parallelism](../01.concurrency-vs-parallelism/README.md)

## Practice

Solve the questions in [2.13 Practice](../README.md#213-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Concurrency vs parallelism](../01.concurrency-vs-parallelism/README.md) | [↑ Concurrency](../README.md) | [WaitGroup and wg.Go →](../03.waitgroup-and-wg-go/README.md)
