# Runes, Bytes, and Unicode in Go

## Introduction

This chapter explains how Go represents textual data: bytes, runes (Unicode code points), and UTF-8 encoding. Understanding their differences, how they relate, and practical patterns for working with them is essential for correct string handling, text processing, and internationalization.

We'll cover representation, iteration, conversion, common utilities, normalization, performance considerations, and best practices.

## Why this matters

Incorrect handling of Unicode and encodings leads to bugs such as broken substring operations, invalid byte sequences, and security issues. Go's standard library provides solid building blocks (`unicode/utf8`, `unicode`, `bytes`, `strings`, `strconv`) — learn their correct usage to write robust software.

## Learning objectives

- Distinguish between `byte`, `rune`, and `string` in Go
- Understand UTF-8 encoding and how runes are encoded as bytes
- Iterate over strings safely and convert between `string`, `[]byte`, and `[]rune`
- Use `unicode/utf8` and `unicode` packages for decoding and classification
- Normalize Unicode with `golang.org/x/text/unicode/norm`
- Handle common tasks: counting runes, slicing by runes, trimming, validating UTF-8
- Apply performance-aware patterns for large text processing

## Core concepts

- `byte` is an alias for `uint8`; represents a raw 8-bit value.
- `rune` is an alias for `int32`; represents a Unicode code point (e.g., 'π' = U+03C0).
- `string` is an immutable sequence of bytes and is conventionally UTF-8 encoded.

UTF-8 is a variable-length encoding where each Unicode code point (rune) is encoded using 1 to 4 bytes.

Example mappings:

- ASCII characters: 1 byte (e.g., 'A')
- Latin letters with diacritics or many emoji: multiple bytes (e.g., 'é' = 2 bytes, '🌍' = 4 bytes)

## Inspecting strings: bytes vs runes

```go
s := "Go 🌍"
fmt.Println(len(s))                    // byte length
fmt.Println(utf8.RuneCountInString(s)) // rune count

for i := 0; i < len(s); {
	r, size := utf8.DecodeRuneInString(s[i:])
	fmt.Printf("pos=%d rune=%c size=%d\n", i, r, size)
	i += size
}

// Or using range which decodes runes for you
for i, r := range s { fmt.Printf("pos=%d rune=%c\n", i, r) }
```

Notes:

- Indexing a string with `s[i]` yields the i'th byte (not rune).
- Converting `[]rune(s)` produces a slice of runes (copies data) allowing rune-based indexing and safe slicing by rune indices.

## Common operations and patterns

1. Counting runes and bytes:

```go
bytesLen := len(s)
runesLen := utf8.RuneCountInString(s)
```

2. Safe substring by rune indices:

```go
func SubstringByRunes(s string, start, end int) string {
	r := []rune(s)
	if start < 0 { start = 0 }
	if end > len(r) { end = len(r) }
	return string(r[start:end])
}
```

3. Iteration: prefer `for i, r := range s` for rune-aware iteration.

4. Decoding manually using `unicode/utf8` for streaming or partial buffer processing.

5. Validate UTF-8:

```go
if !utf8.ValidString(s) {
	// handle invalid UTF-8 (sanitize or reject)
}
```

6. Replace invalid UTF-8 sequences:

```go
s = strings.ToValidUTF8(s, "\uFFFD") // replace invalid bytes with replacement char
```

## Conversions and zero-copy considerations

- `[]byte(s)` copies string bytes into a new slice; `string([]byte)` copies bytes back into a new string.
- Converting to `[]rune` copies and decodes runes (useful when you need rune indexing).
- Zero-copy conversions via `unsafe` exist but are advanced and risky — avoid unless benchmarked and necessary.

Example copies:

```go
bs := []byte(s)
rs := []rune(s)
```

## Unicode classification and transformation

- Use the `unicode` package to test rune properties: `unicode.IsLetter`, `unicode.IsDigit`, `unicode.IsSpace`, `unicode.ToUpper`, `unicode.ToLower`.
- Use `unicode/utf8` for decoding/encoding runes and `utf8.RuneLen` to know encoded size.

Example: iterate and classify

```go
for _, r := range s {
	if unicode.IsLetter(r) { /* ... */ }
}
```

## Normalization (canonical equivalence)

Unicode texts may be canonically equivalent yet have different byte representations (composed vs decomposed forms). Normalize when comparing or storing text using `golang.org/x/text/unicode/norm`.

```go
import "golang.org/x/text/unicode/norm"

if norm.NFC.String(a) == norm.NFC.String(b) { /* equal */ }
```

Normalization forms: NFC (compose), NFD (decompose), NFKC/NFKD (compatibility forms).

## Performance considerations

- Converting between `string` and `[]byte` allocates and copies; avoid unnecessary conversions in hot paths.
- Using `[]rune` allocates and decodes all runes — expensive for large strings. Use only when you need rune indexing or mutation semantics.
- Use streaming/reader approaches (`bufio.Reader`, `transform` from x/text) to process large inputs without full copying.
- Preallocate buffers when building large strings: `var b strings.Builder; b.Grow(n)`.

## Common utilities and helper functions

1. Count occurrences of a rune:

```go
func CountRune(s string, target rune) int {
	cnt := 0
	for _, r := range s { if r == target { cnt++ } }
	return cnt
}
```

2. Replace or remove runes efficiently (using `strings.Map` or manual builder):

```go
strings.Map(func(r rune) rune { if r == '\u200B' { return -1 }; return r }, s)
```

3. Stream decode runes from a byte stream:

```go
r := bufio.NewReader(io.ReaderFromSource)
for {
	ru, size, err := r.ReadRune()
	if err != nil { break }
	// use ru
}
```

## Slicing and mutation patterns

- To mutate characters, convert to `[]rune`, modify, then convert back to string.

```go
r := []rune(s)
r[0] = 'Å'
s2 := string(r)
```

- For byte-level manipulations (binary data, ASCII-only), use `[]byte` to mutate in place.

## Security and robustness

- Validate or sanitize external input: check `utf8.ValidString` and reject or clean invalid sequences.
- Limit input size before decoding to avoid DoS via very large payloads.
- Be careful when concatenating user input into strings used in regex or format patterns.

## Interop with other systems

- JSON and many protocols expect UTF-8. Confirm encoding when interfacing with external systems.
- When keys in maps or identifiers must be canonical, normalize them (NFC) before using.

## Best practices

- Treat `string` as immutable UTF-8 byte sequence by default.
- Use `range` for rune-aware iteration; use `utf8` functions for streaming or partial-buffer decoding.
- Convert to `[]rune` only when you need random access by rune or mutation; avoid for large datasets.
- Use `strings.Builder` or `bytes.Buffer` for building strings; call `Grow` when possible.
- Normalize before comparing or storing Unicode text when canonical equivalence matters.

## Summary

Runes, bytes, and Unicode are foundational for correct text processing in Go. This guide covered representation, decoding, indexing, conversion, normalization, performance, and common patterns for safe and efficient text handling.

## References

- `unicode/utf8` package: https://pkg.go.dev/unicode/utf8
- `unicode` package: https://pkg.go.dev/unicode
- `golang.org/x/text/unicode/norm` for normalization
