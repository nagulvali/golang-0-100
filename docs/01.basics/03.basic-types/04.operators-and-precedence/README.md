# Operators and precedence

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [03.basic-types](../README.md)

## Goal

By the end of this lesson you can explain **Operators and precedence** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[4. Operators and precedence](../README.md#4-operators-and-precedence)**.

- [4.1 Arithmetic operators](../README.md#41-arithmetic-operators)
- [4.2 Comparison operators](../README.md#42-comparison-operators)
- [4.3 Logical operators](../README.md#43-logical-operators)
- [4.4 Bitwise operators and shifts](../README.md#44-bitwise-operators-and-shifts)
- [4.5 Assignment operators, ++ and --](../README.md#45-assignment-operators--and---)
- [4.6 Precedence table](../README.md#46-precedence-table)
- [4.7 Order of evaluation](../README.md#47-order-of-evaluation)
- [4.8 Things Go does not have](../README.md#48-things-go-does-not-have)

## Key points

- Both operands of a binary operator must have the same type; untyped constants adapt.
- Bitwise: `& | ^ &^ << >>`, unary `^` flips bits; shifting past the width gives 0, a negative count panics.
- Five precedence levels: `* / % << >> & &^`, `+ - | ^`, comparisons, `&&`, `||`.
- `1 << 2 + 1` is 5 in Go (8 in C), and `x&1 == 0` works without parentheses.
- `++` and `--` are statements, postfix only.
- Calls in an expression are evaluated left to right.

## Practice

- Check the [Common mistakes](../README.md#6-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#8-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Booleans](../03.booleans/README.md)

## Further reading

- [Go spec: Operators](https://go.dev/ref/spec#Operators)
- [Go spec: Order of evaluation](https://go.dev/ref/spec#Order_of_evaluation)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Booleans](../03.booleans/README.md) | [↑ Basic types](../README.md) | [Type conversion →](../05.type-conversion/README.md)
