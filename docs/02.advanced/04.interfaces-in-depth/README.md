# Interfaces in depth

> **Level:** Intermediate · **Lessons:** 3 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. This topic goes deeper than [01.basics/13.interfaces](../../01.basics/13.interfaces/README.md), which covers declaring and satisfying interfaces, `any`, type assertions, type switches and embedding.

## Goal

Method sets, interface internals, the nil interface trap and interface design.

## Contents

- [Quick reference](#quick-reference)
- [1. Method sets and addressability](#1-method-sets-and-addressability)
  - [1.1 Method sets](#11-method-sets)
  - [1.2 Calling methods vs satisfying interfaces](#12-calling-methods-vs-satisfying-interfaces)
  - [1.3 Addressability](#13-addressability)
  - [1.4 The map element problem and its fixes](#14-the-map-element-problem-and-its-fixes)
  - [1.5 `range` copies](#15-range-copies)
  - [1.6 Method sets and embedding](#16-method-sets-and-embedding)
  - [1.7 Method values and method expressions](#17-method-values-and-method-expressions)
  - [1.8 Choosing receivers: the rules](#18-choosing-receivers-the-rules)
  - [1.9 Pointer methods in generic code](#19-pointer-methods-in-generic-code)
  - [1.10 Common mistakes](#110-common-mistakes)
  - [1.11 Practice](#111-practice)
- [2. Interface internals and the nil trap](#2-interface-internals-and-the-nil-trap)
  - [2.1 What an interface value looks like in memory](#21-what-an-interface-value-looks-like-in-memory)
  - [2.2 Method calls: dynamic dispatch](#22-method-calls-dynamic-dispatch)
  - [2.3 Boxing: when converting to an interface allocates](#23-boxing-when-converting-to-an-interface-allocates)
  - [2.4 Comparing interface values](#24-comparing-interface-values)
  - [2.5 The nil trap](#25-the-nil-trap)
  - [2.6 Avoiding the trap](#26-avoiding-the-trap)
  - [2.7 Methods on nil receivers can be useful](#27-methods-on-nil-receivers-can-be-useful)
  - [2.8 Type assertions and type switches under the hood](#28-type-assertions-and-type-switches-under-the-hood)
  - [2.9 Interfaces holding interfaces? No.](#29-interfaces-holding-interfaces-no)
  - [2.10 Common mistakes](#210-common-mistakes)
  - [2.11 Practice](#211-practice)
- [3. Interface design](#3-interface-design)
  - [3.1 Small interfaces](#31-small-interfaces)
  - [3.2 Define interfaces where they are used (consumer side)](#32-define-interfaces-where-they-are-used-consumer-side)
  - [3.3 Accept interfaces, return concrete types](#33-accept-interfaces-return-concrete-types)
  - [3.4 Do not design interfaces before you need them](#34-do-not-design-interfaces-before-you-need-them)
  - [3.5 Compile-time checks](#35-compile-time-checks)
  - [3.6 Optional interfaces: upgrade with a type assertion](#36-optional-interfaces-upgrade-with-a-type-assertion)
  - [3.7 Function types as interfaces: the adapter pattern](#37-function-types-as-interfaces-the-adapter-pattern)
  - [3.8 Wrapping and decorating through embedding](#38-wrapping-and-decorating-through-embedding)
  - [3.9 Sealed interfaces: an unexported method](#39-sealed-interfaces-an-unexported-method)
  - [3.10 Evolving interfaces without breaking users](#310-evolving-interfaces-without-breaking-users)
  - [3.11 Interfaces vs generics vs function values](#311-interfaces-vs-generics-vs-function-values)
  - [3.12 Naming](#312-naming)
  - [3.13 Common mistakes](#313-common-mistakes)
  - [3.14 Practice](#314-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| Rule | Detail |
| --- | --- |
| Method set of `T` | Methods with receiver `T` |
| Method set of `*T` | Methods with receiver `T` **and** `*T` |
| Calling a `*T` method on a `T` variable | Allowed if the variable is **addressable**: Go writes `(&v).M()` for you |
| Not addressable | Map elements, function results, literals (except `&T{}`), constants, values inside interfaces |
| Interface value | Two words: a type (or itab) pointer and a data pointer |
| `iface == nil` | True only if **both** words are nil |
| `==` on interfaces | Compares dynamic types, then values. **Panics** if the dynamic type is not comparable |
| Compile-time check | `var _ io.Writer = (*MyWriter)(nil)` |
| Design proverb | "The bigger the interface, the weaker the abstraction." |
| Design rule | Accept interfaces, return concrete types. Define interfaces where they are **used** |

---

## 1. Method sets and addressability

### 1.1 Method sets

Every type has a **method set**: the methods that can be called through it **and** that count for interface satisfaction. The rules from the Go spec:

| Type | Method set contains |
| --- | --- |
| `T` (not a pointer, not an interface) | All methods declared with receiver `T` |
| `*T` | All methods declared with receiver `T` **or** `*T` |
| An interface type | Its listed methods |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Value() int { return c.n } // receiver T
func (c *Counter) Inc()      { c.n++ }      // receiver *T

type Valuer interface{ Value() int }
type Incer interface{ Inc() }

func main() {
	var c Counter

	var _ Valuer = c  // OK: Value is in the method set of Counter
	var _ Valuer = &c // OK: *Counter has Value too
	var _ Incer = &c  // OK: Inc is in the method set of *Counter
	// var _ Incer = c // compile error: Counter does not implement Incer (method Inc has pointer receiver)

	fmt.Println("all good")
}
```

Output:

```text
all good
```

Why does `*T` get the `T` methods but not the other way round? From a pointer, Go can always reach the value (`*p`) and copy it. From a value stored inside an interface, Go has **no address** to give a pointer method: the interface holds its own private copy, and changing that copy would be invisible and surprising.

```go
package main

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

type Incer interface{ Inc() }

func main() {
	var i Incer = Counter{}
	i.Inc()
}
```

Compiler output:

```text
10:16: cannot use Counter{} (value of struct type Counter) as Incer value in variable declaration: Counter does not implement Incer (method Inc has pointer receiver)
```

### 1.2 Calling methods vs satisfying interfaces

The method set rule is strict for **interfaces**. For **direct calls**, Go is more relaxed: if `v` is addressable, `v.Inc()` is shorthand for `(&v).Inc()`, and if `p` is a pointer, `p.Value()` is shorthand for `(*p).Value()`.

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Value() int { return c.n }
func (c *Counter) Inc()      { c.n++ }

func main() {
	c := Counter{}
	c.Inc() // (&c).Inc(): c is a variable, so it is addressable
	c.Inc()

	p := &c
	fmt.Println(p.Value()) // (*p).Value()

	var np *Counter
	defer func() { fmt.Println("recovered:", recover()) }()
	np.Value() // (*np).Value(): dereferences nil -> panic
}
```

Output:

```text
2
recovered: runtime error: invalid memory address or nil pointer dereference
```

Note the last line: calling a **value** method through a **nil pointer** panics, because Go must copy `*np`. A **pointer** method on a nil pointer is fine as long as the method does not dereference it (see 2.7).

### 1.3 Addressability

A value is **addressable** if you can take its address with `&`. These are addressable:

| Addressable | Example |
| --- | --- |
| A variable | `x` |
| A pointer dereference | `*p` |
| A slice element | `s[i]` (always, even if `s` itself is not addressable) |
| A field of an addressable struct | `v.field`, `p.field` |
| An element of an addressable array | `arr[i]` when `arr` is a variable |
| A composite literal, **only** with `&` | `&Point{1, 2}` (special case) |

These are **not** addressable:

| Not addressable | Example | Why |
| --- | --- | --- |
| Map elements | `m["k"]` | The map may move its entries when it grows |
| Function and method results | `f()`, `getPoint().X` | Temporary values |
| Literals and constants | `Point{1, 2}.Inc()`, `42` | No storage |
| Values inside an interface | `i.(Counter)` result | Copy owned by the interface |
| String bytes | `s[0]` | Strings are immutable |
| Fields of a non-addressable struct | `m["k"].field`, `f().field` | The struct itself has no address |
| Array elements of a non-addressable array | `f()[0]` when `f` returns an array | Same reason |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func newCounter() Counter { return Counter{} }

func main() {
	m := map[string]Counter{"a": {}}
	m["a"].Inc()       // map element
	newCounter().Inc() // function result
	Counter{}.Inc()    // literal

	s := []Counter{{}}
	s[0].Inc() // OK: slice elements are addressable
	fmt.Println(s[0].n)
}
```

Compiler output:

```text
13:9: cannot call pointer method Inc on Counter
14:15: cannot call pointer method Inc on Counter
15:12: cannot call pointer method Inc on Counter
```

### 1.4 The map element problem and its fixes

You cannot call a pointer method on, or assign a field of, a map element of struct type. Three fixes:

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	// Fix 1: copy out, modify, store back.
	m1 := map[string]Counter{"a": {}}
	c := m1["a"]
	c.Inc()
	m1["a"] = c
	fmt.Println(m1["a"].n)

	// Fix 2: store pointers in the map.
	m2 := map[string]*Counter{"a": {}}
	m2["a"].Inc() // m2["a"] is a pointer value; no address needed
	m2["a"].n++   // field through a pointer: fine
	fmt.Println(m2["a"].n)

	// Fix 3: use an index into a slice.
	items := []Counter{{}}
	idx := map[string]int{"a": 0}
	items[idx["a"]].Inc()
	fmt.Println(items[0].n)
}
```

Output:

```text
1
2
1
```

### 1.5 `range` copies

`for _, v := range s` gives you a **copy** of each element. Pointer methods called on `v` change the copy:

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	cs := []Counter{{}, {}}

	for _, c := range cs {
		c.Inc() // increments a copy
	}
	fmt.Println(cs)

	for i := range cs {
		cs[i].Inc() // increments the element itself
	}
	fmt.Println(cs)
}
```

Output:

```text
[{0} {0}]
[{1} {1}]
```

### 1.6 Method sets and embedding

Promoted methods follow the same rules. Given `type Outer struct{ Inner }` or `struct{ *Inner }`:

| Outer embeds | Method set of `Outer` | Method set of `*Outer` |
| --- | --- | --- |
| `Inner` (value) | `Inner`'s value methods | `Inner`'s value **and** pointer methods |
| `*Inner` (pointer) | `Inner`'s value **and** pointer methods | `Inner`'s value **and** pointer methods |

```go
package main

import "fmt"

type Logger struct{ prefix string }

func (l Logger) Name() string      { return l.prefix }
func (l *Logger) SetName(s string) { l.prefix = s }

type Namer interface {
	Name() string
	SetName(string)
}

type ByValue struct{ Logger }    // embeds the value
type ByPointer struct{ *Logger } // embeds a pointer

func main() {
	var _ Namer = &ByValue{} // *ByValue has both methods
	// var _ Namer = ByValue{}              // compile error: SetName needs a pointer
	var _ Namer = ByPointer{&Logger{}} // ByPointer has both: the pointer is inside

	bp := ByPointer{&Logger{"a"}}
	bp2 := bp // copies the POINTER: both share one Logger
	bp2.SetName("b")
	fmt.Println(bp.Name()) // changed through the copy!

	bv := ByValue{Logger{"a"}}
	bv2 := bv // copies the Logger itself
	bv2.SetName("b")
	fmt.Println(bv.Name()) // unchanged
}
```

Output:

```text
b
a
```

Embedding a pointer gives the outer **value** type all methods, but every copy of the outer struct shares the same inner object. Choose on purpose.

### 1.7 Method values and method expressions

A **method value** `v.M` binds the receiver **at the moment it is evaluated**. For value receivers, it copies the value then:

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Show() string { return fmt.Sprint("n=", c.n) }
func (c *Counter) Inc()        { c.n++ }

func main() {
	c := Counter{n: 1}

	show := c.Show // copies c NOW (n=1)
	inc := c.Inc   // takes &c NOW
	inc()
	inc()
	fmt.Println(show(), c.Show()) // show still sees the old copy

	// Method expressions turn the receiver into the first parameter.
	f := Counter.Show    // func(Counter) string
	g := (*Counter).Inc  // func(*Counter)
	h := (*Counter).Show // value methods are in *Counter's method set too: func(*Counter) string
	g(&c)
	fmt.Println(f(c), h(&c))
}
```

Output:

```text
n=1 n=3
n=4 n=4
```

The same copy-at-evaluation rule applies to `defer c.Show()` and `go c.Show()`: the receiver is evaluated when the `defer` or `go` statement runs, not when the call happens.

### 1.8 Choosing receivers: the rules

| Use a pointer receiver when | Use a value receiver when |
| --- | --- |
| The method modifies the receiver | The type is small and immutable (like `time.Time`) |
| The struct is large (copying is expensive) | The type is a map, func or chan (already reference-like) |
| The struct contains a `sync.Mutex` or similar (must not be copied) | The type is a small basic type (`type Celsius float64`) |
| Other methods of the type use pointer receivers (be consistent) | You want values to satisfy interfaces without `&` |

**Do not mix** receivers on one type without a reason: it makes the method sets of `T` and `*T` differ, which is exactly what leads to "does not implement" errors. `go vet` warns about copying a type that contains a lock (`copylocks`).

### 1.9 Pointer methods in generic code

Method sets come back in generic code. If a constraint lists a method that has a **pointer receiver**, only `*T` satisfies it. To create a `T` and call pointer methods on it, use the pattern from [01.generics section 3.10](../01.generics/README.md#310-the-pointer-method-constraint-pattern):

```go
package main

import (
	"fmt"
	"strconv"
)

type Port struct{ n int }

func (p *Port) Parse(s string) error {
	n, err := strconv.Atoi(s)
	p.n = n
	return err
}

type Parser[T any] interface {
	*T
	Parse(string) error
}

// ParseAll creates T values and calls the *T method on each.
func ParseAll[T any, PT Parser[T]](in []string) ([]T, error) {
	out := make([]T, len(in))
	for i, s := range in {
		if err := PT(&out[i]).Parse(s); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func main() {
	ports, err := ParseAll[Port]([]string{"80", "443"})
	fmt.Println(ports, err)
}
```

Output:

```text
[{80} {443}] <nil>
```

### 1.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Storing a value in an interface when methods have pointer receivers | Store `&v` |
| Calling a pointer method on a map element | Store pointers, or copy-modify-store |
| Expecting `for _, v := range` to modify elements | Use the index: `s[i].M()` |
| Mixing value and pointer receivers on one type | Pick one, usually pointer for structs with state |
| Copying a struct that contains a `sync.Mutex` | Pass pointers; run `go vet` |
| Method value captured before the receiver changes | Remember it copies at evaluation time |

### 1.11 Practice

1. For each of these, decide if it compiles and why: `Counter{}.Inc()`, `(&Counter{}).Inc()`, `m[k].Inc()` with `map[string]*Counter`, `[]Counter{{}}[0].Inc()`.
2. Write a type with only pointer methods and show the three ways to make a map of them work.
3. Explain why `ByPointer` above satisfies `Namer` as a value, and what risk that brings.
4. Use `go vet` on a program that copies a struct containing `sync.Mutex`. Read the message.

---

## 2. Interface internals and the nil trap

### 2.1 What an interface value looks like in memory

An interface value is **two machine words** (16 bytes on 64-bit systems):

```text
non-empty interface (e.g. io.Reader)        empty interface (any)
┌──────────────┬──────────────┐             ┌──────────────┬──────────────┐
│ tab  *itab   │ data pointer │             │ _type *type  │ data pointer │
└──────┬───────┴──────┬───────┘             └──────┬───────┴──────┬───────┘
       │              └──> the value (copy)        │              └──> the value
       v                                           v
  itab: interface type, dynamic type,         type descriptor: size, kind,
        hash, method pointers [Read, ...]     hash, equality function ...
```

- The runtime calls these **`iface`** (non-empty interfaces) and **`eface`** (empty interface).
- An **itab** pairs an interface type with a concrete type and holds the method pointers. It is built once per pair and cached, so later conversions are cheap.
- The **data** word points to the value. Values that fit in a pointer and are themselves pointers (`*T`, maps, chans, funcs) are stored **directly** in the data word.

```go
package main

import (
	"fmt"
	"io"
	"unsafe"
)

func main() {
	var a any
	var r io.Reader
	var e error
	fmt.Println(unsafe.Sizeof(a), unsafe.Sizeof(r), unsafe.Sizeof(e))
}
```

Output:

```text
16 16 16
```

### 2.2 Method calls: dynamic dispatch

Calling `r.Read(p)` on an interface loads the itab, picks the `Read` slot, and calls it with the data pointer as receiver. That is one or two extra memory loads and an **indirect call**, which the compiler usually cannot inline. It is cheap, but in very hot loops the difference with a direct call can show up in benchmarks. When the compiler can prove the dynamic type (for example right after the assignment), it may **devirtualize** the call; profile-guided optimization (PGO, Go 1.21+) does this for hot call sites.

### 2.3 Boxing: when converting to an interface allocates

Putting a non-pointer value into an interface usually **copies it to the heap** (called *boxing*), because the data word must be a pointer. The runtime avoids the allocation in some cases:

```go
package main

import (
	"fmt"
	"testing"
)

type Big struct{ a, b, c, d int }

var sink any

//go:noinline
func box(v any) { sink = v }

func main() {
	i := 0
	strs := []string{"a", "b"}
	b := &Big{}

	fmt.Println("small int (0-255):", testing.AllocsPerRun(100, func() { i = (i + 1) % 200; box(i) }))
	fmt.Println("larger int:       ", testing.AllocsPerRun(100, func() { i++; box(i + 1000) }))
	fmt.Println("string:           ", testing.AllocsPerRun(100, func() { i++; box(strs[i%2]) }))
	fmt.Println("struct value:     ", testing.AllocsPerRun(100, func() { i++; box(Big{a: i}) }))
	fmt.Println("pointer:          ", testing.AllocsPerRun(100, func() { box(b) }))
	fmt.Println("constant:         ", testing.AllocsPerRun(100, func() { box(123456) }))
	fmt.Println("zero-size value:  ", testing.AllocsPerRun(100, func() { box(struct{}{}) }))
}
```

Output (Go 1.27, amd64; exact numbers are an implementation detail):

```text
small int (0-255): 0
larger int:        1
string:            1
struct value:      1
pointer:           0
constant:          0
zero-size value:   0
```

| No allocation | Allocation |
| --- | --- |
| Pointers, maps, chans, funcs (stored directly) | Most other non-constant values |
| Single-byte values and small integers 0 to 255 (a static table is used) | Structs, larger integers, strings, slices |
| Constants (stored in read-only data) | |
| Zero-size values | |
| Values that do not escape (escape analysis may keep them on the stack) | |

This is why `fmt.Println(x)` in a hot loop allocates, and why generic code (no boxing) can be faster than `any`-based code for value types.

### 2.4 Comparing interface values

Two interface values are equal if they have **identical dynamic types** and **equal dynamic values**, or are both nil. If the dynamic type is not comparable, `==` **panics at run time**:

```go
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func main() {
	var a, b any = 1, 1
	fmt.Println(a == b) // same type int, same value

	var c, d any = Celsius(10), Fahrenheit(10)
	fmt.Println(c == d) // different dynamic types: false, even though both are 10

	var e any = int64(1)
	fmt.Println(a == e) // int vs int64: false

	fmt.Println(any(nil) == nil, a == nil)

	defer func() { fmt.Println("panic:", recover()) }()
	var s1, s2 any = []int{1}, []int{1}
	fmt.Println(s1 == s2) // slices are not comparable
}
```

Output:

```text
true
false
false
true false
panic: runtime error: comparing uncomparable type []int
```

The same panic happens when an interface type is used as a **map key** with an uncomparable dynamic value:

```go
package main

import "fmt"

func main() {
	m := map[any]string{}
	m[1] = "int"
	m["1"] = "string"
	m[[2]int{1, 2}] = "array (comparable)"
	fmt.Println(len(m))

	defer func() { fmt.Println("panic:", recover()) }()
	m[[]int{1}] = "slice"
}
```

Output:

```text
3
panic: runtime error: hash of unhashable type []int
```

Comparing an interface value with a **concrete** value is allowed when the concrete type implements the interface: `err == io.EOF` compares as `err == error(io.EOF)`.

### 2.5 The nil trap

An interface is `nil` only when **both** words are nil. An interface that holds a **nil pointer** has a type word, so it is **not** nil:

```text
var p *MyErr = nil
var err error = p

   err
 ┌──────────────────┬────────────┐
 │ type: *MyErr     │ data: nil  │   err != nil  (type word is set)
 └──────────────────┴────────────┘

var err2 error = nil
 ┌──────────────────┬────────────┐
 │ type: nil        │ data: nil  │   err2 == nil
 └──────────────────┴────────────┘
```

```go
package main

import (
	"fmt"
	"os"
)

type MyErr struct{ msg string }

func (e *MyErr) Error() string { return e.msg }

func validate(ok bool) *MyErr { // BUG: concrete pointer type as result
	if !ok {
		return &MyErr{"invalid"}
	}
	return nil
}

func check(ok bool) error {
	return validate(ok) // converts (*MyErr)(nil) into a non-nil error
}

func main() {
	err := check(true)
	fmt.Println(err == nil)
	fmt.Printf("%T %v\n", err, err == (*MyErr)(nil))

	if err != nil {
		fmt.Println("this runs even though nothing failed")
	}

	// The same happens with other pointer types:
	var f *os.File
	var w any = f
	fmt.Println(w == nil)
}
```

Output:

```text
false
*main.MyErr true
this runs even though nothing failed
false
```

### 2.6 Avoiding the trap

1. **Return `error`, never a concrete error pointer type**, from functions:
   ```go
   func validate(ok bool) error { // the interface type
       if !ok {
           return &MyErr{"invalid"}
       }
       return nil // untyped nil -> nil interface
   }
   ```
2. **Do not store a possibly-nil pointer in an interface variable**; branch first:
   ```go
   var w io.Writer
   if f != nil {
       w = f
   }
   ```
3. If you truly must detect "interface holding a nil pointer", use reflection (rarely needed; usually a design smell):

```go
package main

import (
	"fmt"
	"reflect"
)

func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.Interface:
		return rv.IsNil()
	}
	return false
}

func main() {
	var p *int
	var m map[string]int
	fmt.Println(isNilValue(nil), isNilValue(p), isNilValue(m), isNilValue(0))
}
```

Output:

```text
true true true false
```

`reflect.Value.IsNil` **panics** for kinds that cannot be nil (like `int`), which is why the `switch` is needed.

The trap also applies to **every** interface, not only `error`: `io.Reader`, `http.Handler`, `any`. It shows up most with `error` because returning `nil` errors is so common.

### 2.7 Methods on nil receivers can be useful

A pointer method may be called on a nil pointer. Some types use this on purpose so that the zero value is useful:

```go
package main

import "fmt"

type Tree struct {
	Left, Right *Tree
	Val         int
}

// Sum works on a nil *Tree: an empty tree sums to 0.
func (t *Tree) Sum() int {
	if t == nil {
		return 0
	}
	return t.Val + t.Left.Sum() + t.Right.Sum()
}

func main() {
	var empty *Tree
	fmt.Println(empty.Sum())
	t := &Tree{Val: 1, Left: &Tree{Val: 2}, Right: &Tree{Val: 3}}
	fmt.Println(t.Sum())
}
```

Output:

```text
0
6
```

Because the interface holding `(*Tree)(nil)` has a type word, calling `Sum` through an interface also works: Go knows which method to call. This is why the nil trap is not "wrong": an interface holding a nil pointer really is a usable value of that type.

### 2.8 Type assertions and type switches under the hood

- `v, ok := i.(*T)` (concrete type): compares the type word with `*T`'s type descriptor. Very cheap.
- `v, ok := i.(io.Writer)` (interface type): must check that the dynamic type has the methods. The runtime caches the itab, so repeated assertions are fast, but it is more work than a concrete assertion.
- A type switch with many concrete cases compares type hashes; Go 1.22+ caches the case lookups for interface cases.

You almost never need to think about this, but it explains why asserting to a concrete type is the fastest way to get your value back.

### 2.9 Interfaces holding interfaces? No.

An interface value never holds another interface value: assigning an interface to another interface copies the **dynamic** type and value. That is why `%T` of an `any` that was assigned from an `error` prints the concrete type:

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	var err error = errors.New("x")
	var a any = err
	fmt.Printf("%T\n", a) // the concrete type, not "error"

	_, isErr := a.(error)
	fmt.Println(isErr)
}
```

Output:

```text
*errors.errorString
true
```

### 2.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Function result type `*MyErr` instead of `error` | Return `error` |
| `if v == nil` on an `any` that holds a nil pointer | Check before converting, or (rarely) use reflection |
| Using `==` on interfaces that may hold slices or maps | Use `reflect.DeepEqual`, or compare concrete values |
| Using `any` as a map key with slice values | Convert to a comparable key (string, array) first |
| Assuming boxing is free in hot paths | Benchmark; consider generics or concrete types |

### 2.11 Practice

1. Write a function `find(id int) *User` and a wrapper `lookup(id int) error` that hits the nil trap. Fix it in two different ways.
2. Predict the output of `fmt.Println(any(Celsius(1)) == any(float64(1)))`, then run it.
3. Use `testing.AllocsPerRun` to measure `fmt.Sprint(i)` for an `int`. Why does it allocate?
4. Write a `Tree` method that works on nil receivers and call it through an interface.

---

## 3. Interface design

### 3.1 Small interfaces

The most useful interfaces in Go have **one or two methods**: `io.Reader`, `io.Writer`, `fmt.Stringer`, `error`, `http.Handler`, `sort.Interface` (three). Small interfaces:

- are easy to implement, so many types satisfy them (files, buffers, network connections, gzip streams all satisfy `io.Reader`);
- are easy to fake in tests;
- combine through embedding (`io.ReadWriteCloser`).

> "The bigger the interface, the weaker the abstraction." (Go proverb)

If an interface has ten methods, ask whether its callers really use all ten. Usually each caller needs two or three.

### 3.2 Define interfaces where they are used (consumer side)

In Java you declare that a class implements an interface. In Go, satisfaction is **implicit**, so the **consumer** of a behaviour can define exactly the interface it needs, even for types from other packages that never heard of it:

```go
package main

import (
	"fmt"
	"strings"
)

// ---- package storage (the producer) exports a concrete type ----
type DB struct{ users map[int]string }

func NewDB() *DB                             { return &DB{users: map[int]string{1: "ann", 2: "bob"}} }
func (db *DB) GetUser(id int) (string, bool) { u, ok := db.users[id]; return u, ok }
func (db *DB) SaveUser(id int, name string)  { db.users[id] = name }
func (db *DB) DeleteUser(id int)             { delete(db.users, id) }
func (db *DB) Backup() error                 { return nil }

// ---- package greeting (the consumer) declares only what it needs ----
type userGetter interface {
	GetUser(id int) (string, bool)
}

func Greet(users userGetter, id int) string {
	name, ok := users.GetUser(id)
	if !ok {
		return "hello, stranger"
	}
	return "hello, " + strings.ToUpper(name[:1]) + name[1:]
}

// ---- a test fake is now trivial ----
type fakeUsers map[int]string

func (f fakeUsers) GetUser(id int) (string, bool) { u, ok := f[id]; return u, ok }

func main() {
	fmt.Println(Greet(NewDB(), 1))
	fmt.Println(Greet(fakeUsers{9: "zed"}, 9))
	fmt.Println(Greet(fakeUsers{}, 3))
}
```

Output:

```text
hello, Ann
hello, Zed
hello, stranger
```

`storage` exports a concrete `*DB`; it does not need to export an interface. `greeting` defines a one-method interface; its tests do not need a fake with five methods.

### 3.3 Accept interfaces, return concrete types

| Parameters | Results |
| --- | --- |
| Accept the **smallest interface** that does the job (`io.Reader`, not `*os.File`) | Return the **concrete type** (`*bytes.Buffer`, `*DB`) |
| Callers can pass anything that fits | Callers get all methods and fields, and can choose their own interface |

Exceptions to "return concrete types":

- `error`, always.
- When there are several implementations and choosing one is the function's job: `func Open(driver string) (Store, error)`, `crypto/sha256.New() hash.Hash`.
- When you must hide the implementation to keep freedom to change it.

### 3.4 Do not design interfaces before you need them

A common mistake ("interface pollution") is to define an interface for every type, next to the type, with one implementation:

```go
// Unnecessary: one implementation, defined by the producer, mirroring every method.
type UserService interface {
	Create(u User) error
	Get(id int) (User, error)
	Update(u User) error
	Delete(id int) error
	List() ([]User, error)
}

type userService struct{ ... }
func NewUserService() UserService { return &userService{} }
```

Problems: it hides the concrete type, every new method must be added in two places, and consumers depend on methods they do not use. **Start with a concrete type.** Add an interface when there is a second implementation or a consumer that needs to abstract over it (a test fake counts, but define it in the consumer).

### 3.5 Compile-time checks

When a type is **meant** to satisfy an interface, say so with a blank assignment. The build breaks as soon as a method signature drifts:

```go
package main

import (
	"fmt"
	"io"
)

type upperWriter struct{ w io.Writer }

func (u upperWriter) Write(p []byte) (int, error) {
	q := make([]byte, len(p))
	for i, b := range p {
		if 'a' <= b && b <= 'z' {
			b -= 'a' - 'A'
		}
		q[i] = b
	}
	return u.w.Write(q)
}

// Compile-time assertions: zero cost at run time.
var _ io.Writer = upperWriter{}
var _ io.Writer = (*upperWriter)(nil) // pointer form, if methods have pointer receivers

func main() {
	w := upperWriter{w: &builder{}}
	fmt.Fprintf(w, "hello %s\n", "gopher")
	fmt.Print(w.w.(*builder).s)
}

type builder struct{ s string }

func (b *builder) Write(p []byte) (int, error) { b.s += string(p); return len(p), nil }
```

Output:

```text
HELLO GOPHER
```

### 3.6 Optional interfaces: upgrade with a type assertion

A function can accept a small interface and check for a **bigger** one to use a faster or richer path. The standard library does this everywhere (`io.Copy` checks for `io.WriterTo` and `io.ReaderFrom`):

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

type Sizer interface{ Size() int64 }

// Length reads everything, unless r can tell its size directly.
func Length(r io.Reader) (int64, string) {
	if s, ok := r.(Sizer); ok {
		return s.Size(), "fast path"
	}
	n, _ := io.Copy(io.Discard, r)
	return n, "slow path"
}

func main() {
	fmt.Println(Length(strings.NewReader("hello"))) // *strings.Reader has Size()
	fmt.Println(Length(io.LimitReader(strings.NewReader("hello"), 3)))
}
```

Output:

```text
5 fast path
3 slow path
```

**The wrapper problem:** a wrapper type hides the optional methods of what it wraps. `io.LimitReader` wraps a `*strings.Reader`, but the wrapper has no `Size` method, so the fast path is lost. The same happens with `http.ResponseWriter` wrappers in middleware that hide `http.Flusher` or `http.Hijacker`. Fixes: forward the optional methods explicitly, implement `Unwrap()` (as `http.ResponseController` in Go 1.20+ expects), or avoid optional interfaces for behaviour that must not be lost.

### 3.7 Function types as interfaces: the adapter pattern

When an interface has one method, a **function type** can implement it, so callers may pass a plain function. `http.HandlerFunc` is the famous example:

```go
package main

import (
	"fmt"
	"strings"
)

type Transformer interface {
	Transform(string) string
}

// TransformFunc lets an ordinary function satisfy Transformer.
type TransformFunc func(string) string

func (f TransformFunc) Transform(s string) string { return f(s) }

func Apply(s string, ts ...Transformer) string {
	for _, t := range ts {
		s = t.Transform(s)
	}
	return s
}

type prefixer struct{ p string }

func (x prefixer) Transform(s string) string { return x.p + s }

func main() {
	out := Apply("  go  ",
		TransformFunc(strings.TrimSpace),
		TransformFunc(strings.ToUpper),
		prefixer{"lang: "},
	)
	fmt.Println(out)
}
```

Output:

```text
lang: GO
```

### 3.8 Wrapping and decorating through embedding

Embed an interface in a struct to wrap it and override only some methods. The rest are forwarded automatically:

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

// countingReader wraps any io.Reader and counts bytes.
type countingReader struct {
	io.Reader // forwards any method we do not override (only Read here)
	n         int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.n += n
	return n, err
}

func main() {
	cr := &countingReader{Reader: strings.NewReader("hello, world")}
	data, _ := io.ReadAll(cr)
	fmt.Println(string(data), cr.n)
}
```

Output:

```text
hello, world 12
```

Danger: if the embedded interface field is **nil**, calling a forwarded method panics with a nil pointer dereference. Always set it.

### 3.9 Sealed interfaces: an unexported method

Sometimes you want an interface that **only your package** can implement, for example a closed set of AST node kinds or message types. Add an unexported method:

```go
package main

import "fmt"

// Shape can only be implemented inside this package, because isShape is unexported.
type Shape interface {
	Area() float64
	isShape()
}

type Square struct{ S float64 }
type Circle struct{ R float64 }

func (Square) isShape()        {}
func (Circle) isShape()        {}
func (s Square) Area() float64 { return s.S * s.S }
func (c Circle) Area() float64 { return 3 * c.R * c.R }

func Describe(s Shape) string {
	switch v := s.(type) { // the set of cases is known and closed
	case Square:
		return fmt.Sprintf("square side %.0f", v.S)
	case Circle:
		return fmt.Sprintf("circle radius %.0f", v.R)
	}
	panic("unreachable")
}

func main() {
	fmt.Println(Describe(Square{2}), "|", Describe(Circle{1}))
}
```

Output:

```text
square side 2 | circle radius 1
```

Other packages can still **use** `Shape` values; they just cannot create new kinds. (They could embed `Square` in their own struct to "inherit" `isShape`; a sealed interface is a strong hint, not a wall.)

### 3.10 Evolving interfaces without breaking users

Adding a method to an exported interface **breaks every type outside your package that implements it**. Options:

| Need | Approach |
| --- | --- |
| A new capability | Define a **new** interface (`io.ReaderAt` next to `io.Reader`) and detect it with a type assertion (3.6) |
| A bigger interface for some users | Embed: `type ReadSeeker interface{ Reader; Seeker }` |
| Room to grow later | Return a concrete struct type instead of an interface (structs can gain methods without breaking anyone) |
| Users embed your interface in their structs | Adding a method then compiles for them, but calls to it panic on a nil embedded field; document it |

### 3.11 Interfaces vs generics vs function values

| You need | Use |
| --- | --- |
| Different types with different **behaviour** behind one API | Interface |
| The **same** code for many types, often with operators or containers | Generics ([01.generics](../01.generics/README.md)) |
| A single behaviour that callers provide | A function value (`func(T) bool`) or a one-method interface with a func adapter |
| A fixed, known set of types | Sealed interface + type switch |
| Values of different types in one collection | Interface |

### 3.12 Naming

- One-method interfaces: method name + `-er`: `Reader`, `Writer`, `Closer`, `Stringer`, `Formatter`, `Handler`.
- Do not prefix with `I` (`IReader`) or suffix with `Interface`.
- Use the standard names for standard behaviours: if your type has a `String() string`, it already satisfies `fmt.Stringer`; do not call it `ToString()`.

### 3.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| Exporting an interface next to its only implementation | Export the concrete type; let consumers define interfaces |
| Huge interfaces that mirror every method of a struct | Split by what each consumer needs |
| Returning interfaces from constructors by default | Return the concrete type |
| Adding methods to a published interface | Add a new interface and detect it |
| Wrappers that silently drop optional interfaces | Forward them, or use `Unwrap` |
| Mocking everything | Fake only at boundaries (network, disk, time); use real types elsewhere |

### 3.14 Practice

1. Take a struct with six methods used by three different functions. Write the minimal interface for each function.
2. Write `type LoggerFunc func(string)` that satisfies a one-method `Logger` interface, and use both a struct logger and a function logger.
3. Write a `ResponseWriter` wrapper that records the status code but still supports `http.Flusher` when the wrapped writer does.
4. Design a sealed `Event` interface for `Login`, `Logout` and `Purchase` events, and a `Handle(Event)` function with a type switch.

---

## Summary

- The method set of `T` has the value-receiver methods; `*T` has both. Interfaces use method sets strictly; direct calls auto-take `&v` when `v` is addressable.
- Map elements, function results, literals and values inside interfaces are **not** addressable. Store pointers or copy-modify-store.
- Method values and `defer`/`go` evaluate their receiver immediately. `range` gives copies.
- An interface value is two words: type (or itab) and data. Converting non-pointer values usually allocates.
- `==` on interfaces compares dynamic type and value, and panics on uncomparable dynamic types, including map keys.
- An interface holding a nil pointer is **not nil**. Return `error`, not `*MyErr`, and return a literal `nil`.
- Design small, consumer-side interfaces; accept interfaces and return concrete types; check satisfaction with `var _ I = (*T)(nil)`; use optional interfaces, func adapters, embedding and sealed interfaces where they fit.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can predict whether `T` or `*T` satisfies an interface by looking at the receivers.
- [ ] You can list five non-addressable expressions.
- [ ] You can draw an interface value holding a nil pointer and explain why it is not nil.
- [ ] You can explain "accept interfaces, return structs" and when to break it.
- [ ] You have solved the practice questions in each section.

---

[← 03.advanced-errors](../03.advanced-errors/README.md) | [↑ 02.advanced](../README.md) | [05.concurrency →](../05.concurrency/README.md)
