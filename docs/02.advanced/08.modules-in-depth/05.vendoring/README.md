# Vendoring

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [08.modules-in-depth](../README.md)

## Goal

By the end of this lesson you know how to copy dependencies into vendor/ for offline, reviewable builds, and keep it in sync.

> The hands-on parts use the [module lab](../README.md#the-module-lab-real-modules-on-your-disk): a fake module proxy on your disk. Set it up once.

## Read the lesson

This lesson is written in full, with runnable examples and their real output, in the topic README: **[5. Vendoring](../README.md#5-vendoring)**.

## What it covers

- What vendoring is
- `go mod vendor`
- When the vendor folder is used
- Keeping `vendor/` in sync
- What is (and is not) copied
- The big gotcha: editing vendored code
- Common mistakes
- Practice

## Prerequisites

- [Workspaces](../04.workspaces/README.md)

## Practice

Solve the questions in [5.8 Practice](../README.md#58-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Workspaces](../04.workspaces/README.md) | [↑ Modules in depth](../README.md) | [Private modules →](../06.private-modules/README.md)
