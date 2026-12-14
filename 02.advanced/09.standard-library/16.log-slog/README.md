# log/slog

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **log/slog** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[16. log/slog](../README.md#16-logslog)**.

## What it covers

- The classic `log` package in two minutes
- slog basics
- JSON output, levels and the default logger
- Attributes: typed, grouped and reused
- Child loggers: `With` and `WithGroup`
- Changing the level at run time: `LevelVar`
- `ReplaceAttr`: rename, redact and reformat
- `LogValuer`: types that control how they are logged
- Source locations, context and multiple handlers
- Writing a custom handler
- Performance tips
- Common mistakes

## Prerequisites

- [text/template and html/template](../15.text-and-html-templates/README.md)

## Practice

Solve the questions in [16.13 Practice](../README.md#1613-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← text/template and html/template](../15.text-and-html-templates/README.md) | [↑ Standard library](../README.md) | [flag →](../17.flag/README.md)
