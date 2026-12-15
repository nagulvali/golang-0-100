# Input and output

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)

## Goal

Printing with fmt and reading input from users and the command line.

Every program talks to the outside world. In Go that conversation goes through a small set of tools: the `fmt` package for printing and simple scanning, `bufio` for fast line-by-line reading, `os.Args` and the `flag` package for command-line arguments, and `os.Stdout`, `os.Stderr` and `os.Stdin` as the three standard streams. This topic teaches all of them, including the formatting verbs you will use every day and the edge cases that surprise newcomers.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Nothing in this topic needs a version newer than Go 1.21.

## Contents

- [1. Printing with fmt](#1-printing-with-fmt)
  - [1.1 The three families](#11-the-three-families)
  - [1.2 Print, Println and Printf](#12-print-println-and-printf)
  - [1.3 The spacing rules (an edge case worth knowing)](#13-the-spacing-rules-an-edge-case-worth-knowing)
  - [1.4 Building strings with Sprint, Sprintln and Sprintf](#14-building-strings-with-sprint-sprintln-and-sprintf)
  - [1.5 Writing anywhere with Fprint: stdout, stderr, files and buffers](#15-writing-anywhere-with-fprint-stdout-stderr-files-and-buffers)
  - [1.6 Appending to a byte slice](#16-appending-to-a-byte-slice)
  - [1.7 Return values: bytes written and errors](#17-return-values-bytes-written-and-errors)
  - [1.8 Fast output with bufio.Writer](#18-fast-output-with-bufiowriter)
  - [1.9 The built-in print and println](#19-the-built-in-print-and-println)
  - [1.10 Printing special values](#110-printing-special-values)
  - [1.11 Types that print themselves: String and Error methods](#111-types-that-print-themselves-string-and-error-methods)
- [2. fmt verbs](#2-fmt-verbs)
  - [2.1 General verbs (work with any value)](#21-general-verbs-work-with-any-value)
  - [2.2 Booleans](#22-booleans)
  - [2.3 Integers](#23-integers)
  - [2.4 Floating-point and complex numbers](#24-floating-point-and-complex-numbers)
  - [2.5 Strings and byte slices](#25-strings-and-byte-slices)
  - [2.6 Pointers](#26-pointers)
  - [2.7 Width, precision and flags](#27-width-precision-and-flags)
  - [2.8 A tidy table with Printf](#28-a-tidy-table-with-printf)
  - [2.9 Explicit argument indexes](#29-explicit-argument-indexes)
  - [2.10 What happens when the format is wrong](#210-what-happens-when-the-format-is-wrong)
  - [2.11 Printing errors](#211-printing-errors)
- [3. Reading input](#3-reading-input)
  - [3.1 fmt.Scan: read values separated by whitespace](#31-fmtscan-read-values-separated-by-whitespace)
  - [3.2 Scan vs Scanln vs Scanf](#32-scan-vs-scanln-vs-scanf)
  - [3.3 bufio.Scanner: the everyday way to read lines](#33-bufioscanner-the-everyday-way-to-read-lines)
  - [3.4 Reading one answer from a user](#34-reading-one-answer-from-a-user)
  - [3.5 Reading numbers: scan the line, then parse with strconv](#35-reading-numbers-scan-the-line-then-parse-with-strconv)
  - [3.6 Splitting into words (or runes, or bytes)](#36-splitting-into-words-or-runes-or-bytes)
  - [3.7 Edge case: lines longer than 64 KiB](#37-edge-case-lines-longer-than-64-kib)
  - [3.8 bufio.Reader: ReadString and ReadLine](#38-bufioreader-readstring-and-readline)
  - [3.9 Reading everything at once](#39-reading-everything-at-once)
  - [3.10 Fast input for big data (competitive programming)](#310-fast-input-for-big-data-competitive-programming)
- [4. os.Args and command-line flags](#4-osargs-and-command-line-flags)
  - [4.1 os.Args](#41-osargs)
  - [4.2 Checking the argument count](#42-checking-the-argument-count)
  - [4.3 Exit codes and os.Exit](#43-exit-codes-and-osexit)
  - [4.4 The flag package: named options](#44-the-flag-package-named-options)
  - [4.5 Environment variables (bonus)](#45-environment-variables-bonus)
- [5. Quick reference](#5-quick-reference)
- [6. Common mistakes and gotchas](#6-common-mistakes-and-gotchas)
- [7. Summary](#7-summary)
- [8. Practice questions](#8-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. Printing with fmt

### 1.1 The three families

The `fmt` package has three printing styles, and each style comes in four "destinations".

| Style | What it does | Adds newline? | Adds spaces? |
| --- | --- | --- | --- |
| `Print` | Prints operands with their default format | No | Only between two operands when **neither** is a string |
| `Println` | Prints operands with their default format | Yes | Always, between every operand |
| `Printf` | Prints using a **format string** with verbs like `%d` | No (you write `\n`) | Only what the format says |

| Prefix | Writes to | Returns |
| --- | --- | --- |
| *(none)* `Print`, `Println`, `Printf` | Standard output (`os.Stdout`) | `(n int, err error)` |
| `S` `Sprint`, `Sprintln`, `Sprintf` | A new `string` | `string` |
| `F` `Fprint`, `Fprintln`, `Fprintf` | Any `io.Writer` (file, network connection, buffer, `os.Stderr`) | `(n int, err error)` |
| `Append` `Append`, `Appendln`, `Appendf` (Go 1.19+) | Appends to a `[]byte` | `[]byte` |

So once you know `Printf`, you also know `Sprintf`, `Fprintf` and `Appendf`. They take the same arguments.

### 1.2 Print, Println and Printf

```go
package main

import "fmt"

func main() {
	name := "Gopher"
	age := 14

	fmt.Print("Hello, ", name, "!\n")
	fmt.Println("Hello,", name, "you are", age)
	fmt.Printf("Hello, %s! You are %d years old.\n", name, age)
}
```

Output:

```text
Hello, Gopher!
Hello, Gopher you are 14
Hello, Gopher! You are 14 years old.
```

Notice that `Println` put a space between every value, while with `Print` we wrote the spaces ourselves.

### 1.3 The spacing rules (an edge case worth knowing)

`Println` always separates operands with one space. `Print` is subtler: it adds a space **only between two operands that are both non-strings**.

```go
package main

import "fmt"

func main() {
	fmt.Print("a", "b", "\n")    // two strings: no space
	fmt.Print(1, 2, 3, "\n")     // numbers next to numbers: spaces
	fmt.Print("x", 1, 2, "y", "\n")
	fmt.Println("a", "b", 1, 2)  // Println: always spaces
}
```

Output:

```text
ab
1 2 3
x1 2y
a b 1 2
```

### 1.4 Building strings with Sprint, Sprintln and Sprintf

The `S` versions return a string instead of printing. This is how you build messages, file names, keys and so on.

```go
package main

import "fmt"

func main() {
	id := 42
	file := fmt.Sprintf("report-%03d.txt", id)
	msg := fmt.Sprint("total=", 10, 20) // 10 and 20 get a space between them
	line := fmt.Sprintln("ends", "with", "newline")

	fmt.Println(file)
	fmt.Println(msg)
	fmt.Printf("%q\n", line)
}
```

Output:

```text
report-042.txt
total=10 20
"ends with newline\n"
```

### 1.5 Writing anywhere with Fprint: stdout, stderr, files and buffers

`Fprintf(w, ...)` writes to any value that has a `Write([]byte) (int, error)` method, that is, any `io.Writer`. The two you will use most are `os.Stdout` (normal output) and `os.Stderr` (errors and diagnostics). Keeping errors on stderr means a user can redirect real output to a file (`go run . > out.txt`) and still see the errors on the screen.

```go
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Fprintln(os.Stdout, "normal output")
	fmt.Fprintf(os.Stderr, "warning: %s\n", "disk almost full")

	var sb strings.Builder // strings.Builder is an io.Writer too
	fmt.Fprintf(&sb, "%d-%d", 2026, 12)
	fmt.Println("built:", sb.String())
}
```

Output (stdout and stderr together):

```text
normal output
warning: disk almost full
built: 2026-12
```

### 1.6 Appending to a byte slice

`fmt.Append`, `fmt.Appendln` and `fmt.Appendf` (Go 1.19+) add formatted text to the end of a `[]byte` and return the new slice. They are handy when you build output in a buffer and want to avoid creating many small strings.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	buf := []byte("log: ")
	buf = fmt.Appendf(buf, "user=%s id=%d", "ana", 7)
	buf = fmt.Appendln(buf)
	os.Stdout.Write(buf)
}
```

Output:

```text
log: user=ana id=7
```

### 1.7 Return values: bytes written and errors

`Print`, `Println`, `Printf` and the `F` versions return the number of bytes written and an error. Almost everyone ignores them when printing to the terminal. When you write to a file or a network connection the error matters, because the write can fail.

```go
package main

import "fmt"

func main() {
	n, err := fmt.Println("héllo")
	fmt.Println(n, err) // 5 characters, but 6 bytes for "héllo" plus 1 for "\n"
}
```

Output:

```text
héllo
7 <nil>
```

`n` counts **bytes**, not characters. `é` takes two bytes in UTF-8.

### 1.8 Fast output with bufio.Writer

Each `fmt.Println` to `os.Stdout` is a separate system call. That is fine for a few lines, but slow when you print hundreds of thousands. Wrap stdout in a `bufio.Writer` and remember to call `Flush` at the end, otherwise the last chunk of output is lost.

```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush() // without Flush, buffered text never reaches the screen

	for i := 1; i <= 3; i++ {
		fmt.Fprintln(w, "line", i)
	}
}
```

Output:

```text
line 1
line 2
line 3
```

> **Gotcha:** if you call `os.Exit` after writing to a `bufio.Writer`, deferred calls do not run, so `Flush` never happens and the output disappears. Flush explicitly before `os.Exit`.

### 1.9 The built-in print and println

Go also has built-in `print` and `println` functions that need no import. They write to **stderr**, their format is not guaranteed and they may be removed from the language in the future. Use them only for quick debugging inside the runtime or very low-level code. Always use `fmt` in real programs.

### 1.10 Printing special values

```go
package main

import (
	"fmt"
)

func main() {
	var p *int
	var err error
	var s []int
	var m map[string]int

	fmt.Println(p, err, s, m)
	fmt.Println([]string{"a", "b"}, map[string]int{"b": 2, "a": 1})
	fmt.Println(struct {
		X, Y int
	}{1, 2})
	fmt.Println(3.0, 2.5, 1e21, 1e-7)
	fmt.Println('A', "A"[0], string('A'))
}
```

Output:

```text
<nil> <nil> [] map[]
[a b] map[a:1 b:2]
{1 2}
3 2.5 1e+21 1e-07
65 65 A
```

Things to notice:

- nil pointers and nil interfaces print as `<nil>`. A nil slice prints `[]` and a nil map prints `map[]`, exactly like empty ones.
- **Maps are printed with sorted keys** (since Go 1.12), so the output is stable even though map iteration order is random.
- `3.0` prints as `3`. Large and tiny floats switch to exponent form. Use `%.2f` when you want fixed decimals.
- A rune (`'A'`) and a byte (`"A"[0]`) are numbers, so `Println` prints `65`. Use `%c` or `string(r)` to print the character.

### 1.11 Types that print themselves: String and Error methods

If a type has a method `String() string`, the `fmt` package calls it for `%v`, `%s` and `Println`. This interface is called `fmt.Stringer`. Error values are printed with their `Error()` method the same way. You will learn methods properly in [12.methods](../12.methods/README.md); here is a preview because it changes how values print.

```go
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

func main() {
	t := Celsius(21.456)
	fmt.Println(t)
	fmt.Printf("%v | %s | %.2f | %d\n", t, t, t, t)
}
```

Output:

```text
21.5°C
21.5°C | 21.5°C | 21.46 | %!d(main.Celsius=21.456)
```

`%.2f` ignores `String()` because it asks for a number. `%d` is the wrong verb for a float type, so `fmt` prints an error marker instead (more about those in the next section).

> **Gotcha:** never call `fmt.Sprintf("%v", c)` or `fmt.Sprint(c)` inside `c`'s own `String` method. `fmt` calls `String` again, which calls `Sprintf` again, and the program recurses until it crashes. Convert to the underlying type first, as `float64(c)` does above.

---

## 2. fmt verbs

A **verb** is the `%` placeholder inside a format string. It tells `fmt` how to format the next argument.

### 2.1 General verbs (work with any value)

| Verb | Meaning | `struct{Name string; Age int}{"Ana", 30}` prints |
| --- | --- | --- |
| `%v` | Default format | `{Ana 30}` |
| `%+v` | Default, with struct field names | `{Name:Ana Age:30}` |
| `%#v` | Go syntax: the value as you would write it in code | `main.Person{Name:"Ana", Age:30}` |
| `%T` | The type of the value | `main.Person` |
| `%%` | A literal percent sign, takes no argument | `%` |

```go
package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func main() {
	p := Person{"Ana", 30}
	fmt.Printf("%v\n", p)
	fmt.Printf("%+v\n", p)
	fmt.Printf("%#v\n", p)
	fmt.Printf("%T\n", p)
	fmt.Printf("%v %+v\n", &p, &p) // pointer to struct prints with &
	fmt.Printf("%#v %#v %#v\n", []int{1, 2}, map[string]bool{"ok": true}, "hi")
	fmt.Printf("%T %T %T %T\n", 1, 1.5, 'x', nil)
	fmt.Printf("100%%\n")
}
```

Output:

```text
{Ana 30}
{Name:Ana Age:30}
main.Person{Name:"Ana", Age:30}
main.Person
&{Ana 30} &{Name:Ana Age:30}
[]int{1, 2} map[string]bool{"ok":true} "hi"
int float64 int32 <nil>
100%
```

`%+v` and `%#v` are the best debugging tools you have. When something looks wrong, print it with `%#v`. Note that `'x'` is an `int32` because `rune` is an alias for `int32`.

### 2.2 Booleans

| Verb | Output |
| --- | --- |
| `%t` | `true` or `false` |
| `%v` | same as `%t` |

### 2.3 Integers

| Verb | Meaning | `42` prints |
| --- | --- | --- |
| `%d` | Base 10 | `42` |
| `%b` | Base 2 | `101010` |
| `%o` | Base 8 | `52` |
| `%O` | Base 8 with `0o` prefix | `0o52` |
| `%x` / `%X` | Base 16, lower or upper case | `2a` / `2A` |
| `%#x` | Base 16 with `0x` prefix | `0x2a` |
| `%c` | The character with that Unicode code point | `*` |
| `%q` | Single-quoted, escaped character literal | `'*'` |
| `%U` | Unicode format | `U+002A` |
| `%#U` | Unicode format plus the character | `U+002A '*'` |

```go
package main

import "fmt"

func main() {
	n := 42
	fmt.Printf("%d %b %o %O %x %X %#x\n", n, n, n, n, n, n, n)
	fmt.Printf("%c %q %U %#U\n", n, n, n, n)

	r := '世'
	fmt.Printf("%c %d %U %q\n", r, r, r, r)
	fmt.Printf("%d %x\n", -255, -255) // negative numbers keep the sign
}
```

Output:

```text
42 101010 52 0o52 2a 2A 0x2a
* '*' U+002A U+002A '*'
世 19990 U+4E16 '世'
-255 -ff
```

### 2.4 Floating-point and complex numbers

| Verb | Meaning | `1234.5678` prints |
| --- | --- | --- |
| `%f` / `%F` | Decimal, 6 decimals by default | `1234.567800` |
| `%.2f` | Decimal, 2 decimals (rounded) | `1234.57` |
| `%e` / `%E` | Scientific notation | `1.234568e+03` |
| `%g` / `%G` | `%e` for large exponents, `%f` otherwise, shortest exact representation | `1234.5678` |
| `%x` | Hexadecimal float | `0x1.34a456d5cfaadp+10` |
| `%v` | Same as `%g` | `1234.5678` |

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	f := 1234.5678
	fmt.Printf("%f | %.2f | %.0f | %e | %g\n", f, f, f, f, f)
	fmt.Printf("%.3g | %g | %g\n", f, 0.000001234, 1e21)
	fmt.Printf("%.2f %.2f\n", 2.675, 0.125) // rounding works on the binary value
	fmt.Println(math.Inf(1), math.Inf(-1), math.NaN())
	fmt.Printf("%v %.1f\n", 3+4i, 3+4i)
}
```

Output:

```text
1234.567800 | 1234.57 | 1235 | 1.234568e+03 | 1234.5678
1.23e+03 | 1.234e-06 | 1e+21
2.67 0.12
+Inf -Inf NaN
(3+4i) (3.0+4.0i)
```

> **Edge case:** `%.2f` of `2.675` gives `2.67`, not `2.68`. The number `2.675` cannot be stored exactly in binary, so it is really `2.67499999...`. `0.125` is stored exactly and uses round-half-to-even, giving `0.12`. For money, store whole cents in an `int`.

With `%g`, the precision means **significant digits**, not decimals: `%.3g` of `1234.5678` is `1.23e+03`.

### 2.5 Strings and byte slices

| Verb | Meaning | `"Go\n"` prints |
| --- | --- | --- |
| `%s` | The plain text | `Go` and a newline |
| `%q` | Double-quoted, Go-escaped | `"Go\n"` |
| `%#q` | Backquoted raw string if possible | `` `Go` `` (only when there is no newline) |
| `%+q` | Quoted, with non-ASCII escaped | `"caf\u00e9"` for `"café"` |
| `%x` / `%X` | Hex dump of the bytes | `476f0a` |
| `% x` | Hex dump with spaces | `47 6f 0a` |

```go
package main

import "fmt"

func main() {
	s := "café"
	fmt.Printf("%s|%q|%+q|%#q\n", s, s, s, s)
	fmt.Printf("%x|% x|% X\n", s, s, s)

	b := []byte("hi")
	fmt.Printf("%s %v %q %x\n", b, b, b, b) // %v on []byte prints numbers

	fmt.Printf("%q\n", "tab\there")
	fmt.Printf("%q\n", []string{"a b", "c"})
}
```

Output:

```text
café|"café"|"caf\u00e9"|`café`
636166c3a9|63 61 66 c3 a9|63 61 66 C3 A9
hi [104 105] "hi" 6869
"tab\there"
["a b" "c"]
```

`%q` is great for debugging strings: it shows hidden spaces, tabs and newlines.

### 2.6 Pointers

`%p` prints an address in hex with `0x`. Addresses change on every run, so they are not shown here. `%v` on a pointer to a struct, array, slice or map prints `&` and the value; on a pointer to anything else (like `*int`) it prints the address.

```go
package main

import "fmt"

func main() {
	x := 5
	p := &x
	fmt.Println(p == &x, *p)
	fmt.Printf("%T\n", p)
	var nilPtr *int
	fmt.Printf("%v %p\n", nilPtr, nilPtr)
}
```

Output:

```text
true 5
*int
<nil> 0x0
```

### 2.7 Width, precision and flags

Between `%` and the verb you can put **flags**, a **width** and a **precision**: `%[flags][width][.precision]verb`.

- **Width** is the minimum number of characters (runes). Shorter values are padded with spaces, on the left by default.
- **Precision** means decimals for `%f`/`%e`, significant digits for `%g`, and maximum characters for `%s`/`%q`.

| Flag | Effect | Example | Result |
| --- | --- | --- | --- |
| `-` | Pad on the right (left-align) | `%-6d\|` with `42` | `42    \|` |
| `0` | Pad numbers with zeros | `%06d` with `42` | `000042` |
| `+` | Always print the sign | `%+d` with `42` | `+42` |
| space | Leave a space where a `+` would go | `% d` with `42` | ` 42` |
| `#` | Alternate format: `0x`, `0`, `0b` prefixes, `%#v` Go syntax | `%#o` with `8` | `010` |

```go
package main

import "fmt"

func main() {
	fmt.Printf("|%6d|%-6d|%06d|%+d|% d|\n", 42, 42, 42, 42, 42)
	fmt.Printf("|%8.2f|%-8.2f|%08.2f|\n", 3.14159, 3.14159, -3.14159)
	fmt.Printf("|%5s|%-5s|%.2s|%5.1s|\n", "go", "go", "golang", "golang")
	fmt.Printf("|%*d|%-*d|\n", 5, 42, 5, 42) // width taken from an argument
	fmt.Printf("|%.*f|\n", 3, 3.14159)          // precision taken from an argument
	fmt.Printf("|%6s|%-6s|\n", "日本", "日本")     // width counts runes, not bytes
	fmt.Printf("|%#b|%#o|%#x|\n", 5, 8, 255)
}
```

Output:

```text
|    42|42    |000042|+42| 42|
|    3.14|3.14    |-0003.14|
|   go|go   |go|    g|
|   42|42   |
|3.142|
|    日本|日本    |
|0b101|010|0xff|
```

> **Edge case:** width counts runes, not screen columns. Wide characters like `日` take two columns in most terminals, so tables with CJK text or emoji will not line up perfectly. Use `text/tabwriter` or a dedicated library if this matters.

### 2.8 A tidy table with Printf

Width and the `-` flag are how you print aligned tables.

```go
package main

import "fmt"

func main() {
	items := []struct {
		name  string
		qty   int
		price float64
	}{
		{"Apple", 3, 0.5},
		{"Watermelon", 1, 3.25},
		{"Fig", 12, 0.2},
	}

	fmt.Printf("%-12s %4s %8s\n", "Item", "Qty", "Total")
	for _, it := range items {
		fmt.Printf("%-12s %4d %8.2f\n", it.name, it.qty, float64(it.qty)*it.price)
	}
}
```

Output:

```text
Item          Qty    Total
Apple           3     1.50
Watermelon      1     3.25
Fig            12     2.40
```

### 2.9 Explicit argument indexes

`%[n]verb` uses argument number `n` (counting from 1). The arguments after it continue from `n+1`. This lets you reuse an argument.

```go
package main

import "fmt"

func main() {
	fmt.Printf("%[1]d %[1]x %[1]o %[1]b\n", 10)
	fmt.Printf("%[2]s %[1]s\n", "world", "hello")
	fmt.Printf("%[1]s has %[2]d items, %[2]d!\n", "cart", 3)
}
```

Output:

```text
10 a 12 1010
hello world
cart has 3 items, 3!
```

### 2.10 What happens when the format is wrong

`fmt` never panics on a bad format. It prints a marker that tells you what went wrong, so you can spot it in the output.

| Problem | Example | Output |
| --- | --- | --- |
| Wrong type for verb | `Printf("%d", "hi")` | `%!d(string=hi)` |
| Too few arguments | `Printf("%d %d", 1)` | `1 %!d(MISSING)` |
| Too many arguments | `Printf("%d", 1, 2)` | `1%!(EXTRA int=2)` |
| Unknown verb | `Printf("%z", 3)` | `%!z(int=3)` |
| Bad argument index | `Printf("%[3]d", 1)` | `%!d(BADINDEX)` |
| Nil value for verb | `Printf("%d", nil)` | `%!d(<nil>)` |

```go
package main

import "fmt"

func main() {
	fmt.Printf("%d\n", "hi")
	fmt.Printf("%d %d\n", 1)
	fmt.Printf("%d|", 1, 2)
	fmt.Println()
	fmt.Printf("%z\n", 3)
	fmt.Printf("%[3]d\n", 1)
	fmt.Printf("%d\n", nil)
}
```

Output:

```text
%!d(string=hi)
1 %!d(MISSING)
1|%!(EXTRA int=2)
%!z(int=3)
%!d(BADINDEX)
%!d(<nil>)
```

The `EXTRA` marker is added at the **end** of the output, after your `\n`, which is why it often appears at the start of the next line. The good news: `go vet` (which also runs automatically during `go test`) catches all of these mistakes before you run the program:

```bash
$ go vet .
./main.go:6:14: fmt.Printf format %d has arg "hi" of wrong type string
```

### 2.11 Printing errors

When you print an `error`, use `%v` (or `%s`). To create an error with a formatted message use `fmt.Errorf`. Its special verb `%w` wraps another error so callers can inspect it later; that is covered in [14.errors](../14.errors/README.md).

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	base := errors.New("file not found")
	err := fmt.Errorf("loading config %q: %w", "app.yaml", base)
	fmt.Println(err)
	fmt.Printf("%v\n", err)
	fmt.Println(errors.Is(err, base))
}
```

Output:

```text
loading config "app.yaml": file not found
loading config "app.yaml": file not found
true
```

---

## 3. Reading input

Go has three main ways to read from the keyboard (standard input, `os.Stdin`):

| Tool | Best for | Splits on | Notes |
| --- | --- | --- | --- |
| `fmt.Scan`, `Scanln`, `Scanf` | A few values typed by a user | Spaces (and newlines for `Scan`) | Simple but slow, awkward error handling |
| `bufio.Scanner` | Reading line by line or word by word | Lines by default | **The usual choice.** Default max line length 64 KiB |
| `bufio.Reader` | Full control, very long lines | Any delimiter you pick | `ReadString('\n')` keeps the `\n` |

When you run these examples, type the input and press Enter. To end input early, press **Ctrl+D** on macOS/Linux or **Ctrl+Z then Enter** on Windows. You can also pipe input in: `echo "Ana 30" | go run .`.

### 3.1 fmt.Scan: read values separated by whitespace

`fmt.Scan` reads space-separated values into the variables you pass by **pointer** (`&x`). Newlines count as spaces, so the values can be on one line or several. It returns how many values it filled and an error.

<!-- stdin: Ana 30\n -->
```go
package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Print("Name and age: ")
	n, err := fmt.Scan(&name, &age)
	if err != nil {
		fmt.Println("error:", err, "filled:", n)
		return
	}
	fmt.Printf("%s will be %d next year\n", name, age+1)
}
```

When the input `Ana 30` is piped in (`echo "Ana 30" | go run .`), the output is:

```text
Name and age: Ana will be 31 next year
```

When you type in a terminal instead, the text you type and your Enter key are echoed after the prompt, so the answer appears on the next line.

If the user types `Ana thirty` instead, `Scan` stops at the bad value and returns an error:

<!-- stdin: Ana thirty\n -->
```go
package main

import "fmt"

func main() {
	var name string
	var age int
	n, err := fmt.Scan(&name, &age)
	fmt.Println(n, err)
}
```

Output:

```text
1 expected integer
```

### 3.2 Scan vs Scanln vs Scanf

| Function | Newline handling |
| --- | --- |
| `fmt.Scan` | Newlines are just whitespace. Keeps reading until all variables are filled. |
| `fmt.Scanln` | Stops at a newline. All values must be on one line, and nothing extra may follow. |
| `fmt.Scanf` | Follows a format string, like `Printf` in reverse. Newlines in the input must match newlines in the format. |

The string versions `fmt.Sscan`, `fmt.Sscanln` and `fmt.Sscanf` read from a string instead of stdin, which makes them easy to demonstrate:

```go
package main

import "fmt"

func main() {
	var a, b int

	n, err := fmt.Sscan("10\n20", &a, &b)
	fmt.Println("Sscan:  ", n, err, a, b)

	a, b = 0, 0
	n, err = fmt.Sscanln("10\n20", &a, &b)
	fmt.Println("Sscanln:", n, err, a, b)

	var y, m, d int
	n, err = fmt.Sscanf("2026-12-14", "%d-%d-%d", &y, &m, &d)
	fmt.Println("Sscanf: ", n, err, y, m, d)

	var word string
	n, err = fmt.Sscan("hello world", &word) // only one variable, reads one word
	fmt.Println("one word:", n, err, word)
}
```

Output:

```text
Sscan:   2 <nil> 10 20
Sscanln: 1 unexpected newline 10 0
Sscanf:  3 <nil> 2026 12 14
one word: 1 <nil> hello
```

> **Gotcha:** `%s` and `Scan` into a string read **one word**. You cannot read a full line containing spaces with `fmt.Scan`. Use `bufio.Scanner` for that.

> **Gotcha:** after a failed `Scan`, the bad input is still waiting in stdin. A loop that keeps calling `Scan` on the same bad input will spin forever. Reading line by line with `bufio.Scanner` and then parsing each line avoids this.

### 3.3 bufio.Scanner: the everyday way to read lines

`bufio.Scanner` reads input one **token** at a time. By default a token is a line, with the trailing `\n` (and `\r\n` on Windows) removed.

The pattern is always the same: loop on `Scan()`, read `Text()`, then check `Err()` after the loop. Below, the program is fed this input (the last line has no newline at the end):

```bash
first line
second line with spaces

last
```

<!-- stdin: first line\nsecond line with spaces\n\nlast -->
```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	lineNo := 0
	for sc.Scan() { // false at end of input or on error
		lineNo++
		fmt.Printf("%d: %q\n", lineNo, sc.Text())
	}
	if err := sc.Err(); err != nil { // nil at a normal end of input
		fmt.Fprintln(os.Stderr, "read error:", err)
	}
	fmt.Println("lines:", lineNo)
}
```

Output:

```text
1: "first line"
2: "second line with spaces"
3: ""
4: "last"
lines: 4
```

Notice that the empty line is a real (empty) token, and the last line counts even without a final newline.

### 3.4 Reading one answer from a user

A common beginner need: ask a question, read the whole answer line, and trim spaces.

<!-- stdin:   Ana Lima  \n -->
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)

	fmt.Print("Your full name: ")
	if !sc.Scan() {
		fmt.Println("no input")
		return
	}
	name := strings.TrimSpace(sc.Text())
	fmt.Printf("Hello, %s! (%d characters)\n", name, len([]rune(name)))
}
```

With the input `  Ana Lima  ` (extra spaces around it) piped in, the output is:

```text
Your full name: Hello, Ana Lima! (8 characters)
```

> **Gotcha:** create **one** `bufio.Scanner` for stdin and reuse it. A scanner reads ahead into its buffer, so a second scanner on the same `os.Stdin` (or mixing a scanner with `fmt.Scan`) can lose input that the first one already buffered.

### 3.5 Reading numbers: scan the line, then parse with strconv

Read text with the scanner, then convert with `strconv.Atoi` or `strconv.ParseFloat` (see [strconv](../04.strings-runes-bytes/README.md#4-strconv)). This gives you clear error messages and lets you skip bad lines.

<!-- stdin: 10\n20\nabc\n  5 \n -->
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sum := 0
	for sc.Scan() {
		text := strings.TrimSpace(sc.Text())
		n, err := strconv.Atoi(text)
		if err != nil {
			fmt.Printf("skipping %q: %v\n", text, err)
			continue
		}
		sum += n
	}
	fmt.Println("sum:", sum)
}
```

With the input lines `10`, `20`, `abc` and `  5 `, the output is:

```text
skipping "abc": strconv.Atoi: parsing "abc": invalid syntax
sum: 35
```

### 3.6 Splitting into words (or runes, or bytes)

Call `Split` before the first `Scan` to change what a token is.

| Split function | Token |
| --- | --- |
| `bufio.ScanLines` (default) | One line, without `\n` or `\r\n` |
| `bufio.ScanWords` | One space-separated word |
| `bufio.ScanRunes` | One UTF-8 character |
| `bufio.ScanBytes` | One byte |

<!-- stdin: the quick  brown\nfox jumps -->
```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Split(bufio.ScanWords)
	count := 0
	for sc.Scan() {
		count++
		fmt.Print("[", sc.Text(), "] ")
	}
	fmt.Println("\nwords:", count)
}
```

With the input lines `the quick  brown` and `fox jumps`, the output is:

```text
[the] [quick] [brown] [fox] [jumps] 
words: 5
```

### 3.7 Edge case: lines longer than 64 KiB

`bufio.Scanner` refuses tokens longer than `bufio.MaxScanTokenSize` (64 KiB). When it meets one, `Scan` returns false and `Err()` returns `bufio.ErrTooLong`. If you never check `Err()`, your program silently stops reading. Give the scanner a bigger buffer when you expect long lines:

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	long := strings.Repeat("x", 100_000) + "\nshort\n"

	sc := bufio.NewScanner(strings.NewReader(long))
	for sc.Scan() {
	}
	fmt.Println("default buffer:", sc.Err())

	sc = bufio.NewScanner(strings.NewReader(long))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024) // start at 64 KiB, allow up to 1 MiB
	for sc.Scan() {
		fmt.Println("line length:", len(sc.Text()))
	}
	fmt.Println("bigger buffer:", sc.Err())
}
```

Output:

```text
default buffer: bufio.Scanner: token too long
line length: 100000
line length: 5
bigger buffer: <nil>
```

`strings.NewReader` turns a string into an `io.Reader`, the same kind of thing as `os.Stdin`. It is the easiest way to test input code without typing.

### 3.8 bufio.Reader: ReadString and ReadLine

`bufio.Reader` gives lower-level control. `ReadString('\n')` reads up to **and including** the delimiter. At the end of input it returns whatever is left together with `io.EOF`, so the last line may come with an error, and you must handle both.

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	r := bufio.NewReader(strings.NewReader("one\r\ntwo\nthree"))
	for {
		line, err := r.ReadString('\n')
		line = strings.TrimRight(line, "\r\n") // remove \n and Windows \r
		if line != "" {
			fmt.Printf("%q\n", line)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("error:", err)
			break
		}
	}
}
```

Output:

```text
"one"
"two"
"three"
```

> **Edge case:** the last line `"three"` has no `\n`, so it arrives together with `io.EOF`. A loop that breaks on `err != nil` **before** using `line` drops the last line. Process the data first, then check the error.

### 3.9 Reading everything at once

For small inputs you can read all of stdin into memory with `io.ReadAll(os.Stdin)` and then split it. Do not do this with input that might be huge.

<!-- stdin: 3 1 2\n9 8\n -->
```go
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fields := strings.Fields(string(data))
	fmt.Println(len(fields), fields)
}
```

With the input lines `3 1 2` and `9 8`, the output is:

```text
5 [3 1 2 9 8]
```

### 3.10 Fast input for big data (competitive programming)

`fmt.Scan` is slow for millions of numbers because it uses reflection and unbuffered reads. The fast pattern is a `bufio.Reader` with `fmt.Fscan`, or a word scanner with `strconv.Atoi`, and a `bufio.Writer` for output.

<!-- stdin: 4\n10 20 30 40\n -->
```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)
	total := 0
	for range n {
		var x int
		fmt.Fscan(in, &x)
		total += x
	}
	fmt.Fprintln(out, total)
}
```

With the input `4` on one line and `10 20 30 40` on the next, the output is:

```text
100
```

(`for range n` loops `n` times; it needs Go 1.22+ and is explained in [06.control-flow](../06.control-flow/README.md).)

---

## 4. os.Args and command-line flags

### 4.1 os.Args

`os.Args` is a `[]string` holding the command line. `os.Args[0]` is the program's own path, and the real arguments start at `os.Args[1]`. The shell splits arguments on spaces, and quotes keep words together.

<!-- args: hello "big world" 42 -->
```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("count:", len(os.Args))
	for i, a := range os.Args[1:] {
		fmt.Printf("arg %d: %q\n", i+1, a)
	}
}
```

Running `go run . hello "big world" 42` in a terminal gives:

```text
count: 4
arg 1: "hello"
arg 2: "big world"
arg 3: "42"
```

Quoting is done by the **shell**, not by Go: the shell removes the quotes and passes `big world` as one argument. Go receives exactly what the shell passes. Also note:

- `os.Args[0]` with `go run` is a temporary path like `/tmp/go-build.../exe/main`, because `go run` compiles to a temp folder first. After `go build`, it is the path you typed, such as `./app`.
- Everything is a **string**. `"42"` must be converted with `strconv.Atoi`.
- Arguments after `go run .` belong to your program. Arguments before `.` belong to `go run` itself.

### 4.2 Checking the argument count

Indexing `os.Args[1]` when the user typed no arguments panics with `index out of range`. Always check `len(os.Args)` first and print a usage message to stderr with a non-zero exit code.

<!-- args: 7 5 -->
```go
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <a> <b>\n", os.Args[0])
		os.Exit(2) // 2 is the usual code for "bad usage"
	}
	a, errA := strconv.Atoi(os.Args[1])
	b, errB := strconv.Atoi(os.Args[2])
	if errA != nil || errB != nil {
		fmt.Fprintln(os.Stderr, "both arguments must be whole numbers")
		os.Exit(1)
	}
	fmt.Printf("%d + %d = %d\n", a, b, a+b)
}
```

Running `go run . 7 5` gives:

```text
7 + 5 = 12
```

### 4.3 Exit codes and os.Exit

A program's **exit code** tells the shell and scripts whether it succeeded: `0` means success, anything else means failure. Returning from `main` normally exits with `0`. An unrecovered panic exits with `2`.

`os.Exit(code)` stops the program **immediately**:

- Deferred functions do **not** run.
- Buffered output that was not flushed is lost.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("this never prints")
	fmt.Println("exiting")
	os.Exit(0)
}
```

Output:

```text
exiting
```

A good pattern for larger programs is to keep all the logic in a `run() error` function, and let `main` be the only place that calls `os.Exit`:

<!-- args: a.txt -->
```go
package main

import (
	"errors"
	"fmt"
	"os"
)

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("no arguments given")
	}
	fmt.Println("processing", args)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
```

Running `go run . a.txt` gives:

```text
processing [a.txt]
```

With no arguments it prints `error: no arguments given` to stderr and exits with code 1.

### 4.4 The flag package: named options

Real tools use options like `-name=Ana -count 3 -v`. The standard `flag` package parses them for you, converts types, supplies defaults and generates `-h` help text.

<!-- args: -name=Ana -count 2 -v extra1 extra2 -->
```go
package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "World", "who to greet")
	count := flag.Int("count", 1, "how many times")
	verbose := flag.Bool("v", false, "verbose output")

	var level float64
	flag.Float64Var(&level, "level", 0.5, "a level between 0 and 1")

	flag.Parse() // must be called before reading any flag

	for range *count {
		fmt.Printf("Hello, %s!\n", *name)
	}
	fmt.Println("verbose:", *verbose, "level:", level)
	fmt.Println("remaining args:", flag.Args(), flag.NArg())
}
```

Running `go run . -name=Ana -count 2 -v extra1 extra2` gives:

```text
Hello, Ana!
Hello, Ana!
verbose: true level: 0.5
remaining args: [extra1 extra2] 2
```

How `flag` works:

- `flag.String`, `flag.Int`, `flag.Bool`, `flag.Duration`, ... return a **pointer**, so you read the value with `*name`. The `...Var` versions write into a variable you own.
- These forms are all accepted: `-name=Ana`, `-name Ana`, `--name=Ana`, `--name Ana`.
- Boolean flags are special: `-v` alone means true. To set false, write `-v=false`. Writing `-v false` does **not** work: `false` becomes a positional argument.
- Parsing **stops at the first non-flag argument** (or at `--`). In `go run . file.txt -v`, the `-v` is not parsed; it ends up in `flag.Args()`.
- An unknown flag or a bad value prints an error plus usage and exits with code 2. `-h` or `-help` prints usage and exits with code 0.

Running the program with `-h` prints the generated help (here after `go build -o app .`):

```bash
$ ./app -h
Usage of ./app:
  -count int
    	how many times (default 1)
  -level float
    	a level between 0 and 1 (default 0.5)
  -name string
    	who to greet (default "World")
  -v	verbose output
```

### 4.5 Environment variables (bonus)

Configuration often comes from environment variables. `os.Getenv` returns `""` when a variable is unset; `os.LookupEnv` tells you whether it was set at all, which matters when an empty value is meaningful.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	os.Setenv("APP_MODE", "")
	fmt.Printf("%q\n", os.Getenv("APP_MODE"))
	fmt.Printf("%q\n", os.Getenv("SURELY_NOT_SET_123"))

	v, ok := os.LookupEnv("APP_MODE")
	fmt.Printf("%q %v\n", v, ok)
	v, ok = os.LookupEnv("SURELY_NOT_SET_123")
	fmt.Printf("%q %v\n", v, ok)
}
```

Output:

```text
""
""
"" true
"" false
```

---

## 5. Quick reference

| I want to... | Use |
| --- | --- |
| Print values with spaces and a newline | `fmt.Println(a, b)` |
| Print with a format | `fmt.Printf("%s is %d\n", name, age)` |
| Build a string | `fmt.Sprintf(...)` or `strings.Builder` + `fmt.Fprintf` |
| Print an error message | `fmt.Fprintln(os.Stderr, "error:", err)` |
| See a value's structure while debugging | `fmt.Printf("%#v\n", v)` or `%+v` |
| See a value's type | `fmt.Printf("%T\n", v)` |
| Show hidden whitespace in a string | `fmt.Printf("%q\n", s)` |
| Two decimals | `%.2f` |
| Pad to width 8, left-aligned | `%-8s` / `%-8d` |
| Zero-pad a number to 3 digits | `%03d` |
| Hex with `0x` | `%#x` |
| Print a rune as a character | `%c` or `string(r)` |
| Read a few whitespace-separated values | `fmt.Scan(&a, &b)` |
| Read lines | `bufio.NewScanner(os.Stdin)` + `for sc.Scan()` + `sc.Err()` |
| Read words | `sc.Split(bufio.ScanWords)` |
| Read very long lines | `sc.Buffer(buf, max)` or `bufio.Reader.ReadString('\n')` |
| Convert text to a number | `strconv.Atoi`, `strconv.ParseFloat` |
| Get command-line arguments | `os.Args[1:]` |
| Named options | `flag.String/Int/Bool` + `flag.Parse()` |
| Fast output | `bufio.NewWriter(os.Stdout)` + `defer w.Flush()` |
| Exit with a code | `os.Exit(1)` (skips defers) |

## 6. Common mistakes and gotchas

1. **Forgetting `\n` with `Printf`.** `Printf` does not add a newline; your next output runs on the same line.
2. **Using `Println` with a format string.** `fmt.Println("age: %d", 5)` prints `age: %d 5`. Use `Printf`.
3. **Passing values instead of pointers to Scan.** `fmt.Scan(x)` cannot change `x`; you must pass `&x`. It returns an error like `type not a pointer: int`.
4. **Expecting `fmt.Scan` to read a whole line.** It reads one word per string variable. Use `bufio.Scanner`.
5. **Ignoring `sc.Err()`.** A too-long line or a read error silently ends the loop.
6. **Forgetting `\r` from Windows files.** `bufio.Scanner` strips `\r\n`, but `ReadString('\n')` does not. Trim with `strings.TrimRight(line, "\r\n")`.
7. **Dropping the last line with `ReadString`.** The final line without a newline comes with `io.EOF`. Use the data, then check the error.
8. **Indexing `os.Args[1]` without checking the length** causes a panic.
9. **Forgetting `flag.Parse()`.** Every flag keeps its default value.
10. **Calling `os.Exit` with deferred work pending.** Defers do not run; `bufio.Writer` output is lost.
11. **Wrong verb for the type.** `%d` with a string prints `%!d(string=...)`. Run `go vet`.
12. **Infinite recursion in a `String()` method** that formats its own receiver with `%v` or `%s`.
13. **Printing money with floats.** `%.2f` of `2.675` is `2.67`. Store cents as integers.
14. **Thinking `%5s` aligns emoji and CJK text.** Width counts runes, not display columns.

## 7. Summary

- `fmt` has three styles (`Print`, `Println`, `Printf`) in four destinations (stdout, `S` string, `F` writer, `Append` byte slice).
- `Println` adds spaces and a newline; `Print` adds spaces only between non-strings; `Printf` follows a format.
- The verbs you will use most: `%v`, `%+v`, `%#v`, `%T`, `%d`, `%s`, `%q`, `%f`/`%.2f`, `%x`, `%c`, `%t`, `%p`, `%%`.
- Format is `%[flags][width][.precision]verb`; flags are `-`, `0`, `+`, space and `#`.
- Bad formats never panic; they print `%!verb(...)` markers. `go vet` catches them.
- Read lines with `bufio.Scanner` (check `Err()`), parse with `strconv`. Use `fmt.Scan` only for tiny programs.
- `os.Args[0]` is the program; arguments start at index 1 and are all strings. Use `flag` for named options.
- Write errors to `os.Stderr` and signal failure with a non-zero exit code via `os.Exit`, which skips defers.

## 8. Practice questions

1. What does `fmt.Print("a", 1, 2, "b")` print, and why?
2. Write a `Printf` call that prints `007|   3.14|left  |` from `7`, `3.14159` and `"left"`.
3. What does `fmt.Printf("%d items\n", "five")` print? How could you have caught it before running?
4. Which verb would you use to see whether a string contains a trailing tab?
5. Write a program that reads lines from stdin until end of input and prints the longest one. Make sure it works with lines longer than 64 KiB.
6. A user runs `go run . report.txt -v` and your `-v` flag stays false. Why?
7. Why does `defer w.Flush()` not help if the program later calls `os.Exit(1)`?
8. Write a tiny calculator: `go run . 3 + 4` prints `7`. Support `+ - x /`, print a usage message for wrong input and exit with code 2.
9. What is the difference between `os.Getenv("X") == ""` and `_, ok := os.LookupEnv("X")`?
10. Give a type `Point` a `String()` method that prints `(x, y)`, then print a `[]Point` with `Println`. What do you see?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 04.strings-runes-bytes](../04.strings-runes-bytes/README.md) | [↑ 01.basics](../README.md) | [06.control-flow →](../06.control-flow/README.md)
