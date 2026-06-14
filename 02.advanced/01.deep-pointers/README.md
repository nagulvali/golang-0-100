# Deep Pointers

## Introduction

This chapter expands the fundamentals of pointers and explores how Go handles memory references at a deeper level. It goes beyond simple `&` and `*` usage to explain pointer aliasing, pointer-to-pointer relationships, pointer semantics with interfaces, structs, slices, and the runtime behavior that determines whether pointers live on the stack or heap.

> For the basic pointer syntax and introductory examples, see `01.fundamentals/11.pointers/README.md`.

## Why This Topic Matters

Deep pointer understanding is essential for advanced Go programming, performance tuning, and safe concurrent design. Pointers affect how values are shared, how large objects are passed to functions, and how the Go compiler decides where values are allocated. Misunderstanding pointers can lead to subtle bugs, unnecessary allocations, and incorrect method semantics.

## Learning Objectives

After reading this chapter, you should be able to:

- Explain pointer types and the meaning of `*T` in Go
- Describe pointer aliasing and why shared references matter
- Use pointer-to-pointer types and understand when they are useful
- Distinguish pointers to arrays, slices, maps, and structs
- Reason about nil pointers and safe dereferencing
- Understand how escape analysis influences pointer allocation
- Recognize pointer semantics for method receivers and interfaces
- Use `unsafe.Pointer` carefully for low-level memory operations
- Apply best practices for pointer usage in idiomatic Go

## Pointer Recap

A pointer is a variable that stores the memory address of another value.

```go
var x int = 42
var p *int = &x
fmt.Println(p)  // address of x
fmt.Println(*p) // 42
```

The pointer type is written as `*T`, where `T` is the base type.

```go
var pi *int
var ps *string
```

The address-of operator `&` obtains a pointer, and the dereference operator `*` reads or writes the underlying value.

## Pointer Aliasing

Pointer aliasing occurs when two or more pointers reference the same underlying value:

```go
x := 10
p1 := &x
p2 := p1
*p2 = 20
fmt.Println(x) // 20
```

Because `p1` and `p2` alias the same data, modifying the value through one pointer is visible through the other. This is a core reason to use pointers when you want shared, mutable state.

### Aliasing with Struct Fields

```go
type Node struct {
    Value int
    Next  *Node
}

n1 := &Node{Value: 1}
n2 := &Node{Value: 2}
n1.Next = n2
```

A pointer field inside a struct is a natural way to build linked structures.

## Pointer-to-Pointer

Go lets you create pointers to pointers when you need to modify a pointer variable itself.

```go
x := 5
p := &x
pp := &p
fmt.Println(**pp) // 5
*pp = new(int)
**pp = 7
fmt.Println(x)    // 5
fmt.Println(*p)   // 7
```

Pointer-to-pointer values are less common than simple pointers, but they appear in code that needs to update a pointer reference passed into a function.

```go
func reset(p **int) {
    *p = new(int)
    **p = 42
}
```

## Pointer Semantics for Arrays, Slices, and Maps

### Arrays

Arrays are values in Go, so taking an array pointer avoids copying the full array.

```go
arr := [3]int{1, 2, 3}
ptr := &arr
ptr[1] = 20
fmt.Println(arr) // [1 20 3]
```

A pointer to an array still supports indexing directly.

### Slices

Slices are descriptors that already contain a pointer to an underlying array, length, and capacity. Because of this, slices are often passed by value without copying the underlying data.

```go
s := []int{1, 2, 3}
modify := func(x []int) {
    x[0] = 10
}
modify(s)
fmt.Println(s) // [10 2 3]
```

However, use `*[]T` when you want to modify the slice header itself (length, capacity, or the slice variable):

```go
func replace(s *[]int) {
    *s = append(*s, 4)
}
```

### Maps

Maps are reference-like values. A map variable already holds a pointer to a runtime map structure, so `map` values are inexpensive to pass by value.

```go
m := map[string]int{"a": 1}
modify := func(x map[string]int) {
    x["b"] = 2
}
modify(m)
fmt.Println(m) // map[a:1 b:2]
```

A pointer to a map is only needed when you want to replace the entire map object.

## Pointers and Structs

A pointer to a struct is one of the most common pointer uses in Go.

```go
type Point struct {
    X, Y int
}

p := &Point{X: 1, Y: 2}
p.X = 5
fmt.Println(p.Y)
```

The Go compiler automatically dereferences struct pointers when accessing fields. The expression `p.X` is sugar for `(*p).X`.

### Pointer Receivers vs Value Receivers

Methods declared on pointer receivers can mutate the original value.

```go
func (p *Point) Move(dx, dy int) {
    p.X += dx
    p.Y += dy
}
```

If the method is defined on a value receiver, it operates on a copy.

```go
func (p Point) CopyMove(dx, dy int) {
    p.X += dx
    p.Y += dy
}
```

Use pointer receivers when:

- the method mutates the receiver
- the receiver is large and should not be copied
- you want consistent method sets for the type

## Pointers and Interfaces

An interface value contains a dynamic type and a dynamic value. A pointer type can satisfy an interface if the methods are defined on the pointer receiver.

```go
type Stringer interface {
    String() string
}

type Person struct { Name string }

func (p *Person) String() string {
    return p.Name
}
}

var s Stringer = &Person{Name: "Go"}
fmt.Println(s.String())
```

