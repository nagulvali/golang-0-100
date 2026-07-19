# Go Type Conversion

## Introduction

Type conversion is the process of changing a value from one type to another. In Go, conversion is explicit and strict, meaning the language does not automatically convert values between different types. This makes programs safer and removes ambiguity.

## Why This Topic Matters

Understanding type conversion is important because Go is a statically typed language. Many bugs arise from unintended type assumptions, so learning how and when to convert values will help you write correct, idiomatic, and maintainable Go code.

## Learning Objectives

After reading this chapter, you should be able to:

- Explain the difference between type conversion and type assertion
- Convert between integer, floating-point, string, and rune types
- Understand when explicit conversion is required
- Work with custom types and type aliases
- Use `strconv` for converting strings and numeric values
- Avoid common conversion pitfalls and precision loss

## Type Conversion Rules in Go

Go does not perform implicit conversions between different types. For most conversions, you must explicitly write the target type.

```go
var i int = 42
var f float64 = float64(i)
```

The syntax is:

```go
T(v)
```

Where `T` is the target type and `v` is the value being converted.

## Convert Between Numeric Types

### Integer to Float

```go
var i int = 10
var f float64 = float64(i)
fmt.Printf("%T %v\n", f, f)
```

### Float to Integer

Floating-point to integer conversion truncates toward zero.

```go
var f float64 = 3.99
var i int = int(f)
fmt.Println(i) // 3
```

### Signed and Unsigned Integers

Convert between signed and unsigned integers explicitly.

```go
var a int = -1
var b uint = uint(a) // runtime value becomes very large because of underflow
```

Always be careful with negative values when converting to unsigned types.

### Integer Sizes

You can convert between sized integer types as long as the source value fits the destination range.

```go
var i int64 = 100
var j int32 = int32(i)
```

### Complex Numbers

Convert real numbers to complex numbers with explicit casting.

```go
var x float64 = 2.5
var c complex128 = complex(x, 1.0)
```

## Convert Between Strings and Numeric Types

### String to Integer/Float

Use the `strconv` package for converting strings to numeric values.

```go
import "strconv"

s := "42"
i, err := strconv.Atoi(s)
if err != nil {
    log.Fatal(err)
}
fmt.Println(i)

f, err := strconv.ParseFloat("3.14", 64)
if err != nil {
    log.Fatal(err)
}
fmt.Println(f)
```

### Integer/Float to String

Use `strconv.Itoa`, `strconv.FormatInt`, or `strconv.FormatFloat`.

```go
s := strconv.Itoa(42)
fmt.Println(s)

s2 := strconv.FormatFloat(3.14, 'f', 2, 64)
fmt.Println(s2)
```

### Rune and String Conversion

A `rune` is an alias for `int32` and represents a Unicode code point. You can convert a `rune` to a `string` and vice versa.

```go
var r rune = 'Ω'
fmt.Println(string(r)) // "Ω"

b := []rune("Go")
fmt.Println(b)
```

## Convert Between Strings and Byte Slices

Strings are immutable, but you can convert them to mutable byte slices.

```go
s := "hello"
b := []byte(s)
fmt.Println(b)

s2 := string(b)
fmt.Println(s2)
```

## Custom Types and Conversion

Go lets you define custom types based on existing ones. Conversion between a custom type and its underlying type is explicit.

```go
type Age int

var a Age = 30
var i int = int(a)
var b Age = Age(i)
```

### Type Aliases vs Defined Types

A type alias uses `=` and is treated as the same type by the compiler.

```go
type MyInt = int

var x MyInt = 10
var y int = x // allowed without conversion
```

A defined type creates a distinct new type.

```go
type MyInt int

var x MyInt = 10
var y int = int(x) // explicit conversion required
```

## Type Conversion with Interfaces

Interface values can hold different concrete types. To extract the original type, use type assertion, not conversion.

```go
var any interface{} = 42

if i, ok := any.(int); ok {
    fmt.Println(i)
}
```

## Common Conversion Patterns

### Numeric Constant Conversion

Untyped numeric constants can be assigned to multiple numeric types without explicit conversion.

```go
const x = 42
var i int = x
var f float64 = x
```

### Explicit Conversion Required for Typed Values

If a constant or variable already has a type, convert it explicitly.

```go
const y int = 42
var f float64 = float64(y)
```

### Combining Different Numeric Types

Most arithmetic operations require operands of the same type.

```go
var i int = 5
var f float64 = 3.2
sum := float64(i) + f
```

## Conversion Errors and Panics

Go does not panic during type conversion itself, but improper conversions can cause bugs or data loss.

- negative to unsigned conversion may produce large values
- float to integer conversion truncates decimals
- out-of-range conversion can overflow silently for integers

Example:

```go
var i int64 = 1<<63 - 1
var j int32 = int32(i) // overflow, invalid value
```

## Type Coercion vs Type Conversion

Go does not support automatic type coercion. This means values do not change type implicitly in arithmetic, assignments, or function calls.

```go
var i int = 5
var f float64 = 2.0
// fmt.Println(i + f) // compile-time error
fmt.Println(float64(i) + f)
```

## Best Practices

- Always convert explicitly when types differ.
- Prefer using the natural underlying type with custom types unless the abstraction requires a distinct type.
- Use `strconv` for string-to-number conversions.
- Check errors when parsing strings.
- Avoid converting between signed and unsigned types unless necessary.
- Avoid `interface{}` when concrete types are known.
- Be mindful of precision loss when converting floats to integers.

## Summary

Type conversion in Go is explicit and deliberate. This chapter covers numeric conversions, string conversions, custom type behavior, interface extraction, conversion rules, and practical patterns. With these concepts, you can avoid common Go mistakes and write safer type-safe programs.
