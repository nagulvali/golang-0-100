# Pipelines

> **Level:** Intermediate · **Reading time:** ~25 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Pipelines** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Pipelines](../README.md#1-pipelines)**.

## What it covers

- What a pipeline is
- The basic pipeline
- The leak: when the consumer stops early
- Stopping a pipeline early with `context`
- Generic, reusable stages
- Errors inside a pipeline: carry them with the value
- Errors inside a pipeline: stop everything on the first error
- Pipelines vs iterators
- Pipeline edge cases

## Prerequisites

- [Goroutine leaks](../../05.concurrency/16.goroutine-leaks/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Goroutine leaks](../../05.concurrency/16.goroutine-leaks/README.md) | [↑ Concurrency patterns](../README.md) | [Fan-out and fan-in →](../02.fan-out-fan-in/README.md)
