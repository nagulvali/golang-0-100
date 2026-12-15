# Struct tags

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [11.structs](../README.md)

## Goal

By the end of this lesson you can explain **Struct tags** in your own words and use it confidently in Go code.

This lesson belongs to **Structs**: structs, embedding, tags and equality.

## Key points

- Tags are `key:"value"` pairs separated by spaces; malformed tags are silently ignored, so run `go vet`.
- Read them with `reflect.StructTag.Get` / `Lookup`.
- JSON: rename, `-`, `omitempty`, `omitzero` *(Go 1.24+)*, `string`.
- `omitempty` never omits structs such as `time.Time`.

## Prerequisites

- [Embedding](../03.embedding/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [4. Struct tags](../README.md#4-struct-tags)
- [4.1 Syntax](../README.md#41-syntax)
- [4.2 Reading tags with reflect](../README.md#42-reading-tags-with-reflect)
- [4.3 JSON tags in depth](../README.md#43-json-tags-in-depth)
- [4.4 Other common tags](../README.md#44-other-common-tags)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/11.structs/04.struct-tags/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Embedding](../03.embedding/README.md) | [↑ Structs](../README.md) | [Comparison and equality →](../05.comparison-and-equality/README.md)