If the method has a value receiver, both values and pointers satisfy the interface. If the method has a pointer receiver, only pointer values satisfy it.

## Nil Pointers and Safety

The zero value for any pointer is `nil`.

```go
var p *int
fmt.Println(p == nil) // true
```

Dereferencing a nil pointer causes a runtime panic.

```go
var p *int
// fmt.Println(*p) // panic: invalid memory address or nil pointer dereference
```

Use nil checks to guard dereference operations.

```go
if p != nil {
    fmt.Println(*p)
}
```

### Nil vs Empty Values

A nil slice, map, or function is different from an empty slice, map, or function. For pointers, `nil` means no referenced value exists.

## Pointer Comparison

Pointers may be compared for equality or inequality when they have the same base type.

```go
if p1 == p2 {
    fmt.Println("same address")
}
```

Comparing pointers of different types is a compile-time error. The only valid comparisons on pointers are `==` and `!=`.

### Zero Pointer Comparison

A nil pointer compares equal to `nil`.

```go
var p *int
if p == nil {
    fmt.Println("pointer is nil")
}
```

## Pointer Arithmetic

Go intentionally does not support pointer arithmetic. Use array or slice indexing and the built-in range form instead.

```go
arr := [3]int{1, 2, 3}
for i := range arr {
    fmt.Println(arr[i])
}
```

## Escape Analysis and Pointer Allocation

The Go compiler uses escape analysis to decide whether a value can stay on the stack or must be allocated on the heap. Pointers are central to those decisions.

### Stack vs Heap

If a pointer leaves a function scope or is stored in a global variable, the pointed-to value may escape to the heap.

```go
func newInt() *int {
    x := 10
    return &x
}
```

Even though `x` is declared locally, the compiler allocates it on the heap because `&x` escapes the function.

### `new` and Pointer Allocation

The built-in `new(T)` allocates zero-valued storage for type `T` and returns a pointer.

```go
p := new(int)
*p = 7
```

`new` is rarely needed in idiomatic Go because composite literals and address operators usually suffice.

## `unsafe.Pointer` and Low-Level Memory Access

`unsafe.Pointer` lets you convert between pointer types, but it bypasses type safety and should be used only when necessary.

```go
var x int = 0x01020304
p := unsafe.Pointer(&x)
pb := (*[4]byte)(p)
fmt.Println(pb[0])
```

Use `unsafe.Pointer` only when interacting with C APIs, memory-mapped data, or other low-level runtime interfaces.

## Pointers in Generic Code

Generics can accept pointer types as type parameters just like any other type.

```go
func resetValue[T any](p *T) {
    *p = *new(T)
}
```

Pointer constraints are also valid:

```go
type Pointer interface {
    ~*any
}
```

Generics do not change pointer semantics; they simply allow pointer types to be used in reusable functions and types.

## Examples

### Example 1: Swap Using Pointers

```go
func swap(a, b *int) {
    *a, *b = *b, *a
}

func main() {
    x, y := 1, 2
    swap(&x, &y)
    fmt.Println(x, y) // 2 1
}
```

### Example 2: Updating a Struct via a Pointer Receiver

```go
type Counter struct { Value int }

func (c *Counter) Increment() {
    c.Value++
}

func main() {
    c := &Counter{Value: 10}
    c.Increment()
    fmt.Println(c.Value) // 11
}
```

### Example 3: Replacing a Slice Header in a Function

```go
func prepend(slice *[]int, value int) {
    *slice = append([]int{value}, *slice...)
}

func main() {
    s := []int{2, 3}
    prepend(&s, 1)
    fmt.Println(s) // [1 2 3]
}
```

### Example 4: Pointer to Pointer for Reinitialization

```go
func reset(p **int) {
    *p = new(int)
    **p = 42
}

func main() {
    var p *int
    reset(&p)
    fmt.Println(*p) // 42
}
```

## Exercises

1. Write a function `swapValues(a, b *int)` that swaps two integers using pointers.
2. Create a `LinkedList` node type and append two nodes using pointer fields.
3. Implement a method `func (p *Point) Scale(factor int)` that scales a `Point` value and test it with a pointer receiver.
4. Write a function `safeDereference(p *int) int` that returns `0` if `p` is `nil`, otherwise returns `*p`.
5. Build a function `resetSlice(s *[]string)` that clears and reinitializes the slice inside the caller.

## Best Practices

- Prefer plain slices and maps over pointers to slices/maps unless you must replace the descriptor itself.
- Use pointer receivers for methods that mutate state or for types that are expensive to copy.
- Avoid unnecessary pointer-to-pointer usage except when you need to update a pointer reference.
- Check for `nil` before dereferencing pointers to prevent runtime panics.
- Favor composite literals and address operators over `new` when allocating values.
- Remember that passing a struct value copies it, while passing a pointer shares the original value.
- Keep pointer usage explicit and clear; avoid aliasing complexity unless needed.
- Use `unsafe.Pointer` only for low-level, performance-critical, or interop code.
- Document when a function expects a pointer and whether `nil` is allowed.

## Related Topics

- `01.fundamentals/11.pointers/README.md`
- `02.advanced/02.memory-management/README.md`
- `02.advanced/03.escape-analysis/README.md`
- `02.advanced/04.interfaces/README.md`
- `02.advanced/06.generics/README.md`
