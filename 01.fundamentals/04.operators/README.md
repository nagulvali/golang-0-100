# Go Operators

## Introduction

Operators are symbols that perform calculations, comparisons, and manipulations on values. In Go, operators are used to build expressions, control logic, and manage memory and concurrency features.

## Why This Topic Matters

Understanding operators is essential because they are the basic building blocks for almost every Go expression. Knowing how each operator works, which types it supports, and how precedence affects evaluation is critical for writing correct and idiomatic Go code.

## Learning Objectives

After reading this chapter, you should be able to:

- Recognize all Go operator categories
- Use arithmetic, relational, logical, and bitwise operators correctly
- Apply unary operators and understand pointer/address operations
- Write clean assignment and compound assignment statements
- Use channel receive/send and index/slice expressions
- Understand operator precedence and evaluation order

## Operator Categories in Go

Go has several operator categories:

1. Arithmetic operators
2. Relational operators
3. Logical operators
4. Bitwise operators
5. Assignment operators
6. Unary operators
7. Miscellaneous operators and expressions

## 1. Arithmetic Operators

Arithmetic operators work on numeric values and strings in Go.

- `+` addition
- `-` subtraction
- `*` multiplication
- `/` division
- `%` remainder (modulo)

Example:

```go
a := 10
b := 3
fmt.Println(a + b) // 13
fmt.Println(a - b) // 7
fmt.Println(a * b) // 30
fmt.Println(a / b) // 3
fmt.Println(a % b) // 1
```

### Important arithmetic rules

- Integer division truncates toward zero: `7 / 2 == 3`
- Division by zero is a runtime panic for integers and a compile-time error for constants.
- Floating-point arithmetic uses `float32` or `float64` and may introduce rounding differences.

### String concatenation

The `+` operator also concatenates strings.

```go
name := "Go"
welcome := "Hello, " + name
fmt.Println(welcome) // Hello, Go
```

## 2. Relational Operators

Relational operators compare values and return a boolean.

- `==` equal
- `!=` not equal
- `<` less than
- `<=` less than or equal
- `>` greater than
- `>=` greater than or equal

Example:

```go
x := 5
fmt.Println(x == 5) // true
fmt.Println(x != 3) // true
fmt.Println(x < 10) // true
fmt.Println(x >= 5) // true
```

### Comparison rules

- Structs can be compared if all fields are comparable
- Arrays can be compared if element types are comparable
- Slices, maps, and functions are not directly comparable, except to `nil`
- Strings compare lexicographically by Unicode code points

## 3. Logical Operators

Logical operators combine boolean values.

- `&&` logical AND
- `||` logical OR
- `!` logical NOT

Example:

```go
isOpen := true
isAdmin := false
fmt.Println(isOpen && isAdmin) // false
fmt.Println(isOpen || isAdmin) // true
fmt.Println(!isAdmin)         // true
```

### Short-circuit behavior

- `&&` stops evaluating when the left operand is false
- `||` stops evaluating when the left operand is true

## 4. Bitwise Operators

Bitwise operators manipulate individual bits of integer values.

- `&` bitwise AND
- `|` bitwise OR
- `^` bitwise XOR
- `&^` bit clear (AND NOT)
- `<<` left shift
- `>>` right shift

Example:

```go
a := 6  // 110
b := 3  // 011
fmt.Println(a & b)  // 2  (010)
fmt.Println(a | b)  // 7  (111)
fmt.Println(a ^ b)  // 5  (101)
fmt.Println(a &^ b) // 4  (100)
fmt.Println(a << 1) // 12 (1100)
fmt.Println(a >> 1) // 3  (011)
```

### Bit shift rules

- The right-hand operand of `<<` and `>>` must be an unsigned integer or an untyped constant.
- Shifting by a negative value is illegal.
- The result type of shift operations is the type of the left operand.

## 5. Assignment Operators

Assignment operators store values into variables.

