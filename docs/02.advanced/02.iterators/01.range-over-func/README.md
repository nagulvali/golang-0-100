# Range over func

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.23+
>
> Part of [02.advanced](../../README.md) › [02.iterators](../README.md)

## Goal

By the end of this lesson you can explain **Range over func** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Range over func](../README.md#1-range-over-func)**.

## What it covers

- The idea
- Your first iterator
- What the compiler does with it
- The three shapes
- Control flow in the loop body
- Rule 1: never call `yield` after it returned `false`
- Rule 2: `defer` in the loop body belongs to the outer function
- Panics and cleanup
- Other edge cases
- Common mistakes

## Prerequisites

- [When not to use generics](../../01.generics/09.when-not-to-use-generics/README.md)

## Practice

Solve the questions in [1.11 Practice](../README.md#111-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← When not to use generics](../../01.generics/09.when-not-to-use-generics/README.md) | [↑ Iterators](../README.md) | [iter.Seq and iter.Seq2 →](../02.iter-seq-and-seq2/README.md)
