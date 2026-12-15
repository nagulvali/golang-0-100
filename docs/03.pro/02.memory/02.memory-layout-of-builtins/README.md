# Memory layout of builtins

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [02.memory](../README.md)

## Goal

By the end of this lesson you can explain **Memory layout of builtins** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Memory layout of builtins](../README.md#2-memory-layout-of-builtins)**.

## What it covers

- Sizes and alignments of every built-in type
- Strings: a pointer and a length
- Slices: pointer, length, capacity
- Arrays: values, not references
- Maps: a pointer to a runtime structure
- Channels: a pointer to `hchan`
- Interfaces: two words, type and data
- Functions and closures
- Pointers, `uintptr` and `unsafe.Pointer`
- Zero-size values
- Summary table
- Common mistakes

## Prerequisites

- [Stack vs heap escape analysis](../01.stack-vs-heap-escape-analysis/README.md)

## Practice

Solve the questions in [2.13 Practice](../README.md#213-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Stack vs heap escape analysis](../01.stack-vs-heap-escape-analysis/README.md) | [↑ Memory](../README.md) | [Struct padding and alignment →](../03.struct-padding-and-alignment/README.md)
