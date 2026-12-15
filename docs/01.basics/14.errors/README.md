# Errors

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)
>
> All examples are tested with **Go 1.27**. Features that need a newer Go are marked with the version that added them.

## Goal

Errors as values, sentinel errors, custom error types and wrapping.

## Contents

- [Quick reference](#quick-reference)
- [1. Errors are values](#1-errors-are-values)
  - [1.1 The `error` interface](#11-the-error-interface)
  - [1.2 Creating errors: `errors.New` and `fmt.Errorf`](#12-creating-errors-errorsnew-and-fmterrorf)
  - [1.3 The `if err != nil` pattern](#13-the-if-err--nil-pattern)
  - [1.4 Conventions](#14-conventions)
  - [1.5 What can you do with an error?](#15-what-can-you-do-with-an-error)
  - [1.6 Errors vs panics](#16-errors-vs-panics)
  - [1.7 Exiting from `main` with an error](#17-exiting-from-main-with-an-error)
  - [1.8 Errors from deferred `Close`](#18-errors-from-deferred-close)
  - [1.9 Gotcha: the typed nil error](#19-gotcha-the-typed-nil-error)
  - [1.10 Gotcha: shadowing `err`](#110-gotcha-shadowing-err)
  - [1.11 Gotcha: ignoring errors silently](#111-gotcha-ignoring-errors-silently)
  - [1.12 Combining errors with `errors.Join` (Go 1.20+)](#112-combining-errors-with-errorsjoin-go-120)
  - [1.13 Practice](#113-practice)
- [2. Sentinel errors](#2-sentinel-errors)
  - [2.1 What a sentinel error is](#21-what-a-sentinel-error-is)
  - [2.2 Sentinels in the standard library](#22-sentinels-in-the-standard-library)
  - [2.3 `==` vs `errors.Is`](#23--vs-errorsis)
  - [2.4 Gotcha: every `errors.New` call is a new, different error](#24-gotcha-every-errorsnew-call-is-a-new-different-error)
  - [2.5 Constant sentinels (optional trick)](#25-constant-sentinels-optional-trick)
  - [2.6 When to use sentinels, and when not to](#26-when-to-use-sentinels-and-when-not-to)
  - [2.7 Common mistakes](#27-common-mistakes)
  - [2.8 Practice](#28-practice)
- [3. Custom error types](#3-custom-error-types)
  - [3.1 Why a custom type](#31-why-a-custom-type)
  - [3.2 Pointer or value receiver?](#32-pointer-or-value-receiver)
  - [3.3 Real example from the standard library: `*fs.PathError`](#33-real-example-from-the-standard-library-fspatherror)
  - [3.4 Letting custom errors wrap a cause: `Unwrap`](#34-letting-custom-errors-wrap-a-cause-unwrap)
  - [3.5 Custom matching: an `Is` method](#35-custom-matching-an-is-method)
  - [3.6 Behaviour instead of types](#36-behaviour-instead-of-types)
  - [3.7 Sentinel or custom type? A decision table](#37-sentinel-or-custom-type-a-decision-table)
  - [3.8 Common mistakes](#38-common-mistakes)
  - [3.9 Practice](#39-practice)
- [4. Wrapping, errors.Is and errors.As](#4-wrapping-errorsis-and-errorsas)
  - [4.1 Why wrap](#41-why-wrap)
  - [4.2 `fmt.Errorf` with `%w` (Go 1.13+)](#42-fmterrorf-with-w-go-113)
  - [4.3 `%w` vs `%v`](#43-w-vs-v)
  - [4.4 How `errors.Is` walks the chain](#44-how-errorsis-walks-the-chain)
  - [4.5 `errors.As`: get a typed error out of the chain](#45-errorsas-get-a-typed-error-out-of-the-chain)
  - [4.6 `errors.AsType` (Go 1.26+)](#46-errorsastype-go-126)
  - [4.7 Wrapping several errors: multiple `%w` and `errors.Join` (Go 1.20+)](#47-wrapping-several-errors-multiple-w-and-errorsjoin-go-120)
  - [4.8 Edge cases you should know](#48-edge-cases-you-should-know)
  - [4.9 Writing good wrap messages](#49-writing-good-wrap-messages)
  - [4.10 Putting it all together](#410-putting-it-all-together)
  - [4.11 Common mistakes](#411-common-mistakes)
  - [4.12 Practice](#412-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write | Since |
| --- | --- | --- |
| Make a simple error | `errors.New("disk full")` | |
| Make a formatted error | `fmt.Errorf("open %s: bad mode %d", name, mode)` | |
| Add context and keep the cause | `fmt.Errorf("load config: %w", err)` | 1.13 |
| Wrap several causes | `fmt.Errorf("%w; %w", err1, err2)` | 1.20 |
| Combine many errors | `errors.Join(err1, err2, err3)` | 1.20 |
| Check for a specific error value | `errors.Is(err, ErrNotFound)` | 1.13 |
| Get a custom error type out | `var pe *PathError; errors.As(err, &pe)` | 1.13 |
| Same, generic and shorter | `pe, ok := errors.AsType[*PathError](err)` | **1.26** |
| Get the direct cause | `errors.Unwrap(err)` | 1.13 |
| Declare a sentinel | `var ErrNotFound = errors.New("not found")` | |

---

## 1. Errors are values

### 1.1 The `error` interface

Go has no exceptions for ordinary failures. A function that can fail returns an **error value** as its **last** result. `error` is a tiny built-in interface:

```go
type error interface {
	Error() string
}
```

Any type with an `Error() string` method is an error. A `nil` error means "no failure".

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	n, err = strconv.Atoi("forty-two")
	fmt.Println(n, err)

	if err != nil {
		fmt.Println("could not parse:", err)
	}
}
```

Output:

```text
42 <nil>
0 strconv.Atoi: parsing "forty-two": invalid syntax
could not parse: strconv.Atoi: parsing "forty-two": invalid syntax
```

### 1.2 Creating errors: `errors.New` and `fmt.Errorf`

```go
package main

import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func withdraw(balance, amount int) (int, error) {
	if amount > balance {
		return balance, fmt.Errorf("cannot withdraw %d: balance is only %d", amount, balance)
	}
	return balance - amount, nil
}

func main() {
	if q, err := divide(10, 2); err == nil {
		fmt.Println("10/2 =", q)
	}
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	b, err := withdraw(50, 80)
	fmt.Println(b, err)
}
```

Output:

```text
10/2 = 5
error: division by zero
50 cannot withdraw 80: balance is only 50
```

### 1.3 The `if err != nil` pattern

The normal shape of Go code: call, check, return early. The "happy path" stays at the left edge and reads top to bottom.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Point struct{ X, Y int }

// parsePoint parses "x,y".
func parsePoint(s string) (Point, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return Point{}, errors.New("want exactly two numbers separated by a comma")
	}

	x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return Point{}, fmt.Errorf("bad x: %w", err)
	}

	y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return Point{}, fmt.Errorf("bad y: %w", err)
	}

	return Point{x, y}, nil
}

func main() {
	for _, in := range []string{"3, 4", "3", "a,4", "3,b"} {
		p, err := parsePoint(in)
		if err != nil {
			fmt.Printf("%-6q error: %v\n", in, err)
			continue
		}
		fmt.Printf("%-6q ok: %+v\n", in, p)
	}
}
```

Output:

```text
"3, 4" ok: {X:3 Y:4}
"3"    error: want exactly two numbers separated by a comma
"a,4"  error: bad x: strconv.Atoi: parsing "a": invalid syntax
"3,b"  error: bad y: strconv.Atoi: parsing "b": invalid syntax
```

### 1.4 Conventions

| Convention | Example | Why |
| --- | --- | --- |
| `error` is the **last** result | `func Open(name string) (*File, error)` | everyone expects it there |
| On error, other results are **zero values** (unless documented) | `return Point{}, err` | callers must not use them |
| Check `err` **before** using the other results | `if err != nil { return err }` | the value may be garbage |
| Error strings are **lowercase** and have **no trailing punctuation** | `"open config: file not found"` | they get chained: `"load: open config: file not found"` |
| Add **context**, not "error"/"failed" noise | `fmt.Errorf("read user %d: %w", id, err)` | the reader already knows it is an error |
| Handle an error **once** | either log it **or** return it, not both | avoids duplicate log lines |
| Name error variables `err` | `n, err := ...` | idiomatic and expected |

Exception to "zero value on error": some functions return useful partial results together with an error. `io.Reader.Read` can return `n > 0` and `io.EOF` in the same call. Their documentation tells you.

### 1.5 What can you do with an error?

| Strategy | When | Example |
| --- | --- | --- |
| **Return it** (often with context) | the caller is in a better position to decide | `return fmt.Errorf("save: %w", err)` |
| **Handle it here** | you know a fallback | use a default config if the file is missing |
| **Retry** | the failure is temporary (network) | retry with a delay, a limited number of times |
| **Log it and continue** | the failure is not critical | a failed metrics push |
| **Stop the program** | in `main`, nothing else can be done | `log.Fatal(err)` or print and `os.Exit(1)` |
| **Ignore it explicitly** | you truly do not care, and you say so | `_ = f.Close()` on a read-only file |

```go
package main

import (
	"fmt"
	"strconv"
)

// Handle here with a fallback.
func portFromEnv(v string) int {
	p, err := strconv.Atoi(v)
	if err != nil || p <= 0 || p > 65535 {
		return 8080 // default
	}
	return p
}

func main() {
	fmt.Println(portFromEnv("9000"))
	fmt.Println(portFromEnv(""))
	fmt.Println(portFromEnv("99999"))
}
```

Output:

```text
9000
8080
8080
```

### 1.6 Errors vs panics

| Use an **error** when | Use a **panic** when |
| --- | --- |
| failure is expected and possible in normal use (bad input, missing file, network down) | a **programmer bug** made the program state impossible (index out of range, nil map write) |
| the caller can do something about it | continuing would be wrong and nothing sensible can be done |
| you are writing a library | during start-up for things that must work, e.g. `regexp.MustCompile` with a constant pattern |

Library code should almost never panic across its API. Convert panics to errors with `recover` only at boundaries (see [07.functions](../07.functions/README.md)).

### 1.7 Exiting from `main` with an error

```go
// no-run
package main

import (
	"fmt"
	"os"
)

func run() error {
	// ... the real program ...
	return fmt.Errorf("config file missing")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err) // errors go to stderr
		os.Exit(1)                             // non-zero exit code = failure
	}
}
```

Running it prints `error: config file missing` to stderr and exits with status 1. Putting the real work in `run() error` keeps `main` tiny, lets deferred functions in `run` actually run (`os.Exit` skips defers), and makes the code easy to test.

`log.Fatal(err)` is a shortcut that prints with a timestamp and calls `os.Exit(1)`.

### 1.8 Errors from deferred `Close`

Writing to a file can fail **when you close it** (the data is flushed then). With `defer f.Close()` that error is silently lost. For files you **write**, capture it with a named result:

```go
package main

import (
	"errors"
	"fmt"
)

type fakeFile struct{ closeErr error }

func (f *fakeFile) Write(s string) error { return nil }
func (f *fakeFile) Close() error         { return f.closeErr }

func save(f *fakeFile) (err error) {
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close: %w", cerr) // only report if nothing else failed
		}
	}()

	if err := f.Write("data"); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

func main() {
	fmt.Println(save(&fakeFile{}))
	fmt.Println(save(&fakeFile{closeErr: errors.New("disk full")}))
}
```

Output:

```text
<nil>
close: disk full
```

### 1.9 Gotcha: the typed nil error

This is the [nil interface trap](../13.interfaces/README.md#18-the-nil-interface-trap-most-important-gotcha) again, and with errors it is a real bug source. Never declare a variable of a **concrete error type** and return it.

```go
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func validateBad(name string) error {
	var verr *ValidationError // nil *ValidationError
	if name == "" {
		verr = &ValidationError{"name"}
	}
	return verr // non-nil error interface even when verr == nil!
}

func validateGood(name string) error {
	if name == "" {
		return &ValidationError{"name"}
	}
	return nil
}

func main() {
	fmt.Println(validateBad("ana") != nil)  // true: bug!
	fmt.Println(validateGood("ana") != nil) // false: correct
}
```

Output:

```text
true
false
```

**Rule:** functions should have `error` as their result type (not `*MyError`), and return a literal `nil` on success.

### 1.10 Gotcha: shadowing `err`

`:=` inside a new block creates a **new** `err`. Assigning to it does not change the outer one.

```go
package main

import (
	"errors"
	"fmt"
)

func step() (int, error) { return 0, errors.New("step failed") }

func process() error {
	var err error
	if true {
		_, err := step() // NEW err, shadows the outer one
		_ = err
	}
	return err // outer err is still nil
}

func processFixed() error {
	var err error
	if true {
		_, err = step() // assigns to the outer err
	}
	return err
}

func main() {
	fmt.Println(process())
	fmt.Println(processFixed())
}
```

Output:

```text
<nil>
step failed
```

Careful use of `=` vs `:=` prevents this. The optional `shadow` analyzer from `golang.org/x/tools` can also flag it.

### 1.11 Gotcha: ignoring errors silently

```go
n, _ := strconv.Atoi(input) // if input is bad, n is 0 and you never know
```

Only use `_` for an error when you have a reason. Linters like `errcheck` (included in `golangci-lint`) find unchecked errors.

### 1.12 Combining errors with `errors.Join` (Go 1.20+)

When you validate many things and want to report **all** failures, collect them and join them. `errors.Join` returns `nil` if all its arguments are nil, and it skips nil arguments.

```go
package main

import (
	"errors"
	"fmt"
)

type Signup struct {
	Name, Email string
	Age         int
}

func validate(s Signup) error {
	var errs []error
	if s.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if s.Age < 13 {
		errs = append(errs, fmt.Errorf("age %d is below 13", s.Age))
	}
	if s.Email == "" {
		errs = append(errs, errors.New("email is required"))
	}
	return errors.Join(errs...) // nil when errs is empty
}

func main() {
	fmt.Println(validate(Signup{"Ana", "a@x.io", 30}))

	err := validate(Signup{Age: 9})
	fmt.Println(err) // one message per line
	fmt.Println("---")

	fmt.Println(errors.Join(nil, nil) == nil)
}
```

Output:

```text
<nil>
name is required
age 9 is below 13
email is required
---
true
```

### 1.13 Practice

1. Write `func parseAge(s string) (int, error)` that rejects non-numbers, negatives and ages over 150, with a clear message for each.
2. Rewrite a function of yours so `main` only calls `run()` and prints the error.
3. Find the bug: `func f() error { var e *os.PathError; return e }`. What does `f() == nil` print?
4. Use `errors.Join` to validate a struct with three fields and print all problems.

---

## 2. Sentinel errors

### 2.1 What a sentinel error is

A **sentinel error** is a specific, **exported error variable** that callers can compare against to detect one particular condition. By convention its name starts with `Err` (or is `EOF` in package `io`).

```go
var ErrNotFound = errors.New("not found")
```

```go
package main

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("user not found")
	ErrInvalidEmail = errors.New("invalid email")
)

var users = map[string]string{"ana": "ana@example.com"}

func findEmail(name string) (string, error) {
	email, ok := users[name]
	if !ok {
		return "", ErrNotFound
	}
	return email, nil
}

func main() {
	for _, name := range []string{"ana", "bo"} {
		email, err := findEmail(name)
		switch {
		case errors.Is(err, ErrNotFound):
			fmt.Println(name, "-> no such user, offer to sign up")
		case err != nil:
			fmt.Println(name, "-> unexpected:", err)
		default:
			fmt.Println(name, "->", email)
		}
	}
}
```

Output:

```text
ana -> ana@example.com
bo -> no such user, offer to sign up
```

### 2.2 Sentinels in the standard library

| Sentinel | Package | Meaning |
| --- | --- | --- |
| `io.EOF` | `io` | no more input (normal end) |
| `io.ErrUnexpectedEOF` | `io` | input ended in the middle of something |
| `os.ErrNotExist`, `fs.ErrNotExist` | `os`, `io/fs` | file does not exist |
| `os.ErrExist`, `os.ErrPermission` | `os` | file exists / permission denied |
| `strconv.ErrSyntax`, `strconv.ErrRange` | `strconv` | bad number text / number too large |
| `context.Canceled`, `context.DeadlineExceeded` | `context` | operation was cancelled / timed out |
| `sql.ErrNoRows` | `database/sql` | query returned no rows |
| `http.ErrServerClosed` | `net/http` | server shut down normally |

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

func main() {
	_, err := os.Open("/definitely/not/here.txt")
	fmt.Println(err)
	fmt.Println("not exist?", errors.Is(err, fs.ErrNotExist))

	_, err = strconv.Atoi("99999999999999999999")
	fmt.Println("range?", errors.Is(err, strconv.ErrRange))

	_, err = strconv.Atoi("x")
	fmt.Println("syntax?", errors.Is(err, strconv.ErrSyntax))
}
```

Output:

```text
open /definitely/not/here.txt: no such file or directory
not exist? true
range? true
syntax? true
```

Notice that `os.Open` does not return `fs.ErrNotExist` directly. It returns a `*fs.PathError` that **wraps** it, which is why we use `errors.Is` and not `==`. Section 4 explains how that works.

### 2.3 `==` vs `errors.Is`

| Check | Works when |
| --- | --- |
| `err == ErrNotFound` | the error is **exactly** the sentinel, never wrapped |
| `errors.Is(err, ErrNotFound)` | the sentinel is the error **or anywhere in its wrap chain** |

Always prefer `errors.Is`. The only widely accepted `==` is `err == io.EOF` with a reader directly, because the `io.Reader` contract says readers must return `io.EOF` itself, unwrapped.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	err := fmt.Errorf("load user 7: %w", ErrNotFound)

	fmt.Println(err == ErrNotFound)          // false: it is wrapped
	fmt.Println(errors.Is(err, ErrNotFound)) // true
}
```

Output:

```text
false
true
```

### 2.4 Gotcha: every `errors.New` call is a new, different error

Two errors with the same text are **not** equal. Sentinels work because there is exactly **one** variable that everybody compares against.

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	a := errors.New("not found")
	b := errors.New("not found")
	fmt.Println(a == b)                 // different values
	fmt.Println(errors.Is(a, b))        // still different
	fmt.Println(a.Error() == b.Error()) // same text, but never compare text!
}
```

Output:

```text
false
false
true
```

**Never** compare `err.Error()` strings to detect errors. Messages change, get wrapped and get translated.

### 2.5 Constant sentinels (optional trick)

Sentinels declared with `var` can, in theory, be reassigned by other packages (`io.EOF = nil` compiles!). Some code uses a string-based type so sentinels can be **constants**:

```go
package main

import (
	"errors"
	"fmt"
)

type constErr string

func (e constErr) Error() string { return string(e) }

const ErrClosed = constErr("connection closed")

func send() error { return fmt.Errorf("send: %w", ErrClosed) }

func main() {
	err := send()
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrClosed))
	// ErrClosed = "x" // compile error: cannot assign to a constant
}
```

Output:

```text
send: connection closed
true
```

Be aware: with this trick, two different constants with the same text **are** equal (`constErr("a") == constErr("a")`). Most code just uses `var` with `errors.New`.

### 2.6 When to use sentinels, and when not to

| Good fit | Poor fit |
| --- | --- |
| A condition callers **must** react to differently: not found, end of input, closed | Errors where callers need extra data (which field, which line): use a custom type (section 3) |
| A small, stable set of conditions in your package API | Every possible failure: most errors just need to be returned and printed |

A sentinel is part of your **public API**. Once you export `ErrNotFound`, callers depend on it and you must keep returning it.

### 2.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| `err == ErrX` when the error might be wrapped | `errors.Is(err, ErrX)` |
| Comparing `err.Error()` text | Compare against a sentinel or use `errors.As` |
| Creating the error inside the function: `return errors.New("not found")` and expecting callers to detect it | Declare one package-level `var ErrNotFound` and return it |
| Returning a sentinel wrapped with `%v` | `%v` turns it into text; use `%w` to keep it detectable |

### 2.8 Practice

1. Create a `stack` with `Pop() (int, error)` that returns `ErrEmpty` when empty. Detect it with `errors.Is`.
2. Write a loop that reads from a `strings.Reader` until `io.EOF`, treating any other error as a failure.
3. Why does `errors.Is(err, fs.ErrNotExist)` work for an error returned by `os.Open`, while `err == fs.ErrNotExist` does not?

---

## 3. Custom error types

### 3.1 Why a custom type

A sentinel only says **what** happened. A custom error **type** can carry **data**: which field was invalid, which line failed, which HTTP status, what to retry. Any type with an `Error() string` method works.

```go
package main

import (
	"errors"
	"fmt"
)

type ValidationError struct {
	Field string
	Value any
	Rule  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s=%v: %s", e.Field, e.Value, e.Rule)
}

func checkAge(age int) error {
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Value: age, Rule: "must be between 0 and 150"}
	}
	return nil
}

func main() {
	err := checkAge(200)
	fmt.Println(err)

	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("field:", ve.Field, "| value:", ve.Value)
	}
}
```

Output:

```text
age=200: must be between 0 and 150
field: age | value: 200
```

### 3.2 Pointer or value receiver?

Both work, but you must be consistent: `errors.As` and type assertions must use the **same** form the function returns.

| Returned as | `Error` method on | Extract with |
| --- | --- | --- |
| `&MyErr{...}` (most common) | `*MyErr` | `var e *MyErr; errors.As(err, &e)` |
| `MyErr{...}` | `MyErr` | `var e MyErr; errors.As(err, &e)` |

Pointer receivers are the usual choice: they avoid copying, and two separately created errors are never accidentally equal.

```go
package main

import (
	"errors"
	"fmt"
)

type HTTPError struct{ Code int }

func (e *HTTPError) Error() string { return fmt.Sprintf("http %d", e.Code) }

func main() {
	var err error = &HTTPError{404}

	var byValue HTTPError // wrong form: the error is a *HTTPError
	// errors.As(err, &byValue) would PANIC here, because HTTPError (non-pointer)
	// does not implement error. go vet catches this.
	_ = byValue

	var byPtr *HTTPError
	fmt.Println(errors.As(err, &byPtr), byPtr.Code)

	// Plain type assertion: works only if err is not wrapped.
	if he, ok := err.(*HTTPError); ok {
		fmt.Println("assertion:", he.Code)
	}
}
```

Output:

```text
true 404
assertion: 404
```

### 3.3 Real example from the standard library: `*fs.PathError`

`os.Open` returns a `*fs.PathError` (also available as `os.PathError`) with three fields: the operation, the path and the underlying error.

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.ReadFile("missing.txt")

	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println("op:  ", pe.Op)
		fmt.Println("path:", pe.Path)
		fmt.Println("err: ", pe.Err)
	}
}
```

Output:

```text
op:   open
path: missing.txt
err:  no such file or directory
```

Other standard error types you will meet: `*strconv.NumError`, `*json.SyntaxError`, `*json.UnmarshalTypeError`, `*net.OpError`, `*url.Error`, `*exec.ExitError`.

### 3.4 Letting custom errors wrap a cause: `Unwrap`

If your error type holds an underlying error, add an `Unwrap() error` method. Then `errors.Is` and `errors.As` can see **through** your error to the cause.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

type ParseError struct {
	Line int
	Err  error // the cause
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e *ParseError) Unwrap() error { return e.Err }

func parseLines(lines []string) (int, error) {
	sum := 0
	for i, l := range lines {
		n, err := strconv.Atoi(l)
		if err != nil {
			return 0, &ParseError{Line: i + 1, Err: err}
		}
		sum += n
	}
	return sum, nil
}

func main() {
	_, err := parseLines([]string{"1", "2", "x3"})
	fmt.Println(err)

	var pe *ParseError
	if errors.As(err, &pe) {
		fmt.Println("bad line:", pe.Line)
	}

	// Thanks to Unwrap, we can also see the strconv details underneath.
	fmt.Println("syntax error?", errors.Is(err, strconv.ErrSyntax))
	var ne *strconv.NumError
	if errors.As(err, &ne) {
		fmt.Printf("input was %q\n", ne.Num)
	}
}
```

Output:

```text
line 3: strconv.Atoi: parsing "x3": invalid syntax
bad line: 3
syntax error? true
input was "x3"
```

### 3.5 Custom matching: an `Is` method

`errors.Is` compares with `==` by default. If you want a different notion of "same error", give your type an `Is(target error) bool` method.

```go
package main

import (
	"errors"
	"fmt"
)

type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("status %d", e.Code) }

// Is makes any *StatusError with the same Code match.
func (e *StatusError) Is(target error) bool {
	t, ok := target.(*StatusError)
	return ok && t.Code == e.Code
}

var ErrNotFound = &StatusError{404} // a "template" sentinel

func fetch() error { return fmt.Errorf("fetch /x: %w", &StatusError{404}) }

func main() {
	err := fetch()
	fmt.Println(errors.Is(err, ErrNotFound))       // true thanks to Is
	fmt.Println(errors.Is(err, &StatusError{500})) // false
}
```

Output:

```text
true
false
```

There is also an optional `As(target any) bool` method for custom `errors.As` behaviour. You will rarely need it.

### 3.6 Behaviour instead of types

Sometimes callers do not care about the **type**, only about a **property**: "is this temporary? should I retry?". Define a small interface for the property and check it with `errors.As` (it accepts interface targets too).

```go
package main

import (
	"errors"
	"fmt"
)

type temporary interface{ Temporary() bool }

type NetErr struct{ temp bool }

func (e *NetErr) Error() string   { return "network glitch" }
func (e *NetErr) Temporary() bool { return e.temp }

func shouldRetry(err error) bool {
	var t temporary
	return errors.As(err, &t) && t.Temporary()
}

func main() {
	fmt.Println(shouldRetry(fmt.Errorf("call api: %w", &NetErr{temp: true})))
	fmt.Println(shouldRetry(&NetErr{temp: false}))
	fmt.Println(shouldRetry(errors.New("bad request")))
}
```

Output:

```text
true
false
false
```

### 3.7 Sentinel or custom type? A decision table

| Caller needs to... | Use |
| --- | --- |
| Just print or log the error | `errors.New` / `fmt.Errorf` (no special type) |
| Detect one specific condition | a sentinel + `errors.Is` |
| Detect a condition **and** read details | a custom type + `errors.As` |
| Ask about a property (temporary, timeout) | a small interface + `errors.As` |

### 3.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Returning `*MyErr` as the function's result type | Return `error`, and return literal `nil` on success |
| `errors.As(err, &e)` where `e` is the wrong form (value vs pointer) | Match how the error is created; `go vet` warns |
| `errors.As(err, e)` (forgot `&`) | `errors.As` needs a **pointer** to the target; it panics otherwise |
| Custom type holds a cause but has no `Unwrap` | Add `Unwrap() error` so `Is` and `As` see through it |
| `Error()` method with a value receiver that formats `e` with `%v` | Infinite recursion; format the fields, not `e` itself |

### 3.9 Practice

1. Create `type RangeError struct{ Value, Min, Max int }` and use it in a function that validates a percentage.
2. Add an `Unwrap` method to a custom error and prove with `errors.Is` that the cause is visible.
3. Write a `NotFoundError{Resource, ID string}` and an `Is` method so that `errors.Is(err, &NotFoundError{})` matches any not-found error, whatever the resource.

---

## 4. Wrapping, errors.Is and errors.As

### 4.1 Why wrap

A low-level error like `no such file or directory` does not tell you **which** file or **why** the program needed it. Each layer adds context as the error travels up, and **wrapping** keeps the original error inside so code can still inspect it.

```text
main: start server: load config: open /etc/app.yaml: no such file or directory
 │        │              │                │
 │        │              │                └── os (the cause, *fs.PathError wrapping fs.ErrNotExist)
 │        │              └── config package
 │        └── server package
 └── main
```

### 4.2 `fmt.Errorf` with `%w` (Go 1.13+)

`%w` works like `%v` for the message, **and** records the argument as the wrapped cause.

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func loadConfig(path string) error {
	_, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	return nil
}

func startServer() error {
	if err := loadConfig("/etc/app.yaml"); err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	return nil
}

func main() {
	err := startServer()
	fmt.Println(err)

	// The cause is still detectable through two layers of wrapping.
	fmt.Println(errors.Is(err, fs.ErrNotExist))

	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println("missing file:", pe.Path)
	}
}
```

Output:

```text
start server: load config: open /etc/app.yaml: no such file or directory
true
missing file: /etc/app.yaml
```

### 4.3 `%w` vs `%v`

| Verb | Message | Cause can be inspected with `Is`/`As`? |
| --- | --- | --- |
| `%w` | includes the cause's text | **yes** |
| `%v` | includes the cause's text | **no**, it becomes plain text |

```go
package main

import (
	"errors"
	"fmt"
)

var ErrTimeout = errors.New("timeout")

func main() {
	wrapped := fmt.Errorf("query: %w", ErrTimeout)
	flattened := fmt.Errorf("query: %v", ErrTimeout)

	fmt.Println(wrapped, "|", flattened) // same text
	fmt.Println(errors.Is(wrapped, ErrTimeout))
	fmt.Println(errors.Is(flattened, ErrTimeout))
}
```

Output:

```text
query: timeout | query: timeout
true
false
```

**When to use `%v` on purpose:** wrapping makes the cause part of your API. If your package uses a database internally and you do not want callers to depend on database errors, use `%v` (or return your own sentinel) to hide that detail.

### 4.4 How `errors.Is` walks the chain

`errors.Is(err, target)` checks `err`, then `Unwrap(err)`, then `Unwrap` of that, and so on, until it finds a match or reaches `nil`. At each step a match is either `==` or the error's own `Is` method returning true.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrBase = errors.New("base")

func main() {
	e1 := fmt.Errorf("layer 1: %w", ErrBase)
	e2 := fmt.Errorf("layer 2: %w", e1)
	e3 := fmt.Errorf("layer 3: %w", e2)

	// Walk the chain by hand with errors.Unwrap.
	for e := error(e3); e != nil; e = errors.Unwrap(e) {
		fmt.Println("->", e)
	}

	fmt.Println(errors.Is(e3, ErrBase), errors.Is(e3, e1))
	fmt.Println(errors.Is(e1, e3)) // never upwards
}
```

Output:

```text
-> layer 3: layer 2: layer 1: base
-> layer 2: layer 1: base
-> layer 1: base
-> base
true true
false
```

### 4.5 `errors.As`: get a typed error out of the chain

`errors.As(err, &target)` finds the first error in the chain that can be assigned to `target`'s type, sets `target` to it, and returns `true`.

Rules:

- `target` must be a **non-nil pointer** to a type that implements `error`, or to any interface type. Otherwise `errors.As` **panics**.
- It stops at the **first** match.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.ParseInt("12a", 10, 64)
	err = fmt.Errorf("read age: %w", err)

	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		fmt.Println("func:", numErr.Func)
		fmt.Println("num: ", numErr.Num)
		fmt.Println("err: ", numErr.Err)
	}

	defer func() { fmt.Println("recovered:", recover()) }()
	errors.As(err, numErr) // not a pointer to a pointer: panics
}
```

Output:

```text
func: ParseInt
num:  12a
err:  invalid syntax
recovered: errors: *target must be interface or implement error
```

`go vet` reports the bad call above at build time, so you rarely hit the panic in practice.

### 4.6 `errors.AsType` (Go 1.26+)

Go 1.26 added a generic version that needs no target variable, returns the value directly and cannot panic from a bad target:

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("nope.txt")
	err = fmt.Errorf("init: %w", err)

	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("path:", pe.Path)
	}

	_, ok := errors.AsType[*os.SyscallError](err)
	fmt.Println("syscall error?", ok)
}
```

Output:

```text
path: nope.txt
syscall error? false
```

On Go 1.25 or older, use `errors.As` with a target variable.

### 4.7 Wrapping several errors: multiple `%w` and `errors.Join` (Go 1.20+)

Since Go 1.20 an error can wrap **more than one** error. Such an error has an `Unwrap() []error` method, and the errors form a **tree**. `errors.Is` and `errors.As` search the whole tree, depth-first.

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
	both := fmt.Errorf("backup failed: %w; also %w", ErrDisk, ErrNet)
	fmt.Println(both)
	fmt.Println(errors.Is(both, ErrDisk), errors.Is(both, ErrNet))

	joined := errors.Join(ErrDisk, fmt.Errorf("upload: %w", ErrNet))
	fmt.Println(joined)
	fmt.Println(errors.Is(joined, ErrNet))

	// errors.Unwrap only follows Unwrap() error, not Unwrap() []error.
	fmt.Println(errors.Unwrap(joined))

	// To get the list, assert to the interface yourself.
	if u, ok := joined.(interface{ Unwrap() []error }); ok {
		for _, e := range u.Unwrap() {
			fmt.Println(" -", e)
		}
	}
}
```

Output:

```text
backup failed: disk full; also network down
true true
disk full
upload: network down
true
<nil>
 - disk full
 - upload: network down
```

### 4.8 Edge cases you should know

```go
package main

import (
	"errors"
	"fmt"
)

var ErrX = errors.New("x")

func main() {
	// 1. Wrapping nil does NOT give nil. Always check err != nil first.
	e := fmt.Errorf("context: %w", nil)
	fmt.Println(e == nil, e)

	// 2. errors.Is with nil.
	fmt.Println(errors.Is(nil, nil), errors.Is(nil, ErrX), errors.Is(ErrX, nil))

	// 3. errors.Unwrap on an error that wraps nothing returns nil.
	fmt.Println(errors.Unwrap(ErrX))

	// 4. %w with a non-error argument: the message shows a bad verb.
	//    go vet reports this.
	bad := fmt.Errorf("oops: %w", "not an error")
	fmt.Println(bad, errors.Unwrap(bad))

	// 5. errors.Join with only nils is nil; nils inside are skipped.
	fmt.Println(errors.Join() == nil, errors.Join(nil, ErrX))
}
```

Output:

```text
false context: %!w(<nil>)
true false false
<nil>
oops: %!w(string=not an error) <nil>
true x
```

The first case is a classic bug:

```go
// WRONG: wraps even when err is nil, so the function always "fails".
return fmt.Errorf("save: %w", err)

// RIGHT
if err != nil {
	return fmt.Errorf("save: %w", err)
}
return nil
```

### 4.9 Writing good wrap messages

| Do | Don't |
| --- | --- |
| `fmt.Errorf("read config %q: %w", path, err)` | `fmt.Errorf("error reading config: %w", err)` ("error" is noise) |
| Describe what **this** function was doing | Repeat what the cause already says |
| Keep messages lowercase, no trailing `.` | `fmt.Errorf("Failed to open file.: %w", err)` |
| Wrap once per layer | Wrap the same error several times in one function |
| Put the cause **last**: `"...: %w"` | `"%w happened while..."` (reads badly when chained) |

### 4.10 Putting it all together

A small "repository" with a sentinel, a custom type and wrapping, and a caller that reacts to each kind of error differently.

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Field, Reason string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Reason }

type Store struct{ users map[int]string }

func (s *Store) Rename(id int, name string) error {
	if strings.TrimSpace(name) == "" {
		return &ValidationError{"name", "must not be empty"}
	}
	if _, ok := s.users[id]; !ok {
		return fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	s.users[id] = name
	return nil
}

func handle(s *Store, id int, name string) string {
	err := s.Rename(id, name)
	if err == nil {
		return "200 OK"
	}
	if errors.Is(err, ErrNotFound) {
		return "404 " + err.Error()
	}
	if ve, ok := errors.AsType[*ValidationError](err); ok {
		return "400 bad field " + ve.Field
	}
	return "500 internal error"
}

func main() {
	s := &Store{users: map[int]string{1: "ana"}}
	fmt.Println(handle(s, 1, "Ana"))
	fmt.Println(handle(s, 2, "Bo"))
	fmt.Println(handle(s, 1, "   "))
	fmt.Println(s.users)
}
```

Output:

```text
200 OK
404 user 2: not found
400 bad field name
map[1:Ana]
```

### 4.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| `fmt.Errorf("...: %w", err)` without checking `err != nil` | Check first; wrapping nil produces a non-nil error |
| Using `%v` and later wondering why `errors.Is` fails | Use `%w` when callers need to inspect the cause |
| `errors.As(err, myErr)` without `&` | Pass a pointer: `errors.As(err, &myErr)` |
| `errors.Unwrap` to look inside `errors.Join` | `Unwrap` returns nil for multi-errors; use `errors.Is`/`As` |
| Type-asserting `err.(*MyErr)` on a wrapped error | Use `errors.As` or `errors.AsType` |
| Wrapping and logging at every layer | Wrap on the way up, log once at the top |

### 4.12 Practice

1. Build a three-layer call chain (`main` → `service` → `repo`) where `repo` returns a sentinel. Wrap at each layer and detect the sentinel in `main`.
2. Change one `%w` to `%v` and observe what breaks.
3. Write a function that tries to delete five files and returns all failures with `errors.Join`. Then check whether any failure was `fs.ErrNotExist`.
4. Rewrite an `errors.As` call using `errors.AsType`.

---

## Summary

- Errors are ordinary values returned as the last result. `nil` means success. Check them right away with `if err != nil`.
- Create errors with `errors.New` and `fmt.Errorf`. Keep messages lowercase and full of context.
- A **sentinel** (`var ErrX = errors.New(...)`) marks a condition callers detect with `errors.Is`.
- A **custom error type** carries data. Extract it with `errors.As` or, on Go 1.26+, `errors.AsType`.
- Wrap with `%w` to add context and keep the cause. `errors.Is` and `errors.As` search the whole chain or tree.
- `errors.Join` and multiple `%w` (Go 1.20+) combine several errors.
- Never return a typed nil pointer as an `error`, never compare error strings, and never wrap a nil error.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You know when to choose a sentinel, a custom type, or a plain `fmt.Errorf`.
- [ ] You can explain the difference between `%w` and `%v`.
- [ ] You have solved the practice questions in each section.

---

[← 13.interfaces](../13.interfaces/README.md) | [↑ 01.basics](../README.md) | [15.packages-and-modules →](../15.packages-and-modules/README.md)
