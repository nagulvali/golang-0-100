# Interfaces

> **Level:** Beginner · **Lessons:** 5 · Part of [01.basics](../README.md)
>
> All examples are tested with **Go 1.27**. Features that need a newer Go than 1.18 are marked with the version that added them.

## Goal

Interfaces, type assertions, type switches and the common standard library interfaces.

## Contents

- [Quick reference](#quick-reference)
- [1. Interfaces](#1-interfaces)
  - [1.1 What an interface is](#11-what-an-interface-is)
  - [1.2 Your first interface](#12-your-first-interface)
  - [1.3 Why interfaces matter](#13-why-interfaces-matter)
  - [1.4 Interface values: a (type, value) pair](#14-interface-values-a-type-value-pair)
  - [1.5 Assignment copies the value](#15-assignment-copies-the-value)
  - [1.6 Method sets: value receivers vs pointer receivers](#16-method-sets-value-receivers-vs-pointer-receivers)
  - [1.7 Compile-time satisfaction checks](#17-compile-time-satisfaction-checks)
  - [1.8 The nil interface trap (most important gotcha)](#18-the-nil-interface-trap-most-important-gotcha)
  - [1.9 Calling methods on nil](#19-calling-methods-on-nil)
  - [1.10 Comparing interface values](#110-comparing-interface-values)
  - [1.11 Satisfying an interface through embedding](#111-satisfying-an-interface-through-embedding)
  - [1.12 Designing good interfaces](#112-designing-good-interfaces)
  - [1.13 Interfaces with unexported methods](#113-interfaces-with-unexported-methods)
  - [1.14 Generic constraint interfaces cannot be used as values](#114-generic-constraint-interfaces-cannot-be-used-as-values)
  - [1.15 Common mistakes](#115-common-mistakes)
  - [1.16 Practice](#116-practice)
- [2. any and type assertions](#2-any-and-type-assertions)
  - [2.1 The empty interface and `any`](#21-the-empty-interface-and-any)
  - [2.2 Type assertion: `x.(T)`](#22-type-assertion-xt)
  - [2.3 The asserted type must match exactly](#23-the-asserted-type-must-match-exactly)
  - [2.4 Asserting to an interface type](#24-asserting-to-an-interface-type)
  - [2.5 Assertions on nil interfaces](#25-assertions-on-nil-interfaces)
  - [2.6 You can only assert on interface values](#26-you-can-only-assert-on-interface-values)
  - [2.7 Working with `any` safely: a JSON example](#27-working-with-any-safely-a-json-example)
  - [2.8 When to use `any`, and when not to](#28-when-to-use-any-and-when-not-to)
  - [2.9 Gotcha: `[]T` is not `[]any`](#29-gotcha-t-is-not-any)
  - [2.10 Common mistakes](#210-common-mistakes)
  - [2.11 Practice](#211-practice)
- [3. Type switches](#3-type-switches)
  - [3.1 Syntax](#31-syntax)
  - [3.2 The type of `v` in each case](#32-the-type-of-v-in-each-case)
  - [3.3 Order matters for interface cases](#33-order-matters-for-interface-cases)
  - [3.4 The `nil` case and typed nils](#34-the-nil-case-and-typed-nils)
  - [3.5 Without a variable, and other rules](#35-without-a-variable-and-other-rules)
  - [3.6 Type switch vs a chain of assertions](#36-type-switch-vs-a-chain-of-assertions)
  - [3.7 A realistic example: a tiny expression evaluator](#37-a-realistic-example-a-tiny-expression-evaluator)
  - [3.8 Common mistakes](#38-common-mistakes)
  - [3.9 Practice](#39-practice)
- [4. Interface embedding](#4-interface-embedding)
  - [4.1 Building bigger interfaces from smaller ones](#41-building-bigger-interfaces-from-smaller-ones)
  - [4.2 Assignability between interfaces](#42-assignability-between-interfaces)
  - [4.3 Overlapping methods (Go 1.14+)](#43-overlapping-methods-go-114)
  - [4.4 Embedding an interface in a struct](#44-embedding-an-interface-in-a-struct)
  - [4.5 Embedding standard interfaces in your own](#45-embedding-standard-interfaces-in-your-own)
  - [4.6 Common mistakes](#46-common-mistakes)
  - [4.7 Practice](#47-practice)
- [5. Common standard library interfaces](#5-common-standard-library-interfaces)
  - [5.1 `fmt.Stringer`](#51-fmtstringer)
  - [5.2 `error`](#52-error)
  - [5.3 `io.Reader`](#53-ioreader)
  - [5.4 `io.Writer`](#54-iowriter)
  - [5.5 `io.Closer` and resource cleanup](#55-iocloser-and-resource-cleanup)
  - [5.6 `sort.Interface`](#56-sortinterface)
  - [5.7 `json.Marshaler` and `encoding.TextMarshaler`](#57-jsonmarshaler-and-encodingtextmarshaler)
  - [5.8 Optional interfaces: how the standard library upgrades behaviour](#58-optional-interfaces-how-the-standard-library-upgrades-behaviour)
  - [5.9 Common mistakes](#59-common-mistakes)
  - [5.10 Practice](#510-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| Declare an interface | `type Shape interface { Area() float64 }` |
| Satisfy it | Give your type an `Area() float64` method. No `implements` keyword. |
| Check at compile time that `*T` satisfies `I` | `var _ I = (*T)(nil)` |
| Accept "any value at all" | `any` (same as `interface{}`) |
| Get the concrete value back, panic if wrong | `v := x.(T)` |
| Get the concrete value back safely | `v, ok := x.(T)` |
| Branch on the dynamic type | `switch v := x.(type) { case int: ... }` |
| Combine interfaces | `type ReadWriter interface { Reader; Writer }` |
| Check "is this interface empty?" | `x == nil` (true only when type **and** value are nil) |

---

## 1. Interfaces

### 1.1 What an interface is

An **interface** is a type that lists method signatures. Any type that has all of those methods **automatically** satisfies the interface. You never write `implements`. This is called *implicit* or *structural* satisfaction, and it is the heart of how Go does polymorphism.

```go
type Shape interface {
	Area() float64
	Perimeter() float64
}
```

Read it as: "a `Shape` is anything that can tell me its area and its perimeter."

### 1.2 Your first interface

```go
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

type Circle struct{ R float64 }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// describe works with ANY Shape, now and in the future.
func describe(s Shape) {
	fmt.Printf("%-18T area=%6.2f perimeter=%6.2f\n", s, s.Area(), s.Perimeter())
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}, Rect{W: 10, H: 0.5}}
	for _, s := range shapes {
		describe(s)
	}

	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	fmt.Printf("total area: %.2f\n", total)
}
```

Output:

```text
main.Rect          area= 12.00 perimeter= 14.00
main.Circle        area=  3.14 perimeter=  6.28
main.Rect          area=  5.00 perimeter= 21.00
total area: 20.14
```

Notice:

- `Rect` and `Circle` never mention `Shape`. They satisfy it just by having the methods.
- A `[]Shape` can hold different concrete types side by side.
- `%T` prints the **dynamic type** stored inside the interface.

### 1.3 Why interfaces matter

| Benefit | What it means in practice |
| --- | --- |
| Decoupling | `describe` does not know about `Rect` or `Circle`. You can add `Triangle` later without touching it. |
| Testing | A function that takes an interface can be given a fake in tests (see [16.testing-basics](../16.testing-basics/README.md)). |
| Satisfy types you do not own | Your interface can be satisfied by a type from the standard library, written before your interface existed. |
| Small, reusable building blocks | `io.Reader` has one method, yet files, network connections, strings and gzip streams all satisfy it. |

### 1.4 Interface values: a (type, value) pair

An interface value holds two things:

1. the **dynamic type**: the concrete type stored in it, and
2. the **dynamic value**: the actual data (or a pointer to it).

```text
var s Shape = Rect{3, 4}

   s
 ┌───────────────┬────────────────┐
 │ type: Rect    │ value: {3, 4}  │
 └───────────────┴────────────────┘
```

A method call on `s` looks up the method for the dynamic type and calls it with the dynamic value. This is *dynamic dispatch*.

The **zero value** of any interface type is `nil`: no type, no value.

```go
package main

import "fmt"

type Shape interface{ Area() float64 }

type Square struct{ S float64 }

func (q Square) Area() float64 { return q.S * q.S }

func main() {
	var s Shape           // zero value
	fmt.Println(s == nil) // no type, no value
	fmt.Printf("%v %T\n", s, s)

	s = Square{2}
	fmt.Println(s == nil)
	fmt.Printf("%v %T %.1f\n", s, s, s.Area())
}
```

Output:

```text
true
<nil> <nil>
false
{2} main.Square 4.0
```

### 1.5 Assignment copies the value

Storing a struct in an interface stores a **copy**. Changing the original later does not change what is inside the interface. If you want shared state, store a pointer.

```go
package main

import "fmt"

type Counter struct{ N int }

func (c Counter) Value() int { return c.N }

type Valuer interface{ Value() int }

func main() {
	c := Counter{N: 1}

	var byValue Valuer = c // copy of c
	var byPtr Valuer = &c  // pointer to c (*Counter also has Value, see 1.6)

	c.N = 99

	fmt.Println(byValue.Value()) // still the copy
	fmt.Println(byPtr.Value())   // sees the change
}
```

Output:

```text
1
99
```

### 1.6 Method sets: value receivers vs pointer receivers

This is the rule that trips up most beginners.

| Method declared on | Satisfied by `T`? | Satisfied by `*T`? |
| --- | --- | --- |
| `func (t T) M()` (value receiver) | yes | yes |
| `func (t *T) M()` (pointer receiver) | **no** | yes |

Why? A value stored in an interface is not addressable, so Go cannot take its address to call a pointer method on it. A pointer can always be dereferenced to call a value method.

```go
// compile error
package main

type Speaker interface{ Speak() string }

type Dog struct{ name string }

func (d *Dog) Speak() string { return d.name + " says woof" }

func main() {
	var s Speaker = Dog{"Rex"} // Dog does not have Speak; only *Dog does
	_ = s
}
```

The compiler says:

```text
cannot use Dog{…} (value of struct type Dog) as Speaker value in variable declaration: Dog does not implement Speaker (method Speak has pointer receiver)
```

Fix it by storing a pointer:

```go
package main

import "fmt"

type Speaker interface{ Speak() string }

type Dog struct{ name string }

func (d *Dog) Speak() string { return d.name + " says woof" }

func main() {
	var s Speaker = &Dog{"Rex"}
	fmt.Println(s.Speak())
}
```

Output:

```text
Rex says woof
```

> **Rule of thumb:** if any method of a type uses a pointer receiver, pass `*T` around everywhere you need the interface.

### 1.7 Compile-time satisfaction checks

Because satisfaction is implicit, a typo in a method name means your type silently stops satisfying the interface. The error then shows up far away, where the value is used. Put a one-line check next to the type to catch it early:

```go
package main

import (
	"fmt"
	"io"
)

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Buffer struct{ data []byte }

func (b *Buffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

// Compile-time checks. They cost nothing at run time.
var _ Shape = Rect{}             // value type
var _ io.Writer = (*Buffer)(nil) // pointer type, no allocation

func main() {
	var b Buffer
	fmt.Fprintf(&b, "hello %d", 42)
	fmt.Println(string(b.data))
}
```

Output:

```text
hello 42
```

### 1.8 The nil interface trap (most important gotcha)

An interface is `nil` **only when both its type and its value are nil**. An interface that holds a *nil pointer of some type* is **not** nil, because its type part is set.

```go
package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "boom" }

func mayFail(fail bool) error {
	var p *MyErr // nil pointer
	if fail {
		p = &MyErr{}
	}
	return p // WRONG: always returns a non-nil error interface
}

func mayFailFixed(fail bool) error {
	if fail {
		return &MyErr{}
	}
	return nil // RIGHT: return a literal nil
}

func main() {
	err := mayFail(false)
	fmt.Println(err == nil) // surprise!
	fmt.Printf("%T %v\n", err, err == (*MyErr)(nil))

	fmt.Println(mayFailFixed(false) == nil)
}
```

Output:

```text
false
*main.MyErr true
true
```

```text
mayFail(false) returns:            mayFailFixed(false) returns:
┌──────────────┬────────────┐      ┌──────────────┬────────────┐
│ type: *MyErr │ value: nil │      │ type: nil    │ value: nil │
└──────────────┴────────────┘      └──────────────┴────────────┘
        != nil                              == nil
```

**Rule:** never return a typed nil pointer through an interface. Return a literal `nil` instead. This matters most for `error` (see [14.errors](../14.errors/README.md)).

### 1.9 Calling methods on nil

- Calling a method on a **nil interface** panics: there is no type, so there is no method to call.
- Calling a method on an interface holding a **nil pointer** works, as long as the method itself does not dereference the pointer. This lets you write methods that handle a nil receiver on purpose.

```go
package main

import "fmt"

type Node struct {
	Val  int
	Next *Node
}

// Len handles a nil receiver on purpose.
func (n *Node) Len() int {
	if n == nil {
		return 0
	}
	return 1 + n.Next.Len()
}

type Lener interface{ Len() int }

func main() {
	var list *Node
	var l Lener = list   // interface holding a nil *Node
	fmt.Println(l.Len()) // fine: method runs with n == nil

	list = &Node{1, &Node{2, nil}}
	fmt.Println(list.Len())

	defer func() { fmt.Println("recovered:", recover()) }()
	var empty Lener // nil interface
	empty.Len()     // panics
}
```

Output:

```text
0
2
recovered: runtime error: invalid memory address or nil pointer dereference
```

### 1.10 Comparing interface values

Two interface values are equal when they have **identical dynamic types and equal dynamic values**, or when both are nil.

```go
package main

import "fmt"

func main() {
	var a, b any

	a, b = 1, 1
	fmt.Println(a == b) // same type int, same value

	a, b = 1, int64(1)
	fmt.Println(a == b) // different dynamic types

	a, b = "go", "go"
	fmt.Println(a == b)

	// You may compare an interface with a concrete value directly.
	fmt.Println(a == "go")

	// Comparing interfaces that hold UNCOMPARABLE types (slices, maps,
	// funcs) compiles fine, but panics at run time.
	defer func() { fmt.Println("recovered:", recover()) }()
	a, b = []int{1}, []int{1}
	fmt.Println(a == b)
}
```

Output:

```text
true
false
true
true
recovered: runtime error: comparing uncomparable type []int
```

The same panic happens if you use such an interface value as a **map key** (`m[a] = 1` where `a` holds a slice).

### 1.11 Satisfying an interface through embedding

Methods promoted from an embedded field count. A struct that embeds a type gets that type's methods, so it can satisfy interfaces without writing them again.

```go
package main

import "fmt"

type Logger interface{ Log(msg string) }

type ConsoleLogger struct{ Prefix string }

func (c ConsoleLogger) Log(msg string) { fmt.Println(c.Prefix + msg) }

type Service struct {
	ConsoleLogger // embedded: Service now has a Log method
	Name          string
}

func run(l Logger) { l.Log("starting") }

func main() {
	s := Service{ConsoleLogger{"[svc] "}, "api"}
	run(s)
}
```

Output:

```text
[svc] starting
```

### 1.12 Designing good interfaces

| Guideline | Why |
| --- | --- |
| **Keep them small.** One to three methods is normal. | Small interfaces are easy to satisfy and to fake in tests. `io.Reader`, `io.Writer`, `fmt.Stringer` and `error` each have one method. |
| **Define interfaces where they are used**, not where types are defined. | The consumer knows which methods it needs. The producer just exports a concrete type. |
| **Accept interfaces, return concrete types (structs).** | Callers get the full concrete type with all its methods, and your function stays flexible. |
| **Name one-method interfaces with `-er`.** | `Reader`, `Writer`, `Closer`, `Stringer`, `Formatter`. |
| **Do not create an interface "just in case".** | Start with a concrete type. Add an interface when you have a second implementation or need a test fake. |

```go
package main

import (
	"fmt"
	"strings"
)

// Defined by the CONSUMER: it only needs to write strings somewhere.
type stringWriter interface {
	WriteString(s string) (int, error)
}

func greet(w stringWriter, names ...string) {
	for _, n := range names {
		w.WriteString("hello, " + n + "\n")
	}
}

func main() {
	// *strings.Builder was written long before stringWriter,
	// yet it satisfies it.
	var sb strings.Builder
	greet(&sb, "Ana", "Bo")
	fmt.Print(sb.String())
}
```

Output:

```text
hello, Ana
hello, Bo
```

### 1.13 Interfaces with unexported methods

If an interface has an unexported (lowercase) method, only types **in the same package** can satisfy it. Packages use this to make a "sealed" set of implementations that outsiders cannot extend.

```go
type Token interface {
	isToken() // unexported: only this package can implement Token
	String() string
}
```

### 1.14 Generic constraint interfaces cannot be used as values

Since Go 1.18 an interface can also list types, like `interface{ ~int | ~float64 }`. Such interfaces are only allowed as **constraints** for generics (covered in a later part). You cannot declare a variable of that type.

```go
// compile error
package main

type Number interface{ ~int | ~float64 }

func main() {
	var n Number = 3
	_ = n
}
```

```text
cannot use type Number outside a type constraint: interface contains type constraints
```

### 1.15 Common mistakes

| Mistake | Fix |
| --- | --- |
| Returning a typed nil pointer as an interface (`return p` where `p` is a nil `*MyErr`) | Return a literal `nil`. |
| Storing `T` when methods have pointer receivers | Store `&T{}`. |
| Using a pointer to an interface: `func f(s *Shape)` | Almost never needed. Interfaces already hold pointers when needed. Use `func f(s Shape)`. |
| Huge interfaces that mirror a whole struct | Split into small interfaces defined by consumers. |
| Comparing interfaces that may hold slices or maps | Use a type assertion first, or `reflect.DeepEqual` / `slices.Equal`. |
| Expecting a change to the original struct to show through an interface that holds a copy | Store a pointer. |

### 1.16 Practice

1. Add a `Triangle` type with sides `A, B, C` to the example in 1.2 and include it in `shapes` without changing `describe`.
2. Write a function `largest(shapes []Shape) Shape` that returns the shape with the biggest area. What should it return for an empty slice?
3. Explain in one sentence why `var s Speaker = Dog{"Rex"}` fails in 1.6, and give two different fixes.
4. Write a function that returns `error` and accidentally returns a non-nil interface holding a nil pointer. Then fix it.

---

## 2. any and type assertions

### 2.1 The empty interface and `any`

`interface{}` has no methods, so **every type satisfies it**. Go 1.18 added `any` as a built-in alias for it. They are exactly the same type; prefer `any` in new code.

```go
package main

import "fmt"

func show(v any) {
	fmt.Printf("%v (%T)\n", v, v)
}

func main() {
	show(42)
	show("hi")
	show([]string{"a", "b"})
	show(map[string]int{"x": 1})
	show(nil)

	var a any = 3.5
	var b interface{} = a // same type, no conversion needed
	fmt.Println(b)
}
```

Output:

```text
42 (int)
hi (string)
[a b] ([]string)
map[x:1] (map[string]int)
<nil> (<nil>)
3.5
```

`any` throws away static type information. You cannot do much with an `any` until you get the concrete type back, which is what type assertions are for.

```go
// compile error
package main

func main() {
	var a any = 2
	_ = a + 1 // cannot add to an any
}
```

```text
invalid operation: a + 1 (mismatched types any and untyped int)
```

### 2.2 Type assertion: `x.(T)`

A **type assertion** `x.(T)` asks "is the dynamic type of interface `x` exactly `T`?" (or, if `T` is an interface, "does it satisfy `T`?").

There are two forms:

| Form | If it matches | If it does not match |
| --- | --- | --- |
| `v := x.(T)` | `v` is the value as a `T` | **panics** |
| `v, ok := x.(T)` | `v` is the value, `ok` is `true` | `v` is the zero value of `T`, `ok` is `false`; no panic |

```go
package main

import "fmt"

func main() {
	var x any = "hello"

	s := x.(string) // OK
	fmt.Println(s, len(s))

	n, ok := x.(int) // safe form
	fmt.Println(n, ok)

	if s, ok := x.(string); ok {
		fmt.Println("it is a string:", s)
	}

	defer func() { fmt.Println("recovered:", recover()) }()
	_ = x.(int) // panics
}
```

Output:

```text
hello 5
0 false
it is a string: hello
recovered: interface conversion: interface {} is string, not int
```

> **Rule:** use the single-value form only when a wrong type is a real bug. Otherwise use the comma-ok form.

### 2.3 The asserted type must match exactly

A type assertion to a **concrete** type checks for that exact type. Named types are different types, even if their underlying type is the same. `int` and `int64` are different too.

```go
package main

import "fmt"

type Celsius float64

func main() {
	var x any = Celsius(21.5)

	_, ok := x.(float64)
	fmt.Println("float64?", ok)

	c, ok := x.(Celsius)
	fmt.Println("Celsius?", ok, c)

	var y any = 7 // untyped constant 7 becomes int
	_, ok = y.(int64)
	fmt.Println("int64?", ok)
}
```

Output:

```text
float64? false
Celsius? true 21.5
int64? false
```

### 2.4 Asserting to an interface type

`x.(I)` where `I` is an interface asks "does the dynamic value **also** have the methods of `I`?". This is how you check for optional behaviour.

```go
package main

import (
	"fmt"
	"strings"
)

type Shape interface{ Area() float64 }

// Optional extra behaviour.
type Namer interface{ Name() string }

type Sq struct{ S float64 }

func (q Sq) Area() float64 { return q.S * q.S }
func (q Sq) Name() string  { return "square" }

type Blob struct{}

func (Blob) Area() float64 { return 1 }

func label(s Shape) string {
	if n, ok := s.(Namer); ok { // does this Shape also have Name()?
		return strings.ToUpper(n.Name())
	}
	return "unknown"
}

func main() {
	fmt.Println(label(Sq{2}))
	fmt.Println(label(Blob{}))
}
```

Output:

```text
SQUARE
unknown
```

The standard library uses this pattern a lot. For example `io.Copy` checks whether the source has a faster `WriteTo` method, and `fmt` checks whether a value has a `String()` method.

### 2.5 Assertions on nil interfaces

Asserting on a nil interface never matches, whatever `T` is.

```go
package main

import "fmt"

func main() {
	var x any // nil

	v, ok := x.(string)
	fmt.Printf("%q %v\n", v, ok)

	_, ok = x.(any) // even any does not match a nil interface
	fmt.Println(ok)

	var p *int
	x = p // now x has type *int and a nil value
	q, ok := x.(*int)
	fmt.Println(q == nil, ok)
}
```

Output:

```text
"" false
false
true true
```

### 2.6 You can only assert on interface values

```go
// compile error
package main

func main() {
	s := "hi"
	_, _ = s.(string)
}
```

```text
invalid operation: s (variable of type string) is not an interface
```

### 2.7 Working with `any` safely: a JSON example

`encoding/json` decodes unknown JSON into `map[string]any`. Numbers become `float64`, arrays become `[]any`, objects become `map[string]any`. You must assert at every step.

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	data := []byte(`{"name":"gopher","age":14,"tags":["fast","simple"]}`)

	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		panic(err)
	}

	name, _ := m["name"].(string)
	age, _ := m["age"].(float64) // JSON numbers are float64!
	fmt.Println(name, age)

	if _, ok := m["age"].(int); !ok {
		fmt.Println("age is not an int")
	}

	if tags, ok := m["tags"].([]any); ok {
		for i, t := range tags {
			fmt.Println(i, t.(string))
		}
	}

	// Missing key: m["x"] is nil, assertion fails safely.
	_, ok := m["missing"].(string)
	fmt.Println("missing ok:", ok)
}
```

Output:

```text
gopher 14
age is not an int
0 fast
1 simple
missing ok: false
```

### 2.8 When to use `any`, and when not to

| Use `any` for | Avoid `any` for |
| --- | --- |
| Functions that really accept anything, like `fmt.Println(a ...any)` | Collections of one known type: use `[]int`, not `[]any` |
| Decoding data whose shape you do not know | Functions that work on "any number": use generics |
| Containers before generics (old code) | Return types: return concrete types |

### 2.9 Gotcha: `[]T` is not `[]any`

A `[]string` is not a `[]any`. They have different memory layouts. You must copy element by element.

```go
package main

import "fmt"

func printAll(vals []any) {
	for _, v := range vals {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

func main() {
	names := []string{"a", "b", "c"}
	// printAll(names) // compile error: cannot use names ([]string) as []any

	vals := make([]any, len(names))
	for i, n := range names {
		vals[i] = n
	}
	printAll(vals)

	printAll([]any{1, "two", 3.0}) // a literal []any is fine
}
```

Output:

```text
a b c
1 two 3
```

### 2.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `v := x.(T)` on data you do not control | Use `v, ok := x.(T)` |
| Asserting JSON numbers to `int` | They decode as `float64` in `map[string]any` |
| Asserting to `float64` when the value is a named type like `Celsius` | Assert to the exact named type |
| Passing `[]string` where `[]any` is expected | Convert element by element, or use generics |
| Using `any` everywhere "to be flexible" | Use concrete types or generics; keep `any` at the edges |

### 2.11 Practice

1. Write `func toInt(v any) (int, bool)` that accepts `int`, `int64`, `float64` (only if it has no fractional part) and numeric `string`s.
2. What does `var x any = nil; s, ok := x.(string)` give for `s` and `ok`?
3. Decode `{"a":{"b":[1,2,3]}}` into `map[string]any` and print the sum of the numbers in `b`.

---

## 3. Type switches

### 3.1 Syntax

A **type switch** is a `switch` that compares the **dynamic type** of an interface value against a list of types. It is the clean way to write many type assertions in a row.

```go
switch v := x.(type) {
case int:
	// v is an int here
case string:
	// v is a string here
default:
	// v has the same type as x
}
```

`x.(type)` is only legal inside a `switch`.

```go
package main

import "fmt"

func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d, doubled %d", v, v*2)
	case string:
		return fmt.Sprintf("string %q with %d bytes", v, len(v))
	case bool:
		if v {
			return "true bool"
		}
		return "false bool"
	case []int:
		return fmt.Sprintf("slice of %d ints", len(v))
	case error:
		return "error: " + v.Error()
	case fmt.Stringer:
		return "stringer: " + v.String()
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

func main() {
	for _, x := range []any{
		nil, 21, "héllo", true, []int{1, 2, 3},
		fmt.Errorf("disk full"), Point{1, 2}, 3.14,
	} {
		fmt.Println(describe(x))
	}
}
```

Output:

```text
nil
int 21, doubled 42
string "héllo" with 6 bytes
true bool
slice of 3 ints
error: disk full
stringer: (1,2)
something else: float64
```

### 3.2 The type of `v` in each case

| Case form | Type of `v` inside the case |
| --- | --- |
| `case T:` (one type) | `T` |
| `case T1, T2:` (several types) | the **original interface type** of `x` |
| `case nil:` | the original interface type (and `v` is nil) |
| `default:` | the original interface type |

The multi-type case is a common surprise:

```go
package main

import "fmt"

func double(x any) any {
	switch v := x.(type) {
	case int, int64:
		// v is `any` here, not int. `v * 2` would not compile.
		fmt.Printf("got %T, v has static type any\n", v)
		if i, ok := v.(int); ok {
			return i * 2
		}
		return v.(int64) * 2
	case float64:
		return v * 2 // v is float64, fine
	}
	return nil
}

func main() {
	fmt.Println(double(3))
	fmt.Println(double(int64(4)))
	fmt.Println(double(1.5))
	fmt.Println(double("x"))
}
```

Output:

```text
got int, v has static type any
6
got int64, v has static type any
8
3
<nil>
```

### 3.3 Order matters for interface cases

Cases are checked **top to bottom** and the first match wins. A concrete type can satisfy several interface cases. Put the more specific cases first.

```go
package main

import (
	"errors"
	"fmt"
)

type NotFound struct{ Name string }

func (e NotFound) Error() string  { return e.Name + " not found" }
func (e NotFound) String() string { return "NotFound(" + e.Name + ")" }

func kind(x any) string {
	switch x.(type) {
	case NotFound: // most specific first
		return "NotFound"
	case error:
		return "error"
	case fmt.Stringer:
		return "Stringer"
	}
	return "other"
}

func main() {
	fmt.Println(kind(NotFound{"cat"}))
	fmt.Println(kind(errors.New("x")))
}
```

Output:

```text
NotFound
error
```

If `case error:` came first, `NotFound` would match it and the `NotFound` case would never run. The compiler only complains about **duplicate** cases, not unreachable ones.

### 3.4 The `nil` case and typed nils

`case nil` matches only a **nil interface**. An interface that holds a nil pointer matches the pointer's type instead.

```go
package main

import "fmt"

type T struct{}

func check(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil interface"
	case *T:
		return fmt.Sprintf("*T, pointer is nil: %v", v == nil)
	}
	return "other"
}

func main() {
	var p *T
	fmt.Println(check(nil))
	fmt.Println(check(p))
	fmt.Println(check(&T{}))
}
```

Output:

```text
nil interface
*T, pointer is nil: true
*T, pointer is nil: false
```

### 3.5 Without a variable, and other rules

- You can drop the variable: `switch x.(type) { ... }` when you only need the branch.
- `fallthrough` is **not allowed** in a type switch.
- Duplicate types in cases are a compile error.
- If you declare `v` but no case uses it, the compiler reports `v declared and not used`.
- A case can list a type that `x` could never hold (for example a concrete type that lacks a method of `x`'s interface). That is a compile error when `x` has a non-empty interface type: `impossible type switch case`.

```go
// compile error
package main

import "fmt"

type Shape interface{ Area() float64 }

type Rect struct{}

func (Rect) Area() float64 { return 0 }

func main() {
	var s Shape = Rect{}
	switch s.(type) {
	case string: // string has no Area method, so s can never hold one
		fmt.Println("string")
	}
}
```

```text
impossible type switch case: string
	s (variable of interface type Shape) cannot have dynamic type string (missing method Area)
```

### 3.6 Type switch vs a chain of assertions

```go
// Chain of assertions: repetitive
if v, ok := x.(int); ok {
	...
} else if v, ok := x.(string); ok {
	...
}

// Type switch: clearer and evaluates x once
switch v := x.(type) {
case int:
	...
case string:
	...
}
```

### 3.7 A realistic example: a tiny expression evaluator

Type switches shine when you have a closed set of node types.

```go
package main

import "fmt"

type Expr interface{}

type Num float64
type Add struct{ L, R Expr }
type Mul struct{ L, R Expr }
type Neg struct{ X Expr }

func eval(e Expr) (float64, error) {
	switch n := e.(type) {
	case Num:
		return float64(n), nil
	case Add:
		l, err := eval(n.L)
		if err != nil {
			return 0, err
		}
		r, err := eval(n.R)
		if err != nil {
			return 0, err
		}
		return l + r, nil
	case Mul:
		l, err := eval(n.L)
		if err != nil {
			return 0, err
		}
		r, err := eval(n.R)
		if err != nil {
			return 0, err
		}
		return l * r, nil
	case Neg:
		x, err := eval(n.X)
		if err != nil {
			return 0, err
		}
		return -x, nil
	default:
		return 0, fmt.Errorf("unknown node %T", n)
	}
}

func main() {
	// -(2 + 3) * 4
	e := Mul{Neg{Add{Num(2), Num(3)}}, Num(4)}
	fmt.Println(eval(e))

	fmt.Println(eval(Add{Num(1), "oops"}))
}
```

Output:

```text
-20 <nil>
0 unknown node string
```

### 3.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using `v` as a concrete type in a multi-type case | Split into separate cases, or assert again inside |
| Putting a broad interface case (`error`, `fmt.Stringer`) before a specific one | Order from most specific to least specific |
| Expecting `case nil` to catch a nil pointer | It only catches a nil interface; add a check inside the pointer case |
| Using a type switch where a method would do | If every type needs the same behaviour, add a method to an interface instead |

### 3.9 Practice

1. Write `func sum(vals ...any) float64` that adds `int`, `int64`, `float64` and numeric `string`s and ignores everything else.
2. Add a `Div` node to the evaluator in 3.7 that returns an error on division by zero.
3. Why does `case int, string:` give `v` the type `any`?

---

## 4. Interface embedding

### 4.1 Building bigger interfaces from smaller ones

An interface can **embed** other interfaces. The result has the union of all their methods. This is how the standard library builds `io.ReadWriter` from `io.Reader` and `io.Writer`.

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}

type ReadWriter interface {
	Reader
	Writer
}
```

`ReadWriter` is exactly the same as writing both methods out by hand.

```go
package main

import "fmt"

type Opener interface{ Open() error }
type Closer interface{ Close() error }

type OpenCloser interface {
	Opener
	Closer
	Name() string // you can mix embedded interfaces and methods
}

type File struct {
	name string
	open bool
}

func (f *File) Open() error  { f.open = true; return nil }
func (f *File) Close() error { f.open = false; return nil }
func (f *File) Name() string { return f.name }

func use(oc OpenCloser) {
	oc.Open()
	defer oc.Close()
	fmt.Println("using", oc.Name())
}

func main() {
	f := &File{name: "notes.txt"}
	use(f)
	fmt.Println("open after use?", f.open)

	// An OpenCloser can be passed where only a Closer is needed.
	var c Closer = f
	fmt.Println(c.Close())
}
```

Output:

```text
using notes.txt
open after use? false
<nil>
```

### 4.2 Assignability between interfaces

A value of a **bigger** interface type can be assigned to a **smaller** interface type with no conversion, because it certainly has the needed methods. Going the other way needs a type assertion, because the value might not have the extra methods.

The compiler checks this for you. `*strings.Builder` has `Write` but no `Read`, so it is not an `io.ReadWriter`:

```go
// compile error
package main

import (
	"io"
	"strings"
)

func main() {
	var rw io.ReadWriter = &strings.Builder{}
	_ = rw
}
```

```text
cannot use &strings.Builder{} (value of type *strings.Builder) as io.ReadWriter value in variable declaration: *strings.Builder does not implement io.ReadWriter (missing method Read)
```

`*bytes.Buffer` has both methods, so it works:

```go
package main

import (
	"bytes"
	"fmt"
	"io"
)

func main() {
	var rw io.ReadWriter = &bytes.Buffer{}

	var w io.Writer = rw // big -> small: always fine
	fmt.Fprint(w, "data")

	var r io.Reader = rw

	// small -> big: needs an assertion
	if rw2, ok := r.(io.ReadWriter); ok {
		b := make([]byte, 4)
		n, _ := rw2.Read(b)
		fmt.Println(string(b[:n]))
	}
}
```

Output:

```text
data
```

### 4.3 Overlapping methods (Go 1.14+)

Since Go 1.14 two embedded interfaces may contain the **same method** as long as the signatures are identical. Different signatures with the same name are a compile error.

```go
package main

import "fmt"

type Reader interface {
	Read() string
	Close() error
}

type Writer interface {
	Write(s string)
	Close() error // same signature as in Reader: allowed
}

type ReadWriteCloser interface {
	Reader
	Writer
}

type mem struct{ buf string }

func (m *mem) Read() string   { return m.buf }
func (m *mem) Write(s string) { m.buf += s }
func (m *mem) Close() error   { return nil }

func main() {
	var rwc ReadWriteCloser = &mem{}
	rwc.Write("hi")
	fmt.Println(rwc.Read(), rwc.Close())
}
```

Output:

```text
hi <nil>
```

```go
// compile error
package main

type A interface{ Close() error }
type B interface{ Close() }

type AB interface {
	A
	B // duplicate method Close with a different signature
}

func main() {}
```

```text
duplicate method Close
```

### 4.4 Embedding an interface in a struct

A **struct** can also embed an interface type. The struct then satisfies that interface, and calls are forwarded to whatever value is stored in the field. You can override just the methods you care about. This is very handy for wrappers and test fakes.

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

// countingWriter wraps any io.Writer and counts bytes.
type countingWriter struct {
	io.Writer // embedded interface field
	n         int
}

// Override Write; everything else would be forwarded.
func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.Writer.Write(p)
	c.n += n
	return n, err
}

func main() {
	var sb strings.Builder
	cw := &countingWriter{Writer: &sb}

	fmt.Fprintf(cw, "hello, %s!", "world")
	fmt.Fprintln(cw, " bye")

	fmt.Printf("%q\n", sb.String())
	fmt.Println("bytes written:", cw.n)
}
```

Output:

```text
"hello, world! bye\n"
bytes written: 18
```

**Gotcha:** if the embedded interface field is nil and you call a method you did not override, the program panics with a nil pointer dereference. Always set the field.

```go
package main

import (
	"fmt"
	"io"
)

type onlyClose struct {
	io.ReadCloser // nil!
}

func (onlyClose) Close() error { return nil }

func main() {
	var rc io.ReadCloser = onlyClose{}
	fmt.Println(rc.Close()) // overridden: fine

	defer func() { fmt.Println("recovered:", recover()) }()
	rc.Read(make([]byte, 1)) // forwarded to a nil interface: panic
}
```

Output:

```text
<nil>
recovered: runtime error: invalid memory address or nil pointer dereference
```

### 4.5 Embedding standard interfaces in your own

You can embed standard library interfaces too. For example, an interface for a "named thing that prints nicely":

```go
type NamedStringer interface {
	fmt.Stringer
	Name() string
}
```

### 4.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Building one huge interface and making every type implement it | Build small interfaces and embed them only where a function needs several |
| Forgetting to set an embedded interface field in a struct | Initialise it, or override every method you call |
| Expecting struct embedding of an interface to "inherit" behaviour you did not provide | The struct only forwards to the value you stored |

### 4.7 Practice

1. Define `Shape` (Area) and `Mover` (Move(dx, dy float64)) and a `MovableShape` that embeds both. Make `*Rect` satisfy it.
2. Write a `loggingReader` struct that embeds `io.Reader`, overrides `Read`, and prints how many bytes each call returned.
3. Is `interface{ io.Reader; io.Reader }` legal? Try it and explain.

---

## 5. Common standard library interfaces

You will meet these interfaces everywhere. Knowing them lets your types plug into the whole standard library.

| Interface | Package | Method(s) | Used by |
| --- | --- | --- | --- |
| `Stringer` | `fmt` | `String() string` | `fmt.Print*`, `%v`, `%s` |
| `GoStringer` | `fmt` | `GoString() string` | `%#v` |
| `error` | builtin | `Error() string` | everything that can fail |
| `Reader` | `io` | `Read(p []byte) (n int, err error)` | files, network, `strings.NewReader`, `bufio` |
| `Writer` | `io` | `Write(p []byte) (n int, err error)` | files, `os.Stdout`, `bytes.Buffer`, `fmt.Fprint*` |
| `Closer` | `io` | `Close() error` | files, network connections, HTTP bodies |
| `ReadWriter`, `ReadCloser`, `WriteCloser`, `ReadWriteCloser` | `io` | combinations | |
| `StringWriter` | `io` | `WriteString(s string) (n int, err error)` | `io.WriteString` |
| `ByteReader`, `ByteWriter`, `RuneReader` | `io` | single byte / rune | `bufio`, parsers |
| `Interface` | `sort` | `Len`, `Less`, `Swap` | `sort.Sort` |
| `Marshaler`, `Unmarshaler` | `encoding/json` | `MarshalJSON`, `UnmarshalJSON` | custom JSON |
| `TextMarshaler`, `TextUnmarshaler` | `encoding` | `MarshalText`, `UnmarshalText` | JSON map keys, flags, many encoders |
| `Handler` | `net/http` | `ServeHTTP(ResponseWriter, *Request)` | web servers (later parts) |

### 5.1 `fmt.Stringer`

Give a type a `String() string` method and `fmt` uses it whenever it prints the value with `%v`, `%s` or `Println`.

```go
package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota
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

type User struct {
	Name string
	Age  int
}

func (u *User) String() string { return fmt.Sprintf("%s (%d)", u.Name, u.Age) }

func main() {
	fmt.Println(Monday)
	fmt.Printf("%v | %s | %d | %q\n", Tuesday, Tuesday, Tuesday, Tuesday)
	fmt.Println(Weekday(9))

	u := User{"Ana", 30}
	fmt.Println(&u) // *User has String
	fmt.Println(u)  // User (value) does NOT: method has a pointer receiver
}
```

Output:

```text
Monday
Tuesday | Tuesday | 2 | "Tuesday"
Weekday(9)
Ana (30)
{Ana 30}
```

**Gotchas with `String()`:**

1. `%d` prints the number, not the string. `%v`, `%s` and `%q` use `String()`.
2. If `String` has a pointer receiver, printing a **value** does not use it.
3. **Infinite recursion:** never call `fmt.Sprintf("%v", t)` or `%s` on the same value inside its own `String` method. It calls `String` again, forever, until the stack overflows. Convert to the underlying type first:

```go
type Celsius float64

// WRONG: fmt.Sprintf("%v°C", c) would call c.String() again and again.
func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c)) // RIGHT: convert first
}
```

`go vet` warns about this mistake.

### 5.2 `error`

`error` is a built-in interface:

```go
type error interface {
	Error() string
}
```

Any type with an `Error() string` method is an error. Errors get a whole topic: [14.errors](../14.errors/README.md). When a value implements both `error` and `Stringer`, `fmt` prefers `Error()`.

### 5.3 `io.Reader`

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}
```

`Read` fills up to `len(p)` bytes into `p` and returns how many it filled. The contract has subtle rules that every caller must respect:

| Rule | Meaning |
| --- | --- |
| Process `n > 0` bytes **before** looking at `err` | A reader may return data **and** `io.EOF` in the same call |
| `io.EOF` means "no more data", not failure | Treat it as normal end of input |
| `n` can be less than `len(p)` even when more data is coming | Keep calling `Read` in a loop, or use `io.ReadAll` / `io.ReadFull` / `bufio` |
| `Read` should not return `0, nil` normally | If it does, just call again |

The correct read loop:

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("Hello, Reader!")
	buf := make([]byte, 5)

	for {
		n, err := r.Read(buf)
		if n > 0 {
			fmt.Printf("%d bytes: %q\n", n, buf[:n]) // use data first
		}
		if err == io.EOF {
			fmt.Println("done")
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
5 bytes: "Hello"
5 bytes: ", Rea"
4 bytes: "der!"
done
```

In practice you rarely write this loop. Use the helpers:

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	all, _ := io.ReadAll(strings.NewReader("read everything"))
	fmt.Println(string(all))

	exact := make([]byte, 4)
	_, err := io.ReadFull(strings.NewReader("ab"), exact)
	fmt.Println(err) // not enough bytes

	sc := bufio.NewScanner(strings.NewReader("line one\nline two\n"))
	for sc.Scan() {
		fmt.Println("->", sc.Text())
	}
}
```

Output:

```text
read everything
unexpected EOF
-> line one
-> line two
```

#### Writing your own Reader

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

// upperReader turns every ASCII letter into upper case.
type upperReader struct{ src io.Reader }

func (u upperReader) Read(p []byte) (int, error) {
	n, err := u.src.Read(p)
	for i := 0; i < n; i++ {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err // pass err (including io.EOF) through unchanged
}

func main() {
	r := upperReader{strings.NewReader("go is fun\n")}
	b, _ := io.ReadAll(r)
	fmt.Print(string(b))
}
```

Output:

```text
GO IS FUN
```

Because `upperReader` is an `io.Reader`, it works with **every** function that takes a reader: `io.Copy`, `bufio.Scanner`, `json.NewDecoder` and so on.

### 5.4 `io.Writer`

```go
type Writer interface {
	Write(p []byte) (n int, err error)
}
```

Rules: `Write` must write all of `p` or return a non-nil error explaining why not (`n < len(p)` requires `err != nil`). It must not keep `p` after returning.

`fmt.Fprint*`, `io.Copy`, `json.NewEncoder` and loggers all write to any `io.Writer`, so the same code can print to the terminal, a file, a buffer or a network connection.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func report(w io.Writer, items []string) {
	fmt.Fprintf(w, "%d items\n", len(items))
	for i, it := range items {
		fmt.Fprintf(w, "  %d. %s\n", i+1, it)
	}
}

func main() {
	items := []string{"milk", "eggs"}

	report(os.Stdout, items) // terminal

	var buf bytes.Buffer // memory
	report(&buf, items)
	fmt.Println("buffer has", buf.Len(), "bytes")

	// io.MultiWriter writes to several writers at once.
	var a, b strings.Builder
	report(io.MultiWriter(&a, &b), items[:1])
	fmt.Println(a.String() == b.String())

	// io.Copy connects any Reader to any Writer.
	io.Copy(os.Stdout, strings.NewReader("copied!\n"))

	// io.Discard throws everything away.
	report(io.Discard, items)
}
```

Output:

```text
2 items
  1. milk
  2. eggs
buffer has 28 bytes
true
copied!
```

### 5.5 `io.Closer` and resource cleanup

```go
type Closer interface {
	Close() error
}
```

Files, network connections and HTTP response bodies must be closed. The usual pattern is `defer x.Close()` right after a successful open. Combined interfaces like `io.ReadCloser` say "you get data **and** you must close it".

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

func consume(rc io.ReadCloser) error {
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	fmt.Println("read:", string(b))
	return nil
}

func main() {
	// io.NopCloser adds a do-nothing Close to any Reader.
	rc := io.NopCloser(strings.NewReader("body"))
	fmt.Println(consume(rc))
}
```

Output:

```text
read: body
<nil>
```

### 5.6 `sort.Interface`

`sort.Sort` sorts anything that has `Len`, `Less` and `Swap`. Today `slices.Sort` and `slices.SortFunc` (Go 1.21+) are simpler for slices, but you will still see `sort.Interface` in older code and when sorting things that are not plain slices.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

type Person struct {
	Name string
	Age  int
}

type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

func main() {
	people := []Person{{"Ana", 31}, {"Bo", 25}, {"Cy", 40}}

	sort.Sort(ByAge(people))
	fmt.Println(people)

	sort.Sort(sort.Reverse(ByAge(people)))
	fmt.Println(people)

	// Modern way (Go 1.21+): no extra type needed.
	slices.SortFunc(people, func(a, b Person) int { return cmp.Compare(a.Name, b.Name) })
	fmt.Println(people)
}
```

Output:

```text
[{Bo 25} {Ana 31} {Cy 40}]
[{Cy 40} {Ana 31} {Bo 25}]
[{Ana 31} {Bo 25} {Cy 40}]
```

### 5.7 `json.Marshaler` and `encoding.TextMarshaler`

`encoding/json` checks whether a value has a `MarshalJSON` method (or `MarshalText`) and uses it instead of the default encoding.

```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Level int

const (
	Low Level = iota
	High
)

// MarshalText makes Level appear as a string in JSON, both as a value
// and as a map key.
func (l Level) MarshalText() ([]byte, error) {
	if l == High {
		return []byte("high"), nil
	}
	return []byte("low"), nil
}

func (l *Level) UnmarshalText(b []byte) error {
	switch strings.ToLower(string(b)) {
	case "high":
		*l = High
	case "low":
		*l = Low
	default:
		return fmt.Errorf("bad level %q", b)
	}
	return nil
}

type Task struct {
	Title    string `json:"title"`
	Priority Level  `json:"priority"`
}

func main() {
	out, _ := json.Marshal(Task{"ship it", High})
	fmt.Println(string(out))

	var t Task
	err := json.Unmarshal([]byte(`{"title":"rest","priority":"LOW"}`), &t)
	fmt.Println(t, err)

	err = json.Unmarshal([]byte(`{"priority":"meh"}`), &t)
	fmt.Println(err)
}
```

Output:

```text
{"title":"ship it","priority":"high"}
{rest 0} <nil>
bad level "meh"
```

Note the pointer receiver on `UnmarshalText`: decoding must change the value, so it needs a pointer.

### 5.8 Optional interfaces: how the standard library upgrades behaviour

Many standard functions check for **extra** interfaces with a type assertion and use a faster path when they find one. For example:

| Function | Checks for | Benefit |
| --- | --- | --- |
| `io.Copy(dst, src)` | `src.(io.WriterTo)`, `dst.(io.ReaderFrom)` | avoids an extra buffer |
| `io.WriteString(w, s)` | `w.(io.StringWriter)` | avoids converting `s` to `[]byte` |
| `fmt.Print*` | `fmt.Formatter`, `error`, `fmt.Stringer` | custom formatting |

You can use the same trick in your own APIs (see section 2.4).

### 5.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Checking `err` before using `n` from `Read` | Handle `n > 0` first, then `err` |
| Treating `io.EOF` as a failure | It just means "end of data" |
| Forgetting to `Close` a `ReadCloser` | `defer rc.Close()` right after you get it |
| Recursion inside `String()` via `%v` on itself | Convert to the underlying type first |
| `String()` with pointer receiver but printing a value | Use a value receiver for `String()` when you can |
| Writing a custom sort type for a simple slice | Use `slices.Sort` / `slices.SortFunc` |

### 5.10 Practice

1. Give the `Rect` type from section 1 a `String()` method that prints `Rect(3x4)`.
2. Write a `rot13Reader` that wraps an `io.Reader` and applies ROT13 to letters. Use it with `io.Copy(os.Stdout, ...)`.
3. Write a function `countLines(r io.Reader) (int, error)` and call it with a `strings.Reader` and with `os.Stdin`.
4. Make a `Temperature` type marshal to JSON as `"21.5C"`.

---

## Summary

- An interface is a set of methods. A type satisfies it automatically by having those methods.
- An interface value is a **(type, value)** pair. It equals `nil` only when both are nil. Never return a typed nil pointer as an interface.
- `T` has only value-receiver methods; `*T` has both. Store `&T{}` when methods use pointer receivers.
- `any` holds anything. Get the concrete value back with `v, ok := x.(T)` or a type switch.
- In a multi-type `case`, the variable keeps the interface type. Order interface cases from specific to general.
- Interfaces can embed interfaces; structs can embed interfaces to wrap and forward.
- Learn `fmt.Stringer`, `error`, `io.Reader`, `io.Writer`, `io.Closer` and `sort.Interface` by heart. Small interfaces like these are what make Go code composable.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can explain why an interface holding a nil pointer is not nil.
- [ ] You have solved the practice questions in each section.
- [ ] You can write the examples again without looking.

---

[← 12.methods](../12.methods/README.md) | [↑ 01.basics](../README.md) | [14.errors →](../14.errors/README.md)
