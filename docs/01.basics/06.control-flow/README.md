# Control flow

> **Level:** Beginner · **Lessons:** 6 · Part of [01.basics](../README.md)

## Goal

if, for, range, switch and labelled loops.

Go keeps control flow small on purpose. There is **one** loop keyword (`for`), an `if` that can declare its own variables, a `switch` that does not fall through by default, and `break`, `continue`, labels and `goto` for the rare cases where you need to jump. This topic covers every form of each one, the Go 1.22 changes to loops (range over integers and per-iteration loop variables), the Go 1.23 range-over-function iterators, and the gotchas that trip up people coming from other languages.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Features that need a newer Go than 1.21 are marked with their version.

## Contents

- [1. if and else](#1-if-and-else)
  - [1.1 The basic form](#11-the-basic-form)
  - [1.2 The if with a short statement](#12-the-if-with-a-short-statement)
  - [1.3 Early return instead of else](#13-early-return-instead-of-else)
  - [1.4 Combining conditions](#14-combining-conditions)
  - [1.5 Shadowing inside if (a classic bug)](#15-shadowing-inside-if-a-classic-bug)
- [2. for loops](#2-for-loops)
  - [2.1 The three-part loop](#21-the-three-part-loop)
  - [2.2 The while-style loop](#22-the-while-style-loop)
  - [2.3 The infinite loop](#23-the-infinite-loop)
  - [2.4 Edge cases with loop conditions](#24-edge-cases-with-loop-conditions)
- [3. range and range over int](#3-range-and-range-over-int)
  - [3.1 Slices and arrays](#31-slices-and-arrays)
  - [3.2 The value is a copy](#32-the-value-is-a-copy)
  - [3.3 The range expression is evaluated once](#33-the-range-expression-is-evaluated-once)
  - [3.4 Strings: range gives runes, not bytes](#34-strings-range-gives-runes-not-bytes)
  - [3.5 Maps: random order](#35-maps-random-order)
  - [3.6 Range over an integer (Go 1.22+)](#36-range-over-an-integer-go-122)
  - [3.7 Range over channels](#37-range-over-channels)
  - [3.8 Range over functions (Go 1.23+)](#38-range-over-functions-go-123)
- [4. Loop variable semantics](#4-loop-variable-semantics)
  - [4.1 What changed in Go 1.22](#41-what-changed-in-go-122)
  - [4.2 The old behaviour still exists: it depends on go.mod](#42-the-old-behaviour-still-exists-it-depends-on-gomod)
  - [4.3 What per-iteration variables mean in a three-part loop](#43-what-per-iteration-variables-mean-in-a-three-part-loop)
  - [4.4 What did not change](#44-what-did-not-change)
- [5. switch](#5-switch)
  - [5.1 The expression switch](#51-the-expression-switch)
  - [5.2 switch with an init statement](#52-switch-with-an-init-statement)
  - [5.3 The tagless switch: a cleaner if/else chain](#53-the-tagless-switch-a-cleaner-ifelse-chain)
  - [5.4 Cases are evaluated lazily, top to bottom, left to right](#54-cases-are-evaluated-lazily-top-to-bottom-left-to-right)
  - [5.5 fallthrough](#55-fallthrough)
  - [5.6 Duplicate cases, types and empty cases](#56-duplicate-cases-types-and-empty-cases)
  - [5.7 break inside a switch](#57-break-inside-a-switch)
  - [5.8 Type switch (preview)](#58-type-switch-preview)
- [6. break, continue, labels and goto](#6-break-continue-labels-and-goto)
  - [6.1 break and continue](#61-break-and-continue)
  - [6.2 Labels: breaking out of nested loops](#62-labels-breaking-out-of-nested-loops)
  - [6.3 goto](#63-goto)
- [7. Quick reference](#7-quick-reference)
- [8. Common mistakes and gotchas](#8-common-mistakes-and-gotchas)
- [9. Summary](#9-summary)
- [10. Practice questions](#10-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. if and else

### 1.1 The basic form

```go
package main

import "fmt"

func main() {
	temp := 31

	if temp > 30 {
		fmt.Println("hot")
	} else if temp > 15 {
		fmt.Println("warm")
	} else {
		fmt.Println("cold")
	}
}
```

Output:

```text
hot
```

The rules are strict and simple:

- **No parentheses** around the condition. `if (x > 1)` compiles, but `gofmt` removes the parentheses.
- **Braces are required**, even for a one-line body. There is no `if x > 1 return`.
- The opening brace `{` must be on the **same line** as `if`. Go inserts semicolons at line ends, so a brace on the next line is a syntax error.
- `else` must be on the same line as the closing `}` of the previous block: `} else {`.
- The condition must be a **`bool`**. Go has no "truthy" values: `if 1`, `if ptr` or `if str` do not compile.

<!-- check: fail -->
```go
package main

func main() {
	n := 1
	if n {
	}
}
```

The block above fails to compile with:

```text
non-boolean condition in if statement
```

Write `if n != 0`, `if ptr != nil` or `if s != ""` instead.

### 1.2 The if with a short statement

`if` can run a short statement before the condition, separated by `;`. Variables declared there exist **only** inside the `if`, `else if` and `else` blocks. This keeps helper variables out of the surrounding scope.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	if n, err := strconv.Atoi("42"); err != nil {
		fmt.Println("bad number:", err)
	} else if n%2 == 0 {
		fmt.Println(n, "is even") // n and err are visible in every branch
	} else {
		fmt.Println(n, "is odd")
	}
	// fmt.Println(n) // compile error: undefined: n
}
```

Output:

```text
42 is even
```

This `if v, err := f(); err != nil` shape is the most common line in Go code. You will see it everywhere with errors and with the "comma ok" idiom for maps:

```go
package main

import "fmt"

func main() {
	ages := map[string]int{"ana": 30}

	if age, ok := ages["ana"]; ok {
		fmt.Println("ana is", age)
	}
	if _, ok := ages["bob"]; !ok {
		fmt.Println("bob not found")
	}
}
```

Output:

```text
ana is 30
bob not found
```

### 1.3 Early return instead of else

Idiomatic Go handles the error or special case first and **returns early**, so the main logic stays unindented. When an `if` block ends in `return`, `break`, `continue` or `panic`, drop the `else`.

```go
package main

import (
	"errors"
	"fmt"
)

// Nested style: harder to read
func divideNested(a, b int) (int, error) {
	if b != 0 {
		return a / b, nil
	} else {
		return 0, errors.New("divide by zero")
	}
}

// Idiomatic style: guard clause, then the happy path
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

func main() {
	fmt.Println(divideNested(10, 2))
	fmt.Println(divide(10, 0))
}
```

Output:

```text
5 <nil>
0 divide by zero
```

### 1.4 Combining conditions

Use `&&` (and), `||` (or) and `!` (not). They **short-circuit**: the right side is evaluated only if needed. That makes guards like `p != nil && p.x > 0` safe.

```go
package main

import "fmt"

func check(name string) bool {
	fmt.Println("checking", name)
	return true
}

func main() {
	var p *struct{ x int }

	if p != nil && p.x > 0 { // p.x is never evaluated, so no nil-pointer panic
		fmt.Println("positive")
	}

	if true || check("right") { // right side skipped
		fmt.Println("short-circuited ||")
	}
	if false && check("right") { // right side skipped
	}
	age := 20
	if age >= 18 && !(age > 65) {
		fmt.Println("working age")
	}
}
```

Output:

```text
short-circuited ||
working age
```

### 1.5 Shadowing inside if (a classic bug)

A `:=` in the short statement creates **new** variables that hide outer variables of the same name. Assigning to the inner one does not change the outer one.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var n int
	var err error

	if n, err := strconv.Atoi("7"); err == nil { // NEW n and err, only inside the if
		fmt.Println("inside:", n)
	}
	fmt.Println("outside:", n, err) // outer n was never set

	if n, err = strconv.Atoi("7"); err == nil { // = assigns to the outer variables
		fmt.Println("inside:", n)
	}
	fmt.Println("outside:", n, err)
}
```

Output:

```text
inside: 7
outside: 0 <nil>
inside: 7
outside: 7 <nil>
```

The `shadow` analyzer from `golang.org/x/tools` can warn about this; the simplest defence is to notice every `:=` and ask "is this a new variable?".

---

## 2. for loops

Go has only one loop keyword, `for`. It covers four shapes:

| Shape | Looks like | Same as in other languages |
| --- | --- | --- |
| Three-part | `for i := 0; i < n; i++ { }` | C-style `for` |
| Condition only | `for x < 100 { }` | `while` |
| Infinite | `for { }` | `while (true)` |
| Range | `for i, v := range xs { }` | `foreach` |

### 2.1 The three-part loop

`for init; condition; post { }`. The init runs once, the condition is checked **before** every iteration, and the post statement runs **after** every iteration.

```go
package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	for i := 10; i > 0; i -= 3 { // count down by 3
		fmt.Print(i, " ")
	}
	fmt.Println()

	for i, j := 0, 5; i < j; i, j = i+1, j-1 { // two variables with parallel assignment
		fmt.Print(i, "-", j, " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 2 3 4 
10 7 4 1 
0-5 1-4 2-3 
```

Things to know:

- `i++` and `i--` are **statements**, not expressions. `x := i++` and `for i := 0; i < n; i = i++` do not work. There is no `++i`.
- You cannot write `i++, j--` in the post statement. Use a parallel assignment: `i, j = i+1, j-1`.
- All three parts are optional: `for ; i < 5; { }` is legal, and `gofmt` rewrites it to `for i < 5 { }`.
- Variables declared in the init exist only inside the loop.

### 2.2 The while-style loop

Leave out init and post, and `for` becomes a `while`.

```go
package main

import "fmt"

func main() {
	n := 27
	steps := 0
	for n != 1 { // Collatz sequence
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	fmt.Println("steps:", steps)
}
```

Output:

```text
steps: 111
```

### 2.3 The infinite loop

`for { }` loops forever. You leave it with `break`, `return`, `panic` or `os.Exit`. It is the natural shape for servers, game loops, retry loops and "read until done" loops.

```go
package main

import "fmt"

func main() {
	attempt := 0
	for {
		attempt++
		fmt.Println("attempt", attempt)
		if attempt == 3 {
			break
		}
	}
	fmt.Println("done after", attempt)
}
```

Output:

```text
attempt 1
attempt 2
attempt 3
done after 3
```

> **Edge case:** a function whose last statement is `for { }` without a `break` needs no `return` at the end. The compiler knows the loop never ends normally, so code after it is unreachable.

### 2.4 Edge cases with loop conditions

- **Off-by-one:** `i <= len(s)` instead of `i < len(s)` reads one past the end and panics with `index out of range`.
- **Unsigned countdown:** with `var i uint`, the condition `i >= 0` is always true, and `i--` from `0` wraps around to the maximum value. The loop never ends.
- **Float counters:** `for x := 0.0; x != 1.0; x += 0.1` never stops, because `0.1` cannot be represented exactly and `x` skips past `1.0`. Use an integer counter and compute the float.
- **Changing the bound inside the loop:** the condition is re-evaluated every time, so `for i := 0; i < len(s); i++ { s = append(s, x) }` never ends.

```go
package main

import "fmt"

func main() {
	var u uint8 = 0
	u-- // wraps around
	fmt.Println(u)

	count := 0
	for x := 0.0; x < 1.0; x += 0.1 {
		count++
	}
	fmt.Println("iterations:", count) // you might expect 10
}
```

Output:

```text
255
iterations: 11
```

---

## 3. range and range over int

`range` iterates over the elements of a collection. What it yields depends on what you range over:

| Range expression | First value | Second value | Notes |
| --- | --- | --- | --- |
| array, pointer to array, slice | index `int` | element (a **copy**) | |
| string | **byte** index of each rune | `rune` | decodes UTF-8 |
| map | key | value | **random order** |
| channel | element | (none) | until the channel is closed |
| integer `n` (Go 1.22+) | `0` to `n-1` | (none) | |
| function iterator (Go 1.23+) | depends on the function | depends | `iter.Seq`, `iter.Seq2` |

### 3.1 Slices and arrays

```go
package main

import "fmt"

func main() {
	fruits := []string{"apple", "banana", "cherry"}

	for i, f := range fruits { // index and value
		fmt.Println(i, f)
	}
	for i := range fruits { // index only
		fmt.Print(i, " ")
	}
	fmt.Println()
	for _, f := range fruits { // value only: use the blank identifier for the index
		fmt.Print(f, " ")
	}
	fmt.Println()
	for range fruits { // neither: just repeat len(fruits) times
		fmt.Print("* ")
	}
	fmt.Println()
}
```

Output:

```text
0 apple
1 banana
2 cherry
0 1 2 
apple banana cherry 
* * * 
```

### 3.2 The value is a copy

The second variable is a **copy** of the element. Changing it does not change the slice. To modify elements, assign through the index.

```go
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3}

	for _, n := range nums {
		n *= 10 // changes the copy only
	}
	fmt.Println(nums)

	for i := range nums {
		nums[i] *= 10 // changes the slice
	}
	fmt.Println(nums)

	type point struct{ x, y int }
	pts := []point{{1, 1}, {2, 2}}
	for i := range pts {
		p := &pts[i] // pointer to the real element
		p.x = 0
	}
	fmt.Println(pts)
}
```

Output:

```text
[1 2 3]
[10 20 30]
[{0 1} {0 2}]
```

> **Performance note:** ranging with a value copies each element. For a slice of big structs, `for i := range s` and `s[i].field` avoids the copies.

### 3.3 The range expression is evaluated once

`range` evaluates the slice (its length and backing array) **once**, before the loop starts. Appending during the loop does not make the loop longer. But writing to elements that have not been visited yet **is** seen, because the backing array is shared.

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	for i, v := range s {
		if i == 0 {
			s = append(s, 99) // loop still runs only 3 times
			s[2] = 300        // may or may not be seen: append may have moved s
		}
		fmt.Print(v, " ")
	}
	fmt.Println("| len now", len(s))

	t := []int{1, 2, 3}
	for i, v := range t {
		if i == 0 {
			t[2] = 300 // same backing array: the loop sees the change
		}
		fmt.Print(v, " ")
	}
	fmt.Println()

	arr := [3]int{1, 2, 3}
	for i, v := range arr { // ranging over an ARRAY copies the whole array first
		if i == 0 {
			arr[2] = 300
		}
		fmt.Print(v, " ")
	}
	fmt.Println("| arr", arr)
}
```

Output:

```text
1 2 3 | len now 4
1 2 300 
1 2 3 | arr [1 2 300]
```

In the first loop, `append` had to allocate a new array (capacity was 3), so `s[2] = 300` wrote to the new array and the loop, still reading the old one, printed `3`. Ranging over an **array value** copies it; range over `&arr` or `arr[:]` to avoid the copy and see changes.

### 3.4 Strings: range gives runes, not bytes

Ranging over a string decodes **UTF-8**. The index is the byte position where each rune starts, so indexes can jump by more than one. Invalid UTF-8 bytes come out as `U+FFFD` (`�`), one byte at a time.

```go
package main

import "fmt"

func main() {
	s := "héllo, 世界"
	for i, r := range s {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()
	fmt.Println("bytes:", len(s), "runes:", len([]rune(s)))

	for i := 0; i < len("hé"); i++ { // classic loop: bytes
		fmt.Printf("%d:%x ", i, "hé"[i])
	}
	fmt.Println()

	bad := "a\xffb"
	for i, r := range bad {
		fmt.Printf("%d:%q ", i, r)
	}
	fmt.Println()
}
```

Output:

```text
0:h 1:é 3:l 4:l 5:o 6:, 7:  8:世 11:界 
bytes: 14 runes: 9
0:68 1:c3 2:a9 
0:'a' 1:'�' 2:'b' 
```

See [04.strings-runes-bytes](../04.strings-runes-bytes/README.md) for the full story of UTF-8.

### 3.5 Maps: random order

Map iteration order is **deliberately randomized** and changes between runs. Never rely on it. To iterate in a stable order, sort the keys first. (Maps are covered fully in [09.maps](../09.maps/README.md).)

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pear": 3, "apple": 5, "fig": 1}

	keys := slices.Sorted(maps.Keys(stock)) // Go 1.23+: sorted keys in one line
	for _, k := range keys {
		fmt.Println(k, stock[k])
	}
}
```

Output:

```text
apple 5
fig 1
pear 3
```

Deleting map entries during a range is safe: a deleted entry that was not reached yet will not be produced. An entry **added** during the range may or may not be produced.

### 3.6 Range over an integer (Go 1.22+)

Since Go 1.22, `for i := range n` loops with `i` from `0` to `n-1`. It is the shortest way to repeat something `n` times.

```go
package main

import "fmt"

func main() {
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	for range 3 { // no variable needed
		fmt.Print("hi ")
	}
	fmt.Println()

	for i := range 0 { // zero or negative n: the body never runs
		fmt.Println("never", i)
	}
	for i := range -5 {
		fmt.Println("never", i)
	}

	var n int64 = 2
	for i := range n { // i has the type of n: int64
		fmt.Printf("%T %v\n", i, i)
	}

	const c = 2
	for i := range c { // untyped constant: i is int
		fmt.Printf("%T %v\n", i, i)
	}
}
```

Output:

```text
0 1 2 
hi hi hi 
int64 0
int64 1
int 0
int 1
```

The value `n` is evaluated **once**. Changing `n` or `i` inside the body does not change the number of iterations:

```go
package main

import "fmt"

func main() {
	n := 3
	for i := range n {
		n = 100 // no effect on the loop
		i += 10 // no effect on the next iteration (Go 1.22 per-iteration variable)
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
10 11 12 
```

### 3.7 Range over channels

Ranging over a channel receives values until the channel is **closed**. If nobody closes it, the loop blocks forever (and the runtime reports a deadlock if nothing else can run). Channels are covered in [02.advanced](../../02.advanced/README.md).

```go
package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	for v := range ch {
		fmt.Print(v, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 2 3 
```

### 3.8 Range over functions (Go 1.23+)

Since Go 1.23 you can range over a **function** with one of these shapes:

| Function type | Loop form |
| --- | --- |
| `func(yield func() bool)` | `for range f` |
| `func(yield func(V) bool)` (`iter.Seq[V]`) | `for v := range f` |
| `func(yield func(K, V) bool)` (`iter.Seq2[K, V]`) | `for k, v := range f` |

The function calls `yield` for each value. If the loop body hits `break` (or `return`), `yield` returns `false` and the function must stop. Many standard library functions return iterators: `slices.All`, `slices.Values`, `slices.Backward`, `maps.Keys`, `strings.SplitSeq` (Go 1.24+) and more.

```go
package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Countdown yields n, n-1, ..., 1.
func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) { // the loop body said "break"
				return
			}
		}
	}
}

func main() {
	for v := range Countdown(5) {
		if v == 2 {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println()

	for i, s := range slices.Backward([]string{"a", "b", "c"}) {
		fmt.Print(i, s, " ")
	}
	fmt.Println()

	for part := range strings.SplitSeq("a,b,c", ",") { // Go 1.24+
		fmt.Print("[", part, "]")
	}
	fmt.Println()
}
```

Output:

```text
5 4 3 
2c 1b 0a 
[a][b][c]
```

You will write your own iterators in [02.advanced](../../02.advanced/README.md). For now, know that a `range` can call a function.

---

## 4. Loop variable semantics

### 4.1 What changed in Go 1.22

Before Go 1.22, a `for` loop had **one** variable shared by all iterations, and it was updated in place. Any closure or pointer that captured the variable saw its **final** value. This was one of the most common bugs in Go.

Since Go 1.22, **each iteration gets its own fresh copy** of the variables declared by the loop (`:=` in a three-part loop or in a `range`). Closures and pointers now capture that iteration's value.

```go
package main

import "fmt"

func main() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()

	var ptrs []*int
	for i := range 3 {
		ptrs = append(ptrs, &i)
	}
	for _, p := range ptrs {
		fmt.Print(*p, " ")
	}
	fmt.Println()
}
```

Output with Go 1.22 or later:

```text
0 1 2 
0 1 2 
```

### 4.2 The old behaviour still exists: it depends on go.mod

The new rule applies based on the **`go` line in your module's `go.mod`**, not on the compiler version. A module that says `go 1.21` (or older) keeps the old behaviour even when compiled with Go 1.27, so old code does not silently change. Here is the same kind of program in a module with `go 1.21` in `go.mod`:

<!-- gomod: 1.21 -->
```go
package main

import "fmt"

func main() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()

	var ptrs []*int
	for _, v := range []int{10, 20, 30} {
		ptrs = append(ptrs, &v)
	}
	for _, p := range ptrs {
		fmt.Print(*p, " ")
	}
	fmt.Println()
}
```

Output with `go 1.21` in `go.mod`:

```text
3 3 3 
30 30 30 
```

All closures share one `i`, which is `3` after the loop ends; all pointers point to one `v`.

In old code you will often see the fix `i := i` (or `v := v`) at the top of the loop body, which created a new variable per iteration by hand. With Go 1.22+ that line is no longer needed, and `go fix` / modern linters can remove it.

### 4.3 What per-iteration variables mean in a three-part loop

In a three-part loop, Go 1.22 copies the variable at the start of each iteration, and the post statement (`i++`) operates on the new copy. Changes you make to `i` in the body still affect the loop, exactly as before:

```go
package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		if i == 2 {
			i = 7 // skip ahead: still works in Go 1.22+
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 7 8 9 
```

That differs from range-over-int, where assigning to `i` never affects the next iteration (see [3.6](#36-range-over-an-integer-go-122)).

### 4.4 What did not change

- A variable declared **outside** the loop is still a single variable. Closures capturing it see its latest value.
- Goroutines started in a loop still run **later**, in any order. Per-iteration variables fix *which* value each one sees, not *when* it runs.

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	results := make([]int, 3)
	for i := range 3 {
		wg.Add(1)
		go func() { // each goroutine has its own i (Go 1.22+)
			defer wg.Done()
			results[i] = i * i
		}()
	}
	wg.Wait()
	fmt.Println(results)

	x := 0
	var fs []func()
	for range 3 {
		x++ // x is declared outside the loop: one shared variable
		fs = append(fs, func() { fmt.Print(x, " ") })
	}
	for _, f := range fs {
		f()
	}
	fmt.Println()
}
```

Output:

```text
[0 1 4]
3 3 3 
```

---

## 5. switch

### 5.1 The expression switch

A `switch` compares one value against several cases, top to bottom, and runs the **first** match. Unlike C or Java:

- There is **no automatic fall-through**: only one case runs, so no `break` is needed.
- A case can list **several values**, separated by commas.
- Cases can be any expression, not only constants, and need not be integers.

```go
package main

import "fmt"

func main() {
	day := "sat"

	switch day {
	case "sat", "sun":
		fmt.Println("weekend")
	case "mon", "tue", "wed", "thu", "fri":
		fmt.Println("weekday")
	default:
		fmt.Println("unknown day")
	}
}
```

Output:

```text
weekend
```

`default` runs when nothing matches. It may appear anywhere in the list (it is still tried last), and it is optional: with no match and no default, nothing happens.

### 5.2 switch with an init statement

Like `if`, a `switch` can start with a short statement whose variables live only inside the switch.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	switch ext := strings.ToLower(".PNG"); ext {
	case ".png", ".jpg", ".gif":
		fmt.Println("image:", ext)
	case ".txt":
		fmt.Println("text")
	}
}
```

Output:

```text
image: .png
```

### 5.3 The tagless switch: a cleaner if/else chain

`switch` with no value is the same as `switch true`. Each case is a boolean condition. This is the idiomatic replacement for long `if`/`else if` chains.

```go
package main

import "fmt"

func grade(score int) string {
	switch {
	case score < 0 || score > 100:
		return "invalid"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	default:
		return "F"
	}
}

func main() {
	for _, s := range []int{95, 85, 72, 10, 101} {
		fmt.Print(grade(s), " ")
	}
	fmt.Println()
}
```

Output:

```text
A B C F invalid 
```

Order matters: cases are tested top to bottom and the first true one wins.

### 5.4 Cases are evaluated lazily, top to bottom, left to right

Case expressions are evaluated only until a match is found. Function calls in later cases do not run.

```go
package main

import "fmt"

func val(n int) int {
	fmt.Println("evaluating", n)
	return n
}

func main() {
	switch 2 {
	case val(1), val(2), val(3):
		fmt.Println("matched")
	case val(4):
		fmt.Println("not reached")
	}
}
```

Output:

```text
evaluating 1
evaluating 2
matched
```

### 5.5 fallthrough

`fallthrough` makes execution continue into the **next case body**, without checking that case's condition. It must be the last statement in a case, and it cannot be used in the final case or in a type switch. It is rare in real code.

```go
package main

import "fmt"

func main() {
	n := 1
	switch n {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("two (entered by fallthrough, condition not checked)")
	case 3:
		fmt.Println("three")
	}
}
```

Output:

```text
one
two (entered by fallthrough, condition not checked)
```

### 5.6 Duplicate cases, types and empty cases

- **Duplicate constant cases** are a compile error: `case 1: ... case 1:` gives `duplicate case 1 (constant of type int) in expression switch`.
- The case values must be **comparable** with the switch value. `switch x` with `x int` and `case "a"` does not compile.
- An **empty case** does nothing, it does not fall through. This trips up C programmers:

```go
package main

import "fmt"

func main() {
	for _, c := range "a1 " {
		switch c {
		case ' ': // empty: does NOT fall into the next case
		case 'a', 'b':
			fmt.Println("letter")
		default:
			fmt.Println("other:", string(c))
		}
	}
}
```

Output:

```text
letter
other: 1
```

### 5.7 break inside a switch

`break` inside a `switch` leaves the **switch**, not the surrounding `for` loop. This is a very common surprise. Use a label (see [section 6](#6-break-continue-labels-and-goto)) or `return` to leave the loop.

```go
package main

import "fmt"

func main() {
	for i := range 5 {
		switch i {
		case 2:
			break // only leaves the switch!
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

loop:
	for i := range 5 {
		switch i {
		case 2:
			break loop // leaves the for loop
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 2 3 4 
0 1 
```

### 5.8 Type switch (preview)

A **type switch** checks the dynamic type of an interface value. It is covered properly in [13.interfaces](../13.interfaces/README.md), but you will meet it early, so here is the shape:

```go
package main

import "fmt"

func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int, int64:
		return fmt.Sprintf("an integer %v (%T)", v, v) // with two types, v stays 'any'
	case string:
		return "a string of length " + fmt.Sprint(len(v)) // v is a string here
	case error:
		return "an error: " + v.Error()
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

func main() {
	fmt.Println(describe(42))
	fmt.Println(describe("hey"))
	fmt.Println(describe(nil))
	fmt.Println(describe(3.5))
	fmt.Println(describe(fmt.Errorf("boom")))
}
```

Output:

```text
an integer 42 (int)
a string of length 3
nil
something else: float64
an error: boom
```

---

## 6. break, continue, labels and goto

### 6.1 break and continue

- `break` leaves the innermost `for`, `switch` or `select`.
- `continue` skips the rest of the current iteration and starts the next one of the innermost `for`. In a three-part loop the post statement (`i++`) still runs.

```go
package main

import "fmt"

func main() {
	for i := range 10 {
		if i%2 == 0 {
			continue // skip even numbers
		}
		if i > 7 {
			break // stop completely
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 3 5 7 
```

### 6.2 Labels: breaking out of nested loops

A **label** is a name followed by `:` placed right before a `for`, `switch` or `select`. `break Label` leaves that labelled statement, and `continue Label` starts the next iteration of that labelled loop. This is how you exit nested loops without flag variables.

```go
package main

import "fmt"

func main() {
	grid := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	target := 5

search:
	for r, row := range grid {
		for c, v := range row {
			if v == target {
				fmt.Printf("found %d at row %d col %d\n", target, r, c)
				break search // leaves both loops
			}
		}
	}

rows:
	for r, row := range grid {
		for _, v := range row {
			if v%2 == 0 {
				fmt.Println("row", r, "has an even number, skipping the rest")
				continue rows // next row of the OUTER loop
			}
		}
		fmt.Println("row", r, "is all odd")
	}
}
```

Output:

```text
found 5 at row 1 col 1
row 0 has an even number, skipping the rest
row 1 has an even number, skipping the rest
row 2 has an even number, skipping the rest
```

Rules for labels:

- Labels have their own namespace, so a label can share a name with a variable. By convention they are short and descriptive, like `outer`, `loop` or `search`.
- An **unused label is a compile error**: `label search defined and not used`.
- `continue Label` only works with a label on a `for` loop. `break Label` works with `for`, `switch` and `select`.
- The labelled statement must **enclose** the `break` or `continue`. You cannot break to a label somewhere else.

### 6.3 goto

`goto Label` jumps to a label in the **same function**. It exists, but it is rarely used outside of generated code and some low-level error handling. Prefer loops, `break`, `continue`, functions and early `return`.

```go
package main

import "fmt"

func main() {
	i := 0
retry:
	i++
	if i < 3 {
		fmt.Println("try", i)
		goto retry
	}
	fmt.Println("done at", i)
}
```

Output:

```text
try 1
try 2
done at 3
```

Restrictions the compiler enforces:

1. `goto` must not jump **over a variable declaration** into the scope of that variable.
2. `goto` must not jump **into a block** (for example into the body of an `if` or `for`) from outside it.
3. The label must be in the same function.

<!-- check: fail -->
```go
package main

import "fmt"

func main() {
	goto end
	x := 1
	fmt.Println(x)
end:
	fmt.Println("end")
}
```

The block above fails to compile:

```text
goto end jumps over declaration of x
```

---

## 7. Quick reference

| I want to... | Write |
| --- | --- |
| Branch on a condition | `if cond { } else if cond2 { } else { }` |
| Use a temporary value in a branch | `if v, err := f(); err != nil { }` |
| Loop n times (Go 1.22+) | `for i := range n { }` or `for range n { }` |
| Classic counting loop | `for i := 0; i < n; i++ { }` |
| While loop | `for cond { }` |
| Infinite loop | `for { }` |
| Iterate a slice | `for i, v := range s { }` |
| Modify slice elements in a loop | `for i := range s { s[i] = ... }` |
| Iterate runes of a string | `for i, r := range str { }` |
| Iterate bytes of a string | `for i := 0; i < len(str); i++ { str[i] }` |
| Iterate a map in sorted key order | `for _, k := range slices.Sorted(maps.Keys(m)) { }` |
| Iterate backwards (Go 1.23+) | `for i, v := range slices.Backward(s) { }` |
| Many-way branch | `switch x { case a, b: ... default: ... }` |
| if/else-if chain | `switch { case cond1: ... case cond2: ... }` |
| Continue into the next case | `fallthrough` |
| Leave a loop from inside a switch | `break Label` with a label on the loop |
| Leave nested loops | label the outer loop, `break Label` |
| Next iteration of an outer loop | `continue Label` |

## 8. Common mistakes and gotchas

1. **Putting `{` on its own line.** Go's automatic semicolons make `if x > 0\n{` a syntax error.
2. **Using a non-bool condition.** `if n` does not compile; write `if n != 0`.
3. **Shadowing with `:=` in an `if` or `for` init.** The outer variable stays unchanged.
4. **Modifying the range value copy** (`for _, v := range s { v.x = 1 }`) instead of `s[i]`.
5. **Expecting map iteration order to be stable.** It is randomized on purpose.
6. **Treating a string range index as a character count.** It is a byte offset.
7. **`break` inside `switch` or `select` in a loop** leaves only the switch. Use a labelled break.
8. **Expecting C-style fall-through.** Go cases do not fall through; an empty case does nothing. Use comma-separated values or `fallthrough`.
9. **Relying on loop-variable behaviour without checking `go.mod`.** Per-iteration variables need `go 1.22` or later in `go.mod`.
10. **Infinite loops from unsigned countdowns** (`for i := uint(n); i >= 0; i--`) or float counters.
11. **Declaring a label and not using it** is a compile error.
12. **`i++` as an expression** (`a[i++]`, `x = i++`) does not exist in Go.
13. **Ranging over a large array by value** copies the whole array; range over a slice or pointer.

## 9. Summary

- `if` needs a `bool`, braces, and no parentheses; it can start with a short statement whose variables are scoped to the whole if/else chain.
- Prefer early returns over `else` after a `return`.
- `for` is the only loop: three-part, condition-only, infinite and `range`.
- `range` yields index and **copy** for slices and arrays, byte index and rune for strings, key and value in random order for maps, values for channels, `0..n-1` for integers (Go 1.22+) and whatever a function yields for iterators (Go 1.23+).
- The range expression is evaluated once before the loop.
- Since Go 1.22 (by `go.mod` version), each iteration has its own loop variables, so closures and pointers capture the value of that iteration.
- `switch` runs the first matching case only, supports multiple values per case, init statements, tagless conditions and `fallthrough`.
- `break` and `continue` act on the innermost statement; labels let them target an outer loop. `goto` exists but is rarely the right tool.

## 10. Practice questions

1. Rewrite this as idiomatic Go: `if (ok == true) { return x } else { return y }`.
2. What does this print, and why? `for i := 0; i < 3; i++ { defer fmt.Print(i) }`
3. Write a loop that prints the numbers 1 to 100, but prints `Fizz` for multiples of 3, `Buzz` for multiples of 5 and `FizzBuzz` for multiples of both. Use a tagless `switch`.
4. How many times does `for i := range s` run if you `append` to `s` inside the loop? Why?
5. Print each character of `"naïve 🚀"` with its byte index. Why do the indexes skip numbers?
6. A colleague's closures in a loop all print the last value. What line in `go.mod` would you check first?
7. In a loop over requests, you use `switch` and want a `case "quit":` to end the loop. Show two ways to do it.
8. Write a function that searches a 2D slice and returns the row and column of the first negative number, or `-1, -1`, using a labelled break. Then rewrite it with an early `return`. Which do you prefer?
9. Why does `for x := 0.0; x != 1.0; x += 0.1` never stop?
10. Write a program that prints the keys and values of `map[string]int{"b": 2, "a": 1, "c": 3}` sorted by key, then sorted by value.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 05.input-and-output](../05.input-and-output/README.md) | [↑ 01.basics](../README.md) | [07.functions →](../07.functions/README.md)
