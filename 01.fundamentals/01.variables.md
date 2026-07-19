# Go Variables

## Introduction

Variables are the foundation of every Go program. They store values that your code can read and change. In Go, variables are strongly typed and must be declared before use, but Go also provides helpful short forms and type inference to keep code readable.

## Why This Topic Matters

Understanding variables in Go is essential because they are used in every function, data structure, and algorithm. Good variable usage helps make code safer, easier to read, and less error-prone.

## Learning Objectives

After reading this chapter, you should be able to:

- Declare and initialize variables using Go syntax
- Understand Go's type system and how type inference works
- Use short variable declarations where appropriate
- Know the zero values for Go types
- Read and write variables effectively in functions and packages
- Apply best practices for naming and variable scope

## Go Variable Basics

### Variable Declaration

Use `var` to declare a variable with an explicit type:

```go
var name string
var age int
var active bool
```

The variable is declared, but not yet initialized. In Go, every declared variable has a zero value by default.

### Zero Values

Go initializes variables automatically to a zero value when no value is provided:

- `int` → `0`
- `float64` → `0`
- `string` → `""`
- `bool` → `false`
- pointers, slices, maps, channels, interfaces, functions → `nil`

Example:

```go
var count int
var title string
var ready bool

fmt.Println(count) // 0
fmt.Println(title) // ""
fmt.Println(ready) // false
```

### Declare with Initialization

You can declare a variable and initialize it in one statement:

```go
var city string = "Berlin"
var price int = 100
```

If the type is obvious from the value, you can omit it and let Go infer the type:

```go
var city = "Berlin"
var price = 100
```

### Short Variable Declaration

Inside functions, the shorthand `:=` is the preferred way to declare and initialize a variable:

```go
count := 10
name := "Alice"
isOpen := true
```

This form is only allowed for new variables inside functions and cannot be used at package scope.

## Variable Scope and Shadowing

### Scope

A variable's scope defines where it can be accessed.

- Package-level variables are visible throughout the package.
- Function-level variables are visible only inside that function.
- Block-level variables are visible only inside the block where they are declared.

Example:

```go
package main

import "fmt"

var globalCount int // package scope

func main() {
    localCount := 5 // function scope
    fmt.Println(globalCount)
    fmt.Println(localCount)
}
```

### Shadowing

If a variable with the same name exists in an outer scope, a new inner variable can shadow it. Shadowing can be confusing, so avoid reusing names in nested scopes.

```go
func example() {
    value := 1
    if true {
        value := 2 // shadows outer value
        fmt.Println(value) // 2
    }
    fmt.Println(value) // 1
}
```

## Multiple Variable Declaration

You can declare several variables in one line:

```go
var x, y, z int
var a, b, c = 1, 2, "three"
```

Or in a grouped block:

```go
var (
    host = "localhost"
    port = 8080
    debug = true
)
```

## Typed vs Untyped Constants

Although constants are not variables, they are closely related. Use `const` for values that never change.

```go
const pi = 3.14159
const maxUsers int = 1000
```

Go constants are compile-time values and can be untyped or typed.

## Variable Types

Go supports built-in basic types and composite types.

Basic types include:

- `bool`
- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`
- `byte` (alias for `uint8`)
- `rune` (alias for `int32`)
- `float32`, `float64`
- `complex64`, `complex128`

Composite types include:

- arrays
- slices
- maps
- structs
- pointers
- functions
- interfaces
- channels

## Example: Using Variables in a Function

```go
package main

import "fmt"

func main() {
    name := "Go Learner"
    age := 2
    isLearning := true

    fmt.Printf("Name: %s\n", name)
    fmt.Printf("Age: %d\n", age)
    fmt.Printf("Learning: %t\n", isLearning)
}
```

## Best Practices

- Use descriptive names. Prefer `firstName` over `f` and `totalAmount` over `x`.
- Keep variable scope as small as possible.
- Use `:=` inside functions for concise declarations when the variable is new.
- Use `var` at package level and when you need a zero-value variable before initialization.
- Avoid shadowing variables in nested blocks.
- Prefer one variable declaration per concept when it improves readability.
- Use explicit types when the meaning is clearer or when you need a specific type.
- Group related package variables with `var (...)` if you have multiple declarations.

## Common Variable Patterns

### Naming

- `camelCase` for local and package-level variables
- `PascalCase` for exported names
- Avoid single-letter names except for short loops (`i`, `j`, `k`)

### Zero value initialization

Use zero values intentionally for safety and clarity.

```go
var message string // ""
var count int // 0
var active bool // false
```

### Reuse and mutation

Go variables are mutable by default:

```go
counter := 0
counter += 1
counter = counter * 2
```

## Summary

Go variables are a core language feature that combine clarity with safety. Learn the different declaration styles, zero values, scope rules, and naming conventions to write clean and beginner-friendly Go code.

This chapter gives you the complete foundation for working with variables in Go, and prepares you for slices, maps, structs, and functions that follow.
