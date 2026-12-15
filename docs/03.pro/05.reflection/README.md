# Reflection

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27** on linux/amd64. Package `reflect` has been in Go since 1.0. Features that need a newer Go are marked with the version that added them (for example `reflect.TypeFor` is Go 1.22+, `Value.Seq` is Go 1.23+, `reflect.TypeAssert` is Go 1.25+, `Type.Fields` is Go 1.26+).

## Goal

The reflect package, the laws of reflection and when to use it.

Reflection is the ability of a program to look at its own values and types **at run time**: "what type is this `any`?", "what fields does this struct have?", "what does the `json` tag on this field say?", "set field number 3 to 42". It is what makes `fmt.Println`, `encoding/json`, `text/template`, `database/sql` scanners, ORMs and validators work on types they have never seen.

## Contents

- [Quick reference](#quick-reference)
- [1. reflect.Type and reflect.Value](#1-reflecttype-and-reflectvalue)
  - [1.1 What reflection is and why Go has it](#11-what-reflection-is-and-why-go-has-it)
  - [1.2 The entry points: `TypeOf`, `ValueOf`, `TypeFor`](#12-the-entry-points-typeof-valueof-typefor)
  - [1.3 Kind versus Type](#13-kind-versus-type)
  - [1.4 Inspecting a `Type`](#14-inspecting-a-type)
  - [1.5 Reading values out of a `Value`](#15-reading-values-out-of-a-value)
  - [1.6 Struct fields and struct tags](#16-struct-fields-and-struct-tags)
  - [1.7 Methods](#17-methods)
  - [1.8 Calling functions: `Call`, `CallSlice`, `MakeFunc`](#18-calling-functions-call-callslice-makefunc)
  - [1.9 Creating values](#19-creating-values)
  - [1.10 Comparing values: `DeepEqual`, `Value.Equal`, `Comparable`](#110-comparing-values-deepequal-valueequal-comparable)
  - [1.11 The zero `Value` and `IsValid`](#111-the-zero-value-and-isvalid)
  - [1.12 Common mistakes](#112-common-mistakes)
  - [1.13 Practice](#113-practice)
- [2. Laws of reflection](#2-laws-of-reflection)
  - [2.1 First, the interface value](#21-first-the-interface-value)
  - [2.2 Law 1: reflection goes from interface value to reflection object](#22-law-1-reflection-goes-from-interface-value-to-reflection-object)
  - [2.3 Law 2: reflection goes from reflection object back to interface value](#23-law-2-reflection-goes-from-reflection-object-back-to-interface-value)
  - [2.4 Law 3: to modify a reflection object, the value must be settable](#24-law-3-to-modify-a-reflection-object-the-value-must-be-settable)
  - [2.5 Interfaces inside values](#25-interfaces-inside-values)
  - [2.6 Nil handling, one table](#26-nil-handling-one-table)
  - [2.7 Reflection and performance](#27-reflection-and-performance)
  - [2.8 When to use reflection, and when not to](#28-when-to-use-reflection-and-when-not-to)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Reflect iterators](#3-reflect-iterators) (Go 1.23+ (`Seq`), Go 1.26+ (`Fields`, `Methods`))
  - [3.1 The classic loops versus the iterator loops](#31-the-classic-loops-versus-the-iterator-loops)
  - [3.2 `Type.Fields`, `Type.Methods`, `Type.Ins`, `Type.Outs` (Go 1.26+)](#32-typefields-typemethods-typeins-typeouts-go-126)
  - [3.3 `Value.Fields` and `Value.Methods` (Go 1.26+)](#33-valuefields-and-valuemethods-go-126)
  - [3.4 `Value.Seq` and `Value.Seq2` (Go 1.23+)](#34-valueseq-and-valueseq2-go-123)
  - [3.5 Rewriting a reflective walker with iterators](#35-rewriting-a-reflective-walker-with-iterators)
  - [3.6 Edge cases and mistakes](#36-edge-cases-and-mistakes)
  - [3.7 Practice](#37-practice)
- [4. Build a struct validator](#4-build-a-struct-validator)
  - [4.1 Requirements](#41-requirements)
  - [4.2 Design: parse once, check many times](#42-design-parse-once-check-many-times)
  - [4.3 Rules are plain functions over `reflect.Value`](#43-rules-are-plain-functions-over-reflectvalue)
  - [4.4 Walking the value](#44-walking-the-value)
  - [4.5 The complete program](#45-the-complete-program)
  - [4.6 Testing it](#46-testing-it)
  - [4.7 Edge cases this validator handles, and the ones it leaves to you](#47-edge-cases-this-validator-handles-and-the-ones-it-leaves-to-you)
  - [4.8 Practice](#48-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| The dynamic type of a value | `reflect.TypeOf(x)` |
| A `Type` without a value (Go 1.22+) | `reflect.TypeFor[T]()` |
| A handle to read or change a value | `reflect.ValueOf(x)` / `reflect.ValueOf(&x).Elem()` |
| The category (int, struct, slice, ...) | `t.Kind()` or `v.Kind()` |
| Go back from `Value` to a normal value | `v.Interface().(T)` or `reflect.TypeAssert[T](v)` (Go 1.25+) |
| Check that you may change a value | `v.CanSet()` |
| Set a value | `v.Set(...)`, `v.SetInt(...)`, `v.SetString(...)` |
| Loop over struct fields | `for i := range t.NumField() { f := t.Field(i) }` or `for f := range t.Fields()` (Go 1.26+) |
| Read a struct tag | `f.Tag.Get("json")`, `f.Tag.Lookup("json")` |
| Call a method by name | `v.MethodByName("Hello").Call(nil)` |
| Range over any rangeable value (Go 1.23+) | `for k, e := range v.Seq2() { ... }` |
| Make a new value of a type | `reflect.New(t).Elem()` / `reflect.Zero(t)` |
| Deep compare two values | `reflect.DeepEqual(a, b)` |
| Does a type implement an interface? | `t.Implements(reflect.TypeFor[fmt.Stringer]())` |

---

## 1. reflect.Type and reflect.Value

### 1.1 What reflection is and why Go has it

Go is statically typed: the compiler knows the type of every variable. But some code must work on **any** type, chosen by the caller:

- `fmt.Println(x)` prints ints, structs, maps and pointers it has never seen.
- `json.Marshal(v)` walks the fields of any struct and reads their `json:"..."` tags.
- `sql.Rows.Scan(&a, &b)` writes into pointers of different types.
- A validator reads `validate:"required"` tags on any struct.

These functions receive an `any` (an interface value). An interface value carries two things: a **type** and a **value**. Package `reflect` lets you open that box and look inside.

The whole package is built on two types:

| Type | Answers the question | Example |
| --- | --- | --- |
| `reflect.Type` | "What **is** it?" Name, kind, fields, methods, element type, size | `reflect.TypeOf(42)` → `int` |
| `reflect.Value` | "What does it **hold**?" Read and (sometimes) change the data | `reflect.ValueOf(42).Int()` → `42` |

`reflect.Type` is an **interface** (many implementations inside the runtime). `reflect.Value` is a **struct** (a small handle: type pointer, data pointer, flags). Both are cheap to copy.

### 1.2 The entry points: `TypeOf`, `ValueOf`, `TypeFor`

```go
package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{"Ann", 30}

	t := reflect.TypeOf(u)  // reflect.Type
	v := reflect.ValueOf(u) // reflect.Value

	fmt.Println("type:   ", t)        // package-qualified name
	fmt.Println("name:   ", t.Name()) // just the name
	fmt.Println("pkgpath:", t.PkgPath())
	fmt.Println("kind:   ", t.Kind())
	fmt.Println("value:  ", v)        // fmt prints the value inside
	fmt.Println("v.Type: ", v.Type()) // a Value also knows its Type

	// Go 1.22+: get a Type from a type, without needing a value.
	fmt.Println(reflect.TypeFor[User]() == t)
	fmt.Println(reflect.TypeFor[error]()) // an interface type
	fmt.Println(reflect.TypeFor[[]*User]())
}
```

Output:

```text
type:    main.User
name:    User
pkgpath: main
kind:    struct
value:   {Ann 30}
v.Type:  main.User
true
error
[]*main.User
```

Key facts:

- `reflect.TypeOf(x)` is the same as `reflect.ValueOf(x).Type()`.
- `Type` values are **comparable with `==`**: two `Type`s are equal exactly when they describe the same type. Use them as map keys for caches.
- `TypeOf` takes an `any`, so passing an interface variable gives you the **dynamic** type inside it, never the interface type. To get an interface type itself, use `reflect.TypeFor[error]()` (Go 1.22+) or the old trick `reflect.TypeOf((*error)(nil)).Elem()`.

```go
package main

import (
	"errors"
	"fmt"
	"reflect"
)

func main() {
	var err error = errors.New("boom")
	fmt.Println(reflect.TypeOf(err)) // dynamic type, not "error"

	// Two ways to get the interface type itself.
	fmt.Println(reflect.TypeOf((*error)(nil)).Elem()) // works in every Go version
	fmt.Println(reflect.TypeFor[error]())             // Go 1.22+

	var nothing error
	fmt.Println(reflect.TypeOf(nothing)) // nil interface: no type at all
}
```

Output:

```text
*errors.errorString
error
error
<nil>
```

### 1.3 Kind versus Type

A **Type** is the exact type (`main.Celsius`, `[]string`, `map[string]int`). A **Kind** is the broad category the type belongs to. There are only 27 kinds (plus `Invalid`), but infinitely many types.

```go
package main

import (
	"fmt"
	"reflect"
)

type Celsius float64
type Names []string

func main() {
	for _, x := range []any{3.5, Celsius(20), Names{"a"}, []string{"b"}, map[string]int{}, &struct{}{}, func() {}, make(chan int)} {
		t := reflect.TypeOf(x)
		fmt.Printf("%-16v kind=%v\n", t, t.Kind())
	}
}
```

Output:

```text
float64          kind=float64
main.Celsius     kind=float64
main.Names       kind=slice
[]string         kind=slice
map[string]int   kind=map
*struct {}       kind=ptr
func()           kind=func
chan int         kind=chan
```

`main.Celsius` and `float64` are different **types** but the same **kind**. Code that walks arbitrary data (an encoder, a printer, a validator) almost always switches on **Kind**, so that named types like `Celsius` are handled for free:

```go
switch v.Kind() {
case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
	n := v.Int() // works for int, int8, ..., and any named type built on them
case reflect.String:
	s := v.String()
case reflect.Struct:
	// walk the fields
}
```

All kinds:

| Group | Kinds |
| --- | --- |
| Booleans | `Bool` |
| Signed integers | `Int`, `Int8`, `Int16`, `Int32`, `Int64` |
| Unsigned integers | `Uint`, `Uint8`, `Uint16`, `Uint32`, `Uint64`, `Uintptr` |
| Floats and complex | `Float32`, `Float64`, `Complex64`, `Complex128` |
| Composite | `Array`, `Slice`, `Map`, `Struct`, `String` |
| Reference-like | `Pointer` (printed `ptr`; `reflect.Ptr` is the old alias), `Chan`, `Func`, `Interface`, `UnsafePointer` |
| Special | `Invalid` (the zero `Value`, or the result of `ValueOf(nil)`) |

`byte` is `Uint8` and `rune` is `Int32`: they are aliases, so reflection cannot tell them apart.

### 1.4 Inspecting a `Type`

Many `Type` methods only make sense for some kinds. Calling one on the wrong kind **panics**. This table is the most useful page of the `reflect` docs:

| Method | Valid for kinds | Returns |
| --- | --- | --- |
| `Name()`, `PkgPath()`, `String()`, `Kind()`, `Size()`, `Align()`, `NumMethod()`, `Method(i)`, `Implements`, `AssignableTo`, `ConvertibleTo`, `Comparable()` | all | basic facts |
| `Elem()` | `Array`, `Chan`, `Map`, `Pointer`, `Slice` | the element type (for a map: the value type) |
| `Key()` | `Map` | the key type |
| `Len()` | `Array` | the array length |
| `NumField()`, `Field(i)`, `FieldByName`, `FieldByIndex` | `Struct` | struct fields |
| `NumIn()`, `In(i)`, `NumOut()`, `Out(i)`, `IsVariadic()` | `Func` | parameters and results |
| `ChanDir()` | `Chan` | `RecvDir`, `SendDir`, `BothDir` |
| `Bits()` | sized numbers | 8, 16, 32, 64, ... |
| `OverflowInt/Uint/Float/Complex` (Go 1.23+ on `Type`) | matching numeric kind | would `x` overflow this type? |
| `CanSeq()`, `CanSeq2()` (Go 1.23+) | all | can `Value.Seq`/`Seq2` be used? |

A tour over several types:

```go
package main

import (
	"fmt"
	"reflect"
)

type Point struct {
	X, Y int
}

func (p Point) Len() int { return p.X + p.Y }

func main() {
	tm := reflect.TypeFor[map[string][]int]()
	fmt.Println("map key:", tm.Key(), "elem:", tm.Elem())

	ta := reflect.TypeFor[[4]byte]()
	fmt.Println("array len:", ta.Len(), "elem:", ta.Elem(), "size:", ta.Size())

	tp := reflect.TypeFor[*Point]()
	fmt.Println("pointer elem:", tp.Elem(), "kind of elem:", tp.Elem().Kind())

	tf := reflect.TypeFor[func(string, ...int) (bool, error)]()
	fmt.Println("func in:", tf.NumIn(), "out:", tf.NumOut(), "variadic:", tf.IsVariadic())
	fmt.Println("last in:", tf.In(1)) // the variadic param is a slice

	tc := reflect.TypeFor[<-chan int]()
	fmt.Println("chan dir:", tc.ChanDir())

	ts := reflect.TypeFor[Point]()
	fmt.Println("struct fields:", ts.NumField(), "size:", ts.Size(), "align:", ts.Align())
	fmt.Println("comparable:", ts.Comparable(), reflect.TypeFor[[]int]().Comparable())
	fmt.Println("bits of int32:", reflect.TypeFor[int32]().Bits())
	fmt.Println("int8 overflows at 200:", reflect.TypeFor[int8]().OverflowInt(200))
}
```

Output:

```text
map key: string elem: []int
array len: 4 elem: uint8 size: 4
pointer elem: main.Point kind of elem: struct
func in: 2 out: 2 variadic: true
last in: []int
chan dir: <-chan
struct fields: 2 size: 16 align: 8
comparable: true false
bits of int32: 32
int8 overflows at 200: true
```

Note that the element of `[4]byte` prints as `uint8`, because `byte` is only an alias for `uint8`.

Calling a method on the wrong kind panics with a clear message:

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	reflect.TypeFor[int]().Elem()
}
```

Output:

```text
recovered: reflect: Elem of invalid type int
```

**Unnamed types.** `Name()` returns `""` for unnamed (type literal) types such as `[]int`, `*User`, `map[string]int`, `struct{ X int }`. Use `String()` for a printable description; it is not guaranteed unique, so never use it as an identity key (use the `Type` itself).

```go
package main

import (
	"fmt"
	"reflect"
)

type User struct{}

func main() {
	for _, t := range []reflect.Type{
		reflect.TypeFor[User](),
		reflect.TypeFor[*User](),
		reflect.TypeFor[[]int](),
		reflect.TypeFor[int](),
		reflect.TypeFor[struct{ X int }](),
	} {
		fmt.Printf("Name=%q String=%q PkgPath=%q\n", t.Name(), t.String(), t.PkgPath())
	}
}
```

Output:

```text
Name="User" String="main.User" PkgPath="main"
Name="" String="*main.User" PkgPath=""
Name="" String="[]int" PkgPath=""
Name="int" String="int" PkgPath=""
Name="" String="struct { X int }" PkgPath=""
```

Built-in types like `int` have a name but an empty `PkgPath`.

### 1.5 Reading values out of a `Value`

`Value` has one getter per **group** of kinds. Each returns the widest Go type of the group:

| Getter | Works for kinds | Returns |
| --- | --- | --- |
| `Bool()` | `Bool` | `bool` |
| `Int()` | `Int`, `Int8` ... `Int64` | `int64` |
| `Uint()` | `Uint`, `Uint8` ... `Uint64`, `Uintptr` | `uint64` |
| `Float()` | `Float32`, `Float64` | `float64` |
| `Complex()` | `Complex64`, `Complex128` | `complex128` |
| `String()` | `String` (other kinds: returns `"<T Value>"`, **does not panic**) | `string` |
| `Bytes()` | slice of bytes, addressable array of bytes | `[]byte` |
| `Len()` | `Array`, `Chan`, `Map`, `Slice`, `String`, pointer to array | `int` |
| `Cap()` | `Array`, `Chan`, `Slice`, pointer to array | `int` |
| `Index(i)` | `Array`, `Slice`, `String` | element `Value` |
| `MapIndex(k)`, `MapKeys()`, `MapRange()` | `Map` | `Value`s |
| `Field(i)`, `FieldByName(n)` | `Struct` | field `Value` |
| `Elem()` | `Pointer`, `Interface` | pointed-to / contained `Value` |
| `IsNil()` | `Chan`, `Func`, `Interface`, `Map`, `Pointer`, `Slice`, `UnsafePointer` | `bool` |
| `Pointer()`, `UnsafePointer()` | pointer-like kinds (and `String` since Go 1.23) | address |
| `Interface()` | all valid values (not unexported fields) | `any` |

Using the wrong getter panics, for example `ValueOf("x").Int()` panics with `reflect: call of reflect.Value.Int on string Value`. The **only** forgiving getter is `String()`, which is why `fmt` can call it on anything.

A small "print anything" walker that shows most getters at work:

```go
package main

import (
	"fmt"
	"reflect"
	"strings"
)

func dump(v reflect.Value, depth int) {
	pad := strings.Repeat("  ", depth)
	switch v.Kind() {
	case reflect.Invalid:
		fmt.Println(pad + "invalid")
	case reflect.Bool:
		fmt.Println(pad+"bool", v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Println(pad+"int", v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		fmt.Println(pad+"uint", v.Uint())
	case reflect.Float32, reflect.Float64:
		fmt.Println(pad+"float", v.Float())
	case reflect.String:
		fmt.Printf("%sstring %q\n", pad, v.String())
	case reflect.Slice, reflect.Array:
		fmt.Printf("%s%v len=%d\n", pad, v.Kind(), v.Len())
		for i := range v.Len() {
			dump(v.Index(i), depth+1)
		}
	case reflect.Map:
		fmt.Printf("%smap len=%d\n", pad, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			fmt.Printf("%s  key %v:\n", pad, iter.Key())
			dump(iter.Value(), depth+2)
		}
	case reflect.Struct:
		fmt.Println(pad + "struct " + v.Type().String())
		t := v.Type()
		for i := range v.NumField() {
			fmt.Printf("%s  .%s:\n", pad, t.Field(i).Name)
			dump(v.Field(i), depth+2)
		}
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			fmt.Println(pad + "nil " + v.Kind().String())
			return
		}
		fmt.Println(pad + v.Kind().String() + " ->")
		dump(v.Elem(), depth+1)
	default:
		fmt.Println(pad+"other", v.Kind())
	}
}

type Item struct {
	ID    uint8
	Tags  []string
	Price float64
	Owner *Item
	Extra any
}

func main() {
	dump(reflect.ValueOf(Item{ID: 7, Tags: []string{"x"}, Price: 9.5, Extra: map[string]bool{"ok": true}}), 0)
}
```

Output:

```text
struct main.Item
  .ID:
    uint 7
  .Tags:
    slice len=1
      string "x"
  .Price:
    float 9.5
  .Owner:
    nil ptr
  .Extra:
    interface ->
      map len=1
        key ok:
          bool true
```

Notice the `Extra any` field: `v.Field(4)` has kind `Interface`. Calling `Elem()` on it gives the value **inside** the interface.

### 1.6 Struct fields and struct tags

`Type.Field(i)` returns a `reflect.StructField`:

| Field | Meaning |
| --- | --- |
| `Name` | field name (for an embedded field, the type name) |
| `PkgPath` | empty for exported fields; the package path for unexported fields |
| `Type` | the field's type |
| `Tag` | the raw struct tag (`reflect.StructTag`) |
| `Offset` | byte offset inside the struct |
| `Index` | index path for `Type.FieldByIndex` |
| `Anonymous` | true for embedded fields |
| `IsExported()` | method: `PkgPath == ""` |

**Tag syntax.** By convention a tag is a list of `key:"value"` pairs separated by spaces:

```go
type User struct {
	Email string `json:"email,omitempty" db:"email_address" validate:"required,email"`
}
```

- `Tag.Get("json")` returns the value or `""`.
- `Tag.Lookup("json")` returns `(value, ok)` so you can tell "missing" from "empty" (`json:""`).
- The format is a **convention**, not checked by the compiler. A malformed tag (`json: "x"` with a space, single quotes, no quotes) silently returns `""`. `go vet` (the `structtag` check) catches most of these.
- The meaning of the value (`omitempty`, `required`) is decided entirely by whoever reads it.

```go
package main

import (
	"fmt"
	"reflect"
)

type Base struct {
	ID int `json:"id"`
}

type User struct {
	Base            // embedded
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email,omitempty"`
	Nick     string `json:""`
	password string // unexported
	Bad      string `json: "bad"` // malformed on purpose: space after colon
}

func main() {
	t := reflect.TypeFor[User]()
	for i := range t.NumField() {
		f := t.Field(i)
		json, hasJSON := f.Tag.Lookup("json")
		fmt.Printf("%-8s type=%-6v exported=%-5v embedded=%-5v offset=%-3d json=%q(%v) validate=%q\n",
			f.Name, f.Type, f.IsExported(), f.Anonymous, f.Offset, json, hasJSON, f.Tag.Get("validate"))
	}

	// Promoted fields are found by name too.
	f, ok := t.FieldByName("ID")
	fmt.Println("ID found:", ok, "index path:", f.Index)
}
```

Output:

```text
Base     type=main.Base exported=true  embedded=true  offset=0   json=""(false) validate=""
Name     type=string exported=true  embedded=false offset=8   json="name"(true) validate="required"
Email    type=string exported=true  embedded=false offset=24  json="email,omitempty"(true) validate=""
Nick     type=string exported=true  embedded=false offset=40  json=""(true) validate=""
password type=string exported=false embedded=false offset=56  json=""(false) validate=""
Bad      type=string exported=true  embedded=false offset=72  json=""(false) validate=""
ID found: true index path: [0 0]
```

**Promoted fields and `VisibleFields`.** `NumField` only counts the **direct** fields. Fields promoted from embedded structs are reachable with `FieldByName`, and `reflect.VisibleFields(t)` (Go 1.17+) lists **all** visible fields including promoted ones, with the right `Index` paths, skipping fields hidden by a shallower field with the same name:

```go
package main

import (
	"fmt"
	"reflect"
)

type Timestamps struct {
	Created string
	Updated string
}

type Meta struct {
	Timestamps
	Version int
}

type Doc struct {
	Meta
	Title   string
	Version string // shadows Meta.Version
}

func main() {
	for _, f := range reflect.VisibleFields(reflect.TypeFor[Doc]()) {
		fmt.Printf("%-10s index=%v anonymous=%v\n", f.Name, f.Index, f.Anonymous)
	}
}
```

Output:

```text
Meta       index=[0] anonymous=true
Timestamps index=[0 0] anonymous=true
Created    index=[0 0 0] anonymous=false
Updated    index=[0 0 1] anonymous=false
Title      index=[1] anonymous=false
Version    index=[2] anonymous=false
```

`Meta.Version` is not in the list because the outer `Version` hides it.

**Edge case: nil embedded pointer.** With `type A struct{ *B }`, reaching a field of `B` through `Value.FieldByIndex` panics when the `*B` is nil. Use `Value.FieldByIndexErr` (Go 1.18+), which returns an error instead:

```go
package main

import (
	"fmt"
	"reflect"
)

type B struct{ X int }
type A struct{ *B }

func main() {
	v := reflect.ValueOf(A{})
	f, _ := reflect.TypeFor[A]().FieldByName("X")
	_, err := v.FieldByIndexErr(f.Index)
	fmt.Println(err)
}
```

Output:

```text
reflect: indirection through nil pointer to embedded struct field B
```

**Ambiguous names.** If two embedded structs at the same depth both have field `X`, `FieldByName("X")` returns `ok == false`, exactly like the compiler refuses `a.X`.

### 1.7 Methods

`Type.NumMethod()` and `Type.Method(i)` list the **exported** methods in the type's **method set**, sorted by name. `Value.Method(i)` returns a `Value` of kind `Func` with the receiver already bound, ready to `Call`.

Remember the method set rules (see 02.advanced/04.interfaces-in-depth):

- Methods with a **value receiver** `func (T) M()` are in the method set of `T` **and** `*T`.
- Methods with a **pointer receiver** `func (*T) M()` are only in the method set of `*T`.

Reflection follows exactly these rules:

```go
package main

import (
	"fmt"
	"reflect"
)

type Counter struct{ n int }

func (c Counter) Get() int       { return c.n }
func (c *Counter) Inc()          { c.n++ }
func (c Counter) String() string { return fmt.Sprint("Counter(", c.n, ")") }
func (c Counter) hidden()        {}

func main() {
	show := func(t reflect.Type) {
		fmt.Printf("%v has %d methods:", t, t.NumMethod())
		for i := range t.NumMethod() {
			m := t.Method(i)
			fmt.Printf(" %s %v", m.Name, m.Type)
		}
		fmt.Println()
	}
	show(reflect.TypeFor[Counter]())
	show(reflect.TypeFor[*Counter]())

	c := &Counter{}
	v := reflect.ValueOf(c)
	v.MethodByName("Inc").Call(nil)
	v.MethodByName("Inc").Call(nil)
	out := v.MethodByName("Get").Call(nil)
	fmt.Println("Get() =", out[0].Int())

	// A missing (or unexported) method gives an invalid Value.
	fmt.Println(v.MethodByName("hidden").IsValid())

	stringer := reflect.TypeFor[fmt.Stringer]()
	fmt.Println(reflect.TypeFor[Counter]().Implements(stringer))
}
```

Output:

```text
main.Counter has 2 methods: Get func(main.Counter) int String func(main.Counter) string
*main.Counter has 3 methods: Get func(*main.Counter) int Inc func(*main.Counter) String func(*main.Counter) string
Get() = 2
false
true
```

Notice:

- `Type.Method(i).Type` includes the **receiver** as the first parameter (a "method expression"). `Value.Method(i).Type()` does not, because the receiver is bound.
- Unexported methods are invisible to reflection.
- For an **interface type**, `Type.Method` lists the interface's methods and `m.Type` has no receiver.
- Using `MethodByName` or `Method` with a non-constant argument makes the linker keep **every** exported method of every type in the binary (it cannot know which one you will call), so binaries get larger. This is one reason why `text/template`-heavy programs are big.

### 1.8 Calling functions: `Call`, `CallSlice`, `MakeFunc`

`Value.Call(args []Value) []Value` calls a function value. Arguments must be **assignable** to the parameter types, and the count must match, otherwise it panics.

```go
package main

import (
	"fmt"
	"reflect"
	"strings"
)

func Join(sep string, parts ...string) string { return strings.Join(parts, sep) }

func main() {
	f := reflect.ValueOf(Join)

	// Call with individual variadic arguments.
	out := f.Call([]reflect.Value{
		reflect.ValueOf("-"),
		reflect.ValueOf("a"), reflect.ValueOf("b"), reflect.ValueOf("c"),
	})
	fmt.Println(out[0])

	// CallSlice passes the last argument as the whole slice (like parts...).
	out = f.CallSlice([]reflect.Value{
		reflect.ValueOf("+"),
		reflect.ValueOf([]string{"x", "y"}),
	})
	fmt.Println(out[0])

	// Wrong argument type: panic.
	defer func() { fmt.Println("recovered:", recover()) }()
	f.Call([]reflect.Value{reflect.ValueOf(1)})
}
```

Output:

```text
a-b-c
x+y
recovered: reflect: Call using int as type string
```

`reflect.MakeFunc(typ, fn)` builds a **new function** of any function type, whose body is your `fn func([]Value) []Value`. It was the way to write "generic" helpers before generics, and is still used for things like RPC stubs and mocks:

```go
package main

import (
	"fmt"
	"reflect"
	"time"
)

// timed fills fptr (a pointer to a func variable) with a wrapper around impl
// that prints how many results came back. Works for any function type.
func timed(fptr any, impl any) {
	fn := reflect.ValueOf(fptr).Elem()
	inner := reflect.ValueOf(impl)
	wrapper := reflect.MakeFunc(fn.Type(), func(args []reflect.Value) []reflect.Value {
		start := time.Now()
		out := inner.Call(args)
		_ = time.Since(start)
		fmt.Printf("called with %d args, returned %d results\n", len(args), len(out))
		return out
	})
	fn.Set(wrapper)
}

func main() {
	var add func(int, int) int
	timed(&add, func(a, b int) int { return a + b })
	fmt.Println(add(2, 3))

	var greet func(string) (string, error)
	timed(&greet, func(n string) (string, error) { return "hi " + n, nil })
	fmt.Println(greet("Bo"))
}
```

Output:

```text
called with 2 args, returned 1 results
5
called with 1 args, returned 2 results
hi Bo <nil>
```

Today, prefer generics for this kind of helper; `MakeFunc` is slow (every call allocates argument slices) and type errors surface only at run time.

### 1.9 Creating values

| Function | Creates |
| --- | --- |
| `reflect.New(t)` | a `Value` of type `*t` pointing to a new zero `t` (like `new(T)`) |
| `reflect.Zero(t)` | the zero value of `t` (**not** addressable, not settable) |
| `reflect.MakeSlice(t, len, cap)` | a new slice of slice type `t` |
| `reflect.MakeMap(t)`, `MakeMapWithSize(t, n)` | a new map |
| `reflect.MakeChan(t, buf)` | a new channel |
| `reflect.MakeFunc(t, fn)` | a new function (see above) |
| `reflect.Append(s, x...)`, `AppendSlice(s, t)` | like `append` |
| `reflect.Copy(dst, src)` | like `copy` |
| `reflect.Indirect(v)` | `v.Elem()` if `v` is a pointer, else `v` |
| `reflect.PointerTo(t)`, `SliceOf(t)`, `MapOf(k, v)`, `ArrayOf(n, t)`, `ChanOf(dir, t)`, `FuncOf(in, out, variadic)`, `StructOf(fields)` | build **new types** at run time |

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	// new(int), then set it.
	p := reflect.New(reflect.TypeFor[int]())
	p.Elem().SetInt(42)
	fmt.Println(*p.Interface().(*int))

	// make([]string, 0, 4) and append.
	s := reflect.MakeSlice(reflect.TypeFor[[]string](), 0, 4)
	s = reflect.Append(s, reflect.ValueOf("a"), reflect.ValueOf("b"))
	fmt.Println(s.Interface(), s.Len(), s.Cap())

	// make(map[string]int) and insert.
	m := reflect.MakeMap(reflect.TypeFor[map[string]int]())
	m.SetMapIndex(reflect.ValueOf("x"), reflect.ValueOf(1))
	fmt.Println(m.Interface())

	// Build a type that does not exist in the source code.
	t := reflect.StructOf([]reflect.StructField{
		{Name: "Name", Type: reflect.TypeFor[string](), Tag: `json:"name"`},
		{Name: "Age", Type: reflect.TypeFor[int](), Tag: `json:"age"`},
	})
	fmt.Println(t)
	v := reflect.New(t).Elem()
	v.Field(0).SetString("Zoe")
	v.Field(1).SetInt(9)
	fmt.Printf("%+v\n", v.Interface())

	fmt.Println(reflect.MapOf(reflect.TypeFor[string](), reflect.SliceOf(t.Field(1).Type)))
}
```

Output:

```text
42
[a b] 2 4
map[x:1]
struct { Name string "json:\"name\""; Age int "json:\"age\"" }
{Name:Zoe Age:9}
map[string][]int
```

Limits of `StructOf`: it cannot create unexported fields, and embedded fields cannot have methods promoted (the returned type has no methods). `FuncOf`/`StructOf`/`ArrayOf` results are cached, so calling them twice with the same input returns the same `Type`.

### 1.10 Comparing values: `DeepEqual`, `Value.Equal`, `Comparable`

`reflect.DeepEqual(a, b)` compares two values recursively. It is the classic tool in tests. Its rules have several surprises:

| Case | `DeepEqual` result |
| --- | --- |
| Different types (`int(1)` vs `int64(1)`) | `false` |
| `nil` slice vs empty slice `[]int{}` | `false` |
| `nil` map vs empty map | `false` |
| Two `NaN` floats | `false` (`NaN != NaN`), but the **same** slice containing `NaN` compared with itself is `true` (same underlying array, short-circuit) |
| Functions | `true` only if both are `nil` |
| Pointers | equal if `==` **or** they point to deeply equal values |
| Unexported fields | compared too (unlike `cmp.Equal` from go-cmp, which refuses them by default) |
| Cyclic data | handled (it tracks visited pointers) |

```go
package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	fmt.Println(reflect.DeepEqual([]int{1, 2}, []int{1, 2}))
	fmt.Println(reflect.DeepEqual([]int(nil), []int{}))
	fmt.Println(reflect.DeepEqual(map[string]int(nil), map[string]int{}))
	fmt.Println(reflect.DeepEqual(int(1), int64(1)))
	nan := []float64{math.NaN()}
	fmt.Println(reflect.DeepEqual(nan, nan), reflect.DeepEqual(nan, []float64{math.NaN()}))
	f := func() {}
	fmt.Println(reflect.DeepEqual(f, f))
	a, b := 1, 1
	fmt.Println(reflect.DeepEqual(&a, &b))

	// Value.Equal (Go 1.20+) is the reflect version of ==; it panics on non-comparable values.
	fmt.Println(reflect.ValueOf(3).Equal(reflect.ValueOf(3)))
	fmt.Println(reflect.ValueOf([]int{}).Comparable())
}
```

Output:

```text
true
false
false
false
true false
false
true
true
false
```

`Value.Comparable()` (Go 1.20+) is more precise than `Type.Comparable()`: for an interface value it checks the **dynamic** value, so `any([]int{})` is a comparable type but not a comparable value.

### 1.11 The zero `Value` and `IsValid`

A `reflect.Value{}` (zero `Value`) represents "no value". You get one from `reflect.ValueOf(nil)`, from `MapIndex` with a missing key, from `FieldByName` / `MethodByName` with an unknown name, and from `Elem()` on a nil interface. Almost every method panics on it, except `IsValid`, `Kind` (returns `Invalid`) and `String` (returns `"<invalid Value>"`).

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	m := reflect.ValueOf(map[string]int{"a": 1})
	missing := m.MapIndex(reflect.ValueOf("zzz"))
	fmt.Println(missing.IsValid(), missing.Kind(), missing.String())

	var x any
	fmt.Println(reflect.ValueOf(x).IsValid())

	// IsZero is a different question: is this a valid value equal to its zero value?
	fmt.Println(reflect.ValueOf(0).IsZero(), reflect.ValueOf("").IsZero(), reflect.ValueOf([]int(nil)).IsZero())

	defer func() { fmt.Println("recovered:", recover()) }()
	missing.Int()
}
```

Output:

```text
false invalid <invalid Value>
false
true true true
recovered: reflect: call of reflect.Value.Int on zero Value
```

Always check `IsValid()` before using a `Value` that came from a lookup.

### 1.12 Common mistakes

| Mistake | What happens | Fix |
| --- | --- | --- |
| Comparing `t.Name() == "User"` to identify a type | Two packages can both have `User`; unnamed types have `""` | Compare `Type` values: `t == reflect.TypeFor[User]()` |
| Switching on `Type` when you mean `Kind` | Named types (`type ID int`) fall into `default` | Switch on `Kind()` |
| Calling `Elem`, `Key`, `Field`, `Int` on the wrong kind | Panic | Check `Kind()` first |
| Forgetting that `TypeOf(iface)` gives the dynamic type | Logic built for `error` never matches | Use `TypeFor[error]()` to get interface types |
| `TypeOf(nil)` then calling a method on the result | Nil pointer panic, because the result is a nil `Type` | Check `t == nil` |
| Using a `Value` from `MapIndex`/`FieldByName` without `IsValid()` | Panic on zero `Value` | Check `IsValid()` |
| `DeepEqual(nilSlice, emptySlice)` in tests | Test fails though "both are empty" | Normalize, or use `slices.Equal` (it treats them as equal) |
| `Type.Method(i).Func.Call(args)` forgetting the receiver | Wrong argument count panic | The first argument of a method expression is the receiver |
| Expecting unexported methods or fields to be callable/settable | Invisible / panic | Reflection obeys export rules |

### 1.13 Practice

1. Write `func Describe(x any) string` that returns `"int"`, `"slice of string"`, `"map from string to slice of int"`, `"pointer to main.User"` and so on, using `Kind`, `Elem` and `Key` recursively.
2. Print every exported field of a struct with its `json` name, using the field name when there is no tag, and skipping fields tagged `json:"-"`.
3. Using `MethodByName`, build a tiny command dispatcher: `run(obj, "Start")` calls `obj.Start()` if it exists and returns an error otherwise.
4. Show with a program that `reflect.TypeFor[[]byte]().Elem() == reflect.TypeFor[uint8]()`. Why is it true?
5. Using `StructOf`, build a struct type with fields `A int` and `B string` at run time, create a value, set both fields and print it with `%+v`.

---

## 2. Laws of reflection

Rob Pike's article [The Laws of Reflection](https://go.dev/blog/laws-of-reflection) sums up the whole package in three rules. Once you know them, almost every `reflect` panic makes sense.

### 2.1 First, the interface value

Every variable of interface type (`any`, `error`, `io.Reader`, ...) holds a pair:

```text
interface value = ( dynamic type , dynamic value )
                    *os.File       pointer to the file struct
```

- A **nil interface** has no type and no value: `(nil, nil)`.
- An interface holding a **nil pointer** is **not** nil: `(*MyErr, nil)`. This is the famous nil-interface trap.
- The pair always holds a **concrete** type, never another interface type.

`reflect.TypeOf` and `reflect.ValueOf` take an `any`, so the first thing that happens when you call them is that your value is **copied into an interface**. Reflection then simply reads that pair.

### 2.2 Law 1: reflection goes from interface value to reflection object

`reflect.ValueOf(x)` takes the pair out of the interface and returns a `Value` that holds a **copy** of the dynamic value. `reflect.TypeOf(x)` returns the dynamic type.

```go
package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

func main() {
	var r io.Reader = os.Stdin
	fmt.Println(reflect.TypeOf(r)) // the concrete type, not io.Reader

	var w io.Writer = r.(io.Writer) // same pair, another interface type
	fmt.Println(reflect.TypeOf(w))

	var x float64 = 3.4
	v := reflect.ValueOf(x)
	fmt.Println("type:", v.Type(), "kind:", v.Kind(), "value:", v.Float())
}
```

Output:

```text
*os.File
*os.File
type: float64 kind: float64 value: 3.4
```

Two consequences:

1. The interface type (`io.Reader`, `io.Writer`) is lost. Reflection only sees what is **inside**.
2. `Kind` is about the underlying type: for `type MyInt int`, `Kind()` is `Int` even though `Type()` is `main.MyInt`.

### 2.3 Law 2: reflection goes from reflection object back to interface value

`v.Interface()` packs the type and value back into an `any`. From there you use an ordinary type assertion:

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	v := reflect.ValueOf(3.4)

	f := v.Interface().(float64) // back to a normal Go value
	fmt.Println(f + 1)

	// fmt takes any, so this prints the value, not the reflect.Value struct.
	fmt.Println(v.Interface())

	// Go 1.25+: TypeAssert does the same as v.Interface().(T) without
	// boxing the value into an interface first (fewer allocations).
	g, ok := reflect.TypeAssert[float64](v)
	fmt.Println(g, ok)
	_, ok = reflect.TypeAssert[int](v)
	fmt.Println(ok)
}
```

Output:

```text
4.4
3.4
3.4 true
false
```

So `ValueOf` and `Interface` are inverses:

```text
        reflect.ValueOf(x)
  any  ──────────────────►  reflect.Value
       ◄──────────────────
          v.Interface()
```

**Edge case: unexported fields.** `Interface()` panics on a `Value` obtained through an **unexported** struct field. Otherwise reflection would let any package read private data as a normal value. You can still **read** such a field with the kind getters (`Int()`, `String()`, ...), which is how `fmt` prints private fields.

```go
package main

import (
	"fmt"
	"reflect"
)

type secret struct {
	Public  int
	private int
}

func main() {
	v := reflect.ValueOf(secret{1, 2})
	fmt.Println(v.Field(1).Int())          // reading with a getter is allowed
	fmt.Println(v.Field(1).CanInterface()) // but Interface() is not

	defer func() { fmt.Println("recovered:", recover()) }()
	_ = v.Field(1).Interface()
}
```

Output:

```text
2
false
recovered: reflect.Value.Interface: cannot return value obtained from unexported field or method
```

### 2.4 Law 3: to modify a reflection object, the value must be settable

This is the law that causes the most panics:

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	x := 3.4
	v := reflect.ValueOf(x)
	fmt.Println("settable?", v.CanSet())

	defer func() { fmt.Println("recovered:", recover()) }()
	v.SetFloat(7.1)
}
```

Output:

```text
settable? false
recovered: reflect: reflect.Value.SetFloat using unaddressable value
```

Why? `reflect.ValueOf(x)` received a **copy** of `x` (Law 1). If `SetFloat` were allowed, it would change the copy and `x` would stay `3.4`, which would be confusing and useless. So Go forbids it.

**Settability** means: "this `Value` refers to the original storage, not a copy". To get a settable `Value`, pass a **pointer** and call `Elem()`:

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	x := 3.4
	p := reflect.ValueOf(&x) // a Value holding *float64 (itself a copy of the pointer)
	fmt.Println("p settable?", p.CanSet())

	v := p.Elem() // the float64 the pointer points to: the real x
	fmt.Println("v settable?", v.CanSet())

	v.SetFloat(7.1)
	fmt.Println(x)
}
```

Output:

```text
p settable? false
v settable? true
7.1
```

The rule in one line: **pass a pointer, then `Elem()`**. That is why `json.Unmarshal(data, &v)` needs `&v`, and why `json.Unmarshal(data, v)` returns `json: Unmarshal(non-pointer main.T)`.

#### Addressable versus settable

| Property | Meaning | How you get it |
| --- | --- | --- |
| `CanAddr()` | the value has a memory address you could take with `&` | `Elem()` of a pointer, `Index(i)` of a slice, `Index(i)` of an addressable array, `Field(i)` of an addressable struct |
| `CanSet()` | addressable **and** not reached through an unexported field | same, minus unexported fields |

```go
package main

import (
	"fmt"
	"reflect"
)

type T struct {
	A int
	b int
}

func main() {
	t := T{}
	v := reflect.ValueOf(&t).Elem()
	fmt.Println("A:", v.Field(0).CanAddr(), v.Field(0).CanSet())
	fmt.Println("b:", v.Field(1).CanAddr(), v.Field(1).CanSet()) // addressable but not settable

	// Slice elements are always addressable, even from a copied slice header,
	// because the elements live in the shared backing array.
	s := []int{1, 2, 3}
	sv := reflect.ValueOf(s)
	sv.Index(0).SetInt(100)
	fmt.Println(s)

	// Array elements are NOT addressable from a copy.
	a := [3]int{1, 2, 3}
	fmt.Println("array copy elem settable?", reflect.ValueOf(a).Index(0).CanSet())
	fmt.Println("array via ptr settable?", reflect.ValueOf(&a).Elem().Index(0).CanSet())

	// Map elements are never addressable (just like &m[k] is illegal).
	m := map[string]int{"k": 1}
	fmt.Println("map elem settable?", reflect.ValueOf(m).MapIndex(reflect.ValueOf("k")).CanSet())
}
```

Output:

```text
A: true true
b: true false
[100 2 3]
array copy elem settable? false
array via ptr settable? true
map elem settable? false
```

#### Setters

| Setter | For kinds | Notes |
| --- | --- | --- |
| `Set(x Value)` | all | `x` must be **assignable** to `v`'s type |
| `SetBool`, `SetInt`, `SetUint`, `SetFloat`, `SetComplex`, `SetString`, `SetBytes` | matching group | `SetInt` on an `int8` silently **truncates** on overflow; check `OverflowInt` first |
| `SetLen(n)`, `SetCap(n)` | `Slice` | within capacity |
| `SetMapIndex(k, e)` | `Map` | `e` = zero `Value` **deletes** the key; does **not** need the map to be settable |
| `SetZero()` (Go 1.20+) | all | like `v.Set(reflect.Zero(v.Type()))` |
| `SetIterKey`, `SetIterValue` (Go 1.18+) | | copy from a `MapIter` without allocating |
| `Clear()` (Go 1.21+) | `Map`, `Slice` | like `clear(x)` |
| `Grow(n)` (Go 1.20+) | `Slice` | like `slices.Grow` |
| `Send`, `Recv`, `TrySend`, `TryRecv`, `Close` | `Chan` | channel operations |

```go
package main

import (
	"fmt"
	"reflect"
)

type Config struct {
	Name    string
	Retries int8
	Tags    []string
	Limits  map[string]int
}

func main() {
	c := Config{Limits: map[string]int{"cpu": 2, "mem": 4}}
	v := reflect.ValueOf(&c).Elem()

	v.FieldByName("Name").SetString("api")

	retries := v.FieldByName("Retries")
	for _, n := range []int64{5, 300} {
		if retries.OverflowInt(n) {
			fmt.Println(n, "does not fit in", retries.Type())
			continue
		}
		retries.SetInt(n)
	}

	v.FieldByName("Tags").Set(reflect.ValueOf([]string{"a", "b"}))

	limits := v.FieldByName("Limits")
	limits.SetMapIndex(reflect.ValueOf("disk"), reflect.ValueOf(10))
	limits.SetMapIndex(reflect.ValueOf("mem"), reflect.Value{}) // delete

	fmt.Printf("%+v\n", c)

	v.FieldByName("Tags").SetZero()
	fmt.Println(c.Tags == nil)
}
```

Output:

```text
300 does not fit in int8
{Name:api Retries:5 Tags:[a b] Limits:map[cpu:2 disk:10]}
true
```

#### Assignability and conversion

`Set` follows Go's assignment rules: `reflect.ValueOf(int64(1))` cannot be `Set` into an `int` field. Use `Convert` (and check `CanConvert`, Go 1.17+) when you want a conversion:

```go
package main

import (
	"fmt"
	"reflect"
)

type ID int

func main() {
	var id ID
	v := reflect.ValueOf(&id).Elem()

	src := reflect.ValueOf(int64(42))
	fmt.Println(src.Type().AssignableTo(v.Type()), src.CanConvert(v.Type()))
	v.Set(src.Convert(v.Type()))
	fmt.Println(id)

	// Convert can panic: string -> int is not a legal conversion.
	fmt.Println(reflect.ValueOf("x").CanConvert(reflect.TypeFor[int]()))

	// Edge case: slice -> array pointer/array conversions can panic at run time
	// if the slice is too short, even though CanConvert said true.
	s := reflect.ValueOf([]int{1, 2})
	t := reflect.TypeFor[[3]int]()
	fmt.Println(s.CanConvert(t))

	defer func() { fmt.Println("recovered:", recover()) }()
	v.Set(src) // int64 is not assignable to ID
}
```

Output:

```text
false true
42
false
false
recovered: reflect.Set: value of type int64 is not assignable to type main.ID
```

(`CanConvert` checks the slice length too, so here it answers `false` for a 2-element slice and a `[3]int`.)

### 2.5 Interfaces inside values

When a field or element has an **interface** type, `Elem()` on it gives the dynamic value, but that value is **never settable**: it is a copy stored inside the interface. To change it, build a new value and `Set` the interface field itself.

```go
package main

import (
	"fmt"
	"reflect"
)

type Box struct {
	Content any
}

func main() {
	b := Box{Content: 10}
	field := reflect.ValueOf(&b).Elem().Field(0)
	fmt.Println(field.Kind(), field.CanSet())               // the interface field is settable
	fmt.Println(field.Elem().Kind(), field.Elem().CanSet()) // the int inside is not

	field.Set(reflect.ValueOf("now a string"))
	fmt.Println(b.Content)
}
```

Output:

```text
interface true
int false
now a string
```

### 2.6 Nil handling, one table

| Expression | Result |
| --- | --- |
| `reflect.TypeOf(nil)` | `nil` (a nil `reflect.Type`) |
| `reflect.ValueOf(nil)` | zero `Value`, `IsValid() == false` |
| `reflect.ValueOf((*T)(nil))` | valid `Value`, kind `Pointer`, `IsNil() == true` |
| `reflect.ValueOf((*T)(nil)).Elem()` | zero `Value` (invalid) |
| `v.IsNil()` on `Int`, `Struct`, `String`, ... | **panic** (only chan, func, interface, map, pointer, slice, unsafe pointer can be nil) |
| `v.IsZero()` on any valid value | true if it equals the zero value of its type |
| `v.Elem()` on a nil interface `Value` | zero `Value` |

A safe "is this nil?" helper:

```go
package main

import (
	"fmt"
	"reflect"
)

func IsNil(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	}
	return false
}

type MyErr struct{}

func (*MyErr) Error() string { return "x" }

func main() {
	var p *MyErr
	var err error = p
	fmt.Println(err == nil, IsNil(err)) // the nil-interface trap, detected
	fmt.Println(IsNil(0), IsNil([]int(nil)), IsNil(nil))
}
```

Output:

```text
false true
false true true
```

### 2.7 Reflection and performance

Reflection is slower than direct code, and the cost depends a lot on **which** operation you use. Measured with `go test -bench` on the test machine (Go 1.27, amd64):

| Operation | Time per op | Allocations |
| --- | --- | --- |
| `s.B = 42; x = s.B` (direct) | ~1 ns | 0 |
| `v.Field(1).SetInt(42)` + `Int()` (by index) | ~12 ns | 0 |
| `v.FieldByName("B").SetInt(42)` + `Int()` | ~157 ns | 0 |
| `add(1, 2)` (direct call) | ~0.7 ns | 0 |
| `reflect.ValueOf(add).Call(args)` | ~260 ns | 2 |

Rules that follow from this:

1. **Look things up once, use them many times.** Compute field indexes, tags and converters once per `Type` and cache them (a `sync.Map` keyed by `reflect.Type`). This is what `encoding/json` does, and what the validator in section 4 does.
2. Prefer `Field(i)` over `FieldByName`. `FieldByName` searches by string and walks embedded structs.
3. Avoid `Value.Call` and `MakeFunc` in hot paths.
4. `Interface()` may allocate (boxing). Use the kind getters or `TypeAssert` (Go 1.25+).
5. Reflection blocks some compiler optimizations: values passed to `reflect.ValueOf` usually **escape to the heap**.

### 2.8 When to use reflection, and when not to

> "Clear is better than clever. Reflection is never clear." (Go Proverbs)

| Situation | Better tool |
| --- | --- |
| Same algorithm for many element types (`Max`, `Map`, `Contains`) | **Generics** |
| Different behavior per type, known set of types | **Interfaces** or a type switch |
| Converting known types to/from JSON, SQL, protobuf at high speed | **Code generation** (`go generate`, `easyjson`, `sqlc`, `protoc-gen-go`) |
| Types you cannot know at compile time: arbitrary user structs driven by tags, generic printers, decoders, dependency injection, test helpers like `DeepEqual` | **Reflection** |

Reflection is the right tool when the **shape** of the data is decided by the caller: struct tags, field names, unknown nesting. Even then, keep the reflective part small, put a typed API in front of it, and cache everything.

Other costs to keep in mind:

- Errors move from compile time to run time (panics).
- Refactoring tools and `go vet` cannot see through string names like `FieldByName("Nmae")`.
- Dead-code elimination is weaker (see `MethodByName` above).
- Thread safety is unchanged: `reflect` does not add locking. Setting a field through reflection while another goroutine reads it is a data race, same as without reflection.

### 2.9 Common mistakes

| Mistake | Panic or symptom | Fix |
| --- | --- | --- |
| `reflect.ValueOf(x).SetInt(1)` | `using unaddressable value` | `reflect.ValueOf(&x).Elem().SetInt(1)` |
| Passing a struct, not a pointer, to a function that fills it | `CanSet() == false` everywhere | Require a pointer; check `v.Kind() == reflect.Pointer && !v.IsNil()` |
| Setting an unexported field | `using value obtained using unexported field` | Only exported fields can be set; this is by design |
| `Interface()` on an unexported field | panic | Use kind getters (`Int()`, `String()`) to read |
| `Set` with a different but convertible type | `is not assignable to type` | `x.Convert(v.Type())`, after `CanConvert` |
| `SetInt(300)` on an `int8` field | silent truncation to `44` | Check `OverflowInt` first |
| Trying to set `v.Elem()` of an interface field | not settable | `Set` the interface field with a new value |
| Calling `IsNil()` on a struct or int | panic | Switch on kind first (see `IsNil` helper) |
| `FieldByName` in a loop over many values | slow | Cache field indexes per `Type` |

### 2.10 Practice

1. Write `func SetField(obj any, name string, value any) error` that sets an exported field by name. Return clear errors when `obj` is not a non-nil pointer to a struct, the field does not exist, it is unexported, or the value cannot be converted.
2. Write `func Zero(obj any)` that resets every exported field of a struct pointer to its zero value, using `SetZero`.
3. Explain, using Law 1, why `reflect.ValueOf(arr).Index(0).CanSet()` is false for an array but `reflect.ValueOf(slice).Index(0).CanSet()` is true for a slice.
4. Benchmark `v.Interface().(int)` against `reflect.TypeAssert[int](v)` and `int(v.Int())`.
5. Write `func Fill(dst any, src map[string]any) error` that copies map entries into same-named struct fields, converting numbers (`float64` from JSON into `int` fields) when legal.

---

## 3. Reflect iterators

> **Requires:** Go 1.23+ for `Value.Seq`, `Value.Seq2`, `Type.CanSeq`, `Type.CanSeq2`. Go 1.26+ for `Type.Fields`, `Type.Methods`, `Type.Ins`, `Type.Outs`, `Value.Fields`, `Value.Methods`.

Go 1.23 added range-over-func iterators (`iter.Seq[V]`, `iter.Seq2[K, V]`, see 02.advanced/02.iterators). `reflect` then gained iterator versions of its classic index loops. They do not add new power; they make reflective code shorter and harder to get wrong (no `i < n` bugs, no forgetting `NumField` versus `NumMethod`).

### 3.1 The classic loops versus the iterator loops

| Classic (all Go versions) | Iterator | Since |
| --- | --- | --- |
| `for i := range t.NumField() { f := t.Field(i) }` | `for f := range t.Fields()` | Go 1.26 |
| `for i := range t.NumMethod() { m := t.Method(i) }` | `for m := range t.Methods()` | Go 1.26 |
| `for i := range t.NumIn() { p := t.In(i) }` | `for p := range t.Ins()` | Go 1.26 |
| `for i := range t.NumOut() { r := t.Out(i) }` | `for r := range t.Outs()` | Go 1.26 |
| `for i := range v.NumField() { f, fv := t.Field(i), v.Field(i) }` | `for f, fv := range v.Fields()` | Go 1.26 |
| `for i := range v.NumMethod() { m, mv := t.Method(i), v.Method(i) }` | `for m, mv := range v.Methods()` | Go 1.26 |
| `switch v.Kind() { case Slice: for i := ...; case Map: iter := v.MapRange() ... }` | `for k, e := range v.Seq2()` | Go 1.23 |

Signatures:

```go
// On reflect.Type (Go 1.26+)
Fields() iter.Seq[StructField] // panics if Kind != Struct
Methods() iter.Seq[Method]
Ins() iter.Seq[Type]           // panics if Kind != Func
Outs() iter.Seq[Type]          // panics if Kind != Func

// On reflect.Value
Fields() iter.Seq2[StructField, Value] // Go 1.26+, panics if Kind != Struct
Methods() iter.Seq2[Method, Value]     // Go 1.26+, panics on a nil interface value
Seq() iter.Seq[Value]                  // Go 1.23+
Seq2() iter.Seq2[Value, Value]         // Go 1.23+

// On reflect.Type (Go 1.23+)
CanSeq() bool
CanSeq2() bool
```

### 3.2 `Type.Fields`, `Type.Methods`, `Type.Ins`, `Type.Outs` (Go 1.26+)

```go
package main

import (
	"fmt"
	"reflect"
)

type Order struct {
	ID     int     `json:"id"`
	Amount float64 `json:"amount"`
	note   string
}

func (o Order) Total(tax float64) (float64, error) { return o.Amount * (1 + tax), nil }
func (o Order) Valid() bool                        { return o.ID > 0 }

func main() {
	t := reflect.TypeFor[Order]()

	for f := range t.Fields() {
		fmt.Printf("field %-6s %-7v json=%q exported=%v\n", f.Name, f.Type, f.Tag.Get("json"), f.IsExported())
	}

	for m := range t.Methods() {
		fmt.Print("method ", m.Name, "(")
		for p := range m.Type.Ins() { // includes the receiver
			fmt.Print(" ", p)
		}
		fmt.Print(" ) ->")
		for r := range m.Type.Outs() {
			fmt.Print(" ", r)
		}
		fmt.Println()
	}
}
```

Output:

```text
field ID     int     json="id" exported=true
field Amount float64 json="amount" exported=true
field note   string  json="" exported=false
method Total( main.Order float64 ) -> float64 error
method Valid( main.Order ) -> bool
```

Notes:

- `Fields()` yields **all direct** fields, including unexported and embedded ones, in declaration order, exactly like `Field(i)` for `i` in `[0, NumField())`. It does **not** flatten promoted fields; use `reflect.VisibleFields` for that.
- `Methods()` yields the exported methods in the method set, sorted by name, like `Method(i)`.
- Method types from a `Type` include the receiver as the first input.

### 3.3 `Value.Fields` and `Value.Methods` (Go 1.26+)

These yield **pairs**: the type information and the value. This removes the most common reflection bug, using `t.Field(i)` and `v.Field(j)` with mismatched indexes.

```go
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type Server struct {
	Host string
	Port int
	TLS  bool
}

func (s Server) Addr() string { return fmt.Sprintf("%s:%d", s.Host, s.Port) }
func (s Server) Scheme() string {
	if s.TLS {
		return "https"
	}
	return "http"
}

func main() {
	s := &Server{Host: "localhost", Port: 8080}
	v := reflect.ValueOf(s).Elem()

	// Read and write through the pairs.
	for f, fv := range v.Fields() {
		if f.Type.Kind() == reflect.String {
			fv.SetString(strings.ToUpper(fv.String()))
		}
		fmt.Printf("%s=%v settable=%v\n", f.Name, fv, fv.CanSet())
	}

	// Each method Value has the receiver bound already.
	for m, mv := range reflect.ValueOf(*s).Methods() {
		fmt.Println(m.Name, "->", mv.Call(nil)[0])
	}
}
```

Output:

```text
Host=LOCALHOST settable=true
Port=8080 settable=true
TLS=false settable=true
Addr -> LOCALHOST:8080
Scheme -> http
```

The values yielded by `Value.Fields()` keep the settability of the struct: settable if you started from a pointer and `Elem()`, not settable if you passed the struct by value. Unexported fields are yielded but never settable.

`Value.Methods()` (like `MethodByName`) forces the linker to keep all exported methods of all types, which makes the binary larger.

### 3.4 `Value.Seq` and `Value.Seq2` (Go 1.23+)

`Seq` and `Seq2` iterate over a `Value` **as if it were used in a `for range` loop**. One loop now handles every rangeable kind:

| Kind of `v` | `v.Seq()` yields | `v.Seq2()` yields |
| --- | --- | --- |
| `Int`, `Uint` kinds (range over int, Go 1.22) | `0 ... n-1` | not supported (panics) |
| `String` | byte indexes of each rune | byte index, rune |
| `Array`, `Slice`, pointer to array | indexes | index, element |
| `Map` | keys | key, element |
| `Chan` | received elements (until closed) | not supported |
| `Func` of type `func(yield func(V) bool)` | `V` values | not supported |
| `Func` of type `func(yield func(K, V) bool)` | not supported (`CanSeq()` is false) | `K`, `V` pairs |

Use `Type.CanSeq()` / `Type.CanSeq2()` to ask first; calling `Seq` or `Seq2` on an unsupported kind (struct, bool, float, ...) panics.

```go
package main

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
)

func rangeAll(x any) {
	v := reflect.ValueOf(x)
	t := v.Type()
	fmt.Printf("%-24v CanSeq=%-5v CanSeq2=%-5v:", t, t.CanSeq(), t.CanSeq2())
	switch {
	case t.CanSeq2():
		for k, e := range v.Seq2() {
			fmt.Printf(" %v=%v", k, e)
		}
	case t.CanSeq():
		for e := range v.Seq() {
			fmt.Printf(" %v", e)
		}
	}
	fmt.Println()
}

func main() {
	rangeAll([]string{"a", "b"})
	rangeAll([2]bool{true, false})
	rangeAll("héllo")
	rangeAll(3)
	rangeAll(map[string]int{"only": 1})

	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	rangeAll(ch)

	rangeAll(slices.Values([]int{7, 8}))       // iter.Seq[int] is a func type
	rangeAll(maps.All(map[string]int{"k": 9})) // iter.Seq2[string,int]
	rangeAll(struct{}{})
}
```

Output:

```text
[]string                 CanSeq=true  CanSeq2=true : 0=a 1=b
[2]bool                  CanSeq=true  CanSeq2=true : 0=true 1=false
string                   CanSeq=true  CanSeq2=true : 0=104 1=233 3=108 4=108 5=111
int                      CanSeq=true  CanSeq2=false: 0 1 2
map[string]int           CanSeq=true  CanSeq2=true : only=1
chan int                 CanSeq=true  CanSeq2=false: 10 20
iter.Seq[int]            CanSeq=true  CanSeq2=false: 7 8
iter.Seq2[string,int]    CanSeq=false CanSeq2=true : k=9
struct {}                CanSeq=false CanSeq2=false:
```

Things to notice:

- For a **string**, `Seq2` yields the byte index and the **rune** (as an `int32` `Value`, so it prints as a number). `é` takes two bytes, so the index jumps from 1 to 3.
- A **map** iterates in random order, just like `for range` on a map.
- A **channel** `Seq` blocks until a value arrives and ends when the channel is closed. On an unclosed channel with no sender it blocks forever.
- `Seq` on a **nil** map or slice yields nothing; on a nil channel it blocks forever, like `for range` on a nil channel.
- **Breaking early** works: when your loop body `break`s or `return`s, the iterator stops.
- Each element `Value` from `Seq2` on a slice or a pointer to an array is addressable, so you can set it. Elements from a map are copies and are not settable.

### 3.5 Rewriting a reflective walker with iterators

Here is the `dump` walker from section 1.5 rewritten with `Seq2` and `Fields`. Slices, arrays, maps and strings share one branch:

```go
package main

import (
	"fmt"
	"reflect"
	"strings"
)

func dump(v reflect.Value, depth int) {
	pad := strings.Repeat("  ", depth)
	switch {
	case !v.IsValid():
		fmt.Println(pad + "invalid")
	case v.Kind() == reflect.Struct:
		fmt.Println(pad + v.Type().String())
		for f, fv := range v.Fields() {
			fmt.Println(pad + "  ." + f.Name + ":")
			dump(fv, depth+2)
		}
	case v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface:
		if v.IsNil() {
			fmt.Println(pad + "nil")
			return
		}
		dump(v.Elem(), depth)
	case v.Kind() != reflect.String && v.Type().CanSeq2():
		fmt.Printf("%s%v (len %d)\n", pad, v.Type(), v.Len())
		for k, e := range v.Seq2() {
			fmt.Printf("%s  [%v]:\n", pad, k)
			dump(e, depth+2)
		}
	default:
		fmt.Printf("%s%#v\n", pad, v)
	}
}

type Pet struct {
	Name string
	Tags []string
	Vet  *Pet
}

func main() {
	dump(reflect.ValueOf(Pet{Name: "Rex", Tags: []string{"good"}}), 0)
	dump(reflect.ValueOf(map[string][2]int{"p": {1, 2}}), 0)
}
```

Output:

```text
main.Pet
  .Name:
    "Rex"
  .Tags:
    []string (len 1)
      [0]:
        "good"
  .Vet:
    nil
map[string][2]int (len 1)
  [p]:
    [2]int (len 2)
      [0]:
        1
      [1]:
        2
```

Note `%#v` on a `reflect.Value` prints the Go-syntax form of the value it holds.

### 3.6 Edge cases and mistakes

| Case | Behavior |
| --- | --- |
| `t.Fields()` / `v.Fields()` on a non-struct | panics (same as `NumField`); for a pointer, call `Elem()` first |
| `t.Ins()` on a non-func | panics |
| `v.Methods()` on a nil interface `Value` | panics |
| `v.Seq2()` on an int, a channel, or an `iter.Seq` | panics; check `CanSeq2()` |
| `v.Seq()` on a channel nobody closes | blocks forever |
| `v.Seq()` on a func with the wrong shape (e.g. `func(int) bool`) | `CanSeq()` is false and `Seq()` panics |
| Modifying a map while ranging over `Seq2()` | same rules as a normal `for range`: allowed, but new keys may or may not be visited |
| Module says `go 1.25` in `go.mod` but calls `Fields()` | builds with a newer toolchain, but `go vet` reports `reflect.(Type).Fields requires go1.26 or later (module is go1.25)`; users on Go 1.25 cannot build it |

### 3.7 Practice

1. Rewrite your `Describe` function from 1.13 using `Ins`/`Outs` to print function signatures like `func(string, int) (bool, error)`.
2. Write `func Sum(x any) float64` that adds up all numbers in any slice, array, map (values) or `iter.Seq[float64]`, using `Seq`/`Seq2`.
3. Using `Value.Fields`, write `func Redact(ptr any)` that sets every string field tagged `secret:"true"` to `"***"`, recursing into nested structs.
4. What does `reflect.ValueOf("añb").Seq2()` yield? Predict, then check.

---

## 4. Build a struct validator

Time to put sections 1 to 3 together. We will build a small but real validator, the same kind of tool as `go-playground/validator`, in about 300 lines. It reads tags like these:

```go
type Signup struct {
	Name  string   `json:"name" validate:"required,min=2,max=20"`
	Email string   `json:"email" validate:"required,email"`
	Tags  []string `json:"tags" validate:"max=3,dive,required,max=10"`
}
```

and reports every broken rule with a path a client can understand (`tags[2]: failed max=10`).

### 4.1 Requirements

| Feature | Tag or API |
| --- | --- |
| Value must not be the zero value | `required` |
| Number range, or length of string (in characters), slice, map, array | `min=N`, `max=N`, `len=N` |
| Format check | `email` |
| Value from a fixed list | `oneof=admin user guest` |
| Skip the rules when the field is empty | `omitempty` |
| Apply the following rules to **each element** of a slice, array or map | `dive` |
| Skip a field | `validate:"-"` (unexported fields are always skipped) |
| Nested structs and pointers to structs | validated automatically |
| Custom rules | `Register("strong", fn)` |
| Cross-field checks | the type implements `Validate() error` |
| Error paths use the JSON name when there is one | `json:"zip"` → `address.zip` |
| All errors at once, each one inspectable | `errors.Join` of `*FieldError` |
| Broken tags are reported, not ignored | `unknown rule "requird"` |
| Fast and safe for concurrent use | tags parsed **once per type**, cached in a `sync.Map` |

### 4.2 Design: parse once, check many times

Reading tags with `Tag.Get` and splitting strings on every call would be slow (section 2.7). The validator splits the work in two phases:

```text
              first time a type is seen                 every call
reflect.Type ─────────────────────────────► plan ────────────────────► errors
             read tags, look up rule funcs,        walk the Value using
             check params, keep field indexes     field indexes only
```

A **plan** is a slice of `fieldPlan`, one per exported field that has rules:

```go
type rule struct {
	name, param string
	fn          RuleFunc
}

type fieldPlan struct {
	index     int    // use v.Field(index), never FieldByName
	name      string // name used in error paths
	omitempty bool
	rules     []rule // rules for the field itself
	dive      []rule // rules for each element (after "dive")
}

var plans sync.Map // reflect.Type -> []fieldPlan
```

`reflect.Type` is comparable, so it is a perfect map key. `sync.Map` fits well here because the cache is written once per type and then read many times from many goroutines.

### 4.3 Rules are plain functions over `reflect.Value`

```go
type RuleFunc func(v reflect.Value, param string) bool
```

`required` uses `Value.IsZero`, which works for every kind: `0`, `""`, `nil` pointer, `nil` slice, an all-zero struct. `min`, `max` and `len` share one helper that turns any value into "the number to compare":

```go
func measure(v reflect.Value) (float64, bool) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(v.Uint()), true
	case reflect.Float32, reflect.Float64:
		return v.Float(), true
	case reflect.String:
		return float64(len([]rune(v.String()))), true // count characters, not bytes
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Chan:
		return float64(v.Len()), true
	}
	return 0, false
}
```

Switching on `Kind` (not `Type`) means named types such as `type Age int` work without extra code (section 1.3).

### 4.4 Walking the value

The walker follows Law 3 thinking: it never needs to **set** anything, so it accepts a struct by value or by pointer. It unwraps pointers with `Elem()`, refuses a nil pointer or a non-struct with `ErrInvalidInput`, then for each planned field:

1. Skip it when `omitempty` is set and `fv.IsZero()`.
2. Run the field's rules. After a failed `required`, stop: "min=2" on an empty string adds only noise.
3. If the tag has `dive`, run the element rules on each element using `Value.Seq2()` (section 3.4). One loop handles slices, arrays and maps, and the key becomes part of the path: `tags[2]`, `labels[team]`.
4. Otherwise recurse into nested structs, non-nil pointers to structs, interfaces holding structs, and slices of structs.

Finally, if the struct implements `Validatable`, call its `Validate()` method. The walker tries `v.Addr()` first when the value is addressable, so a method declared on `*Signup` is found too (method sets, section 1.7).

### 4.5 The complete program

```go
package main

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// ---------- public API ----------

// FieldError describes one failed rule on one field.
type FieldError struct {
	Path  string // e.g. "address.zip" or "tags[2]"
	Rule  string // e.g. "min"
	Param string // e.g. "3"
	Value any    // the offending value
}

func (e *FieldError) Error() string {
	if e.Rule == "custom" {
		return e.Path + ": " + e.Param
	}
	if e.Param != "" {
		return fmt.Sprintf("%s: failed %s=%s (got %v)", e.Path, e.Rule, e.Param, e.Value)
	}
	return fmt.Sprintf("%s: failed %s (got %v)", e.Path, e.Rule, e.Value)
}

// ErrInvalidInput is returned when Validate gets something that is not a struct.
var ErrInvalidInput = errors.New("validate: input must be a struct or a non-nil pointer to a struct")

// RuleFunc reports whether v satisfies the rule with the given parameter.
type RuleFunc func(v reflect.Value, param string) bool

// Validatable lets a type add its own checks, run after the tag rules.
type Validatable interface {
	Validate() error
}

// Register adds a custom rule. Call it at init time, before Validate.
func Register(name string, fn RuleFunc) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	rules[name] = fn
}

// Validate checks every `validate` tag in s (a struct or pointer to struct).
// It returns nil, or an error that unwraps to one *FieldError per failure.
func Validate(s any) error {
	v := reflect.ValueOf(s)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ErrInvalidInput
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ErrInvalidInput
	}
	var errs []error
	if err := validateStruct(v, "", &errs); err != nil {
		return err // a broken tag: programmer error
	}
	return errors.Join(errs...)
}

// ---------- rules ----------

var (
	rulesMu sync.RWMutex
	rules   = map[string]RuleFunc{
		"required": func(v reflect.Value, _ string) bool { return !v.IsZero() },
		"min":      func(v reflect.Value, p string) bool { n, ok := measure(v); return ok && n >= num(p) },
		"max":      func(v reflect.Value, p string) bool { n, ok := measure(v); return ok && n <= num(p) },
		"len":      func(v reflect.Value, p string) bool { n, ok := measure(v); return ok && n == num(p) },
		"email": func(v reflect.Value, _ string) bool {
			return v.Kind() == reflect.String && emailRE.MatchString(v.String())
		},
		"oneof": func(v reflect.Value, p string) bool {
			s := fmt.Sprint(v.Interface())
			for opt := range strings.FieldsSeq(p) {
				if s == opt {
					return true
				}
			}
			return false
		},
	}
	emailRE = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// measure returns the number a size rule compares against:
// the value for numbers, the length for strings, slices, maps and arrays.
func measure(v reflect.Value) (float64, bool) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(v.Uint()), true
	case reflect.Float32, reflect.Float64:
		return v.Float(), true
	case reflect.String:
		return float64(len([]rune(v.String()))), true // count characters, not bytes
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Chan:
		return float64(v.Len()), true
	}
	return 0, false
}

func num(p string) float64 {
	f, _ := strconv.ParseFloat(p, 64) // params are checked when the plan is built
	return f
}

// ---------- plans: parse tags once per type ----------

type rule struct {
	name, param string
	fn          RuleFunc
}

type fieldPlan struct {
	index     int
	name      string // name used in error paths
	omitempty bool
	rules     []rule // rules for the field itself
	dive      []rule // rules for each element (after "dive")
}

var plans sync.Map // reflect.Type -> []fieldPlan

func planFor(t reflect.Type) ([]fieldPlan, error) {
	if p, ok := plans.Load(t); ok {
		return p.([]fieldPlan), nil
	}
	var out []fieldPlan
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("validate")
		if tag == "-" {
			continue
		}
		fp := fieldPlan{index: i, name: fieldName(f)}
		target := &fp.rules
		for part := range strings.SplitSeq(tag, ",") {
			part = strings.TrimSpace(part)
			switch part {
			case "":
				continue
			case "omitempty":
				fp.omitempty = true
				continue
			case "dive":
				target = &fp.dive
				continue
			}
			name, param, _ := strings.Cut(part, "=")
			rulesMu.RLock()
			fn, ok := rules[name]
			rulesMu.RUnlock()
			if !ok {
				return nil, fmt.Errorf("validate: %v.%s: unknown rule %q", t, f.Name, name)
			}
			if name == "min" || name == "max" || name == "len" {
				if _, err := strconv.ParseFloat(param, 64); err != nil {
					return nil, fmt.Errorf("validate: %v.%s: rule %s needs a number, got %q", t, f.Name, name, param)
				}
			}
			*target = append(*target, rule{name, param, fn})
		}
		out = append(out, fp)
	}
	p, _ := plans.LoadOrStore(t, out)
	return p.([]fieldPlan), nil
}

// fieldName prefers the json name, so error paths match the API the client sees.
func fieldName(f reflect.StructField) string {
	if j, _, _ := strings.Cut(f.Tag.Get("json"), ","); j != "" && j != "-" {
		return j
	}
	return f.Name
}

// ---------- the walker ----------

func validateStruct(v reflect.Value, prefix string, errs *[]error) error {
	plan, err := planFor(v.Type())
	if err != nil {
		return err
	}
	for _, fp := range plan {
		fv := v.Field(fp.index)
		path := join(prefix, fp.name)
		if fp.omitempty && fv.IsZero() {
			continue
		}
		check(fv, path, fp.rules, errs)
		var err error
		if len(fp.dive) > 0 {
			err = dive(fv, path, fp.dive, errs) // dive also recurses into elements
		} else {
			err = nested(fv, path, errs)
		}
		if err != nil {
			return err
		}
	}
	// Run the type's own Validate method, if it has one. Use a pointer when
	// we can, so that methods with pointer receivers are found too.
	target := v.Interface()
	if v.CanAddr() {
		target = v.Addr().Interface()
	}
	if vv, ok := target.(Validatable); ok {
		if err := vv.Validate(); err != nil {
			*errs = append(*errs, &FieldError{Path: or(prefix, "(struct)"), Rule: "custom", Param: err.Error()})
		}
	}
	return nil
}

func check(v reflect.Value, path string, rs []rule, errs *[]error) {
	for _, r := range rs {
		if !r.fn(v, r.param) {
			*errs = append(*errs, &FieldError{Path: path, Rule: r.name, Param: r.param, Value: v.Interface()})
			if r.name == "required" {
				return // the other rules would only add noise
			}
		}
	}
}

func dive(v reflect.Value, path string, rs []rule, errs *[]error) error {
	switch v.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		for k, e := range v.Seq2() {
			p := fmt.Sprintf("%s[%v]", path, k)
			check(e, p, rs, errs)
			if err := nested(e, p, errs); err != nil {
				return err
			}
		}
	}
	return nil
}

// nested recurses into struct values and non-nil pointers to structs.
func nested(v reflect.Value, path string, errs *[]error) error {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		return validateStruct(v, path, errs)
	}
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Type().Elem().Kind() == reflect.Struct || v.Type().Elem().Kind() == reflect.Pointer {
			for i, e := range v.Seq2() {
				if err := nested(e, fmt.Sprintf("%s[%v]", path, i), errs); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// ---------- demo ----------

type Address struct {
	Street string `json:"street" validate:"required"`
	Zip    string `json:"zip" validate:"len=5"`
}

type Signup struct {
	Name     string            `json:"name" validate:"required,min=2,max=20"`
	Email    string            `json:"email" validate:"required,email"`
	Age      int               `json:"age" validate:"min=13,max=130"`
	Role     string            `json:"role" validate:"oneof=admin user guest"`
	Website  string            `json:"website" validate:"omitempty,min=8"`
	Tags     []string          `json:"tags" validate:"max=3,dive,required,max=10"`
	Address  *Address          `json:"address" validate:"required"`
	Previous []Address         `json:"previous"`
	Labels   map[string]string `json:"labels" validate:"dive,max=4"`
	Password string            `json:"-" validate:"required,min=8,strong"`
	internal int
}

// Validate is a cross-field check that tags cannot express.
func (s *Signup) Validate() error {
	if s.Role == "admin" && s.Age < 18 {
		return errors.New("admins must be adults")
	}
	return nil
}

func init() {
	Register("strong", func(v reflect.Value, _ string) bool {
		s := v.String()
		return strings.ContainsAny(s, "0123456789") && strings.ToLower(s) != s
	})
}

func main() {
	good := Signup{
		Name: "Ana", Email: "ana@example.com", Age: 30, Role: "user",
		Tags: []string{"go"}, Address: &Address{"Main St", "12345"},
		Password: "Secr3tPass",
	}
	fmt.Println("good:", Validate(&good))

	bad := Signup{
		Name: "A", Email: "not-an-email", Age: 12, Role: "admin",
		Website:  "x.io",
		Tags:     []string{"go", "", "much-too-long-tag", "four"},
		Previous: []Address{{Street: "", Zip: "1"}},
		Labels:   map[string]string{"team": "platform"},
		Password: "password",
	}
	err := Validate(&bad)
	fmt.Println("bad:")
	fmt.Println(err)

	// Callers can unwrap the joined error to get each FieldError.
	var count int
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		var fe *FieldError
		if errors.As(e, &fe) && fe.Rule == "required" {
			count++
		}
	}
	fmt.Println("required failures:", count)

	fmt.Println(Validate(42))
	fmt.Println(Validate((*Signup)(nil)))

	type Broken struct {
		X int `validate:"min=abc"`
	}
	fmt.Println(Validate(Broken{}))

	type Typo struct {
		X int `validate:"requird"`
	}
	fmt.Println(Validate(Typo{}))
}
```

Output:

```text
good: <nil>
bad:
name: failed min=2 (got A)
email: failed email (got not-an-email)
age: failed min=13 (got 12)
website: failed min=8 (got x.io)
tags: failed max=3 (got [go  much-too-long-tag four])
tags[1]: failed required (got )
tags[2]: failed max=10 (got much-too-long-tag)
address: failed required (got <nil>)
previous[0].street: failed required (got )
previous[0].zip: failed len=5 (got 1)
labels[team]: failed max=4 (got platform)
Password: failed strong (got password)
(struct): admins must be adults
required failures: 3
validate: input must be a struct or a non-nil pointer to a struct
validate: input must be a struct or a non-nil pointer to a struct
validate: main.Broken.X: rule min needs a number, got "abc"
validate: main.Typo.X: unknown rule "requird"
```

Read the output line by line and match each line to a tag:

- `tags: failed max=3` comes from the rule **before** `dive` (the slice has 4 elements). `tags[1]` and `tags[2]` come from the rules **after** `dive`.
- `address: failed required` stops there: a nil `*Address` is not walked.
- `previous[0].street` shows automatic recursion into a slice of structs, with no tag at all.
- `Password` uses the Go name because its JSON tag is `"-"`. The custom `strong` rule caught it.
- `(struct): admins must be adults` comes from the `Validate()` method, a cross-field rule that tags cannot express.
- The last two lines show that a typo in a tag is a **loud** error, not a silently ignored rule.

### 4.6 Testing it

A table-driven test (see 01.basics testing and 02.advanced/07.advanced-testing) plus a concurrency test that is only meaningful with the race detector:

```go
package main

import (
	"errors"
	"sync"
	"testing"
)

type Login struct {
	User string `validate:"required,min=3"`
	Pass string `validate:"required,min=8"`
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name  string
		in    any
		fails []string // expected "path:rule" pairs
	}{
		{"ok", Login{"bob", "12345678"}, nil},
		{"short user", Login{"bo", "12345678"}, []string{"User:min"}},
		{"empty", Login{}, []string{"User:required", "Pass:required"}},
		{"pointer ok", &Login{"bob", "12345678"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.in)
			var got []string
			if err != nil {
				for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
					var fe *FieldError
					if errors.As(e, &fe) {
						got = append(got, fe.Path+":"+fe.Rule)
					}
				}
			}
			if len(got) != len(tt.fails) {
				t.Fatalf("got %v, want %v", got, tt.fails)
			}
			for i := range got {
				if got[i] != tt.fails[i] {
					t.Errorf("failure %d: got %s, want %s", i, got[i], tt.fails[i])
				}
			}
		})
	}
}

// The plan cache must be safe for concurrent use: run with -race.
func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { _ = Validate(Login{"bob", "x"}) })
	}
	wg.Wait()
}

func BenchmarkValidate(b *testing.B) {
	in := &Login{"bob", "12345678"}
	for b.Loop() {
		_ = Validate(in)
	}
}
```

```text
$ go test -race -v .
--- PASS: TestValidate (0.00s)
    --- PASS: TestValidate/ok (0.00s)
    --- PASS: TestValidate/short_user (0.00s)
    --- PASS: TestValidate/empty (0.00s)
    --- PASS: TestValidate/pointer_ok (0.00s)
--- PASS: TestConcurrent (0.00s)
PASS

$ go test -run '^$' -bench . -benchmem
BenchmarkValidate-4   	 4636964	       246.8 ns/op	      88 B/op	       4 allocs/op
```

About 250 ns for a two-field struct on the test machine, thanks to the cached plan. Without the cache (parsing tags every call) the same benchmark is several times slower; try it by replacing `planFor` with a version that never stores the plan.

### 4.7 Edge cases this validator handles, and the ones it leaves to you

| Case | Behavior |
| --- | --- |
| `Validate(nil)`, `Validate(42)`, `Validate((*T)(nil))` | returns `ErrInvalidInput` |
| Unexported fields | skipped (reading them would work, but `Interface()` would panic when building the error) |
| Embedded struct | it is an exported field named after its type, so it is walked like a nested struct and its fields appear as `Base.ID` |
| Pointer field with rules | rules see the pointer itself: `required` means "not nil" |
| `min` on a pointer to int | `measure` returns `false`, so the rule fails. A real library would dereference first; add `for v.Kind() == reflect.Pointer { v = v.Elem() }` with a nil check |
| String length | counted in **runes** (`"héllo"` has length 5, not 6) |
| `oneof` on numbers | compares `fmt.Sprint(v)`, so `oneof=1 2 3` works on ints |
| Cyclic pointers (`a.Next = a`) | **infinite recursion**. Real libraries track visited pointers; add a `map[uintptr]bool` of `v.Pointer()` if your data can be cyclic |
| `Validate()` with a pointer receiver on a value passed by value | not called, because the value is not addressable. Pass a pointer |
| Rules registered after a type was first validated | the old plan is cached; register everything in `init` |
| Tags on map keys | not supported (`dive` checks values only) |

### 4.8 Practice

1. Add a `gt=N` and `lt=N` rule (strictly greater/less than).
2. Make `min`/`max`/`len` dereference pointers, so `*int` fields with `min=1` work when not nil.
3. Add cycle detection to `nested` and write a test with a linked list that points to itself.
4. Add an `eqfield=Password` rule that compares the field with another field of the same struct. Hint: the rule needs the parent struct `Value`; change `RuleFunc` to receive it.
5. Use `go test -bench` to compare the cached plan with a version that calls `Tag.Get` and `strings.Split` on every call.

---

## Summary

- Reflection works on **interface values**: `reflect.TypeOf` gives the dynamic type, `reflect.ValueOf` a handle to a **copy** of the dynamic value. `reflect.TypeFor[T]()` (Go 1.22+) gets a `Type` without a value, including interface types.
- **Type** = exact type, **Kind** = category. Generic code switches on `Kind`. Many methods are only valid for some kinds and panic otherwise.
- Struct tags are conventions read with `Tag.Get`/`Tag.Lookup`. `VisibleFields` includes promoted fields. Unexported fields and methods are visible for reading only, or not at all.
- **Law 1:** interface → reflection object. **Law 2:** reflection object → interface (`Interface()`, `TypeAssert` in Go 1.25+). **Law 3:** to modify, the `Value` must be **settable**: pass a pointer, then `Elem()`.
- `Set` needs assignability; use `Convert` after `CanConvert`. Check `OverflowInt` before `SetInt` on small types. Map entries are never addressable; use `SetMapIndex`.
- Iterators: `Value.Seq`/`Seq2` (Go 1.23+) range over any rangeable value; `Type.Fields/Methods/Ins/Outs` and `Value.Fields/Methods` (Go 1.26+) replace index loops.
- Reflection is 10x to 300x slower than direct code depending on the operation. Look things up once per `Type` and cache. Prefer generics, interfaces or code generation when they can do the job.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can explain the difference between `Type` and `Kind`, and between addressable and settable.
- [ ] You can explain why `reflect.ValueOf(x).SetInt(1)` panics and how to fix it.
- [ ] You can write a function that fills a struct from a `map[string]any` using reflection.
- [ ] You can rebuild the validator from section 4 without looking.
- [ ] You have solved the practice questions in each section.

---

[← 04.scheduler](../04.scheduler/README.md) | [↑ 03.pro](../README.md) | [06.unsafe-cgo-assembly →](../06.unsafe-cgo-assembly/README.md)
