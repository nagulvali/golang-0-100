# Interface internals and the nil trap

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [04.interfaces-in-depth](../README.md)

## Goal

By the end of this lesson you can explain **Interface internals and the nil trap** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Interface internals and the nil trap](../README.md#2-interface-internals-and-the-nil-trap)**.

## What it covers

- What an interface value looks like in memory
- Method calls: dynamic dispatch
- Boxing: when converting to an interface allocates
- Comparing interface values
- The nil trap
- Avoiding the trap
- Methods on nil receivers can be useful
- Type assertions and type switches under the hood
- Interfaces holding interfaces? No.
- Common mistakes

## Prerequisites

- [Method sets and addressability](../01.method-sets-and-addressability/README.md)

## Practice

Solve the questions in [2.11 Practice](../README.md#211-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Method sets and addressability](../01.method-sets-and-addressability/README.md) | [↑ Interfaces in depth](../README.md) | [Interface design →](../03.interface-design/README.md)