- `=` assign
- `+=` add and assign
- `-=` subtract and assign
- `*=` multiply and assign
- `/=` divide and assign
- `%=` remainder and assign
- `&=` bitwise AND and assign
- `|=` bitwise OR and assign
- `^=` bitwise XOR and assign
- `&^=` bit clear and assign
- `<<=` left shift and assign
- `>>=` right shift and assign

Example:

```go
a := 10
a += 5  // a = a + 5
fmt.Println(a) // 15
```

### Short variable declaration

The `:=` syntax declares and initializes a new variable in one statement inside a function.

```go
count := 1
count += 2
```

This form cannot be used at package scope.

## 6. Unary Operators

Unary operators operate on a single operand.

- `+` positive
- `-` negative
- `!` logical NOT
- `^` bitwise complement
- `&` address-of
- `*` pointer dereference
- `<-` receive from channel

Example:

```go
a := 5
b := -a
fmt.Println(b) // -5

ok := true
fmt.Println(!ok) // false

x := 10
p := &x
fmt.Println(*p) // 10
```

### Address-of and dereference

- `&x` returns the address of `x`
- `*p` dereferences pointer `p` to access the referred value

Example:

```go
x := 42
p := &x
*p = 100
fmt.Println(x) // 100
```

### Channel receive

The `<-` operator receives a value from a channel.

```go
ch := make(chan int, 1)
ch <- 7
v := <-ch
fmt.Println(v) // 7
```

## 7. Miscellaneous Operators and Expressions

Go also supports special operators and syntactic expressions.

### Indexing and slicing

- `a[i]` access element at index `i`
- `a[i:j]` slice from index `i` to `j-1`
- `a[i:j:k]` full slice expression with capacity control

Example:

```go
arr := []int{1, 2, 3, 4}
fmt.Println(arr[1])   // 2
fmt.Println(arr[1:3]) // [2 3]
```

### Composite literals and selectors

- `T{}` composite literal for arrays, slices, maps, and structs
- `x.f` selector for struct fields and package members

Example:

```go
type Point struct { X, Y int }
p := Point{X: 1, Y: 2}
fmt.Println(p.X)
```

### Channel send operator

- `ch <- value` sends `value` into channel `ch`

Example:

```go
ch := make(chan int)
go func() { ch <- 3 }()
fmt.Println(<-ch)
```

### Type assertion

Type assertion is not an operator in the same sense as arithmetic, but it uses `.(T)` syntax to extract a concrete type from an interface.

```go
var any interface{} = "hello"
str := any.(string)
fmt.Println(str)
```

## Operator Precedence

Operator precedence determines how expressions are grouped. Higher-precedence operators bind more tightly.

From highest to lowest precedence:

1. `*`, `/`, `%`, `<<`, `>>`, `&`, `&^`
2. `+`, `-`, `|`, `^`
3. `==`, `!=`, `<`, `<=`, `>`, `>=`
4. `&&`
5. `||`
6. Assignment operators

Example:

```go
x := 2 + 3*4 // 14, multiplication first
```

Use parentheses to make intent clear.

```go
x := (2 + 3) * 4
```

## Common Operator Rules in Go

- Go does not perform implicit type conversions. The operands of most operators must be the same type or one operand must be an untyped constant.
- Boolean operators only work on `bool` values.
- Bitwise operators work only on integer types and can also be used with `unsafe.Pointer` operations when appropriate.
- String concatenation uses `+`; strings cannot be compared with `<` or `>` for ordering in most cases except lexicographically.
- Assignment operators like `+=` require the variable to already be declared.

## Best Practices

- Use explicit parentheses when expressions combine many different operators.
- Prefer `:=` for local variable initialization.
- Use named constants instead of repeated literal values with operators.
- Avoid mixing signed and unsigned integers in bitwise and arithmetic operations.
- Favor clear boolean expressions and avoid deeply nested logical expressions.

## Summary

This chapter covers Go operators comprehensively: arithmetic, relational, logical, bitwise, assignment, unary, and miscellaneous operators. Understanding operator behavior and precedence makes your Go code more correct, readable, and idiomatic.
