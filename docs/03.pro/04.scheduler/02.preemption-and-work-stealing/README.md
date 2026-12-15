# Preemption and work stealing

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [04.scheduler](../README.md)

## Goal

By the end of this lesson you can explain **Preemption and work stealing** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Preemption and work stealing](../README.md#2-preemption-and-work-stealing)**.

## What it covers

- Why preemption is needed
- Cooperative preemption: the stack-check trick
- Asynchronous preemption (Go 1.14+)
- Explicit yielding: `runtime.Gosched`
- Work stealing
- Spinning threads
- Fairness rules in one place
- Edge cases
- Common mistakes

## Prerequisites

- [G-M-P model](../01.gmp-model/README.md)

## Practice

Solve the questions in [2.10 Practice](../README.md#210-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← G-M-P model](../01.gmp-model/README.md) | [↑ Scheduler](../README.md) | [Goroutine stacks →](../03.goroutine-stacks/README.md)
