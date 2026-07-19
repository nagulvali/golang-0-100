# Strings in Go

## Introduction

Strings are one of the most-used types in Go. They represent immutable sequences of bytes and are the primary way to handle textual data. Because strings in Go are byte sequences, it's crucial to understand the relationship between bytes, runes (Unicode code points), and UTF-8 encoding when working with text.

This guide covers string basics, byte vs rune semantics, common functions and packages, performance patterns, Unicode handling, and practical examples you will use daily.

## Why this matters

Text processing is everywhere: configuration, I/O, network protocols, logs, user interfaces. Mistakes with encodings, slicing, and iteration cause bugs and security issues. Knowing idiomatic patterns in Go leads to safer, faster, and more maintainable code.

## Learning objectives

- Understand string immutability and zero value
- Distinguish bytes vs runes vs UTF-8 and count/iterate correctly
- Use `strings`, `bytes`, `unicode`, `unicode/utf8`, `strconv`, `regexp` effectively
- Choose efficient builders (`strings.Builder`, `bytes.Buffer`) for concatenation
- Convert safely between `string`, `[]byte`, and `[]rune`
- Handle trimming, splitting, searching, replacing, and case conversions
- Be aware of performance and memory implications
- Handle Unicode normalization and advanced needs

## Basics: type, zero value, and immutability

A Go `string` is a read-only slice of bytes. The zero value is an empty string `""`.

```go
var s string
fmt.Println(s == "") // true
```

Strings are immutable — operations that appear to modify a string instead produce new strings. Avoid repeated concatenation in loops; use a builder instead.

## Literals: interpreted and raw

- Interpreted string literal: `"Hello\n"` — supports escape sequences.
- Raw string literal: `` `Raw\nno-escapes` `` — backquotes, no escaping, can include newlines.

```go
raw := `line1
line2`
fmt.Println(raw)
```

## Bytes, Runes, and UTF-8

- A byte is 8 bits and holds raw data.
- A rune is an alias for `int32` and represents a Unicode code point.
- Go strings are UTF-8 encoded by convention; indexing a string returns a byte, not a rune.

Important functions:

- `utf8.RuneCountInString(s)` — number of runes in `s` (O(n)).
- `utf8.DecodeRuneInString(s)` — decode first rune and its width.
- `[]rune(s)` — converts string to runes (copy of runes).
- `[]byte(s)` — converts string to bytes (copy).

Examples:

```go
s := "Go 🌍"
fmt.Println(len(s))                // bytes
fmt.Println(utf8.RuneCountInString(s)) // runes
for i := 0; i < len(s); {
	r, size := utf8.DecodeRuneInString(s[i:])
	fmt.Printf("%d: %c (size=%d)\n", i, r, size)
	i += size
}
```

## Indexing and slicing

Indexing (`s[i]`) returns a byte. Slicing uses byte indices and may split a multi-byte rune if not careful.

To safely slice by rune index, convert to `[]rune` first or use `utf8` to find rune boundaries.

```go
// unsafe to slice by rune without conversion
sub := string([]rune(s)[1:3])
```

## Concatenation and builders

- For small numbers of concatenations, `a + b + c` is fine.
- For repeated concatenation (e.g., in loops), use `strings.Builder` or `bytes.Buffer`.

strings.Builder example:

```go
var b strings.Builder
b.WriteString("a")
b.WriteString("b")
s := b.String()
```

Why prefer `strings.Builder`:

- Avoids repeated allocations
- Efficient when building large strings

Alternative: `bytes.Buffer` (useful when mixing byte operations).

## Common `strings` package functions

- `strings.Contains`, `ContainsAny`
- `strings.HasPrefix`, `strings.HasSuffix`
- `strings.Index`, `LastIndex`, `IndexRune`
- `strings.Split`, `SplitN`, `Fields` (splits on whitespace)
- `strings.Join`
- `strings.Trim`, `TrimSpace`, `TrimPrefix`, `TrimSuffix`
- `strings.ToLower`, `ToUpper`, `ToTitle` (use for ASCII; for Unicode-aware case mapping, see `strings.ToUpper`/`ToLower` which are Unicode-aware)
- `strings.ReplaceAll`, `Replace` (with count)
- `strings.Repeat`, `Count`
- `strings.EqualFold` for case-insensitive equality

