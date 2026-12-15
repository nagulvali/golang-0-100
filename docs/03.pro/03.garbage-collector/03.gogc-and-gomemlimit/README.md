# GOGC and GOMEMLIMIT

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [03.garbage-collector](../README.md)

## Goal

By the end of this lesson you can explain **GOGC and GOMEMLIMIT** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. GOGC and GOMEMLIMIT](../README.md#3-gogc-and-gomemlimit)**.

## What it covers

- When does the GC run?
- GOGC: the time/space trade-off
- Setting GOGC
- GOMEMLIMIT: a soft memory limit (Go 1.19+)
- Sizing for containers
- Why the limit is soft: the GC CPU limiter
- Recipes
- Returning memory to the OS
- Edge cases
- Common mistakes

## Prerequisites

- [The Green Tea GC](../02.green-tea-gc/README.md)

## Practice

Solve the questions in [3.11 Practice](../README.md#311-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← The Green Tea GC](../02.green-tea-gc/README.md) | [↑ Garbage collector](../README.md) | [Finalizers and runtime.AddCleanup →](../04.finalizers-and-addcleanup/README.md)
