# Finalizers and runtime.AddCleanup

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready · **Requires:** Go 1.24+
>
> Part of [03.pro](../../README.md) › [03.garbage-collector](../README.md)

## Goal

By the end of this lesson you can explain **Finalizers and runtime.AddCleanup** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. Finalizers and runtime.AddCleanup](../README.md#4-finalizers-and-runtimeaddcleanup)**.

## What it covers

- Why attach code to the GC at all?
- `runtime.AddCleanup`
- A complete resource wrapper
- `runtime.SetFinalizer` and its traps
- Unreachable earlier than you think: `runtime.KeepAlive`
- Weak pointers (Go 1.24+)
- `unique`: interning built on weak pointers (Go 1.23+)
- Debugging: `GODEBUG=checkfinalizers=1` (Go 1.25+)
- Edge cases
- Common mistakes

## Prerequisites

- [GOGC and GOMEMLIMIT](../03.gogc-and-gomemlimit/README.md)

## Practice

Solve the questions in [4.11 Practice](../README.md#411-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← GOGC and GOMEMLIMIT](../03.gogc-and-gomemlimit/README.md) | [↑ Garbage collector](../README.md) | [G-M-P model →](../../04.scheduler/01.gmp-model/README.md)
