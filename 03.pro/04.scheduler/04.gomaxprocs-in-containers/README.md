# GOMAXPROCS in containers

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.25+
>
> Part of [03.pro](../../README.md) › [04.scheduler](../README.md)

## Goal

By the end of this lesson you can explain **GOMAXPROCS in containers** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[4. GOMAXPROCS in containers](../README.md#4-gomaxprocs-in-containers)**.

## What it covers

- What GOMAXPROCS controls, and what it does not
- The default value
- The container problem
- How Go 1.25+ computes the default
- When the automatic behaviour is off
- What to do in practice
- Edge cases
- Common mistakes

## Prerequisites

- [Goroutine stacks](../03.goroutine-stacks/README.md)

## Practice

Solve the questions in [4.9 Practice](../README.md#49-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Goroutine stacks](../03.goroutine-stacks/README.md) | [↑ Scheduler](../README.md) | [reflect.Type and reflect.Value →](../../05.reflection/01.reflect-type-and-value/README.md)
