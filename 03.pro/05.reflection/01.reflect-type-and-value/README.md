# reflect.Type and reflect.Value

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [05.reflection](../README.md)

## Goal

By the end of this lesson you can explain **reflect.Type and reflect.Value** in your own words and use it confidently in Go code.

How to inspect any value at run time: `reflect.TypeOf`, `reflect.ValueOf`, `TypeFor`, kinds, struct fields and tags, methods, calling functions, creating values and deep comparison.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[1. reflect.Type and reflect.Value](../README.md#1-reflecttype-and-reflectvalue)**.

## What it covers

- What reflection is and why Go has it
- The entry points: `TypeOf`, `ValueOf`, `TypeFor`
- Kind versus Type
- Inspecting a `Type`
- Reading values out of a `Value`
- Struct fields and struct tags
- Methods
- Calling functions: `Call`, `CallSlice`, `MakeFunc`
- Creating values
- Comparing values: `DeepEqual`, `Value.Equal`, `Comparable`
- The zero `Value` and `IsValid`
- Common mistakes

## Prerequisites

- [GOMAXPROCS in containers](../../04.scheduler/04.gomaxprocs-in-containers/README.md)

## Practice

Solve the questions in [1.13 Practice](../README.md#113-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← GOMAXPROCS in containers](../../04.scheduler/04.gomaxprocs-in-containers/README.md) | [↑ Reflection](../README.md) | [Laws of reflection →](../02.laws-of-reflection/README.md)
