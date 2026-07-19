# Go Constants

## Introduction

Constants are named values that cannot change after they are defined. In Go, `const` is used for compile-time constants and helps make code safer, self-documenting, and easier to maintain.

## Why This Topic Matters

Constants are useful for values that should not vary during program execution, such as configuration keys, mathematical constants, and enumerations. Understanding Go constants helps you write clearer code, avoid accidental mutation, and use compile-time evaluation effectively.

## Learning Objectives

After reading this chapter, you should be able to:

- Declare constants in Go
- Explain typed and untyped constants
- Use constant groups and `iota` for enumerations
- Understand constant expressions and default types
- Distinguish constants from variables and zero values
- Apply best practices for naming and organization

## What Are Constants?

Constants in Go are fixed values assigned to a name.

```go
const pi = 3.14159
const language = "Go"
```

Constants cannot be changed after they are defined.

```go
const maxUsers = 100
maxUsers = 200 // compile-time error
```

## Constant Declaration Syntax

The basic syntax is:

```go
const name type = value
```

Examples:

```go
const a int = 10
const b = 20
const greeting string = "hello"
```

If the type is omitted, Go infers it.

```go
const pi = 3.14159
```

## Typed vs Untyped Constants

Go constants may be typed or untyped.

- Typed constants have a specific type, such as `int`, `float64`, or `string`.
- Untyped constants are more flexible and can adapt to the context where they are used.

Example:

```go
const x = 100      // untyped integer constant
const y int = 100  // typed int constant
```

Untyped constants can be assigned to many compatible types without explicit conversion.

```go
var a int = x
var b float64 = x
```

A typed constant limits the kinds of operations and conversions possible.

```go
var c int = y
var d float64 = y // compile-time error unless cast explicitly
```

## Constant Expressions

Constants can be defined using expressions that are evaluated at compile time.

```go
const width = 10
const height = 5
const area = width * height
```

Constant expressions can include arithmetic, string concatenation, and boolean logic.

```go
const name = "Go"
const greeting = "Hello, " + name
const enabled = true && false
```

## Default Types for Untyped Constants

Untyped constants receive a default type depending on their literal form:

- plain integer literal → `int`
- floating literal → `float64`
- imaginary literal → `complex128`
- rune literal → `rune`
- string literal → `string`
- boolean literal → `bool`

Example:

```go
const n = 42       // default type int
const f = 3.14     // default type float64
const c = 1 + 2i   // default type complex128
const r = 'A'      // default type rune
```

## Constant Groups

Constants can be declared in blocks, which is useful for related values.

```go
const (
    red   = "red"
    green = "green"
    blue  = "blue"
)
```

Within a constant group, omitted values are copied from the previous line.

```go
const (
    a = 1
    b
    c
)

fmt.Println(a, b, c) // 1 1 1
```

## `iota` and Enumerations

`iota` is a special identifier used inside constant groups. It starts at `0` and increments by `1` for each line.

```go
const (
    Sunday = iota
    Monday
    Tuesday
)

fmt.Println(Sunday, Monday, Tuesday) // 0 1 2
```

`iota` is commonly used to define enumerations and bit flags.

Example with enumerations:

```go
const (
    Red = iota
    Green
    Blue
)
```

Example with bit shifting:

```go
const (
    FlagRead = 1 << iota
    FlagWrite
    FlagExecute
)

fmt.Printf("%b %b %b\n", FlagRead, FlagWrite, FlagExecute)
```

## Constants vs Variables

Constants differ from variables in important ways:

- constants are immutable; variables are mutable
- constants are evaluated at compile time
- constants can be untyped and more flexible
- variables can have their values changed during execution

Example:

```go
const pi = 3.14
var radius = 5
var area = pi * float64(radius) // constant used in expression
```

## Constant Compatibility Rules

Constant values can be used where compatible types are expected.

```go
const count = 10
var i int = count
var f float64 = count
```

But typed constants are stricter:

```go
const count int = 10
var f float64 = float64(count)
```

## Numeric Constant Precision

Untyped numeric constants can represent values with arbitrary precision until they are assigned to a typed variable.

```go
const big = 123456789012345678901234567890
var x float64 = big   // precision loss may occur
```

## String and Rune Constants

String constants are immutable sequences of bytes.

```go
const hello = "Hello"
const quote = `Go is expressive, concise, clean, and efficient.`
```

Rune constants represent Unicode code points.

```go
const letter = 'A'
const emoji = '😊'
```

## Best Practices

- Use constants for values that should never change.
- Prefer untyped constants for values used in multiple numeric contexts.
- Use `iota` for enumerations and repeated value patterns.
- Give constants descriptive, uppercase names for exported package constants.
- Group related constants together with `const (...)`.
- Avoid using constants when the value is truly dynamic or depends on runtime input.

## Summary

This chapter covers Go constants thoroughly: declaration syntax, typed vs untyped constants, constant expressions, groups, `iota`, and best practices. With this knowledge, you can use constants to make Go programs safer, more readable, and more idiomatic.
