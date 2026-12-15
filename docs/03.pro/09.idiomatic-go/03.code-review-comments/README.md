# Code review comments

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [09.idiomatic-go](../README.md)

## Goal

By the end of this lesson you can apply the review rules experienced Go reviewers check for, from contexts and error strings to goroutine lifetimes and line of sight.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Code review comments](../README.md#3-code-review-comments)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Let the tools review first
- Comment sentences
- Contexts
- Copying values that must not be copied
- Crypto rand
- Declaring empty slices
- Don't panic
- Error strings
- Examples
- Goroutine lifetimes
- Handle errors
- Imports
- In-band errors
- Indent error flow (line of sight)
- Interfaces belong to the consumer
- Line length
- Named result parameters
- Package comments
- Pass values
- Receiver names and types
- Synchronous functions
- Useful test failures
- Variable names
- More items reviewers often raise

## Prerequisites

- [Naming](../02.naming/README.md)

## Practice

Solve the questions in [3.25 Practice](../README.md#325-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Naming](../02.naming/README.md) | [↑ Idiomatic Go](../README.md) | [Project layout →](../04.project-layout/README.md)
