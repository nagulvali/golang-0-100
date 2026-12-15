# Basic types

> **Level:** Beginner · **Lessons:** 5 · Part of [01.basics](../README.md)
>
> **Go version:** written for Go 1.27 (current stable). Features that need a newer Go than 1.18 are marked like this: *(Go 1.21+)*.

## Goal

Numbers, booleans, operators and explicit type conversion.

After this topic you can pick the right numeric type, predict exactly what happens on overflow, division and rounding, compare floats safely, read any expression thanks to the precedence table, and convert between types without losing data by accident.

## Contents

- [0. The basic types at a glance](#0-the-basic-types-at-a-glance)
- [1. Integers and overflow](#1-integers-and-overflow)
  - [1.1 Integer types and ranges](#11-integer-types-and-ranges)
  - [1.2 Integer literals](#12-integer-literals)
  - [1.3 Which integer type should I use?](#13-which-integer-type-should-i-use)
  - [1.4 Overflow wraps around](#14-overflow-wraps-around)
  - [1.5 Division and remainder](#15-division-and-remainder)
  - [1.6 Unsigned pitfalls](#16-unsigned-pitfalls)
  - [1.7 Detecting and avoiding overflow](#17-detecting-and-avoiding-overflow)
- [2. Floats and complex numbers](#2-floats-and-complex-numbers)
  - [2.1 float32 and float64](#21-float32-and-float64)
  - [2.2 Float literals](#22-float-literals)
  - [2.3 Precision: why 0.1 + 0.2 != 0.3](#23-precision-why-01--02--03)
  - [2.4 Infinity, NaN and negative zero](#24-infinity-nan-and-negative-zero)
  - [2.5 Rounding and the math package](#25-rounding-and-the-math-package)
  - [2.6 Printing floats](#26-printing-floats)
  - [2.7 Money and exact decimals](#27-money-and-exact-decimals)
  - [2.8 Complex numbers](#28-complex-numbers)
- [3. Booleans](#3-booleans)
- [4. Operators and precedence](#4-operators-and-precedence)
  - [4.1 Arithmetic operators](#41-arithmetic-operators)
  - [4.2 Comparison operators](#42-comparison-operators)
  - [4.3 Logical operators](#43-logical-operators)
  - [4.4 Bitwise operators and shifts](#44-bitwise-operators-and-shifts)
  - [4.5 Assignment operators, ++ and --](#45-assignment-operators--and---)
  - [4.6 Precedence table](#46-precedence-table)
  - [4.7 Order of evaluation](#47-order-of-evaluation)
  - [4.8 Things Go does not have](#48-things-go-does-not-have)
- [5. Type conversion](#5-type-conversion)
  - [5.1 Conversions are always explicit](#51-conversions-are-always-explicit)
  - [5.2 Integer to integer](#52-integer-to-integer)
  - [5.3 Float to integer and back](#53-float-to-integer-and-back)
  - [5.4 Numbers and strings](#54-numbers-and-strings)
  - [5.5 Named types and conversion](#55-named-types-and-conversion)
  - [5.6 Constants and conversion](#56-constants-and-conversion)
  - [5.7 Conversion quick reference](#57-conversion-quick-reference)
- [6. Common mistakes](#6-common-mistakes)
- [7. Summary](#7-summary)
- [8. Practice](#8-practice)
- [Further reading](#further-reading)

> Every complete program in this file was compiled and run with Go 1.27 on a 64-bit machine (amd64). Where you see **Output**, that is exactly what the program prints.

---

## 0. The basic types at a glance

| Category | Types |
| --- | --- |
| Signed integers | `int8`, `int16`, `int32`, `int64`, `int` |
| Unsigned integers | `uint8`, `uint16`, `uint32`, `uint64`, `uint`, `uintptr` |
| Aliases | `byte` = `uint8`, `rune` = `int32` |
| Floating point | `float32`, `float64` |
| Complex | `complex64`, `complex128` |
| Boolean | `bool` |
| Text | `string` (see [04.strings-runes-bytes](../04.strings-runes-bytes/README.md)) |

Every one of them has a zero value (`0`, `0`, `(0+0i)`, `false`, `""`) and Go **never converts between them automatically**.

---

## 1. Integers and overflow

### 1.1 Integer types and ranges

| Type | Size | Minimum | Maximum | Constant for the max |
| --- | --- | --- | --- | --- |
| `int8` | 8 bits | -128 | 127 | `math.MaxInt8` |
| `int16` | 16 bits | -32 768 | 32 767 | `math.MaxInt16` |
| `int32` (`rune`) | 32 bits | -2 147 483 648 | 2 147 483 647 | `math.MaxInt32` |
| `int64` | 64 bits | -9 223 372 036 854 775 808 | 9 223 372 036 854 775 807 | `math.MaxInt64` |
| `uint8` (`byte`) | 8 bits | 0 | 255 | `math.MaxUint8` |
| `uint16` | 16 bits | 0 | 65 535 | `math.MaxUint16` |
| `uint32` | 32 bits | 0 | 4 294 967 295 | `math.MaxUint32` |
| `uint64` | 64 bits | 0 | 18 446 744 073 709 551 615 | `math.MaxUint64` |
| `int` | 32 or 64 bits | platform | platform | `math.MaxInt` |
| `uint` | 32 or 64 bits | 0 | platform | `math.MaxUint` |
| `uintptr` | pointer size | 0 | platform | |

- `int` and `uint` are **64 bits on all 64-bit platforms** (amd64, arm64) and 32 bits on 32-bit ones (386, arm, mips). `strconv.IntSize` tells you which.
- `int` and `int64` are **different types** even when both are 64 bits. You must convert between them.
- `byte` and `rune` are **aliases**: `byte` *is* `uint8`, so no conversion is needed between them.
- `uintptr` is for low-level code (`unsafe`, syscalls). You will rarely use it.
- Signed integers use **two's complement**, so the negative range has one more value than the positive range.

```go
package main

import (
	"fmt"
	"math"
	"strconv"
	"unsafe"
)

func main() {
	fmt.Println(math.MinInt8, math.MaxInt8)
	fmt.Println(math.MinInt64, math.MaxInt64)
	fmt.Println(uint64(math.MaxUint64))
	fmt.Println("int is", strconv.IntSize, "bits")

	var x int32
	var y byte
	fmt.Println(unsafe.Sizeof(x), unsafe.Sizeof(y), "bytes")

	var b byte = 10
	var u uint8 = b // no conversion: byte and uint8 are the same type
	fmt.Println(u)
}
```

Output:

```text
-128 127
-9223372036854775808 9223372036854775807
18446744073709551615
int is 64 bits
4 1 bytes
10
```

### 1.2 Integer literals

| Form | Example | Value |
| --- | --- | --- |
| Decimal | `255` | 255 |
| Hexadecimal | `0xFF`, `0Xff` | 255 |
| Octal | `0o377`, `0O377` | 255 |
| Octal (legacy) | `0377` | 255 (a leading `0` means octal!) |
| Binary | `0b1111_1111`, `0B11111111` | 255 |
| With separators | `1_000_000`, `0x_FF_FF` | `_` between digits is ignored |

```go
package main

import "fmt"

func main() {
	fmt.Println(255, 0xFF, 0o377, 0377, 0b1111_1111)
	fmt.Println(1_000_000)
	fmt.Println(010 == 8) // leading zero = octal, a classic surprise
	fmt.Printf("%d %x %X %o %O %b %#x %08b\n", 42, 42, 42, 42, 42, 42, 42, 5)
}
```

Output:

```text
255 255 255 255 255
1000000
true
42 2a 2A 52 0o52 101010 0x2a 00000101
```

Edge cases:

- `_` must sit **between** digits (or right after the base prefix): `1__000` and `1000_` are errors (`'_' must separate successive digits`), and `_1000` is not a number at all but an identifier.
- `09` is an error: `invalid digit '9' in octal literal`.
- There is no suffix like `L` or `u`. A literal is an untyped constant; its type comes from context.
- There is no negative literal: `-5` is the unary minus operator applied to `5`.

### 1.3 Which integer type should I use?

| Situation | Type |
| --- | --- |
| Counting, indexing, lengths, loop counters: almost everything | `int` |
| Raw data, bytes from files and the network | `byte` |
| Unicode code points | `rune` |
| A file format or protocol that fixes the size | the exact type: `uint16`, `int32` ... |
| Values that must be 64 bits on every platform (IDs, timestamps, file sizes) | `int64` |
| Bit manipulation, hashing, checksums | `uint32`, `uint64` |
| Large slices of small values where memory matters | `int8`, `int16`, `uint8` ... |

Use `int` by default. `len()`, `cap()` and indexes are all `int`, so other types just add conversions. Do **not** use `uint` "because the value is never negative": subtraction then wraps instead of going negative (section 1.6).

### 1.4 Overflow wraps around

At **run time**, integer arithmetic that goes past the maximum or minimum **wraps around** silently. There is no panic and no error. For signed integers this is well-defined in Go (two's complement), not undefined behaviour as in C.

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	var i8 int8 = 127
	i8++
	fmt.Println(i8) // wraps to -128

	var u8 uint8 = 0
	u8--
	fmt.Println(u8) // wraps to 255

	var big int64 = math.MaxInt64
	big++
	fmt.Println(big == math.MinInt64)

	var m int32 = math.MinInt32
	fmt.Println(-m == m) // negating the minimum gives itself!

	var p int8 = 100
	fmt.Println(p * 2) // 200 does not fit: -56
}
```

Output:

```text
-128
255
true
true
-56
```

At **compile time**, constant expressions do **not** wrap. They are errors:

```go
package main

import "fmt"

func main() {
	var x int8 = 127 + 1
	fmt.Println(x)
}
```

```text
./main.go:6:15: cannot use 127 + 1 (untyped int constant 128) as int8 value in variable declaration (overflows)
```

### 1.5 Division and remainder

- Integer `/` **truncates toward zero**: `7 / 2 == 3`, `-7 / 2 == -3`.
- `%` is the **remainder**, and its sign follows the **dividend** (left operand): `-7 % 2 == -1`. It is not the mathematical modulo.
- The identity `(a / b) * b + a % b == a` always holds.
- Dividing by **constant** zero is a compile error. Dividing by a zero **variable** panics at run time: `runtime error: integer divide by zero`.
- One special case: `math.MinInt64 / -1` overflows; Go defines the result as `math.MinInt64` (no panic), and `math.MinInt64 % -1` is `0`.

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(7/2, -7/2, 7/-2, -7/-2)
	fmt.Println(7%2, -7%2, 7%-2, -7%-2)

	// a "true" modulo that is never negative, e.g. for wrapping an index:
	mod := func(a, n int) int { return ((a % n) + n) % n }
	fmt.Println(mod(-1, 5), mod(-7, 5), mod(12, 5))

	x := math.MinInt64
	d := -1
	fmt.Println(x/d == math.MinInt64, x%d)

	defer func() { fmt.Println("recovered:", recover()) }()
	zero := 0
	fmt.Println(10 / zero)
}
```

Output:

```text
3 -3 -3 3
1 -1 1 -1
4 3 2
true 0
recovered: runtime error: integer divide by zero
```

`%` only works on integers. For floats use `math.Mod` (section 2.5).

### 1.6 Unsigned pitfalls

Unsigned subtraction that would go below zero **wraps to a huge number**. This is the classic bug:

```go
package main

import "fmt"

func main() {
	var items []string
	var n uint = uint(len(items))

	fmt.Println(n - 1) // not -1: wraps to the max uint

	// A loop like "for i := n - 1; i >= 0; i--" with unsigned i never ends,
	// because i >= 0 is always true. Count down with int instead:
	for i := len(items) - 1; i >= 0; i-- {
		fmt.Println(items[i])
	}
	fmt.Println("done")
}
```

Output:

```text
18446744073709551615
done
```

Also: mixing signed and unsigned values requires conversions, which tends to hide these bugs. Stick to `int` unless you really need bits.

### 1.7 Detecting and avoiding overflow

Go will not warn you at run time. If overflow matters, check it yourself:

```go
package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"
)

var ErrOverflow = errors.New("integer overflow")

// addInt64 adds a and b, reporting overflow instead of wrapping.
func addInt64(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, ErrOverflow
	}
	return a + b, nil
}

func main() {
	fmt.Println(addInt64(1, 2))
	fmt.Println(addInt64(math.MaxInt64, 1))

	// math/bits gives the carry for unsigned addition:
	sum, carry := bits.Add64(math.MaxUint64, 1, 0)
	fmt.Println(sum, carry)

	// math/big for numbers of any size:
	f := new(big.Int)
	f.MulRange(1, 30) // 30!
	fmt.Println(f)
}
```

Output:

```text
3 <nil>
0 integer overflow
0 1
265252859812191058636308480000000
```

---

## 2. Floats and complex numbers

### 2.1 float32 and float64

Go's floats follow **IEEE 754**:

| Type | Size | Precision | Approx. range | Max constant |
| --- | --- | --- | --- | --- |
| `float32` | 32 bits | about 6-7 decimal digits | ±3.4e38 | `math.MaxFloat32` |
| `float64` | 64 bits | about 15-16 decimal digits | ±1.8e308 | `math.MaxFloat64` |

There is **no plain `float` type**. Use `float64` unless you have a specific reason (memory-heavy arrays, graphics APIs). Every function in `math` takes and returns `float64`.

```go
package main

import "fmt"

func main() {
	var f32 float32 = 16_777_216 // 2^24
	fmt.Println(f32+1 == f32)    // true: float32 cannot represent 16777217

	var a float32 = 0.1
	var b float64 = 0.1
	fmt.Println(a, b)
	fmt.Println(float64(a)) // the float32 value, shown with float64 precision
}
```

Output:

```text
true
0.1 0.1
0.10000000149011612
```

### 2.2 Float literals

| Form | Example | Value |
| --- | --- | --- |
| Decimal | `3.14`, `.5`, `1.`, `1_000.5` | |
| Exponent | `1e3`, `6.022e23`, `1E-9` | `1e3` = 1000 (and is a **float** constant) |
| Hexadecimal | `0x1p-2`, `0x1.8p1` | `0.25`, `3` (mantissa in hex, exponent `p` is a power of 2) |

```go
package main

import "fmt"

func main() {
	fmt.Println(.5, 1., 1e3, 2.5e-3, 0x1p-2, 0x1.8p1)
	x := 1e3
	fmt.Printf("%T\n", x) // float64, even though the value is whole
	var n int = 1e3       // allowed: the constant is exactly 1000
	fmt.Println(n)
}
```

Output:

```text
0.5 1 1000 0.0025 0.25 3
float64
1000
```

### 2.3 Precision: why 0.1 + 0.2 != 0.3

Floats are stored in binary. Most decimal fractions (0.1, 0.2, 0.3) cannot be represented exactly, so tiny errors appear:

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	a, b := 0.1, 0.2
	fmt.Println(a + b)      // 0.30000000000000004
	fmt.Println(a+b == 0.3) // false!

	// Compare with a tolerance instead:
	const eps = 1e-9
	fmt.Println(math.Abs((a+b)-0.3) < eps)

	// Errors add up in loops:
	sum := 0.0
	for i := 0; i < 10; i++ {
		sum += 0.1
	}
	fmt.Println(sum, sum == 1.0)

	// Constants are exact, so this one IS true (computed at compile time):
	fmt.Println(0.1+0.2 == 0.3)
}
```

Output:

```text
0.30000000000000004
false
true
0.9999999999999999 false
true
```

Notice the last line: `0.1 + 0.2 == 0.3` with **constants** is `true`, because the compiler computes constants exactly and only rounds the final result. The same expression with **variables** is `false`.

Rules:

- **Never use `==` to compare computed floats.** Use a tolerance (absolute for values near 0, relative for big values).
- Never use floats as loop counters (`for x := 0.0; x != 1.0; x += 0.1` never ends).
- Adding a tiny number to a huge one can do nothing: `1e16 + 1 == 1e16` with float64 variables.

A relative comparison helper:

```go
func almostEqual(a, b float64) bool {
	const relTol, absTol = 1e-9, 1e-12
	diff := math.Abs(a - b)
	return diff <= absTol || diff <= relTol*math.Max(math.Abs(a), math.Abs(b))
}
```

### 2.4 Infinity, NaN and negative zero

Float division by zero **at run time does not panic**. It produces special values:

| Expression (variables) | Result |
| --- | --- |
| `1.0 / 0` | `+Inf` |
| `-1.0 / 0` | `-Inf` |
| `0.0 / 0` | `NaN` (not a number) |
| `math.Sqrt(-1)` | `NaN` |
| `math.MaxFloat64 * 2` | `+Inf` |

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	zero := 0.0
	pos, neg, nan := 1/zero, -1/zero, zero/zero
	fmt.Println(pos, neg, nan)

	fmt.Println(math.IsInf(pos, 1), math.IsInf(neg, -1), math.IsNaN(nan))

	// NaN is not equal to anything, not even itself:
	fmt.Println(nan == nan, nan != nan, nan < 1, nan > 1)

	// Negative zero exists, and equals positive zero:
	negZero := math.Copysign(0, -1)
	fmt.Println(negZero, negZero == 0, math.Signbit(negZero), 1/negZero)

	// The constant -0.0 is just 0 (constants have no negative zero):
	fmt.Println(math.Signbit(-0.0))

	// A NaN map key can be inserted but never found again:
	m := map[float64]int{}
	m[nan] = 1
	m[nan] = 2
	_, ok := m[nan]
	fmt.Println(len(m), ok)
}
```

Output:

```text
+Inf -Inf NaN
true true true
false true false false
-0 true true -Inf
false
2 false
```

Edge cases:

- Constant division by zero (`1.0 / 0.0` written as constants) is a **compile error**, not `+Inf`. Get infinities with `math.Inf(1)` and NaN with `math.NaN()`.
- `x != x` is a quick NaN test, but `math.IsNaN(x)` is clearer.
- Sorting a slice with NaN values: `sort.Float64s` and `slices.Sort` put NaNs first.

### 2.5 Rounding and the math package

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	for _, x := range []float64{2.5, -2.5, 2.4, 3.5} {
		fmt.Printf("x=%4.1f Floor=%2.0f Ceil=%2.0f Trunc=%2.0f Round=%2.0f RoundToEven=%2.0f int(x)=%d\n",
			x, math.Floor(x), math.Ceil(x), math.Trunc(x), math.Round(x), math.RoundToEven(x), int(x))
	}

	fmt.Println(math.Mod(7.5, 2), math.Remainder(7.5, 2)) // float remainder
	fmt.Println(math.Pow(2, 10), math.Sqrt(2), math.Abs(-3.2))
	fmt.Println(math.Max(3, 7), math.Min(3, 7), max(3.5, 1, 9), min(3, 1.5)) // min/max builtins: Go 1.21+

	// Round to 2 decimal places (for display, prefer formatting instead):
	fmt.Println(math.Round(3.14159*100) / 100)
}
```

Output:

```text
x= 2.5 Floor= 2 Ceil= 3 Trunc= 2 Round= 3 RoundToEven= 2 int(x)=2
x=-2.5 Floor=-3 Ceil=-2 Trunc=-2 Round=-3 RoundToEven=-2 int(x)=-2
x= 2.4 Floor= 2 Ceil= 3 Trunc= 2 Round= 2 RoundToEven= 2 int(x)=2
x= 3.5 Floor= 3 Ceil= 4 Trunc= 3 Round= 4 RoundToEven= 4 int(x)=3
1.5 -0.5
1024 1.4142135623730951 3.2
7 3 9 1.5
3.14
```

| Function | Rounds | 2.5 | -2.5 |
| --- | --- | --- | --- |
| `math.Floor` | down | 2 | -3 |
| `math.Ceil` | up | 3 | -2 |
| `math.Trunc`, `int(x)` | toward zero | 2 | -2 |
| `math.Round` | half away from zero | 3 | -3 |
| `math.RoundToEven` | half to even (banker's) | 2 | -2 |

`max` and `min` *(Go 1.21+)* are builtins that work on any ordered type (ints, floats, strings). With floats, if any argument is NaN the result is NaN.

### 2.6 Printing floats

| Verb | `3.14159` prints | Use |
| --- | --- | --- |
| `%v` / `Println` | `3.14159` | shortest exact representation |
| `%f` | `3.141590` | fixed, 6 decimals by default |
| `%.2f` | `3.14` | fixed, 2 decimals (rounds) |
| `%8.2f` | `    3.14` | width 8, right aligned |
| `%e` | `3.141590e+00` | scientific |
| `%g` | `3.14159` | `%e` for large exponents, `%f` otherwise |

```go
package main

import "fmt"

func main() {
	x := 3.14159
	fmt.Printf("%v|%f|%.2f|%8.2f|%-8.2f|%e|%g\n", x, x, x, x, x, x, x)
	fmt.Println(1e21, 1e20, 123456789.0)
	fmt.Printf("%.1f %.1f\n", 0.25, 0.35) // rounding of the stored binary value
}
```

Output:

```text
3.14159|3.141590|3.14|    3.14|3.14    |3.141590e+00|3.14159
1e+21 1e+20 1.23456789e+08
0.2 0.3
```

The last line shows that `0.35` is stored as `0.34999999999999997...`, so it rounds down. Formatting rounds the binary value, not the decimal you typed.

### 2.7 Money and exact decimals

Never store money in floats. Options:

- Store the smallest unit as an integer: `priceCents int64 = 1999`.
- Use a decimal library (for example `github.com/shopspring/decimal`) or `math/big.Rat` for exact fractions.

```go
package main

import (
	"fmt"
	"math/big"
)

func main() {
	priceCents := int64(1999)
	qty := int64(3)
	total := priceCents * qty
	fmt.Printf("$%d.%02d\n", total/100, total%100)

	r := new(big.Rat).Add(big.NewRat(1, 10), big.NewRat(2, 10)) // 1/10 + 2/10 exactly
	fmt.Println(r, r.Cmp(big.NewRat(3, 10)) == 0)
}
```

Output:

```text
$59.97
3/10 true
```

### 2.8 Complex numbers

| Type | Made of | Literal |
| --- | --- | --- |
| `complex64` | two `float32` | |
| `complex128` (default) | two `float64` | `2i`, `1 + 2i`, `1.5i` |

```go
package main

import (
	"fmt"
	"math/cmplx"
)

func main() {
	a := 3 + 4i
	b := complex(1, -2) // build from two floats
	fmt.Println(a, b, a+b, a*b)
	fmt.Println(real(a), imag(a))
	fmt.Println(cmplx.Abs(a)) // magnitude: 5
	fmt.Println(cmplx.Sqrt(-1))
	fmt.Printf("%T %.2f\n", a, a)

	var c64 complex64 = 1 + 1i
	fmt.Println(c64 == 1+1i)
}
```

Output:

```text
(3+4i) (1-2i) (4+2i) (11-2i)
3 4
5
(0+1i)
complex128 (3.00+4.00i)
true
```

Complex numbers can be compared with `==` and `!=` but **not** ordered (`<` is an error). The `math/cmplx` package has `Abs`, `Phase`, `Exp`, `Log`, `Sqrt`, `Pow` and more.

---

## 3. Booleans

`bool` has two values, `true` and `false`. Its zero value is `false`.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var ready bool // false
	age := 20
	adult := age >= 18 // comparisons produce bool
	fmt.Println(ready, adult)

	fmt.Println(true && false, true || false, !true)
	fmt.Printf("%t %v\n", adult, adult)

	// "XOR" for bools: use !=
	a, b := true, false
	fmt.Println(a != b)

	// bool <-> string
	fmt.Println(strconv.FormatBool(true))
	for _, s := range []string{"true", "T", "1", "FALSE", "yes"} {
		v, err := strconv.ParseBool(s)
		fmt.Println(s, "->", v, err)
	}
}
```

Output:

```text
false true
false true false
true true
true
true
true -> true <nil>
T -> true <nil>
1 -> true <nil>
FALSE -> false <nil>
yes -> false strconv.ParseBool: parsing "yes": invalid syntax
```

Things that are different from other languages:

| In other languages | In Go |
| --- | --- |
| `if (count)` uses "truthiness" | **No truthiness.** `if count` is an error: `non-boolean condition in if statement`. Write `if count != 0`. |
| `bool(1)`, `int(true)` | **No conversion** between `bool` and numbers. Write it out: `n := 0; if b { n = 1 }` |
| `a ^ b` on booleans | `^` is for integers only. Use `a != b`. |
| `x = cond ? a : b` | No ternary operator. Use `if`/`else`. |
| `if (x = f())` assigns in a condition | Not allowed. Use `if x := f(); x > 0 { ... }` |

`strconv.ParseBool` accepts exactly: `1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False`. Anything else (`yes`, `on`, `" true"`) is an error.

**Short-circuit evaluation.** `&&` stops at the first `false`, `||` stops at the first `true`. The right side may not run at all, which you can use as a guard:

```go
package main

import "fmt"

func check(name string, v bool) bool {
	fmt.Println("checking", name)
	return v
}

func main() {
	if check("a", false) && check("b", true) {
	}
	fmt.Println("---")
	if check("c", true) || check("d", true) {
	}

	var p *int
	if p != nil && *p > 0 { // safe: *p is never evaluated when p is nil
		fmt.Println("positive")
	}
}
```

Output:

```text
checking a
---
checking c
```

Booleans are comparable (`==`, `!=`), so they can be map keys. They are not ordered (`true < false` is an error). Name boolean variables and functions so they read as a question: `isValid`, `hasNext`, `canRetry`, `Exists()`.

---

## 4. Operators and precedence

### 4.1 Arithmetic operators

| Operator | Meaning | Works on |
| --- | --- | --- |
| `+` | sum | integers, floats, complex, **strings** (concatenation) |
| `-` | difference | integers, floats, complex |
| `*` | product | integers, floats, complex |
| `/` | quotient | integers (truncates), floats, complex |
| `%` | remainder | **integers only** |
| unary `+x`, `-x` | identity, negation | numbers |

**Both operands must have the same type.** `int + int64`, `int + float64` and `int32 + rune`... (the last one is fine, because `rune` *is* `int32`) need explicit conversion. Untyped constants adapt automatically: `x + 1` is fine for any numeric `x`.

```go
package main

import "fmt"

func main() {
	a, b := 17, 5
	fmt.Println(a+b, a-b, a*b, a/b, a%b)

	x, y := 17.0, 5.0
	fmt.Println(x / y)

	fmt.Println("go" + "pher")

	var i int = 3
	var f float64 = 1.5
	// fmt.Println(i * f) // error: invalid operation: i * f (mismatched types int and float64)
	fmt.Println(float64(i) * f)
}
```

Output:

```text
22 12 85 3 2
3.4
gopher
4.5
```

### 4.2 Comparison operators

`==  !=  <  <=  >  >=` all return an untyped `bool`.

| Type | `==` `!=` | `<` `>` ... |
| --- | --- | --- |
| integers, floats, strings | yes | yes (strings compare byte by byte) |
| bool, complex | yes | **no** |
| pointers, channels, interfaces | yes | no |
| arrays, structs | yes, if all elements / fields are comparable | no |
| slices, maps, functions | **only with `nil`** | no |

```go
package main

import "fmt"

func main() {
	fmt.Println(3 < 5, "apple" < "banana", "Zebra" < "apple") // upper case sorts first (bytes)
	fmt.Println([2]int{1, 2} == [2]int{1, 2})

	type P struct{ X, Y int }
	fmt.Println(P{1, 2} == P{1, 2})

	var s []int
	fmt.Println(s == nil)
	// fmt.Println(s == []int{}) // error: invalid operation: s == []int{} (slice can only be compared to nil)
}
```

Output:

```text
true true true
true
true
true
```

To compare slices use `slices.Equal`, and for maps `maps.Equal` *(Go 1.21+)*.

### 4.3 Logical operators

| Operator | Meaning |
| --- | --- |
| `&&` | AND, short-circuit |
| `\|\|` | OR, short-circuit |
| `!` | NOT |

Operands must be `bool`. See [section 3](#3-booleans) for short-circuit examples.

### 4.4 Bitwise operators and shifts

Only on **integers**:

| Operator | Name | Example (`a = 0b1100`, `b = 0b1010`) | Result |
| --- | --- | --- | --- |
| `&` | AND | `a & b` | `0b1000` |
| `\|` | OR | `a \| b` | `0b1110` |
| `^` | XOR (binary) | `a ^ b` | `0b0110` |
| `&^` | AND NOT (bit clear) | `a &^ b` | `0b0100` (bits of `a` not in `b`) |
| `^x` | NOT (unary) | `^a` | all bits flipped |
| `<<` | left shift | `1 << 3` | `8` |
| `>>` | right shift | `16 >> 2` | `4` |

```go
package main

import "fmt"

func main() {
	a, b := 0b1100, 0b1010
	fmt.Printf("%04b %04b %04b %04b\n", a&b, a|b, a^b, a&^b)

	var u uint8 = 0b0000_1111
	fmt.Printf("%08b\n", ^u) // unary ^ flips all 8 bits

	fmt.Println(^0, ^5) // for signed ints, ^x == -x-1

	fmt.Println(1<<10, 1024>>3)

	n := -16
	fmt.Println(n >> 2) // signed right shift keeps the sign (arithmetic shift)

	var x uint8 = 200
	fmt.Println(x << 1) // bits shifted out are lost: 400 & 0xFF = 144

	s := 70
	fmt.Println(1<<s == 0) // non-constant 1 is int; shifting past 64 bits gives 0

	isEven := func(v int) bool { return v&1 == 0 }
	fmt.Println(isEven(10), isEven(7))
}
```

Output:

```text
1000 1110 0110 0100
11110000
-1 -6
1024 128
-4
144
true
true false
```

Shift rules and edge cases:

- The right operand (shift count) must be an integer. It may be signed *(Go 1.13+)*, but a **negative count panics** at run time: `runtime error: negative shift amount`.
- Shifting by the type's width or more gives `0` (or `-1` for right shifts of negative signed values). No panic, no "mod width" like in C or Java.
- `x << n` is `x * 2^n` and `x >> n` is `x / 2^n` rounded **toward negative infinity** for signed values (`-5 >> 1 == -3`, while `-5 / 2 == -2`).
- **Untyped constant shift gotcha.** In a non-constant shift such as `1 << s`, the constant `1` takes the type it *would* have without the shift. So `var f float64 = 1 << s` is a compile error (`invalid operation: shifted operand 1 (type float64) must be integer`), and `fmt.Println(1 << s)` uses `int`.

### 4.5 Assignment operators, ++ and --

Every binary arithmetic and bitwise operator has an assignment form:

```text
+=  -=  *=  /=  %=  &=  |=  ^=  <<=  >>=  &^=
```

`x op= y` is the same as `x = x op y`, except `x` is evaluated only once (matters for `a[f()] += 1`).

`++` and `--` exist, but in Go they are **statements**, not expressions:

```go
i++          // ok
i--          // ok
j := i++     // error: syntax error: unexpected ++ at end of statement
++i          // error: there is no prefix form
a[i++] = 1   // error
if i++ > 3 { // error
```

This removes a whole family of C bugs (`a[i] = i++`).

### 4.6 Precedence table

Go has only **five** precedence levels for binary operators. Higher binds tighter:

| Level | Operators | Think of it as |
| --- | --- | --- |
| 5 | `*`  `/`  `%`  `<<`  `>>`  `&`  `&^` | multiplication-like |
| 4 | `+`  `-`  `\|`  `^` | addition-like |
| 3 | `==`  `!=`  `<`  `<=`  `>`  `>=` | comparison |
| 2 | `&&` | and |
| 1 | `\|\|` | or |

- Operators on the same level are **left-associative**: `a - b - c` is `(a - b) - c`.
- **Unary** operators (`+ - ! ^ * & <-`) bind tightest of all.
- `++`, `--` and assignment are statements, so they are not in the table.

Differences from C, Java and JavaScript that change results:

```go
package main

import "fmt"

func main() {
	// Shifts bind like * in Go (in C they are below +):
	fmt.Println(1<<2 + 1) // (1<<2)+1 = 5   (C would give 1<<3 = 8)

	// & binds like *, so comparisons with masks work without parentheses:
	x := 6
	fmt.Println(x&1 == 0) // (x&1) == 0 -> true   (in C this is x & (1==0))

	// | binds like +:
	fmt.Println(1 | 2*4) // 1 | 8 = 9

	fmt.Println(2+3*4, (2+3)*4, 10-4-3, 100/10/5)

	a, b, c := true, false, true
	fmt.Println(a || b && !c) // && first: a || (b && !c)
}
```

Output:

```text
5
true
9
14 20 3 2
true
```

When in doubt, add parentheses. `gofmt` shows precedence by removing spaces around tighter operators: `a*b + c`.

### 4.7 Order of evaluation

- Operands, function calls, method calls and channel operations in an expression are evaluated **left to right**.
- But the order between a function call and a plain variable read in the same expression is **not specified**. Avoid writing code that depends on it, such as `a[i] + f()` where `f` changes `i`.

```go
package main

import "fmt"

func next(label string, v int) int {
	fmt.Println("eval", label)
	return v
}

func main() {
	fmt.Println(next("a", 1) + next("b", 2)*next("c", 3))
}
```

Output:

```text
eval a
eval b
eval c
7
```

Calls happen left to right even though `*` is applied before `+`.

### 4.8 Things Go does not have

| Missing | Use instead |
| --- | --- |
| Ternary `c ? a : b` | `if`/`else`, or a small helper function |
| `**` power operator | `math.Pow` (floats) or a loop / `big.Int.Exp` |
| `===`, implicit coercion | types must match; there is nothing to coerce |
| Operator overloading | methods (`a.Add(b)`) |
| `>>>` unsigned shift | convert to an unsigned type, then `>>` |
| Prefix `++i`, `i++` as expression | `i++` as its own statement |
| Logical XOR | `a != b` |
| Integer overflow checks | manual checks or `math/bits` (section 1.7) |

---

## 5. Type conversion

### 5.1 Conversions are always explicit

Go has **no implicit numeric conversion**, not even from a smaller to a bigger type. You convert with `T(x)`:

```go
package main

import "fmt"

func main() {
	var small int32 = 10
	var big int64 = int64(small) // even widening needs a conversion
	var f float64 = float64(big) / 3
	var back int = int(f)
	fmt.Println(small, big, f, back)
}
```

Output:

```text
10 10 3.3333333333333335 3
```

A **conversion** `T(x)` changes a value's type at compile time (sometimes with work at run time, such as copying a string's bytes). It is different from a **type assertion** `x.(T)`, which pulls a concrete value out of an interface (covered in [13.interfaces](../13.interfaces/README.md)).

### 5.2 Integer to integer

Converting between integer types **never fails**. It keeps the low bits:

- **Wider to narrower**: high bits are dropped (truncation).
- **Signed to unsigned and back**: same bits, reinterpreted.
- **Narrower to wider**: signed values are sign-extended, unsigned values are zero-extended.

```go
package main

import "fmt"

func main() {
	big := 300
	fmt.Println(uint8(big)) // 300 mod 256 = 44

	neg := -1
	fmt.Println(uint8(neg), uint32(neg), uint64(neg)) // all bits set

	var b byte = 200
	fmt.Println(int8(b)) // 200 as a signed byte is -56

	var i8 int8 = -56
	fmt.Println(int64(i8), uint16(uint8(i8))) // sign-extend vs zero-extend

	x := 70000
	fmt.Println(int16(x)) // 70000 - 65536 = 4464
}
```

Output:

```text
44
255 4294967295 18446744073709551615
-56
-56 200
4464
```

Check the range yourself before narrowing:

```go
if n < math.MinInt32 || n > math.MaxInt32 {
	return fmt.Errorf("value %d does not fit in int32", n)
}
v := int32(n)
```

### 5.3 Float to integer and back

- **Float to integer** truncates **toward zero** (drops the fraction). Round first if you want rounding: `int(math.Round(f))`.
- If the float value (after truncation) **does not fit** in the integer type, or is NaN or Inf, the result is **implementation-dependent** (no panic). Never rely on it; check the range first.
- **Integer to float** rounds to the nearest representable float. Big `int64` values lose precision in `float64` (only 53 bits of mantissa).

```go
package main

import "fmt"

func main() {
	fmt.Println(int(3.99), int(-3.99)) // compile error! constants must convert exactly
}
```

```text
./main.go:6:18: cannot convert 3.99 (untyped float constant) to type int
./main.go:6:29: cannot convert -3.99 (untyped float constant) to type int
```

With variables it works and truncates:

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	f, g := 3.99, -3.99
	fmt.Println(int(f), int(g))                         // toward zero
	fmt.Println(int(math.Round(f)), int(math.Round(g))) // nearest
	fmt.Println(int(math.Floor(g)))                     // toward -Inf

	// Wrong rounding trick for negatives:
	fmt.Println(int(g + 0.5)) // -3, but nearest is -4

	// int64 -> float64 loses precision above 2^53:
	n := int64(1<<53 + 1)
	fmt.Println(n, int64(float64(n)))

	// Safe conversion with a range check:
	big := 1e20
	if big > math.MaxInt64 || big < math.MinInt64 || math.IsNaN(big) {
		fmt.Println("does not fit in int64")
	}
}
```

Output:

```text
3 -3
4 -4
-4
-3
9007199254740993 9007199254740992
does not fit in int64
```

### 5.4 Numbers and strings

**`string(n)` does not give you the digits.** Converting an integer to `string` treats it as a Unicode **code point**:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := 65
	fmt.Println(string(rune(n))) // "A" : code point 65
	fmt.Println(strconv.Itoa(n)) // "65": the digits
	fmt.Println(fmt.Sprint(n))   // "65": also works, slower

	v, err := strconv.Atoi("123")
	fmt.Println(v+1, err)

	_, err = strconv.Atoi("12a")
	fmt.Println(err)

	f, _ := strconv.ParseFloat("2.5", 64)
	fmt.Println(f * 2)
}
```

Output:

```text
A
65
65
124 <nil>
strconv.Atoi: parsing "12a": invalid syntax
5
```

Writing `string(n)` with an `int` variable compiles but `go vet` flags it: `conversion from int to string yields a string of one rune, not a string of digits`. Use `string(rune(n))` if you really mean a character, `strconv.Itoa(n)` if you mean digits.

The full story of strings, `[]byte`, `[]rune` and `strconv` is in [04.strings-runes-bytes](../04.strings-runes-bytes/README.md).

### 5.5 Named types and conversion

A **named (defined) type** is a new, distinct type, even if its underlying type is the same. You can convert between types that share an underlying type, but never assign without converting:

```go
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func CToF(c Celsius) Fahrenheit { return Fahrenheit(c*9/5 + 32) }

func main() {
	var c Celsius = 100
	f := CToF(c)
	fmt.Println(c, f)

	// var wrong Fahrenheit = c   // error: cannot use c (variable of float64 type Celsius) as Fahrenheit value in variable declaration
	same := Fahrenheit(c) // allowed (same underlying type), but meaningless: no formula applied!
	fmt.Println(same)

	raw := float64(c) // back to the underlying type
	fmt.Println(raw + 0.5)

	c += 1.5 // untyped constants adapt to Celsius
	fmt.Println(c)
}
```

Output:

```text
100 212
100
100.5
101.5
```

That is why `time.Duration` exists: `time.Sleep(5)` sleeps 5 **nanoseconds**, and you write `5 * time.Second` so the unit is clear.

A **type alias** (`type MyInt = int`) is different: it is just another name for the same type, and needs no conversion. `byte` and `rune` are aliases.

### 5.6 Constants and conversion

- Untyped constants convert **implicitly** when the value fits: `var f float32 = 1`, `var b byte = 'A'`, `d := 2 * time.Hour`.
- Converting a constant must be **exact** and **in range**, otherwise it is a compile error: `uint8(256)`, `int(2.5)`, `uint(-1)` all fail.
- With a **variable** the same conversions compile and wrap or truncate at run time.

```go
package main

import "fmt"

func main() {
	// const bad = uint8(256) // error: constant 256 overflows uint8
	v := 256
	fmt.Println(uint8(v)) // variable: wraps to 0

	m := -1
	fmt.Println(uint(m)) // variable: all bits set
}
```

Output:

```text
0
18446744073709551615
```

### 5.7 Conversion quick reference

| From → To | How | Notes |
| --- | --- | --- |
| int ↔ int64, int32, uint8 ... | `int64(x)` | wraps or truncates high bits, never fails |
| int ↔ float64 | `float64(i)`, `int(f)` | `int(f)` truncates toward zero; out of range is undefined |
| float64 ↔ float32 | `float32(f)` | rounds; too big becomes ±Inf |
| number → string (digits) | `strconv.Itoa`, `strconv.FormatInt`, `strconv.FormatFloat`, `fmt.Sprint` | |
| string (digits) → number | `strconv.Atoi`, `ParseInt`, `ParseFloat` | returns an error |
| rune / int → string (character) | `string(r)`, `string(rune(i))` | invalid code points become `"�"` |
| string ↔ `[]byte` | `[]byte(s)`, `string(b)` | copies the data |
| string ↔ `[]rune` | `[]rune(s)`, `string(rs)` | decodes / encodes UTF-8 |
| bool ↔ number | not possible | write an `if` |
| bool ↔ string | `strconv.FormatBool`, `strconv.ParseBool` | |
| named type ↔ underlying | `Celsius(f)`, `float64(c)` | same underlying type only |
| slice → array *(Go 1.20+)* | `[4]int(s)` | panics if `len(s) < 4` |
| slice → array pointer *(Go 1.17+)* | `(*[4]int)(s)` | shares memory; panics if too short |
| interface → concrete | `v.(T)` | that is a type assertion, not a conversion |

```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	a := [4]int(s) // copies the first 4 elements (Go 1.20+)
	p := (*[2]int)(s)
	p[0] = 99 // shares memory with s
	fmt.Println(a, s)

	defer func() { fmt.Println("recovered:", recover()) }()
	_ = [8]int(s) // too short
}
```

Output:

```text
[1 2 3 4] [99 2 3 4 5]
recovered: runtime error: cannot convert slice with length 5 to array or pointer to array with length 8
```

---

## 6. Common mistakes

| Mistake | What happens | Fix |
| --- | --- | --- |
| Expecting overflow to panic | Silent wrap-around | Check ranges, use `math/bits` or `math/big` |
| `uint` for "never negative" counts | `0 - 1` becomes 18446744073709551615 | Use `int` |
| `7 / 2` expecting 3.5 | Integer division gives 3 | Convert first: `float64(a) / float64(b)` |
| `-7 % 3` expecting 2 | Remainder sign follows dividend: -1 | `((a % n) + n) % n` |
| `0377` expecting 377 | Leading zero is octal: 255 | Write `377` or `0o377` deliberately |
| Comparing floats with `==` | Fails on rounding errors | Compare with a tolerance |
| Money in `float64` | Cents drift | Integer cents or a decimal type |
| `int(f + 0.5)` to round | Wrong for negative numbers | `math.Round(f)` |
| `int(hugeFloat)` | Implementation-dependent garbage | Range-check first |
| `string(65)` expecting "65" | Gives "A" | `strconv.Itoa(65)` |
| `if n { }` with an int | `non-boolean condition` | `if n != 0` |
| `x := i++` | Syntax error | `i++` on its own line |
| `1 << 2 + 1` read the C way | Go gives 5, C gives 8 | Remember Go's 5 levels; use parentheses |
| `time.Sleep(2)` | Sleeps 2 nanoseconds | `time.Sleep(2 * time.Second)` |
| Mixing `int` and `int64` | `mismatched types` | Convert one side explicitly |

---

## 7. Summary

- Integers: `int8`...`int64`, `uint8`...`uint64`, `int`/`uint` (64-bit on 64-bit platforms), `byte` = `uint8`, `rune` = `int32`. Use `int` by default.
- Literals: decimal, `0x` hex, `0o` octal, `0b` binary, `_` separators. A leading `0` alone means octal.
- Run-time integer overflow **wraps** silently; constant overflow is a **compile error**.
- Integer `/` truncates toward zero; `%` takes the sign of the dividend; division by a zero variable panics.
- Floats are IEEE 754. Use `float64`. Do not compare with `==`; never use them for money. Float division by zero gives `±Inf` or `NaN`, and `NaN != NaN`.
- `math` has `Floor`, `Ceil`, `Trunc`, `Round`, `RoundToEven`, `Mod`. `min`/`max` are builtins since Go 1.21.
- Complex numbers: `complex128` by default, `complex`, `real`, `imag`, `math/cmplx`.
- `bool` has no truthiness and no conversion to or from numbers. `&&` and `||` short-circuit.
- Five precedence levels: `* / % << >> & &^`, then `+ - | ^`, then comparisons, then `&&`, then `||`. `++`/`--` are statements.
- All conversions are explicit `T(x)`. Integer conversions keep low bits; float to int truncates; `string(int)` gives a character, not digits.

---

## 8. Practice

1. Print the min and max of every integer type using the `math` constants. Which ones need a conversion to print?
2. Predict, then check: `int8(127) + 1` with a variable, `uint16(0) - 1` with a variable, `-9 / 4`, `-9 % 4`, `9 >> 1`, `-9 >> 1`.
3. Write `safeMul(a, b int64) (int64, bool)` that reports overflow.
4. Write `almostEqual(a, b float64) bool` and test it with `0.1+0.2` vs `0.3`, `1e20+1` vs `1e20`, and `NaN` vs `NaN`.
5. Without running it, compute `1 + 2*3<<1 - 4&5 | 6`. Then add parentheses that show how Go groups it and run it.
6. Write a function that converts a `float64` to `int` safely: round to nearest, and return an error for NaN, ±Inf and values out of range.
7. Define `type Meters float64` and `type Feet float64` with conversion functions. Show that the compiler stops you from adding meters to feet.
8. Explain why `string(rune(9731))` prints a snowman and `strconv.Itoa(9731)` prints `9731`.
9. Use bit flags and `&^` to turn off one permission in a `uint8` permission set. Print it with `%08b` before and after.

## Further reading

- [Go spec: Numeric types](https://go.dev/ref/spec#Numeric_types)
- [Go spec: Integer overflow](https://go.dev/ref/spec#Integer_overflow)
- [package math/bits](https://pkg.go.dev/math/bits)
- [package math](https://pkg.go.dev/math)
- [What Every Computer Scientist Should Know About Floating-Point](https://docs.oracle.com/cd/E19957-01/806-3568/ncg_goldberg.html)
- [Go spec: Boolean types](https://go.dev/ref/spec#Boolean_types)
- [Go spec: Logical operators](https://go.dev/ref/spec#Logical_operators)
- [Go spec: Operators](https://go.dev/ref/spec#Operators)
- [Go spec: Order of evaluation](https://go.dev/ref/spec#Order_of_evaluation)
- [Go spec: Conversions](https://go.dev/ref/spec#Conversions)
- [package strconv](https://pkg.go.dev/strconv)

---

[← 02.variables-and-constants](../02.variables-and-constants/README.md) | [↑ 01.basics](../README.md) | [04.strings-runes-bytes →](../04.strings-runes-bytes/README.md)
