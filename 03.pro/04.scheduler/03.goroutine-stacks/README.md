# Goroutine stacks

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [04.scheduler](../README.md)

## Goal

By the end of this lesson you can explain **Goroutine stacks** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Goroutine stacks](../README.md#3-goroutine-stacks)**.

## What it covers

- Small stacks that grow
- How a stack grows: copy to a bigger one
- Why copying and not segments
- How a stack shrinks
- Maximum stack size and stack overflow
- Costs and practical advice
- Edge cases
- Common mistakes

## Prerequisites

- [Preemption and work stealing](../02.preemption-and-work-stealing/README.md)

## Practice

Solve the questions in [3.9 Practice](../README.md#39-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Preemption and work stealing](../02.preemption-and-work-stealing/README.md) | [↑ Scheduler](../README.md) | [GOMAXPROCS in containers →](../04.gomaxprocs-in-containers/README.md)
