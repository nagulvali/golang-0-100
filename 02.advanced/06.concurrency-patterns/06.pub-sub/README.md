# Pub/sub

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** written
>
> Part of [02.advanced](../../README.md) › [06.concurrency-patterns](../README.md)

## Goal

By the end of this lesson you can explain **Pub/sub** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[6. Pub/sub](../README.md#6-pubsub)**.

## What it covers

- The idea
- A generic broker
- Slow subscribers: pick a policy
- Topics
- The same broker without locks: one owner goroutine
- Pub/sub edge cases

## Prerequisites

- [Rate limiting](../05.rate-limiting/README.md)

## Practice

Solve the [practice questions](../README.md#12-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#11-summary).

---

[← Rate limiting](../05.rate-limiting/README.md) | [↑ Concurrency patterns](../README.md) | [Graceful shutdown →](../07.graceful-shutdown/README.md)
