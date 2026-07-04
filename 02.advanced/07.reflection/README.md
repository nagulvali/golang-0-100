# Reflection in Go

## Introduction

Reflection is the ability of a program to inspect and sometimes modify its own structure at runtime. In Go, reflection is powered by the `reflect` package. It allows you to examine types, values, fields, methods, and tags dynamically, even when the concrete type is not known at compile time.

This guide takes you from the basics of reflection to more advanced real-world usage, including how reflection works internally, how to inspect structs, how to work with tags, and how to judge when reflection is appropriate.

## Why this topic matters

Reflection is important because it enables:

- dynamic inspection of types and values
- generic frameworks and libraries
- serialization and deserialization systems
- dependency injection and configuration loaders
- code generation and metaprogramming-style workflows

It is especially valuable when you need to work with data whose structure is not known ahead of time.

## Learning objectives

By the end of this topic, you should be able to:

- understand what reflection is and why it exists
- use `reflect.TypeOf` and `reflect.ValueOf`
- inspect structs, fields, methods, and tags
- understand the difference between type and value reflection
- use reflection safely and intentionally
- avoid common pitfalls and recognize when reflection is overkill

## Prerequisites

Before learning reflection, make sure you are comfortable with:

- Go basics and syntax
- functions, structs, and methods
- pointers and interfaces
- packages and imports
- basic error handling

## What is reflection?

Reflection lets your program examine and manipulate objects based on their type and value at runtime.

In Go, reflection is commonly used in:

- JSON encoding/decoding
- database ORMs and query builders
- validation libraries
- test frameworks
- configuration loaders

## The `reflect` package

The main package for reflection is `reflect`.

```go
import "reflect"
```

Two foundational functions are:

- `reflect.TypeOf(value)`
- `reflect.ValueOf(value)`

## Inspecting types

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	var x int = 42
	t := reflect.TypeOf(x)
	fmt.Println(t) // int
	fmt.Println(t.Kind()) // int
}
```

### `Type` and `Kind`

A `reflect.Type` describes the static type of a value.

A `Kind` describes the underlying category of the type.

```go
var s string = "hello"
fmt.Println(reflect.TypeOf(s)) // string
fmt.Println(reflect.TypeOf(s).Kind()) // string
```

Common kinds include:

- `reflect.Int`
- `reflect.String`
- `reflect.Struct`
- `reflect.Slice`
- `reflect.Map`
- `reflect.Bool`

## Inspecting values

```go
v := reflect.ValueOf(42)
fmt.Println(v.Int())
```

You can inspect a value's kind and whether it is settable.

```go
fmt.Println(v.Kind())
fmt.Println(v.CanSet())
```

### Important note

Reflection works best when you understand the type you are inspecting. If you call methods that do not match the actual kind, your program may panic.

## Reflection with interfaces

Reflection is very useful when you work with `any` or `interface{}` values.

```go
func inspect(v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("type: %v, kind: %v\n", t, t.Kind())
}
```

This is often used in frameworks and utilities that accept flexible input.

## Reflection with structs

Structs are one of the most common usages of reflection.

```go
package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	u := User{Name: "Alice", Age: 30}
	t := reflect.TypeOf(u)

	fmt.Println("Type:", t)
	fmt.Println("NumField:", t.NumField())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Println(field.Name, field.Type, field.Tag)
	}
}
```

## Accessing struct fields

You can access fields dynamically.

```go
v := reflect.ValueOf(u)
for i := 0; i < v.NumField(); i++ {
	field := v.Field(i)
	fmt.Println(field.Interface())
}
```

### Setting values

You can set values only when the value is settable.

```go
u := User{Name: "Alice"}
v := reflect.ValueOf(&u).Elem()
field := v.FieldByName("Name")
if field.CanSet() {
	field.SetString("Bob")
}

fmt.Println(u.Name)
```

If the value is not settable, `CanSet()` will be false.

## Reflection and tags

Struct tags are often used with reflection.

```go
type User struct {
	Name string `json:"name" db:"user_name"`
}

