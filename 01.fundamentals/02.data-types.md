# Go Data Types

## Introduction

Data types define the kind of values a variable can hold and how much memory is required to store them. In Go, data types are explicit and strongly enforced, which helps catch bugs early and makes code more predictable.

## Why This Topic Matters

Understanding Go data types is essential because every value, expression, and variable is typed. Knowing the categories, sizes, and rules for conversion allows you to write safe, efficient, and idiomatic Go code.

## Learning Objectives

After reading this chapter, you should be able to:

- Identify Go's built-in data type categories
- Explain the sizes and ranges of integer, float, and complex types
- Understand `byte`, `rune`, and type aliases
- Use strings and booleans correctly
- Recognize composite and reference data types
- Explain zero values for each type
- Know when to use explicit conversions and when to use type inference

## Categories of Go Data Types

Go types are organized into four broad categories:

1. Basic types
2. Composite types
3. Reference types
4. Interface type

### 1. Basic Types

Basic types are the primitive types built into the language.

- Numeric types
  - Integers: `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`
  - Floating point: `float32`, `float64`
  - Complex: `complex64`, `complex128`
- Boolean: `bool`
- String: `string`
- Aliases: `byte` (alias for `uint8`) and `rune` (alias for `int32`)

### 2. Composite Types

Composite types are built from other types.

- Arrays
- Slices
- Structs
- Maps
- Function types
- Channels

### 3. Reference Types

Reference types store pointers to underlying values.

- Pointers
- Slices
- Maps
- Functions
- Channels
- Interfaces

### 4. Interface Type

`interface{}` is the empty interface and can hold values of any type. Interfaces are a core part of Go’s polymorphism.

## Basic Type Details

### Boolean (`bool`)

- Only two values: `true` or `false`
- Default zero value: `false`
- Not interchangeable with numeric types

Example:

```go
var ready bool
ready = true
fmt.Println(ready) // true
```

### String (`string`)

- A string is a sequence of bytes, representing UTF-8 encoded text
- Immutable: once created, a string cannot be changed
- Zero value: empty string `""`
- Supports concatenation with `+` and length with `len`

Example:

```go
name := "Go Learner"
message := "Hello, " + name
fmt.Println(message)
fmt.Println(len(message))
```

#### Strings and Unicode

Go strings contain UTF-8 encoded bytes. One Unicode code point is called a `rune`.

```go
s := "Go 🚀"
for i, r := range s {
    fmt.Printf("index=%d rune=%c\n", i, r)
}
```

### Integer Types

Integers represent whole numbers. Go provides signed and unsigned integer types with explicit sizes.

| Type      | Size               | Range (approximate)                           | Notes                                 |
| --------- | ------------------ | --------------------------------------------- | ------------------------------------- |
| `int`     | platform-dependent | `-2^31..2^31-1` or `-2^63..2^63-1`            | Common default for integers           |
| `int8`    | 8-bit              | `-128..127`                                   |                                       |
| `int16`   | 16-bit             | `-32768..32767`                               |                                       |
| `int32`   | 32-bit             | `-2^31..2^31-1`                               | alias for `rune`                      |
| `int64`   | 64-bit             | `-2^63..2^63-1`                               |                                       |
| `uint`    | platform-dependent | `0..2^31-1` or `0..2^63-1`                    | unsigned version                      |
| `uint8`   | 8-bit              | `0..255`                                      | alias `byte`                          |
| `uint16`  | 16-bit             | `0..65535`                                    |                                       |
| `uint32`  | 32-bit             | `0..2^32-1`                                   |                                       |
| `uint64`  | 64-bit             | `0..2^64-1`                                   |                                       |
| `uintptr` | pointer-sized      | unsigned integer large enough to hold pointer | used for low-level pointer arithmetic |

Example:

```go
var a int16 = -100
var b uint8 = 255
c := 42 // inferred as int
fmt.Println(a, b, c)
```

#### `byte` and `rune`

- `byte` is an alias for `uint8` and is commonly used for raw binary data
- `rune` is an alias for `int32` and represents a Unicode code point

Example:

