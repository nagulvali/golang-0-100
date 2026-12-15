# Idiomatic Go

> **Level:** Advanced · **Lessons:** 7 · Part of [03.pro](../README.md)
>
> Every program on this page was built, vetted and run with **Go 1.27.5**, and the output shown is the real output. Features that need a newer Go than 1.18 are marked with the version that added them. This topic builds on everything in [01.basics](../../01.basics/README.md) and [02.advanced](../../02.advanced/README.md).

## Goal

Writing Go the way experienced Go developers do.

"Idiomatic" means: code that another Go developer can read **without surprise**. Go was designed for large teams and long-lived code, so the community agrees on one way to name things, one way to format, one way to handle errors and one way to lay out a project. When you follow those habits, your code looks like the standard library, reviewers stop arguing about style and start talking about the design, and newcomers can read it on day one.

This topic teaches those habits, with the reason behind each one, so you can apply them in situations no rule covers.

## Contents

- [Quick reference](#quick-reference)
- [1. Go proverbs](#1-go-proverbs)
  - [1.1 Share memory by communicating](#11-share-memory-by-communicating)
  - [1.2 Concurrency is not parallelism](#12-concurrency-is-not-parallelism)
  - [1.3 Channels orchestrate; mutexes serialize](#13-channels-orchestrate-mutexes-serialize)
  - [1.4 The bigger the interface, the weaker the abstraction](#14-the-bigger-the-interface-the-weaker-the-abstraction)
  - [1.5 Make the zero value useful](#15-make-the-zero-value-useful)
  - [1.6 `interface{}` says nothing](#16-interface-says-nothing)
  - [1.7 Gofmt's style is no one's favorite, yet gofmt is everyone's favorite](#17-gofmts-style-is-no-ones-favorite-yet-gofmt-is-everyones-favorite)
  - [1.8 A little copying is better than a little dependency](#18-a-little-copying-is-better-than-a-little-dependency)
  - [1.9 Syscall and cgo must always be guarded with build tags](#19-syscall-and-cgo-must-always-be-guarded-with-build-tags)
  - [1.10 Cgo is not Go](#110-cgo-is-not-go)
  - [1.11 With the unsafe package there are no guarantees](#111-with-the-unsafe-package-there-are-no-guarantees)
  - [1.12 Clear is better than clever](#112-clear-is-better-than-clever)
  - [1.13 Reflection is never clear](#113-reflection-is-never-clear)
  - [1.14 Errors are values](#114-errors-are-values)
  - [1.15 Don't just check errors, handle them gracefully](#115-dont-just-check-errors-handle-them-gracefully)
  - [1.16 Design the architecture, name the components, document the details](#116-design-the-architecture-name-the-components-document-the-details)
  - [1.17 Documentation is for users](#117-documentation-is-for-users)
  - [1.18 Don't panic](#118-dont-panic)
  - [1.19 More sayings you will hear in reviews](#119-more-sayings-you-will-hear-in-reviews)
  - [1.20 Common mistakes](#120-common-mistakes)
  - [1.21 Practice](#121-practice)
- [2. Naming](#2-naming)
  - [2.1 The rules the compiler enforces](#21-the-rules-the-compiler-enforces)
  - [2.2 MixedCaps, never underscores](#22-mixedcaps-never-underscores)
  - [2.3 Initialisms keep a consistent case](#23-initialisms-keep-a-consistent-case)
  - [2.4 Package names](#24-package-names)
  - [2.5 Avoid stutter: the package name is part of the name](#25-avoid-stutter-the-package-name-is-part-of-the-name)
  - [2.6 Constructors](#26-constructors)
  - [2.7 Getters and setters](#27-getters-and-setters)
  - [2.8 Interfaces](#28-interfaces)
  - [2.9 Errors](#29-errors)
  - [2.10 Variables: length grows with scope](#210-variables-length-grows-with-scope)
  - [2.11 Receivers](#211-receivers)
  - [2.12 Functions and methods](#212-functions-and-methods)
  - [2.13 Constants and enums](#213-constants-and-enums)
  - [2.14 Type parameters](#214-type-parameters)
  - [2.15 Files, folders and tests](#215-files-folders-and-tests)
  - [2.16 Common mistakes](#216-common-mistakes)
  - [2.17 Practice](#217-practice)
- [3. Code review comments](#3-code-review-comments)
  - [3.1 Let the tools review first](#31-let-the-tools-review-first)
  - [3.2 Comment sentences](#32-comment-sentences)
  - [3.3 Contexts](#33-contexts)
  - [3.4 Copying values that must not be copied](#34-copying-values-that-must-not-be-copied)
  - [3.5 Crypto rand](#35-crypto-rand)
  - [3.6 Declaring empty slices](#36-declaring-empty-slices)
  - [3.7 Don't panic](#37-dont-panic)
  - [3.8 Error strings](#38-error-strings)
  - [3.9 Examples](#39-examples)
  - [3.10 Goroutine lifetimes](#310-goroutine-lifetimes)
  - [3.11 Handle errors](#311-handle-errors)
  - [3.12 Imports](#312-imports)
  - [3.13 In-band errors](#313-in-band-errors)
  - [3.14 Indent error flow (line of sight)](#314-indent-error-flow-line-of-sight)
  - [3.15 Interfaces belong to the consumer](#315-interfaces-belong-to-the-consumer)
  - [3.16 Line length](#316-line-length)
  - [3.17 Named result parameters](#317-named-result-parameters)
  - [3.18 Package comments](#318-package-comments)
  - [3.19 Pass values](#319-pass-values)
  - [3.20 Receiver names and types](#320-receiver-names-and-types)
  - [3.21 Synchronous functions](#321-synchronous-functions)
  - [3.22 Useful test failures](#322-useful-test-failures)
  - [3.23 Variable names](#323-variable-names)
  - [3.24 More items reviewers often raise](#324-more-items-reviewers-often-raise)
  - [3.25 Practice](#325-practice)
- [4. Project layout](#4-project-layout)
  - [4.1 The rules that are real](#41-the-rules-that-are-real)
  - [4.2 Start small: a single package](#42-start-small-a-single-package)
  - [4.3 A library](#43-a-library)
  - [4.4 One or more commands: `cmd/`](#44-one-or-more-commands-cmd)
  - [4.5 `internal/` in practice](#45-internal-in-practice)
  - [4.6 What about `pkg/`?](#46-what-about-pkg)
  - [4.7 A server project](#47-a-server-project)
  - [4.8 Package by feature, not by layer](#48-package-by-feature-not-by-layer)
  - [4.9 Breaking import cycles](#49-breaking-import-cycles)
  - [4.10 Tests, fixtures and generated code](#410-tests-fixtures-and-generated-code)
  - [4.11 Multiple modules in one repository](#411-multiple-modules-in-one-repository)
  - [4.12 Tool dependencies](#412-tool-dependencies)
  - [4.13 Decision table](#413-decision-table)
  - [4.14 Common mistakes](#414-common-mistakes)
  - [4.15 Practice](#415-practice)
- [5. Writing documentation](#5-writing-documentation) (Go 1.19+ doc syntax)
  - [5.1 What gets documented](#51-what-gets-documented)
  - [5.2 The first sentence](#52-the-first-sentence)
  - [5.3 What to write](#53-what-to-write)
  - [5.4 Doc comment syntax (Go 1.19+)](#54-doc-comment-syntax-go-119)
  - [5.5 Package comments and `doc.go`](#55-package-comments-and-docgo)
  - [5.6 Deprecation](#56-deprecation)
  - [5.7 Reading docs: `go doc`](#57-reading-docs-go-doc)
  - [5.8 Testable examples](#58-testable-examples)
  - [5.9 READMEs, `go doc` and pkg.go.dev](#59-readmes-go-doc-and-pkggodev)
  - [5.10 Comments inside code](#510-comments-inside-code)
  - [5.11 Common mistakes](#511-common-mistakes)
  - [5.12 Practice](#512-practice)
- [6. API design and versioning](#6-api-design-and-versioning)
  - [6.1 Principles](#61-principles)
  - [6.2 Accept interfaces, return concrete types](#62-accept-interfaces-return-concrete-types)
  - [6.3 Configuration: three patterns](#63-configuration-three-patterns)
  - [6.4 Design types whose misuse does not compile](#64-design-types-whose-misuse-does-not-compile)
  - [6.5 Errors are part of the API](#65-errors-are-part-of-the-api)
  - [6.6 Slices, maps and ownership](#66-slices-maps-and-ownership)
  - [6.7 Concurrency in APIs](#67-concurrency-in-apis)
  - [6.8 Generic APIs](#68-generic-apis)
  - [6.9 What is a breaking change?](#69-what-is-a-breaking-change)
  - [6.10 Growing without breaking](#610-growing-without-breaking)
  - [6.11 Deprecating and moving callers forward](#611-deprecating-and-moving-callers-forward)
  - [6.12 Versioning: semantic import versioning](#612-versioning-semantic-import-versioning)
  - [6.13 Checking compatibility with tools](#613-checking-compatibility-with-tools)
  - [6.14 API design checklist](#614-api-design-checklist)
  - [6.15 Practice](#615-practice)
- [7. Anti-patterns](#7-anti-patterns)
  - [7.1 Overview](#71-overview)
  - [7.2 Interface pollution](#72-interface-pollution)
  - [7.3 Getters and setters for everything](#73-getters-and-setters-for-everything)
  - [7.4 Grab-bag packages](#74-grab-bag-packages)
  - [7.5 `init()` and global state](#75-init-and-global-state)
  - [7.6 Panicking instead of returning errors](#76-panicking-instead-of-returning-errors)
  - [7.7 Ignoring errors](#77-ignoring-errors)
  - [7.8 Bad wrapping](#78-bad-wrapping)
  - [7.9 Logging and returning the same error](#79-logging-and-returning-the-same-error)
  - [7.10 Fire-and-forget goroutines](#710-fire-and-forget-goroutines)
  - [7.11 Context misuse](#711-context-misuse)
  - [7.12 Typed nil pointer returned as an `error`](#712-typed-nil-pointer-returned-as-an-error)
  - [7.13 Unnecessary pointers](#713-unnecessary-pointers)
  - [7.14 `defer` inside a loop](#714-defer-inside-a-loop)
  - [7.15 String concatenation in a loop](#715-string-concatenation-in-a-loop)
  - [7.16 `time.Sleep` for synchronisation](#716-timesleep-for-synchronisation)
  - [7.17 Embedding to "inherit"](#717-embedding-to-inherit)
  - [7.18 `map[string]any` instead of structs](#718-mapstringany-instead-of-structs)
  - [7.19 Boolean parameters](#719-boolean-parameters)
  - [7.20 Deep nesting and `else` after `return`](#720-deep-nesting-and-else-after-return)
  - [7.21 Premature abstraction](#721-premature-abstraction)
  - [7.22 Surprising slice sharing](#722-surprising-slice-sharing)
  - [7.23 Comparing errors with `==` or by text](#723-comparing-errors-with--or-by-text)
  - [7.24 Copying locks](#724-copying-locks)
  - [7.25 How to find anti-patterns in a codebase](#725-how-to-find-anti-patterns-in-a-codebase)
  - [7.26 Practice](#726-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| Situation | Idiomatic Go |
| --- | --- |
| Name a package | short, lower case, one word, no `util`/`common`: `bytes`, `httputil`, `orders` |
| Name an exported identifier | `MixedCaps`, never `snake_case`; initialisms stay upper case: `UserID`, `ServeHTTP`, `parseURL` |
| Name a getter | `Owner()`, not `GetOwner()`; the setter is `SetOwner()` |
| Name a one-method interface | method + `er`: `Reader`, `Stringer`, `Closer` |
| Name an error | variable `ErrNotFound`, type `NotFoundError`; message lower case, no period |
| Handle an error | handle it **once**: return it with context (`fmt.Errorf("load %s: %w", name, err)`) **or** log it, never both |
| Shape a function | happy path on the left; return early on errors; no `else` after `return` |
| Choose receiver type | pointer if it mutates, is large, or has a mutex; otherwise value. Do not mix on one type. |
| Accept and return | accept interfaces (small ones), return concrete types |
| Define an interface | in the package that **uses** it, when you have two implementations or need a fake |
| Pass a context | first parameter, named `ctx`; never store it in a struct |
| Make a type | make its **zero value useful** (`var b bytes.Buffer` just works) |
| Start a goroutine | know how and when it **stops**; document it |
| Lay out a project | start with one package; add `cmd/` and `internal/` when you need them; `pkg/` is optional |
| Document | a sentence that starts with the name: `// Parse parses ...`; package comment in one file |
| Change an API | add, never change or remove; deprecate with `// Deprecated:`; breaking change = new major version `/v2` |

---

## 1. Go proverbs

The **Go proverbs** are short sayings from Rob Pike's 2015 talk *Go Proverbs* (at [go-proverbs.github.io](https://go-proverbs.github.io/)). They are not rules of the language; they are a compressed summary of how Go is meant to be used. Each one below has: what it says, why it is true, and code that shows it.

| # | Proverb | One-line meaning |
| --- | --- | --- |
| 1 | Don't communicate by sharing memory, share memory by communicating. | Pass ownership of data through channels instead of guarding shared data, when the problem is a flow. |
| 2 | Concurrency is not parallelism. | Structure (many independent tasks) is not the same as execution (many CPUs at once). |
| 3 | Channels orchestrate; mutexes serialize. | Use channels to coordinate goroutines, mutexes to protect state. |
| 4 | The bigger the interface, the weaker the abstraction. | Small interfaces have many implementations and are easy to fake. |
| 5 | Make the zero value useful. | `var x T` should be ready to use. |
| 6 | `interface{}` says nothing. | `any` gives up type checking; use concrete types or generics. |
| 7 | Gofmt's style is no one's favorite, yet gofmt is everyone's favorite. | One format ends formatting debates. |
| 8 | A little copying is better than a little dependency. | Copy ten lines instead of importing a library for them. |
| 9 | Syscall must always be guarded with build tags. | `syscall` differs per OS; keep it behind `//go:build`. |
| 10 | Cgo must always be guarded with build tags. | Cgo needs a C toolchain; provide a pure-Go fallback. |
| 11 | Cgo is not Go. | Calling C loses Go's safety, speed of builds, and easy cross-compiling. |
| 12 | With the unsafe package there are no guarantees. | `unsafe` code may break with the next Go release. |
| 13 | Clear is better than clever. | Write for the reader. |
| 14 | Reflection is never clear. | Use `reflect` only when nothing else works. |
| 15 | Errors are values. | Errors are ordinary values you can program with. |
| 16 | Don't just check errors, handle them gracefully. | Add context, retry, fall back, or decide; do not just pass them up blindly. |
| 17 | Design the architecture, name the components, document the details. | Good names carry the design; docs explain the parts names cannot. |
| 18 | Documentation is for users. | Write docs for the person calling your code, not for yourself. |
| 19 | Don't panic. | Return errors; panic only for programmer bugs. |

### 1.1 Share memory by communicating

There are two ways for goroutines to work on the same data:

1. **Share memory**: every goroutine can reach the data, and a mutex makes them take turns.
2. **Communicate**: exactly one goroutine owns the data at a time, and ownership moves through a channel.

The proverb says: when your problem is a **flow of work**, prefer the second. A value sent on a channel belongs to the receiver; the sender stops touching it. No locks are needed because nobody shares anything.

```go
package main

import (
	"fmt"
	"strings"
)

type job struct {
	id   int
	text string
}

type result struct {
	id    int
	words int
}

// worker owns each job it receives. No other goroutine touches it.
func worker(jobs <-chan job, results chan<- result) {
	for j := range jobs {
		results <- result{id: j.id, words: len(strings.Fields(j.text))}
	}
}

func main() {
	texts := []string{"the quick brown fox", "jumps over", "the lazy dog"}

	jobs := make(chan job)
	results := make(chan result)

	for range 2 {
		go worker(jobs, results)
	}

	go func() {
		for i, t := range texts {
			jobs <- job{id: i, text: t}
		}
		close(jobs)
	}()

	counts := make([]int, len(texts))
	for range texts {
		r := <-results
		counts[r.id] = r.words // only main touches counts
	}
	fmt.Println(counts)
}
```

Output:

```text
[4 2 3]
```

Note what is **not** in this program: a mutex. `counts` is only written by `main`, and each `job` is only read by the worker that received it.

This is not a ban on mutexes. Proverb 3 tells you when to use which.

### 1.2 Concurrency is not parallelism

- **Concurrency** is about **structure**: the program is written as independent pieces (goroutines) that can make progress without waiting for each other.
- **Parallelism** is about **execution**: two pieces run at the **same instant** on different CPU cores.

A concurrent program can run on one core (the scheduler interleaves goroutines) and still be correct and useful, for example a server waiting on thousands of network connections. Parallelism is a possible bonus of a good concurrent structure, not the goal.

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1) // only one goroutine runs Go code at a time

	var wg sync.WaitGroup
	results := make([]int, 3)
	for i := range 3 {
		wg.Go(func() { // Go 1.25+: Add(1) + go + Done in one call
			sum := 0
			for n := range 1000 {
				sum += n * (i + 1)
			}
			results[i] = sum // each goroutine writes its own element: no race
		})
	}
	wg.Wait()
	fmt.Println(results, "with GOMAXPROCS =", runtime.GOMAXPROCS(0))
}
```

Output:

```text
[499500 999000 1498500] with GOMAXPROCS = 1
```

Concurrent: three goroutines. Parallel: no, `GOMAXPROCS(1)` allows only one at a time. Still correct. With more cores the same code also runs in parallel, without any change. That is the point: **design for concurrency, get parallelism for free**.

### 1.3 Channels orchestrate; mutexes serialize

| Use a **channel** when... | Use a **mutex** when... |
| --- | --- |
| you pass data or ownership from one goroutine to another | several goroutines read and update **one shared value** (a cache, a counter, a map) |
| you signal events: "done", "stop", "new item" | the critical section is short and contains no waiting |
| you build pipelines, worker pools, fan-out/fan-in | you protect the fields of a struct |
| you need `select` with timeouts or cancellation | you would otherwise need a goroutine just to own the state |

A counter guarded by a channel-owning goroutine is the classic over-use of channels. A mutex is shorter, faster and clearer:

```go
package main

import (
	"fmt"
	"sync"
)

// Hits is safe for concurrent use. The zero value is ready to use.
type Hits struct {
	mu sync.Mutex
	m  map[string]int
}

func (h *Hits) Add(page string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.m == nil {
		h.m = make(map[string]int)
	}
	h.m[page]++
}

func (h *Hits) Get(page string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.m[page]
}

func main() {
	var h Hits
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { h.Add("/home") })
	}
	wg.Wait()
	fmt.Println(h.Get("/home"))
}
```

Output:

```text
100
```

### 1.4 The bigger the interface, the weaker the abstraction

An interface with one method (`io.Reader`) is implemented by files, network connections, buffers, compressors, HTTP bodies, hash functions and your test fakes. An interface with twenty methods is implemented by **one** type, the one it was copied from, so it abstracts nothing.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// countLines works with ANY io.Reader: a file, a socket, a string, a gzip stream...
func countLines(r io.Reader) (int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	return bytes.Count(data, []byte("\n")), nil
}

func main() {
	n1, _ := countLines(strings.NewReader("a\nb\nc\n"))
	n2, _ := countLines(bytes.NewBufferString("one line\n"))
	fmt.Println(n1, n2)
}
```

Output:

```text
3 1
```

Rules that follow from this proverb:

- Most interfaces in the standard library have **one to three** methods: `io.Reader`, `io.Writer`, `fmt.Stringer`, `error`, `sort.Interface`, `http.Handler`.
- Build bigger interfaces by **embedding** small ones: `io.ReadWriteCloser` is `Reader + Writer + Closer`.
- A function should ask for the **smallest** interface it needs. If it only reads, ask for `io.Reader`, not `*os.File`.

### 1.5 Make the zero value useful

Every Go variable starts as its type's zero value. A well-designed type works **without** a constructor:

```go
package main

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
)

func main() {
	var b bytes.Buffer // no constructor needed
	b.WriteString("hello ")
	b.WriteString("world")
	fmt.Println(b.String())

	var sb strings.Builder
	sb.WriteString("zero value works too")
	fmt.Println(sb.String())

	var mu sync.Mutex // an unlocked mutex
	mu.Lock()
	mu.Unlock()

	var s []int // nil slice: len 0, append works
	s = append(s, 1, 2)
	fmt.Println(s, len(s))

	var m map[string]int // nil map: reading works...
	fmt.Println(m["missing"])
	// ...but writing panics: m["x"] = 1. Maps are the classic exception.
}
```

Output:

```text
hello world
zero value works too
[1 2] 2
0
```

To make **your** type's zero value useful:

- Use fields whose zero value is valid (`sync.Mutex`, slices, `bytes.Buffer`, numbers).
- Create maps **lazily** on first write (as `Hits.Add` above does).
- Treat zero config fields as "use the default":

```go
package main

import (
	"fmt"
	"time"
)

type Client struct {
	Timeout time.Duration // zero means: use the default
	Retries int           // zero means: no retries
}

func (c *Client) timeout() time.Duration {
	if c.Timeout == 0 {
		return 30 * time.Second
	}
	return c.Timeout
}

func main() {
	var c Client
	fmt.Println(c.timeout())
	c.Timeout = 5 * time.Second
	fmt.Println(c.timeout())
}
```

Output:

```text
30s
5s
```

Edge case: when zero is a **meaningful** value that differs from "not set" (for example `Retries: 0` really means "never retry" but the default should be 3), use a pointer (`*int`) or an explicit `NoRetries bool`, or a constructor. Document which one you chose.

### 1.6 `interface{}` says nothing

`interface{}` (spelled `any` since Go 1.18) accepts every value, so it tells the reader nothing and moves all checks to run time.

```go
package main

import "fmt"

// Says nothing: what can I pass? What comes back?
func sumAny(xs []any) any {
	total := 0
	for _, x := range xs {
		total += x.(int) // panics if someone passes a float64
	}
	return total
}

// Says everything, checked by the compiler (Go 1.18+ generics).
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(sumAny([]any{1, 2, 3}))
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.5}))

	defer func() { fmt.Println("recovered:", recover()) }()
	sumAny([]any{1, 2.5})
}
```

Output:

```text
6
6
4
recovered: interface conversion: interface {} is float64, not int
```

`any` is still right when the value really can be anything: `fmt.Println(a ...any)`, `json.Marshal(v any)`, a `context.Value`. It is wrong as a lazy replacement for a real type.

### 1.7 Gofmt's style is no one's favorite, yet gofmt is everyone's favorite

`gofmt` (and `go fmt`, which runs it on packages) formats all Go code the same way: tabs for indentation, aligned comments, sorted imports per group, standard spacing. Nobody gets exactly the style they would choose, and everybody wins because:

- code reviews never discuss formatting,
- every Go file looks familiar,
- tools can rewrite code safely (`gofmt -r`, `go fix`) because the output format is fixed.

Run it on save in your editor (gopls does it), and check it in CI:

```bash
gofmt -l .        # lists files that are not formatted; empty output = all good
gofmt -d file.go  # shows the diff it would apply
gofmt -s -w .     # -s also simplifies code, e.g. []T{T{1}} -> []T{{1}}
```

### 1.8 A little copying is better than a little dependency

Every dependency costs something: download size, build time, security updates, license checks, a stranger's design decisions, and the risk that it disappears or is taken over (see [10.security › 4. Dependency security](../10.security/README.md#4-dependency-security)). If what you need is ten lines, **copy or rewrite them**.

```go
package main

import "fmt"

// Instead of importing a "lo"/"funk"-style library for one helper:
func uniq[T comparable](xs []T) []T {
	seen := make(map[T]bool, len(xs))
	out := xs[:0:0] // same type, new backing array
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func main() {
	fmt.Println(uniq([]string{"go", "rust", "go", "zig", "rust"}))
}
```

Output:

```text
[go rust zig]
```

Also check the standard library first: `slices`, `maps`, `strings`, `cmp` and `iter` cover what many helper libraries used to provide (`slices.Contains`, `slices.Sort`, `slices.Compact`, `maps.Keys`, `strings.Cut`, `cmp.Or`).

The proverb is about **small** things. Do not rewrite a TLS library, a database driver or a parser for a complex format; a well-maintained dependency is the safer choice there.

### 1.9 Syscall and cgo must always be guarded with build tags

Package `syscall` and cgo code are different on each operating system. Put them in files that only build where they work, and give other platforms a fallback, so `go build` works everywhere:

```go
//go:build linux

package sysinfo

import "syscall"

// Uptime returns seconds since boot.
func Uptime() (int64, error) {
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return 0, err
	}
	return info.Uptime, nil
}
```

```go
//go:build !linux

package sysinfo

import "errors"

func Uptime() (int64, error) {
	return 0, errors.New("sysinfo: Uptime not supported on this platform")
}
```

File name suffixes do the same job without a `//go:build` line: `uptime_linux.go`, `uptime_windows.go`, `asm_amd64.s`. Prefer `golang.org/x/sys/unix` and `golang.org/x/sys/windows` over the frozen `syscall` package for new code.

### 1.10 Cgo is not Go

With cgo you lose things you get for free in pure Go:

| Pure Go | With cgo |
| --- | --- |
| `GOOS=windows go build` just works | You need a C cross-compiler for every target |
| Static binary, copy and run | Often links to the system's C library |
| Fast builds | C compilation is slow |
| Memory safety, race detector understands everything | C code can corrupt memory; the race detector cannot see inside C |
| Calls cost about a nanosecond | Each Go→C call costs tens of nanoseconds (cheaper since Go 1.26, still not free) |
| Goroutines are cheap | A goroutine blocked in C holds an OS thread |

Use cgo only when there is no Go alternative, and guard it (proverb 10) with a pure-Go fallback where possible. More in [06.unsafe-cgo-assembly](../06.unsafe-cgo-assembly/README.md).

### 1.11 With the unsafe package there are no guarantees

The Go 1 compatibility promise does **not** cover code that imports `unsafe`. Struct layouts, the internal representation of strings, slices, maps and interfaces may change between releases, and code that depends on them breaks silently. Use `unsafe` only in small, well-tested functions, and only after measuring that the safe version is too slow. Prefer the official helpers: `unsafe.String`, `unsafe.StringData`, `unsafe.Slice`, `unsafe.SliceData` (Go 1.20+) instead of hand-made header casts.

### 1.12 Clear is better than clever

```go
package main

import "fmt"

// Clever: one line, but the reader must stop and decode it.
func isPow2Clever(n uint) bool { return n&(n-1) == 0 && n != 0 }

// Clear: says what it means. (Same result; the compiler is good at this.)
func isPowerOfTwo(n uint) bool {
	if n == 0 {
		return false
	}
	for n%2 == 0 {
		n /= 2
	}
	return n == 1
}

func main() {
	for _, n := range []uint{0, 1, 6, 8, 1024} {
		fmt.Println(n, isPow2Clever(n), isPowerOfTwo(n))
	}
}
```

Output:

```text
0 false false
1 true true
6 false false
8 true true
1024 true true
```

If the clever version is needed for speed, keep it and **explain it** in a comment (`// n&(n-1) clears the lowest set bit; a power of two has exactly one`). Clever without a comment is a bug report waiting to happen.

Clarity in Go usually means: short functions, early returns, no deep nesting, descriptive names for things that live long, plain loops instead of chains of callbacks.

### 1.13 Reflection is never clear

`reflect` is powerful (it is how `encoding/json` and `fmt` work) but code using it is hard to read, slow, and fails at **run time** instead of compile time. Before reaching for it, try in order: a concrete type, an interface, generics, code generation (`go generate`). See [05.reflection](../05.reflection/README.md) for when it is the right tool.

### 1.14 Errors are values

An `error` is just a value of an interface type. You can store it, compare it, wrap it, put it in a struct, and write **logic** with it. Rob Pike's classic example: instead of checking an error after every write, remember the first error and skip the rest.

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// errWriter remembers the first error; later writes do nothing.
type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) printf(format string, args ...any) {
	if ew.err != nil {
		return
	}
	_, ew.err = fmt.Fprintf(ew.w, format, args...)
}

// failAfter fails every write after the first n.
type failAfter struct{ n int }

func (f *failAfter) Write(p []byte) (int, error) {
	if f.n == 0 {
		return 0, errors.New("disk full")
	}
	f.n--
	return os.Stdout.Write(p)
}

func writeReport(w io.Writer) error {
	ew := &errWriter{w: w}
	ew.printf("name: %s\n", "gopher")
	ew.printf("age: %d\n", 13)
	ew.printf("lang: %s\n", "go")
	return ew.err // one check instead of three
}

func main() {
	fmt.Println("err:", writeReport(os.Stdout))
	fmt.Println("err:", writeReport(&failAfter{n: 1}))
}
```

Output:

```text
name: gopher
age: 13
lang: go
err: <nil>
name: gopher
err: disk full
```

The standard library uses this pattern: `bufio.Writer` remembers its first error and `Flush` returns it; `bufio.Scanner` stops and reports through `Err()`.

### 1.15 Don't just check errors, handle them gracefully

`if err != nil { return err }` is checking, not handling. Handling means **deciding** something:

| Option | Example |
| --- | --- |
| Add context and return | `return fmt.Errorf("load config %q: %w", path, err)` |
| Retry | a temporary network error, with backoff |
| Fall back | config file missing → use defaults |
| Ignore on purpose (and say so) | `_ = f.Close()` after a read-only use, with a comment |
| Translate | database `sql.ErrNoRows` → your `ErrUserNotFound` |
| Stop the program | only in `main`, after logging |

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type Config struct{ Port int }

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{Port: 8080}, nil // handled: fall back to defaults
	}
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err) // handled: add context
	}
	_ = data // parse it...
	return Config{Port: 9000}, nil
}

func main() {
	cfg, err := loadConfig("/no/such/config.toml")
	fmt.Println(cfg, err)
}
```

Output:

```text
{8080} <nil>
```

More patterns in [02.advanced › 03.advanced-errors](../../02.advanced/03.advanced-errors/README.md).

### 1.16 Design the architecture, name the components, document the details

When the architecture is right, good **names** explain most of the code: package `orders`, type `Repository`, method `Cancel`. What names cannot say (units, ownership, concurrency safety, error cases, invariants) goes in **doc comments**. If you need a paragraph to explain what a function **is**, the name or the design is wrong; a comment should explain **details**.

### 1.17 Documentation is for users

Write doc comments for the person **calling** the function, who cannot see the body. Say what it does, what it returns, what errors it can return, whether it is safe for concurrent use, and who closes what. Implementation notes for maintainers go **inside** the function, not in the doc comment. See [5. Writing documentation](#5-writing-documentation).

### 1.18 Don't panic

A panic crashes the whole program (or, in a server, at least the request) unless someone recovers it. Libraries should return errors and let the caller decide. Panic is right only for:

- programmer bugs that should never happen (an impossible `switch` case, a broken invariant),
- failures during program start where there is nothing sensible to do (`regexp.MustCompile` with a constant pattern, `template.Must`),
- deliberately, inside one package, with a `recover` at the package boundary that turns the panic back into an error (as `encoding/json` does internally).

```go
package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// Must-functions panic: fine for constants known at compile time.
var idPattern = regexp.MustCompile(`^[a-z]{3}-\d{4}$`)

// User input: return an error, never panic.
func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("age %q: not a number", s)
	}
	if n < 0 || n > 150 {
		return 0, fmt.Errorf("age %d: out of range", n)
	}
	return n, nil
}

func main() {
	fmt.Println(idPattern.MatchString("abc-1234"))
	fmt.Println(parseAge("42"))
	fmt.Println(parseAge("-1"))
	fmt.Println(parseAge("forty"))
}
```

Output:

```text
true
42 <nil>
0 age -1: out of range
0 age "forty": not a number
```

### 1.19 More sayings you will hear in reviews

These are not on Rob Pike's list but are just as common:

| Saying | Meaning |
| --- | --- |
| Accept interfaces, return structs. | Parameters: the smallest interface you need. Results: the concrete type, so callers get every method. See [6.2](#62-accept-interfaces-return-concrete-types). |
| Line of sight. | The happy path runs down the left edge; errors return early. |
| A goroutine you start is a goroutine you must stop. | Every `go` statement needs a known exit. |
| If you can't test it, the design is wrong. | Hard-to-test code usually hides global state or missing interfaces. |
| Don't design with interfaces, discover them. | Write concrete code first; extract an interface when a second implementation or a test needs it. |
| The empty struct is free. | `struct{}` takes 0 bytes: `map[string]struct{}` for sets, `chan struct{}` for signals. |
| Leave concurrency to the caller. | Write synchronous APIs; callers can add `go` if they want. |

### 1.20 Common mistakes

| Mistake | Better |
| --- | --- |
| Quoting a proverb to end a discussion | Explain the **reason** behind it; proverbs are summaries, not laws |
| Using channels for everything after reading proverb 1 | Proverb 3: mutexes for state, channels for flow |
| Making `any` parameters "for flexibility" | Generics or a small interface |
| Writing a giant interface "for testability" | Small interface at the consumer, with only the methods the test needs |
| `panic` in library code on bad input | Return an error |

### 1.21 Practice

1. Rewrite the `Hits` counter in 1.3 so that one goroutine owns the map and others send it requests over a channel. Compare line count and speed with a benchmark. Which proverb wins here?
2. Find three types in the standard library whose zero value is useful and one whose zero value is not (hint: look at `http.Client`, `sync.WaitGroup`, `time.Timer`, `regexp.Regexp`).
3. Take a function in your own code that checks errors after every line and apply the `errWriter` pattern.
4. Pick an interface you wrote with more than three methods. Which callers use which methods? Split it.

---
## 2. Naming

> "There are only two hard things in Computer Science: cache invalidation and naming things." (Phil Karlton)

Go relies on names more than most languages: **capitalisation decides visibility**, the **package name is part of every call** (`http.Get`, not `Get`), and there are no namespaces, overloading or default arguments to hide behind. Good names make comments unnecessary; bad names make every line a puzzle.

### 2.1 The rules the compiler enforces

| Rule | Example |
| --- | --- |
| A name starts with a letter or `_`, then letters, digits, `_` | `count`, `_tmp`, `x2` (not `2x`) |
| Upper-case first letter = **exported** (visible outside the package) | `Parse`, `User.Name` |
| Lower-case first letter = **unexported** (package-private) | `parse`, `user.name` |
| "Letter" means any Unicode letter, but only upper-case letters export | `Ñame` is exported; `名前` is **unexported** (Han has no case) |
| `_` is the blank identifier: assigned values are discarded | `_, err := f()` |
| Names are case-sensitive | `url` and `URL` are different |

```go
package main

import "fmt"

type Point struct {
	X, Y  int    // exported fields: visible to other packages and to encoding/json
	label string // unexported: other packages cannot see it, json ignores it
}

func main() {
	p := Point{X: 1, Y: 2, label: "origin-ish"}
	fmt.Printf("%+v\n", p)
}
```

Output:

```text
{X:1 Y:2 label:origin-ish}
```

### 2.2 MixedCaps, never underscores

Go uses `MixedCaps` (exported) or `mixedCaps` (unexported) for **every** multi-word name, including constants:

| Not Go | Go |
| --- | --- |
| `max_retries`, `MAX_RETRIES` | `maxRetries` (unexported), `MaxRetries` (exported) |
| `user_service.go` type `user_service` | type `userService` (file names may use `_`: `user_service.go` is fine) |
| `kDefaultPort`, `DEFAULT_PORT` | `defaultPort` |

Underscores appear only in: file names (`foo_test.go`, `foo_linux.go`), test function names after the first part (`TestParse_EmptyInput` is common, though `TestParseEmptyInput` is preferred by many), example function names (`ExampleBuffer_Len`), and generated code (`cgo`, protobuf).

### 2.3 Initialisms keep a consistent case

Words that are initialisms or acronyms (`URL`, `HTTP`, `ID`, `JSON`, `API`, `SQL`, `TCP`, `UUID`) are written **all upper** or **all lower**, never mixed:

| Wrong | Right (exported) | Right (unexported) |
| --- | --- | --- |
| `Url`, `UrlPath` | `URL`, `URLPath` | `url`, `urlPath` |
| `HttpServer` | `HTTPServer` | `httpServer` |
| `UserId` | `UserID` | `userID` |
| `JsonApi` | `JSONAPI` | `jsonAPI` |
| `XmlHttpRequest` | `XMLHTTPRequest` | `xmlHTTPRequest` |
| `ServeHttp` | `ServeHTTP` | `serveHTTP` |

Edge cases:

- When an initialism is at the start of an **unexported** name it is all lower: `idx`, `urlStr`, `httpClient`, `jsonData`.
- Initialisms containing a lower-case letter by convention keep it: `IPv4`, `IPv6`, `OAuth`, `gRPC` (exported `GRPCServer` is also common), `iOS` (`IOSApp` exported).
- `staticcheck` (check ST1003) and `revive` report wrong initialisms.

### 2.4 Package names

A package name is written **every time** the package is used, so it is the most important name you pick.

| Rule | Good | Bad |
| --- | --- | --- |
| Short, lower case, one word | `strconv`, `bufio`, `orders` | `stringConversion`, `buf_io` |
| No underscores or mixedCaps | `httputil` | `http_util`, `httpUtil` |
| A noun that says what it **provides** | `json`, `pricing`, `auth` | `utils`, `common`, `helpers`, `base`, `misc`, `shared`, `models` |
| Singular | `user`, `invoice` | `users` (except when plural is the natural word, e.g. `strings`, `bytes`, `errors`, which avoid clashing with the built-in type names) |
| Does not repeat its parent path | `net/http`, `encoding/json` | `encoding/jsonencoding` |
| Same as the last element of its import path | import `"example.com/app/storage"` → `package storage` | `package store` in folder `storage` (legal, confusing) |

**Why `util` is bad**: `util.Max(a, b)` tells the reader nothing about where to look, and a `util` package grows forever because everything fits. Put each helper in the package about its **topic**: `mathx.Max`, `slugs.Make`, `timeutil.StartOfDay`... or, often, inside the one package that uses it.

Package `main` is special: it builds a program, and its name never appears in calls.

When two imported packages have the same name, rename **one** at the import, using a clear name:

```go
import (
	"crypto/rand"
	mrand "math/rand/v2"
)
```

### 2.5 Avoid stutter: the package name is part of the name

Callers write `package.Name`, so do not repeat the package name inside the identifier:

| Stutters | Reads well |
| --- | --- |
| `http.HTTPServer` | `http.Server` |
| `user.UserService` | `user.Service` |
| `bytes.BytesBuffer` | `bytes.Buffer` |
| `config.ParseConfig` | `config.Parse` |
| `list.NewList()` | `list.New()` |
| `ring.RingBuffer` | `ring.Buffer` |

The standard library follows this everywhere: `strings.Builder`, `json.Decoder`, `zip.Reader`, `context.Context` (the one famous exception, because "context" is the only good word).

### 2.6 Constructors

| Situation | Name |
| --- | --- |
| The package has one main type | `New` → `list.New()`, `ring.New(n)` |
| Several types | `NewX` → `bufio.NewReader`, `bufio.NewWriter`, `http.NewRequest` |
| A constructor that panics on error (for constants) | `MustX` → `regexp.MustCompile`, `template.Must` |
| A variant with extra arguments | `NewXWithY`, or better, options: `NewRequestWithContext` |
| Parsing from text | `Parse`, `ParseX` → `time.Parse`, `url.Parse`, `netip.ParseAddr` |
| Opening a resource | `Open`, `Dial`, `Listen` → `os.Open`, `net.Dial`, `sql.Open` |

### 2.7 Getters and setters

Go does not put `Get` in front of getters. The field is usually unexported and lower case; the getter is the same word, upper case:

```go
package main

import "fmt"

type Account struct {
	owner   string
	balance int
}

func (a *Account) Owner() string     { return a.owner }  // not GetOwner
func (a *Account) SetOwner(o string) { a.owner = o }     // setters do use Set
func (a *Account) Balance() int      { return a.balance } // no SetBalance: use Deposit/Withdraw

func (a *Account) Deposit(n int) { a.balance += n }

func main() {
	var a Account
	a.SetOwner("ana")
	a.Deposit(50)
	fmt.Println(a.Owner(), a.Balance())
}
```

Output:

```text
ana 50
```

Edge cases:

- If there is no invariant to protect, **export the field** and skip both methods (`http.Request.Method`, `url.URL.Path`).
- `Get` is fine when the operation really **gets** something from somewhere: `http.Get(url)`, `Header.Get(key)`, `os.Getenv`, `cache.Get(key)`.
- Boolean getters read like questions: `IsEmpty()`, `Has(key)`, `CanRetry()`, `Valid()`, `Enabled()`.

### 2.8 Interfaces

| Rule | Examples |
| --- | --- |
| One-method interface: method name + `-er` | `Reader` (`Read`), `Writer`, `Closer`, `Stringer` (`String`), `Formatter` (`Format`), `Flusher` |
| When `-er` is awkward, use a noun | `Handler` (`ServeHTTP`), `error` (`Error`), `Context`, `Hash` |
| Combined interfaces: join the names | `ReadWriter`, `ReadWriteCloser`, `ReadSeeker` |
| Do not prefix with `I` or suffix with `Interface` | `Store`, not `IStore` or `StoreInterface` |
| Do not name the implementation `XImpl` | name it after **what is different**: `memStore`, `postgresStore`, `fileStore` |

Use the **canonical** method names only for their canonical meaning. If your type has a method that converts it to a string for printing, call it `String() string`, not `ToString()`; then `fmt` uses it automatically. Do **not** call an unrelated method `String`, `Read`, `Write`, `Close`, `Flush`, `Error` or `ServeHTTP`: readers and tools assume the standard signatures and meaning.

### 2.9 Errors

| Kind | Name pattern | Example |
| --- | --- | --- |
| Sentinel error variable | `Err` + description | `io.EOF` (historic exception), `ErrNotFound`, `fs.ErrPermission`, `sql.ErrNoRows` |
| Unexported sentinel | `err` + description | `errClosed` |
| Error type | description + `Error` | `PathError`, `SyntaxError`, `NotFoundError` |
| Error **message** | lower case, no punctuation at the end, no "error:" prefix | `"connection refused"`, not `"Connection refused."` |
| Error variable in code | `err`; a second one in the same scope gets a describing name | `err`, `closeErr`, `parseErr` |

Messages are lower case because they are usually **embedded** in other messages: `fmt.Errorf("load user 7: %w", err)` gives `load user 7: connection refused`. Exception: messages that start with a proper noun or exported name (`"Rows.Scan: ..."`).

### 2.10 Variables: length grows with scope

The further a name is from where it is declared, the more it must say:

| Scope | Length | Examples |
| --- | --- | --- |
| A loop of a few lines | 1 letter | `i`, `j`, `k`, `v`, `n`, `r`, `w` |
| A function | short word | `count`, `user`, `buf`, `line` |
| A package-level variable | descriptive | `defaultTimeout`, `maxHeaderBytes` |
| An exported identifier | descriptive, reads well with the package name | `http.DefaultClient`, `os.ErrDeadlineExceeded` |

Conventional short names that every Go developer knows:

| Name | Usually means |
| --- | --- |
| `i`, `j`, `k` | indexes |
| `n` | a count or length |
| `v` | a value |
| `k`, `v` | key and value in a map loop |
| `r`, `w` | a reader and a writer; in handlers `w http.ResponseWriter`, `r *http.Request` |
| `b`, `buf` | a byte slice or buffer |
| `s` | a string |
| `ctx` | a `context.Context` (always this name) |
| `err` | an error (always this name) |
| `t`, `b`, `f` | `*testing.T`, `*testing.B`, `*testing.F` |
| `mu` | a mutex, placed just above the fields it protects |
| `wg` | a `sync.WaitGroup` |
| `ok` | the boolean of comma-ok forms |
| `tt`, `tc` | the current case in a table-driven test |
| `got`, `want` | actual and expected values in a test |

Avoid names that shadow built-ins or packages you use: `len`, `cap`, `new`, `copy`, `string`, `error`, `max`, `min`, `clear`, and package names like `url`, `path`, `strings`, `json`. Shadowing compiles but makes the original unusable in that scope:

<!-- compile-error -->
```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	url := "https://go.dev" // shadows the url package
	u, err := url.Parse(url)
	fmt.Println(u, err)
}
```

Output:

```text
url.Parse undefined (type string has no field or method Parse)
```

Call the string `rawURL` (that is what the standard library does).

### 2.11 Receivers

The receiver name is a **one- or two-letter abbreviation of the type**, the same in every method of that type:

```go
func (c *Client) Do(req *Request) (*Response, error)  // good
func (c *Client) Get(url string) (*Response, error)   // good: same name
func (self *Client) Do(...)                            // bad: not Go style
func (this *Client) Do(...)                            // bad
func (client *Client) Do(...)                          // too long, repeats the type
```

Edge cases: if the type name starts with an initialism, use it (`func (srv *HTTPServer)` or `func (s *HTTPServer)`); if the method does not use the receiver at all, you may omit the name (`func (Celsius) Unit() string`), or use `_`.

### 2.12 Functions and methods

- **Verbs** for functions that do something: `Write`, `Parse`, `Close`, `Validate`, `SendEmail`.
- **Nouns** for functions that return something without side effects: `Len`, `Size`, `Now`, `Sum`, `Keys`.
- Do not repeat the receiver type or the parameter types: `func (u *User) Save()` not `SaveUser()`; `strings.Split(s, sep)` not `SplitString`.
- Use the **same verb for the same idea** across your package: if one method is `Remove`, do not name the next `Delete` unless it does something different.
- Conversions: `String()` for text, `AppendX(dst []byte)` for append-style APIs (`strconv.AppendInt`), `ToX` is rare in Go (`strings.ToUpper` is a transformation, not a type conversion).
- Functional options use `With`: `WithTimeout`, `WithLogger`.

### 2.13 Constants and enums

```go
package main

import "fmt"

// Type the enum so the compiler can catch mixups.
type Weekday int

const (
	Sunday Weekday = iota // prefix with the type name only if it reads better: e.g. StatusOK
	Monday
	Tuesday
)

func (d Weekday) String() string {
	switch d {
	case Sunday:
		return "Sunday"
	case Monday:
		return "Monday"
	case Tuesday:
		return "Tuesday"
	}
	return fmt.Sprintf("Weekday(%d)", int(d))
}

type Status int

const (
	StatusActive Status = iota + 1 // start at 1: the zero value means "not set"
	StatusSuspended
)

func main() {
	fmt.Println(Monday, Weekday(9))
	var s Status
	fmt.Println(s == 0, StatusActive)
}
```

Output:

```text
Monday Weekday(9)
true 1
```

- Constants are `MixedCaps` like everything else; `MAX_SIZE` is not Go.
- Do not name constants by their value (`Ten = 10`); name them by their meaning (`maxRetries = 10`).
- Put **units in the type**, not the name: `timeout time.Duration` instead of `timeoutMs int`. When you must use plain numbers (JSON, flags), put the unit in the name: `TimeoutSeconds`.
- `go generate` with `golang.org/x/tools/cmd/stringer` writes `String()` methods for enums.

### 2.14 Type parameters

| Name | Convention |
| --- | --- |
| `T` | any single type |
| `K`, `V` | map key and value |
| `E` | element of a slice or collection |
| `S ~[]E` | a slice type (keeps the caller's named slice type, as `slices` does) |
| `M ~map[K]V` | a map type |
| `R` | a result type |
| a word | when there are several and letters get confusing: `Req`, `Resp`, `Node` |

```go
func Map[S ~[]E, E, R any](s S, f func(E) R) []R
```

### 2.15 Files, folders and tests

| Thing | Convention |
| --- | --- |
| File names | lower case, words joined by `_` if needed: `server.go`, `user_store.go` |
| Special suffixes | `_test.go` (tests), `_linux.go` / `_amd64.go` (build constraints), `.s` (assembly) |
| One file named after the package | often holds the package doc and main type: `http/server.go`, or `doc.go` for a long package comment |
| Folders | the same as the package name, lower case, no `_` or `-` preferably |
| Tests | `TestXxx` (Xxx starts with upper case), `BenchmarkXxx`, `FuzzXxx`, `ExampleXxx` |
| Test for a method | `TestBuffer_Write` or `TestBufferWrite` |
| Subtests | `t.Run("empty input", ...)`: spaces become `_` in the output name |
| Test helper files | `export_test.go` to expose internals to the external `_test` package |

### 2.16 Common mistakes

| Mistake | Fix |
| --- | --- |
| `GetName()` | `Name()` |
| `user.UserRepository` | `user.Repository` |
| `package utils` | name it after what it does, or move the helpers to their users |
| `UserId`, `HttpClient`, `JsonData` | `UserID`, `HTTPClient`, `JSONData` |
| `IReader`, `ReaderInterface` | `Reader` |
| `self` / `this` receivers | `c`, `s`, `b`: an abbreviation of the type |
| `var url string` in a file that imports `net/url` | `rawURL` |
| `errors.New("Failed to connect.")` | `errors.New("connect: connection refused")` |
| `timeout int // milliseconds` | `timeout time.Duration` |
| Long names in short scopes (`for index, element := range elements`) | `for i, e := range elems` |
| Short names in long scopes (package-level `var c = ...`) | `var defaultConfig = ...` |

### 2.17 Practice

1. Rename these to idiomatic Go: `type userDataStruct`, `func (this *Server) get_port() int`, `var HTTPClientObj`, `const MAX_CONN = 10`, `package string_utils`, `type IUserRepository interface`.
2. Find three places in the standard library where a function starts with `Get` and explain why each is still idiomatic.
3. Write an enum `Level` (`Debug`, `Info`, `Warn`, `Error`) whose zero value means "not set", with a `String` method that handles unknown values.
4. Run `staticcheck ./...` (install with `go install honnef.co/go/tools/cmd/staticcheck@latest`) on one of your projects and fix every `ST1003` naming warning.

---
## 3. Code review comments

The Go team keeps a list of the comments reviewers make most often: [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). Google publishes a longer [Go Style Guide](https://google.github.io/styleguide/go/) built on the same ideas. This section walks through every item that matters in practice, each with a **bad** and a **good** version, so you can catch them in your own code before a reviewer does.

### 3.1 Let the tools review first

Humans should not spend review time on things a tool can check. Run these before you ask anyone to look at your code:

| Tool | What it catches | Command |
| --- | --- | --- |
| `gofmt` / `goimports` | formatting, import grouping | `gofmt -l .` / `goimports -l .` |
| `go vet` | real bugs: wrong `Printf` verbs, copied locks, unreachable code, bad struct tags, misuse of `errors.As`, loop-variable capture in old code | `go vet ./...` |
| `staticcheck` | hundreds of bug, simplification and style checks | `staticcheck ./...` |
| `golangci-lint` | runs many linters at once (staticcheck, revive, errcheck, gosec...) | `golangci-lint run` |
| `go fix` (Go 1.26+) | modernizers: rewrites old idioms to new ones (`interface{}`→`any`, `for i := 0; i < n; i++`→`for i := range n`, `errors.As`→`errors.AsType`...) | `go fix ./...` (see the diff first with `go fix -diff ./...`) |
| race detector | data races | `go test -race ./...` |

See [08.tooling](../08.tooling/README.md) for setting these up.

### 3.2 Comment sentences

Doc comments are full sentences that **start with the name** of the thing and end with a period. Tools (`go doc`, pkg.go.dev, gopls hovers) show them out of context, so they must stand alone.

```go
// Bad
// this function returns the user
func FindUser(id int) (*User, error)

// Good
// FindUser returns the user with the given id, or ErrNotFound.
func FindUser(id int) (*User, error)
```

Details in [5. Writing documentation](#5-writing-documentation).

### 3.3 Contexts

- `ctx context.Context` is the **first** parameter of any function that does I/O, waits, or calls something that does.
- Do **not** store a context in a struct. Pass it to each method call. (Exception: a struct that represents one operation, like `http.Request`, which carries its own context.)
- Do not create custom context types or interfaces; use `context.Context`.
- Never pass `nil`; use `context.TODO()` while you are still wiring things, `context.Background()` at the top (in `main`, tests, init).
- Context values are for **request-scoped** data that crosses API boundaries (trace IDs, auth info), not for optional parameters.

```go
// Bad
type Service struct {
	ctx context.Context // whose request is this? when is it cancelled?
	db  *sql.DB
}

func (s *Service) Load(id int) (*User, error)

// Good
type Service struct {
	db *sql.DB
}

func (s *Service) Load(ctx context.Context, id int) (*User, error)
```

### 3.4 Copying values that must not be copied

Some types must not be copied after first use, because the copy shares (or loses) internal state: `sync.Mutex`, `sync.WaitGroup`, `sync.Once`, `bytes.Buffer` (its slice aliases the original's array), `strings.Builder` (panics if copied after use), any struct containing those. `go vet`'s `copylocks` check catches the lock cases:

```go
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

// Bad: value receiver copies the mutex AND the count; the increment is lost.
func (c Counter) IncBad() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

// Good: pointer receiver.
func (c *Counter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func main() {
	var c Counter
	c.IncBad()
	c.Inc()
	fmt.Println(c.n)
}
```

Output:

```text
1
```

`go vet` on this file reports: `IncBad passes lock by value: example.Counter contains sync.Mutex`. Rule: if a type has a pointer-receiver method or contains a lock, pass and store **pointers** to it.

### 3.5 Crypto rand

Never use `math/rand` or `math/rand/v2` for keys, tokens, passwords, session IDs or anything an attacker must not guess. Use `crypto/rand`:

```go
package main

import (
	"crypto/rand"
	"fmt"
)

func main() {
	token := rand.Text() // Go 1.24+: 26 base32 characters, 130 bits of randomness
	fmt.Println(len(token))

	key := make([]byte, 32)
	rand.Read(key) // never returns an error since Go 1.24 (it crashes the program instead if the OS fails)
	fmt.Println(len(key))
}
```

Output:

```text
26
32
```

More in [10.security](../10.security/README.md#15-randomness).

### 3.6 Declaring empty slices

Prefer the **nil slice**:

```go
var users []User   // good: nil, len 0, ready for append
users := []User{}  // non-nil, also len 0
```

Both behave the same for `len`, `range` and `append`. The difference shows up in two places:

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var a []int  // nil
	b := []int{} // empty, not nil

	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	fmt.Println(string(ja), string(jb))
	fmt.Println(a == nil, b == nil)
}
```

Output:

```text
null []
true false
```

So: use `var s []T` by default; use `[]T{}` (or `make([]T, 0)`) when the value is encoded to JSON and your API promises `[]` instead of `null`. When designing an API, **do not make callers distinguish** nil from empty: treat both as "no elements".

### 3.7 Don't panic

Use errors for normal failures. See [1.18](#118-dont-panic).

### 3.8 Error strings

Lower case, no trailing punctuation, no newlines, because they get wrapped:

```go
// Bad
return errors.New("Could not open the file.")
// Gives: "load config: Could not open the file."

// Good
return errors.New("open config file")
// Gives: "load config: open config file"
```

Use `%q` for values that might be empty or contain spaces: `fmt.Errorf("unknown command %q", name)` shows `unknown command ""` instead of a confusing `unknown command `.

### 3.9 Examples

When you add a new package or a non-obvious function, add a **runnable example** (`func ExampleX()` in a `_test.go` file). Examples are compiled, run by `go test`, and shown on pkg.go.dev. See [5.8](#58-testable-examples).

### 3.10 Goroutine lifetimes

When you start a goroutine, make it **clear when (or whether) it exits**. Goroutines that block forever on a channel nobody will use again are **leaks**: they hold memory and everything they reference until the program ends.

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// Bad: if nobody reads the result (the caller timed out), the goroutine blocks forever.
func searchLeaky(query string) <-chan string {
	ch := make(chan string)
	go func() {
		time.Sleep(10 * time.Millisecond) // pretend to work
		ch <- "result for " + query       // blocks forever if the caller left
	}()
	return ch
}

// Good: the goroutine stops when the context is cancelled, and the send can never block.
func search(ctx context.Context, query string) <-chan string {
	ch := make(chan string, 1) // buffer of 1: the send always succeeds
	go func() {
		select {
		case <-time.After(10 * time.Millisecond):
			ch <- "result for " + query
		case <-ctx.Done():
		}
	}()
	return ch
}

func main() {
	before := runtime.NumGoroutine()
	for range 100 {
		ch := searchLeaky("go")
		select {
		case <-ch:
		case <-time.After(time.Millisecond): // caller gives up
		}
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("leaked goroutines:", runtime.NumGoroutine()-before)

	before = runtime.NumGoroutine()
	for range 100 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		select {
		case <-search(ctx, "go"):
		case <-ctx.Done():
		}
		cancel()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("leaked goroutines:", runtime.NumGoroutine()-before)
}
```

Output:

```text
leaked goroutines: 100
leaked goroutines: 0
```

Since Go 1.27 the `goroutineleak` profile (`runtime/pprof`, and `/debug/pprof/goroutineleak` in `net/http/pprof`) finds goroutines blocked on channels nobody can reach any more. In tests, `go.uber.org/goleak` is a common checker. See [02.advanced › 05.concurrency](../../02.advanced/05.concurrency/README.md) for more.

### 3.11 Handle errors

Do not discard errors with `_` unless you have a reason, and then write the reason:

```go
// Bad
data, _ := os.ReadFile(path)

// Good
data, err := os.ReadFile(path)
if err != nil {
	return fmt.Errorf("read %s: %w", path, err)
}

// Acceptable, with a reason
defer f.Close() // read-only file: Close cannot lose data, its error is not interesting
```

For files you **write**, the error from `Close` matters (it may be the only report that the data did not reach the disk):

```go
func writeFile(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.Write(data)
	return err
}
```

### 3.12 Imports

Group imports: standard library first, then a blank line, then everything else. `goimports` does this for you. Some teams add a third group for their own module.

```go
import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"example.com/shop/internal/orders"
)
```

| Import form | Use it... |
| --- | --- |
| `import "pkg"` | always, by default |
| `import name "pkg"` | only to resolve a name clash, or when the package name does not match its path (`yaml "gopkg.in/yaml.v3"`) |
| `import _ "pkg"` (blank) | only in `main` or tests, for side effects: database drivers, image formats, `net/http/pprof`, `time/tzdata`, `embed` |
| `import . "pkg"` (dot) | almost never; only in external test packages that cannot import the package normally because of a cycle |

### 3.13 In-band errors

Do not signal failure with a special value of the normal result (`-1`, `""`, `nil`), because callers forget to check it. Return an extra `error` or `bool`:

```go
package main

import (
	"fmt"
	"strings"
)

// Bad: -1 means "not found"; callers may use it as an index.
func indexBad(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

// Good: the comma-ok result cannot be ignored silently.
func lookup(m map[string]string, key string) (string, bool) {
	v, ok := m[strings.ToLower(key)]
	return v, ok
}

func main() {
	langs := []string{"go", "rust"}
	i := indexBad(langs, "zig")
	fmt.Println(i) // a caller that writes langs[i] panics

	m := map[string]string{"go": "Gopher"}
	if mascot, ok := lookup(m, "GO"); ok {
		fmt.Println(mascot)
	}
}
```

Output:

```text
-1
Gopher
```

The standard library keeps `-1` in a few old functions (`strings.Index`), and they are well known; new APIs should not copy that. (Also, for `indexBad` itself, use `slices.Index`.)

### 3.14 Indent error flow (line of sight)

Handle errors first and return; keep the normal path at the **lowest indentation**:

```go
// Bad
if err == nil {
	if user.Active {
		send(user)
	} else {
		return errInactive
	}
} else {
	return err
}

// Good
if err != nil {
	return err
}
if !user.Active {
	return errInactive
}
send(user)
```

When a variable from an `if` initializer is needed after the `if`, declare it on its own line instead of using `else`:

```go
// Bad
if x, err := f(); err != nil {
	return err
} else {
	use(x)
}

// Good
x, err := f()
if err != nil {
	return err
}
use(x)
```

### 3.15 Interfaces belong to the consumer

Define an interface in the package that **uses** it, not the package that implements it. The implementing package returns a concrete type. This keeps interfaces small (only what that consumer needs), avoids import cycles, and lets you add methods to the concrete type freely.

```go
// package storage (producer): returns a concrete type, no interface.
type DB struct{ /* ... */ }
func (db *DB) GetUser(ctx context.Context, id int) (User, error)
func (db *DB) SaveUser(ctx context.Context, u User) error
func (db *DB) Migrate(ctx context.Context) error
// ... 20 more methods

// package billing (consumer): declares only what it needs.
type userGetter interface {
	GetUser(ctx context.Context, id int) (storage.User, error)
}

type Biller struct{ users userGetter } // tests can pass a two-line fake
```

Do not define interfaces **before** they are used ("we might need a mock someday"). Do not export an interface just so callers can mock you; they can define their own.

### 3.16 Line length

There is no line length limit in Go, and `gofmt` never wraps lines. Avoid very long lines, but do not split a line in an awkward place just to meet a number. Wrap long function signatures and calls at a semantic boundary:

```go
func (s *Server) handleUpload(
	ctx context.Context,
	user *auth.User,
	file io.Reader,
	opts UploadOptions,
) (*Receipt, error) {
```

If a line is long because a function has eight parameters, the fix is fewer parameters (an options struct), not a line break.

### 3.17 Named result parameters

Named results are good **documentation** when the types alone do not say what is what, and needed when a deferred function must change a result:

```go
// Unclear: which float is which?
func Location() (float64, float64, error)

// Clear
func Location() (lat, long float64, err error)

// Unnecessary: the type says it all
func (n *Node) Parent() (node *Node)
```

**Naked returns** (`return` with no values in a function with named results) are fine only in **very short** functions. In anything longer, the reader has to scroll up to find what is returned.

```go
package main

import (
	"errors"
	"fmt"
)

// Named result so the deferred function can set err.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("divide %d by %d: %v", a, b, r)
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	_, err := safeDivide(1, 0)
	fmt.Println(err)
	fmt.Println(errors.Unwrap(err) == nil)
}
```

Output:

```text
5 <nil>
divide 1 by 0: runtime error: integer divide by zero
true
```

### 3.18 Package comments

Every package has **one** package comment, directly above `package x` in one file (in `doc.go` if it is long), starting with `Package x`:

```go
// Package orders creates, prices and cancels customer orders.
package orders
```

For a command (package main) the comment describes the program: `// Command kvd runs the key-value server.` or starts with the program name.

### 3.19 Pass values

Do not pass a pointer just to "save a few bytes". Pointers to small values (`*string`, `*int`, small structs) cost more than copying them: they can force a heap allocation and they add nil checks. Pass **values** unless:

- the function must modify the value,
- the struct is large (rule of thumb: more than a few hundred bytes, or measured),
- the type must not be copied (contains a mutex),
- `nil` must mean "absent".

Slices, maps, channels, strings, functions and interfaces are already small headers; never pass a pointer to them for performance (`*[]T` only when the function must change the caller's slice length, which is better done by returning the new slice).

### 3.20 Receiver names and types

Names: see [2.11](#211-receivers). Types:

| Use a pointer receiver `(t *T)` when... | Use a value receiver `(t T)` when... |
| --- | --- |
| the method modifies the receiver | the type is a small, immutable value (`time.Time`, a `Point`) |
| the struct contains a `sync.Mutex` or similar | the type is a map, func or chan (already a reference) |
| the struct is large | the type is a basic type (`type Celsius float64`) |
| **any** other method of the type needs a pointer (be consistent) | the type is a slice and the method does not reslice it |

When in doubt, use a pointer. And **do not mix**: if one method needs a pointer receiver, give all of them pointer receivers, so that the method sets of `T` and `*T` stay predictable (see [02.advanced › 04.interfaces-in-depth](../../02.advanced/04.interfaces-in-depth/README.md)).

### 3.21 Synchronous functions

Prefer functions that **do the work and return** over functions that return a channel or start goroutines. A synchronous function is easy to call concurrently (`go f()`), easy to test, and has no hidden goroutine lifetime. It is hard to go the other way: you cannot make an asynchronous API synchronous without extra goroutines.

```go
// Prefer
func Fetch(ctx context.Context, url string) ([]byte, error)

// Over
func FetchAsync(url string) <-chan Result
```

### 3.22 Useful test failures

A failing test should tell you **what** failed, **with which input**, what it **got** and what it **wanted**, without opening the test code. Order: `got` before `want`.

```go
// Bad
if got != want {
	t.Error("wrong")
}

// Good
if got != want {
	t.Errorf("Parse(%q) = %v, want %v", input, got, want)
}
```

For structs, slices and maps use `cmp.Diff` from `github.com/google/go-cmp` or `reflect.DeepEqual` with a clear message. Use `t.Fatalf` only when the test cannot continue (for example the setup failed); otherwise `t.Errorf` so you see all failures in one run.

### 3.23 Variable names

See [2.10](#210-variables-length-grows-with-scope). Short in small scopes, descriptive in large ones.

### 3.24 More items reviewers often raise

| Comment | Example |
| --- | --- |
| "Use `strings.Builder` / `bytes.Buffer`" | building a string in a loop with `+=` is O(n²) |
| "Preallocate" | `make([]T, 0, len(in))` when the final size is known |
| "Use `errors.Is`, not `==`" | `err == io.EOF` misses wrapped errors |
| "Don't log and return" | handle an error once ([7.9](#79-logging-and-returning-the-same-error)) |
| "Use the `%w` verb" | `%v` hides the cause from `errors.Is` |
| "Close in `defer` right after the error check" | `f, err := os.Open(p); if err != nil {...}; defer f.Close()` |
| "`defer` in a loop" | defers run at function end, not loop end; move the body into a function |
| "Check `rows.Err()`" | after a `for rows.Next()` loop |
| "Don't ignore `http.Response.Body`" | always `defer resp.Body.Close()` after checking the error |
| "Use `time.Duration`" | not `int` seconds |
| "Use `t.Helper()`" | in test helpers, so failures point at the caller |
| "Use `t.Context()`" (Go 1.24+) | a context cancelled when the test ends |
| "Use `b.Loop()`" (Go 1.24+) | instead of `for i := 0; i < b.N; i++` in benchmarks |
| "Use `wg.Go`" (Go 1.25+) | instead of `wg.Add(1); go func(){ defer wg.Done() ... }()` |
| "Use `min`/`max`" (Go 1.21+) | instead of `if a < b { ... }` helpers |
| "Use `for range n`" (Go 1.22+) | instead of `for i := 0; i < n; i++` when `i` is unused |

### 3.25 Practice

1. Run `go vet ./...` and `staticcheck ./...` on a project of yours. For every warning, find the matching item in this section.
2. Find a function with an `if err == nil { ... } else { ... }` and rewrite it with line of sight.
3. Write a test with a bad failure message, make it fail, then improve the message until you could fix the bug from the output alone.
4. Find an interface in your code that is defined next to its only implementation. Move it to the consumer and shrink it.

---
## 4. Project layout

Go has no required folder structure. The compiler cares about only three things: **modules** (a `go.mod` file), **packages** (one folder = one package), and the special folder names `internal`, `testdata`, `vendor`, and names starting with `_` or `.` (ignored by `./...`). Everything else is convention. This section shows the conventions that experienced Go developers actually use, and when to use each.

### 4.1 The rules that are real

| Rule | Effect |
| --- | --- |
| One folder = one package (plus its `_test` package) | All `.go` files in a folder must have the same `package` clause |
| The import path = module path + folder path | module `example.com/shop`, folder `internal/orders` → import `"example.com/shop/internal/orders"` |
| `internal/` | packages under `a/b/internal/...` can be imported only by code rooted at `a/b/` |
| `testdata/` | ignored by the go tool; holds test fixtures |
| `vendor/` | used by `go build` when it exists and matches `go.mod` (see [02.advanced › 08.modules-in-depth](../../02.advanced/08.modules-in-depth/README.md)) |
| Folders starting with `.` or `_` | ignored by `./...` patterns |
| `package main` | builds an executable; its folder name becomes the binary name |
| Import cycles | forbidden: package A may not import B if B (directly or not) imports A |

### 4.2 Start small: a single package

Most programs start, and many stay, as **one** package:

```text
wordcount/
├── go.mod          module example.com/wordcount
├── main.go         package main: flags, I/O, calls count()
├── count.go        the logic
└── count_test.go
```

This is not "unprofessional". The Go team's advice (at [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout)) is to **start simple and add structure only when you need it**. Splitting into many packages too early creates import cycles, exported-for-no-reason identifiers, and navigation overhead.

### 4.3 A library

A library module is a package at the root, possibly with sub-packages:

```text
slug/
├── go.mod          module github.com/you/slug
├── slug.go         package slug   ← users import "github.com/you/slug"
├── slug_test.go
├── example_test.go
├── doc.go          (optional) long package comment
├── internal/
│   └── unicodex/   helpers you do NOT want users to depend on
└── README.md
```

Put the main package at the **root** so the import path is short. Every exported identifier in a non-internal package is a promise you must keep (see [6](#6-api-design-and-versioning)), so put everything you are not ready to support in `internal/`.

### 4.4 One or more commands: `cmd/`

When a module builds programs, put each one in `cmd/<name>/`. The folder name becomes the binary name:

```text
kv/
├── go.mod                  module example.com/kv
├── cmd/
│   ├── kvd/main.go         go build ./cmd/kvd  → binary "kvd" (the server)
│   └── kvctl/main.go       go build ./cmd/kvctl → binary "kvctl" (the client)
├── internal/
│   ├── store/              the logic, shared by both commands
│   ├── wal/
│   └── protocol/
└── README.md
```

Users install with `go install example.com/kv/cmd/kvd@latest`.

Keep `main.go` **thin**: parse flags and environment, build the dependencies, call a `run` function that returns an error or exit code. The logic lives in packages that can be tested. The pattern from [02.advanced › 10.projects](../../02.advanced/10.projects/README.md#how-to-work-through-a-project):

```go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
```

### 4.5 `internal/` in practice

`internal` is the only access control above the package level. The compiler enforces it:

<!-- mod internal go.mod -->
```text
module example.com/shop

go 1.27
```

<!-- mod internal internal/price/price.go -->
```go
// Package price is private to example.com/shop.
package price

func WithTax(cents int) int { return cents * 120 / 100 }
```

<!-- mod internal cmd/shop/main.go -->
```go
package main

import (
	"fmt"

	"example.com/shop/internal/price" // OK: cmd/shop is inside example.com/shop
)

func main() { fmt.Println(price.WithTax(1000)) }
```

<!-- modrun internal go run ./cmd/shop -->

Running `go run ./cmd/shop` prints:

Output:

```text
1200
```

Another module that tries the same import gets a build error:

```text
package example.com/other
	main.go:2:8: use of internal package example.com/shop/internal/price not allowed
```

Rules of `internal`:

- `a/b/internal/x` can be imported by `a/b` and anything under `a/b/`, nothing else.
- `internal` can appear anywhere in the path, not only at the root: `a/b/c/internal/x` is visible only under `a/b/c/`.
- It works across modules too: another module can never import your `internal` packages.

### 4.6 What about `pkg/`?

You will see `pkg/` in many projects (Kubernetes, Docker): public packages go in `pkg/`, private ones in `internal/`. It is **optional** and adds a path segment to every import (`example.com/app/pkg/client`). The Go team does not use or recommend it; it is fine if your team likes the separation. Pick one style and stick to it.

The popular GitHub repository `golang-standards/project-layout` is **not** an official standard, despite the name. The Go team has said so publicly. Its structure suits large projects; for most programs it is too much.

### 4.7 A server project

A typical HTTP service with a database:

```text
shop/
├── go.mod
├── cmd/
│   └── shop-api/
│       └── main.go             config, wiring, signal handling, os.Exit(run(...))
├── internal/
│   ├── orders/                 domain: Order, Service, rules; no HTTP, no SQL
│   │   ├── order.go
│   │   ├── service.go
│   │   └── service_test.go
│   ├── customers/
│   ├── postgres/               storage: implements what orders/customers need
│   │   ├── orders.go
│   │   └── migrations/         *.sql, embedded with //go:embed
│   ├── httpapi/                transport: handlers, routing, JSON, middleware
│   │   ├── server.go
│   │   ├── orders.go
│   │   └── orders_test.go      httptest
│   └── config/
├── api/                        openapi.yaml, .proto files (optional)
├── deploy/                     Dockerfile, k8s manifests (optional)
├── scripts/ or Makefile
└── README.md
```

The idea: **package by feature** (`orders`, `customers`), with technical adapters (`postgres`, `httpapi`) at the edge. Dependencies point **inward**: `httpapi` imports `orders`; `orders` imports nothing from `httpapi` or `postgres`. `orders` declares the small interfaces it needs (`type Store interface{...}`) and `postgres` satisfies them. `main` wires them together.

### 4.8 Package by feature, not by layer

A common layout from other languages groups code by **technical role**:

```text
models/      user.go, order.go, product.go
controllers/ user.go, order.go, product.go
services/    user.go, order.go, product.go
repositories/ ...
```

In Go this causes problems:

| Problem | Why |
| --- | --- |
| Import cycles | `services` imports `models`; a model method wants a service → cycle |
| Stuttering names | `models.User`, `services.UserService`, `controllers.UserController` |
| Everything exported | every type must be exported so the other layers can see it |
| Changes touch every folder | one feature change edits four packages |

Grouping by feature (`user/`, `order/`, `product/`) keeps related code together, lets each package hide its internals, and gives natural names: `user.Service`, `order.Repository`.

### 4.9 Breaking import cycles

When package A needs B and B needs A:

1. **Move the shared part down** into a third package both import (often types only: `order.ID`).
2. **Invert the dependency with an interface**: B declares an interface with the method it needs from A; A's type satisfies it; `main` passes A into B.
3. **Merge** the two packages. If they cannot live without each other, they were one package.
4. Use a callback (`func` field) for a single method.

### 4.10 Tests, fixtures and generated code

| What | Where |
| --- | --- |
| Unit tests | next to the code: `foo.go` + `foo_test.go` |
| Black-box tests | same folder, `package foo_test` |
| Fixtures, golden files | `testdata/` next to the test |
| Integration tests | same folder with a build tag (`//go:build integration`) or a separate `integration/` package |
| Generated code | next to its source, with the header `// Code generated ... DO NOT EDIT.` |
| Static assets | anywhere, embedded with `//go:embed` (the file must be in the package folder or below) |

### 4.11 Multiple modules in one repository

One repository can hold several modules (each folder with its own `go.mod`). **Avoid it unless you must**: each module is versioned separately (tags like `tools/v1.2.0`), and local development needs `go.work`. Reasons to do it anyway: a part with heavy dependencies that most users do not need (e.g. `otel/` integration), or code with a different release cycle. See [02.advanced › 08.modules-in-depth › workspaces](../../02.advanced/08.modules-in-depth/README.md).

### 4.12 Tool dependencies

Since **Go 1.24**, tools your project runs (code generators, linters) are declared in `go.mod` with the `tool` directive, instead of the old `tools.go` file with blank imports:

```bash
go get -tool golang.org/x/tools/cmd/stringer   # adds: tool golang.org/x/tools/cmd/stringer
go tool stringer -type=Level                     # runs the exact version from go.mod
```

### 4.13 Decision table

| Your project | Layout |
| --- | --- |
| A small tool or exercise | one folder, `package main` |
| A tool that grew (> ~1000 lines) | `main.go` at the root or `cmd/x/`, logic in `internal/<feature>/` |
| A library | package at the root, helpers in `internal/` |
| A library that also ships a CLI | package at the root, CLI in `cmd/<name>/` |
| Several binaries sharing code | `cmd/a/`, `cmd/b/`, shared code in `internal/` |
| A service | `cmd/<svc>/`, `internal/<feature>/`, `internal/<adapter>/` |

### 4.14 Common mistakes

| Mistake | Fix |
| --- | --- |
| Copying a huge template layout for a 300-line program | start with one package |
| `utils/`, `common/`, `helpers/`, `models/` packages | put code with the feature that uses it |
| Logic inside `main.go` | move it to a package; keep `main` for wiring |
| Exporting everything "because another package needs it" | put the shared code in `internal/` and export only from there |
| A package per type (`user/user.go` with only `type User`) | a package is a **unit of behaviour**, usually several types |
| Deep nesting `internal/app/domain/user/entity/` | flat is better: `internal/user/` |
| `go.mod` not at the repository root for a single-module repo | put it at the root so the import path matches the repo URL |

### 4.15 Practice

1. Take the server layout in 4.7. Write the import graph (which package imports which) and check it has no cycles and that `orders` imports neither `postgres` nor `httpapi`.
2. Create a module with `internal/secret` and a second module that tries to import it. Read the error.
3. Restructure a "by layer" project (`models/`, `services/`, `handlers/`) into "by feature". Count how many identifiers no longer need to be exported.

---
## 5. Writing documentation

In Go, documentation lives **in the code**: comments directly above declarations are extracted by `go doc`, shown by your editor on hover, and published on [pkg.go.dev](https://pkg.go.dev). Since **Go 1.19** doc comments have a small, defined syntax (headings, lists, links, code blocks), and `gofmt` reformats them to the standard form. Examples written as test functions are compiled, **run** and checked, so they can never go stale.

### 5.1 What gets documented

A **doc comment** is a comment that appears **immediately before** a top-level `package`, `const`, `func`, `type` or `var` declaration, with **no blank line** in between. Every **exported** name should have one; so should every package.

```go
// Package temp converts between temperature scales.
package temp

// AbsoluteZeroC is the lowest possible temperature in degrees Celsius.
const AbsoluteZeroC = -273.15

// Celsius is a temperature in degrees Celsius.
type Celsius float64

// ToFahrenheit converts c to degrees Fahrenheit.
func (c Celsius) ToFahrenheit() float64 { return float64(c)*9/5 + 32 }

// This is NOT a doc comment: the blank line below detaches it.

func helper() {}
```

### 5.2 The first sentence

The first sentence is a **summary**. `go doc` and pkg.go.dev show it in lists, so it must work alone. Start it with the **name** being declared (articles "A", "An", "The" before it are allowed):

| Declaration | Good first sentence |
| --- | --- |
| package | `// Package csv reads and writes comma-separated values (CSV) files.` |
| command | `// Gofmt formats Go programs.` |
| func | `// Split slices s into all substrings separated by sep ...` |
| func returning bool | `// HasPrefix reports whether the string s begins with prefix.` ("reports whether", not "returns true if") |
| type | `// A Reader implements buffering for an io.Reader object.` |
| var / const | `// ErrNotFound is returned when the key does not exist.` |
| method | `// Close closes the file, rendering it unusable for I/O.` |

### 5.3 What to write

For the **user** (who cannot see the body), say:

| Topic | Example |
| --- | --- |
| What it does and returns | "Parse parses a duration string such as "300ms" or "-1.5h"." |
| What the arguments mean, units, valid ranges | "n must be positive; a timeout of 0 means no timeout." |
| Errors it can return | "If the key does not exist, Get returns an error wrapping ErrNotFound." |
| Special cases | "Split returns a slice of length 1 containing s if s does not contain sep." |
| Ownership and lifetime | "The caller must close the returned Reader." "The returned slice aliases buf." |
| Concurrency | "A Client is safe for concurrent use by multiple goroutines." |
| Zero value | "The zero value for Buffer is an empty buffer ready to use." |
| Side effects | "Run blocks until ctx is cancelled." |
| Deprecation | "Deprecated: Use NewReader instead." |

Do **not** say how it is implemented ("uses a hash map internally") unless it affects the user (performance guarantees, "allocates a new slice"). Implementation notes go inside the function body.

### 5.4 Doc comment syntax (Go 1.19+)

| Element | How to write it | Rendered as |
| --- | --- | --- |
| Paragraph | lines of text; a blank `//` line separates paragraphs | paragraphs |
| Heading | a line `# Heading` (with a blank `//` line before and after) | a heading (and a link anchor) |
| Link to Go identifier | `[Name]`, `[pkg.Name]`, `[pkg.Type.Method]`, `[*bytes.Buffer]` | a link to that doc |
| URL link | `[text]` in the text, and a line `[text]: https://...` at the end | a hyperlink |
| Bare URL | `https://...` | a hyperlink |
| List | lines starting with `-`, `*`, `+` or `1.` indented by a tab or spaces | a list |
| Code block | lines indented (by a tab, or more than the text) | preformatted code |
| Deprecation | a paragraph starting with `Deprecated: ` | marked deprecated by tools |
| Notes | `BUG(who): text`, `TODO(who): text` at top level | collected by `go doc` into a BUGS section |

A complete example:

```go
// Package ratelimit implements a token-bucket rate limiter.
//
// # Overview
//
// A [Limiter] allows events up to a rate and permits bursts of up to
// a fixed size. It is safe for concurrent use by multiple goroutines.
//
// Create one with [New] and call [Limiter.Allow] before each event:
//
//	lim := ratelimit.New(10, 5) // 10 events per second, bursts of 5
//	if !lim.Allow() {
//		http.Error(w, "slow down", http.StatusTooManyRequests)
//		return
//	}
//
// # Choosing parameters
//
// The burst size should be at least:
//   - 1, or no event is ever allowed;
//   - the largest batch your callers send at once.
//
// See [RFC 6585] for the HTTP status code and [time.Ticker] for a
// simpler fixed-rate alternative.
//
// [RFC 6585]: https://www.rfc-editor.org/rfc/rfc6585#section-4
package ratelimit
```

Rules and edge cases:

- A heading must be a single line, start with `# ` and must not end with punctuation; the old (pre-1.19) style without `#` still works only for package comments, so use `#`.
- `[Name]` links only work if the name exists in scope; otherwise the brackets are shown literally (handy for `[1]`-style footnotes, but check the rendering).
- `gofmt` rewrites doc comments to the canonical form: it inserts blank lines around headings, lists and code blocks, re-indents code blocks with a tab, and moves `[text]: url` definitions to the end.
- Markdown is **not** supported: no `**bold**`, no `` `code` `` spans, no tables, no images. Write `ReadFile` instead of `` `ReadFile` ``, or link it: `[os.ReadFile]`.
- Doc comments are plain `//` comments by convention. `/* */` works but is rare.
- Comments **inside** a function, or on unexported identifiers, are not shown by `go doc` (unless `-u`), but still follow the same full-sentence style.

### 5.5 Package comments and `doc.go`

- Exactly **one** file per package should have the package comment. If several files have one, they are concatenated (messy).
- For a long overview, put it in `doc.go`, which contains only the comment and `package x`.
- For `package main`, write about the **program**: what it does, flags, usage examples. Start with the command name: `// Kvd serves a persistent key-value store over TCP.` (`go doc` shows it for the command.)

<!-- skip -->
```go
// Kvd serves a persistent key-value store over TCP.
//
// Usage:
//
//	kvd [flags]
//
// The flags are:
//
//	-addr string
//		listen address (default "127.0.0.1:7379")
//	-dir string
//		data directory (default "data")
package main
```

### 5.6 Deprecation

To retire an API without breaking users, keep it and mark it. A paragraph that starts with `Deprecated:` is recognised by gopls (strikes the name through), `staticcheck` (SA1019 warns on every use) and pkg.go.dev (hides it by default):

```go
// ReadAll reads from r until EOF and returns the data it read.
//
// Deprecated: As of Go 1.16, this function simply calls [io.ReadAll].
func ReadAll(r io.Reader) ([]byte, error) { return io.ReadAll(r) }
```

Say **what to use instead**. Since Go 1.26, a deprecated function that just calls its replacement can also carry a `//go:fix inline` directive, so `go fix` rewrites callers automatically (see [6.11](#611-deprecating-and-moving-callers-forward)).

### 5.7 Reading docs: `go doc`

`go doc` prints documentation from source in the terminal:

```bash
go doc strings              # package overview + exported names
go doc strings.Cut          # one symbol
go doc -all strings         # everything
go doc -src strings.Cut     # with the source code
go doc -u ./internal/store  # include unexported names
go doc net/http.Client.Do   # a method
go doc -ex strings.Cut      # Go 1.27+: list and print examples
go doc golang.org/x/sync/errgroup@v0.10.0  # Go 1.27+: a specific version
go doc -http strings        # Go 1.25+: serve local docs in the browser
```

Here is what it prints for a small package. The module:

<!-- mod docs go.mod -->
```text
module example.com/stack

go 1.27
```

<!-- mod docs stack.go -->
```go
// Package stack provides a generic last-in, first-out stack.
//
// The zero value of [Stack] is an empty stack ready to use.
// A Stack is not safe for concurrent use.
package stack

import "errors"

// ErrEmpty is returned by [Stack.Pop] and [Stack.Peek] when the stack is empty.
var ErrEmpty = errors.New("stack: empty")

// A Stack is a last-in, first-out collection of values of type T.
type Stack[T any] struct {
	items []T
}

// Push adds v to the top of the stack.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop removes and returns the value at the top of the stack.
// It returns [ErrEmpty] if the stack is empty.
func (s *Stack[T]) Pop() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, ErrEmpty
	}
	v := s.items[len(s.items)-1]
	s.items[len(s.items)-1] = zero // let the garbage collector free it
	s.items = s.items[:len(s.items)-1]
	return v, nil
}

// Peek returns the value at the top of the stack without removing it.
// It returns [ErrEmpty] if the stack is empty.
func (s *Stack[T]) Peek() (T, error) {
	if len(s.items) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	return s.items[len(s.items)-1], nil
}

// Len reports the number of values in the stack.
func (s *Stack[T]) Len() int { return len(s.items) }
```

<!-- mod docs example_test.go -->
```go
package stack_test

import (
	"fmt"

	"example.com/stack"
)

// The package example: shown at the top of the package page.
func Example() {
	var s stack.Stack[string]
	s.Push("a")
	s.Push("b")
	v, _ := s.Pop()
	fmt.Println(v, s.Len())
	// Output: b 1
}

// An example for a method: ExampleType_Method.
func ExampleStack_Pop() {
	var s stack.Stack[int]
	_, err := s.Pop()
	fmt.Println(err)
	// Output:
	// stack: empty
}

// A second example for the same method: add a lower-case suffix.
func ExampleStack_Pop_order() {
	var s stack.Stack[int]
	for i := range 3 {
		s.Push(i)
	}
	for s.Len() > 0 {
		v, _ := s.Pop()
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Output: 2 1 0
}
```

<!-- modrun docs go doc . -->

`go doc .` in the module folder prints:

Output:

```text
package stack // import "example.com/stack"

Package stack provides a generic last-in, first-out stack.

The zero value of Stack is an empty stack ready to use. A Stack is not safe for
concurrent use.

var ErrEmpty = errors.New("stack: empty")
type Stack[T any] struct{ ... }
```

<!-- modrun docs go doc Stack.Pop -->

`go doc Stack.Pop` prints:

Output:

```text
package stack // import "example.com/stack"

func (s *Stack[T]) Pop() (T, error)
    Pop removes and returns the value at the top of the stack. It returns
    ErrEmpty if the stack is empty.
```

Note how `[Stack]` and `[ErrEmpty]` became plain names in the terminal (they are links on pkg.go.dev), and how paragraphs are re-wrapped.

### 5.8 Testable examples

Example functions live in `_test.go` files. `go test` compiles them, runs them, and compares what they print with the `// Output:` comment. pkg.go.dev shows them next to the symbol they document, with a "Run" button.

<!-- modrun docs go test -v -run Example . -->

Running `go test -v -run Example .` on the module above:

Output:

```text
=== RUN   Example
--- PASS: Example (0.00s)
=== RUN   ExampleStack_Pop
--- PASS: ExampleStack_Pop (0.00s)
=== RUN   ExampleStack_Pop_order
--- PASS: ExampleStack_Pop_order (0.00s)
PASS
ok  	example.com/stack	0.00s
```

Naming rules (the name decides where the example is shown):

| Function name | Documents |
| --- | --- |
| `Example()` | the package |
| `ExampleF()` | function `F` |
| `ExampleT()` | type `T` |
| `ExampleT_M()` | method `M` of type `T` |
| any of the above + `_suffix` | an extra example; the suffix must start with a **lower-case** letter: `ExampleStack_Pop_order` |

Output comment rules:

| Comment | Meaning |
| --- | --- |
| `// Output: text` or `// Output:` followed by lines | stdout must match exactly (leading and trailing spaces of the whole output are ignored) |
| `// Unordered output:` | the same lines in any order (for maps, goroutines) |
| no output comment | compiled but **not run** (good for examples that need a network or a server) |
| `// Output:` with nothing after | the example must print nothing |

Edge cases:

- An example whose output comment does not match fails the test, just like a failing test.
- Only **stdout** is compared; stderr is not.
- Examples in the external test package (`package stack_test`) show code exactly as users write it (`stack.Stack`), which is why they are preferred.
- A whole-file example: a `_test.go` file with one example function plus other declarations (types, helpers) and no tests is shown entirely on pkg.go.dev.

### 5.9 READMEs, `go doc` and pkg.go.dev

| Where | What belongs there |
| --- | --- |
| Package comment | what the package does, the main types, a short usage example |
| Symbol doc comments | the contract of each identifier |
| Examples | runnable usage, especially for non-obvious APIs |
| `README.md` | installation, a quick start, project status, links, license, contributing. pkg.go.dev shows it on the module page. |
| `CHANGELOG.md` / release notes | what changed per version, especially breaking changes and deprecations |

pkg.go.dev shows a module only if it has a recognised open-source **license** file and was fetched through the proxy (`GOPROXY=proxy.golang.org go list -m example.com/you/mod@v1.0.0` requests it).

### 5.10 Comments inside code

- Explain **why**, not what. `i++ // increment i` is noise; `i++ // skip the header row` is useful.
- Mark known problems with a name: `// TODO(ana): handle IPv6 zones.`
- Remove commented-out code; version control remembers it.
- Keep comments next to the code they describe and update them in the same commit.
- Directives are comments without a space after `//` and are **not** documentation: `//go:build`, `//go:embed`, `//go:generate`, `//go:noinline`, `//go:fix`, `//nolint`.

### 5.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| `// returns the user` | `// User returns the user with the given ID.` |
| Blank line between comment and declaration | remove it, or the comment is not attached |
| Markdown in doc comments (`**x**`, tables, `` `x` ``) | plain text, `[links]`, indented code blocks |
| "This function..." | start with the name |
| Repeating the signature: `// Add takes a and b ints and returns an int.` | say what it means: `// Add returns the sum of a and b; it panics on overflow.` |
| Documenting internals in the doc comment | move implementation notes inside the body |
| Examples without `// Output:` that could have one | add it, so the example is checked |
| Stale comments | change docs in the same commit as code; examples catch some of it |

### 5.12 Practice

1. Write a doc comment for a function `func Retry(ctx context.Context, attempts int, f func() error) error`. Cover attempts ≤ 0, context cancellation, and which error is returned.
2. Add `Example`, `ExampleT` and `ExampleT_M_suffix` examples to one of your packages, including one with `// Unordered output:`.
3. Run `go doc -all` on your package and read it as if you had never seen the code. Fix everything that confused you.
4. Write a package comment with a `#` heading, a list, a code block and a `[text]: url` link; run `gofmt` and see what it changes.

---
## 6. API design and versioning

An **API** is every exported identifier of every non-internal package in your module: functions, types, fields, methods, constants, variables, and their **behaviour**. Once someone depends on it, changing it breaks their build. Go's module system has strict rules for this (semantic import versioning), so good API design in Go means: **small, hard to misuse, and easy to extend without breaking**.

### 6.1 Principles

| Principle | In practice |
| --- | --- |
| Small surface | export only what users need; everything else unexported or in `internal/` |
| Hard to misuse | types instead of strings and ints, useful zero values, no hidden ordering rules ("call Init first") |
| Consistent | same names, argument order and error style across the package (and with the standard library) |
| Synchronous | do the work and return; let callers add goroutines ([3.21](#321-synchronous-functions)) |
| Explicit dependencies | pass a logger, client, clock in; do not reach for globals |
| Cancellable | `ctx context.Context` first in anything that blocks |
| Extensible | can grow by **adding**, never by changing |

### 6.2 Accept interfaces, return concrete types

**Parameters**: ask for the smallest interface that does the job, so callers can pass anything (files, buffers, network connections, fakes).

**Results**: return a concrete type (usually a pointer to a struct). The caller gets all methods, docs point to one place, and you can add methods later without breaking anyone. If you returned an interface, adding a method to it would break every other implementation.

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Parser is concrete: callers see every method; adding one later is safe.
type Parser struct {
	sc   *bufio.Scanner
	line int
}

// NewParser accepts any io.Reader: a file, a network stream, a string...
func NewParser(r io.Reader) *Parser {
	return &Parser{sc: bufio.NewScanner(r)}
}

// Next returns the next non-empty, non-comment line.
func (p *Parser) Next() (string, bool) {
	for p.sc.Scan() {
		p.line++
		t := strings.TrimSpace(p.sc.Text())
		if t != "" && !strings.HasPrefix(t, "#") {
			return t, true
		}
	}
	return "", false
}

// Line reports the current line number.
func (p *Parser) Line() int { return p.line }

func main() {
	p := NewParser(strings.NewReader("# config\nport=80\n\nhost=a\n"))
	for {
		s, ok := p.Next()
		if !ok {
			break
		}
		fmt.Println(p.Line(), s)
	}
}
```

Output:

```text
2 port=80
4 host=a
```

**Exceptions** where returning an interface is right:

- `error` (always an interface).
- The function can return **different** implementations by design: `crypto/sha256.New() hash.Hash`, `io.MultiReader(...) io.Reader`.
- The concrete type must stay hidden to keep freedom to change it, and its method set is fixed and small (`context.WithCancel` returns `context.Context`).

### 6.3 Configuration: three patterns

When a constructor needs options, Go code uses one of three patterns.

**1. A config struct** (simple, discoverable, the zero value means defaults):

```go
package main

import (
	"fmt"
	"time"
)

type ServerConfig struct {
	Addr         string        // default ":8080"
	ReadTimeout  time.Duration // default 5s
	MaxBodyBytes int64         // default 1 MiB
}

type Server struct{ cfg ServerConfig }

func NewServer(cfg ServerConfig) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 5 * time.Second
	}
	if cfg.MaxBodyBytes == 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	return &Server{cfg: cfg}
}

func main() {
	s := NewServer(ServerConfig{ReadTimeout: time.Second})
	fmt.Printf("%+v\n", s.cfg)
}
```

Output:

```text
{Addr::8080 ReadTimeout:1s MaxBodyBytes:1048576}
```

Adding a field later is not a breaking change (callers use field names). Used by `http.Server`, `tls.Config`, `slog.HandlerOptions`.

**2. Functional options** (good when options need validation, have complex defaults, or the list is long and growing):

```go
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Client struct {
	timeout time.Duration
	retries int
	logger  *slog.Logger
}

// An Option configures a Client.
type Option func(*Client) error

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

func WithRetries(n int) Option {
	return func(c *Client) error { c.retries = n; return nil }
}

func WithLogger(l *slog.Logger) Option {
	return func(c *Client) error { c.logger = l; return nil }
}

func NewClient(opts ...Option) (*Client, error) {
	c := &Client{timeout: 10 * time.Second, retries: 3, logger: slog.New(slog.DiscardHandler)} // defaults
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, fmt.Errorf("new client: %w", err)
		}
	}
	return c, nil
}

func main() {
	c, err := NewClient(WithTimeout(2*time.Second), WithLogger(slog.New(slog.NewTextHandler(os.Stdout, nil))))
	fmt.Println(c.timeout, c.retries, err)

	_, err = NewClient(WithTimeout(-1))
	fmt.Println(err)
}
```

Output:

```text
2s 3 <nil>
new client: timeout must be positive
```

(`slog.DiscardHandler` is Go 1.24+.)

**3. Separate methods / builder** (rare in Go): `req.Header.Set(...)`. Use when configuration happens after creation.

| | Config struct | Functional options |
| --- | --- | --- |
| Discoverability | all options in one type, easy to see in docs | spread over many functions |
| Validation | in the constructor | per option, with a good error |
| Zero vs unset | ambiguous for some fields | explicit: the option was called or not |
| Boilerplate | low | higher |
| Rule of thumb | default choice | libraries with many optional, validated settings |

### 6.4 Design types whose misuse does not compile

```go
package main

import (
	"errors"
	"fmt"
	"net/mail"
)

// Email is a validated email address. The only way to get one is ParseEmail,
// so any function that takes an Email can trust it.
type Email struct{ addr string }

func ParseEmail(s string) (Email, error) {
	a, err := mail.ParseAddress(s)
	if err != nil {
		return Email{}, fmt.Errorf("parse email %q: %w", s, err)
	}
	return Email{addr: a.Address}, nil
}

func (e Email) String() string { return e.addr }

var errNoEmail = errors.New("missing email")

// SendWelcome cannot receive an unvalidated string by mistake.
func SendWelcome(to Email) error {
	if to == (Email{}) {
		return errNoEmail // the zero value is still possible; handle it
	}
	fmt.Println("sending to", to)
	return nil
}

func main() {
	e, err := ParseEmail("Ana <ana@example.com>")
	fmt.Println(err)
	SendWelcome(e)
	// SendWelcome("ana@example.com") // compile error: string is not Email
	fmt.Println(SendWelcome(Email{}))
	_, err = ParseEmail("not an email")
	fmt.Println(err)
}
```

Output:

```text
<nil>
sending to ana@example.com
missing email
parse email "not an email": mail: no angle-addr
```

Other techniques:

- **Named types for units and IDs**: `type UserID int64`, `type OrderID int64`: you cannot pass one for the other without a conversion.
- **Booleans are unclear at the call site**: `Send(msg, true, false)` → use an options struct or two functions (`Send`, `SendUrgent`), or a typed constant (`Send(msg, PriorityHigh)`).
- **Avoid "call X before Y" rules**: make the constructor do the setup.

### 6.5 Errors are part of the API

Whatever callers can check with `errors.Is` or `errors.As`/`errors.AsType` is API:

- Export sentinel errors (`ErrNotFound`) and error types (`*ValidationError`) that callers need to branch on, and **document** which functions return them.
- Wrap with `%w` only errors you are willing to commit to; use `%v` to hide a dependency's errors (otherwise switching your database driver changes your API).
- Never ask callers to compare error **strings**.

Full treatment in [02.advanced › 03.advanced-errors › 5. Errors across boundaries](../../02.advanced/03.advanced-errors/README.md#5-errors-across-boundaries).

### 6.6 Slices, maps and ownership

When your API takes or returns a slice or map, say who owns it. The safe default: **copy at the boundary**.

```go
package main

import (
	"fmt"
	"slices"
)

type Team struct{ members []string }

// NewTeam copies members so later changes by the caller do not affect the team.
func NewTeam(members []string) *Team { return &Team{members: slices.Clone(members)} }

// Members returns a copy; callers can modify it freely.
func (t *Team) Members() []string { return slices.Clone(t.members) }

// All returns an iterator: no copy, and the caller cannot modify the slice. (Go 1.23+)
func (t *Team) All() func(yield func(string) bool) { return slices.Values(t.members) }

func main() {
	names := []string{"ana", "bo"}
	team := NewTeam(names)
	names[0] = "MALLORY" // does not affect the team

	m := team.Members()
	m[1] = "EVE" // does not affect the team either

	for name := range team.All() {
		fmt.Println(name)
	}
}
```

Output:

```text
ana
bo
```

If copying is too expensive, document it: "The returned slice is shared with the Team and must not be modified."

### 6.7 Concurrency in APIs

- **Document** whether a type is safe for concurrent use. The default assumption in Go is: **not safe** unless the docs say so.
- Do not start goroutines that outlive the call unless the API makes their lifetime explicit (a `Close`, `Stop` or `Shutdown` method, or a `ctx`).
- If you return a channel, document who closes it and when.
- Prefer accepting a `context.Context` over adding your own `Cancel` method.

### 6.8 Generic APIs

Use generics for **containers and algorithms** that work the same way on many types (`slices.Sort`, `maps.Keys`, a `Set[T]`, a cache). Do not use them where an interface already works (`io.Reader`) or where you have only one type today. See [02.advanced › 01.generics › 9. When not to use generics](../../02.advanced/01.generics/README.md).

**Go 1.27+**: methods may have their own type parameters, so APIs that needed a package-level function can now be methods:

```go
package main

import (
	"fmt"
	"strconv"
)

type List[T any] struct{ items []T }

func (l *List[T]) Push(v T) { l.items = append(l.items, v) }

// Map has its own type parameter R. Go 1.27+: before, this had to be
// a top-level func Map[T, R any](l *List[T], f func(T) R) *List[R].
func (l *List[T]) Map[R any](f func(T) R) *List[R] {
	out := &List[R]{items: make([]R, 0, len(l.items))}
	for _, v := range l.items {
		out.Push(f(v))
	}
	return out
}

func main() {
	var nums List[int]
	nums.Push(7)
	nums.Push(42)
	strs := nums.Map(strconv.Itoa)
	fmt.Printf("%q\n", strs.items)
}
```

Output:

```text
["7" "42"]
```

Limits: interface methods cannot have type parameters, and a generic method never satisfies an interface method. If your module's `go.mod` says `go 1.26` or lower, you cannot use this yet.

### 6.9 What is a breaking change?

The **Go 1 compatibility** idea applied to your package: code that compiled against v1.2.0 must compile, and behave as documented, against v1.3.0. These changes break callers:

| Change | Breaks because |
| --- | --- |
| Remove or rename an exported identifier | callers' references fail |
| Change a function signature (add, remove or reorder parameters, change types, add a result) | calls fail; function **values** of the old type fail too |
| Add a method to an **interface** | other types that implemented it no longer do |
| Remove a method from a type | calls and interface satisfaction fail |
| Change a value receiver to a pointer receiver | values of `T` no longer have the method in their method set |
| Add a field to a struct that callers create **without** field names | `T{1, 2}` no longer compiles |
| Add a non-comparable field (slice, map, func) to a comparable struct | `==` and map keys on the struct stop compiling |
| Change a constant's value or type | callers may rely on it; `iota` reorders silently |
| Change behaviour described in the docs | callers' logic breaks without a compile error |
| Make a type stop being safe for concurrent use | data races |

Changes that are **safe** (minor version):

| Change | Note |
| --- | --- |
| Add a new package, function, type, method, constant, variable | the main way to grow |
| Add a field to a struct | safe if callers use field names (tell them to) |
| Add a method to a concrete type | safe, except a caller's embedding can now see an ambiguous selector (rare) |
| Add a variadic parameter to a function | **not** safe for function values (`var f func(int) = pkg.F` fails), safe for calls |
| Relax a constraint (accept more inputs) | fine if no documented error depended on rejecting them |
| Add an optional interface checked with a type assertion | the `io.WriterTo` pattern ([6.10](#610-growing-without-breaking)) |

Demonstration of the comparable-struct trap:

<!-- compile-error -->
```go
package main

type Key struct {
	Name string
	Tags []string // v1.1.0 added this field: Key is no longer comparable
}

func main() {
	seen := map[Key]bool{} // worked in v1.0.0
	_ = seen
}
```

Output:

```text
invalid map key type Key
```

Protect yourself: if a struct must stay comparable, document it; if it must **not** be compared, add a zero-size non-comparable field: `_ [0]func()`.

### 6.10 Growing without breaking

Patterns for adding features while staying compatible:

1. **New function next to the old one**: `http.NewRequest` → `http.NewRequestWithContext`; `strings.Split` stays, `strings.SplitSeq` (Go 1.24) is added.
2. **Options struct or variadic options** from day one, so new settings are new fields or new `WithX` functions.
3. **Optional interfaces**: keep the main interface small, and check for an extra capability at run time:

```go
package main

import (
	"fmt"
	"strings"
)

// Store is the required interface; it never changes.
type Store interface {
	Get(key string) (string, error)
}

// BatchGetter is an optional, faster capability some stores have.
type BatchGetter interface {
	GetMany(keys []string) ([]string, error)
}

func GetAll(s Store, keys []string) ([]string, error) {
	if bg, ok := s.(BatchGetter); ok { // use the fast path if available
		return bg.GetMany(keys)
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		v, err := s.Get(k)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

type slowStore struct{}

func (slowStore) Get(k string) (string, error) { return strings.ToUpper(k), nil }

type fastStore struct{ slowStore }

func (fastStore) GetMany(keys []string) ([]string, error) {
	fmt.Println("(batched)")
	return []string{strings.ToUpper(strings.Join(keys, ","))}, nil
}

func main() {
	fmt.Println(GetAll(slowStore{}, []string{"a", "b"}))
	fmt.Println(GetAll(fastStore{}, []string{"a", "b"}))
}
```

Output:

```text
[A B] <nil>
(batched)
[A,B] <nil>
```

The standard library does this everywhere: `io.Copy` checks for `io.WriterTo` and `io.ReaderFrom`; `http.ResponseWriter` may also be an `http.Flusher`; `http.ResponseController` (Go 1.20) wraps those checks.

4. **Sealed interfaces**: an interface with an unexported method can only be implemented inside your package, so you **can** add methods to it later:

```go
type Shape interface {
	Area() float64
	sealed() // only types in this package can implement Shape
}
```

### 6.11 Deprecating and moving callers forward

The life of an API you want to remove:

1. Add the replacement.
2. Mark the old one `// Deprecated: Use X instead.` (see [5.6](#56-deprecation)). Tools warn every caller.
3. **Go 1.26+**: if the old function is a simple call to the new one, add `//go:fix inline`. Then `go fix` rewrites callers for them:

```go
// Join joins words with a space.
//
// Deprecated: Use JoinWith(words, " ").
//
//go:fix inline
func Join(words []string) string { return JoinWith(words, " ") }

// JoinWith joins words with sep.
func JoinWith(words []string, sep string) string { return strings.Join(words, sep) }
```

A caller running `go fix -diff ./...` sees:

```text
-	fmt.Println(oldapi.Join([]string{"a", "b"}))
+	fmt.Println(oldapi.JoinWith([]string{"a", "b"}, " "))
```

and `go fix ./...` applies it. `//go:fix inline` also works on constants and type aliases, which is how you **move** an API to a new package without breaking anyone: leave an alias (`type Client = newpkg.Client`) with the directive in the old place.

4. Keep the deprecated function for the whole major version. Remove it only in the next **major** version.

### 6.12 Versioning: semantic import versioning

Go modules use **semantic versions** `vMAJOR.MINOR.PATCH`, as git tags:

| Bump | When |
| --- | --- |
| PATCH `v1.4.1` → `v1.4.2` | bug fixes, no API change |
| MINOR `v1.4.2` → `v1.5.0` | new, backwards-compatible features |
| MAJOR `v1.5.0` → `v2.0.0` | any breaking change |
| `v0.x.y` | no compatibility promise; anything may change |
| pre-release `v1.5.0-rc.1` | sorted before `v1.5.0`, not chosen by `@latest` |

The Go-specific rule (the **import compatibility rule**): *if an old package and a new package have the same import path, the new package must be backwards compatible with the old one.* So a **v2+** module has a **different import path**, ending in `/v2`:

```text
module github.com/you/slug/v2      // in go.mod
import "github.com/you/slug/v2"     // in users' code
```

Consequences:

- v1 and v2 can be used **in the same program** (they are different packages). This lets a large codebase migrate gradually.
- Users never get a breaking change from `go get -u`: it updates within the same major version.
- You create v2 either in a `v2/` subfolder (works with very old tools) or by changing the module path on a branch (common). Details, `retract` for bad releases, and Minimal Version Selection are in [02.advanced › 08.modules-in-depth](../../02.advanced/08.modules-in-depth/README.md).

### 6.13 Checking compatibility with tools

Before tagging a release, let a tool compare the APIs:

```bash
# Reports breaking and compatible changes between the last release and your working tree
# and suggests the next version number.
go run golang.org/x/exp/cmd/gorelease@latest -base=v1.4.0
```

`gorelease` prints "Incompatible changes" (needs a major bump) and "Compatible changes" (needs a minor bump), and checks `go.mod` rules like the `/vN` suffix. Its sibling `golang.org/x/exp/cmd/apidiff` compares two exported API snapshots directly, for use in CI.

### 6.14 API design checklist

| Question | |
| --- | --- |
| Can I unexport or move this to `internal/`? | smaller is easier to keep |
| Is the zero value useful, or does the constructor make misuse impossible? | |
| Does every blocking call take a `ctx` first? | |
| Do I return concrete types and accept small interfaces? | |
| Which errors can callers check, and are they documented? | |
| Who owns slices and maps passed in and out? | |
| Is concurrency safety documented? | |
| Can I add options later without breaking? | |
| Does every exported identifier have a doc comment and, where useful, an example? | |
| Have I run `gorelease` before tagging? | |

### 6.15 Practice

1. Design a `cache` package API with `Get`, `Set`, TTLs and a size limit. Write only the exported signatures and doc comments. Ask: what can grow later without a breaking change?
2. Take a function with 6 parameters in your code and convert it to a config struct and to functional options. Which reads better at the call site?
3. List what breaks if `type Point struct{ X, Y int }` gets a new field `Tags []string`.
4. Deprecate a function in a small module with `//go:fix inline` and run `go fix -diff` in a module that uses it.

---
## 7. Anti-patterns

An **anti-pattern** is a habit that looks reasonable, often because it is normal in another language, but makes Go code harder to read, slower, or buggy. Each item below shows the anti-pattern, why it hurts, and the idiomatic fix. Many are caught by `go vet` or `staticcheck`; the rest you learn to spot in review.

### 7.1 Overview

| # | Anti-pattern | Fix |
| --- | --- | --- |
| 7.2 | Interface pollution: interfaces defined before they are needed, next to the implementation | define small interfaces at the consumer, when needed |
| 7.3 | Java-style getters, setters and constructors for everything | exported fields when there is no invariant |
| 7.4 | Packages `util`, `common`, `models`, `helpers` | package by feature |
| 7.5 | `init()` doing real work, global mutable state | explicit setup in `main`, dependencies passed in |
| 7.6 | Panicking instead of returning errors | return errors |
| 7.7 | Ignoring errors | handle or explicitly discard with a reason |
| 7.8 | Wrapping without context, or with redundant context | add what the caller does not know |
| 7.9 | Logging and returning the same error | handle once |
| 7.10 | Fire-and-forget goroutines | tie every goroutine to a lifetime |
| 7.11 | Context stored in structs, or used for optional parameters | pass `ctx`; use real parameters |
| 7.12 | Returning a typed nil pointer as an `error` | return a literal `nil` |
| 7.13 | Pointer to interface, pointer to slice/map/string "for speed" | pass the value |
| 7.14 | `defer` inside a loop | wrap the body in a function |
| 7.15 | Building strings with `+=` in a loop | `strings.Builder` |
| 7.16 | `time.Sleep` for synchronisation (and in tests) | channels, `WaitGroup`, `synctest` |
| 7.17 | Embedding to "inherit" | composition with named fields; embed only to promote an intended API |
| 7.18 | `map[string]any` instead of structs | define a type |
| 7.19 | Boolean parameters | named options or separate functions |
| 7.20 | Deep nesting and `else` after `return` | early returns |
| 7.21 | Premature abstraction (generics, reflection, channels "just in case") | the simplest thing that works |
| 7.22 | Mutating a slice you were given; appending to a shared slice | copy, or document ownership |
| 7.23 | Using `==` on errors and strings for error checks | `errors.Is`, `errors.As` |
| 7.24 | Copying values containing locks | pointers |

### 7.2 Interface pollution

```go
// Anti-pattern: package user exports an interface for its only implementation,
// "so it can be mocked".
package user

type UserService interface {
	Create(ctx context.Context, u User) error
	Get(ctx context.Context, id int) (User, error)
	Update(ctx context.Context, u User) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context) ([]User, error)
	// ... 10 more
}

type userServiceImpl struct{ db *sql.DB }

func NewUserService(db *sql.DB) UserService { return &userServiceImpl{db: db} }
```

Problems: callers see only the interface (docs on the implementation are hidden); every new method changes the interface and breaks every mock; `Impl` naming; tests of consumers need to fake all 15 methods.

```go
// Idiomatic: return the concrete type.
package user

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

// The consumer declares only what it uses.
package billing

type userGetter interface {
	Get(ctx context.Context, id int) (user.User, error)
}
```

### 7.3 Getters and setters for everything

```go
// Anti-pattern
type Config struct {
	host string
	port int
}

func (c *Config) GetHost() string     { return c.host }
func (c *Config) SetHost(h string)    { c.host = h }
func (c *Config) GetPort() int        { return c.port }
func (c *Config) SetPort(p int)       { c.port = p }

// Idiomatic: plain data has exported fields.
type Config struct {
	Host string
	Port int
}
```

Use methods only when there is something to protect: an invariant (`balance` never negative), a lock, lazy computation, or a value derived from other fields.

### 7.4 Grab-bag packages

`utils.FormatDate`, `common.Contains`, `helpers.Retry`, `models.User`: see [2.4](#24-package-names) and [4.8](#48-package-by-feature-not-by-layer). The fix is always the same: name the package after what it **provides** (`retry.Do`, `timefmt.Date`), or move the function to its only user, or use the standard library (`slices.Contains`).

### 7.5 `init()` and global state

```go
// Anti-pattern
var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err) // tests of this package die if the env var is missing
	}
}

func GetUser(id int) (User, error) { /* uses the global db */ }
```

Problems: runs on **import** (even in tests and tools that only need one helper), order between packages is hard to see, cannot be configured or retried, errors can only crash, tests cannot use a different database, hidden dependency in every function.

```go
// Idiomatic: explicit construction in main, dependencies as fields.
type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) User(ctx context.Context, id int) (User, error) { /* uses s.db */ }

// main.go
func run(ctx context.Context) error {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()
	store := NewStore(db)
	// ...
}
```

`init` is fine for **cheap, infallible** setup: registering a driver or codec (`sql.Register`, `image.RegisterFormat`), computing a lookup table. Package-level variables are fine for **constant-like** values: `var ErrX = errors.New(...)`, `var re = regexp.MustCompile(...)`.

### 7.6 Panicking instead of returning errors

```go
// Anti-pattern: crashes the server on a bad request.
func ParsePort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// Idiomatic
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d out of range 1-65535", n)
	}
	return n, nil
}
```

If you need a panicking variant for constants, add a `MustParsePort` **next to** the error-returning one.

### 7.7 Ignoring errors

```go
json.Unmarshal(data, &cfg)       // anti-pattern: cfg silently stays zero on bad input
resp, _ := http.Get(url)         // anti-pattern: resp is nil on error → panic on resp.Body
f.Write(buf)                     // anti-pattern: short writes and disk-full go unnoticed
```

`errcheck` (part of `golangci-lint`) finds these. When ignoring is right, write `_ =` and a comment, so the next reader knows it was a decision.

### 7.8 Bad wrapping

```go
// Anti-pattern 1: no context. The top-level log says only "file does not exist".
if err != nil {
	return err
}

// Anti-pattern 2: redundant context. "failed to" and "error" add nothing,
// and the callee's own context is repeated.
if err != nil {
	return fmt.Errorf("error: failed to open file: %w", err)
}
// → "error: failed to open file: open /etc/app.yaml: no such file or directory"

// Idiomatic: say what THIS function was doing, with the values the callee did not know.
if err != nil {
	return fmt.Errorf("load config for tenant %d: %w", tenantID, err)
}
// → "load config for tenant 7: open /etc/app.yaml: no such file or directory"
```

`os.Open` already includes the path in its error, so do not add it again. Read the callee's error once to know what it contains.

### 7.9 Logging and returning the same error

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
)

var logger = log.New(os.Stdout, "", 0)

func readRow() error { return errors.New("connection reset") }

// Anti-pattern: every layer logs AND returns, so one failure prints three times.
func loadBad() error {
	if err := readRow(); err != nil {
		logger.Println("loadBad: read row failed:", err)
		return err
	}
	return nil
}

func handleBad() error {
	if err := loadBad(); err != nil {
		logger.Println("handleBad: load failed:", err)
		return err
	}
	return nil
}

// Idiomatic: lower layers add context and return; the top decides and logs once.
func load() error {
	if err := readRow(); err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	return nil
}

func handle() error {
	if err := load(); err != nil {
		return fmt.Errorf("handle /users/7: %w", err)
	}
	return nil
}

func main() {
	if err := handleBad(); err != nil {
		logger.Println("main:", err)
	}
	fmt.Println("---")
	if err := handle(); err != nil {
		logger.Println("main:", err)
	}
}
```

Output:

```text
loadBad: read row failed: connection reset
handleBad: load failed: connection reset
main: connection reset
---
main: handle /users/7: load user: connection reset
```

One line with the full story, instead of three lines with the story scattered (and possibly interleaved with other requests' logs).

### 7.10 Fire-and-forget goroutines

```go
// Anti-pattern: who waits? what if it panics? what if the server shuts down?
func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	// ...
	go s.sendWelcomeEmail(user) // may be killed mid-send on shutdown; a panic crashes the process
	w.WriteHeader(http.StatusCreated)
}
```

Fixes, from simplest:

- Do it **synchronously** if it is fast enough.
- Hand it to a **worker** with a lifetime: a queue consumed by goroutines started in `main` and stopped on shutdown (`errgroup` + context).
- At minimum, track goroutines with a `sync.WaitGroup` that `Shutdown` waits on, and recover panics inside them.

See [02.advanced › 06.concurrency-patterns › 7. Graceful shutdown](../../02.advanced/06.concurrency-patterns/README.md).

### 7.11 Context misuse

```go
// Anti-pattern 1: context in a struct (whose request? when does it end?)
type Worker struct {
	ctx context.Context
}

// Anti-pattern 2: context.Value as a hidden parameter
func Handle(ctx context.Context) {
	db := ctx.Value("db").(*sql.DB)        // hidden dependency, runtime panic if missing
	limit := ctx.Value("limit").(int)      // an ordinary parameter in disguise
}

// Anti-pattern 3: string keys collide between packages
ctx = context.WithValue(ctx, "user", u)
```

Idiomatic: pass `ctx` as the first parameter, pass dependencies as struct fields and options as parameters, and use an **unexported key type** for the few values that are truly request-scoped:

```go
package main

import (
	"context"
	"fmt"
)

type ctxKey int

const requestIDKey ctxKey = 0

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

func main() {
	ctx := WithRequestID(context.Background(), "req-42")
	id, ok := RequestID(ctx)
	fmt.Println(id, ok)
	_, ok = RequestID(context.Background())
	fmt.Println(ok)
}
```

Output:

```text
req-42 true
false
```

### 7.12 Typed nil pointer returned as an `error`

The most famous Go trap: an interface holding a nil **pointer** is not a nil **interface**.

```go
package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

// Anti-pattern: the result type is error, but a *MyErr(nil) is returned.
func validateBad(ok bool) error {
	var e *MyErr
	if !ok {
		e = &MyErr{}
	}
	return e // when ok is true, this is (type=*MyErr, value=nil): NOT nil
}

// Idiomatic: return the literal nil.
func validate(ok bool) error {
	if !ok {
		return &MyErr{}
	}
	return nil
}

func main() {
	fmt.Println(validateBad(true) == nil) // surprise
	fmt.Println(validate(true) == nil)
}
```

Output:

```text
false
true
```

Never declare a variable of a concrete error type and return it as `error`. Details in [02.advanced › 04.interfaces-in-depth](../../02.advanced/04.interfaces-in-depth/README.md).

### 7.13 Unnecessary pointers

```go
func Process(s *[]int)            // anti-pattern: slices are already references to their array
func Greet(name *string)          // anti-pattern: strings are 16-byte headers, cheap to copy
func Save(r *io.Reader)           // anti-pattern: a pointer to an interface is almost never right
func Area(p *Point) float64       // usually unnecessary for a small struct that is only read
```

Pointers make values escape to the heap (more garbage collection), add `nil` cases, and allow mutation the caller may not expect. Use them when you need mutation, sharing, `nil`-means-absent, or the struct is large or not copyable ([3.19](#319-pass-values)).

### 7.14 `defer` inside a loop

```go
// Anti-pattern: all files stay open until the function returns → "too many open files".
func sizes(paths []string) error {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close() // runs at the END of sizes, not at the end of the iteration
		// ...
	}
	return nil
}

// Idiomatic: one function per iteration, so defer runs each time.
func sizes(paths []string) error {
	for _, p := range paths {
		if err := sizeOf(p); err != nil {
			return err
		}
	}
	return nil
}

func sizeOf(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	// ...
	return nil
}
```

### 7.15 String concatenation in a loop

```go
package main

import (
	"fmt"
	"strings"
	"testing"
)

func concat(n int) string {
	s := ""
	for range n {
		s += "x" // copies the whole string each time: O(n²)
	}
	return s
}

func builder(n int) string {
	var b strings.Builder
	b.Grow(n) // optional: one allocation
	for range n {
		b.WriteByte('x')
	}
	return b.String()
}

func main() {
	a := testing.AllocsPerRun(10, func() { concat(1000) })
	b := testing.AllocsPerRun(10, func() { builder(1000) })
	fmt.Println("allocations += :", a)
	fmt.Println("allocations Builder:", b)
}
```

Output:

```text
allocations += : 999
allocations Builder: 1
```

For a known list, `strings.Join(parts, sep)` is simplest. A few `+` in one expression (`a + "/" + b`) are fine: the compiler does them in one allocation.

### 7.16 `time.Sleep` for synchronisation

```go
// Anti-pattern: "wait long enough" for a goroutine. Too short → flaky; too long → slow.
go worker()
time.Sleep(100 * time.Millisecond)
check()
```

Wait for the **event**, not for time: `sync.WaitGroup`, a `done` channel, `errgroup.Wait`, a condition with `select` and a timeout. In tests of time-based code, use `testing/synctest` (Go 1.25+), which runs goroutines in a bubble with a fake clock so `time.Sleep(time.Hour)` returns instantly and deterministically. See [02.advanced › 07.advanced-testing](../../02.advanced/07.advanced-testing/README.md).

### 7.17 Embedding to "inherit"

Embedding **promotes** every exported method of the embedded type into your type's API, including the ones you did not want to expose:

```go
package main

import (
	"fmt"
	"sync"
)

// Anti-pattern: Lock and Unlock become part of Cache's public API,
// so any caller can lock your cache and deadlock it.
type CacheBad struct {
	sync.Mutex
	data map[string]string
}

// Idiomatic: a named, unexported field.
type Cache struct {
	mu   sync.Mutex
	data map[string]string
}

func (c *Cache) Get(k string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data[k]
}

func main() {
	var bad CacheBad
	bad.Lock() // compiles: the outside world can do this
	bad.Unlock()
	fmt.Println("CacheBad exposes Lock/Unlock")

	c := Cache{data: map[string]string{"a": "1"}}
	fmt.Println(c.Get("a"))
}
```

Output:

```text
CacheBad exposes Lock/Unlock
1
```

Embed only when you **want** the embedded type's methods to be part of your type (for example, wrapping an `http.ResponseWriter` to override one method).

### 7.18 `map[string]any` instead of structs

```go
// Anti-pattern
user := map[string]any{"name": "ana", "age": 31}
age := user["age"].(int) + 1      // runtime panic if it was a float64 (from JSON it is!)
fmt.Println(user["nmae"])         // typo: prints <nil>, no compile error

// Idiomatic
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}
```

`map[string]any` is fine for genuinely free-form data (arbitrary JSON you pass through, template data built at run time), not for data whose shape you know.

### 7.19 Boolean parameters

```go
// Anti-pattern: what do true and false mean here?
s.Send(msg, true, false)

// Idiomatic options:
s.Send(msg, SendOptions{Urgent: true})
s.SendUrgent(msg)
s.Send(msg, PriorityHigh)
```

### 7.20 Deep nesting and `else` after `return`

```go
// Anti-pattern
func process(u *User) error {
	if u != nil {
		if u.Active {
			if u.Email != "" {
				return send(u)
			} else {
				return errNoEmail
			}
		} else {
			return errInactive
		}
	} else {
		return errNilUser
	}
}

// Idiomatic: guard clauses, the happy path last and unindented.
func process(u *User) error {
	if u == nil {
		return errNilUser
	}
	if !u.Active {
		return errInactive
	}
	if u.Email == "" {
		return errNoEmail
	}
	return send(u)
}
```

`staticcheck` and `revive` report `if ... { return } else { ... }` (the `else` is unnecessary).

### 7.21 Premature abstraction

Signs: a generic `Repository[T]` with one `T`; a `Strategy` interface with one strategy; a pipeline of channels for work that a `for` loop does in microseconds; reflection to avoid writing three similar functions; a plugin system with no plugins.

The Go way: write the **concrete** code first. When the second or third real use appears, you know what the abstraction must look like. "A little copying is better than a little dependency" applies inside your own code too.

### 7.22 Surprising slice sharing

```go
package main

import "fmt"

// Anti-pattern: sorts (mutates) the caller's slice as a side effect.
func medianBad(xs []int) int {
	for i := range xs { // simple sort for the demo
		for j := i + 1; j < len(xs); j++ {
			if xs[j] < xs[i] {
				xs[i], xs[j] = xs[j], xs[i]
			}
		}
	}
	return xs[len(xs)/2]
}

func main() {
	data := []int{9, 1, 5}
	fmt.Println(medianBad(data), data) // data was reordered!

	// Another trap: append may write into a shared backing array.
	base := make([]int, 3, 10)
	a := append(base, 1)
	b := append(base, 2) // overwrites a[3]: same backing array
	fmt.Println(a[3], b[3])
}
```

Output:

```text
5 [1 5 9]
2 2
```

Fixes: copy before mutating (`slices.Clone`, then `slices.Sort`), or document "sorts xs in place"; use a full slice expression `base[:len(base):len(base)]` to force `append` to copy.

### 7.23 Comparing errors with `==` or by text

```go
if err == io.EOF                       // misses fmt.Errorf("read header: %w", io.EOF)
if err.Error() == "not found"          // breaks when the message changes
if strings.Contains(err.Error(), "timeout")

// Idiomatic
if errors.Is(err, io.EOF)
if errors.Is(err, ErrNotFound)
if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() // Go 1.26+
```

`err == io.EOF` is still correct when calling an `io.Reader`'s `Read` directly, because the `io.Reader` contract says `Read` returns `io.EOF` itself, unwrapped.

### 7.24 Copying locks

Covered in [3.4](#34-copying-values-that-must-not-be-copied). `go vet` catches most cases; a range loop over a slice of structs containing a mutex (`for _, c := range counters`) is a common hidden copy.

### 7.25 How to find anti-patterns in a codebase

| Tool | Finds |
| --- | --- |
| `go vet` | copied locks, printf mistakes, unreachable code, lost cancel funcs, bad struct tags |
| `staticcheck` | deprecated APIs, unnecessary `else`, `errors.New(fmt.Sprintf(...))`, wrong error string style, unused code |
| `golangci-lint` with `errcheck`, `revive`, `gocritic`, `nilerr`, `contextcheck`, `interfacebloat`, `nestif` | ignored errors, naming, nesting, interface size, context misuse |
| `go fix` (Go 1.26+) | old idioms with a modern replacement |
| `go test -race` | data races |
| `goroutineleak` profile (Go 1.27+), `goleak` | leaked goroutines |
| Code review | everything else in this section |

### 7.26 Practice

1. Find one example of each of 7.5, 7.9, 7.12 and 7.14 in a project you know (or write one), then fix it.
2. Run `golangci-lint run --enable errcheck,revive,gocritic,nestif` on a project and classify each finding by the sections above.
3. Write a test that proves `medianBad` mutates its input, then fix the function so the test passes.
4. Explain to a colleague, in three sentences, why `CacheBad` in 7.17 is dangerous.

---

## Summary

- **Proverbs** compress Go's design: share memory by communicating, small interfaces, useful zero values, errors are values, clear is better than clever, don't panic.
- **Naming**: short packages with no `util`; `MixedCaps`; consistent initialisms (`UserID`, `ServeHTTP`); no `Get` prefix; `-er` interfaces; `ErrX` / `XError`; name length grows with scope; avoid stutter.
- **Code review comments**: let `gofmt`, `go vet`, `staticcheck` and `go fix` go first; context first and never in structs; handle errors once with context; line of sight; interfaces at the consumer; synchronous APIs; useful test failures.
- **Project layout**: start with one package; add `cmd/` for binaries and `internal/` for private code; package by feature; `pkg/` is optional and `golang-standards/project-layout` is not a standard.
- **Documentation**: full sentences starting with the name; Go 1.19 syntax (`#` headings, `[links]`, lists, indented code); `Deprecated:`; runnable examples with `// Output:` that `go test` checks.
- **API design**: accept interfaces, return concrete types; config structs or functional options; types that make misuse impossible; errors and ownership are API; grow by adding; v2+ means a new import path; `//go:fix inline` (Go 1.26+) moves callers forward.
- **Anti-patterns**: interface pollution, getters for everything, `init` and globals, panics, ignored or double-logged errors, leaking goroutines, context misuse, typed nil errors, `defer` in loops, `+=` in loops, sleep-based sync, inheritance by embedding, `map[string]any`, boolean flags, deep nesting, premature abstraction.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can explain the reason behind at least ten Go proverbs, not only recite them.
- [ ] You can rename a badly named package and its identifiers without looking at a style guide.
- [ ] You run `go vet`, `staticcheck` and `go fix -diff` before every review, and know what each finding means.
- [ ] You can sketch the layout of a new service and justify every folder.
- [ ] You can write doc comments and examples that render well in `go doc` and pass `go test`.
- [ ] You can list what is and is not a breaking change for a Go module.
- [ ] You can spot the anti-patterns of section 7 in a code review.
- [ ] You have solved the practice questions in each section.

---

[← 08.tooling](../08.tooling/README.md) | [↑ 03.pro](../README.md) | [10.security →](../10.security/README.md)
