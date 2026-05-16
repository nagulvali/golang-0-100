# Go Pointers

## Introduction

Pointers are variables that store memory addresses. In Go, pointers let you refer to values indirectly, share data between functions, and avoid copying large data structures.

## Why This Topic Matters

Understanding pointers is important for efficient Go programming. Pointers underpin many core patterns, such as modifying values in functions, building linked data structures, and working with slices, maps, and structs.

## Learning Objectives

After reading this chapter, you should be able to:

- Explain what a pointer is and how Go represents it
- Create and initialize pointers using `&` and `new`
- Dereference pointers with `*`
- Use pointers with functions to mutate data
- Work with pointers to structs and arrays
- Understand pointer nil values and zero values
- Recognize pointer-related patterns and best practices

## What Is a Pointer?

A pointer is a variable whose value is the memory address of another variable.

```go
var x int = 42
var p *int = &x
```

Here, `p` is a pointer to an `int`, and `&x` returns the address of `x`.

## Pointer Syntax

- `&` is the address-of operator
- `*` is the dereference operator

```go
x := 10
p := &x
fmt.Println(p)  // memory address
fmt.Println(*p) // 10
```

Dereferencing a pointer gives the value stored at that memory address.

```go
*p = 20
fmt.Println(x) // 20
```

## Pointer Types

The pointer type is written as `*T`, where `T` is the base type.

```go
var pi *int
var ps *string
```

Pointers can point to:

- basic values (`*int`, `*bool`, `*string`)
- arrays (`*[3]int`)
- structs (`*Point`)
- functions and methods

## Zero Value and Nil Pointers

A pointer’s zero value is `nil`.

```go
var p *int
fmt.Println(p == nil) // true
```

A nil pointer is not safe to dereference.

```go
var p *int
// fmt.Println(*p) // runtime panic: invalid memory address or nil pointer dereference
```

## Creating Pointers

### Using the address-of operator

```go
x := 5
p := &x
```

### Using `new`

`new(T)` allocates zeroed storage for type `T` and returns `*T`.

```go
p := new(int)
fmt.Println(*p) // 0
*p = 7
fmt.Println(*p) // 7
```

Use `new` when you need a pointer to a zero-valued variable.

## Pointers and Functions

Passing a pointer to a function allows the function to modify the original value.

```go
func increment(x *int) {
    *x++
}

func main() {
    n := 1
    increment(&n)
    fmt.Println(n) // 2
}
```

Pointers are commonly used for:

- mutating a value in-place
- avoiding copies of large structs or arrays
- signaling optional values with `nil`

## Pointers to Structs

Struct pointers are common in Go.

```go
type Point struct {
    X, Y int
}

p := &Point{X: 1, Y: 2}
p.X = 10
fmt.Println(p.Y)
```

Go automatically dereferences struct pointers when accessing fields.

```go
p := &Point{X: 1}
p.X = 2 // equivalent to (*p).X = 2
```

## Pointers to Arrays and Sanges

You can take the address of an array.

```go
arr := [3]int{1, 2, 3}
p := &arr
t := p[1]
```

Pointers to slices are less common because slices already contain a descriptor with a pointer to the underlying array.

```go
s := []int{1, 2, 3}
ps := &s
```

Use pointer-to-slice when you need to replace the slice header itself in a function.

## Pointers and Interfaces

Interfaces describe behavior and hold a dynamic type and value. A pointer type can satisfy an interface if the methods are defined on the pointer receiver.

```go
type Stringer interface {
    String() string
}

type Person struct { Name string }

func (p *Person) String() string {
    return p.Name
}

func printString(s Stringer) {
    fmt.Println(s.String())
}

p := &Person{Name: "Go"}
printString(p)
```

## Pointer Comparison

Pointers can be compared for equality or inequality.

```go
if p1 == p2 {
    fmt.Println("same address")
}
```

Pointers of different base types cannot be compared.

## Pointer Arithmetic

Go does not support pointer arithmetic. Use slices and array indices instead.

## Patterns with Pointers

### Optional values

Pointers are often used to indicate optional values or missing data.

```go
type Config struct {
    Timeout *int
}
```

A nil pointer means the option was not provided.

### Mutating large data structures

Pass a pointer to avoid copying large structs.

```go
func updateProfile(u *User) {
    u.Active = true
}
```

### Factory functions

Return pointer values from constructors.

```go
func NewPoint(x, y int) *Point {
    return &Point{X: x, Y: y}
}
```

### Linked data structures

Pointers are essential for linked lists and trees.

```go
type Node struct {
    Value int
    Next  *Node
}
```

### C interoperability

Pointers are used with `unsafe.Pointer` and `cgo` to work with C APIs, but those are advanced use cases.

## Copying Values vs Sharing References

When you assign a value, Go copies it.

```go
x := 10
y := x
```

When you assign a pointer, the reference is copied, not the underlying value.

```go
p := &x
q := p
*q = 20
fmt.Println(x) // 20
```

## Zero Value and Lifetime

The zero value of a pointer is `nil`. The Go garbage collector keeps pointed-to values alive as long as they are reachable from pointers.

## Common Pointer Bugs

- nil pointer dereference
- unintended shadowing of pointer variables
- using pointers when value semantics are simpler
- holding references to large objects longer than needed

Example of accidental shadowing:

```go
func example() {
    x := 1
    if true {
        x := &x // compile error: cannot use x (type int) as type *int
    }
}
```

## Best Practices

- Prefer value semantics for small, copyable types
- Use pointers for large structs, optional values, or when mutation is required
- Avoid pointers to basic types unless representing an optional value or working with shared state
- Check for `nil` before dereferencing pointers
- Keep pointer lifetimes short and clear
- Use descriptive names to distinguish between values and pointers

## Summary

This chapter covers pointers in Go thoroughly: pointer syntax, creation, dereferencing, function use, structs and arrays, nil pointers, pointer patterns, and common pitfalls. With this knowledge, you can use pointers safely and effectively in idiomatic Go code.
