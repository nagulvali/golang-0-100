# Benchmarks and b.Loop

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** written · **Requires:** Go 1.24+
>
> Part of [02.advanced](../../README.md) › [07.advanced-testing](../README.md)

## Goal

By the end of this lesson you can explain **Benchmarks and b.Loop** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[7. Benchmarks and b.Loop](../README.md#7-benchmarks-and-bloop)**.

## What it covers

- Writing a benchmark
- Why `b.Loop` replaced `for i := 0; i < b.N; i++`
- The `testing.B` toolbox
- Comparing results with benchstat
- Benchmark edge cases and good practice

## Prerequisites

- [testing/synctest](../06.synctest/README.md)

## Practice

Solve the [practice questions](../README.md#16-practice-questions) for this topic, then check yourself against the topic's [summary](../README.md#15-summary).

---

[← testing/synctest](../06.synctest/README.md) | [↑ Advanced testing](../README.md) | [Fuzzing →](../08.fuzzing/README.md)
