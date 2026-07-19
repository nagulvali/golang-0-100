# Go Arrays

## Introduction

Arrays are fixed-size, ordered collections of elements of the same type. In Go, arrays are value types, which means assigning or passing an array copies the entire array value. Arrays provide the foundation for slices and many collection patterns.

## Why This Topic Matters

Understanding arrays is important because they represent the simplest form of indexed storage in Go. Even though slices are more commonly used, arrays are essential for performance-sensitive code, understanding memory layout, and working with multi-dimensional structures.

## Learning Objectives

After reading this chapter, you should be able to:

- Declare arrays with explicit and inferred lengths
- Access, update, and iterate array elements
- Understand array value semantics and copy behavior
- Work with multi-dimensional arrays
- Convert arrays to slices and vice versa
- Use arrays in structs and functions
- Apply common array patterns and best practices

## Array Basics

### Declaration with length

An array type includes its element type and length.

```go
var numbers [5]int
```

This creates an array of five integers with zero values.

### Literal initialization

```go
var nums = [3]int{1, 2, 3}
```

You can omit the type when it can be inferred:

```go
nums := [3]int{1, 2, 3}
```

### Length inference

The compiler can infer the length from the literal.

```go
data := [...]string{"a", "b", "c"}
```

### Zero value

Arrays are initialized to zero values for their element type.

```go
var a [3]int
fmt.Println(a) // [0 0 0]
```

## Accessing and Modifying Elements

Use index notation to access and assign elements.

```go
arr := [3]int{10, 20, 30}
fmt.Println(arr[1])
arr[2] = 40
```

Go arrays are zero-indexed, and indexing outside the bounds causes a compile-time or runtime error.

## Array Length and Capabilities

Use `len` to get the number of elements.

```go
fmt.Println(len(arr)) // 3
```

Arrays do not have a separate capacity; `len` is the fixed number of elements.

## Iterating Arrays

### `for` loop

```go
for i := 0; i < len(arr); i++ {
    fmt.Println(i, arr[i])
}
```

### `range` loop

```go
for idx, val := range arr {
    fmt.Println(idx, val)
}
```

Use `_` when you only need the value or index.

## Array Copy Semantics

Arrays are value types. Assigning one array to another copies all elements.

```go
src := [3]int{1, 2, 3}
dst := src
src[0] = 100
fmt.Println(src, dst) // [100 2 3] [1 2 3]
```

This behavior differs from slices, which are reference-like.

## Multi-Dimensional Arrays

Go supports arrays of arrays.

```go
matrix := [2][3]int{
    {1, 2, 3},
    {4, 5, 6},
}

fmt.Println(matrix[1][2])
```

### Iterating multi-dimensional arrays

```go
for i := range matrix {
    for j := range matrix[i] {
        fmt.Println(i, j, matrix[i][j])
    }
}
```

## Arrays and Slices

Slices are built on arrays. You can create a slice from an array.

```go
arr := [5]int{10, 20, 30, 40, 50}
s := arr[1:4]
```

A slice header points to the array elements and includes length and capacity.

### Convert slice to array pointer

```go
a := [3]int{1, 2, 3}
ptr := &a
```

### Arrays in functions

Pass arrays to functions by value or by pointer.

```go
func scale(a *[3]int) {
    for i := range a {
        a[i] *= 2
    }
}

arr := [3]int{1, 2, 3}
scale(&arr)
```

Passing by pointer avoids copying large arrays.

## Array Types and Patterns

### Typed arrays

Different lengths create different types.

```go
var a [3]int
var b [4]int
// a and b are distinct types
```

### Arrays of custom types

```go
type Point struct { X, Y int }
var points [5]Point
```

### Arrays in structs

Arrays can be fields in structs.

```go
type Matrix struct {
    Values [3][3]int
}
```

### Fixed-size buffers

Arrays are useful as fixed-size buffers when memory layout matters.

```go
var buf [1024]byte
```

## Useful Array Actions and Methods

While arrays do not have methods, you can use helper functions and the standard library with slices converted from arrays.

### Sorting a copy of array data

```go
arr := [5]int{3, 1, 4, 5, 2}
s := arr[:]
sorted := make([]int, len(s))
copy(sorted, s)
sort.Ints(sorted)
```

### Copying array elements

Use `copy` with a slice conversion.

```go
var dst [5]int
copy(dst[:], arr[:])
```

### Searching arrays

```go
target := 4
for _, v := range arr {
    if v == target {
        fmt.Println("found")
        break
    }
}
```

### Filtering and transforming arrays

Use slice conversions and loops to filter or map values.

```go
var evens []int
for _, v := range arr {
    if v%2 == 0 {
        evens = append(evens, v)
    }
}
```

### Resetting an array

Assign the zero value to clear all elements.

```go
arr = [5]int{}
```

## Array Memory Layout

An array’s memory is contiguous. Elements are stored next to each other, which makes arrays efficient for indexed access and low-level programming.

## Comparison and Equality

Arrays are comparable if their element types are comparable.

```go
a := [3]int{1, 2, 3}
b := [3]int{1, 2, 3}
fmt.Println(a == b) // true
```

Arrays of different lengths or element types cannot be compared.

## Zero Values and Initialization Variants

### Partial literals

```go
arr := [5]int{1, 2}
```

Missing elements are zero-valued.

### Indexed literals

```go
arr := [5]int{2: 10, 4: 20}
```

Index-based initialization lets you skip elements.

## Patterns Using Arrays

### Sliding window over array data

```go
for i := 0; i+2 < len(arr); i++ {
    window := arr[i : i+3]
    fmt.Println(window)
}
```

### Fixed-size lookup table

Use arrays as lookup tables when the size is known.

```go
var hex = [16]byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f'}
```

### Two-dimensional grids

Arrays are useful for fixed-size matrices and grids.

```go
var grid [10][10]int
```

### Value semantics for safety

Arrays prevent unintended aliasing because copies are separate values.

## Best Practices

- Use arrays for fixed-size collections or when the exact length is part of the type.
- Prefer slices for resizable collections and most higher-level operations.
- Use pointer receivers or pointer parameters when working with large arrays to avoid copies.
- Use `[...]T{}` when length can be derived from the literal.
- Avoid mixing arrays of different lengths in generic code, as they are different types.
- Convert arrays to slices when using standard library utilities.
- Keep arrays small unless you intentionally need a fixed-size buffer.

## Summary

This chapter covers Go arrays thoroughly: declaration, initialization, value semantics, multi-dimensional arrays, interactions with slices, and useful array patterns. While slices are more common in everyday Go, arrays remain essential for fixed-size data, performance-sensitive code, and low-level data structures.
