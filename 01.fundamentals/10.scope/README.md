# Go Scope

## Introduction

Scope defines where variables, constants, types, functions, and methods are accessible in your program. In Go, understanding scope is essential for writing safe, maintainable code and avoiding name collisions, shadowing, and unintended dependencies.

## Why This Topic Matters

Scope determines lifetime and visibility. Knowing how Go handles package scope, file scope, function scope, block scope, and lexical scoping helps you structure packages, manage dependencies, and avoid bugs caused by shadowed values or improper variable reuse.

## Learning Objectives

After reading this chapter, you should be able to:

- Explain package-level, function-level, and block-level scope
- Use exported and unexported identifiers correctly
- Understand lexical scope and closures
- Recognize variable shadowing and avoid it
- Know how scope affects initialization and lifetime
- Apply best practices for naming and variable declarations

## Scope Categories in Go

Go has several scopes for identifiers:

- Package scope
- File scope (package block)
- Function scope
- Block scope
- Lexical scope
- Method receiver scope

### Package Scope

Identifiers declared at the package level are visible to all files within the same package.

```go
package main

var version = "1.0"

func main() {
    fmt.Println(version)
}
```

Package-scope names are also available to tests in the same package.

### Exported vs Unexported Identifiers

In Go, identifier visibility is controlled by capitalization.

- Exported identifiers start with an uppercase letter and are visible outside the package.
- Unexported identifiers start with a lowercase letter and are only visible within the package.

```go
var PublicVar = 100
var privateVar = 200
```

### Function Scope

Identifiers declared inside a function are only accessible within that function.

```go
func greet() {
    message := "hello"
    fmt.Println(message)
}
```

`message` cannot be used outside `greet`.

### Block Scope

Blocks are created by `{}` in `if`, `for`, `switch`, and plain blocks. Variables declared inside a block are limited to that block.

```go
func example() {
    if true {
        x := 5
        fmt.Println(x)
    }
    // fmt.Println(x) // compile error: x not in scope
}
```

### Lexical Scope and Closures

Go uses lexical (static) scope. A nested function can access variables from enclosing scopes.

```go
func adder(x int) func(int) int {
    return func(y int) int {
        return x + y
    }
}

add5 := adder(5)
fmt.Println(add5(3)) // 8
```

The inner function closes over `x` from the outer function.

### Method Receiver Scope

A method receiver is available inside its method body.

```go
type Point struct { X, Y int }

func (p Point) String() string {
    return fmt.Sprintf("(%d,%d)", p.X, p.Y)
}
```

`p` is in scope only inside `String`.

## Variable Shadowing

Shadowing occurs when an inner scope redeclares a name that exists in an outer scope.

```go
func example() {
    x := 1
    if true {
        x := 2 // shadows outer x
        fmt.Println(x) // 2
    }
    fmt.Println(x) // 1
}
```

Shadowing can be confusing and introduce subtle bugs. Prefer distinct names or shorter scope lifetimes.

### Short declaration and shadowing

The `:=` operator can create a new variable in the current scope even when a variable with the same name exists in an outer scope.

```go
func example() {
    x := 1
    if y := x + 1; y < 10 {
        x := y * 2 // new x in inner scope
        fmt.Println(x)
    }
    fmt.Println(x)
}
```

## Initialization Order and Scope

Package-level variables are initialized before `init` functions and `main`.

```go
var a = 1
var b = a + 1
```

Initialization occurs in declaration order within a package, with dependencies evaluated first.

## Shadowing vs Reassignment

- Reassignment updates an existing variable in the same scope.
- Shadowing declares a new variable in an inner scope.

```go
x := 1
x = 2 // reassignment
if true {
    x := 3 // shadowing, new variable
    fmt.Println(x)
}
```

## Scope in Loops and Conditionals

Variables declared in a loop or conditional header are scoped to that block.

```go
for i := 0; i < 3; i++ {
    fmt.Println(i)
}
// fmt.Println(i) // cannot use i outside loop

if err := doSomething(); err != nil {
    fmt.Println(err)
}
// err is not visible here
```

## Files, Packages, and Scope

Multiple files in the same package share package scope. Unexported identifiers are accessible across those files.

```go
// file1.go
package main

var shared = 10

// file2.go
package main

func printShared() {
    fmt.Println(shared)
}
```

## Blank Identifier and Scope

The blank identifier `_` can be used when you need to ignore a value. It does not introduce a new variable in scope.

```go
_, err := os.Open("file.txt")
```

## Scope with `defer`

Deferred calls execute when the surrounding function returns, and they can refer to variables in that function’s scope.

```go
func example() {
    x := 1
    defer fmt.Println(x)
    x = 2
}
// prints 2
```

Because deferred calls evaluate arguments at the time of the `defer` statement, it still sees the current variable values.

## Common Scope-Related Patterns

### Short-lived variables

Limit scope by declaring variables as close as possible to their use.

```go
if err := doSomething(); err != nil {
    return err
}
```

### Package encapsulation

Only export what is necessary. Keep supporting details unexported.

```go
func NewClient() *Client {
    return &Client{config: defaultConfig}
}
```

### Avoid global mutable state

Global variables are package-scoped and can make code harder to understand. Prefer passing values explicitly.

## Scope and Concurrency

Each goroutine has its own function execution scope. Variables captured by closures are shared if the closure is used by multiple goroutines, so pass values explicitly to avoid capture bugs.

```go
for i := 0; i < 3; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

## Best Practices

- Keep scope narrow to reduce cognitive load
- Use lowercase names for package-private identifiers
- Avoid shadowing except in very small scopes
- Prefer `:=` inside functions and `var` for package-level declarations
- Use helper functions to limit local variables
- Avoid global mutable variables in concurrent code
- Choose descriptive names to make scope boundaries clear

## Summary

This chapter covers Go scope comprehensively: package scope, function scope, block scope, exported vs unexported visibility, lexical scope, closures, shadowing, initialization order, and scope patterns. Understanding scope makes your Go code safer, more modular, and easier to reason about.
