# Method values and expressions

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [12.methods](../README.md)

## Goal

By the end of this lesson you can explain **Method values and expressions** in your own words and use it confidently in Go code.

This lesson belongs to **Methods**: methods, value vs pointer receivers, method values and expressions.

## Key points

- `x.M` is a method value: the receiver is bound when it is created.
- Value receivers are copied at that moment; pointer receivers are shared.
- `T.M` and `(*T).M` are method expressions taking the receiver as the first argument.
- Use them as callbacks, handlers and dispatch tables.

## Prerequisites

- [Value vs pointer receivers](../02.value-vs-pointer-receivers/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [3. Method values and expressions](../README.md#3-method-values-and-expressions)
- [3.2 When the receiver is captured](../README.md#32-when-the-receiver-is-captured)
- [3.3 Method expressions](../README.md#33-method-expressions)
- [3.4 Practical uses](../README.md#34-practical-uses)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/12.methods/03.method-values-and-expressions/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Value vs pointer receivers](../02.value-vs-pointer-receivers/README.md) | [↑ Methods](../README.md) | [Interfaces →](../../13.interfaces/01.interfaces/README.md)
