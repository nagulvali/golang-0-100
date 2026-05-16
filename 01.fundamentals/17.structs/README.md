# Structs in Go

## Introduction

Structs are the primary way to group related fields into a single composite data type in Go. They model objects, records, messages, configuration, and more. Unlike classical OOP classes, Go uses composition (embedding) rather than inheritance; methods attach behavior to structs and interfaces describe polymorphic behavior.

This guide is a complete reference to struct usage, covering declarations, literals, field visibility, embedding, method receivers, interfaces, tags and reflection, JSON/database interaction, memory layout, concurrency patterns, common design patterns (constructors, functional options, builders), and best practices.

## Why this matters

Structs let you model real-world entities and data structures. Understanding how they behave (value vs pointer semantics, method sets, embedding) is crucial for writing correct, idiomatic, and performant Go code.

## Learning objectives

- Declare and initialize structs in all common forms
- Understand zero-value and pointer vs value semantics
- Write methods with pointer and value receivers and understand their method sets
- Use embedding to compose behavior and implement interfaces
- Use struct tags and reflection for encoding/decoding and metadata
- Apply constructor and option patterns for safe initialization
- Understand how structs interact with maps, slices, and concurrency
- Know memory and performance implications

## Basic declarations and literals

```go
type Point struct {
	X, Y int
}

// zero value
var p Point // X=0, Y=0

// composite literal
p2 := Point{X: 3, Y: 4}
p3 := Point{5, 6} // field order-based literal

// pointer to struct
pp := &Point{X: 1}

// anonymous struct
anon := struct{ Name string }{Name: "Alice"}
```

Field names that start with an uppercase letter are exported (visible outside the package). Lowercase fields are unexported.

## Zero values and initialization

- The zero value of a struct has each field set to its type's zero value.
- Use composite literals or constructor functions to ensure invariants.

```go
type Config struct { Port int }
func NewConfig() Config { return Config{Port: 8080} }
```

## Value vs pointer semantics

- Struct values are copied on assignment and when passed to functions (value semantics).
- Use pointers to avoid copying large structs or to allow mutations to be visible to callers.

```go
func Scale(p Point, factor int) { p.X *= factor }      // modifies local copy
func ScalePtr(p *Point, factor int) { p.X *= factor }   // modifies original
```

Common rule: use pointer receivers when the method modifies the receiver or when the struct is large enough to avoid copying.

## Methods and method receivers

Define methods to attach behavior:

```go
func (p Point) Len() int { return int(math.Hypot(float64(p.X), float64(p.Y))) }
func (p *Point) Move(dx, dy int) { p.X += dx; p.Y += dy }
```

Pointer receivers allow mutation and work on both pointer and value variables (method sets differ — see below).

### Method sets and interfaces

- A value of type `T` has methods with receiver type `T`.
- A value of type `*T` has methods with receiver `T` and `*T`.

Therefore, if you define methods with pointer receivers, only `*T` implements an interface requiring those methods; if you define methods with value receivers only, both `T` and `*T` implement the interface.

Example:

```go
type Stringer interface { String() string }
func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }
// both Point and *Point implement Stringer
```

Be deliberate about receiver choice to avoid surprises.

## Embedding and composition

Go favors composition via embedding instead of inheritance. Embedding a struct or interface field without a name promotes its methods and fields.

```go
type Person struct { Name string }
type Employee struct {
	Person    // embedded; fields and methods promoted
	ID int
}

e := Employee{Person: Person{Name: "Alice"}, ID: 123}
fmt.Println(e.Name) // accesses embedded Person.Name
```

Embedding creates a lexical relationship, not a subtype relationship. Method promotion simplifies composition.

Embedding with pointers:

```go
type Node struct { Value int; Next *Node }

type List struct { head *Node }
```

## Anonymous fields and field name collisions

When multiple embedded types expose the same field name, you must disambiguate with the embedded type name: `e.Person.Name`.

## Struct tags and reflection

Struct tags provide metadata (e.g., for `encoding/json`, `database/sql`, validation libraries).

```go
type User struct {
	ID   int    `json:"id" db:"user_id"`
	Name string `json:"name,omitempty"`
}
```

Use `reflect` to read tags:

```go
f, _ := reflect.TypeOf(User{}).FieldByName("ID")
fmt.Println(f.Tag.Get("json")) // "id"
```

Tags must be string literals and are package-specific conventions.

## JSON and encoding interaction

- `encoding/json` respects exported fields and `json` tags. `omitempty` omits zero values.
- To customize JSON behavior, implement `json.Marshaler` / `json.Unmarshaler` on the struct or field types.

Example custom marshal:

```go
func (u User) MarshalJSON() ([]byte, error) {
	type alias User
	return json.Marshal(struct{ alias; Href string }{alias: alias(u), Href: "/users/" + strconv.Itoa(u.ID)})
}
```

