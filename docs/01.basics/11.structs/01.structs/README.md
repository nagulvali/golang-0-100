# Structs

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [11.structs](../README.md)

## Goal

By the end of this lesson you can explain **Structs** in your own words and use it confidently in Go code.

This lesson belongs to **Structs**: structs, embedding, tags and equality.

## Key points

- Declare with `type T struct { ... }`; prefer named-field literals.
- Structs are copied on assignment, but slice/map/pointer fields still share data.
- Capitalized fields are exported; JSON ignores unexported fields.
- `struct{}` takes zero bytes; field order affects padding.

## Prerequisites

- [When to use pointers](../../10.pointers/03.when-to-use-pointers/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [1. Structs](../README.md#1-structs)
- [1.2 Creating struct values](../README.md#12-creating-struct-values)
- [1.4 Structs are values (copying)](../README.md#14-structs-are-values-copying)
- [1.5 Pointers to structs and constructors](../README.md#15-pointers-to-structs-and-constructors)
- [1.6 Exported and unexported fields](../README.md#16-exported-and-unexported-fields)
- [1.9 Memory layout, alignment and padding](../README.md#19-memory-layout-alignment-and-padding)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/11.structs/01.structs/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← When to use pointers](../../10.pointers/03.when-to-use-pointers/README.md) | [↑ Structs](../README.md) | [Anonymous structs →](../02.anonymous-structs/README.md)
