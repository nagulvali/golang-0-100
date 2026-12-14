# G-M-P model

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [04.scheduler](../README.md)

## Goal

By the end of this lesson you can explain **G-M-P model** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. The G-M-P model](../README.md#1-the-g-m-p-model)**.

## What it covers

- Why Go needs its own scheduler
- The three letters
- Goroutine states
- The scheduling loop
- `runnext`: why the last goroutine created often runs first
- Blocking system calls: hand-off
- `sysmon`: the watchdog
- g0, m0 and system stacks
- `runtime.LockOSThread`
- Goroutines have no IDs, and no priorities
- Timers and the netpoller
- Watching the scheduler: `runtime/metrics`
- Watching the scheduler: `schedtrace`
- Edge cases
- Common mistakes

## Prerequisites

- [Finalizers and runtime.AddCleanup](../../03.garbage-collector/04.finalizers-and-addcleanup/README.md)

## Practice

Solve the questions in [1.16 Practice](../README.md#116-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Finalizers and runtime.AddCleanup](../../03.garbage-collector/04.finalizers-and-addcleanup/README.md) | [↑ Scheduler](../README.md) | [Preemption and work stealing →](../02.preemption-and-work-stealing/README.md)
