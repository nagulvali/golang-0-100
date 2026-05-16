# Go Control Flow

## Introduction

Control flow defines the order in which program statements execute. In Go, control flow structures such as `if`, `switch`, `for`, and `goto` help you build conditional logic, loops, and decision trees in a readable and efficient way.

## Why This Topic Matters

Control flow is the backbone of any program. Mastering Go’s flow constructs and idioms ensures your code can handle conditions, repetition, branching, and error handling cleanly and predictably.

## Learning Objectives

After reading this chapter, you should be able to:

- Use `if`, `else`, and `else if` correctly
- Write `for` loops for iteration and repetition
- Use `switch` and type switches for decision logic
- Manage loop control with `break`, `continue`, and `return`
- Understand `goto` and when to avoid it
- Use statement-level initialization with control constructs
- Apply common control flow patterns and best practices

## Conditional Statements

### `if` statement

The `if` statement evaluates a condition and executes a block only when the condition is true.

```go
if x > 0 {
    fmt.Println("positive")
}
```

### `if ... else`

Use `else` for an alternative path when the condition is false.

```go
if x%2 == 0 {
    fmt.Println("even")
} else {
    fmt.Println("odd")
}
```

### `if ... else if ... else`

Chain multiple conditions using `else if`.

```go
if score >= 90 {
    grade = "A"
} else if score >= 80 {
    grade = "B"
} else {
    grade = "C"
}
```

### Statement initialization in `if`

Go allows an initialization statement before the condition.

```go
if err := doSomething(); err != nil {
    log.Fatal(err)
}
```

This pattern is idiomatic for error handling.

## Loops with `for`

Go has only one loop keyword: `for`. It can be used in three main styles.

### Classic three-part loop

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

### `for` as a `while` loop

```go
n := 0
for n < 5 {
    fmt.Println(n)
    n++
}
```

### Infinite loop

```go
for {
    fmt.Println("loop")
    break
}
```

### Range loops

The `range` keyword iterates over arrays, slices, maps, strings, and channels.

```go
nums := []int{2, 4, 6}
for idx, val := range nums {
    fmt.Println(idx, val)
}

m := map[string]int{"a": 1, "b": 2}
for key, value := range m {
    fmt.Println(key, value)
}
```

For strings, `range` iterates over runes.

### Loop control: `break` and `continue`

- `break` exits the nearest `for` or `switch`.
- `continue` skips to the next loop iteration.

```go
for i := 0; i < 5; i++ {
    if i%2 == 0 {
        continue
    }
    if i == 5 {
        break
    }
    fmt.Println(i)
}
```

### Labeled loops

Labels provide control for nested loops.

```go
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if i*j > 2 {
            break outer
        }
    }
}
```

Use labels sparingly to keep code readable.

## `switch` Statements

`switch` is a powerful decision-making construct in Go.

### Basic `switch`

```go
switch day {
case "Mon":
    fmt.Println("Start")
case "Fri":
    fmt.Println("Finish")
default:
    fmt.Println("Other")
}
```

### `switch` without an expression

A `switch` can evaluate boolean expressions.

```go
switch {
case x < 0:
    fmt.Println("negative")
case x == 0:
    fmt.Println("zero")
default:
    fmt.Println("positive")
}
```

### Multiple expressions per case

Cases can list multiple values separated by commas.

```go
switch month {
case "Dec", "Jan", "Feb":
    fmt.Println("Winter")
}
```

### Fallthrough behavior

Go does not fall through by default. Use `fallthrough` explicitly.

```go
switch n {
case 1:
    fmt.Println("one")
    fallthrough
case 2:
    fmt.Println("two")
}
```

### `switch` statement initialization

Like `if`, `switch` can include an initialization statement.

```go
switch i := compute(); {
case i < 0:
    fmt.Println("negative")
}
```

## Type Switch

A type switch inspects the dynamic type of an interface value.

```go
var v interface{} = 42
switch t := v.(type) {
case int:
    fmt.Println("int", t)
case string:
    fmt.Println("string", t)
default:
    fmt.Println("unknown")
}
```

Use type switches when handling values stored in `interface{}`.

## `select` for Goroutine Coordination

`select` waits on multiple channel operations.

```go
select {
case msg := <-ch1:
    fmt.Println("received", msg)
case ch2 <- 10:
    fmt.Println("sent")
default:
    fmt.Println("no communication")
}
```

`select` is essential for concurrent Go programs.

## `goto` Statement

Go supports `goto`, but use it sparingly.

```go
start:
for i := 0; i < 3; i++ {
    if i == 2 {
        goto end
    }
}
end:
fmt.Println("done")
```

`goto` is best reserved for simple error paths or breaking out of nested loops when more readable alternatives are not available.

## Common Control Flow Patterns

### Early return

Prefer early returns to reduce nesting.

```go
func process(value int) error {
    if value < 0 {
        return errors.New("negative")
    }
    // normal flow
    return nil
}
```

### Guard clauses

Use guard clauses to handle errors and edge cases immediately.

```go
if err != nil {
    return err
}
```

### Loop with conditional break

Use loops to search, then break when a condition is met.

```go
for _, item := range items {
    if item == target {
        found = true
        break
    }
}
```

### Sentinel-controlled loops

Use sentinel values to terminate loops.

```go
for {
    n, err := reader.Read(buf)
    if err == io.EOF {
        break
    }
}
```

## Expression Evaluation and Precedence

Go evaluates expressions according to operator precedence.

- arithmetic and unary operators bind first
- comparison operators next
- logical `&&` before `||`

Use parentheses to make intent explicit.

```go
result := (a > 0 && b > 0) || c > 0
```

## Best Practices

- Keep control flow simple and readable
- Prefer `for` over `goto` for loops
- Use `switch` for clear multi-branch logic
- Favor early returns and guard clauses
- Avoid deep nesting by extracting helper functions
- Use `range` when iterating collections
- Check errors immediately after operations
- Use labeled `break`/`continue` only when necessary

## Summary

This chapter covers Go control flow comprehensively: `if` statements, loops, `switch`, type switches, `select`, `goto`, and common patterns. Mastering these constructs helps you build clear, maintainable, and idiomatic Go code.
