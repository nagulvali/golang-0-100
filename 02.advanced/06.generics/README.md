# Generics in Go

## Introduction

Generics allow you to write functions and data structures that work with multiple types while keeping type safety. Before generics, Go developers often had to duplicate code or use interfaces and reflection. With generics, you can write reusable logic once and use it with many concrete types.

This guide takes you from the basics of type parameters to advanced usage patterns, including constraints, generic data structures, and practical real-world design.

## Why this topic matters

Generics are important because they help you:

- write reusable and type-safe code
- reduce duplication
- build flexible libraries and utilities
- create generic containers like stacks, queues, and maps
- express constraints clearly

They are widely used in modern Go codebases, especially in packages that need to work across many types.

## Learning objectives

By the end of this topic, you should be able to:

- understand what generics are and why Go added them
- write generic functions and types
- use type parameters and constraints effectively
- build generic data structures and utility functions
- apply generics in real-world code
- understand when generics are appropriate and when they are not

## Prerequisites

Before learning generics, make sure you are comfortable with:

- basic Go syntax
- functions and methods
- structs and interfaces
- slices, maps, and arrays
- basic error handling

## What are generics?

Generics let you write code that is parameterized over types.

A simple example:

```go
func PrintSlice[T any](values []T) {
	for _, v := range values {
		fmt.Println(v)
	}
}
```

Here, `T` is a type parameter. It stands for any type.

## Why Go needed generics

Before generics, Go developers often had to choose between:

- writing duplicate code for each type
- using `interface{}` and losing type safety
- relying on reflection, which is less clear and less efficient

Generics solve this by allowing reusable code with compile-time type checking.

## Syntax of generics

### Generic function

```go
func Identity[T any](value T) T {
	return value
}
```

This means:

- `T` is a type parameter
- `any` is the constraint, meaning any type is allowed

### Generic type

```go
type Box[T any] struct {
	Value T
}
```

You can create instances with different concrete types:

```go
b1 := Box[int]{Value: 10}
b2 := Box[string]{Value: "hello"}
```

## Type parameters

Type parameters appear inside square brackets after a function or type name.

```go
func Sum[T int | float64](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
```

This function works for integers and floats, but not for strings.

## Constraints

Constraints define what types are allowed.

### `any`

```go
func PrintValue[T any](v T) {
	fmt.Println(v)
}
```

`any` means no restriction.

### Union constraints

```go
func Add[T int | float64](a, b T) T {
	return a + b
}
```

This uses a union of types.

### Interfaces as constraints

```go
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

func Add[T Number](a, b T) T {
	return a + b
}
```

This is more expressive and reusable than writing a long union repeatedly.

## The `~` operator

The `~` operator means “any type whose underlying type is this type”.

```go
type MyInt int

var x MyInt = 5
```

A constraint like `~int` would allow `int` and `MyInt`.

## Generic functions in practice

```go
func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}
```

Example:

```go
fmt.Println(Max(3, 7))
fmt.Println(Max(3.2, 4.1))
```

## Generic types

You can also make entire structs generic.

```go
type Pair[T any] struct {
	First  T
	Second T
}

func main() {
	p := Pair[int]{First: 1, Second: 2}
	fmt.Println(p.First, p.Second)
}
```

Generic types are commonly used for:

- containers
- result wrappers
- caches
- repositories
- data structures

## Generic methods

Methods can also be generic.

```go
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}
```

## Generic data structures

### Stack

```go
type Stack[T any] struct {
	values []T
}

func (s *Stack[T]) Push(v T) {
	s.values = append(s.values, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.values) == 0 {
		var zero T
		return zero, false
	}
	idx := len(s.values) - 1
	v := s.values[idx]
	s.values = s.values[:idx]
	return v, true
}
```

### Queue

```go
type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, true
}
```

## Constraints and interfaces

A constraint may be an interface type.

```go
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}
```

This is a common pattern when you want a generic function to work on comparable, ordered values.

## Type inference

Go can often infer the type parameter from the arguments.

```go
fmt.Println(Identity(42))
fmt.Println(Identity("hello"))
```

You may also specify the type explicitly:

```go
Identity[int](42)
```

## When to use generics

Generics are a good fit when:

- the same logic applies to multiple concrete types
- you want compile-time safety
- you are building reusable data structures or algorithms
- you need to avoid copying code for similar types

## When not to use generics

Generics are not always the best solution.

Avoid them when:

- a simple function or concrete type is enough
- the logic depends heavily on specific behavior that is not shared by the types
- you only need a small amount of code duplication
- you can solve the problem clearly with interfaces and composition

## Generics vs interfaces

Generics and interfaces are related but different.

- interfaces express behavior
- generics express type flexibility

Example:

```go
type Speaker interface {
	Speak() string
}

func Greet[T Speaker](v T) {
	fmt.Println(v.Speak())
}
```

Here the generic function requires any type satisfying the `Speaker` interface.

## Generics and reflection

Generics are usually preferred over reflection because they provide better compile-time safety and performance.

Reflection is still useful when the type is truly unknown at compile time, but generics are the more idiomatic solution when the set of valid types can be expressed through constraints.

## Common mistakes

### 1. Overusing `any`

```go
func Do[T any](v T) {}
```

This is flexible, but sometimes too broad. A more specific constraint may be clearer.

### 2. Writing generic code that is too abstract

If the logic is only useful for one or two concrete types, a simple concrete function may be easier to read.

### 3. Ignoring constraints

If you use a type parameter without thinking about operations like `+`, `-`, or `<`, your code may fail to compile.

## Best practices

- start with a concrete version of the function before making it generic
- use the smallest useful constraint
- prefer constraints that reflect the actual operations you need
- keep generic code readable and straightforward
- document the purpose of the type parameter

## Practical exercises

Try these exercises:

1. Write a generic function that returns the maximum of two values.
2. Create a generic `Pair[T]` struct.
3. Implement a generic stack or queue.
4. Write a generic function that works with ordered values.
5. Compare a generic solution with a non-generic solution and explain the trade-offs.

## Recommended learning order

1. understand the basic syntax of type parameters
2. practice simple generic functions
3. learn constraints and union types
4. build generic data structures
5. study real-world uses in the standard library and libraries
6. compare generics with interfaces and reflection

## Related topics

- interfaces
- empty interfaces
- structs and methods
- slices and maps
- reflection
- standard library containers

## Real-world relevance

Generics are used in production code for:

- collections and containers
- algorithm libraries
- result and error wrappers
- configuration utilities
- API and database abstractions

They help teams write reusable code without sacrificing type safety.

## Summary

Generics are one of the most important features added to Go because they let you write flexible and reusable code while preserving strong typing. They are especially valuable when you need the same logic across many concrete types, but they should be used thoughtfully so your code remains clear and maintainable.

The key ideas to remember are:

- generics use type parameters
- constraints define what types are allowed
- generic code is reusable and type-safe
- interfaces and generics solve related but different problems

Mastering generics makes you much more effective at building reusable, production-quality Go software.
