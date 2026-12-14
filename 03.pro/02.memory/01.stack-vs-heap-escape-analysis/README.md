# Stack vs heap escape analysis

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [02.memory](../README.md)

## Goal

By the end of this lesson you can explain **Stack vs heap escape analysis** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Stack vs heap and escape analysis](../README.md#1-stack-vs-heap-and-escape-analysis)**.

## What it covers

- Two places a value can live
- What escape analysis is
- Reading `-gcflags=-m`
- The rules of thumb: what makes a value escape
- Size limits for the stack
- Inlining changes escape results
- Proving it with allocation counts
- Where heap memory comes from: the allocator in one page
- Why the heap costs more than the allocation
- Techniques to avoid escapes (when profiling says it matters)
- Edge cases
- Common mistakes

## Prerequisites

- [GODEBUG and GOEXPERIMENT](../../01.how-go-works/03.godebug-and-goexperiment/README.md)

## Practice

Solve the questions in [1.13 Practice](../README.md#113-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← GODEBUG and GOEXPERIMENT](../../01.how-go-works/03.godebug-and-goexperiment/README.md) | [↑ Memory](../README.md) | [Memory layout of builtins →](../02.memory-layout-of-builtins/README.md)
