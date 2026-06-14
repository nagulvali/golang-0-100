# Memory Management

## Introduction

This chapter explains how Go allocates, uses, and reclaims memory. It covers Go’s memory model, the difference between stack and heap allocation, the role of escape analysis, the behavior of `new` and `make`, and how the garbage collector works. You will also learn how to reason about memory usage, avoid hidden allocations, and measure memory behavior.

> For pointer fundamentals and low-level reference semantics, see `01.fundamentals/11.pointers/README.md`.

## Why This Topic Matters

Memory management is central to Go performance and correctness. Efficient memory usage reduces GC pressure, improves latency, and prevents runtime growth. Advanced Go developers need to understand when values are copied, when allocations happen, and how the runtime manages object lifetimes so they can write faster, more predictable programs.

## Learning Objectives

After studying this chapter, you should be able to:

- Describe Go’s memory model and how values are stored
- Differentiate stack allocation from heap allocation
- Explain escape analysis and why it matters
- Use `new`, `make`, and composite literals correctly
- Understand how Go’s garbage collector works
- Recognize common allocation patterns for slices, maps, channels, and structs
- Measure memory usage with `runtime` and pprof tools
- Avoid memory leaks and unnecessary retention
- Use `sync.Pool` and reuse buffers when appropriate

## Go’s Memory Model

Go programs use a unified memory model where values can reside on the stack or heap. The compiler and runtime collaborate to allocate memory efficiently while preserving Go’s safety guarantees.

- Stack memory is fast and per-goroutine.
- Heap memory is shared and managed by the garbage collector.
- All values are zero-initialized when allocated.

Go does not expose manual memory allocation or deallocation to the programmer; the runtime handles it.

## Allocation Basics

### Zero Values

Every Go variable is automatically initialized to its zero value.

```go
var n int       // 0
var s string    // ""
var p *int      // nil
var arr [3]int  // [0 0 0]
```

This eliminates the need for explicit memory initialization in most cases.

### `new` vs Composite Literals

`new(T)` allocates a zeroed value of type `T` and returns `*T`.

```go
p := new(int)
fmt.Println(*p) // 0
```

Composite literals are more idiomatic for most types and often avoid separate pointer allocation syntax.

```go
p := &int{10} // does not compile, use:
val := 10
p = &val
```

For structs:

```go
p := &Point{X: 1, Y: 2}
```

The compiler may optimize the allocation as needed.

### `make` for Built-in Reference Types

`make` creates and initializes slices, maps, and channels.

```go
s := make([]int, 0, 16)
m := make(map[string]int)
c := make(chan int, 4)
```

Use `make` only with slices, maps, and channels; use composite literals for arrays and structs.

## Stack vs Heap

Go distinguishes between stack and heap allocation, but the programmer does not directly choose one. The compiler decides based on whether a value can be safely kept on the stack.

### Stack Allocation

Local values that do not escape a function may stay on the stack.

```go
func add(a, b int) int {
    return a + b
}
```

The stack is bounded per goroutine and grows dynamically when needed.

### Heap Allocation

If a value must outlive its creating function or is referenced from another goroutine, it escapes to the heap.

```go
func newInt() *int {
    x := 10
    return &x
}
```

The compiler moves `x` to the heap because the returned pointer escapes.

### Escape Analysis

Escape analysis is the compiler pass that determines whether a variable can remain on the stack or must move to the heap.

Common escape scenarios include:

- returning a pointer to a local variable
- storing a value in a heap-allocated data structure
- capturing a local variable in a closure that outlives the function
- passing a value to a function that stores it in a global or heap-allocated object

Understanding escape analysis helps you avoid unintentional heap allocations.

## Garbage Collection

Go uses a concurrent, generational garbage collector that automatically reclaims unreachable heap objects. The collector is designed for low latency and to work well with concurrent programs.

### How Go GC Works

The garbage collector runs concurrently with the program. It performs the following high-level steps:

- Mark live objects reachable from root pointers
- Sweep dead objects and reclaim memory

Modern Go GC is mostly concurrent; it minimizes stop-the-world pauses by doing most work while goroutines run.

### GC Trigger and Tuning

Go triggers GC based on heap growth relative to live data. The environment variable `GOGC` and `debug.SetGCPercent` control the heap-growth target.

```go
import "runtime/debug"

func main() {
    debug.SetGCPercent(100)
}
```

A lower value increases GC frequency and reduces heap growth; a higher value reduces GC frequency but increases memory usage.

### GC and Allocation Rate

Allocation rate is the dominant factor for GC overhead. High allocation rates cause more frequent GC cycles and more work for the runtime. Reducing allocations often yields larger performance improvements than manual tuning.

## Memory Layout of Go Values

### Values and Addresses

Every Go value has a type and size. The compiler arranges values in stack frames or on the heap with proper alignment.

### Struct Layout

Struct fields are laid out with padding to satisfy alignment requirements. Smaller fields may be reordered by the compiler for efficient layout.

### Slices and Maps

Slices are descriptors containing a pointer to an underlying array, a length, and a capacity.

Maps are runtime objects that contain hash buckets, pointers, and metadata. Passing a map by value copies only the descriptor, not the underlying data.

