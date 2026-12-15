# Replace, exclude, retract

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [08.modules-in-depth](../README.md)

## Goal

By the end of this lesson you know how to swap a dependency's code with replace, hide versions with exclude, and withdraw your own bad releases with retract.

> The hands-on parts use the [module lab](../README.md#the-module-lab-real-modules-on-your-disk): a fake module proxy on your disk. Set it up once.

## Read the lesson

This lesson is written in full, with runnable examples and their real output, in the topic README: **[3. Replace, exclude, retract](../README.md#3-replace-exclude-retract)**.

## What it covers

- `replace`: use different code
- The rules of `replace`
- `exclude`: pretend a version does not exist
- Deprecating a whole module
- `retract`: withdrawing your own versions
- `ignore`: folders the go command should skip (Go 1.25+)
- `godebug` and `//go:debug`: keep old behaviour (Go 1.21+)
- Common mistakes
- Practice

## Prerequisites

- [Minimal version selection](../02.minimal-version-selection/README.md)

## Practice

Solve the questions in [3.9 Practice](../README.md#39-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Minimal version selection](../02.minimal-version-selection/README.md) | [↑ Modules in depth](../README.md) | [Workspaces →](../04.workspaces/README.md)
