# Methods

> **Level:** Beginner · **Lessons:** 3 · **Reading time:** ~45 min · Part of [01.basics](../README.md)
>
> **Go version:** examples target Go 1.27 (current stable). Features that need a newer Go are marked, for example *(Go 1.27+)*.

## Goal

Methods, value vs pointer receivers, method values and expressions. After this topic you can attach behaviour to your own types, pick the right receiver kind every time, explain method sets, and pass methods around as ordinary function values.

## Lessons

| Folder | Lesson | Requires | Status |
| --- | --- | --- | --- |
| [01.methods](01.methods/README.md) | Methods | 11.structs | done |
| [02.value-vs-pointer-receivers](02.value-vs-pointer-receivers/README.md) | Value vs pointer receivers | 01.methods | done |
| [03.method-values-and-expressions](03.method-values-and-expressions/README.md) | Method values and expressions | 02.value-vs-pointer-receivers | done |

## Contents

- [1. Methods](#1-methods)
  - [1.1 What is a method?](#11-what-is-a-method)
  - [1.2 Methods vs functions](#12-methods-vs-functions)
  - [1.3 Which types can have methods?](#13-which-types-can-have-methods)
  - [1.4 Methods on non-struct types](#14-methods-on-non-struct-types)
  - [1.5 Naming rules](#15-naming-rules)
  - [1.6 The String method](#16-the-string-method)
  - [1.7 Defined types do not inherit methods (aliases do)](#17-defined-types-do-not-inherit-methods-aliases-do)
  - [1.8 Methods on generic types](#18-methods-on-generic-types)
  - [1.9 Generic methods (Go 1.27+)](#19-generic-methods-go-127)
- [2. Value vs pointer receivers](#2-value-vs-pointer-receivers)
  - [2.1 The difference](#21-the-difference)
  - [2.2 Automatic & and * when calling](#22-automatic--and--when-calling)
  - [2.3 When the automatic & fails](#23-when-the-automatic--fails)
  - [2.4 Method sets](#24-method-sets)
  - [2.5 Nil receivers](#25-nil-receivers)
  - [2.6 How to choose](#26-how-to-choose)
- [3. Method values and expressions](#3-method-values-and-expressions)
  - [3.1 Method values](#31-method-values)
  - [3.2 When the receiver is captured](#32-when-the-receiver-is-captured)
  - [3.3 Method expressions](#33-method-expressions)
  - [3.4 Practical uses](#34-practical-uses)
- [Quick reference](#quick-reference)
- [Common mistakes](#common-mistakes)
- [Edge cases and gotchas](#edge-cases-and-gotchas)
- [Summary](#summary)
- [Practice questions](#practice-questions)

---

## 1. Methods

### 1.1 What is a method?

A **method** is a function attached to a type. It has an extra parameter, the **receiver**, written in parentheses **before** the method name:

```
func (r Rect) Area() float64 { ... }
     ^^^^^^^^ ^^^^
     receiver method name
```

```go
package main

import "fmt"

type Rect struct {
	W, H float64
}

// Area is a method on Rect. r is the receiver.
func (r Rect) Area() float64 {
	return r.W * r.H
}

// Perimeter is another method on Rect.
func (r Rect) Perimeter() float64 {
	return 2 * (r.W + r.H)
}

func main() {
	r := Rect{W: 3, H: 4}
	fmt.Println(r.Area(), r.Perimeter()) // call with the dot syntax
}
```

Output:

```text
12 14
```

Key points:

- The receiver is just a parameter with a special position. Inside the method you use it like any other variable.
- **Receiver naming:** Go style uses a short name, usually one or two letters from the type name (`r` for `Rect`, `s` for `Server`), the **same** name in every method of the type. Never `this` or `self`.
- If the method does not use the receiver, you can omit its name: `func (Rect) Kind() string { return "rect" }`.
- Methods are declared at **package level**, outside any function, and usually right after the type.

### 1.2 Methods vs functions

A method is just syntax sugar over a function that takes the receiver as its first argument. These two do the same thing:

```go
func (r Rect) Area() float64 { return r.W * r.H } // method: r.Area()
func Area(r Rect) float64    { return r.W * r.H } // function: Area(r)
```

Why use methods then?

| Reason | Explanation |
| --- | --- |
| Interfaces | Only methods let a type satisfy an interface (topic 13). This is the big one. |
| Namespacing | `Circle.Area` and `Rect.Area` can both exist; two functions named `Area` cannot. |
| Discoverability | `r.` in an editor shows everything you can do with `r`. |
| Encapsulation | Methods in the same package can use unexported fields, and present a clean API. |
| Readability | `account.Deposit(10)` reads better than `Deposit(&account, 10)`. |

### 1.3 Which types can have methods?

You can declare methods on any **named type defined in the same package**, or on a pointer to such a type. That gives these rules:

| Receiver type | Allowed? | Why |
| --- | --- | --- |
| Your struct `T` or `*T` | ✅ | the common case |
| Your named non-struct type: `type Celsius float64`, `type IDs []int`, `type Handler func()` | ✅ | any named type works |
| Built-in types: `int`, `string`, `[]int` | ❌ | not defined in your package |
| Types from another package: `time.Time`, `http.Client` | ❌ | not defined in your package |
| A named pointer type: `type P *T` | ❌ | receiver base type cannot be a pointer |
| An interface type | ❌ | interfaces declare methods, they do not have bodies |
| Pointer to pointer `**T` | ❌ | only `T` or `*T` |

```go
// compile error
package main

import "time"

func (s string) Shout() string { return s + "!" }

func (t time.Time) Weekend() bool { return false }

func main() {}
```

```text
cannot define new methods on non-local type string
cannot define new methods on non-local type time.Time
```

**The fix** is to define your own type based on the other one:

```go
package main

import (
	"fmt"
	"strings"
	"time"
)

type Text string // a new type whose underlying type is string

func (t Text) Shout() Text { return Text(strings.ToUpper(string(t)) + "!") }

type Day struct{ time.Time } // embed to keep all of time.Time's methods

func (d Day) IsWeekend() bool {
	wd := d.Weekday() // promoted from time.Time
	return wd == time.Saturday || wd == time.Sunday
}

func main() {
	fmt.Println(Text("hello").Shout())

	d := Day{time.Date(2024, 6, 8, 0, 0, 0, 0, time.UTC)}
	fmt.Println(d.Weekday(), d.IsWeekend())
}
```

Output:

```text
HELLO!
Saturday true
```

### 1.4 Methods on non-struct types

Methods are not only for structs. They work on any named type: numbers, slices, maps, functions.

```go
package main

import (
	"fmt"
	"strings"
)

type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Path []string

func (p Path) String() string { return "/" + strings.Join(p, "/") }

type Counter map[string]int

func (c Counter) Add(word string) { c[word]++ } // maps share data: no pointer needed

type Op func(int, int) int

func (f Op) Apply(a, b int) int { return f(a, b) }

func main() {
	fmt.Println(Celsius(100).Fahrenheit())

	fmt.Println(Path{"usr", "local", "bin"})

	c := Counter{}
	c.Add("go")
	c.Add("go")
	fmt.Println(c)

	add := Op(func(a, b int) int { return a + b })
	fmt.Println(add.Apply(2, 3))
}
```

Output:

```text
212
/usr/local/bin
map[go:2]
5
```

> The standard library does this everywhere: `time.Duration` (an `int64`) has `.Seconds()`, `http.HandlerFunc` (a func type) has `.ServeHTTP()`, `sort.IntSlice` (a `[]int`) has `.Sort()`.

### 1.5 Naming rules

- **Method names must be unique per type.** There is no overloading: `func (r Rect) Scale(f float64)` and `func (r Rect) Scale(f int)` cannot both exist.
- **Different types can use the same method name.** `Rect.Area` and `Circle.Area` are unrelated.
- **A field and a method cannot have the same name** on the same struct (at the same depth).
- **Exported vs unexported** works as usual: `Area` is visible to other packages, `area` is not.
- **No getters with `Get` prefix.** Go style is `u.Name()` for a getter and `u.SetName(n)` for a setter.
- Value and pointer receivers **share one namespace**: you cannot have both `func (T) M()` and `func (*T) M()`.

```go
// compile error
package main

type T struct{ Size int }

func (t T) Size() int    { return 0 }
func (t T) M(x int)      {}
func (t *T) M(x float64) {}

func main() {}
```

```text
field and method with the same name Size
method T.M already declared
```

### 1.6 The String method

If a type has a method `String() string`, it implements the `fmt.Stringer` interface, and `fmt` uses it whenever it prints the value with `%v`, `%s` or `Println`. This is the most common method you will write.

```go
package main

import "fmt"

type Color int

const (
	Red Color = iota
	Green
	Blue
)

func (c Color) String() string {
	switch c {
	case Red:
		return "Red"
	case Green:
		return "Green"
	case Blue:
		return "Blue"
	}
	return fmt.Sprintf("Color(%d)", int(c)) // int(c): avoid calling String again
}

type Money struct {
	Cents int64
}

func (m Money) String() string {
	return fmt.Sprintf("$%d.%02d", m.Cents/100, m.Cents%100)
}

func main() {
	fmt.Println(Green, Color(7))
	fmt.Printf("%v %s %d\n", Blue, Blue, Blue) // %d prints the number
	fmt.Println(Money{1999})
	fmt.Println([]Money{{100}, {250}}) // used for elements too
}
```

Output:

```text
Green Color(7)
Blue Blue 2
$19.99
[$1.00 $2.50]
```

> **Infinite recursion trap:** inside `String()`, never format the receiver itself with `%v` or `%s`, e.g. `fmt.Sprintf("%v", c)`. That calls `String()` again, forever, until the stack overflows. Convert to the underlying type first (`int(c)`), or format individual fields.

> `go generate` with the `stringer` tool (`golang.org/x/tools/cmd/stringer`) can write `String()` methods for constant enums automatically.

### 1.7 Defined types do not inherit methods (aliases do)

`type B A` creates a **new** type with the same underlying structure as `A` but **none** of `A`'s methods. A type **alias** `type B = A` is just another name for `A`, so it has the same methods.

```go
package main

import "fmt"

type Temp float64

func (t Temp) Describe() string { return fmt.Sprintf("%.1f degrees", float64(t)) }

type NewTemp Temp     // defined type: NO methods from Temp
type AliasTemp = Temp // alias: the very same type

func main() {
	var a AliasTemp = 21.5
	fmt.Println(a.Describe()) // works: AliasTemp IS Temp

	var n NewTemp = 30
	// n.Describe()            // compile error: n.Describe undefined
	fmt.Println(Temp(n).Describe()) // convert to get the methods back
}
```

Output:

```text
21.5 degrees
30.0 degrees
```

Note: if `A` is a **struct with embedded fields**, `type B A` still gets the methods **promoted from the embedded fields**, because those come from the struct's fields, not from `A`'s own method list.

### 1.8 Methods on generic types

*(Go 1.18+)* A generic type can have methods. The receiver repeats the type parameters (you may rename them, and use `_` for unused ones):

```go
package main

import "fmt"

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[_]) Len() int { return len(s.items) } // T not used: _

func main() {
	var s Stack[string]
	s.Push("a")
	s.Push("b")
	v, ok := s.Pop()
	fmt.Println(v, ok, s.Len())
}
```

Output:

```text
b true 1
```

### 1.9 Generic methods (Go 1.27+)

Before Go 1.27 a method could **not** declare its own type parameters; only the type could. Since **Go 1.27**, a method may have its own type parameter list, just like a generic function:

```go
package main

import (
	"fmt"
	"strconv"
)

type List[T any] struct{ items []T }

// Map declares its own type parameter U, in addition to the type's T.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := List[U]{items: make([]U, 0, len(l.items))}
	for _, v := range l.items {
		out.items = append(out.items, f(v))
	}
	return out
}

func main() {
	nums := List[int]{items: []int{1, 2, 3}}
	strs := nums.Map(strconv.Itoa) // U inferred as string
	fmt.Printf("%q\n", strs.items)
}
```

Output:

```text
["1" "2" "3"]
```

Limits to know:

- A generic method **cannot satisfy an interface method**: interface methods have no type parameters, so `Map[U any]` never matches `Map(...)` in an interface.
- A generic method must be **instantiated** before you can use it as a value: `l.Map[string]` works, `l.Map` alone does not.
- Your `go.mod` must say `go 1.27` or later. On older versions use a top-level generic function: `func Map[T, U any](l List[T], f func(T) U) List[U]`.

---

## 2. Value vs pointer receivers

### 2.1 The difference

A receiver can be a value `T` or a pointer `*T`:

| | Value receiver `func (t T) M()` | Pointer receiver `func (t *T) M()` |
| --- | --- | --- |
| The method gets | a **copy** of the value | a pointer to the **original** |
| Changes to fields | lost when the method returns | visible to the caller |
| Cost of a call | copies the whole value | copies one pointer |
| Called on a nil pointer | panics (it must copy `*p`) | allowed; the method can check for nil |

```go
package main

import "fmt"

type Counter struct {
	n int
}

func (c Counter) IncValue() { c.n++ } // changes a copy
func (c *Counter) IncPtr()  { c.n++ } // changes the original
func (c Counter) Get() int  { return c.n }

func main() {
	var c Counter
	c.IncValue()
	fmt.Println(c.Get()) // 0: the copy was changed, not c

	c.IncPtr()
	c.IncPtr()
	fmt.Println(c.Get()) // 2
}
```

Output:

```text
0
2
```

The value-receiver version is a classic bug: it compiles, runs, and silently does nothing.

### 2.2 Automatic & and * when calling

Go makes calls convenient. You do not need to write `(&c).IncPtr()` or `(*p).Get()`:

| You have | You call | Go does |
| --- | --- | --- |
| addressable value `v` (a variable) | pointer method `v.PtrM()` | `(&v).PtrM()` |
| pointer `p` | value method `p.ValM()` | `(*p).ValM()` (copies `*p`) |
| value `v` | value method | direct |
| pointer `p` | pointer method | direct |

```go
package main

import "fmt"

type Box struct{ V int }

func (b Box) Show()      { fmt.Println("value:", b.V) }
func (b *Box) Set(v int) { b.V = v }

func main() {
	b := Box{1}  // a value
	p := &Box{2} // a pointer

	b.Set(10) // auto &: (&b).Set(10)
	b.Show()

	p.Set(20) // direct
	p.Show()  // auto *: (*p).Show()
}
```

Output:

```text
value: 10
value: 20
```

### 2.3 When the automatic & fails

The automatic `&` only works on **addressable** values. These are **not** addressable, so you cannot call pointer methods on them directly:

- map elements: `m["k"].Set(1)`
- function results: `newBox().Set(1)`
- composite literals used directly: `Box{}.Set(1)`
- values stored in interfaces (topic 13)
- constants and conversions: `Celsius(5).PtrM()`

```go
// compile error
package main

type Box struct{ V int }

func (b *Box) Set(v int) { b.V = v }

func newBox() Box { return Box{} }

func main() {
	m := map[string]Box{"a": {}}
	m["a"].Set(1)
	newBox().Set(1)
	Box{}.Set(1)
}
```

```text
cannot call pointer method Set on Box
```

Fixes: store the value in a variable first (`b := newBox(); b.Set(1)`), use `(&Box{}).Set(1)` for a literal, or keep pointers in the map (`map[string]*Box`).

Value methods are always callable on all of these.

### 2.4 Method sets

The **method set** of a type is the set of methods you can call on it **without** the automatic `&`. It decides which interfaces a type satisfies (topic 13).

| Type | Method set contains |
| --- | --- |
| `T` | methods with receiver `T` only |
| `*T` | methods with receiver `T` **and** `*T` |
| struct `S` embedding `T` | promoted methods with receiver `T` |
| struct `S` embedding `*T` | promoted methods with receiver `T` and `*T` |
| `*S` (with `S` embedding `T` or `*T`) | promoted methods with receiver `T` and `*T` |

Why can `*T` call value methods but `T` not pointer methods? A pointer can always be dereferenced to get a value copy. But a value is not always addressable (see above), so Go cannot always get a pointer to it.

Preview of how this matters for interfaces:

```go
package main

import "fmt"

type Shape interface {
	Area() float64
	Scale(f float64)
}

type Square struct{ S float64 }

func (s Square) Area() float64    { return s.S * s.S }
func (s *Square) Scale(f float64) { s.S *= f }

func main() {
	var sh Shape = &Square{2} // *Square has BOTH methods: OK
	sh.Scale(3)
	fmt.Println(sh.Area())

	// var bad Shape = Square{2} // compile error: Square does not implement Shape
	//                           // (method Scale has pointer receiver)
}
```

Output:

```text
36
```

### 2.5 Nil receivers

A pointer-receiver method **can be called on a nil pointer**. The call itself is fine; it only panics if the method dereferences the receiver. Some types use this on purpose to make the nil value useful:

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
	return t.Val + t.Left.Sum() + t.Right.Sum() // calling on nil children is fine
}

type Point struct{ X int }

func (p Point) Value() int { return p.X }

func main() {
	var empty *Tree
	fmt.Println(empty.Sum())

	t := &Tree{Val: 1, Left: &Tree{Val: 2}, Right: &Tree{Val: 3}}
	fmt.Println(t.Sum())

	var p *Point
	fmt.Println(p.Value()) // value receiver: must copy *p -> panic
}
```

Output:

```text
0
6
panic: runtime error: invalid memory address or nil pointer dereference
```

### 2.6 How to choose

**Use a pointer receiver when:**

1. The method **modifies** the receiver.
2. The type contains a field that **must not be copied**: `sync.Mutex`, `sync.WaitGroup`, `bytes.Buffer`, `strings.Builder`, or a "no copy" marker.
3. The struct is **large** (copying it on every call is wasteful).
4. **Any other method** of the type has a pointer receiver: be consistent (see below).
5. The method should work on a **nil** receiver.

**Use a value receiver when:**

1. The type is a **small, immutable value**: `Point`, `Color`, `time.Time`, `Money`.
2. The type is a **map, func or chan** type (they already refer to shared data).
3. The type is a **slice** type and the method does not change its length (`func (p Path) String()`).
4. You want the method to be callable on **any** value, including map elements and literals.
5. Concurrency: value receivers work on a private copy.

**Consistency rule.** Do not mix receiver kinds on one type unless you have a reason. If a type has *any* pointer-receiver method, give *all* its methods pointer receivers. Mixing them makes method sets confusing and invites copies of things that should not be copied. (The standard library mixes them only for a few value-like types.)

The lock-copy bug, which `go vet` catches:

```go
package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) Inc() { // pointer: all goroutines share one mutex
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// func (c SafeCounter) Value() int { ... } // WRONG: copies the mutex; go vet:
// "Value passes lock by value: SafeCounter contains sync.Mutex"

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func main() {
	var c SafeCounter
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	fmt.Println(c.Value())
}
```

Output:

```text
100
```

| Type | Recommended receiver |
| --- | --- |
| struct that is changed by methods | `*T` |
| struct with `sync.Mutex`, `WaitGroup`, `Builder`, `Buffer` | `*T` |
| big struct | `*T` |
| small immutable struct (`Point`, `Money`) | `T` |
| named basic type (`Celsius`, `Color`) | `T` |
| map / func / chan type | `T` |
| slice type, method reads only | `T` |
| slice type, method appends or reslices | `*T` |
| not sure | `*T` |

---

## 3. Method values and expressions

Methods are not only for calling. You can treat them as **function values** in two ways.

| Form | Syntax | Result type (for `func (t T) M(x int) int`) | Receiver |
| --- | --- | --- | --- |
| Method value | `t.M` | `func(int) int` | **bound**: captured now |
| Method expression | `T.M` | `func(T, int) int` | passed as first argument |
| Method expression (pointer) | `(*T).M` | `func(*T, int) int` | passed as first argument |

### 3.1 Method values

`x.M` **without the parentheses** gives you a function with the receiver **already bound** to `x`. You can store it, pass it, and call it later:

```go
package main

import (
	"fmt"
	"strings"
)

type Greeter struct {
	Greeting string
}

func (g Greeter) Greet(name string) string {
	return g.Greeting + ", " + name + "!"
}

func main() {
	hello := Greeter{"Hello"}

	f := hello.Greet // method value: type func(string) string
	fmt.Println(f("Ana"))
	fmt.Printf("%T\n", f)

	// Pass it wherever a func(string) string is expected.
	names := []string{"bo", "cy"}
	for _, n := range names {
		fmt.Println(f(n))
	}

	// Standard library methods work the same way.
	r := strings.NewReplacer("a", "4", "e", "3")
	leet := r.Replace // func(string) string
	fmt.Println(leet("release"))
}
```

Output:

```text
Hello, Ana!
func(string) string
Hello, bo!
Hello, cy!
r3l34s3
```

### 3.2 When the receiver is captured

The receiver is evaluated **when the method value is created**, not when it is called:

- For a **value receiver**, a **copy** of the receiver is saved. Later changes to the original are **not** seen.
- For a **pointer receiver**, the **pointer** is saved. Later changes **are** seen, and calls change the original.

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Show() string { return fmt.Sprint("n=", c.n) }
func (c *Counter) Inc()        { c.n++ }

func main() {
	c := Counter{n: 1}

	show := c.Show // copies c NOW (n=1)
	inc := c.Inc   // saves &c

	inc()
	inc()
	fmt.Println(c.n)    // 3: inc changed the original
	fmt.Println(show()) // n=1: show has an old copy
	fmt.Println(c.Show())
}
```

Output:

```text
3
n=1
n=3
```

The same rule applies to `defer` and `go` statements, which evaluate the receiver and arguments immediately:

```go
package main

import "fmt"

type Msg struct{ Text string }

func (m Msg) Print() { fmt.Println(m.Text) }

func main() {
	m := Msg{"first"}
	defer m.Print() // receiver copied now: prints "first"
	m.Text = "second"
	fmt.Println("changed to", m.Text)
}
```

Output:

```text
changed to second
first
```

Creating a method value from a **nil pointer** with a **value** receiver panics immediately (Go must copy `*p` right away). With a pointer receiver it does not panic until the method itself dereferences nil.

### 3.3 Method expressions

`T.M` (the **type**, not a value) gives a plain function whose **first parameter is the receiver**:

```go
package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }
func (p *Point) Scale(f int)      { p.X *= f; p.Y *= f }

func main() {
	add := Point.Add // func(Point, Point) Point
	fmt.Println(add(Point{1, 2}, Point{10, 20}))
	fmt.Printf("%T\n", add)

	scale := (*Point).Scale // func(*Point, int); parentheses are required
	p := Point{1, 1}
	scale(&p, 5)
	fmt.Println(p)

	// (*T) also has the value methods:
	addPtr := (*Point).Add // func(*Point, Point) Point
	fmt.Println(addPtr(&p, Point{1, 1}))

	// Point.Scale does not exist: Scale is not in Point's method set.
}
```

Output:

```text
{11 22}
func(main.Point, main.Point) main.Point
{5 5}
{6 6}
```

```go
// compile error
package main

type Point struct{ X int }

func (p *Point) Scale(f int) { p.X *= f }

func main() {
	_ = Point.Scale
}
```

```text
invalid method expression Point.Scale (needs pointer receiver (*Point).Scale)
```

Method expressions also work on **interface types**: `fmt.Stringer.String` is a `func(fmt.Stringer) string`.

### 3.4 Practical uses

**Callbacks and handlers.** Method values are the cleanest way to give a function access to state:

```go
package main

import (
	"fmt"
	"slices"
	"strings"
)

type Filter struct {
	banned map[string]bool
}

func (f Filter) Allowed(word string) bool { return !f.banned[word] }

type Logger struct{ prefix string }

func (l *Logger) Log(s string) { fmt.Println(l.prefix + s) }

func main() {
	f := Filter{banned: map[string]bool{"spam": true}}
	words := []string{"hello", "spam", "world"}

	clean := slices.DeleteFunc(slices.Clone(words), func(w string) bool {
		return !f.Allowed(w)
	})
	fmt.Println(clean)

	// strings.Map takes func(rune) rune; any matching method value fits.
	fmt.Println(strings.Map(shift{1}.Rune, "HAL"))

	// Use a method value as a callback.
	l := &Logger{prefix: "[log] "}
	for _, w := range clean {
		run(w, l.Log)
	}
}

type shift struct{ by rune }

func (s shift) Rune(r rune) rune { return r + s.by }

func run(s string, cb func(string)) { cb(strings.ToUpper(s)) }
```

Output:

```text
[hello world]
IBM
[log] HELLO
[log] WORLD
```

**Choosing an operation at run time** with method expressions:

```go
package main

import "fmt"

type Calc struct{}

func (Calc) Add(a, b int) int { return a + b }
func (Calc) Mul(a, b int) int { return a * b }

func main() {
	ops := map[string]func(Calc, int, int) int{
		"add": Calc.Add,
		"mul": Calc.Mul,
	}
	var c Calc
	fmt.Println(ops["add"](c, 3, 4), ops["mul"](c, 3, 4))
}
```

Output:

```text
7 12
```

**Goroutines.** `go srv.Run()` and `go worker.Loop(ch)` are method calls started in a goroutine; the receiver is evaluated immediately, exactly like method values.

---

## Quick reference

```go
type T struct{ n int }

func (t T) Get() int   { return t.n } // value receiver: works on a copy
func (t *T) Set(n int) { t.n = n }    // pointer receiver: changes the original

var v T
v.Set(1)          // auto &v (v is addressable)
p := &v
p.Get()           // auto *p

f := v.Get        // method value: func() int, receiver copied now
g := p.Set        // method value: func(int), pointer saved
h := T.Get        // method expression: func(T) int
k := (*T).Set     // method expression: func(*T, int)

func (s *Stack[T]) Push(v T)           // method on a generic type (Go 1.18+)
func (l List[T]) Map[U any](f func(T) U) List[U] // generic method (Go 1.27+)
```

| Question | Answer |
| --- | --- |
| Methods on `int` or `time.Time`? | No: define your own type |
| Overloading? | No: one method name per type |
| Field and method with the same name? | No |
| Value receiver modifies original? | No, it gets a copy |
| Pointer method on a map element? | No, not addressable |
| Pointer method on a nil pointer? | Allowed; panics only if it dereferences |
| Value method on a nil pointer? | Panics |
| Method set of `T` | value-receiver methods |
| Method set of `*T` | value- and pointer-receiver methods |
| Does `type B A` keep `A`'s methods? | No (an alias `type B = A` does) |
| `x.M` without `()` | method value, receiver bound now |
| `T.M` | method expression, receiver is the first parameter |

## Common mistakes

1. **Value receiver on a method that should modify.** `func (c Counter) Inc() { c.n++ }` compiles and does nothing visible.
2. **Mixing value and pointer receivers** on one type without a reason, leading to surprising interface failures.
3. **Copying locks** through value receivers. `go vet` reports "passes lock by value".
4. **Calling a pointer method on a map element** (`m[k].Set(1)`). Use `map[K]*T` or copy, modify, store.
5. **`fmt.Sprintf("%v", t)` inside `t.String()`**, causing infinite recursion.
6. **Expecting `type MyTime time.Time` to have `time.Time`'s methods.** It has none. Embed it or use an alias.
7. **Using `this`/`self` as the receiver name**, or different receiver names across methods.
8. **Forgetting that method values capture value receivers early**, e.g. registering `obj.Handle` as a callback before configuring `obj`.
9. **Writing `Point.Scale` for a pointer method.** Use `(*Point).Scale`.
10. **Trying to satisfy an interface with a generic method** *(Go 1.27+)*. Interfaces never match generic methods.

## Edge cases and gotchas

**Value receiver through an interface holding a pointer:** the method gets a copy of `*p`, so it cannot change the original, even though you called it through a pointer.

**Promoted pointer methods and addressability.** If `S` embeds `T` and `T` has a pointer method `M`, then `s.M()` works on a variable `s` (auto `&s.T`), but not on a non-addressable `S` value such as `m[k].M()`.

**Embedded pointer is nil.** Promoted methods with a pointer receiver can still run (receiver is nil); promoted methods with a value receiver panic.

**Methods and `range` copies.** `for _, c := range counters { c.Inc() }` with a pointer receiver increments the *loop copy* (auto `&c`), not the slice element. Use `counters[i].Inc()` or a slice of pointers:

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	cs := []Counter{{}, {}}
	for _, c := range cs {
		c.Inc() // increments the copy
	}
	fmt.Println(cs)

	for i := range cs {
		cs[i].Inc() // increments the element
	}
	fmt.Println(cs)
}
```

Output:

```text
[{0} {0}]
[{1} {1}]
```

**Slice-type receivers and `append`.** `func (s IDs) Add(id int) { s = append(s, id) }` loses the append. Use `func (s *IDs) Add(id int) { *s = append(*s, id) }`.

**Method value from an interface** (`f := stringer.String`) binds the interface's current dynamic value; reassigning the interface variable later does not affect `f`.

**`String()` with a pointer receiver** is only used by `fmt` when you print a **pointer**. `fmt.Println(v)` for a value `v` will not call `func (t *T) String()`:

```go
package main

import "fmt"

type T struct{ n int }

func (t *T) String() string { return fmt.Sprintf("T#%d", t.n) }

func main() {
	v := T{7}
	fmt.Println(v)  // value: pointer method not in method set -> default format
	fmt.Println(&v) // pointer: String is used
}
```

Output:

```text
{7}
T#7
```

**Methods are not closures over package state.** A method has no hidden state besides its receiver and arguments; everything else is ordinary package-level variables.

**Receiver base type must be in the same package**, but it may be declared in any file of that package, before or after the method.

## Summary

- A method is a function with a receiver: `func (r T) Name(args) results`. Call it with `value.Name(...)`.
- You can add methods to any named type from your own package, including non-struct types; not to built-in or foreign types.
- No overloading; field and method names must not collide. Use short, consistent receiver names.
- `String() string` makes `fmt` print your type nicely; avoid formatting the receiver itself inside it.
- `type B A` drops `A`'s methods; `type B = A` keeps them. Generic types have methods *(Go 1.18+)*, and methods can have their own type parameters *(Go 1.27+)*, which cannot satisfy interfaces.
- Value receivers get a copy; pointer receivers can modify. Go inserts `&` and `*` for calls automatically, but `&` only works on addressable values.
- Method set of `T`: value methods. Method set of `*T`: all methods. This decides interface satisfaction.
- Prefer pointer receivers for mutating, large or no-copy types; value receivers for small immutable values and map/func/chan types. Be consistent per type.
- `x.M` is a method value (receiver bound now); `T.M` / `(*T).M` is a method expression (receiver passed first).

## Practice questions

1. Write a `type Temperature float64` with methods `Celsius() float64`, `Fahrenheit() float64` and `String() string`.
2. What does this print, and why?
   ```go
   type C struct{ n int }
   func (c C) Inc() { c.n++ }
   c := C{}; c.Inc(); fmt.Println(c.n)
   ```
3. Why does `m["a"].Reset()` fail to compile when `Reset` has a pointer receiver, while `m["a"].Len()` with a value receiver compiles?
4. Write a `BankAccount` type with `Deposit`, `Withdraw` (returns an error on overdraft) and `Balance`. Which receivers did you choose, and why?
5. Given `func (p *Point) Move(dx int)`, what is the type of `(*Point).Move`? Why is `Point.Move` invalid?
6. Explain the output difference between `show := c.Show` (value receiver) and `inc := c.Inc` (pointer receiver) after `c` changes.
7. A `*Tree` method `Height()` should return 0 for an empty tree. Write it so it works when called on a nil `*Tree`.
8. You defined `func (t *Token) String() string` but `fmt.Println(tok)` prints `{...}` instead. What is wrong?
9. Create `type Celsius float64` and a defined `type Kelvin Celsius`. Can you call Celsius's methods on a Kelvin? How about with `type Kelvin = Celsius`?
10. *(Go 1.27+)* Add a generic method `Reduce[U any](init U, f func(U, T) U) U` to a `List[T]` type. Can you require it in an interface? Why not?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 11.structs](../11.structs/README.md) | [↑ 01.basics](../README.md) | [13.interfaces →](../13.interfaces/README.md)
