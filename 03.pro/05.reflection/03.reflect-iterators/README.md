# Reflect iterators

> **Level:** Advanced · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.23+ (`Value.Seq`), Go 1.26+ (`Type.Fields`, `Value.Fields`)
>
> Part of [03.pro](../../README.md) › [05.reflection](../README.md)

## Goal

By the end of this lesson you can explain **Reflect iterators** in your own words and use it confidently in Go code.

The iterator APIs in `reflect`: `Value.Seq`/`Seq2` (Go 1.23) for ranging over any value, and `Type.Fields`, `Methods`, `Ins`, `Outs`, `Value.Fields`, `Methods` (Go 1.26) that replace index loops.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[3. Reflect iterators](../README.md#3-reflect-iterators)**.

## What it covers

- The classic loops versus the iterator loops
- `Type.Fields`, `Type.Methods`, `Type.Ins`, `Type.Outs` (Go 1.26+)
- `Value.Fields` and `Value.Methods` (Go 1.26+)
- `Value.Seq` and `Value.Seq2` (Go 1.23+)
- Rewriting a reflective walker with iterators
- Edge cases and mistakes

## Prerequisites

- [Laws of reflection](../02.laws-of-reflection/README.md)

## Practice

Solve the questions in [3.7 Practice](../README.md#37-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Laws of reflection](../02.laws-of-reflection/README.md) | [↑ Reflection](../README.md) | [Build a struct validator →](../04.build-a-struct-validator/README.md)
