# Interface Internals in Go

## Introduction

Interfaces in Go are deceptively simple at the surface, but they have important internal structure. An interface value is not just a method list; at runtime it stores both the dynamic type and the dynamic value. Understanding this representation helps you reason about interface behavior, nils, empty interfaces, and performance.

This guide explains how interfaces are represented internally, how method dispatch works, what happens with nil pointers, and how interfaces interact with empty interfaces and reflection.

## Why this topic matters

Interface internals matter because they affect:

- how interface values are stored and compared
- how methods are dispatched dynamically
- how nil interface values behave
- how empty interfaces and type assertions work
- performance and memory overhead in abstraction-heavy code

A deeper understanding helps you avoid subtle bugs and write better abstractions.

## Learning objectives

By the end of this topic, you should be able to:

- explain what an interface value contains at runtime
- understand dynamic type and dynamic value
- reason about nil interfaces and typed nils
- understand method dispatch in Go
- explain how empty interfaces are represented
- use this knowledge to write safer Go code

## Prerequisites

Before learning interface internals, make sure you are comfortable with:

- interfaces in Go
- methods and structs
- pointers and value receivers
- empty interfaces and type assertions
- basic memory concepts

## Interface values at runtime

An interface value has two parts:

- a dynamic type
- a dynamic value

Conceptually:

```go
(type, value)
```

For example:

```go
var x any = "hello"
```

At runtime, the interface value knows that the concrete dynamic type is `string` and the dynamic value is the string contents.

## Dynamic type and dynamic value

The dynamic type is the concrete type stored inside the interface.

The dynamic value is the actual value of that concrete type.

```go
var v any = 42
fmt.Printf("%T %v\n", v, v)
```

This is why an interface can hold values of different concrete types over time.

## Interface representation

Internally, an interface value is represented as a pair of pointers or machine words. In many implementations, it stores:

- a pointer to the type descriptor
- a pointer to the data value

This representation allows Go to know both what the underlying concrete type is and what data it carries.

## Method dispatch

When you call a method on an interface value, Go uses the dynamic type to find the correct implementation.

```go
type Speaker interface {
	Speak() string
}

type Dog struct{}

func (d Dog) Speak() string { return "woof" }

var s Speaker = Dog{}
fmt.Println(s.Speak())
```

The call `s.Speak()` dispatches to the method implementation matching the dynamic type `Dog`.

## Interface and concrete type relationship

A type satisfies an interface if it implements all required methods. This is checked structurally, not nominally.

```go
type Greeter interface { Greet() }

type Person struct{}

func (p Person) Greet() {}
```

`Person` satisfies `Greeter` because it has a `Greet` method.

## Nil interface vs typed nil

This is one of the most important subtle topics in Go.

```go
var i interface{} = nil
fmt.Println(i == nil) // true
```

But:

```go
var p *int
var i interface{} = p
fmt.Println(i == nil) // false
```

Even though `p` is nil, the interface contains a typed nil pointer, so the interface is not nil.

This distinction matters because a non-nil interface can still contain a nil underlying pointer.

## Empty interface internals

An empty interface has no methods, so it can hold any concrete type. Its runtime representation is still the same: type plus value.

```go
var x any = 42
```

The interface stores the type `int` and the value `42`.

## Type assertions

A type assertion extracts the underlying concrete value from an interface.

```go
var x any = "hello"
value, ok := x.(string)
```

Under the hood, the runtime checks whether the dynamic type matches the requested type.

## Type switches

Type switches are a structured way to inspect interface values.

```go
func describe(v any) {
	switch v := v.(type) {
	case string:
		fmt.Println("string", v)
	case int:
		fmt.Println("int", v)
	default:
		fmt.Println("other")
	}
}
```

The compiler and runtime use the interface's dynamic type to determine which branch to take.

## Interface and pointers

Method sets differ for value and pointer receivers.

```go
type Counter interface{ Increment() }

type CounterValue struct{ n int }

func (c CounterValue) Increment() { c.n++ }
```

A value receiver method is available on both values and pointers. A pointer receiver method is available only on pointers.

This affects whether a concrete type satisfies an interface.

## Interface assignment semantics

Assigning a value to an interface value copies the value into the interface storage, but the dynamic type and dynamic value are stored in the interface representation.

```go
var s Speaker = Dog{}
```

The interface now holds the `Dog` type and the value of a `Dog` instance.

## Interfaces and boxing

The term “boxing” is often used in other languages for wrapping a value in an object. In Go, interfaces are not the same as object boxing, but they do introduce a runtime indirection and metadata. This is why interface-based code is slightly more expensive than direct concrete calls.

## Performance implications

Interfaces add a small cost because the runtime must perform a dynamic dispatch based on the stored type. This overhead is usually negligible compared to the benefits of abstraction, but it matters in very hot code.

The most relevant costs are:

- dynamic dispatch
- interface value storage
- type assertion checks
- boxing-like indirection

## Empty interface and reflection

An empty interface can hold any type. This is why reflection and dynamic serialization often work with `any` or `interface{}` values.

A value of type `any` has the same internal shape as any other interface value: dynamic type plus dynamic value.

## Common mistakes

### 1. Confusing nil interface with typed nil

```go
var p *MyType
var i any = p
fmt.Println(i == nil) // false
```

### 2. Assuming interface values are comparable in all cases

Interfaces are comparable only if the dynamic type and value are comparable.

### 3. Overusing empty interfaces

This can reduce clarity and make bugs harder to detect.

### 4. Forgetting method set rules

Pointer receiver methods do not satisfy an interface when used through a value unless the value is addressable and the method set includes them.

## Best practices

- keep interfaces small and specific
- prefer behavior-based interface design
- use type assertions and switches safely
- be careful with typed nil values
- use interfaces where abstraction helps, not everywhere

## Practical exercises

Try these exercises:

1. create an interface and demonstrate how a concrete type satisfies it
2. inspect a nil interface and a typed nil pointer inside an interface
3. write a type switch for values of type `any`
4. compare a direct call to an interface dispatch call
5. design a small interface-based service with dependency injection

## Recommended learning order

1. understand interface values as dynamic type + dynamic value
2. learn about method dispatch and method sets
3. study nil interfaces and typed nils
4. work with empty interfaces and type assertions
5. connect this knowledge to design patterns and real-world code

## Related topics

- interfaces
- empty interfaces
- reflection
- generics
- method sets
- runtime behavior

## Real-world relevance

Interface internals matter in:

- framework code
- serialization libraries
- dependency injection systems
- APIs and handlers
- generic utilities and abstractions

## Summary

Interfaces in Go are represented at runtime as a pair of dynamic type and dynamic value. This structure enables polymorphism, method dispatch, and flexible code. Understanding interface internals helps you reason about nil behavior, type assertions, empty interfaces, and performance. It is an important step toward becoming a stronger Go engineer.

The key ideas to remember are:

- interface values store dynamic type and dynamic value
- method dispatch uses the concrete dynamic type
- nil interfaces and typed nils are different
- empty interfaces are just interfaces with no methods
- interfaces introduce a small runtime cost but provide powerful abstraction

Mastering interface internals deepens your understanding of Go's runtime model and idiomatic design.
