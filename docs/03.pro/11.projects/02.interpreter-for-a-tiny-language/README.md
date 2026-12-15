# Project: Interpreter for a tiny language

> **Level:** Advanced · **Reading time:** ~60 min (plus building it) · **Status:** ready · **Requires:** Go 1.24+
>
> Part of [03.pro](../../README.md) › [11.projects](../README.md)

## Goal

A lexer, Pratt parser and tree-walking evaluator for Tiny, a small language with closures, that is safe to run untrusted programs: no input can crash, hang or exhaust the host.

## Read the full project

The complete spec, design, step-by-step milestones, all the code with tests, sample runs, edge cases and stretch goals are in the topic README: **[Project 2: Interpreter for a tiny language](../README.md#project-2-interpreter-for-a-tiny-language)**. Every line of code there was built and tested with Go 1.27.5, including `go test -race` and short fuzzing runs.

## What is in the walkthrough

- Spec
- What you will practise
- Milestone 1: set up the module
- Milestone 2: the lexer
- Milestone 3: the syntax tree
- Milestone 4: the parser
- Milestone 5: values and scopes
- Milestone 6: the evaluator
- Milestone 7: test the language
- Milestone 8: the command and the REPL
- Milestone 9: try it
- Milestone 10: measure it
- Edge cases handled
- Stretch goals

## Prerequisites

- Finish the earlier topics in [03.pro](../../README.md).
- Read [How to work through a project](../README.md#how-to-work-through-a-project) first.

---

[← Key-value store with a WAL](../01.key-value-store-with-wal/README.md) | [↑ Projects](../README.md) | [Profile and optimise a slow service →](../03.profile-and-optimise-a-slow-service/README.md)
