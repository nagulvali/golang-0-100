# Maps

> **Level:** Beginner · **Lessons:** 3 · **Reading time:** ~45 min · Part of [01.basics](../README.md)
>
> **Go version:** examples target Go 1.27 (current stable). Features that need a newer Go than 1.0 are marked, for example *(Go 1.21+)*.

## Goal

Maps, the comma-ok idiom and the maps package. After this topic you can create, read, update, delete and loop over maps, tell a missing key apart from a zero value, and use the standard `maps` package with confidence, without falling into any of the classic map traps.

## Contents

- [1. Maps](#1-maps)
  - [1.1 What is a map?](#11-what-is-a-map)
  - [1.2 Creating maps](#12-creating-maps)
  - [1.3 Reading, writing and len](#13-reading-writing-and-len)
  - [1.4 The nil map](#14-the-nil-map)
  - [1.5 Which types can be keys?](#15-which-types-can-be-keys)
  - [1.6 Looping over a map](#16-looping-over-a-map)
  - [1.7 Maps are references](#17-maps-are-references)
  - [1.8 Map values are not addressable](#18-map-values-are-not-addressable)
  - [1.9 Common map patterns](#19-common-map-patterns)
  - [1.10 Maps and concurrency](#110-maps-and-concurrency)
  - [1.11 Under the hood](#111-under-the-hood)
- [2. Comma-ok, delete and clear](#2-comma-ok-delete-and-clear)
  - [2.1 The comma-ok idiom](#21-the-comma-ok-idiom)
  - [2.2 delete](#22-delete)
  - [2.3 clear](#23-clear)
  - [2.4 Changing a map while looping over it](#24-changing-a-map-while-looping-over-it)
- [3. The maps package](#3-the-maps-package)
  - [Clone and Copy](#clone-and-copy)
  - [Equal and EqualFunc](#equal-and-equalfunc)
  - [DeleteFunc](#deletefunc)
  - [Keys, Values, All (iterators)](#keys-values-all-iterators)
  - [Collect and Insert](#collect-and-insert)
  - [Writing your own generic map helper](#writing-your-own-generic-map-helper)
- [Quick reference](#quick-reference)
- [Common mistakes](#common-mistakes)
- [Edge cases and gotchas](#edge-cases-and-gotchas)
- [Summary](#summary)
- [Practice questions](#practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. Maps

### 1.1 What is a map?

A **map** is an unordered collection of **key → value** pairs. You give it a key, it gives you back the value stored under that key, fast. Other languages call this a dictionary, hash map, hash table or associative array.

```
map[string]int
    ^^^^^^ ^^^
    key    value
    type   type
```

- Every key in a map is **unique**. Writing to an existing key replaces its value.
- All keys have the same type, and all values have the same type.
- Lookups, inserts and deletes take **constant time on average** (O(1)), no matter how big the map is.
- A map has **no order**. Go deliberately randomizes the order in which you loop over a map.

```go
package main

import "fmt"

func main() {
	ages := map[string]int{
		"alice": 31,
		"bob":   25,
	}

	ages["carol"] = 40         // add a new key
	ages["bob"] = 26           // replace an existing value
	fmt.Println(ages["alice"]) // read a value
	fmt.Println(len(ages))     // number of keys
	fmt.Println(ages)          // fmt prints maps sorted by key
}
```

Output:

```text
31
3
map[alice:31 bob:26 carol:40]
```

> **Tip:** `fmt.Println` and friends print maps **sorted by key** (since Go 1.12) to make output stable. That is a feature of `fmt`, not of the map. A `for range` loop is still random.

### 1.2 Creating maps

There are four ways to get a map. Only three of them give you a map you can write to.

| Way | Code | Usable for writes? |
| --- | --- | --- |
| Zero value | `var m map[string]int` | ❌ No, it is `nil` |
| Empty literal | `m := map[string]int{}` | ✅ Yes |
| Literal with data | `m := map[string]int{"a": 1}` | ✅ Yes |
| `make` | `m := make(map[string]int)` | ✅ Yes |
| `make` with size hint | `m := make(map[string]int, 100)` | ✅ Yes, preallocated |

```go
package main

import "fmt"

func main() {
	var a map[string]int            // nil map
	b := map[string]int{}           // empty, ready to use
	c := make(map[string]int)       // empty, ready to use
	d := make(map[string]int, 1000) // room for ~1000 keys before it grows
	e := map[string]int{"x": 1, "y": 2}

	fmt.Println(a == nil, b == nil, c == nil, d == nil)
	fmt.Println(len(a), len(b), len(c), len(d), len(e))
}
```

Output:

```text
true false false false
0 0 0 0 2
```

**The size hint.** `make(map[K]V, n)` does **not** limit the map to `n` keys and does not create `n` keys. It only tells the runtime to reserve room so that the first `n` inserts do not trigger re-growth. Use it when you know roughly how many keys you will add. `len` is still 0. A negative constant hint is a compile error; a negative hint from a variable is simply treated as no hint.

> There is **no `cap()` for maps**. `cap(m)` does not compile.

**Map literals** can be written on many lines. Every line needs a trailing comma, including the last one:

```go
colors := map[string]string{
	"red":   "#ff0000",
	"green": "#00ff00",
	"blue":  "#0000ff", // this comma is required
}
```

**Composite values in literals.** When the value (or key) type is a struct, array, slice or map, you can leave the type name out inside the literal:

```go
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	// Long form: map[string]Point{"origin": Point{0, 0}}
	places := map[string]Point{
		"origin": {0, 0},
		"home":   {3, 4},
	}

	// Works for keys too.
	names := map[Point]string{
		{0, 0}: "origin",
		{3, 4}: "home",
	}

	// Map of slices.
	tags := map[string][]string{
		"go":   {"fast", "simple"},
		"rust": {"safe"},
	}

	fmt.Println(places["home"], names[Point{3, 4}], tags["go"])
}
```

Output:

```text
{3 4} home [fast simple]
```

**Duplicate constant keys are a compile error** in a literal:

```go
// compile error
package main

func main() {
	m := map[string]int{
		"a": 1,
		"a": 2,
	}
	_ = m
}
```

```text
duplicate key "a" in map literal
```

Duplicate keys that are not constants (for example two variables with the same value) are **not** detected; the later one silently wins.

### 1.3 Reading, writing and len

| Operation | Syntax | Notes |
| --- | --- | --- |
| Write / update | `m[k] = v` | Adds the key or replaces its value |
| Read | `v := m[k]` | Missing key gives the **zero value** of `V` |
| Read with check | `v, ok := m[k]` | `ok` is `false` if the key is missing ([section 2.1](#21-the-comma-ok-idiom)) |
| Delete | `delete(m, k)` | No-op if the key is missing ([section 2.2](#22-delete)) |
| Delete all | `clear(m)` | *(Go 1.21+)* ([section 2.3](#23-clear)) |
| Count | `len(m)` | Number of keys, O(1) |
| Compound update | `m[k] += 1`, `m[k]++` | Reads (zero if missing), then writes |

The most important rule: **reading a missing key never fails**. You get the zero value of the value type:

```go
package main

import "fmt"

func main() {
	scores := map[string]int{"alice": 10}
	names := map[int]string{}
	flags := map[string]bool{}
	lists := map[string][]int{}

	fmt.Println(scores["nobody"])  // 0
	fmt.Printf("%q\n", names[42])  // ""
	fmt.Println(flags["missing"])  // false
	fmt.Println(lists["x"] == nil) // true, a nil slice
	fmt.Println(len(lists["x"]))   // 0, safe on a nil slice
	fmt.Println(len(scores))       // reading did NOT add keys
}
```

Output:

```text
0
""
false
true
0
1
```

This zero-value behaviour makes counting and grouping very short, because `m[k]++` and `m[k] = append(m[k], x)` work even for keys that do not exist yet:

```go
package main

import "fmt"

func main() {
	words := []string{"go", "is", "fun", "go", "go", "is"}

	count := map[string]int{}
	for _, w := range words {
		count[w]++ // missing key reads as 0, then becomes 1
	}
	fmt.Println(count)

	byLen := map[int][]string{}
	for _, w := range words {
		byLen[len(w)] = append(byLen[len(w)], w) // append to a nil slice is fine
	}
	fmt.Println(byLen)
}
```

Output:

```text
map[fun:1 go:3 is:2]
map[2:[go is go go is] 3:[fun]]
```

### 1.4 The nil map

The zero value of a map type is `nil`. A nil map behaves like an **empty, read-only** map:

| Operation on a nil map | Result |
| --- | --- |
| `m[k]` (read) | zero value, no panic |
| `v, ok := m[k]` | zero value, `false` |
| `len(m)` | `0` |
| `for range m` | runs zero times |
| `delete(m, k)` | no-op, no panic |
| `clear(m)` | no-op, no panic |
| `m == nil` | `true` |
| **`m[k] = v` (write)** | **panic: assignment to entry in nil map** |

```go
package main

import "fmt"

func main() {
	var m map[string]int

	fmt.Println(m["a"], len(m)) // reading is fine
	for k, v := range m {       // loops zero times
		fmt.Println(k, v)
	}
	delete(m, "a") // fine

	m["a"] = 1 // boom
}
```

Output:

```text
0 0
panic: assignment to entry in nil map
```

The usual fix is to create the map before writing, often lazily:

```go
type Graph struct {
	edges map[string][]string
}

func (g *Graph) AddEdge(from, to string) {
	if g.edges == nil {
		g.edges = make(map[string][]string) // lazy init
	}
	g.edges[from] = append(g.edges[from], to)
}
```

> **Nil vs empty in JSON:** `encoding/json` marshals a nil map as `null` and an empty map as `{}`. If an API must return `{}`, initialize the map.

### 1.5 Which types can be keys?

The key type must be **comparable**: Go must be able to use `==` on it. The value type can be anything.

| Key type | Allowed? |
| --- | --- |
| `bool`, all integers, floats, complex numbers | ✅ |
| `string` | ✅ |
| Pointers, channels | ✅ (compared by identity / address) |
| Arrays of comparable types, e.g. `[2]int` | ✅ |
| Structs whose fields are all comparable | ✅ |
| Interfaces, e.g. `any`, `error` | ✅ at compile time, but **can panic** at run time (see below) |
| Slices, maps, functions | ❌ compile error |
| Structs or arrays containing a slice, map or function | ❌ compile error |

```go
// compile error
package main

func main() {
	m := map[[]int]string{}
	_ = m
}
```

```text
invalid map key type []int
```

**Composite keys.** Structs and arrays make great multi-part keys. This is much cleaner than gluing strings together:

```go
package main

import "fmt"

type Cell struct{ Row, Col int }

func main() {
	board := map[Cell]string{}
	board[Cell{0, 0}] = "X"
	board[Cell{1, 1}] = "O"

	fmt.Println(board[Cell{1, 1}])
	fmt.Println(board[Cell{2, 2}] == "") // empty cell

	// Arrays work the same way.
	seen := map[[2]int]bool{{0, 0}: true}
	fmt.Println(seen[[2]int{0, 0}])
}
```

Output:

```text
O
true
true
```

**Interface keys can panic.** With a key type like `any`, the compiler cannot know what you will store. If the *dynamic* value is a slice, map or func, the program panics when it hashes the key:

```go
package main

import "fmt"

func main() {
	m := map[any]string{}
	m[1] = "int"
	m["1"] = "string" // a different key from the int 1
	fmt.Println(len(m))

	m[[]int{1}] = "slice" // panics at run time
}
```

Output:

```text
2
panic: runtime error: hash of unhashable type []int
```

**Floating-point keys** are allowed but tricky. `+0.0` and `-0.0` are equal, so they are the same key. `NaN` is never equal to anything, even itself, so every `m[NaN] = v` adds a **new** entry you can never read back (see [Edge cases](#edge-cases-and-gotchas)). Avoid float keys unless you really need them; round or convert to an integer or string first.

### 1.6 Looping over a map

Use `for range`. You can take the key, the key and value, or nothing:

```go
for k, v := range m { ... } // key and value
for k := range m { ... }    // keys only
for _, v := range m { ... } // values only
for range m { ... }         // just repeat len(m) times
```

**The order is random, on purpose.** Go randomizes map iteration order so that nobody writes code that depends on it. Two loops over the same map in the same program can visit keys in a different order.

When you need a stable order, collect the keys, sort them, then loop over the sorted keys. Since Go 1.23 this is one line with `maps.Keys` and `slices.Sorted`:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pear": 3, "apple": 7, "fig": 0, "banana": 12}

	// Go 1.23+: sorted keys in one line.
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		fmt.Printf("%-7s %2d\n", name, stock[name])
	}

	// Works on any Go version: build and sort the slice yourself.
	keys := make([]string, 0, len(stock))
	for k := range stock {
		keys = append(keys, k)
	}
	slices.Sort(keys) // Go 1.21+, or sort.Strings(keys) on older Go
	fmt.Println(keys)
}
```

Output:

```text
apple    7
banana  12
fig      0
pear     3
[apple banana fig pear]
```

Sorting by **value** instead of key, highest first:

```go
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	votes := map[string]int{"go": 50, "rust": 42, "zig": 9, "c": 42}

	names := slices.Collect(maps.Keys(votes))
	slices.SortFunc(names, func(a, b string) int {
		// higher votes first; ties broken by name so the order is stable
		if c := cmp.Compare(votes[b], votes[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	for _, n := range names {
		fmt.Println(n, votes[n])
	}
}
```

Output:

```text
go 50
c 42
rust 42
zig 9
```

The loop variables `k` and `v` are **copies**. Changing `v` inside the loop does not change the map; write back with `m[k] = ...`:

```go
package main

import "fmt"

func main() {
	prices := map[string]float64{"tea": 2, "cake": 4}

	for _, v := range prices {
		v *= 2 // changes only the copy
		_ = v
	}
	fmt.Println(prices)

	for k, v := range prices {
		prices[k] = v * 2 // updating existing keys while looping is safe
	}
	fmt.Println(prices)
}
```

Output:

```text
map[cake:4 tea:2]
map[cake:8 tea:4]
```

### 1.7 Maps are references

A map variable holds a small pointer to the real data structure inside the runtime. So:

- **Assigning** a map to another variable does not copy it. Both names see the same data.
- **Passing** a map to a function lets the function change the caller's map, with no pointer needed.

```go
package main

import "fmt"

func addBonus(m map[string]int) {
	for k := range m {
		m[k] += 100 // the caller sees this
	}
}

func main() {
	a := map[string]int{"x": 1}
	b := a // b and a are the SAME map

	b["y"] = 2
	fmt.Println(a) // a sees the new key

	addBonus(a)
	fmt.Println(b)
}
```

Output:

```text
map[x:1 y:2]
map[x:101 y:102]
```

To get an independent copy, use `maps.Clone` (Go 1.21+) or copy the keys in a loop. See [section 3](#3-the-maps-package).

There is one exception: if a function **assigns a new map** to its parameter (for example `m = make(...)` to initialize a nil map), the caller does not see it, because the variable itself was copied. Return the map instead, or pass a `*map[K]V` (rarely needed).

```go
package main

import "fmt"

func initBad(m map[string]int) {
	m = map[string]int{"a": 1} // replaces the local copy only
	_ = m
}

func initGood() map[string]int {
	return map[string]int{"a": 1}
}

func main() {
	var m map[string]int
	initBad(m)
	fmt.Println(m == nil) // still nil

	m = initGood()
	fmt.Println(m)
}
```

Output:

```text
true
map[a:1]
```

**Maps are not comparable.** You can only compare a map to `nil`. `a == b` for two maps is a compile error. Use `maps.Equal` instead ([section 3](#3-the-maps-package)).

### 1.8 Map values are not addressable

Go may move map entries around in memory when the map grows, so you **cannot take the address of a map element** and you **cannot assign to a field of a struct stored in a map**.

```go
// compile error
package main

type Player struct {
	Name  string
	Score int
}

func main() {
	team := map[string]Player{"ana": {"Ana", 0}}
	team["ana"].Score = 10 // not allowed
	p := &team["ana"]      // not allowed either
	_ = p
}
```

```text
cannot assign to struct field team["ana"].Score in map
invalid operation: cannot take address of team["ana"]
```

Two fixes:

```go
package main

import "fmt"

type Player struct {
	Name  string
	Score int
}

func main() {
	// Fix 1: copy out, change, store back.
	team := map[string]Player{"ana": {"Ana", 0}}
	p := team["ana"]
	p.Score = 10
	team["ana"] = p
	fmt.Println(team["ana"])

	// Fix 2: store pointers, then change through the pointer.
	team2 := map[string]*Player{"ana": {"Ana", 0}}
	team2["ana"].Score = 10 // OK: the map holds a pointer, the struct lives elsewhere
	fmt.Println(*team2["ana"])
}
```

Output:

```text
{Ana 10}
{Ana 10}
```

With pointer values, remember that reading a **missing** key returns a `nil` pointer, and `team2["bob"].Score = 1` would panic with a nil pointer dereference.

> Things that look like modifying in place but are fine: `m[k]++`, `m[k] += 2`, `m[k] = append(m[k], x)`. Each of them reads the value, computes a new one, and stores it back with `m[k] = ...`. For a slice value, `m[k][0] = 1` is also fine, because it changes the slice's backing array, not the map entry.

### 1.9 Common map patterns

**Set.** Go has no set type. Use `map[T]struct{}` (the empty struct uses zero bytes) or `map[T]bool` (easier to read).

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	// map[T]struct{}: the value takes no memory.
	seen := map[string]struct{}{}
	for _, w := range []string{"a", "b", "a", "c", "b"} {
		seen[w] = struct{}{}
	}
	_, hasA := seen["a"]
	_, hasZ := seen["z"]
	fmt.Println(len(seen), hasA, hasZ)

	// map[T]bool: reads nicely, because a missing key gives false.
	allowed := map[string]bool{"admin": true, "editor": true}
	fmt.Println(allowed["admin"], allowed["guest"])

	// Unique, sorted values.
	fmt.Println(slices.Sorted(maps.Keys(seen)))
}
```

Output:

```text
3 true false
true false
[a b c]
```

| Set style | Memory per value | Membership test |
| --- | --- | --- |
| `map[T]struct{}` | 0 bytes | `_, ok := s[x]` |
| `map[T]bool` | 1 byte | `s[x]` |

**Nested maps.** The inner map must be created before you write into it:

```go
package main

import "fmt"

func main() {
	// city -> street -> house count
	data := map[string]map[string]int{}

	add := func(city, street string) {
		inner, ok := data[city]
		if !ok {
			inner = map[string]int{}
			data[city] = inner
		}
		inner[street]++
	}

	add("Paris", "Rue A")
	add("Paris", "Rue A")
	add("Rome", "Via B")

	fmt.Println(data)
	fmt.Println(data["Berlin"]["X"]) // reading through a missing inner map is safe: 0
}
```

Output:

```text
map[Paris:map[Rue A:2] Rome:map[Via B:1]]
0
```

> Often a **struct key** is simpler than a map of maps: `map[[2]string]int` or `map[struct{ City, Street string }]int` needs no inner initialization.

**Lookup tables and dispatch.** Values can be functions:

```go
package main

import "fmt"

func main() {
	ops := map[string]func(a, b int) int{
		"+": func(a, b int) int { return a + b },
		"-": func(a, b int) int { return a - b },
		"*": func(a, b int) int { return a * b },
	}

	for _, op := range []string{"+", "*", "/"} {
		if f, ok := ops[op]; ok {
			fmt.Println(op, f(6, 3))
		} else {
			fmt.Println(op, "unsupported")
		}
	}
}
```

Output:

```text
+ 9
* 18
/ unsupported
```

**Inverting a map** (value → key). Only safe if the values are unique; otherwise later keys overwrite earlier ones and, because iteration order is random, the winner is random.

```go
inv := make(map[int]string, len(m))
for k, v := range m {
	inv[v] = k
}
```

**Memoization / caching:**

```go
package main

import "fmt"

var memo = map[int]int{}

func fib(n int) int {
	if n < 2 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	v := fib(n-1) + fib(n-2)
	memo[n] = v
	return v
}

func main() {
	fmt.Println(fib(90))
}
```

Output:

```text
2880067194370816120
```

### 1.10 Maps and concurrency

Maps are **not safe for concurrent use**. Many goroutines may *read* a map at the same time, but if any goroutine *writes* while another reads or writes, the program crashes with an error you cannot recover from:

```text
fatal error: concurrent map writes
fatal error: concurrent map read and map write
```

This is a `fatal error`, not a panic: `recover` cannot catch it. Run your tests with `go test -race` to find these bugs early. The fixes, covered in detail in the concurrency topics:

| Option | When to use |
| --- | --- |
| `sync.Mutex` / `sync.RWMutex` around a normal map | The default choice. Simple and fast. |
| `sync.Map` | Keys written once and read many times, or goroutines working on disjoint keys. |
| One goroutine owns the map, others send it messages on a channel | When it fits your design. |

```go
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	m  map[string]int
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key]++
}

func main() {
	c := Counter{m: map[string]int{}}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc("hits")
		}()
	}
	wg.Wait()
	fmt.Println(c.m["hits"])
}
```

Output:

```text
1000
```

### 1.11 Under the hood

You do not need this to use maps, but it explains their behaviour.

- A map variable is a pointer to a runtime structure (this is why it acts like a reference, and why `unsafe.Sizeof` of any map variable is 8 bytes on 64-bit systems).
- The key is **hashed**; the hash decides where the entry lives. That is why keys must be comparable: Go must hash them and check equality on collisions.
- Since **Go 1.24** the runtime uses a **Swiss table** design (groups of 8 slots with a small control word per group). It is faster and uses less memory than the older bucket design. Your code does not change.
- When the map gets too full it **grows** and entries move. This is why map elements are not addressable.
- Each `range` loop starts at a random position, which is where the random order comes from.
- **Maps never shrink.** Deleting keys (or `clear`) frees the entries for reuse, but the table keeps its size. If a map once held millions of keys and now holds a few, copy the survivors into a new map (`maps.Clone` or a loop) and drop the old one so the garbage collector can reclaim it.

---

## 2. Comma-ok, delete and clear

### 2.1 The comma-ok idiom

Because a missing key returns the zero value, `m[k]` alone cannot tell you **"the key is missing"** apart from **"the key is there, and its value is zero"**. The two-value form solves this:

```go
v, ok := m[k]
```

- `ok == true`: the key exists, `v` is its value.
- `ok == false`: the key is missing, `v` is the zero value.

The name `ok` is only a convention; any name works.

```go
package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 0, "pear": 5}

	fmt.Println(stock["apple"], stock["kiwi"]) // both 0: ambiguous!

	if n, ok := stock["apple"]; ok {
		fmt.Println("apple in catalogue, stock:", n)
	}
	if _, ok := stock["kiwi"]; !ok {
		fmt.Println("kiwi not in catalogue")
	}
}
```

Output:

```text
0 0
apple in catalogue, stock: 0
kiwi not in catalogue
```

The `if v, ok := m[k]; ok { ... }` form is the idiomatic way: `v` and `ok` only exist inside the `if` (and its `else`), so they do not leak into the rest of the function.

You can also use comma-ok with plain assignment (`=`) to existing variables:

```go
var v int
var found bool
v, found = m["x"]
```

**When do you need comma-ok?**

| Situation | Need comma-ok? |
| --- | --- |
| Zero value is a valid stored value (`0`, `""`, `false`, `nil`) | ✅ Yes |
| Checking set membership with `map[T]struct{}` | ✅ Yes |
| Values are never zero, or "missing" and "zero" mean the same to you | ❌ No, `m[k]` is enough |
| Counting with `m[k]++` | ❌ No |

**The same "comma-ok" shape appears elsewhere in Go:**

| Expression | `ok` means |
| --- | --- |
| `v, ok := m[k]` | key is present |
| `v, ok := x.(T)` | type assertion succeeded (topic 13) |
| `v, ok := <-ch` | value came from a send, not from a closed channel |

### 2.2 delete

`delete(m, k)` removes the key and its value.

- If the key is missing, it does nothing.
- If the map is `nil`, it does nothing.
- It returns nothing. If you need the old value, read it first.

```go
package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	delete(m, "b")
	delete(m, "zzz") // missing key: no-op, no error
	fmt.Println(m, len(m))

	var nilMap map[string]int
	delete(nilMap, "a") // also a no-op

	// "pop": read and delete
	if v, ok := m["a"]; ok {
		delete(m, "a")
		fmt.Println("popped", v)
	}
	fmt.Println(m)
}
```

Output:

```text
map[a:1 c:3] 2
popped 1
map[c:3]
```

> Setting a value to its zero value is **not** the same as deleting: `m["a"] = 0` keeps the key, so `len(m)` and comma-ok still see it.

To delete many keys by a rule, use `maps.DeleteFunc` *(Go 1.21+)*, or delete inside a `range` loop, which is safe ([section 2.4](#24-changing-a-map-while-looping-over-it)).

### 2.3 clear

*(Go 1.21+)* `clear(m)` deletes **every** key. The map stays usable (and stays non-nil); `len(m)` becomes 0.

```go
package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2}
	alias := m

	clear(m)
	fmt.Println(m, len(m), m == nil)
	fmt.Println(alias) // same map, so it is empty too

	m["c"] = 3 // still usable
	fmt.Println(m)

	// clear on a SLICE is different: it zeroes elements but keeps the length.
	s := []int{1, 2, 3}
	clear(s)
	fmt.Println(s, len(s))
}
```

Output:

```text
map[] 0 false
map[]
map[c:3]
[0 0 0] 3
```

**`clear(m)` vs `m = make(...)`:**

| | `clear(m)` | `m = make(map[K]V)` |
| --- | --- | --- |
| Other variables pointing to the same map | also see an empty map | still see the old data |
| Memory of the old table | kept and reused | old map freed by GC if nothing else uses it |
| Removes `NaN` keys | ✅ yes | ✅ yes (new map) |

Before Go 1.21 you had to write a loop. The compiler recognises this exact loop and turns it into a fast clear:

```go
for k := range m {
	delete(m, k)
}
```

The loop cannot remove `NaN` keys (because `delete(m, NaN)` never matches), but `clear` can.

### 2.4 Changing a map while looping over it

The Go spec gives clear rules for changing a map inside its own `range` loop:

| Change during `range` | Safe? | What happens |
| --- | --- | --- |
| Update the value of the current or any existing key | ✅ | Fine |
| `delete` the current key | ✅ | Fine |
| `delete` a key not yet visited | ✅ | That key will **not** be visited |
| Add a new key | ✅ no crash | The new key **may or may not** be visited. Do not rely on either. |

```go
package main

import "fmt"

func main() {
	m := map[int]string{1: "one", 2: "two", 3: "three", 4: "four"}

	for k := range m {
		if k%2 == 0 {
			delete(m, k) // safe
		}
	}
	fmt.Println(m)
}
```

Output:

```text
map[1:one 3:three]
```

If you need to add keys based on the existing ones, collect the changes in a separate map (or slice) first, then apply them after the loop. That way the result never depends on the random order.

---

## 3. The maps package

*(Go 1.21+, iterator functions Go 1.23+)* The standard library package `maps` has generic helpers that work on any map type. Import it with `import "maps"`.

| Function | Since | What it does |
| --- | --- | --- |
| `maps.Clone(m)` | 1.21 | Returns a new map with the same keys and values (**shallow** copy). `Clone(nil)` is `nil`. |
| `maps.Copy(dst, src)` | 1.21 | Copies all pairs of `src` into `dst`, overwriting existing keys. |
| `maps.Equal(m1, m2)` | 1.21 | Same keys and equal values? Values must be comparable. |
| `maps.EqualFunc(m1, m2, eq)` | 1.21 | Like `Equal`, with your own value comparison. |
| `maps.DeleteFunc(m, del)` | 1.21 | Deletes every pair for which `del(k, v)` returns true. |
| `maps.Keys(m)` | 1.23 | Iterator (`iter.Seq[K]`) over the keys. |
| `maps.Values(m)` | 1.23 | Iterator (`iter.Seq[V]`) over the values. |
| `maps.All(m)` | 1.23 | Iterator (`iter.Seq2[K, V]`) over key/value pairs. |
| `maps.Collect(seq)` | 1.23 | Builds a new map from an `iter.Seq2[K, V]`. |
| `maps.Insert(m, seq)` | 1.23 | Adds pairs from an `iter.Seq2[K, V]` into `m`. |

> **Version note:** before Go 1.23 many tutorials used `golang.org/x/exp/maps`, where `Keys` and `Values` returned **slices**. In the standard library they return **iterators**. Wrap them with `slices.Collect` or `slices.Sorted` to get a slice.

### Clone and Copy

```go
package main

import (
	"fmt"
	"maps"
)

func main() {
	orig := map[string]int{"a": 1, "b": 2}

	cp := maps.Clone(orig) // independent copy
	cp["a"] = 100
	fmt.Println(orig, cp)

	defaults := map[string]int{"timeout": 30, "retries": 3}
	user := map[string]int{"retries": 5}

	cfg := maps.Clone(defaults)
	maps.Copy(cfg, user) // user values win
	fmt.Println(cfg)

	var nilMap map[string]int
	fmt.Println(maps.Clone(nilMap) == nil) // nil in, nil out
}
```

Output:

```text
map[a:1 b:2] map[a:100 b:2]
map[retries:5 timeout:30]
true
```

**Shallow copy warning.** `Clone` copies the values themselves. If the values are slices, maps or pointers, the clone shares what they point to:

```go
package main

import (
	"fmt"
	"maps"
)

func main() {
	orig := map[string][]int{"x": {1, 2, 3}}
	cp := maps.Clone(orig)

	cp["x"][0] = 999 // changes the SHARED backing array
	fmt.Println(orig["x"])

	cp["x"] = []int{7} // replacing the value only affects cp
	fmt.Println(orig["x"], cp["x"])
}
```

Output:

```text
[999 2 3]
[999 2 3] [7]
```

For a deep copy, loop and clone each value: `for k, v := range orig { cp[k] = slices.Clone(v) }`.

**`Copy` into a nil map panics** if `src` has any entries, because it writes into `dst`:

```go
package main

import "maps"

func main() {
	var dst map[string]int
	maps.Copy(dst, map[string]int{}) // fine: nothing to copy
	maps.Copy(dst, map[string]int{"a": 1})
}
```

Output:

```text
panic: assignment to entry in nil map
```

### Equal and EqualFunc

```go
package main

import (
	"fmt"
	"maps"
	"strings"
)

func main() {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"y": 2, "x": 1}
	c := map[string]int{"x": 1}
	fmt.Println(maps.Equal(a, b), maps.Equal(a, c))

	// A nil map and an empty map are Equal (same keys: none).
	var n map[string]int
	fmt.Println(maps.Equal(n, map[string]int{}))

	// Case-insensitive value comparison.
	u := map[int]string{1: "Go", 2: "Rust"}
	v := map[int]string{1: "go", 2: "RUST"}
	fmt.Println(maps.EqualFunc(u, v, strings.EqualFold))

	// Values that are slices are not comparable: use EqualFunc.
	s1 := map[string][]int{"k": {1, 2}}
	s2 := map[string][]int{"k": {1, 2}}
	fmt.Println(maps.EqualFunc(s1, s2, func(x, y []int) bool {
		return fmt.Sprint(x) == fmt.Sprint(y) // or slices.Equal(x, y)
	}))
}
```

Output:

```text
true false
true
true
true
```

### DeleteFunc

```go
package main

import (
	"fmt"
	"maps"
)

func main() {
	stock := map[string]int{"apple": 0, "pear": 5, "fig": 0, "kiwi": 2}

	maps.DeleteFunc(stock, func(name string, qty int) bool {
		return qty == 0 // remove sold-out items
	})
	fmt.Println(stock)
}
```

Output:

```text
map[kiwi:2 pear:5]
```

### Keys, Values, All (iterators)

*(Go 1.23+)* These return **iterators**, functions you can `range` over directly. They do not build a slice, so they are cheap. Their order is random, like any map loop.

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	m := map[string]int{"b": 2, "a": 1, "c": 3}

	sum := 0
	for v := range maps.Values(m) { // range over an iterator
		sum += v
	}
	fmt.Println("sum:", sum)

	keys := slices.Sorted(maps.Keys(m)) // sorted []string
	fmt.Println(keys)

	vals := slices.Sorted(maps.Values(m)) // sorted []int
	fmt.Println(vals)

	unsorted := slices.Collect(maps.Keys(m)) // []string, random order
	fmt.Println(len(unsorted))

	for k, v := range maps.All(m) { // same as: for k, v := range m
		_ = k
		_ = v
	}
}
```

Output:

```text
sum: 6
[a b c]
[1 2 3]
3
```

### Collect and Insert

*(Go 1.23+)* `Collect` builds a map from any `iter.Seq2[K, V]`. `Insert` adds to an existing map. A handy source is `slices.All`, which yields index/value pairs:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	fruits := []string{"apple", "banana", "cherry"}

	byIndex := maps.Collect(slices.All(fruits)) // map[int]string
	fmt.Println(byIndex)

	maps.Insert(byIndex, slices.All([]string{"AVOCADO"})) // overwrites key 0
	fmt.Println(byIndex)

	// Merge two maps (like maps.Copy, but via iterators).
	a := map[string]int{"x": 1}
	b := map[string]int{"y": 2, "x": 9}
	maps.Insert(a, maps.All(b))
	fmt.Println(a)
}
```

Output:

```text
map[0:apple 1:banana 2:cherry]
map[0:AVOCADO 1:banana 2:cherry]
map[x:9 y:2]
```

### Writing your own generic map helper

The `maps` functions use the constraint `M ~map[K]V`, so they also accept your own named map types. You can write the same kind of helper:

```go
package main

import (
	"fmt"
	"maps"
)

type Inventory map[string]int // a named map type

// Invert swaps keys and values. Values must be comparable to become keys.
func Invert[M ~map[K]V, K, V comparable](m M) map[V]K {
	out := make(map[V]K, len(m))
	for k, v := range m {
		out[v] = k
	}
	return out
}

func main() {
	inv := Inventory{"apples": 3, "pears": 5}
	cp := maps.Clone(inv) // cp has type Inventory, not map[string]int
	fmt.Printf("%T\n", cp)
	fmt.Println(Invert(inv))
}
```

Output:

```text
main.Inventory
map[3:apples 5:pears]
```

---

## Quick reference

```go
var m map[string]int          // nil: read OK, write panics
m = map[string]int{}          // empty literal
m = make(map[string]int, 100) // with size hint (len is still 0)
m = map[string]int{"a": 1}    // literal

m["k"] = 1      // insert or update
v := m["k"]     // read (zero value if missing)
v, ok := m["k"] // read + presence check
delete(m, "k")  // remove one key (no-op if missing)
clear(m)        // remove all keys (Go 1.21+)
n := len(m)     // number of keys

for k, v := range m {
} // random order
for _, k := range slices.Sorted(maps.Keys(m)) {
} // sorted (Go 1.23+)

c := maps.Clone(m)  // shallow copy (Go 1.21+)
maps.Copy(dst, src) // merge src into dst (Go 1.21+)
maps.Equal(a, b)    // compare (Go 1.21+)
maps.DeleteFunc(m, func(k string, v int) bool { return v == 0 })
```

| Question | Answer |
| --- | --- |
| Zero value of a map | `nil` |
| Can I write to a nil map? | No, it panics |
| Is iteration ordered? | No, random on purpose |
| Can I compare two maps with `==`? | No, only with `nil`; use `maps.Equal` |
| Can I take `&m[k]`? | No, map elements are not addressable |
| Is a map safe for concurrent writes? | No; use a mutex or `sync.Map` |
| Does passing a map to a function copy it? | No, both refer to the same map |
| Does a map shrink after deletes? | No |

## Common mistakes

1. **Writing to a nil map.** `var m map[string]int; m["a"] = 1` panics. Initialize with `make` or a literal, including map fields inside structs.
2. **Depending on iteration order.** Tests pass locally and fail on CI. Sort keys when order matters.
3. **Using `m[k]` to check if a key exists.** Zero values look the same as missing keys. Use `v, ok := m[k]`.
4. **Trying to modify a struct field in place:** `m[k].Field = x` does not compile. Copy, modify, store back, or use `map[K]*T`.
5. **Forgetting to create inner maps** in a `map[K]map[K2]V`. Writing into a missing inner map panics because the inner map is nil.
6. **Expecting `maps.Clone` to deep copy.** Slice, map and pointer values are shared.
7. **Concurrent writes without a lock.** Crashes with `fatal error: concurrent map writes`, which `recover` cannot catch.
8. **Thinking `m[k] = zero` deletes the key.** It does not. Use `delete`.
9. **Expecting `maps.Keys` to return a slice** (it did in `x/exp/maps`). In the standard library it returns an iterator: wrap with `slices.Collect` or `slices.Sorted`.
10. **Using a map where a slice would do.** For small dense integer keys `0..n`, a slice is faster and ordered.

## Edge cases and gotchas

**NaN keys.** `NaN != NaN`, so each write with a NaN key adds a new entry that can never be found or deleted by key. Only `range` and `clear` reach them.

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	m := map[float64]string{}
	nan := math.NaN()
	m[nan] = "a"
	m[nan] = "b" // NOT an overwrite: a second entry

	_, ok := m[nan]
	fmt.Println(len(m), ok)

	delete(m, nan) // cannot delete it either
	fmt.Println(len(m))

	clear(m) // the only way to remove NaN keys besides making a new map
	fmt.Println(len(m))

	m[0.0] = "zero"
	m[math.Copysign(0, -1)] = "negative zero" // -0.0 == +0.0: same key
	fmt.Println(len(m), m[0])
}
```

Output:

```text
2 false
2
0
1 negative zero
```

**Interface keys mix types.** In `map[any]int`, the key `1` (int), `int64(1)` and `"1"` are three different keys, because interface values are equal only if their dynamic types are identical too.

```go
package main

import "fmt"

func main() {
	m := map[any]string{}
	m[1] = "int"
	m[int64(1)] = "int64"
	m[1.0] = "float64"
	fmt.Println(len(m), m[1], m[int64(1)])
}
```

Output:

```text
3 int int64
```

**Pointer keys compare addresses, not contents.** Two different pointers to equal structs are different keys.

```go
package main

import "fmt"

type P struct{ X int }

func main() {
	a, b := &P{1}, &P{1}
	m := map[*P]string{a: "a"}
	fmt.Println(m[a], m[b] == "") // b points to an equal struct but is a different key
}
```

Output:

```text
a true
```

**A key's value can change after insertion if it is (or contains) a pointer**, but the map only hashes the pointer itself, so that is fine. However, **arrays and structs are copied** into the map when used as keys: changing your variable afterwards does not affect the stored key.

**Large map literal values are copied.** `m[k] = bigStruct` copies the whole struct. For big structs that are updated often, `map[K]*T` avoids copying (at the cost of extra allocations).

**`len` while another goroutine writes** is also a data race. Any access during a concurrent write is unsafe.

**Range over a nil map inside a struct** is safe; writing is not. This often bites when a struct is created with a literal that forgets the map field: `c := Cache{}` then `c.items["x"] = 1` panics. Provide a constructor (`NewCache`) or lazy init.

**Deleting while iterating is safe, adding is unpredictable.** See [section 2.4](#24-changing-a-map-while-looping-over-it).

**Maps hold memory after deletes.** Recreate the map to release memory after a large shrink.

**Printing order:** `fmt` sorts keys when printing a map (numbers numerically, strings lexically; NaN first; mixed-type interface keys grouped by type). Do not confuse this with iteration order.

## Summary

- A map is an unordered, hash-based `key → value` store with O(1) average lookups.
- Create maps with `make` or a literal. The zero value is `nil`: readable, not writable.
- Keys must be comparable (no slices, maps or funcs). Interface keys can panic at run time.
- A missing key reads as the zero value. Use `v, ok := m[k]` to tell "missing" from "zero".
- `delete(m, k)` removes one key, `clear(m)` *(Go 1.21+)* removes all. Both are safe on missing keys and nil maps.
- Iteration order is random. Sort the keys with `slices.Sorted(maps.Keys(m))` *(Go 1.23+)* when order matters.
- Maps behave like references: assignment and function calls share the same data. Use `maps.Clone` for a (shallow) copy.
- Map elements are not addressable: copy, modify, store back, or store pointers.
- Maps are not safe for concurrent writes: protect them with a mutex.
- The `maps` package gives you `Clone`, `Copy`, `Equal`, `EqualFunc`, `DeleteFunc`, `Keys`, `Values`, `All`, `Collect` and `Insert`.

## Practice questions

1. What does this print, and why does it not panic?
   ```go
	var m map[string][]int
	fmt.Println(len(m["x"]), m["x"] == nil)
   ```
2. Write a function `wordFreq(s string) map[string]int` that counts words in a sentence (use `strings.Fields`), then print the words sorted by frequency (highest first) and alphabetically for ties.
3. Why does `team["ana"].Score++` not compile when `team` is `map[string]Player`, but `counts["ana"]++` compiles when `counts` is `map[string]int`?
4. You have `config := map[string]string{"debug": ""}`. How do you tell whether the `debug` key is set to an empty string or missing entirely?
5. Write `func Uniq(xs []int) []int` that removes duplicates using a set, and returns them sorted.
6. Two goroutines increment the same `map[string]int` without a lock. What happens? How do you fix it? Which tool finds the bug?
7. What is the difference between `clear(m)` and `m = map[string]int{}` when another variable also refers to the map?
8. Given `a := map[string][]int{"k": {1}}` and `b := maps.Clone(a)`, does `b["k"][0] = 2` change `a`? Does `b["k"] = append(b["k"], 2)` change `a["k"]`'s length?
9. Write `GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T`.
10. Why can a map with `float64` keys end up with `len(m) == 3` after you write to the "same" key three times?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 08.arrays-and-slices](../08.arrays-and-slices/README.md) | [↑ 01.basics](../README.md) | [10.pointers →](../10.pointers/README.md)
