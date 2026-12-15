# Concurrency vs parallelism

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Concurrency vs parallelism** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Concurrency vs parallelism](../README.md#1-concurrency-vs-parallelism)**.

## What it covers

- Two different ideas
- How Go runs your goroutines
- Concurrency without parallelism
- CPU-bound vs I/O-bound work
- Amdahl's law: why it is never "N cores = N times faster"
- When concurrency does not help
- Go's philosophy: share memory by communicating
- Common mistakes

## Prerequisites

- [Interface design](../../04.interfaces-in-depth/03.interface-design/README.md)

## Practice

Solve the questions in [1.9 Practice](../README.md#19-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Interface design](../../04.interfaces-in-depth/03.interface-design/README.md) | [↑ Concurrency](../README.md) | [Goroutines →](../02.goroutines/README.md)
