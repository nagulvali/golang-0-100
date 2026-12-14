# The Green Tea GC

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.26+
>
> Part of [03.pro](../../README.md) › [03.garbage-collector](../README.md)

## Goal

By the end of this lesson you can explain **The Green Tea GC** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. The Green Tea GC](../README.md#2-the-green-tea-gc)**.

## What it covers

- The problem: marking is pointer chasing
- The idea: scan pages, not objects
- Why it is faster
- What Green Tea applies to
- Measuring it yourself
- The opt-out, and its future
- Edge cases
- Common mistakes

## Prerequisites

- [Mark and sweep](../01.mark-and-sweep/README.md)

## Practice

Solve the questions in [2.9 Practice](../README.md#29-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Mark and sweep](../01.mark-and-sweep/README.md) | [↑ Garbage collector](../README.md) | [GOGC and GOMEMLIMIT →](../03.gogc-and-gomemlimit/README.md)
