# Reading Go assembly

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [06.unsafe-cgo-assembly](../README.md)

## Goal

By the end of this lesson you can explain **Reading Go assembly** in your own words and use it confidently in Go code.

How to read the compiler's output: the tools, Plan 9 syntax, the register ABI, bounds checks, stack checks, heap allocations, `objdump`, and a small hand-written assembly function.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[3. Reading Go assembly](../README.md#3-reading-go-assembly)**.

## What it covers

- Why read assembly at all?
- The tools
- The Plan 9 assembler syntax, in one table
- Walkthrough 1: a tiny function
- Walkthrough 2: a loop
- What to look for
- `go tool objdump`: the final binary
- Writing assembly (briefly)
- Common mistakes

## Prerequisites

- [cgo](../02.cgo/README.md)

## Practice

Solve the questions in [3.10 Practice](../README.md#310-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← cgo](../02.cgo/README.md) | [↑ unsafe, cgo and assembly](../README.md) | [Compiler directives and go:linkname →](../04.compiler-directives-and-linkname/README.md)
