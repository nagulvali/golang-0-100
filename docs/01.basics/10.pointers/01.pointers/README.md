# Pointers

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [10.pointers](../README.md)

## Goal

By the end of this lesson you can explain **Pointers** in your own words and use it confidently in Go code.

This lesson belongs to **Pointers**: pointers, new and make, and when a pointer is the right choice.

## Key points

- `&x` takes an address, `*p` reads or writes through it; the zero value is `nil`.
- Dereferencing nil panics.
- Go copies everything; pointers let a function change the caller's data.
- Only addressable values can have `&` applied (map elements never; composite literals yes).
- Returning `&local` is safe; there is no pointer arithmetic.

## Prerequisites

- [The maps package](../../09.maps/03.maps-package/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [1. Pointers](../README.md#1-pointers)
- [1.2 & and *](../README.md#12--and-)
- [1.3 The nil pointer](../README.md#13-the-nil-pointer)
- [1.4 Pointers and functions](../README.md#14-pointers-and-functions)
- [1.6 What can you take the address of?](../README.md#16-what-can-you-take-the-address-of)
- [1.8 Returning pointers to local variables](../README.md#18-returning-pointers-to-local-variables)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/10.pointers/01.pointers/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← The maps package](../../09.maps/03.maps-package/README.md) | [↑ Pointers](../README.md) | [new and make →](../02.new-and-make/README.md)
