# Interfaces in Go

## Introduction

Interfaces are one of the most powerful ideas in Go. They let you describe behavior instead of concrete implementation. In other words, an interface says: “any type that can do these things is acceptable.”

This guide is designed to take you from zero to pro-level understanding of Go interfaces. By the end, you should be able to read, write, and design interface-based code confidently in real-world applications.

## Why this topic matters

Interfaces are everywhere in Go:

- `fmt.Stringer`
- `error`
- `io.Reader` and `io.Writer`
- `http.Handler`
- `sort.Interface`

They help you write:

- flexible code
- decoupled systems
- testable applications
- reusable abstractions
- clean architecture-friendly designs

Without interfaces, Go code becomes tightly coupled and harder to extend.

## Learning objectives

By the end of this topic, you should be able to:

- understand what an interface is and why Go uses them
- define and use interfaces in idiomatic Go
- implement interfaces implicitly
- work with interface values, nils, assertions, and type switches
- design interfaces for clean APIs and dependency injection
- use interfaces in real-world patterns such as adapters, strategies, and handlers
- avoid common mistakes and understand performance implications

## Prerequisites

Before learning interfaces, make sure you are comfortable with:

- variables, functions, and packages
- structs and methods
- pointers and value semantics
- basic error handling
- basic package imports and standard library usage

## Complete roadmap

### 1. What is an interface?

An interface is a set of method signatures. A type implements an interface when it provides those methods.

```go
package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Person struct{}

func (p Person) Speak() string {
	return "Hello"
}

func main() {
	var s Speaker = Person{}
	fmt.Println(s.Speak())
}
```

Key idea: Go uses structural typing. There is no `implements` keyword.

### 2. How interfaces work

A type satisfies an interface if it has all the required methods.

```go
type Writer interface {
	Write([]byte) (int, error)
}
```

Any type with a `Write` method can satisfy `Writer`.

### 3. Interface basics with examples

```go
package main

import "fmt"

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14 * c.Radius
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

func main() {
	c := Circle{Radius: 5}
	r := Rectangle{Width: 3, Height: 4}

	printShapeInfo(c)
	printShapeInfo(r)
}
```

This is a classic example of polymorphism in Go.

## Interface syntax

You define an interface like this:

```go
type Name interface {
	Method1() ReturnType
	Method2(param Type) ReturnType
}
```

Example:

```go
type Greeter interface {
	Greet() string
}
```

### Empty interface

The empty interface has no methods:

```go
var x any = 42
var y interface{} = "hello"
```

`any` is an alias for `interface{}`.

The empty interface can hold any value, but using it carelessly reduces type safety.

## Implementing interfaces

A type implements an interface implicitly.

```go
type Animal interface {
	Speak() string
}

type Dog struct{}

func (d Dog) Speak() string {
	return "Woof"
}

var a Animal = Dog{}
fmt.Println(a.Speak())
```

There is no explicit declaration like `class Dog implements Animal`.

### Value receiver vs pointer receiver

```go
type Counter interface {
	Increment()
}

type IntCounter struct{ value int }

func (c IntCounter) Increment() {
	c.value++
}
```

In this example, the method uses a value receiver, so the receiver is copied. If you need mutation of the original value, use a pointer receiver:

```go
type Counter struct{ value int }

func (c *Counter) Increment() {
	c.value++
}
```

Important rule:

- value receiver methods are available on values and pointers
- pointer receiver methods are available only on pointers

## Interface values

An interface value has two parts:

1. the dynamic type
2. the dynamic value

```go
var s interface{} = "hello"
fmt.Printf("%T %v\n", s, s)
```

This is how Go stores interface values internally.

### Interface as a container

```go
type Printer interface {
	Print()
}

type FilePrinter struct{}

func (f FilePrinter) Print() {
	fmt.Println("printing to file")
}

func doPrint(p Printer) {
	p.Print()
}
```

The function accepts any concrete type that satisfies `Printer`.

## Nil interfaces and nil underlying values

A nil interface has no dynamic type and no dynamic value.

```go
var p Printer
fmt.Printf("%v\n", p == nil)
```

But this is different:

```go
type MyPrinter struct{}

func (m *MyPrinter) Print() {}

var mp *MyPrinter
var p Printer = mp
fmt.Println(p == nil) // false
```

Here the interface is not nil because it holds a typed nil pointer.

This is a common source of confusion.

## Type assertions

You can extract the underlying concrete value from an interface.

```go
var x any = "hello"

s, ok := x.(string)
fmt.Println(s, ok)
```

If the assertion fails, `ok` becomes `false`.

### Type switch

```go
func describe(x any) {
	switch v := x.(type) {
	case string:
		fmt.Println("string", v)
	case int:
		fmt.Println("int", v)
	default:
		fmt.Println("unknown type")
	}
}
```

Type switches are safer and more expressive than repeated assertions.

## Interfaces and methods

Interfaces are usually defined by behavior, not by data shape.

Example:

```go
type Stringer interface {
	String() string
}
```

Many standard library types implement this interface.

### Common standard library interfaces

- `fmt.Stringer`: has `String() string`
- `error`: has `Error() string`
- `io.Reader`: has `Read([]byte) (int, error)`
- `io.Writer`: has `Write([]byte) (int, error)`
- `http.Handler`: has `ServeHTTP(http.ResponseWriter, *http.Request)`

## Interface composition

Interfaces can embed other interfaces.

