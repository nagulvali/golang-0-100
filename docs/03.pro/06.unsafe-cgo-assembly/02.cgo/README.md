# cgo

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready · **Requires:** a C compiler (gcc or clang)
>
> Part of [03.pro](../../README.md) › [06.unsafe-cgo-assembly](../README.md)

## Goal

By the end of this lesson you can explain **cgo** in your own words and use it confidently in Go code.

Calling C from Go and Go from C: the preamble, type mapping, `#cgo` flags, `//export`, `cgo.Handle`, the pointer passing rules, `runtime.Pinner`, performance and building.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[2. cgo](../README.md#2-cgo)**.

## What it covers

- What cgo is, and what it costs
- Hello, C
- Type mapping
- `#cgo` directives: compiler and linker flags
- Calling Go from C: `//export`
- `runtime/cgo.Handle`: passing Go values through C
- The pointer passing rules
- Threads, blocking and performance
- Building: `CGO_ENABLED`, cross-compiling, static binaries
- Common mistakes

## Prerequisites

- [unsafe.Pointer rules](../01.unsafe-pointer-rules/README.md)

## Practice

Solve the questions in [2.11 Practice](../README.md#211-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← unsafe.Pointer rules](../01.unsafe-pointer-rules/README.md) | [↑ unsafe, cgo and assembly](../README.md) | [Reading Go assembly →](../03.reading-go-assembly/README.md)