Examples:

```go
if strings.HasPrefix(s, "http") { /* ... */ }
parts := strings.SplitN(s, ":", 2)
clean := strings.TrimSpace(s)
lower := strings.ToLower(s)
```

## Searching and matching

- For simple substring searches, `strings.Index` is efficient.
- For complex patterns, use `regexp` (regular expressions). Precompile `regexp.MustCompile` for repeated use.

```go
re := regexp.MustCompile(`\b\w+@\w+\.\w+\b`)
emails := re.FindAllString(text, -1)
```

## Conversions: `strconv`, `fmt`, and numeric parsing

- `strconv.Itoa`, `Atoi` for int-string conversions
- `strconv.ParseBool`, `ParseFloat`, `ParseInt`, `FormatFloat` etc.
- `fmt.Sprintf` for general-purpose formatting (slower than `strconv` for hot paths)

Examples:

```go
i := 42
s := strconv.Itoa(i)
n, err := strconv.Atoi(s)
```

## Bytes vs strings: conversions and performance

- Converting `string`→`[]byte` or `[]byte`→`string` allocates and copies data.
- For zero-copy conversions, `unsafe` tricks exist but are not recommended without careful justification.
- When repeatedly manipulating binary data, prefer `[]byte` and `bytes.Buffer`.

Examples:

```go
b := []byte(s) // copies
s2 := string(b) // copies
```

## Unicode and normalization

- Go uses UTF-8 but does not perform Unicode normalization automatically. For canonical equivalence (e.g., combining accents), use `golang.org/x/text/unicode/norm`.
- Use `unicode` package for properties (e.g., `unicode.IsLetter`, `unicode.IsSpace`).

## Reversing a string (rune-aware)

```go
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
```

## Common utilities

1. Trim and normalize whitespace:

```go
func NormalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
```

2. Safe substring by rune indexes:

```go
func SubstringByRunes(s string, start, end int) string {
	r := []rune(s)
	if start < 0 { start = 0 }
	if end > len(r) { end = len(r) }
	return string(r[start:end])
}
```

3. Reverse bytes (fast for ASCII/binary):

```go
func ReverseBytes(b []byte) { for i, j := 0, len(b)-1; i<j; i, j = i+1, j-1 { b[i], b[j] = b[j], b[i] } }
```

## Performance tips

- Avoid repeated `s += x` in loops; use `strings.Builder`.
- Prefer `strings.Index` over regex when searching simple substrings.
- Convert to `[]byte` only when you need to mutate or use `bytes` operations heavily.
- Preallocate builders with `b.Grow(n)` when you can estimate size.
- Use `bytes.Buffer` if you must mix bytes and strings frequently.

## Concurrency

Strings are immutable and safe to read concurrently. Concurrent writes are irrelevant because strings can't be mutated; however, if multiple goroutines build or assemble strings into shared buffers, synchronize access to the builder/buffer.

## JSON and encoding

- Strings marshal to JSON as usual. Ensure proper escaping for embedding into other formats.

## Security considerations

- Be careful with untrusted input used in `fmt.Sprintf` or `regexp` to avoid ReDoS (Regular Expression Denial of Service) — prefer well-constructed regexes and timeouts where appropriate.
- When using `strconv.Parse*`, always handle errors.

## Best practices

- Prefer `strings.Builder` for building strings in hot paths.
- Use `utf8` and `rune` conversion when working with Unicode-aware algorithms.
- Avoid unsafe zero-copy conversions unless you have a measured performance need and understand the consequences.
- Use `strings` package utilities for common operations instead of manual looping.

## Summary

This chapter covers strings thoroughly: immutability, byte vs rune semantics, iteration, safe slicing, builders, common `strings`/`bytes`/`unicode`/`utf8` functions, regex usage, conversions, performance, concurrency, and best practices. Master these topics to handle text reliably and efficiently in Go.

## References

- `strings` package: https://pkg.go.dev/strings
- `unicode/utf8`: https://pkg.go.dev/unicode/utf8
- `golang.org/x/text/unicode/norm` for normalization
