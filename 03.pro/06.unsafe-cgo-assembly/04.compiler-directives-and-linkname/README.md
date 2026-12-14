# Compiler directives and go:linkname

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready · **Requires:** Go 1.23+ for the `//go:linkname` rules shown
>
> Part of [03.pro](../../README.md) › [06.unsafe-cgo-assembly](../README.md)

## Goal

By the end of this lesson you can explain **Compiler directives and go:linkname** in your own words and use it confidently in Go code.

Every `//go:` directive you will meet, with `noinline`, `nosplit`, `noescape`, `linkname` and its Go 1.23 restrictions, `//go:debug`, `//line` and `//go:fix inline` in depth.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[4. Compiler directives and go:linkname](../README.md#4-compiler-directives-and-golinkname)**.

## What it covers

- What a directive is
- All the directives you will meet
- `//go:noinline`
- `//go:nosplit`
- `//go:noescape`
- `//go:linkname`
- `//go:debug`
- `//line`
- `//go:fix inline` (Go 1.26+)
- Common mistakes

## Prerequisites

- [Reading Go assembly](../03.reading-go-assembly/README.md)

## Practice

Solve the questions in [4.11 Practice](../README.md#411-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Reading Go assembly](../03.reading-go-assembly/README.md) | [↑ unsafe, cgo and assembly](../README.md) | [Measure first with benchstat →](../../07.performance/01.measure-first-with-benchstat/README.md)
