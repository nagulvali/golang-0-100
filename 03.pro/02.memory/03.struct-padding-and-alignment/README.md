# Struct padding and alignment

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [02.memory](../README.md)

## Goal

By the end of this lesson you can explain **Struct padding and alignment** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Struct padding and alignment](../README.md#3-struct-padding-and-alignment)**.

## What it covers

- Why alignment exists
- Seeing the padding
- The simple rule: sort by alignment, largest first
- Tools that find padding
- Zero-size fields: free, except at the end
- Embedded fields, arrays and nested structs
- 64-bit atomics and alignment on 32-bit platforms
- False sharing and cache lines
- `structs.HostLayout` (Go 1.23+)
- Edge cases
- Common mistakes

## Prerequisites

- [Memory layout of builtins](../02.memory-layout-of-builtins/README.md)

## Practice

Solve the questions in [3.12 Practice](../README.md#312-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Memory layout of builtins](../02.memory-layout-of-builtins/README.md) | [↑ Memory](../README.md) | [The memory model →](../04.the-memory-model/README.md)
