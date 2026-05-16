# Methods in Go

## Introduction

Methods are functions with a receiver argument — they attach behavior to named types (commonly structs) and are the primary way to model behavior in Go. Methods together with interfaces provide polymorphism without classical inheritance.

This guide covers method declarations, receiver choices (pointer vs value), method sets, method values and expressions, methods on named types, interactions with interfaces and embedding, concurrency considerations, common patterns, and best practices.

## Learning objectives

- Declare methods with value and pointer receivers
- Understand method sets and how they affect interfaces
- Use method values and method expressions effectively
- Know what types can have methods
- Apply methods with embedding and composition
- Write thread-safe methods and avoid common concurrency pitfalls
- Follow idiomatic naming and receiver conventions

## Declaring methods

Syntax:

```go
func (r ReceiverType) MethodName(params) returns { /* ... */ }
func (r *ReceiverType) PointerMethod(params) returns { /* ... */ }
```

Example:

```go
type Point struct{ X, Y int }
func (p Point) Distance() float64 { return math.Hypot(float64(p.X), float64(p.Y)) }
func (p *Point) Move(dx, dy int) { p.X += dx; p.Y += dy }
```

Receiver may be a named type or pointer to a named type. Receiver name is a local variable (convention: short, lower-case, e.g., `p`, `s`, `c`).

## Pointer vs value receivers

Key rules:

- Use pointer receivers when the method modifies the receiver.
- Use pointer receivers to avoid copying large structs on each method call.
- Use value receivers when the method is read-only and the type is small and copyable.

Examples:

```go
func (v Value) ReadOnly() { /* works on copy */ }
func (v *Value) Mutate() { v.Field = 1 }
```

Method calls automatically take the address or dereference when needed:

```go
var p Point
p.Move(1,2)    // compiler automatically uses &p for pointer receiver
(&p).Move(1,2)  // explicit
```

## Method sets and interfaces

Method set rules (important for interface conformance):

- The method set of a type `T` (a non-pointer named type) includes all methods with receiver type `T`.
- The method set of type `*T` (pointer to named type) includes all methods with receiver `T` or `*T`.

Consequences:

- If a type has only pointer-receiver methods, only `*T` implements an interface requiring those methods.
- If a type has value-receiver methods only, both `T` and `*T` implement the interface.

Example:

```go
type Stringer interface { String() string }
func (t T) String() string { return "..." }
// both T and *T implement Stringer

func (t *T) Mutate() {}
// only *T has Mutate in its method set
```

Use compile-time assertions to ensure implementations:

```go
var _ io.Writer = (*MyWriter)(nil) // ensures *MyWriter implements io.Writer
```

## Methods on named types (not aliases)

You can define methods on any named type you declare in your package:

```go
type MyInt int
func (m MyInt) IsZero() bool { return m == 0 }
```

You cannot define methods on built-in types directly (unless you create a named type) or on types from other packages. Type aliases (`type T = SomeType`) do not allow new methods.

## Method values and method expressions

Method value: binds a method to a specific receiver value and returns a function of the remaining arguments.

```go
p := Point{1,2}
mv := p.Distance // mv is func() float64
fmt.Println(mv())
```

Method expression: yields a function that takes the receiver as the first argument.

```go
me := Point.Distance // me is func(Point) float64
fmt.Println(me(p))
```

Use method values when you want to pass a specific bound method as a callback; use method expressions when receiver should be supplied later.

## Promoted methods via embedding

Embedding a type promotes its methods to the embedding type.

```go
type Logger struct{ /* ... */ }
func (l *Logger) Debug(msg string) { /* ... */ }

type Server struct{ *Logger }
s := &Server{Logger: &Logger{}}
s.Debug("start") // promoted
```

If embedding causes name collisions, access the promoted method via the embedded type name.

## Exported vs unexported receivers and methods

- Receiver type name determines export: `type Point struct` (exported if capitalized).
- Method name export is controlled by its name (capitalized exported).
- Choose receiver names and method names to reflect package-level API.

## Common method patterns

1. Fluent builders (return receiver or pointer):

```go
func (b *Builder) SetName(n string) *Builder { b.name = n; return b }
```

2. Validation methods:

```go
func (c Config) Validate() error { /* check invariants */ }
```

3. Lifecycle methods (Start/Stop) with context and error returns.

4. Marshal/Unmarshal methods: implement interfaces like `json.Marshaler`, `encoding.TextMarshaler`, `sql.Scanner`.

## Concurrency considerations in methods

- Methods that mutate receiver state must synchronize access if called concurrently.

```go
type Counter struct{ mu sync.Mutex; n int }
func (c *Counter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }
func (c *Counter) Get() int { c.mu.Lock(); defer c.mu.Unlock(); return c.n }
```

- Avoid copying structs that contain a `sync.Mutex` or other non-copyable resources; use pointer receivers or keep mutex in non-copyable location.

## Methods and testing/benchmarks

- Prefer small, testable methods. Use table-driven tests for method behaviors.
- Benchmark hot methods using `testing.B` and profile when necessary.

## Reflection and method invocation

Use `reflect` to discover and invoke methods dynamically:

```go
v := reflect.ValueOf(obj)
m := v.MethodByName("Do")
if m.IsValid() { m.Call(nil) }
```

Reflection is slower and should be limited to glue code or frameworks.

## Error handling and method signatures

- Methods commonly return `(T, error)` when performing I/O, parsing, or operations that can fail.
- Keep method signatures small and focused; prefer explicit error returns over panics except for programmer errors.

## Best practices

- Choose receiver type (pointer vs value) consistently for a given type.
- Keep receiver names short and clear (`s`, `c`, `t`).
- Document exported methods and behaviors.
- Avoid methods that mutate global state unexpectedly.
- Use compile-time interface assertions to document intent.
- Keep methods small and single-responsibility; extract helper functions when appropriate.

## Advanced topics

- Methods on generic types (Go 1.18+): you can declare methods on named generic types.
- Method sets with embedding and promotion rules can get subtle; prefer explicit forwarding if clarity is needed.

## Examples

1. Read-only vs mutating receiver:

```go
type Buffer struct{ buf []byte }
func (b Buffer) Len() int { return len(b.buf) }
func (b *Buffer) Append(p []byte) { b.buf = append(b.buf, p...) }
```

2. Registering handlers using method values:

```go
type Handler struct{}
func (h *Handler) Serve(req *Request) { /* ... */ }

h := &Handler{}
server.HandleFunc("/", h.Serve) // method value binds h
```

## Summary

Methods are central to structuring behavior in Go. This guide covered method declaration, receiver choices, method sets and interfaces, method values/expressions, embedding and promotion, concurrency considerations, testing, reflection, patterns, and best practices. Use pointer receivers for mutation, be deliberate about method sets for interfaces, and keep APIs small and well-documented.

## References

- Spec: https://golang.org/ref/spec#Method_declarations
- Effective Go: https://golang.org/doc/effective_go.html#methods
