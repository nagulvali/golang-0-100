# Secure coding

> **Level:** Advanced · **Reading time:** ~20 min · **Status:** ready
>
> Part of [03.pro](../../README.md) › [10.security](../README.md)

## Goal

By the end of this lesson you can write Go that resists attack: race-free, overflow-aware, with proper randomness, password hashing, cryptography, TLS, hardened HTTP servers and limits on every resource.

## Read the lesson

This lesson is written in full, with runnable examples and their output, in the topic README: **[1. Secure coding](../README.md#1-secure-coding)**. Every example there was built and run with Go 1.27.5; features that need a newer Go than 1.18 are marked with the version that added them.

## What it covers

- Think like an attacker first
- What Go protects you from, and what it does not
- Data races are security bugs
- Integer overflow and conversions
- Randomness
- Compare secrets in constant time
- Passwords: hash slowly, with a salt
- Cryptography: use the high-level tools
- TLS
- Harden the HTTP server
- CSRF: cross-site request forgery
- Cookies and sessions
- Errors and logs must not leak
- Denial of service: every resource needs a limit
- Files and the operating system
- `unsafe`, cgo and reflection
- Security tooling for your code
- Common mistakes

## Prerequisites

- [Anti-patterns](../../09.idiomatic-go/07.anti-patterns/README.md)

## Practice

Solve the questions in [1.19 Practice](../README.md#119-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Anti-patterns](../../09.idiomatic-go/07.anti-patterns/README.md) | [↑ Security](../README.md) | [Input validation and injection →](../02.input-validation-and-injection/README.md)
