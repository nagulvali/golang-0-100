# Go Loops

## Introduction

Loops repeat operations until a condition changes or a collection is exhausted. In Go, the only loop keyword is `for`, but it supports multiple idioms that cover classic loops, iteration, conditional repetition, and infinite looping.

## Why This Topic Matters

Loops are essential for processing collections, implementing algorithms, and performing repeated actions. Mastering Go loop patterns improves your ability to write concise, efficient, and readable code.

## Learning Objectives

After reading this chapter, you should be able to:

- Use all forms of Go `for` loops
- Iterate over arrays, slices, maps, strings, and channels
- Control loop flow with `break`, `continue`, and labels
- Write idiomatic search, filter, map, and accumulate loops
- Implement sentinel loops, retry loops, and infinite loops
- Apply common loop patterns for algorithms and data processing
- Understand when `for` is preferable to recursion or other constructs

## The Go `for` Loop

Go has only one loop construct: `for`. It can be used in multiple forms.

### Classic counting loop

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

This is equivalent to a C-style `for`, with initialization, condition, and post statements.

### Condition loop (while style)

```go
n := 0
for n < 5 {
    fmt.Println(n)
    n++
}
```

This behaves like a `while` loop in other languages.

### Infinite loop

```go
for {
    fmt.Println("running")
    if done {
        break
    }
}
```

Use `break` to exit the loop, and `continue` to skip to the next iteration.

## Iterate with `range`

The `range` keyword iterates over several data structures.

### Arrays and slices

```go
nums := []int{10, 20, 30}
for idx, val := range nums {
    fmt.Println(idx, val)
}
```

To ignore the index, use `_`:

```go
for _, val := range nums {
    fmt.Println(val)
}
```

### Maps

```go
m := map[string]int{"a": 1, "b": 2}
for key, value := range m {
    fmt.Println(key, value)
}
```

Map iteration order is random, so do not rely on ordering.

### Strings

Strings are iterated by rune (Unicode code point):

```go
s := "Go 🌍"
for idx, r := range s {
    fmt.Printf("%d: %c\n", idx, r)
}
```

The index is the byte offset into the UTF-8 string.

### Channels

Range also works on channels until they are closed:

```go
ch := make(chan int)
go func() {
    for i := 0; i < 3; i++ {
        ch <- i
    }
    close(ch)
}()

for v := range ch {
    fmt.Println(v)
}
```

## Loop Control

### `break`

Exit the nearest loop immediately.

```go
for i := 0; i < 10; i++ {
    if i == 5 {
        break
    }
}
```

### `continue`

Skip the rest of the current iteration.

```go
for i := 0; i < 5; i++ {
    if i%2 == 0 {
        continue
    }
    fmt.Println(i)
}
```

### Labeled `break` and `continue`

Labels let you control nested loops.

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

## Common Loop Patterns

### Search pattern

Find a matching item and stop early.

```go
target := 42
found := false
for _, v := range nums {
    if v == target {
        found = true
        break
    }
}
```

### Filter pattern

Collect values matching a predicate.

```go
var even []int
for _, v := range nums {
    if v%2 != 0 {
        continue
    }
    even = append(even, v)
}
```

### Map pattern

Transform each element.

```go
var squares []int
for _, v := range nums {
    squares = append(squares, v*v)
}
```

### Accumulate pattern

Sum or combine values.

```go
sum := 0
for _, v := range nums {
    sum += v
}
```

### Indexing pattern

Use loop indices when you need position-based logic.

```go
for i := 0; i < len(nums); i++ {
    fmt.Println(i, nums[i])
}
```

### Sliding window

Process overlapping groups of elements.

```go
for i := 0; i+2 < len(nums); i++ {
    window := nums[i : i+3]
    fmt.Println(window)
}
```

### Partitioning

Split data into two groups.

```go
var evens, odds []int
for _, v := range nums {
    if v%2 == 0 {
        evens = append(evens, v)
    } else {
        odds = append(odds, v)
    }
}
```

### Pagination

Use loops to read pages or chunks from a data source.

```go
page := 1
for {
    items, done := fetchPage(page)
    process(items)
    if done {
        break
    }
    page++
}
```

### Retry loop

Retry an operation until it succeeds or reaches a limit.

```go
for attempts := 0; attempts < 3; attempts++ {
    err := doWork()
    if err == nil {
        break
    }
}
```

### Sentinel loop

Continue until a special end value appears.

```go
for {
    line, err := reader.ReadString('\n')
    if err == io.EOF {
        break
    }
    fmt.Print(line)
}
```

## Nested Loops

Nested loops iterate over multiple dimensions.

```go
matrix := [][]int{{1, 2}, {3, 4}}
for i, row := range matrix {
    for j, col := range row {
        fmt.Println(i, j, col)
    }
}
```

Nested loops are useful for grids, combinations, and Cartesian products, but may be expensive for large inputs.

## Looping in Concurrency

Loops are often used with goroutines and channels.

```go
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

Be careful with loop variables in goroutines; pass them as function parameters to avoid closure capture issues.

## Loop Performance Considerations

- Use `range` for slices and maps when you do not need to modify the underlying collection.
- Avoid repeated `len(slice)` calls in loop conditions when the length is constant.
- Prefer append patterns that reuse capacity when possible.
- Use buffered I/O or streaming with loops instead of loading large datasets into memory.

## Idiomatic Go Loop Practices

- Prefer `range` for collections.
- Use early `break` and `continue` to make the core logic easier to read.
- Keep loop bodies small and delegate work to functions.
- Avoid deep nesting by using helper functions or guard clauses.
- When iterating over maps, remember order is not guaranteed.

## Summary

This chapter covers Go loops completely: the single `for` construct, `range` iteration, loop control statements, nested loops, concurrency patterns, and common loop algorithms. With these patterns, you can implement search, filter, map, accumulate, sliding windows, retries, pagination, and many other repeated operations idiomatically in Go.
