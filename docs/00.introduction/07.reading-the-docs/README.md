# Reading the docs

> **Level:** Beginner · **Lessons:** 2 · Part of [00.introduction](../README.md)
>
> All commands and examples are tested with **Go 1.27** (go1.27.5). Web pages change over time; the *structure* of what you will find there is stable, and every page below is reachable from [go.dev/doc](https://go.dev/doc/).

## Goal

Stop depending on tutorials and search results. Learn to answer your own questions in a minute or two, from the places that are always correct for your Go version: `go doc` in the terminal, **pkg.go.dev** in the browser, the **language specification**, **Effective Go**, the **Go FAQ** and the **standard library source** itself.

## Contents

- [Quick reference](#quick-reference)
- [1. go doc and pkg.go.dev](#1-go-doc-and-pkggodev)
  - [1.1 Where Go documentation comes from](#11-where-go-documentation-comes-from)
  - [1.2 `go doc` in detail](#12-go-doc-in-detail)
  - [1.3 All the ways to ask `go doc`](#13-all-the-ways-to-ask-go-doc)
  - [1.4 Reading a generic signature](#14-reading-a-generic-signature)
  - [1.5 pkg.go.dev: the web version](#15-pkggodev-the-web-version)
  - [1.6 Examples are tested documentation](#16-examples-are-tested-documentation)
  - [1.7 Judging a third-party package](#17-judging-a-third-party-package)
  - [1.8 Documentation for the toolchain itself](#18-documentation-for-the-toolchain-itself)
  - [1.9 Reading the standard library source](#19-reading-the-standard-library-source)
  - [1.10 Searching effectively](#110-searching-effectively)
  - [1.11 Common mistakes](#111-common-mistakes)
  - [1.12 Practice](#112-practice)
- [2. The spec and Effective Go](#2-the-spec-and-effective-go)
  - [2.1 The reading list, and what each one is for](#21-the-reading-list-and-what-each-one-is-for)
  - [2.2 The Go specification](#22-the-go-specification)
  - [2.3 How to read the spec](#23-how-to-read-the-spec)
  - [2.4 The spec is versioned](#24-the-spec-is-versioned)
  - [2.5 Effective Go](#25-effective-go)
  - [2.6 The Go FAQ](#26-the-go-faq)
  - [2.7 A habit: when you have a question, climb this ladder](#27-a-habit-when-you-have-a-question-climb-this-ladder)
  - [2.8 Common mistakes](#28-common-mistakes)
  - [2.9 Practice](#29-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| Your question | Go here |
| --- | --- |
| What does `strings.Cut` do? | `go doc strings.Cut` |
| What methods does `time.Duration` have? | `go doc time.Duration` |
| How is `strings.Repeat` written? | `go doc -src strings.Repeat` |
| Which package should I use for X? | [pkg.go.dev](https://pkg.go.dev) search, then check the signals in section 1.7 |
| What does this `go` command flag do? | `go help build`, `go help environment`, `go help modules` |
| Is this syntax legal? What exactly does it mean? | [The spec](https://go.dev/ref/spec) |
| How should I write this in idiomatic Go? | [Effective Go](https://go.dev/doc/effective_go), [Code Review Comments](https://go.dev/wiki/CodeReviewComments) |
| Why is Go designed this way? | [Go FAQ](https://go.dev/doc/faq) |
| What changed in Go version N? | [Release notes](https://go.dev/doc/devel/release): `go.dev/doc/go1.27` |
| How do I do X with modules? | [go.dev/ref/mod](https://go.dev/ref/mod) |
| Why does this compile error happen? | Search the **exact message** (without your file names), plus `golang` |
| I want runnable examples | A package's **Examples** on pkg.go.dev, or [gobyexample.com](https://gobyexample.com), or [go.dev/tour](https://go.dev/tour) |

---

## 1. go doc and pkg.go.dev

### 1.1 Where Go documentation comes from

Go has no separate documentation language. **Documentation is comments in the source code**, written directly above the thing they describe. Every tool (the terminal, the website, your editor's hover popup) reads the same comments, so the docs always match the code you have.

```go
// Package greet builds greetings.
package greet

// Hello returns a friendly greeting for name.
// An empty name greets "stranger".
func Hello(name string) string { /* ... */ }
```

```console
$ go doc example.com/hello/greet
package greet // import "example.com/hello/greet"

Package greet builds greetings.

func Hello(name string) string
$ go doc greet.Hello
package greet // import "example.com/hello/greet"

func Hello(name string) string
    Hello returns a friendly greeting for name. An empty name greets "stranger".
```

How to write these comments yourself is in `01.basics/02.comments-and-godoc`. Here we learn to **read** them.

### 1.2 `go doc` in detail

`go doc` works offline, answers in milliseconds and always matches your installed Go version and the versions in your `go.mod`. Learn to read its output:

```console
$ go doc strings.Builder
package strings // import "strings"

type Builder struct {
	// Has unexported fields.
}
    A Builder is used to efficiently build a string using Builder.Write methods.
    It minimizes memory copying. The zero value is ready to use. Do not copy a
    non-zero Builder.

func (b *Builder) Cap() int
func (b *Builder) Grow(n int)
func (b *Builder) Len() int
func (b *Builder) Reset()
func (b *Builder) String() string
func (b *Builder) Write(p []byte) (int, error)
func (b *Builder) WriteByte(c byte) error
func (b *Builder) WriteRune(r rune) (int, error)
func (b *Builder) WriteString(s string) (int, error)
```

What to notice in that output:

| You see | It tells you |
| --- | --- |
| `package strings // import "strings"` | The import path to use |
| `type Builder struct { // Has unexported fields. }` | You can't set its fields; use its methods |
| "The **zero value** is ready to use." | `var b strings.Builder` works with no constructor |
| "Do not copy a non-zero Builder." | A rule that is not enforced by the compiler; breaking it panics or misbehaves at run time |
| `func (b *Builder) ...` | **Pointer receiver** methods: call them on an addressable variable |
| `(n int, err error)`, `(int, error)` | The function can fail: check the error |

A function's doc comment answers four questions. Read them in this order: **what does it return**, **when does it panic or fail**, **what happens at the edges** (empty input, `nil`, zero), **who owns the memory** (is the result shared with the input?). For example:

```console
$ go doc strings.Repeat
package strings // import "strings"

func Repeat(s string, count int) string
    Repeat returns a new string consisting of count copies of the string s.

    It panics if count is negative or if the result of (len(s) * count)
    overflows.
```

That second paragraph (`It panics if count is negative`) is an edge case you would otherwise discover in production. Reading the full text of what you call is the single habit that most separates experienced Go programmers from beginners.

### 1.3 All the ways to ask `go doc`

| Command | Shows |
| --- | --- |
| `go doc` | The package in the current folder |
| `go doc strings` | The package overview and every exported name |
| `go doc -short strings` | One line per exported name (great for browsing) |
| `go doc strings.Cut` | One function |
| `go doc strings Cut` | The same, as two arguments |
| `go doc strings.Builder` | A type with its methods and constructors |
| `go doc strings.Builder.WriteString` | One method |
| `go doc time.Duration` | A type, with the constants and functions that belong to it |
| `go doc http.Server.Addr` | One struct field |
| `go doc -all time` | The complete package documentation, in one stream |
| `go doc -src strings.Repeat` | The **source code** of the function |
| `go doc -ex strings` | Also lists runnable examples (Go 1.27) |
| `go doc -u strings.indexFunc` | **Unexported** names too (documentation for maintainers) |
| `go doc -c json.number` | Case-sensitive matching |
| `go doc -cmd cmd/gofmt` | Documentation of a command (`package main`) |
| `go doc rsc.io/quote` | A third-party package your module uses |
| `go doc rsc.io/quote@v1.5.2` | A specific module version (Go 1.27) |
| `go doc ./greet` | A package in your module, by folder |
| `go doc -http` | Serves HTML docs in your browser for the current package (downloads the documentation server `pkgsite` the first time, so it needs network access once) |

Package names can be **abbreviated to the end of their path**, and lower-case matches both cases:

```console
$ go doc json | head -4                     # means encoding/json
package json // import "encoding/json"

Package json implements encoding and decoding of JSON as defined in RFC 7159.
$ go doc sort.Slice | head -3
package sort // import "sort"

func Slice(x any, less func(i, j int) bool)
$ go doc slices.Sort | head -4
package slices // import "slices"

func Sort[S ~[]E, E cmp.Ordered](x S)
    Sort sorts a slice of any ordered type in ascending order. When sorting
```

> **Edge case: ambiguous names.** Several packages can share a last element: `html/template` and `text/template`, `math/rand` and `math/rand/v2`, `crypto/rand`. `go doc` picks the first match in a fixed order and may not be the one you meant:
>
> ```console
> $ go doc template | head -2
> package template // import "html/template"
> $ go doc text/template | head -2
> package template // import "text/template"
> $ go doc rand | head -2
> package rand // import "math/rand"
> $ go doc math/rand/v2.IntN
> package rand // import "math/rand/v2"
>
> func IntN(n int) int
>     IntN returns, as an int, a pseudo-random number in the half-open interval
>     [0,n) from the default Source. It panics if n <= 0.
> ```
>
> Always write the **full path** when the short name could be ambiguous, and read the `import "..."` line of the output to see which package you got.

> **Edge case: missing symbols.** A name that does not exist prints an error and exits with status 1: `doc: no symbol Nope in package strings`. A name that exists but is **unexported** also fails unless you add `-u`.

### 1.4 Reading a generic signature

Documentation is the easiest place to practise reading generics (taught fully in `02.advanced/01.generics`):

```text
func Sort[S ~[]E, E cmp.Ordered](x S)
```

| Part | Meaning |
| --- | --- |
| `[S ~[]E, E cmp.Ordered]` | Two **type parameters** `S` and `E` |
| `E cmp.Ordered` | `E` can be any type that supports `<` and `>` (numbers, strings) |
| `S ~[]E` | `S` can be any slice type whose elements are `E` (including named types like `type Names []string`) |
| `(x S)` | Takes one slice |

Reading it as English: "Sort takes a slice of any ordered element type." You don't need to understand the notation to *use* it: `slices.Sort(names)` just works.

### 1.5 pkg.go.dev: the web version

**[pkg.go.dev](https://pkg.go.dev)** is the official documentation site for **every public Go module**, built from the same comments. Use it for:

- the **standard library** at [pkg.go.dev/std](https://pkg.go.dev/std);
- **third-party packages**, with versions, license, and who imports them;
- **runnable examples**, which the site can run and edit in the browser (the same Playground as in [Go Playground](../04.first-program/README.md#3-go-playground));
- **search**: type a name (`uuid`, `sqlite`, `jwt`) or a task.

The URL pattern is predictable, so you often skip the search box:

```text
https://pkg.go.dev/strings                          the strings package
https://pkg.go.dev/strings#Cut                      jump to Cut
https://pkg.go.dev/strings#Builder.WriteString      a method
https://pkg.go.dev/github.com/google/uuid           a third-party package
https://pkg.go.dev/github.com/google/uuid@v1.6.0    a specific version
https://pkg.go.dev/golang.org/x/sync/errgroup       an official extension package
https://pkg.go.dev/math/rand/v2                     a package's v2
https://pkg.go.dev/std@go1.26.0/strings             the standard library as of Go 1.26
https://pkg.go.dev/about                            the site's own help
```

Anatomy of a package page:

| Area | What is there | Why you care |
| --- | --- | --- |
| Top bar | Module path, version, publish date, license, "Valid go.mod", "Stable version" | Quick quality signals (section 1.7) |
| **Overview** | The package comment | What the package is for; often a getting-started example |
| **Index** | A table of contents of every exported name | Scan it first to see the shape of the API |
| **Constants / Variables / Functions / Types** | Each declaration with its doc comment; methods and constructors are grouped under their type | The reference |
| **Examples** | Small runnable programs for functions and types | The fastest way to learn *how* to call something |
| **Source Files** | The files of the package | Click through to read the real code |
| **Directories** | Sub-packages | Big modules have many packages |
| **Versions** tab | Every released version and the date | Is it maintained? What's new? |
| **Imports** tab | What this package depends on | Heavy dependencies are a cost |
| **Imported By** tab | How many packages use it | A strong popularity signal |
| **Licenses** tab | The license text | Can you use it in your project? |
| **Vulnerabilities** | Known security issues from the Go vulnerability database | Never ignore this |

A **"Deprecated"** marker appears on names whose doc comment has a paragraph starting with `Deprecated:`. The compiler still accepts them, and editors and linters warn:

```text
// Deprecated: Use NewTicker instead.
```

For example, in the standard library you will find old APIs like `ioutil.ReadAll` marked deprecated, with the replacement named in the text. Always follow the pointer.

### 1.6 Examples are tested documentation

Examples on pkg.go.dev come from functions named `ExampleXxx` in `_test.go` files. They are **compiled and run by `go test`**, which compares what they print with an `// Output:` comment, so they cannot go out of date:

```go
package greet_test

import (
	"fmt"

	"example.com/hello/greet"
)

func ExampleHello() {
	fmt.Println(greet.Hello("gopher"))
	// Output: Hello, Gopher!
}
```

`go test` fails if the output differs. You will write your own in `01.basics/16.testing-basics`. When a package's docs are thin, read its **examples** and its **tests**: they show the intended usage better than any prose.

### 1.7 Judging a third-party package

Before you add a dependency, spend two minutes on its pkg.go.dev page:

| Signal | Good sign | Warning sign |
| --- | --- | --- |
| **Imported by** | Hundreds or thousands | Zero or a handful (it may still be good, but you'll be on your own) |
| **Latest version / date** | Recent, with tagged releases (`v1.x.y`) | Years old, or only a pseudo-version (`v0.0.0-2019...`) |
| **Stable version** | "Yes" (v1 or higher) | `v0.x`: the API may change at any time |
| **License** | MIT, BSD, Apache-2.0 (permissive) | None shown, or a license that doesn't fit your project |
| **Vulnerabilities** | None | Unfixed entries |
| **Imports** | Few, mostly standard library | Dozens of heavy dependencies |
| **Docs and examples** | Overview and examples present | Names without comments |
| **Repository** (link at top) | Active issues and recent commits, README, tests, CI | Archived, abandoned, or one big commit |
| **Maintainer** | An organisation, or a known maintainer | Unknown, no way to contact |

Go's culture is: *a little copying is better than a little dependency*. If the standard library does the job, use it. If you need ten lines from a library, consider writing them.

### 1.8 Documentation for the toolchain itself

| Command | Shows |
| --- | --- |
| `go help` | List of all commands |
| `go help build` | Everything about `go build`: flags, behaviour |
| `go help environment` | Every environment variable |
| `go help modules`, `go help go.mod` | Modules and the `go.mod` format |
| `go help packages` | The pattern syntax (`./...`, `std`, `all`) |
| `go help importpath` | Import path syntax |
| `go help buildconstraint` | `//go:build` lines |
| `go help testflag`, `go help testfunc` | `go test` flags and test function conventions |
| `go help cache` | The build cache |
| `go doc cmd/go` | The same text as one page |
| `go tool vet help`, `go tool fix help` | The analyzers behind `go vet` and `go fix` |

And on the web: **[go.dev/ref/mod](https://go.dev/ref/mod)** (the complete module reference), **[go.dev/doc/cmd](https://go.dev/doc/cmd)** (the commands), **[go.dev/doc/godebug](https://go.dev/doc/godebug)** (compatibility settings) and the **release notes** for every version.

### 1.9 Reading the standard library source

The standard library is **excellent, readable Go**, and it is on your disk. When the docs leave a question open, read the code:

```console
$ go doc -src strings.Repeat | head -14
package strings // import "strings"

// Repeat returns a new string consisting of count copies of the string s.
//
// It panics if count is negative or if the result of (len(s) * count)
// overflows.
func Repeat(s string, count int) string {
	switch count {
	case 0:
		return ""
	case 1:
		return s
...
$ ls "$(go env GOROOT)/src/strings"          # the whole package, including its tests
```

Your editor's **go to definition** (F12) jumps into the same files. Third-party code is in the **module cache** (`$(go env GOMODCACHE)`, read-only). A few places to start reading: `strings`, `sort`, `bufio`, `errors`, `sync/once.go`, `container/list` and the `net/http` server. Read the **tests** too (`*_test.go`): they list the edge cases the authors worried about.

### 1.10 Searching effectively

| Do | Don't |
| --- | --- |
| Search the **exact error message**, without your file names and line numbers, and add `golang` | Search "go not working" |
| Add the **Go version** for anything new (`go 1.27 generic methods`) | Trust answers from before 2022 about generics, modules or `GOPATH` |
| Prefer **go.dev**, **pkg.go.dev**, the Go blog and the official wiki, then GitHub issues and the Go forum | Copy code from an answer without reading the docs of what it calls |
| Check the **date** of every tutorial | Follow a tutorial that tells you to set `GOROOT` or work in `~/go/src` |
| Search Go issues at [github.com/golang/go/issues](https://github.com/golang/go/issues) for behaviour questions | Assume an unexpected behaviour is a bug before reading the doc comment |

### 1.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Reading only the first line of a doc comment | Read all of it: panics, edge cases and ownership are in the later paragraphs |
| `go doc template` and trusting the result | It picked `html/template`; write the full path |
| Treating a `Deprecated:` function as fine because it compiles | Use the replacement the comment names |
| Searching the web for a standard-library function | `go doc pkg.Name` is faster and matches your version |
| Adding a package with zero imports and no license | Check section 1.7 first |
| Reading old blog posts as current | Check the date and the Go version used |

### 1.12 Practice

1. Without a web browser, find out what `strings.Fields("  a  b  ")` returns. Check your answer by running it.
2. Use `go doc` to find the zero value behaviour of `sync.WaitGroup`, `strings.Builder` and `bytes.Buffer`. Which of them say "the zero value is ready to use"?
3. Use `go doc -short` to list all functions in `slices`. Pick three and read their docs.
4. Find the function in `strconv` that converts a string to an `int`, and what it does when the string is not a number. Which error type does it return?
5. Open pkg.go.dev, search for `uuid`, and evaluate `github.com/google/uuid` with the table in section 1.7.
6. Find a `Deprecated:` function in the standard library. What does its comment tell you to use instead? (Hint: look at `pkg.go.dev/io/ioutil`.)
7. Read the source of `strings.Cut` using `go doc -src`.

---

## 2. The spec and Effective Go

### 2.1 The reading list, and what each one is for

| Document | What it is | Read it when... | Length |
| --- | --- | --- | --- |
| **[A Tour of Go](https://go.dev/tour)** | Interactive, in-browser lessons | your first week | a few hours |
| **[The Go Specification](https://go.dev/ref/spec)** | The exact definition of the language | "Is this legal? What does it mean *exactly*?" | ~1 hour to read straight through |
| **[Effective Go](https://go.dev/doc/effective_go)** | How to write clear, idiomatic Go | after `01.basics`, then again after `02.advanced` | ~1 hour |
| **[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)** | The checklist the Go team uses in reviews | before your first pull request | 20 minutes |
| **[Go FAQ](https://go.dev/doc/faq)** | Why Go is the way it is | "Why doesn't Go have X?" | 30 minutes |
| **[Go Blog](https://go.dev/blog)** | Deep dives from the team | when you want the story behind a feature | per article |
| **[Release notes](https://go.dev/doc/devel/release)** | What changed in each version | upgrading | 10 minutes each |
| **[Go Modules Reference](https://go.dev/ref/mod)** | Everything about modules | `02.advanced/08.modules-in-depth` | reference |
| **[The Go Memory Model](https://go.dev/ref/mem)** | What concurrent programs may assume | `03.pro/02.memory` | 20 minutes |
| **[Go Proverbs](https://go-proverbs.github.io)** | One-line principles | any time | 5 minutes |
| **[Google Go Style Guide](https://google.github.io/styleguide/go/)** | Style decisions used at Google | when your team needs a style guide | reference |

The same set of pages also describes the language in plain text: *spec for the rules, Effective Go for the habits, FAQ for the reasons*.

### 2.2 The Go specification

The spec is **short** (about the length of a long article) and, unusually for a language specification, **readable**. It defines what a valid program is and what it does. When the spec and a blog post disagree, the spec is right. When a compiler behaves differently from the spec, that's a bug.

Its structure, in the order you will want to read it:

| Section | Covers | Learn it in |
| --- | --- | --- |
| Notation, Source code representation, Lexical elements | Characters, comments, tokens, identifiers, keywords, literals, **semicolon insertion** | `01.basics` |
| Constants | Untyped constants and arbitrary-precision arithmetic | `01.basics/02` |
| Variables, Types | Zero values; all the types (boolean, numeric, string, array, slice, struct, pointer, function, interface, map, channel) | `01.basics` |
| Properties of types and values | **Assignability**, comparability, type identity, method sets | `01.basics`, `02.advanced/04` |
| Blocks, Declarations and scope | Scope rules, **shadowing**, `iota`, type definitions vs aliases | `01.basics` |
| Expressions | Operators, precedence, conversions, constants, **order of evaluation** | `01.basics` |
| Statements | `for`, `range`, `switch`, `select`, `defer`, `go`, `return`... | `01.basics`, `02.advanced/05` |
| Built-in functions | `append`, `cap`, `clear`, `close`, `copy`, `delete`, `len`, `make`, `max`, `min`, `new`, `panic`, `print`, `recover` | `01.basics` |
| Packages | Source file organisation, **initialisation order**, program execution | `00.introduction`, `01.basics/15` |
| Errors, Run-time panics | The `error` type, what causes panics | `01.basics/14` |
| System considerations | `unsafe`, size and alignment guarantees | `03.pro/06` |

### 2.3 How to read the spec

The spec uses a formal notation called **EBNF** to describe syntax. You need only a tiny part of it:

```text
ForStmt = "for" [ Condition | ForClause | RangeClause ] Block .
Condition = Expression .
```

| Symbol | Meaning |
| --- | --- |
| `A = B .` | "A is defined as B". The period ends the rule |
| `"for"` | The literal word in the source |
| `[ X ]` | X is **optional** |
| `{ X }` | X repeats **zero or more** times |
| `( X \| Y )` | One of X or Y |
| `X \| Y` | X or Y |
| `Capitalised` | A rule defined elsewhere |

So that rule says: "a for statement is the word `for`, optionally followed by a condition, a three-part clause, or a range clause, then a block." That is why `for {`, `for x < 5 {`, `for i := 0; i < 5; i++ {` and `for i := range 5 {` are all legal.

Method for a real question: **go to the section for the thing, find the sentence that answers it, and read the examples**. Let's do it for questions beginners ask:

**Q1. Can I compare two slices with `==`?** Spec, *Comparison operators*: "Slice, map, and function types are not comparable. However, as a special case, a slice, map, or function value may be compared to the predeclared identifier `nil`."

```go
package main

import "fmt"

func main() {
	a, b := []int{1}, []int{1}
	fmt.Println(a == b)
}
```

```text
./main.go:7:14: invalid operation: a == b (slice can only be compared to nil)
```

(Use `slices.Equal(a, b)`.)

**Q2. What do `/` and `%` do with negative numbers?** Spec, *Arithmetic operators*: integer division **truncates toward zero**, and the remainder has the sign of the dividend, so that `x == (x/y)*y + x%y`. Overflow of fixed-size integers **wraps around** silently; constants are arbitrary precision.

```go
package main

import "fmt"

func main() {
	fmt.Println(7/2, -7/2, 7%3, -7%3, 7.0/2)
	var x uint8 = 250
	x += 10
	fmt.Println(x)
	const big = 1 << 100
	fmt.Println(big >> 98)
}
```

Output:

```text
3 -3 1 -1 3.5
4
4
```

`-7/2` is `-3` (not `-4`, as floor division in Python would give). `250 + 10` in a `uint8` wraps to `4`. And the constant `1 << 100`, far bigger than any integer type, is fine as long as the final result fits.

**Q3. What happens when a `switch` case finishes?** Spec, *Switch statements*: there is **no automatic fall-through**; the `fallthrough` statement transfers control to the next case's body, unconditionally.

```go
package main

import "fmt"

func main() {
	switch x := 2; x {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
		fallthrough
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("other")
	}
}
```

Output:

```text
two
three
```

**Q4. Is reading from a nil map safe?** Spec, *Map types*: "A nil map is equivalent to an empty map except that no elements may be added." Reading, `len`, `delete` and `range` all work; only assignment panics.

```go
package main

import "fmt"

func main() {
	var m map[string]int
	fmt.Println(m["a"], len(m), m == nil)
	delete(m, "a")
	for k := range m {
		fmt.Println(k)
	}
	fmt.Println("reads on a nil map are fine")
}
```

Output:

```text
0 0 true
reads on a nil map are fine
```

**Q5. In what order do deferred functions run, and when are their arguments evaluated?** Spec, *Defer statements*: arguments are evaluated **when the `defer` statement runs**; the calls run **last-in, first-out** when the surrounding function returns. And since Go 1.22 each loop iteration has its own copy of the loop variable, so:

```go
package main

import "fmt"

func main() {
	x := 1
	if true {
		x := 2 // a new variable that shadows the outer x
		_ = x
	}
	fmt.Println(x)
	s := []int{1, 2, 3}
	for i := range s {
		defer func() { fmt.Print(i, " ") }()
	}
}
```

Output (the program ends right after the deferred calls print):

```text
1
2 1 0 
```

The shadowed `x := 2` never touches the outer `x`. The deferred calls run in reverse (`2 1 0`), and each captures its own `i`. (A `go.mod` with a `go` line older than 1.22 would print `2 2 2`: the language version in `go.mod` selects the behaviour, as explained in [Multiple versions and toolchains](../03.setup/README.md#23-the-go-and-toolchain-lines-in-gomod).)

### 2.4 The spec is versioned

The spec describes **the latest Go**. Each version adds a sentence or a section: generic methods in 1.27, `new(expr)` in 1.26, range over functions in 1.23, range over integers in 1.22, generics in 1.18. When you read the spec for a feature, look for **"Go 1.N"** notes, and for old code check what your `go.mod` language version allows. A newer feature in an older-language module is a compile error:

```text
./main.go:6:17: cannot range over 3 (untyped int constant): requires go1.22 or later (-lang was set to go1.21; check go.mod)
```

The compiler itself tells you which version a feature needs and where to change it.

### 2.5 Effective Go

**Effective Go** teaches how to think in Go: formatting, naming, control structures, data, methods, interfaces, embedding, concurrency, errors. Read it once you've finished `01.basics`, and again after `02.advanced`; you will notice different things each time.

Its main sections:

| Section | The lesson in one line |
| --- | --- |
| Formatting | Let `gofmt` decide |
| Commentary | Doc comments start with the name they document |
| Names | Short package names; `Get` is not used in getters; one-method interfaces end in `-er` (`Reader`, `Stringer`) |
| Semicolons | The lexer inserts them; keep braces on the same line |
| Control structures | `if` with init statements, `for` in all its forms, `switch` without fallthrough, the **blank identifier** |
| Functions | Multiple returns, named results, `defer` |
| Data | `new` vs `make`, composite literals, slices, maps, `Printf` verbs, `append` |
| Initialization | Constants, `iota`, `init` |
| Methods | Value vs pointer receivers |
| Interfaces and other types | Type switches, conversions, embedding for composition |
| Concurrency | *Share memory by communicating*; goroutines, channels, parallelisation |
| Errors | Error values, `panic` and `recover` |

> **Important: Effective Go is frozen.** Its own opening note says it "was written for Go's release in 2009 and is not actively updated. While it remains a good guide for using the core language, it does not cover significant changes to the language (generics), ecosystem (modules), or libraries added since."
>
> Practically: its **ideas** (clarity, composition, small interfaces, errors as values) are as true as ever. Its **specifics** are partly out of date: it does not mention modules, generics, `any`, `errors.Is/As`, `context`, iterators, `slices`/`maps`, `log/slog` or `for i := range 10`. Where Effective Go and a newer document disagree, trust the newer one, and the repository's own lessons for current practice.

Two more documents belong next to it:

- **[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)**: a checklist of the most common review remarks: error strings are lower-case and don't end with punctuation, don't ignore errors, receiver names are short and consistent, pass contexts first, avoid naked returns in long functions, name packages sensibly, document exported names...
- **[Go Proverbs](https://go-proverbs.github.io)**: "Clear is better than clever", "The bigger the interface, the weaker the abstraction", "Don't panic".

### 2.6 The Go FAQ

The [FAQ](https://go.dev/doc/faq) answers "why" questions with the designers' reasoning. A few that every beginner asks:

| Question | Short answer (the FAQ has the long one) |
| --- | --- |
| Why doesn't Go have exceptions? | Hidden control flow makes code hard to reason about; returned errors keep failure visible |
| Why are there no default arguments or overloading? | Simpler method dispatch and clearer code at the call site |
| Why does Go not have a ternary `?:`? | It is too easy to write unreadable nested ones; `if/else` is clear |
| Why is the map iteration order random? | So programs don't depend on an unspecified order |
| Why is `nil` sometimes not `nil` in an interface? | An interface holding a typed nil pointer is not itself nil. A classic trap, covered in `02.advanced/04.interfaces-in-depth` |
| Why is `int` 32 or 64 bits? | It matches the platform's word size; use sized types (`int32`, `int64`) when the size matters |
| Why does Go have both `new` and `make`? | `new(T)` gives a pointer to a zero `T`; `make` initialises slices, maps and channels |
| Why is a generic version of X not in the standard library? | Generics came in 1.18; the library grows `slices`, `maps`, `iter`... carefully |

### 2.7 A habit: when you have a question, climb this ladder

1. **`go doc`** for the function or type: three seconds, offline.
2. **Run a tiny program** (or the Playground) to *see* the behaviour.
3. **The spec** for language rules; **Effective Go / Code Review Comments** for style.
4. **The standard library source** (`go doc -src`) for how something works.
5. **The FAQ and the Go blog** for the reasoning.
6. **The Go issue tracker and the forum** for unusual behaviour and bugs.
7. **Ask**, with a minimal Playground link and what you expected versus what happened.

### 2.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Treating Effective Go as the final word on current practice | It is frozen at 2009 ideas; see its own note |
| Reading the spec from top to bottom as a first step | Read the Tour first; use the spec as a reference, then read it once through after `01.basics` |
| Guessing at language rules from other languages | Look it up: integer division, shadowing and `==` on slices all differ |
| Taking a blog post as authority over the spec | The spec decides |
| Skipping the release notes when upgrading | Read them: they list every behaviour change and new feature |
| Trusting a tutorial that is more than three years old | Check against `go doc` and the version in `go.mod` |

### 2.9 Practice

1. Read the spec's section on **Switch statements** and answer: can a `case` list several values? Can a `switch` have no expression? Test both in a program.
2. In the spec's **Constants** section, find what an *untyped constant* is. Why does `var f float64 = 1 << 3` compile?
3. Use the spec to find what `len` returns for a string containing `"héllo"`: characters or bytes? Run it.
4. Read **Effective Go**'s "Names" section. Rename three identifiers in an old program accordingly.
5. Read the **Code Review Comments** section on error strings. Find an error string in your code that breaks it.
6. Open the release notes of Go 1.22 and Go 1.23 and list one language change each.
7. Use the ladder in 2.7 to answer: "What does `copy` return, and what if the slices have different lengths?"

---

## Summary

- Go documentation is **comments in the source**; `go doc` (offline, version-exact) and **pkg.go.dev** (web, with versions, examples and "imported by") both show them. **Read the whole comment**: panics and edge cases live in the later paragraphs.
- Use the **full import path** for ambiguous names (`text/template`, `math/rand/v2`). `go doc -src` and the files in `GOROOT/src` let you read the real implementation.
- Judge a package by **imports-by count, recent tagged versions, license, vulnerabilities, docs and examples**; prefer the standard library.
- The **spec** is the authority on the language (short and readable; reading it once pays off). **Effective Go** is a great guide to idiom but **frozen at 2009**: ignore its omissions on modules, generics and modern libraries. The **FAQ** explains the *why*, the **release notes** tell you what changed.
- When stuck, climb the ladder: `go doc` → tiny program → spec → source → FAQ/blog → issues → ask with a Playground link.

## You are ready to move on when

- [ ] You can find the docs and the source of any standard-library function in under a minute using only the terminal.
- [ ] You can read a function signature and its doc comment, including panics, errors and generic type parameters.
- [ ] You can evaluate a third-party package on pkg.go.dev.
- [ ] You can find the answer to a language question in the spec and explain the EBNF rule for `for`.
- [ ] You know which parts of Effective Go are still current and which are out of date.
- [ ] You have a personal "ladder" for getting unstuck.

---

[← 06.modules-first-look](../06.modules-first-look/README.md) | [↑ 00.introduction](../README.md) | [08.projects →](../08.projects/README.md)
