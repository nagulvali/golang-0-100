# Variables and constants

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)
>
> **Go version:** written for Go 1.27 (current stable). Features that need a newer Go than 1.18 are marked like this: *(Go 1.22+)*.

## Goal

Declaring variables and constants, zero values, iota and shadowing.

After this topic you can declare values in every form Go allows, know what an unassigned value holds, build enums with `iota`, understand how untyped constants behave, and spot shadowing bugs before they bite.

## Contents

- [1. Variables](#1-variables)
  - [1.1 Four ways to declare a variable](#11-four-ways-to-declare-a-variable)
  - [1.2 Type inference: what type do I get?](#12-type-inference-what-type-do-i-get)
  - [1.3 Short declaration `:=` in depth](#13-short-declaration--in-depth)
  - [1.4 Assignment, multiple assignment and swapping](#14-assignment-multiple-assignment-and-swapping)
  - [1.5 The blank identifier `_`](#15-the-blank-identifier-_)
  - [1.6 Unused variables](#16-unused-variables)
  - [1.7 Package-level variables](#17-package-level-variables)
  - [1.8 Pointers to variables and `new`](#18-pointers-to-variables-and-new)
  - [1.9 Naming variables](#19-naming-variables)
- [2. Zero values](#2-zero-values)
  - [2.1 The zero value of every type](#21-the-zero-value-of-every-type)
  - [2.2 Which nil values are safe to use](#22-which-nil-values-are-safe-to-use)
  - [2.3 Making the zero value useful](#23-making-the-zero-value-useful)
  - [2.4 Zero value or "not set"?](#24-zero-value-or-not-set)
- [3. Constants and iota](#3-constants-and-iota)
  - [3.1 Declaring constants](#31-declaring-constants)
  - [3.2 What can be a constant](#32-what-can-be-a-constant)
  - [3.3 Typed and untyped constants](#33-typed-and-untyped-constants)
  - [3.4 Constants are exact and huge](#34-constants-are-exact-and-huge)
  - [3.5 iota: Go's enum counter](#35-iota-gos-enum-counter)
  - [3.6 iota patterns](#36-iota-patterns)
  - [3.7 Enums with a String method](#37-enums-with-a-string-method)
- [4. Shadowing](#4-shadowing)
  - [4.1 What shadowing is](#41-what-shadowing-is)
  - [4.2 The classic `err` bug](#42-the-classic-err-bug)
  - [4.3 Shadowing package-level variables](#43-shadowing-package-level-variables)
  - [4.4 Shadowing in loops and closures](#44-shadowing-in-loops-and-closures)
  - [4.5 Named results and shadowing](#45-named-results-and-shadowing)
  - [4.6 Finding shadowing with tools](#46-finding-shadowing-with-tools)
- [5. Common mistakes](#5-common-mistakes)
- [6. Summary](#6-summary)
- [7. Practice](#7-practice)
- [Further reading](#further-reading)

> Every complete program in this file was compiled and run with Go 1.27 on a 64-bit machine. Where you see **Output**, that is exactly what the program prints.

---

## 1. Variables

A **variable** is a named storage location that holds a value of one **fixed type**. The type never changes after declaration: Go is statically typed.

### 1.1 Four ways to declare a variable

```go
package main

import "fmt"

func main() {
	// 1. var name type            -> gets the zero value
	var count int

	// 2. var name type = value    -> explicit type and value
	var price float64 = 9.99

	// 3. var name = value         -> type inferred from the value
	var title = "Go"

	// 4. name := value            -> short declaration, only inside functions
	ready := true

	fmt.Println(count, price, title, ready)
}
```

Output:

```text
0 9.99 Go true
```

Several at once:

```go
package main

import "fmt"

func main() {
	var a, b, c int        // three ints, all 0
	var x, y = 1, "one"    // different types, inferred
	name, age := "Ana", 30 // short form, several names

	var ( // grouped declaration: common for related values
		host    = "localhost"
		port    = 8080
		verbose bool
	)

	fmt.Println(a, b, c, x, y, name, age, host, port, verbose)
}
```

Output:

```text
0 0 0 1 one Ana 30 localhost 8080 false
```

Which form to use:

| Situation | Use |
| --- | --- |
| Inside a function, you have a value | `x := value` (most common) |
| You want the zero value | `var x T` (clearer than `x := T(0)` or `x := ""`) |
| The inferred type is not the one you want | `var x float64 = 1` or `x := float64(1)` |
| At package level | `var` (`:=` is not allowed there) |
| A block of related settings | `var ( ... )` |

### 1.2 Type inference: what type do I get?

When you leave out the type, Go uses the type of the value. Untyped constants (literals) get their **default type**:

| Literal | Default type |
| --- | --- |
| `42`, `0x2A`, `1_000` | `int` |
| `3.14`, `1e6`, `1.` | `float64` |
| `2i`, `1 + 2i` | `complex128` |
| `'a'`, `'\n'`, `'世'` | `rune` (alias of `int32`) |
| `"hi"`, `` `raw` `` | `string` |
| `true`, `false`, `1 < 2` | `bool` |

```go
package main

import "fmt"

func main() {
	a := 42
	b := 3.14
	c := 'x'
	d := 1 + 2i
	e := 1e6 // looks like a whole number, but it is a float literal
	fmt.Printf("%T %T %T %T %T\n", a, b, c, d, e)
}
```

Output:

```text
int float64 int32 complex128 float64
```

`%T` prints `int32` for a rune because `rune` is just another name for `int32`.

If you need a different type, say so: `var n int64 = 42`, `x := float32(1.5)`, `var b byte = 'A'`.

### 1.3 Short declaration `:=` in depth

`:=` declares **and** assigns. It has rules that surprise beginners:

1. **Only inside functions.** At package level you get `syntax error: non-declaration statement outside function body`.
2. **At least one new variable on the left.** Otherwise: `no new variables on left side of :=`.
3. **Existing variables in the same scope are reused (assigned), not redeclared.** This only happens when the old variable was declared in the **same block**. In an inner block, `:=` always creates new variables (shadowing, section 4).
4. Cannot declare a type: `x int := 5` is a syntax error.
5. Cannot assign to a field or element: `p.Name := "x"` gives `non-name p.Name on left side of :=`; use `=`.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("12") // both new
	fmt.Println(n, err)

	m, err := strconv.Atoi("x") // m is new, err is REUSED (same block)
	fmt.Println(m, err)

	// n, err := strconv.Atoi("5") // error: no new variables on left side of :=
	n, err = strconv.Atoi("5") // plain assignment is fine
	fmt.Println(n, err)
}
```

Output:

```text
12 <nil>
0 strconv.Atoi: parsing "x": invalid syntax
5 <nil>
```

When an existing variable is reused, **its type must match** the new value: `n, s := 1, "a"` followed by `n, t := "x", 2` fails because `n` is an `int`.

`:=` also appears in the init part of `if`, `for` and `switch` statements, and in `for ... range`. Those variables are scoped to the statement:

```go
if v, err := strconv.Atoi(s); err == nil {
	fmt.Println(v)
}
// v and err do not exist here
```

### 1.4 Assignment, multiple assignment and swapping

`=` assigns to variables that already exist. The value's type must be **assignable** to the variable's type. Go never converts between named numeric types for you:

```go
var i int = 10
var j int64 = i        // error: cannot use i (variable of type int) as int64 value in variable declaration
var k int64 = int64(i) // ok
```

**Multiple assignment** evaluates **all** right-hand expressions first, then assigns. That makes swapping a one-liner:

```go
package main

import "fmt"

func main() {
	a, b := 1, 2
	a, b = b, a // swap, no temp variable
	fmt.Println(a, b)

	x, y, z := 1, 2, 3
	x, y, z = z, x, y // rotate
	fmt.Println(x, y, z)

	// Fibonacci step
	f0, f1 := 0, 1
	for i := 0; i < 8; i++ {
		f0, f1 = f1, f0+f1
	}
	fmt.Println(f0)
}
```

Output:

```text
2 1
3 1 2
21
```

**Edge case: index expressions on the left.** Index expressions and pointer indirections on the left are evaluated first (phase 1), then assignments happen left to right (phase 2):

```go
package main

import "fmt"

func main() {
	i := 0
	s := []int{10, 20, 30}
	i, s[i] = 2, 99 // s[i] uses the OLD i (0), evaluated before any assignment
	fmt.Println(i, s)
}
```

Output:

```text
2 [99 20 30]
```

Compound assignment operators: `+= -= *= /= %= &= |= ^= <<= >>= &^=`. And `x++` / `x--` are **statements**, not expressions (covered in [03.basic-types](../03.basic-types/README.md#4-operators-and-precedence)).

### 1.5 The blank identifier `_`

`_` is a write-only placeholder. Anything assigned to it is thrown away. It is never declared, so you can use it as often as you like, even with `:=`... as long as there is at least one real new variable.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, _ := strconv.Atoi("7") // ignore the error (only when you are SURE it cannot fail)
	fmt.Println(n)

	for _, ch := range "ab" { // ignore the index
		fmt.Println(string(ch))
	}

	var _ = "evaluated, then discarded"
	_ = n // "use" a variable to silence the unused error while drafting
}
```

Output:

```text
7
a
b
```

Edge cases:

- You cannot **read** from `_`: `x := _` gives `cannot use _ as value or type`.
- `_ := 5` gives `no new variables on left side of :=`. Use `_ = 5`.
- At package level, `var _ Interface = (*Type)(nil)` is a well-known trick to make the compiler check that `*Type` implements `Interface`.

### 1.6 Unused variables

A **local** variable that is declared but never **read** is a compile error:

```go
package main

func main() {
	x := 1
	x = 2 // assigning does not count as using
}
```

```text
./main.go:4:2: declared and not used: x
```

What does **not** trigger the error: unused package-level variables, unused function parameters, unused named results, and unused constants.

### 1.7 Package-level variables

Variables declared outside any function live for the **whole program** and are visible in the **whole package** (and to other packages if the name is capitalised).

```go
package main

import "fmt"

var requests int // zero value: 0

func handle() { requests++ }

func main() {
	handle()
	handle()
	fmt.Println("requests:", requests)
}
```

Output:

```text
requests: 2
```

Rules of thumb:

- `:=` is not allowed at package level. Use `var`.
- Initialisation order is by dependency, not by line order (see [01.program-structure](../01.program-structure/README.md#17-program-start-up-variables-init-and-main)).
- Global mutable state makes code hard to test and is **not safe** to change from several goroutines without synchronisation. Prefer passing values into functions. Package-level variables are best for things that are set once: lookup tables, sentinel errors (`var ErrNotFound = errors.New("not found")`), compiled regexps.

### 1.8 Pointers to variables and `new`

Every variable has an address. `&x` gives a pointer to it. The builtin `new(T)` allocates a zero `T` and returns a `*T`:

```go
package main

import "fmt"

func main() {
	x := 10
	p := &x // p has type *int
	*p = 20 // write through the pointer
	fmt.Println(x)

	q := new(int) // *int pointing to a fresh 0
	*q += 5
	fmt.Println(*q)
}
```

Output:

```text
20
5
```

*(Go 1.26+)* `new` also accepts an **expression**, and the new variable starts with that value. This is handy for optional fields that are pointers:

```go
package main

import "fmt"

type Config struct {
	Retries *int // nil means "not set"
}

func main() {
	c := Config{Retries: new(3)} // before Go 1.26: r := 3; c := Config{Retries: &r}
	fmt.Println(*c.Retries)
}
```

Output:

```text
3
```

Pointers have their own topic: [10.pointers](../10.pointers/README.md).

### 1.9 Naming variables

| Rule | Detail |
| --- | --- |
| Allowed characters | letters (any Unicode letter), digits, `_`. Must not start with a digit. |
| Case-sensitive | `count`, `Count` and `COUNT` are three names. First letter upper case = exported. |
| Style | `mixedCaps`. No underscores (`user_name` is legal but not idiomatic). |
| Initialisms | Keep their case: `userID`, `httpClient`, `parseURL`. |
| Length | Short for small scopes (`i`, `n`, `err`, `buf`), descriptive for wide scopes (`maxRetryCount`). |
| Keywords | The 25 keywords cannot be names. Predeclared names (`len`, `string`, `true`) *can* be, but should not be. |

---

## 2. Zero values

### 2.1 The zero value of every type

In Go **there is no uninitialised memory**. Every variable declared without a value gets the **zero value** of its type:

| Type | Zero value |
| --- | --- |
| `int`, `int8` ... `uint64`, `uintptr`, `byte`, `rune` | `0` |
| `float32`, `float64` | `0` (prints as `0`) |
| `complex64`, `complex128` | `(0+0i)` |
| `bool` | `false` |
| `string` | `""` (empty string, **not** nil) |
| pointer `*T` | `nil` |
| slice `[]T` | `nil` (length 0) |
| map `map[K]V` | `nil` |
| channel `chan T` | `nil` |
| function `func(...)` | `nil` |
| interface (including `error`, `any`) | `nil` |
| array `[N]T` | an array of `N` zero values of `T` |
| struct | every field set to its own zero value |

```go
package main

import "fmt"

type Point struct {
	X, Y int
	Tag  string
}

func main() {
	var (
		i   int
		f   float64
		c   complex128
		b   bool
		s   string
		p   *int
		sl  []int
		m   map[string]int
		ch  chan int
		fn  func()
		e   error
		arr [3]int
		pt  Point
	)
	fmt.Println(i, f, c, b)
	fmt.Printf("%q\n", s)
	fmt.Println(p, sl, m, ch, e, arr, pt)
	fmt.Println(fn == nil, sl == nil, m == nil, len(sl), len(m))
	fmt.Printf("%+v\n", pt)
}
```

Output:

```text
0 0 (0+0i) false
""
<nil> [] map[] <nil> <nil> [0 0 0] {0 0 }
true true true 0 0
{X:0 Y:0 Tag:}
```

Notice that a nil slice prints as `[]` and a nil map as `map[]`, exactly like empty ones. Use `== nil` if you need to tell them apart.

### 2.2 Which nil values are safe to use

Nil is not "broken". Several nil values are perfectly usable:

| Value | Read | Write / modify | Notes |
| --- | --- | --- | --- |
| nil slice | `len`=0, `range` does nothing | `append` works and allocates | Indexing `s[0]` panics (out of range), same as an empty slice. |
| nil map | lookup returns zero value, `len`=0, `range` does nothing, `delete` is a no-op | **assignment panics**: `assignment to entry in nil map` | Create with `make(map[K]V)` or a literal. |
| nil pointer | **dereference panics**: `invalid memory address or nil pointer dereference` | panics | Methods with pointer receivers *can* be called on nil if they check for it. |
| nil channel | receive and send **block forever** | close **panics** | Useful in `select` to disable a case. |
| nil func | **calling panics** | | Check `fn != nil` first. |
| nil interface | calling a method panics | | `err == nil` is the usual check. |

```go
package main

import "fmt"

func main() {
	var s []string
	s = append(s, "ok") // fine on a nil slice
	fmt.Println(s, len(s))

	var m map[string]int
	fmt.Println(m["missing"], len(m)) // reading a nil map is fine

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	m["boom"] = 1 // writing panics
}
```

Output:

```text
[ok] 1
0 0
recovered: assignment to entry in nil map
```

### 2.3 Making the zero value useful

A core Go design idea is: **make the zero value ready to use**, so users do not need a constructor. The standard library does this a lot:

```go
package main

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
)

type Counter struct {
	mu sync.Mutex // zero Mutex = unlocked, ready
	n  map[string]int
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n == nil { // lazily create the map, so Counter{} works
		c.n = make(map[string]int)
	}
	c.n[key]++
}

func main() {
	var sb strings.Builder // ready to use, no constructor
	sb.WriteString("hello ")
	sb.WriteString("builder")
	fmt.Println(sb.String())

	var buf bytes.Buffer // ready to use
	buf.WriteString("buffer")
	fmt.Println(buf.String())

	var c Counter // ready to use
	c.Inc("go")
	c.Inc("go")
	fmt.Println(c.n["go"])
}
```

Output:

```text
hello builder
buffer
2
```

### 2.4 Zero value or "not set"?

Because every value has a zero value, you cannot tell "the user set 0" apart from "nobody set it" by looking at the value alone. Options:

| Technique | Example |
| --- | --- |
| comma-ok for maps | `v, ok := m[k]` (`ok` is false if missing) |
| pointer fields: `nil` = not set | `Retries *int` |
| an explicit flag | `Port int; PortSet bool` |
| a sentinel value that is never valid | `-1` for "no index" (as `strings.Index` does) |

```go
package main

import "fmt"

func main() {
	stock := map[string]int{"apples": 0}

	v, ok := stock["apples"]
	fmt.Println(v, ok) // present, value really is 0

	v, ok = stock["pears"]
	fmt.Println(v, ok) // absent, 0 is just the zero value
}
```

Output:

```text
0 true
0 false
```

---

## 3. Constants and iota

### 3.1 Declaring constants

A **constant** is a value fixed **at compile time**. It can never change.

```go
package main

import "fmt"

const Pi = 3.14159           // untyped float constant
const Greeting string = "hi" // typed string constant

const ( // grouped
	KB = 1024
	MB = KB * 1024 // constant expressions are fine
	GB = MB * 1024
)

func main() {
	const local = "constants can be local too"
	fmt.Println(Pi, Greeting, KB, MB, GB)
	fmt.Println(local)
	// Pi = 3 // error: cannot assign to Pi (neither addressable nor a map index expression)
}
```

Output:

```text
3.14159 hi 1024 1048576 1073741824
constants can be local too
```

Unlike variables:

- **Unused constants are allowed**, even local ones.
- You **cannot take the address** of a constant: `&Pi` gives `invalid operation: cannot take address of Pi (untyped float constant 3.14159)`.
- `:=` never makes a constant.

**Implicit repetition.** In a `const (...)` group, a line with only a name copies the **type and expression** of the line above:

```go
package main

import "fmt"

const (
	A = "x"
	B // same as B = "x"
	C = 10
	D // same as D = 10
)

func main() {
	fmt.Println(A, B, C, D)
}
```

Output:

```text
x x 10 10
```

This is what makes `iota` (section 3.5) so compact.

### 3.2 What can be a constant

Only these kinds of values can be constants:

- **booleans**, **runes**, **integers**, **floating-point numbers**, **complex numbers**, **strings**
- and named types whose underlying type is one of those (`type Weekday int`)

**Not** allowed: arrays, slices, maps, structs, pointers, functions, channels, or anything computed at run time:

```go
const nums = []int{1, 2}      // error: []int{…} (value of type []int) is not constant
const now = time.Now()        // error: time.Now() (value of struct type time.Time) is not constant
const n = len("hello")        // OK: len of a constant string is constant (5)
const m = len([3]int{})       // OK: len of an array is constant (3)
const big = math.MaxInt64 + 1 // OK as an UNTYPED constant (see 3.4)
```

The right-hand side may use: literals, other constants, operators, conversions to basic types, and the builtins `len`, `cap`, `real`, `imag`, `complex`, `min`, `max` *(Go 1.21+)* and `unsafe.Sizeof` when their arguments are constant. Function calls like `math.Sqrt(2)` are **not** constant.

For a fixed "constant" slice or map, use a package-level `var` (and do not modify it) or a function that returns a fresh copy.

### 3.3 Typed and untyped constants

This is the most important idea about constants in Go.

- **Untyped constant**: `const x = 10`. It has a **kind** (integer, float, rune, complex, string, bool) but no fixed type yet. It takes on whatever type the context needs, as long as the value fits.
- **Typed constant**: `const y int32 = 10`. It behaves like a value of that type and follows the strict "no mixing types" rule.

```go
package main

import (
	"fmt"
	"time"
)

const untyped = 10
const typed int = 10

func main() {
	var f float64 = untyped // ok: untyped 10 becomes float64
	var b byte = untyped    // ok: fits in a byte
	var i8 int8 = untyped   // ok
	fmt.Println(f, b, i8)

	// var g float64 = typed // error: cannot use typed (constant 10 of type int) as float64 value in variable declaration

	d := 5 * time.Second // 5 is untyped, so it becomes a time.Duration
	fmt.Println(d)

	n := 5
	// d2 := n * time.Second // error: invalid operation: n * time.Second (mismatched types int and time.Duration)
	d2 := time.Duration(n) * time.Second // convert the variable explicitly
	fmt.Println(d2)
}
```

Output:

```text
10 10 10
5s
5s
```

When an untyped constant must become a value with no other type information (for example `x := untyped` or passing it to `fmt.Println(any)`), it uses its **default type** (`int`, `float64`, `rune`, `complex128`, `string`, `bool`; table in 1.2).

**Mixed untyped arithmetic.** When untyped constants of different kinds are combined, the result takes the kind that comes later in this list: integer → rune → float → complex.

```go
package main

import "fmt"

func main() {
	fmt.Println(1 / 2)   // integer / integer = 0 (integer division)
	fmt.Println(1 / 2.0) // integer / float   = 0.5 (float division)
	fmt.Println('a' + 1) // rune + integer    = rune 98
	fmt.Printf("%T %T\n", 1/2.0, 'a'+1)

	const third = 1.0 / 3
	var x float32 = third // exact constant rounded once, to float32
	fmt.Println(x)
}
```

Output:

```text
0
0.5
98
float64 int32
0.33333334
```

### 3.4 Constants are exact and huge

Untyped numeric constants are evaluated by the compiler with **arbitrary precision** (at least 256 bits for integers). Intermediate values may be far larger than any machine type. Only the **final** value must fit when it becomes a typed value.

```go
package main

import (
	"fmt"
	"math"
)

const Huge = 1 << 100    // far bigger than uint64, still fine as a constant
const Small = Huge >> 98 // 4, fits in int

func main() {
	fmt.Println(Small)
	fmt.Println(Huge / (1 << 90)) // 1024: the division is done exactly at compile time

	// fmt.Println(Huge) // error: cannot use Huge (untyped int constant 1267650600228229401496703205376) as int value in argument to fmt.Println (overflows)

	fmt.Println(uint64(math.MaxUint64)) // needs a conversion: the default type int cannot hold it
	// fmt.Println(math.MaxUint64)      // error: cannot use math.MaxUint64 (untyped int constant 18446744073709551615) as int value in argument to fmt.Println (overflows)

	var b byte = 255
	// var c byte = 256 // error: cannot use 256 (untyped int constant) as byte value in variable declaration (overflows)
	fmt.Println(b)
}
```

Output:

```text
4
1024
18446744073709551615
255
```

Edge cases:

- **Constant overflow is a compile error, variable overflow wraps silently at run time.** `const c int8 = 127 + 1` fails to compile, but `var v int8 = 127; v++` gives `-128` (see [03.basic-types](../03.basic-types/README.md#1-integers-and-overflow)).
- **Constant division by zero** is a compile error: `invalid operation: division by zero`.
- **Converting a float constant to an integer type** must be exact: `int(2.5)` is a compile error (`cannot convert 2.5 (untyped float constant) to type int`), but `int(f)` for a `float64` variable truncates at run time.
- Typed constants are checked for their type: `const t int8 = 100; const u = t * 2` fails with `t * 2 (constant 200 of type int8) overflows int8`.

### 3.5 iota: Go's enum counter

`iota` is a predeclared identifier that is only meaningful inside a `const` declaration. It is the **index of the current line (ConstSpec) in the const group, starting at 0**.

```go
package main

import "fmt"

const (
	Red   = iota // 0
	Green        // 1 (implicit repetition of "= iota")
	Blue         // 2
)

const (
	A = iota // iota resets to 0 in every new const block
	B
)

const Single = iota // a const declaration on its own: 0

func main() {
	fmt.Println(Red, Green, Blue, A, B, Single)
}
```

Output:

```text
0 1 2 0 1 0
```

The exact rules:

| Rule | Example |
| --- | --- |
| Starts at 0 in each `const` keyword. | each new `const (` restarts it |
| Increases by 1 **per line** (ConstSpec), not per use. | blank lines and comment lines do not count; lines with `_` do |
| On the same line, every `iota` has the same value. | `A, B = iota, iota * 10` |
| Repetition copies the whole expression, and `iota` takes the new line's value. | `KB = 1 << (10 * (iota + 1))` |
| Using `iota` outside `const` | `cannot use iota outside constant declaration` |

```go
package main

import "fmt"

const (
	a = iota * 10 // 0
	b             // 10
	_             // 20, skipped but still counts
	c             // 30
	d = "fixed"   // iota is 4 here, but unused
	e             // "fixed" (repeats the expression above)
	f = iota      // 6: iota kept counting
)

const (
	x, y = iota, iota + 100 // same line, same iota: 0, 100
	z, w                    // 1, 101
)

func main() {
	fmt.Println(a, b, c, d, e, f)
	fmt.Println(x, y, z, w)
}
```

Output:

```text
0 10 30 fixed fixed 6
0 100 1 101
```

### 3.6 iota patterns

**Start at 1** (so the zero value means "unknown"):

```go
package main

import "fmt"

type Status int

const (
	StatusUnknown Status = iota // 0: the zero value, a safe default
	StatusActive                // 1
	StatusBlocked               // 2
)

type Weekday int

const (
	Monday    Weekday = iota + 1 // 1
	Tuesday                      // 2
	Wednesday                    // 3
)

func main() {
	var s Status // zero value
	fmt.Println(s == StatusUnknown, StatusActive, StatusBlocked)
	fmt.Println(Monday, Wednesday)
}
```

Output:

```text
true 1 2
1 3
```

**Sizes and powers of two:**

```go
package main

import "fmt"

type ByteSize float64

const (
	_           = iota // skip 0
	KB ByteSize = 1 << (10 * iota)
	MB
	GB
	TB
)

func main() {
	fmt.Println(KB, MB, GB, TB)
}
```

Output:

```text
1024 1.048576e+06 1.073741824e+09 1.099511627776e+12
```

**Bit flags** (combine with `|`, test with `&`):

```go
package main

import "fmt"

type Perm uint8

const (
	Read  Perm = 1 << iota // 1  (0b001)
	Write                  // 2  (0b010)
	Exec                   // 4  (0b100)
)

func main() {
	p := Read | Write
	fmt.Printf("%03b\n", p)
	fmt.Println("can write:", p&Write != 0)
	fmt.Println("can exec: ", p&Exec != 0)
	p &^= Write // clear the Write bit
	fmt.Printf("%03b\n", p)
}
```

Output:

```text
011
can write: true
can exec:  false
001
```

**Gotcha: inserting a line renumbers everything after it.** If the numbers are stored in a database or sent over the network, **write the values explicitly** or only ever append at the end.

### 3.7 Enums with a String method

Go has no `enum` keyword. The idiom is a **named type + iota constants + a `String()` method**. `fmt` calls `String()` automatically.

```go
package main

import "fmt"

type Color int

const (
	Red Color = iota
	Green
	Blue
)

var colorNames = [...]string{"Red", "Green", "Blue"}

func (c Color) String() string {
	if c < 0 || int(c) >= len(colorNames) {
		return fmt.Sprintf("Color(%d)", int(c)) // never crash on unknown values
	}
	return colorNames[c]
}

func main() {
	fmt.Println(Green)
	fmt.Printf("%v %d %s\n", Blue, Blue, Red)
	fmt.Println(Color(7))

	var c Color = 1 // untyped constant 1 is assignable to Color
	fmt.Println(c)
}
```

Output:

```text
Green
Blue 2 Red
Color(7)
Green
```

Important edge cases:

- Go enums are **not closed**. Any `int` can be converted to `Color` (`Color(7)`), so always handle unknown values.
- Inside `String()`, never call `fmt.Sprint(c)` or `%v` on `c` itself: that calls `String()` again and recurses forever. Convert first: `int(c)`.
- For many enums, generate `String()` with the `stringer` tool: `//go:generate stringer -type=Color`.

---

## 4. Shadowing

### 4.1 What shadowing is

A declaration in an **inner block** with the same name as one in an **outer block** creates a **new, separate variable**. The inner one hides (shadows) the outer one until the inner block ends. The outer variable is **not changed**.

```go
package main

import "fmt"

func main() {
	x := 1
	if true {
		x := 2 // NEW x, shadows the outer one
		x++
		fmt.Println("inner x:", x)
	}
	fmt.Println("outer x:", x) // unchanged

	y := 1
	if true {
		y = 2 // plain assignment: changes the OUTER y
	}
	fmt.Println("y:", y)
}
```

Output:

```text
inner x: 3
outer x: 1
y: 2
```

The difference between `:=` and `=` in an inner block is just one character, which is why shadowing bugs are easy to write and hard to see.

### 4.2 The classic `err` bug

```go
package main

import (
	"errors"
	"fmt"
)

func load() (string, error) { return "", errors.New("disk full") }

func buggy() error {
	var err error
	if true {
		_, err := load() // := creates a NEW err inside the if block
		_ = err
	}
	return err // returns the OUTER err, which is still nil!
}

func fixed() error {
	var err error
	if true {
		_, err = load() // = assigns to the outer err
	}
	return err
}

func main() {
	fmt.Println("buggy:", buggy())
	fmt.Println("fixed:", fixed())
}
```

Output:

```text
buggy: <nil>
fixed: disk full
```

The same thing happens with variables declared in `if`/`switch` init statements:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := 0
	if n, err := strconv.Atoi("42"); err == nil {
		fmt.Println("inside:", n) // this n is a new variable
	}
	fmt.Println("outside:", n) // still 0
}
```

Output:

```text
inside: 42
outside: 0
```

Avoid this by declaring outside and assigning with `=`, or by returning early:

```go
n, err := strconv.Atoi(s)
if err != nil {
	return err
}
use(n)
```

### 4.3 Shadowing package-level variables

A local `:=` with the same name as a package variable hides it. A common bug in programs that set up a global in `main` or `init`:

```go
package main

import "fmt"

var config string

func setup() {
	config := "production" // oops: a local variable, the global stays ""
	_ = config
}

func main() {
	setup()
	fmt.Printf("config = %q\n", config)
}
```

Output:

```text
config = ""
```

You can also shadow **imported package names** and **predeclared identifiers**:

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.ToUpper("go")) // the package, still visible here

	strings := []string{"a", "b"} // hides the strings package from here on
	fmt.Println(len(strings))
	// strings.ToUpper("x") // error: strings.ToUpper undefined (type []string has no field or method ToUpper)
}
```

Output:

```text
GO
2
```

### 4.4 Shadowing in loops and closures

**Each loop iteration gets its own variable** *(Go 1.22+, for modules with `go 1.22` or newer in `go.mod`)*. Before Go 1.22 all iterations shared one variable, and closures or goroutines that captured it often saw only the last value. People wrote `v := v` to shadow it on purpose. That line is now unnecessary.

```go
package main

import "fmt"

func main() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Println(i) })
	}
	for _, p := range prints {
		p()
	}
}
```

Output (Go 1.22+):

```text
0
1
2
```

With `go 1.21` or older in `go.mod`, the same code prints `3` three times.

Shadowing the loop variable inside the body is legal but confusing:

```go
for i := 0; i < 3; i++ {
	i := i * 10 // new i for this iteration's body only; the loop counter is unaffected
	fmt.Println(i)
}
// prints 0, 10, 20
```

### 4.5 Named results and shadowing

Named results are variables in the function's outermost block. Shadowing one in an inner block and then using a **bare `return`** is a compile error, because the compiler knows it is almost always a bug:

```go
package main

import "fmt"

func parse() (n int, err error) {
	if true {
		n, err := 5, error(nil)
		_, _ = n, err
		return // bare return while n and err are shadowed
	}
	return
}

func main() {
	fmt.Println(parse())
}
```

```text
./main.go:9:3: result parameter n not in scope at return
	./main.go:7:3: inner declaration of var n int
./main.go:9:3: result parameter err not in scope at return
	./main.go:7:6: inner declaration of var err error
```

Write `return n, err` explicitly, or do not shadow.

Function **parameters** are in the same block as the body, so `func f(x int) { x := 2 }` is an error (`no new variables on left side of :=`); `func f(x int) { var x int }` is `x redeclared in this block`.

### 4.6 Finding shadowing with tools

`go vet` does not check shadowing by default (too many harmless cases). Use the optional analyzer:

```text
$ go install golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest
$ go vet -vettool=$(which shadow) ./...
main.go:10:6: declaration of "err" shadows declaration at line 8
```

Linters such as `golangci-lint` (with `govet` shadow enabled) report the same. Most editors (gopls) can highlight it too.

When shadowing is fine: short, obvious scopes such as `if err := f(); err != nil { ... }` where the outer `err` is not needed afterwards.

---

## 5. Common mistakes

| Mistake | What happens | Fix |
| --- | --- | --- |
| `:=` at package level | syntax error | use `var` |
| `:=` with no new variable | `no new variables on left side of :=` | use `=` |
| `:=` in an inner block meant to update an outer variable | outer variable silently unchanged | use `=`; declare outside the block |
| Unused local variable | `declared and not used` | use it, remove it, or assign to `_` while drafting |
| Writing to a nil map | panic: `assignment to entry in nil map` | `m := make(map[K]V)` or `m := map[K]V{}` |
| Expecting `5 / 2` to be `2.5` | integer division gives `2` | `5.0 / 2` or `float64(a) / float64(b)` |
| Mixing a typed variable with another type: `n * time.Second` | `mismatched types` | `time.Duration(n) * time.Second` |
| `fmt.Println(math.MaxUint64)` | overflows default type `int` | `uint64(math.MaxUint64)` |
| Inserting a constant in the middle of an `iota` list | all later values change | append only, or use explicit values for persisted data |
| Enum `String()` that uses `%v` on itself | infinite recursion, stack overflow | convert: `int(c)` |
| Shadowing a package name (`strings := ...`) | package unusable in that scope | choose another name |
| Bare `return` with shadowed named results | `result parameter ... not in scope at return` | return values explicitly |

---

## 6. Summary

- Declare with `var x T`, `var x T = v`, `var x = v`, or `x := v` (functions only). Types never change.
- Untyped literals get default types: `int`, `float64`, `rune`, `complex128`, `string`, `bool`.
- `:=` needs at least one new variable on the left and reuses existing ones **only in the same block**.
- Multiple assignment evaluates the right side first, so `a, b = b, a` swaps.
- Unused **local** variables do not compile; `_` discards values.
- Every type has a **zero value**; there is no uninitialised memory. Nil slices and maps can be read, nil slices can be appended to, nil maps **cannot** be written.
- Design types so the zero value is useful (`sync.Mutex`, `strings.Builder`).
- Constants are compile-time values of basic kinds only. **Untyped** constants are exact, can be huge, and adapt to the context. **Typed** constants follow strict type rules.
- `iota` counts lines in a `const` block from 0 and resets in each block; with implicit repetition it builds enums, bit flags and size tables.
- Go enums are a named type plus constants plus `String()`; they are open, so handle unknown values.
- **Shadowing** happens when `:=` or `var` in an inner block reuses an outer name. Watch for it with `err`, package variables and imported package names. Since Go 1.22 each loop iteration has its own loop variable.

---

## 7. Practice

1. Predict the type of each: `a := 7`, `b := 7.0`, `c := 'A'`, `d := "A"`, `e := 7 / 2`, `f := 7 / 2.0`, `g := 1 << 3`. Check with `%T`.
2. Why does this fail, and what are two ways to fix it?
   ```go
   a, b := 1, 2
   a, b := 3, 4
   ```
3. Write a `Size` type with constants `B, KiB, MiB, GiB` using `iota`, and a `String()` method that prints `1.5 MiB` for `Size(1572864)`.
4. Create `type Perm uint8` bit flags `Read`, `Write`, `Exec`, `Admin`. Write `Has(p, flag Perm) bool`, `Set`, and `Clear` using `|`, `&` and `&^`.
5. Which of these compile? `const a = []int{1}`, `const b = len("héllo")`, `const c = 1 << 70`, `var d int = 1 << 70`, `const e int8 = 200 - 100`.
6. Find the bug and fix it:
   ```go
   func open(path string) (f *os.File, err error) {
   	if path != "" {
   		f, err := os.Open(path)
   		if err != nil {
   			return nil, err
   		}
   		_ = f
   	}
   	return f, err
   }
   ```
7. Write a struct type whose zero value is ready to use (no constructor), with a lazily created map inside.
8. Explain the difference between `var m map[string]int` and `m := map[string]int{}`. Which one can you write to?

## Further reading

- [Go spec: Variable declarations](https://go.dev/ref/spec#Variable_declarations)
- [Go spec: Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations)
- [Go spec: The zero value](https://go.dev/ref/spec#The_zero_value)
- [Effective Go: Allocation with new](https://go.dev/doc/effective_go#allocation_new)
- [Go spec: Constants](https://go.dev/ref/spec#Constants)
- [Go spec: Iota](https://go.dev/ref/spec#Iota)
- [The Go Blog: Constants](https://go.dev/blog/constants)
- [Go spec: Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [Fixing for loops in Go 1.22](https://go.dev/blog/loopvar-preview)

---

[← 01.program-structure](../01.program-structure/README.md) | [↑ 01.basics](../README.md) | [03.basic-types →](../03.basic-types/README.md)
