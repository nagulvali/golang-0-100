# Value vs pointer receivers

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [12.methods](../README.md)

## Goal

By the end of this lesson you can explain **Value vs pointer receivers** in your own words and use it confidently in Go code.

This lesson belongs to **Methods**: methods, value vs pointer receivers, method values and expressions.

## Key points

- Value receivers get a copy; pointer receivers can modify the original.
- Go adds `&` / `*` automatically, but `&` needs an addressable value.
- Method set of `T` = value methods; `*T` = all methods.
- Be consistent: if any method needs a pointer receiver, use pointers for all.

## Prerequisites

- [Methods](../01.methods/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [2. Value vs pointer receivers](../README.md#2-value-vs-pointer-receivers)
- [2.2 Automatic & and * when calling](../README.md#22-automatic--and--when-calling)
- [2.4 Method sets](../README.md#24-method-sets)
- [2.5 Nil receivers](../README.md#25-nil-receivers)
- [2.6 How to choose](../README.md#26-how-to-choose)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/12.methods/02.value-vs-pointer-receivers/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Methods](../01.methods/README.md) | [↑ Methods](../README.md) | [Method values and expressions →](../03.method-values-and-expressions/README.md)
