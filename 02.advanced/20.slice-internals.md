# Slice Internals in Go

## Introduction

Slices are one of the most frequently used data structures in Go. They provide a dynamic view over an array and are convenient for working with sequences of elements. However, slices are more subtle than they first appear because they are backed by arrays and carry metadata such as length and capacity.

This guide explains how slices work internally, how they differ from arrays, what happens when they grow, and how to use them efficiently.

## Why this topic matters

Slices matter because they are used everywhere in Go:

- parsing data
- processing collections
- building APIs
- working with buffers and streams
- implementing algorithms

A solid understanding of slice internals helps prevent bugs and makes code more efficient.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a slice is
- explain the relationship between slices and arrays
- understand length and capacity
- know how append works internally
- reason about aliasing and shared backing arrays
- avoid common slice mistakes

## Prerequisites

Before learning slice internals, make sure you are comfortable with:

- arrays
- pointers
- memory basics
- loops and functions
- basic indexing

## What is a slice?

A slice is a dynamically sized view over an array. It has three pieces of metadata:

- pointer to the first element
- length
- capacity

```go
s := []int{1, 2, 3}
```

The slice points to an underlying array, but the array itself is not exposed directly.

## Slice vs array

An array has a fixed size.

```go
var a [3]int
```

A slice is flexible and can grow or shrink as needed.

```go
s := []int{1, 2, 3}
```

A slice is not a standalone array; it is a descriptor over some underlying array storage.

## Slice header

A slice is represented internally as a small structure containing:

- pointer to data
- length
- capacity

When you pass a slice to a function, you pass this header by value, not the entire backing array.

## Underlying array

A slice references a backing array. Multiple slices can share the same underlying array.

```go
arr := [5]int{1, 2, 3, 4, 5}
s1 := arr[1:4]
s2 := arr[1:3]
```

Here, `s1` and `s2` share part of the same array.

## Length and capacity

- length: number of elements accessible through the slice
- capacity: number of elements available from the start of the slice to the end of the backing array

```go
s := []int{1, 2, 3, 4}
fmt.Println(len(s))    // 4
fmt.Println(cap(s))    // 4
```

When you slice again, the capacity may shrink.

```go
s := []int{1, 2, 3, 4, 5}
t := s[1:4]
fmt.Println(len(t)) // 3
fmt.Println(cap(t)) // 4
```

## Slicing semantics

```go
s := []int{1, 2, 3, 4, 5}
t := s[1:4]
```

The new slice uses the same backing array starting at index 1, but the length is 3 and the capacity is 4.

## Append behavior

`append` adds elements to a slice. If there is enough capacity, it extends the existing backing array. If not, it allocates a new backing array and copies the elements.

```go
s := []int{1, 2, 3}
s = append(s, 4)
```

The append operation may:

- reuse the existing backing array
- allocate a new array and copy existing elements

## Capacity growth

When a slice grows beyond its capacity, Go often allocates a larger array. The growth strategy is not guaranteed by the language spec, but it usually grows geometrically.

Typical pattern:

- small slices may grow by doubling capacity
- larger slices may grow more gradually

## Aliasing and shared storage

Slices can alias each other.

```go
s := []int{1, 2, 3}
t := s[:2]
```

Modifying `t` affects `s` because they share the same backing array.

```go
t[0] = 100
fmt.Println(s[0]) // 100
```

This is important when passing slices to functions or making sub-slices.

## Passing slices to functions

When you pass a slice to a function, you pass a copy of the slice header, not the entire underlying array. This means:

- the function can modify elements through the slice
- changing the slice length or capacity inside the function does not affect the caller's slice header

Example:

```go
func modify(s []int) {
	s[0] = 99
}
```

The caller sees the change because the underlying array is shared.

## Zero value of a slice

The zero value of a slice is `nil`.

```go
var s []int
fmt.Println(s == nil) // true
```

A nil slice has length 0 and capacity 0.

## Nil slice vs empty slice

```go
var s []int         // nil slice
t := []int{}        // empty but non-nil slice
```

These behave differently in some contexts. An empty slice is often preferred when you want a non-nil value.

## Slice pitfalls

### 1. Modifying shared backing arrays unexpectedly

Sub-slices can unintentionally affect earlier or sibling slices.

### 2. Append causing unexpected reallocation

Appending to a slice can change the pointer to the backing array.

### 3. Indexing out of range

Slices have bounds. Accessing beyond `len(s)` panics.

### 4. Growing slices in a loop without preallocating

Repeated reallocation can hurt performance.

## Best practices

- preallocate capacity when you know the final size
- use `make([]T, 0, n)` when you expect many appends
- be aware of aliasing when slicing
- prefer `append` over manual resizing logic
- avoid keeping stale references to old backing arrays

## Performance and memory considerations

Slices are efficient, but repeated growth can cause copying and allocations. If you know the size ahead of time, allocate with capacity to reduce churn.

```go
s := make([]int, 0, 1000)
```

This is a common optimization in data processing code.

## Practical exercises

Try these exercises:

1. create a slice, take a sub-slice, and observe shared backing array behavior
2. append to a slice and see whether capacity changes
3. compare nil and empty slices
4. write a function that appends to a slice and explain whether the backing array changes
5. build a small program using preallocated capacity

## Recommended learning order

1. understand slices, arrays, and backing storage
2. learn length and capacity
3. study slicing and append behavior
4. understand aliasing and performance implications
5. use slices effectively in real programs

## Related topics

- arrays
- maps
- memory management
- escape analysis
- performance optimization

## Real-world relevance

Slices are used in nearly every Go program, from parsing inputs to processing HTTP requests and managing buffers.

## Summary

Slices are dynamic views over arrays with length and capacity metadata. Understanding their internals helps you use them correctly, avoid subtle bugs, and write more efficient code. The core ideas are that slices are descriptors over backing arrays, that append can reallocate, and that sub-slices may share storage with one another.

The key ideas to remember are:

- slices have pointer, length, and capacity
- they reference a backing array
- append may allocate a new array
- slicing creates views over shared storage
- capacity planning matters for performance

Mastering slice internals is essential for writing idiomatic and efficient Go code.
