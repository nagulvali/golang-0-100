# Advanced errors

> **Level:** Intermediate · **Lessons:** 5 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. Features that need a newer Go than 1.18 are marked with the version that added them. This topic builds on [01.basics/14.errors](../../01.basics/14.errors/README.md): errors as values, sentinel errors, custom error types, wrapping with `%w`, `errors.Is` and `errors.As`.

## Goal

errors.AsType, errors.Join, panics vs errors and error handling patterns.

## Contents

- [Quick reference](#quick-reference)
- [1. errors.AsType](#1-errorsastype) (Go 1.26+)
  - [1.1 Recap: `errors.As`](#11-recap-errorsas)
  - [1.2 `errors.AsType`](#12-errorsastype)
  - [1.3 Your own error types: value vs pointer receivers](#13-your-own-error-types-value-vs-pointer-receivers)
  - [1.4 Asking for an interface type](#14-asking-for-an-interface-type)
  - [1.5 Joined errors and the search order](#15-joined-errors-and-the-search-order)
  - [1.6 Custom matching with an `As` method](#16-custom-matching-with-an-as-method)
  - [1.7 Edge cases: `As` vs `AsType`](#17-edge-cases-as-vs-astype)
  - [1.8 Migrating](#18-migrating)
  - [1.9 Common mistakes](#19-common-mistakes)
  - [1.10 Practice](#110-practice)
- [2. errors.Join](#2-errorsjoin) (Go 1.20+)
  - [2.1 Why](#21-why)
  - [2.2 Basic use](#22-basic-use)
  - [2.3 How it works: `Unwrap() []error`](#23-how-it-works-unwrap-error)
  - [2.4 `fmt.Errorf` with several `%w`](#24-fmterrorf-with-several-w)
  - [2.5 Walking the whole tree](#25-walking-the-whole-tree)
  - [2.6 Accumulating in a loop](#26-accumulating-in-a-loop)
  - [2.7 Edge cases](#27-edge-cases)
  - [2.8 Practice](#28-practice)
- [3. Panic vs error](#3-panic-vs-error)
  - [3.1 Two failure mechanisms](#31-two-failure-mechanisms)
  - [3.2 When a panic is right](#32-when-a-panic-is-right)
  - [3.3 What happens during a panic](#33-what-happens-during-a-panic)
  - [3.4 `recover`](#34-recover)
  - [3.5 What is inside a recovered value](#35-what-is-inside-a-recovered-value)
  - [3.6 Re-panicking](#36-re-panicking)
  - [3.7 Panics and goroutines](#37-panics-and-goroutines)
  - [3.8 Things that cannot be recovered](#38-things-that-cannot-be-recovered)
  - [3.9 Panics as API: when a library may panic](#39-panics-as-api-when-a-library-may-panic)
  - [3.10 Common mistakes](#310-common-mistakes)
  - [3.11 Practice](#311-practice)
- [4. Error handling patterns](#4-error-handling-patterns)
  - [4.1 Add context, once per layer](#41-add-context-once-per-layer)
  - [4.2 `%w` or `%v`?](#42-w-or-v)
  - [4.3 Three ways to let callers inspect errors](#43-three-ways-to-let-callers-inspect-errors)
  - [4.4 Handle an error once](#44-handle-an-error-once)
  - [4.5 Structured error types like `os.PathError`](#45-structured-error-types-like-ospatherror)
  - [4.6 Annotate every error from a function with `defer`](#46-annotate-every-error-from-a-function-with-defer)
  - [4.7 Do not lose the error from `Close`](#47-do-not-lose-the-error-from-close)
  - [4.8 The sticky error pattern (`errWriter`)](#48-the-sticky-error-pattern-errwriter)
  - [4.9 Retrying temporary failures](#49-retrying-temporary-failures)
  - [4.10 The typed nil trap](#410-the-typed-nil-trap)
  - [4.11 Other rules of thumb](#411-other-rules-of-thumb)
  - [4.12 Practice](#412-practice)
- [5. Errors across boundaries](#5-errors-across-boundaries)
  - [5.1 Package boundary: errors are API](#51-package-boundary-errors-are-api)
  - [5.2 Layer boundary: translate at the edges](#52-layer-boundary-translate-at-the-edges)
  - [5.3 Goroutine boundary](#53-goroutine-boundary)
  - [5.4 Context boundary: cancellation and its cause](#54-context-boundary-cancellation-and-its-cause)
  - [5.5 Process boundary: exit codes](#55-process-boundary-exit-codes)
  - [5.6 Network boundary: errors do not travel as types](#56-network-boundary-errors-do-not-travel-as-types)
  - [5.7 Checklist for each boundary](#57-checklist-for-each-boundary)
  - [5.8 Practice](#58-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write |
| --- | --- |
| Find an error of a type in the chain (Go 1.26+) | `if e, ok := errors.AsType[*MyErr](err); ok { ... }` |
| Same, before Go 1.26 | `var e *MyErr; if errors.As(err, &e) { ... }` |
| Check for a sentinel anywhere in the chain | `errors.Is(err, ErrNotFound)` |
| Combine several errors (Go 1.20+) | `errors.Join(err1, err2)` (nil if all are nil) |
| Wrap several errors in one message (Go 1.20+) | `fmt.Errorf("a: %w, b: %w", e1, e2)` |
| Add context and keep the cause | `fmt.Errorf("load config: %w", err)` |
| Add context and **hide** the cause | `fmt.Errorf("load config: %v", err)` |
| Turn a panic into an error | `defer func() { if r := recover(); r != nil { err = fmt.Errorf("...: %v", r) } }()` |
| Keep the error from a deferred `Close` | named result + `err = errors.Join(err, f.Close())` |
| Get the cause of a cancelled context (Go 1.20+) | `context.Cause(ctx)` |

---

## 1. errors.AsType

> **Requires Go 1.26+.**

### 1.1 Recap: `errors.As`

`errors.As` searches an error's chain for the first error that can be assigned to a target **variable**, and stores it there:

```go
var pathErr *fs.PathError
if errors.As(err, &pathErr) {
	fmt.Println("failed path:", pathErr.Path)
}
```

It works, but it has rough edges:

- You must declare a variable **before** the `if`, so it leaks into the outer scope.
- The target is `any`, so mistakes are found only at **run time**: passing `pathErr` instead of `&pathErr` panics.
- It uses reflection internally, which is slower.

### 1.2 `errors.AsType`

Go 1.26 added a generic version:

```go
func AsType[E error](err error) (E, bool)
```

It returns the matching error **and** a boolean, so it fits in an `if` statement, keeps the variable scoped to the `if`, and the compiler checks the type.

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("/does/not/exist.txt")

	// Go 1.26+
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("op:  ", pe.Op)
		fmt.Println("path:", pe.Path)
		fmt.Println("err: ", pe.Err)
	}

	// Equivalent older code:
	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println("errors.As found it too:", pe.Path)
	}
}
```

Output:

```text
op:   open
path: /does/not/exist.txt
err:  no such file or directory
errors.As found it too: /does/not/exist.txt
```

### 1.3 Your own error types: value vs pointer receivers

The type argument must match **exactly** how the error was created. If your type's `Error` method has a **pointer** receiver, errors are `*MyErr` values, so ask for `*MyErr`. If it has a **value** receiver and you return `MyErr{}` values, ask for `MyErr`.

```go
package main

import (
	"errors"
	"fmt"
)

type ValidationError struct{ Field string } // pointer receiver below

func (e *ValidationError) Error() string { return "invalid " + e.Field }

type CodeError struct{ Code int } // value receiver below

func (e CodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

func main() {
	err1 := fmt.Errorf("save user: %w", &ValidationError{"email"})
	err2 := fmt.Errorf("call api: %w", CodeError{503})

	if v, ok := errors.AsType[*ValidationError](err1); ok {
		fmt.Println("validation:", v.Field)
	}
	if c, ok := errors.AsType[CodeError](err2); ok {
		fmt.Println("code:", c.Code)
	}

	// Wrong pointer-ness: not found (no panic, just false).
	_, ok := errors.AsType[*CodeError](err2)
	fmt.Println("*CodeError found:", ok)
}
```

Output:

```text
validation: email
code: 503
*CodeError found: false
```

`*ValidationError` alone would not even compile as `errors.AsType[ValidationError]`, because `ValidationError` (without `*`) has no `Error` method and so does not satisfy the `E error` constraint. This is the compile-time check that `errors.As` does not give you.

### 1.4 Asking for an interface type

`E` may be an **interface** type. This lets you check for a **behaviour** instead of a concrete type:

```go
package main

import (
	"errors"
	"fmt"
)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

// Any error that can say whether it is a timeout.
type timeouter interface {
	error
	Timeout() bool
}

func main() {
	err := fmt.Errorf("fetch page: %w", timeoutErr{})

	if t, ok := errors.AsType[timeouter](err); ok && t.Timeout() {
		fmt.Println("retry later:", t)
	}
}
```

Output:

```text
retry later: i/o timeout
```

The constraint is `E error`, so an interface used as `E` must include `error` (here by embedding it).

### 1.5 Joined errors and the search order

`AsType` walks the error **tree**: the error itself, then whatever `Unwrap() error` or `Unwrap() []error` returns, depth-first, left to right. It returns the **first** match:

```go
package main

import (
	"errors"
	"fmt"
)

type FieldError struct{ Field string }

func (e *FieldError) Error() string { return "bad " + e.Field }

func main() {
	err := errors.Join(
		errors.New("unrelated"),
		fmt.Errorf("step 2: %w", &FieldError{"name"}),
		&FieldError{"age"},
	)
	fe, ok := errors.AsType[*FieldError](err)
	fmt.Println(fe.Field, ok) // first match in depth-first order
}
```

Output:

```text
name true
```

To collect **all** matches, walk the tree yourself (see 2.5).

### 1.6 Custom matching with an `As` method

If an error has a method `As(any) bool`, both `errors.As` and `errors.AsType` call it. The method receives a **pointer to the target** (`*E`) and may fill it in. This lets one error type pretend to be another:

```go
package main

import (
	"errors"
	"fmt"
	"net/http"
)

type StatusError struct{ Code int }

func (e *StatusError) Error() string { return http.StatusText(e.Code) }

// legacyErr is an older error type that should also be visible as *StatusError.
type legacyErr struct{ status int }

func (e legacyErr) Error() string { return fmt.Sprintf("legacy status %d", e.status) }

func (e legacyErr) As(target any) bool {
	if t, ok := target.(**StatusError); ok {
		*t = &StatusError{Code: e.status}
		return true
	}
	return false
}

func main() {
	err := fmt.Errorf("handler: %w", legacyErr{404})
	if se, ok := errors.AsType[*StatusError](err); ok {
		fmt.Println("status:", se.Code, se)
	}
}
```

Output:

```text
status: 404 Not Found
```

### 1.7 Edge cases: `As` vs `AsType`

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
)

func main() {
	// nil error: both simply report "not found".
	pe, ok := errors.AsType[*fs.PathError](nil)
	fmt.Println(pe, ok)

	// errors.As with a bad target panics at RUN time.
	defer func() { fmt.Println("panic:", recover()) }()
	var target *fs.PathError
	errors.As(errors.New("x"), target) // forgot the &
}
```

Output:

```text
<nil> false
panic: errors: target must be a non-nil pointer
```

| | `errors.As(err, &target)` | `errors.AsType[E](err)` |
| --- | --- | --- |
| Go version | 1.13+ | **1.26+** |
| Target type checked | At run time (panics on mistakes) | At compile time |
| Variable scope | Declared before, outlives the `if` | Lives only in the `if` |
| Uses reflection | Yes | No (faster, fewer allocations) |
| Supports `As(any) bool` methods | Yes | Yes |
| Supports interface targets | Yes (`&iface`) | Yes (`AsType[iface]`) |
| Result when not found | `false`, target unchanged | zero value of `E`, `false` |

### 1.8 Migrating

Since Go 1.26, `go fix` runs the *modernize* analyzers, including `errorsastype`, which rewrites simple `errors.As` calls to `errors.AsType` for you (your editor's `gopls` offers the same fix). Change by hand when the target variable is used after the `if`; then the old form may still be the clearest.

### 1.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `errors.AsType[MyErr]` when errors are created as `&MyErr{}` | Use `*MyErr` |
| Using `AsType` with a `go.mod` older than `go 1.26` | Update `go.mod`, or keep `errors.As` |
| Comparing `err.Error()` strings to find the kind | Use `errors.Is` / `AsType` |
| Expecting `AsType` to return the **last** match | It returns the first match, depth-first |
| An `As` method that writes to the wrong pointer type | Check the target with a type assertion to `**YourType` first |

### 1.10 Practice

1. Rewrite three `errors.As` calls from your code (or from 01.basics/14.errors) with `errors.AsType`.
2. Write a `retryable` interface (`error` + `Retryable() bool`) and a function `ShouldRetry(err error) bool` using `AsType`.
3. Give a `NotFoundError` type an `As` method so callers asking for `*HTTPError` get `{Code: 404}`.

---

## 2. errors.Join

> **Requires Go 1.20+.**

### 2.1 Why

Some operations produce **several** errors: validating a form, closing several files, running independent tasks. Before Go 1.20 you either returned the first error only or wrote a custom multi-error type. Now the standard library has one.

### 2.2 Basic use

```go
func Join(errs ...error) error
```

- It ignores `nil` arguments.
- If **every** argument is `nil`, it returns `nil`. So you can always write `return errors.Join(a, b, c)`.
- The message is the messages of the non-nil errors, separated by **newlines**.
- `errors.Is` and `errors.As`/`AsType` look **inside** every joined error.

```go
package main

import (
	"errors"
	"fmt"
)

var (
	ErrNameEmpty = errors.New("name is empty")
	ErrAgeRange  = errors.New("age out of range")
)

type User struct {
	Name string
	Age  int
}

func (u User) Validate() error {
	var errs []error
	if u.Name == "" {
		errs = append(errs, ErrNameEmpty)
	}
	if u.Age < 0 || u.Age > 150 {
		errs = append(errs, fmt.Errorf("%w: %d", ErrAgeRange, u.Age))
	}
	return errors.Join(errs...) // nil when errs is empty
}

func main() {
	fmt.Println(User{"Ann", 30}.Validate())

	err := User{"", 200}.Validate()
	fmt.Println(err)
	fmt.Println("---")
	fmt.Println(errors.Is(err, ErrNameEmpty), errors.Is(err, ErrAgeRange))
}
```

Output:

```text
<nil>
name is empty
age out of range: 200
---
true true
```

### 2.3 How it works: `Unwrap() []error`

`errors.Join` returns a value with a method `Unwrap() []error`. Go 1.20 taught `errors.Is` and `errors.As` that an error may unwrap to a **list**, turning the chain into a **tree**:

```text
Join(A, B)
├── A
└── B ── wraps C
```

`Is` and `As` search it depth-first: `Join` itself, `A` (and its children), then `B`, then `C`.

Important edge case: **`errors.Unwrap` does not understand lists.** It only calls `Unwrap() error`, so on a joined error it returns `nil`:

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	a, b := errors.New("a"), errors.New("b")
	j := errors.Join(a, b)

	fmt.Println(errors.Unwrap(j)) // nil!

	// To get the list, assert to the interface yourself.
	if multi, ok := j.(interface{ Unwrap() []error }); ok {
		for i, e := range multi.Unwrap() {
			fmt.Println(i, e)
		}
	}
}
```

Output:

```text
<nil>
0 a
1 b
```

### 2.4 `fmt.Errorf` with several `%w`

Since Go 1.20 `fmt.Errorf` accepts more than one `%w`. The result also has `Unwrap() []error`, but keeps **your** message format instead of newlines:

```go
package main

import (
	"errors"
	"fmt"
)

var (
	ErrDisk = errors.New("disk full")
	ErrNet  = errors.New("network down")
)

func main() {
	err := fmt.Errorf("backup failed: %w; upload failed: %w", ErrDisk, ErrNet)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrDisk), errors.Is(err, ErrNet))
	fmt.Println(errors.Unwrap(err)) // also nil: there is more than one
}
```

Output:

```text
backup failed: disk full; upload failed: network down
true true
<nil>
```

| | `errors.Join(a, b)` | `fmt.Errorf("x: %w, %w", a, b)` |
| --- | --- | --- |
| Message | `a` + `"\n"` + `b` | Your format |
| Drops nil errors | Yes; returns nil if all nil | No: a nil `%w` prints `%!w(<nil>)` |
| Good for | Collecting an unknown number of errors | A fixed number, in one readable line |

### 2.5 Walking the whole tree

`Is`/`AsType` stop at the first match. To list **every** leaf error, write a small walker:

```go
package main

import (
	"errors"
	"fmt"
)

// Leaves returns every error in the tree that wraps nothing.
func Leaves(err error) []error {
	switch e := err.(type) {
	case nil:
		return nil
	case interface{ Unwrap() []error }:
		var out []error
		for _, child := range e.Unwrap() {
			out = append(out, Leaves(child)...)
		}
		return out
	case interface{ Unwrap() error }:
		if inner := e.Unwrap(); inner != nil {
			return Leaves(inner)
		}
	}
	return []error{err}
}

func main() {
	err := errors.Join(
		errors.New("a"),
		fmt.Errorf("ctx: %w", errors.Join(errors.New("b"), errors.New("c"))),
	)
	for _, leaf := range Leaves(err) {
		fmt.Println("leaf:", leaf)
	}
}
```

Output:

```text
leaf: a
leaf: b
leaf: c
```

### 2.6 Accumulating in a loop

A common shortcut is `err = errors.Join(err, newErr)` in a loop. It works and stays `nil` when nothing failed, but it builds **nested** joins. Prefer collecting into a slice and joining once:

```go
package main

import (
	"errors"
	"fmt"
)

func step(i int) error {
	if i%2 == 1 {
		return fmt.Errorf("step %d failed", i)
	}
	return nil
}

func main() {
	// Fine for a few errors:
	var err error
	for i := range 4 {
		err = errors.Join(err, step(i))
	}
	fmt.Println(err)
	fmt.Println("---")

	// Flat, and clearer:
	var errs []error
	for i := range 4 {
		if e := step(i); e != nil {
			errs = append(errs, e)
		}
	}
	fmt.Println(len(errs), "errors")
	fmt.Println(errors.Join(errs...))
}
```

Output:

```text
step 1 failed
step 3 failed
---
2 errors
step 1 failed
step 3 failed
```

### 2.7 Edge cases

| Case | Result |
| --- | --- |
| `errors.Join()` or `errors.Join(nil, nil)` | `nil` |
| `errors.Join(err)` with one error | A **new** wrapper, not `err` itself: `== err` is false, `errors.Is(j, err)` is true |
| Message of a nested join | Newlines inside newlines; can be confusing in logs. Consider formatting the leaves yourself |
| Logging on one line | `strings.ReplaceAll(err.Error(), "\n", "; ")` |
| Comparing joined errors with `==` | Never true for two separate `Join` calls; use `errors.Is` |
| The returned slice from `Unwrap() []error` | Do not modify it |

### 2.8 Practice

1. Write `CloseAll(closers ...io.Closer) error` that closes every closer and joins all errors.
2. Validate a struct with five fields and return all problems at once. Print them as a bulleted list using `Leaves`.
3. What does `errors.Is(errors.Join(nil), nil)` return? Predict, then run it.

---

## 3. Panic vs error

### 3.1 Two failure mechanisms

| | `error` value | `panic` |
| --- | --- | --- |
| What it means | "This can go wrong in normal operation" | "Something is broken: a bug, or an impossible state" |
| Who handles it | The caller, explicitly | Nobody, usually: the program crashes with a stack trace |
| Control flow | Normal return | Unwinds the stack, running `defer`s |
| Examples | File not found, bad user input, timeout, HTTP 500 from a server | Index out of range, nil map write, nil pointer, failed invariant |

**Rule:** return errors for anything a caller could reasonably expect and handle. Panic only for programmer mistakes and truly unrecoverable situations.

### 3.2 When a panic is right

- **A bug**: a condition that "cannot happen" unless the code is wrong (`default: panic("unreachable")`).
- **Setup that must succeed** at program start, where there is no sensible way to continue: `regexp.MustCompile` on a constant, `template.Must`.
- **API misuse** that is clearly the caller's bug, like `slices.Chunk(s, 0)` or a negative `make` length.

```go
package main

import (
	"fmt"
	"regexp"
)

// Must-style helpers are fine for values known at compile time.
var semver = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

type Color int

const (
	Red Color = iota
	Green
)

func (c Color) String() string {
	switch c {
	case Red:
		return "red"
	case Green:
		return "green"
	}
	panic(fmt.Sprintf("invalid Color %d", int(c))) // a bug in the caller
}

func main() {
	fmt.Println(semver.FindStringSubmatch("v1.27.5"))
	fmt.Println(Red, Green)
}
```

Output:

```text
[v1.27.5 1 27 5]
red green
```

Never use `Must` with input from users, files or the network. Return the error instead.

### 3.3 What happens during a panic

1. The current function stops.
2. Its deferred calls run (last in, first out).
3. The caller "panics" too: its defers run, and so on up the stack of **that goroutine**.
4. If nothing recovers, the program prints the panic value and every goroutine's stack, and exits with status 2.

```go
package main

import "fmt"

func level3() {
	defer fmt.Println("defer in level3")
	var m map[string]int
	m["x"] = 1 // panic: assignment to entry in nil map
}

func level2() {
	defer fmt.Println("defer in level2")
	level3()
	fmt.Println("never printed")
}

func main() {
	defer fmt.Println("defer in main")
	level2()
}
```

Output:

```text
defer in level3
defer in level2
defer in main
panic: assignment to entry in nil map

goroutine 1 [running]:
...
```

### 3.4 `recover`

`recover()` stops a panic and returns the value passed to `panic`. It only works:

- inside a **deferred** function,
- called **directly** by that deferred function (not from a helper it calls),
- on the **same goroutine** that is panicking.

At any other time it returns `nil` and does nothing.

```go
package main

import "fmt"

func helper() {
	fmt.Println("helper recover:", recover()) // not called directly by the deferred func
}

func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("safeDivide(%d, %d): %v", a, b, r)
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))

	fmt.Println("outside defer:", recover()) // no panic: nil

	defer func() { fmt.Println("direct recover:", recover()) }()
	defer func() { helper() }()
	panic("boom")
}
```

Output:

```text
5 <nil>
0 safeDivide(1, 0): runtime error: integer divide by zero
outside defer: <nil>
helper recover: <nil>
direct recover: boom
```

Note the **named result** `err`: a deferred function can only change what is returned through named results.

### 3.5 What is inside a recovered value

`recover()` returns `any`. Runtime panics are values of type `runtime.Error` (which is also an `error`):

```go
package main

import (
	"errors"
	"fmt"
	"runtime"
)

func try(f func()) {
	defer func() {
		switch v := recover().(type) {
		case nil:
			fmt.Println("no panic")
		case runtime.Error: // check before error: a runtime.Error is also an error
			fmt.Println("runtime.Error ->", v)
		case error:
			fmt.Println("error value:", v, "| is ErrBad:", errors.Is(v, ErrBad))
		default:
			fmt.Printf("other value: %v (%T)\n", v, v)
		}
	}()
	f()
}

var ErrBad = errors.New("bad")

func main() {
	try(func() {})
	try(func() { var s []int; _ = s[5] })
	try(func() { panic(fmt.Errorf("wrapped: %w", ErrBad)) })
	try(func() { panic(42) })
	try(func() { panic(nil) }) // Go 1.21+: becomes *runtime.PanicNilError
}
```

Output:

```text
no panic
runtime.Error -> runtime error: index out of range [5] with length 0
error value: wrapped: bad | is ErrBad: true
other value: 42 (int)
runtime.Error -> runtime error: panic called with nil argument
```

Before Go 1.21, `panic(nil)` made `recover()` return `nil`, so the panic looked like "no panic". Since Go 1.21 it becomes a `*runtime.PanicNilError` (unless `GODEBUG=panicnil=1`).

### 3.6 Re-panicking

If you recover a panic you cannot handle, panic again. Since Go 1.23 the crash message shows this:

```go
package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Println("cleaning up after:", r)
		panic(r) // re-panic with the same value
	}()
	panic("first")
}
```

Output:

```text
cleaning up after: first
panic: first [recovered, repanicked]

goroutine 1 [running]:
...
```

### 3.7 Panics and goroutines

A panic only unwinds **its own goroutine**. A `recover` in `main` cannot catch a panic in another goroutine; an unrecovered panic in **any** goroutine crashes the **whole program**. Every goroutine that might panic needs its own `recover`:

```go
package main

import (
	"fmt"
	"sync"
)

// Go runs f in a goroutine and turns a panic into an error.
func Go(wg *sync.WaitGroup, errs chan<- error, f func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				errs <- fmt.Errorf("goroutine panicked: %v", r)
			}
		}()
		f()
	}()
}

func main() {
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	Go(&wg, errs, func() { fmt.Println("worker 1 ok") })
	Go(&wg, errs, func() { panic("worker 2 exploded") })
	wg.Wait()
	close(errs)
	for err := range errs {
		fmt.Println(err)
	}
}
```

Output:

```text
worker 1 ok
goroutine panicked: worker 2 exploded
```

`net/http` does this for you per request: a panicking handler kills only that request (and logs it), not the server.

### 3.8 Things that cannot be recovered

| Situation | Recoverable? |
| --- | --- |
| Ordinary `panic(v)` | Yes |
| Runtime errors (index out of range, nil dereference, division by zero) | Yes |
| `os.Exit(code)` | No, and **deferred functions do not run** |
| `log.Fatal`, `log.Fatalf` | No: they call `os.Exit(1)` |
| Concurrent map read and write (`fatal error: concurrent map writes`) | No, it is a fatal error |
| Out of memory, stack overflow from infinite recursion (`fatal error: stack overflow`) | No |
| Deadlock: all goroutines asleep | No |
| `runtime.Goexit()` | Not a panic; runs defers then ends the goroutine; `recover` returns nil |

### 3.9 Panics as API: when a library may panic

Inside a package it is sometimes simpler to `panic` deep in a recursive parser and `recover` at the top, turning it into an error. The rule: **never let such a panic escape your package**.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type parseError struct{ msg string }

// Parse sums "1+2+3". Internally it panics with parseError; the public API returns errors.
func Parse(s string) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(parseError)
			if !ok {
				panic(r) // not ours: a real bug, re-panic
			}
			err = errors.New(pe.msg)
		}
	}()
	for _, part := range strings.Split(s, "+") {
		total += mustInt(part)
	}
	return total, nil
}

func mustInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(parseError{fmt.Sprintf("bad number %q", s)})
	}
	return n
}

func main() {
	fmt.Println(Parse("1 + 2 + 3"))
	fmt.Println(Parse("1 + x"))
}
```

Output:

```text
6 <nil>
1 bad number " x"
```

### 3.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Panicking on bad user input | Return an error |
| `recover()` outside a deferred function, or in a helper | Call it directly in the deferred closure |
| Recovering everything and continuing silently | Log it, convert to an error, or re-panic |
| Expecting `recover` in `main` to catch a goroutine's panic | Recover in each goroutine |
| `defer` after `os.Exit` or `log.Fatal` | They skip defers; return from `main` instead, or `run() error` + `os.Exit` |
| Forgetting a named result when converting a panic to an error | `func f() (err error)` |

### 3.11 Practice

1. Write `SafeCall(f func()) (err error)` that turns any panic into an error, keeping runtime errors wrapped so `errors.As(err, &runtime.Error)` works.
2. Write a `run() error` function and a `main` that calls `os.Exit(1)` only after `run` returns, so all defers run.
3. Find three panics in the standard library documentation (`regexp.MustCompile`, `slices.Chunk`, `strings.Repeat`...). Why is each one a panic and not an error?

---

## 4. Error handling patterns

### 4.1 Add context, once per layer

An error should tell the reader **what was being done** when it failed. Each layer adds its own short context and passes the error up:

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

func readConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return data, nil
}

func startServer() error {
	if _, err := readConfig("/etc/app/missing.yaml"); err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	return nil
}

func main() {
	err := startServer()
	fmt.Println(err)
	fmt.Println(errors.Is(err, os.ErrNotExist))
}
```

Output:

```text
start server: read config: open /etc/app/missing.yaml: no such file or directory
true
```

Style rules for messages:

- lower case, no trailing punctuation (they get joined with `: `);
- say what **you** were doing (`read config`), not "error" or "failed to" (that is implied);
- do not repeat what the inner error already says (`os` already includes the path).

### 4.2 `%w` or `%v`?

| Use `%w` when | Use `%v` when |
| --- | --- |
| Callers may need to check the cause (`errors.Is(err, sql.ErrNoRows)`) | The cause is an implementation detail you may change later |
| The cause is part of your documented API | You do not want callers to depend on another package's errors |

Wrapping with `%w` makes the inner error **part of your API**. If you switch from Postgres to SQLite, callers checking for a Postgres error type will break. See [section 5](#5-errors-across-boundaries).

### 4.3 Three ways to let callers inspect errors

| Kind | Looks like | Checked with | Best when |
| --- | --- | --- | --- |
| Sentinel | `var ErrNotFound = errors.New("not found")` | `errors.Is` | A fixed condition with no extra data |
| Error type | `type NotFoundError struct{ ID string }` | `errors.AsType` | Callers need data (which ID, which field) |
| Behaviour (opaque) | `interface{ Temporary() bool }` | `errors.AsType[iface]` | Many types, callers only care about one property |

```go
package main

import (
	"errors"
	"fmt"
)

// Sentinel
var ErrNotFound = errors.New("not found")

// Type with data
type RateLimitError struct{ RetryAfterSec int }

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limited, retry after %ds", e.RetryAfterSec)
}

// Behaviour
func (e *RateLimitError) Temporary() bool { return true }

type temporary interface {
	error
	Temporary() bool
}

func describe(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ErrNotFound):
		return "show a 404 page"
	}
	if rl, ok := errors.AsType[*RateLimitError](err); ok {
		return fmt.Sprintf("wait %d seconds", rl.RetryAfterSec)
	}
	if t, ok := errors.AsType[temporary](err); ok && t.Temporary() {
		return "retry"
	}
	return "give up: " + err.Error()
}

func main() {
	fmt.Println(describe(nil))
	fmt.Println(describe(fmt.Errorf("get user 7: %w", ErrNotFound)))
	fmt.Println(describe(fmt.Errorf("call api: %w", &RateLimitError{30})))
	fmt.Println(describe(errors.New("disk on fire")))
}
```

Output:

```text
ok
show a 404 page
wait 30 seconds
give up: disk on fire
```

### 4.4 Handle an error once

An error should be **either** handled (logged, retried, turned into a response) **or** returned, not both. Logging and returning makes the same failure appear many times in the logs:

```go
// Bad: logged here, and again by every caller.
if err != nil {
	log.Printf("could not load user: %v", err)
	return err
}

// Good: add context and return. Log once, at the top (main, HTTP handler, job runner).
if err != nil {
	return fmt.Errorf("load user %d: %w", id, err)
}
```

### 4.5 Structured error types like `os.PathError`

A good error type records the **operation**, the **subject** and the **cause**, and implements `Unwrap`:

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

type ParseError struct {
	Line int
	Col  int
	Err  error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d, col %d: %v", e.Line, e.Col, e.Err)
}

func (e *ParseError) Unwrap() error { return e.Err } // lets Is/As see the cause

func parseLine(n int, s string) error {
	if _, err := strconv.Atoi(s); err != nil {
		return &ParseError{Line: n, Col: 1, Err: err}
	}
	return nil
}

func main() {
	err := parseLine(3, "4x")
	fmt.Println(err)
	if pe, ok := errors.AsType[*ParseError](err); ok {
		fmt.Println("at line", pe.Line)
	}
	fmt.Println(errors.Is(err, strconv.ErrSyntax)) // cause is visible through Unwrap
}
```

Output:

```text
line 3, col 1: strconv.Atoi: parsing "4x": invalid syntax
at line 3
true
```

### 4.6 Annotate every error from a function with `defer`

When a function has many return points, add the same context once:

```go
package main

import (
	"errors"
	"fmt"
)

func Transfer(from, to string, amount int) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("transfer %d from %s to %s: %w", amount, from, to, err)
		}
	}()
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if from == to {
		return errors.New("same account")
	}
	return nil
}

func main() {
	fmt.Println(Transfer("a", "b", 0))
	fmt.Println(Transfer("a", "a", 5))
	fmt.Println(Transfer("a", "b", 5))
}
```

Output:

```text
transfer 0 from a to b: amount must be positive
transfer 5 from a to a: same account
<nil>
```

### 4.7 Do not lose the error from `Close`

`defer f.Close()` ignores `Close`'s error. For files you **write**, that error matters: data may not have reached the disk. Use a named result and `errors.Join`:

```go
package main

import (
	"errors"
	"fmt"
)

type file struct{ name string }

func (f *file) Write(p []byte) (int, error) { return len(p), nil }
func (f *file) Close() error                { return errors.New("close " + f.name + ": disk quota exceeded") }

func save(f *file, data []byte) (err error) {
	defer func() {
		err = errors.Join(err, f.Close()) // keeps both errors; nil if both nil
	}()
	_, err = f.Write(data)
	return err
}

func main() {
	fmt.Println(save(&file{"out.txt"}, []byte("hello")))
}
```

Output:

```text
close out.txt: disk quota exceeded
```

### 4.8 The sticky error pattern (`errWriter`)

When you do many similar calls in a row, store the first error and skip the rest. Check once at the end. `bufio.Writer` and `bufio.Scanner` work this way.

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) printf(format string, args ...any) {
	if ew.err != nil {
		return // a previous write failed: do nothing
	}
	_, ew.err = fmt.Fprintf(ew.w, format, args...)
}

// limitWriter fails after n bytes, to simulate a full disk.
type limitWriter struct {
	sb *strings.Builder
	n  int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.sb.Len()+len(p) > l.n {
		return 0, errors.New("no space left")
	}
	return l.sb.Write(p)
}

func main() {
	var sb strings.Builder
	ew := &errWriter{w: &limitWriter{&sb, 12}}
	ew.printf("name: %s\n", "go")
	ew.printf("year: %d\n", 2009)
	ew.printf("mascot: %s\n", "gopher")
	if ew.err != nil {
		fmt.Println("write failed:", ew.err)
	}
	fmt.Printf("%q\n", sb.String())
}
```

Output:

```text
write failed: no space left
"name: go\n"
```

### 4.9 Retrying temporary failures

```go
package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrUnavailable = errors.New("service unavailable")

func Retry(attempts int, delay time.Duration, f func() error) error {
	var errs []error
	for i := range attempts {
		err := f()
		if err == nil {
			return nil
		}
		errs = append(errs, fmt.Errorf("attempt %d: %w", i+1, err))
		if !errors.Is(err, ErrUnavailable) {
			break // permanent error: retrying will not help
		}
		time.Sleep(delay)
		delay *= 2 // exponential backoff
	}
	return errors.Join(errs...)
}

func main() {
	calls := 0
	err := Retry(5, time.Millisecond, func() error {
		calls++
		if calls < 3 {
			return ErrUnavailable
		}
		return nil
	})
	fmt.Println("calls:", calls, "err:", err)

	err = Retry(5, time.Millisecond, func() error { return errors.New("bad request") })
	fmt.Println(err)
}
```

Output:

```text
calls: 3 err: <nil>
attempt 1: bad request
```

In real code, also add random jitter to the delay and stop when a `context.Context` is cancelled.

### 4.10 The typed nil trap

Returning a **nil pointer of a concrete error type** as `error` gives a non-nil error:

```go
package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

func bad(fail bool) error {
	var e *MyErr // nil pointer
	if fail {
		e = &MyErr{}
	}
	return e // BUG: an interface holding (*MyErr)(nil) is not nil
}

func good(fail bool) error {
	if fail {
		return &MyErr{}
	}
	return nil // untyped nil: a truly nil interface
}

func main() {
	fmt.Println(bad(false) == nil)
	fmt.Println(good(false) == nil)
}
```

Output:

```text
false
true
```

Always declare error results and variables as type `error`, never `*MyErr`. Details in [04.interfaces-in-depth section 2](../04.interfaces-in-depth/README.md#2-interface-internals-and-the-nil-trap).

### 4.11 Other rules of thumb

- **Never compare `err.Error()` strings.** Messages change; use `errors.Is` / `AsType`.
- **Check `err` first, then use the other results.** Exception: `io.Reader.Read` can return `n > 0` and an error together.
- **Ignoring an error must be visible:** `_ = os.Remove(tmp)` with a comment on why.
- **Do not wrap `nil`:** `fmt.Errorf("x: %w", nil)` is a non-nil error with message `x: %!w(<nil>)`.
- **Errors are for machines and humans:** keep messages useful in logs, and give callers something to check.
- **Log with structure**: `slog.Error("load user", "id", id, "err", err)`.

### 4.12 Practice

1. Take a function with five `return err` lines and add context with a deferred annotation.
2. Write `CopyFile(src, dst string) (err error)` that correctly reports errors from `Close` on the destination.
3. Add jitter and `context.Context` support to `Retry`.
4. Design the errors for a `bank` package: which are sentinels, which are types, which are behaviours?

---

## 5. Errors across boundaries

An error is born in one place and handled in another. On the way it crosses **boundaries**: between packages, between layers of an application, between goroutines, between processes and across the network. Each crossing needs a decision about what to keep and what to hide.

### 5.1 Package boundary: errors are API

Every error value a caller can check (`errors.Is(err, yourpkg.ErrX)`, `AsType[*yourpkg.Y]`) is part of your **public API**, with the same compatibility promise as your functions.

| Decision | Effect |
| --- | --- |
| Export a sentinel `ErrNotFound` | Callers can rely on it forever |
| Export an error type `*ValidationError` | Callers can read its fields; you cannot remove them |
| Wrap a dependency's error with `%w` | Callers can see the dependency's errors: they become part of **your** API |
| Translate with `%v` or a new error | You keep freedom to change dependencies |

### 5.2 Layer boundary: translate at the edges

In a typical service, errors flow **up**: storage → domain/service → transport (HTTP, gRPC, CLI). Each layer speaks its own language:

```text
storage:  sql.ErrNoRows, *pq.Error ...      (implementation details)
   │ translate
service:  ErrUserNotFound, *ValidationError (your domain errors)
   │ map
HTTP:     404, 422, 500 + JSON body         (what clients understand)
```

```go
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
)

// ----- domain errors (service layer API) -----
var ErrUserNotFound = errors.New("user not found")

type ValidationError struct{ Field, Problem string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Problem }

// ----- storage layer -----
func dbFindUser(id int) (string, error) {
	if id == 42 {
		return "Ann", nil
	}
	return "", sql.ErrNoRows // a database detail
}

// ----- service layer: translate storage errors to domain errors -----
func GetUser(id int) (string, error) {
	if id <= 0 {
		return "", &ValidationError{"id", "must be positive"}
	}
	name, err := dbFindUser(id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("get user %d: %w", id, ErrUserNotFound) // hide sql
	}
	if err != nil {
		return "", fmt.Errorf("get user %d: %v", id, err) // unknown: keep text, hide type
	}
	return name, nil
}

// ----- transport layer: map domain errors to HTTP -----
func writeError(w http.ResponseWriter, err error) {
	status, msg := http.StatusInternalServerError, "internal error" // never leak details by default
	if errors.Is(err, ErrUserNotFound) {
		status, msg = http.StatusNotFound, "user not found"
	} else if ve, ok := errors.AsType[*ValidationError](err); ok {
		status, msg = http.StatusUnprocessableEntity, ve.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func handler(id int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := GetUser(id)
		if err != nil {
			writeError(w, err)
			return
		}
		fmt.Fprintf(w, "hello %s\n", name)
	}
}

func main() {
	for _, id := range []int{42, 7, -1} {
		rec := httptest.NewRecorder()
		handler(id)(rec, httptest.NewRequest("GET", "/", nil))
		fmt.Print(rec.Code, " ", rec.Body.String())
	}
}
```

Output:

```text
200 hello Ann
404 {"error":"user not found"}
422 {"error":"id: must be positive"}
```

Key points:

- The HTTP layer knows nothing about SQL. You could switch databases without touching it.
- Unknown errors become a generic `500 internal error`. The full error is logged on the server (not shown), never sent to the client: it may contain SQL, file paths or secrets.

### 5.3 Goroutine boundary

An error cannot be "returned" from a goroutine. You must **send** it somewhere. Common shapes:

```go
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

func fetch(url string) error {
	if url == "b" || url == "d" {
		return fmt.Errorf("fetch %s: timeout", url)
	}
	return nil
}

func main() {
	urls := []string{"a", "b", "c", "d"}

	// Collect every error, one slot per task: no locks needed.
	errs := make([]error, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() { // Go 1.25+: Add(1) + go + Done() in one call
			errs[i] = fetch(u)
		})
	}
	wg.Wait()
	fmt.Println(errors.Join(errs...))

	// Or with a mutex, when the number of errors is not known in advance.
	var (
		mu  sync.Mutex
		all []error
	)
	for _, u := range urls {
		wg.Go(func() {
			if err := fetch(u); err != nil {
				mu.Lock()
				all = append(all, err)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	// Goroutines finish in any order: sort if you need stable output.
	slices.SortFunc(all, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	fmt.Println(len(all), "failed:", all)
}
```

Output:

```text
fetch b: timeout
fetch d: timeout
2 failed: [fetch b: timeout fetch d: timeout]
```

When the first error should cancel the other tasks, use `golang.org/x/sync/errgroup` with a `context` (covered in [05.concurrency](../05.concurrency/README.md)). And remember 3.7: a **panic** in a goroutine is not an error and crashes everything unless that goroutine recovers.

### 5.4 Context boundary: cancellation and its cause

A `context.Context` crosses API boundaries to say "stop". When it is cancelled, `ctx.Err()` returns `context.Canceled` or `context.DeadlineExceeded`. Since **Go 1.20** you can attach a **cause** that tells *why*:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrShutdown = errors.New("server shutting down")

func work(ctx context.Context) error {
	select {
	case <-time.After(time.Second):
		return nil
	case <-ctx.Done():
		return fmt.Errorf("work: %w", context.Cause(ctx))
	}
}

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrShutdown)

	err := work(ctx)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrShutdown))
	fmt.Println(ctx.Err()) // Err still says only "canceled"

	// Deadlines (Go 1.21+: WithTimeoutCause / WithDeadlineCause)
	ctx2, cancel2 := context.WithTimeoutCause(context.Background(), time.Millisecond, errors.New("db query too slow"))
	defer cancel2()
	<-ctx2.Done()
	fmt.Println(ctx2.Err(), "|", context.Cause(ctx2))
	fmt.Println(errors.Is(ctx2.Err(), context.DeadlineExceeded))
}
```

Output:

```text
work: server shutting down
true
context canceled
context deadline exceeded | db query too slow
true
```

Always check cancellation with `errors.Is(err, context.Canceled)` / `context.DeadlineExceeded`, not `==`, because the error is often wrapped.

### 5.5 Process boundary: exit codes

A command-line program reports failure to the shell through its **exit code**: `0` for success, anything else for failure. A clean pattern keeps all logic in `run() error` so defers run, and decides the code in `main`:

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

var ErrUsage = errors.New("usage: tool <file>")

func run(args []string) error {
	if len(args) < 2 {
		return ErrUsage
	}
	defer fmt.Println("cleanup runs before exit")
	return fmt.Errorf("process %s: %w", args[1], os.ErrPermission)
}

func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrUsage):
		return 2 // convention: bad usage
	default:
		return 1
	}
}

func main() {
	for _, args := range [][]string{{"tool"}, {"tool", "data.csv"}} {
		err := run(args)
		if err != nil {
			fmt.Fprintln(os.Stdout, "error:", err) // real tools print to os.Stderr
		}
		fmt.Println("exit code would be", exitCode(err))
	}
	// A real main ends with: if err != nil { os.Exit(exitCode(err)) }
}
```

Output:

```text
error: usage: tool <file>
exit code would be 2
cleanup runs before exit
error: process data.csv: permission denied
exit code would be 1
```

When you run another program with `os/exec`, its failure arrives as `*exec.ExitError`; read the code with `errors.AsType[*exec.ExitError](err)` and `.ExitCode()`.

### 5.6 Network boundary: errors do not travel as types

Go error **types** and **identity** are lost when an error crosses the network. The client gets bytes (a status code and a body), not your `*ValidationError`. Design a stable, documented error format, and rebuild typed errors on the client side:

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

// The wire format: stable codes, human messages.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// Client-side sentinels, matched by code.
var ErrNotFound = errors.New("not found")

func (e *APIError) Is(target error) bool {
	return target == ErrNotFound && e.Code == "not_found"
}

func decode(body string) error {
	var e APIError
	if err := json.Unmarshal([]byte(body), &e); err != nil {
		return fmt.Errorf("decode error body: %w", err)
	}
	return &e
}

func main() {
	err := decode(`{"code":"not_found","message":"user 7 does not exist"}`)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotFound)) // custom Is method matches on the code

	err = decode(`<html>502 Bad Gateway</html>`) // proxies return non-JSON errors too
	fmt.Println(err)
}
```

Output:

```text
not_found: user 7 does not exist
true
decode error body: invalid character '<' looking for beginning of value
```

Notes:

- Match on **codes**, never on message text.
- A custom `Is(target error) bool` method lets a type match a sentinel (here `ErrNotFound`).
- Be ready for error bodies that are not in your format (proxies, load balancers).
- Standards exist: RFC 9457 "Problem Details" for HTTP APIs, `google.golang.org/grpc/status` codes for gRPC.

### 5.7 Checklist for each boundary

| Boundary | Ask yourself |
| --- | --- |
| Package | Which errors are part of my API? Am I leaking a dependency with `%w`? |
| Layer | Do I translate low-level errors into domain errors? Does the top layer know about the database? |
| Goroutine | Where does each goroutine's error go? Does every goroutine recover panics if needed? |
| Context | Do I check `ctx.Err()` / `context.Cause` and wrap them? |
| Process | Does `main` set a meaningful exit code after all defers ran? |
| Network | Is my error format stable and documented? Do I hide internal details? |

### 5.8 Practice

1. Add a `ConflictError` (HTTP 409) to the layered example and map it in `writeError`.
2. Write a client function that turns HTTP responses (status + JSON body) into typed Go errors, including non-JSON bodies.
3. Change the goroutine example to stop all workers after the first error using `context.WithCancelCause`.
4. For a package you wrote, list every error a caller can check. Are they all documented?

---

## Summary

- **`errors.AsType[E](err)`** (Go 1.26+) is the typed, scoped, reflection-free form of `errors.As`. Match pointer-ness exactly; interface targets check behaviour.
- **`errors.Join`** (Go 1.20+) combines errors, drops nils, and returns `nil` when all are nil. `Is`/`As` search the whole tree; `errors.Unwrap` does not.
- `fmt.Errorf` may use several `%w` (Go 1.20+).
- **Errors** are for expected failures, **panics** for bugs. `recover` works only directly inside a deferred function on the same goroutine. Every goroutine needs its own recovery. `panic(nil)` is a `*runtime.PanicNilError` since Go 1.21.
- Add context at each layer, handle each error once, keep `Close` errors with a named result + `errors.Join`, and never return a typed nil pointer as `error`.
- Treat checkable errors as API. Translate errors at layer boundaries, use `context.Cause` for cancellation reasons, set exit codes in `main`, and send stable error **codes** across the network.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can rewrite any `errors.As` call with `errors.AsType`, choosing the right pointer-ness.
- [ ] You can explain why `errors.Unwrap(errors.Join(a, b))` is `nil`.
- [ ] You can list three situations where a panic is the right choice, and three where it is not.
- [ ] You can design the error flow from a database to an HTTP response.
- [ ] You have solved the practice questions in each section.

---

[← 02.iterators](../02.iterators/README.md) | [↑ 02.advanced](../README.md) | [04.interfaces-in-depth →](../04.interfaces-in-depth/README.md)
