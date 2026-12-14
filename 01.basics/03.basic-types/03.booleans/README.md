# Booleans

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [03.basic-types](../README.md)

## Goal

By the end of this lesson you can explain **Booleans** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[3. Booleans](../README.md#3-booleans)**.

## Key points

- `bool` is `true` or `false`; the zero value is `false`.
- No truthiness: `if n` does not compile, write `if n != 0`.
- No conversion between `bool` and numbers.
- `&&` and `||` short-circuit, which makes guards like `p != nil && *p > 0` safe.
- Use `a != b` as a boolean XOR; there is no ternary operator.
- `strconv.ParseBool` accepts only `1 t T TRUE true True 0 f F FALSE false False`.

## Practice

- Check the [Common mistakes](../README.md#6-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#8-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Floats and complex](../02.floats-and-complex/README.md)

## Further reading

- [Go spec: Boolean types](https://go.dev/ref/spec#Boolean_types)
- [Go spec: Logical operators](https://go.dev/ref/spec#Logical_operators)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Floats and complex](../02.floats-and-complex/README.md) | [↑ Basic types](../README.md) | [Operators and precedence →](../04.operators-and-precedence/README.md)
