# Private modules

> **Level:** Intermediate · **Reading time:** ~15 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [08.modules-in-depth](../README.md)

## Goal

By the end of this lesson you know how to fetch modules from private servers with GOPRIVATE, GONOPROXY, GONOSUMDB, git credentials and GOAUTH.

> The hands-on parts use the [module lab](../README.md#the-module-lab-real-modules-on-your-disk): a fake module proxy on your disk. Set it up once.

## Read the lesson

This lesson is written in full, with runnable examples and their real output, in the topic README: **[6. Private modules](../README.md#6-private-modules)**.

## What it covers

- How the go command downloads a module
- What goes wrong without configuration
- `GOPRIVATE`, `GONOPROXY`, `GONOSUMDB`
- The `GOPROXY` list in detail
- Authentication: letting `git` reach private repositories
- Private modules in CI and Docker
- Running your own module proxy
- Vanity import paths
- Common mistakes
- Practice

## Prerequisites

- [Vendoring](../05.vendoring/README.md)

## Practice

Solve the questions in [6.10 Practice](../README.md#610-practice), then check yourself against the topic's [summary](../README.md#summary).

---

[← Vendoring](../05.vendoring/README.md) | [↑ Modules in depth](../README.md) | [Tool directive →](../07.tool-directive/README.md)
