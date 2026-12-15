# Semver and v2 paths

> **Level:** Intermediate · **Reading time:** ~20 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [08.modules-in-depth](../README.md)

## Goal

By the end of this lesson you know what Go module versions mean, how pseudo-versions and version queries work, and how v2+ modules get a new import path.

> The hands-on parts use the [module lab](../README.md#the-module-lab-real-modules-on-your-disk): a fake module proxy on your disk. Set it up once.

## Read the lesson

This lesson is written in full, with runnable examples and their real output, in the topic README: **[1. Semver and v2 paths](../README.md#1-semver-and-v2-paths)**.

## What it covers

- What a module version looks like
- Pre-releases and build metadata
- v0 and v1: the promise
- Pseudo-versions: versions for commits without a tag
- Version queries: what you can put after `@`
- The import compatibility rule
- Using v1 and v2 side by side
- Releasing v2 of your own module
- Upgrading your code to someone's v2
- `+incompatible` and `gopkg.in`
- Edge cases
- Common mistakes
- Practice

## Prerequisites

- [Assertion libraries](../../07.advanced-testing/12.assertion-libraries/README.md)

## Practice

Solve the questions in [1.13 Practice](../README.md#113-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Assertion libraries](../../07.advanced-testing/12.assertion-libraries/README.md) | [↑ Modules in depth](../README.md) | [Minimal version selection →](../02.minimal-version-selection/README.md)
