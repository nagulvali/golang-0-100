# Fan-out and fan-in

> **Level:** Intermediate · **Reading time:** ~25 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Fan-out and fan-in** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Fan-out and fan-in](../README.md#2-fan-out-and-fan-in)**.

## What it covers

- The idea
- Fan-out and merge
- A generic, cancellable merge
- Keeping the input order
- Fan-out with errors: `errgroup`
- "First response wins"
- Fan-out/fan-in edge cases

## Prerequisites

- [Pipelines](../01.pipelines/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Pipelines](../01.pipelines/README.md) | [↑ Concurrency patterns](../README.md) | [Worker pools →](../03.worker-pools/README.md)
