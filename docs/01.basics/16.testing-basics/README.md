# Testing basics

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)
>
> All tests and outputs are checked with **Go 1.27**. Timings such as `0.003s` will differ on your machine. Features that need a newer Go are marked with the version that added them.

## Goal

Writing tests, table-driven tests, subtests and coverage.

## Contents

- [Quick reference](#quick-reference)
- [1. First test](#1-first-test)
  - [1.1 Go's testing tools are built in](#11-gos-testing-tools-are-built-in)
  - [1.2 The code under test](#12-the-code-under-test)
  - [1.3 The first test](#13-the-first-test)
  - [1.4 What a failure looks like](#14-what-a-failure-looks-like)
  - [1.5 The `*testing.T` methods you need](#15-the-testingt-methods-you-need)
  - [1.6 Writing good failure messages](#16-writing-good-failure-messages)
  - [1.7 Test caching](#17-test-caching)
  - [1.8 Black-box tests: `package mathx_test`](#18-black-box-tests-package-mathx_test)
  - [1.9 Example functions: tests that are also documentation](#19-example-functions-tests-that-are-also-documentation)
  - [1.10 Skipping tests and `-short`](#110-skipping-tests-and--short)
  - [1.11 Test data files](#111-test-data-files)
  - [1.12 Useful `go test` flags](#112-useful-go-test-flags)
  - [1.13 Common mistakes](#113-common-mistakes)
  - [1.14 Practice](#114-practice)
- [2. Table-driven tests](#2-table-driven-tests)
  - [2.1 The idea](#21-the-idea)
  - [2.2 Why tables are so good](#22-why-tables-are-so-good)
  - [2.3 Named cases with subtests](#23-named-cases-with-subtests)
  - [2.4 Choosing cases: an edge-case checklist](#24-choosing-cases-an-edge-case-checklist)
  - [2.5 Map-based tables](#25-map-based-tables)
  - [2.6 Comparing values that `==` cannot compare](#26-comparing-values-that--cannot-compare)
  - [2.7 Testing errors in a table](#27-testing-errors-in-a-table)
  - [2.8 Common mistakes](#28-common-mistakes)
  - [2.9 Practice](#29-practice)
- [3. Subtests and helpers](#3-subtests-and-helpers)
  - [3.1 `t.Run`](#31-trun)
  - [3.2 Test helpers and `t.Helper()`](#32-test-helpers-and-thelper)
  - [3.3 Setup and teardown with `t.Cleanup` and `t.TempDir`](#33-setup-and-teardown-with-tcleanup-and-ttempdir)
  - [3.4 Parallel tests](#34-parallel-tests)
  - [3.5 Never call `t.Fatal` from another goroutine](#35-never-call-tfatal-from-another-goroutine)
  - [3.6 Testing output and `main`](#36-testing-output-and-main)
  - [3.7 Fakes through interfaces](#37-fakes-through-interfaces)
  - [3.8 Common mistakes](#38-common-mistakes)
  - [3.9 Practice](#39-practice)
- [4. Coverage](#4-coverage)
  - [4.1 What coverage measures](#41-what-coverage-measures)
  - [4.2 Coverage per function](#42-coverage-per-function)
  - [4.3 The HTML report](#43-the-html-report)
  - [4.4 Coverage modes](#44-coverage-modes)
  - [4.5 Coverage across packages](#45-coverage-across-packages)
  - [4.6 What coverage does **not** tell you](#46-what-coverage-does-not-tell-you)
  - [4.7 How much coverage is enough?](#47-how-much-coverage-is-enough)
  - [4.8 Beyond the basics](#48-beyond-the-basics)
  - [4.9 Common mistakes](#49-common-mistakes)
  - [4.10 Practice](#410-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Do |
| --- | --- |
| Write a test | file `x_test.go`, function `func TestXxx(t *testing.T)` |
| Run tests in the current package | `go test` |
| Run all tests in the module | `go test ./...` |
| See every test name and log | `go test -v ./...` |
| Run some tests by name | `go test -run 'TestReverse' ./...` (a regular expression) |
| Run one subtest | `go test -run 'TestReverse/unicode' ./...` |
| Report a failure and continue | `t.Errorf("got %v; want %v", got, want)` |
| Report a failure and stop this test | `t.Fatalf(...)` |
| Make a helper report the caller's line | `t.Helper()` as its first line |
| Disable the test cache | `go test -count=1 ./...` |
| Find data races | `go test -race ./...` |
| Show coverage | `go test -cover ./...` |
| Coverage per function / as HTML | `go test -coverprofile=c.out ./... && go tool cover -func=c.out` (or `-html=c.out`) |

---

## 1. First test

### 1.1 Go's testing tools are built in

You do not need a framework. Go ships with:

- the `testing` package, which you import in test files, and
- the `go test` command, which finds, builds and runs tests.

The rules:

| Rule | Example |
| --- | --- |
| Test files end in `_test.go` | `mathx_test.go` |
| They are only compiled by `go test`, never into your program | |
| A test is a function named `Test` + a name starting with an upper-case letter (or `_` or a digit) | `TestAdd`, `TestAdd_Negative` |
| It takes exactly one parameter, `t *testing.T`, and returns nothing | `func TestAdd(t *testing.T)` |
| A test **passes** unless it calls a failing method (`Error`, `Fatal`, ...) or panics | |

`Testadd` (lower-case `a` after `Test`) is **not** a test; `go vet` warns about it.

### 1.2 The code under test

We will test this small package. Layout:

```text
learn/
├── go.mod              module example.com/learn
└── mathx/
    ├── mathx.go
    └── mathx_test.go
```

`mathx/mathx.go`:

```go
// Package mathx has small helpers used to learn testing.
package mathx

import "errors"

// ErrDivByZero is returned by Divide when b is zero.
var ErrDivByZero = errors.New("division by zero")

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}

// Divide returns a / b, or ErrDivByZero.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

// Abs returns the absolute value of n.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
```

### 1.3 The first test

`mathx/mathx_test.go`:

```go
package mathx

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d; want %d", got, want)
	}
}
```

Run it from the module root:

```bash
go test ./mathx
```

```text
ok  	example.com/learn/mathx	0.003s
```

With `-v` (verbose) you see each test:

```bash
go test -v ./mathx
```

```text
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
PASS
ok  	example.com/learn/mathx	0.003s
```

Notice there is **no assert library**. A test is ordinary Go: compute `got`, compare with `want`, report if they differ.

### 1.4 What a failure looks like

Here `Add` has a bug (it subtracts):

```go
package fail

import "testing"

func TestAdd(t *testing.T) {
	t.Log("checking 2 + 3")
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d; want 5", got)
	}
	if got := Add(0, 0); got != 0 {
		t.Errorf("Add(0, 0) = %d; want 0", got)
	}
	if got := Add(1, 1); got != 2 {
		t.Fatalf("Add(1, 1) = %d; want 2", got) // stops this test here
	}
	t.Log("never printed")
}

func TestAddZero(t *testing.T) {
	if got := Add(7, 0); got != 7 {
		t.Errorf("Add(7, 0) = %d; want 7", got)
	}
}
```

```bash
go test ./fail
```

```text
--- FAIL: TestAdd (0.00s)
    fail_test.go:6: checking 2 + 3
    fail_test.go:8: Add(2, 3) = -1; want 5
    fail_test.go:14: Add(1, 1) = 0; want 2
FAIL
FAIL	example.com/learn/fail	0.003s
FAIL
```

What to notice:

- Each message has the **file and line** where it was reported.
- `t.Errorf` on line 8 marked the test failed but the test **kept running**, so line 14 was also checked.
- `t.Fatalf` on line 14 **stopped** `TestAdd`: "never printed" was not printed.
- `t.Log` output appears only for **failing** tests (or always with `-v`).
- `TestAddZero` passed (`7 - 0 == 7`), so it is not listed without `-v`. A passing test does not prove the code is correct.
- `go test` exits with status 1, which makes CI jobs fail.

### 1.5 The `*testing.T` methods you need

| Method | Effect |
| --- | --- |
| `t.Error(args...)` / `t.Errorf(format, args...)` | log a message, mark failed, **continue** |
| `t.Fatal(args...)` / `t.Fatalf(format, args...)` | log, mark failed, **stop this test now** (`runtime.Goexit`) |
| `t.Log` / `t.Logf` | log a message (shown on failure or with `-v`) |
| `t.Fail()` / `t.FailNow()` | mark failed without a message (and stop) |
| `t.Failed()` | has this test failed so far? |
| `t.Skip` / `t.Skipf` / `t.SkipNow()` | stop and mark the test **skipped** |
| `t.Helper()` | mark the calling function as a helper (section 3) |
| `t.Run(name, func)` | run a subtest (section 3) |
| `t.Parallel()` | run in parallel with other parallel tests (section 3) |
| `t.Cleanup(func)` | register a function to run when the test ends |
| `t.TempDir()` | a fresh temporary directory, deleted automatically |
| `t.Setenv(key, value)` | set an environment variable for this test only |
| `t.Name()` | the test's full name, e.g. `TestReverse/unicode` |
| `t.Context()` | a context cancelled just before cleanup runs (**Go 1.24+**) |
| `t.Chdir(dir)` | change directory for this test only (**Go 1.24+**) |
| `t.Output()` | an `io.Writer` whose lines go to the test log (**Go 1.25+**) |
| `t.Attr(key, value)` | attach a key/value to the test output (**Go 1.25+**) |
| `t.ArtifactDir()` | a directory to save output files for inspection (**Go 1.26+**) |

**When to use Error vs Fatal:** use `Fatal` when continuing makes no sense, typically when a setup step failed or a value you are about to use is invalid (for example `err != nil` and the result is needed next). Otherwise use `Error`, so one run shows you **all** the problems.

```go
func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil || got != 5 {
		t.Fatalf("Divide(10, 2) = %d, %v; want 5, nil", got, err)
	}
	if _, err := Divide(1, 0); !errors.Is(err, ErrDivByZero) {
		t.Errorf("Divide(1, 0) error = %v; want ErrDivByZero", err)
	}
}
```

### 1.6 Writing good failure messages

A failure message should let you fix the bug **without opening the test file**. The Go convention:

```text
FunctionName(inputs) = got; want want
```

| Weak | Strong |
| --- | --- |
| `t.Error("wrong")` | `t.Errorf("Add(2, 3) = %d; want 5", got)` |
| `t.Errorf("expected %d got %d", want, got)` | put **got before want**, and include the input |
| `t.Errorf("%v", got)` for strings | use `%q` so empty strings and spaces are visible |

### 1.7 Test caching

`go test` caches **successful** results of package-list runs (`go test ./...`, `go test ./mathx`). If neither the code nor the test changed, it prints `(cached)` instead of rerunning:

```text
ok  	example.com/learn/mathx	(cached)
```

To force a rerun, use `-count=1`. Tests that read environment variables or files are re-run when those change, as long as they read them through the `os` package. Plain `go test` (no package arguments) never caches.

### 1.8 Black-box tests: `package mathx_test`

A test file can declare either package:

| Package clause | Can see | Use for |
| --- | --- | --- |
| `package mathx` | everything, including unexported names | **white-box** tests of internal helpers |
| `package mathx_test` | only exported names, like a real user | **black-box** tests of the public API; also breaks import cycles in tests |

Both kinds may live in the same directory. The `_test` package must import the package under test normally.

### 1.9 Example functions: tests that are also documentation

A function named `Example`, `ExampleXxx` or `ExampleType_Method` with an `// Output:` comment is **run by `go test`**, and its printed output must match the comment exactly. It also appears in the package's documentation on pkg.go.dev.

`mathx/example_test.go`:

```go
package mathx_test

import (
	"fmt"

	"example.com/learn/mathx"
)

func ExampleAdd() {
	fmt.Println(mathx.Add(2, 3))
	// Output: 5
}

func ExampleDivide() {
	q, err := mathx.Divide(10, 3)
	fmt.Println(q, err)

	_, err = mathx.Divide(1, 0)
	fmt.Println(err)
	// Output:
	// 3 <nil>
	// division by zero
}
```

```text
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
=== RUN   ExampleAdd
--- PASS: ExampleAdd (0.00s)
=== RUN   ExampleDivide
--- PASS: ExampleDivide (0.00s)
PASS
ok  	example.com/learn/mathx	0.004s
```

If the output does not match (say the comment said `// Output: 6`):

```text
--- FAIL: ExampleAdd (0.00s)
got:
5
want:
6
FAIL
```

Rules: an example **without** an `// Output:` comment is compiled but **not run**. Use `// Unordered output:` when lines may come in any order (for example from a map).

### 1.10 Skipping tests and `-short`

```go
func TestSlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow test in -short mode")
	}
	// ... slow work ...
}
```

```bash
go test -v -short -run TestSlow ./sub
```

```text
=== RUN   TestSlow
    sub_test.go:24: skipping slow test in -short mode
--- SKIP: TestSlow (0.00s)
PASS
```

### 1.11 Test data files

Put input files for tests in a directory named **`testdata`** next to the test. The go tool ignores it when building, and `go test` runs with the **package directory** as the working directory, so a relative path works:

```go
data, err := os.ReadFile("testdata/input.txt")
if err != nil {
	t.Fatal(err)
}
```

For files a test **creates**, use `t.TempDir()`; it is deleted automatically.

### 1.12 Useful `go test` flags

| Flag | Effect |
| --- | --- |
| `-v` | verbose: every test name and all logs |
| `-run regexp` | run only tests (and examples) whose names match |
| `-skip regexp` | skip matching tests (Go 1.20+) |
| `-count=n` | run each test n times; `-count=1` disables caching |
| `-failfast` | stop after the first failing test |
| `-short` | sets `testing.Short()` to true |
| `-race` | enable the data race detector |
| `-shuffle=on` | run tests in random order to find hidden dependencies between them |
| `-timeout 30s` | panic if tests run longer (default 10m) |
| `-json` | machine-readable output for tools |
| `-cover`, `-coverprofile` | coverage (section 4) |

`go test` also runs a subset of **`go vet`** checks before testing. A vet failure fails the test run.

### 1.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| File named `mathx_tests.go` or `test_mathx.go` | It must end in `_test.go` |
| `func testAdd(t *testing.T)` or `func TestAdd()` | `func TestAdd(t *testing.T)`, capital T in Test and in the name |
| Using `t.Fatal` everywhere | Prefer `t.Error` so one run shows all failures |
| `got` and `want` swapped in the message | Always `got ...; want ...` |
| Tests that depend on each other or on order | Each test sets up its own state; try `-shuffle=on` |
| Tests that hit the real network, clock or disk | Use interfaces and fakes (section 3.7), `t.TempDir()` |
| Thinking `(cached)` means the test did not run before | It ran before with the same inputs; use `-count=1` to force |

### 1.14 Practice

1. Create the `mathx` package and its test. Run `go test -v`.
2. Introduce a bug in `Add` and read the failure message. Then fix it.
3. Write `TestDivide` and `TestAbs` covering negative numbers, zero and the error case.
4. Write an `ExampleAbs` function with an `// Output:` comment.

---

## 2. Table-driven tests

### 2.1 The idea

Most tests repeat the same steps with different inputs: call the function, compare. Instead of copying code, put the cases in a **table** (a slice of structs) and loop over it. This is the most common style of Go test.

```go
func TestGrade(t *testing.T) {
	tests := []struct {
		score   int
		want    string
		wantErr error
	}{
		{100, "A", nil},
		{90, "A", nil},
		{89, "B", nil},
		{80, "B", nil},
		{79, "C", nil},
		{60, "D", nil},
		{59, "F", nil},
		{0, "F", nil},
		{-1, "", ErrOutOfRange},
		{101, "", ErrOutOfRange},
	}
	for _, tc := range tests {
		got, err := Grade(tc.score)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("Grade(%d) error = %v; want %v", tc.score, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("Grade(%d) = %q; want %q", tc.score, got, tc.want)
		}
	}
}
```

The code under test, in `strx/strx.go`:

```go
// Package strx has string helpers used to learn table-driven tests.
package strx

import (
	"errors"
	"strings"
	"unicode"
)

// Reverse returns s with its runes in reverse order.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// IsPalindrome reports whether s reads the same forwards and backwards,
// ignoring case, spaces and punctuation.
func IsPalindrome(s string) bool {
	var letters []rune
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters = append(letters, r)
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}

// ErrOutOfRange is returned by Grade for scores outside 0..100.
var ErrOutOfRange = errors.New("score out of range")

// Grade converts a score from 0 to 100 into a letter grade.
func Grade(score int) (string, error) {
	switch {
	case score < 0 || score > 100:
		return "", ErrOutOfRange
	case score >= 90:
		return "A", nil
	case score >= 80:
		return "B", nil
	case score >= 70:
		return "C", nil
	case score >= 60:
		return "D", nil
	default:
		return "F", nil
	}
}
```

### 2.2 Why tables are so good

| Benefit | Explanation |
| --- | --- |
| Adding a case is one line | so people actually add edge cases |
| The cases are easy to review | the table reads like a specification |
| One place for the comparison logic | fixes and better messages apply to every case |
| Works perfectly with subtests | named, individually runnable cases (2.3) |

### 2.3 Named cases with subtests

Give each case a `name` and run it with `t.Run`. Now each case is a separate subtest that you can run alone, and a failure tells you which case broke.

```go
func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single rune", "a", "a"},
		{"ascii", "hello", "olleh"},
		{"palindrome", "racecar", "racecar"},
		{"unicode", "héllo, 世界", "界世 ,olléh"},
		{"spaces kept", " ab ", " ba "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Reverse(tc.in)
			if got != tc.want {
				t.Errorf("Reverse(%q) = %q; want %q", tc.in, got, tc.want)
			}
		})
	}
}
```

```bash
go test -v -run TestReverse ./strx
```

```text
=== RUN   TestReverse
=== RUN   TestReverse/empty
=== RUN   TestReverse/single_rune
=== RUN   TestReverse/ascii
=== RUN   TestReverse/palindrome
=== RUN   TestReverse/unicode
=== RUN   TestReverse/spaces_kept
--- PASS: TestReverse (0.00s)
    --- PASS: TestReverse/empty (0.00s)
    --- PASS: TestReverse/single_rune (0.00s)
    --- PASS: TestReverse/ascii (0.00s)
    --- PASS: TestReverse/palindrome (0.00s)
    --- PASS: TestReverse/unicode (0.00s)
    --- PASS: TestReverse/spaces_kept (0.00s)
PASS
ok  	example.com/learn/strx	0.003s
```

Spaces in subtest names become underscores (`single rune` → `single_rune`).

If `Reverse` had a bug, for example reversing **bytes** instead of runes, only the Unicode case fails, and the message shows exactly why:

```text
--- FAIL: TestReverse (0.00s)
    --- FAIL: TestReverse/unicode (0.00s)
        strx_test.go:25: Reverse("héllo, 世界") = "\x8c\x95疸\xe4 ,oll\xa9\xc3h"; want "界世 ,olléh"
FAIL
FAIL	example.com/learn/strx	0.012s
FAIL
```

This is why good tables include **edge cases**, not only the "normal" input.

### 2.4 Choosing cases: an edge-case checklist

| Input kind | Cases to consider |
| --- | --- |
| numbers | `0`, `1`, `-1`, the boundaries (`89`/`90`), `math.MaxInt`, `math.MinInt` |
| strings | `""`, one character, spaces only, Unicode, very long |
| slices and maps | `nil`, empty, one element, many, duplicates |
| errors | every error path, not only the happy path |
| boundaries | the values exactly on, just below and just above each limit |

### 2.5 Map-based tables

You can also use a `map[string]struct{...}`, keyed by the case name:

```go
func TestIsPalindrome(t *testing.T) {
	tests := map[string]struct {
		in   string
		want bool
	}{
		"empty":          {"", true},
		"one letter":     {"x", true},
		"simple":         {"level", true},
		"mixed case":     {"Level", true},
		"sentence":       {"A man, a plan, a canal: Panama", true},
		"not palindrome": {"golang", false},
		"digits":         {"12321", true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := IsPalindrome(tc.in); got != tc.want {
				t.Errorf("IsPalindrome(%q) = %v; want %v", tc.in, got, tc.want)
			}
		})
	}
}
```

| Slice table | Map table |
| --- | --- |
| cases run in the order written | cases run in **random** order (map iteration), which finds hidden dependencies |
| duplicate names are possible | duplicate names are a **compile error** in a map literal |

Both are fine. Slices are more common.

### 2.6 Comparing values that `==` cannot compare

`==` does not work on slices, maps and funcs, and on structs containing them. Use:

| Comparing | Use |
| --- | --- |
| two slices of comparable elements | `slices.Equal(got, want)` (Go 1.21+) |
| two maps | `maps.Equal(got, want)` (Go 1.21+) |
| anything else, nested | `reflect.DeepEqual(got, want)` |
| floats | a tolerance: `math.Abs(got-want) < 1e-9` |
| errors | `errors.Is(err, want)` (and `errors.As` for types) |

```go
package mathx

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestComparisons(t *testing.T) {
	gotS := []int{1, 2, 3}
	if !slices.Equal(gotS, []int{1, 2, 3}) {
		t.Errorf("slice = %v; want [1 2 3]", gotS)
	}

	gotM := map[string]int{"a": 1}
	if !maps.Equal(gotM, map[string]int{"a": 1}) {
		t.Errorf("map = %v; want map[a:1]", gotM)
	}

	type pair struct {
		Tags []string
	}
	if !reflect.DeepEqual(pair{[]string{"x"}}, pair{[]string{"x"}}) {
		t.Error("structs with slices should be deeply equal")
	}

	// 0.1 + 0.2 is not exactly 0.3 in floating point.
	sum := 0.1 + 0.2
	if math.Abs(sum-0.3) > 1e-9 {
		t.Errorf("0.1 + 0.2 = %v; want about 0.3", sum)
	}
}
```

**Gotcha:** `reflect.DeepEqual` treats a `nil` slice and an **empty** slice as **different**, while `slices.Equal` treats them as equal. Pick the one that matches what you mean.

### 2.7 Testing errors in a table

Two common styles:

```go
// Style 1: a specific error to match with errors.Is (nil = no error expected)
{score: -1, wantErr: ErrOutOfRange},

// Style 2: just "should it fail?"
{in: "abc", wantErr: true},
...
got, err := Parse(tc.in)
if (err != nil) != tc.wantErr {
	t.Fatalf("Parse(%q) error = %v; wantErr %v", tc.in, err, tc.wantErr)
}
```

Style 1 is more precise. Never compare `err.Error()` strings unless you are testing the message itself.

### 2.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Cases without names, so failures say "case 7 failed" | Add a `name` field, or include the input in the message |
| Only "happy path" cases | Use the edge-case checklist (2.4) |
| `==` on slices (compile error) or comparing floats exactly | `slices.Equal`, `reflect.DeepEqual`, a tolerance |
| `t.Fatal` inside the loop **without** subtests | It stops the whole table; use `t.Error` + `continue`, or subtests |
| Logic (ifs) inside the table loop that depends on the case | Split into separate tests; the loop body should be the same for every case |

### 2.9 Practice

1. Convert the three `if` checks of your first `TestAdd` into a table.
2. Write a table test for `Abs` including `math.MinInt`. What does `Abs(math.MinInt)` return, and why?
3. Write a table test for a `func Split(s, sep string) []string` wrapper, comparing with `slices.Equal`, including the empty string.

---

## 3. Subtests and helpers

### 3.1 `t.Run`

`t.Run(name, func(t *testing.T) {...})` runs a **subtest** with its own `*testing.T`. You saw it in tables; it is also useful for grouping steps of one scenario.

Key facts:

| Fact | Detail |
| --- | --- |
| Full name | `Parent/child`, spaces become `_` |
| Select with `-run` | `-run 'TestReverse/unicode'`, each `/`-separated part is its own regexp |
| `t.Fatal` in a subtest | stops **only that subtest**; the parent and other subtests continue |
| Parent result | the parent fails if any subtest fails |
| Return value | `t.Run` returns `false` if the subtest failed |
| Nesting | subtests can have subtests |

```go
func TestStops(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		t.Fatal("stop only this subtest")
	})
	t.Run("second", func(t *testing.T) {
		t.Log("still runs")
	})
	t.Log("parent continues")
}
```

```text
=== RUN   TestStops
=== RUN   TestStops/first
    sub_test.go:7: stop only this subtest
=== RUN   TestStops/second
    sub_test.go:10: still runs
=== NAME  TestStops
    sub_test.go:12: parent continues
--- FAIL: TestStops (0.00s)
    --- FAIL: TestStops/first (0.00s)
    --- PASS: TestStops/second (0.00s)
```

**Important:** inside the subtest's function, always use the **inner** `t` (the parameter), not the outer one. Calling the outer `t.Fatal` from inside a subtest is a bug.

Matching with `-run` uses regular expressions per level. To match exactly one subtest, anchor it:

```bash
go test -v -run 'TestGreet/^12:00$' ./greet
```

### 3.2 Test helpers and `t.Helper()`

When you repeat the same check in many tests, move it into a helper function. Call **`t.Helper()`** first in the helper, so failures are reported at the **caller's** line, which is the line you care about.

```go
func assertEqualNoHelper(t *testing.T, got, want int) {
	if got != want {
		t.Errorf("got %d; want %d", got, want)
	}
}

func assertEqual(t *testing.T, got, want int) {
	t.Helper() // report the CALLER's line on failure
	if got != want {
		t.Errorf("got %d; want %d", got, want)
	}
}

func TestDouble(t *testing.T) {
	assertEqualNoHelper(t, Double(2), 4) // line 19
	assertEqual(t, Double(2), 4)         // line 20
}
```

With a buggy `Double`:

```text
--- FAIL: TestDouble (0.00s)
    helper_test.go:7: got 6; want 4
    helper_test.go:20: got 6; want 4
```

Without `t.Helper()` the report points at line 7, inside the helper, which is the same for every caller and tells you nothing. With it, the report points at line 20.

Helpers that do **setup** commonly call `t.Fatal` on failure, so tests stay short:

```go
func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}
```

Since generics (Go 1.18) a single helper can handle many types:

```go
func assertEq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v; want %v", got, want)
	}
}
```

### 3.3 Setup and teardown with `t.Cleanup` and `t.TempDir`

`t.Cleanup(f)` registers `f` to run when the test (and all its subtests) finishes, **even if the test fails or calls `Fatal`**. Several cleanups run in **last-in, first-out** order, like `defer`. Unlike `defer`, a helper can register cleanup on behalf of the test that called it.

```go
func TestCleanup(t *testing.T) {
	t.Cleanup(func() { t.Log("cleanup 1 (registered first, runs last)") })
	t.Cleanup(func() { t.Log("cleanup 2 (registered last, runs first)") })
	dir := t.TempDir()
	t.Log("temp dir exists:", dir != "")
}
```

```text
=== RUN   TestCleanup
    sub_test.go:19: temp dir exists: true
    sub_test.go:17: cleanup 2 (registered last, runs first)
    sub_test.go:16: cleanup 1 (registered first, runs last)
--- PASS: TestCleanup (0.00s)
```

A typical helper that creates a resource and cleans it up:

```go
func newTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
```

For setup shared by **every** test in a package, there is `func TestMain(m *testing.M)`. You rarely need it; per-test helpers are clearer.

```go
func TestMain(m *testing.M) {
	// setup for the whole package
	code := m.Run() // runs all tests
	// teardown
	os.Exit(code)
}
```

### 3.4 Parallel tests

`t.Parallel()` tells the runner this test can run at the same time as other parallel tests. The runner **pauses** it, finishes the sequential tests at that level, then runs all paused ones together (up to `-parallel n`, default `GOMAXPROCS`).

```go
for _, tc := range tests {
	t.Run(fmt.Sprintf("%02d:00", tc.hour), func(t *testing.T) {
		t.Parallel()
		// uses tc
	})
}
```

| Rule | Why |
| --- | --- |
| Since **Go 1.22** each loop iteration has its own `tc`, so capturing it in a parallel subtest is safe | Before 1.22 you had to write `tc := tc` first, or all subtests saw the last case |
| Parallel tests must not share **mutable** state without locks | run with `-race` to check |
| `t.Setenv` and `t.Chdir` cannot be used in parallel tests | they change the whole process |
| A parent's `t.Cleanup` runs after **all** its parallel subtests finish | a plain `defer` in the parent would run too early |

The output order of parallel subtests varies from run to run.

### 3.5 Never call `t.Fatal` from another goroutine

`t.FailNow`, `t.Fatal` and `t.Skip` must be called from the goroutine running the test. From a goroutine you started yourself, use `t.Error` and return, or send the error back over a channel. `go vet` warns about this.

### 3.6 Testing output and `main`

Functions that write output are easy to test if they take an `io.Writer` (see [13.interfaces](../13.interfaces/README.md#54-iowriter)):

```go
func Report(w io.Writer, items []string) { ... }

func TestReport(t *testing.T) {
	var buf bytes.Buffer
	Report(&buf, []string{"a"})
	if got, want := buf.String(), "1 items\n  1. a\n"; got != want {
		t.Errorf("Report() wrote %q; want %q", got, want)
	}
}
```

Keep `main` tiny: parse flags, call `run(args, stdin, stdout) error`, and test `run`. The projects in [17.projects](../17.projects/README.md) use exactly this pattern.

### 3.7 Fakes through interfaces

Code that depends on the clock, the network or a database is hard to test. Put the dependency behind a small **interface** and give the test a **fake**.

`greet/greet.go`:

```go
// Package greet says hello depending on the time of day.
package greet

import "time"

// Clock tells the current time. Production code uses realClock;
// tests use a fake.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// Greeter builds greetings.
type Greeter struct {
	clock Clock
}

// New returns a Greeter that uses the real clock.
func New() *Greeter { return &Greeter{clock: realClock{}} }

// Greet returns a greeting for name based on the hour.
func (g *Greeter) Greet(name string) string {
	h := g.clock.Now().Hour()
	switch {
	case h < 12:
		return "Good morning, " + name
	case h < 18:
		return "Good afternoon, " + name
	default:
		return "Good evening, " + name
	}
}
```

`greet/greet_test.go`:

```go
package greet

import (
	"fmt"
	"testing"
	"time"
)

// fakeClock always returns the same time.
type fakeClock struct{ t time.Time }

func (f fakeClock) Now() time.Time { return f.t }

func at(hour int) Clock {
	return fakeClock{time.Date(2026, 1, 1, hour, 0, 0, 0, time.UTC)}
}

func TestGreet(t *testing.T) {
	tests := []struct {
		hour int
		want string
	}{
		{0, "Good morning, Ana"},
		{11, "Good morning, Ana"},
		{12, "Good afternoon, Ana"},
		{17, "Good afternoon, Ana"},
		{18, "Good evening, Ana"},
		{23, "Good evening, Ana"},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%02d:00", tc.hour), func(t *testing.T) {
			t.Parallel() // safe: each subtest has its own tc (Go 1.22+ loop variables)
			g := &Greeter{clock: at(tc.hour)}
			if got := g.Greet("Ana"); got != tc.want {
				t.Errorf("hour %d: got %q; want %q", tc.hour, got, tc.want)
			}
		})
	}
}
```

The test is fast, never flaky, and checks the exact boundaries (11/12, 17/18), which a test using the real clock could never do reliably.

### 3.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using the outer `t` inside `t.Run` | Use the subtest's own `t` parameter |
| Forgetting `t.Helper()` in helpers | Add it as the first line |
| `defer` for cleanup in a parent with parallel subtests | Use `t.Cleanup` |
| Writing `tc := tc` in new code | Not needed with `go 1.22` or later in `go.mod` |
| Shared mutable variables between parallel tests | Give each test its own data; run `-race` |
| `t.Fatal` in a goroutine | `t.Error` + return, or report through a channel |

### 3.9 Practice

1. Rewrite `TestGrade` (2.1) with named subtests, and run just one of them with `-run`.
2. Write a generic helper `assertEq` and use it in three tests. Break a test and check the reported line.
3. Write a function `WriteGreeting(w io.Writer, name string)` and test it with a `bytes.Buffer`.
4. Add a `Clock` to a function of your own and test a time-dependent rule with a fake.

---

## 4. Coverage

### 4.1 What coverage measures

**Statement coverage** is the percentage of statements in your package that ran at least once during the tests. It shows you **which code no test touches**.

```bash
go test -cover ./mathx
```

With only `TestAdd`:

```text
ok  	example.com/learn/mathx	0.010s	coverage: 14.3% of statements
```

After adding `TestDivide` and `TestAbs` (section 1.5):

```text
ok  	example.com/learn/mathx	0.008s	coverage: 100.0% of statements
```

### 4.2 Coverage per function

Write a **profile** and inspect it:

```bash
go test -coverprofile=cover.out ./greet
go tool cover -func=cover.out
```

```text
example.com/learn/greet/greet.go:14:	Now		0.0%
example.com/learn/greet/greet.go:22:	New		0.0%
example.com/learn/greet/greet.go:25:	Greet		100.0%
total:					(statements)	71.4%
```

This tells us the fake-clock tests (3.7) never touched `New` and the real clock. That is a deliberate trade-off here, and the report makes it visible.

### 4.3 The HTML report

```bash
go tool cover -html=cover.out
```

opens a browser page with your source code coloured: **green** for covered statements, **red** for statements no test ran, grey for lines that are not statements. Use `-o cover.html` to write the file instead of opening it.

This is the most useful view: look at the red lines and ask "is this an important path I forgot to test?".

### 4.4 Coverage modes

| `-covermode` | Records | Use |
| --- | --- | --- |
| `set` (default) | did each statement run? | everyday use |
| `count` | how many times each statement ran | finding hot paths in tests |
| `atomic` | like `count`, safe for concurrent tests | the default when `-race` is on |

A profile is plain text. Each line is `file:startLine.startCol,endLine.endCol numStatements count`:

```text
mode: count
example.com/learn/mathx/mathx.go:11.2,12.1 1 2
example.com/learn/mathx/mathx.go:16.2,16.12 1 4
example.com/learn/mathx/mathx.go:17.3,18.1 1 2
```

### 4.5 Coverage across packages

| Command | Effect |
| --- | --- |
| `go test -cover ./...` | coverage for each package, from its own tests only |
| `go test -coverpkg=./... -coverprofile=c.out ./...` | count coverage of **all** packages from **all** tests (e.g. code exercised by another package's tests) |
| `go build -cover` + `GOCOVERDIR` | coverage of a real program run, e.g. integration tests (Go 1.20+) |

Packages with no test files are reported as well, typically with `coverage: 0.0% of statements`, so untested packages stand out.

### 4.6 What coverage does **not** tell you

| Limitation | Example |
| --- | --- |
| A covered line may not be **checked** | a test that calls `Add(2, 3)` and asserts nothing still gives 100% |
| It does not count **branch conditions** separately | in `if a \|\| b`, covering the line does not mean both `a` and `b` were tried |
| It does not cover **missing code** | a function that forgot to handle negative numbers can be 100% covered |
| Edge cases are not "statements" | `Abs(math.MinInt)` runs the same lines as `Abs(-3)` |

The `fail` package from section 1.4 shows this clearly: its buggy `Add` has **100%** coverage, yet the tests fail. And the bug would have gone unnoticed with a test that only checked `Add(7, 0)`.

### 4.7 How much coverage is enough?

There is no magic number. Practical guidance:

- **Look at what is not covered**, not just the percentage. Error handling and boundary branches matter most.
- 70 to 90% is common for well-tested business logic. 100% is often not worth the cost (for example trivial `main` wiring).
- A drop in coverage in a pull request is a good signal to ask "where are the tests for the new code?".
- Never write tests that only exist to raise the number.

### 4.8 Beyond the basics

You will meet these in later parts:

| Tool | What it does |
| --- | --- |
| Benchmarks: `func BenchmarkX(b *testing.B)` with `for b.Loop() { ... }` (**Go 1.24+**), run with `go test -bench=.` | measure speed and allocations |
| Fuzzing: `func FuzzX(f *testing.F)`, run with `go test -fuzz=FuzzX` (Go 1.18+) | generate random inputs to find crashes |
| `testing/synctest` (**Go 1.25+**) | test concurrent code with a fake clock |
| `-race` | detect data races |

### 4.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Chasing 100% with assertion-free tests | Every test must check results |
| Only looking at the total | Use `-func` or `-html` to see what is missing |
| Expecting `-cover` to include code tested from other packages | Use `-coverpkg` |
| Committing `cover.out` | Add it to `.gitignore` |

### 4.10 Practice

1. Run `go test -cover` on `mathx` with only `TestAdd`, then add tests until it reports 100%.
2. Open the HTML report for `greet` and find the red lines.
3. Write a test for `Abs` that gives 100% coverage but would not catch a bug where `Abs(-3)` returns `-3`. What does this teach you?

---

## Summary

- Tests live in `_test.go` files as `func TestXxx(t *testing.T)` and run with `go test ./...`.
- Compute `got`, compare with `want`, report with `t.Errorf("F(in) = got; want want")`. Use `t.Fatal` only when the test cannot continue.
- **Table-driven tests** list cases as data. Name them and run each with `t.Run` for clear, selectable subtests.
- Helpers call `t.Helper()`. Use `t.Cleanup` and `t.TempDir` for setup and teardown. Use `t.Parallel` for independent tests.
- Put dependencies such as the clock behind small interfaces and use fakes in tests.
- `go test -cover`, `-coverprofile` and `go tool cover -func/-html` show untested code. Coverage is a guide, not a goal.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can write a table-driven test with named subtests from memory.
- [ ] You know when to use `t.Error` vs `t.Fatal`, and why `t.Helper` matters.
- [ ] You can produce and read a coverage report.

---

[← 15.packages-and-modules](../15.packages-and-modules/README.md) | [↑ 01.basics](../README.md) | [17.projects →](../17.projects/README.md)
