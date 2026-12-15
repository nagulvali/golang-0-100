# Build a struct validator

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [05.reflection](../README.md)

## Goal

By the end of this lesson you can explain **Build a struct validator** in your own words and use it confidently in Go code.

A complete, tested struct validator driven by `validate:"..."` tags, with nested structs, `dive`, custom rules, cross-field checks and a per-type cache.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[4. Build a struct validator](../README.md#4-build-a-struct-validator)**.

## What it covers

- Requirements
- Design: parse once, check many times
- Rules are plain functions over `reflect.Value`
- Walking the value
- The complete program
- Testing it
- Edge cases this validator handles, and the ones it leaves to you

## Prerequisites

- [Reflect iterators](../03.reflect-iterators/README.md)

## Practice

Solve the questions in [4.8 Practice](../README.md#48-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Reflect iterators](../03.reflect-iterators/README.md) | [↑ Reflection](../README.md) | [unsafe.Pointer rules →](../../06.unsafe-cgo-assembly/01.unsafe-pointer-rules/README.md)
