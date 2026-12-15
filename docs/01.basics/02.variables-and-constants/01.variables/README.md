# Variables

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [02.variables-and-constants](../README.md)

## Goal

By the end of this lesson you can explain **Variables** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[1. Variables](../README.md#1-variables)**.

- [1.1 Four ways to declare a variable](../README.md#11-four-ways-to-declare-a-variable)
- [1.2 Type inference: what type do I get?](../README.md#12-type-inference-what-type-do-i-get)
- [1.3 Short declaration `:=` in depth](../README.md#13-short-declaration--in-depth)
- [1.4 Assignment, multiple assignment and swapping](../README.md#14-assignment-multiple-assignment-and-swapping)
- [1.5 The blank identifier `_`](../README.md#15-the-blank-identifier-_)
- [1.6 Unused variables](../README.md#16-unused-variables)
- [1.7 Package-level variables](../README.md#17-package-level-variables)
- [1.8 Pointers to variables and `new`](../README.md#18-pointers-to-variables-and-new)
- [1.9 Naming variables](../README.md#19-naming-variables)

## Key points

- Four forms: `var x T`, `var x T = v`, `var x = v`, `x := v` (functions only).
- Untyped literals get default types: `int`, `float64`, `rune`, `complex128`, `string`, `bool`.
- `:=` needs at least one new name and reuses existing ones only in the same block.
- Multiple assignment evaluates the right side first: `a, b = b, a` swaps.
- `_` discards values; unused local variables do not compile.
- `new(T)` returns a pointer to a zero `T`; `new(expr)` works since Go 1.26.

## Practice

- Check the [Common mistakes](../README.md#5-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#7-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Scope and visibility](../../01.program-structure/03.scope-and-visibility/README.md)

## Further reading

- [Go spec: Variable declarations](https://go.dev/ref/spec#Variable_declarations)
- [Go spec: Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Scope and visibility](../../01.program-structure/03.scope-and-visibility/README.md) | [↑ Variables and constants](../README.md) | [Zero values →](../02.zero-values/README.md)
