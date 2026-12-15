# Functions

> **Level:** Beginner · **Lessons:** 10 · Part of [01.basics](../README.md)

## Goal

Functions, multiple returns, closures, recursion, defer, panic and recover.

Functions are the main building block of a Go program. Go's functions are simple but powerful: they can return several values, accept any number of arguments, be stored in variables, capture the variables around them (closures), and schedule clean-up work with `defer`. This topic covers all of that, plus `panic`, `recover` and the special `init` functions, with every edge case you are likely to hit.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Features that need a newer Go than 1.21 are marked with their version.

## Contents

- [1. Declaring functions](#1-declaring-functions)
  - [1.1 Anatomy of a function](#11-anatomy-of-a-function)
  - [1.2 What Go does not have](#12-what-go-does-not-have)
  - [1.3 Arguments are passed by value](#13-arguments-are-passed-by-value)
  - [1.4 Unused and blank parameters](#14-unused-and-blank-parameters)
  - [1.5 Function signatures and types](#15-function-signatures-and-types)
  - [1.6 A function body can be empty](#16-a-function-body-can-be-empty)
- [2. Multiple returns](#2-multiple-returns)
  - [2.1 Returning more than one value](#21-returning-more-than-one-value)
  - [2.2 The (value, error) convention](#22-the-value-error-convention)
  - [2.3 Ignoring results with the blank identifier](#23-ignoring-results-with-the-blank-identifier)
  - [2.4 Passing multiple results straight into another function](#24-passing-multiple-results-straight-into-another-function)
  - [2.5 Swapping and returning in one line](#25-swapping-and-returning-in-one-line)
- [3. Named results](#3-named-results)
  - [3.1 Giving results names](#31-giving-results-names)
  - [3.2 When to use them](#32-when-to-use-them)
  - [3.3 Gotcha: shadowed named results](#33-gotcha-shadowed-named-results)
  - [3.4 Gotcha: all or nothing](#34-gotcha-all-or-nothing)
- [4. Variadic functions](#4-variadic-functions)
  - [4.1 Accepting any number of arguments](#41-accepting-any-number-of-arguments)
  - [4.2 Rules](#42-rules)
  - [4.3 Passing a slice with `...`](#43-passing-a-slice-with-)
  - [4.4 Gotcha: a spread slice is shared, not copied](#44-gotcha-a-spread-slice-is-shared-not-copied)
  - [4.5 Gotcha: `...any` with a `[]string`](#45-gotcha-any-with-a-string)
- [5. Functions as values](#5-functions-as-values)
  - [5.1 Functions are first-class values](#51-functions-are-first-class-values)
  - [5.2 Anonymous functions (function literals)](#52-anonymous-functions-function-literals)
  - [5.3 Passing functions as arguments (callbacks)](#53-passing-functions-as-arguments-callbacks)
  - [5.4 Functions in maps: a dispatch table](#54-functions-in-maps-a-dispatch-table)
  - [5.5 Returning functions](#55-returning-functions)
  - [5.6 Edge cases: nil functions and comparison](#56-edge-cases-nil-functions-and-comparison)
- [6. Closures](#6-closures)
  - [6.1 What a closure is](#61-what-a-closure-is)
  - [6.2 Closures share the variable, not a snapshot](#62-closures-share-the-variable-not-a-snapshot)
  - [6.3 Practical closures](#63-practical-closures)
  - [6.4 Closures and loops](#64-closures-and-loops)
  - [6.5 A recursive anonymous function](#65-a-recursive-anonymous-function)
  - [6.6 Under the hood](#66-under-the-hood)
- [7. Recursion](#7-recursion)
  - [7.1 A function that calls itself](#71-a-function-that-calls-itself)
  - [7.2 Recursion on data structures](#72-recursion-on-data-structures)
  - [7.3 Exponential blow-up and memoization](#73-exponential-blow-up-and-memoization)
  - [7.4 Stack depth: Go's growable stacks](#74-stack-depth-gos-growable-stacks)
  - [7.5 Recursion vs iteration](#75-recursion-vs-iteration)
  - [7.6 Mutual recursion](#76-mutual-recursion)
- [8. defer](#8-defer)
  - [8.1 What defer does](#81-what-defer-does)
  - [8.2 Several defers run in reverse order (LIFO)](#82-several-defers-run-in-reverse-order-lifo)
  - [8.3 Arguments are evaluated immediately](#83-arguments-are-evaluated-immediately)
  - [8.4 defer runs at function exit, not block exit](#84-defer-runs-at-function-exit-not-block-exit)
  - [8.5 defer can change named results](#85-defer-can-change-named-results)
  - [8.6 Do not ignore Close errors when writing](#86-do-not-ignore-close-errors-when-writing)
  - [8.7 Edge cases](#87-edge-cases)
- [9. Panic and recover](#9-panic-and-recover)
  - [9.1 What a panic is](#91-what-a-panic-is)
  - [9.2 When to panic yourself](#92-when-to-panic-yourself)
  - [9.3 recover: catching a panic](#93-recover-catching-a-panic)
  - [9.4 Where recover does not work](#94-where-recover-does-not-work)
  - [9.5 Re-panicking and panic values](#95-re-panicking-and-panic-values)
  - [9.6 Edge case: panic(nil)](#96-edge-case-panicnil)
  - [9.7 A panic during a panic](#97-a-panic-during-a-panic)
  - [9.8 Typical places to recover](#98-typical-places-to-recover)
- [10. Init functions](#10-init-functions)
  - [10.1 What init is](#101-what-init-is)
  - [10.2 The full initialization order](#102-the-full-initialization-order)
  - [10.3 Rules and edge cases](#103-rules-and-edge-cases)
  - [10.4 Use init sparingly](#104-use-init-sparingly)
- [11. Quick reference](#11-quick-reference)
- [12. Common mistakes and gotchas](#12-common-mistakes-and-gotchas)
- [13. Summary](#13-summary)
- [14. Practice questions](#14-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. Declaring functions

### 1.1 Anatomy of a function

```text
func  name   (parameters)            result types   { body }
func  add    (a int, b int)          int            { return a + b }
```

```go
package main

import "fmt"

// greet has no parameters and no result.
func greet() {
	fmt.Println("hello")
}

// add takes two ints and returns one int.
func add(a int, b int) int {
	return a + b
}

// Consecutive parameters of the same type can share the type.
func volume(length, width, height float64) float64 {
	return length * width * height
}

func main() {
	greet()
	fmt.Println(add(2, 3))
	fmt.Println(volume(2, 3, 4))
}
```

Output:

```text
hello
5
24
```

Key rules:

- Types come **after** names: `a int`, not `int a`.
- A function that declares a result **must** end in a `return` (or a terminating statement such as `panic` or an endless `for {}`). Otherwise: `missing return`.
- Functions are declared at **package level**. You cannot declare a named function inside another function, but you can create an anonymous function there and assign it to a variable (see [section 5](#5-functions-as-values)).
- Order does not matter: `main` can call a function declared below it.
- A name starting with an **upper-case** letter (`Add`) is exported (visible to other packages); lower-case (`add`) is private to the package.

### 1.2 What Go does not have

Go deliberately leaves out several features found in other languages:

| Feature | Go's alternative |
| --- | --- |
| Default parameter values | Pass the value explicitly, use an options struct, or a variadic options pattern |
| Function overloading (same name, different parameters) | Use different names: `ParseInt`, `ParseFloat`; or generics |
| Named or keyword arguments at the call site | Pass a struct with named fields |
| Exceptions with `try/catch` | Return an `error` value; `panic` only for bugs |

```go
package main

import "fmt"

type ServerOptions struct {
	Host string
	Port int
}

func startServer(opts ServerOptions) {
	if opts.Host == "" {
		opts.Host = "localhost" // a "default" applied inside the function
	}
	if opts.Port == 0 {
		opts.Port = 8080
	}
	fmt.Printf("listening on %s:%d\n", opts.Host, opts.Port)
}

func main() {
	startServer(ServerOptions{})          // all defaults
	startServer(ServerOptions{Port: 9000}) // "named arguments" via struct fields
}
```

Output:

```text
listening on localhost:8080
listening on localhost:9000
```

### 1.3 Arguments are passed by value

Go **always** copies arguments into the function's parameters. Changing a parameter does not change the caller's variable. To let a function modify something, pass a **pointer** (see [10.pointers](../10.pointers/README.md)).

```go
package main

import "fmt"

func double(n int) {
	n *= 2 // changes the local copy only
}

func doublePtr(n *int) {
	*n *= 2 // changes the caller's variable through the pointer
}

func setFirst(s []int) {
	s[0] = 100 // the slice header is copied, but it points to the same array
}

func main() {
	x := 5
	double(x)
	fmt.Println(x)
	doublePtr(&x)
	fmt.Println(x)

	nums := []int{1, 2, 3}
	setFirst(nums)
	fmt.Println(nums)
}
```

Output:

```text
5
10
[100 2 3]
```

> **Edge case:** slices, maps, channels, pointers and functions are small values that **refer** to shared data. Copying them copies the reference, so the function can change the shared data (like `s[0] = 100`). It still cannot make the caller's slice longer with `append`; see [08.arrays-and-slices](../08.arrays-and-slices/README.md).

### 1.4 Unused and blank parameters

Unlike unused local variables, **unused parameters are allowed**. Use `_` as a name when a function must match a signature but does not need a parameter.

```go
package main

import "fmt"

func handler(_ string, code int) {
	fmt.Println("code:", code)
}

func main() {
	handler("ignored", 200)
}
```

Output:

```text
code: 200
```

### 1.5 Function signatures and types

A function's **type** (its signature) is its parameter and result types; names do not matter. `func(a, b int) int` and `func(x, y int) int` are the same type. You will use this in [section 5](#5-functions-as-values).

```go
package main

import "fmt"

func add(a, b int) int { return a + b }
func sub(x, y int) int { return x - y }

func main() {
	fmt.Printf("%T\n", add)
	fmt.Println(fmt.Sprintf("%T", add) == fmt.Sprintf("%T", sub))
}
```

Output:

```text
func(int, int) int
true
```

### 1.6 A function body can be empty

A function with no results can have an empty body `{}`. A function declared **without** a body (`func f()`) is only allowed for functions implemented outside Go, such as in assembly.

---

## 2. Multiple returns

### 2.1 Returning more than one value

Put the result types in parentheses. `return` must give a value for each one.

```go
package main

import "fmt"

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func minMax(nums []int) (int, int) {
	lo, hi := nums[0], nums[0]
	for _, n := range nums[1:] {
		lo = min(lo, n) // built-in min and max: Go 1.21+
		hi = max(hi, n)
	}
	return lo, hi
}

func main() {
	q, r := divmod(17, 5)
	fmt.Println(q, r)

	lo, hi := minMax([]int{4, 9, 1, 7})
	fmt.Println(lo, hi)
}
```

Output:

```text
3 2
1 9
```

### 2.2 The (value, error) convention

The most important use of multiple returns: a function that can fail returns its result **and** an `error` as the **last** value. The caller checks the error first. When the error is non-nil, the other results are usually zero values and should not be used.

```go
package main

import (
	"errors"
	"fmt"
)

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	for _, d := range []float64{4, 0} {
		result, err := safeDivide(10, d)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("result:", result)
	}
}
```

Output:

```text
result: 2.5
error: cannot divide by zero
```

A second common convention is **comma ok**: a `bool` as the last result says whether a value was found, as in `v, ok := m[key]`.

### 2.3 Ignoring results with the blank identifier

You must receive **all** results or none. Use `_` for the ones you do not need.

```go
package main

import (
	"fmt"
	"strconv"
)

func divmod(a, b int) (int, int) { return a / b, a % b }

func main() {
	_, r := divmod(17, 5)
	fmt.Println(r)

	n, _ := strconv.Atoi("12") // ignoring an error: only when you are sure!
	fmt.Println(n)

	divmod(1, 1) // calling and ignoring all results is allowed
}
```

Output:

```text
2
12
```

`r := divmod(17, 5)` does **not** compile: `assignment mismatch: 1 variable but divmod returns 2 values`.

### 2.4 Passing multiple results straight into another function

If `g` returns exactly the values `f` needs, you can write `f(g())`. This only works when `g()` is the **only** argument.

```go
package main

import "fmt"

func pair() (int, int)  { return 3, 4 }
func sum(a, b int) int  { return a + b }

func main() {
	fmt.Println(sum(pair()))
	fmt.Println(pair()) // Println takes ...any, so this works too
	// fmt.Println("pair:", pair()) // compile error: multiple-value pair() (value of type (int, int)) in single-value context
}
```

Output:

```text
7
3 4
```

### 2.5 Swapping and returning in one line

```go
package main

import "fmt"

func swap(a, b string) (string, string) { return b, a }

func main() {
	x, y := swap("left", "right")
	fmt.Println(x, y)
	x, y = y, x // Go evaluates the right side first, so this swaps without a temp
	fmt.Println(x, y)
}
```

Output:

```text
right left
left right
```

---

## 3. Named results

### 3.1 Giving results names

Results can have names. Named results are **declared as variables** at the start of the function, initialized to their **zero values**. A bare `return` (a "naked return") returns their current values.

```go
package main

import "fmt"

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // naked return: returns x, y
}

func stats(nums []int) (count int, total int, avg float64) {
	for _, n := range nums {
		count++
		total += n
	}
	if count == 0 {
		return // returns 0, 0, 0: the zero values
	}
	avg = float64(total) / float64(count)
	return count, total, avg // explicit values are allowed too
}

func main() {
	fmt.Println(split(17))
	fmt.Println(stats([]int{2, 4, 9}))
	fmt.Println(stats(nil))
}
```

Output:

```text
7 10
3 15 5
0 0 0
```

### 3.2 When to use them

- **Good:** to **document** what each result means when the types alone are unclear, for example `func Size() (width, height int)` instead of `(int, int)`.
- **Good:** when a **deferred function must change the result**, for example to turn a panic into an error or to wrap an error on the way out (shown in [section 8.5](#85-defer-can-change-named-results)).
- **Avoid:** naked returns in long functions. A reader must scroll up to know what is returned. Many style guides allow naked returns only in very short functions.

### 3.3 Gotcha: shadowed named results

If you redeclare a named result with `:=` in an inner block, a naked `return` in that block is a **compile error**, because the result you meant to return is hidden.

<!-- check: fail -->
```go
package main

import "strconv"

func parse(s string) (n int, err error) {
	if s != "" {
		n, err := strconv.Atoi(s) // new n and err shadow the results
		if err != nil {
			return // which err? The compiler refuses to guess.
		}
		_ = n
	}
	return
}

func main() { parse("1") }
```

The compiler reports:

```text
result parameter err not in scope at return
```

The fix: use `=` instead of `:=`, or return the values explicitly (`return n, err`).

### 3.4 Gotcha: all or nothing

Either **all** results are named or **none** are: `func f() (n int, error)` does not compile (`syntax error: missing parameter type`). Use `_` if you want to name only some: `func f() (n int, _ error)`.

---

## 4. Variadic functions

### 4.1 Accepting any number of arguments

A final parameter written `name ...T` accepts zero or more values of type `T`. Inside the function it is an ordinary slice `[]T`.

```go
package main

import "fmt"

func sum(nums ...int) int {
	fmt.Printf("%T len=%d nil=%v | ", nums, len(nums), nums == nil)
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(sum())
	fmt.Println(sum(5))
	fmt.Println(sum(1, 2, 3, 4))
}
```

Output:

```text
[]int len=0 nil=true | 0
[]int len=1 nil=false | 5
[]int len=4 nil=false | 10
```

With no arguments, the slice is `nil`. `len` and `range` work fine on a nil slice, so you rarely need to care.

### 4.2 Rules

- Only the **last** parameter can be variadic, and only one: `func f(a ...int, b string)` does not compile (`can only use ... with final parameter`).
- You can have normal parameters before it: `func log(prefix string, args ...any)`.
- `fmt.Println(a ...any)` is variadic, which is why it accepts anything.

```go
package main

import "fmt"

func logf(level string, format string, args ...any) {
	fmt.Printf("["+level+"] "+format+"\n", args...)
}

func main() {
	logf("INFO", "server started")
	logf("WARN", "disk %d%% full on %s", 91, "/dev/sda1")
}
```

Output:

```text
[INFO] server started
[WARN] disk 91% full on /dev/sda1
```

### 4.3 Passing a slice with `...`

To pass an existing slice to a variadic parameter, add `...` after it. You **cannot** mix individual values and a spread slice in the same call.

```go
package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	values := []int{10, 20, 30}
	fmt.Println(sum(values...))
	// sum(values)        // compile error: cannot use values (variable of type []int) as int value in argument to sum
	// sum(1, values...)  // compile error: too many arguments in call to sum

	more := append([]int{1}, values...) // build a new slice if you need both
	fmt.Println(sum(more...))
}
```

Output:

```text
60
61
```

### 4.4 Gotcha: a spread slice is shared, not copied

When you call `f(s...)`, Go passes **your slice itself**, not a copy. If the function modifies the elements, the caller sees the change. When you pass individual values, Go builds a new slice, so there is no sharing.

```go
package main

import "fmt"

func zeroFirst(nums ...int) {
	if len(nums) > 0 {
		nums[0] = 0
	}
}

func main() {
	s := []int{1, 2, 3}
	zeroFirst(s...)
	fmt.Println(s) // changed!

	a, b := 1, 2
	zeroFirst(a, b)
	fmt.Println(a, b) // unchanged: a new slice was created
}
```

Output:

```text
[0 2 3]
1 2
```

### 4.5 Gotcha: `...any` with a `[]string`

A `[]string` is not a `[]any`, so you cannot spread it into `...any` directly. Convert it first.

```go
package main

import "fmt"

func main() {
	words := []string{"a", "b", "c"}
	// fmt.Println(words...) // compile error: cannot use words (variable of type []string) as []any value in argument to fmt.Println

	args := make([]any, len(words))
	for i, w := range words {
		args[i] = w
	}
	fmt.Println(args...)
	fmt.Println(words) // or just print the slice itself
}
```

Output:

```text
a b c
[a b c]
```

---

## 5. Functions as values

### 5.1 Functions are first-class values

In Go, a function is a value like any other. You can assign it to a variable, pass it as an argument, return it from another function, and store it in slices, maps and struct fields.

```go
package main

import (
	"fmt"
	"strings"
)

func shout(s string) string { return strings.ToUpper(s) + "!" }

func main() {
	f := shout // no parentheses: the function itself, not a call
	fmt.Println(f("hi"))
	fmt.Printf("%T\n", f)

	var g func(string) string // zero value of a function type is nil
	fmt.Println(g == nil)
	g = strings.ToLower
	fmt.Println(g("LOUD"))
}
```

Output:

```text
HI!
func(string) string
true
loud
```

### 5.2 Anonymous functions (function literals)

A function without a name, written inline. You can call it immediately or store it.

```go
package main

import "fmt"

func main() {
	square := func(n int) int {
		return n * n
	}
	fmt.Println(square(7))

	func(msg string) { // defined and called immediately
		fmt.Println("IIFE says:", msg)
	}("hello")
}
```

Output:

```text
49
IIFE says: hello
```

### 5.3 Passing functions as arguments (callbacks)

A function that takes or returns another function is called a **higher-order function**. Give long function types a name with `type` to keep signatures readable.

```go
package main

import "fmt"

type Predicate func(int) bool

func filter(nums []int, keep Predicate) []int {
	var out []int
	for _, n := range nums {
		if keep(n) {
			out = append(out, n)
		}
	}
	return out
}

func apply(nums []int, f func(int) int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		out[i] = f(n)
	}
	return out
}

func isEven(n int) bool { return n%2 == 0 }

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(filter(nums, isEven))
	fmt.Println(filter(nums, func(n int) bool { return n > 3 }))
	fmt.Println(apply(nums, func(n int) int { return n * 10 }))
}
```

Output:

```text
[2 4 6]
[4 5 6]
[10 20 30 40 50 60]
```

The standard library uses callbacks everywhere: `slices.SortFunc`, `slices.IndexFunc`, `strings.FieldsFunc`, `http.HandleFunc` and more.

### 5.4 Functions in maps: a dispatch table

```go
package main

import "fmt"

func main() {
	ops := map[string]func(float64, float64) float64{
		"+": func(a, b float64) float64 { return a + b },
		"-": func(a, b float64) float64 { return a - b },
		"*": func(a, b float64) float64 { return a * b },
		"/": func(a, b float64) float64 { return a / b },
	}

	for _, op := range []string{"+", "*", "%"} {
		f, ok := ops[op]
		if !ok {
			fmt.Println("unknown operator", op)
			continue
		}
		fmt.Println(6, op, 3, "=", f(6, 3))
	}
}
```

Output:

```text
6 + 3 = 9
6 * 3 = 18
unknown operator %
```

### 5.5 Returning functions

```go
package main

import "fmt"

func multiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

func main() {
	double := multiplier(2)
	triple := multiplier(3)
	fmt.Println(double(5), triple(5))
}
```

Output:

```text
10 15
```

`multiplier` returns a function that remembers `factor`. That is a **closure**, explained in the next section.

### 5.6 Edge cases: nil functions and comparison

- Calling a **nil** function panics: `invalid memory address or nil pointer dereference`. Check `f != nil` before calling an optional callback.
- Functions can **only be compared with nil**. `f == g` does not compile: `invalid operation: f == g (func can only be compared to nil)`. Because of this, functions cannot be map keys.

```go
package main

import "fmt"

func run(name string, hook func(string)) {
	if hook != nil { // optional callback
		hook(name)
	}
	fmt.Println("ran", name)
}

func main() {
	run("job1", nil)
	run("job2", func(n string) { fmt.Println("before", n) })
}
```

Output:

```text
ran job1
before job2
ran job2
```

---

## 6. Closures

### 6.1 What a closure is

A **closure** is a function value that refers to variables from outside its own body. The function "closes over" those variables: it keeps them alive and can read and **change** them, even after the outer function has returned. Go captures variables **by reference**, not by copying their value.

```go
package main

import "fmt"

func counter() func() int {
	count := 0 // lives on as long as the returned function does
	return func() int {
		count++
		return count
	}
}

func main() {
	next := counter()
	fmt.Println(next(), next(), next())

	other := counter() // a brand-new, independent count
	fmt.Println(other(), next())
}
```

Output:

```text
1 2 3
1 4
```

Each call to `counter()` creates a new `count` variable, so each returned closure has its own state.

### 6.2 Closures share the variable, not a snapshot

```go
package main

import "fmt"

func main() {
	x := 1
	show := func() { fmt.Println("x =", x) }

	show()
	x = 99 // the closure sees the change: it captured the variable itself
	show()

	inc := func() { x++ }
	inc()
	fmt.Println("after inc:", x) // the closure changed the outer variable
}
```

Output:

```text
x = 1
x = 99
after inc: 100
```

If you want a snapshot, copy the value into a new variable (or a parameter) when you create the closure.

### 6.3 Practical closures

**A generator:**

```go
package main

import "fmt"

func fibGen() func() int {
	a, b := 0, 1
	return func() int {
		r := a
		a, b = b, a+b
		return r
	}
}

func main() {
	f := fibGen()
	for range 10 {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 1 2 3 5 8 13 21 34 
```

**Memoization (caching results):**

```go
package main

import "fmt"

func memoize(f func(int) int) func(int) int {
	cache := map[int]int{}
	return func(n int) int {
		if v, ok := cache[n]; ok {
			fmt.Print("(cached) ")
			return v
		}
		v := f(n)
		cache[n] = v
		return v
	}
}

func main() {
	slowSquare := func(n int) int { return n * n }
	fast := memoize(slowSquare)
	fmt.Println(fast(4))
	fmt.Println(fast(4))
}
```

Output:

```text
16
(cached) 16
```

**Middleware / decorators**: wrapping a function to add behaviour.

```go
package main

import "fmt"

func withLogging(name string, f func(int) int) func(int) int {
	return func(n int) int {
		fmt.Printf("calling %s(%d)\n", name, n)
		r := f(n)
		fmt.Printf("%s returned %d\n", name, r)
		return r
	}
}

func main() {
	double := withLogging("double", func(n int) int { return n * 2 })
	double(21)
}
```

Output:

```text
calling double(21)
double returned 42
```

### 6.4 Closures and loops

Since Go 1.22, each loop iteration has its own loop variable, so closures created in a loop capture the value of **that** iteration. In modules with `go 1.21` or older in `go.mod`, they all share one variable. See [Loop variable semantics](../06.control-flow/README.md#4-loop-variable-semantics) for the full story.

```go
package main

import "fmt"

func main() {
	var fs []func()
	for _, name := range []string{"a", "b", "c"} {
		fs = append(fs, func() { fmt.Print(name, " ") })
	}
	for _, f := range fs {
		f()
	}
	fmt.Println()
}
```

Output (Go 1.22+ semantics):

```text
a b c 
```

### 6.5 A recursive anonymous function

An anonymous function cannot refer to itself by name, because the name does not exist yet when the right-hand side is compiled. Declare the variable first, then assign.

```go
package main

import "fmt"

func main() {
	var fact func(int) int // declare first
	fact = func(n int) int {
		if n <= 1 {
			return 1
		}
		return n * fact(n-1) // now fact is in scope
	}
	fmt.Println(fact(5))
}
```

Output:

```text
120
```

Writing `fact := func(n int) int { ... fact(n-1) ... }` fails with `undefined: fact`.

### 6.6 Under the hood

When a closure captures a variable that outlives the function call, the compiler moves that variable to the **heap** ("escape analysis"). This is automatic and safe, but it means a small allocation. You can see the compiler's decision with `go build -gcflags=-m`. You do not need to worry about it for normal code.

---

## 7. Recursion

### 7.1 A function that calls itself

Every recursive function needs a **base case** that stops the recursion and a **recursive case** that moves towards the base case.

```go
package main

import "fmt"

func factorial(n int) int {
	if n <= 1 { // base case
		return 1
	}
	return n * factorial(n-1) // recursive case: smaller problem
}

func sumDigits(n int) int {
	if n < 10 {
		return n
	}
	return n%10 + sumDigits(n/10)
}

func reverse(s string) string {
	r := []rune(s)
	if len(r) <= 1 {
		return s
	}
	return reverse(string(r[1:])) + string(r[0])
}

func main() {
	fmt.Println(factorial(5), factorial(0))
	fmt.Println(sumDigits(98765))
	fmt.Println(reverse("héllo"))
}
```

Output:

```text
120 1
35
olléh
```

### 7.2 Recursion on data structures

Recursion fits naturally with tree-shaped data, like nested folders or JSON.

```go
package main

import "fmt"

type Node struct {
	Name     string
	Children []Node
}

func printTree(n Node, depth int) {
	fmt.Printf("%*s%s\n", depth*2, "", n.Name)
	for _, c := range n.Children {
		printTree(c, depth+1)
	}
}

func count(n Node) int {
	total := 1
	for _, c := range n.Children {
		total += count(c)
	}
	return total
}

func main() {
	root := Node{"root", []Node{
		{"src", []Node{{"main.go", nil}, {"util.go", nil}}},
		{"README.md", nil},
	}}
	printTree(root, 0)
	fmt.Println("nodes:", count(root))
}
```

Output:

```text
root
  src
    main.go
    util.go
  README.md
nodes: 5
```

### 7.3 Exponential blow-up and memoization

Naive recursive Fibonacci calls itself twice per step and repeats the same work exponentially. Caching results fixes it.

```go
package main

import "fmt"

var calls int

func fibSlow(n int) int {
	calls++
	if n < 2 {
		return n
	}
	return fibSlow(n-1) + fibSlow(n-2)
}

func fibMemo(n int, memo map[int]int) int {
	calls++
	if n < 2 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	memo[n] = fibMemo(n-1, memo) + fibMemo(n-2, memo)
	return memo[n]
}

func main() {
	fmt.Println(fibSlow(25), "calls:", calls)
	calls = 0
	fmt.Println(fibMemo(25, map[int]int{}), "calls:", calls)
}
```

Output:

```text
75025 calls: 242785
75025 calls: 49
```

### 7.4 Stack depth: Go's growable stacks

Each recursive call uses stack space. Go starts every goroutine with a small stack (a few KiB) that **grows automatically**, so recursion that is millions of levels deep works. The limit is 1 GB on 64-bit systems by default. Infinite recursion eventually crashes the whole program with a fatal error that **cannot be recovered**:

```text
runtime: goroutine stack exceeds 1000000000-byte limit
fatal error: stack overflow
```

```go
package main

import "fmt"

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func main() {
	fmt.Println(depth(1_000_000)) // a million levels deep is fine in Go
}
```

Output:

```text
1000000
```

> **Note:** Go does **not** do tail-call optimization. A recursive call in tail position still uses a stack frame. For very deep or unbounded problems, use a loop instead.

### 7.5 Recursion vs iteration

Any recursion can be rewritten as a loop (often with an explicit stack). Use recursion when it makes the code clearer (trees, divide and conquer, backtracking); use loops for simple linear repetition.

```go
package main

import "fmt"

func factorialLoop(n int) int {
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

func main() {
	fmt.Println(factorialLoop(10))
	fmt.Println(factorialLoop(21)) // overflow! int64 holds at most 20!
}
```

Output:

```text
3628800
-4249290049419214848
```

> **Edge case:** integer overflow does not panic in Go; the value wraps around silently. `21!` does not fit in `int64`. Use `math/big` for large numbers.

### 7.6 Mutual recursion

Two functions can call each other. Since declaration order does not matter at package level, no forward declarations are needed.

```go
package main

import "fmt"

func isEven(n int) bool {
	if n == 0 {
		return true
	}
	return isOdd(n - 1)
}

func isOdd(n int) bool {
	if n == 0 {
		return false
	}
	return isEven(n - 1)
}

func main() {
	fmt.Println(isEven(10), isOdd(7), isEven(3))
}
```

Output:

```text
true true false
```

---

## 8. defer

### 8.1 What defer does

`defer` schedules a function call to run **just before the surrounding function returns**, no matter how it returns: normally, through an early `return`, or because of a panic. It is Go's tool for clean-up: closing files, unlocking mutexes, finishing timers.

```go
package main

import "fmt"

func main() {
	fmt.Println("start")
	defer fmt.Println("deferred: runs last")
	fmt.Println("end of main body")
}
```

Output:

```text
start
end of main body
deferred: runs last
```

The classic pattern is to defer the clean-up right after acquiring the resource, so you cannot forget it:

```go
package main

import (
	"fmt"
	"os"
)

func writeNote(path, text string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close() // runs however we leave this function

	_, err = f.WriteString(text)
	return err
}

func main() {
	path := os.TempDir() + "/note.txt"
	fmt.Println(writeNote(path, "hello"))
	data, _ := os.ReadFile(path)
	fmt.Println(string(data))
	os.Remove(path)
}
```

Output:

```text
<nil>
hello
```

### 8.2 Several defers run in reverse order (LIFO)

Deferred calls are pushed on a stack: the **last** one deferred runs **first**. This matches the natural order of clean-up (release things in the reverse order you acquired them).

```go
package main

import "fmt"

func main() {
	for i := range 3 {
		defer fmt.Println("deferred", i)
	}
	fmt.Println("loop done")
}
```

Output:

```text
loop done
deferred 2
deferred 1
deferred 0
```

### 8.3 Arguments are evaluated immediately

The deferred **function and its arguments are evaluated when the `defer` statement runs**, not when the call happens. Only the call itself is delayed. To see a later value, use a closure.

```go
package main

import "fmt"

func main() {
	x := 1
	defer fmt.Println("argument captured at defer time:", x)
	defer func() {
		fmt.Println("closure reads x at the end:", x)
	}()
	x = 42
}
```

Output:

```text
closure reads x at the end: 42
argument captured at defer time: 1
```

A practical use: timing a function. `time.Now()` is evaluated immediately, and the subtraction happens at the end.

```go
package main

import (
	"fmt"
	"time"
)

func timer(name string) func() {
	start := time.Now()
	return func() {
		elapsed := time.Since(start)
		fmt.Println(name, "took less than 1s:", elapsed < time.Second)
	}
}

func work() {
	defer timer("work")() // note the () at the end: call timer now, defer its result
	time.Sleep(10 * time.Millisecond)
}

func main() {
	work()
}
```

Output:

```text
work took less than 1s: true
```

### 8.4 defer runs at function exit, not block exit

A deferred call waits for the **function** to return, not the end of the `{}` block or loop iteration. Deferring inside a long loop keeps every resource open until the function ends. Move the body into its own function instead.

```go
package main

import "fmt"

type resource struct{ id int }

func open(id int) *resource { fmt.Println("open", id); return &resource{id} }
func (r *resource) Close()  { fmt.Println("close", r.id) }

func bad() {
	for i := range 3 {
		r := open(i)
		defer r.Close() // all three stay open until bad() returns
	}
	fmt.Println("bad: loop finished")
}

func good() {
	for i := range 3 {
		func() { // each iteration is its own function call
			r := open(i)
			defer r.Close()
		}()
	}
	fmt.Println("good: loop finished")
}

func main() {
	bad()
	good()
}
```

Output:

```text
open 0
open 1
open 2
bad: loop finished
close 2
close 1
close 0
open 0
close 0
open 1
close 1
open 2
close 2
good: loop finished
```

### 8.5 defer can change named results

A deferred closure runs **after** the `return` statement has set the result values but **before** the function actually returns to the caller. If the results are named, the closure can read and change them.

```go
package main

import (
	"errors"
	"fmt"
)

func triple() (n int) {
	defer func() { n *= 3 }()
	return 5 // sets n = 5, then the deferred closure makes it 15
}

func withContext(name string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", name, err) // wrap every error on the way out
		}
	}()
	return errors.New("disk full")
}

func main() {
	fmt.Println(triple())
	fmt.Println(withContext("saving report"))
}
```

Output:

```text
15
saving report: disk full
```

With an **unnamed** result, the deferred function cannot change what is returned.

### 8.6 Do not ignore Close errors when writing

`defer f.Close()` ignores the error from `Close`. For a file you only **read**, that is fine. For a file you **write**, `Close` may be the moment the data is flushed to disk, so its error matters. Use a named result to capture it:

```go
package main

import (
	"fmt"
	"os"
)

func save(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr // report Close's error only if nothing else failed
		}
	}()
	_, err = f.Write(data)
	return err
}

func main() {
	path := os.TempDir() + "/save.txt"
	fmt.Println(save(path, []byte("ok")))
	os.Remove(path)
}
```

Output:

```text
<nil>
```

### 8.7 Edge cases

- **Deferring a nil function** panics, but only when the function exits, not at the `defer` line.
- **`os.Exit` skips deferred calls**, and so does `log.Fatal` (it calls `os.Exit(1)`).
- **`defer` with a method value** evaluates the receiver immediately: `defer obj.Close()` uses the `obj` value at that moment.
- **`runtime.Goexit`** runs deferred calls of the goroutine before stopping it.
- **Cost:** since Go 1.14, `defer` is nearly free in most cases ("open-coded defers"). Use it freely for correctness.
- **Deferred calls in `main`** run when `main` returns, but not when the program is ended by `os.Exit` or by a panic in another goroutine.

---

## 9. Panic and recover

### 9.1 What a panic is

A **panic** stops the normal flow of the current goroutine. Go then runs the deferred calls of each function on the way up the call stack. If nothing recovers, the program crashes, prints the panic value and a stack trace, and exits with code **2**.

Panics come from two places:

1. **Runtime errors:** index out of range, nil pointer dereference, division by an integer zero, failed type assertion, writing to a nil map, closing a closed channel, and so on.
2. **Calling `panic(value)` yourself**, with any value (usually a string or an error).

<!-- check: panic -->
```go
package main

import "fmt"

func main() {
	defer fmt.Println("deferred calls still run during a panic")

	nums := []int{1, 2, 3}
	i := 5
	fmt.Println(nums[i])
}
```

Output (stderr, the stack trace is shortened):

```text
deferred calls still run during a panic
panic: runtime error: index out of range [5] with length 3

goroutine 1 [running]:
main.main()
	.../main.go:10 +0x...
exit status 2
```

Common runtime panic messages you will see:

| Cause | Message |
| --- | --- |
| `s[5]` on a short slice | `runtime error: index out of range [5] with length 3` |
| `s[2:1]` | `runtime error: slice bounds out of range [2:1]` |
| `var p *T; p.x` | `runtime error: invalid memory address or nil pointer dereference` |
| `a / b` with `b == 0` (integers) | `runtime error: integer divide by zero` |
| `var m map[string]int; m["a"] = 1` | `assignment to entry in nil map` |
| `x.(string)` when `x` holds an `int` | `interface conversion: interface {} is int, not string` |

### 9.2 When to panic yourself

**Errors are for expected problems** (a missing file, bad user input, a network timeout): return an `error`.
**Panics are for bugs and impossible states**: a programmer mistake that should never happen in a correct program.

Good uses of `panic`:

- A function's documented precondition was violated (like `regexp.MustCompile` with an invalid pattern written in your source code).
- Setup at program start fails in a way that makes running meaningless.
- An "unreachable" `default` case in a `switch` was reached.

By convention, functions that panic instead of returning an error have names starting with `Must`.

```go
package main

import (
	"fmt"
	"strconv"
)

func MustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("MustAtoi(%q): %v", s, err))
	}
	return n
}

func main() {
	fmt.Println(MustAtoi("42"))
}
```

Output:

```text
42
```

### 9.3 recover: catching a panic

`recover()` stops a panic and returns the value passed to `panic`. It **only works when called directly inside a deferred function**. Anywhere else, or when there is no panic, it returns `nil`.

```go
package main

import "fmt"

func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r) // turn the panic into an error
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))
	fmt.Println("program keeps running")
}
```

Output:

```text
5 <nil>
0 recovered: runtime error: integer divide by zero
program keeps running
```

How it works step by step:

1. `a / b` panics.
2. Go starts unwinding and runs `safeDivide`'s deferred function.
3. `recover()` returns the panic value and the panic stops.
4. The deferred function sets the named result `err`.
5. `safeDivide` returns normally to `main` with `result` at its zero value and the new `err`.

This is why **recovering requires named results** if you want to return something meaningful.

### 9.4 Where recover does not work

```go
package main

import "fmt"

func helper() {
	if r := recover(); r != nil { // NOT called directly by the deferred function
		fmt.Println("helper recovered", r)
	}
}

func tryIndirect() {
	defer func() {
		helper() // recover inside a nested call returns nil
	}()
	panic("indirect")
}

func tryDirect() {
	defer helper() // helper IS the deferred function, so its recover works
	panic("direct")
}

func main() {
	tryDirect()

	defer func() {
		fmt.Println("main recovered:", recover())
	}()
	tryIndirect()
}
```

Output:

```text
helper recovered direct
main recovered: indirect
```

Other rules:

- `recover()` outside of a panic returns `nil` and does nothing.
- A panic in **another goroutine** cannot be recovered from here. Each goroutine must recover its own panics; an unrecovered panic in any goroutine crashes the entire program.
- Fatal runtime errors such as **stack overflow**, **out of memory** and **concurrent map writes** are not panics and cannot be recovered.

### 9.5 Re-panicking and panic values

`panic` accepts any value. After recovering you can inspect it, and re-panic if you cannot handle it.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrBadInput = errors.New("bad input")

func process(kind string) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if e, ok := r.(error); ok && errors.Is(e, ErrBadInput) {
			err = e // expected kind of panic: convert to an error
			return
		}
		panic(r) // anything else: re-panic, let it crash
	}()

	switch kind {
	case "bad":
		panic(ErrBadInput)
	case "bug":
		panic("unexpected state")
	}
	return nil
}

func main() {
	fmt.Println(process("ok"))
	fmt.Println(process("bad"))

	defer func() { fmt.Println("outer caught:", recover()) }()
	process("bug")
}
```

Output:

```text
<nil>
bad input
outer caught: unexpected state
```

### 9.6 Edge case: panic(nil)

Before Go 1.21, `panic(nil)` made `recover()` return `nil`, so you could not tell it apart from "no panic". Since Go 1.21 (with `go 1.21` or later in `go.mod`), `panic(nil)` becomes a `*runtime.PanicNilError`.

```go
package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Printf("%T: %v\n", r, r)
	}()
	panic(nil)
}
```

Output:

```text
*runtime.PanicNilError: runtime error: panic called with nil argument
```

### 9.7 A panic during a panic

If a deferred function panics while another panic is in progress, the new panic replaces the old one, and the crash report lists both. `recover` returns the newest value.

```go
package main

import "fmt"

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	defer func() { panic("second") }()
	panic("first")
}
```

Output:

```text
recovered: second
```

### 9.8 Typical places to recover

- A web server recovers in each request handler so one bad request does not kill the server (the `net/http` package already does this for handlers).
- A worker pool recovers in each goroutine and reports the failure.
- A parser uses `panic` internally to unwind deeply nested calls, then `recover`s at its public entry point and returns an `error`. Panics should not cross package boundaries.

---

## 10. Init functions

### 10.1 What init is

A package can declare functions named `init` with no parameters and no results. Go runs them **automatically, once**, after all package-level variables are initialized and before `main` starts.

```go
package main

import "fmt"

var config = loadConfig() // package variables are initialized first

func loadConfig() string {
	fmt.Println("1. package variable initialized")
	return "prod"
}

func init() {
	fmt.Println("2. first init, config =", config)
}

func init() { // more than one init is allowed, even in the same file
	fmt.Println("3. second init")
}

func main() {
	fmt.Println("4. main")
}
```

Output:

```text
1. package variable initialized
2. first init, config = prod
3. second init
4. main
```

### 10.2 The full initialization order

1. **Imported packages first**, recursively. Each package is initialized only **once**, even if it is imported by many packages.
2. Within a package, **package-level variables** in dependency order: a variable that depends on another is initialized after it, regardless of where it appears in the source.
3. Then all **`init` functions**, in the order they appear: files are presented to the compiler sorted by file name, and within a file from top to bottom.
4. Finally, `main.main` runs (only for package `main`).

```go
package main

import "fmt"

var a = b + 1 // depends on b, so b is initialized first even though it is declared later
var b = f()

func f() int {
	fmt.Println("initializing b")
	return 10
}

func main() {
	fmt.Println(a, b)
}
```

Output:

```text
initializing b
11 10
```

### 10.3 Rules and edge cases

- `init` takes no arguments and returns nothing.
- You **cannot call** `init` yourself or refer to it: `init()` in your code gives `undefined: init`.
- Many `init` functions can exist in one package and even one file.
- `init` runs in a single goroutine, before `main`; it can start goroutines, but avoid long work there.
- A **blank import** `import _ "some/pkg"` imports a package only to run its `init` functions. This is how database drivers and image formats register themselves:

```go
import (
	"database/sql"
	_ "github.com/lib/pq" // its init() registers the "postgres" driver
)
```

### 10.4 Use init sparingly

`init` makes code harder to test and reason about: it runs implicitly, its order across files is easy to forget, and it cannot return an error. Prefer:

- Initializing variables directly: `var cache = map[string]int{}`.
- Explicit setup functions called from `main` that return errors.

Good uses of `init`: registering plugins or drivers, precomputing lookup tables, and checking invariants that must hold before anything else runs.

---

## 11. Quick reference

| Concept | Syntax |
| --- | --- |
| Declare a function | `func name(a int, b string) (int, error) { ... }` |
| Shared parameter types | `func f(x, y int)` |
| Multiple results | `return a, b` / `q, r := divmod(7, 2)` |
| Ignore a result | `_, err := f()` |
| Named results + naked return | `func f() (n int, err error) { ...; return }` |
| Variadic parameter | `func sum(nums ...int)` |
| Spread a slice | `sum(s...)` |
| Function type | `type Op func(int, int) int` |
| Anonymous function | `f := func(x int) int { return x * 2 }` |
| Immediately invoked | `func() { ... }()` |
| Closure | a function literal that uses outer variables |
| Recursive literal | `var f func(int) int; f = func(n int) int { ... f(n-1) ... }` |
| Defer | `defer f.Close()` (LIFO, args evaluated now) |
| Change result in defer | named result + `defer func() { err = ... }()` |
| Panic | `panic("message")` or `panic(err)` |
| Recover | `defer func() { if r := recover(); r != nil { ... } }()` |
| Package init | `func init() { ... }` |
| Import for side effects | `import _ "path/to/pkg"` |

## 12. Common mistakes and gotchas

1. **Expecting a parameter change to affect the caller.** Go passes copies; use a pointer.
2. **Assigning one variable from a two-result function** (`v := f()`): compile error.
3. **Naked returns in long functions** make code hard to read.
4. **Shadowing a named result with `:=`** then using a naked `return`: compile error.
5. **Spreading a slice into a variadic function and modifying it**: the caller's slice changes.
6. **Spreading `[]string` into `...any`**: not allowed; convert to `[]any` first.
7. **Calling a nil function value**: panics.
8. **Comparing function values** (`f == g`): compile error. Only `f == nil` works.
9. **Forgetting that closures capture variables, not values.** Later changes are visible inside the closure.
10. **Missing base case in recursion**, causing an unrecoverable stack overflow.
11. **`defer` inside a loop** keeps resources open until the function ends.
12. **Expecting deferred arguments to be read at the end.** They are evaluated at the `defer` line; use a closure.
13. **Forgetting the trailing `()` in `defer timer()()`** pattern, or adding it by mistake.
14. **Calling `recover` outside a deferred function**, or in a helper called by one: it returns `nil`.
15. **Using panic for ordinary errors.** Return an `error` instead.
16. **Expecting `recover` to catch a panic in another goroutine.** It cannot.
17. **`os.Exit` and `log.Fatal` skip deferred functions.**
18. **Doing heavy or failing work in `init`**, which cannot return an error.

## 13. Summary

- Functions are declared with `func`, parameters are copied, types come after names, and there are no default parameters or overloading.
- Functions can return multiple values; `(result, error)` is the standard shape.
- Named results start at zero values, enable naked returns, and let deferred code change the result.
- Variadic parameters (`...T`) become a slice; spread a slice with `s...` (it is shared, not copied).
- Functions are values: store them, pass them, return them, compare them only with `nil`.
- Closures capture variables by reference and keep them alive; they power generators, counters, middleware and memoization.
- Recursion needs a base case; Go stacks grow up to 1 GB but there is no tail-call optimization.
- `defer` runs calls at function exit in LIFO order, evaluates arguments immediately, and is the standard clean-up tool.
- `panic` is for bugs; `recover` in a deferred function stops a panic in the same goroutine.
- `init` functions run automatically after package variables and before `main`; use them sparingly.

## 14. Practice questions

1. Write `func stats(nums ...float64) (min, max, mean float64, err error)` that returns an error for an empty input.
2. What does this print? `x := 1; defer fmt.Println(x); x++; defer fmt.Println(x)`
3. Write a function `compose(f, g func(int) int) func(int) int` that returns `x -> f(g(x))`.
4. Write a closure-based `idGen(prefix string) func() string` that returns `user-1`, `user-2`, ...
5. Why does `fmt.Println("result:", divmod(7, 2))` fail to compile, while `fmt.Println(divmod(7, 2))` works?
6. Write a recursive function that returns all permutations of a string's characters. How many are there for `"abcd"`?
7. Rewrite a function that opens 100 files in a loop with `defer f.Close()` so each file is closed before the next one is opened.
8. Write `func try(f func()) (err error)` that runs `f` and converts any panic into an error.
9. Why does `recover()` inside a helper function called from a deferred closure return `nil`?
10. Two files in the same package, `a.go` and `b.go`, each have an `init`. Which runs first? What if they are renamed `z.go` and `b.go`?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 06.control-flow](../06.control-flow/README.md) | [↑ 01.basics](../README.md) | [08.arrays-and-slices →](../08.arrays-and-slices/README.md)
