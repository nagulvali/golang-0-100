# Minimal version selection

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [08.modules-in-depth](../README.md)

## Goal

By the end of this lesson you know how Go picks one version of every dependency with Minimal Version Selection, and what upgrades and downgrades do to the build.

> The hands-on parts use the [module lab](../README.md#the-module-lab-real-modules-on-your-disk): a fake module proxy on your disk. Set it up once.

## Read the lesson

This lesson is written in full, with runnable examples and their real output, in the topic README: **[2. Minimal version selection](../README.md#2-minimal-version-selection)**.

## What it covers

- The problem every package manager must solve
- The MVS rule
- Watch MVS work
- Inspecting the graph
- Upgrading moves other modules up too
- Downgrading can remove other modules
- The `go` line is a requirement too (Go 1.21+)
- `go`, `toolchain` and `GOTOOLCHAIN` explained
- Why your `go.mod` lists indirect dependencies
- `go.sum`: checksums, not a lock file
- Edge cases
- Common mistakes
- Practice

## Prerequisites

- [Semver and v2 paths](../01.semver-and-v2-paths/README.md)

## Practice

Solve the questions in [2.13 Practice](../README.md#213-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Semver and v2 paths](../01.semver-and-v2-paths/README.md) | [↑ Modules in depth](../README.md) | [Replace, exclude, retract →](../03.replace-exclude-retract/README.md)
