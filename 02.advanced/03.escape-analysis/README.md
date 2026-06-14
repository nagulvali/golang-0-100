# Escape Analysis

## Introduction

Escape analysis is the compiler's process for deciding whether a variable can be safely allocated on the stack or must be moved to the heap. In Go, this decision affects performance, allocation behavior, and garbage collector pressure. Escape analysis is a key optimization that keeps fast, short-lived values on the stack while allowing long-lived values to survive across function boundaries.

> For related memory concepts, see `02.advanced/02.memory-management/README.md` and `02.advanced/01.deep-pointers/README.md`.

## Why This Topic Matters

Escape analysis directly impacts Go application speed, latency, and memory efficiency. Knowing how and why values escape helps you write code that avoids unnecessary heap allocations, reduces GC overhead, and behaves predictably under concurrency. This is especially important in systems programming, server code, and any performance-sensitive Go application.

## Learning Objectives

After reading this chapter, you should be able to:

- Define escape analysis and explain its role in Go compilation
- Identify when values escape to the heap
- Understand stack allocation versus heap allocation decisions
- Use `go build -gcflags=-m` to inspect compiler escape diagnostics
- Reason about escaping closures, pointers, slices, maps, and interfaces
- Avoid patterns that force unnecessary heap allocations
- Use `runtime.KeepAlive`, `sync.Pool`, and other techniques correctly
- Understand the relationship between escape analysis and garbage collection

## What Is Escape Analysis?

Escape analysis tells the Go compiler whether a value "escapes" the current function scope. If a value does not escape, it can often be kept on the stack. If it does escape, it must be allocated on the heap so the value remains valid after the function returns.

The compiler uses escape analysis to preserve Go's memory safety while optimizing allocation location. The result is not a language-level contract, but a compile-time optimization that influences allocation behavior.

## Stack Allocation vs Heap Allocation

### Stack Allocation

Stack-allocated values are stored in a function's stack frame. They are fast to allocate and deallocate because stack frames are pushed and popped automatically.

```go
func add(a, b int) int {
    return a + b
}
```

Values that are only used within the function and do not escape are good candidates for stack allocation.

### Heap Allocation

Heap-allocated values live in shared memory managed by the garbage collector. Heap allocations are necessary when a value outlives the function that created it.

```go
func newInt() *int {
    x := 42
    return &x
}
```

Here, `x` cannot remain on the stack because the returned pointer may be used after `newInt` returns.

## Common Escape Scenarios

### Returning Pointers to Local Variables

Returning the address of a locally declared variable almost always forces heap allocation.

```go
func makeInt() *int {
    x := 10
    return &x
}
```

The local variable `x` escapes because it is referenced by the returned pointer.

### Closure Capture

Values captured by closures may escape if the closure outlives the enclosing function.

```go
func makeClosure() func() int {
    x := 5
    return func() int {
        return x
    }
}
```

Because the returned anonymous function can be called later, the captured variable `x` escapes.

### Storing Values in Heap-Allocated Data Structures

Putting a local variable into a heap-backed container usually causes the value to escape.

```go
func appendToSlice() []int {
    x := 1
    s := []int{x}
    return s
}
```

The slice's underlying array lives on the heap, so `x` escapes along with it.

### Passing Values to Functions That Store Them

If a function stores a passed value in a global or heap-allocated structure, the value escapes.

```go
var global []*int

func save(p *int) {
    global = append(global, p)
}
```

The pointer stored in `global` may live beyond the caller's stack frame.

### Goroutines

A value captured by a goroutine may escape if the goroutine can outlive the surrounding function.

```go
func start() {
    x := 10
    go func() {
        fmt.Println(x)
    }()
}
```

Because the anonymous function runs concurrently, `x` is likely to escape to the heap.

### Interfaces and Method Values

Assigning a value to an interface or taking a method value may cause the value to escape if the interface is retained.

```go
type Stringer interface { String() string }

func wrap(s string) Stringer {
    return strings.NewReader(s)
}
```

The concrete value stored in the interface may need to survive beyond the current stack frame.

## Escape Analysis Diagnostics

Go exposes escape analysis details through compiler diagnostics. Use `-gcflags=-m` to see what the compiler decides.

```sh
go build -gcflags='-m' ./...
```

Example diagnostic output:

```text
./example.go:10:6: can inline makeInt
./example.go:12:12: leaking param: p
./example.go:15:19: &x escapes to heap
```

The most common diagnostics are:

- `escapes to heap` — the value must be heap-allocated
- `leaking param` — a function parameter escapes through assignment or return
- `inlining` / `cannot inline` — related to compiler decisions that affect escape analysis

### Reading Diagnostics

A diagnostic like `&x escapes to heap` means the compiler determined that the address of `x` escapes the current function and cannot remain on the stack. Use this information to identify and refactor allocations.

## Practical Examples

### Example 1: Simple Escape

```go
func newInt() *int {
    x := 1
    return &x
}
```

This generates an escape diagnostic because `x` is returned by address.

### Example 2: No Escape

```go
func sum(a, b int) int {
    return a + b
}
```

This does not escape because both values are used only locally and the function returns a value, not a pointer.

