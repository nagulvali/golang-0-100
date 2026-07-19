# Go Functions

## Introduction

Functions are the primary unit of computation in Go. They encapsulate logic, accept input, return output, and allow code reuse, modularization, and testability. In Go, functions are first-class values, meaning they can be passed around like any other value.

## Why This Topic Matters

Functions make programs easier to understand, maintain, and extend. A strong grasp of Go function syntax and patterns helps you build clean APIs, implement reusable logic, handle errors consistently, and work with advanced features like closures and higher-order functions.

## Learning Objectives

After reading this chapter, you should be able to:

- Define and call functions with parameters and return values
- Use named return values and multiple returns
- Declare variadic functions
- Understand function literals and anonymous functions
- Pass functions as arguments and return them from other functions
- Use deferred execution with `defer`
- Recognize the difference between functions and methods
- Apply common function patterns and idioms

## Function Declaration

A Go function starts with the `func` keyword.

```go
func add(a int, b int) int {
    return a + b
}
```

If adjacent parameters share the same type, you can group them.

```go
func add(a, b int) int {
    return a + b
}
```

## Function Calls

Call a function by name and pass arguments.

```go
result := add(2, 3)
fmt.Println(result)
```

## Parameters and Argument Passing

Go passes arguments by value. For basic types, this copies the value. For pointers, slices, maps, functions, channels, and interfaces, the value itself is a reference-like descriptor.

```go
func increment(x int) int {
    return x + 1
}

x := 5
fmt.Println(increment(x)) // 6
fmt.Println(x)            // 5
```

### Pointer Parameters

To mutate an argument in-place, pass a pointer.

```go
func incrementPtr(x *int) {
    *x++
}

value := 5
incrementPtr(&value)
fmt.Println(value) // 6
```

## Multiple Return Values

A Go function can return multiple values.

```go
func divmod(a, b int) (int, int) {
    return a / b, a % b
}

q, r := divmod(7, 3)
fmt.Println(q, r) // 2 1
```

This is useful for returning both results and errors.

```go
func parseInt(s string) (int, error) {
    return strconv.Atoi(s)
}
```

## Named Return Values

You can name return values in the function signature.

```go
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return
}
```

Named return values act as local variables and are returned by a bare `return`.

## Variadic Functions

A variadic function accepts a variable number of arguments.

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

fmt.Println(sum(1, 2, 3))
```

Inside the function, `nums` is a slice of `int`.

Pass a slice with `...`:

```go
values := []int{1, 2, 3}
fmt.Println(sum(values...))
```

## Function Types

Functions have types just like other values.

```go
var fn func(int, int) int
fn = add
fmt.Println(fn(2, 3))
```

Function types are useful for callbacks and higher-order functions.

## Anonymous Functions and Function Literals

Go supports anonymous functions.

```go
func() {
    fmt.Println("anonymous")
}()
```

Assign an anonymous function to a variable:

```go
multiply := func(a, b int) int {
    return a * b
}
fmt.Println(multiply(2, 3))
```

## Closures

Closures are functions that capture variables from their surrounding scope.

```go
func makeAdder(x int) func(int) int {
    return func(y int) int {
        return x + y
    }
}

add5 := makeAdder(5)
fmt.Println(add5(3)) // 8
```

Closures retain access to captured variables even after the outer function returns.

## Higher-Order Functions

A higher-order function accepts functions as parameters or returns them.

```go
func apply(op func(int, int) int, a, b int) int {
    return op(a, b)
}

fmt.Println(apply(add, 4, 5))
```

This enables reusable and composable logic.

## Function Values and Callbacks

Pass functions as callbacks for flexible behavior.

```go
func process(values []int, callback func(int) bool) []int {
    var result []int
    for _, v := range values {
        if callback(v) {
            result = append(result, v)
        }
    }
    return result
}

filtered := process([]int{1, 2, 3, 4}, func(n int) bool {
    return n%2 == 0
})
fmt.Println(filtered)
```

## Defer in Functions

Use `defer` to schedule a function call when the enclosing function returns.

```go
func readFile(name string) error {
    f, err := os.Open(name)
    if err != nil {
        return err
    }
    defer f.Close()
    // use file
    return nil
}
```

Deferred calls execute in LIFO order.

## Recursion

Functions can call themselves recursively.

```go
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}
```

Use recursion for tree traversal and divide-and-conquer problems, but be mindful of stack depth.

## Function Documentation and Export Rules

- Exported functions start with an uppercase letter.
- Unexported functions start with a lowercase letter.
- Document exported functions with Go comments immediately preceding the declaration.

```go
// Add returns the sum of a and b.
func Add(a, b int) int {
    return a + b
}
```

## Methods vs Functions

A method is a function with a receiver. Methods are covered separately, but it is important to understand the distinction.

```go
type Point struct { X, Y int }

func (p Point) Distance() float64 {
    return math.Hypot(float64(p.X), float64(p.Y))
}
```

Functions have no receiver and operate on parameters.

## Panic and Recovery in Functions

Functions can trigger panics and recover from them.

```go
func mayPanic() {
    panic("problem")
}

func safeCall() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered", r)
        }
    }()
    mayPanic()
}
```

Use panic/recover only for truly exceptional conditions.

## Common Function Patterns

### Helper Functions

Extract reusable logic into small, single-purpose functions.

```go
func isEven(n int) bool {
    return n%2 == 0
}
```

### Error Return Idiom

Return `error` as the last value.

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("divide by zero")
    }
    return a / b, nil
}
```

### Factory Functions

Create and initialize values.

```go
func NewUser(name string) *User {
    return &User{Name: name}
}
```

### Currying and Partial Application

Create specialized functions from general ones.

```go
func multiplyBy(x int) func(int) int {
    return func(y int) int {
        return x * y
    }
}
```

### Retry and Backoff Loops

Use functions to encapsulate retry behavior.

```go
func retry(attempts int, operation func() error) error {
    for i := 0; i < attempts; i++ {
        if err := operation(); err == nil {
            return nil
        }
    }
    return fmt.Errorf("operation failed")
}
```

### Pipeline Functions

Compose functions to process data in stages.

```go
func compose(a, b func(int) int) func(int) int {
    return func(x int) int {
        return b(a(x))
    }
}
```

## Best Practices

- Keep functions small and focused on a single responsibility
- Use clear, descriptive parameter and return names
- Favor returning errors instead of panicking
- Use named return values sparingly when they improve readability
- Prefer explicit `return` over long functions with deferred returns
- Document exported functions with comments
- Avoid large parameter lists by grouping related data into structs
- Use `defer` for cleanup and resource management
- Prefer function literals for short callbacks and closures

## Summary

This chapter covers Go functions from basic declarations to advanced patterns such as variadic functions, anonymous functions, closures, higher-order functions, recursion, and defer. With these concepts, you can design reusable, testable, and idiomatic Go code that models application logic cleanly.
