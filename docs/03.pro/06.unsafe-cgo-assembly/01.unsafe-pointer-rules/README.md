# unsafe.Pointer rules

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready · **Requires:** Go 1.17+ (`unsafe.Add`, `unsafe.Slice`), Go 1.20+ (`unsafe.String`, `unsafe.StringData`, `unsafe.SliceData`)
>
> Part of [03.pro](../../README.md) › [06.unsafe-cgo-assembly](../README.md)

## Goal

By the end of this lesson you can explain **unsafe.Pointer rules** in your own words and use it confidently in Go code.

What package `unsafe` offers, struct layout and padding, `unsafe.Pointer` versus `uintptr`, the six valid conversion patterns, zero-copy conversions, and how to catch mistakes with `go vet` and `checkptr`.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[1. unsafe.Pointer rules](../README.md#1-unsafepointer-rules)**.

## What it covers

- What package `unsafe` is
- `Sizeof`, `Alignof`, `Offsetof` and struct padding
- `unsafe.Pointer` versus `uintptr`
- The six valid patterns
- `unsafe.Slice`, `unsafe.String` and zero-copy conversions
- The garbage collector and `unsafe`
- Finding bugs: `go vet` and `checkptr`
- When `unsafe` is (and is not) the answer
- Common mistakes

## Prerequisites

- [Build a struct validator](../../05.reflection/04.build-a-struct-validator/README.md)

## Practice

Solve the questions in [1.10 Practice](../README.md#110-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Build a struct validator](../../05.reflection/04.build-a-struct-validator/README.md) | [↑ unsafe, cgo and assembly](../README.md) | [cgo →](../02.cgo/README.md)
