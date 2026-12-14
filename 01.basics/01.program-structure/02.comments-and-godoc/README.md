# Comments and godoc

> **Level:** Beginner · **Reading time:** ~5 min · **Status:** ready
>
> Part of [01.basics](../../../README.md) › [01.program-structure](../README.md)

## Goal

By the end of this lesson you can explain **Comments and godoc** in your own words and use it confidently in Go code.

## Read the lesson

The full lesson, with runnable examples and their output, is in the topic README: **[2. Comments and godoc](../README.md#2-comments-and-godoc)**.

- [2.1 Two kinds of comments](../README.md#21-two-kinds-of-comments)
- [2.2 Doc comments](../README.md#22-doc-comments)
- [2.3 Doc comment syntax](../README.md#23-doc-comment-syntax)
- [2.4 Reading docs with go doc](../README.md#24-reading-docs-with-go-doc)
- [2.5 Directives: comments the toolchain reads](../README.md#25-directives-comments-the-toolchain-reads)
- [2.6 Testable examples](../README.md#26-testable-examples)

## Key points

- `//` line comments and `/* */` block comments; block comments do not nest.
- A doc comment sits directly above a declaration with no blank line, and starts with the name it documents.
- Doc syntax (Go 1.19+): paragraphs, `# Headings`, lists, indented code blocks, `[Name]` links.
- `go doc pkg.Name` reads docs offline; pkg.go.dev renders them online.
- Directives such as `//go:build`, `//go:generate`, `//go:embed` have no space after `//`.
- `Example` functions with `// Output:` are run by `go test`, so docs never go stale.

## Practice

- Check the [Common mistakes](../README.md#4-common-mistakes) table for this lesson's pitfalls.
- Solve the questions in [Practice](../README.md#6-practice).
- Type every example from the lesson yourself and run it with `go run .` before reading the output.

## Prerequisites

- [Packages and imports](../01.packages-and-imports/README.md)

## Further reading

- [Go Doc Comments](https://go.dev/doc/comment)
- [Testable examples](https://go.dev/blog/examples)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)

---

[← Packages and imports](../01.packages-and-imports/README.md) | [↑ Program structure](../README.md) | [Scope and visibility →](../03.scope-and-visibility/README.md)
