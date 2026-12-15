# Laws of reflection

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [05.reflection](../README.md)

## Goal

By the end of this lesson you can explain **Laws of reflection** in your own words and use it confidently in Go code.

The three laws that explain every `reflect` panic: interface value to reflection object, back again, and why a value must be settable before you can change it.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output, in the topic README: **[2. Laws of reflection](../README.md#2-laws-of-reflection)**.

## What it covers

- First, the interface value
- Law 1: reflection goes from interface value to reflection object
- Law 2: reflection goes from reflection object back to interface value
- Law 3: to modify a reflection object, the value must be settable
- Interfaces inside values
- Nil handling, one table
- Reflection and performance
- When to use reflection, and when not to
- Common mistakes

## Prerequisites

- [reflect.Type and reflect.Value](../01.reflect-type-and-value/README.md)

## Practice

Solve the questions in [2.10 Practice](../README.md#210-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← reflect.Type and reflect.Value](../01.reflect-type-and-value/README.md) | [↑ Reflection](../README.md) | [Reflect iterators →](../03.reflect-iterators/README.md)
