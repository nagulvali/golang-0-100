# Strings, runes and bytes

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)
>
> **Go version:** written for Go 1.27 (current stable). Features that need a newer Go than 1.18 are marked like this: *(Go 1.24+)*.

## Goal

How Go represents text: strings, UTF-8, runes and bytes.

After this topic you know exactly what `len("héllo")` returns and why, can loop over text correctly, convert between `string`, `[]byte` and `[]rune`, use the `strings` and `strconv` packages fluently, and avoid the classic Unicode bugs.

## Contents

- [1. Strings and UTF-8](#1-strings-and-utf-8)
  - [1.1 A string is a read-only slice of bytes](#11-a-string-is-a-read-only-slice-of-bytes)
  - [1.2 String literals](#12-string-literals)
  - [1.3 How UTF-8 works](#13-how-utf-8-works)
  - [1.4 len, indexing and slicing work on bytes](#14-len-indexing-and-slicing-work-on-bytes)
  - [1.5 Looping over a string](#15-looping-over-a-string)
  - [1.6 Invalid UTF-8](#16-invalid-utf-8)
  - [1.7 Comparing and concatenating](#17-comparing-and-concatenating)
  - [1.8 Strings share memory](#18-strings-share-memory)
  - [1.9 What a rune is not: characters and normalisation](#19-what-a-rune-is-not-characters-and-normalisation)
- [2. Runes and bytes](#2-runes-and-bytes)
  - [2.1 byte and rune](#21-byte-and-rune)
  - [2.2 Rune literals and escapes](#22-rune-literals-and-escapes)
  - [2.3 Converting between string, \[\]byte and \[\]rune](#23-converting-between-string-byte-and-rune)
  - [2.4 The unicode/utf8 package](#24-the-unicodeutf8-package)
  - [2.5 The unicode package](#25-the-unicode-package)
  - [2.6 Modifying text](#26-modifying-text)
  - [2.7 Printing bytes and runes](#27-printing-bytes-and-runes)
  - [2.8 The bytes package](#28-the-bytes-package)
- [3. The strings package](#3-the-strings-package)
  - [3.1 Searching](#31-searching)
  - [3.2 Splitting and joining](#32-splitting-and-joining)
  - [3.3 Cutting](#33-cutting)
  - [3.4 Trimming](#34-trimming)
  - [3.5 Changing case and comparing](#35-changing-case-and-comparing)
  - [3.6 Replacing and mapping](#36-replacing-and-mapping)
  - [3.7 Building strings efficiently](#37-building-strings-efficiently)
  - [3.8 Iterators](#38-iterators)
  - [3.9 strings.Reader](#39-stringsreader)
  - [3.10 strings package cheat sheet](#310-strings-package-cheat-sheet)
- [4. strconv](#4-strconv)
  - [4.1 Itoa and Atoi](#41-itoa-and-atoi)
  - [4.2 ParseInt and ParseUint](#42-parseint-and-parseuint)
  - [4.3 ParseFloat and ParseBool](#43-parsefloat-and-parsebool)
  - [4.4 Handling errors](#44-handling-errors)
  - [4.5 Formatting numbers](#45-formatting-numbers)
  - [4.6 Quoting](#46-quoting)
  - [4.7 Append functions](#47-append-functions)
  - [4.8 strconv or fmt?](#48-strconv-or-fmt)
- [5. Common mistakes](#5-common-mistakes)
- [6. Summary](#6-summary)
- [7. Practice](#7-practice)
- [Further reading](#further-reading)

> Every complete program in this file was compiled and run with Go 1.27. Where you see **Output**, that is exactly what the program prints.

---

## 1. Strings and UTF-8

### 1.1 A string is a read-only slice of bytes

A Go `string` is an **immutable sequence of bytes**. That's all. It is not a sequence of characters, and the bytes can be anything. By convention (and because Go source files are UTF-8) the bytes usually hold **UTF-8 encoded text**.

Under the hood a string is a tiny two-word header: a pointer to the bytes and a length. Passing a string to a function copies only this header, never the text.

```text
s := "héllo"

header: [ ptr | len=6 ]
               |
               v
bytes:  68  c3 a9  6c  6c  6f
        h   é(2B)  l   l   o
```

Key facts:

| Fact | Detail |
| --- | --- |
| Zero value | `""` (empty string). A string is **never nil**. |
| Immutable | `s[0] = 'H'` is a compile error: `cannot assign to s[0] (neither addressable nor a map index expression)` |
| `len(s)` | number of **bytes**, not characters. O(1). |
| `s[i]` | the **byte** at index `i` (type `byte`) |
| `s[i:j]` | a substring of **bytes** `i` to `j-1` |
| `for i, r := range s` | iterates over **runes** (decoded UTF-8) |
| Comparable and ordered | `==`, `<` work, byte by byte |

### 1.2 String literals

Go has two kinds of string literals:

| Kind | Syntax | Escapes | Multi-line | Use for |
| --- | --- | --- | --- | --- |
| Interpreted | `"text\n"` | yes | no | most strings |
| Raw | `` `text` `` | **no**: `\n` is a backslash and an `n` | yes | regexps, file paths on Windows, JSON, SQL, templates |

```go
package main

import "fmt"

func main() {
	a := "Tab:\tQuote:\" Backslash:\\ Newline:\nEnd"
	b := `Raw: \t \n "quotes" are literal
second line`
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(`C:\Users\go`, `\d+\.\d+`)
	fmt.Println(len(`\n`), len("\n")) // 2 bytes vs 1 byte
}
```

Output:

```text
Tab:	Quote:" Backslash:\ Newline:
End
Raw: \t \n "quotes" are literal
second line
C:\Users\go \d+\.\d+
2 1
```

Escape sequences in interpreted strings (and rune literals):

| Escape | Meaning |
| --- | --- |
| `\n` `\t` `\r` | newline, tab, carriage return |
| `\\` `\"` | backslash, double quote (`\'` only in rune literals) |
| `\a` `\b` `\f` `\v` | bell, backspace, form feed, vertical tab |
| `\x41` | one **byte**, exactly 2 hex digits |
| `\101` | one **byte**, exactly 3 octal digits |
| `\u00e9` | a Unicode code point, exactly 4 hex digits, stored as UTF-8 |
| `\U0001F600` | a Unicode code point, exactly 8 hex digits, stored as UTF-8 |

Edge cases:

- A raw string cannot contain a backtick. Concatenate: `` `it` + "`" + `s` ``.
- **Carriage returns (`\r`) are removed from raw strings**, so a file saved with Windows line endings gives the same raw string as on Linux.
- `"\xff"` creates a single byte 255 (invalid UTF-8), while `"\u00ff"` creates `ÿ`, which is **two** bytes `c3 bf`.
- `\u` escapes for surrogate halves (`\ud800`) are compile errors: `escape is invalid Unicode code point U+D800`.

### 1.3 How UTF-8 works

**Unicode** gives every character a number called a **code point**, written `U+0041` (A), `U+00E9` (é), `U+4E16` (世), `U+1F600` (😀). Code points go from `U+0000` to `U+10FFFF`.

**UTF-8** is a way to store code points as bytes, using **1 to 4 bytes**:

| Code point range | Bytes | Bit pattern | Examples |
| --- | --- | --- | --- |
| U+0000 to U+007F | 1 | `0xxxxxxx` | ASCII: `A`, `7`, `{` |
| U+0080 to U+07FF | 2 | `110xxxxx 10xxxxxx` | `é`, `ñ`, `Ω`, `ж` |
| U+0800 to U+FFFF | 3 | `1110xxxx 10xxxxxx 10xxxxxx` | `世`, `€`, `अ` |
| U+10000 to U+10FFFF | 4 | `11110xxx 10xxxxxx 10xxxxxx 10xxxxxx` | `😀`, `𝄞` |

Nice properties: ASCII text is valid UTF-8 unchanged; you can find the start of any character (continuation bytes always start with `10`); byte-wise sorting equals code-point sorting.

```go
package main

import "fmt"

func main() {
	for _, s := range []string{"A", "é", "世", "😀"} {
		fmt.Printf("%s  U+%04X  bytes=% x  len=%d\n", s, []rune(s)[0], s, len(s))
	}
}
```

Output:

```text
A  U+0041  bytes=41  len=1
é  U+00E9  bytes=c3 a9  len=2
世  U+4E16  bytes=e4 b8 96  len=3
😀  U+1F600  bytes=f0 9f 98 80  len=4
```

### 1.4 len, indexing and slicing work on bytes

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println(len(s))                    // bytes
	fmt.Println(utf8.RuneCountInString(s)) // runes (code points)

	fmt.Println(s[0], string(s[0])) // byte 104 = 'h'
	fmt.Println(s[1])               // 195: the FIRST byte of é, not é

	fmt.Println(s[0:1], s[1:3]) // "h", "é" (bytes 1 and 2)
	fmt.Printf("%q\n", s[1:2])  // half of é: invalid UTF-8

	r := []rune(s)
	fmt.Println(string(r[1]), string(r[7:])) // index by rune instead
}
```

Output:

```text
14
9
104 h
195
h é
"\xc3"
é 世界
```

Slicing rules are the same as for slices: `s[i:j]` with `0 <= i <= j <= len(s)`. Out of range indexes panic (`index out of range`, `slice bounds out of range`) or, for constant indexes on constant strings, fail to compile. `s[i:]` and `s[:j]` and `s[:]` work. There is no negative indexing (`s[-1]` gives `invalid argument: index -1 (constant of type int) must not be negative`); use `s[len(s)-1]`.

**`[]rune(s)` allocates and decodes the whole string.** It is fine for small strings, but for big text prefer `range` or `utf8.DecodeRuneInString`.

### 1.5 Looping over a string

There are two loops and they do different things:

```go
package main

import "fmt"

func main() {
	s := "aé世"

	fmt.Println("by byte:")
	for i := 0; i < len(s); i++ {
		fmt.Printf("  %d: %x\n", i, s[i])
	}

	fmt.Println("by rune:")
	for i, r := range s { // i = byte offset where the rune starts
		fmt.Printf("  %d: %c (U+%04X)\n", i, r, r)
	}
}
```

Output:

```text
by byte:
  0: 61
  1: c3
  2: a9
  3: e4
  4: b8
  5: 96
by rune:
  0: a (U+0061)
  1: é (U+00E9)
  3: 世 (U+4E16)
```

Notice the indexes in the `range` loop jump: `0, 1, 3`. The index is the **byte offset**, not a character count. If you need a character counter, keep your own:

```go
n := 0
for _, r := range s {
	fmt.Println(n, string(r))
	n++
}
```

### 1.6 Invalid UTF-8

A string can hold **any bytes**, including invalid UTF-8 (for example, data read from a binary file or a Latin-1 encoded web page). Go never fails on it:

- `range` yields `utf8.RuneError` (`U+FFFD`, shown as `�`) for each invalid byte and advances by **one byte**.
- `[]rune(s)` does the same.
- `utf8.ValidString(s)` checks validity; `strings.ToValidUTF8(s, "?")` replaces bad sequences.

```go
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "a\xffb\xc3" // 0xff is never valid; 0xc3 is a truncated é
	fmt.Println(len(s), utf8.ValidString(s))

	for i, r := range s {
		fmt.Printf("%d:%q ", i, r)
	}
	fmt.Println()

	fmt.Println(strings.ToValidUTF8(s, "?"))
	fmt.Println(utf8.RuneCountInString(s))
}
```

Output:

```text
4 false
0:'a' 1:'�' 2:'b' 3:'�' 
a?b?
4
```

(The line with runes ends with a space because of the `"%d:%q "` format.)

### 1.7 Comparing and concatenating

- `==` compares bytes. `"é" == "e\u0301"` is **false** even though both look like é (see 1.9).
- `<`, `>` compare **byte by byte** (lexicographically). Upper case ASCII comes before lower case: `"Z" < "a"`.
- For case-insensitive equality use `strings.EqualFold`. For human-friendly sorting by language use `golang.org/x/text/collate`.
- `+` and `+=` concatenate, creating a **new** string each time. In a loop that is O(n²); use `strings.Builder` (section 3.7).

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("apple" < "banana", "Zoo" < "apple", "abc" < "abcd", "" < "a")
	fmt.Println(strings.Compare("a", "b"), strings.Compare("b", "a"), strings.Compare("a", "a"))
	fmt.Println(strings.EqualFold("Go", "GO"))

	s := "Hello"
	t := s       // copies the header only; both share the bytes
	s += ", Go!" // s now points to NEW bytes; t is unchanged
	fmt.Println(s, "|", t)
}
```

Output:

```text
true true true true
-1 1 0
true
Hello, Go! | Hello
```

### 1.8 Strings share memory

Because strings are immutable, slicing a string **does not copy**; the substring points into the same bytes. This is fast, but a tiny substring keeps the whole big string alive:

```go
func firstLine(hugeFile string) string {
	line, _, _ := strings.Cut(hugeFile, "\n")
	return line // keeps the entire hugeFile in memory as long as line is alive
}
```

If you keep a small piece of a big string for a long time, copy it with `strings.Clone` *(Go 1.20+)*:

```go
return strings.Clone(line) // independent copy; hugeFile can be garbage-collected
```

### 1.9 What a rune is not: characters and normalisation

A **rune** is one Unicode **code point**. What a human sees as one character (a **grapheme cluster**) can be **several** code points:

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	composed := "é"         // U+00E9, one code point
	decomposed := "e\u0301" // 'e' + COMBINING ACUTE ACCENT, two code points
	fmt.Println(composed, decomposed, composed == decomposed)
	fmt.Println(utf8.RuneCountInString(composed), utf8.RuneCountInString(decomposed))

	flag := "🇮🇳"      // two "regional indicator" code points
	family := "👨‍👩‍👧" // man + ZWJ + woman + ZWJ + girl
	fmt.Println(utf8.RuneCountInString(flag), len(flag))
	fmt.Println(utf8.RuneCountInString(family), len(family))
}
```

Output:

```text
é é false
1 2
2 8
5 18
```

- To compare text that may come in different forms, **normalise** it first with `golang.org/x/text/unicode/norm` (`norm.NFC.String(s)`).
- To count or split by user-visible characters, you need a grapheme library (for example `github.com/rivo/uniseg`). The standard library does not do grapheme segmentation.
- For terminal width (East Asian wide characters, emoji) a rune count is also not enough.

For most programs (identifiers, ASCII protocols, logs), bytes and runes are all you need. Just know the limits.

---

## 2. Runes and bytes

### 2.1 byte and rune

| Type | Alias of | Meaning | Zero value |
| --- | --- | --- | --- |
| `byte` | `uint8` | one raw byte (0 to 255) | `0` |
| `rune` | `int32` | one Unicode code point (0 to 0x10FFFF, but any int32 is allowed) | `0` |

They are aliases, so `byte` and `uint8` are the **same type** (no conversion needed), and so are `rune` and `int32`. Because they are numbers, you can do arithmetic on them:

```go
package main

import "fmt"

func main() {
	var b byte = 'A' // 'A' is an untyped rune constant 65; it fits in a byte
	r := 'é'         // type rune (int32), value 233

	fmt.Println(b, r)                 // numbers!
	fmt.Println(string(b), string(r)) // characters
	fmt.Printf("%c %c %T %T\n", b, r, b, r)

	fmt.Println('a'+1, string(rune('a'+1))) // 98 b
	fmt.Println('9' - '0')                  // digit value: 9

	// Caesar shift for lower-case ASCII:
	c := 'y'
	fmt.Println(string((c-'a'+3)%26 + 'a'))
}
```

Output:

```text
65 233
A é
A é uint8 int32
98 b
9
b
```

### 2.2 Rune literals and escapes

A rune literal is **one** code point in single quotes:

| Literal | Value |
| --- | --- |
| `'a'` | 97 |
| `'\n'` | 10 |
| `'\''` | 39 (single quote; inside `'...'` you must escape it) |
| `'"'` | 34 (no escape needed) |
| `'\x41'` | 65 |
| `'\u00e9'` | 233 (é) |
| `'\U0001F600'` | 128512 (😀) |
| `'世'` | 19990 |

Edge cases:

- `'ab'` is an error: `more than one character in rune literal`. `''` is an error too: `empty rune literal or unescaped '`.
- `'é'` written with a decomposed é (e + combining accent) is **two** code points, so it is also `more than one character`.
- Single quotes are never strings. `'hello'` does not compile.

### 2.3 Converting between string, []byte and []rune

| Conversion | What it does | Cost |
| --- | --- | --- |
| `[]byte(s)` | copy the bytes | allocates, O(n) |
| `string(b)` (b is `[]byte`) | copy the bytes into a new string | allocates, O(n) |
| `[]rune(s)` | decode UTF-8 into code points | allocates, O(n) |
| `string(rs)` (rs is `[]rune`) | encode code points as UTF-8 | allocates, O(n) |
| `string(r)` (r is `rune`) | UTF-8 encoding of one code point | small |
| `string(b)` (b is a single `byte`) | the code point with that value (so `string(byte(233))` is `"é"`, two bytes!) | small |

The copies are what make it safe: changing the `[]byte` never changes the original string.

```go
package main

import "fmt"

func main() {
	s := "héllo"

	b := []byte(s)
	b[0] = 'H' // fine: b is a copy
	fmt.Println(s, string(b))
	fmt.Println(len(b), b)

	r := []rune(s)
	fmt.Println(len(r), r)
	r[1] = 'e'
	fmt.Println(string(r))

	fmt.Println(string(rune(0x4E16)), string(rune(-1)), string(rune(0x110000))) // invalid -> U+FFFD

	var x byte = 233
	fmt.Println(len(string(x)), len(string([]byte{x}))) // code point vs raw byte
}
```

Output:

```text
héllo Héllo
6 [72 195 169 108 108 111]
5 [104 233 108 108 111]
hello
世 � �
2 1
```

The last line is a subtle edge case: `string(x)` for a single byte means "the code point 233" (é, encoded in 2 bytes), but `string([]byte{x})` means "this one raw byte".

Compiler optimisations: the compiler avoids the copy in some cases, such as `m[string(b)]` map lookups, `string(b) == "x"` comparisons, and `for i, c := range []byte(s)`. You do not need to do anything for these.

### 2.4 The unicode/utf8 package

| Function | Does |
| --- | --- |
| `utf8.RuneCountInString(s)` / `RuneCount(b)` | number of runes |
| `utf8.ValidString(s)` / `Valid(b)` | is it valid UTF-8? |
| `utf8.ValidRune(r)` | is `r` a valid code point (not a surrogate, ≤ U+10FFFF)? |
| `utf8.DecodeRuneInString(s)` | first rune and its size in bytes |
| `utf8.DecodeLastRuneInString(s)` | last rune and its size |
| `utf8.RuneLen(r)` | bytes needed to encode `r` (-1 if invalid) |
| `utf8.EncodeRune(buf, r)` | write `r` into `buf`, return bytes written |
| `utf8.AppendRune(buf, r)` *(Go 1.18+)* | append the UTF-8 encoding of `r` |
| `utf8.RuneStart(b)` | can this byte start a rune? |
| `utf8.RuneError` | `U+FFFD`, returned for invalid input |
| `utf8.UTFMax` | 4, the max bytes per rune |

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "世界!"

	// Manual decoding loop, the same thing range does for you:
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("%c takes %d bytes\n", r, size)
		i += size
	}

	last, size := utf8.DecodeLastRuneInString("héllo, 世")
	fmt.Println(string(last), size)

	fmt.Println(utf8.RuneLen('a'), utf8.RuneLen('é'), utf8.RuneLen('世'), utf8.RuneLen('😀'))

	buf := utf8.AppendRune(nil, '€')
	fmt.Printf("% x\n", buf)

	r, size := utf8.DecodeRuneInString("")
	fmt.Println(r == utf8.RuneError, size) // empty input: RuneError, size 0
}
```

Output:

```text
世 takes 3 bytes
界 takes 3 bytes
! takes 1 bytes
世 3
1 2 3 4
e2 82 ac
true 0
```

To tell an invalid byte from a real `U+FFFD` in the input, check the size: invalid input gives `(RuneError, 1)`, a genuine `"\uFFFD"` gives `(RuneError, 3)`.

### 2.5 The unicode package

`unicode` classifies and converts single runes:

```go
package main

import (
	"fmt"
	"unicode"
)

func main() {
	for _, r := range "aZ9 _é!\t世" {
		fmt.Printf("%q letter=%t digit=%t space=%t upper=%t punct=%t\n",
			r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsSpace(r),
			unicode.IsUpper(r), unicode.IsPunct(r))
	}
	fmt.Println(string(unicode.ToUpper('é')), string(unicode.ToLower('Ä')))
	fmt.Println(unicode.Is(unicode.Han, '世'), unicode.In('ж', unicode.Cyrillic, unicode.Greek))
}
```

Output:

```text
'a' letter=true digit=false space=false upper=false punct=false
'Z' letter=true digit=false space=false upper=true punct=false
'9' letter=false digit=true space=false upper=false punct=false
' ' letter=false digit=false space=true upper=false punct=false
'_' letter=false digit=false space=false upper=false punct=true
'é' letter=true digit=false space=false upper=false punct=false
'!' letter=false digit=false space=false upper=false punct=true
'\t' letter=false digit=false space=true upper=false punct=false
'世' letter=true digit=false space=false upper=false punct=false
É ä
true true
```

| Function | True for |
| --- | --- |
| `IsLetter` | letters in any script |
| `IsDigit` | decimal digits in any script (`'٣'` Arabic-Indic 3 too) |
| `IsNumber` | digits plus other numerals (`'Ⅷ'`, `'½'`) |
| `IsSpace` | `' '`, `\t`, `\n`, `\v`, `\f`, `\r`, U+0085, U+00A0 and other Unicode spaces |
| `IsUpper`, `IsLower`, `IsTitle` | case |
| `IsPunct`, `IsSymbol`, `IsMark` | punctuation, symbols (`+`, `$`, emoji), combining marks |
| `IsControl`, `IsPrint`, `IsGraphic` | control chars, printable chars |
| `ToUpper`, `ToLower`, `ToTitle` | single-rune case mapping |

Edge case: some case mappings are not one-to-one. `strings.ToUpper("ß")` stays `"ß"` (Go uses simple case mapping), and Turkish dotted/dotless i needs `strings.ToUpperSpecial(unicode.TurkishCase, s)`.

### 2.6 Modifying text

Strings cannot be changed in place. To "modify" one, convert, change, convert back:

```go
package main

import "fmt"

// Reverse reverses by runes, so multi-byte characters survive.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// ReverseBytes is WRONG for non-ASCII text.
func ReverseBytes(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func main() {
	fmt.Println(Reverse("héllo, 世界"))
	fmt.Printf("%q\n", ReverseBytes("hé"))

	b := []byte("hello")
	b[0] -= 32 // ASCII lower -> upper
	fmt.Println(string(b))
}
```

Output:

```text
界世 ,olléh
"\xa9\xc3h"
Hello
```

Even `Reverse` reverses **code points**, so combining accents and emoji sequences (section 1.9) can still break. For those you need grapheme segmentation.

### 2.7 Printing bytes and runes

| Verb | For `'é'` (rune 233) | For `"é"` (string) |
| --- | --- | --- |
| `%v`, `%d` | `233` | `é` (`%v`) |
| `%c` | `é` | |
| `%q` | `'é'` | `"é"` |
| `%+q` | `'\u00e9'` | `"\u00e9"` (ASCII only) |
| `%U` | `U+00E9` | |
| `%#U` | `U+00E9 'é'` | |
| `%x` | `e9` | `c3a9` (the bytes) |
| `% x` | | `c3 a9` |
| `%s` | | `é` |

```go
package main

import "fmt"

func main() {
	r := 'é'
	s := "é!"
	fmt.Printf("%v %d %c %q %+q %U %#U %x\n", r, r, r, r, r, r, r, r)
	fmt.Printf("%v %s %q %+q %x % x %X\n", s, s, s, s, s, s, s)
	fmt.Println([]byte(s), []rune(s))
	fmt.Printf("%s %q\n", []byte("hi"), []byte("hi")) // []byte prints like a string with %s and %q
}
```

Output:

```text
233 233 é 'é' '\u00e9' U+00E9 U+00E9 'é' e9
é! é! "é!" "\u00e9!" c3a921 c3 a9 21 C3A921
[195 169 33] [233 33]
hi "hi"
```

### 2.8 The bytes package

`bytes` mirrors `strings` for `[]byte`: `bytes.Contains`, `bytes.Split`, `bytes.ToUpper`, `bytes.TrimSpace`, `bytes.Equal` and so on. Use it when your data is already `[]byte` (file contents, network buffers) to avoid converting to `string` and back.

```go
package main

import (
	"bytes"
	"fmt"
)

func main() {
	data := []byte("  name=gopher  ")
	data = bytes.TrimSpace(data)
	key, val, _ := bytes.Cut(data, []byte("="))
	fmt.Printf("%s -> %s\n", key, val)

	fmt.Println(bytes.Equal([]byte("a"), []byte("a"))) // slices cannot use ==

	var buf bytes.Buffer // growable byte buffer, implements io.Reader and io.Writer
	buf.WriteString("hello ")
	buf.WriteByte('w')
	buf.Write([]byte("orld"))
	fmt.Println(buf.String(), buf.Len())
}
```

Output:

```text
name -> gopher
true
hello world 11
```

---

## 3. The strings package

The `strings` package works on UTF-8 strings. Every function **returns a new string** (strings are immutable); none of them changes its argument.

### 3.1 Searching

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	s := "go gopher, go!"

	fmt.Println(strings.Contains(s, "pher"), strings.Contains(s, "")) // "" is in every string
	fmt.Println(strings.ContainsAny(s, "xyz!"), strings.ContainsRune(s, 'g'))
	fmt.Println(strings.ContainsFunc(s, unicode.IsUpper))

	fmt.Println(strings.HasPrefix(s, "go "), strings.HasSuffix(s, "go!"))

	fmt.Println(strings.Index(s, "go"), strings.LastIndex(s, "go"), strings.Index(s, "rust"))
	fmt.Println(strings.IndexByte(s, 'p'), strings.IndexRune("世界", '界'), strings.IndexAny(s, ",!"))
	fmt.Println(strings.IndexFunc(s, unicode.IsPunct))

	fmt.Println(strings.Count(s, "go"), strings.Count("cheese", "e"))
	fmt.Println(strings.Count("five", "")) // number of runes + 1
}
```

Output:

```text
true true
true true
false
true true
0 11 -1
5 3 9
9
3 3
5
```

- `Index*` functions return a **byte** offset, or **-1** when not found. Always check for -1 before slicing.
- `strings.Index("世界", "界")` is `3`, not `1`.
- Searching for an empty string matches at index 0, and `Count(s, "")` is `RuneCount(s) + 1`.

### 3.2 Splitting and joining

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.Split("a,b,c", ","))
	fmt.Printf("%q\n", strings.Split("a,b,,c,", ","))    // empty fields are kept
	fmt.Printf("%q\n", strings.Split("", ","))           // ONE empty string, not an empty slice
	fmt.Printf("%q\n", strings.Split("abc", ""))         // split into UTF-8 sequences
	fmt.Printf("%q\n", strings.SplitN("a=b=c", "=", 2))  // at most 2 parts
	fmt.Printf("%q\n", strings.SplitAfter("a,b,c", ",")) // keep the separator

	fmt.Printf("%q\n", strings.Fields("  hello   world \t\n go  ")) // split on runs of whitespace
	fmt.Printf("%q\n", strings.Fields("   "))                       // empty slice
	fmt.Printf("%q\n", strings.FieldsFunc("a1b22c333", func(r rune) bool {
		return r >= '0' && r <= '9'
	}))

	fmt.Println(strings.Join([]string{"x", "y", "z"}, " | "))
	fmt.Println(strings.Join(nil, ",") == "")
	fmt.Println(strings.Repeat("ab", 3), strings.Repeat("-", 10))
}
```

Output:

```text
["a" "b" "c"]
["a" "b" "" "c" ""]
[""]
["a" "b" "c"]
["a" "b=c"]
["a," "b," "c"]
["hello" "world" "go"]
[]
["a" "b" "c"]
x | y | z
true
ababab ----------
```

Edge cases to remember:

| Call | Result | Why it matters |
| --- | --- | --- |
| `Split("", ",")` | `[""]` (length 1) | "Is the list empty?" must check `s == ""` first |
| `Split("a,", ",")` | `["a" ""]` | trailing separator gives an empty last field |
| `SplitN(s, sep, 0)` | `nil` | n == 0 means no parts |
| `SplitN(s, sep, -1)` | same as `Split` | n < 0 means all |
| `Fields(s)` | never contains empty strings | best for whitespace-separated words |
| `Repeat(s, -1)` | **panics** | negative count |

### 3.3 Cutting

`strings.Cut` *(Go 1.18+)* splits a string around the **first** separator. It replaces most `Index` + slicing code.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	key, value, found := strings.Cut("name=gopher=yes", "=")
	fmt.Printf("%q %q %t\n", key, value, found)

	before, after, found := strings.Cut("no separator", "=")
	fmt.Printf("%q %q %t\n", before, after, found)

	host, ok := strings.CutPrefix("https://go.dev", "https://") // Go 1.20+
	fmt.Println(host, ok)

	name, ok := strings.CutSuffix("main.go", ".go") // Go 1.20+
	fmt.Println(name, ok)

	dir, file, _ := strings.CutLast("/usr/local/go/bin", "/") // Go 1.27+
	fmt.Println(dir, file)
}
```

Output:

```text
"name" "gopher=yes" true
"no separator" "" false
go.dev true
main true
/usr/local/go bin
```

`strings.CutLast` is new in **Go 1.27**. On older versions use `strings.LastIndex` and slicing.

### 3.4 Trimming

This is where most people get bitten. There are two families:

| Function | Removes | Argument means |
| --- | --- | --- |
| `TrimSpace(s)` | leading and trailing Unicode white space | |
| `Trim(s, cutset)` | leading and trailing runes that appear **anywhere in `cutset`** | a **set of characters** |
| `TrimLeft(s, cutset)` / `TrimRight` | same, one side | a **set of characters** |
| `TrimPrefix(s, prefix)` / `TrimSuffix` | one exact prefix / suffix, once | an **exact string** |
| `TrimFunc(s, f)` / `TrimLeftFunc` / `TrimRightFunc` | runes where `f` returns true | a predicate |

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	fmt.Printf("%q\n", strings.TrimSpace(" \t hello \n "))

	fmt.Println(strings.Trim("xxhixyx", "xy"))   // set: removes x and y from both ends
	fmt.Println(strings.TrimLeft("aaabca", "a")) // removes ALL leading a's

	// The classic bug: TrimLeft is not TrimPrefix
	fmt.Println(strings.TrimLeft("lollipop", "lol"))    // removes every 'l' and 'o' at the start
	fmt.Println(strings.TrimPrefix("lollipop", "lol"))  // removes the exact text "lol" once
	fmt.Println(strings.TrimRight("tomato.go", ".go"))  // removes every '.', 'g', 'o' at the end
	fmt.Println(strings.TrimSuffix("tomato.go", ".go")) // removes the exact text ".go" once

	fmt.Println(strings.TrimPrefix("abc", "x")) // no prefix: unchanged
	fmt.Println(strings.TrimFunc("123abc456", unicode.IsDigit))
}
```

Output:

```text
"hello"
hi
bca
ipop
lipop
tomat
tomato
abc
abc
```

`TrimLeft("lollipop", "lol")` treats `"lol"` as the **set** `{'l', 'o'}` and keeps removing until it meets `i`, giving `ipop`. `TrimRight("tomato.go", ".go")` eats `o` from "tomato" too, giving `tomat`. Code like `TrimRight(name, ".go")` often works in tests (`"main.go"` → `"main"`) and fails later on real data. **Use `TrimPrefix` / `TrimSuffix` when you mean an exact string.**

### 3.5 Changing case and comparing

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	fmt.Println(strings.ToUpper("héllo wörld"), strings.ToLower("ÀBC"))
	fmt.Println(strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("Go", "GO"))
	fmt.Println(strings.ToUpperSpecial(unicode.TurkishCase, "istanbul"))
	fmt.Println(strings.ToTitle("loud"))
}
```

Output:

```text
HÉLLO WÖRLD àbc
false true
İSTANBUL
LOUD
```

- `strings.EqualFold` does Unicode simple case folding. It does not treat `ß` as `ss`.
- `strings.Title` is **deprecated**: it does not handle Unicode word boundaries. Use `golang.org/x/text/cases` (`cases.Title(language.English).String(s)`) instead.
- Comparing with `strings.ToLower(a) == strings.ToLower(b)` allocates two new strings; `EqualFold` does not.

### 3.6 Replacing and mapping

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	s := "oink oink oink"
	fmt.Println(strings.Replace(s, "oink", "moo", 2))  // first 2 only
	fmt.Println(strings.Replace(s, "oink", "moo", -1)) // all
	fmt.Println(strings.ReplaceAll(s, "k", "ky"))
	fmt.Println(strings.ReplaceAll("abc", "", "-")) // empty old: inserted around every rune

	// Many replacements in one pass:
	r := strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;")
	fmt.Println(r.Replace("<a & b>"))

	// Map applies a function to every rune; returning -1 drops the rune.
	noVowels := strings.Map(func(r rune) rune {
		if strings.ContainsRune("aeiou", r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, "gopher")
	fmt.Println(noVowels)
}
```

Output:

```text
moo moo oink
moo moo moo
oinky oinky oinky
-a-b-c-
&lt;a &amp; b&gt;
GPHR
```

`strings.NewReplacer` is safe for concurrent use and does **not** re-scan replaced text, so the order of pairs does not matter for overlapping outputs like `&` above.

### 3.7 Building strings efficiently

Each `+=` copies the whole string so far. Building a string of n pieces with `+=` costs O(n²). Use `strings.Builder`:

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var sb strings.Builder // zero value is ready to use
	sb.Grow(64)            // optional: pre-allocate if you know the size
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&sb, "%d,", i) // Builder is an io.Writer
	}
	sb.WriteString("end")
	sb.WriteByte('!')
	sb.WriteRune('✓')
	fmt.Println(sb.String(), sb.Len())

	sb.Reset() // start over
	fmt.Printf("%q\n", sb.String())

	// For a known list, Join is simplest:
	fmt.Println(strings.Join([]string{"a", "b", "c"}, ""))
}
```

Output:

```text
0,1,2,3,4,end!✓ 17
""
abc
```

Rules:

- **Do not copy a non-zero `strings.Builder`** (by value). It panics: `strings: illegal use of non-zero Builder copied by value`. Pass `*strings.Builder`.
- `String()` does not copy; it is cheap.
- For a handful of pieces, `a + b + c` in one expression is fine: the compiler does it in one allocation.

| Approach | When |
| --- | --- |
| `a + b + c` | a few pieces, one expression |
| `fmt.Sprintf` | formatting needed, not in a hot loop |
| `strings.Join` | you already have a `[]string` |
| `strings.Builder` | building in a loop |
| `bytes.Buffer` | you also need to read from it, or you work with `[]byte` |

### 3.8 Iterators

*(Go 1.24+)* Several functions return an iterator (`iter.Seq[string]`) instead of a slice. You use them with `for range` and they do not allocate a slice for all parts at once, which is great for large input.

| Iterator | Slice version |
| --- | --- |
| `strings.Lines(s)` | each line, **including** its `\n` |
| `strings.SplitSeq(s, sep)` | `Split` |
| `strings.SplitAfterSeq(s, sep)` | `SplitAfter` |
| `strings.FieldsSeq(s)` | `Fields` |
| `strings.FieldsFuncSeq(s, f)` | `FieldsFunc` |

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "first line\nsecond line\nlast (no newline)"
	for line := range strings.Lines(text) {
		fmt.Printf("%q\n", line)
	}

	for part := range strings.SplitSeq("a,b,c", ",") {
		fmt.Print(part, " ")
	}
	fmt.Println()

	n := 0
	for range strings.FieldsSeq("  count   these words ") {
		n++
	}
	fmt.Println(n)
}
```

Output:

```text
"first line\n"
"second line\n"
"last (no newline)"
a b c 
3
```

### 3.9 strings.Reader

`strings.NewReader(s)` wraps a string as an `io.Reader` (plus `io.Seeker`, `io.ByteScanner`, `io.RuneScanner` and more). Use it to feed a string to anything that reads streams: parsers, `bufio.Scanner`, HTTP request bodies, tests.

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	input := "alpha 1\nbeta 2\ngamma 3\n"
	sc := bufio.NewScanner(strings.NewReader(input))
	for sc.Scan() {
		name, num, _ := strings.Cut(sc.Text(), " ")
		fmt.Println(name, "=>", num)
	}
}
```

Output:

```text
alpha => 1
beta => 2
gamma => 3
```

### 3.10 strings package cheat sheet

| Task | Function |
| --- | --- |
| contains? | `Contains`, `ContainsAny`, `ContainsRune`, `ContainsFunc` |
| starts / ends with? | `HasPrefix`, `HasSuffix` |
| where? | `Index`, `LastIndex`, `IndexByte`, `IndexRune`, `IndexAny`, `IndexFunc` |
| how many? | `Count` |
| split | `Split`, `SplitN`, `SplitAfter`, `Fields`, `FieldsFunc`, `Lines`*, `SplitSeq`*, `FieldsSeq`* |
| split in two | `Cut`, `CutPrefix`, `CutSuffix`, `CutLast` (Go 1.27) |
| join / repeat | `Join`, `Repeat` |
| trim | `TrimSpace`, `Trim`, `TrimLeft`, `TrimRight`, `TrimPrefix`, `TrimSuffix`, `TrimFunc` |
| case | `ToUpper`, `ToLower`, `ToTitle`, `EqualFold`, `*Special` |
| replace | `Replace`, `ReplaceAll`, `NewReplacer`, `Map` |
| compare | `==`, `<`, `Compare` |
| build | `Builder`, `Join` |
| read | `NewReader` |
| copy | `Clone` |
| fix bad UTF-8 | `ToValidUTF8` |

\* iterator versions, Go 1.24+.

---

## 4. strconv

`strconv` converts between strings and the basic types. It is faster than `fmt` and reports errors precisely.

### 4.1 Itoa and Atoi

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	s := strconv.Itoa(-42) // int -> string
	fmt.Printf("%q\n", s)

	for _, in := range []string{"123", "-7", "+5", "007", " 5", "5.0", "1_000", "", "99999999999999999999"} {
		n, err := strconv.Atoi(in) // string -> int
		fmt.Printf("%-24q %d %v\n", in, n, err)
	}
}
```

Output:

```text
"-42"
"123"                    123 <nil>
"-7"                     -7 <nil>
"+5"                     5 <nil>
"007"                    7 <nil>
" 5"                     0 strconv.Atoi: parsing " 5": invalid syntax
"5.0"                    0 strconv.Atoi: parsing "5.0": invalid syntax
"1_000"                  0 strconv.Atoi: parsing "1_000": invalid syntax
""                       0 strconv.Atoi: parsing "": invalid syntax
"99999999999999999999"   9223372036854775807 strconv.Atoi: parsing "99999999999999999999": value out of range
```

What `Atoi` accepts: an optional `+` or `-` sign and decimal digits. Leading zeros are fine. **Spaces, decimal points, underscores and empty strings are not.** Trim input first with `strings.TrimSpace`. On overflow it returns the **max (or min) value plus an error**.

### 4.2 ParseInt and ParseUint

`strconv.ParseInt(s, base, bitSize)` gives full control:

- `base`: 2 to 36, or **0** to detect from the prefix (`0x`, `0o`, `0`, `0b`). Only with base 0 are underscores allowed (`1_000`), following Go's literal syntax.
- `bitSize`: 0 (int), 8, 16, 32, 64. The value must fit in that size, but the result is **always `int64`** (or `uint64`); convert it yourself.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, _ := strconv.ParseInt("ff", 16, 64)
	fmt.Println(n)

	n, _ = strconv.ParseInt("-101", 2, 8)
	fmt.Println(n)

	for _, s := range []string{"0x1F", "0o17", "017", "0b101", "1_000", "z"} {
		v, err := strconv.ParseInt(s, 0, 64) // base 0: detect from prefix
		fmt.Println(s, v, err)
	}

	_, err := strconv.ParseInt("200", 10, 8) // does not fit in int8
	fmt.Println(err)

	small, _ := strconv.ParseInt("120", 10, 8)
	var b int8 = int8(small) // safe: ParseInt already checked the range
	fmt.Println(b)

	u, err := strconv.ParseUint("-1", 10, 64) // no sign allowed for unsigned
	fmt.Println(u, err)

	z, _ := strconv.ParseInt("zz", 36, 64)
	fmt.Println(z)
}
```

Output:

```text
255
-5
0x1F 31 <nil>
0o17 15 <nil>
017 15 <nil>
0b101 5 <nil>
1_000 1000 <nil>
z 0 strconv.ParseInt: parsing "z": invalid syntax
strconv.ParseInt: parsing "200": value out of range
120
0 strconv.ParseUint: parsing "-1": invalid syntax
1295
```

### 4.3 ParseFloat and ParseBool

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, s := range []string{"3.14", "1e3", ".5", "-0", "inf", "-Infinity", "NaN", "0x1p-2", "1_000.5", "1,5", "1e400"} {
		f, err := strconv.ParseFloat(s, 64)
		fmt.Println(s, f, err)
	}

	f32, _ := strconv.ParseFloat("0.1", 32) // rounded to float32 precision, returned as float64
	fmt.Println(f32, float32(f32))

	b, err := strconv.ParseBool("TRUE")
	fmt.Println(b, err)
}
```

Output:

```text
3.14 3.14 <nil>
1e3 1000 <nil>
.5 0.5 <nil>
-0 -0 <nil>
inf +Inf <nil>
-Infinity -Inf <nil>
NaN NaN <nil>
0x1p-2 0.25 <nil>
1_000.5 1000.5 <nil>
1,5 0 strconv.ParseFloat: parsing "1,5": invalid syntax
1e400 +Inf strconv.ParseFloat: parsing "1e400": value out of range
0.10000000149011612 0.1
true <nil>
```

- `ParseFloat` accepts `inf`, `infinity` and `nan` in any case, hex floats and underscores (when they are valid Go syntax).
- It is **not locale-aware**: `"1,5"` fails. Replace the comma yourself if you read European-style numbers.
- `ParseBool` accepts `1 t T TRUE true True 0 f F FALSE false False` only.

### 4.4 Handling errors

All parse errors are `*strconv.NumError`, which wraps one of two sentinel errors:

| Sentinel | Meaning |
| --- | --- |
| `strconv.ErrSyntax` | the text is not a number |
| `strconv.ErrRange` | it is a number but does not fit |

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.Atoi("12345678901234567890")

	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		fmt.Println("func:", numErr.Func, "| input:", numErr.Num, "| err:", numErr.Err)
	}
	fmt.Println(errors.Is(err, strconv.ErrRange), errors.Is(err, strconv.ErrSyntax))
}
```

Output:

```text
func: Atoi | input: 12345678901234567890 | err: value out of range
true false
```

Never ignore the error from a parse function unless the input is a constant you control. `n, _ := strconv.Atoi(userInput)` silently turns bad input into `0`.

### 4.5 Formatting numbers

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(strconv.FormatInt(-255, 16), strconv.FormatInt(255, 2), strconv.FormatUint(255, 36))

	f := 1234.5678
	fmt.Println(strconv.FormatFloat(f, 'f', 2, 64))  // fixed, 2 decimals
	fmt.Println(strconv.FormatFloat(f, 'f', -1, 64)) // shortest that round-trips
	fmt.Println(strconv.FormatFloat(f, 'e', 3, 64))  // scientific
	fmt.Println(strconv.FormatFloat(f, 'g', -1, 64)) // %g style
	fmt.Println(strconv.FormatFloat(0.1, 'f', -1, 32), strconv.FormatFloat(0.1, 'f', 20, 64))

	fmt.Println(strconv.FormatBool(false))
}
```

Output:

```text
-ff 11111111 73
1234.57
1234.5678
1.235e+03
1234.5678
0.1 0.10000000000000000555
false
```

`FormatFloat(f, fmt, prec, bitSize)`:

| `fmt` | Style |
| --- | --- |
| `'f'` | `-ddd.dddd` |
| `'e'`, `'E'` | `-d.dddde±dd` |
| `'g'`, `'G'` | `'e'` for large exponents, `'f'` otherwise |
| `'b'`, `'x'`, `'X'` | binary exponent, hex |

`prec = -1` means "the fewest digits that convert back to exactly the same float". `bitSize` (32 or 64) says which float type the value came from.

### 4.6 Quoting

`Quote` turns any string into a valid Go string literal with escapes. Great for logging values with invisible characters.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	s := "tab\there \"quoted\" é\x00"
	fmt.Println(strconv.Quote(s))
	fmt.Println(strconv.QuoteToASCII(s))
	fmt.Println(strconv.QuoteRune('☺'), strconv.QuoteRuneToASCII('☺'))

	u, err := strconv.Unquote(`"a\tb\u00e9"`)
	fmt.Printf("%q %v\n", u, err)

	u, err = strconv.Unquote("`raw\\n`")
	fmt.Printf("%q %v\n", u, err)

	_, err = strconv.Unquote("no quotes")
	fmt.Println(err)
}
```

Output:

```text
"tab\there \"quoted\" é\x00"
"tab\there \"quoted\" \u00e9\x00"
'☺' '\u263a'
"a\tbé" <nil>
"raw\\n" <nil>
invalid syntax
```

`fmt.Printf("%q", s)` uses `strconv.Quote` internally.

### 4.7 Append functions

`AppendInt`, `AppendFloat`, `AppendQuote`, `AppendBool` write into an existing `[]byte` with no extra allocation. Use them in hot paths such as log encoders:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	buf := make([]byte, 0, 64)
	buf = append(buf, "id="...)
	buf = strconv.AppendInt(buf, 42, 10)
	buf = append(buf, " ok="...)
	buf = strconv.AppendBool(buf, true)
	buf = append(buf, " price="...)
	buf = strconv.AppendFloat(buf, 9.5, 'f', 2, 64)
	buf = append(buf, " name="...)
	buf = strconv.AppendQuote(buf, "go")
	fmt.Println(string(buf))
}
```

Output:

```text
id=42 ok=true price=9.50 name="go"
```

### 4.8 strconv or fmt?

| | `strconv` | `fmt` |
| --- | --- | --- |
| Speed | fast, few allocations | slower (reflection, formatting engine) |
| Errors on parse | precise `*NumError` | `fmt.Sscan` errors are less precise |
| Types | one basic type per call | anything, many at once |
| Use for | parsing input, hot paths | human-readable output, mixed formatting |

```go
strconv.Itoa(n)               // preferred for a single int
fmt.Sprintf("%d items", n)    // fine when you need surrounding text
fmt.Sprint(n)                 // works, slower than Itoa
string(rune(n))               // NOT digits: a character
```

---

## 5. Common mistakes

| Mistake | What happens | Fix |
| --- | --- | --- |
| `len(s)` as a character count | Counts bytes: `len("é") == 2` | `utf8.RuneCountInString(s)` |
| `s[i]` expecting a character | Gets a byte | `for _, r := range s` or `[]rune(s)[i]` |
| Slicing at a byte offset inside a multi-byte rune | Broken text, `\xc3` garbage | Slice at offsets returned by `range` or `Index` |
| Reversing a string by bytes | Corrupts non-ASCII | Reverse a `[]rune` |
| `s[0] = 'x'` | Compile error: strings are immutable | `b := []byte(s); b[0] = 'x'; s = string(b)` |
| `string(65)` / `string(n)` for digits | `"A"`, vet warning | `strconv.Itoa(n)` |
| `+=` in a loop | O(n²) time and garbage | `strings.Builder` |
| `TrimLeft(s, "prefix")` | Removes a **set** of chars | `TrimPrefix(s, "prefix")` |
| `Split("", ",")` expecting `[]` | Returns `[""]` | Check `s == ""` first, or use `Fields` |
| Ignoring `Index` returning -1 | `s[-1:]` panics | Check `!= -1`, or use `Cut` |
| `strconv.Atoi(" 42")` | Syntax error | `strings.TrimSpace` first |
| `n, _ := strconv.Atoi(input)` | Bad input silently becomes 0 | Handle the error |
| Comparing `"é"` composed vs decomposed | Not equal | Normalise with `x/text/unicode/norm` |
| `strings.Title` | Deprecated, wrong for Unicode | `golang.org/x/text/cases` |
| Copying a used `strings.Builder` by value | Panic | Pass `*strings.Builder` |
| Keeping a tiny substring of a huge string | Huge string stays in memory | `strings.Clone` |

---

## 6. Summary

- A `string` is an immutable sequence of **bytes**, usually UTF-8 text. Zero value `""`, never nil.
- `len`, indexing and slicing work in **bytes**. `range` over a string decodes **runes** and gives byte offsets.
- UTF-8 uses 1 to 4 bytes per code point; ASCII is 1 byte. Invalid bytes decode as `U+FFFD`.
- `byte` = `uint8` (raw data), `rune` = `int32` (code point). Rune literals use single quotes.
- `[]byte(s)`, `[]rune(s)`, `string(b)` and `string(rs)` **copy**. `string(r)` encodes one rune; `string(int)` is not digits.
- `unicode/utf8` counts, validates, encodes and decodes; `unicode` classifies runes; `bytes` mirrors `strings` for `[]byte`.
- `strings` gives search (`Contains`, `Index`), split (`Split`, `Fields`, `Cut`), trim (`TrimSpace`, `TrimPrefix` vs `Trim`), case (`ToUpper`, `EqualFold`), replace (`ReplaceAll`, `NewReplacer`) and building (`Builder`, `Join`). Go 1.24 added iterators, Go 1.27 added `CutLast`.
- `strconv` converts strings to and from numbers and bools with precise `*NumError` errors: `Atoi`, `Itoa`, `ParseInt`, `ParseFloat`, `FormatFloat`, `Quote`, `Append*`.
- A rune is a code point, not a user-visible character; flags, emoji sequences and combining accents span several runes.

---

## 7. Practice

1. Print `len`, the rune count, and each rune with its byte offset for `"naïve café 🚀"`.
2. Write `IsPalindrome(s string) bool` that ignores case, spaces and punctuation and works for `"Was it a car or a cat I saw?"` and `"А роза упала на лапу Азора"`.
3. Write `Truncate(s string, n int) string` that keeps at most `n` runes and appends `"…"` if it cut something. Make sure it never cuts a rune in half.
4. Parse a line like `"name = Alice ; age=30;city= Paris"` into a `map[string]string` using `strings.Split`, `strings.Cut` and `strings.TrimSpace`. What happens with an empty segment?
5. Explain the output of `strings.TrimRight("tomato.go", ".go")` and fix the code to remove only the extension.
6. Write `ParsePort(s string) (int, error)` that accepts `"8080"` and `" 8080 "`, rejects `"80a"`, `"-1"` and `"70000"`, and returns errors that say why. Use `errors.Is` with `strconv.ErrRange` in a test.
7. Build a CSV line from `[]int{1, 2, 3, 4}` three ways: `+=`, `strings.Builder`, and `strconv.AppendInt`. Which one allocates least?
8. Count how many words in a text start with an upper-case letter in any script, using `strings.FieldsSeq` and `unicode.IsUpper`.
9. Why is `"é" == "e\u0301"` false? What would you use to make them compare equal?

## Further reading

- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [Go spec: String literals](https://go.dev/ref/spec#String_literals)
- [package unicode/utf8](https://pkg.go.dev/unicode/utf8)
- [package unicode](https://pkg.go.dev/unicode)
- [package bytes](https://pkg.go.dev/bytes)
- [package strings](https://pkg.go.dev/strings)
- [package strconv](https://pkg.go.dev/strconv)

---

[← 03.basic-types](../03.basic-types/README.md) | [↑ 01.basics](../README.md) | [05.input-and-output →](../05.input-and-output/README.md)
