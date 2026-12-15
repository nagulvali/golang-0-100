# Memory

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27** on linux/amd64 (and linux/386 where a 32-bit result matters). Sizes are for 64-bit platforms unless a table says otherwise. Compiler messages, addresses and exact capacities can differ between Go versions; the rules stay the same.

## Goal

Know where your values live (stack or heap) and why, what every built-in type looks like in memory, how struct fields are laid out, and what the Go memory model guarantees when several goroutines touch the same memory. After this topic you can read `-gcflags=-m` output, predict allocations, shrink structs, and explain why a program with a data race is wrong even when it "works".

## Contents

- [Quick reference](#quick-reference)
  - [Go version notes for this topic](#go-version-notes-for-this-topic)
- [1. Stack vs heap and escape analysis](#1-stack-vs-heap-and-escape-analysis)
  - [1.1 Two places a value can live](#11-two-places-a-value-can-live)
  - [1.2 What escape analysis is](#12-what-escape-analysis-is)
  - [1.3 Reading `-gcflags=-m`](#13-reading--gcflags-m)
  - [1.4 The rules of thumb: what makes a value escape](#14-the-rules-of-thumb-what-makes-a-value-escape)
  - [1.5 Size limits for the stack](#15-size-limits-for-the-stack)
  - [1.6 Inlining changes escape results](#16-inlining-changes-escape-results)
  - [1.7 Proving it with allocation counts](#17-proving-it-with-allocation-counts)
  - [1.8 Where heap memory comes from: the allocator in one page](#18-where-heap-memory-comes-from-the-allocator-in-one-page)
  - [1.9 Why the heap costs more than the allocation](#19-why-the-heap-costs-more-than-the-allocation)
  - [1.10 Techniques to avoid escapes (when profiling says it matters)](#110-techniques-to-avoid-escapes-when-profiling-says-it-matters)
  - [1.11 Edge cases](#111-edge-cases)
  - [1.12 Common mistakes](#112-common-mistakes)
  - [1.13 Practice](#113-practice)
- [2. Memory layout of builtins](#2-memory-layout-of-builtins)
  - [2.1 Sizes and alignments of every built-in type](#21-sizes-and-alignments-of-every-built-in-type)
  - [2.2 Strings: a pointer and a length](#22-strings-a-pointer-and-a-length)
  - [2.3 Slices: pointer, length, capacity](#23-slices-pointer-length-capacity)
  - [2.4 Arrays: values, not references](#24-arrays-values-not-references)
  - [2.5 Maps: a pointer to a runtime structure](#25-maps-a-pointer-to-a-runtime-structure)
  - [2.6 Channels: a pointer to `hchan`](#26-channels-a-pointer-to-hchan)
  - [2.7 Interfaces: two words, type and data](#27-interfaces-two-words-type-and-data)
  - [2.8 Functions and closures](#28-functions-and-closures)
  - [2.9 Pointers, `uintptr` and `unsafe.Pointer`](#29-pointers-uintptr-and-unsafepointer)
  - [2.10 Zero-size values](#210-zero-size-values)
  - [2.11 Summary table](#211-summary-table)
  - [2.12 Common mistakes](#212-common-mistakes)
  - [2.13 Practice](#213-practice)
- [3. Struct padding and alignment](#3-struct-padding-and-alignment)
  - [3.1 Why alignment exists](#31-why-alignment-exists)
  - [3.2 Seeing the padding](#32-seeing-the-padding)
  - [3.3 The simple rule: sort by alignment, largest first](#33-the-simple-rule-sort-by-alignment-largest-first)
  - [3.4 Tools that find padding](#34-tools-that-find-padding)
  - [3.5 Zero-size fields: free, except at the end](#35-zero-size-fields-free-except-at-the-end)
  - [3.6 Embedded fields, arrays and nested structs](#36-embedded-fields-arrays-and-nested-structs)
  - [3.7 64-bit atomics and alignment on 32-bit platforms](#37-64-bit-atomics-and-alignment-on-32-bit-platforms)
  - [3.8 False sharing and cache lines](#38-false-sharing-and-cache-lines)
  - [3.9 `structs.HostLayout` (Go 1.23+)](#39-structshostlayout-go-123)
  - [3.10 Edge cases](#310-edge-cases)
  - [3.11 Common mistakes](#311-common-mistakes)
  - [3.12 Practice](#312-practice)
- [4. The memory model](#4-the-memory-model)
  - [4.1 What a memory model is for](#41-what-a-memory-model-is-for)
  - [4.2 Data races](#42-data-races)
  - [4.3 Happens-before](#43-happens-before)
  - [4.4 The synchronisation rules](#44-the-synchronisation-rules)
  - [4.5 Correct patterns](#45-correct-patterns)
  - [4.6 Broken patterns](#46-broken-patterns)
  - [4.7 Atomics are sequentially consistent](#47-atomics-are-sequentially-consistent)
  - [4.8 What the compiler may and may not do](#48-what-the-compiler-may-and-may-not-do)
  - [4.9 The race detector](#49-the-race-detector)
  - [4.10 Edge cases](#410-edge-cases)
  - [4.11 Common mistakes](#411-common-mistakes)
  - [4.12 Practice](#412-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Run or write | Since |
| --- | --- | --- |
| See what escapes to the heap | `go build -gcflags=-m .` | |
| See *why* it escapes | `go build -gcflags=-m=2 .` | |
| Count allocations of a piece of code | `testing.AllocsPerRun(100, f)` | |
| Count allocations in a benchmark | `go test -bench . -benchmem`, or `b.ReportAllocs()` | |
| Size, alignment, field offset of a type | `unsafe.Sizeof(x)`, `unsafe.Alignof(x)`, `unsafe.Offsetof(s.f)` | |
| Pointer to a string's or slice's bytes | `unsafe.StringData(s)`, `unsafe.SliceData(b)` | 1.20 |
| Copy a substring so it does not pin the big string | `strings.Clone(s)` | 1.20 |
| Find structs that waste space on padding | `fieldalignment ./...` (from `golang.org/x/tools`) | |
| Guarantee 8-byte alignment of a 64-bit counter | `atomic.Int64` / `atomic.Uint64` | 1.19 |
| Find data races | `go test -race ./...`, `go run -race .` | |
| Publish data to other goroutines safely | channel, `sync.Mutex`, `sync.Once`, `sync.WaitGroup`, `atomic` | |

### Go version notes for this topic

| Version | What changed for memory |
| --- | --- |
| 1.4 | Contiguous (copying) goroutine stacks; the runtime is written in Go. |
| 1.13 | Escape analysis rewritten: more precise, fewer needless heap allocations. |
| 1.17 | Register-based calling convention (amd64): fewer arguments spilled to the stack. |
| 1.19 | The memory model was rewritten and made formal (DRF-SC, atomics are sequentially consistent). Typed atomics `atomic.Int64` etc. with guaranteed alignment. |
| 1.20 | `unsafe.String`, `unsafe.StringData`, `unsafe.SliceData`. `strings.Clone`, `bytes.Clone`. |
| 1.21 | `clear` built-in. |
| 1.22 | Per-iteration loop variables: a loop variable captured by a closure no longer always escapes to one shared heap variable. |
| 1.23 | `structs.HostLayout` marker. |
| 1.24 | Maps are Swiss tables. `weak` pointers, `runtime.AddCleanup`. |
| 1.25 | Slices whose size is not a constant can live on the stack (a 32-byte buffer); more `append` results stay on the stack. |
| 1.26 | Even more slice backing stores on the stack. Heap base address randomised on 64-bit. |
| 1.27 | Size-specialised `malloc` makes small allocations (< 80 bytes) up to 30% cheaper. Struct literal keys may be field selectors. |

---

## 1. Stack vs heap and escape analysis

### 1.1 Two places a value can live

Every variable in a running Go program lives in one of two places:

| | Stack | Heap |
| --- | --- | --- |
| Belongs to | One goroutine; each function call gets a **frame** on it | The whole program, shared by all goroutines |
| Allocation | Moving a pointer (free) | A call into the runtime allocator (`runtime.mallocgc`): tens of nanoseconds |
| Freeing | Automatic when the function returns (free) | By the **garbage collector**, later |
| GC cost | None (but stacks are scanned for pointers) | Every live heap object is found and marked by the GC; more heap = more GC work |
| Cache behaviour | Excellent: the top of the stack is hot in the CPU cache | Objects can be anywhere |
| Size | Starts at 2 KiB per goroutine, grows and shrinks automatically | As large as the machine allows |

The key point: **in Go you never choose**. You write `x := T{}` or `p := &T{}` or `new(T)` and the **compiler** decides where it lives. Unlike C, taking the address of a local variable and returning it is completely safe:

```go
func newCounter() *int {
	n := 0
	return &n // fine in Go: n is moved to the heap
}
```

The compiler's job is to put as much as possible on the stack, but **never** leave a value on the stack if it might be used after its function returns. The analysis that decides this is called **escape analysis**.

### 1.2 What escape analysis is

The compiler looks at every value whose address is taken (explicitly with `&`, or implicitly by slices, maps, closures, interfaces, method calls) and follows where that address flows:

- If the address can **outlive the function** (returned, stored in a global, stored in another heap object, sent on a channel, captured by a goroutine...), the value **escapes**: it is allocated on the heap.
- If the compiler can **prove** the address never leaves the function's lifetime, the value stays on the stack.

The analysis is **static** (at compile time, no run-time information) and **conservative**: when in doubt, it chooses the heap. A heap allocation that was not strictly needed is slower but always correct; a wrong stack allocation would be a crash.

Two invariants the compiler must keep:

1. A pointer to a stack object is never stored on the heap.
2. A pointer to a stack object never outlives that object.

(Goroutine stacks can **move** when they grow, see [04.scheduler](../04.scheduler/README.md#3-goroutine-stacks). The runtime fixes up every pointer into the stack when it moves, which is only possible because of these invariants: no heap object ever points into a stack.)

### 1.3 Reading `-gcflags=-m`

Build with `-gcflags=-m` and the compiler tells you its decisions. Adding `-l` disables inlining, which makes the output easier to read for small examples (inlining changes escape results, see 1.6).

```go
package main

import "fmt"

type point struct{ x, y int }

func byValue() point            { p := point{1, 2}; return p }
func byPointer() *point         { p := point{1, 2}; return &p }
func localOnly() int            { p := &point{1, 2}; return p.x + p.y }
func constMake() int            { s := make([]int, 8); return len(s) }
func bigMake() int              { s := make([]int, 100_000); return len(s) }
func varMake(n int) int         { s := make([]byte, n); return len(s) }
func returnSlice() []int        { s := make([]int, 8); return s }
func closure() func() int       { x := 0; return func() int { x++; return x } }
func toInterface(n int) any     { return n }
func store(p *point)            { global = p }
func readOnly(p *point) int     { return p.x }
func mapLocal() int             { m := map[int]int{1: 1}; return len(m) }
func concat(a, b string) string { return a + b }
func byteConv(s string) int     { b := []byte(s); return len(b) }

var global *point

func main() {
	fmt.Println(byValue(), byPointer(), localOnly(), constMake(), bigMake(), varMake(10),
		len(returnSlice()), closure()(), toInterface(3), mapLocal(), concat("a", "b"), byteConv("xy"))
	store(&point{})
	q := point{3, 4}
	fmt.Println(readOnly(&q))
}
```

```bash
go build -gcflags='-m -l' .   # the lines about main itself (line 24 onwards) are left out below
```

```text
./main.go:8:35: moved to heap: p
./main.go:9:40: &point{...} does not escape
./main.go:10:44: make([]int, 8) does not escape
./main.go:11:44: make([]int, 100000) escapes to heap
./main.go:12:44: make([]byte, n) does not escape
./main.go:13:44: make([]int, 8) escapes to heap
./main.go:14:35: moved to heap: x
./main.go:14:50: func literal escapes to heap
./main.go:15:42: n escapes to heap
./main.go:16:12: leaking param: p
./main.go:17:15: p does not escape
./main.go:18:51: map[int]int{...} does not escape
./main.go:19:13: a does not escape
./main.go:19:16: b does not escape
./main.go:19:44: a + b escapes to heap
./main.go:20:15: s does not escape
./main.go:20:47: ([]byte)(s) does not escape
./main.go:20:47: zero-copy string->[]byte conversion
```

How to read the messages:

| Message | Meaning |
| --- | --- |
| `moved to heap: p` | The **variable** `p` itself lives on the heap (its address escapes) |
| `X escapes to heap` | The value created by expression `X` (a `make`, `new`, `&T{}`, a conversion to interface, a closure, a string concatenation) is heap-allocated |
| `X does not escape` | It stays on the stack |
| `leaking param: p` | The pointer **passed in** as `p` flows somewhere that outlives the call (here a global). Callers must then heap-allocate what they pass |
| `leaking param content: p` | Something `p` points to escapes, but not `p` itself |
| `leaking param: p to result ~r0 level=0` | `p` is returned: it escapes only if the caller lets the result escape |
| `p does not escape` | The function only reads through `p`: callers may pass stack addresses |
| `zero-copy string->[]byte conversion` | The compiler proved the bytes are never modified, so no copy was made |

And line by line:

- `byValue` returns a **copy** of `p`: nothing escapes. Returning structs by value is often cheaper than returning pointers.
- `byPointer` returns `&p`: `p` must outlive the call, **moved to heap**.
- `localOnly` uses `&point{}` but the pointer stays inside: **stack**, even though you wrote `&`.
- `make([]int, 8)` with a constant size that does not escape: **stack**. With 100,000 ints (800 KB) it is too big for the stack: heap (limits in 1.5).
- `make([]byte, n)` with a **variable** size: since Go 1.25, the compiler gives it a 32-byte stack buffer and only calls the allocator if `n` is larger (see 1.5).
- `returnSlice`: the slice is returned, so its backing array escapes.
- `closure`: the returned function value escapes, and so does the captured variable `x` (it must survive between calls).
- `toInterface(n)`: putting an `int` into an `any` that is returned needs heap storage for the int (small values 0 to 255 and some constants avoid it, see 2.7).
- `store`: `leaking param: p`, because it is saved in a global.
- `readOnly`: `p does not escape`, so `readOnly(&q)` in `main` keeps `q` on the stack.
- A local map that does not escape lives on the stack (its first bucket group too, for small maps).
- `a + b` makes a new string that is returned: heap.

### 1.4 The rules of thumb: what makes a value escape

A value escapes when its address may outlive the stack frame. The common causes:

| Cause | Example | Escapes? |
| --- | --- | --- |
| Returning a pointer to a local | `return &x` | yes |
| Returning a slice/map/chan created locally | `return make([]int, n)` | yes |
| Storing a pointer in a global | `global = &x` | yes |
| Storing a pointer in something that escapes | `obj.field = &x` where `obj` is on the heap | yes |
| Sending a pointer on a channel | `ch <- &x` | yes (the receiver could be anywhere) |
| Capturing a variable in a closure that escapes | `go func() { x++ }()`, `return func() { ... x ... }` | the variable yes |
| Starting a goroutine with arguments | `go f(&x)` | yes |
| Converting to an interface that escapes | `fmt.Println(x)`, `var e error = &MyErr{}` returned | the value yes |
| Calling a method through an interface | `var w io.Writer = &buf; w.Write(p)` | `p` and `buf` usually escape (the compiler cannot see the method), unless the call is devirtualised |
| Calling a function through a function value it cannot see | `fn(&x)` where `fn` is a parameter | yes, `&x` escapes |
| `reflect` | `reflect.ValueOf(&x)` | yes |
| Size not known and larger than 32 bytes | `make([]byte, n)` with big `n` | yes (allocated at run time) |
| Too big for the stack | `make([]byte, 1<<20)` | yes |
| Appending to a slice that escapes | `s = append(s, v)` where `s` is returned | yes |
| Passing a pointer to a function that only reads it | `len(p.name)` inside `f(p *T)` | no |
| Local `&T{}` used only locally | `p := &T{}; p.x = 1` | no |
| Slicing a local array, used locally | `var buf [64]byte; n := copy(buf[:], s)` | no |

### 1.5 Size limits for the stack

Even a non-escaping value goes to the heap if it is too large. The limits in the Go 1.27 compiler (`cmd/compile/internal/ir/cfg.go`):

| Kind of allocation | Max size on the stack |
| --- | --- |
| A declared variable (`var a [N]byte`, `x := T{}`) | **128 KiB** |
| An implicit allocation (`new(T)`, `&T{}`, `make([]T, constant)`) | **64 KiB** |
| `make([]T, n)` with a non-constant `n` | **32 bytes** of stack buffer (since Go 1.25); bigger sizes are heap-allocated at run time |

Checked with the compiler:

```text
./main.go:5:22: make([]byte, 65536) does not escape
./main.go:6:22: make([]byte, 65537) escapes to heap
./main.go:8:17: moved to heap: a            ← var a [128<<10 + 1]byte
./main.go:9:21: new([65536]byte) does not escape
./main.go:10:21: new([65537]byte) escapes to heap
```

The variable-size case is decided **at run time**. The compiler reports "does not escape", but whether the allocator is called depends on `n`:

```go
package main

import (
	"fmt"
	"testing"
)

var sinkN int

//go:noinline
func work(n int) int {
	s := make([]byte, n) // "does not escape", but n is only known at run time
	return len(s)
}

func main() {
	for _, n := range []int{1, 16, 32, 33, 64, 100} {
		allocs := testing.AllocsPerRun(100, func() { sinkN = work(n) })
		fmt.Printf("make([]byte, %3d): %.0f allocs\n", n, allocs)
	}
}
```

Output:

```text
make([]byte,   1): 0 allocs
make([]byte,  16): 0 allocs
make([]byte,  32): 0 allocs
make([]byte,  33): 1 allocs
make([]byte,  64): 1 allocs
make([]byte, 100): 1 allocs
```

Tip: if you know a typical upper bound, give the compiler a constant-size array to use:

```go
var buf [256]byte              // on the stack
b := buf[:0]                   // len 0, cap 256
b = strconv.AppendInt(b, n, 10) // no allocation while it fits
```

### 1.6 Inlining changes escape results

Escape analysis runs **after** inlining. When a function is inlined, its body becomes part of the caller, and values can stay on the caller's stack:

```go
func NewPoint(x, y int) *Point { return &Point{x, y} } // alone: &Point escapes

func main() {
	p := NewPoint(1, 2) // inlined: the Point can live on main's stack
	fmt.Println(p.x)
}
```

With `-gcflags=-m` you see `can inline NewPoint`, `inlining call to NewPoint` and `&Point{...} does not escape` at the call site. With `-l` (no inlining) the same code reports `&Point{...} escapes to heap`. Consequences:

- Small constructors that return pointers are often free when inlined.
- A change that makes a function too big to inline (cost over 80) can suddenly **add allocations** to every caller. Benchmarks catch this; reading code does not.
- Profile-guided optimisation (PGO) inlines hot functions more aggressively and can remove allocations ([07.performance](../07.performance/README.md)).

### 1.7 Proving it with allocation counts

`-m` shows compile-time decisions; `testing.AllocsPerRun` measures real allocations:

```go
package main

import (
	"fmt"
	"testing"
)

type point struct{ x, y int }

var (
	sinkI any
	sinkP *point
	sinkS []byte
	sinkN int
)

func main() {
	n := 10
	cases := []struct {
		name string
		f    func()
	}{
		{"return pointer to local", func() { p := point{1, 2}; sinkP = &p }},
		{"pointer that stays local", func() { p := &point{1, 2}; sinkN = p.x }},
		{"make([]byte, n), n=10", func() { s := make([]byte, n); sinkN = len(s) }},
		{"make([]byte, 64) const", func() { s := make([]byte, 64); sinkN = len(s) }},
		{"int 7 in interface", func() { sinkI = 7 }},
		{"int 1000 in interface", func() { sinkI = n * 100 }},
		{"string to []byte kept", func() { sinkS = []byte("hello") }},
	}
	for _, c := range cases {
		fmt.Printf("%-26s %.0f allocs\n", c.name, testing.AllocsPerRun(1000, c.f))
	}
}
```

Output:

```text
return pointer to local    1 allocs
pointer that stays local   0 allocs
make([]byte, n), n=10      0 allocs
make([]byte, 64) const     0 allocs
int 7 in interface         0 allocs
int 1000 in interface      1 allocs
string to []byte kept      1 allocs
```

`int 7 in interface` does not allocate because the runtime keeps a static table of the values 0 to 255 and points into it; a constant also needs no allocation (it is stored in read-only data). A computed `1000` needs 8 bytes on the heap.

In tests, prefer a benchmark with `-benchmem`:

```go
func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		parse(input)
	}
}
```

```bash
go test -bench=Parse -benchmem
# BenchmarkParse-8   5000000   231 ns/op   48 B/op   2 allocs/op
```

### 1.8 Where heap memory comes from: the allocator in one page

When something escapes, the compiled code calls `runtime.mallocgc` (since Go 1.27, often a version specialised for one size). The allocator is built for speed with many goroutines:

```text
            per P (no lock)            shared, per size class (lock)       whole heap (lock)
goroutine ─► mcache ──── empty? ────► mcentral ──── empty? ────────────► mheap ──► OS (mmap)
             one span per size class   lists of spans with free slots      pages, 8 KiB each
```

| Term | Meaning |
| --- | --- |
| **page** | 8 KiB, the unit the heap manages |
| **span** (`mspan`) | A run of one or more pages holding objects of **one size class** |
| **size class** | One of about 68 fixed object sizes: 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, ... up to 32 KiB. Every small allocation is **rounded up** to the next class |
| **mcache** | A per-P cache with one span per size class: allocation is a bump of a bitmap index, no lock |
| **mcentral** | Per size class: hands spans to mcaches |
| **mheap** | Owns all pages; gets memory from the OS |
| **tiny allocator** | Objects **under 16 bytes without pointers** (small strings, `int64` boxed in interfaces) are packed together into one 16-byte block |
| **large object** | Over 32 KiB: gets its own span of whole pages directly from mheap |
| **noscan** | Spans for pointer-free objects: the GC never has to look inside them |

Size-class rounding is visible with `append`, which rounds the capacity up to the size of the memory block it actually got:

```go
package main

import "fmt"

var sink []byte

func main() {
	for _, n := range []int{1, 9, 17, 25, 33, 100, 1000, 5000, 33000} {
		sink = append([]byte(nil), make([]byte, n)...)
		fmt.Printf("asked for %5d bytes, got a block of %5d\n", n, cap(sink))
	}
}
```

Output:

```text
asked for     1 bytes, got a block of     8
asked for     9 bytes, got a block of    16
asked for    17 bytes, got a block of    24
asked for    25 bytes, got a block of    32
asked for    33 bytes, got a block of    48
asked for   100 bytes, got a block of   112
asked for  1000 bytes, got a block of  1024
asked for  5000 bytes, got a block of  5376
asked for 33000 bytes, got a block of 40960
```

So a 33-byte object costs 48 bytes, and a 33,000-byte object (large, page-rounded) costs 40,960. This matters when you design structs that are allocated millions of times: shaving 1 byte off a 49-byte struct saves nothing, shaving it to 48 saves 16 bytes each (section 3).

### 1.9 Why the heap costs more than the allocation

A heap allocation costs three times:

1. **Allocating**: a function call, size-class lookup, maybe refilling the mcache, zeroing memory.
2. **The GC must find it**: every live heap object is marked in every GC cycle, and every pointer inside it is followed.
3. **More GC cycles**: the GC runs when the heap has grown by `GOGC` percent since the last cycle ([03.garbage-collector](../03.garbage-collector/README.md#3-gogc-and-gomemlimit)). Allocating faster means collecting more often.

Stack allocation pays none of these. That is why "reduce allocations" is the first rule of Go performance work, and why you should **measure** before optimising: the compiler already keeps most short-lived values on the stack.

### 1.10 Techniques to avoid escapes (when profiling says it matters)

| Technique | Example |
| --- | --- |
| Return values, not pointers, for small structs | `func NewPoint() Point` |
| Let the caller provide the buffer | `func (e *Enc) AppendJSON(dst []byte, v T) []byte`, `strconv.AppendInt`, `io.Reader.Read(p)` |
| Preallocate with a known capacity | `make([]T, 0, n)` |
| Use a fixed-size array as scratch space | `var buf [64]byte; b := buf[:0]` |
| Avoid interfaces in hot paths | A concrete type lets the compiler see the method and keep arguments on the stack |
| Avoid capturing variables in long-lived closures | Pass them as arguments instead |
| Reuse objects | `sync.Pool` for temporary buffers ([02.advanced/05.concurrency](../../02.advanced/05.concurrency/README.md#112-syncpool-reuse-temporary-objects)) |
| Keep constructors small so they inline | Split slow paths into a separate function |
| Use `strings.Builder` / `bytes.Buffer` with `Grow` | One allocation instead of many concatenations |

Do not twist code to remove an allocation that profiling has not shown to matter. Readability is worth more than 20 ns.

### 1.11 Edge cases

- **`fmt.Println(x)` makes `x` escape** (it goes through `...any`), even though the print finishes before the function returns. This is the most common surprise in `-m` output. `log/slog` with typed attributes (`slog.Int`) avoids it.
- **Method values** (`f := obj.Method`) create a closure that usually escapes.
- **Defer and goroutines**: since Go 1.14, most `defer`s are open-coded and free; `go f(x)` always copies arguments into the new goroutine, so pointers in them escape.
- **Slices of slices**: `s[i:j]` never allocates, it makes a new header pointing at the same array (section 2.3).
- **Strings**: `string(b)` usually copies and allocates; the compiler avoids the copy for map lookups `m[string(b)]`, comparisons `string(b) == "x"`, and concatenation operands, and (since 1.22) for `[]byte(s)` when it proves the bytes are not modified (`zero-copy string->[]byte conversion`).
- **Escape analysis is per function and per call site**, but it uses summaries of the called function. If a function is in another package, its summary comes from the export data.
- **Interfaces hide information**: `io.Writer.Write(p)` makes `p` escape because the compiler cannot know what `Write` does with it, unless the concrete type is known (devirtualisation), possibly thanks to PGO.
- **Escaping is not leaking**: a heap object is freed by the GC as soon as it is unreachable. Escape only means "allocated on the heap".
- **`-m` output for generic functions** is shown per instantiated shape.
- **`unsafe` lies to the analysis**: converting a pointer to `uintptr` and back hides it from escape analysis and can produce a dangling pointer. Follow the `unsafe.Pointer` rules ([06.unsafe-cgo-assembly](../06.unsafe-cgo-assembly/README.md)).

### 1.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Returning pointers "for performance" | Small structs are faster to copy than to allocate. Return values unless the type must be shared or is large |
| Assuming `&T{}` always means heap | The compiler decides. Check with `-m` |
| Assuming `new` means heap (like `malloc`) | Same: `new(T)` is just `&T{}` with a zero value |
| Optimising allocations without a profile | Use `-benchmem`, `pprof -alloc_space` first ([07.performance](../07.performance/README.md)) |
| Using `-m` output as proof of zero allocations | Variable-size `make` and inlining depend on the call; confirm with `AllocsPerRun` |
| Converting pointers to `uintptr` to "avoid escapes" | Undefined behaviour: the GC no longer sees the pointer |
| Passing large structs by value everywhere | Copying a 1 KB struct on every call costs more than one allocation; measure |

### 1.13 Practice

1. For each function in section 1.3, predict the `-m` output before running it. Then try with and without `-l`.
2. Write a `func Sum(xs ...int) int` and call it with three arguments. Does the variadic slice escape? Now store `xs` in a global and check again.
3. Write a function that builds a string from 10 integers using `+=`, then with `strings.Builder` and `Grow`. Compare `allocs/op` in a benchmark.
4. Find a `leaking param` in your own code and explain where the parameter goes.
5. Show with `AllocsPerRun` that `fmt.Sprintf("%d", n)` allocates and `strconv.AppendInt(buf[:0], n, 10)` with a stack array does not.
6. Make a function too large to inline (look at `-m=2` for its cost) and show that a pointer it returns now escapes in the caller.

---

## 2. Memory layout of builtins

### 2.1 Sizes and alignments of every built-in type

`unsafe.Sizeof` gives the number of bytes a **value** occupies (only the top level: for a slice it is the header, not the elements). `unsafe.Alignof` gives the address multiple it must start at.

```go
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var (
		b    bool
		i8   int8
		i16  int16
		i32  int32
		i64  int64
		i    int
		f32  float32
		f64  float64
		c64  complex64
		c128 complex128
		s    string
		sl   []int
		arr  [3]int16
		m    map[string]int
		ch   chan int
		fn   func()
		p    *int
		e    any
		er   error
		st   struct{}
		za   [0]int
	)
	rows := []struct {
		name        string
		size, align uintptr
	}{
		{"bool", unsafe.Sizeof(b), unsafe.Alignof(b)},
		{"int8", unsafe.Sizeof(i8), unsafe.Alignof(i8)},
		{"int16", unsafe.Sizeof(i16), unsafe.Alignof(i16)},
		{"int32 / rune", unsafe.Sizeof(i32), unsafe.Alignof(i32)},
		{"int64", unsafe.Sizeof(i64), unsafe.Alignof(i64)},
		{"int / uintptr", unsafe.Sizeof(i), unsafe.Alignof(i)},
		{"float32", unsafe.Sizeof(f32), unsafe.Alignof(f32)},
		{"float64", unsafe.Sizeof(f64), unsafe.Alignof(f64)},
		{"complex64", unsafe.Sizeof(c64), unsafe.Alignof(c64)},
		{"complex128", unsafe.Sizeof(c128), unsafe.Alignof(c128)},
		{"string", unsafe.Sizeof(s), unsafe.Alignof(s)},
		{"[]int", unsafe.Sizeof(sl), unsafe.Alignof(sl)},
		{"[3]int16", unsafe.Sizeof(arr), unsafe.Alignof(arr)},
		{"map[string]int", unsafe.Sizeof(m), unsafe.Alignof(m)},
		{"chan int", unsafe.Sizeof(ch), unsafe.Alignof(ch)},
		{"func()", unsafe.Sizeof(fn), unsafe.Alignof(fn)},
		{"*int", unsafe.Sizeof(p), unsafe.Alignof(p)},
		{"any", unsafe.Sizeof(e), unsafe.Alignof(e)},
		{"error", unsafe.Sizeof(er), unsafe.Alignof(er)},
		{"struct{}", unsafe.Sizeof(st), unsafe.Alignof(st)},
		{"[0]int", unsafe.Sizeof(za), unsafe.Alignof(za)},
	}
	fmt.Printf("%-15s %4s %5s\n", "type", "size", "align")
	for _, r := range rows {
		fmt.Printf("%-15s %4d %5d\n", r.name, r.size, r.align)
	}
}
```

Output (linux/amd64, and the same program built with `GOARCH=386` in the right-hand columns):

```text
type            size align
bool               1     1
int8               1     1
int16              2     2
int32 / rune       4     4
int64              8     8
int / uintptr      8     8
float32            4     4
float64            8     8
complex64          8     4
complex128        16     8
string            16     8
[]int             24     8
[3]int16           6     2
map[string]int     8     8
chan int           8     8
func()             8     8
*int               8     8
any               16     8
error             16     8
struct{}           0     1
[0]int             0     8
```

| type | 64-bit size / align | 32-bit (386) size / align |
| --- | --- | --- |
| `int`, `uint`, `uintptr`, pointers, map, chan, func | 8 / 8 | 4 / 4 |
| `int64`, `uint64`, `float64` | 8 / 8 | 8 / **4** |
| `complex128` | 16 / 8 | 16 / 4 |
| `string` | 16 / 8 | 8 / 4 |
| slice | 24 / 8 | 12 / 4 |
| interface | 16 / 8 | 8 / 4 |

Notice: on 32-bit platforms a 64-bit integer is only **4-byte aligned**. That matters for atomics (section 3.7).

Rules from the spec ("Size and alignment guarantees"):

- `unsafe.Sizeof(x)` of an array is `len * Sizeof(element)`. Arrays have no padding between elements because element size is always a multiple of its alignment.
- A struct's alignment is the largest alignment of its fields; its size is rounded up to a multiple of that.
- A struct or array with **size zero** may share its address with other zero-size values. Two distinct zero-size variables may or may not have equal addresses: never compare them.
- `unsafe.Sizeof`, `Alignof`, `Offsetof` are **compile-time constants** (except for types whose size depends on a type parameter).

### 2.2 Strings: a pointer and a length

A string value is a **two-word header**:

```text
s := "hello, world"

 s (16 bytes)                       read-only bytes
┌──────────┬────────┐              ┌───┬───┬───┬───┬───┬───┬───┬───┬───┬───┬───┬───┐
│ data ────┼──────────────────────► │ h │ e │ l │ l │ o │ , │   │ w │ o │ r │ l │ d │
├──────────┼────────┤              └───┴───┴───┴───┴───┴───┴───┴───┴───┴───┴───┴───┘
│ len = 12 │                                                  ▲
└──────────┘                                                  │
 sub := s[7:]   ┌──────────┬───────┐                           │
                │ data ────┼───────────────────────────────────┘
                │ len = 5  │
                └──────────┴───────┘
```

- The bytes are **immutable**. That is why strings can be shared freely: slicing a string (`s[7:]`) creates a new header pointing **into the same bytes**, without copying.
- `len(s)` is a field read: O(1). It is the number of **bytes**, not characters.
- There is no terminating zero byte.
- String literals live in the binary's read-only data: no allocation at all.

```go
package main

import (
	"fmt"
	"strings"
	"unsafe"
)

func main() {
	s := "hello, world"
	sub := s[7:] // "world"
	fmt.Println(len(s), len(sub))
	fmt.Println("offset of sub inside s:",
		uintptr(unsafe.Pointer(unsafe.StringData(sub)))-uintptr(unsafe.Pointer(unsafe.StringData(s))))

	c := strings.Clone(sub)
	fmt.Println("clone has its own bytes:", unsafe.StringData(c) != unsafe.StringData(sub))

	b := []byte(s) // conversion copies the bytes
	b[0] = 'J'
	fmt.Println(s, string(b))

	type stringHeader struct { // the real layout, for illustration only
		data unsafe.Pointer
		len  int
	}
	h := (*stringHeader)(unsafe.Pointer(&s))
	fmt.Println("header len:", h.len, "data == StringData:", h.data == unsafe.Pointer(unsafe.StringData(s)))
}
```

Output:

```text
12 5
offset of sub inside s: 7
clone has its own bytes: true
hello, world Jello, world
header len: 12 data == StringData: true
```

**The substring memory trap.** Because a substring shares its parent's bytes, a tiny substring keeps the **whole** parent alive:

```go
func firstWord(page string) string { // page is 5 MB of HTML
	i := strings.IndexByte(page, ' ')
	return page[:i] // keeps all 5 MB reachable as long as the result lives
}
```

If you store the result for a long time (in a cache or map), return `strings.Clone(page[:i])` instead. The same applies to slices of a big `[]byte` (use `bytes.Clone` or `slices.Clone`).

Conversions:

| Conversion | Copies? |
| --- | --- |
| `string(b)` for `[]byte b` | Yes (except when the compiler proves it is temporary: map index, comparison, concatenation operand, `switch string(b)`) |
| `[]byte(s)` | Yes (except when proven not modified: `zero-copy string->[]byte conversion`) |
| `string(r)` for a `rune` | Builds a 1 to 4 byte UTF-8 string |
| `[]rune(s)` | Decodes and allocates 4 bytes per character |
| `unsafe.String(ptr, len)`, `unsafe.StringData(s)` | No copy; **you** must guarantee the bytes never change |

### 2.3 Slices: pointer, length, capacity

A slice is a **three-word header** describing a window into an array:

```text
arr := [6]int{0, 10, 20, 30, 40, 50}
s := arr[1:3]

 s (24 bytes)                     backing array
┌───────────┐                    ┌────┬────┬────┬────┬────┬────┐
│ data ─────┼──────────────┐     │  0 │ 10 │ 20 │ 30 │ 40 │ 50 │
├───────────┤              └────►└────┴────┴────┴────┴────┴────┘
│ len = 2   │                       ▲    ▲         ▲
├───────────┤                       │    └─ s[0]   └─ s[len-1]+... cap reaches the end of arr
│ cap = 5   │                       arr[0]
└───────────┘
```

- `len(s)` and `cap(s)` are field reads.
- Indexing checks `i < len` (a **bounds check**; the compiler removes it when it can prove the index is in range).
- `s[i:j]` creates a new header, **sharing** the same array. Writes through one slice are visible through the other.
- `append` writes in place if `len < cap`; otherwise it allocates a **new** array (via `runtime.growslice`), copies, and returns a header pointing to it. The old slice still points to the old array.
- A **nil slice** has a nil data pointer, len 0, cap 0. An empty slice `[]int{}` has len 0 and a non-nil pointer (often to a shared zero-size address). Both have `len 0`, both work with `append` and `range`; only `== nil` and JSON encoding (`null` vs `[]`) tell them apart.

The aliasing trap:

```go
package main

import "fmt"

func main() {
	a := make([]int, 3, 10) // len 3, cap 10
	b := append(a, 4)       // fits in cap: writes into a's array
	c := append(a, 5)       // also fits: overwrites the same slot!
	fmt.Println(b, c)

	d := a[:3:3]      // full slice expression: cap limited to 3
	e := append(d, 6) // no room: append must copy
	e[0] = 99
	fmt.Println(a[0], e[0])
}
```

Output:

```text
[0 0 0 5] [0 0 0 5]
0 99
```

`b` and `c` share one array, so the second `append` changed `b` too. The **three-index slice** `a[low:high:max]` sets the capacity to `max-low`, forcing the next `append` to copy. Use it when you hand out a slice of your internal buffer.

**How `append` grows** (`runtime.nextslicecap` in Go 1.27): double the capacity until 256 elements, then grow by about 1.25x plus a constant (`newcap += (newcap + 768) / 4`), and finally round up to the allocator's size class. So the exact capacities are an implementation detail:

```text
appending ints one by one to a nil slice that escapes, Go 1.27:
1 2 3 4 8 16 32 64 128 256 512 848 1280 1792 2560
the same program with Go 1.24:
1 2 4 8 16 32 64 128 256 512 848 1280 1792 2560
```

The `3` in Go 1.27 comes from a new 24-byte size class used by size-specialised allocation. And if the slice **does not escape**, Go 1.25+ starts it in a 32-byte stack buffer, so the first capacity you see is 4 (`[]int`) or 32 (`[]byte`). **Never write code that depends on specific capacities.** Only "amortised O(1) append" is guaranteed.

### 2.4 Arrays: values, not references

An array `[N]T` is **N elements in a row**, with nothing else: no header, no pointer.

- Assigning or passing an array **copies all of it**. `[1024]int` is 8 KB copied on every call.
- `len(arr)` is a compile-time constant.
- Arrays of comparable elements are comparable with `==` and can be map keys.
- `[0]T` has size 0, but alignment of `T`.

Use arrays for small fixed-size data (`[16]byte` UUID, `[32]byte` hash, `[4]float64` vector) and as stack scratch space; use slices for everything else.

### 2.5 Maps: a pointer to a runtime structure

A map variable is **a single pointer** (8 bytes) to a runtime `Map` structure. That is why maps behave like references: passing a map to a function lets it modify the caller's map, and the zero value `nil` map can be read but not written.

Since Go 1.24 the implementation is a **Swiss table** (`internal/runtime/maps`):

```text
map value (8 bytes) ──► Map header: count, seed, directory pointer, ...
                              │
                              ▼  directory: the top bits of the hash pick a table
                        ┌──────────┬──────────┬────────┐
                        │ table 0  │ table 1  │  ...   │   each table: up to 1024 slots, grows independently
                        └────┬─────┴──────────┴────────┘
                             ▼
                     groups of 8 slots:
                     ┌──────────────────────────────────────────────┐
                     │ control word: 8 bytes, one per slot           │  empty / deleted / full + 7 bits of hash (H2)
                     ├──────┬──────┬──────┬──────┬───── ... ────────┤
                     │ k0 v0│ k1 v1│ k2 v2│ k3 v3│   (8 key/value)   │
                     └──────┴──────┴──────┴──────┴──────────────────┘
```

How a lookup works:

1. Hash the key with a per-map random seed (so iteration order and collision patterns differ between maps and runs).
2. Use the upper hash bits to pick a table, and the rest (`H1`) to pick a starting group.
3. Compare the 7-bit `H2` against all 8 control bytes **at once** (one 64-bit operation, or SIMD): only matching slots need a real key comparison.
4. If not found and the group has no empty slot, probe the next group.

Facts that follow from the design:

- Tables are kept at most **7/8 full**; then a table is rehashed into a bigger one, or split in two once it reaches 1024 slots. Growth of a huge map no longer copies the whole map at once.
- Small maps (8 entries or fewer) are just one group, with no directory at all.
- **Map values are not addressable**: `&m[k]` is a compile error and `m[k].field = 1` does not compile for struct values, because entries move when the table grows. Store pointers, or read-modify-write: `v := m[k]; v.field = 1; m[k] = v`.
- **Iteration order is randomised** on purpose, and maps are **not safe for concurrent writes**; the runtime detects many concurrent map writes and crashes with `fatal error: concurrent map writes` (which cannot be recovered).
- **Deleting does not shrink a map.** A map that once held a million entries keeps its tables. To free the memory, copy the remaining entries into a new map, or let the old map become unreachable. `clear(m)` removes all entries but also keeps the capacity.
- `len(m)` is O(1).
- Keys with NaN floats: `NaN != NaN`, so each `m[math.NaN()] = 1` adds a new entry you can never look up; `clear` removes them.

### 2.6 Channels: a pointer to `hchan`

A channel value is also a **single pointer**, to a runtime `hchan`:

```text
ch := make(chan int, 4)

ch ──► hchan
       ┌──────────────────────────────────┐
       │ qcount   = 2   (values in buffer) │
       │ dataqsiz = 4   (capacity)         │        circular buffer
       │ buf ─────────────────────────────┼────►  [ _ | 7 | 9 | _ ]
       │ elemsize, elemtype               │              ▲recvx ▲sendx
       │ sendx, recvx   (ring indexes)    │
       │ recvq  ──► waiting receivers (sudog list)
       │ sendq  ──► waiting senders   (sudog list)
       │ closed                           │
       │ lock    (a runtime mutex)        │
       └──────────────────────────────────┘
```

- Every send/receive takes `lock`. Channels are **not lock-free**; for a single counter, an atomic is far cheaper.
- An **unbuffered** channel has no buffer: a sender is parked in `sendq` until a receiver comes, and the value is copied **directly from one goroutine's stack to the other's**.
- A blocked goroutine is represented by a `sudog` on the channel's wait queue; when the channel becomes unreachable together with the goroutines blocked on it, Go 1.27's `goroutineleak` profile can report them.
- `len(ch)` and `cap(ch)` read `qcount` and `dataqsiz` without synchronisation: only a snapshot.

### 2.7 Interfaces: two words, type and data

An interface value is **two words**:

```text
var r io.Reader = f    (f is *os.File)         var e any = 21.5 (float64)

┌───────────┐                                 ┌───────────┐
│ tab ──────┼──► itab {                       │ _type ────┼──► type descriptor of float64
│           │      inter: io.Reader            ├───────────┤
├───────────┤      _type: *os.File             │ data ─────┼──► heap: [ 21.5 ]  (8 bytes)
│ data ─────┼──►   fun[0]: (*File).Read  }     └───────────┘
└───────────┘   the *os.File pointer itself
```

- For an **empty interface** (`any`) the first word points directly to the **type descriptor** (`_type`): size, alignment, hash, equality function, GC pointer map, name.
- For a **non-empty interface** (`io.Reader`, `error`) the first word points to an **itab**: the interface type, the concrete type, and a table of method pointers. Method calls through an interface load the function pointer from the itab and call it (an **indirect call**, which also blocks inlining unless devirtualised). Itabs are created once per (interface, concrete type) pair and cached.
- The **data word** holds a pointer to the value. If the value is itself pointer-shaped (a pointer, a map, a channel, a func, or a struct/array with exactly one pointer-shaped field), the pointer is stored **directly**, with no allocation. Otherwise the value is copied to the heap (or to static read-only memory for constants and small integers 0 to 255, or kept on the stack if the interface does not escape), and the data word points to the copy.

The famous **nil interface trap** follows from the two words:

```go
package main

import (
	"fmt"
	"unsafe"
)

type eface struct { // the layout of any, for illustration only
	typ  unsafe.Pointer
	data unsafe.Pointer
}

type Celsius float64

func show(name string, v any) {
	e := (*eface)(unsafe.Pointer(&v))
	fmt.Printf("%-16s type word set: %-5v data word set: %v\n", name, e.typ != nil, e.data != nil)
}

func main() {
	var p *int
	var err error
	show("nil any", nil)
	show("(*int)(nil)", p)
	show("Celsius(21.5)", Celsius(21.5))
	show("err (nil error)", err)

	x := 42
	var a any = &x
	e := (*eface)(unsafe.Pointer(&a))
	fmt.Println("pointer stored directly in data word:", e.data == unsafe.Pointer(&x))

	var holder any = p
	fmt.Println("any holding a nil *int == nil?", holder == nil)
}
```

Output:

```text
nil any          type word set: false data word set: false
(*int)(nil)      type word set: true  data word set: false
Celsius(21.5)    type word set: true  data word set: true
err (nil error)  type word set: false data word set: false
pointer stored directly in data word: true
any holding a nil *int == nil? false
```

An interface is `nil` only when **both** words are nil. An interface holding a typed nil pointer has its type word set, so it is **not** nil. This is why a function returning `error` must `return nil`, never a nil `*MyError` variable. (Covered in depth in [02.advanced/04.interfaces-in-depth](../../02.advanced/04.interfaces-in-depth/README.md#2-interface-internals-and-the-nil-trap).)

Comparing two interfaces compares the type words, then calls the type's equality function on the data. If the dynamic type is not comparable (a slice, map or func), `==` **panics** at run time: `runtime error: comparing uncomparable type []int`.

### 2.8 Functions and closures

A `func` value is **one pointer** to a **closure object** (a "funcval"): the first word is the code pointer, followed by the captured variables (or pointers to them).

```text
counter := func() func() int { n := 0; return func() int { n++; return n } }()

counter ──► closure object (heap)          n (heap, "moved to heap: n")
            ┌──────────────────────┐        ┌───────┐
            │ code: main.func1.1    │        │ n = 0 │
            │ &n ───────────────────┼──────► └───────┘
            └──────────────────────┘
```

- Variables captured **and modified** (or too large) are captured **by reference**: the closure stores a pointer, and the variable moves to the heap if the closure escapes. Small variables that are never modified after capture are copied into the closure by value.
- A top-level function used as a value (`f := strings.ToUpper`) needs no allocation: it points to a static funcval.
- Func values are only comparable to `nil`. The `reflect` code pointer of two different closures can be equal (Go 1.27 may share code between identical closures), so never use it as an identity.

### 2.9 Pointers, `uintptr` and `unsafe.Pointer`

- A pointer is one word holding an address. The GC knows which words are pointers (from type information) and follows them.
- A **`uintptr` is just an integer**. The GC does not treat it as a pointer: if the only reference to an object is a `uintptr`, the object can be freed, and if a stack moves, a `uintptr` into it is **not** updated.
- `unsafe.Pointer` is a pointer the GC follows, convertible to any pointer type and to `uintptr` under strict rules (see [06.unsafe-cgo-assembly](../06.unsafe-cgo-assembly/README.md#1-unsafepointer-rules)).
- Go has **no pointer arithmetic** without `unsafe` (`unsafe.Add`, Go 1.17).
- **Interior pointers are allowed**: `&arr[3]` or `&s.field` keep the whole object alive.

### 2.10 Zero-size values

`struct{}`, `[0]T` and structs containing only zero-size fields take **no memory**:

- `map[string]struct{}` is a set; the values cost nothing.
- `chan struct{}` is a signal channel; the elements cost nothing.
- All zero-size heap allocations return the **same address** (`runtime.zerobase`). So `&struct{}{} == &struct{}{}` may be true or false: the spec leaves it unspecified.
- Finalizers and cleanups attached to zero-size objects are not guaranteed to run ([03.garbage-collector](../03.garbage-collector/README.md#4-finalizers-and-runtimeaddcleanup)).
- A zero-size field at the **end** of a struct adds padding (section 3.5).

### 2.11 Summary table

| Type | Value is | Size (64-bit) | Copying it copies | Zero value |
| --- | --- | --- | --- | --- |
| `bool`, numbers | the value | 1 to 16 | the value | `false`, `0` |
| `string` | pointer + len | 16 | the header (bytes are shared, immutable) | `""` |
| `[]T` | pointer + len + cap | 24 | the header (elements are shared) | `nil` |
| `[N]T` | N elements inline | N × size(T) | **all elements** | all zero |
| `struct` | fields inline (+ padding) | sum + padding | **all fields** | all zero |
| `*T` | address | 8 | the address | `nil` |
| `map[K]V` | pointer to runtime map | 8 | the pointer (same map) | `nil` (read ok, write panics) |
| `chan T` | pointer to `hchan` | 8 | the pointer (same channel) | `nil` (blocks forever) |
| `func` | pointer to closure | 8 | the pointer | `nil` (call panics) |
| interface | type/itab + data | 16 | both words (data shared if pointer) | `nil` |

### 2.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using `unsafe.Sizeof(slice)` to measure memory use | It is the header size (24). Memory is `cap(s) * Sizeof(elem)` plus what elements point to |
| Keeping a small substring/subslice of a huge buffer in a cache | `strings.Clone`, `bytes.Clone`, `slices.Clone` |
| `append` to a slice you received, then the caller sees odd changes | Shared arrays: copy, or have the producer use `s[a:b:b]` |
| Expecting `delete` to free map memory | Rebuild the map, or drop it |
| Taking `&m[key]` | Not allowed; store pointers or reassign the whole value |
| Returning a typed nil pointer as an `error` | `return nil` explicitly |
| Passing big arrays by value | Pass a pointer or a slice |
| Comparing interfaces holding slices or maps | Panics at run time; compare concrete values |
| Depending on `append`'s exact capacities | Only amortised growth is promised; set capacity explicitly with `make` if it matters |

### 2.13 Practice

1. Print `unsafe.Sizeof` of `[]string`, `[4]string`, `map[int][1000]int` and `chan [1000]int`. Explain each number.
2. Write a function that returns the first line of a 10 MB string. Show with `runtime.ReadMemStats` that keeping the result keeps the whole string, and fix it with `strings.Clone`.
3. Reproduce the `append` aliasing bug with two goroutines appending to sub-slices of the same array. Fix it with three-index slices.
4. Build a map with 1,000,000 entries, delete them all, and measure `HeapInuse` before and after `runtime.GC()`. Then copy to a fresh map and measure again.
5. Write a function returning `error` that has a typed nil bug, and a test that catches it.
6. Use `testing.AllocsPerRun` to show that `var x any = 255` does not allocate but `var x any = 256` (computed at run time) does.

---

## 3. Struct padding and alignment

### 3.1 Why alignment exists

CPUs read memory in aligned chunks. A 4-byte `int32` is fastest (and on some CPUs only possible) to load when its address is a multiple of 4; an 8-byte value wants a multiple of 8. To guarantee this, the compiler places each field of a struct at an **offset that is a multiple of the field's alignment**, inserting unused **padding** bytes where needed, and rounds the struct's total size up to a multiple of its own alignment (so that arrays of the struct keep every element aligned).

The rules (64-bit):

| Field type | Alignment |
| --- | --- |
| `bool`, `int8`, `uint8`, `[N]byte` | 1 |
| `int16`, `uint16` | 2 |
| `int32`, `uint32`, `float32`, `rune`, `complex64` | 4 |
| `int64`, `uint64`, `int`, `uint`, `uintptr`, `float64`, `complex128`, pointers, string, slice, map, chan, func, interface | 8 |
| array `[N]T` | alignment of `T` |
| struct | largest alignment of its fields (1 for an empty struct) |

The Go compiler **never reorders fields**. The order you write is the order in memory, so you control the padding.

### 3.2 Seeing the padding

```go
package main

import (
	"fmt"
	"unsafe"
)

type Bad struct {
	A bool
	B int64
	C bool
	D int32
	E bool
}

type Good struct {
	B int64
	D int32
	A bool
	C bool
	E bool
}

func main() {
	var b Bad
	fmt.Println("Bad  size:", unsafe.Sizeof(b), "align:", unsafe.Alignof(b))
	fmt.Println("  offsets A,B,C,D,E:", unsafe.Offsetof(b.A), unsafe.Offsetof(b.B),
		unsafe.Offsetof(b.C), unsafe.Offsetof(b.D), unsafe.Offsetof(b.E))
	var g Good
	fmt.Println("Good size:", unsafe.Sizeof(g), "align:", unsafe.Alignof(g))
	fmt.Println("  offsets B,D,A,C,E:", unsafe.Offsetof(g.B), unsafe.Offsetof(g.D),
		unsafe.Offsetof(g.A), unsafe.Offsetof(g.C), unsafe.Offsetof(g.E))
	fmt.Println("[]Bad of 1000:", 1000*unsafe.Sizeof(b), "bytes; []Good of 1000:", 1000*unsafe.Sizeof(g), "bytes")
}
```

Output:

```text
Bad  size: 32 align: 8
  offsets A,B,C,D,E: 0 8 16 20 24
Good size: 16 align: 8
  offsets B,D,A,C,E: 0 8 12 13 14
[]Bad of 1000: 32000 bytes; []Good of 1000: 16000 bytes
```

The same five fields, half the memory:

```text
Bad (32 bytes)
offset  0         8                 16        20        24        32
        ┌─┬───────┬─────────────────┬─┬───────┬─────────┬─┬───────┐
        │A│ pad 7 │        B        │C│ pad 3 │    D    │E│ pad 7 │
        └─┴───────┴─────────────────┴─┴───────┴─────────┴─┴───────┘

Good (16 bytes)
offset  0                 8         12 13 14 15 16
        ┌─────────────────┬─────────┬─┬─┬─┬─┐
        │        B        │    D    │A│C│E│p│
        └─────────────────┴─────────┴─┴─┴─┴─┘
```

In `Bad`: `A` takes 1 byte, but `B` needs offset 8, so 7 bytes are wasted. `C` at 16, `D` needs a multiple of 4 (20), `E` at 24, and the size is rounded up to 32 (a multiple of 8).

### 3.3 The simple rule: sort by alignment, largest first

Ordering fields from **largest alignment to smallest** always gives the minimum size (with Go's rules). In practice:

1. Pointers, strings, slices, maps, interfaces, `int64`/`float64`/`int` (8 bytes)
2. `int32`, `float32`, `rune` (4)
3. `int16` (2)
4. `bool`, `byte`, `int8`, small byte arrays (1)

But **do not reorder blindly**:

- Readability first: group fields by meaning. A few bytes per struct only matter when you have **millions** of them (a slice of structs, a big map, a cache), or when the struct size crosses a size class or cache line.
- Remember size classes (section 1.8): a heap-allocated struct of 33 to 48 bytes costs 48 either way. Going from 40 to 36 bytes saves nothing on the heap; going from 50 to 48 saves 16.
- For data accessed together in a hot loop, **putting the hot fields first** (in the same cache line) can matter more than size.

### 3.4 Tools that find padding

The `fieldalignment` analyzer from `golang.org/x/tools` reports structs that could be smaller:

```bash
go run golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest ./...
```

```text
/tmp/w/pad/main.go:9:10: Bad has size 32 but the optimal size is 16 leading to a waste of 16 bytes (50%)
/tmp/w/pad/main.go:25:19: TrailingZero has size 16 but the optimal size is 8 leading to a waste of 8 bytes (50%)
```

It also reports structs whose **pointer bytes** could come first ("struct with 40 pointer bytes could be 24"): the GC only scans a struct up to its last pointer field, so putting pointer fields first slightly reduces GC work. `fieldalignment -fix` rewrites the structs, but it also **removes comments** inside them; review the diff. It is available in `golangci-lint` as the `govet` check `fieldalignment` (off by default because it is noisy).

### 3.5 Zero-size fields: free, except at the end

A zero-size field (`struct{}`, `[0]T`) takes no space, **except as the last field** of a non-empty struct:

```go
type TrailingZero struct {
	N int64
	Z struct{} // last field: 8 bytes of padding added
}

type LeadingZero struct {
	Z struct{}
	N int64
}
```

`unsafe.Sizeof(TrailingZero{})` is **16**, `unsafe.Sizeof(LeadingZero{})` is **8**. The reason: `&t.Z` is a valid pointer. If the zero-size field sat exactly at the end, that pointer would point **past the end** of the object, possibly into the next object in memory, which would confuse the GC. So the compiler adds padding to keep it inside.

Where this bites: the "no-copy" marker pattern `_ [0]func()` or `noCopy struct{}` at the end of a struct. Put such markers **first**.

### 3.6 Embedded fields, arrays and nested structs

- An embedded struct is laid out **as one field**, with its own internal padding. Its fields are not merged with the outer struct's fields, so you cannot pack an outer `bool` into an inner struct's tail padding.
- An array `[N]T` has alignment of `T`; `[3]int16` is 6 bytes, align 2. Byte arrays are useful for packing: `[3]byte` costs exactly 3 bytes.
- A struct's size is always a multiple of its alignment, so `struct{ a int64; b bool }` is 16, and an array of 1000 of them is 16,000 bytes.

### 3.7 64-bit atomics and alignment on 32-bit platforms

On 32-bit platforms (`386`, `arm`, `mips`), `int64` and `uint64` are only **4-byte aligned**. But 64-bit atomic operations need **8-byte** alignment, and the old `sync/atomic` functions (`atomic.AddInt64(&x, 1)`) **panic** on a misaligned address. The documented rule was: "the first word in an allocated struct, array or slice can be relied upon to be 64-bit aligned". That forced people to put 64-bit counters first.

Since Go 1.19, the **typed atomics** solve it: `atomic.Int64` and `atomic.Uint64` contain a special marker that makes the compiler align them to 8 bytes everywhere, on every platform.

```go
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type WithAtomic struct {
	flag bool
	n    atomic.Int64
}

type WithPlain struct {
	flag bool
	n    int64
}

func main() {
	var wa WithAtomic
	var wp WithPlain
	fmt.Println("WithAtomic: size", unsafe.Sizeof(wa), "offset of n", unsafe.Offsetof(wa.n))
	fmt.Println("WithPlain:  size", unsafe.Sizeof(wp), "offset of n", unsafe.Offsetof(wp.n))
}
```

<!-- run: GOARCH=386 go build -o p386 . && ./p386 -->
Output when built with `GOARCH=386` (on amd64 both lines show size 16, offset 8):

```text
WithAtomic: size 16 offset of n 8
WithPlain:  size 12 offset of n 4
```

On 386 the plain `int64` sits at offset 4, and `atomic.AddInt64(&wp.n, 1)` could panic depending on where the struct is allocated. The `atomic.Int64` is always at a multiple of 8. **Always use the typed atomics** in new code.

### 3.8 False sharing and cache lines

CPUs move memory between cores in **cache lines**, usually 64 bytes (128 on Apple M-series and some arm64 servers). If two goroutines on different cores write to **different variables that share a cache line**, the line bounces between the cores and both slow down dramatically, even though there is no logical sharing. This is **false sharing**.

```go
type Counters struct {
	a atomic.Int64 // written by goroutine 1
	b atomic.Int64 // written by goroutine 2: same cache line as a -> false sharing
}

type PaddedCounters struct {
	a atomic.Int64
	_ [56]byte     // fill the rest of a's 64-byte cache line
	b atomic.Int64
	_ [56]byte
}
```

`golang.org/x/sys/cpu.CacheLinePad` gives a padding of the right size for the target CPU. Only pad after a benchmark shows contention: padding wastes memory and cache. Typical places: per-worker counters in a slice, sharded maps, the head and tail indexes of a lock-free queue. False sharing is covered with benchmarks in [07.performance, cache-friendly code](../07.performance/README.md).

### 3.9 `structs.HostLayout` (Go 1.23+)

The Go spec does **not** promise that Go's struct layout matches the C ABI of the platform (today it does in practice). When a struct is passed to C, to the OS, or to hardware, add a field of type `structs.HostLayout` to say "this struct must follow the platform's layout":

```go
import "structs"

type sockaddr struct {
	_      structs.HostLayout
	family uint16
	port   uint16
	addr   [4]byte
}
```

It costs nothing (zero size, and it is the first field). Use it for structs shared with cgo, syscalls or memory-mapped files, so that a future Go version that reorders or packs fields leaves them alone.

### 3.10 Edge cases

- `unsafe.Offsetof(s.f)` needs a **selector** expression; for an embedded field promoted from an inner struct, it gives the offset **inside the inner struct**'s parent, not across pointers. If the path goes through an embedded **pointer**, it is a compile error.
- The compiler may **pad local variables differently** on the stack; only struct layout is fixed.
- A struct with a `bool` and a `[7]byte` is 8 bytes: byte arrays fill gaps perfectly.
- `unsafe.Sizeof` of a generic type parameter is not a constant (it depends on the instantiation).
- Field order affects **struct comparison** and **conversion** between struct types: two struct types are convertible only if they have identical field names, types and tags in the same order (tags ignored for conversion).
- Reordering exported fields of a public type is not a breaking change for keyed literals, but **breaks unkeyed literals** and binary encodings that depend on order (`encoding/binary`, `unsafe` code, cgo).

### 3.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Interleaving `bool` and `int64` fields | Group by size, largest first |
| Putting a zero-size marker (`noCopy`, `_ [0]func()`) last | Put it first |
| Using `atomic.AddInt64` on a field that is not first, on 32-bit platforms | Use `atomic.Int64` |
| Reordering fields of every struct for a few bytes | Only for types with millions of instances; keep logical grouping elsewhere |
| Adding cache-line padding everywhere "for speed" | Measure first; padding bloats memory and can make things slower |
| Assuming Go structs match C structs | Use `structs.HostLayout` and cgo-generated types |
| Running `fieldalignment -fix` without review | It drops comments inside structs |

### 3.12 Practice

1. Take a struct from your own code with at least 6 fields. Compute its size by hand, then check with `unsafe.Sizeof`. Reorder it and check again.
2. Write a struct with a trailing `struct{}` field and prove the 8-byte penalty. Move the field and prove it disappears.
3. Build your counters struct for `GOARCH=386` and print the offsets of a plain `int64` and an `atomic.Int64` placed after a `bool`.
4. Benchmark two goroutines incrementing `Counters.a` and `Counters.b` from section 3.8, with and without padding, using `-cpu=2`.
5. Run `fieldalignment` on a real project and decide which reported structs are worth changing.

---

## 4. The memory model

### 4.1 What a memory model is for

When one goroutine writes a variable and another reads it, **when** is the write visible to the reader? Without rules, the answer is "maybe never", because:

1. **The compiler** may reorder or remove memory operations, keep values in registers, or hoist a load out of a loop, as long as the *single goroutine* cannot tell the difference.
2. **The CPU** executes out of order and has per-core store buffers and caches: a write by core 1 can become visible to core 2 later than a following write, especially on ARM.

The [Go memory model](https://go.dev/ref/mem) (rewritten in Go 1.19) says exactly when a read is **guaranteed** to see a write. Its advice comes first:

> Programs that modify data being simultaneously accessed by multiple goroutines must serialize such access. To serialize access, protect the data with channel operations or other synchronization primitives such as those in the `sync` and `sync/atomic` packages. If you must read the rest of this document to understand the behavior of your program, you are being too clever. Don't be clever.

### 4.2 Data races

A **data race** is: two memory accesses to the same location, from different goroutines, at least one of them a write, that are **not ordered by synchronisation** ("happens before", below).

| Race-free program | Program with a race |
| --- | --- |
| Behaves **as if** all goroutines' operations were interleaved in some sequential order ("DRF-SC": data-race-free programs are sequentially consistent) | Its behaviour is not fully defined |
| You can reason about it line by line | A read may see a stale value, a value from the future, or (for multi-word values) a **torn** mix of two writes |

What Go promises even for racy programs (more than C/C++, where a race is undefined behaviour):

- A read of a **single machine word** (or smaller) sees some value that was actually written to it (no "out of thin air" values).
- But reads of **multi-word values** (strings, slices, interfaces, structs larger than a word) can be **torn**: you can see the pointer from one write and the length from another. A torn string or slice can read out of bounds; a torn interface can call a method on the wrong type. **A racy program can crash or corrupt memory**, Go is only memory-safe for race-free programs.
- The implementation may detect a race and stop the program (the race detector does, and the runtime detects many concurrent map writes).

### 4.3 Happens-before

The model defines a partial order called **happens before**:

1. Within **one goroutine**, happens-before is program order: each statement happens before the next.
2. Between goroutines, a synchronising operation A is **synchronized before** B (rules below), and the order is transitive.

A read `r` of variable `x` is **guaranteed** to observe a write `w` when `w` happens before `r` and no other write to `x` happens in between (or concurrently). If there is no such order, it is a race.

```text
goroutine 1                         goroutine 2
───────────                         ───────────
data = "hello"         (1)
ready <- true  ───────(2)─────┐
                              └───► <-ready          (3)
                                    print(data)      (4)

(1) before (2): program order in goroutine 1
(2) before (3): a send is synchronized before the matching receive completes
(3) before (4): program order in goroutine 2
⇒ (1) happens before (4): the read must see "hello"
```

### 4.4 The synchronisation rules

All rules from the Go memory model, in one table:

| Primitive | Rule (A is synchronized before B) |
| --- | --- |
| **Package init** | If package `p` imports `q`, the completion of `q`'s `init` functions happens before the start of any of `p`'s. All `init` functions finish before `main.main` starts. |
| **`go` statement** | The `go` statement that starts a goroutine is synchronized before the start of that goroutine's execution. |
| **Goroutine exit** | Is **not** synchronized with anything. Use a channel, `WaitGroup` or similar to wait for it. |
| **Channel send** | A send on a channel is synchronized before the completion of the corresponding receive. |
| **Channel close** | Closing a channel is synchronized before a receive that returns because the channel is closed. |
| **Unbuffered receive** | A receive from an unbuffered channel is synchronized before the completion of the corresponding send. |
| **Buffered channel, capacity C** | The k-th receive is synchronized before the completion of the (k+C)-th send. (This is what makes a buffered channel work as a semaphore.) |
| **`sync.Mutex`, `sync.RWMutex`** | For call n < m: the n-th `Unlock` is synchronized before the m-th `Lock` returns. For `RWMutex`, an `RLock` that returns after `Unlock` n is ordered after it, and the matching `RUnlock` is ordered before the next `Lock` returns. |
| **`sync.Once`** | The completion of the single call `f()` in `once.Do(f)` is synchronized before the return of any `once.Do(f)`. (Same for `OnceFunc`, `OnceValue`, `OnceValues`.) |
| **`sync/atomic`** | If the effect of atomic operation A is observed by atomic operation B, A is synchronized before B. All atomic operations behave as if executed in one **sequentially consistent** order. |
| **`sync.WaitGroup`** | A call to `Done` (or the return of a function started with `wg.Go`) is synchronized before the return of any `Wait` that it unblocks. |
| **`sync.Cond`** | `Signal`/`Broadcast` is synchronized before the `Wait` it wakes returns (and Cond requires holding `L`). |
| **`sync.Map`, `sync.Pool`** | Documented in their packages: a `Store` is synchronized before a `Load` that observes it; a `Put` before a `Get` that returns that item. |
| **`context`** | Cancelling (calling `cancel`) is synchronized before `<-ctx.Done()` returns, because it closes the channel. |
| **Finalizers and cleanups** | A call to `SetFinalizer(x, f)` is synchronized before the call `f(x)`; `AddCleanup` likewise. |
| **`time.AfterFunc`, timers** | The timer firing is a send on (or close of) a channel or a `go` statement, so the channel rules apply. |

Everything else, including **`time.Sleep`**, `runtime.Gosched()`, and a goroutine having "probably finished by now", provides **no** ordering.

### 4.5 Correct patterns

**Message passing with a channel.** The canonical safe way: the value goes through the channel, so the receiver sees it.

```go
package main

import "fmt"

type result struct {
	id    int
	value string
}

func main() {
	results := make(chan result)
	for i := range 3 {
		go func() {
			r := result{id: i, value: fmt.Sprint("job ", i)} // written by the worker
			results <- r                                     // send: synchronized before the receive
		}()
	}
	sum := 0
	for range 3 {
		r := <-results // everything the worker wrote before the send is visible here
		sum += r.id
	}
	fmt.Println("sum of ids:", sum)
}
```

Output:

```text
sum of ids: 3
```

**Publishing through a closed channel.** Write first, then `close`; everybody who sees the close sees the writes:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var config map[string]string
	ready := make(chan struct{})

	go func() {
		config = map[string]string{"mode": "fast"} // (1) write
		close(ready)                               // (2) close: synchronized before every receive that sees it
	}()

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			<-ready                       // (3) sees the close
			if config["mode"] != "fast" { // (4) guaranteed to see (1)
				panic("impossible")
			}
		})
	}
	wg.Wait()
	fmt.Println("all readers saw mode =", config["mode"])
}
```

Output:

```text
all readers saw mode = fast
```

**WaitGroup.** Writes made by a goroutine before it finishes are visible after `Wait`:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	squares := make([]int, 5) // each goroutine writes only its own slot: no race
	var wg sync.WaitGroup
	for i := range squares {
		wg.Go(func() { squares[i] = i * i })
	}
	wg.Wait() // every write above happens before this returns
	fmt.Println(squares)
}
```

Output:

```text
[0 1 4 9 16]
```

**Lazy initialisation with `sync.OnceValue`.** All callers see the fully built value:

```go
package main

import (
	"fmt"
	"sync"
)

type Config struct{ Workers int }

var loadConfig = sync.OnceValue(func() *Config {
	fmt.Println("loading config (runs once)")
	return &Config{Workers: 8}
})

func main() {
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { _ = loadConfig().Workers })
	}
	wg.Wait()
	fmt.Println("workers:", loadConfig().Workers)
}
```

Output:

```text
loading config (runs once)
workers: 8
```

**Atomic publication of an immutable snapshot.** Build a new value completely, then store a pointer to it with an atomic; readers load the pointer and never modify what it points to:

```go
package main

import (
	"fmt"
	"sync/atomic"
)

type Routes struct {
	table map[string]string
}

var current atomic.Pointer[Routes]

func update(newTable map[string]string) {
	r := &Routes{table: newTable} // fully built before publishing
	current.Store(r)              // the Store is observed by later Loads: everything before it is visible
}

func lookup(path string) string {
	return current.Load().table[path] // read-only use of the snapshot
}

func main() {
	update(map[string]string{"/": "home"})
	fmt.Println(lookup("/"))
	update(map[string]string{"/": "home v2", "/about": "about"})
	fmt.Println(lookup("/"), lookup("/about"))
}
```

Output:

```text
home
home v2 about
```

The rule that makes this safe: the writes that built `r` happen before `Store` in the same goroutine, `Store` is synchronized before the `Load` that observes it, so the reader sees a complete table. The table must **never be modified** after it is published; to change it, publish a new one.

### 4.6 Broken patterns

**Busy-waiting on a plain variable.**

```go
var data string
var ready bool

func main() {
	go func() {
		data = "hello"
		ready = true
	}()
	for !ready { // RACE: no synchronisation
	}
	fmt.Println(data) // RACE
}
```

This may appear to work, but nothing guarantees it. The compiler is allowed to read `ready` once and loop forever; on a weakly ordered CPU (ARM) the reader can see `ready == true` and still read an empty `data`. The race detector reports both variables:

```text
==================
WARNING: DATA RACE
Write at 0x000000607008 by goroutine 8:
  main.main.func1()
      /tmp/w/race/main.go:12 +0x6d

Previous read at 0x000000607008 by main goroutine:
  main.main()
      /tmp/w/race/main.go:15 +0xa5
...
==================
hello
Found 2 data race(s)
exit status 66
```

Fix: use a channel (`close(ready)` / `<-ready`), or `atomic.Bool` for the flag (which then also orders the write of `data`).

**Double-checked locking without atomics.**

```go
var instance *Service
var mu sync.Mutex

func Get() *Service {
	if instance == nil { // RACE: read without the lock
		mu.Lock()
		defer mu.Unlock()
		if instance == nil {
			instance = newService()
		}
	}
	return instance // may see a non-nil pointer to a not-yet-initialised Service
}
```

The first check reads `instance` without synchronisation. A reader can see the pointer before the writes that initialised the `Service` it points to. Use `sync.Once` / `sync.OnceValue`, or an `atomic.Pointer[Service]` for the fast-path check.

**"It's only a counter."**

```go
var hits int
for range 1000 {
	go func() { hits++ }() // RACE: read-modify-write from many goroutines
}
```

`hits++` is a load, an add and a store; concurrent increments are lost, and the final value is anything up to 1000. Use `atomic.Int64` or a mutex.

**Waiting with `time.Sleep`.** "The goroutine surely finished after 100 ms" is not synchronisation: the race detector reports it, and on a loaded machine the goroutine may not even have started.

**Reading a map while another goroutine writes.** Besides being a race, the runtime often detects it and crashes with `fatal error: concurrent map read and map write`. Use a mutex, `sync.Map`, or confinement to one goroutine.

### 4.7 Atomics are sequentially consistent

Go's `sync/atomic` operations (`Load`, `Store`, `Add`, `Swap`, `CompareAndSwap`, `And`, `Or`) are all **sequentially consistent**, like C++ `memory_order_seq_cst` or Java `volatile`. There are no weaker "relaxed", "acquire" or "release" variants to choose from, which makes reasoning simpler.

- Mixing atomic and non-atomic access to the **same** variable is a race. Once a variable is accessed atomically anywhere, access it atomically everywhere (the typed atomics `atomic.Int64` etc. enforce this by hiding the value).
- An atomic orders **other** memory too: everything written before a `Store` is visible to a goroutine whose `Load` observes that store (the snapshot pattern in 4.5).
- Atomics do not make **compound** operations atomic: `if v.Load() == 0 { v.Store(1) }` is two operations; another goroutine can run between them. Use `CompareAndSwap`.

### 4.8 What the compiler may and may not do

The Go memory model also restricts compiler optimisations, so that race-free programs keep their meaning:

- It **may** reorder, combine or remove reads and writes within one goroutine when that goroutine cannot observe the difference (e.g. hoist a load of `ready` out of a loop that has no synchronisation).
- It **may not** introduce a write that the program does not perform (for example, it cannot turn `if c { x = 1 }` into `x = 1; if !c { x = old }`), because another goroutine could see the invented write.
- It **may not** let a single read observe two different values (for example re-reading a variable from memory after checking it, so the check and the use see different values).
- It **may not** move memory operations across synchronisation operations in a way that breaks happens-before.

So in a race-free program you never see the effects of compiler reordering. In a racy one, you might.

### 4.9 The race detector

`-race` builds the program with ThreadSanitizer instrumentation: every memory access and every synchronisation operation is recorded, and when two accesses to the same location are not ordered by happens-before, it prints a report with both stack traces and where the goroutines were created.

```bash
go test -race ./...
go run -race .
go build -race -o app-race .
```

Facts:

- It finds races that **actually happen during that run**. Untested code paths stay unchecked, so run your tests, load tests and staging with `-race`.
- It has **no false positives** for Go code (every report is a real race, though maybe a harmless-looking one; fix it anyway).
- Cost: typically 2 to 20 times slower and 5 to 10 times more memory. Fine for tests and canaries, rarely for production.
- It needs cgo on most platforms (`CGO_ENABLED=1`) and supports linux, darwin, windows, freebsd and others on amd64/arm64 (and some more).
- A program with detected races exits with status **66** at the end (`GORACE="halt_on_error=1"` stops at the first race; `GORACE="log_path=/tmp/race"` writes to files).
- It also enables `-d=checkptr` to catch invalid `unsafe.Pointer` use.

### 4.10 Edge cases

- **Goroutine start is ordered, goroutine end is not.** Values passed to `go f(x)` are evaluated before the goroutine starts, so `f` sees them. But nothing the goroutine does is visible to anyone unless it synchronises.
- **`len(ch)` is not synchronisation.** Polling `len(ch) > 0` and then reading other variables is racy.
- **A buffered channel used as a lock.** `sem <- struct{}{}` (acquire) / `<-sem` (release) works because of the k+C rule.
- **Closing a channel twice panics**, and sending on a closed channel panics; these are not races but are often found together.
- **Writes to different elements of a slice or different fields of a struct are not races** (they are different memory locations), even when they share a cache line (that is false sharing, a performance issue, not a correctness issue). But `bool` fields packed next to each other are still separate locations: Go never turns a write to one field into a wider write that touches its neighbour.
- **Copying a struct that contains a mutex** copies the lock state; `go vet` (copylocks) warns about it. The copy synchronises nothing.
- **`sync/atomic` on a 64-bit value on 32-bit platforms** needs 8-byte alignment (section 3.7).
- **`runtime.Gosched()` and `time.Sleep(0)`** are hints to the scheduler, not memory barriers.
- **cgo and assembly** code is outside the model; synchronise on the Go side.

### 4.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| A `bool` flag checked in a loop by another goroutine | `atomic.Bool`, a closed channel, or `context` |
| "Lock-free" lazy init by checking a pointer without atomics | `sync.OnceValue` or `atomic.Pointer` |
| `counter++` from several goroutines | `atomic.Int64.Add`, or a mutex |
| `time.Sleep` to wait for another goroutine's writes | `sync.WaitGroup`, channels |
| Reading shared data under `RLock` but writing it under `RLock` too | Writes need `Lock` |
| Modifying a snapshot after publishing it with `atomic.Pointer` | Snapshots are immutable; build a new one |
| Running tests without `-race` | Make `go test -race ./...` part of CI |
| Thinking "the race is harmless, it's just an int" | Racy programs have no guaranteed behaviour; torn multi-word values crash. Fix every race |

### 4.12 Practice

1. Write the busy-wait program from 4.6 and run it with `-race`. Fix it three ways: a channel, an `atomic.Bool`, and a `sync.WaitGroup`.
2. Explain, using the rules in 4.4, why a buffered channel with capacity 3 limits concurrency to 3 goroutines.
3. Implement `Get()` from 4.6 correctly with `atomic.Pointer` and `sync.Mutex`, so that the fast path takes no lock. Prove it with `-race`.
4. Write a program where 100 goroutines append to one slice without a lock. Run it several times with and without `-race`. What goes wrong?
5. For each line of the closed-channel example in 4.5, name the happens-before rule that orders it.
6. Find a `time.Sleep` used for synchronisation in a test you wrote and replace it.

---

## Summary

- **Stack or heap is decided by the compiler**, using **escape analysis**: a value escapes when its address may outlive the function (returned, stored globally, captured by an escaping closure or goroutine, put in an escaping interface, too big, or of unknown size over 32 bytes).
- Check with `-gcflags=-m` (decisions) and `testing.AllocsPerRun` / `-benchmem` (reality). Inlining changes the results.
- Heap memory comes from a per-P cache of spans of fixed **size classes**; allocations are **rounded up**. Every heap allocation also costs GC work.
- **Strings** are (pointer, len) over immutable bytes, **slices** are (pointer, len, cap) windows into arrays, **maps** and **channels** are pointers to runtime structures (Swiss tables and `hchan`), **interfaces** are (type or itab, data), **funcs** are pointers to closures. Sub-slices and substrings share memory.
- **Struct fields** are placed in order at multiples of their alignment, with padding; order fields from largest to smallest alignment, keep zero-size fields away from the end, use `atomic.Int64` for 64-bit atomics, and pad against **false sharing** only when measured.
- The **memory model**: race-free programs are sequentially consistent. Synchronise with channels, mutexes, `Once`, `WaitGroup` and atomics; `time.Sleep` and goroutine exit synchronise nothing. Racy programs can see torn values and crash. Run `-race` in CI.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can predict whether a value escapes, and confirm it with `-m` and an allocation count.
- [ ] You can draw the memory layout of a string, a slice, a map, a channel and an interface.
- [ ] You can compute a struct's size and padding by hand and minimise it.
- [ ] You can name the happens-before rule that makes a concurrent program correct, or the missing one that makes it racy.
- [ ] You have solved the practice questions in each section.

---

[← 01.how-go-works](../01.how-go-works/README.md) | [↑ 03.pro](../README.md) | [03.garbage-collector →](../03.garbage-collector/README.md)