func main() {
	u := User{}
	t := reflect.TypeOf(u)
	field, _ := t.FieldByName("Name")
	fmt.Println(field.Tag.Get("json"))
	fmt.Println(field.Tag.Get("db"))
}
```

This is commonly used by libraries for JSON, database mapping, validation, and serialization.

## Reflection and methods

You can inspect methods on a type.

```go
v := reflect.TypeOf(User{})
for i := 0; i < v.NumMethod(); i++ {
	m := v.Method(i)
	fmt.Println(m.Name)
}
```

Note that only exported methods are accessible through reflection on an addressable value from another package.

## `Value` methods

The `reflect.Value` type offers methods such as:

- `Kind()`
- `Type()`
- `Int()`
- `String()`
- `Bool()`
- `NumField()`
- `Field()`
- `NumMethod()`
- `Method()`
- `CanSet()`
- `Interface()`

Example:

```go
v := reflect.ValueOf("hello")
fmt.Println(v.String())
```

## Working with pointers

Reflection behaves differently for pointers.

```go
x := 42
v := reflect.ValueOf(&x)
fmt.Println(v.Kind()) // ptr
```

To inspect the pointed-to value, use `Elem()`.

```go
fmt.Println(v.Elem().Kind()) // int
fmt.Println(v.Elem().Int()) // 42
```

## Reflection and interfaces

When you pass a value through an interface, reflection can inspect the dynamic value underneath it.

```go
func printType(v any) {
	value := reflect.ValueOf(v)
	fmt.Println(value.Type())
}
```

This is a common pattern in generic utilities and serializers.

## `reflect.DeepEqual`

`reflect.DeepEqual` compares two values deeply.

```go
fmt.Println(reflect.DeepEqual([]int{1, 2}, []int{1, 2}))
```

It is useful for testing and generic comparison, though it should be used carefully.

## Reflection performance

Reflection is slower than direct typed code. It adds runtime overhead and is less obvious to readers.

That means:

- prefer normal code when possible
- use reflection only when required
- keep reflection-based code well tested

## When reflection is appropriate

Reflection is appropriate when:

- you need to inspect types dynamically
- you are building libraries that work with unknown data structures
- you want to process struct tags or metadata
- you are implementing serialization, validation, or dependency injection frameworks

## When reflection is not appropriate

Reflection is usually not the best choice when:

- the type is known at compile time
- the logic can be expressed with normal interfaces and generics
- performance matters in a tight loop
- code readability is more important than flexibility

## Common mistakes

### 1. Calling the wrong accessor

```go
v := reflect.ValueOf("hello")
fmt.Println(v.Int()) // panic
```

Because `v` is a string, not an integer.

### 2. Forgetting to use `Elem()` for pointers

```go
x := 42
v := reflect.ValueOf(&x)
fmt.Println(v.Int()) // panic
```

Use `v.Elem().Int()` instead.

### 3. Trying to set an unaddressable value

```go
u := User{Name: "Alice"}
v := reflect.ValueOf(u)
field := v.FieldByName("Name")
field.SetString("Bob") // panic
```

You need a pointer to the struct and an addressable value.

### 4. Using reflection without a clear reason

Reflection can make code harder to maintain.

## Best practices

- use reflection only when the problem truly requires it
- keep reflection code small and isolated
- validate the kind before accessing data
- prefer `CanSet()` checks before mutation
- document why reflection is being used
- write tests for reflective logic

## Practical examples

### Example 1: inspect any value

```go
func inspectValue(v any) {
	value := reflect.ValueOf(v)
	fmt.Printf("type=%v kind=%v\n", value.Type(), value.Kind())
}
```

### Example 2: inspect struct fields

```go
func dumpFields(v any) {
	value := reflect.ValueOf(v)
	if value.Kind() == reflect.Struct {
		for i := 0; i < value.NumField(); i++ {
			field := value.Field(i)
			fmt.Println(field.Type(), field.Interface())
		}
	}
}
```

### Example 3: modify a struct field

```go
func changeName(v any) {
	value := reflect.ValueOf(v)
	if value.Kind() == reflect.Ptr && value.Elem().Kind() == reflect.Struct {
		field := value.Elem().FieldByName("Name")
		if field.CanSet() && field.Kind() == reflect.String {
			field.SetString("Updated")
		}
	}
}
```

## Reflection and JSON

The standard library uses reflection heavily in `encoding/json`.

It inspects struct fields and tags to map Go values to JSON data.

This is a great example of reflection being used to make code more flexible without writing explicit code for every type.

## Recommended learning order

1. understand `reflect.TypeOf` and `reflect.ValueOf`
2. inspect basic types and kinds
3. work with structs and tags
4. learn pointer and interface behavior
5. explore practical uses such as JSON and validation
6. compare reflection with interfaces and generics

## Related topics

- interfaces
- empty interfaces
- generics
- encoding/json
- tags and metadata
- dependency injection

## Real-world relevance

Reflection is commonly used in:

- JSON and YAML libraries
- ORM tools
- validation systems
- configuration frameworks
- test utilities and mocks
- web frameworks

It can make development faster and more flexible, but it should be used with care.

## Summary

Reflection is a powerful feature in Go that allows programs to inspect and sometimes modify their own types and values at runtime. It is especially useful in frameworks and libraries that need to work with unknown or dynamic data. However, reflection is less type-safe and less efficient than regular Go code, so it should be used intentionally and carefully.

The most important ideas to remember are:

- reflection uses `reflect.TypeOf` and `reflect.ValueOf`
- `Kind` describes the category of a type
- pointers and interfaces require special handling
- struct fields and tags can be inspected dynamically
- reflection is powerful but should be used sparingly

Mastering reflection helps you understand the internals of many Go libraries and write more advanced, flexible software.
