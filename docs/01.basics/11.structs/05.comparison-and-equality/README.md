# Comparison and equality

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [11.structs](../README.md)

## Goal

By the end of this lesson you can explain **Comparison and equality** in your own words and use it confidently in Go code.

This lesson belongs to **Structs**: structs, embedding, tags and equality.

## Key points

- A struct is comparable when all its fields are; `==` compares field by field.
- Slice, map or func fields make `==` a compile error; `any` fields can panic.
- Use an `Equal` method, `slices.Equal` or `reflect.DeepEqual` otherwise.
- `_ [0]func()` makes a struct deliberately non-comparable.

## Prerequisites

- [Struct tags](../04.struct-tags/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [5. Comparison and equality](../README.md#5-comparison-and-equality)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/11.structs/05.comparison-and-equality/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Struct tags](../04.struct-tags/README.md) | [↑ Structs](../README.md) | [Methods →](../../12.methods/01.methods/README.md)
