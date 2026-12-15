# The maps package

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [09.maps](../README.md)

## Goal

By the end of this lesson you can explain **The maps package** in your own words and use it confidently in Go code.

This lesson belongs to **Maps**: maps, the comma-ok idiom and the maps package.

## Key points

- `maps.Clone`, `Copy`, `Equal`, `EqualFunc`, `DeleteFunc` *(Go 1.21+)*.
- `maps.Keys`, `Values`, `All`, `Collect`, `Insert` return or take iterators *(Go 1.23+)*.
- `slices.Sorted(maps.Keys(m))` gives sorted keys.
- `Clone` is shallow; `Copy` into a nil map panics.

## Prerequisites

- [Comma-ok, delete and clear](../02.comma-ok-delete-clear/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [3. The maps package](../README.md#3-the-maps-package)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/09.maps/03.maps-package/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Comma-ok, delete and clear](../02.comma-ok-delete-clear/README.md) | [↑ Maps](../README.md) | [Pointers →](../../10.pointers/01.pointers/README.md)
