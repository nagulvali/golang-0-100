# Project: Key-value store with a WAL

> **Level:** Advanced · **Reading time:** ~60 min (plus building it) · **Status:** ready · **Requires:** Go 1.25+
>
> Part of [03.pro](../../README.md) › [11.projects](../README.md)

## Goal

A TCP key-value server whose acknowledged writes survive `kill -9` and power cuts: a write-ahead log with CRC-32C checksums, torn-tail recovery, fsync policies and atomic snapshots.

## Read the full project

The complete spec, design, step-by-step milestones, all the code with tests, sample runs, edge cases and stretch goals are in the topic README: **[Project 1: Key-value store with a WAL](../README.md#project-1-key-value-store-with-a-wal)**. Every line of code there was built and tested with Go 1.27.5, including `go test -race` and short fuzzing runs.

## What is in the walkthrough

- Spec
- What you will practise
- Milestone 1: set up the module
- Milestone 2: the write-ahead log
- Milestone 3: test the log like a crash would
- Milestone 4: the store
- Milestone 5: test the store's crash behaviour
- Milestone 6: the TCP server
- Milestone 7: test the server over real TCP
- Milestone 8: the command
- Milestone 9: try it, and crash it
- Edge cases handled
- Stretch goals

## Prerequisites

- Finish the earlier topics in [03.pro](../../README.md).
- Read [How to work through a project](../README.md#how-to-work-through-a-project) first.

---

[← Dependency security](../../10.security/04.dependency-security/README.md) | [↑ Projects](../README.md) | [Interpreter for a tiny language →](../02.interpreter-for-a-tiny-language/README.md)
