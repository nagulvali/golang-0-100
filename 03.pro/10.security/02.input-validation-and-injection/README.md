# Input validation and injection

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [10.security](../README.md)

## Goal

By the end of this lesson you can validate input at the boundary and close the classic injection holes: SQL, command, path traversal, XSS, header and log injection, and SSRF.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[2. Input validation and injection](../README.md#2-input-validation-and-injection)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Validate at the boundary, with allowlists
- Parse, don't validate
- Numbers
- Text: size, encoding, invisible characters
- JSON: strict decoding
- SQL injection
- Command injection
- Path traversal
- Cross-site scripting (XSS): use `html/template`
- Header, log and CRLF injection
- URLs, redirects and SSRF
- Other formats
- Fuzz your validators and parsers
- Common mistakes

## Prerequisites

- [Secure coding](../01.secure-coding/README.md)

## Practice

Solve the questions in [2.15 Practice](../README.md#215-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Secure coding](../01.secure-coding/README.md) | [↑ Security](../README.md) | [Secrets handling →](../03.secrets-handling/README.md)
