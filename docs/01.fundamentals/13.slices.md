# Go Slices

## Introduction

Slices are Go's flexible, dynamic view into arrays. A slice describes a segment of an underlying array and consists of a pointer to the array, a length, and a capacity. Slices are used far more commonly than arrays in idiomatic Go because they allow variable-length collections with efficient memory usage.

## Why This Topic Matters

Slices are central to Go programming. They are used for collections, buffers, data processing pipelines, and are the basis for many standard library functions. Understanding slices—including their memory model, growth semantics, and common idioms—is critical to writing performant and correct Go programs.

## Learning Objectives

After this chapter you will be able to:

- Explain slice internals (pointer, length, capacity) and zero vs nil slices
- Create slices in different ways (`make`, slicing literals, from arrays)
- Use and control `len` and `cap`, and employ the full slice expression `a[i:j:k]`
- Append, copy, and grow slices safely and predictably
- Avoid common pitfalls (aliasing, memory leaks, unintended sharing)
- Implement common slice algorithms and patterns: insert, delete, filter, map, chunk, rotate, reverse
- Convert between strings, `[]byte`, `[]rune`, and slices
- Understand slices in concurrent code and best practices

## Slice Basics

### Slice type and zero value

A slice type is written `[]T` where `T` is the element type. The zero value of a slice is `nil`.

```go
var s []int
fmt.Println(s == nil) // true
fmt.Println(len(s), cap(s)) // 0 0
```

An empty, non-nil slice differs from a nil slice:

```go
s := []int{}
fmt.Println(s == nil) // false
fmt.Println(len(s), cap(s)) // 0 0
```

### Slice header (conceptual)

Internally a slice is a header with:
- pointer to underlying array
- length (len)
- capacity (cap)

len <= cap always. `cap` is the number of elements in the underlying array starting from the slice's first element.

## Creating Slices

### From a slice literal

```go
s := []int{1, 2, 3}
```

### From an array or another slice (slicing expression)

```go
arr := [5]int{10, 20, 30, 40, 50}
s := arr[1:4] // elements 20,30,40
```

### Using `make`

```go
s := make([]int, 5)      // len=5, cap=5
s2 := make([]int, 0, 10) // len=0, cap=10 (preallocate)
```

Preallocating capacity is important when you know how many elements you'll append to avoid repeated reallocations.

### From `nil` or empty

```go
var s []int            // nil slice
s = []int{}            // non-nil, empty slice
```

## Length, Capacity, and Full Slice Expression

`len(s)` returns the number of elements; `cap(s)` returns the capacity.

The full slice expression `a[i:j:k]` sets the resulting slice's capacity to `k-i`.

```go
a := []int{1,2,3,4,5}
b := a[1:3]    // len=2, cap=4 (from index 1 to end)
c := a[1:3:3]  // len=2, cap=2 (capacity limited)
```

Limiting capacity is useful to avoid accidental sharing of the rest of the underlying array when slicing.

## Appending and Growth

`append` adds elements and may grow the underlying array.

```go
s := []int{1,2}
s = append(s, 3, 4)
```

If `append` causes the capacity to be exceeded, Go allocates a new, larger array and copies the data. The growth strategy is implementation-dependent but typically doubles capacity for large slices.

Be aware that after an `append` that grows, previously existing slices that referenced the same underlying array will not see appended elements on the new array.

## Copying Slices

Use `copy(dst, src)` to copy elements. `dst` and `src` can be slices backed by arrays.

```go
src := []int{1,2,3}
dst := make([]int, len(src))
copy(dst, src)
```

`copy` returns the number of elements copied (min of lengths).

### Clone a slice

```go
clone := append([]int(nil), s...)
// or
clone := make([]int, len(s))
copy(clone, s)
```

Cloning is important to avoid aliasing when you need an independent copy.

## Aliasing and Underlying Array Sharing

Multiple slices can share the same underlying array. Mutating through one slice affects others that view the same elements.

```go
a := []int{1,2,3,4}
b := a[1:3] // views 2,3
b[0] = 20
fmt.Println(a) // [1 20 3 4]
```

To prevent sharing, copy into a new slice.

## Common Slice Operations and Patterns

### Append idioms

Preallocate capacity if you know size:

```go
res := make([]T, 0, n)
for _, v := range items {
    res = append(res, transform(v))
}
```

### Remove element by index (order preserved)

```go
func removeAt(s []int, i int) []int {
    return append(s[:i], s[i+1:]...)
}
```

### Remove element by index (order not preserved, faster)

```go
func removeUnordered(s []int, i int) []int {
    s[i] = s[len(s)-1]
    return s[:len(s)-1]
}
```

### Insert at index

```go
func insertAt(s []int, i int, v int) []int {
    s = append(s, 0)           // extend by one
    copy(s[i+1:], s[i:])       // shift right
    s[i] = v
    return s
}
```

### Filter (retain predicate)

