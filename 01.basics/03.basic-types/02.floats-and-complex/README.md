# Floats and complex

> **Level:** Beginner · **Reading time:** ~10 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [03.basic-types](../README.md)

## Goal

By the end of this lesson you can explain **Floats and complex** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[2. Floats and complex numbers](../README.md#2-floats-and-complex-numbers)**.

- [2.1 float32 and float64](../README.md#21-float32-and-float64)
- [2.2 Float literals](../README.md#22-float-literals)
- [2.3 Precision: why 0.1 + 0.2 != 0.3](../README.md#23-precision-why-01--02--03)
- [2.4 Infinity, NaN and negative zero](../README.md#24-infinity-nan-and-negative-zero)
- [2.5 Rounding and the math package](../README.md#25-rounding-and-the-math-package)
- [2.6 Printing floats](../README.md#26-printing-floats)
- [2.7 Money and exact decimals](../README.md#27-money-and-exact-decimals)
- [2.8 Complex numbers](../README.md#28-complex-numbers)

## Key points

- `float32` (~7 digits) and `float64` (~16 digits) follow IEEE 754; prefer `float64`.
- `0.1 + 0.2 != 0.3` with variables: compare floats with a tolerance, never with `==`.
- Float division by zero gives `+Inf`, `-Inf` or `NaN`; `NaN != NaN`.
- `math.Floor`, `Ceil`, `Trunc`, `Round`, `RoundToEven`, `Mod`; `min`/`max` builtins since Go 1.21.
- Never use floats for money: use integer cents, a decimal library or `big.Rat`.
- `complex128` is the default complex type; use `complex`, `real`, `imag` and `math/cmplx`.

## Practice

- Check the [Common mistakes](../README.md#6-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#8-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Integers and overflow](../01.integers-and-overflow/README.md)

## Further reading

- [package math](https://pkg.go.dev/math)
- [What Every Computer Scientist Should Know About Floating-Point](https://docs.oracle.com/cd/E19957-01/806-3568/ncg_goldberg.html)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Integers and overflow](../01.integers-and-overflow/README.md) | [↑ Basic types](../README.md) | [Booleans →](../03.booleans/README.md)
