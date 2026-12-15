# Packages and imports

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [01.program-structure](../README.md)

## Goal

By the end of this lesson you can explain **Packages and imports** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[1. Packages and imports](../README.md#1-packages-and-imports)**.

- [1.1 The smallest Go program](../README.md#11-the-smallest-go-program)
- [1.2 What a package is](../README.md#12-what-a-package-is)
- [1.3 Modules and import paths](../README.md#13-modules-and-import-paths)
- [1.4 The five ways to import](../README.md#14-the-five-ways-to-import)
- [1.5 Unused imports are errors](../README.md#15-unused-imports-are-errors)
- [1.6 Order of declarations in a file](../README.md#16-order-of-declarations-in-a-file)
- [1.7 Program start-up: variables, init and main](../README.md#17-program-start-up-variables-init-and-main)
- [1.8 How a program ends](../README.md#18-how-a-program-ends)
- [1.9 Semicolons and gofmt](../README.md#19-semicolons-and-gofmt)
- [1.10 Which files belong to a package](../README.md#110-which-files-belong-to-a-package)

## Key points

- One directory is one package; a runnable program is `package main` with `func main()` (no parameters, no results).
- `go.mod` defines the module path; an import path is module path + directory.
- Five import forms: normal, grouped, alias, dot (`.`) and blank (`_`). Imports are per file.
- Unused imports and unused local variables are compile errors.
- Start-up order: imported packages, then package variables by dependency, then `init` functions, then `main`.
- `os.Exit` and `log.Fatal` skip deferred calls; returning from `main` stops all goroutines.
- Automatic semicolon insertion is why `{` must stay on the same line.

## Practice

- Check the [Common mistakes](../README.md#4-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#6-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Greeting CLI](../../../00.introduction/08.projects/01.greeting-cli/README.md)

## Further reading

- [Go spec: Packages](https://go.dev/ref/spec#Packages)
- [Go spec: Program initialization and execution](https://go.dev/ref/spec#Program_initialization_and_execution)
- [How to write Go code](https://go.dev/doc/code)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Greeting CLI](../../../00.introduction/08.projects/01.greeting-cli/README.md) | [↑ Program structure](../README.md) | [Comments and godoc →](../02.comments-and-godoc/README.md)
