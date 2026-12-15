# os/exec and signals

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **os/exec and signals** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[18. os/exec and signals](../README.md#18-osexec-and-signals)**.

## What it covers

- Running a command
- No shell: arguments are passed as-is
- Exit codes and errors
- Input, output, working directory and environment
- Streaming output with pipes
- Timeouts and cancellation: `CommandContext`
- Receiving signals: `os/signal`
- Graceful shutdown with `signal.NotifyContext`
- Sending signals and other process control
- Common mistakes

## Prerequisites

- [flag](../17.flag/README.md)

## Practice

Solve the questions in [18.11 Practice](../README.md#1811-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← flag](../17.flag/README.md) | [↑ Standard library](../README.md) | [Crypto essentials →](../19.crypto-essentials/README.md)