```go
type Reader interface {
	Read([]byte) (int, error)
}

type Writer interface {
	Write([]byte) (int, error)
}

type ReadWriter interface {
	Reader
	Writer
}
```

This creates a larger contract by combining smaller ones.

## Interfaces and structs

Structs are often the concrete types that satisfy interfaces.

```go
type Logger interface {
	Log(string)
}

type ConsoleLogger struct{}

func (ConsoleLogger) Log(msg string) {
	fmt.Println(msg)
}
```

Then you can inject the dependency anywhere:

```go
func Run(l Logger) {
	l.Log("starting")
}
```

## Dependency injection with interfaces

Interfaces are a core tool for dependency injection.

```go
type PaymentGateway interface {
	Charge(amount float64) error
}

type StripeGateway struct{}

func (StripeGateway) Charge(amount float64) error {
	fmt.Println("charged", amount)
	return nil
}

type CheckoutService struct {
	Gateway PaymentGateway
}

func (c CheckoutService) Pay(amount float64) error {
	return c.Gateway.Charge(amount)
}
```

This makes your code testable and flexible. You can swap in a fake gateway during tests.

## Interface design principles

Good interfaces are small and focused.

### Prefer small interfaces

```go
type Reader interface { Read([]byte) (int, error) }
```

Avoid large interfaces that force implementers to define too much.

### Accept interfaces, return concrete types

```go
func Process(r io.Reader) []byte {
	// read from the reader
	return nil
}
```

This makes your functions flexible and reusable.

### Keep interfaces based on behavior

Bad:

```go
type Animal interface {
	Walk()
	Run()
	Fly()
	Swim()
	Speak()
}
```

Better:

```go
type Speaker interface { Speak() }
```

Design interfaces around the behavior your code actually needs.

## Common patterns using interfaces

### Strategy pattern

```go
type Sorter interface {
	Sort([]int)
}

type QuickSort struct{}
func (QuickSort) Sort(data []int) { /* implementation */ }

type BubbleSort struct{}
func (BubbleSort) Sort(data []int) { /* implementation */ }

func RunSort(s Sorter, data []int) {
	s.Sort(data)
}
```

### Adapter pattern

```go
type LegacyPrinter interface {
	PrintLegacy()
}

type ModernPrinter interface {
	Print()
}

type Adapter struct{ legacy LegacyPrinter }

func (a Adapter) Print() {
	a.legacy.PrintLegacy()
}
```

### Handler pattern

```go
type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
```

This is the core idea behind Go web servers.

## Advanced interface topics

### Interface internals

An interface value is conceptually:

```go
(type, value)
```

At runtime, Go checks the dynamic type and dispatches the correct method.

### Performance considerations

Interfaces add a small amount of indirection and runtime dispatch. They are usually not a performance problem unless used heavily in tight loops.

Prefer:

- clear abstractions
- maintainable design
- readable code

Only optimize if profiling shows a bottleneck.

### Interface and generics

Interfaces are often used together with generics to constrain types.

```go
go func Sum[T int | float64](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
```

Interfaces and generics solve related but different problems.

## Common mistakes

### 1. Using an interface too early

Do not introduce interfaces until a real abstraction is needed.

### 2. Creating huge interfaces

Large interfaces are hard to implement and discourage reuse.

### 3. Confusing nil interface with typed nil

```go
var p *MyType
var i interface{} = p
fmt.Println(i == nil) // false
```

### 4. Forgetting method set rules

Pointer receiver methods are not available on values unless the value is addressable.

### 5. Overusing empty interfaces

`any` is useful, but overusing it hides type information and weakens correctness.

## Best practices

- define interfaces at the point of use, not too early
- keep interfaces small and specific
- accept interfaces where behavior matters
- use concrete types for implementation details
- use compile-time assertions when needed

```go
var _ io.Writer = (*bytes.Buffer)(nil)
```

This confirms that a concrete type satisfies an interface.

## Practice exercises

Try these to strengthen your understanding:

1. Create an interface for a shape and implement circle and rectangle types.
2. Write a function that accepts an interface and prints type-specific behavior.
3. Build a small payment service using a `PaymentGateway` interface.
4. Create a fake logger for testing a service that depends on an interface.
5. Design a custom `Sorter` interface and implement multiple sorting strategies.

## Recommended learning order

1. understand the basic syntax of interfaces
2. practice implementing interfaces with structs
3. learn about interface values and nil behavior
4. work with empty interfaces, assertions, and type switches
5. explore standard library interfaces such as `io.Reader` and `error`
6. apply interfaces in dependency injection and architecture
7. study how interfaces are used in real-world frameworks and packages

## Related topics

- structs and methods
- pointers and value semantics
- error handling
- generics
- reflection
- design patterns
- dependency injection
- packages and standard library interfaces

## Real-world relevance

Interfaces are used heavily in production systems:

- web frameworks
- database abstractions
- logging systems
- queue and messaging layers
- testing and mocking libraries
- CLI and service architecture

They allow you to swap implementations without changing business logic.

## Summary

Interfaces in Go are a way to express behavior through contracts. They make code more flexible, reusable, and testable. Once you understand how they work, you can build cleaner APIs, write better abstractions, and design more maintainable software.

The most important ideas to remember are:

- interfaces describe behavior
- implementation is implicit
- small interfaces are better
- interface values hold a dynamic type and value
- nil behavior can be surprising
- interfaces are central to idiomatic Go design

Mastering interfaces is a major step toward becoming a strong Go developer.
