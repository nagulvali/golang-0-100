# Structs

> **Level:** Beginner · **Lessons:** 5 · **Reading time:** ~60 min · Part of [01.basics](../README.md)
>
> **Go version:** examples target Go 1.27 (current stable). Features that need a newer Go are marked, for example *(Go 1.24+)*.

## Goal

Structs, anonymous structs, embedding, struct tags and comparison. After this topic you can model real data with structs, initialize them safely, compose types with embedding (and know why it is not inheritance), attach metadata with tags, and know exactly when two structs can be compared with `==`.

## Lessons

| Folder | Lesson | Requires | Status |
| --- | --- | --- | --- |
| [01.structs](01.structs/README.md) | Structs | 10.pointers | done |
| [02.anonymous-structs](02.anonymous-structs/README.md) | Anonymous structs | 01.structs | done |
| [03.embedding](03.embedding/README.md) | Embedding | 01.structs | done |
| [04.struct-tags](04.struct-tags/README.md) | Struct tags | 01.structs | done |
| [05.comparison-and-equality](05.comparison-and-equality/README.md) | Comparison and equality | 01.structs | done |

## Contents

- [1. Structs](#1-structs)
  - [1.1 Declaring a struct type](#11-declaring-a-struct-type)
  - [1.2 Creating struct values](#12-creating-struct-values)
  - [1.3 Accessing and changing fields](#13-accessing-and-changing-fields)
  - [1.4 Structs are values (copying)](#14-structs-are-values-copying)
  - [1.5 Pointers to structs and constructors](#15-pointers-to-structs-and-constructors)
  - [1.6 Exported and unexported fields](#16-exported-and-unexported-fields)
  - [1.7 Printing structs](#17-printing-structs)
  - [1.8 The empty struct](#18-the-empty-struct)
  - [1.9 Memory layout, alignment and padding](#19-memory-layout-alignment-and-padding)
  - [1.10 Converting between struct types](#110-converting-between-struct-types)
- [2. Anonymous structs](#2-anonymous-structs)
- [3. Embedding](#3-embedding)
  - [3.1 Embedded fields and promotion](#31-embedded-fields-and-promotion)
  - [3.2 Shadowing and name conflicts](#32-shadowing-and-name-conflicts)
  - [3.3 Embedding pointers](#33-embedding-pointers)
  - [3.4 Embedding is not inheritance](#34-embedding-is-not-inheritance)
  - [3.5 Embedding interfaces in structs](#35-embedding-interfaces-in-structs)
- [4. Struct tags](#4-struct-tags)
  - [4.1 Syntax](#41-syntax)
  - [4.2 Reading tags with reflect](#42-reading-tags-with-reflect)
  - [4.3 JSON tags in depth](#43-json-tags-in-depth)
  - [4.4 Other common tags](#44-other-common-tags)
- [5. Comparison and equality](#5-comparison-and-equality)
- [Quick reference](#quick-reference)
- [Common mistakes](#common-mistakes)
- [Edge cases and gotchas](#edge-cases-and-gotchas)
- [Summary](#summary)
- [Practice questions](#practice-questions)

---

## 1. Structs

### 1.1 Declaring a struct type

A **struct** groups named values, called **fields**, into one value. It is Go's way to model a "thing": a user, an order, a point. Go has no classes; structs (plus methods, [topic 12](../12.methods/README.md)) fill that role.

```go
type User struct {
	ID        int
	Name      string
	Email     string
	Active    bool
	Tags      []string
	CreatedAt time.Time
}
```

- `type User struct { ... }` declares a new **named type** called `User`.
- Each line is `FieldName FieldType`. Field names must be unique within the struct.
- Fields of the same type can share a line: `X, Y, Z float64`.
- A field can be of any type: numbers, strings, slices, maps, pointers, functions, other structs, interfaces.
- A struct **cannot contain itself** directly (its size would be infinite). Use a pointer: `Next *Node`.
- A field named `_` (blank) is padding: it exists in memory but cannot be read or written.

### 1.2 Creating struct values

| Way | Example | Notes |
| --- | --- | --- |
| Zero value | `var u User` | every field is its zero value |
| Literal with field names | `User{Name: "Ana", ID: 1}` | **recommended**; any order, missing fields are zero |
| Positional literal | `Point{1, 2}` | must list **all** fields, in order |
| Empty literal | `User{}` | same as the zero value |
| Pointer to literal | `&User{Name: "Ana"}` | gives `*User` |
| `new` | `new(User)` | `*User` to a zero value |

```go
package main

import "fmt"

type Point struct {
	X, Y int
}

type User struct {
	ID     int
	Name   string
	Active bool
	Tags   []string
}

func main() {
	var u1 User // zero value: {0 "" false nil}
	fmt.Printf("%+v\n", u1)

	u2 := User{Name: "Ana", ID: 7} // named fields, any order
	fmt.Printf("%+v\n", u2)

	p := Point{3, 4} // positional: all fields, in declaration order
	fmt.Println(p)

	u3 := User{
		ID:     1,
		Name:   "Bo",
		Active: true,
		Tags:   []string{"admin"}, // trailing comma required on multi-line literals
	}
	fmt.Printf("%+v\n", u3)
	fmt.Println(u1.Tags == nil) // zero value of a slice field is nil
}
```

Output:

```text
{ID:0 Name: Active:false Tags:[]}
{ID:7 Name:Ana Active:false Tags:[]}
{3 4}
{ID:1 Name:Bo Active:true Tags:[admin]}
true
```

**Prefer named fields.** Positional literals break the moment someone adds or reorders a field, and they are hard to read (`User{1, "Bo", true, nil}`: what is `true`?). `go vet` warns about positional literals of struct types **from other packages**. Positional is fine for tiny, stable types like `Point{X, Y}`.

You cannot mix the two styles, and a positional literal must list every field:

```go
// compile error
package main

type Point struct{ X, Y, Z int }

func main() {
	_ = Point{1, 2}
	_ = Point{X: 1, 2, 3}
	_ = Point{W: 1}
}
```

```text
too few values in struct literal of type Point
mixture of field:value and value elements in struct literal
unknown field W in struct literal of type Point
```

### 1.3 Accessing and changing fields

Use a dot: `u.Name`. Fields of a struct variable can be read and assigned directly. Nested structs chain dots.

```go
package main

import "fmt"

type Address struct {
	City    string
	Country string
}

type Person struct {
	Name    string
	Age     int
	Address Address // a struct inside a struct
}

func main() {
	p := Person{
		Name: "Ana",
		Age:  30,
		Address: Address{
			City:    "Lisbon",
			Country: "PT",
		},
	}

	p.Age++
	p.Address.City = "Porto" // nested field
	fmt.Println(p.Name, p.Age, p.Address.City)

	// Assigning the whole nested struct also works.
	p.Address = Address{"Madrid", "ES"}
	fmt.Printf("%+v\n", p)
}
```

Output:

```text
Ana 31 Porto
{Name:Ana Age:31 Address:{City:Madrid Country:ES}}
```

### 1.4 Structs are values (copying)

Assigning a struct, passing it to a function, returning it, or storing it in a slice or map **copies every field**. Changing the copy does not change the original:

```go
package main

import "fmt"

type Point struct{ X, Y int }

func moveRight(p Point) {
	p.X += 10 // changes the copy
}

func main() {
	a := Point{1, 2}
	b := a // full copy
	b.X = 100
	fmt.Println(a, b)

	moveRight(a)
	fmt.Println(a) // unchanged

	pts := []Point{{1, 1}, {2, 2}}
	for _, p := range pts {
		p.X = 0 // p is a copy of the element
	}
	fmt.Println(pts)

	for i := range pts {
		pts[i].X = 0 // index to change the element in place
	}
	fmt.Println(pts)
}
```

Output:

```text
{1 2} {100 2}
{1 2}
[{1 1} {2 2}]
[{0 1} {0 2}]
```

**Shallow copy!** The copy duplicates the fields themselves. A field that is a slice, map, pointer or channel still points to the **same** underlying data:

```go
package main

import "fmt"

type Team struct {
	Name    string
	Members []string
	Scores  map[string]int
}

func main() {
	a := Team{"red", []string{"ana"}, map[string]int{"ana": 1}}
	b := a // copies Name, and the slice/map HEADERS

	b.Name = "blue"                     // independent
	b.Members[0] = "BO"                 // shared backing array!
	b.Scores["ana"] = 99                // shared map!
	b.Members = append(b.Members, "cy") // b gets a new array; a unaffected

	fmt.Println(a.Name, a.Members, a.Scores)
	fmt.Println(b.Name, b.Members, b.Scores)
}
```

Output:

```text
red [BO] map[ana:99]
blue [BO cy] map[ana:99]
```

For a deep copy, write a `Clone` method that copies those fields with `slices.Clone` and `maps.Clone`.

### 1.5 Pointers to structs and constructors

To let a function change a struct, pass a pointer. Field access through a pointer needs no `*`: `p.X` means `(*p).X`.

```go
package main

import (
	"errors"
	"fmt"
)

type Rect struct {
	W, H float64
}

func scale(r *Rect, f float64) {
	r.W *= f // same as (*r).W *= f
	r.H *= f
}

// NewRect is a "constructor": a plain function that validates and builds a value.
func NewRect(w, h float64) (*Rect, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("width and height must be positive")
	}
	return &Rect{W: w, H: h}, nil
}

func main() {
	r := Rect{2, 3}
	scale(&r, 2)
	fmt.Println(r)

	r2, err := NewRect(1, 5)
	fmt.Println(*r2, err)

	_, err = NewRect(-1, 5)
	fmt.Println(err)
}
```

Output:

```text
{4 6}
{1 5} <nil>
width and height must be positive
```

Constructor conventions:

| Pattern | When |
| --- | --- |
| No constructor, zero value is ready to use | Best case. Design types so `var x T` just works (like `sync.Mutex`, `bytes.Buffer`). |
| `NewT(...) T` or `NewT(...) *T` | Fields need defaults, validation, or initialized maps/channels. |
| `NewT(...) (*T, error)` | Construction can fail. |
| Package name already says it | `list.New()`, `errors.New()`. |

**Make the zero value useful.** If a struct contains a map, either initialize it lazily in methods or require a constructor; otherwise `var c Cache; c.items["k"] = v` panics.

### 1.6 Exported and unexported fields

Like everything in Go, capitalization controls visibility:

- `Name` (upper case): **exported**, visible to other packages.
- `name` (lower case): **unexported**, only visible inside the same package.

```go
package account

type Account struct {
	Owner   string // other packages can read and write it
	balance int    // only code in package account can touch it
}

func (a *Account) Balance() int { return a.balance } // controlled access
```

Consequences:

- Other packages **cannot** set unexported fields in a literal: `account.Account{balance: 5}` is a compile error there.
- `encoding/json`, `encoding/xml` and other reflection-based packages **ignore unexported fields**. A very common beginner bug is a struct with lower-case fields that always marshals to `{}`.
- Unexported fields are still **copied** with the struct and still **compared** by `==`.

### 1.7 Printing structs

| Verb | Shows | Example output |
| --- | --- | --- |
| `%v` | values only | `{Ana 30}` |
| `%+v` | field names and values | `{Name:Ana Age:30}` |
| `%#v` | Go syntax, with type | `main.User{Name:"Ana", Age:30}` |
| `%T` | the type | `main.User` |

```go
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{"Ana", 30}
	fmt.Printf("%v\n%+v\n%#v\n%T\n", u, u, u, u)
	fmt.Printf("%v\n", &u) // pointer to struct prints with &
}
```

Output:

```text
{Ana 30}
{Name:Ana Age:30}
main.User{Name:"Ana", Age:30}
main.User
&{Ana 30}
```

If a type has a `String() string` method, `%v` and `Println` use it instead (topic 12).

### 1.8 The empty struct

`struct{}` has **no fields and takes zero bytes**. Its single value is `struct{}{}`. Uses:

```go
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var e struct{}
	fmt.Println(unsafe.Sizeof(e)) // 0 bytes

	// 1. Sets: the value carries no data.
	set := map[string]struct{}{"go": {}, "rust": {}}
	_, ok := set["go"]
	fmt.Println(ok)

	// 2. Signals on channels: "something happened", no data.
	done := make(chan struct{})
	go func() {
		close(done)
	}()
	<-done
	fmt.Println("done")

	// 3. Types that only carry methods (see topic 12/13).
	type noop struct{}
	_ = noop{}
}
```

Output:

```text
0
true
done
```

### 1.9 Memory layout, alignment and padding

Fields are stored **in declaration order**. Each type has an alignment (e.g. an `int64` must start at an address that is a multiple of 8). To keep fields aligned, the compiler inserts invisible **padding**. Ordering fields from largest to smallest can shrink a struct:

```go
package main

import (
	"fmt"
	"unsafe"
)

type Bad struct {
	A bool  // 1 byte + 7 padding
	B int64 // 8 bytes
	C bool  // 1 byte + 7 padding (struct size must be a multiple of 8)
}

type Good struct {
	B int64 // 8 bytes
	A bool  // 1 byte
	C bool  // 1 byte + 6 padding
}

func main() {
	fmt.Println(unsafe.Sizeof(Bad{}), unsafe.Sizeof(Good{}))
	fmt.Println(unsafe.Offsetof(Bad{}.B), unsafe.Alignof(int64(0)))
}
```

Output (64-bit platform):

```text
24 16
8 8
```

This only matters when you have **millions** of values or care about cache use. Readability comes first; the `fieldalignment` analyzer (from `golang.org/x/tools`) can point out wasteful structs.

A related rule: a zero-size field **at the end** of a struct adds padding, so `struct{ x int64; _ struct{} }` is 16 bytes, not 8. Put zero-size fields first if size matters.

### 1.10 Converting between struct types

You can convert between two struct types with **identical field names, types and order**. Struct **tags are ignored** for this check (since Go 1.8):

```go
package main

import "fmt"

type APIUser struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type DBUser struct {
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func main() {
	a := APIUser{"Ana", 30}
	d := DBUser(a) // allowed: same fields, only tags differ
	fmt.Printf("%+v\n", d)
}
```

Output:

```text
{Name:Ana Age:30}
```

Without the conversion, assigning `a` to a `DBUser` variable does not compile: they are different named types.

---

## 2. Anonymous structs

An **anonymous struct** is a struct type written inline, without a `type` declaration. Use it for one-off data that does not deserve a name.

```go
package main

import "fmt"

func main() {
	// 1. A variable of anonymous struct type.
	var cfg struct {
		Host string
		Port int
	}
	cfg.Host = "localhost"
	cfg.Port = 8080
	fmt.Printf("%+v\n", cfg)

	// 2. Declare and initialize in one step.
	point := struct {
		X, Y int
	}{3, 4}
	fmt.Println(point.X + point.Y)

	// 3. Slice of anonymous structs: table-driven tests and small datasets.
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"positive", 2, 3, 5},
		{"negative", -2, -3, -5},
		{"zero", 0, 0, 0},
	}
	for _, tc := range tests {
		got := tc.a + tc.b
		fmt.Printf("%-8s ok=%v\n", tc.name, got == tc.want)
	}
}
```

Output:

```text
{Host:localhost Port:8080}
7
positive ok=true
negative ok=true
zero     ok=true
```

**Typical uses:**

| Use | Example |
| --- | --- |
| Table-driven tests | `tests := []struct{ in, want string }{...}` |
| One-off JSON decoding or encoding | decode only the fields you need |
| Grouping related package variables | `var config struct { ... }` |
| Template data | `tmpl.Execute(w, struct{ Title string }{"Home"})` |
| Map values | `map[string]struct{ Count int; Last time.Time }` |

**One-off JSON:**

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	data := []byte(`{"user": {"name": "Ana", "roles": ["admin"]}, "ignored": 1}`)

	var resp struct {
		User struct {
			Name  string   `json:"name"`
			Roles []string `json:"roles"`
		} `json:"user"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		panic(err)
	}
	fmt.Println(resp.User.Name, resp.User.Roles)

	out, _ := json.Marshal(struct {
		OK    bool   `json:"ok"`
		Error string `json:"error,omitempty"`
	}{OK: true})
	fmt.Println(string(out))
}
```

Output:

```text
Ana [admin]
{"ok":true}
```

**Type identity.** Two anonymous struct types are **identical** if they have the same fields (names, types, tags) in the same order. Values of identical types can be assigned and compared freely. An anonymous struct value can also be assigned to a **named** struct type with the same underlying structure, and back:

```go
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	a := struct{ X, Y int }{1, 2}
	b := struct{ X, Y int }{1, 2}
	fmt.Println(a == b) // identical anonymous types: comparable

	var p Point = a // assignable: one side is not a named type
	fmt.Println(p)

	var c struct{ X, Y int } = p // and back
	fmt.Println(c)
}
```

Output:

```text
true
{1 2}
{1 2}
```

**Limitations:** an anonymous struct cannot have methods, and repeating a long anonymous type in many places is noisy. Once you write the same anonymous struct twice, give it a name.

---

## 3. Embedding

### 3.1 Embedded fields and promotion

A field declared with **only a type and no name** is an **embedded field**. Its name is the type name (without package and without `*`). The fields and methods of the embedded type are **promoted**: you can use them as if they belonged to the outer struct.

```go
package main

import "fmt"

type Address struct {
	City    string
	Country string
}

func (a Address) Label() string {
	return a.City + ", " + a.Country
}

type Customer struct {
	Name    string
	Address // embedded: field name is "Address"
}

func main() {
	c := Customer{
		Name:    "Ana",
		Address: Address{City: "Lisbon", Country: "PT"}, // use the type name in literals
	}

	fmt.Println(c.City)         // promoted field
	fmt.Println(c.Address.City) // the full path still works
	fmt.Println(c.Label())      // promoted method
	c.Country = "Portugal"      // promoted fields can be assigned
	fmt.Println(c.Address.Label())
}
```

Output:

```text
Lisbon
Lisbon
Lisbon, PT
Lisbon, Portugal
```

Things to know:

- You can embed any named type (or pointer to a named non-interface, non-pointer type), including types from other packages (`time.Time`, `sync.Mutex`) and interfaces.
- You can embed many types in one struct. You cannot embed the same type twice.
- Embedding is **composition**: the outer struct *contains* a full `Address` value.

**Promoted fields in composite literals** *(Go 1.27+)*. Before Go 1.27 a literal could only set the embedded struct as a whole: `Customer{Address: Address{City: "x"}}`. Since Go 1.27 you can also name promoted fields directly, with two restrictions: you cannot set both the embedded field and one of its promoted fields in the same literal, and you cannot reach through an embedded **pointer**.

```go
package main

import "fmt"

type Address struct{ City, Country string }

type Customer struct {
	Name string
	Address
}

func main() {
	a := Customer{Name: "Ana", Address: Address{City: "Lisbon"}} // every Go version
	b := Customer{Name: "Ana", City: "Lisbon"}                   // Go 1.27+
	fmt.Println(a == b)
	fmt.Printf("%+v\n", b)
}
```

Output:

```text
true
{Name:Ana Address:{City:Lisbon Country:}}
```

```go
// compile error
package main

type Address struct{ City, Country string }

type Customer struct {
	Name string
	Address
}

type Shared struct {
	*Address // embedded pointer
}

func main() {
	_ = Customer{City: "Lisbon", Address: Address{Country: "PT"}} // both at once
	_ = Shared{City: "Lisbon"}                                    // through a pointer
}
```

```text
cannot specify embedded field Address and enclosed promoted field City
invalid implicit pointer indirection to reach City
```

> If your `go.mod` says `go 1.26` or lower, the short form fails with "use of promoted field Address.City in struct literal ... requires go1.27 or later". Libraries that support older Go versions should keep using the long form.

**Embedding a mutex** is a common pattern for small types, though a named field `mu sync.Mutex` is often preferred because embedding **exports** `Lock` and `Unlock` as part of your type's API:

```go
type SafeCounter struct {
	sync.Mutex // c.Lock(), c.Unlock() are promoted (and public!)
	n          int
}

type BetterCounter struct {
	mu sync.Mutex // private: callers cannot lock it by mistake
	n  int
}
```

### 3.2 Shadowing and name conflicts

Promotion follows **depth**: a field or method at a shallower depth wins.

- An outer field with the same name **shadows** the promoted one. The inner one is still reachable through the full path.
- Two promoted names at the **same depth** are **ambiguous**. That is not an error by itself; it becomes a compile error only when you *use* the ambiguous name.

```go
package main

import "fmt"

type Base struct {
	ID   int
	Name string
}

type Meta struct {
	ID      string
	Created string
}

type Item struct {
	Base
	Meta
	Name string // shadows Base.Name (depth 0 beats depth 1)
}

func main() {
	it := Item{
		Base: Base{ID: 1, Name: "base-name"},
		Meta: Meta{ID: "m-1", Created: "today"},
		Name: "item-name",
	}

	fmt.Println(it.Name)      // the outer one
	fmt.Println(it.Base.Name) // the shadowed one
	fmt.Println(it.Created)   // unique: promoted fine
	// fmt.Println(it.ID)     // compile error: ambiguous selector it.ID
	fmt.Println(it.Base.ID, it.Meta.ID) // be explicit
}
```

Output:

```text
item-name
base-name
today
1 m-1
```

```go
// compile error
package main

type A struct{ ID int }
type B struct{ ID int }
type C struct {
	A
	B
}

func main() {
	var c C
	_ = c.ID
}
```

```text
ambiguous selector c.ID
```

### 3.3 Embedding pointers

You can embed `*T` instead of `T`. The outer struct then holds a pointer, so several structs can share one embedded value. But a **nil embedded pointer** makes every promoted field access panic.

```go
package main

import "fmt"

type Logger struct {
	Prefix string
}

func (l *Logger) Log(msg string) {
	fmt.Println(l.Prefix + msg)
}

type Service struct {
	*Logger // embedded pointer
	Name    string
}

func main() {
	shared := &Logger{Prefix: "[app] "}
	a := Service{Logger: shared, Name: "a"}
	b := Service{Logger: shared, Name: "b"}

	a.Log("hello from " + a.Name)
	shared.Prefix = "[APP] " // both services see the change
	b.Log("hello from " + b.Name)

	var broken Service // Logger is nil
	defer func() { fmt.Println("recovered:", recover()) }()
	broken.Log("boom") // l.Prefix dereferences nil
}
```

Output:

```text
[app] hello from a
[APP] hello from b
recovered: runtime error: invalid memory address or nil pointer dereference
```

**Method sets and embedding** (details in topic 12 and 13): with an embedded `T`, the outer struct gets `T`'s value-receiver methods, and `*Outer` also gets `T`'s pointer-receiver methods. With an embedded `*T`, both `Outer` and `*Outer` get all of `T`'s methods.

### 3.4 Embedding is not inheritance

Embedding looks like inheritance from other languages, but it is **composition with automatic forwarding**. Key differences:

| Inheritance (Java, C#, Python) | Go embedding |
| --- | --- |
| `Dog` **is an** `Animal` | `Dog` **has an** `Animal` inside it |
| A `Dog` can be passed where an `Animal` is expected | ❌ No: a `Dog` is not an `Animal`. Pass `d.Animal`, or use an interface |
| Overriding: base methods call the subclass version | ❌ No virtual dispatch: a promoted method always runs on the inner value and calls inner methods |
| `super.method()` | write `d.Animal.Method()` |

The "no virtual dispatch" point surprises everyone once:

```go
package main

import "fmt"

type Animal struct{ Name string }

func (a Animal) Sound() string { return "..." }
func (a Animal) Speak() string { return a.Name + " says " + a.Sound() }

type Dog struct {
	Animal
}

func (d Dog) Sound() string { return "woof" } // "overrides" Sound

func describe(a Animal) string { return a.Speak() }

func main() {
	d := Dog{Animal{"Rex"}}

	fmt.Println(d.Sound()) // Dog's own method: woof
	fmt.Println(d.Speak()) // promoted Animal.Speak calls ANIMAL's Sound!

	// describe(d)          // compile error: Dog is not an Animal
	fmt.Println(describe(d.Animal)) // pass the embedded value explicitly
}
```

Output:

```text
woof
Rex says ...
Rex says ...
```

To get polymorphism, use **interfaces** (topic 13): define `type Sounder interface{ Sound() string }` and write functions that accept the interface.

### 3.5 Embedding interfaces in structs

A struct can embed an **interface**. The struct then automatically has all the interface's methods, forwarding to whatever value the field holds. This is used to **wrap** a value and override just one method:

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

// countingReader wraps any io.Reader and counts bytes read.
type countingReader struct {
	io.Reader // embedded interface: Read is forwarded
	n         int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p) // call the wrapped Read
	c.n += n
	return n, err
}

func main() {
	cr := &countingReader{Reader: strings.NewReader("hello, embedding")}
	data, _ := io.ReadAll(cr)
	fmt.Println(string(data), cr.n)
}
```

Output:

```text
hello, embedding 16
```

If the embedded interface field is **nil** and you call a method that is not overridden, the program panics with a nil pointer dereference. Test code sometimes embeds an interface on purpose and implements only the methods a test needs.

---

## 4. Struct tags

### 4.1 Syntax

A **tag** is a string literal after a field's type. It is metadata that the compiler ignores, but packages can read with reflection (`encoding/json`, `encoding/xml`, database and validation libraries).

```go
type User struct {
	ID   int    `json:"id" db:"user_id"`
	Name string `json:"name,omitempty" validate:"required"`
	Pass string `json:"-"`
}
```

The **conventional format** is a list of `key:"value"` pairs separated by **spaces**:

```
`key1:"value1" key2:"value2,option"`
```

Rules that matter, because a malformed tag is **silently ignored** by most libraries:

| Rule | Correct | Wrong |
| --- | --- | --- |
| Use a raw string (backquotes) | `` `json:"id"` `` | `"json:\"id\""` works, but nobody does it |
| No space after the colon | `json:"id"` | `json: "id"` |
| Value in double quotes | `json:"id"` | `json:id`, `json:'id'` |
| Pairs separated by a space | `json:"id" db:"id"` | `json:"id",db:"id"` |
| Key has no spaces or quotes | `json:"id"` | `"json":"id"` |

`go vet` (the `structtag` analyzer) catches most malformed tags and also reports duplicate JSON names. Run it.

### 4.2 Reading tags with reflect

`reflect.StructTag` has `Get(key)` and `Lookup(key)`. `Lookup` tells you whether the key exists at all, the same comma-ok idea as with maps.

```go
package main

import (
	"fmt"
	"reflect"
)

type User struct {
	ID    int    `json:"id" db:"user_id"`
	Name  string `json:"name,omitempty"`
	Email string `db:""`
	Note  string
}

func main() {
	t := reflect.TypeFor[User]() // Go 1.22+; older: reflect.TypeOf(User{})
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		db, ok := f.Tag.Lookup("db")
		fmt.Printf("%-5s json=%-16q db=%q present=%v\n",
			f.Name, f.Tag.Get("json"), db, ok)
	}
}
```

Output:

```text
ID    json="id"             db="user_id" present=true
Name  json="name,omitempty" db="" present=false
Email json=""               db="" present=true
Note  json=""               db="" present=false
```

`Get` returns `""` both for "missing" and "present but empty"; use `Lookup` when that difference matters.

### 4.3 JSON tags in depth

`encoding/json` is where most Go developers meet tags. Format: `json:"name,option1,option2"`.

| Tag | Effect when encoding (Marshal) | When decoding (Unmarshal) |
| --- | --- | --- |
| (no tag) | key is the field name, e.g. `"UserName"` | matches the key **case-insensitively** |
| `json:"user_name"` | key is `user_name` | matches `user_name` (also case-insensitively) |
| `json:"-"` | field is **never** encoded | field is never decoded |
| `json:"-,"` | key is literally `"-"` | matches key `"-"` |
| `json:",omitempty"` | keep default name, skip if **empty** | no effect |
| `json:"n,omitempty"` | rename and skip if empty | no effect |
| `json:",omitzero"` *(Go 1.24+)* | skip if the **zero value** (or `IsZero()` returns true) | no effect |
| `json:",string"` | number/bool is written as a JSON string: `"42"` | reads a quoted number/bool |
| unexported field | always ignored (tags do not help) | always ignored |

"**Empty**" for `omitempty` means: `false`, `0`, `""`, a nil pointer, a nil interface, and an array, slice or map of **length zero**. A **struct is never empty**, so `omitempty` has no effect on struct fields such as `time.Time`. That is exactly why `omitzero` was added in Go 1.24:

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	ID       int       `json:"id"`
	Title    string    `json:"title,omitempty"`
	Secret   string    `json:"-"`
	Count    int       `json:"count,string"`
	Tags     []string  `json:"tags,omitempty"`
	Start    time.Time `json:"start,omitempty"` // has NO effect on a struct
	End      time.Time `json:"end,omitzero"`    // Go 1.24+: omitted when zero
	Priority *int      `json:"priority,omitempty"`
	internal string    // unexported: ignored
}

func main() {
	e := Event{ID: 1, Secret: "s3cret", Count: 42, internal: "x"}
	out, _ := json.Marshal(e)
	fmt.Println(string(out))

	var back Event
	_ = json.Unmarshal([]byte(`{"ID":7,"TITLE":"Go","count":"5","Secret":"no"}`), &back)
	fmt.Println(back.ID, back.Title, back.Count, back.Secret == "")
}
```

Output:

```text
{"id":1,"count":"42","start":"0001-01-01T00:00:00Z"}
7 Go 5 true
```

Notice: `start` appeared even though it is zero (`omitempty` ignores structs), `end` was omitted (`omitzero`), and on decoding `"ID"` and `"TITLE"` matched case-insensitively.

**`omitempty` vs `omitzero`:**

| Value | `omitempty` omits? | `omitzero` omits? |
| --- | --- | --- |
| `0`, `""`, `false`, nil pointer | ✅ | ✅ |
| empty but non-nil slice `[]int{}` | ✅ (length 0) | ❌ (not the zero value) |
| nil slice | ✅ | ✅ |
| zero struct, e.g. `time.Time{}` | ❌ never | ✅ |
| type with `IsZero() bool` returning true | ❌ | ✅ |

Both can be combined: `json:"x,omitempty,omitzero"` omits if either rule matches.

**Embedded structs in JSON** are flattened: their fields appear at the top level, unless the embedded field has a JSON name tag.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Base struct {
	ID int `json:"id"`
}

type Flat struct {
	Base
	Name string `json:"name"`
}

type Nested struct {
	Base `json:"base"` // a tag stops the flattening
	Name string        `json:"name"`
}

func main() {
	a, _ := json.Marshal(Flat{Base{1}, "x"})
	b, _ := json.Marshal(Nested{Base{1}, "x"})
	fmt.Println(string(a))
	fmt.Println(string(b))
}
```

Output:

```text
{"id":1,"name":"x"}
{"base":{"id":1},"name":"x"}
```

> **Version note:** Go also ships an experimental new JSON package, `encoding/json/v2`, with stricter, faster behaviour and more options (for example case-sensitive matching by default). The `json:"..."` tag format stays compatible. Check the release notes of your Go version before depending on it; the rules in this section describe the stable `encoding/json`.

### 4.4 Other common tags

| Tag key | Used by | Example |
| --- | --- | --- |
| `json` | `encoding/json` | `json:"name,omitempty"` |
| `xml` | `encoding/xml` | `xml:"name,attr"`, `xml:",chardata"` |
| `yaml` | `gopkg.in/yaml.v3`, others | `yaml:"name,omitempty"` |
| `toml` | TOML libraries | `toml:"name"` |
| `db` | `sqlx`, `pgx` scanning | `db:"user_id"` |
| `gorm` | GORM | `gorm:"primaryKey;column:id"` |
| `validate` | `go-playground/validator` | `validate:"required,email"` |
| `env` | env config libraries | `env:"PORT" envDefault:"8080"` |
| `mapstructure` | `mapstructure`, Viper | `mapstructure:"port"` |

Each library defines its own value format (note GORM's `;`). Read its docs.

**Tags are part of the type.** Two struct types that differ only in tags are different types (but convertible, [section 1.10](#110-converting-between-struct-types)). Anonymous struct types with different tags are not identical.

---

## 5. Comparison and equality

**A struct type is comparable if all its field types are comparable.** Then `==` and `!=` compare the structs **field by field**, in order, skipping blank (`_`) fields. Comparable structs can be map keys.

| Field types | Struct comparable with `==`? |
| --- | --- |
| numbers, strings, bools, pointers, channels, arrays of comparable | ✅ |
| nested comparable structs | ✅ |
| interfaces (`any`, `error`) | ✅ compiles, but **may panic** at run time |
| any slice, map or function field | ❌ compile error |

```go
package main

import "fmt"

type Point struct{ X, Y int }

type Line struct {
	From, To Point // nested comparable structs
	Label    string
}

func main() {
	a := Line{Point{0, 0}, Point{1, 1}, "diag"}
	b := Line{Point{0, 0}, Point{1, 1}, "diag"}
	c := a
	c.To.Y = 2

	fmt.Println(a == b, a == c, a != c)

	// Comparable structs make good map keys.
	seen := map[Point]bool{{1, 2}: true}
	fmt.Println(seen[Point{1, 2}])

	// Compare against the zero value to ask "is it unset?"
	var p Point
	fmt.Println(p == Point{})
}
```

Output:

```text
true false true
true
true
```

> Note `p == Point{}` needs no parentheses in a plain expression, but inside an `if` condition you must write `if p == (Point{}) {` because `{` would otherwise start the `if` block.

**Not comparable: slice, map or func fields.**

```go
// compile error
package main

type Team struct {
	Name    string
	Members []string
}

func main() {
	a, b := Team{}, Team{}
	_ = a == b
	_ = map[Team]int{}
}
```

```text
invalid operation: a == b (struct containing []string cannot be compared)
invalid map key type Team
```

How to compare such structs:

```go
package main

import (
	"fmt"
	"reflect"
	"slices"
)

type Team struct {
	Name    string
	Members []string
}

// Equal is the explicit, fast, type-safe option. Prefer it.
func (t Team) Equal(o Team) bool {
	return t.Name == o.Name && slices.Equal(t.Members, o.Members)
}

func main() {
	a := Team{"red", []string{"ana", "bo"}}
	b := Team{"red", []string{"ana", "bo"}}

	fmt.Println(a.Equal(b))
	fmt.Println(reflect.DeepEqual(a, b)) // works on anything, but slower and has quirks

	// DeepEqual quirk: a nil slice and an empty slice are NOT deeply equal.
	c := Team{"x", nil}
	d := Team{"x", []string{}}
	fmt.Println(reflect.DeepEqual(c, d), c.Equal(d))
}
```

Output:

```text
true
true
false true
```

| Method | Pros | Cons |
| --- | --- | --- |
| `==` | fastest, built in | only for comparable types |
| Hand-written `Equal` method | explicit, fast, you choose the rules | you must update it when fields change |
| `reflect.DeepEqual` | works on any type | slow; nil vs empty differ; compares unexported fields; funcs never equal unless both nil |
| `github.com/google/go-cmp` | great diffs in tests | external, test-only use recommended |

**Interface fields can panic.** The compiler allows `==` because interfaces are comparable, but if both fields hold the **same** non-comparable dynamic type, comparing panics:

```go
package main

import "fmt"

type Box struct {
	Value any
}

func main() {
	fmt.Println(Box{1} == Box{1})        // fine
	fmt.Println(Box{1} == Box{"1"})      // fine: different dynamic types -> false
	fmt.Println(Box{[]int{1}} == Box{2}) // fine: types differ, no deep compare
	fmt.Println(Box{[]int{1}} == Box{[]int{1}})
}
```

Output:

```text
true
false
false
panic: runtime error: comparing uncomparable type []int
```

**Floats inside structs follow float rules.** A struct with a `NaN` field is not equal to itself; `+0.0` and `-0.0` fields are equal.

**Different named types cannot be compared**, even if their fields match, without a conversion:

```go
package main

import "fmt"

type Celsius struct{ V float64 }
type Fahrenheit struct{ V float64 }

func main() {
	c := Celsius{100}
	f := Fahrenheit{100}
	// fmt.Println(c == f)          // compile error: mismatched types
	fmt.Println(c == Celsius(f)) // convert first
}
```

Output:

```text
true
```

**Blank fields are ignored by `==`.** And a trick: to make a struct deliberately **non-comparable** (so nobody uses it as a map key or with `==`), add a zero-size field of a non-comparable type. It costs no memory:

```go
// compile error
package main

type Token struct {
	_     [0]func() // makes Token non-comparable, zero bytes
	value string
}

func main() {
	a, b := Token{value: "x"}, Token{value: "x"}
	_ = a == b
}
```

```text
invalid operation: a == b (struct containing [0]func() cannot be compared)
```

**Generic code** can require comparable structs with the `comparable` constraint:

```go
func IndexOf[T comparable](xs []T, x T) int { ... } // works with Point, not with Team
```

---

## Quick reference

```go
type Point struct{ X, Y int } // declare
var p Point                   // zero value {0 0}
p = Point{X: 1, Y: 2}         // named literal (preferred)
p = Point{1, 2}               // positional (all fields)
pp := &Point{X: 1}            // pointer to new struct
pp.X = 5                      // auto-dereference

anon := struct{ A int }{1} // anonymous struct

type Customer struct {
	Address        // embedded: fields/methods promoted
	Name    string `json:"name,omitempty"` // tag
}

p == Point{1, 2}        // comparable if all fields are
reflect.DeepEqual(a, b) // any types (slow)
unsafe.Sizeof(p)        // size in bytes
```

| Question | Answer |
| --- | --- |
| Zero value of a struct | every field set to its zero value |
| Assigning a struct | copies all fields (shallow) |
| Can a struct contain itself? | only through a pointer |
| Promoted field in a literal? | yes since Go 1.27 (not through an embedded pointer); before that, use the embedded type name |
| Ambiguous promoted names | compile error only when used |
| Embedding = inheritance? | no, composition plus forwarding |
| JSON ignores which fields? | unexported fields and `json:"-"` |
| `omitempty` on a struct field | no effect; use `omitzero` (Go 1.24+) |
| Comparable struct | all fields comparable |
| Struct with slice field `==` | compile error |
| Struct with `any` field `==` | compiles, may panic |

## Common mistakes

1. **Lower-case fields with JSON.** `type U struct{ name string }` marshals to `{}`. Export the field and add a tag.
2. **Malformed tags**, like `json: "name"` (space) or `json:name` (no quotes). The library silently ignores them. Run `go vet`.
3. **Modifying a copy.** `for _, u := range users { u.Active = true }` changes copies. Use `users[i].Active = true`.
4. **Expecting a copied struct to be independent** when it has slice or map fields. Deep-copy those fields.
5. **Positional literals for structs from other packages.** They break when fields are added. Use field names.
6. **Nil map field in a zero-value struct.** Provide a constructor or lazy init.
7. **Treating embedding like inheritance** and expecting overridden methods to be called from promoted methods.
8. **Embedding a mutex in an exported type**, which makes `Lock`/`Unlock` part of the public API.
9. **Copying structs that contain a `sync.Mutex`.** Use pointers; `go vet` warns.
10. **Expecting `omitempty` to hide a zero `time.Time`.** Use `omitzero` (Go 1.24+) or a `*time.Time`.
11. **`if p == Point{} {`** does not parse. Write `if p == (Point{}) {`.

## Edge cases and gotchas

**Struct fields of array type are copied entirely**, so a struct with a `[1 << 20]byte` field is a megabyte per copy. Use a slice or a pointer for big buffers.

**Field order is part of the type.** `struct{ A, B int }` and `struct{ B, A int }` are different types and cannot be converted into each other.

**Anonymous struct with the same fields but from another package**: if any field name is unexported, the types are never identical across packages, because unexported names are package-scoped.

**Promoted methods through pointers.** If you embed `T` and `T` has a pointer-receiver method, `Outer` values that are **not addressable** (e.g. map elements, function results) cannot call it. See topic 12.

**Embedded field named like a package type**: embedding `time.Time` creates a field named `Time`; embedding `*bytes.Buffer` creates a field named `Buffer`.

**Embedding a type whose method set includes `MarshalJSON`** (like `time.Time`) **promotes `MarshalJSON` too**, so the *whole* outer struct marshals as just the time! This is a well-known JSON surprise:

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Stamped struct {
	time.Time        // promotes MarshalJSON...
	Note      string // ...so Note is lost in the output
}

func main() {
	s := Stamped{time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), "hello"}
	out, _ := json.Marshal(s)
	fmt.Println(string(out))
}
```

Output:

```text
"2024-01-02T00:00:00Z"
```

Fix: use a named field `At time.Time` instead of embedding.

**Tags and conversion.** Since Go 1.8, conversion ignores tags, but **assignment** does not: types that differ only in tags are still different types.

**`==` on structs with padding** never looks at padding bytes; only fields are compared.

**`reflect.DeepEqual` on structs with function fields** returns false unless both funcs are nil.

**Zero-size final field adds padding** ([section 1.9](#19-memory-layout-alignment-and-padding)).

## Summary

- A struct groups named fields into one value. Declare with `type T struct { ... }`.
- Create values with named-field literals (preferred), positional literals (all fields), `var`, `&T{}` or `new(T)`. Missing fields get zero values.
- Structs are values: assignment and calls copy all fields, but slice/map/pointer fields still share data.
- Capitalized fields are exported; lower-case fields are hidden from other packages and from `encoding/json`.
- Anonymous structs are perfect for one-off data, tests and JSON shapes.
- Embedding promotes fields and methods. It is composition, not inheritance: no subtype polymorphism and no virtual dispatch.
- Tags are `key:"value"` metadata read with reflection. Know the JSON options: rename, `-`, `omitempty`, `omitzero` *(Go 1.24+)*, `string`.
- Structs are comparable with `==` when all fields are comparable. Use an `Equal` method, `slices.Equal` or `reflect.DeepEqual` otherwise. `any` fields can panic on `==`.

## Practice questions

1. What does `fmt.Printf("%+v\n", User{Name: "Ana"})` print if `User` has fields `ID int; Name string; Tags []string`?
2. Reorder the fields of `struct{ a bool; b int64; c bool; d int32 }` to make it as small as possible. What sizes do you get before and after?
3. Why does `json.Marshal` produce `{}` for `struct{ name string }`? Fix it so the key is `"name"`.
4. Write an anonymous struct slice for a table-driven test of a `Max(a, b int) int` function.
5. Given `type A struct{ X int }`, `type B struct{ X int }`, `type C struct{ A; B }`, does `var c C` compile? Does `c.X = 1`? How do you set `A`'s `X`?
6. Explain why `Dog.Speak()` (promoted from `Animal`) does not call `Dog.Sound()`. How would you design this with interfaces?
7. You want an `UpdatedAt time.Time` field to be left out of JSON when unset. Give two solutions.
8. Which of these struct types can be map keys: `{ID int; Name string}`, `{IDs []int}`, `{Data any}`, `{F func()}`, `{P *int}`?
9. Write a `Clone()` method for `type Team struct{ Name string; Members []string; Scores map[string]int }` that returns a deep copy.
10. What happens when comparing `Box{Value: map[string]int{}} == Box{Value: map[string]int{}}`, where `Value` is `any`?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 10.pointers](../10.pointers/README.md) | [↑ 01.basics](../README.md) | [12.methods →](../12.methods/README.md)
