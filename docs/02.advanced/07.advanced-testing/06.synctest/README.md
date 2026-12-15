# testing/synctest

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** written · **Requires:** Go 1.25+
>
> Part of [02.advanced](../../README.md) › [07.advanced-testing](../README.md)

## Goal

By the end of this lesson you can explain **testing/synctest** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[6. testing/synctest](../README.md#6-testingsynctest)**.

## What it covers

- The problem: time and goroutines make tests slow and flaky
- The API
- Example: a TTL cache with a background goroutine
- Example: a debouncer
- HTTP inside a bubble
- Deadlocks and leaks are reported, not hung
- Rules and edge cases

## Prerequisites

- [Testing HTTP](../05.testing-http/README.md)

## Practice

Solve the [practice questions](../README.md#16-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#15-summary).

---

[← Testing HTTP](../05.testing-http/README.md) | [↑ Advanced testing](../README.md) | [Benchmarks and b.Loop →](../07.benchmarks-and-b-loop/README.md)
