# Atomics

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [05.concurrency](../README.md)

## Goal

By the end of this lesson you can explain **Atomics** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[12. Atomics](../README.md#12-atomics)**.

## What it covers

- What atomic operations are
- A counter
- Compare-and-swap (CAS) loops
- Flags with `atomic.Bool`, bits with `And` / `Or`
- `atomic.Pointer[T]`: swap a whole value at once
- `atomic.Value` and its panics
- The old function API and 64-bit alignment
- Memory ordering
- Atomics or mutex?
- Common mistakes

## Prerequisites

- [sync.Map, sync.Pool and sync.Cond](../11.sync-map-pool-cond/README.md)

## Practice

Solve the questions in [12.11 Practice](../README.md#1211-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← sync.Map, sync.Pool and sync.Cond](../11.sync-map-pool-cond/README.md) | [↑ Concurrency](../README.md) | [Context →](../13.context/README.md)