```go
func filter(s []int, keep func(int) bool) []int {
    out := s[:0] // reuse underlying array
    for _, v := range s {
        if keep(v) {
            out = append(out, v)
        }
    }
    return out
}
```

Note: using `s[:0]` reuses memory and avoids allocations.

### Map/Transform

```go
func mapInts(s []int, f func(int) int) []int {
    out := make([]int, 0, len(s))
    for _, v := range s {
        out = append(out, f(v))
    }
    return out
}
```

### Chunking

```go
func chunk(s []T, size int) [][]T {
    var out [][]T
    for i := 0; i < len(s); i += size {
        end := i + size
        if end > len(s) {
            end = len(s)
        }
        out = append(out, s[i:end])
    }
    return out
}
```

### Reverse in place

```go
for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
    s[i], s[j] = s[j], s[i]
}
```

### Deduplicate (sorted)

```go
func dedupeSorted(s []int) []int {
    if len(s) == 0 { return s }
    out := s[:1]
    for _, v := range s[1:] {
        if v != out[len(out)-1] {
            out = append(out, v)
        }
    }
    return out
}
```

## Memory and Performance Considerations

- Slices are small descriptors (3 machine words). Copying a slice value copies the descriptor, not the underlying array.
- Large underlying arrays can keep memory alive via slice referencing; copy data out if you need to release memory.
- To shrink and avoid keeping large capacity, copy to a new slice: `s2 := append([]T(nil), s...)` or `s2 := make([]T, len(s)); copy(s2, s)`.
- Preallocate capacity with `make` when size is known to avoid repeated reallocation.
- Reusing `s[:0]` for filters avoids allocations but retains capacity.

### Example: avoid memory leak

```go
// BAD: retains large array memory even after trimming
big := make([]byte, 1<<20)
small := big[:10]

// GOOD: copy to release backing array
tmp := make([]byte, len(small))
copy(tmp, small)
small = tmp
```

## Concurrency and Slices

- Slices themselves (the header) are not synchronized; concurrent access to the same slice header must be synchronized.
- Multiple goroutines can read the same underlying array concurrently if it is immutable.
- Be careful with range loop variable capture in goroutines:

```go
for i, v := range s {
    go func(idx int, val int) { fmt.Println(idx, val) }(i, v)
}
```

Pass iteration variables into the goroutine to avoid capturing the loop variables incorrectly.

## Slices and JSON/Marshalling

- Nil slices marshal to `null` by default; empty slices marshal to `[]`.
- Use `[]T{}` if you want `[]` instead of `null` when marshalling JSON.

## Strings, `[]byte`, and `[]rune`

- Convert string to `[]byte` for raw bytes: `b := []byte(s)`.
- Convert string to `[]rune` for Unicode code points: `r := []rune(s)`.
- Converting `[]byte` to string creates a copy.

```go
s := "Go 🌍"
b := []byte(s)
r := []rune(s)
```

Be mindful of indexing strings by byte vs rune: `s[i]` returns a byte.

## Slice Equality and Comparisons

- Slices cannot be compared with `==` except to `nil`.
- To compare contents, use `reflect.DeepEqual` or compare lengths and elements manually.

## Advanced Topics

### `unsafe` and `reflect.SliceHeader`

The `unsafe` package can inspect slice internals but is non-portable and should be avoided when possible.

### Multi-dimensional slices

Slices of slices `[][]T` allow ragged (non-rectangular) 2D data.

```go
grid := make([][]int, rows)
for i := range grid {
    grid[i] = make([]int, cols)
}
```

### Slices in APIs

Prefer `[]T` in function parameters and document whether the function mutates the slice or retains a reference to its backing array.

```go
func Process(items []int) []int { /* may modify items */ }
```

If a function needs to retain data beyond the caller's scope, make a copy.

## Common Pitfalls and Gotchas

- Mutating shared backing arrays unintentionally (aliasing)
- Holding references to large arrays via small slices
- Relying on `cap` values across different slice views
- Mistakenly assuming `append` modifies all aliases after growth
- Using range loop variables in goroutines without passing them

## Best Practices

- Use slices for almost all variable-length collections.
- Prefer `append([]T(nil), s...)` to clone when you need an independent copy.
- Preallocate with `make` when sizes are known or when performance matters.
- Document whether a function mutates the passed slice or takes ownership.
- Use `s[:0]` to reuse memory for building results when safe.
- Use `copy` for explicit element copying and to break aliasing.
- Avoid `unsafe` unless you need to optimize beyond what safe code can provide.

## Summary

This chapter covers slices end-to-end: their internal model, creation patterns, `len`/`cap`, slicing semantics (including full slice expression), append/copy behavior, aliasing and memory considerations, common algorithms (insert/remove/filter/chunk/reverse), concurrency concerns, JSON marshalling differences, conversions with strings and byte/rune slices, and best practices. Mastery of slices is essential for writing idiomatic, efficient Go code.
