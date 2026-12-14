# Pointers

> **Level:** Beginner · **Lessons:** 3 · **Reading time:** ~40 min · Part of [01.basics](../README.md)
>
> **Go version:** examples target Go 1.27 (current stable). Features that need a newer Go are marked, for example *(Go 1.26+)*.

## Goal

Pointers, new vs make, and when to use pointers. After this topic you can read and write pointer code without fear, know exactly what can and cannot have its address taken, pick between `new`, `make` and `&T{}`, and decide when a pointer is the right tool and when a plain value is better.

## Lessons

| Folder | Lesson | Requires | Status |
| --- | --- | --- | --- |
| [01.pointers](01.pointers/README.md) | Pointers | 09.maps | done |
| [02.new-and-make](02.new-and-make/README.md) | new and make | 01.pointers | done |
| [03.when-to-use-pointers](03.when-to-use-pointers/README.md) | When to use pointers | 02.new-and-make | done |

## Contents

- [1. Pointers](#1-pointers)
  - [1.1 What is a pointer?](#11-what-is-a-pointer)
  - [1.2 & and *](#12--and-)
  - [1.3 The nil pointer](#13-the-nil-pointer)
  - [1.4 Pointers and functions](#14-pointers-and-functions)
  - [1.5 Pointers to structs and arrays](#15-pointers-to-structs-and-arrays)
  - [1.6 What can you take the address of?](#16-what-can-you-take-the-address-of)
  - [1.7 Comparing pointers](#17-comparing-pointers)
  - [1.8 Returning pointers to local variables](#18-returning-pointers-to-local-variables)
  - [1.9 Pointers to pointers](#19-pointers-to-pointers)
  - [1.10 No pointer arithmetic](#110-no-pointer-arithmetic)
- [2. new and make](#2-new-and-make)
  - [2.1 new](#21-new)
  - [2.2 make](#22-make)
  - [2.3 new vs make vs composite literals](#23-new-vs-make-vs-composite-literals)
- [3. When to use pointers](#3-when-to-use-pointers)
  - [3.1 Value semantics vs pointer semantics](#31-value-semantics-vs-pointer-semantics)
  - [3.2 Use a pointer when...](#32-use-a-pointer-when)
  - [3.3 Use a value when...](#33-use-a-value-when)
  - [3.4 Types that already contain pointers](#34-types-that-already-contain-pointers)
  - [3.5 Performance: stack, heap and escape analysis](#35-performance-stack-heap-and-escape-analysis)
  - [3.6 Decision table](#36-decision-table)
- [Quick reference](#quick-reference)
- [Common mistakes](#common-mistakes)
- [Edge cases and gotchas](#edge-cases-and-gotchas)
- [Summary](#summary)
- [Practice questions](#practice-questions)

---

## 1. Pointers

### 1.1 What is a pointer?

Every variable lives somewhere in memory. That place has an **address**. A **pointer** is a value that holds the address of another variable.

```
 x := 42           p := &x
 ┌──────────┐      ┌──────────────┐
 │    42    │ ◄─── │ 0xc000012345 │
 └──────────┘      └──────────────┘
  variable x        variable p (type *int)
```

- The type "pointer to `T`" is written `*T`. A `*int` can only point to an `int`, a `*string` only to a `string`.
- Through the pointer you can **read and change** the variable it points to, from anywhere that has the pointer.
- Go pointers are **safe**: there is no pointer arithmetic, the garbage collector keeps pointed-to values alive, and you can never get a pointer to freed memory.

Why does Go have pointers at all? Because Go passes **everything by value** (copies). A pointer is how you share one value instead of copying it, so that a function can change the caller's variable, or so that a big value is not copied.

### 1.2 & and *

Two operators do all the work:

| Operator | Name | Example | Meaning |
| --- | --- | --- | --- |
| `&x` | address-of | `p := &x` | "give me a pointer to `x`" |
| `*p` | dereference | `v := *p`, `*p = 5` | "the variable that `p` points to" |
| `*T` | pointer type | `var p *int` | "type: pointer to `T`" |

```go
package main

import "fmt"

func main() {
	x := 42
	p := &x // p has type *int and points to x

	fmt.Println(*p) // read x through p
	*p = 100        // write x through p
	fmt.Println(x)  // x changed

	x++
	fmt.Println(*p) // p always sees the current value of x

	fmt.Printf("%T\n", p)        // the type
	fmt.Println(p == &x)         // same address
	fmt.Printf("%v\n", p != nil) // a real pointer is not nil
}
```

Output:

```text
42
100
101
*int
true
true
```

> Printing a pointer with `fmt.Println(p)` or `%p` shows an address like `0xc000012345`. It changes on every run, so it is rarely useful except for debugging.

Pointers to structs, maps, slices and arrays print differently: `fmt` shows `&` followed by the contents, for example `&{Ana 30}`. That is just formatting; it is still a pointer.

### 1.3 The nil pointer

The zero value of every pointer type is `nil`: "points to nothing". Dereferencing a nil pointer **panics**:

```go
package main

import "fmt"

func main() {
	var p *int // nil
	fmt.Println(p == nil)
	fmt.Println(p) // printing a nil pointer is fine

	fmt.Println(*p) // reading through nil: panic
}
```

Output:

```text
true
<nil>
panic: runtime error: invalid memory address or nil pointer dereference
```

Guard against nil whenever a pointer might not be set:

```go
func describe(age *int) string {
	if age == nil {
		return "age unknown"
	}
	return fmt.Sprintf("age %d", *age)
}
```

This "nil means absent" pattern is one of the main uses of pointers. See [section 3.2](#32-use-a-pointer-when).

### 1.4 Pointers and functions

Go **always copies** arguments. A function that receives an `int` gets its own copy; changing it does not affect the caller. Pass a pointer to let the function change the caller's variable:

```go
package main

import "fmt"

func doubleValue(n int) {
	n *= 2 // changes the copy
}

func doublePointer(n *int) {
	*n *= 2 // changes the caller's variable
}

func swap(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	x := 10
	doubleValue(x)
	fmt.Println(x)

	doublePointer(&x)
	fmt.Println(x)

	a, b := 1, 2
	swap(&a, &b)
	fmt.Println(a, b)
}
```

Output:

```text
10
20
2 1
```

Important: **the pointer itself is also copied**. Inside the function, assigning a new address to the parameter does not change the caller's pointer. Only `*p = ...` reaches the caller.

```go
package main

import "fmt"

func repoint(p *int) {
	other := 999
	p = &other // only the local copy of the pointer changes
	_ = p
}

func main() {
	x := 1
	p := &x
	repoint(p)
	fmt.Println(*p, p == &x)
}
```

Output:

```text
1 true
```

Pointers also work as optional **out parameters**, though in Go it is usually clearer to return multiple values instead:

```go
// Prefer this...
func divmod(a, b int) (q, r int) { return a / b, a % b }

// ...over this.
func divmodOut(a, b int, q, r *int) { *q, *r = a/b, a%b }
```

### 1.5 Pointers to structs and arrays

With a pointer to a struct you can access fields directly with `.`. Go adds the `*` for you: `p.Name` means `(*p).Name`.

```go
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(u *User) {
	u.Age++ // same as (*u).Age++
}

func main() {
	u := User{Name: "Ana", Age: 30}
	p := &u

	fmt.Println(p.Name, (*p).Name) // both work
	birthday(p)
	birthday(&u)
	fmt.Println(u)
	fmt.Println(p) // fmt prints &{...} for a pointer to a struct

	// Taking the address of a composite literal is allowed and very common.
	q := &User{Name: "Bo", Age: 5}
	q.Age = 6
	fmt.Println(*q)
}
```

Output:

```text
Ana Ana
{Ana 32}
&{Ana 32}
{Bo 6}
```

Pointers to **arrays** get the same shortcut for indexing, `len`, slicing and `range`:

```go
package main

import "fmt"

func zero(a *[3]int) {
	for i := range a { // range works on *array
		a[i] = 0 // same as (*a)[i]
	}
}

func main() {
	arr := [3]int{1, 2, 3}
	p := &arr
	p[1] = 20
	fmt.Println(arr, len(p), p[:2])

	zero(p)
	fmt.Println(arr)
}
```

Output:

```text
[1 20 3] 3 [1 20]
[0 0 0]
```

There is **no** such shortcut for pointers to slices or maps: with `p *[]int` you must write `(*p)[0]` and `*p = append(*p, x)`.

### 1.6 What can you take the address of?

`&x` only works if `x` is **addressable**: it has a stable location in memory.

| Expression | Addressable? | Example |
| --- | --- | --- |
| Variable (local, global, parameter) | ✅ | `&x` |
| Field of an addressable struct | ✅ | `&u.Name` |
| Field through a pointer | ✅ | `&p.Name` |
| Element of a slice | ✅ (always) | `&s[0]` |
| Element of an addressable array | ✅ | `&arr[0]` |
| Dereferenced pointer | ✅ | `&*p` (that's just `p`) |
| Composite literal | ✅ **special case** | `&User{}`, `&[]int{1}`, `&[2]int{}` |
| Map element | ❌ | `&m["k"]` |
| Constant or literal number/string | ❌ | `&42`, `&"hi"` |
| Function call result | ❌ | `&f()` |
| Conversion result | ❌ | `&int64(x)` |
| String byte | ❌ | `&s[0]` when `s` is a `string` |
| Array element of a non-addressable array | ❌ | `&f()[0]` when `f` returns an array |

```go
// compile error
package main

func f() int { return 1 }

func main() {
	m := map[string]int{"a": 1}
	s := "hello"
	_ = &m["a"]
	_ = &42
	_ = &f()
	_ = &s[0]
}
```

```text
invalid operation: cannot take address of m["a"]
invalid operation: cannot take address of 42
invalid operation: cannot take address of f()
invalid operation: cannot take address of s[0]
```

So how do you get a pointer to a literal value, like `*int` pointing at `42`? Put it in a variable first, write a tiny helper, or *(Go 1.26+)* use `new` with an expression:

```go
package main

import "fmt"

// Before Go 1.26 this helper was everywhere.
func ptr[T any](v T) *T { return &v }

func main() {
	v := 42
	a := &v      // via a variable
	b := ptr(42) // via a generic helper
	c := new(42) // Go 1.26+: new accepts an expression
	fmt.Println(*a, *b, *c)
}
```

Output:

```text
42 42 42
```

### 1.7 Comparing pointers

Pointers of the same type can be compared with `==` and `!=`. Two pointers are equal if they point to **the same variable** (or are both nil). Comparing pointers never compares the values they point to.

```go
package main

import "fmt"

func main() {
	a, b := 5, 5
	p, q := &a, &b
	r := &a

	fmt.Println(p == q)   // different variables, even though values are equal
	fmt.Println(p == r)   // same variable
	fmt.Println(*p == *q) // compare the values instead

	var n1, n2 *int
	fmt.Println(n1 == n2, n1 == nil)
}
```

Output:

```text
false
true
true
true true
```

Pointers can be map keys (identity-based) and can be compared to `nil`. You cannot compare a `*int` to a `*int64`; the types differ.

### 1.8 Returning pointers to local variables

In C this is a classic bug. In Go it is **completely safe and normal**. The compiler notices that the variable outlives the function (it "escapes") and puts it on the heap. The garbage collector frees it when nothing points to it any more.

```go
package main

import "fmt"

type Counter struct{ n int }

func NewCounter(start int) *Counter {
	c := Counter{n: start} // local variable...
	return &c              // ...safe to return its address
}

func main() {
	c := NewCounter(10)
	c.n++
	fmt.Println(c.n)
}
```

Output:

```text
11
```

This is why "constructor" functions in Go are simply `func NewX(...) *X { return &X{...} }`.

### 1.9 Pointers to pointers

A pointer can point to another pointer: `**T`. You rarely need this. Its main use is when a function must change **which** thing the caller's pointer points to.

```go
package main

import "fmt"

func reset(pp **int) {
	fresh := 0
	*pp = &fresh // change the caller's pointer itself
}

func main() {
	x := 7
	p := &x
	pp := &p

	fmt.Println(**pp) // two dereferences reach x
	reset(pp)
	fmt.Println(*p, x) // p now points elsewhere; x unchanged
}
```

Output:

```text
7
0 7
```

In real code, returning the new pointer is almost always clearer than taking a `**T`.

### 1.10 No pointer arithmetic

In C, `p + 1` moves the pointer to the next element. **Go does not allow this.** `p++` on a pointer is a compile error. This rules out a whole family of memory bugs.

The `unsafe` package (`unsafe.Pointer`, `unsafe.Add`, `unsafe.Slice`) can do low-level memory tricks for system code, but as the name says, it bypasses Go's safety. Do not use it in normal programs.

---

## 2. new and make

Go has two built-in allocation functions with confusingly similar names. They do different jobs.

### 2.1 new

`new(T)` allocates a **zeroed** `T` and returns a **pointer** to it (`*T`). It works for any type.

```go
package main

import "fmt"

type Config struct {
	Port  int
	Debug bool
}

func main() {
	n := new(int) // *int pointing to 0
	*n = 5
	fmt.Println(*n)

	c := new(Config) // *Config pointing to Config{0, false}
	c.Port = 8080
	fmt.Println(*c)

	s := new([]int) // *[]int pointing to a NIL slice
	fmt.Println(*s == nil, len(*s))
	*s = append(*s, 1) // append works on the nil slice
	fmt.Println(*s)

	m := new(map[string]int) // *map pointing to a NIL map
	fmt.Println(*m == nil)   // (*m)["a"] = 1 would panic!
}
```

Output:

```text
5
{8080 false}
true 0
[1]
true
```

`new(T)` is exactly the same as:

```go
var tmp T
p := &tmp
```

**`new` with an expression** *(Go 1.26+)*. Since Go 1.26 the argument may also be an **expression**. `new(expr)` allocates a variable of the expression's type, initializes it with the value, and returns a pointer. This is handy for optional fields such as `*int` and `*string`:

```go
package main

import "fmt"

type Options struct {
	Name    *string
	Retries *int
}

func main() {
	opts := Options{
		Name:    new("server-1"), // *string
		Retries: new(3),          // *int
	}
	fmt.Println(*opts.Name, *opts.Retries)

	limit := new(int64(300)) // *int64; the conversion chooses the type
	fmt.Printf("%T %d\n", limit, *limit)
}
```

Output:

```text
server-1 3
*int64 300
```

> With an untyped constant, the default type is used: `new(3)` is `*int`, `new(3.0)` is `*float64`. Convert to pick another type. Your `go.mod` must say `go 1.26` or later to use this.

### 2.2 make

`make` only works for **three** types: **slices, maps and channels**. These types have an internal data structure that must be set up before use. `make` builds it and returns the ready-to-use value itself (**not** a pointer).

| Call | Result |
| --- | --- |
| `make([]T, len)` | slice with `len` zero elements, `cap == len` |
| `make([]T, len, cap)` | slice with `len` zero elements and room for `cap` |
| `make(map[K]V)` | empty, writable map |
| `make(map[K]V, hint)` | empty map with room for about `hint` keys |
| `make(chan T)` | unbuffered channel |
| `make(chan T, n)` | channel with a buffer of `n` |

```go
package main

import "fmt"

func main() {
	s := make([]int, 3, 10)
	m := make(map[string]bool)
	ch := make(chan int, 2)

	s[0] = 1
	m["ok"] = true
	ch <- 42

	fmt.Println(s, len(s), cap(s))
	fmt.Println(m)
	fmt.Println(<-ch, cap(ch))
}
```

Output:

```text
[1 0 0] 3 10
map[ok:true]
42 2
```

`make` with any other type does not compile:

```go
// compile error
package main

type Point struct{ X, Y int }

func main() {
	_ = make(int)
	_ = make(Point)
	_ = make(*[]int)
}
```

```text
invalid argument: cannot make int: type must be slice, map, or channel
invalid argument: cannot make Point: type must be slice, map, or channel
invalid argument: cannot make *[]int: type must be slice, map, or channel
```

### 2.3 new vs make vs composite literals

| | `new(T)` | `make(T, ...)` | `&T{...}` / `T{...}` |
| --- | --- | --- | --- |
| Works for | any type | slice, map, chan only | struct, array, slice, map |
| Returns | `*T` | `T` | `*T` / `T` |
| Contents | zero value | initialized, ready to use | the values you list |
| Can set initial values | only via `new(expr)` *(1.26+)* | length / capacity / buffer only | ✅ yes |

```go
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	// Three ways to get a *Point. The literal is the most common.
	p1 := new(Point)
	p2 := &Point{}
	p3 := &Point{X: 1, Y: 2}
	fmt.Println(*p1, *p2, *p3)

	// Three ways to get a usable map. The literal or make are common.
	m1 := make(map[string]int)
	m2 := map[string]int{}
	m3 := *new(map[string]int) // nil! NOT usable for writes
	fmt.Println(m1 != nil, m2 != nil, m3 != nil)

	// Slices
	s1 := make([]int, 0, 5) // empty, preallocated
	s2 := []int{}           // empty, non-nil
	var s3 []int            // nil
	fmt.Println(len(s1), cap(s1), s2 != nil, s3 == nil)
}
```

Output:

```text
{0 0} {0 0} {1 2}
true true false
0 5 true true
```

**Rules of thumb:**

- Need a **slice, map or channel**? Use `make` (or a literal).
- Need a **pointer to a struct**? Use `&T{...}`. It lets you set fields in the same step.
- Need a **pointer to a basic type** (`*int`, `*string`)? Use `new(value)` on Go 1.26+, otherwise a variable or helper.
- Plain `new(T)` is fine but less common; it reads well for zero-valued things like `new(sync.WaitGroup)` or `new(bytes.Buffer)`.

---

## 3. When to use pointers

### 3.1 Value semantics vs pointer semantics

When you pass or assign a value, Go copies it. With a pointer, only the address is copied and both sides **share** the same data.

```go
package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func depositValue(a Account, amt int) Account {
	a.Balance += amt // works on a copy
	return a         // so we must return it
}

func depositPointer(a *Account, amt int) {
	a.Balance += amt // works on the original
}

func main() {
	acc := Account{"Ana", 100}

	depositValue(acc, 50) // result ignored: acc unchanged
	fmt.Println(acc.Balance)

	acc = depositValue(acc, 50) // value style: reassign the result
	fmt.Println(acc.Balance)

	depositPointer(&acc, 50) // pointer style: changed in place
	fmt.Println(acc.Balance)
}
```

Output:

```text
100
150
200
```

Both styles are valid Go. Value semantics are easier to reason about (no one else can change your copy). Pointer semantics allow sharing and in-place updates.

### 3.2 Use a pointer when...

**1. The function must modify the caller's value.** As in `depositPointer` above.

**2. The value is large and copied often.** Copying a struct with dozens of fields or a big array on every call costs time. A pointer is one machine word (8 bytes on 64-bit).

**3. The value must be shared, and all users must see the same state.** For example a cache, a connection pool, a counter, a tree or linked-list node.

```go
package main

import "fmt"

type Node struct {
	Val  int
	Next *Node // recursive types need a pointer
}

func main() {
	list := &Node{1, &Node{2, &Node{3, nil}}}
	for n := list; n != nil; n = n.Next {
		fmt.Print(n.Val, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 2 3 
```

A struct cannot contain itself directly (`Next Node` would make the type infinitely large). A pointer breaks the cycle.

**4. You need "absent" to differ from "zero".** A plain `int` cannot say "not provided"; a `*int` can be `nil`. This is common in JSON, database rows and optional settings:

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Update struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}

func main() {
	var u Update
	_ = json.Unmarshal([]byte(`{"age": 0}`), &u)

	fmt.Println(u.Name == nil) // name was not sent
	fmt.Println(*u.Age)        // age was sent, and it is 0
}
```

Output:

```text
true
0
```

**5. The type must not be copied.** Types such as `sync.Mutex`, `sync.WaitGroup`, `bytes.Buffer` and `strings.Builder` break if copied after first use. Pass them (or structs containing them) by pointer. `go vet` warns about copying locks.

**6. Consistency with methods.** If some methods of a type need pointer receivers, it is customary to use pointers for that type everywhere (see [12.methods](../12.methods/README.md)).

### 3.3 Use a value when...

- The type is **small**: numbers, `bool`, `string`, `time.Time`, small structs like `Point{X, Y}`. Copying a few words is cheaper than a pointer plus a possible heap allocation.
- The value should be **immutable** from the function's point of view. A copy guarantees the caller's data is not changed.
- The type is used as a **map key** or compared with `==` by content.
- You want **concurrency safety by default**: goroutines with their own copies do not race.

> Do not use pointers "for speed" by reflex. For small structs, values are often **faster**, because they stay on the stack and avoid garbage-collector work. Measure with benchmarks (topic 16) when it matters.

### 3.4 Types that already contain pointers

Some types are small headers that already point to shared data. You almost never need a pointer to them:

| Type | What is copied | Pointer needed to... |
| --- | --- | --- |
| `map[K]V` | a pointer to the map | only to replace the whole map in the caller (rare) |
| `chan T` | a pointer to the channel | never in practice |
| `func(...)` | a pointer to the code + closure | never in practice |
| `[]T` slice | pointer + len + cap (3 words) | change the caller's **length** (e.g. `append`) |
| `string` | pointer + len (2 words) | never (strings are immutable) |
| interface | type + pointer (2 words) | almost never; **avoid `*any` / `*error`** |

The slice case is the subtle one. Changing **elements** through a slice parameter affects the caller, but `append` inside the function does not change the caller's slice length:

```go
package main

import "fmt"

func setFirst(s []int)        { s[0] = 99 }           // visible to caller
func addValue(s []int)        { s = append(s, 4) }    // NOT visible to caller
func addPointer(s *[]int)     { *s = append(*s, 4) }  // visible
func addReturn(s []int) []int { return append(s, 4) } // idiomatic

func main() {
	s := []int{1, 2, 3}
	setFirst(s)
	fmt.Println(s)

	addValue(s)
	fmt.Println(s)

	addPointer(&s)
	fmt.Println(s)

	s = addReturn(s)
	fmt.Println(s)
}
```

Output:

```text
[99 2 3]
[99 2 3]
[99 2 3 4]
[99 2 3 4 4]
```

The idiomatic Go style is the last one: **return the new slice**, just like the built-in `append` does.

### 3.5 Performance: stack, heap and escape analysis

- Local variables normally live on the **stack**, which is very cheap and freed automatically when the function returns.
- If a variable's address **escapes** (returned, stored in a global, captured by a goroutine, stored in an interface, too big...), the compiler puts it on the **heap**. Heap memory is managed by the garbage collector, which costs CPU.
- You do not choose; the compiler decides. You can see its decisions:

```text
$ go build -gcflags=-m ./...
./main.go:8:2: moved to heap: c
./main.go:14:13: ... argument does not escape
```

The practical lessons:

1. Returning a pointer to a local is safe, but usually means a heap allocation.
2. Passing a pointer *down* into a function (that does not store it) usually stays on the stack.
3. For small types, values are usually as fast or faster than pointers.
4. Only optimize after measuring.

### 3.6 Decision table

| Situation | Choose |
| --- | --- |
| Function must change the caller's variable | Pointer |
| Struct contains a `sync.Mutex` or other no-copy type | Pointer |
| Large struct (roughly > 64 bytes) passed around a lot | Pointer (measure) |
| Need "not set" distinct from zero value | Pointer (or a `(value, ok)` pair) |
| Recursive data structure (lists, trees) | Pointer |
| Small struct, numbers, strings, `time.Time` | Value |
| Map key, compared by content | Value |
| Slice, map, chan, func, interface | Value (they already share data) |
| Want to grow a caller's slice | Return the new slice |

---

## Quick reference

```go
var p *int // nil pointer
x := 10
p = &x  // address of x
*p = 20 // write through p (x is now 20)
v := *p // read through p

u := &User{Name: "Ana"} // pointer to a new struct literal
u.Name = "Bo"           // auto-dereference: (*u).Name

n := new(int)              // *int pointing to 0
m := new(42)               // *int pointing to 42 (Go 1.26+)
s := make([]int, 0, 8)     // slice ready to use
mp := make(map[string]int) // map ready to use
ch := make(chan int, 1)    // channel ready to use

if p != nil {
	fmt.Println(*p)
} // nil check before dereference
```

| Question | Answer |
| --- | --- |
| Zero value of a pointer | `nil` |
| Dereference nil | panic |
| Pointer arithmetic | not allowed (only via `unsafe`) |
| Return `&local` from a function | safe, it moves to the heap |
| `p.Field` on `*Struct` | auto-dereferenced |
| `p[i]` on `*[N]T` | auto-dereferenced |
| `p[i]` on `*[]T` or `*map` | not allowed: write `(*p)[i]` |
| `&m[k]` | not allowed |
| `&42` | not allowed; use `new(42)` (Go 1.26+) |
| `==` on pointers | compares addresses, not contents |

## Common mistakes

1. **Dereferencing a nil pointer.** Always check `p != nil` when a pointer can be unset, for example after a lookup in a `map[K]*T`.
2. **Thinking assigning to a pointer parameter changes the caller's pointer.** Only `*p = ...` reaches the caller.
3. **Using `new` for maps, slices or channels.** `new(map[string]int)` gives a pointer to a nil map. Use `make`.
4. **Pointer to the loop variable before Go 1.22.** In older Go, `for _, v := range xs { ptrs = append(ptrs, &v) }` stored the same address every time. Since Go 1.22 each iteration has a fresh `v` (only if your `go.mod` says `go 1.22` or later). Taking `&xs[i]` is still the clearest way to point at the element itself.
5. **Keeping a pointer into a slice and then appending.** If `append` reallocates, the pointer still refers to the **old** array (see Edge cases).
6. **Pointers to interfaces (`*error`, `*any`, `*io.Reader`).** Almost always wrong. Interfaces can already hold pointers.
7. **Using pointers for small values to "save memory".** It often costs more because of heap allocations and GC.
8. **Copying a struct that contains a mutex.** Pass it by pointer. `go vet` reports `passes lock by value`.
9. **Comparing pointers when you meant to compare values.** `p == q` checks identity; use `*p == *q`.

## Edge cases and gotchas

**Pointer into a slice, then append.** The pointer keeps pointing at the old backing array if `append` has to grow it:

```go
package main

import "fmt"

func main() {
	s := make([]int, 1, 1) // full: cap == len
	p := &s[0]

	s = append(s, 2) // no room: new array allocated, s moves
	*p = 100         // changes the OLD array only

	fmt.Println(s[0], *p)
}
```

Output:

```text
0 100
```

**Loop variable addresses (Go 1.22+).** Each iteration gets a new variable, so collected addresses differ. But they point to *copies*, not to the slice elements:

```go
package main

import "fmt"

func main() {
	xs := []int{1, 2, 3}
	var ptrs []*int
	for _, v := range xs {
		ptrs = append(ptrs, &v) // Go 1.22+: a fresh v each time
	}
	*ptrs[0] = 100
	fmt.Println(*ptrs[0], *ptrs[1], *ptrs[2], xs) // xs unchanged: v was a copy

	ptrs = ptrs[:0]
	for i := range xs {
		ptrs = append(ptrs, &xs[i]) // point to the real elements
	}
	*ptrs[0] = 100
	fmt.Println(xs)
}
```

Output:

```text
100 2 3 [1 2 3]
[100 2 3]
```

**Method calls on nil pointers can work.** Calling a method with a pointer receiver on a nil pointer does not panic by itself; it only panics if the method dereferences the receiver. See [12.methods](../12.methods/README.md).

**Nil pointer inside an interface is not a nil interface.** `var p *T = nil; var i any = p; i == nil` is `false`. This is a famous trap covered in topic 13 (interfaces) and 14 (errors).

**Pointers to zero-size values.** Pointers to distinct zero-size variables (like `struct{}` or `[0]int`) **may or may not** be equal. Never rely on their comparison.

**`&` on a composite literal creates a new variable every time.** `&Point{}` in a loop allocates a fresh struct on each iteration; two `&Point{}` are never equal.

**Dereferencing copies.** `v := *p` copies the whole value. Changing `v` later does not change `*p`.

**Struct field of a pointer that is nil.** `var u *User; u.Name` panics, even though it looks like plain field access.

**Pointer to array vs slice of the array.** `p := &arr` and `s := arr[:]` both share `arr`'s memory, but `p` has a fixed length in its type and `s` does not.

## Summary

- A pointer `*T` holds the address of a `T`. `&x` gets an address, `*p` reads or writes through it.
- The zero value is `nil`; dereferencing nil panics, so check first.
- Go passes everything by value. Pointers let functions change caller data and avoid copying large values.
- `p.Field` and `p[i]` (for arrays) dereference automatically; there is no pointer arithmetic.
- Only addressable things can have `&` applied; composite literals are a special allowed case. Map elements are never addressable.
- Returning a pointer to a local variable is safe; escape analysis moves it to the heap.
- `new(T)` gives a `*T` to a zero value (and `new(expr)` since Go 1.26). `make` creates ready-to-use slices, maps and channels, and returns them by value.
- Use pointers to mutate, to share, for large or no-copy types, for optional values and for recursive types. Use values for small, immutable, comparable data. Slices, maps, channels and funcs already share their data.

## Practice questions

1. What does this print?
   ```go
	a := 1
	p := &a
	q := p
	*q = 5
	fmt.Println(a, *p, p == q)
   ```
2. Write `func increment(counts map[string]*int, key string)` that increments the int a key points to, creating it if missing.
3. Why does `new(map[string]int)` not give you a usable map? What should you use instead?
4. Which of these compile: `&x`, `&m["k"]`, `&s[0]` for a slice `s`, `&s[0]` for a string `s`, `&Point{}`, `&len(s)`?
5. Write a `Stack` of ints using a linked list of `*node` with `Push`, `Pop` and `Len`.
6. Explain why appending in a function that takes `s []int` does not grow the caller's slice, and show two ways to fix it.
7. A struct `Server` has a `sync.Mutex` field. Why should `func handle(s Server)` be `func handle(s *Server)`?
8. On Go 1.26+, rewrite this using `new`: `n := 10; cfg.MaxConns = &n`.
9. You collected `&v` for every `v` in a `range` loop, then changed `*ptrs[0]`. Why did the slice you looped over stay the same?
10. When would you choose `*int` over `int` for a struct field that is decoded from JSON?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 09.maps](../09.maps/README.md) | [↑ 01.basics](../README.md) | [11.structs →](../11.structs/README.md)
