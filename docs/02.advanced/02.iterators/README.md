# Iterators

> **Level:** Intermediate · **Lessons:** 6 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. Iterators need **Go 1.23+**. Newer additions are marked with the version that added them.

## Goal

Range-over-func iterators, iter.Seq and the standard library iterators. Go 1.23+.

## Contents

- [Quick reference](#quick-reference)
- [1. Range over func](#1-range-over-func) (Go 1.23+)
  - [1.1 The idea](#11-the-idea)
  - [1.2 Your first iterator](#12-your-first-iterator)
  - [1.3 What the compiler does with it](#13-what-the-compiler-does-with-it)
  - [1.4 The three shapes](#14-the-three-shapes)
  - [1.5 Control flow in the loop body](#15-control-flow-in-the-loop-body)
  - [1.6 Rule 1: never call `yield` after it returned `false`](#16-rule-1-never-call-yield-after-it-returned-false)
  - [1.7 Rule 2: `defer` in the loop body belongs to the outer function](#17-rule-2-defer-in-the-loop-body-belongs-to-the-outer-function)
  - [1.8 Panics and cleanup](#18-panics-and-cleanup)
  - [1.9 Other edge cases](#19-other-edge-cases)
  - [1.10 Common mistakes](#110-common-mistakes)
  - [1.11 Practice](#111-practice)
- [2. iter.Seq and iter.Seq2](#2-iterseq-and-iterseq2) (Go 1.23+)
  - [2.1 Named types for iterators](#21-named-types-for-iterators)
  - [2.2 Naming conventions](#22-naming-conventions)
  - [2.3 Infinite and lazy sequences](#23-infinite-and-lazy-sequences)
  - [2.4 Single-use vs reusable iterators](#24-single-use-vs-reusable-iterators)
  - [2.5 Recursive iterators: walking a tree](#25-recursive-iterators-walking-a-tree)
  - [2.6 Errors during iteration](#26-errors-during-iteration)
  - [2.7 Converting between Seq and Seq2](#27-converting-between-seq-and-seq2)
  - [2.8 Common mistakes](#28-common-mistakes)
  - [2.9 Practice](#29-practice)
- [3. Pull iterators](#3-pull-iterators) (Go 1.23+)
  - [3.1 Push vs pull](#31-push-vs-pull)
  - [3.2 First example](#32-first-example)
  - [3.3 Zip: two sequences in step](#33-zip-two-sequences-in-step)
  - [3.4 Merging two sorted sequences](#34-merging-two-sorted-sequences)
  - [3.5 Why `stop` matters](#35-why-stop-matters)
  - [3.6 Rules and edge cases](#36-rules-and-edge-cases)
  - [3.7 Pull2](#37-pull2)
  - [3.8 Practice](#38-practice)
- [4. Standard library iterators](#4-standard-library-iterators) (Go 1.23+)
  - [4.1 Overview](#41-overview)
  - [4.2 `slices`: All, Values, Backward](#42-slices-all-values-backward)
  - [4.3 `slices`: Collect, AppendSeq, Sorted](#43-slices-collect-appendseq-sorted)
  - [4.4 `slices.Chunk`](#44-sliceschunk)
  - [4.5 `maps`: All, Keys, Values, Collect, Insert](#45-maps-all-keys-values-collect-insert)
  - [4.6 `strings` and `bytes` (Go 1.24+)](#46-strings-and-bytes-go-124)
  - [4.7 `reflect` iterators](#47-reflect-iterators)
  - [4.8 Edge cases of the standard iterators](#48-edge-cases-of-the-standard-iterators)
  - [4.9 Practice](#49-practice)
- [5. Iterator adapters](#5-iterator-adapters) (Go 1.23+)
  - [5.1 What an adapter is](#51-what-an-adapter-is)
  - [5.2 Filter, Map, Take](#52-filter-map-take)
  - [5.3 Laziness, shown](#53-laziness-shown)
  - [5.4 A toolbox of adapters](#54-a-toolbox-of-adapters)
  - [5.5 Adapters for Seq2](#55-adapters-for-seq2)
  - [5.6 Method chaining with generic methods (Go 1.27+)](#56-method-chaining-with-generic-methods-go-127)
  - [5.7 Rules for writing adapters](#57-rules-for-writing-adapters)
  - [5.8 Practice](#58-practice)
- [6. Iterators vs channels](#6-iterators-vs-channels) (Go 1.23+)
  - [6.1 Two ways to produce a stream](#61-two-ways-to-produce-a-stream)
  - [6.2 The leak problem with channel generators](#62-the-leak-problem-with-channel-generators)
  - [6.3 Comparison](#63-comparison)
  - [6.4 When to use which](#64-when-to-use-which)
  - [6.5 Bridging the two](#65-bridging-the-two)
  - [6.6 Common mistakes](#66-common-mistakes)
  - [6.7 Practice](#67-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| An iterator of values | `func(yield func(V) bool)`, named `iter.Seq[V]` |
| An iterator of pairs | `func(yield func(K, V) bool)`, named `iter.Seq2[K, V]` |
| Loop over it | `for v := range seq { ... }` / `for k, v := range seq2 { ... }` |
| Stop early inside the iterator | `if !yield(v) { return }` |
| Turn a push iterator into `next()` calls | `next, stop := iter.Pull(seq); defer stop()` |
| Iterate a slice | `slices.All(s)` (index, value), `slices.Values(s)`, `slices.Backward(s)` |
| Iterate a map | `maps.All(m)`, `maps.Keys(m)`, `maps.Values(m)` |
| Map keys in sorted order | `slices.Sorted(maps.Keys(m))` |
| Collect into a slice / map | `slices.Collect(seq)`, `maps.Collect(seq2)` |
| Split a string lazily (Go 1.24+) | `strings.SplitSeq`, `strings.FieldsSeq`, `strings.Lines` |
| Process a slice in groups | `slices.Chunk(s, n)` |

---

## 1. Range over func

### 1.1 The idea

A `for ... range` loop can loop over slices, arrays, strings, maps, channels, integers (Go 1.22+) and, since **Go 1.23, functions**. The function must have one of these three shapes:

```go
func(yield func() bool)          // for range f { ... }
func(yield func(V) bool)         // for v := range f { ... }
func(yield func(K, V) bool)      // for k, v := range f { ... }
```

Such a function is called a **push iterator**. It "pushes" each value into the loop by calling `yield`. Calling `yield(v)` runs the loop body once with `v`. `yield` returns `true` if the loop wants more values and `false` if the loop has stopped (because of `break`, `return`, `goto` or a panic).

### 1.2 Your first iterator

```go
package main

import "fmt"

// Countdown returns an iterator over n, n-1, ..., 1.
func Countdown(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := n; i >= 1; i-- {
			if !yield(i) { // the loop body ran; did it ask to stop?
				return
			}
		}
	}
}

func main() {
	for v := range Countdown(3) {
		fmt.Println(v)
	}

	for v := range Countdown(10) {
		if v == 8 {
			break // makes yield return false; Countdown stops
		}
		fmt.Println("early:", v)
	}
}
```

Output:

```text
3
2
1
early: 10
early: 9
```

### 1.3 What the compiler does with it

The compiler turns the loop body into a function and passes it as `yield`. Roughly:

```go
for v := range Countdown(3) {
	fmt.Println(v)
}

// becomes, approximately:
Countdown(3)(func(v int) bool {
	fmt.Println(v)
	return true // continue the loop
})
```

`break` becomes `return false`, `continue` becomes `return true`, and `return`, `goto` or labelled `break`/`continue` to outer loops are handled with hidden state so they still behave exactly as in a normal loop.

You can call an iterator by hand to see this:

```go
package main

import "fmt"

func Letters(yield func(string) bool) {
	for _, s := range []string{"a", "b", "c"} {
		if !yield(s) {
			return
		}
	}
}

func main() {
	// Normal use.
	for s := range Letters {
		fmt.Print(s, " ")
	}
	fmt.Println()

	// Calling it by hand with our own yield function.
	Letters(func(s string) bool {
		fmt.Print("[", s, "] ")
		return s != "b" // stop after "b"
	})
	fmt.Println()
}
```

Output:

```text
a b c 
[a] [b] 
```

### 1.4 The three shapes

```go
package main

import "fmt"

// Zero values: used when you only care how many times.
func Times(n int) func(func() bool) {
	return func(yield func() bool) {
		for i := 0; i < n; i++ {
			if !yield() {
				return
			}
		}
	}
}

// One value per step.
func Squares(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i * i) {
				return
			}
		}
	}
}

// Two values per step (like index/value or key/value).
func Enumerate(words []string) func(func(int, string) bool) {
	return func(yield func(int, string) bool) {
		for i, w := range words {
			if !yield(i, w) {
				return
			}
		}
	}
}

func main() {
	for range Times(2) {
		fmt.Println("hello")
	}
	for v := range Squares(4) {
		fmt.Print(v, " ")
	}
	fmt.Println()
	for i, w := range Enumerate([]string{"go", "zig"}) {
		fmt.Println(i, w)
	}
	for i := range Enumerate([]string{"x", "y"}) { // you may ignore the second value
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
hello
hello
1 4 9 16 
0 go
1 zig
0 1 
```

You may always use **fewer** loop variables than the iterator yields, but not more: `for a, b := range Squares(4)` is a compile error.

### 1.5 Control flow in the loop body

Everything you know from normal loops works: `break`, `continue`, `return` from the enclosing function, labelled `break`/`continue`, and `goto`.

```go
package main

import "fmt"

func Nums(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func firstMultiple(of int) int {
	for v := range Nums(100) {
		if v%of == 0 {
			return v // returns from firstMultiple, not from the iterator
		}
	}
	return -1
}

func main() {
	fmt.Println(firstMultiple(7))

	for v := range Nums(6) {
		if v%2 == 0 {
			continue
		}
		fmt.Print(v, " ")
	}
	fmt.Println()

outer:
	for a := range Nums(3) {
		for b := range Nums(3) {
			if a*b == 4 {
				break outer // leaves both loops; both iterators stop
			}
			fmt.Print(a, "x", b, " ")
		}
	}
	fmt.Println()
}
```

Output:

```text
7
1 3 5 
1x1 1x2 1x3 2x1 
```

### 1.6 Rule 1: never call `yield` after it returned `false`

If the loop has stopped and your iterator keeps calling `yield`, the program **panics**. This is the most important rule for iterator authors.

```go
package main

import "fmt"

// BUG: ignores the result of yield.
func Bad(yield func(int) bool) {
	yield(1)
	yield(2)
}

func main() {
	for v := range Bad {
		fmt.Println(v)
		break
	}
	fmt.Println("never printed")
}
```

Output:

```text
1
panic: runtime error: range function continued iteration after function for loop body returned false

goroutine 1 [running]:
...
```

Always write `if !yield(v) { return }`. In recursive iterators (trees), pass the "stop" signal back up (see 2.5).

### 1.7 Rule 2: `defer` in the loop body belongs to the outer function

A `defer` inside the loop body runs when the **enclosing function** returns, exactly like in a normal loop. It does not run at the end of each iteration and it does not run when the iterator returns.

```go
package main

import "fmt"

func Three(yield func(int) bool) {
	for i := 1; i <= 3; i++ {
		if !yield(i) {
			return
		}
	}
	fmt.Println("iterator finished")
}

func run() {
	for v := range Three {
		defer fmt.Println("deferred", v)
	}
	fmt.Println("run is returning")
}

func main() {
	run()
}
```

Output:

```text
iterator finished
run is returning
deferred 3
deferred 2
deferred 1
```

### 1.8 Panics and cleanup

If the loop body panics, the panic travels **through** the iterator function, so the iterator's own `defer`s run. That is how an iterator can close a file even when the loop body panics:

```go
package main

import "fmt"

func Lines(yield func(string) bool) {
	fmt.Println("open file")
	defer fmt.Println("close file") // runs on normal end, break AND panic
	for _, l := range []string{"one", "two", "three"} {
		if !yield(l) {
			return
		}
	}
}

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()

	for l := range Lines {
		if l == "two" {
			break
		}
		fmt.Println(l)
	}

	for l := range Lines {
		if l == "two" {
			panic("bad line")
		}
		fmt.Println(l)
	}
}
```

Output:

```text
open file
one
close file
open file
one
close file
recovered: bad line
```

An iterator must **not** swallow a panic from the loop body. If it recovers and returns normally, the program panics again with a runtime error:

```go
package main

import "fmt"

func Swallow(yield func(int) bool) {
	defer func() { recover() }() // BUG: hides the loop body's panic
	yield(1)
}

func main() {
	defer func() { fmt.Println("main got:", recover()) }()
	for range Swallow {
		panic("from body")
	}
}
```

Output:

```text
main got: runtime error: range function recovered a loop body panic and did not resume panicking
```

### 1.9 Other edge cases

| Case | What happens |
| --- | --- |
| Iterator is `nil` | `for range f` with a nil func panics with a nil pointer dereference, like calling it |
| Iterator never calls `yield` | The loop body never runs; like an empty slice |
| Iterator never returns (infinite) | Fine, as long as the loop `break`s; see `Naturals` in 2.3 |
| Iterator calls `yield` from **another goroutine** | Not allowed. `yield` must be called on the goroutine that runs the iterator, and not after the iterator returned |
| Loop variable per iteration | Each iteration has a fresh variable (Go 1.22+ semantics), safe to capture in closures |
| Loop body changes the collection | Up to the iterator. Document what your iterator does |

### 1.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `yield(v)` without checking the result | `if !yield(v) { return }` |
| Expecting `defer` in the body to run per iteration | Move the body into a function, or close explicitly |
| Recovering a panic inside an iterator and continuing | Let it propagate, or re-panic |
| Using more loop variables than the iterator yields | Match the shape: `Seq` → one, `Seq2` → two |

### 1.11 Practice

1. Write `Range(start, end, step int)` that yields `start, start+step, ...` up to (not including) `end`. Handle negative steps.
2. Write `Fibonacci()` that never ends. Print the first 10 values with `break`.
3. Write `Repeat(s string, n int)` with the zero-argument shape `func(func() bool)`? Why does that shape not fit? Pick the right shape.
4. Break the rules on purpose: write an iterator that ignores `yield`'s result and observe the panic.

---

## 2. iter.Seq and iter.Seq2

### 2.1 Named types for iterators

Writing `func(func(int) bool)` everywhere is noisy. The `iter` package (Go 1.23+) names the shapes:

```go
package iter

type Seq[V any]     func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

They are ordinary generic function types, so any function with the right shape **is** an `iter.Seq` (it can be converted or returned directly).

```go
package main

import (
	"fmt"
	"iter"
)

func Evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i <= limit; i += 2 {
			if !yield(i) {
				return
			}
		}
	}
}

func Indexed[T any](xs []T) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i, x := range xs {
			if !yield(i, x) {
				return
			}
		}
	}
}

func main() {
	for v := range Evens(6) {
		fmt.Print(v, " ")
	}
	fmt.Println()
	for i, s := range Indexed([]string{"a", "b"}) {
		fmt.Println(i, s)
	}
}
```

Output:

```text
0 2 4 6 
0 a
1 b
```

### 2.2 Naming conventions

The standard library follows these conventions; follow them too:

| Name | Returns | Example |
| --- | --- | --- |
| `All()` | every element, as `Seq2[index/key, value]` or `Seq[V]` | `slices.All`, `maps.All` |
| `Keys()`, `Values()` | one side of a pair | `maps.Keys`, `slices.Values` |
| `Backward()` | reverse order | `slices.Backward` |
| a plural noun | a specific walk | `strings.Lines`, `reflect.Type.Fields()` |
| `...Seq` suffix | a lazy version of an existing slice-returning function | `strings.SplitSeq` vs `strings.Split` |

Container types usually expose iterators as **methods** that return `iter.Seq`:

```go
package main

import (
	"fmt"
	"iter"
)

type Playlist struct {
	songs []string
}

func (p *Playlist) Add(s string) { p.songs = append(p.songs, s) }

// All returns an iterator over the songs, in order.
func (p *Playlist) All() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, s := range p.songs {
			if !yield(i+1, s) { // 1-based track numbers
				return
			}
		}
	}
}

// Backward returns the songs from last to first.
func (p *Playlist) Backward() iter.Seq[string] {
	return func(yield func(string) bool) {
		for i := len(p.songs) - 1; i >= 0; i-- {
			if !yield(p.songs[i]) {
				return
			}
		}
	}
}

func main() {
	var p Playlist
	p.Add("Intro")
	p.Add("Theme")
	p.Add("Outro")
	for n, s := range p.All() {
		fmt.Printf("%d. %s\n", n, s)
	}
	for s := range p.Backward() {
		fmt.Print(s, " ")
	}
	fmt.Println()
}
```

Output:

```text
1. Intro
2. Theme
3. Outro
Outro Theme Intro 
```

This keeps the slice private: callers can loop over the songs but cannot `append` to or modify it.

### 2.3 Infinite and lazy sequences

An iterator does work only when the loop asks for the next value. That makes infinite sequences natural:

```go
package main

import (
	"fmt"
	"iter"
)

func Naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; ; i++ { // never ends on its own
			if !yield(i) {
				return
			}
		}
	}
}

func Fib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	for n := range Naturals() {
		if n > 4 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println()

	for f := range Fib() {
		if f > 100 {
			break
		}
		fmt.Print(f, " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 2 3 4 
0 1 1 2 3 5 8 13 21 34 55 89 
```

### 2.4 Single-use vs reusable iterators

Most iterators can be ranged over **many times**, starting from the beginning each time. Some iterators read from a source that can only be consumed once (a network stream, `bufio.Scanner`, a pull iterator). These are **single-use**: a second loop sees nothing, or continues where the first stopped. Document which kind yours is.

```go
package main

import (
	"bufio"
	"fmt"
	"iter"
	"strings"
)

// Reusable: each range starts again.
func Words(s string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, w := range strings.Fields(s) {
			if !yield(w) {
				return
			}
		}
	}
}

// Single-use: the scanner is created once, outside the returned function.
func ScanWords(s string) iter.Seq[string] {
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Split(bufio.ScanWords)
	return func(yield func(string) bool) {
		for sc.Scan() {
			if !yield(sc.Text()) {
				return
			}
		}
	}
}

func main() {
	w := Words("a b c")
	for x := range w {
		fmt.Print(x)
		break
	}
	for x := range w {
		fmt.Print(x)
	}
	fmt.Println("  <- reusable: \"a\", then \"abc\" again")

	s := ScanWords("a b c")
	for x := range s {
		fmt.Print(x)
		break
	}
	for x := range s {
		fmt.Print(x)
	}
	fmt.Println("   <- single-use: \"a\", then only \"bc\"")
}
```

Output:

```text
aabc  <- reusable: "a", then "abc" again
abc   <- single-use: "a", then only "bc"
```

### 2.5 Recursive iterators: walking a tree

A recursive iterator must stop the **whole** walk when `yield` returns false, not just the current level. A helper that returns `bool` makes this easy:

```go
package main

import (
	"fmt"
	"iter"
)

type Tree struct {
	Left, Right *Tree
	Val         int
}

func (t *Tree) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		t.push(yield)
	}
}

// push returns false as soon as the consumer wants to stop.
func (t *Tree) push(yield func(int) bool) bool {
	if t == nil {
		return true
	}
	return t.Left.push(yield) && yield(t.Val) && t.Right.push(yield)
}

func main() {
	//        4
	//      /   \
	//     2     6
	//    / \   / \
	//   1   3 5   7
	t := &Tree{
		Val:   4,
		Left:  &Tree{Val: 2, Left: &Tree{Val: 1}, Right: &Tree{Val: 3}},
		Right: &Tree{Val: 6, Left: &Tree{Val: 5}, Right: &Tree{Val: 7}},
	}
	for v := range t.All() {
		fmt.Print(v, " ")
	}
	fmt.Println()
	for v := range t.All() {
		if v == 5 {
			break // must not panic: push stops everywhere
		}
		fmt.Print(v, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 2 3 4 5 6 7 
1 2 3 4 
```

The `&&` short-circuit is the trick: once something returns `false`, nothing more is called.

### 2.6 Errors during iteration

`yield` has no error result. Three common designs:

| Design | Shape | When |
| --- | --- | --- |
| Yield the error as the second value | `iter.Seq2[T, error]` | Each item can fail (lines of a file, rows of a query) |
| Store the error, check it after the loop | `iter.Seq[T]` plus an `Err() error` method | Like `bufio.Scanner`; fewer checks in the loop |
| Return the iterator and an error up front | `func Open(...) (iter.Seq[T], error)` | Only setup can fail |

```go
package main

import (
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// ParseInts yields each number or the error for that field.
func ParseInts(s string) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for _, f := range strings.Split(s, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil {
				err = fmt.Errorf("field %q: %w", f, err)
			}
			if !yield(n, err) {
				return
			}
		}
	}
}

func main() {
	sum := 0
	for n, err := range ParseInts("1, 2, x, 4") {
		if err != nil {
			fmt.Println("error:", err)
			continue // or break, the caller decides
		}
		sum += n
	}
	fmt.Println("sum:", sum)
}
```

Output:

```text
error: field " x": strconv.Atoi: parsing "x": invalid syntax
sum: 7
```

### 2.7 Converting between Seq and Seq2

```go
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Keys of a Seq2 as a Seq.
func Firsts[K, V any](s iter.Seq2[K, V]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range s {
			if !yield(k) {
				return
			}
		}
	}
}

// Add an index to a Seq.
func WithIndex[V any](s iter.Seq[V]) iter.Seq2[int, V] {
	return func(yield func(int, V) bool) {
		i := 0
		for v := range s {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}

func main() {
	m := map[string]int{"b": 2, "a": 1}
	fmt.Println(slices.Sorted(Firsts(maps.All(m))))
	for i, v := range WithIndex(slices.Values([]string{"x", "y"})) {
		fmt.Println(i, v)
	}
}
```

Output:

```text
[a b]
0 x
1 y
```

### 2.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Doing expensive setup **outside** the returned func by accident | Put setup inside the func if the iterator should be reusable |
| Holding a lock during `yield` | The loop body can do anything (even call back into your type). Copy data or document the lock |
| Forgetting to propagate `false` in recursion | Return `bool` from helpers and use `&&` |
| Returning `[]T` from an `All()` method | Return `iter.Seq[T]` to keep the API lazy and the slice private |

### 2.9 Practice

1. Give a `LinkedList[T]` type an `All() iter.Seq[T]` and a `Backward()` method (hint: you may need to collect first, or use a doubly linked list).
2. Write `Lines(r io.Reader) iter.Seq2[string, error]` with `bufio.Scanner`. Is it single-use?
3. Give the `Tree` above a `Levels() iter.Seq2[int, int]` that yields (depth, value) in breadth-first order.

---

## 3. Pull iterators

### 3.1 Push vs pull

The iterators so far are **push** iterators: the iterator is in control and pushes values into your loop. Sometimes you need **pull** style: *you* ask for the next value when you want it. Typical reasons:

- reading from **two** sequences at once (zip, merge, compare);
- handing values out one at a time from different places in your code;
- a parser that needs "peek at the next token".

`iter.Pull` converts a push iterator into a pull iterator:

```go
func Pull[V any](seq Seq[V]) (next func() (V, bool), stop func())
func Pull2[K, V any](seq Seq2[K, V]) (next func() (K, V, bool), stop func())
```

- `next()` returns the next value and `true`, or the zero value and `false` when the sequence is finished.
- `stop()` ends the iteration early and lets the iterator clean up. **Always call it**, usually with `defer`.

### 3.2 First example

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

func main() {
	next, stop := iter.Pull(slices.Values([]string{"a", "b", "c"}))
	defer stop()

	v, ok := next()
	fmt.Println(v, ok)
	v, ok = next()
	fmt.Println(v, ok)
	v, ok = next()
	fmt.Println(v, ok)
	v, ok = next()
	fmt.Printf("%q %v\n", v, ok) // finished: zero value, false
}
```

Output:

```text
a true
b true
c true
"" false
```

### 3.3 Zip: two sequences in step

With push iterators alone you cannot loop over two sequences in step. With `Pull` it is straightforward:

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

// Zip yields pairs until the shorter sequence ends.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextB, stop := iter.Pull(bs)
		defer stop()
		for a := range as {
			b, ok := nextB()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}

func main() {
	names := slices.Values([]string{"Ann", "Bob", "Cid"})
	ages := slices.Values([]int{31, 42})
	for n, a := range Zip(names, ages) {
		fmt.Println(n, a)
	}
}
```

Output:

```text
Ann 31
Bob 42
```

### 3.4 Merging two sorted sequences

```go
package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
)

func Merge[T cmp.Ordered](a, b iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		na, stopA := iter.Pull(a)
		defer stopA()
		nb, stopB := iter.Pull(b)
		defer stopB()

		va, okA := na()
		vb, okB := nb()
		for okA || okB {
			if okA && (!okB || va <= vb) {
				if !yield(va) {
					return
				}
				va, okA = na()
			} else {
				if !yield(vb) {
					return
				}
				vb, okB = nb()
			}
		}
	}
}

func main() {
	a := slices.Values([]int{1, 4, 9})
	b := slices.Values([]int{2, 3, 10, 11})
	fmt.Println(slices.Collect(Merge(a, b)))
}
```

Output:

```text
[1 2 3 4 9 10 11]
```

### 3.5 Why `stop` matters

`iter.Pull` runs the push iterator in a separate **coroutine** (a lightweight goroutine-like context that switches directly with yours). Until the iterator finishes or `stop` is called, that coroutine and everything it holds (open files, locks) stays alive. Calling `stop` makes the pending `yield` return `false`, so the iterator's `defer`s run:

```go
package main

import (
	"fmt"
	"iter"
)

func Resource() iter.Seq[int] {
	return func(yield func(int) bool) {
		fmt.Println("open")
		defer fmt.Println("close")
		for i := 1; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	next, stop := iter.Pull(Resource())
	fmt.Println(next())
	fmt.Println(next())
	stop()              // "close" is printed here
	fmt.Println(next()) // after stop: zero value, false
	stop()              // calling stop again is fine
	fmt.Println("done")
}
```

Output:

```text
open
1 true
2 true
close
0 false
done
```

### 3.6 Rules and edge cases

| Rule | Detail |
| --- | --- |
| Call `stop` when you are done | Otherwise the iterator never finishes and its resources leak. `defer stop()` right after `Pull` |
| `next` after the end or after `stop` | Returns zero value and `false`. Safe |
| `stop` more than once | Safe; extra calls do nothing |
| `stop` before ever calling `next` | Safe; the iterator function never starts |
| Calling `next` or `stop` from several goroutines at the same time | **Not allowed**. Pull iterators are not safe for concurrent use |
| A panic inside the iterator | Comes out of the `next` (or `stop`) call that resumed it |
| Cost | Much cheaper than a goroutine + channel, but more expensive than a plain `range`. Use `range` when you can |

### 3.7 Pull2

`iter.Pull2` does the same for `Seq2`:

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

func main() {
	next, stop := iter.Pull2(slices.All([]string{"x", "y"}))
	defer stop()
	for {
		i, v, ok := next()
		if !ok {
			break
		}
		fmt.Println(i, v)
	}
}
```

Output:

```text
0 x
1 y
```

### 3.8 Practice

1. Write `Equal[T comparable](a, b iter.Seq[T]) bool` using two pull iterators. Make sure both are stopped.
2. Write a tokenizer whose `Peek()` and `Next()` methods are built on `iter.Pull`.
3. Write `Interleave(a, b iter.Seq[T])` that yields a1, b1, a2, b2, ... and the remainder of the longer one.

---

## 4. Standard library iterators

### 4.1 Overview

| Package | Function | Yields | Since |
| --- | --- | --- | --- |
| `slices` | `All(s)` | `index, value` | 1.23 |
| `slices` | `Values(s)` | `value` | 1.23 |
| `slices` | `Backward(s)` | `index, value` from the end | 1.23 |
| `slices` | `Collect(seq)` | builds a new slice | 1.23 |
| `slices` | `AppendSeq(s, seq)` | appends to `s` | 1.23 |
| `slices` | `Sorted(seq)`, `SortedFunc(seq, cmp)`, `SortedStableFunc(seq, cmp)` | builds a sorted slice | 1.23 |
| `slices` | `Chunk(s, n)` | sub-slices of up to `n` elements | 1.23 |
| `maps` | `All(m)`, `Keys(m)`, `Values(m)` | pairs, keys, values (random order) | 1.23 |
| `maps` | `Collect(seq2)`, `Insert(m, seq2)` | builds / fills a map | 1.23 |
| `strings`, `bytes` | `Lines`, `SplitSeq`, `SplitAfterSeq`, `FieldsSeq`, `FieldsFuncSeq` | pieces of the string, lazily | 1.24 |
| `reflect` | `Value.Seq()`, `Value.Seq2()` | range over a reflected value | 1.23 |
| `reflect` | `Type.Fields()`, `Type.Methods()`, `Type.Ins()`, `Type.Outs()`, `Value.Fields()`, `Value.Methods()` | struct fields, methods, params | 1.26 |
| `go/ast` | `Preorder(node)` | AST nodes | 1.23 |
| `iter` | `Pull`, `Pull2` | see section 3 | 1.23 |

### 4.2 `slices`: All, Values, Backward

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []string{"a", "b", "c"}

	for i, v := range slices.All(s) {
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println()

	for v := range slices.Values(s) {
		fmt.Print(v, " ")
	}
	fmt.Println()

	for i, v := range slices.Backward(s) {
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println()
}
```

Output:

```text
0=a 1=b 2=c 
a b c 
2=c 1=b 0=a 
```

`for i, v := range slices.All(s)` does the same as `for i, v := range s`. The value of `slices.All` is that it is an **`iter.Seq2` value** you can pass to functions that accept iterators.

### 4.3 `slices`: Collect, AppendSeq, Sorted

```go
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	ages := map[string]int{"carol": 35, "alice": 30, "bob": 25}

	// Map iteration order is random. Sort the keys to get a stable order.
	names := slices.Sorted(maps.Keys(ages))
	fmt.Println(names)

	// Sort by value, keep the keys.
	byAge := slices.SortedFunc(maps.Keys(ages), func(a, b string) int {
		return ages[a] - ages[b]
	})
	fmt.Println(byAge)

	// Collect any sequence into a slice.
	words := slices.Collect(strings.FieldsSeq("x y z"))
	fmt.Println(words, len(words))

	// Append a sequence to an existing slice.
	base := []int{0}
	base = slices.AppendSeq(base, slices.Values([]int{1, 2}))
	fmt.Println(base)

	// Collect on an empty sequence returns nil, not an empty slice.
	empty := slices.Collect(slices.Values([]int{}))
	fmt.Println(empty == nil, len(empty))
}
```

Output:

```text
[alice bob carol]
[bob alice carol]
[x y z] 3
[0 1 2]
true 0
```

### 4.4 `slices.Chunk`

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	ids := []int{1, 2, 3, 4, 5, 6, 7}
	for batch := range slices.Chunk(ids, 3) {
		fmt.Println(batch)
	}

	// The chunks share memory with the original slice.
	for c := range slices.Chunk(ids, 3) {
		c[0] = 0
		break
	}
	fmt.Println(ids)

	defer func() { fmt.Println("panic:", recover()) }()
	for range slices.Chunk(ids, 0) { // n must be at least 1
	}
}
```

Output:

```text
[1 2 3]
[4 5 6]
[7]
[0 2 3 4 5 6 7]
panic: cannot be less than 1
```

Each chunk has its capacity limited to its length, so `append` on a chunk cannot overwrite the next chunk; it copies instead.

### 4.5 `maps`: All, Keys, Values, Collect, Insert

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"apple": 3, "pear": 0, "fig": 7}

	// Values in a stable order:
	fmt.Println(slices.Sorted(maps.Values(stock)))

	// Build a map from a Seq2: here, index -> name from a slice.
	byIndex := maps.Collect(slices.All([]string{"zero", "one"}))
	fmt.Println(byIndex)

	// Copy only the items in stock into another map.
	inStock := map[string]int{}
	maps.Insert(inStock, func(yield func(string, int) bool) {
		for k, v := range stock {
			if v > 0 && !yield(k, v) {
				return
			}
		}
	})
	fmt.Println(len(inStock), inStock["fig"])
}
```

Output:

```text
[0 3 7]
map[0:zero 1:one]
2 7
```

Note that `fmt` prints maps with **sorted keys**, which is why the `byIndex` output is stable; ranging over a map is not.

Can you delete from a map while ranging over `maps.All`? Yes. The same rules as a normal `range` over a map apply: deleting entries not yet reached means they will not be produced; entries **added** during the loop may or may not be produced.

### 4.6 `strings` and `bytes` (Go 1.24+)

These are lazy versions of `Split`, `Fields` and friends. They do not allocate a `[]string` up front, which matters for big inputs.

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	text := "first line\nsecond line\n\nlast"

	// Lines keeps the trailing "\n" on each line (except possibly the last).
	for line := range strings.Lines(text) {
		fmt.Printf("%q\n", line)
	}

	// SplitSeq: like Split, including empty pieces.
	for part := range strings.SplitSeq("a,b,,c", ",") {
		fmt.Printf("%q ", part)
	}
	fmt.Println()

	// SplitAfterSeq keeps the separator.
	for part := range strings.SplitAfterSeq("a,b,c", ",") {
		fmt.Printf("%q ", part)
	}
	fmt.Println()

	// FieldsSeq: split on runs of white space, no empty pieces.
	for w := range strings.FieldsSeq("  go   is\tfun ") {
		fmt.Printf("%q ", w)
	}
	fmt.Println()

	// FieldsFuncSeq: you decide what separates fields.
	for w := range strings.FieldsFuncSeq("a1b22c", unicode.IsDigit) {
		fmt.Printf("%q ", w)
	}
	fmt.Println()
}
```

Output:

```text
"first line\n"
"second line\n"
"\n"
"last"
"a" "b" "" "c" 
"a," "b," "c" 
"go" "is" "fun" 
"a" "b" "c" 
```

Trim the newline with `strings.TrimSuffix(line, "\n")` if you do not want it. The `bytes` package has the same functions for `[]byte`.

### 4.7 `reflect` iterators

```go
package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	age   int
}

func (User) Greet() string { return "hi" }

func main() {
	t := reflect.TypeFor[User]()

	// Go 1.26+: Type.Fields and Type.Methods.
	for f := range t.Fields() {
		fmt.Printf("%s %s %q\n", f.Name, f.Type, f.Tag.Get("json"))
	}
	for m := range t.Methods() {
		fmt.Println("method:", m.Name)
	}

	// Go 1.23+: Value.Seq ranges over whatever the value holds.
	for v := range reflect.ValueOf([]int{7, 8}).Seq() {
		fmt.Print(v.Int(), " ") // v is the index for slices, like "for i := range s"
	}
	fmt.Println()
	for k, v := range reflect.ValueOf([]string{"a", "b"}).Seq2() {
		fmt.Print(k.Int(), ":", v.String(), " ")
	}
	fmt.Println()
}
```

Output:

```text
Name string "name"
Email string "email"
age int ""
method: Greet
0 1 
0:a 1:b 
```

### 4.8 Edge cases of the standard iterators

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	// slices.All captures the slice header when it is called.
	s := []int{1, 2, 3}
	for i, v := range slices.All(s) {
		if i == 0 {
			s = append(s, 99) // s now points to a NEW array (cap was 3)
			s[1] = 20         // changes the new array only
		}
		fmt.Print(v, " ")
	}
	fmt.Println(" | s =", s)

	// Changes to the SAME array are seen, because the iterator reads lazily.
	t := []int{1, 2, 3}
	for i, v := range slices.All(t) {
		if i == 0 {
			t[2] = 30
		}
		fmt.Print(v, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 2 3  | s = [1 20 3 99]
1 2 30 
```

| Function | Edge case |
| --- | --- |
| `slices.Collect` | Returns `nil` for an empty sequence |
| `slices.Chunk` | Panics if `n < 1`; chunks alias the input |
| `slices.Sorted` | Collects everything first; does not work on infinite sequences |
| `maps.Keys`/`Values` | Random order every time; sort them for output |
| `strings.Lines` | Keeps `"\n"`; an empty string yields nothing; a final line without `"\n"` is still yielded |
| `strings.SplitSeq` | With an empty separator, splits after each UTF-8 sequence, like `Split` |

### 4.9 Practice

1. Print a word-frequency map sorted by count (highest first), using `maps.Keys` and `slices.SortedFunc`.
2. Read a multi-line string with `strings.Lines` and number the non-empty lines.
3. Insert rows into a database (pretend: print them) in batches of 100 with `slices.Chunk`.
4. Write a function that lists all exported fields of any struct type using `reflect.Type.Fields()`.

---

## 5. Iterator adapters

### 5.1 What an adapter is

An **adapter** takes an iterator and returns a new iterator that changes the values (Map), skips some (Filter), limits them (Take), and so on. Adapters are **lazy**: nothing happens until a loop pulls values, and only as many values as needed are produced.

The standard library does not (yet) include `Map`, `Filter` and friends: they live in the `golang.org/x/exp/xiter` proposal. They are short enough to write yourself, and writing them is the best way to master iterators.

### 5.2 Filter, Map, Take

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func Map[In, Out any](seq iter.Seq[In], f func(In) Out) iter.Seq[Out] {
	return func(yield func(Out) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			i++
			if i == n {
				return // stop pulling from seq
			}
		}
	}
}

func main() {
	nums := slices.Values([]int{1, 2, 3, 4, 5, 6, 7, 8})
	even := Filter(nums, func(n int) bool { return n%2 == 0 })
	squares := Map(even, func(n int) int { return n * n })
	fmt.Println(slices.Collect(Take(squares, 3)))
}
```

Output:

```text
[4 16 36]
```

### 5.3 Laziness, shown

Each value flows through the whole chain before the next one is produced. Nothing is computed for values that are never needed:

```go
package main

import (
	"fmt"
	"iter"
)

func Naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; ; i++ {
			fmt.Println("  produce", i)
			if !yield(i) {
				return
			}
		}
	}
}

func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	odd := Filter(Naturals(), func(n int) bool { return n%2 == 1 })
	count := 0
	for v := range odd { // an infinite source is fine: we stop after 2 values
		fmt.Println("got", v)
		count++
		if count == 2 {
			break
		}
	}
}
```

Output:

```text
  produce 1
got 1
  produce 2
  produce 3
got 3
```

Compare that with `slices`-based code, which builds a full intermediate slice at every step and cannot work on an infinite source at all.

### 5.4 A toolbox of adapters

```go
package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Skip drops the first n values.
func Skip[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		i := 0
		for v := range seq {
			if i < n {
				i++
				continue
			}
			if !yield(v) {
				return
			}
		}
	}
}

// TakeWhile yields values while ok returns true.
func TakeWhile[V any](seq iter.Seq[V], ok func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if !ok(v) || !yield(v) {
				return
			}
		}
	}
}

// Concat yields every value of each sequence in turn.
func Concat[V any](seqs ...iter.Seq[V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, s := range seqs {
			for v := range s {
				if !yield(v) {
					return
				}
			}
		}
	}
}

// Reduce folds a sequence into one value. It consumes the whole sequence.
func Reduce[V, A any](seq iter.Seq[V], init A, f func(A, V) A) A {
	acc := init
	for v := range seq {
		acc = f(acc, v)
	}
	return acc
}

// Enumerate adds an index.
func Enumerate[V any](seq iter.Seq[V]) iter.Seq2[int, V] {
	return func(yield func(int, V) bool) {
		i := 0
		for v := range seq {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}

// Dedup drops consecutive duplicates.
func Dedup[V comparable](seq iter.Seq[V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		var prev V
		first := true
		for v := range seq {
			if !first && v == prev {
				continue
			}
			first, prev = false, v
			if !yield(v) {
				return
			}
		}
	}
}

func main() {
	nums := slices.Values([]int{1, 2, 3, 4, 5, 6})
	fmt.Println(slices.Collect(Skip(nums, 4)))
	fmt.Println(slices.Collect(TakeWhile(nums, func(n int) bool { return n < 4 })))
	fmt.Println(slices.Collect(Concat(slices.Values([]int{1}), slices.Values([]int{2, 3}))))
	fmt.Println(Reduce(nums, 0, func(a, n int) int { return a + n }))
	fmt.Println(slices.Collect(Dedup(slices.Values([]string{"a", "a", "b", "a", "a"}))))
	for i, w := range Enumerate(strings.FieldsSeq("go is fun")) {
		fmt.Print(i, ":", w, " ")
	}
	fmt.Println()
}
```

Output:

```text
[5 6]
[1 2 3]
[1 2 3]
21
[a b a]
0:go 1:is 2:fun 
```

### 5.5 Adapters for Seq2

`iter.Seq2` adapters look the same with two values. A common one filters a map:

```go
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

func Filter2[K, V any](seq iter.Seq2[K, V], keep func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, v := range seq {
			if keep(k, v) && !yield(k, v) {
				return
			}
		}
	}
}

func main() {
	prices := map[string]float64{"tea": 2.5, "cake": 4.0, "water": 1.0}
	cheap := maps.Collect(Filter2(maps.All(prices), func(_ string, p float64) bool { return p < 3 }))
	fmt.Println(slices.Sorted(maps.Keys(cheap)))
}
```

Output:

```text
[tea water]
```

### 5.6 Method chaining with generic methods (Go 1.27+)

Plain functions read inside out: `Take(Map(Filter(s, f), g), 3)`. With **generic methods** (Go 1.27+, see [01.generics section 6](../01.generics/README.md#6-generic-methods)) you can build a small fluent wrapper:

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

type Stream[T any] iter.Seq[T]

func From[T any](xs ...T) Stream[T] { return Stream[T](slices.Values(xs)) }

func (s Stream[T]) Filter(keep func(T) bool) Stream[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Go 1.27+: a method with its own type parameter.
func (s Stream[T]) Map[U any](f func(T) U) Stream[U] {
	return func(yield func(U) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func (s Stream[T]) Collect() []T { return slices.Collect(iter.Seq[T](s)) }

func main() {
	out := From(1, 2, 3, 4, 5).
		Filter(func(n int) bool { return n%2 == 1 }).
		Map(func(n int) string { return fmt.Sprintf("<%d>", n) }).
		Collect()
	fmt.Println(out)
}
```

Output:

```text
[<1> <3> <5>]
```

Note `for v := range s` works on `Stream[T]` directly, because its underlying type is a range-able function type.

### 5.7 Rules for writing adapters

1. Check **every** `yield` result and return when it is `false`.
2. Do not read more from the source than needed (`Take` returns as soon as it has `n` values).
3. Do not start consuming the source when the adapter is **created**; only when the returned func runs. Otherwise the adapter is not lazy and not reusable.
4. Functions that consume everything (`Reduce`, `Collect`, `Sorted`, `Count`) return values, not iterators. Never call them on infinite sequences.
5. Keep callbacks (`keep`, `f`) free of surprising side effects; they run lazily, at loop time, maybe never.

### 5.8 Practice

1. Write `Window[V any](seq iter.Seq[V], n int) iter.Seq[[]V]` that yields sliding windows of size `n`. Watch out for reusing the same backing slice.
2. Write `Count`, `Any`, `All` and `Find` consumers.
3. Write `Flatten[V any](seq iter.Seq[iter.Seq[V]]) iter.Seq[V]`.
4. Write `GroupConsecutive[V any, K comparable](seq iter.Seq[V], key func(V) K) iter.Seq2[K, []V]`.

---

## 6. Iterators vs channels

### 6.1 Two ways to produce a stream

Before Go 1.23 the usual way to "yield" values lazily was a **goroutine writing to a channel**:

```go
func Count(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- i
		}
	}()
	return ch
}

for v := range Count(3) { ... }
```

It looks similar to an iterator, but it is a very different machine.

### 6.2 The leak problem with channel generators

If the consumer stops early, the producer goroutine is blocked forever on `ch <- i`. That is a **goroutine leak**:

```go
package main

import (
	"fmt"
	"iter"
	"runtime"
	"time"
)

func CountChan(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- i // blocks forever if nobody reads
		}
	}()
	return ch
}

func CountIter(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	before := runtime.NumGoroutine()

	for i := 0; i < 100; i++ {
		for v := range CountChan(1000) {
			if v == 2 {
				break // the producer goroutine is now stuck
			}
		}
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("leaked goroutines (channel):", runtime.NumGoroutine()-before)

	before = runtime.NumGoroutine()
	for i := 0; i < 100; i++ {
		for v := range CountIter(1000) {
			if v == 2 {
				break // the iterator simply returns
			}
		}
	}
	fmt.Println("leaked goroutines (iterator):", runtime.NumGoroutine()-before)
}
```

Output:

```text
leaked goroutines (channel): 100
leaked goroutines (iterator): 0
```

You can fix the channel version with a `done` channel or a `context.Context`, but every caller must remember to cancel. The iterator version has nothing to leak.

### 6.3 Comparison

| | Iterator (`iter.Seq`) | Channel + goroutine |
| --- | --- | --- |
| Runs on | The caller's goroutine | A separate goroutine |
| Concurrency | None. Strictly one value at a time | Producer and consumer run at the same time |
| Early stop | Automatic: `yield` returns `false` | Needs `done` channel / context, or it leaks |
| Cleanup | `defer` in the iterator runs on break | Producer must notice cancellation |
| Cost per value | A function call (often inlined) | Channel send + receive + scheduler work: much slower |
| Panics | Propagate to the caller's loop | Crash the program from the producer goroutine |
| Errors | Yield `(T, error)` or `Err()` method | Send a result struct, or a separate error channel |
| Multiple consumers | No (each loop is its own run) | Yes, many goroutines can receive |
| Buffering / backpressure | Not needed | Buffer size controls it |
| Across goroutines / `select` | No | Yes |

### 6.4 When to use which

Use an **iterator** when:

- you are walking a data structure or a computed sequence;
- the consumer is a single loop on one goroutine;
- you want early `break` to be free and safe.

Use a **channel** when:

- the producer does real **concurrent** work (I/O, CPU in parallel) and you want it to run ahead;
- several goroutines produce or consume (fan-out, fan-in, worker pools, see [06.concurrency-patterns](../06.concurrency-patterns/README.md));
- you need `select` with timeouts or cancellation.

### 6.5 Bridging the two

A channel can be wrapped as an iterator, so APIs can accept `iter.Seq` regardless of the source:

```go
package main

import (
	"fmt"
	"iter"
	"slices"
)

// FromChan ranges over a channel until it is closed or the loop stops.
// Note: stopping early does NOT stop the producer; that is the caller's job.
func FromChan[T any](ch <-chan T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range ch {
			if !yield(v) {
				return
			}
		}
	}
}

func main() {
	ch := make(chan string, 3)
	ch <- "a"
	ch <- "b"
	ch <- "c"
	close(ch)
	fmt.Println(slices.Collect(FromChan(ch)))
}
```

Output:

```text
[a b c]
```

And an iterator can feed a channel when you **need** concurrency. The context makes sure the goroutine can always exit:

```go
package main

import (
	"context"
	"fmt"
	"iter"
	"slices"
)

func ToChan[T any](ctx context.Context, seq iter.Seq[T]) <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		for v := range seq {
			select {
			case ch <- v:
			case <-ctx.Done():
				return // consumer gave up: stop, no leak
			}
		}
	}()
	return ch
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for v := range ToChan(ctx, slices.Values([]int{10, 20, 30})) {
		fmt.Println(v)
		if v == 20 {
			cancel()
			break
		}
	}
}
```

Output:

```text
10
20
```

### 6.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Channel generator for a simple sequence | Use an iterator |
| Channel generator without cancellation | Accept a `context.Context` and `select` on `ctx.Done()` |
| Calling `yield` from a goroutine started by the iterator | Not allowed. Collect results back on the iterator's goroutine, then yield |
| Expecting an iterator to run "in the background" | It runs only while the loop runs |

### 6.7 Practice

1. Rewrite a channel-based generator from your own code (or from an old tutorial) as an `iter.Seq`. Measure both with a benchmark.
2. Write `ParallelMap[T, U any](ctx, seq iter.Seq[T], workers int, f func(T) U) iter.Seq[U]` that runs `f` on worker goroutines but yields results on the caller's goroutine. Does it keep order?
3. Explain in your own words why `yield` must not be called from another goroutine.

---

## Summary

- A **push iterator** is a function `func(yield func(V) bool)`; `for v := range f` calls it. `iter.Seq[V]` and `iter.Seq2[K, V]` name the shapes.
- Always write `if !yield(v) { return }`. Calling `yield` after `false` panics.
- `break`, `continue`, `return`, labels and `defer` behave just like in normal loops. Panics from the body pass through the iterator, so its `defer`s run; never swallow them.
- Iterators are lazy and can be infinite. Document whether yours is reusable or single-use.
- `iter.Pull` turns a push iterator into `next()`/`stop()`. Always `defer stop()`.
- Learn `slices.All/Values/Backward/Collect/Sorted/Chunk`, `maps.All/Keys/Values/Collect/Insert`, and the Go 1.24 `strings`/`bytes` `...Seq` functions and `Lines`.
- Adapters (`Filter`, `Map`, `Take`, ...) are a few lines each; Go 1.27 generic methods let you chain them.
- Use iterators for sequential walks; use channels for real concurrency. Channel generators without cancellation leak goroutines.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can write an iterator for a tree that stops correctly on `break`.
- [ ] You can explain when to use `iter.Pull` and why `stop` must be called.
- [ ] You can write `Filter`, `Map` and `Take` without looking.
- [ ] You have solved the practice questions in each section.

---

[← 01.generics](../01.generics/README.md) | [↑ 02.advanced](../README.md) | [03.advanced-errors →](../03.advanced-errors/README.md)
