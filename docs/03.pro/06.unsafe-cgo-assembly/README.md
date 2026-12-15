# unsafe, cgo and assembly

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27.1 on linux/amd64**, with `gcc` as the C compiler for cgo. Assembly listings are real compiler output from that toolchain; other versions and other CPUs (arm64, ...) print different instructions and runtime function names. Features that need a newer Go are marked with the version that added them.

## Goal

unsafe, cgo, Go assembly and compiler directives.

This topic is about the **escape hatches** of Go: the places where you step outside the type system, outside the Go runtime, or below the compiler. Most Go programmers never need to write any of this. Every Go programmer benefits from being able to **read** it, because it shows up in the standard library, in fast libraries, in bindings to C libraries, and in performance work.

> **Rule zero.** Everything in this topic trades safety, portability and the Go 1 compatibility promise for speed or access. Reach for it only after you have measured (see [07.performance](../07.performance/README.md)) or when there is no other way (calling a C library).

## Contents

- [Quick reference](#quick-reference)
- [1. unsafe.Pointer rules](#1-unsafepointer-rules) (`unsafe.Add`, `unsafe.Slice`: Go 1.17+; `unsafe.String`, `StringData`, `SliceData`: Go 1.20+)
  - [1.1 What package `unsafe` is](#11-what-package-unsafe-is)
  - [1.2 `Sizeof`, `Alignof`, `Offsetof` and struct padding](#12-sizeof-alignof-offsetof-and-struct-padding)
  - [1.3 `unsafe.Pointer` versus `uintptr`](#13-unsafepointer-versus-uintptr)
  - [1.4 The six valid patterns](#14-the-six-valid-patterns)
  - [1.5 `unsafe.Slice`, `unsafe.String` and zero-copy conversions](#15-unsafeslice-unsafestring-and-zero-copy-conversions)
  - [1.6 The garbage collector and `unsafe`](#16-the-garbage-collector-and-unsafe)
  - [1.7 Finding bugs: `go vet` and `checkptr`](#17-finding-bugs-go-vet-and-checkptr)
  - [1.8 When `unsafe` is (and is not) the answer](#18-when-unsafe-is-and-is-not-the-answer)
  - [1.9 Common mistakes](#19-common-mistakes)
  - [1.10 Practice](#110-practice)
- [2. cgo](#2-cgo) (a C compiler; `runtime.Pinner`: Go 1.21+; `#cgo noescape/nocallback`: Go 1.24+)
  - [2.1 What cgo is, and what it costs](#21-what-cgo-is-and-what-it-costs)
  - [2.2 Hello, C](#22-hello-c)
  - [2.3 Type mapping](#23-type-mapping)
  - [2.4 `#cgo` directives: compiler and linker flags](#24-cgo-directives-compiler-and-linker-flags)
  - [2.5 Calling Go from C: `//export`](#25-calling-go-from-c-export)
  - [2.6 `runtime/cgo.Handle`: passing Go values through C](#26-runtimecgohandle-passing-go-values-through-c)
  - [2.7 The pointer passing rules](#27-the-pointer-passing-rules)
  - [2.8 Threads, blocking and performance](#28-threads-blocking-and-performance)
  - [2.9 Building: `CGO_ENABLED`, cross-compiling, static binaries](#29-building-cgo_enabled-cross-compiling-static-binaries)
  - [2.10 Common mistakes](#210-common-mistakes)
  - [2.11 Practice](#211-practice)
- [3. Reading Go assembly](#3-reading-go-assembly)
  - [3.1 Why read assembly at all?](#31-why-read-assembly-at-all)
  - [3.2 The tools](#32-the-tools)
  - [3.3 The Plan 9 assembler syntax, in one table](#33-the-plan-9-assembler-syntax-in-one-table)
  - [3.4 Walkthrough 1: a tiny function](#34-walkthrough-1-a-tiny-function)
  - [3.5 Walkthrough 2: a loop](#35-walkthrough-2-a-loop)
  - [3.6 What to look for](#36-what-to-look-for)
  - [3.7 `go tool objdump`: the final binary](#37-go-tool-objdump-the-final-binary)
  - [3.8 Writing assembly (briefly)](#38-writing-assembly-briefly)
  - [3.9 Common mistakes](#39-common-mistakes)
  - [3.10 Practice](#310-practice)
- [4. Compiler directives and go:linkname](#4-compiler-directives-and-golinkname) (linkname restrictions: Go 1.23+; `//go:wasmexport`: Go 1.24+)
  - [4.1 What a directive is](#41-what-a-directive-is)
  - [4.2 All the directives you will meet](#42-all-the-directives-you-will-meet)
  - [4.3 `//go:noinline`](#43-gonoinline)
  - [4.4 `//go:nosplit`](#44-gonosplit)
  - [4.5 `//go:noescape`](#45-gonoescape)
  - [4.6 `//go:linkname`](#46-golinkname)
  - [4.7 `//go:debug`](#47-godebug)
  - [4.8 `//line`](#48-line)
  - [4.9 `//go:fix inline` (Go 1.26+)](#49-gofix-inline-go-126)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| Size, alignment, field offset (compile-time constants) | `unsafe.Sizeof(x)`, `unsafe.Alignof(x)`, `unsafe.Offsetof(s.f)` |
| Reinterpret memory as another type | `(*T2)(unsafe.Pointer(p1))` |
| Pointer arithmetic (Go 1.17+) | `unsafe.Add(p, n)` |
| `[]T` from a pointer and a length (Go 1.17+) | `unsafe.Slice(ptr, n)` |
| `string` from `[]byte` without copying (Go 1.20+) | `unsafe.String(unsafe.SliceData(b), len(b))` |
| `[]byte` from `string` without copying (Go 1.20+), read only! | `unsafe.Slice(unsafe.StringData(s), len(s))` |
| Find invalid `unsafe` use at run time | `go run -gcflags=all=-d=checkptr .` (also on with `-race` and `-msan`) |
| Call C | `import "C"` with a preamble comment, then `C.func(...)` |
| Go string to C string and back | `cs := C.CString(s); defer C.free(unsafe.Pointer(cs))`, `C.GoString(cs)` |
| Let C call Go | `//export Name` above a Go func |
| Give C an opaque reference to a Go value (Go 1.17+) | `h := cgo.NewHandle(v)`, `h.Value()`, `h.Delete()` |
| Keep a Go object in place while C uses it (Go 1.21+) | `var p runtime.Pinner; p.Pin(ptr); defer p.Unpin()` |
| See the assembly the compiler made | `go build -gcflags=-S`, `go tool objdump -s 'main.f$' bin` |
| See inlining and escape decisions | `go build -gcflags=-m` (more: `-m=2`) |
| See remaining bounds checks | `go build -gcflags=-d=ssa/check_bce/debug=1` |
| Stop a function from being inlined | `//go:noinline` |
| Use an unexported function of another package | `//go:linkname local remote.name` + `import _ "unsafe"` (restricted since Go 1.23) |

---

## 1. unsafe.Pointer rules

### 1.1 What package `unsafe` is

Go is memory safe: you cannot turn an `*int` into a `*float64`, do pointer arithmetic, or read past the end of a slice. Package `unsafe` is the one place where the compiler lets you break those rules. It is small:

| Name | Since | What it does |
| --- | --- | --- |
| `unsafe.Pointer` | 1.0 | a pointer to **anything**; any `*T` converts to it and back |
| `unsafe.Sizeof(x)` | 1.0 | size of `x`'s type in bytes (compile-time constant) |
| `unsafe.Alignof(x)` | 1.0 | required alignment of `x`'s type |
| `unsafe.Offsetof(s.f)` | 1.0 | byte offset of field `f` inside struct `s` |
| `unsafe.Add(p, n)` | 1.17 | `p + n` bytes, as an `unsafe.Pointer` |
| `unsafe.Slice(p, n)` | 1.17 | a `[]T` of length and capacity `n` starting at `p *T` |
| `unsafe.SliceData(s)` | 1.20 | pointer to the first element of slice `s` |
| `unsafe.String(p, n)` | 1.20 | a `string` of `n` bytes starting at `p *byte` |
| `unsafe.StringData(s)` | 1.20 | pointer to the bytes of string `s` |

Who uses it:

- The runtime, `reflect`, `sync/atomic`, `syscall`, `os` (talking to the kernel).
- `strings.Builder.String()` uses `unsafe.String` to avoid a copy.
- Serialization and hashing libraries that read memory directly.
- cgo (section 2): every C pointer crosses the boundary as `unsafe.Pointer`.

The package documentation says: "Packages that import unsafe may be non-portable and are not protected by the Go 1 compatibility guidelines." Code that is correct today can break when the runtime changes (for example when the garbage collector starts moving objects in some situation, or when struct layout rules change).

### 1.2 `Sizeof`, `Alignof`, `Offsetof` and struct padding

These three are **safe** to use (they only compute numbers, at compile time). They are the best way to see how Go lays out memory.

```go
package main

import (
	"fmt"
	"unsafe"
)

type Bad struct {
	A bool  // 1 byte, then 7 bytes padding so B is 8-aligned
	B int64 // 8 bytes
	C bool  // 1 byte, then 7 bytes padding so the struct size is a multiple of 8
}

type Good struct {
	B int64 // largest fields first
	A bool
	C bool // A and C share one 8-byte slot
}

func main() {
	var b Bad
	var g Good
	fmt.Println("Bad  size:", unsafe.Sizeof(b), "align:", unsafe.Alignof(b))
	fmt.Println("  offsets A,B,C:", unsafe.Offsetof(b.A), unsafe.Offsetof(b.B), unsafe.Offsetof(b.C))
	fmt.Println("Good size:", unsafe.Sizeof(g), "align:", unsafe.Alignof(g))
	fmt.Println("  offsets B,A,C:", unsafe.Offsetof(g.B), unsafe.Offsetof(g.A), unsafe.Offsetof(g.C))

	// Sizes of built-in types on a 64-bit platform.
	var (
		s   string
		sl  []int
		i   any
		m   map[string]int
		p   *int
		arr [3]int16
		e   struct{}
	)
	fmt.Println("string", unsafe.Sizeof(s), "slice", unsafe.Sizeof(sl), "interface", unsafe.Sizeof(i),
		"map", unsafe.Sizeof(m), "pointer", unsafe.Sizeof(p), "[3]int16", unsafe.Sizeof(arr), "struct{}", unsafe.Sizeof(e))
}
```

Output:

```text
Bad  size: 24 align: 8
  offsets A,B,C: 0 8 16
Good size: 16 align: 8
  offsets B,A,C: 0 8 9
string 16 slice 24 interface 16 map 8 pointer 8 [3]int16 6 struct{} 0
```

Memory picture:

```text
Bad:  | A |   pad (7)   |        B (8)        | C |   pad (7)   |   = 24 bytes
Good: |        B (8)        | A | C | pad (6) |                     = 16 bytes
```

Facts worth knowing:

- `Sizeof` of a slice is always 24 (pointer, length, capacity), of a string 16 (pointer, length), of an interface 16 (type word, data word), whatever they contain. It does **not** count the memory they point to.
- The arguments are **not evaluated**: `unsafe.Sizeof(f())` does not call `f`.
- Results are constants, so you can use them in array sizes and `const` declarations, and check assumptions at compile time:

  ```go
  // Fails to compile if Header is not exactly 16 bytes.
  var _ [16 - unsafe.Sizeof(Header{})]struct{}
  var _ [unsafe.Sizeof(Header{}) - 16]struct{}
  ```

- **Edge case, trailing zero-size field.** A zero-size field at the **end** of a struct gets padding, so that a pointer to it never points past the object: `struct{ a int64; z struct{} }` is 16 bytes, not 8. Put zero-size fields first.
- On 32-bit platforms (`GOARCH=386`, `arm`), `int64` may be only 4-byte aligned. That is why `sync/atomic` docs ask you to put 64-bit atomics first in a struct, and why `atomic.Int64` (Go 1.19+) exists: it is always 8-aligned.
- Go does **not** reorder fields for you. Tools like `fieldalignment` (in `golang.org/x/tools`) report structs that could be smaller.
- The Go spec does not promise any particular layout. If you must match a C or OS layout, embed `structs.HostLayout` (Go 1.23+) as a field to tell the compiler "use the platform's C layout rules".

### 1.3 `unsafe.Pointer` versus `uintptr`

| | `unsafe.Pointer` | `uintptr` |
| --- | --- | --- |
| What it is | a real pointer | an **integer** big enough to hold an address |
| Seen by the garbage collector | **yes**: keeps the object alive, updated if a stack moves | **no**: just a number |
| Arithmetic | no (use `unsafe.Add`) | yes |
| Dereference | after converting to `*T` | never directly |

This difference is the root of every `unsafe` rule. A `uintptr` holding an address is like writing a house number on paper: if the house is demolished (garbage collected) or moved (goroutine stacks are **copied** when they grow), your paper now points at nothing, or at someone else's house.

### 1.4 The six valid patterns

The `unsafe.Pointer` documentation lists exactly six patterns that are valid. "Code not using these patterns is likely to be invalid today or to become invalid in the future." Learn them as a list.

#### Pattern 1: convert `*T1` to `*T2` through `unsafe.Pointer`

Allowed when `T2` is no larger than `T1` and the two share an equivalent memory layout. This is how `math.Float64bits` is written:

```go
package main

import (
	"fmt"
	"math"
	"unsafe"
)

func Float64bits(f float64) uint64 {
	return *(*uint64)(unsafe.Pointer(&f))
}

// A named type with the same layout as another type.
type Celsius struct{ Deg float64 }
type Fahrenheit struct{ Deg float64 }

func main() {
	fmt.Printf("%#x\n", Float64bits(1.0))
	fmt.Println(Float64bits(1.0) == math.Float64bits(1.0))

	// Reinterpret a whole slice without copying: []Celsius -> []Fahrenheit.
	cs := []Celsius{{100}, {37}}
	fs := *(*[]Fahrenheit)(unsafe.Pointer(&cs))
	fmt.Println(fs)
}
```

Output:

```text
0x3ff0000000000000
true
[{100} {37}]
```

For converting between struct types with **identical field types**, you do not need `unsafe` at all: `Fahrenheit(c)` is a normal conversion. `unsafe` is only needed for the slice-of-them case.

#### Pattern 2: convert `unsafe.Pointer` to `uintptr` (and do **not** convert back)

Turning a pointer into an integer is fine for printing, hashing or checking alignment. Converting that number back into a pointer is **not** valid in general.

```go
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	buf := make([]int64, 4)
	addr := uintptr(unsafe.Pointer(&buf[0]))
	fmt.Println("8-byte aligned:", addr%8 == 0)
}
```

Output:

```text
8-byte aligned: true
```

#### Pattern 3: pointer arithmetic, in a **single expression**

`unsafe.Pointer(uintptr(p) + offset)` is valid only when written as **one expression**, and the result still points **into the same allocated object**. Since Go 1.17, write it with `unsafe.Add`, which is clearer and cannot be split by accident:

```go
package main

import (
	"fmt"
	"unsafe"
)

type Header struct {
	Magic   uint32
	Version uint16
	Flags   uint16
}

func main() {
	arr := [4]int32{10, 20, 30, 40}

	// Old style: valid only because it is one expression.
	p2 := (*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&arr[0])) + 2*unsafe.Sizeof(arr[0])))
	fmt.Println(*p2)

	// Go 1.17+ style.
	p3 := (*int32)(unsafe.Add(unsafe.Pointer(&arr[0]), 3*unsafe.Sizeof(arr[0])))
	fmt.Println(*p3)

	// Reach a struct field through its offset (what reflect does internally).
	h := Header{Magic: 0xCAFE, Version: 2, Flags: 7}
	v := (*uint16)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.Version)))
	*v = 3
	fmt.Println(h.Version)
}
```

Output:

```text
30
40
3
```

Invalid variants of pattern 3:

```go
// INVALID: the uintptr is stored in a variable. Between the two lines the
// GC may move or free the object, and nothing keeps it alive.
u := uintptr(unsafe.Pointer(&x))
p := unsafe.Pointer(u + 8)

// INVALID: points past the end of the allocation (even "one past the end",
// which is allowed in C, is not allowed in Go).
end := unsafe.Add(unsafe.Pointer(&arr[0]), len(arr)*8)

// INVALID: nil plus an offset.
p := unsafe.Add(unsafe.Pointer(nil), 8)
```

`go vet` catches the first one:

```text
$ go vet .
./main.go:11:7: possible misuse of unsafe.Pointer
```

#### Pattern 4: `uintptr` arguments to `syscall.Syscall`

The compiler treats a call to `syscall.Syscall` (and functions marked `//go:uintptrescapes`, section 4) specially: in

```go
syscall.Syscall(SYS_READ, uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(n))
```

the conversion `uintptr(unsafe.Pointer(p))` must appear **in the argument list itself**. The compiler then keeps the object alive and in place until the call returns. Storing the `uintptr` in a variable first is invalid. Most code should use `golang.org/x/sys/unix` wrappers instead of raw syscalls.

#### Pattern 5: `reflect.Value.Pointer` / `UnsafeAddr` result to `unsafe.Pointer`, immediately

These methods return `uintptr` (so that callers must import `unsafe` to misuse them). Convert in the same expression:

```go
p := (*int)(unsafe.Pointer(reflect.ValueOf(new(int)).Pointer())) // valid
u := reflect.ValueOf(new(int)).Pointer()
p := (*int)(unsafe.Pointer(u)) // INVALID: the object may be gone
```

Better: use `Value.UnsafePointer()` (Go 1.18+), which returns an `unsafe.Pointer` directly.

#### Pattern 6: `reflect.SliceHeader` / `reflect.StringHeader` `Data` field (deprecated)

Old code built slices and strings by writing into these header structs. Both types are **deprecated since Go 1.20**: they are easy to misuse (the `Data` field is a `uintptr`, invisible to the GC). Use the Go 1.20 functions instead:

| Old (deprecated) | New |
| --- | --- |
| `(*reflect.SliceHeader)(unsafe.Pointer(&s)).Data` | `unsafe.SliceData(s)` |
| build a `SliceHeader` from a pointer and a length | `unsafe.Slice(ptr, n)` |
| `(*reflect.StringHeader)(unsafe.Pointer(&s)).Data` | `unsafe.StringData(s)` |
| build a `StringHeader` | `unsafe.String(ptr, n)` |

Since Go 1.27, `go fix` has a modernizer (`unsafefuncs`) that rewrites old patterns to these functions.

### 1.5 `unsafe.Slice`, `unsafe.String` and zero-copy conversions

`string(b)` and `[]byte(s)` normally **copy** the bytes, because strings are immutable and byte slices are not. The compiler already removes the copy in some cases (map lookups `m[string(b)]`, comparisons, `for range []byte(s)`, string concatenation used once). When a profile shows that the copy really matters, you can avoid it with `unsafe`:

```go
package main

import (
	"fmt"
	"unsafe"
)

// BytesToString returns a string that shares b's memory.
// The caller must never modify b afterwards.
func BytesToString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// StringToBytes returns a []byte that shares s's memory.
// The caller must never modify the result: strings may live in read-only memory.
func StringToBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

func main() {
	b := []byte("hello")
	s := BytesToString(b)
	fmt.Println(s)

	b[0] = 'j' // breaks the "strings are immutable" promise!
	fmt.Println(s)

	bs := StringToBytes("world")
	fmt.Println(len(bs), cap(bs), string(bs[1:3]))

	// Edge cases: empty and nil inputs are fine.
	fmt.Printf("%q %v\n", BytesToString(nil), StringToBytes("") == nil)

	// unsafe.Slice on a pointer to an array element: view part of an array.
	arr := [5]int{1, 2, 3, 4, 5}
	view := unsafe.Slice(&arr[1], 3)
	fmt.Println(view, len(view), cap(view))
}
```

Output:

```text
hello
jello
5 5 or
"" true
[2 3 4] 3 3
```

Look at the second line: `s` changed from `hello` to `jello` although strings are "immutable". Any map that used `s` as a key, any code that cached its hash, is now silently broken. Writing to the result of `StringToBytes("world")` would be worse: string literals live in **read-only memory**, so the program crashes with a segmentation fault (`unexpected fault address`). The rules:

| Function | Rule |
| --- | --- |
| `unsafe.String(p, n)` | the `n` bytes at `p` must not change while the string is alive |
| `unsafe.StringData(s)` | never write through the returned pointer; for an empty string the result may be `nil` |
| `unsafe.Slice(p, n)` | `p` must point to an array of at least `n` elements of `*p`'s type; `unsafe.Slice(nil, 0)` is `nil`; `p == nil` with `n > 0` panics; a negative `n` panics |
| `unsafe.SliceData(s)` | returns `&s[:1][0]` when `cap(s) > 0`, `nil` for a nil slice, a non-nil pointer for an empty non-nil slice |

### 1.6 The garbage collector and `unsafe`

The Go GC is **precise**: it knows which words in memory are pointers. It uses that to keep objects alive and, for goroutine stacks, to **move** them (a stack that grows is copied to a new, bigger area and every pointer into it is updated). Consequences:

1. **Every pointer must be stored in a pointer-typed location.** Hiding a pointer in a `uintptr`, an `int`, or a `[8]byte` means the GC does not see it: the object can be freed while you still "hold" it.
2. **Do not store invalid pointers in pointer-typed variables either.** A `*T` that points into the middle of nowhere can crash the GC when it scans it ("found bad pointer in Go heap").
3. **Pointers into stacks can move.** A `uintptr` taken from a stack address may be wrong a moment later.
4. **Converting to a type with pointers changes what the GC scans.** `(*struct{ p *int })(unsafe.Pointer(&someInt64))` makes the GC treat an integer as a pointer. That is how you get crashes that only appear under load.
5. **Escape analysis and `unsafe.Pointer`.** Converting to `unsafe.Pointer` often makes values escape to the heap; check with `-gcflags=-m`.

### 1.7 Finding bugs: `go vet` and `checkptr`

`go vet` (the `unsafeptr` analyzer) finds some invalid conversions at compile time. The compiler can also add **run-time checks** to every `unsafe.Pointer` conversion. They are on automatically with `-race` and `-msan`, and you can turn them on directly:

```text
go run  -gcflags=all=-d=checkptr .
go test -gcflags=all=-d=checkptr ./...
```

`checkptr` checks two things:

1. **Conversions** `(*T)(unsafe.Pointer(p))`: the result must be aligned for `T` (only checked when `T` contains pointers) and must not straddle multiple heap objects.
2. **Arithmetic** `unsafe.Pointer(uintptr(p) + n)`: the result must point into the same heap object as the original.

A misaligned conversion, caught:

```go
package main

import (
	"fmt"
	"unsafe"
)

type node struct {
	next *node
	val  int
}

var sink []byte

func main() {
	buf := make([]byte, 64)
	sink = buf
	// Wrong: node contains a pointer and &buf[1] is not aligned for it.
	n := (*node)(unsafe.Pointer(&buf[1]))
	fmt.Println(n.val)
}
```

```text
$ go run -gcflags=all=-d=checkptr .
fatal error: checkptr: misaligned pointer conversion

goroutine 1 gp=0x16bdf8b6e1e0 m=0 mp=0x580260 [running]:
runtime.throw(...)
runtime.checkptrAlignment(...)
main.main()
	/tmp/cp/main.go:19 +0x77
```

Arithmetic that leaves the object, caught:

```go
package main

import (
	"fmt"
	"unsafe"
)

var sink *[4]int64

func main() {
	arr := new([4]int64)
	sink = arr
	p := unsafe.Pointer(uintptr(unsafe.Pointer(arr)) + 1000) // way past the 32-byte object
	fmt.Println(p != nil)
}
```

```text
$ go run -gcflags=all=-d=checkptr .
fatal error: checkptr: pointer arithmetic result points to invalid allocation
```

Without the flag both programs "work" and print a result. That is exactly what makes `unsafe` bugs dangerous: they appear later, elsewhere, under load. Limits of `checkptr`: it only knows heap objects (stack and global memory are checked less), and it only reports what actually executes. Run your tests with `-race` in CI and you get it for free.

### 1.8 When `unsafe` is (and is not) the answer

| Goal | Safe alternative to try first |
| --- | --- |
| Atomically swap a pointer | `atomic.Pointer[T]` (Go 1.19+) |
| Reinterpret bytes as numbers | `encoding/binary` (`binary.LittleEndian.Uint64(b)`), `math.Float64frombits` |
| Avoid `[]byte`→`string` copies | `strings.Builder`, `bytes.Buffer.String()`, the compiler's own optimizations; then measure |
| Read an unexported field of another package | Do not. Ask for an API, or fork |
| Convert `[]T1` to `[]T2` with the same layout | a loop is often fast enough; generics |
| Slice to array | `[4]byte(s)` or `(*[4]byte)(s)` conversions (Go 1.20 / 1.17), no `unsafe` needed |

When you do use `unsafe`: keep it in one small, well-tested function, document the invariant the caller must respect, add a test that runs with `-race`, and add a build tag or a portable fallback if the code depends on the architecture.

### 1.9 Common mistakes

| Mistake | Why it is wrong | Fix |
| --- | --- | --- |
| Storing `uintptr(unsafe.Pointer(p))` in a variable and converting later | GC does not see it; object may be freed or moved | Keep an `unsafe.Pointer`; use `unsafe.Add` |
| Pointer arithmetic to one past the end | Points to another object; GC confusion | Stay inside the object |
| Converting `*[2]byte` to `*uint64` | Reads memory you do not own | `T2` must not be larger than `T1` |
| Casting `[]byte` data to a struct with pointer fields | GC treats bytes as pointers | Only reinterpret pointer-free types |
| Writing to bytes obtained from `unsafe.StringData` | Strings may be in read-only memory: segfault; or breaks map keys | Treat as read-only |
| Modifying a `[]byte` after `unsafe.String` on it | String content changes "by magic" | Do not modify, or copy instead |
| Assuming struct layout matches C | Go makes no promise | `structs.HostLayout` (Go 1.23+) or cgo types |
| Using `reflect.SliceHeader` | Deprecated, easy to get wrong | `unsafe.Slice`, `unsafe.SliceData` |
| Depending on `unsafe.Sizeof(int(0)) == 8` | 4 on 32-bit platforms | Use `int64` or `strconv.IntSize` |

### 1.10 Practice

1. Print `Sizeof`, `Alignof` and every field `Offsetof` for a struct of your own with 6 mixed fields. Reorder the fields to make it as small as possible.
2. Write `func Float32bits(f float32) uint32` using pattern 1, and test it against `math.Float32bits` for 0, -0, `NaN` and `Inf`.
3. Write a benchmark comparing `string(b)` and `BytesToString(b)` for a 1 KB slice, then for a 10-byte slice used as a map key. When does the compiler already avoid the copy?
4. Take the "INVALID" snippets in 1.4 and run them with `go vet` and with `-gcflags=all=-d=checkptr`. Which tool catches which?
5. Explain in your own words why a `uintptr` that holds the address of a local variable can become wrong even when the variable is still in scope.

---

## 2. cgo

### 2.1 What cgo is, and what it costs

**cgo** lets Go code call C code, and C code call Go code. You use it to:

- Reuse a C library that has no Go equivalent (SQLite, libgit2, image codecs, GPU drivers, OS APIs).
- Talk to the operating system the way C programs do (the `net` package can use the C resolver, `os/user` can use `getpwnam`).

A famous Go proverb says: **"cgo is not Go."** Before you reach for it, know the price:

| Cost | Detail |
| --- | --- |
| Build | You need a C compiler (`gcc` or `clang`) on the build machine. Builds are slower; the build cache helps less |
| Cross-compiling | Turned off by default (`CGO_ENABLED=0` when `GOOS/GOARCH` differ from the host, or when no C compiler is found, since Go 1.20). You need a cross C toolchain |
| Static binaries | The binary links to `libc` dynamically unless you work for it; "copy one file to a `scratch` container" stops working |
| Call overhead | Each call switches stacks and tells the scheduler; about **30 ns** per call on the test machine versus about 1 ns for a non-inlined Go call (Go 1.26 made the switch about 30% cheaper) |
| Safety | A bug in C (buffer overflow, use-after-free) crashes or corrupts the whole Go program. The race detector and GC cannot see into C |
| Tools | `go test -cover`, `pprof`, the race detector and debuggers see less of the program |
| Threads | A goroutine inside a C call holds its OS thread the whole time |

Check whether cgo is on:

```text
$ go env CGO_ENABLED
1
```

### 2.2 Hello, C

A Go file uses cgo when it imports the **pseudo-package `"C"`**. The comment **immediately above** `import "C"` (no blank line between them!) is the **preamble**: C code that is compiled with the package.

```go
package main

/*
#include <stdio.h>
#include <stdlib.h>

static void greet(const char *name) {
	printf("hello from C, %s\n", name);
	fflush(stdout); // see the edge case below
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	name := C.CString("Gopher") // a malloc'd copy in C memory
	defer C.free(unsafe.Pointer(name))

	C.greet(name)
	fmt.Println("back in Go")
}
```

Output:

```text
hello from C, Gopher
back in Go
```

Line by line:

- `import "C"` must be on its own line (not in a group with other imports), directly after the preamble.
- Everything declared in the preamble (functions, types, macros that are constants, variables) becomes available as `C.name`.
- `C.CString(s)` allocates C memory with `malloc` and **copies** the Go string into it, adding a terminating `\0`. Go's GC does not manage this memory: you **must** call `C.free`. `C.free` needs `#include <stdlib.h>`.
- `static` functions in the preamble are fine and common: they keep the C symbol private to this package.

**Edge case: missing C output.** Without the `fflush(stdout)`, this program prints only `back in Go` when its output goes to a pipe or a file (try `go run . | cat`). C's `stdout` is line-buffered on a terminal but fully buffered otherwise, and a Go program exits **without** running C's `exit` handlers, so C's buffer is never flushed. Flush in C, or write output from Go.

### 2.3 Type mapping

C types become distinct Go types under `C.`. Go never converts them implicitly: you write `C.int(x)` and `int(y)`.

| C | Go side | Notes |
| --- | --- | --- |
| `char`, `signed char`, `unsigned char` | `C.char`, `C.schar`, `C.uchar` | |
| `short`, `unsigned short` | `C.short`, `C.ushort` | |
| `int`, `unsigned int` | `C.int`, `C.uint` | |
| `long`, `unsigned long` | `C.long`, `C.ulong` | 8 bytes on linux/amd64, **4 on windows/amd64** |
| `long long` | `C.longlong`, `C.ulonglong` | |
| `float`, `double` | `C.float`, `C.double` | |
| `size_t` | `C.size_t` | |
| `int32_t`, `uint8_t`, ... (`<stdint.h>`) | `C.int32_t`, `C.uint8_t` | exact sizes: prefer these |
| `void *` | `unsafe.Pointer` | |
| `T *` | `*C.T` | |
| `struct tag` | `C.struct_tag` | fields keep their C names; a field named like a Go keyword gets a `_` prefix (`_type`) |
| `typedef struct {...} name` | `C.name` | |
| `union u` | `C.union_u` | appears as a **byte array** of the right size |
| `enum e` | `C.enum_e`; each constant `C.RED` | |
| fixed array `int a[4]` in a struct | `[4]C.int` | |
| `sizeof(T)` | `C.sizeof_T`, `C.sizeof_struct_tag` | constant |
| function pointer | `*[0]byte` | Go cannot call it directly; call it through a C helper |
| macro constant `#define N 10` | `C.N` | only simple constant macros work |

Converting data across the boundary:

| Function | Direction | Copies? | Who frees |
| --- | --- | --- | --- |
| `C.CString(string) *C.char` | Go → C | yes | you, with `C.free` |
| `C.CBytes([]byte) unsafe.Pointer` | Go → C | yes | you, with `C.free` |
| `C.GoString(*C.char) string` | C → Go | yes (until `\0`) | C side still owns the original |
| `C.GoStringN(*C.char, C.int) string` | C → Go | yes (exactly `n` bytes, may include `\0`) | |
| `C.GoBytes(unsafe.Pointer, C.int) []byte` | C → Go | yes | |
| `unsafe.Slice((*T)(p), n)` | C → Go | **no**: a Go slice that views C memory | must not outlive the C memory |

A tour of the common conversions:

```go
package main

/*
#cgo LDFLAGS: -lm
#include <errno.h>
#include <math.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
	int32_t x;
	int32_t y;
	double  weight;
} point;

enum color { RED, GREEN = 5, BLUE };

static double dist(point a, point b) {
	double dx = a.x - b.x, dy = a.y - b.y;
	return sqrt(dx*dx + dy*dy);
}

static int checked_div(int a, int b) {
	if (b == 0) { errno = EDOM; return 0; }
	return a / b;
}

static void fill(uint8_t *buf, size_t n) {
	for (size_t i = 0; i < n; i++) buf[i] = (uint8_t)(i * 3);
}

static char *make_msg(void) {
	char *s = malloc(6);
	memcpy(s, "hi\0yo", 6); // a NUL in the middle
	return s;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	// Numbers: C types are distinct Go types, so convert explicitly.
	var n C.int = 41
	fmt.Println(int(n)+1, C.sizeof_int, C.sizeof_long)

	// Structs: a typedef'd struct is C.point; a plain struct tag would be C.struct_tag.
	a := C.point{x: 0, y: 0}
	b := C.point{x: 3, y: 4, weight: 1.5}
	fmt.Println(float64(C.dist(a, b)), C.sizeof_point)

	// Enums are constants.
	fmt.Println(C.RED, C.GREEN, C.BLUE)

	// errno comes back as a second result, typed syscall.Errno.
	q, err := C.checked_div(10, 0)
	fmt.Println(q, err)
	q, err = C.checked_div(10, 3)
	fmt.Println(q, err)

	// Passing Go memory to C: a pointer to a Go slice's first element.
	buf := make([]byte, 5)
	C.fill((*C.uint8_t)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)))
	fmt.Println(buf)

	// C memory back into Go: copy it, then free it.
	msg := C.make_msg()
	defer C.free(unsafe.Pointer(msg))
	fmt.Printf("%q %q\n", C.GoString(msg), C.GoStringN(msg, 5))
	fmt.Println(C.GoBytes(unsafe.Pointer(msg), 3))

	// C.CBytes copies Go bytes into C memory (you must free it).
	cb := C.CBytes([]byte{1, 2, 3})
	defer C.free(cb)
	fmt.Println(unsafe.Slice((*byte)(cb), 3))
}
```

Output:

```text
42 4 8
5 16
0 5 6
0 numerical argument out of domain
3 <nil>
[0 3 6 9 12]
"hi" "hi\x00yo"
[104 105 0]
[1 2 3]
```

**errno.** Any C function can be called in two-result form `r, err := C.f(...)`. `err` is the C `errno` as a `syscall.Errno` when it is non-zero after the call, else `nil`. C functions that do not use `errno` leave it untouched, so only use this form for functions documented to set it. A `void` C function in two-result form returns `_, err`.

### 2.4 `#cgo` directives: compiler and linker flags

Lines starting with `#cgo` in the preamble set flags for the C compiler and linker. They can be restricted to some platforms with build-constraint words:

```go
/*
#cgo CFLAGS: -O2 -DNDEBUG -I${SRCDIR}/include
#cgo LDFLAGS: -L${SRCDIR}/lib -lfoo -lm
#cgo linux LDFLAGS: -ldl
#cgo darwin,arm64 CFLAGS: -DAPPLE_SILICON
#cgo pkg-config: sqlite3 libpng
#include "foo.h"
*/
import "C"
```

| Directive | Purpose |
| --- | --- |
| `CFLAGS`, `CPPFLAGS`, `CXXFLAGS`, `FFLAGS` | flags for the C / preprocessor / C++ / Fortran compilers |
| `LDFLAGS` | linker flags: `-l` libraries, `-L` search paths |
| `pkg-config: pkgs...` | ask `pkg-config` for both sets of flags |
| `${SRCDIR}` | replaced by the absolute path of the package directory: use it for vendored headers and libraries |
| `noescape name` (Go 1.24+) | promise that C function `name` does not keep Go pointers it receives |
| `nocallback name` (Go 1.24+) | promise that C function `name` never calls back into Go |

Environment variables add flags for the whole build: `CGO_CFLAGS`, `CGO_LDFLAGS`, `CC` (which C compiler), `CXX`. For security, `go build` only allows a safe list of flags in `#cgo` lines; others need `CGO_CFLAGS_ALLOW` (a regular expression).

**More than a preamble.** Any `.c`, `.h`, `.s` (with `S` upper-case for C-preprocessed assembly), `.cpp`, `.cc`, `.m` (Objective-C) or `.f` files in the package directory are compiled automatically when the package uses cgo. Large C code belongs in those files, not in the preamble. C++ code is reachable only through `extern "C"` functions.

### 2.5 Calling Go from C: `//export`

Mark a Go function with `//export Name` and C code can call it. cgo writes the C declaration into a generated header `_cgo_export.h`.

Rule: **in a file that uses `//export`, the preamble may contain only declarations, not definitions** (the preamble is copied into two C files, and two definitions would collide at link time). Put the C definitions into a `.c` file. A full example, three files in one directory:

`walk.h`:

```c
#include <stdint.h>

// Calls back into Go for each number in [0, n), passing the opaque handle back.
void each(int n, uintptr_t handle);
```

`walk.c`:

```c
#include "walk.h"
#include "_cgo_export.h" // declares the Go functions marked //export

void each(int n, uintptr_t handle) {
	for (int i = 0; i < n; i++) {
		goVisit(handle, i);
	}
}
```

`main.go`:

```go
package main

/*
#include "walk.h"
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
)

// Collector is a normal Go value that C must not hold a pointer to.
type Collector struct {
	seen []int
}

//export goVisit
func goVisit(h C.uintptr_t, i C.int) {
	c := cgo.Handle(h).Value().(*Collector) // get the Go value back from the handle
	c.seen = append(c.seen, int(i)*int(i))
}

func main() {
	c := &Collector{}
	h := cgo.NewHandle(c) // an integer that stands for c
	defer h.Delete()      // otherwise c is never garbage collected

	C.each(5, C.uintptr_t(h))
	fmt.Println(c.seen)
}
```

```text
$ go run .
[0 1 4 9 16]
```

Notes:

- `//export goVisit` must be written exactly like that: no space after `//`, and the Go name must match.
- Exported functions may use C types and Go types that have a C equivalent (`int`, `float64`, `unsafe.Pointer`, `*C.char`...). Go strings, slices, maps and interfaces are passed as special structs (`GoString`, `GoSlice`) declared in `_cgo_export.h`; avoid them in long-lived C code.
- Callbacks are much slower than normal calls (the C thread must enter the Go scheduler).
- A Go `panic` must not unwind through C frames: recover in the exported function or the program crashes.

### 2.6 `runtime/cgo.Handle`: passing Go values through C

C code often accepts a `void *userdata` that it hands back in a callback. You **cannot** pass a Go pointer to C and let C keep it (see 2.7). The solution is `cgo.Handle` (Go 1.17+), used in the example above:

| Call | Meaning |
| --- | --- |
| `h := cgo.NewHandle(v)` | stores `v` in a global table, returns an integer `uintptr` id |
| `h.Value()` | looks `v` up again (panics if `h` was deleted) |
| `h.Delete()` | removes `v` from the table; afterwards `v` can be garbage collected |

Each `NewHandle` returns a new id even for the same value. Forgetting `Delete` is a memory leak.

### 2.7 The pointer passing rules

The Go GC must stay in control of Go memory. The rules (from the `cmd/cgo` docs):

1. **Go code may pass a Go pointer to C** if the Go memory it points to **does not contain any Go pointers** (unless those are **pinned**, Go 1.21+). Passing `&buf[0]` of a `[]byte` is fine; passing `&s` where `s` has a `*int` field is not.
2. **C code must not keep a copy of a Go pointer** after the call returns (unless the memory is pinned, and only until it is unpinned).
3. **Go memory passed to C must not be modified by C to hold Go pointers.**
4. **C memory may hold Go values only if they contain no Go pointers.** Store a `cgo.Handle` instead.
5. A Go function called by C (`//export`) **must not return a Go pointer** (unless pinned).
6. When passing a pointer to an element of a slice or array, the rule covers the **whole** backing array, not just that element.

The runtime checks rules 1 and 5 by default (`GODEBUG=cgocheck=1`), cheaply, at each call. A violation is a panic:

```go
package main

/*
#include <stdint.h>

typedef struct {
	int64_t *values; // a pointer inside the struct
	int      n;
} vec;

static int64_t total(vec *v) {
	int64_t s = 0;
	for (int i = 0; i < v->n; i++) s += v->values[i];
	return s;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	nums := []int64{1, 2, 3, 4}
	// v is Go memory that contains a Go pointer (to nums' array). Not allowed!
	v := C.vec{values: (*C.int64_t)(unsafe.Pointer(&nums[0])), n: C.int(len(nums))}
	fmt.Println(C.total(&v))
}
```

```text
$ go run .
panic: runtime error: argument of cgo function has Go pointer to unpinned Go pointer

goroutine 1 [running]:
...
```

**Fix 1: pin the inner pointer** with `runtime.Pinner` (Go 1.21+). A pinned object stays at the same address and is not freed until `Unpin`:

```go
package main

/*
#include <stdint.h>

typedef struct {
	int64_t *values;
	int      n;
} vec;

static int64_t total(vec *v) {
	int64_t s = 0;
	for (int i = 0; i < v->n; i++) s += v->values[i];
	return s;
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

func main() {
	nums := []int64{1, 2, 3, 4}

	var pinner runtime.Pinner
	pinner.Pin(&nums[0]) // pins the whole backing array
	defer pinner.Unpin()

	v := C.vec{values: (*C.int64_t)(unsafe.Pointer(&nums[0])), n: C.int(len(nums))}
	fmt.Println(C.total(&v))
}
```

Output:

```text
10
```

**Fix 2: allocate in C.** Allocate the array with `C.malloc`, fill it, free it afterwards. C memory never moves and the GC ignores it.

Stronger checking: `GOEXPERIMENT=cgocheck2 go build` checks every pointer **write** into C memory too (slow; for debugging). `GODEBUG=cgocheck=0` turns the checks off (do not do this to "fix" a panic: the bug is still there).

### 2.8 Threads, blocking and performance

- While a goroutine runs C code, it **occupies an OS thread** that the scheduler cannot use for other goroutines. The scheduler notices and starts another thread so `GOMAXPROCS` goroutines can still run Go code. 1,000 goroutines blocked in slow C calls means about 1,000 OS threads.
- C libraries that use **thread-local state** (OpenGL, some GUI toolkits, some database drivers) must always be called from the same OS thread: call `runtime.LockOSThread()` in the goroutine that uses them (and often from `main` via `init`).
- C code that starts its own threads can call `//export`ed Go functions from them; the runtime attaches those threads on the fly (slower first call).
- Signals: C libraries that install signal handlers can conflict with the Go runtime; see `os/signal` docs ("Go programs that use cgo").

**Measure the overhead.** A benchmark on the test machine (Go 1.27, amd64):

| Call | Time per op | Allocations |
| --- | --- | --- |
| Go function (not inlined) | ~1 ns | 0 |
| Trivial C function `cadd(a, b)` via cgo | ~31 ns | 0 |
| C sum of a 16-element Go slice | ~87 ns | 1 (the slice escapes to the heap) |
| same, with `#cgo noescape csum` | ~42 ns | 0 |

The lesson: **do more work per call**. Calling C once per element of a million-element array is slow; passing the whole array once is fast.

`#cgo noescape` and `#cgo nocallback` (Go 1.24+) let you tell the compiler facts it cannot prove: by default, any Go pointer passed to C is assumed to escape (so it is heap-allocated). With `noescape`, the compiler can keep it on the stack:

```go
/*
#cgo noescape csum
#cgo nocallback csum
static long csum(const long *p, int n) {
	long s = 0;
	for (int i = 0; i < n; i++) s += p[i];
	return s;
}
*/
import "C"
```

```text
$ go build -gcflags=-m .
./c.go:18:13: make([]C.long, n) does not escape   // with noescape
./c.go:23:13: make([]C.long, n) escapes to heap   // without
```

If your promise is false (C keeps the pointer, or calls back into Go), the result is memory corruption or a crash. `nocallback` violations are detected at run time and panic.

### 2.9 Building: `CGO_ENABLED`, cross-compiling, static binaries

| Situation | What to do |
| --- | --- |
| Want a pure-Go, static binary (e.g. for `FROM scratch`) | `CGO_ENABLED=0 go build`. `net` then uses the pure-Go DNS resolver and `os/user` reads `/etc/passwd` |
| Force the pure-Go resolver but keep cgo | `go build -tags netgo`, or `GODEBUG=netdns=go` at run time |
| Cross-compile a cgo program | set `CGO_ENABLED=1` and `CC` to a cross compiler (`CC=aarch64-linux-gnu-gcc GOARCH=arm64`), or use `zig cc` |
| Static binary **with** cgo on Linux | `go build -ldflags '-linkmode external -extldflags "-static"'` with a static libc (musl is easiest) |
| See the generated files | `go tool cgo main.go` writes them into `_obj/` |
| See C compiler commands | `go build -x` |
| Package must build without cgo too | Provide a `//go:build !cgo` fallback file |

Since Go 1.20, `CGO_ENABLED` defaults to `0` on systems with no C compiler in `PATH`. That is why the same code may build with cgo on your laptop and without it in a minimal CI image.

### 2.10 Common mistakes

| Mistake | Symptom | Fix |
| --- | --- | --- |
| Blank line between the preamble and `import "C"` | the preamble is ignored: `could not determine what C.free refers to` | no blank line |
| `import ("C"; "fmt")` grouped | same as above | `import "C"` on its own line |
| Forgetting `C.free` after `C.CString`/`C.CBytes` | memory leak invisible to Go's profiler | `defer C.free(unsafe.Pointer(p))` |
| Passing Go memory that contains Go pointers | `cgo argument has Go pointer to unpinned Go pointer` | `runtime.Pinner`, C memory, or `cgo.Handle` |
| C keeps a Go pointer for later | random crashes after GC | `cgo.Handle`, or copy into C memory |
| Definitions in the preamble of a file with `//export` | `multiple definition of ...` at link time | move definitions to a `.c` file |
| C output missing in logs | C `stdout` buffer never flushed | `fflush(stdout)` in C |
| Calling C per element in a hot loop | ~30 ns overhead each | batch: one call for many elements |
| Using `C.long` for 64-bit data | 32-bit on Windows | `C.int64_t` |
| Expecting `go build` in CI (no gcc) to use cgo | silently builds the non-cgo variant | check `go env CGO_ENABLED`; install a compiler |
| Panicking inside an `//export` function | crash with a confusing C stack | `recover` at the boundary, return an error code |

### 2.11 Practice

1. Call `strlen` and `toupper` (from `<string.h>`, `<ctype.h>`) from Go to uppercase a Go string, freeing every C allocation.
2. Write a C function that takes a callback and `void *userdata` (like `qsort_r`). Pass a `cgo.Handle` as userdata and implement the callback in Go.
3. Benchmark one cgo call per element versus one call for the whole slice, for 10,000 `float64` values.
4. Reproduce the `unpinned Go pointer` panic, then fix it twice: once with `runtime.Pinner`, once with `C.malloc`.
5. Build your program with `CGO_ENABLED=0` and explain the error you get. Add a `//go:build !cgo` fallback so the package builds both ways.

---

## 3. Reading Go assembly

### 3.1 Why read assembly at all?

You rarely **write** assembly in Go. But **reading** what the compiler produced answers questions that no other tool answers directly:

- Was this function **inlined**?
- Is there a **bounds check** in my hot loop?
- Does this value **escape** to the heap (a call to `runtime.newobject` / `mallocgc`)?
- Did the compiler combine four byte loads into one 32-bit load?
- Why is this version 2x slower than that one?

It also helps you read the standard library (`crypto`, `math/big`, `runtime`, `internal/bytealg` have hand-written `.s` files) and stack traces from crashes.

### 3.2 The tools

| Command | Shows |
| --- | --- |
| `go build -gcflags=-S .` | assembly for the **main module's** packages, printed during compilation (add `-l` to disable inlining so small functions stay visible) |
| `go build -gcflags='all=-S' .` | for every package, including the standard library (huge) |
| `go tool compile -S file.go` | one file, without `go build` |
| `go tool objdump -s 'main.add$' ./bin` | disassembly of the **final binary**, after linking, with machine-code bytes and addresses |
| `go tool objdump -S -s 'main.add$' ./bin` | interleaves Go source lines |
| `go build -gcflags=-m .` | inlining and escape decisions (`-m=2` for reasons) |
| `go build -gcflags=-d=ssa/check_bce/debug=1 .` | every remaining bounds check |
| `GOSSAFUNC=add go build .` | writes `ssa.html`: every compiler pass for function `add`, side by side |
| `GOARCH=arm64 go build -gcflags=-S .` | assembly for another CPU (cross compilation works without any setup) |
| [Compiler Explorer](https://godbolt.org) | the same, in the browser, for many Go versions |

`-S` output comes from the compiler (before linking), so calls show symbol names and addresses start at 0. `objdump` shows the real addresses and the final instructions.

### 3.3 The Plan 9 assembler syntax, in one table

Go uses its own assembler syntax, inherited from the Plan 9 operating system. It is **the same family of syntax for every CPU**, which surprises people coming from Intel or AT&T syntax:

| Feature | Go (Plan 9) | Intel syntax |
| --- | --- | --- |
| Operand order | **source, destination**: `MOVQ $1, AX` | `mov rax, 1` (dest first) |
| Size suffix | `MOVB` 1, `MOVW` 2, `MOVL` 4, `MOVQ` 8 bytes | from register name |
| Registers | `AX`, `BX`, ... `R8`-`R15` (no `R`/`E` prefixes), `X0`-`X15` for SSE | `rax`, `eax`, ... |
| Immediate | `$42` | `42` |
| Memory | `8(AX)` = address `AX+8`; `(AX)(CX*8)` = `AX + CX*8` | `[rax+8]`, `[rax+rcx*8]` |
| Comparison | `CMPQ BX, $2` then `JLS` means "jump if BX <= 2 (unsigned)" | `cmp rbx, 2` / `jbe` |

Pseudo-registers (they are not real CPU registers, the assembler maps them):

| Name | Meaning |
| --- | --- |
| `FP` | frame pointer for **arguments**: `a+0(FP)` is argument `a` at offset 0 |
| `SP` | the local stack frame: `x-8(SP)` (with a name) is a local variable |
| `SB` | "static base": global symbols, `main.add(SB)`, `runtime.panicBounds(SB)` |
| `PC` | program counter, for jumps |

On amd64, Go also reserves **`R14` for the current goroutine** (`g`) and uses `R15` as a temporary in some code.

### 3.4 Walkthrough 1: a tiny function

```go
package main

func add(a, b int) int {
	return a + b
}
```

```text
$ go build -gcflags='-S -l' .
main.add STEXT nosplit size=4 align=0x0 args=0x10 locals=0x0 funcid=0x0
	0x0000 00000 (main.go:3)	TEXT	main.add(SB), NOSPLIT|NOFRAME|ABIInternal, $0-16
	0x0000 00000 (main.go:3)	FUNCDATA	$0, gclocals·g5+hNtRBP6YXNjfog7aZjQ==(SB)
	0x0000 00000 (main.go:3)	FUNCDATA	$1, gclocals·g5+hNtRBP6YXNjfog7aZjQ==(SB)
	0x0000 00000 (main.go:3)	FUNCDATA	$5, main.add.arginfo1(SB)
	0x0000 00000 (main.go:3)	FUNCDATA	$6, main.add.argliveinfo(SB)
	0x0000 00000 (main.go:3)	PCDATA	$3, $1
	0x0000 00000 (main.go:4)	ADDQ	BX, AX
	0x0003 00003 (main.go:4)	RET
	0x0000 48 01 d8 c3                                      H...
```

(File paths are shortened to `main.go` in all listings in this section; the compiler prints absolute paths.)

Reading it:

| Piece | Meaning |
| --- | --- |
| `STEXT nosplit size=4` | a text (code) symbol, 4 bytes of machine code, no stack-growth check |
| `0x0000 00000 (main.go:3)` | offset in hex, offset in decimal, source line |
| `TEXT main.add(SB)` | start of function `main.add` |
| `NOSPLIT\|NOFRAME\|ABIInternal` | flags: no stack check, no frame pointer setup, uses the register-based calling convention |
| `$0-16` | **frame size 0** bytes, **16 bytes of arguments** (two 8-byte ints; results are not counted in this case because of register ABI, see below) |
| `FUNCDATA`, `PCDATA` | tables for the GC and the stack unwinder (which slots hold pointers, argument liveness). Skip them when reading |
| `ADDQ BX, AX` | `AX = AX + BX` (source first!) |
| `RET` | return; the result is in `AX` |
| `48 01 d8 c3` | the raw machine code bytes |

The **register ABI** (`ABIInternal`, Go 1.17+ on amd64, 1.18+ on arm64 and others): integer arguments and results are passed in registers, in this order on amd64:

```text
AX, BX, CX, DI, SI, R8, R9, R10, R11      (integers, pointers)
X0 - X14                                  (floats)
```

So `a` arrives in `AX`, `b` in `BX`, and the result goes back in `AX`. A slice argument takes three registers (pointer, length, capacity), a string two, an interface two. Arguments that do not fit are passed on the stack.

The same function on arm64 (`GOARCH=arm64 go build -gcflags='-S -l' .`):

```text
	TEXT	main.add(SB), LEAF|NOFRAME|ABIInternal, $0-16
	ADD	R1, R0, R0
	RET	(R30)
```

Arguments are in `R0`, `R1`; `ADD R1, R0, R0` means `R0 = R0 + R1`.

### 3.5 Walkthrough 2: a loop

```go
func sum(s []int) int {
	total := 0
	for _, v := range s {
		total += v
	}
	return total
}
```

```text
	TEXT	main.sum(SB), NOSPLIT|NOFRAME|ABIInternal, $0-24
	MOVQ	AX, main.s+8(FP)       // spill the pointer (debug info only)
	XORL	CX, CX                 // i = 0
	XORL	DX, DX                 // total = 0
	JMP	18                     // jump to the loop condition
	ADDQ	(AX)(CX*8), DX         // 11: total += s.ptr[i]   (8-byte elements)
	INCQ	CX                     // i++
	CMPQ	BX, CX                 // 18: compare len(s) with i
	JGT	11                     //     if len > i, loop again
	MOVQ	DX, AX                 // result in AX
	RET
```

The slice arrives as `AX` (pointer), `BX` (length), `CX` (capacity, unused, immediately reused for `i`). There is **no bounds check** in the loop: the compiler proved `i < len(s)` from the loop condition. `XORL CX, CX` is the usual way to set a register to zero (shorter than `MOVQ $0, CX`; writing a 32-bit register also clears the upper half).

### 3.6 What to look for

#### Bounds checks

```go
func third(s []int) int {
	return s[2]
}
```

```text
	TEXT	main.third(SB), NOSPLIT|ABIInternal, $8-24
	PUSHQ	BP
	MOVQ	SP, BP
	MOVQ	AX, main.s+16(FP)
	CMPQ	BX, $2                  // len(s) vs 2
	JLS	21                      // if len <= 2 (unsigned): go to the panic
	MOVQ	16(AX), AX              // load s[2]  (offset 2*8)
	POPQ	BP
	RET
	CALL	runtime.panicBounds(SB) // 21: index out of range
```

A `CMP` + conditional jump + `CALL runtime.panicIndex`/`panicBounds`/`panicSlice...` is a bounds check. (The runtime function names change between Go versions; Go 1.27 uses `runtime.panicBounds`.) List them all with the `check_bce` flag:

```go
package main

import "fmt"

func load4(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func load4Hint(b []byte) uint32 {
	_ = b[3] // one bounds check here proves b[0..3] are all in range
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func main() {
	b := []byte{1, 2, 3, 4}
	fmt.Println(load4(b), load4Hint(b))
}
```

Output:

```text
67305985 67305985
```

```text
$ go build -gcflags='-d=ssa/check_bce/debug=1' .
./main.go:6:17: Found IsInBounds
./main.go:6:32: Found IsInBounds
./main.go:6:50: Found IsInBounds
./main.go:6:69: Found IsInBounds
./main.go:10:7: Found IsInBounds
```

`load4` has four checks; `load4Hint` has one. And the assembly of `load4Hint` shows something better still: with all four indexes proven safe, the compiler merged four byte loads, shifts and ORs into **one** 32-bit load:

```text
	CMPQ	BX, $3
	JLS	19                      // the single bounds check
	MOVL	(AX), AX                // four bytes at once
	POPQ	BP
	RET
```

This is the trick `encoding/binary.LittleEndian.Uint32` uses.

#### The stack-growth check (function prologue)

```go
type P struct{ X, Y int }

func newP() *P {
	return &P{1, 2}
}
```

```text
	TEXT	main.newP(SB), ABIInternal, $40-0
	CMPQ	SP, 16(R14)                       // compare SP with g.stackguard0
	JLS	58                                // not enough stack: grow it
	PUSHQ	BP
	MOVQ	SP, BP
	SUBQ	$32, SP                           // reserve the frame
	MOVL	$16, AX                           // size of P
	LEAQ	type:main.P(SB), BX               // type descriptor
	MOVL	$1, CX
	CALL	runtime.mallocgcSmallNoScanSC2(SB) // heap allocation!
	MOVQ	$1, (AX)                          // p.X = 1
	MOVQ	$2, 8(AX)                         // p.Y = 2
	ADDQ	$32, SP
	POPQ	BP
	RET
	CALL	runtime.morestack_noctxt(SB)       // 58: grow the stack...
	JMP	0                                 // ...and start the function again
```

- `CMPQ SP, 16(R14)` + `JLS` + `CALL runtime.morestack_noctxt` is the **stack-growth check**: goroutine stacks start small (a few KB) and grow by copying. `R14` holds the current `g`; `16(R14)` is its stack guard. Functions marked `NOSPLIT` (small leaf functions, or with `//go:nosplit`) skip it.
- `CALL runtime.mallocgc...` (or `runtime.newobject` in older versions) means a **heap allocation**: `&P{...}` escaped because it is returned. `-gcflags=-m` says the same thing in words: `&P{...} escapes to heap`.
- `PUSHQ BP; MOVQ SP, BP` sets up the frame pointer (Go keeps frame pointers on amd64 and arm64, which makes profiling cheap).

#### Other patterns

| You see | It means |
| --- | --- |
| `CALL runtime.gcWriteBarrier...` after a `CMPL runtime.writeBarrier(SB), $0` | storing a pointer into the heap while the GC is running |
| `CALL runtime.convT64`, `runtime.convTstring` | a value is being boxed into an interface (often an allocation) |
| `MOVQ 24(AX), CX; CALL CX` | a call through a function pointer: an interface method call (the itab's method table) or a closure |
| `CALL runtime.panicdivide`, `runtime.panicshift` | division by zero / negative shift checks |
| `TESTB AL, (AX)` | a nil check: touching `*AX` makes it fault if `AX` is nil |
| `XCHGL AX, AX` / `NOP` after a panic call | padding so the return address stays inside the function |
| `CALL runtime.duffzero` / `duffcopy` | zeroing or copying a large block of memory |
| a function missing from `-S` output | it was inlined everywhere (and removed); build with `-gcflags=-l` to see it |

### 3.7 `go tool objdump`: the final binary

```text
$ go build -gcflags=-l -o app .
$ go tool objdump -s 'main.third$' app
TEXT main.third(SB) /tmp/asm1/main.go
  main.go:15		0x47db40		55			PUSHQ BP
  main.go:15		0x47db41		4889e5			MOVQ SP, BP
  main.go:15		0x47db44		4889442410		MOVQ AX, 0x10(SP)
  main.go:16		0x47db49		4883fb02		CMPQ BX, $0x2
  main.go:16		0x47db4d		7606			JBE 0x47db55
  main.go:16		0x47db4f		488b4010		MOVQ 0x10(AX), AX
  main.go:16		0x47db53		5d			POPQ BP
  main.go:16		0x47db54		c3			RET
  main.go:16		0x47db55		e846d7ffff		CALL runtime.panicBounds(SB)
```

Differences from `-S`: real addresses, Intel-style condition names (`JBE` = `JLS`), hex offsets, and only what the linker kept. The `-s` argument is a regular expression; anchor it with `$` or you also get `main.third.func1` and friends. Useful with `pprof`: `go tool pprof -disasm=third` shows the same listing annotated with **profile samples per instruction**.

### 3.8 Writing assembly (briefly)

Hand-written assembly lives in `.s` files next to a Go file that **declares** the function without a body:

`add.go`:

```go
package main

import "fmt"

// Add is implemented in add_amd64.s.
func Add(a, b int64) int64

// Sum is implemented in add_amd64.s.
func Sum(xs []int64) int64

func main() {
	fmt.Println(Add(40, 2))
	fmt.Println(Sum([]int64{1, 2, 3, 4}))
	fmt.Println(Sum(nil))
}
```

`add_amd64.s` (the `_amd64` suffix is an implicit build constraint):

```asm
#include "textflag.h"

// func Add(a, b int64) int64
TEXT ·Add(SB), NOSPLIT, $0-24
	MOVQ a+0(FP), AX
	MOVQ b+8(FP), BX
	ADDQ BX, AX
	MOVQ AX, ret+16(FP)
	RET

// func Sum(xs []int64) int64
TEXT ·Sum(SB), NOSPLIT, $0-32
	MOVQ xs_base+0(FP), SI
	MOVQ xs_len+8(FP), CX
	XORQ AX, AX
loop:
	TESTQ CX, CX
	JZ   done
	ADDQ (SI), AX
	ADDQ $8, SI
	DECQ CX
	JMP  loop
done:
	MOVQ AX, ret+24(FP)
	RET
```

```text
$ go run .
42
10
0
```

What is going on:

- `·Add` (with a **middle dot**, U+00B7) means "`Add` in the current package". The Go file provides the signature; the assembler provides the body.
- Hand-written assembly uses **ABI0**, the old **stack-based** calling convention: arguments and results are read and written at offsets from `FP`. The linker generates a small wrapper so Go code (which uses `ABIInternal`, registers) can call it.
- `$0-24`: frame size 0, 24 bytes of arguments **and results** (`a`, `b`, `ret`, 8 bytes each). For `Sum`, a slice is 3 words (base, len, cap) plus 8 for the result = 32.
- Names like `a+0(FP)` must match the Go parameter names. Slice parts are `xs_base`, `xs_len`, `xs_cap`; string parts `s_base`, `s_len`; an unnamed result is `ret`.
- `NOSPLIT` skips the stack check; only safe for tiny frames.
- `go vet` (the `asmdecl` analyzer) checks offsets and sizes against the Go declaration. A wrong offset is caught:

```text
$ go vet .
add_amd64.s:8:1: [amd64] Add: invalid offset ret+8(FP); expected ret+16(FP)
```

Rules for real projects:

1. Always provide a **pure-Go fallback**: `add_generic.go` with `//go:build !amd64` (and the same functions with bodies). Otherwise your package fails to build on arm64.
2. Use `//go:noescape` on the Go declaration when the assembly does not keep pointer arguments (section 4), or every pointer you pass escapes to the heap.
3. Assembly functions are **never inlined**, so a tiny assembly function is often **slower** than the Go version. Benchmark.
4. Assembly that calls Go functions or allocates must set up a proper frame and the stack maps (`GO_ARGS`, `NO_LOCAL_POINTERS`); keep assembly to leaf functions.
5. Consider [avo](https://github.com/mmcloughlin/avo), a Go library that generates assembly with register allocation and correct stack offsets. For SIMD, Go 1.26+ has the experimental `simd/archsimd` package (`GOEXPERIMENT=simd`), which may remove the need for assembly altogether.

### 3.9 Common mistakes

| Mistake | Result | Fix |
| --- | --- | --- |
| Reading `-S` without `-l` and not finding the function | it was inlined | `-gcflags='-S -l'`, or look at the caller |
| Reading operands Intel-style (dest first) | wrong conclusions | Plan 9: **source, destination** |
| Assuming results are on the stack (old blog posts) | confusion | Go 1.17+ passes args/results in registers (`ABIInternal`) |
| Optimizing from assembly without a benchmark | wasted time | benchmark first, then read assembly to explain the numbers |
| `.s` file without a fallback for other `GOARCH` | `missing function body` on arm64 | `//go:build !amd64` fallback file |
| Wrong `$frame-args` sizes or `FP` offsets | memory corruption | run `go vet` |
| Comparing assembly across Go versions | runtime function names change | note the Go version with every listing |

### 3.10 Practice

1. Compile `func max2(a, b int) int { if a > b { return a }; return b }` and `func max3(a, b int) int { return max(a, b) }` with `-S -l`. On Go 1.27 amd64 the first uses a branch (`JGE`), the second a conditional move (`CMOVQGT`). Why might a conditional move be faster for unpredictable data?
2. Write a loop that indexes `s[i+1]`. Use `check_bce` to find the check, then remove it with a hint or by changing the loop bounds.
3. Use `-gcflags=-m` and `-S` together to find a heap allocation in a function that returns a pointer, then change the function so the allocation disappears.
4. Compare `GOARCH=amd64` and `GOARCH=arm64` output for `sum` above. How does arm64 express `(AX)(CX*8)`?
5. Write `func Max(xs []int64) int64` in amd64 assembly with a Go fallback, check it with `go vet`, and benchmark it against the Go version.

---

## 4. Compiler directives and go:linkname <!-- #4-compiler-directives-and-golinkname -->

### 4.1 What a directive is

A **directive** is a comment that the Go toolchain reads as an instruction. It has a strict shape:

```go
//go:noinline
func f()  {}
```

- `//` followed **immediately** by `go:` and the name. **No space**: `// go:noinline` is an ordinary comment and is silently ignored.
- It must be on its own line, directly **before** the declaration it applies to (a doc comment may come before it; leave a `//` line between the doc text and the directive, as `gofmt` arranges).
- `gofmt` moves directives to the end of the doc comment block, and `go doc` hides them.
- Directives are not part of the Go language spec. They belong to the `gc` compiler and the `go` command. Many are intended **only for the runtime**, and the compiler rejects them elsewhere.

### 4.2 All the directives you will meet

**`go` command directives** (safe, common, covered elsewhere in this repo):

| Directive | Purpose | Where |
| --- | --- | --- |
| `//go:build expr` | build constraints: `//go:build linux && amd64` | top of file, before `package`, followed by a blank line (see 02.advanced/08.modules-in-depth) |
| `//go:generate cmd args` | commands run by `go generate` | anywhere in a `.go` file |
| `//go:embed pattern` | embed files into a `string`, `[]byte` or `embed.FS` variable | before a package-level `var`; needs `import "embed"` (or `_ "embed"`) |
| `//go:debug name=value` (Go 1.21+) | set a `GODEBUG` default for this program | in the `main` package, before `package main`; also in `_test.go` files |
| `//go:fix inline` (Go 1.26+) | tells `go fix` to replace calls to this function (or uses of a constant) by its body | before a func or const |

**Compiler directives that ordinary code may use:**

| Directive | Effect | Typical user |
| --- | --- | --- |
| `//go:noinline` | never inline this function | benchmarks, tests that need a real call, debugging |
| `//go:nosplit` | omit the stack-growth check | runtime, signal handlers, tiny assembly-adjacent code |
| `//go:noescape` | for a function **without a body** (assembly): its pointer arguments do not escape | assembly wrappers |
| `//go:norace` | do not instrument this function for the race detector | runtime-like code |
| `//go:nocheckptr` | do not add `checkptr` instrumentation to this function | code that knowingly breaks `unsafe` rules (rare) |
| `//go:uintptrescapes` | `uintptr` arguments of this function are treated as pointers that escape | `syscall`-like wrappers (pattern 4 in 1.4) |
| `//go:linkname local [target]` | link a local name to a symbol in another package | runtime, standard library, some low-level libraries |
| `//go:wasmimport module name` | declare a function imported from the WebAssembly host | `GOOS=wasip1`/`js` |
| `//go:wasmexport name` (Go 1.24+) | export a Go function to the WebAssembly host | WebAssembly modules |
| `//line file:line` | change the file and line reported for the following code | code generators |

**Runtime-only directives** (you will see them when reading `runtime` source; the compiler refuses most of them outside the runtime): `//go:systemstack`, `//go:nowritebarrier`, `//go:nowritebarrierrec`, `//go:yeswritebarrierrec`, `//go:notinheap` (now the `internal/runtime/sys.NotInHeap` type), `//go:cgo_import_dynamic`, `//go:cgo_unsafe_args` and other `//go:cgo_*` directives (generated by cgo).

### 4.3 `//go:noinline`

The compiler inlines small functions: it copies their body into the caller, which removes call overhead and lets other optimizations work across the boundary. `-gcflags=-m` shows the decisions:

```go
package main

import "fmt"

func small(x int) int { return x * 2 }

//go:noinline
func smallNoInline(x int) int { return x * 2 }

func main() {
	fmt.Println(small(1), smallNoInline(2))
}
```

Output:

```text
2 4
```

```text
$ go build -gcflags=-m .
./main.go:5:6: can inline small
./main.go:11:19: inlining call to small
./main.go:11:13: inlining call to fmt.Println
```

`smallNoInline` does not appear: the directive turned inlining off. When do you need it?

- **Benchmarks**: to measure a real call, or to stop the compiler from optimizing a benchmark away. (Since Go 1.24, `b.Loop()` already prevents the loop body from being optimized away, so this need is smaller.)
- **Tests** of stack traces, `runtime.Caller`, escape analysis, or allocation counts that depend on a real call.
- Never as a "performance tweak" without a benchmark: it almost always makes code slower.

Related: `-gcflags=-l` disables inlining for a whole build; `-gcflags=-m=2` explains why a function is **not** inlined (`function too complex: cost 95 exceeds budget 80`). With profile-guided optimization (PGO, `default.pgo`, Go 1.21+), hot functions get a larger budget.

### 4.4 `//go:nosplit`

Every normal function starts with the stack-growth check you saw in section 3.6. `//go:nosplit` removes it. The function then runs on whatever stack space is left, so the **linker** verifies that any chain of `nosplit` calls stays under a small fixed limit (about 800 bytes on amd64). Break it and the build fails:

```go
package main

//go:nosplit
//go:noinline
func big(i int) byte {
	var buf [4096]byte
	for j := range buf {
		buf[j] = byte(j * i)
	}
	return buf[i]
}

func main() {
	println(big(3))
}
```

Compile error:

```text
nosplit stack over 792 byte limit
grows 4112 bytes, calls runtime.panicBounds<1>
```

Full output:

```text
$ go build .
main.big: nosplit stack over 792 byte limit
main.big<1>
    grows 4112 bytes, calls runtime.panicBounds<1>
        grows 160 bytes, calls runtime.panicBounds64<1>
            grows 8 bytes, calls runtime.morestack<0>
            3488 bytes over limit
```

(Without `//go:noinline`, `big` is inlined into `main` and the directive has no effect: it only applies to the function as a separate symbol.) The runtime uses `nosplit` for code that runs while the stack **cannot** be grown (in signal handlers, during a goroutine switch, in the stack-growth code itself). Ordinary code never needs it.

### 4.5 `//go:noescape`

Escape analysis cannot look inside **assembly**. For a Go declaration without a body, the compiler must assume that every pointer argument escapes, so callers heap-allocate whatever they pass. `//go:noescape` is your promise that the assembly does not keep the pointers:

```go
//go:noescape
func Sum(xs []int64) int64 // body in sum_amd64.s
```

With the `Sum` assembly function from section 3.8 and a caller that does `xs := make([]int64, 4); Sum(xs)`:

```text
with //go:noescape:     ./add.go:11:12: make([]int64, 4) does not escape
without:                ./add.go:11:12: make([]int64, 4) escapes to heap
```

The directive is only allowed on functions without a body:

```go
package main

//go:noescape
func f(p *int) int { return *p }

func main() { x := 1; println(f(&x)) }
```

Compile error:

```text
can only use //go:noescape with external func implementations
```

If the promise is false (the assembly stores the pointer somewhere), the stack memory is reused while still referenced: memory corruption.

### 4.6 `//go:linkname`

`//go:linkname` connects a local Go name to a symbol in **another package**, ignoring export rules. It requires `import _ "unsafe"` in the file, as a reminder that it breaks the type and visibility system.

There are three forms:

| Form | Code | Meaning |
| --- | --- | --- |
| **Pull** | `//go:linkname localName other/pkg.remoteName` on a declaration **without a body** | "my `localName` is really `other/pkg.remoteName`" |
| **Push** | `//go:linkname localName other/pkg.remoteName` on a function **with a body** | "my implementation fills the body-less `remoteName` in another package" (how `runtime` provides `time.Sleep`, `sync.runtime_Semacquire`...) |
| **Handshake marker** | `//go:linkname localName` (one argument) on the definition | "other packages may pull this symbol" |

A pull of a runtime function that is officially allowed:

```go
package main

import (
	"fmt"
	_ "unsafe" // required for //go:linkname
)

//go:linkname nanotime runtime.nanotime
func nanotime() int64

func main() {
	a := nanotime()
	b := nanotime()
	fmt.Println(b >= a, a > 0)
}
```

Output:

```text
true true
```

Normally a declaration without a body causes `missing function body`; the `//go:linkname` directive is what makes the compiler accept it.

**The Go 1.23 restriction.** For years, popular libraries pulled private runtime functions with linkname. Every runtime refactor then broke them, and the Go team could not change its own internals. Since **Go 1.23 the linker refuses a pull of a standard-library symbol unless that symbol is marked with `//go:linkname` on its definition** (a handshake). Symbols that were widely used in open-source code at the time were grandfathered in and marked (`runtime.nanotime` is one). A new pull is rejected:

```go
package main

import (
	"fmt"
	_ "unsafe"
)

//go:linkname gcount runtime.gcount
func gcount() int32

func main() {
	fmt.Println(gcount())
}
```

```text
$ go run .
# example.com/prog
link: main: invalid reference to runtime.gcount
```

The linker flag `-ldflags=-checklinkname=0` turns the check off, "for debugging and experimenting purposes" only. Code that needs it is code that will break on some future Go release.

**Within your own module**, linkname still works between packages (no handshake required, but adding one documents intent). It is how you can share a function between two packages without making it part of the public API, though an `internal/` package is almost always the better design:

`internal/secret/secret.go`:

```go
package secret

import _ "unsafe"

// greet is unexported, but explicitly offered for linkname ("push" side).
//
//go:linkname greet
func greet(name string) string { return "hello, " + name }
```

`user/user.go`:

```go
package user

import (
	_ "example.com/prog/internal/secret" // make sure the package is linked in
	_ "unsafe"
)

// Greet has no body: the linker binds it to secret.greet ("pull" side).
//
//go:linkname Greet example.com/prog/internal/secret.greet
func Greet(name string) string
```

```text
$ go run .
hello, linker
```

Note the blank import: the linker only knows symbols from packages that are part of the build.

Risks of `//go:linkname`:

- No type checking across the link: if the signatures differ, you get memory corruption, not a compile error.
- The target can be renamed, removed or change its signature in any release.
- Inlining: if the target is inlined everywhere in its own package, the symbol might still exist, but behavior assumptions (locks held, state) are yours to get right.

### 4.7 `//go:debug`

Go keeps backward compatibility for behavior changes with **GODEBUG settings**. Each program gets defaults from the `go` line of its `go.mod`; a `//go:debug` directive in the main package overrides one setting for that program. Example: since Go 1.21, `panic(nil)` panics with a `*runtime.PanicNilError`; `panicnil=1` restores the old behavior:

```go
//go:debug panicnil=1

package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Printf("recovered %v (%T)\n", r, r)
	}()
	panic(nil)
}
```

Output:

```text
recovered <nil> (<nil>)
```

Without the directive the same program prints `recovered runtime error: panic called with nil argument (*runtime.PanicNilError)`. Rules:

- Only in a `main` package (and in test files); must come before the `package` clause.
- Since Go 1.23, `go.mod` and `go.work` can also hold `godebug` blocks.
- Settings are removed after some releases. Since Go 1.27, the `go` command still accepts a removed setting (such as `asynctimerchan`) in `//go:debug` or `go.mod` when it is set to its final default value, and **fails the build** when it asks for the old behavior.
- The environment variable `GODEBUG=panicnil=1` still overrides everything at run time.

### 4.8 `//line`

Code generators (`yacc`, template engines, `cgo` itself) use `//line` so that errors, panics and `runtime.Caller` point at the **original** source, not the generated file:

```go
package main

import (
	"fmt"
	"path/filepath"
	"runtime"
)

func main() {
	_, file, line, _ := runtime.Caller(0)
	fmt.Println(filepath.Base(file), line)
	where()
}

//line generated.tmpl:100
func where() {
	_, file, line, _ := runtime.Caller(0)
	fmt.Println(filepath.Base(file), line)
}
```

Output:

```text
main.go 10
generated.tmpl 101
```

The line **after** the directive is reported as line 100 of `generated.tmpl`, so the `runtime.Caller` call is line 101. Forms: `//line file:line`, `//line file:line:col`, `/*line file:line*/` (inline, applies to the next token). It is documented in the `cmd/compile` docs.

### 4.9 `//go:fix inline` (Go 1.26+)

Not a compiler directive but a **source annotation for `go fix`**. Library authors put it on a deprecated function whose body is just a call to the replacement; `go fix` then rewrites callers automatically:

```go
// Deprecated: use Sum instead.
//
//go:fix inline
func Add(a, b int) int { return Sum(a, b) }
```

```text
$ go fix -diff .
-	fmt.Println(Add(1, 2))
+	fmt.Println(Sum(1, 2))
```

It works for functions and constants, and across packages and modules. It is the safe, supported way to "move" an API; prefer it over keeping old names alive with linkname tricks.

### 4.10 Common mistakes

| Mistake | Result | Fix |
| --- | --- | --- |
| `// go:noinline` (space after `//`) | silently ignored | `//go:noinline` |
| Directive separated from the function by a blank line | ignored | directly above the declaration |
| `//go:linkname` without `import _ "unsafe"` | `//go:linkname only allowed in Go files that import "unsafe"` | add the blank import |
| New pull of a runtime internal | `link: ... invalid reference to runtime.x` (Go 1.23+) | find a public API; open an issue to request one |
| Signature mismatch on a linkname | memory corruption at run time | copy the exact signature, test with every Go release |
| `//go:noescape` on a function with a body | compile error | only for assembly-backed declarations |
| `//go:nosplit` on a function with a big frame | link error `nosplit stack over ... limit` | remove it; it is for the runtime |
| `//go:noinline` "to make it faster" | usually slower | benchmark; trust the compiler |
| `//go:debug` in a library package | ignored | only main packages and tests; set `godebug` in `go.mod` |
| `//go:build` after the `package` line | ignored | top of file, followed by a blank line |

### 4.11 Practice

1. Write a benchmark of a tiny function with and without `//go:noinline`. Explain the difference with `-gcflags=-m`.
2. Trigger the `nosplit stack over ... limit` linker error yourself, then make the frame smaller until it builds. Where exactly is the limit?
3. Use `//go:linkname` to pull `runtime.nanotime` and compare it with `time.Now().UnixNano()` in a benchmark. Then try to pull an unmarked runtime function and read the linker error.
4. Write a tiny code generator that emits Go code with `//line` directives pointing back to a `.tmpl` file, and make it panic to see the reported location.
5. Mark a function of your own as deprecated with `//go:fix inline` and run `go fix -diff` on a caller in another package.

---

## Summary

- `unsafe.Pointer` converts between any pointer types; `uintptr` is just a number the GC does not see. Only the **six documented patterns** are valid. Use `unsafe.Add`, `unsafe.Slice`, `unsafe.String`, `unsafe.StringData`, `unsafe.SliceData` (Go 1.17/1.20) instead of hand-written arithmetic and `reflect.SliceHeader`.
- `Sizeof`, `Alignof`, `Offsetof` are safe compile-time constants; order struct fields from largest to smallest to save padding.
- Test `unsafe` code with `go vet` and `-race` / `-gcflags=all=-d=checkptr`. Zero-copy string conversions are only safe when nobody writes the bytes.
- **cgo is not Go**: a C compiler, slower builds, ~30 ns per call, no cross-compiling by default, and C bugs crash Go. Free what `C.CString`/`C.CBytes` allocate. Never let C keep Go pointers: use `cgo.Handle` (Go 1.17+) or `runtime.Pinner` (Go 1.21+). `#cgo noescape/nocallback` (Go 1.24+) cut overhead when the promise is true.
- Read assembly with `-gcflags='-S -l'` and `go tool objdump`. Plan 9 syntax puts the **source first**. Look for `panicBounds` (bounds checks), `morestack` (stack check), `mallocgc`/`newobject` (heap allocations), `convT` (interface boxing). Arguments travel in registers (`AX`, `BX`, `CX`, ...) since Go 1.17.
- Hand-written assembly uses ABI0 (`a+0(FP)`), needs `go vet` (`asmdecl`), a pure-Go fallback, and usually `//go:noescape`.
- Directives start with `//go:` (no space). `noinline` for benchmarks and tests, `nosplit` and most others for the runtime only. `//go:linkname` pulls of standard library internals are blocked since Go 1.23 unless the target opts in. `//go:debug` sets GODEBUG defaults, `//line` fixes positions for generated code, `//go:fix inline` (Go 1.26+) migrates callers safely.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can list the six valid `unsafe.Pointer` patterns and say why storing a `uintptr` is wrong.
- [ ] You can call a C function with a Go string and free everything you allocated.
- [ ] You can explain the cgo pointer passing rules and fix an `unpinned Go pointer` panic.
- [ ] You can find a bounds check and a heap allocation in `-S` output.
- [ ] You know which compiler directives ordinary code may use and why `//go:linkname` is restricted.
- [ ] You have solved the practice questions in each section.

---

[← 05.reflection](../05.reflection/README.md) | [↑ 03.pro](../README.md) | [07.performance →](../07.performance/README.md)
