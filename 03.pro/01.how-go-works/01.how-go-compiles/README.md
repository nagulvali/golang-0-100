# How Go compiles

> **Level:** Advanced · **Reading time:** ~25 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [01.how-go-works](../README.md)

## Goal

By the end of this lesson you can explain **How Go compiles** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. How Go compiles](../README.md#1-how-go-compiles)**.

## What it covers

- The big picture
- Watch the go command work
- Inside the compiler: seven phases
- Seeing the compiler's decisions: `-gcflags=-m`
- Seeing the machine code
- SSA: `GOSSAFUNC`
- The linker
- Build info and version stamping
- Cross-compilation
- Build constraints: one package, many platforms
- What happens when the program starts
- The runtime is part of your program
- Edge cases and facts worth knowing
- Common mistakes

## Prerequisites

- [Generic collections library](../../../02.advanced/10.projects/03.generic-collections-library/README.md)

## Practice

Solve the questions in [1.15 Practice](../README.md#115-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Generic collections library](../../../02.advanced/10.projects/03.generic-collections-library/README.md) | [↑ How Go works](../README.md) | [The Go 1 compatibility promise →](../02.go-1-compatibility-promise/README.md)
