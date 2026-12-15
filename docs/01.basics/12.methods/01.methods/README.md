# Methods

> **Level:** Beginner · **Reading time:** ~15 min · **Status:** done
>
> Part of [01.basics](../../../README.md) › [12.methods](../README.md)

## Goal

By the end of this lesson you can explain **Methods** in your own words and use it confidently in Go code.

This lesson belongs to **Methods**: methods, value vs pointer receivers, method values and expressions.

## Key points

- A method is a function with a receiver: `func (r T) M()`.
- Methods can be declared on any named type from your own package, not on built-in or foreign types.
- No overloading; `String() string` customizes printing.
- `type B A` drops methods, an alias keeps them; generic methods need Go 1.27+.

## Prerequisites

- [Comparison and equality](../../11.structs/05.comparison-and-equality/README.md)

## Read the lesson

The full lesson, with runnable examples, common mistakes and edge cases, is in the topic README:

- [1. Methods](../README.md#1-methods)
- [1.3 Which types can have methods?](../README.md#13-which-types-can-have-methods)
- [1.4 Methods on non-struct types](../README.md#14-methods-on-non-struct-types)
- [1.6 The String method](../README.md#16-the-string-method)
- [1.7 Defined types do not inherit methods](../README.md#17-defined-types-do-not-inherit-methods-aliases-do)
- [1.9 Generic methods (Go 1.27+)](../README.md#19-generic-methods-go-127)

Also see the topic's [Common mistakes](../README.md#common-mistakes), [Edge cases and gotchas](../README.md#edge-cases-and-gotchas) and [Practice questions](../README.md#practice-questions).

## Practice

- `examples/`: runnable programs, `go run ./docs/01.basics/12.methods/01.methods/examples/<name>` (to be added)
- `exercises/`: tasks with failing tests, solved with `go test` (to be added)
- `solutions/`: worked solutions (to be added)
- `quiz.md`: self-check questions (to be added)

## Further reading

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library documentation](https://pkg.go.dev/std)

---

[← Comparison and equality](../../11.structs/05.comparison-and-equality/README.md) | [↑ Methods](../README.md) | [Value vs pointer receivers →](../02.value-vs-pointer-receivers/README.md)
