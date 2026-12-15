# When to use pointers

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [10.pointers](../README.md)

## Goal

By the end of this lesson you can explain **When to use pointers** in your own words and use it confidently in Go code.

This lesson belongs to **Pointers**: pointers, new and make, and when a pointer is the right choice.

## Key points

- Pointers: to mutate, to share, for large or no-copy types, for optional values and recursive types.
- Values: for small, immutable, comparable data.
- Slices, maps, channels, funcs and interfaces already share their data.
- Return a new slice instead of taking `*[]T`; never use `*interface`.

## Prerequisites

- [new and make](../02.new-and-make/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [3. When to use pointers](../README.md#3-when-to-use-pointers)
- [3.2 Use a pointer when...](../README.md#32-use-a-pointer-when)
- [3.3 Use a value when...](../README.md#33-use-a-value-when)
- [3.4 Types that already contain pointers](../README.md#34-types-that-already-contain-pointers)
- [3.6 Decision table](../README.md#36-decision-table)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/10.pointers/03.when-to-use-pointers/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← new and make](../02.new-and-make/README.md) | [↑ Pointers](../README.md) | [Structs →](../../11.structs/01.structs/README.md)
