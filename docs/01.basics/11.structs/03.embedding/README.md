# Embedding

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [11.structs](../README.md)

## Goal

By the end of this lesson you can explain **Embedding** in your own words and use it confidently in Go code.

This lesson belongs to **Structs**: structs, embedding, tags and equality.

## Key points

- Embedded fields promote their fields and methods to the outer struct.
- Shallower names win; same-depth conflicts fail only when used.
- Promoted fields can be set in literals since Go 1.27.
- Embedding is composition, not inheritance: no subtyping, no virtual dispatch.

## Prerequisites

- [Anonymous structs](../02.anonymous-structs/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [3. Embedding](../README.md#3-embedding)
- [3.1 Embedded fields and promotion](../README.md#31-embedded-fields-and-promotion)
- [3.2 Shadowing and name conflicts](../README.md#32-shadowing-and-name-conflicts)
- [3.3 Embedding pointers](../README.md#33-embedding-pointers)
- [3.4 Embedding is not inheritance](../README.md#34-embedding-is-not-inheritance)
- [3.5 Embedding interfaces in structs](../README.md#35-embedding-interfaces-in-structs)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/11.structs/03.embedding/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Anonymous structs](../02.anonymous-structs/README.md) | [↑ Structs](../README.md) | [Struct tags →](../04.struct-tags/README.md)
