# Comma-ok, delete and clear

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [09.maps](../README.md)

## Goal

By the end of this lesson you can explain **Comma-ok, delete and clear** in your own words and use it confidently in Go code.

This lesson belongs to **Maps**: maps, the comma-ok idiom and the maps package.

## Key points

- `v, ok := m[k]` tells a missing key apart from a stored zero value.
- `delete(m, k)` is a no-op for missing keys and nil maps.
- `clear(m)` *(Go 1.21+)* empties the map in place, including NaN keys.
- Deleting during `range` is safe; keys added during `range` may or may not be visited.

## Prerequisites

- [Maps](../01.maps/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [2. Comma-ok, delete and clear](../README.md#2-comma-ok-delete-and-clear)
- [2.1 The comma-ok idiom](../README.md#21-the-comma-ok-idiom)
- [2.2 delete](../README.md#22-delete)
- [2.3 clear](../README.md#23-clear)
- [2.4 Changing a map while looping over it](../README.md#24-changing-a-map-while-looping-over-it)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/09.maps/02.comma-ok-delete-clear/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Maps](../01.maps/README.md) | [↑ Maps](../README.md) | [The maps package →](../03.maps-package/README.md)