## Common Allocation Patterns

### Slices

Appending to a slice may allocate a new array when capacity is exceeded.

```go
s := make([]int, 0, 2)
s = append(s, 1, 2, 3)
```

Reserve capacity when possible to reduce reallocations.

### Maps

Maps allocate internal buckets when created with `make`. A map literal may also allocate a map object.

```go
m := make(map[string]int, 16)
```

### Channels

Buffered channels allocate internal buffers. Unbuffered channels may still require runtime bookkeeping.

```go
c := make(chan int, 8)
```

### Structs and Large Values

Passing large structs by value copies the entire struct. Use pointers for large structs when you need shared access or want to avoid copying.

## Measuring Memory

### `runtime.ReadMemStats`

Use `runtime.ReadMemStats` to inspect heap allocation, GC statistics, and live object counts.

```go
var m runtime.MemStats
runtime.ReadMemStats(&m)
fmt.Printf("HeapAlloc = %d\n", m.HeapAlloc)
```

Key fields include:

- `Alloc`: bytes of allocated heap objects
- `TotalAlloc`: cumulative bytes allocated
- `Sys`: bytes obtained from the OS
- `HeapObjects`: number of allocated heap objects
- `NumGC`: number of completed GC cycles

### Profiling with pprof

The `net/http/pprof` package and `runtime/pprof` package let you profile memory.

```go
import _ "net/http/pprof"
```

Heap profiles reveal allocation hotspots and retained objects.

## Avoiding Memory Leaks

Go’s garbage collector prevents most memory leaks, but leaks can still happen through retained references.

### Common Leak Sources

- goroutines stuck waiting on blocked channels
- long-lived caches or maps holding objects indefinitely
- closures capturing large outer variables
- slices holding onto large underlying arrays

### Breaking Retention Chains

Release references when they are no longer needed.

```go
data = nil
```

For slices, use a new slice to drop the underlying array reference:

```go
a := make([]int, len(s))
copy(a, s)
s = a
```

### Goroutine Leaks

A goroutine that waits forever on a channel or selects without a timeout can keep objects alive. Always design cancellation paths with `context.Context` or done channels.

## Reuse and Pooling

`sync.Pool` provides a cache of temporary objects that can reduce allocations for frequently used buffers or structs.

```go
var pool = sync.Pool{
    New: func() interface{} { return new(bytes.Buffer) },
}

b := pool.Get().(*bytes.Buffer)
b.Reset()
// use b
pool.Put(b)
```

Use `sync.Pool` for short-lived objects that are safe to reuse and do not remain live across GC cycles.

## Low-Level Memory Tools

### `unsafe.Pointer`

`unsafe.Pointer` enables pointer conversions and manipulation of raw memory. Use it only when necessary and with great care.

```go
var x int
p := unsafe.Pointer(&x)
```

### `reflect.SliceHeader` and `reflect.StringHeader`

These headers expose the internal representation of slices and strings. Avoid them unless you are implementing low-level adapters.

## Best Practices

- Prefer idiomatic allocations with composite literals and `make`.
- Avoid excessive heap allocations by reusing buffers and reserving capacity.
- Use pointers when you need shared mutable state or to avoid copying large structs.
- Do not overuse `new`; composite literals are usually clearer.
- Keep functions small so escape analysis can keep values on the stack.
- Avoid capturing large values in closures that escape the function.
- Use `sync.Pool` only for objects that are expensive to allocate and can be safely reused.
- Release references when no longer needed to avoid retention.
- Measure memory usage before optimizing; guesswork is rarely correct.
- Use pprof and `runtime.MemStats` to identify real allocation hotspots.

## Examples

### Example 1: Using `make` for a slice with reserved capacity

```go
func buildSlice(n int) []int {
    s := make([]int, 0, n)
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    return s
}
```

### Example 2: Returning a pointer and escaping to heap

```go
func newInt() *int {
    x := 42
    return &x
}
```

### Example 3: Reading memory stats

```go
func printMem() {
    var stats runtime.MemStats
    runtime.ReadMemStats(&stats)
    fmt.Printf("Alloc = %d MiB\n", stats.Alloc/1024/1024)
}
```

### Example 4: Reusing buffers with `sync.Pool`

```go
var bufPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 0, 4096)
    },
}

func getBuffer() []byte {
    return bufPool.Get().([]byte)[:0]
}
```

## Exercises

1. Write a function that allocates a slice of `n` integers using `make` and returns the slice.
2. Create a function that returns a pointer to a local struct and explain why it escapes to the heap.
3. Use `runtime.ReadMemStats` to compare the heap allocation of two implementations: one that appends without reserved capacity and one that preallocates.
4. Implement a small `sync.Pool` for reusable `bytes.Buffer` values and demonstrate `Get`/`Put`.
5. Identify a memory retention bug in a long-lived slice or map, then fix it by releasing the reference.

## Related Topics

- `01.fundamentals/11.pointers/README.md`
- `02.advanced/01.deep-pointers/README.md`
- `02.advanced/03.escape-analysis/README.md`
- `02.advanced/15.pipeline-patterns/README.md`
- `02.advanced/29.race-conditions/README.md`
