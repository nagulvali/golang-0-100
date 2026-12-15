# Secrets handling

> **Level:** Advanced · **Reading time:** ~15 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [10.security](../README.md)

## Goal

By the end of this lesson you can load, pass, log and store secrets without leaking them through logs, errors, URLs, crash output, child processes, binaries or git.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[3. Secrets handling](../README.md#3-secrets-handling)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Where secrets should come from
- A `Secret` type that cannot leak by accident
- URLs, DSNs and errors that carry credentials
- Logging and tracing
- Panics and crash output
- Secrets in memory
- Leaks through child processes and the environment
- Secrets in the binary and in the build
- Keeping secrets out of git
- Storing and comparing secrets you issue
- Signing keys and rotation
- Secrets in tests and CI
- Common mistakes

## Prerequisites

- [Input validation and injection](../02.input-validation-and-injection/README.md)

## Practice

Solve the questions in [3.14 Practice](../README.md#314-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Input validation and injection](../02.input-validation-and-injection/README.md) | [↑ Security](../README.md) | [Dependency security →](../04.dependency-security/README.md)
