# Scope and visibility

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [01.program-structure](../README.md)

## Goal

By the end of this lesson you can explain **Scope and visibility** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[3. Scope and visibility](../README.md#3-scope-and-visibility)**.

- [3.1 Blocks and scope](../README.md#31-blocks-and-scope)
- [3.2 Exported and unexported names](../README.md#32-exported-and-unexported-names)
- [3.3 Package scope versus file scope](../README.md#33-package-scope-versus-file-scope)
- [3.4 Predeclared names can be shadowed](../README.md#34-predeclared-names-can-be-shadowed)
- [3.5 Scope is not lifetime](../README.md#35-scope-is-not-lifetime)
- [3.6 Labels have their own scope](../README.md#36-labels-have-their-own-scope)
- [3.7 Internal packages](../README.md#37-internal-packages)

## Key points

- Scopes nest: universe, package, file (imports only), function, and the implicit blocks of `if`, `for`, `switch` and each `case`.
- A local name is visible from the end of its declaration to the end of its block.
- Upper-case first letter = exported (types, funcs, vars, consts, fields, methods). Everything else is package-private.
- Names starting with `_` or with letters that have no case (such as CJK) are unexported.
- Predeclared names like `len` and `true` can be shadowed; the 25 keywords cannot.
- Scope is about source text, lifetime is about memory: returning `&local` is safe.
- `internal/` directories hide whole packages from other modules.

## Practice

- Check the [Common mistakes](../README.md#4-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#6-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Comments and godoc](../02.comments-and-godoc/README.md)

## Further reading

- [Go spec: Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [Go spec: Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Comments and godoc](../02.comments-and-godoc/README.md) | [↑ Program structure](../README.md) | [Variables →](../../02.variables-and-constants/01.variables/README.md)
