# Generics

> **Level:** Intermediate · **Lessons:** 9 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. Generics arrived in Go 1.18. Features that need a newer Go are marked with the version that added them.

## Goal

Type parameters, constraints, inference, generic types and generic methods.

## Contents

- [Quick reference](#quick-reference)
- [1. Why generics](#1-why-generics) (Go 1.18+)
  - [1.1 The problem: the same code for every type](#11-the-problem-the-same-code-for-every-type)
  - [1.2 The solution: type parameters](#12-the-solution-type-parameters)
  - [1.3 What generics are good for](#13-what-generics-are-good-for)
  - [1.4 What generics are not](#14-what-generics-are-not)
  - [1.5 A short history](#15-a-short-history)
  - [1.6 Practice](#16-practice)
- [2. Type parameters](#2-type-parameters) (Go 1.18+)
  - [2.1 Syntax](#21-syntax)
  - [2.2 Instantiation](#22-instantiation)
  - [2.3 You can only do what the constraint allows](#23-you-can-only-do-what-the-constraint-allows)
  - [2.4 The zero value of `T`](#24-the-zero-value-of-t)
  - [2.5 Type switches and assertions on `T`](#25-type-switches-and-assertions-on-t)
  - [2.6 Where type parameters are allowed, and where they are not](#26-where-type-parameters-are-allowed-and-where-they-are-not)
  - [2.7 Naming type parameters](#27-naming-type-parameters)
  - [2.8 Edge cases](#28-edge-cases)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Constraints and tilde](#3-constraints-and-tilde) (Go 1.18+)
  - [3.1 A constraint is an interface](#31-a-constraint-is-an-interface)
  - [3.2 Unions](#32-unions)
  - [3.3 Tilde: `~T` means "underlying type T"](#33-tilde-t-means-underlying-type-t)
  - [3.4 Methods and types together](#34-methods-and-types-together)
  - [3.5 Ready-made constraints](#35-ready-made-constraints)
  - [3.6 `comparable` in depth](#36-comparable-in-depth)
  - [3.7 Inline constraints and slice constraints](#37-inline-constraints-and-slice-constraints)
  - [3.8 Rules and restrictions for union terms](#38-rules-and-restrictions-for-union-terms)
  - [3.9 Which operations are allowed?](#39-which-operations-are-allowed)
  - [3.10 The pointer-method constraint pattern](#310-the-pointer-method-constraint-pattern)
  - [3.11 Common mistakes](#311-common-mistakes)
  - [3.12 Practice](#312-practice)
- [4. Type inference](#4-type-inference) (Go 1.18+, better in 1.21)
  - [4.1 What it is](#41-what-it-is)
  - [4.2 Inference from function arguments](#42-inference-from-function-arguments)
  - [4.3 Constraint type inference](#43-constraint-type-inference)
  - [4.4 Untyped constants](#44-untyped-constants)
  - [4.5 Inference from assignment (Go 1.21+)](#45-inference-from-assignment-go-121)
  - [4.6 Partial explicit type arguments](#46-partial-explicit-type-arguments)
  - [4.7 When inference fails](#47-when-inference-fails)
  - [4.8 Common mistakes](#48-common-mistakes)
  - [4.9 Practice](#49-practice)
- [5. Generic types](#5-generic-types) (Go 1.18+)
  - [5.1 Declaring a generic type](#51-declaring-a-generic-type)
  - [5.2 Methods on generic types](#52-methods-on-generic-types)
  - [5.3 Instantiating a generic type](#53-instantiating-a-generic-type)
  - [5.4 A generic set with methods](#54-a-generic-set-with-methods)
  - [5.5 Recursive generic types](#55-recursive-generic-types)
  - [5.6 Generic interfaces](#56-generic-interfaces)
  - [5.7 Restrictions on generic types](#57-restrictions-on-generic-types)
  - [5.8 Practice](#58-practice)
- [6. Generic methods](#6-generic-methods) (Go 1.27+)
  - [6.1 The problem before Go 1.27](#61-the-problem-before-go-127)
  - [6.2 Syntax](#62-syntax)
  - [6.3 On non-generic types, pointer receivers and explicit instantiation](#63-on-non-generic-types-pointer-receivers-and-explicit-instantiation)
  - [6.4 Method values and method expressions](#64-method-values-and-method-expressions)
  - [6.5 The big rule: generic methods do not take part in interfaces](#65-the-big-rule-generic-methods-do-not-take-part-in-interfaces)
  - [6.6 Combining with embedding](#66-combining-with-embedding)
  - [6.7 When to use generic methods](#67-when-to-use-generic-methods)
  - [6.8 Common mistakes](#68-common-mistakes)
  - [6.9 Practice](#69-practice)
- [7. Self-referential constraints](#7-self-referential-constraints) (Go 1.26+)
  - [7.1 The problem: "a T that can be compared with another T"](#71-the-problem-a-t-that-can-be-compared-with-another-t)
  - [7.2 The pattern: pass `T` to its own constraint](#72-the-pattern-pass-t-to-its-own-constraint)
  - [7.3 What Go 1.26 adds](#73-what-go-126-adds)
  - [7.4 A richer example: graph nodes](#74-a-richer-example-graph-nodes)
  - [7.5 Edge cases](#75-edge-cases)
  - [7.6 Practice](#76-practice)
- [8. Generic type aliases](#8-generic-type-aliases) (Go 1.24+)
  - [8.1 Aliases recap](#81-aliases-recap)
  - [8.2 Aliases with type parameters](#82-aliases-with-type-parameters)
  - [8.3 Why: moving types between packages](#83-why-moving-types-between-packages)
  - [8.4 Rules and edge cases](#84-rules-and-edge-cases)
  - [8.5 Alias vs definition](#85-alias-vs-definition)
  - [8.6 Practice](#86-practice)
- [9. When not to use generics](#9-when-not-to-use-generics)
  - [9.1 When an interface is enough](#91-when-an-interface-is-enough)
  - [9.2 When the implementation differs per type](#92-when-the-implementation-differs-per-type)
  - [9.3 When there is only one type](#93-when-there-is-only-one-type)
  - [9.4 When reflection-style behaviour is needed](#94-when-reflection-style-behaviour-is-needed)
  - [9.5 Performance: it depends](#95-performance-it-depends)
  - [9.6 Readability checklist](#96-readability-checklist)
  - [9.7 Good and bad examples side by side](#97-good-and-bad-examples-side-by-side)
  - [9.8 Practice](#98-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| A generic function | `func Map[T, U any](s []T, f func(T) U) []U` |
| Accept any type | `[T any]` |
| Allow `==` and `!=` | `[T comparable]` |
| Allow `<`, `>`, `+` on numbers and strings | `[T cmp.Ordered]` (package `cmp`, Go 1.21+) |
| Accept a type **and** every type built on it | `~int` (tilde) |
| A union of types | `interface{ ~int \| ~int64 \| ~float64 }` |
| Accept any slice type and keep its name | `[S ~[]E, E any]` |
| Call with explicit types | `Map[int, string](xs, f)` |
| A generic type | `type Stack[T any] struct{ items []T }` |
| A method on a generic type | `func (s *Stack[T]) Push(v T)` |
| A method with its own type parameter (Go 1.27+) | `func (s *Stack[T]) Map[U any](f func(T) U) *Stack[U]` |
| A constraint that mentions itself (Go 1.26+) | `type Ordered[T Ordered[T]] interface{ Less(T) bool }` |
| A generic alias (Go 1.24+) | `type Set[K comparable] = map[K]struct{}` |
| The zero value of `T` | `var zero T` |
| Type switch on a `T` value | `switch any(v).(type) { ... }` |

---

## 1. Why generics

### 1.1 The problem: the same code for every type

Before Go 1.18 you could not write one function that works for `[]int` **and** `[]float64` while staying type safe. You had three bad choices.

**Choice 1: copy the code for each type.**

```go
func SumInts(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

func SumFloats(xs []float64) float64 {
	total := 0.0
	for _, x := range xs {
		total += x
	}
	return total
}
```

The bodies are identical. Every bug fix has to be made twice, and a third numeric type means a third copy.

**Choice 2: use `interface{}` (now spelled `any`) and type switches.**

```go
package main

import "fmt"

func Sum(xs []any) any {
	switch xs[0].(type) {
	case int:
		total := 0
		for _, x := range xs {
			total += x.(int) // panics if one element is not an int
		}
		return total
	case float64:
		total := 0.0
		for _, x := range xs {
			total += x.(float64)
		}
		return total
	}
	return nil
}

func main() {
	fmt.Println(Sum([]any{1, 2, 3}))
	fmt.Println(Sum([]any{1.5, 2.5}))
	// The compiler cannot stop this mistake. It panics at run time.
	fmt.Println(Sum([]any{1, "two"}))
}
```

Output:

```text
6
4
panic: interface conversion: interface {} is string, not int

goroutine 1 [running]:
...
```

Problems: the code is still duplicated inside the switch, the caller must build a `[]any` (you cannot pass a `[]int`), the result is `any` so the caller must assert it back, and mistakes are only found at run time.

**Choice 3: code generation** (`go generate` with templates). It works, but you now maintain a generator, and the generated code bloats the repository.

### 1.2 The solution: type parameters

With generics you write the function **once**, and say which types it accepts:

```go
package main

import "fmt"

// Number is the set of types Sum accepts.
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
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.5}))
	// Sum([]string{"a"}) // compile error: string does not satisfy Number
}
```

Output:

```text
6
4
```

- One body, many types.
- The caller passes a normal `[]int`; no conversion.
- The result is a real `int` or `float64`, not `any`.
- Wrong types are rejected **at compile time**.

### 1.3 What generics are good for

| Good fit | Example |
| --- | --- |
| Functions over slices, maps and channels of any element type | `slices.Index`, `maps.Keys`, `Map`, `Filter` |
| General purpose data structures | `Stack[T]`, `Set[T]`, `Tree[K, V]`, an LRU cache |
| Algorithms that only need an operation such as `<` or `==` | `slices.Sort`, `Min`, `Max`, binary search |
| Removing `any` + type assertions from an API | a typed `sync.Pool`, a typed `atomic.Pointer[T]` |

The standard library itself uses them: `slices`, `maps`, `cmp`, `iter`, `sync/atomic.Pointer[T]`, `unique.Handle[T]`, `errors.AsType`.

### 1.4 What generics are not

- They are **not** a replacement for interfaces. If your code calls methods (`Read`, `Write`, `String`), an ordinary interface is usually simpler. See [section 9](#9-when-not-to-use-generics).
- They are **not** C++ templates. There is no specialisation (a different body for `T = int`), no compile-time computation, and no operator overloading.
- They are **not** free. They add syntax, and sometimes the generated code is not faster than the interface version.

### 1.5 A short history

| Version | What happened |
| --- | --- |
| Go 1.18 (2022) | Type parameters, constraints, `any`, `comparable`, `~` |
| Go 1.20 | Interfaces (like `any`) satisfy `comparable` |
| Go 1.21 | Much better type inference; `slices`, `maps`, `cmp` packages; `min`, `max`, `clear` built-ins |
| Go 1.23 | `iter` package, range over functions |
| Go 1.24 | Generic type aliases |
| Go 1.25 | The spec drops the idea of "core types"; some rules get simpler error messages |
| Go 1.26 | A generic type may refer to itself in its own type parameter list |
| Go 1.27 | Methods may declare their own type parameters (generic methods) |

### 1.6 Practice

1. Write `SumInts` and `SumFloats` as above, then replace both with one generic `Sum`. Check that `Sum([]string{"a"})` fails to compile.
2. Rewrite the `[]any` version of `Sum` so that it does not panic on mixed types but returns an error. Compare how much code each version needs.
3. List three functions in your own code that are copies of each other with different types. Would generics help each one?

---

## 2. Type parameters

### 2.1 Syntax

A **type parameter list** goes in square brackets between the function name and the normal parameters:

```text
func Name[TypeParam Constraint, ...](params) results
          └────────── type parameter list ─┘
```

```go
package main

import "fmt"

// T is a type parameter. any is its constraint.
func First[T any](xs []T) T {
	return xs[0]
}

// Two type parameters. K and V have different constraints.
func Lookup[K comparable, V any](m map[K]V, key K, def V) V {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}

// Several parameters with the same constraint can share it, like normal params.
func Swap[A, B any](a A, b B) (B, A) {
	return b, a
}

func main() {
	fmt.Println(First([]string{"go", "rust"}))
	fmt.Println(Lookup(map[string]int{"a": 1}, "b", -1))
	x, y := Swap(1, "one")
	fmt.Println(x, y)
}
```

Output:

```text
go
-1
one 1
```

Vocabulary:

| Word | Meaning | In `func First[T any](xs []T) T` |
| --- | --- | --- |
| Type parameter | A placeholder for a type | `T` |
| Constraint | An interface that says which types are allowed | `any` |
| Type argument | The real type used at a call | `string` in `First[string]` |
| Instantiation | Replacing type parameters with type arguments | `First[string]` becomes a normal `func([]string) string` |

### 2.2 Instantiation

Calling a generic function happens in two steps: **instantiate** (pick the types), then **call**. Usually the compiler picks the types for you (that is [type inference](#4-type-inference)), but you can write them:

```go
package main

import "fmt"

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	// Explicit instantiation and call.
	a := Map[int, string]([]int{1, 2}, func(i int) string { return fmt.Sprint(i * 10) })
	fmt.Printf("%q\n", a)

	// Instantiate without calling: you get an ordinary function value.
	toLen := Map[string, int]
	fmt.Printf("%T\n", toLen)
	fmt.Println(toLen([]string{"go", "gopher"}, func(s string) int { return len(s) }))
}
```

Output:

```text
["10" "20"]
func([]string, func(string) int) []int
[2 6]
```

A generic function **cannot** be used as a value without being instantiated (`f := Map` is an error) unless the compiler can infer the types from where it is used (see 4.5).

### 2.3 You can only do what the constraint allows

Inside a generic function, `T` is not a specific type. You may only use operations that work for **every** type the constraint allows.

```go
package main

func Add[T any](a, b T) T {
	return a + b // compile error
}

func Equal[T any](a, b T) bool {
	return a == b
}

func main() {}
```

Compiler output:

```text
4:9: invalid operation: operator + not defined on a (variable of type T constrained by any)
8:9: invalid operation: a == b (incomparable types in type set)
```

`any` allows every type, including types that have no `+` and no `==` (slices, maps, functions). Pick a tighter constraint: `comparable` for `==`, `cmp.Ordered` for `<` and `+`, or your own union (section 3).

What you may always do with a value of type `T`, whatever the constraint:

- declare variables of type `T`, assign, pass and return them;
- take its address `&v`, build `[]T`, `map[K]T`, `chan T`, `*T`, `func(T) T`;
- convert it to `any`: `any(v)`;
- compare it with `==` **only** if `T` is `comparable`.

### 2.4 The zero value of `T`

You do not know which type `T` is, so you cannot write `0`, `""` or `nil`. Use `var zero T`, which gives the zero value of whatever `T` turns out to be.

```go
package main

import "fmt"

func Last[T any](xs []T) (T, bool) {
	if len(xs) == 0 {
		var zero T
		return zero, false
	}
	return xs[len(xs)-1], true
}

func main() {
	fmt.Println(Last([]int{}))
	fmt.Println(Last([]string{}))
	fmt.Println(Last([]*int{}))
	fmt.Println(Last([]float64{1.5, 2.5}))
}
```

Output:

```text
0 false
 false
<nil> false
2.5 true
```

Other spellings you will see: `*new(T)` (works but harder to read) and a named result `func f[T any]() (zero T)`.

### 2.5 Type switches and assertions on `T`

A type switch works on **interface values**. A `T` is not an interface value, so convert it to `any` first:

```go
package main

import "fmt"

func Describe[T any](v T) string {
	// switch v.(type) { ... } // compile error: cannot use type switch on type parameter value v
	switch x := any(v).(type) {
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case fmt.Stringer:
		return "Stringer " + x.String()
	default:
		return fmt.Sprintf("other %T", x)
	}
}

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

func main() {
	fmt.Println(Describe(42))
	fmt.Println(Describe("hi"))
	fmt.Println(Describe(Celsius(21.5)))
	fmt.Println(Describe([]int{1}))
}
```

Output:

```text
int 42
string "hi"
Stringer 21.5°C
other []int
```

If you find yourself writing a big type switch on `T`, generics are probably the wrong tool: the whole point is to write code that does **not** depend on the exact type.

### 2.6 Where type parameters are allowed, and where they are not

| Place | Allowed? |
| --- | --- |
| Top-level functions `func F[T any]()` | Yes (Go 1.18+) |
| Type declarations `type List[T any] ...` | Yes (Go 1.18+) |
| Methods of a generic type, using the type's parameters `func (l *List[T]) Push(v T)` | Yes (Go 1.18+) |
| Methods that add **their own** type parameters `func (l *List[T]) Map[U any](...)` | Yes, **Go 1.27+** ([section 6](#6-generic-methods)) |
| Function literals (closures) `func[T any](){}` | **No**. A closure can use the type parameters of the function around it. |
| Interface methods `interface{ Get[T any]() T }` | **No**, not even in Go 1.27 |
| Type aliases `type A[T any] = ...` | Yes, **Go 1.24+** ([section 8](#8-generic-type-aliases)) |

A closure inside a generic function can use the outer `T`:

```go
package main

import "fmt"

func Counter[T comparable]() func(T) int {
	seen := map[T]int{}
	return func(v T) int { // uses T from Counter
		seen[v]++
		return seen[v]
	}
}

func main() {
	count := Counter[string]()
	count("go")
	count("go")
	fmt.Println(count("go"), count("rust"))
}
```

Output:

```text
3 1
```

### 2.7 Naming type parameters

| Convention | Use for |
| --- | --- |
| `T`, `U`, `V` | General element types |
| `K`, `V` | Map keys and values |
| `E` | Element type of a slice (`S ~[]E`) |
| `S` | The slice type itself |
| `M` | The map type itself (`M ~map[K]V`) |
| A full word (`Key`, `Node`) | When single letters would be confusing |

A type parameter is scoped to its declaration. `T` in one function has nothing to do with `T` in another.

### 2.8 Edge cases

- **Untyped constants and `T`.** `var x T = 0` fails with `any`, because not every `T` can hold `0`. With a numeric constraint it works: `func Zero[T ~int | ~float64]() T { return 0 }`.
- **Conversions between type parameters** are allowed when every pair of types in both type sets can be converted: `func Conv[To, From ~int | ~float64](f From) To { return To(f) }` works.
- **`len`, `cap`, indexing and `range`** work when every type in the set supports them in the same way. `[S []int | []string]` cannot be ranged over because the element types differ (see 3.9).
- **Recursion** works: a generic function may call itself with the same or different type arguments, as long as the set of instantiations is finite.

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `a + b` or `a == b` with `[T any]` | Use `cmp.Ordered`, `comparable` or a union constraint |
| `return nil` or `return 0` for a `T` | `var zero T; return zero` |
| `switch v.(type)` on a `T` | `switch any(v).(type)` |
| Trying to give a closure its own type parameters | Move it to a top-level generic function |
| Passing `[]T` where `[]any` is expected | They are different types. Make the parameter `[]T` too |

### 2.10 Practice

1. Write `Contains[T comparable](xs []T, v T) bool` and `IndexOf` that returns `-1` when missing.
2. Write `Reverse[T any](xs []T)` that reverses in place. Test with `[]int` and `[]string`.
3. Write `Ptr[T any](v T) *T` and use it to fill a struct field of type `*int` from a constant. (Since Go 1.26 you can also write `new(42)`; compare the two.)
4. Explain why `func Equal[T any](a, b T) bool { return a == b }` does not compile, then fix it two different ways.

---

## 3. Constraints and tilde

### 3.1 A constraint is an interface

The constraint of a type parameter is always an **interface**. In Go 1.18 interfaces became more powerful: besides methods, they can list **types**. The set of types that satisfy an interface is called its **type set**.

| Interface | Type set |
| --- | --- |
| `any` (`interface{}`) | every type |
| `interface{ String() string }` | every type with a `String() string` method |
| `interface{ int \| string }` | exactly `int` and `string` |
| `interface{ ~int }` | `int` and every type whose underlying type is `int` |
| `interface{ ~int; String() string }` | types with underlying type `int` **and** a `String` method |
| `comparable` | every type that supports `==` (see 3.6) |

An interface with type elements (`int | string`, `~int`) or `comparable` is a **constraint interface**. It can only be used as a constraint, not as the type of a variable:

```go
package main

type Number interface{ ~int | ~float64 }

func main() {
	var n Number // compile error
	_ = n
}
```

Compiler output:

```text
6:8: cannot use type Number outside a type constraint: interface contains type constraints
```

### 3.2 Unions

`A | B | C` means "any one of these types".

```go
package main

import "fmt"

type Integer interface {
	int | int8 | int16 | int32 | int64
}

func Abs[T Integer](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	fmt.Println(Abs(-5), Abs(int8(-7)), Abs(int64(3)))
}
```

Output:

```text
5 7 3
```

The **operations** you may use are the ones that **every** type in the union supports. `<`, `-` work for all integer types, so `Abs` compiles. If you added `string`, the unary `-` would be rejected.

### 3.3 Tilde: `~T` means "underlying type T"

Without the tilde, a union lists **exact** types. That surprises people:

```go
package main

import "fmt"

type Integer interface{ int | int64 }

func Double[T Integer](x T) T { return x * 2 }

type UserID int // a new named type; its underlying type is int

func main() {
	fmt.Println(Double(21))
	fmt.Println(Double(UserID(21))) // compile error
}
```

Compiler output:

```text
13:20: UserID does not satisfy Integer (possibly missing ~ for int in Integer)
```

`UserID` is not `int`; it is a different type whose **underlying type** is `int`. Add a tilde to accept it:

```go
package main

import "fmt"

type Integer interface{ ~int | ~int64 }

func Double[T Integer](x T) T { return x * 2 }

type UserID int

func main() {
	fmt.Println(Double(21))
	id := Double(UserID(21))
	fmt.Printf("%v %T\n", id, id) // the result keeps the named type
}
```

Output:

```text
42
42 main.UserID
```

Rules for `~T`:

- `T` must be its **own underlying type**: `~int`, `~[]byte`, `~struct{ X int }` are fine; `~UserID` and `~error` are not (their underlying type is something else, or they are interfaces).
- Rule of thumb: **library constraints should almost always use `~`**, so that callers' named types (`type Celsius float64`, `type Path string`) work.

### 3.4 Methods and types together

A constraint may require both a set of types **and** methods. A type must satisfy both parts.

```go
package main

import (
	"fmt"
	"strconv"
)

// StringableInt: underlying type int AND a String method.
type StringableInt interface {
	~int
	String() string
}

type Port int

func (p Port) String() string { return ":" + strconv.Itoa(int(p)) }

func Join[T StringableInt](xs []T) string {
	s := ""
	total := 0
	for _, x := range xs {
		s += x.String() + " " // method from the constraint
		total += int(x)       // conversion allowed by ~int
	}
	return fmt.Sprintf("%s(sum %d)", s, total)
}

func main() {
	fmt.Println(Join([]Port{80, 443}))
	// Join([]int{1}) // compile error: int has no String method
}
```

Output:

```text
:80 :443 (sum 523)
```

### 3.5 Ready-made constraints

| Constraint | Package | Type set |
| --- | --- | --- |
| `any` | built-in | everything |
| `comparable` | built-in | everything that supports `==` |
| `cmp.Ordered` | `cmp` (Go 1.21+) | `~int…`, `~uint…`, `~float32/64`, `~string`: all types that support `<` |
| `constraints.Integer`, `Float`, `Signed`, `Unsigned`, `Complex` | `golang.org/x/exp/constraints` | numeric groups. Not in the standard library; often easier to write your own |

Writing your own is common and encouraged:

```go
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}
```

Example with `cmp.Ordered` and the `cmp` helpers:

```go
package main

import (
	"cmp"
	"fmt"
)

func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi) // min/max built-ins work with ordered type params (Go 1.21+)
}

func main() {
	fmt.Println(Clamp(15, 0, 10))
	fmt.Println(Clamp("m", "a", "k"))
	fmt.Println(cmp.Compare(2, 3), cmp.Compare("b", "a"), cmp.Less(1.5, 2.0))
}
```

Output:

```text
10
k
-1 1 true
```

### 3.6 `comparable` in depth

`comparable` allows `==` and `!=`. Its rules have a history:

- **Strictly comparable** types never panic on `==`: booleans, numbers, strings, pointers, channels, and arrays/structs made only of those.
- **Interface types** (like `any`) support `==` but may **panic** at run time if the dynamic values are not comparable (slices, maps, funcs).
- Since **Go 1.20**, interface types satisfy `comparable` too. So `Eq[any]` compiles, and may panic:

```go
package main

import "fmt"

func Eq[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Eq(1, 1))
	fmt.Println(Eq[any](1, "1"))           // different dynamic types: false
	fmt.Println(Eq[any]([]int{}, []int{})) // panics: slices are not comparable
}
```

Output:

```text
true
false
panic: runtime error: comparing uncomparable type []int

goroutine 1 [running]:
...
```

- Slices, maps and functions do **not** satisfy `comparable` (compile error), even though they can be compared with `nil`.
- A `map[K]V` inside generic code needs `K comparable`.
- `comparable` cannot appear in a union (`comparable | int` is an error), but you can embed it next to other elements: `interface{ comparable; String() string }`.

### 3.7 Inline constraints and slice constraints

For a one-off constraint you can write it inline. `interface{ ... }` may be dropped around a pure type element:

```go
func Sum[T ~int | ~float64](xs []T) T           // same as [T interface{ ~int | ~float64 }]
func First[S ~[]E, E any](s S) E               // S is any slice type whose elements are E
func Keys[M ~map[K]V, K comparable, V any](m M) []K
```

Why `S ~[]E` instead of just `[]E`? It keeps the caller's **named** slice type in the result:

```go
package main

import (
	"fmt"
	"slices"
)

type Path []string

func (p Path) String() string { return "/" + fmt.Sprint([]string(p)) }

// Plain version: returns []E, loses the Path type.
func ClonePlain[E any](s []E) []E { return append([]E(nil), s...) }

// S ~[]E version: returns S, keeps Path and its methods.
func Clone[S ~[]E, E any](s S) S { return append(S(nil), s...) }

func main() {
	p := Path{"usr", "bin"}
	a := ClonePlain(p)
	b := Clone(p)
	fmt.Printf("%T %T\n", a, b)
	fmt.Println(b.String())
	fmt.Println(slices.Equal(a, b)) // the slices package uses S ~[]E everywhere
}
```

Output:

```text
[]string main.Path
/[usr bin]
true
```

### 3.8 Rules and restrictions for union terms

```go
package main

import "fmt"

type A interface{ int | ~int }         // overlapping terms
type B interface{ comparable | int }   // comparable in a union
type C interface{ fmt.Stringer | int } // interface with methods in a union

// D is fine to declare, but its type set is empty (int AND string).
type D interface {
	int
	string
}

func use[T D]() {}

func main() {
	use[int]()
}
```

Compiler output:

```text
5:25: overlapping terms ~int and int
6:19: cannot use comparable in union
7:19: cannot use fmt.Stringer in union (fmt.Stringer contains methods)
18:6: cannot satisfy D (empty type set)
```

Summary of the rules:

| Rule | Example of an error |
| --- | --- |
| Terms of a union must not overlap | `int \| ~int` |
| `comparable` and interfaces **with methods** cannot be union terms | `comparable \| int`, `fmt.Stringer \| int` |
| A type parameter cannot be a union term on its own | `[T any, U T \| int]` |
| Separate lines in an interface **intersect**; `\|` **unions** | `interface{ int; string }` is empty |
| An empty type set is legal to declare, but nothing can satisfy it | `use[int]()` fails |

### 3.9 Which operations are allowed?

The compiler allows an operation on `T` if it is valid for **every** type in the type set, with the same meaning.

| Constraint | Allowed |
| --- | --- |
| `~int \| ~float64` | `+ - * /`, `< >`, `==`, conversion to and from numeric types, untyped constants like `0` and `1` |
| `~string \| ~[]byte` | `len(x)`, `x[i]` (both give a `byte`), slicing `x[i:j]`, conversion `string(x)` / `[]byte(x)` |
| `~[]int \| ~[]string` | `len`, `cap`, `append` of... nothing useful: elements differ, so `range` and `x[i]` are rejected |
| `cmp.Ordered` | `< <= > >=`, `==`, `+` (numbers add, strings concatenate) |
| any method listed in the constraint | calling it |

```go
package main

import "fmt"

func Len[T ~string | ~[]byte](x T) int {
	n := 0
	for i := 0; i < len(x); i++ {
		if x[i] != ' ' { // x[i] is a byte for both string and []byte
			n++
		}
	}
	return n
}

func main() {
	fmt.Println(Len("a b c"), Len([]byte("hello world")))
}
```

Output:

```text
3 10
```

The `range` restriction in action:

```go
package main

func Count[S []int | []string](s S) int {
	n := 0
	for range s { // compile error
		n++
	}
	return n
}

func main() {}
```

Compiler output:

```text
5:12: cannot range over s (variable of type S constrained by []int | []string): []int and []string have different underlying types
```

Use `[S ~[]E, E any]` instead.

### 3.10 The pointer-method constraint pattern

A common puzzle: you want to create a `T` inside the function **and** call a pointer-receiver method on it.

```go
type Config struct{ name string }
func (c *Config) Set(s string) { c.name = s } // pointer receiver

func Parse[T interface{ Set(string) }](s string) T {
	var v T
	v.Set(s) // T = Config does not satisfy the constraint (Set is on *Config)
	return v  // T = *Config compiles, but v is a nil pointer: Set panics
}
```

The fix is a second type parameter that **is** a pointer to the first:

```go
package main

import "fmt"

type Config struct{ name string }

func (c *Config) Set(s string) { c.name = s }

// PT must be *T and must have a Set method.
type Setter[T any] interface {
	*T
	Set(string)
}

func Parse[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s) // convert &v (a *T) to PT to call the method
	return v
}

func main() {
	c := Parse[Config]("prod") // PT is inferred as *Config
	fmt.Printf("%+v\n", c)
}
```

Output:

```text
{name:prod}
```

You will see this pattern in decoding and ORM libraries.

### 3.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Union without `~`, so named types are rejected | `~int \| ~string` |
| Using a constraint interface as a variable or field type | Use it only in `[T ...]`; for values use a normal interface |
| `~MyType` | `~` needs an underlying type: `~int` |
| Expecting `comparable` to protect you from panics with `any` | `comparable` with interface type arguments can still panic |
| Reinventing `cmp.Ordered` | `import "cmp"` |
| Ranging over a union of different slice types | `[S ~[]E, E any]` |

### 3.12 Practice

1. Write a `Number` constraint and `Average[T Number](xs []T) float64`. Make it work with `type Score uint8`.
2. Write `MaxBy[T any, K cmp.Ordered](xs []T, key func(T) K) T`.
3. Write a constraint `Stringish` that accepts any type with underlying type `string` or `[]byte`, and a function that upper-cases ASCII letters in it, returning the same type.
4. Use the pointer-method pattern to write `NewAll[T any, PT interface{ *T; Init() }](n int) []T` that creates `n` values and calls `Init` on each.

---

## 4. Type inference

### 4.1 What it is

**Type inference** lets you leave out type arguments when the compiler can work them out. You write `Max(1, 2)` instead of `Max[int](1, 2)`. Inference never changes what your program does; it only saves typing. If it fails you get a compile error, and you add the types by hand.

### 4.2 Inference from function arguments

The compiler matches each argument's type against the parameter's type:

```go
package main

import "fmt"

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func main() {
	// []int matches []T: T = int. func(int) string matches func(T) U: U = string.
	words := Map([]int{1, 2, 3}, func(i int) string { return fmt.Sprint(i, "!") })
	fmt.Printf("%q\n", words)
}
```

Output:

```text
["1!" "2!" "3!"]
```

### 4.3 Constraint type inference

Some type parameters do not appear in any argument but can be worked out from **another type parameter's constraint**:

```go
package main

import "fmt"

type Celsius []float64

// E does not appear in the arguments; it is inferred from S ~[]E.
func Scale[S ~[]E, E ~float64](s S, k E) S {
	out := make(S, len(s))
	for i, v := range s {
		out[i] = v * k
	}
	return out
}

func main() {
	temps := Celsius{10, 20}
	r := Scale(temps, 2) // S = Celsius (argument), E = float64 (from ~[]E)
	fmt.Printf("%v %T\n", r, r)
}
```

Output:

```text
[20 40] main.Celsius
```

### 4.4 Untyped constants

When the only information is untyped constants, Go picks the **default type** of the "largest" kind (Go 1.21+). Mixing `1` and `2.5` gives `float64`:

```go
package main

import "fmt"

func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	a := Max(1, 2)   // T = int
	b := Max(1, 2.5) // T = float64 (Go 1.21+; an error before)
	var f float64 = 3
	c := Max(f, 1) // typed argument wins: T = float64
	fmt.Printf("%T %T %T\n", a, b, c)
}
```

Output:

```text
int float64 float64
```

Typed arguments must agree. `Max(int32(1), int64(2))` fails: `T` cannot be both.

### 4.5 Inference from assignment (Go 1.21+)

A generic function can be used without instantiation when it is assigned to, or passed as, a value of a known function type:

```go
package main

import (
	"fmt"
	"slices"
	"strconv"
)

func Identity[T any](v T) T { return v }

func Apply[T, U any](xs []T, f func(T) U) []U {
	var out []U
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Double[T ~int | ~float64](v T) T { return v * 2 }

func main() {
	var f func(int) int = Identity // T inferred from the variable's type
	fmt.Println(f(7))

	// A generic function passed to a generic function (Go 1.21+):
	fmt.Println(Apply([]int{1, 2}, Double))
	fmt.Println(Apply([]int{1, 2}, strconv.Itoa))

	// Even works with generic standard library functions:
	xs := [][]int{{3, 1}, {2}}
	fmt.Println(slices.IndexFunc(xs, func(s []int) bool { return slices.Contains(s, 2) }))
}
```

Output:

```text
7
[2 4]
[1 2]
1
```

### 4.6 Partial explicit type arguments

You may give the **leading** type arguments and let the rest be inferred. Order your type parameters so that the ones that cannot be inferred come first:

```go
package main

import (
	"fmt"
	"strconv"
)

// To cannot be inferred (it only appears in the result), so it goes first.
func Convert[To, From any](xs []From, f func(From) To) []To {
	out := make([]To, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func Zero[T any]() T {
	var z T
	return z
}

func main() {
	s := Convert[string]([]int{1, 2}, strconv.Itoa) // From = int is inferred
	fmt.Printf("%q\n", s)

	// Nothing to infer from: you must say the type.
	fmt.Printf("%q\n", Zero[string]())
}
```

Output:

```text
["1" "2"]
""
```

### 4.7 When inference fails

```go
package main

func Zero[T any]() T { var z T; return z }

func Id[T any](v T) T { return v }

func Pair[T any](a, b T) []T { return []T{a, b} }

func main() {
	_ = Zero()              // nothing to infer from
	_ = Id(nil)             // untyped nil has no type
	_ = Pair(int32(1), 2.5) // 2.5 does not fit int32
	var x int = Zero()      // the result type is NOT used for inference
	_ = x
}
```

Compiler output:

```text
10:10: in call to Zero, cannot infer T (declared at 3:11)
11:8: in call to Id, cannot infer T (declared at 5:9)
12:21: cannot use 2.5 (untyped float constant) as int32 value in argument to Pair (truncated)
13:18: in call to Zero, cannot infer T (declared at 3:11)
```

| Situation | Can it infer? |
| --- | --- |
| Type parameter used in an argument | Yes |
| Type parameter only in another type parameter's constraint (`S ~[]E`) | Yes |
| Only untyped constants | Yes, default type |
| Assigning the uninstantiated function to a typed variable or passing it as an argument | Yes (Go 1.21+) |
| Type parameter appears **only** in the result | **No**. `x := Zero()` needs `Zero[int]()`. Even `var x int = Zero()` is an error |
| `nil` argument | **No** |
| Generic **type** composite literal `Pair{1, "a"}` | **No**. Write `Pair[int, string]{1, "a"}` (see 5.3) |

### 4.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting inference from the return type | Write the type argument explicitly |
| Putting the non-inferable parameter last | Put it first so callers can write `F[To](x)` |
| Mixing typed values of different types | Convert one argument |
| Passing `nil` to a `T` parameter | Pass a typed nil: `(*int)(nil)` |

### 4.9 Practice

1. Write `Parse[T any](s string, conv func(string) (T, error)) (T, error)`. Call it with `strconv.Atoi` without writing `[int]`.
2. Write `Must[T any](v T, err error) T` and call it with `Must(strconv.Atoi("42"))`. Why does inference work here?
3. Re-order the parameters of a `func Collect[From, To any]` you wrote earlier so callers can supply only `To`.

---

## 5. Generic types

### 5.1 Declaring a generic type

Any defined type can have type parameters: structs, slices, maps, funcs, channels and interfaces.

```go
type Stack[T any] struct{ items []T }      // struct
type List[T any] []T                       // slice
type Set[T comparable] map[T]struct{}      // map
type Pair[K comparable, V any] struct {    // two parameters
	Key K
	Val V
}
type Predicate[T any] func(T) bool         // function type
type Container[T any] interface {          // generic interface
	Add(T)
	All() []T
}
```

### 5.2 Methods on generic types

Methods repeat the type parameters in the receiver. You may rename them, or use `_` if a method does not need them.

```go
package main

import (
	"errors"
	"fmt"
)

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, errors.New("empty stack")
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, nil
}

// Renamed type parameter: E means the same as T here.
func (s *Stack[E]) Peek() (E, bool) {
	if len(s.items) == 0 {
		var zero E
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// _ when the method does not use the type parameter.
func (s *Stack[_]) Len() int { return len(s.items) }

func main() {
	var s Stack[string] // the zero value is ready to use
	s.Push("a")
	s.Push("b")
	fmt.Println(s.Len())
	fmt.Println(s.Peek())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
}
```

Output:

```text
2
b true
b <nil>
a <nil>
 empty stack
```

### 5.3 Instantiating a generic type

A generic type must be instantiated with type arguments before you use it. **There is no inference for type names or composite literals.**

```go
package main

import "fmt"

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

// A constructor function gets inference for free.
func NewPair[K comparable, V any](k K, v V) Pair[K, V] { return Pair[K, V]{k, v} }

func main() {
	a := Pair[string, int]{"age", 30} // explicit
	b := NewPair("ok", true)          // inferred through the function
	fmt.Printf("%+v %T\n", a, a)
	fmt.Printf("%+v %T\n", b, b)
}
```

Output:

```text
{Key:age Val:30} main.Pair[string,int]
{Key:ok Val:true} main.Pair[string,bool]
```

`Pair{"age", 30}` is a compile error: `cannot use generic type Pair[K comparable, V any] without instantiation`.

Every instantiation is a **different type**: `Stack[int]` and `Stack[string]` are as unrelated as `[]int` and `[]string`. You cannot assign one to the other, and a `[]Stack[any]` cannot hold a `Stack[int]`.

### 5.4 A generic set with methods

```go
package main

import (
	"fmt"
	"slices"
)

type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	for _, it := range items {
		s.Add(it)
	}
	return s
}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
func (s Set[T]) Len() int     { return len(s) }
func (s Set[T]) Union(o Set[T]) Set[T] {
	out := NewSet[T]()
	for k := range s {
		out.Add(k)
	}
	for k := range o {
		out.Add(k)
	}
	return out
}

// Sorted output needs an ordered T, which Set does not require.
// A top-level function can add the stricter constraint.
func SortedOf[T interface {
	comparable
	~int | ~string
}](s Set[T]) []T {
	out := make([]T, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func main() {
	a := NewSet(1, 2, 3)
	b := NewSet(3, 4)
	u := a.Union(b)
	fmt.Println(u.Len(), u.Has(4), u.Has(9))
	fmt.Println(SortedOf(u))
}
```

Output:

```text
4 true false
[1 2 3 4]
```

Note the last point: **a method cannot add constraints** to the type's parameters. `Set[T comparable]` has methods for every comparable `T`. If an operation needs `T` to be ordered, write a top-level function with the stricter constraint.

### 5.5 Recursive generic types

A generic type may refer to itself, with the **same** type arguments:

```go
package main

import (
	"cmp"
	"fmt"
)

type Tree[T cmp.Ordered] struct {
	root *node[T]
}

type node[T cmp.Ordered] struct {
	val         T
	left, right *node[T] // refers to itself: fine
}

func (t *Tree[T]) Insert(v T) {
	t.root = insert(t.root, v)
}

func insert[T cmp.Ordered](n *node[T], v T) *node[T] {
	if n == nil {
		return &node[T]{val: v}
	}
	if v < n.val {
		n.left = insert(n.left, v)
	} else {
		n.right = insert(n.right, v)
	}
	return n
}

func (t *Tree[T]) InOrder() []T {
	var out []T
	var walk func(*node[T])
	walk = func(n *node[T]) {
		if n == nil {
			return
		}
		walk(n.left)
		out = append(out, n.val)
		walk(n.right)
	}
	walk(t.root)
	return out
}

func main() {
	var t Tree[string]
	for _, w := range []string{"m", "c", "x", "a"} {
		t.Insert(w)
	}
	fmt.Println(t.InOrder())
}
```

Output:

```text
[a c m x]
```

A type that refers to itself with a **growing** type argument, like `type Bad[T any] struct{ next *Bad[[]T] }`, is rejected: it would need infinitely many instantiations.

### 5.6 Generic interfaces

An interface can have type parameters. This lets you describe "a container of `T`" or "something comparable to `T`":

```go
package main

import "fmt"

type Container[T any] interface {
	Add(T)
	Items() []T
}

type Bag[T any] struct{ items []T }

func (b *Bag[T]) Add(v T)    { b.items = append(b.items, v) }
func (b *Bag[T]) Items() []T { return b.items }

// Works with any Container of any T.
func Fill[T any](c Container[T], vs ...T) {
	for _, v := range vs {
		c.Add(v)
	}
}

func main() {
	b := &Bag[int]{}
	Fill[int](b, 1, 2, 3) // explicit
	Fill(b, 4)            // inferred
	fmt.Println(b.Items())

	var c Container[int] = b // ordinary interface value of an instantiated interface
	fmt.Println(len(c.Items()))
}
```

Output:

```text
[1 2 3 4]
4
```

Since Go 1.21 inference also matches **methods**: `*Bag[int]` has `Add(int)` and `Items() []int`, so passing it where a `Container[T]` is expected tells the compiler that `T = int`, even with no other arguments (`Fill(b)` compiles).

### 5.7 Restrictions on generic types

```go
package main

type Wrapper[T any] struct {
	T // compile error: cannot embed a type parameter
}

type Box[T any] struct{ v T }

// This does NOT mean "a method only for Box[int]".
// It declares a type parameter NAMED int that hides the real int.
func (b Box[int]) Next() int { return b.v + 1 }

func main() {}
```

Compiler output:

```text
4:2: embedded field type cannot be a (pointer to a) type parameter
11:39: invalid operation: b.v + 1 (mismatched types int /* with int declared at 11:13 */ and untyped int)
```

| Restriction | Why / workaround |
| --- | --- |
| Cannot embed a type parameter (`struct{ T }`) | The compiler could not know which fields and methods get promoted. Use a named field `Val T` |
| No methods for one instantiation only (`func (b Box[int])`) | The name in the receiver **declares** a type parameter. Write a top-level function `func NextInt(b Box[int]) int` |
| Methods cannot add constraints | Use a top-level function with a tighter constraint (5.4) |
| A type parameter cannot be used as a constraint alone in another type (`[T any, U T]`) | Not allowed |
| Generic type must be instantiated to be used | `Stack[int]`, not `Stack` |
| Type assertion to an uninstantiated type `x.(Stack)` | Assert to a specific instantiation `x.(Stack[int])` |

### 5.8 Practice

1. Build `Queue[T any]` with `Enqueue`, `Dequeue (T, bool)`, `Len`. Make the zero value usable.
2. Build `Cache[K comparable, V any]` with a max size that evicts the oldest key.
3. Give your `Tree[T]` a `Contains(v T) bool` method and a `Min() (T, bool)` method.
4. Write `type Optional[T any] struct{ v T; ok bool }` with `Some`, `None`, `Get`, and `OrElse`.

---

## 6. Generic methods

> **Requires Go 1.27+.** Your `go.mod` must say `go 1.27` (or later). With a Go 1.27 toolchain but `go 1.26` in `go.mod`, the compiler reports `generic method requires go1.27 or later (-lang was set to go1.26; check go.mod)`. Older toolchains reject the syntax outright.

### 6.1 The problem before Go 1.27

Until Go 1.27 a method could use its type's parameters but could not declare **new** ones. So you could not write `stack.Map(func(int) string)` returning a `Stack[string]`. You had to write a top-level function:

```go
// Before Go 1.27: a top-level function
func MapStack[T, U any](s *Stack[T], f func(T) U) *Stack[U]
```

That works, but you cannot chain calls (`s.Map(f).Filter(g)`), and the function lives far from the type.

### 6.2 Syntax

A method may now have its own type parameter list after its name, just like a function:

```text
func (recv Type[T]) Name[U Constraint](params) results
```

```go
package main

import (
	"fmt"
	"strings"
)

type List[T any] struct{ items []T }

func Of[T any](xs ...T) List[T] { return List[T]{xs} }

// Map has its own type parameter U, in addition to the list's T.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make([]U, len(l.items))
	for i, v := range l.items {
		out[i] = f(v)
	}
	return List[U]{out}
}

func (l List[T]) Filter(keep func(T) bool) List[T] {
	var out []T
	for _, v := range l.items {
		if keep(v) {
			out = append(out, v)
		}
	}
	return List[T]{out}
}

// Reduce introduces A, the accumulator type.
func (l List[T]) Reduce[A any](init A, f func(A, T) A) A {
	acc := init
	for _, v := range l.items {
		acc = f(acc, v)
	}
	return acc
}

func main() {
	words := Of("go", "is", "fun", "and", "fast")

	// Method chaining across element types: List[string] -> List[string] -> List[int]
	lengths := words.
		Filter(func(s string) bool { return len(s) > 2 }).
		Map(func(s string) int { return len(s) })
	fmt.Println(lengths.items)

	joined := words.Reduce("", func(acc string, s string) string {
		return acc + strings.ToUpper(s[:1])
	})
	fmt.Println(joined)
}
```

Output:

```text
[3 3 4]
GIFAF
```

### 6.3 On non-generic types, pointer receivers and explicit instantiation

The receiver type does not have to be generic, and the usual pointer-receiver rules apply. Type arguments can be inferred or written out:

```go
package main

import "fmt"

type Counter struct{ total float64 }

// A non-generic type with a generic method.
func (c *Counter) Add[T ~int | ~float64](v T) {
	c.total += float64(v)
}

type Meters float64

func main() {
	var c Counter
	c.Add(2)             // T = int (inferred)
	c.Add(Meters(1.5))   // T = Meters
	c.Add[float64](0.25) // explicit
	fmt.Println(c.total)
}
```

Output:

```text
3.75
```

### 6.4 Method values and method expressions

A generic method must be instantiated before it becomes a value:

```go
package main

import "fmt"

type Fmt struct{ prefix string }

func (f Fmt) Show[T any](v T) string { return fmt.Sprintf("%s%v", f.prefix, v) }

func main() {
	f := Fmt{"> "}

	showInt := f.Show[int] // method value: receiver bound, T = int
	fmt.Println(showInt(42))

	expr := Fmt.Show[string] // method expression: receiver is the first argument
	fmt.Println(expr(Fmt{"# "}, "title"))

	var g func(bool) string = f.Show // inferred from the variable's type
	fmt.Println(g(true))
}
```

Output:

```text
> 42
# title
> true
```

### 6.5 The big rule: generic methods do not take part in interfaces

This is the reason generic methods took 13 years. An interface is satisfied at run time through a method table, but a generic method has no single piece of code to put in that table: there is a different version for every type argument. So Go 1.27 settles it with two rules:

1. **An interface cannot declare a generic method.**
2. **A generic method never satisfies an interface method**, not even when the signatures look the same after instantiation. Generic methods are also invisible to reflection and to type assertions.

```go
package main

type Getter interface {
	Get(int) int
}

type Store struct{}

func (Store) Get[T any](v T) T { return v }

type Generic interface {
	Pick[T any](T) T // rule 1
}

func main() {
	var _ Getter = Store{} // rule 2
}
```

Compiler output:

```text
12:6: interface method must have no type parameters
12:14: undefined: T
16:17: cannot use Store{} (value of struct type Store) as Getter value in variable declaration: Store does not implement Getter (wrong type for method Get)
		have Get[T any](T) T
		want Get(int) int
```

And at run time:

```go
package main

import (
	"fmt"
	"reflect"
)

type Store struct{}

func (Store) Get[T any](v T) T { return v }
func (Store) Name() string     { return "store" }

func main() {
	var x any = Store{}
	_, ok := x.(interface{ Get(int) int })
	fmt.Println("satisfies Get(int) int:", ok)
	fmt.Println("methods seen by reflect:", reflect.TypeOf(x).NumMethod()) // only Name
}
```

Output:

```text
satisfies Get(int) int: false
methods seen by reflect: 1
```

If you need a type to satisfy an interface, give it a **normal** method (it may call a generic one internally):

```go
func (s Store) GetInt(v int) int { return s.Get(v) } // satisfies interface{ GetInt(int) int }
```

### 6.6 Combining with embedding

Generic methods are promoted through embedding like any other method:

```go
package main

import "fmt"

type Base struct{}

func (Base) Echo[T any](v T) T { return v }

type Service struct {
	Base // promotes Echo
	name string
}

func main() {
	s := Service{name: "api"}
	fmt.Println(s.Echo("hello"), s.Echo(3.5))
}
```

Output:

```text
hello 3.5
```

### 6.7 When to use generic methods

| Use a generic method when | Use a top-level generic function when |
| --- | --- |
| The operation clearly belongs to the type (`list.Map`, `query.Scan`) | The operation combines several types equally (`Zip(a, b)`) |
| You want fluent chaining | You need the code to compile with Go older than 1.27 |
| You do **not** need the method to satisfy an interface | You must satisfy an interface (use a normal method) |

### 6.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go.mod` says `go 1.26` or older | Set `go 1.27`; check `go version` |
| Expecting a type to satisfy an interface via a generic method | Add a non-generic method |
| Declaring `Get[T any]() T` in an interface | Not allowed; use a generic interface `Getter[T]` with `Get() T` instead |
| `v := obj.Method` for a generic method | Instantiate: `obj.Method[int]`, or assign to a typed func variable |

### 6.9 Practice

1. Add `FlatMap[U any](f func(T) []U) List[U]` and `GroupBy[K comparable](key func(T) K) map[K][]T` to `List[T]`.
2. Write `type Result[T any] struct{ val T; err error }` with a method `Then[U any](f func(T) (U, error)) Result[U]` that skips `f` when there is an error.
3. Explain, in two sentences, why `Store` above cannot satisfy `interface{ Get(int) int }`.

---

## 7. Self-referential constraints

> **The pattern** works since Go 1.18. **Letting a generic type mention itself in its own type parameter list** needs **Go 1.26+**.

### 7.1 The problem: "a T that can be compared with another T"

Say you want `Min` for any type that has a `Less` method. The method's parameter must be the **same** type as the receiver: `Age.Less(Age)`, `Version.Less(Version)`. A normal interface cannot say "the same type as me":

```go
type Lesser interface {
	Less(other ???) bool // what type goes here?
}
```

### 7.2 The pattern: pass `T` to its own constraint

Make the constraint generic and instantiate it **with the type parameter itself**: `[T Lesser[T]]`. This has worked since Go 1.18:

```go
package main

import "fmt"

type Lesser[T any] interface {
	Less(T) bool
}

// T must have a method Less(T) bool: "T can be compared with T".
func Min[T Lesser[T]](xs ...T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x.Less(m) {
			m = x
		}
	}
	return m
}

type Version struct{ Major, Minor int }

func (v Version) Less(o Version) bool {
	if v.Major != o.Major {
		return v.Major < o.Major
	}
	return v.Minor < o.Minor
}

func (v Version) String() string { return fmt.Sprintf("v%d.%d", v.Major, v.Minor) }

func main() {
	fmt.Println(Min(Version{1, 4}, Version{1, 2}, Version{2, 0}))
}
```

Output:

```text
v1.2
```

This is known as **F-bounded polymorphism**. `[T Lesser[T]]` reads: "T, where T is a Lesser of T".

### 7.3 What Go 1.26 adds

Before Go 1.26 a **generic type** could not refer to itself in its own type parameter list. This was an error:

```go
// Go 1.25 and older: "invalid recursive type: Ordered refers to itself"
type Ordered[T Ordered[T]] interface {
	Less(T) bool
}
```

Since Go 1.26 it is allowed. The constraint now **guarantees** that its type argument is itself an `Ordered`, which matters when the interface has methods that **return** or **accept** other members of the same family:

```go
package main

import "fmt"

// Go 1.26+: Ordered mentions itself in its own type parameter list.
type Ordered[T Ordered[T]] interface {
	Less(T) bool
}

// A tree whose elements are ordered by their own Less method.
type Tree[T Ordered[T]] struct {
	root *node[T]
}

type node[T Ordered[T]] struct {
	v           T
	left, right *node[T]
}

func (t *Tree[T]) Insert(v T) {
	p := &t.root
	for *p != nil {
		if v.Less((*p).v) {
			p = &(*p).left
		} else {
			p = &(*p).right
		}
	}
	*p = &node[T]{v: v}
}

func (t *Tree[T]) Walk(f func(T)) {
	var walk func(*node[T])
	walk = func(n *node[T]) {
		if n != nil {
			walk(n.left)
			f(n.v)
			walk(n.right)
		}
	}
	walk(t.root)
}

type Word string

func (a Word) Less(b Word) bool { return len(a) < len(b) || (len(a) == len(b) && a < b) }

func main() {
	var t Tree[Word]
	for _, w := range []Word{"gopher", "go", "is", "fast", "a"} {
		t.Insert(w)
	}
	t.Walk(func(w Word) { fmt.Print(w, " ") })
	fmt.Println()
}
```

Output:

```text
a go is fast gopher 
```

### 7.4 A richer example: graph nodes

Self-reference shines when the methods return the **same family of types**. Here each node knows its neighbours, which are nodes of the same type:

```go
package main

import "fmt"

// Go 1.26+: a Node's edges are Nodes of the same type.
type Node[N Node[N]] interface {
	comparable
	Edges() []N
}

// Generic breadth-first search over ANY graph whose node type satisfies Node.
func BFS[N Node[N]](start N, visit func(N)) {
	seen := map[N]bool{start: true}
	queue := []N{start}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		visit(n)
		for _, e := range n.Edges() {
			if !seen[e] {
				seen[e] = true
				queue = append(queue, e)
			}
		}
	}
}

type City string

var roads = map[City][]City{
	"Paris": {"Lyon", "Lille"},
	"Lyon":  {"Nice", "Paris"},
	"Lille": {"Paris"},
	"Nice":  {},
}

func (c City) Edges() []City { return roads[c] }

func main() {
	BFS(City("Paris"), func(c City) { fmt.Print(c, " ") })
	fmt.Println()
}
```

Output:

```text
Paris Lyon Lille Nice 
```

### 7.5 Edge cases

- The type argument must satisfy the constraint **with itself**: `Min[Version]` checks that `Version` has `Less(Version) bool`. A `Less(any) bool` method does **not** match.
- Pointer receivers: if `Less` has a pointer receiver, use `Min[*Version]` and the method must be `func (v *Version) Less(o *Version) bool`.
- Built-in types have no methods, so `Min(3, 1)` does not work with `Lesser[T]`; use `cmp.Ordered` for those.
- A self-referential **constraint interface** still cannot be used as a variable type if it contains type elements (like `comparable` in `Node` above).

### 7.6 Practice

1. Write `type Shape[S Shape[S]] interface{ Scale(float64) S; Area() float64 }` and a function `Grow[S Shape[S]](s S) S` that scales a shape until its area is at least 100.
2. Write `SortAll[T Lesser[T]](xs []T)` using `slices.SortFunc` and `Less`.
3. Try the `Ordered[T Ordered[T]]` declaration with `go 1.25` in `go.mod` and read the error.

---

## 8. Generic type aliases

> **Requires Go 1.24+.** (Go 1.23 had it behind `GOEXPERIMENT=aliastypeparams`.)

### 8.1 Aliases recap

A **type alias** `type A = B` gives another name to the **same** type. Unlike a type definition (`type A B`), it creates no new type: values move freely between `A` and `B`, and they share methods.

### 8.2 Aliases with type parameters

Since Go 1.24 an alias can have its own type parameters:

```go
package main

import "fmt"

// A shorter name for a common generic shape.
type Set[K comparable] = map[K]struct{}

// Fix some type arguments and leave others open.
type StringMap[V any] = map[string]V

type Pair[A, B any] struct {
	First  A
	Second B
}

// Rename (or re-order) the parameters of another generic type.
type Entry[V any] = Pair[string, V]

func main() {
	s := Set[int]{1: {}, 2: {}}
	var raw map[int]struct{} = s // identical types: no conversion needed
	fmt.Println(len(raw))

	m := StringMap[float64]{"pi": 3.14}
	fmt.Printf("%T\n", m)

	e := Entry[bool]{"debug", true}
	fmt.Printf("%T %+v\n", e, e)
}
```

Output:

```text
2
map[string]float64
main.Pair[string,bool] {First:debug Second:true}
```

Note that `%T` prints the **real** type. The alias is only a name used at compile time.

### 8.3 Why: moving types between packages

The main reason aliases exist is **gradual refactoring**. If you move `Cache[K, V]` from package `old` to package `new`, you can leave an alias behind so existing code keeps compiling:

```go
// package old
import "example.com/new"

// Deprecated: use new.Cache.
type Cache[K comparable, V any] = new.Cache[K, V]
```

Before Go 1.24 this was impossible for generic types: you could only alias one instantiation (`type IntCache = new.Cache[string, int]`).

### 8.4 Rules and edge cases

```go
package main

type Set[K comparable] = map[K]struct{}

// 1. Cannot declare methods on a generic alias.
func (s Set[K]) Has(k K) bool { _, ok := s[k]; return ok }

type Strict[T comparable] struct{ v T }

// 2. The alias's constraints must satisfy the target's constraints.
type Loose[T any] = Strict[T]

func main() {}
```

Compiler output:

```text
6:9: cannot define new methods on generic alias type Set[K comparable]
11:28: T does not satisfy comparable
```

| Rule | Detail |
| --- | --- |
| No methods on generic aliases | A method needs a defined type. Use `type Set[K comparable] map[K]struct{}` (a definition) if you need methods |
| Constraints must be at least as strict as the target's | `type Loose[T any] = Strict[T]` fails because `Strict` needs `comparable` |
| A generic alias must be instantiated when used | `Set[int]`, not `Set` |
| Non-generic aliases to instantiated types always worked | `type IntSet = Set[int]` (Go 1.18+) |
| An alias is **not** a new type | `%T`, reflection and type switches see the target type |

### 8.5 Alias vs definition

| | `type Set[K comparable] = map[K]struct{}` (alias) | `type Set[K comparable] map[K]struct{}` (definition) |
| --- | --- | --- |
| New type? | No | Yes |
| Can add methods? | No | Yes |
| Assign to/from `map[K]struct{}` without conversion? | Yes | Yes, because one side is unnamed |
| Typical use | Shorter names, moving types between packages | Building your own abstractions |

### 8.6 Practice

1. Define `type Matrix[T ~int | ~float64] = [][]T` and write a function `Identity[T ~int | ~float64](n int) Matrix[T]`.
2. Create two packages and move a generic type from one to the other, leaving a deprecated alias behind. Check that old callers still build.
3. Try to add a method to a generic alias. Read the error, then switch to a type definition.

---

## 9. When not to use generics

Generics are a tool, not a goal. Go's own guidance is simple: **write the plain code first; reach for type parameters when you notice you are writing the same code for different types.**

### 9.1 When an interface is enough

If all your function does is **call methods** on the value, use an interface. It is shorter and does not create one copy per type.

```go
// Unnecessary generics:
func WriteAll[W io.Writer](w W, data []byte) error {
	_, err := w.Write(data)
	return err
}

// Simpler and equally type safe:
func WriteAll(w io.Writer, data []byte) error {
	_, err := w.Write(data)
	return err
}
```

A useful test: **would the type parameter appear in only one place?** If `T` appears only in one parameter and nowhere else (not in results, not in other params, not in `[]T`), an interface is almost always better.

| Situation | Better choice |
| --- | --- |
| You only call methods on the value | Interface |
| The behaviour is different for each type | Interface with one implementation per type |
| You need values of different types in one collection | Interface (`[]Shape`) |
| Several values must have the **same** type (`a, b T`), or the result has the input type | Generics |
| You work with slices, maps or channels of any element type | Generics |
| You need operators like `<` or `+` | Generics |

### 9.2 When the implementation differs per type

If you are writing `switch any(v).(type)` inside a generic function, each type needs its own code. That is what interfaces and methods are for:

```go
// Do not do this:
func Encode[T int | string | bool](v T) string {
	switch x := any(v).(type) {
	case int:    return strconv.Itoa(x)
	case string: return strconv.Quote(x)
	case bool:   return strconv.FormatBool(x)
	}
	panic("unreachable")
}
```

Give each type an `Encode()` method, or keep three small functions.

### 9.3 When there is only one type

`func Process[T User](u T)` with exactly one caller and one type is just `func Process(u User)` written in a harder way. Do not make code generic "for the future"; it is easy to add type parameters later, and harder to remove them.

### 9.4 When reflection-style behaviour is needed

Generics cannot inspect struct fields, tags or method names. Encoders, ORMs and validators still need `reflect` (or code generation). Generics can **wrap** such code to make the API typed (for example `func Decode[T any](data []byte) (T, error)`), but they cannot replace it.

### 9.5 Performance: it depends

Go compiles generic code with a technique called **GC shape stenciling with dictionaries**:

- All type arguments with the same **GC shape** share one compiled copy of the function. All pointer types share one shape; `int` and `int64` on 64-bit share one; each distinct struct layout gets its own.
- The shared copy receives a hidden **dictionary** with type information and method pointers.

Consequences:

| Case | Speed |
| --- | --- |
| `T` is a basic value type (`int`, `float64`, `string`) used with operators | Usually as fast as hand-written code |
| `T` is a pointer or interface type and you **call methods** on it | Method calls go through the dictionary; can be **slower** than a plain interface call, and harder to inline |
| Avoiding `any` boxing in containers (`Stack[int]` vs `Stack` of `any`) | Usually **faster**, fewer allocations |

Never choose generics "for speed" without a benchmark (see 02.advanced/07.advanced-testing).

### 9.6 Readability checklist

Before you add a type parameter, ask:

1. Does it remove real duplication **today**?
2. Will a reader understand the constraint in a few seconds?
3. Would an interface do the same job?
4. Is the type parameter used in more than one place in the signature?
5. Can callers rely on inference, or must they type `[A, B, C]` every time?

If you answered "no" to 1 or "yes" to 3, keep the code non-generic.

### 9.7 Good and bad examples side by side

| Good use of generics | Better without generics |
| --- | --- |
| `slices.Contains[S ~[]E, E comparable]` | `func Log[T fmt.Stringer](v T)` → `func Log(v fmt.Stringer)` |
| `type Cache[K comparable, V any]` | `func Save[T Model](db *DB, m T)` where only `m.ID()` is called |
| `func Map[T, U any]([]T, func(T) U) []U` | `func Run[T Job](j T)` with one implementation of `Job` |
| `atomic.Pointer[T]`, `sync.OnceValue[T]` | A generic function full of `switch any(v).(type)` |

### 9.8 Practice

1. Find a generic function in this README that would be clearer as an interface-based function, and rewrite it.
2. Write a benchmark comparing `Sum[T Number]([]T)` with `SumInts([]int)`. Then compare a generic `Max[T Lesser[T]]` on a pointer type with an interface-based version.
3. Review a library you use. Which generic APIs pass the checklist in 9.6? Which do not?

---

## Summary

- Type parameters let you write one function or type for many types, checked at compile time: `func F[T Constraint](x T)`.
- A constraint is an interface. Its **type set** decides which types are allowed and which operations work inside the function.
- Use `~T` to accept named types built on `T`. Use `comparable` for `==` and `cmp.Ordered` for `<`. `comparable` with interface types can still panic.
- Inference works from arguments, constraints, untyped constants and assignments, but **never** from the result type alone, and never for generic type literals.
- Generic types need explicit instantiation. Methods may not add constraints, cannot target one instantiation, and (until Go 1.27) could not add type parameters.
- **Go 1.27** generic methods allow `list.Map[U](...)`, but they never satisfy interfaces and cannot be declared in interfaces.
- **Go 1.26** lets a generic type refer to itself in its type parameter list (`type Ordered[T Ordered[T]] interface{...}`).
- **Go 1.24** generic aliases (`type Set[K comparable] = map[K]struct{}`) help refactoring; they cannot have methods.
- Prefer interfaces when you only call methods. Add generics when you see real duplication over types.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can explain the difference between `int` and `~int` in a constraint.
- [ ] You can write `Map`, `Filter` and a generic `Stack[T]` without looking.
- [ ] You know why a generic method cannot satisfy an interface.
- [ ] You have solved the practice questions in each section.

---

[↑ 02.advanced](../README.md) | [02.iterators →](../02.iterators/README.md)
