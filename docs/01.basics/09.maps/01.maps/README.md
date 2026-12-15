# Maps

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [09.maps](../README.md)

## Goal

By the end of this lesson you can explain **Maps** in your own words and use it confidently in Go code.

This lesson belongs to **Maps**: maps, the comma-ok idiom and the maps package.

## Key points

- A map is an unordered `key → value` hash table with O(1) average lookups.
- Create with `make` or a literal; the zero value `nil` map can be read but writing to it panics.
- Keys must be comparable; interface keys can panic at run time.
- A missing key reads as the zero value, iteration order is random, and map elements are not addressable.
- Maps act like references and are not safe for concurrent writes.

## Prerequisites

- [Multidimensional](../../08.arrays-and-slices/06.multidimensional/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [1. Maps](../README.md#1-maps)
- [1.2 Creating maps](../README.md#12-creating-maps)
- [1.4 The nil map](../README.md#14-the-nil-map)
- [1.5 Which types can be keys?](../README.md#15-which-types-can-be-keys)
- [1.6 Looping over a map](../README.md#16-looping-over-a-map)
- [1.8 Map values are not addressable](../README.md#18-map-values-are-not-addressable)
- [1.10 Maps and concurrency](../README.md#110-maps-and-concurrency)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/09.maps/01.maps/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Multidimensional](../../08.arrays-and-slices/06.multidimensional/README.md) | [↑ Maps](../README.md) | [Comma-ok, delete and clear →](../02.comma-ok-delete-clear/README.md)