```go
var b byte = 'A'
var r rune = 'Ω'
fmt.Printf("%T %v\n", b, b)
fmt.Printf("%T %v\n", r, r)
```

### Floating-Point Types

Go supports two floating-point types:

| Type      | Size   | Precision           |
| --------- | ------ | ------------------- |
| `float32` | 32-bit | ~6-7 decimal digits |
| `float64` | 64-bit | ~15 decimal digits  |

Floating-point literals can be written in:

- decimal form: `3.14`
- exponential form: `1.2e3`, `3.4E-2`

Example:

```go
var x float32 = 3.14
var y float64 = 2.718281828459045
z := 1.5e2
fmt.Println(x, y, z)
```

### Complex Types

Complex numbers have a real and imaginary component.

| Type         | Size    | Notes                       |
| ------------ | ------- | --------------------------- |
| `complex64`  | 64-bit  | real and imag are `float32` |
| `complex128` | 128-bit | real and imag are `float64` |

Example:

```go
c1 := complex(2, 3)      // complex128 by default
c2 := complex(float32(1), float32(4)) // complex64 with explicit float32
fmt.Println(real(c1), imag(c1))
```

## Composite Types

Composite types are built from other types.

### Array

A fixed-size sequence of elements of the same type.

```go
var arr [3]int
arr[0] = 10
arr[1] = 20
arr[2] = 30
```

### Slice

A dynamically-sized view into an array.

```go
s := []int{1, 2, 3}
s = append(s, 4)
```

### Map

A key-value collection with fast lookup.

```go
m := map[string]int{"age": 30}
fmt.Println(m["age"])
```

### Struct

A composite type that groups fields.

```go
type Person struct {
    Name string
    Age  int
}

p := Person{Name: "Alice", Age: 30}
```

### Function Type

Functions are first-class values.

```go
var fn func(int, int) int
fn = func(a, b int) int { return a + b }
fmt.Println(fn(2, 3))
```

### Channel

A typed conduit for communication between goroutines.

```go
ch := make(chan int)
go func() { ch <- 1 }()
fmt.Println(<-ch)
```

## Reference Types and Pointers

Reference types hold pointers to underlying data.

- Pointers point to a memory location
- Slices, maps, functions, channels, and interfaces are built on references

Example pointer:

```go
x := 10
p := &x
fmt.Println(*p) // 10
*p = 20
fmt.Println(x)  // 20
```

## Interface Type

Interfaces describe behavior. The empty interface `interface{}` can hold any value.

```go
var any interface{}
any = 42
any = "hello"
```

## Type Conversion

Go does not convert between distinct types automatically. Use explicit conversion.

```go
var i int = 42
var f float64 = float64(i)
var u uint = uint(i)
```

## Untyped Constants and Default Types

Constants without explicit types are untyped and can be used in more contexts.

```go
const pi = 3.14159
const flag = true
```

The default type of an untyped constant is chosen by context:

- integer literal → `int`
- floating literal → `float64`
- rune literal → `rune`
- untyped string → `string`
- boolean literal → `bool`

## Zero Values

Every Go variable has a zero value when declared without explicit initialization.

- `int`, `float`, `complex` → `0`, `0.0`, `0+0i`
- `bool` → `false`
- `string` → `""`
- pointers, slices, maps, channels, interfaces, functions → `nil`

Example:

```go
var n int
var s string
var p *int
fmt.Println(n, s, p) // 0  <nil>
```

## Best Practices

- Choose the smallest integer type that fits the domain when size matters.
- Use `int` and `uint` for general-purpose integer arithmetic.
- Use `float64` unless `float32` is required by performance or external APIs.
- Prefer `byte` for raw bytes and `rune` for Unicode code points.
- Use explicit types when the meaning or precision matters.
- Avoid mixing signed and unsigned integers without conversion.
- Keep string values immutable and use slices or byte buffers for large mutable data.
- Prefer concrete composite types over `interface{}` when possible.

## Summary

Go data types are the building blocks of safe and efficient programs. This chapter covers all core built-in types, their sizes, zero values, and how they fit into Go’s type system. With this foundation, you can move on confidently to variables, control flow, and composite structures.