## Constructors and initialization patterns

1. Simple constructor:

```go
func NewUser(id int, name string) *User { return &User{ID: id, Name: name} }
```

2. Functional options pattern (flexible, extensible):

```go
type Option func(*Server)
func WithPort(p int) Option { return func(s *Server) { s.Port = p } }
func NewServer(opts ...Option) *Server {
	s := &Server{Port: 80}
	for _, o := range opts { o(s) }
	return s
}
```

3. Builder pattern (fluent):

```go
type Builder struct { v Value }
func (b *Builder) SetName(n string) *Builder { b.v.Name = n; return b }
func (b *Builder) Build() Value { return b.v }
```

## Equality and comparability

- Structs are comparable with `==` if all their fields are comparable.
- Slices, maps, and functions are not comparable (so structs containing them are not comparable).

Example:

```go
type K struct{ A int }
var a, b K
fmt.Println(a == b) // true
```

To compare contents of non-comparable fields, implement custom equality functions or use packages such as `cmp`.

## Structs as map keys

Only comparable structs can be used as map keys. Beware when using large structs as keys (costly copies) — prefer small, fixed-size keys (ints, strings) or hashes.

## Reflection and dynamic access

Reflection lets you read and write struct fields at runtime using `reflect.Value` and `reflect.Type`.

```go
v := reflect.ValueOf(&u).Elem()
f := v.FieldByName("Name")
if f.CanSet() { f.SetString("Bob") }
```

Reflection is powerful but slower and more error-prone; prefer static code when possible.

## Methods implementing interfaces

Attaching methods to structs allows them to implement interfaces:

```go
type Saver interface { Save() error }
func (m *Model) Save() error { /* persist */ }

var _ Saver = (*Model)(nil) // compile-time assertion
```

Use compile-time assertions to document expected interface implementations.

## Memory layout and performance

- Struct field order affects alignment and size. Place larger or frequently accessed fields first to minimize padding.
- Use `unsafe.Sizeof` to inspect sizes when optimizing.

Example ordering to reduce padding:

```go
type Packed struct { A int64; B int32; C int32 }
// better than: int32,int64,int32 (would add padding)
```

Avoid premature optimization; only tune layout when profiling shows a problem.

## Concurrency patterns with structs

- Structs themselves are not synchronized. Protect shared mutable fields with `sync.Mutex`/`RWMutex` or use atomic operations for numeric fields.

```go
type Counter struct{ mu sync.Mutex; n int }
func (c *Counter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }
```

- Embedding a `sync.Mutex` is common: `type SafeMap struct { sync.Mutex; m map[string]int }`.

Careful: copying a struct that contains a `sync.Mutex` is a bug; use pointers or avoid embedding mutexes in copyable structs.

## Copying and deep copy

- Assigning a struct copies its fields (shallow). For fields that are references (slices, maps, pointers), copy or deep-clone those if needed.

Shallow copy example:

```go
orig := Person{Name: "A", Tags: []string{"x"}}
copy := orig
copy.Tags[0] = "y" // mutates orig.Tags too
```

Deep copy requires explicit copying of referenced fields.

## Common design patterns

- DTO / Model structs for data transfer
- Option/Functional options for configurable construction
- Builder for complex, stepwise construction
- Embedding for composition and code reuse
- Small immutable structs for value semantics

## Best practices

- Prefer small structs when using them as values; use pointers for large structs or when mutation is intended.
- Keep exported fields documented and stable; use unexported fields with constructor functions to preserve invariants.
- Use `omitempty` and tagging for JSON when appropriate.
- Avoid embedding `sync.Mutex` in types that will be copied; prefer pointer receivers and pointer types when embedding locks.
- Use concrete types for fields and document ownership and mutability in comments.

## Examples

1. Configuration struct with defaults and functional options:

```go
type Server struct{ Addr string; Port int }
func NewServer(opts ...func(*Server)) *Server {
	s := &Server{Addr: "0.0.0.0", Port: 8080}
	for _, o := range opts { o(s) }
	return s
}
```

2. Model with JSON tags and custom marshal:

```go
type User struct { ID int `json:"id"`; Name string `json:"name"` }
```

3. Safe counter with embedded mutex:

```go
type Counter struct { mu sync.Mutex; n int }
func (c *Counter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }
```

## Summary

Structs provide the backbone for data modeling in Go. This guide covered declarations, literals, embedding, method receivers and method sets, tags and reflection, JSON/db integration, constructors and patterns (functional options, builders), concurrency, performance considerations, copying semantics, and best practices. Use composition and clear APIs to design maintainable Go types.

## References

- Spec: https://golang.org/ref/spec#Struct_types
- Effective Go: https://golang.org/doc/effective_go.html#composite_literals
- Go blog posts on methods and interfaces