### Example 3: Closure with Escape

```go
func makeCounter() func() int {
    i := 0
    return func() int {
        i++
        return i
    }
}
```

The variable `i` escapes because the returned closure keeps a reference to it.

### Example 4: Avoiding Escape with Value Return

```go
func makePoint(x, y int) Point {
    return Point{X: x, Y: y}
}
```

Returning a struct value may still avoid heap allocation because the caller can construct the value directly in its stack frame.

### Example 5: Heap Allocation from a Goroutine

```go
func spawn() {
    x := 7
    go func() {
        fmt.Println(x)
    }()
}
```

This forces `x` to escape because the goroutine may access it after `spawn` returns.

## Escape Analysis and Compiler Optimizations

### Inlining Effects

Function inlining can reduce heap allocations by allowing the compiler to analyze values in a larger context. Inlined functions expose more opportunities for stack allocation.

### Copy Elision for Large Values

The compiler may avoid copying aggregate values by allocating them directly in the caller's frame. This is similar to C++ copy elision and is sometimes called "stack promotion" in the Go compiler.

### Struct Field Escaping

A large struct field may escape if its address is taken or if it is stored in a heap-allocated object.

```go
type Large struct {
    data [1024]byte
}

func wrap() *Large {
    x := Large{}
    return &x
}
```

Here `x` will escape to the heap because its pointer is returned.

## Common Pitfalls and Misconceptions

### `new` Always Allocates on the Heap

This is false. `new(T)` may allocate on the stack if the compiler determines the returned pointer does not escape.

### Pointer Does Not Always Mean Heap

A pointer can refer to a stack-allocated value if the compiler keeps the pointee on the stack. The escape diagnostic tells the truth.

### Slices and Maps Are Already References

Passing a slice or map by value does not necessarily allocate the underlying data. The header is copied, but the backing array or map structure is still shared.

```go
func modify(s []int) {
    s[0] = 1
}
```

This does not allocate a new backing array unless append requires growth.

### `interface{}` Causes Escapes

Putting a value into an empty interface often causes a heap allocation for non-pointer values because the concrete value must be boxed.

```go
func wrap(v interface{}) {}
```

If `v` is a large non-pointer value, it may escape to the heap.

## Advanced Escape Patterns

### Function Values and Method Expressions

Function values and method expressions can force captures and escapes.

```go
func counter() func() int {
    i := 0
    return func() int {
        i++
        return i
    }
}
```

The variable `i` escapes because the closure holds it.

### Loop Variables in Goroutines

A classic bug is capturing loop variables in goroutines:

```go
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)
    }()
}
```

The loop variable `i` escapes and all goroutines may print the final value. Fix this by passing `i` as an argument:

```go
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

### Slicing from Large Arrays

A slice header points to an underlying array. If you keep the slice alive, the entire array remains reachable.

```go
arr := make([]byte, 1<<20)
small := arr[:10]
_ = small
```

Even though `small` is short, the whole million-byte array stays alive.

### `runtime.KeepAlive`

Use `runtime.KeepAlive` when the compiler might incorrectly optimize away an object used by cgo or finalizers.

```go
func callC(p *C.char) {
    runtime.KeepAlive(p)
}
```

`KeepAlive` prevents the object from being garbage collected before the function returns.

## Measuring Escape Behavior

### Compiler Diagnostics

The `-gcflags=-m` output is the most direct way to see escapes.

```sh
go test -gcflags='-m' ./...
```

### Benchmark and Profile

Heap profiles (`go test -bench . -cpuprofile cpu.out` / `go test -bench . -memprofile mem.out`) reveal whether your allocation patterns are causing GC pressure.

### `GODEBUG` Settings

Use `GODEBUG=gctrace=1` to print GC timing information and observe how often the collector runs.

## Best Practices

- Prefer value returns for small structs and simple types.
- Avoid returning pointers to locals unless necessary.
- Avoid capturing large values in closures that escape.
- Use function arguments instead of shared closures when possible.
- Reserve slice capacity when building slices in loops.
- Use `go build -gcflags='-m'` to inspect real escape behavior.
- Do not optimize prematurely; focus on readability first, then measure.
- Document when a function returns an escaping pointer.
- Be cautious with interfaces and `interface{}` boxes, especially with large values.
- Use `sync.Pool` for reuse, not as a general escape optimization.

## Exercises

1. Write a function that returns a pointer to a local integer, then inspect whether it escapes using `go test -gcflags='-m'`.
2. Create a closure that captures a local variable and explain why the captured variable escapes.
3. Implement a version of a function that appends values to a slice with reserved capacity, and compare the escape diagnostics with a version that does not reserve capacity.
4. Write a function that launches goroutines inside a loop. Fix the loop variable capture bug and verify the behavior.
5. Take a large struct and store it in an `interface{}`. Use `-gcflags=-m` to see how the escape changes.

## Related Topics

- `02.advanced/02.memory-management/README.md`
- `02.advanced/01.deep-pointers/README.md`
- `02.advanced/04.interfaces/README.md`
- `02.advanced/09.goroutines/README.md`
- `02.advanced/15.pipeline-patterns/README.md`
