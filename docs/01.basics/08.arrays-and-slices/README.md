# Arrays and slices

> **Level:** Beginner · **Lessons:** 6 · Part of [01.basics](../README.md)

## Goal

Arrays, slices, how append grows them and the slices package.

Slices are the collection you will use most in Go, and arrays are the storage underneath them. Understanding how a slice points into an array, and what `append` does when it runs out of room, explains almost every slice bug you will ever meet. This topic goes from fixed-size arrays to slices, growth, copying, the standard `slices` package and grids, with the edge cases spelled out.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Features that need a newer Go than 1.21 are marked with their version. The `slices` package itself needs Go 1.21+.

## Contents

- [1. Arrays](#1-arrays)
  - [1.1 Declaring arrays](#11-declaring-arrays)
  - [1.2 Arrays are values](#12-arrays-are-values)
  - [1.3 Comparing arrays and using them as map keys](#13-comparing-arrays-and-using-them-as-map-keys)
  - [1.4 Iterating over arrays](#14-iterating-over-arrays)
  - [1.5 When to use arrays](#15-when-to-use-arrays)
- [2. Slices](#2-slices)
  - [2.1 What a slice is](#21-what-a-slice-is)
  - [2.2 Creating slices](#22-creating-slices)
  - [2.3 nil slice vs empty slice](#23-nil-slice-vs-empty-slice)
  - [2.4 Slicing: `s[low:high]`](#24-slicing-slowhigh)
  - [2.5 Slices share memory](#25-slices-share-memory)
  - [2.6 Re-slicing beyond the length (up to the capacity)](#26-re-slicing-beyond-the-length-up-to-the-capacity)
  - [2.7 The full slice expression `s[low:high:max]`](#27-the-full-slice-expression-slowhighmax)
  - [2.8 Slices are not comparable](#28-slices-are-not-comparable)
  - [2.9 Converting between slices and arrays](#29-converting-between-slices-and-arrays)
  - [2.10 Passing slices to functions](#210-passing-slices-to-functions)
- [3. Append and growth](#3-append-and-growth)
  - [3.1 append basics](#31-append-basics)
  - [3.2 What happens inside append](#32-what-happens-inside-append)
  - [3.3 How capacity grows](#33-how-capacity-grows)
  - [3.4 Preallocating with make](#34-preallocating-with-make)
  - [3.5 The shared backing array trap](#35-the-shared-backing-array-trap)
  - [3.6 Removing and inserting by hand](#36-removing-and-inserting-by-hand)
  - [3.7 Filtering in place](#37-filtering-in-place)
  - [3.8 Memory: small slices can keep big arrays alive](#38-memory-small-slices-can-keep-big-arrays-alive)
  - [3.9 clear (Go 1.21+)](#39-clear-go-121)
- [4. Copy and clone](#4-copy-and-clone)
  - [4.1 The copy built-in](#41-the-copy-built-in)
  - [4.2 copy handles overlapping slices](#42-copy-handles-overlapping-slices)
  - [4.3 Cloning a slice](#43-cloning-a-slice)
  - [4.4 Shallow vs deep copies](#44-shallow-vs-deep-copies)
- [5. The slices package](#5-the-slices-package)
  - [5.1 Searching](#51-searching)
  - [5.2 Sorting](#52-sorting)
  - [5.3 Comparing](#53-comparing)
  - [5.4 Inserting, deleting and replacing](#54-inserting-deleting-and-replacing)
  - [5.5 Building slices](#55-building-slices)
  - [5.6 Iterators (Go 1.23+)](#56-iterators-go-123)
- [6. Multidimensional arrays and slices](#6-multidimensional-arrays-and-slices)
  - [6.1 Arrays of arrays](#61-arrays-of-arrays)
  - [6.2 Slices of slices](#62-slices-of-slices)
  - [6.3 One allocation for the whole grid](#63-one-allocation-for-the-whole-grid)
  - [6.4 Iterating a grid: neighbours and bounds checks](#64-iterating-a-grid-neighbours-and-bounds-checks)
  - [6.5 Arrays vs slices for grids](#65-arrays-vs-slices-for-grids)
- [7. Quick reference](#7-quick-reference)
- [8. Common mistakes and gotchas](#8-common-mistakes-and-gotchas)
- [9. Summary](#9-summary)
- [10. Practice questions](#10-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. Arrays

### 1.1 Declaring arrays

An **array** is a fixed-length sequence of elements of one type. The length is part of the type: `[3]int` and `[4]int` are **different types**.

```go
package main

import "fmt"

func main() {
	var a [3]int // all elements start at the zero value
	fmt.Println(a, len(a))

	a[0] = 10
	a[2] = 30
	fmt.Println(a, a[0])

	b := [3]string{"go", "is", "fun"} // array literal
	c := [...]int{1, 2, 3, 4}         // ... lets the compiler count: [4]int
	d := [5]int{1: 10, 3: 30}         // index: value, others are zero
	e := [...]string{4: "last"}       // length is highest index + 1 = 5

	fmt.Println(b)
	fmt.Println(c, len(c))
	fmt.Println(d)
	fmt.Printf("%q %d\n", e, len(e))
	fmt.Printf("%T %T\n", c, e)
}
```

Output:

```text
[0 0 0] 3
[10 0 30] 10
[go is fun]
[1 2 3 4] 4
[0 10 0 30 0]
["" "" "" "" "last"] 5
[4]int [5]string
```

Rules:

- The length must be a **constant** known at compile time. `var a [n]int` with a variable `n` does not compile; use a slice.
- Indexes run from `0` to `len-1`. A constant index out of range is a **compile** error (`invalid argument: index 5 out of bounds [0:3]`); a variable index out of range is a **runtime panic**.
- `len(a)` of an array is a constant.

### 1.2 Arrays are values

Assigning an array or passing it to a function **copies every element**. This is different from most languages, where arrays are references.

```go
package main

import "fmt"

func setFirst(arr [3]int) {
	arr[0] = 99 // modifies the copy
}

func setFirstPtr(arr *[3]int) {
	arr[0] = 99 // modifies the original through a pointer (no * needed for indexing)
}

func main() {
	a := [3]int{1, 2, 3}
	b := a // full copy
	b[0] = 100
	fmt.Println(a, b)

	setFirst(a)
	fmt.Println(a)
	setFirstPtr(&a)
	fmt.Println(a)
}
```

Output:

```text
[1 2 3] [100 2 3]
[1 2 3]
[99 2 3]
```

> **Performance note:** copying a `[1_000_000]int` copies 8 MB. Pass large arrays by pointer, or (much more common) use a slice.

### 1.3 Comparing arrays and using them as map keys

Arrays of comparable elements can be compared with `==` and `!=` (element by element) and used as **map keys**. Slices cannot do either, which is one of the few reasons to choose an array.

```go
package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	c := [3]int{3, 2, 1}
	fmt.Println(a == b, a == c)

	// Arrays as map keys: count visits to grid points
	visits := map[[2]int]int{}
	visits[[2]int{0, 0}]++
	visits[[2]int{1, 2}]++
	visits[[2]int{0, 0}]++
	fmt.Println(visits[[2]int{0, 0}], len(visits))
}
```

Output:

```text
true false
2 2
```

`[3]int{} == [4]int{}` does not compile: different types are never equal.

### 1.4 Iterating over arrays

```go
package main

import "fmt"

func main() {
	weekdays := [...]string{"Mon", "Tue", "Wed", "Thu", "Fri"}

	for i, day := range weekdays {
		fmt.Print(i, ":", day, " ")
	}
	fmt.Println()

	for i := len(weekdays) - 1; i >= 0; i-- { // backwards
		fmt.Print(weekdays[i], " ")
	}
	fmt.Println()
}
```

Output:

```text
0:Mon 1:Tue 2:Wed 3:Thu 4:Fri 
Fri Thu Wed Tue Mon 
```

Remember that `range` over an array value works on a **copy** of the array (see [Control flow, section 3.3](../06.control-flow/README.md#33-the-range-expression-is-evaluated-once)).

### 1.5 When to use arrays

Use an array when the size is truly fixed and part of the meaning: RGB colours (`[3]uint8`), a SHA-256 hash (`[32]byte`, which is what `sha256.Sum256` returns), coordinates, a chessboard (`[8][8]Piece`), or when you need a comparable key. For everything else, use slices.

---

## 2. Slices

### 2.1 What a slice is

A **slice** is a flexible view into an array. A slice value is a small header with three fields:

```text
slice header             backing array
+-----+                  +----+----+----+----+----+
| ptr | ---------------> | 10 | 20 | 30 | 40 | 50 |
| len | = 3              +----+----+----+----+----+
| cap | = 5                 ^ s[0] s[1] s[2]  (room to grow)
+-----+
```

- **ptr**: where the slice starts in the backing array.
- **len** (`len(s)`): how many elements you can index, `s[0]` to `s[len-1]`.
- **cap** (`cap(s)`): how many elements exist from `ptr` to the end of the backing array.

The type `[]int` has no length in it, so slices of any length share one type.

### 2.2 Creating slices

```go
package main

import "fmt"

func main() {
	var a []int                 // nil slice: no backing array
	b := []int{}                // empty, non-nil slice
	c := []int{10, 20, 30}      // slice literal (creates a backing array)
	d := make([]int, 3)         // len 3, cap 3, all zero
	e := make([]int, 2, 10)     // len 2, cap 10
	arr := [5]int{1, 2, 3, 4, 5}
	f := arr[1:4]               // slice of an existing array

	for _, s := range [][]int{a, b, c, d, e, f} {
		fmt.Printf("%v len=%d cap=%d nil=%v\n", s, len(s), cap(s), s == nil)
	}
}
```

Output:

```text
[] len=0 cap=0 nil=true
[] len=0 cap=0 nil=false
[10 20 30] len=3 cap=3 nil=false
[0 0 0] len=3 cap=3 nil=false
[0 0] len=2 cap=10 nil=false
[2 3 4] len=3 cap=4 nil=false
```

`make([]T, len, cap)` panics at runtime if `len > cap` or if either is negative (`makeslice: len out of range`); with constants it is a compile error.

### 2.3 nil slice vs empty slice

A nil slice and an empty slice both have length 0, print as `[]`, and work with `len`, `cap`, `range` and `append`. The idiomatic way to declare an empty slice you will append to is `var s []int` (nil). Check for emptiness with `len(s) == 0`, never with `s == nil`.

The difference only shows up in a few places:

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var nilSlice []string
	emptySlice := []string{}

	a, _ := json.Marshal(nilSlice)
	b, _ := json.Marshal(emptySlice)
	fmt.Println(string(a), string(b)) // JSON: null vs []

	fmt.Println(nilSlice == nil, emptySlice == nil)
	fmt.Println(len(nilSlice) == 0, len(emptySlice) == 0)

	nilSlice = append(nilSlice, "works") // append to nil is fine
	fmt.Println(nilSlice)
}
```

Output:

```text
null []
true false
true true
[works]
```

### 2.4 Slicing: `s[low:high]`

`s[low:high]` makes a new slice header that shares the **same** backing array, covering indexes `low` up to but **not including** `high`. Its length is `high - low`. Both bounds are optional: `low` defaults to `0`, `high` to `len(s)`.

```go
package main

import "fmt"

func main() {
	s := []int{0, 10, 20, 30, 40, 50}

	fmt.Println(s[1:4]) // indexes 1, 2, 3
	fmt.Println(s[:3])  // first 3
	fmt.Println(s[3:])  // from index 3 to the end
	fmt.Println(s[:])   // all of it (same backing array)
	fmt.Println(s[2:2]) // empty
	fmt.Println(s[len(s):]) // empty, valid: low may equal len

	t := s[1:3]
	fmt.Println(t, len(t), cap(t)) // cap runs to the end of the backing array
}
```

Output:

```text
[10 20 30]
[0 10 20]
[30 40 50]
[0 10 20 30 40 50]
[]
[]
[10 20] 2 5
```

Bounds rules: `0 <= low <= high <= cap(s)`. Breaking them panics, for example `slice bounds out of range [:7] with capacity 6`.

### 2.5 Slices share memory

Because slices of the same array share the backing array, writing through one is visible through the others.

```go
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	first := nums[:3]
	last := nums[2:]

	first[2] = 300 // index 2 of the backing array
	fmt.Println(nums)
	fmt.Println(first, last) // both see 300
}
```

Output:

```text
[1 2 300 4 5]
[1 2 300] [300 4 5]
```

### 2.6 Re-slicing beyond the length (up to the capacity)

You can slice **past `len`**, up to `cap`. The hidden elements are still in the backing array, so they come back.

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	short := s[:2]
	fmt.Println(short, len(short), cap(short))

	longer := short[:4] // allowed: 4 <= cap(short)
	fmt.Println(longer)

	// short[3] would panic: index 3 is beyond len(short)=2, even though cap is 5
}
```

Output:

```text
[1 2] 2 5
[1 2 3 4]
```

### 2.7 The full slice expression `s[low:high:max]`

A third index limits the **capacity** of the new slice to `max - low`. This stops later `append` calls from writing over elements that belong to someone else (see [section 3.5](#35-the-shared-backing-array-trap)).

```go
package main

import "fmt"

func main() {
	s := []int{0, 1, 2, 3, 4, 5}

	a := s[1:3]   // len 2, cap 5
	b := s[1:3:3] // len 2, cap 2 (max=3, so cap = 3-1)
	fmt.Println(len(a), cap(a), len(b), cap(b))

	a = append(a, 99) // fits in capacity: overwrites s[3]!
	b = append(b, 77) // no room: append allocates a new array, s is safe
	fmt.Println(s)
	fmt.Println(a, b)
}
```

Output:

```text
2 5 2 2
[0 1 2 99 4 5]
[1 2 99] [1 2 77]
```

### 2.8 Slices are not comparable

`s1 == s2` does not compile for slices (`slice can only be compared to nil`), and slices cannot be map keys. Compare contents with `slices.Equal` (see [section 5](#5-the-slices-package)).

### 2.9 Converting between slices and arrays

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4}

	arr := [4]int(s) // Go 1.20+: copies into a new array; panics if len(s) < 4
	arr[0] = 100
	fmt.Println(arr, s)

	p := (*[2]int)(s) // Go 1.17+: array POINTER sharing s's memory
	p[1] = 200
	fmt.Println(*p, s)

	back := arr[:] // array to slice: shares arr's memory
	back[3] = 400
	fmt.Println(arr)
}
```

Output:

```text
[100 2 3 4] [1 2 3 4]
[1 200] [1 200 3 4]
[100 2 3 400]
```

Converting a slice that is too short panics: `cannot convert slice with length 2 to array or pointer to array with length 4`.

### 2.10 Passing slices to functions

A function receives a **copy of the header**. It can change the elements (shared array), but changes to the header (such as `append` growing the length) are invisible to the caller unless you return the new slice.

```go
package main

import "fmt"

func double(s []int) {
	for i := range s {
		s[i] *= 2 // visible to the caller
	}
}

func addBroken(s []int) {
	s = append(s, 100) // only the local header changes
}

func addFixed(s []int) []int {
	return append(s, 100) // return the new header
}

func main() {
	nums := []int{1, 2, 3}
	double(nums)
	fmt.Println(nums)

	addBroken(nums)
	fmt.Println(nums)

	nums = addFixed(nums)
	fmt.Println(nums)
}
```

Output:

```text
[2 4 6]
[2 4 6]
[2 4 6 100]
```

---

## 3. Append and growth

### 3.1 append basics

`append(s, values...)` adds elements to the end and returns the **resulting slice**. You must use the return value: `s = append(s, x)`. Ignoring it is a compile error (`append(s, 1) (value of type []int) is not used`).

```go
package main

import "fmt"

func main() {
	var s []int
	s = append(s, 1)
	s = append(s, 2, 3, 4)          // several values
	s = append(s, []int{5, 6}...)  // another slice, spread with ...
	fmt.Println(s, len(s))

	b := []byte("hello ")
	b = append(b, "world"...) // special case: append a string to a []byte
	fmt.Println(string(b))
}
```

Output:

```text
[1 2 3 4 5 6] 6
hello world
```

### 3.2 What happens inside append

1. If `len + new elements <= cap`, append writes into the existing backing array and returns a header with a bigger `len`. **No allocation**; the result shares memory with the input.
2. Otherwise it **allocates a new, larger array**, copies the old elements, adds the new ones and returns a header pointing to the new array. The old array is untouched.

```go
package main

import "fmt"

func main() {
	s := make([]int, 3, 4)
	t := append(s, 1) // fits: same backing array
	u := append(t, 2) // does not fit: new array

	t[0] = 100
	fmt.Println(s, t) // s and t share: both see 100
	fmt.Println(u)    // u has its own array: still 0
}
```

Output:

```text
[100 0 0] [100 0 0 1]
[0 0 0 1 2]
```

### 3.3 How capacity grows

When append must grow, the runtime roughly **doubles** the capacity for small slices and grows by about **1.25x** for large ones (the switch happens smoothly around 256 elements). The result is then rounded up to a memory size class, so exact numbers depend on the element type and the Go version. **Never write code that depends on the exact capacity.**

```go
package main

import "fmt"

func main() {
	var s []int
	last := -1
	for i := range 2000 {
		s = append(s, i)
		if cap(s) != last {
			fmt.Print(cap(s), " ")
			last = cap(s)
		}
	}
	fmt.Println()
}
```

Output on Go 1.27, amd64:

```text
4 8 16 32 64 128 256 512 848 1280 1792 2560 
```

Because each growth step copies everything, appending one at a time is still **amortized O(1)**, but you do extra copying and allocations. When you know the final size, preallocate.

### 3.4 Preallocating with make

```go
package main

import "fmt"

func squares(n int) []int {
	out := make([]int, 0, n) // len 0, room for n: append never reallocates
	for i := range n {
		out = append(out, i*i)
	}
	return out
}

func squaresIndexed(n int) []int {
	out := make([]int, n) // len n: assign by index instead of append
	for i := range out {
		out[i] = i * i
	}
	return out
}

func main() {
	fmt.Println(squares(5))
	fmt.Println(squaresIndexed(5))
}
```

Output:

```text
[0 1 4 9 16]
[0 1 4 9 16]
```

> **Classic bug:** `make([]int, n)` followed by `append` gives `n` zeros **followed by** your values. Use `make([]int, 0, n)` with `append`, or `make([]int, n)` with indexing.

```go
package main

import "fmt"

func main() {
	s := make([]int, 3)
	s = append(s, 1, 2, 3)
	fmt.Println(s)
}
```

Output:

```text
[0 0 0 1 2 3]
```

### 3.5 The shared backing array trap

Two slices that share a backing array with spare capacity can **overwrite each other's data** through `append`. This is the most famous slice bug.

```go
package main

import "fmt"

func main() {
	base := make([]int, 3, 10) // spare capacity
	a := append(base, 1)        // writes to base's array at index 3
	b := append(base, 2)        // ALSO writes at index 3!
	fmt.Println(a, b)           // a changed under our feet

	// Fix 1: limit capacity with a full slice expression so append must copy
	base = base[:3:3]
	a = append(base, 1)
	b = append(base, 2)
	fmt.Println(a, b)
}
```

Output:

```text
[0 0 0 2] [0 0 0 2]
[0 0 0 1] [0 0 0 2]
```

The same thing happens when you append to a sub-slice: `sub := s[:2]; sub = append(sub, x)` overwrites `s[2]`. When in doubt, copy (section 4) or use `s[lo:hi:hi]`.

### 3.6 Removing and inserting by hand

These are the classic idioms. Since Go 1.21 you would normally use `slices.Delete` and `slices.Insert` instead (section 5), but you will read these in existing code.

```go
package main

import "fmt"

func main() {
	s := []string{"a", "b", "c", "d", "e"}

	// Remove index 1, keep order
	i := 1
	s = append(s[:i], s[i+1:]...)
	fmt.Println(s)

	// Remove index 0 without keeping order: move the last element into the gap
	s[0] = s[len(s)-1]
	s = s[:len(s)-1]
	fmt.Println(s)

	// Insert "X" at index 1
	s = append(s[:1], append([]string{"X"}, s[1:]...)...)
	fmt.Println(s)

	// Pop from the end (stack)
	last := s[len(s)-1]
	s = s[:len(s)-1]
	fmt.Println(last, s)

	// Dequeue from the front (queue)
	first := s[0]
	s = s[1:]
	fmt.Println(first, s)
}
```

Output:

```text
[a c d e]
[e c d]
[e X c d]
d [e X c]
e [X c]
```

### 3.7 Filtering in place

Reuse the same backing array when you do not need the original anymore: no allocation.

```go
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	evens := nums[:0] // same backing array, length 0
	for _, n := range nums {
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}
	fmt.Println(evens)
	fmt.Println(nums) // original is overwritten at the front
}
```

Output:

```text
[2 4 6 8]
[2 4 6 8 5 6 7 8]
```

### 3.8 Memory: small slices can keep big arrays alive

A slice keeps its **entire** backing array in memory. If you slice 10 bytes out of a 100 MB file and keep only that small slice, the 100 MB stays allocated. Copy the part you need (`slices.Clone(big[:10])`) so the big array can be garbage collected.

Similarly, when you shrink a slice of **pointers** (or of structs containing pointers), the elements beyond `len` still hold references. Since Go 1.22, `slices.Delete` and friends zero those elements for you; when you shrink by hand, set them to `nil` or use `clear`.

### 3.9 clear (Go 1.21+)

The built-in `clear(s)` sets every element of a slice to its zero value. It does **not** change the length. (For maps, `clear` deletes all entries.)

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	clear(s)
	fmt.Println(s, len(s))

	s = s[:0] // to make it empty but keep the capacity, reslice instead
	fmt.Println(s, len(s), cap(s))
}
```

Output:

```text
[0 0 0] 3
[] 0 3
```

---

## 4. Copy and clone

### 4.1 The copy built-in

`copy(dst, src)` copies elements from `src` into `dst` and returns the number copied, which is `min(len(dst), len(src))`. It never grows `dst`; it only fills existing slots.

```go
package main

import "fmt"

func main() {
	src := []int{1, 2, 3, 4, 5}

	dst := make([]int, 3)
	n := copy(dst, src)
	fmt.Println(n, dst) // only 3 fit

	big := make([]int, 8)
	n = copy(big, src)
	fmt.Println(n, big) // only 5 available

	var empty []int
	n = copy(empty, src) // dst has length 0: copies nothing
	fmt.Println(n, empty)

	bs := make([]byte, 5)
	n = copy(bs, "héllo") // special case: copy from a string into []byte
	fmt.Println(n, bs)
}
```

Output:

```text
3 [1 2 3]
5 [1 2 3 4 5 0 0 0]
0 []
5 [104 195 169 108 108]
```

> **Classic bug:** `var dst []int; copy(dst, src)` copies **nothing**, because `dst` has length 0. Allocate `dst` with the right length first.

### 4.2 copy handles overlapping slices

`copy` works correctly even when source and destination overlap, which makes it the tool for shifting elements.

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	copy(s[1:], s) // shift right by one
	fmt.Println(s)

	s = []int{1, 2, 3, 4, 5}
	copy(s, s[2:]) // shift left by two
	fmt.Println(s)
}
```

Output:

```text
[1 1 2 3 4]
[3 4 5 4 5]
```

### 4.3 Cloning a slice

To get an independent copy (a new backing array), use one of these:

| Way | Result for nil input | Notes |
| --- | --- | --- |
| `slices.Clone(s)` (Go 1.21+) | `nil` | Clearest. Capacity may be larger than length. |
| `append([]T(nil), s...)` | `nil` | Classic idiom |
| `append(s[:0:0], s...)` | `nil` | Classic idiom, keeps the slice's named type |
| `dst := make([]T, len(s)); copy(dst, s)` | empty, **non-nil** | Exact length and capacity |

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	orig := []int{1, 2, 3}

	c1 := slices.Clone(orig)
	c2 := append([]int(nil), orig...)
	c3 := make([]int, len(orig))
	copy(c3, orig)

	orig[0] = 100 // none of the clones change
	fmt.Println(orig, c1, c2, c3)

	var nilSlice []int
	fmt.Println(slices.Clone(nilSlice) == nil)
}
```

Output:

```text
[100 2 3] [1 2 3] [1 2 3] [1 2 3]
true
```

### 4.4 Shallow vs deep copies

Every method above makes a **shallow** copy: it copies the elements themselves. If the elements are slices, maps or pointers, the copies still point to the same inner data. For a **deep** copy, copy each inner value too.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	grid := [][]int{{1, 2}, {3, 4}}

	shallow := slices.Clone(grid)
	shallow[0][0] = 100 // inner slice is shared!
	fmt.Println(grid)

	deep := make([][]int, len(grid))
	for i, row := range grid {
		deep[i] = slices.Clone(row)
	}
	deep[1][1] = 400
	fmt.Println(grid, deep)
}
```

Output:

```text
[[100 2] [3 4]]
[[100 2] [3 4]] [[100 2] [3 400]]
```

---

## 5. The slices package

The `slices` package (Go 1.21+) provides generic helpers that work with a slice of any element type. Most of them replace hand-written loops and the older `sort` package. Import it with `import "slices"`.

### 5.1 Searching

| Function | Returns |
| --- | --- |
| `slices.Contains(s, v)` | `true` if `v` is in `s` |
| `slices.ContainsFunc(s, f)` | `true` if any element satisfies `f` |
| `slices.Index(s, v)` | first index of `v`, or `-1` |
| `slices.IndexFunc(s, f)` | first index where `f` is true, or `-1` |
| `slices.BinarySearch(s, v)` | position and found flag; `s` **must be sorted** |
| `slices.Min(s)`, `slices.Max(s)` | smallest / largest element; **panic on an empty slice** |

```go
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	langs := []string{"go", "rust", "python", "zig"}

	fmt.Println(slices.Contains(langs, "rust"), slices.Contains(langs, "java"))
	fmt.Println(slices.Index(langs, "python"), slices.Index(langs, "java"))
	fmt.Println(slices.IndexFunc(langs, func(s string) bool { return strings.HasPrefix(s, "p") }))
	fmt.Println(slices.ContainsFunc(langs, func(s string) bool { return len(s) > 5 }))
	fmt.Println(slices.Min(langs), slices.Max(langs)) // works on any ordered type

	sorted := []int{10, 20, 30, 40}
	fmt.Println(slices.BinarySearch(sorted, 30)) // index 2, found
	fmt.Println(slices.BinarySearch(sorted, 25)) // where 25 would go, not found
}
```

Output:

```text
true false
2 -1
2
true
go zig
2 true
2 false
```

### 5.2 Sorting

| Function | Sorts by |
| --- | --- |
| `slices.Sort(s)` | natural order (numbers, strings) |
| `slices.SortFunc(s, cmp)` | your comparison function returning negative, 0 or positive |
| `slices.SortStableFunc(s, cmp)` | like `SortFunc`, keeps the original order of equal elements |
| `slices.IsSorted(s)`, `slices.IsSortedFunc` | checks |
| `slices.Reverse(s)` | reverses in place |

The `cmp` package provides `cmp.Compare(a, b)`, which returns -1, 0 or +1 and is handy inside comparison functions. To sort descending, swap the arguments.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	nums := []int{5, 2, 8, 1}
	slices.Sort(nums)
	fmt.Println(nums)
	slices.Reverse(nums)
	fmt.Println(nums)

	people := []Person{{"Ana", 30}, {"bob", 25}, {"Cid", 30}, {"Dee", 25}}

	// By age, then by name (case-insensitive) for ties
	slices.SortFunc(people, func(a, b Person) int {
		if c := cmp.Compare(a.Age, b.Age); c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	fmt.Println(people)

	// Descending by age, stable: equal ages keep the current order
	slices.SortStableFunc(people, func(a, b Person) int {
		return cmp.Compare(b.Age, a.Age)
	})
	fmt.Println(people)

	words := []string{"banana", "apple", "Cherry"}
	slices.Sort(words) // byte order: upper case sorts before lower case!
	fmt.Println(words)
}
```

Output:

```text
[1 2 5 8]
[8 5 2 1]
[{bob 25} {Dee 25} {Ana 30} {Cid 30}]
[{Ana 30} {Cid 30} {bob 25} {Dee 25}]
[Cherry apple banana]
```

> **Edge case:** sorting floats with `NaN` values: `slices.Sort` puts NaNs first. Sorting strings uses **byte order**, so `"Zebra" < "apple"`. For human-friendly order use `strings.ToLower` in a comparison or the `golang.org/x/text/collate` package.

### 5.3 Comparing

```go
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	c := []int{1, 2, 4}

	fmt.Println(slices.Equal(a, b), slices.Equal(a, c))
	fmt.Println(slices.Equal([]int{}, nil)) // nil and empty are equal
	fmt.Println(slices.Compare(a, c), slices.Compare(c, a), slices.Compare(a, b))

	x := []string{"Go", "GO"}
	y := []string{"go", "go"}
	fmt.Println(slices.EqualFunc(x, y, strings.EqualFold))
}
```

Output:

```text
true false
true
-1 1 0
true
```

### 5.4 Inserting, deleting and replacing

These functions return the **new slice**, just like `append`; always assign the result. They panic if the indexes are out of range.

| Function | What it does |
| --- | --- |
| `slices.Insert(s, i, v...)` | inserts values at index `i` (`i` may equal `len(s)`) |
| `slices.Delete(s, i, j)` | removes `s[i:j]` |
| `slices.DeleteFunc(s, f)` | removes every element where `f` is true |
| `slices.Replace(s, i, j, v...)` | replaces `s[i:j]` with the values |
| `slices.Compact(s)` | removes **consecutive** duplicates (sort first to remove all) |
| `slices.CompactFunc(s, eq)` | same with a custom equality |

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []string{"a", "b", "c", "d", "e"}

	s = slices.Insert(s, 1, "X", "Y")
	fmt.Println(s)

	s = slices.Delete(s, 1, 3) // remove indexes 1 and 2
	fmt.Println(s)

	s = slices.Replace(s, 0, 2, "first")
	fmt.Println(s)

	nums := []int{1, 2, 3, 4, 5, 6}
	nums = slices.DeleteFunc(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println(nums)

	dups := []int{3, 1, 3, 3, 2, 1, 1}
	fmt.Println(slices.Compact(slices.Clone(dups))) // only neighbours are merged
	slices.Sort(dups)
	fmt.Println(slices.Compact(dups)) // sort + compact = unique values
}
```

Output:

```text
[a X Y b c d e]
[a b c d e]
[first c d e]
[1 3 5]
[3 1 3 2 1]
[1 2 3]
```

> **Go 1.22 change:** `Delete`, `DeleteFunc`, `Compact`, `CompactFunc` and `Replace` now **zero the elements** between the new length and the old length, so the old slice header sees zeros there. This prevents memory leaks with pointer elements, but it means you must not keep using the old slice.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	old := []int{1, 2, 3, 4}
	shorter := slices.Delete(old, 1, 2)
	fmt.Println(shorter)
	fmt.Println(old) // tail was zeroed (Go 1.22+)
}
```

Output:

```text
[1 3 4]
[1 3 4 0]
```

### 5.5 Building slices

| Function | Since | What it does |
| --- | --- | --- |
| `slices.Clone(s)` | 1.21 | shallow copy |
| `slices.Concat(s1, s2, ...)` | 1.22 | joins slices into a **new** one |
| `slices.Repeat(s, n)` | 1.23 | `s` repeated `n` times |
| `slices.Grow(s, n)` | 1.21 | ensures room for `n` more elements without reallocation |
| `slices.Clip(s)` | 1.21 | removes unused capacity (`s[:len(s):len(s)]`) |

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2}
	b := []int{3}
	c := []int{4, 5}
	fmt.Println(slices.Concat(a, b, c))
	fmt.Println(slices.Repeat([]string{"ab"}, 3))

	s := make([]int, 0, 2)
	s = slices.Grow(s, 10)
	fmt.Println(len(s), cap(s) >= 10)

	s = append(s, 1, 2)
	s = slices.Clip(s)
	fmt.Println(len(s), cap(s))
}
```

Output:

```text
[1 2 3 4 5]
[ab ab ab]
0 true
2 2
```

### 5.6 Iterators (Go 1.23+)

The `slices` package also connects slices to range-over-function iterators (see [Control flow, section 3.8](../06.control-flow/README.md#38-range-over-functions-go-123)).

| Function | Yields / returns |
| --- | --- |
| `slices.All(s)` | index, value pairs |
| `slices.Values(s)` | values |
| `slices.Backward(s)` | index, value pairs from the end |
| `slices.Chunk(s, n)` | consecutive sub-slices of up to `n` elements |
| `slices.Collect(seq)` | a new slice from an iterator |
| `slices.AppendSeq(s, seq)` | appends an iterator's values to `s` |
| `slices.Sorted(seq)`, `slices.SortedFunc` | a sorted slice from an iterator |

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	s := []int{1, 2, 3, 4, 5, 6, 7}

	for chunk := range slices.Chunk(s, 3) {
		fmt.Print(chunk, " ")
	}
	fmt.Println()

	for i, v := range slices.Backward(s[:3]) {
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println()

	ages := map[string]int{"zoe": 3, "amy": 5, "kim": 1}
	names := slices.Sorted(maps.Keys(ages))
	fmt.Println(names)
	fmt.Println(slices.Collect(maps.Values(map[string]int{"only": 42})))
}
```

Output:

```text
[1 2 3] [4 5 6] [7] 
2=3 1=2 0=1 
[amy kim zoe]
[42]
```

`slices.Chunk` panics if `n < 1`. The chunks share memory with the original slice.

---

## 6. Multidimensional arrays and slices

### 6.1 Arrays of arrays

A multidimensional **array** is a single block of memory with fixed sizes. It is a value: assignment copies the whole grid, and it can be compared with `==`.

```go
package main

import "fmt"

func main() {
	var board [3][3]string
	for r := range board {
		for c := range board[r] {
			board[r][c] = "."
		}
	}
	board[1][1] = "X"
	board[0][2] = "O"

	for _, row := range board {
		fmt.Println(row)
	}

	identity := [2][2]int{{1, 0}, {0, 1}}
	fmt.Println(identity == [2][2]int{{1, 0}, {0, 1}})
	fmt.Println(len(board), len(board[0]))
}
```

Output:

```text
[. . O]
[. X .]
[. . .]
true
3 3
```

### 6.2 Slices of slices

A `[][]T` is a slice whose elements are slices. Each inner slice is independent and can have its own length ("jagged" or "ragged" rows). A new `[][]T` from `make` has **nil inner slices**: you must allocate each row.

```go
package main

import "fmt"

func main() {
	rows, cols := 3, 4

	grid := make([][]int, rows) // outer slice: 3 nil rows
	fmt.Println(grid[0] == nil)
	for i := range grid {
		grid[i] = make([]int, cols) // allocate each row
	}
	grid[1][2] = 7
	for _, row := range grid {
		fmt.Println(row)
	}

	// Jagged: rows of different lengths (Pascal's triangle)
	tri := make([][]int, 5)
	for i := range tri {
		tri[i] = make([]int, i+1)
		tri[i][0], tri[i][i] = 1, 1
		for j := 1; j < i; j++ {
			tri[i][j] = tri[i-1][j-1] + tri[i-1][j]
		}
	}
	for _, row := range tri {
		fmt.Println(row)
	}
}
```

Output:

```text
true
[0 0 0 0]
[0 0 7 0]
[0 0 0 0]
[1]
[1 1]
[1 2 1]
[1 3 3 1]
[1 4 6 4 1]
```

Indexing a row that was never allocated (`grid[0][0]` right after `make([][]int, 3)`) panics with `index out of range [0] with length 0`.

### 6.3 One allocation for the whole grid

Allocating each row separately means many small allocations. For a large rectangular grid you can allocate one big slice and cut the rows out of it. The rows are contiguous in memory, which is also friendlier to the CPU cache.

```go
package main

import "fmt"

func newGrid(rows, cols int) [][]float64 {
	cells := make([]float64, rows*cols) // one allocation for all cells
	grid := make([][]float64, rows)
	for i := range grid {
		grid[i] = cells[i*cols : (i+1)*cols : (i+1)*cols] // full slice expression: rows cannot grow into each other
	}
	return grid
}

func main() {
	g := newGrid(2, 3)
	g[0][2] = 1.5
	g[1][0] = 2.5
	fmt.Println(g)
}
```

Output:

```text
[[0 0 1.5] [2.5 0 0]]
```

### 6.4 Iterating a grid: neighbours and bounds checks

Grid problems (games, images, maps) often need the neighbours of a cell. Always check bounds, because rows may differ in length.

```go
package main

import "fmt"

func main() {
	grid := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // up, down, left, right

	r, c := 0, 1
	sum := 0
	for _, d := range dirs {
		nr, nc := r+d[0], c+d[1]
		if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[nr]) {
			continue // outside the grid
		}
		sum += grid[nr][nc]
	}
	fmt.Println("sum of neighbours of", grid[r][c], "=", sum)

	// Transpose
	t := make([][]int, len(grid[0]))
	for i := range t {
		t[i] = make([]int, len(grid))
		for j := range grid {
			t[i][j] = grid[j][i]
		}
	}
	fmt.Println(t)
}
```

Output:

```text
sum of neighbours of 2 = 9
[[1 4 7] [2 5 8] [3 6 9]]
```

### 6.5 Arrays vs slices for grids

| | `[R][C]T` array | `[][]T` slice of slices |
| --- | --- | --- |
| Size | fixed at compile time | chosen at run time |
| Memory | one contiguous block | one block per row (or one, with 6.3) |
| Copy on assignment | full deep copy | copies only the outer header |
| Comparable with `==` | yes | no |
| Jagged rows | no | yes |
| Use for | small fixed boards, matrices of known size | everything else |

---

## 7. Quick reference

| I want to... | Write |
| --- | --- |
| Fixed-size array | `var a [5]int`, `a := [...]int{1, 2, 3}` |
| Empty slice to append to | `var s []int` |
| Slice with length n | `make([]T, n)` |
| Slice with room for n | `make([]T, 0, n)` |
| Add elements | `s = append(s, x, y)` / `s = append(s, other...)` |
| Sub-slice | `s[lo:hi]` |
| Sub-slice that cannot overwrite the rest | `s[lo:hi:hi]` |
| Length / capacity | `len(s)`, `cap(s)` |
| Is it empty? | `len(s) == 0` |
| Independent copy | `slices.Clone(s)` |
| Copy into existing slice | `n := copy(dst, src)` |
| Equal contents? | `slices.Equal(a, b)` |
| Find | `slices.Contains`, `slices.Index`, `slices.IndexFunc` |
| Sort | `slices.Sort(s)`, `slices.SortFunc(s, cmp)` |
| Remove range | `s = slices.Delete(s, i, j)` |
| Remove matching | `s = slices.DeleteFunc(s, f)` |
| Insert | `s = slices.Insert(s, i, v...)` |
| Unique values | `slices.Sort(s); s = slices.Compact(s)` |
| Join slices (1.22+) | `slices.Concat(a, b, c)` |
| Last element | `s[len(s)-1]` (check `len(s) > 0` first) |
| Reset values, keep length | `clear(s)` |
| Empty it, keep capacity | `s = s[:0]` |
| 2D grid | `g := make([][]T, rows)` then `g[i] = make([]T, cols)` |

## 8. Common mistakes and gotchas

1. **Forgetting to assign `append`'s result.** `append(s, x)` alone does not compile; `t := append(s, x)` leaves `s` unchanged in length.
2. **`make([]T, n)` + `append`** gives `n` zeros followed by your data.
3. **Appending to a sub-slice** overwrites the parent's elements when there is spare capacity. Use `s[lo:hi:hi]` or clone.
4. **Two appends to the same base slice** can share and overwrite each other's memory.
5. **Expecting a function's `append` to change the caller's slice.** Return the new slice.
6. **`copy` into a nil or zero-length slice** copies nothing.
7. **Comparing slices with `==`** does not compile; use `slices.Equal`.
8. **Checking emptiness with `s == nil`** misses non-nil empty slices; use `len(s) == 0`.
9. **Indexing past `len` but within `cap`** panics; you must re-slice first.
10. **Keeping a tiny sub-slice of a huge array** keeps the whole array in memory; clone it.
11. **Arrays are values.** Passing a big array copies it; changes in a function do not reach the caller.
12. **`slices.Min`/`Max` on an empty slice** panic.
13. **`slices.BinarySearch` on unsorted data** returns wrong answers without any error.
14. **Using the old slice after `slices.Delete`** (Go 1.22+): its tail is zeroed.
15. **Shallow copies of `[][]T`** still share inner rows.
16. **Forgetting to allocate each row** of a `[][]T` from `make`.
17. **Relying on exact `cap` values after growth**: they change between Go versions and element types.

## 9. Summary

- Arrays have a fixed length that is part of the type, are copied on assignment, and are comparable; use them for truly fixed-size data or map keys.
- A slice is a header `(ptr, len, cap)` pointing into a backing array; slicing shares memory and never copies elements.
- nil and empty slices behave the same for `len`, `range` and `append`; check emptiness with `len`.
- `append` writes in place when there is capacity and allocates a new array (about 2x small, 1.25x large) when there is not. Always use its result.
- Use `make([]T, 0, n)` to preallocate, and the full slice expression `s[lo:hi:max]` to stop appends from clobbering shared data.
- `copy` copies `min(len(dst), len(src))` elements and handles overlap; `slices.Clone` makes an independent shallow copy.
- The `slices` package covers searching, sorting, comparing, inserting, deleting, compacting, concatenating and iterating.
- Grids are arrays of arrays (fixed) or slices of slices (flexible, each row allocated separately or cut from one big slice).

## 10. Practice questions

1. What is the type of `[...]string{"a", "b"}`? Can you assign it to a variable of type `[3]string`?
2. Given `s := []int{1, 2, 3, 4, 5}`, what are `len` and `cap` of `s[1:3]` and of `s[1:3:4]`?
3. Predict the output: `a := []int{1, 2, 3, 4}; b := a[:2]; b = append(b, 99); fmt.Println(a)`. Then make the program leave `a` unchanged.
4. Write `func reverse(s []int)` that reverses in place without the `slices` package, then compare with `slices.Reverse`.
5. Write `func unique(s []string) []string` that keeps the **first occurrence order** (not sorted). Hint: a map of seen values.
6. Why does `var dst []int; copy(dst, []int{1, 2})` leave `dst` empty?
7. Sort a slice of `struct{ Name string; Score int }` by score descending, then by name ascending for ties.
8. Write a function that rotates a slice left by `k` positions using `copy` or `append`. Handle `k > len(s)`.
9. Create a 5x5 multiplication table as `[][]int` with a single backing allocation, and print it aligned with `Printf`.
10. Explain why a function that reads a 1 GB file and returns `data[:100]` might keep 1 GB in memory, and fix it.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You have solved the exercises in each lesson.
- [ ] You can write the examples again without looking.

---

[← 07.functions](../07.functions/README.md) | [↑ 01.basics](../README.md) | [09.maps →](../09.maps/README.md)
