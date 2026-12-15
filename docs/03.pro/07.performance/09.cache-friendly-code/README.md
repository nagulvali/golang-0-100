# Cache-friendly code

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** written
>
> Part of [03.pro](../../README.md) › [07.performance](../README.md)

## Goal

By the end of this lesson you can explain **Cache-friendly code** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[9. Cache-friendly code](../README.md#9-cache-friendly-code)**.

## What it covers

- Memory is slow, caches are fast
- Four experiments
- Row-major vs column-major (2.5× slower)
- Array of structs vs struct of arrays (AoS vs SoA)
- Pointer chasing: linked list vs slice (~100× slower)
- False sharing (14× slower)
- Struct layout and size
- Other cache-friendly habits

## Prerequisites

- [Profile guided optimisation](../08.profile-guided-optimisation/README.md)

## Practice

Solve the questions in [9.9 Practice](../README.md#99-practice), then the topic's [practice questions](../README.md#15-practice-questions), and check yourself against the [summary](../README.md#14-summary).

---

[← Profile guided optimisation](../08.profile-guided-optimisation/README.md) | [↑ Performance](../README.md) | [SIMD →](../10.simd/README.md)
