# CPU profiling

> **Level:** Advanced · **Reading time:** ~25 min · **Status:** written
>
> Part of [03.pro](../../README.md) › [07.performance](../README.md)

## Goal

By the end of this lesson you can explain **CPU profiling** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. CPU profiling](../README.md#2-cpu-profiling)**.

## What it covers

- What a CPU profile is
- Three ways to get a CPU profile
- A slow program to profile
- Profiling a benchmark
- Reading the table: flat vs cum
- `list`, `peek` and other text commands
- The web UI and flame graphs
- Fix, then measure
- Profiling a whole program with `runtime/pprof`, and labels
- Comparing two profiles
- CPU profiling edge cases

## Prerequisites

- [Measure first with benchstat](../01.measure-first-with-benchstat/README.md)

## Practice

Solve the questions in [2.12 Practice](../README.md#212-practice), then the topic's [practice questions](../README.md#15-practice-questions), and check yourself against the [summary](../README.md#14-summary).

---

[← Measure first with benchstat](../01.measure-first-with-benchstat/README.md) | [↑ Performance](../README.md) | [Memory profiling →](../03.memory-profiling/README.md)
