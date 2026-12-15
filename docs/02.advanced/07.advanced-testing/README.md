# Advanced testing

> **Level:** Intermediate · **Lessons:** 12 · Part of [02.advanced](../README.md)

## Goal

Mocks, HTTP tests, synctest, benchmarks, fuzzing and the race detector.

[16.testing-basics](../../01.basics/16.testing-basics/README.md) taught you `go test`, table-driven tests, subtests, helpers and coverage. This topic covers everything you need to test real programs: running tests in parallel, keeping expected output in files, testing a package from the outside, replacing databases and APIs with test doubles, testing HTTP servers and clients, testing code with timers and goroutines **without sleeping** (`testing/synctest`), measuring speed with benchmarks, finding bugs with fuzzing, documentation that is also a test, the race detector, integration tests, and when (not) to use assertion libraries.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Timings (`0.003s`, `ns/op`) and memory addresses differ on every machine and run. Features that need a Go newer than 1.21 are marked with their version; the big ones are `b.Loop` (Go 1.24), `testing/synctest` (Go 1.25), `T.ArtifactDir` (Go 1.26), and `synctest.Sleep` and `httptest.NewTestServer` (Go 1.27).

## Contents

- [1. Parallel tests](#1-parallel-tests)
  - [1.1 What `t.Parallel()` does](#11-what-tparallel-does)
  - [1.2 Parallel subtests, `t.Cleanup` and the "group" trick](#12-parallel-subtests-tcleanup-and-the-group-trick)
  - [1.3 What cannot be parallel](#13-what-cannot-be-parallel)
  - [1.4 When to use parallel tests](#14-when-to-use-parallel-tests)
- [2. Testdata and golden files](#2-testdata-and-golden-files)
  - [2.1 The `testdata` directory](#21-the-testdata-directory)
  - [2.2 Golden files](#22-golden-files)
  - [2.3 Temporary files, in-memory file systems and artifacts](#23-temporary-files-in-memory-file-systems-and-artifacts)
- [3. Black-box tests](#3-black-box-tests)
  - [3.1 Two kinds of test package](#31-two-kinds-of-test-package)
  - [3.2 An example package with both](#32-an-example-package-with-both)
  - [3.3 `export_test.go`: a back door for black-box tests](#33-export_testgo-a-back-door-for-black-box-tests)
  - [3.4 Breaking import cycles](#34-breaking-import-cycles)
  - [3.5 Which one should you use?](#35-which-one-should-you-use)
- [4. Fakes, stubs and mocks](#4-fakes-stubs-and-mocks)
  - [4.1 Test doubles](#41-test-doubles)
  - [4.2 The code under test](#42-the-code-under-test)
  - [4.3 Hand-written stubs, spies and fakes](#43-hand-written-stubs-spies-and-fakes)
  - [4.4 A hand-written mock](#44-a-hand-written-mock)
  - [4.5 Generated mocks with `go.uber.org/mock` (gomock)](#45-generated-mocks-with-gouberorgmock-gomock)
  - [4.6 Which double should you use?](#46-which-double-should-you-use)
- [5. Testing HTTP](#5-testing-http)
  - [5.1 The server under test](#51-the-server-under-test)
  - [5.2 Testing handlers with `ResponseRecorder`](#52-testing-handlers-with-responserecorder)
  - [5.3 Testing an HTTP client with a fake server](#53-testing-an-http-client-with-a-fake-server)
  - [5.4 `httptest.NewTestServer` (Go 1.27+)](#54-httptestnewtestserver-go-127)
  - [5.5 HTTP testing edge cases](#55-http-testing-edge-cases)
- [6. testing/synctest](#6-testingsynctest) (Go 1.25+)
  - [6.1 The problem: time and goroutines make tests slow and flaky](#61-the-problem-time-and-goroutines-make-tests-slow-and-flaky)
  - [6.2 The API](#62-the-api)
  - [6.3 Example: a TTL cache with a background goroutine](#63-example-a-ttl-cache-with-a-background-goroutine)
  - [6.4 Example: a debouncer](#64-example-a-debouncer)
  - [6.5 HTTP inside a bubble](#65-http-inside-a-bubble)
  - [6.6 Deadlocks and leaks are reported, not hung](#66-deadlocks-and-leaks-are-reported-not-hung)
  - [6.7 Rules and edge cases](#67-rules-and-edge-cases)
- [7. Benchmarks and b.Loop](#7-benchmarks-and-bloop) (Go 1.24+)
  - [7.1 Writing a benchmark](#71-writing-a-benchmark)
  - [7.2 Why `b.Loop` replaced `for i := 0; i < b.N; i++`](#72-why-bloop-replaced-for-i--0-i--bn-i)
  - [7.3 The `testing.B` toolbox](#73-the-testingb-toolbox)
  - [7.4 Comparing results with benchstat](#74-comparing-results-with-benchstat)
  - [7.5 Benchmark edge cases and good practice](#75-benchmark-edge-cases-and-good-practice)
- [8. Fuzzing](#8-fuzzing)
  - [8.1 What fuzzing is](#81-what-fuzzing-is)
  - [8.2 A run-length encoder with a hidden bug](#82-a-run-length-encoder-with-a-hidden-bug)
  - [8.3 Anatomy of a fuzz test](#83-anatomy-of-a-fuzz-test)
  - [8.4 Running it](#84-running-it)
  - [8.5 Fixing the bug](#85-fixing-the-bug)
  - [8.6 What properties to fuzz](#86-what-properties-to-fuzz)
  - [8.7 Fuzzing reference and edge cases](#87-fuzzing-reference-and-edge-cases)
- [9. Examples as tests](#9-examples-as-tests)
  - [9.1 Documentation that is tested](#91-documentation-that-is-tested)
  - [9.2 A package and its examples](#92-a-package-and-its-examples)
  - [9.3 Naming rules](#93-naming-rules)
  - [9.4 Output comments](#94-output-comments)
- [10. Race detector](#10-race-detector)
  - [10.1 What a data race is](#101-what-a-data-race-is)
  - [10.2 Finding races with `-race`](#102-finding-races-with--race)
  - [10.3 How it works and what it costs](#103-how-it-works-and-what-it-costs)
  - [10.4 Options (`GORACE`)](#104-options-gorace)
  - [10.5 Race detector edge cases](#105-race-detector-edge-cases)
- [11. Integration tests](#11-integration-tests)
  - [11.1 Unit vs integration tests](#111-unit-vs-integration-tests)
  - [11.2 Three ways to separate integration tests](#112-three-ways-to-separate-integration-tests)
  - [11.3 A build-tagged integration test with `TestMain`](#113-a-build-tagged-integration-test-with-testmain)
  - [11.4 Real dependencies in containers](#114-real-dependencies-in-containers)
  - [11.5 Coverage from integration tests (Go 1.20+)](#115-coverage-from-integration-tests-go-120)
  - [11.6 Testing a `main` package without a subprocess](#116-testing-a-main-package-without-a-subprocess)
- [12. Assertion libraries](#12-assertion-libraries)
  - [12.1 Go's default: no assertions](#121-gos-default-no-assertions)
  - [12.2 Standard library only](#122-standard-library-only)
  - [12.3 `github.com/google/go-cmp/cmp`: readable diffs](#123-githubcomgooglego-cmpcmp-readable-diffs)
  - [12.4 `github.com/stretchr/testify`: assert and require](#124-githubcomstretchrtestify-assert-and-require)
  - [12.5 `github.com/matryer/is`: minimal](#125-githubcommatryeris-minimal)
  - [12.6 Choosing](#126-choosing)
- [13. Quick reference](#13-quick-reference)
- [14. Common mistakes and gotchas](#14-common-mistakes-and-gotchas)
- [15. Summary](#15-summary)
- [16. Practice questions](#16-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

All examples live in one module. Each folder is one package; the commands are run from the module root.

```text
learn/
├── go.mod                module example.com/learn (go 1.27)
├── parallel/order/       section 1
├── golden/               section 2
├── blackbox/cart/        section 3
├── doubles/signup/       section 4
├── httpt/api/, httpt/weather/   section 5
├── synct/...             section 6
├── bench/...             section 7
└── ...
```

Some files start with a line such as `//go:build demo_fail`. That is a **build constraint**: the file is only compiled when you pass `-tags demo_fail`. We use it to keep deliberately failing tests out of the normal `go test ./...` run, so you can still run them on purpose to see the failure.

---

## 1. Parallel tests

### 1.1 What `t.Parallel()` does

By default the tests in one package run **one after another**. Calling `t.Parallel()` at the start of a test says "this test may run at the same time as other parallel tests". The rules:

1. When a test calls `t.Parallel()`, it **pauses** right there.
2. The runner continues with the **serial** (non-parallel) tests at the same level.
3. When all of them are done, the paused tests **resume together**, up to `-parallel n` at a time (default: `GOMAXPROCS`, usually the number of CPUs).

```go
package order

import (
	"testing"
	"time"
)

func TestSerialA(t *testing.T) { t.Log("serial A runs first") }

func TestParallelB(t *testing.T) {
	t.Parallel() // pause here until all serial top-level tests are done
	time.Sleep(100 * time.Millisecond)
	t.Log("parallel B done")
}

func TestParallelC(t *testing.T) {
	t.Parallel()
	time.Sleep(100 * time.Millisecond)
	t.Log("parallel C done")
}

func TestSerialD(t *testing.T) { t.Log("serial D runs before B and C resume") }
```

```bash
go test -v ./parallel/order
```

```text
=== RUN   TestSerialA
    order_test.go:8: serial A runs first
--- PASS: TestSerialA (0.00s)
=== RUN   TestParallelB
=== PAUSE TestParallelB
=== RUN   TestParallelC
=== PAUSE TestParallelC
=== RUN   TestSerialD
    order_test.go:22: serial D runs before B and C resume
--- PASS: TestSerialD (0.00s)
=== CONT  TestParallelB
=== CONT  TestParallelC
=== NAME  TestParallelB
    order_test.go:13: parallel B done
--- PASS: TestParallelB (0.10s)
=== NAME  TestParallelC
    order_test.go:19: parallel C done
--- PASS: TestParallelC (0.10s)
PASS
ok  	example.com/learn/parallel/order	0.103s
```

Read the log: `=== PAUSE` is where `t.Parallel()` was called, `=== CONT` is where the test resumed. `TestSerialD` ran **before** B and C, even though it is written after them. B and C each slept 100 ms, but the package took about 0.1 s in total, not 0.2 s, because they ran at the same time. When parallel tests write logs at the same time, `=== NAME` lines tell you which test a log line belongs to.

There are two different "parallel" settings:

| Flag | Controls | Default |
| --- | --- | --- |
| `-parallel n` | How many `t.Parallel()` tests of **one package** run at once | `GOMAXPROCS` |
| `-p n` | How many **packages** are built and tested at once (each package is its own process) | `GOMAXPROCS` |

So tests in **different packages always run in parallel** with each other, even without `t.Parallel()`. Two packages that use the same database or the same file can collide. Use `-p 1` for those, or give each package its own resources.

### 1.2 Parallel subtests, `t.Cleanup` and the "group" trick

Subtests can be parallel too. A parent test waits for all its subtests, including the parallel ones, before it is reported as finished. But the parent **function** returns earlier: parallel subtests only resume after the parent function has returned. That breaks `defer`:

```go
package cleanup

import (
	"testing"
	"time"
)

// defer runs when the parent FUNCTION returns, which happens before
// its parallel subtests run. t.Cleanup runs after they all finish.
func TestCleanupVsDefer(t *testing.T) {
	t.Log("setup shared resource")
	defer t.Log("defer: runs too early!")
	t.Cleanup(func() { t.Log("cleanup: runs after all subtests") })

	for _, name := range []string{"x", "y"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			time.Sleep(20 * time.Millisecond)
			t.Log("subtest", name, "uses the resource")
		})
	}
}

// The "group" trick: a plain t.Run around parallel subtests waits
// for all of them, so code after it runs when they are done.
func TestGroup(t *testing.T) {
	t.Run("group", func(t *testing.T) {
		for _, name := range []string{"p1", "p2"} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				time.Sleep(20 * time.Millisecond)
			})
		}
	})
	t.Log("all parallel subtests in the group have finished")
}
```

```bash
go test -v ./parallel/cleanup
```

```text
=== RUN   TestCleanupVsDefer
    cleanup_test.go:11: setup shared resource
=== RUN   TestCleanupVsDefer/x
=== PAUSE TestCleanupVsDefer/x
=== RUN   TestCleanupVsDefer/y
=== PAUSE TestCleanupVsDefer/y
=== NAME  TestCleanupVsDefer
    cleanup_test.go:22: defer: runs too early!
=== CONT  TestCleanupVsDefer/x
=== CONT  TestCleanupVsDefer/y
    cleanup_test.go:19: subtest y uses the resource
=== NAME  TestCleanupVsDefer/x
    cleanup_test.go:19: subtest x uses the resource
=== NAME  TestCleanupVsDefer
    cleanup_test.go:13: cleanup: runs after all subtests
--- PASS: TestCleanupVsDefer (0.00s)
    --- PASS: TestCleanupVsDefer/y (0.02s)
    --- PASS: TestCleanupVsDefer/x (0.02s)
=== RUN   TestGroup
=== RUN   TestGroup/group
=== RUN   TestGroup/group/p1
=== PAUSE TestGroup/group/p1
=== RUN   TestGroup/group/p2
=== PAUSE TestGroup/group/p2
=== CONT  TestGroup/group/p1
=== CONT  TestGroup/group/p2
=== NAME  TestGroup
    cleanup_test.go:35: all parallel subtests in the group have finished
--- PASS: TestGroup (0.02s)
    --- PASS: TestGroup/group (0.00s)
        --- PASS: TestGroup/group/p1 (0.02s)
        --- PASS: TestGroup/group/p2 (0.02s)
PASS
ok  	example.com/learn/parallel/cleanup	0.045s
```

- `defer` ran **before** the subtests used the resource ("runs too early!"). If that defer had closed a database, both subtests would fail.
- `t.Cleanup(f)` runs after the test **and all its subtests** have finished. Use it for any cleanup in a test that has parallel subtests. (Cleanups run in last-in, first-out order, like defers.)
- A plain `t.Run("group", ...)` that wraps parallel subtests only returns when all of them are done. Code after it can rely on that.

### 1.3 What cannot be parallel

Some methods change **process-wide** state, so they refuse to work in parallel tests:

| Method | Changes | In a parallel test |
| --- | --- | --- |
| `t.Setenv(k, v)` | Environment variables | panics |
| `t.Chdir(dir)` (Go 1.24+) | Working directory | panics |
| `cryptotest.SetGlobalRandom` (Go 1.26+) | Crypto randomness | panics |

```go
//go:build demo_setenv

package setenv

import "testing"

func TestSetenvInParallel(t *testing.T) {
	t.Parallel()
	t.Setenv("APP_MODE", "test") // not allowed: the environment is process-wide
}
```

```text
--- FAIL: TestSetenvInParallel (0.00s)
panic: testing: test using t.Setenv, t.Chdir, or cryptotest.SetGlobalRandom can not use t.Parallel [recovered, repanicked]
```

The same is true for anything else that is global: package-level variables, `http.DefaultClient` settings, the current time zone, a shared temporary file. Parallel tests must not share **mutable** state, unless it is protected by a lock. Run `go test -race` to catch mistakes ([section 10](#10-race-detector)).

### 1.4 When to use parallel tests

| Use `t.Parallel()` | Avoid it |
| --- | --- |
| Tests that wait (network, `time.Sleep`, slow I/O) | Tests that are already fast (microseconds): the bookkeeping costs more than it saves |
| Many independent table-driven subtests | Tests that share global state or a single external resource |
| You want to **find** hidden shared state (parallel runs + `-race` expose it) | Tests that use `t.Setenv` or `t.Chdir` |

Since **Go 1.22**, each loop iteration has its own copy of the loop variable, so this is correct:

```go
for _, tc := range tests {
	t.Run(tc.name, func(t *testing.T) {
		t.Parallel()
		check(t, tc) // each subtest sees its own tc
	})
}
```

Before Go 1.22 (or with `go 1.21` or lower in `go.mod`), every subtest saw the **last** `tc`, and you had to write `tc := tc` first. Delete those lines in new code.

Two more tools for finding order-dependent tests:

- `go test -shuffle=on` runs tests and benchmarks in a random order and prints the seed; `-shuffle=<seed>` repeats that order.
- `go test -count=5` runs everything five times (and disables the test cache).

---

## 2. Testdata and golden files

### 2.1 The `testdata` directory

A directory named `testdata` is ignored by the Go tool: it is never compiled, never treated as a package, and `./...` skips it. It is the standard place for test input files, expected outputs, fixtures and fuzz corpora.

When `go test` runs a package, the **current directory is that package's directory**. So a test simply opens `testdata/x.json` with a relative path, wherever you run `go test` from.

(Directories whose names begin with `.` or `_` are ignored in the same way.)

### 2.2 Golden files

A **golden file** holds the expected output of a test. The test produces the output, compares it to the file, and fails if they differ. When the output changes **on purpose**, you regenerate the files with a flag and review the change in your version-control diff.

Golden files shine for large or formatted output: reports, generated code, HTML, CLI help text, JSON responses. Writing those as Go string literals is painful and hard to review.

The code under test:

```go
// Package golden renders a plain-text sales report.
package golden

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type Sale struct {
	Product string
	Qty     int
	Cents   int
}

// Parse reads lines like "apple,3,120" (product, quantity, unit price in cents).
func Parse(r io.Reader) ([]Sale, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var sales []Sale
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var s Sale
		if _, err := fmt.Sscanf(strings.ReplaceAll(line, ",", " "), "%s %d %d", &s.Product, &s.Qty, &s.Cents); err != nil {
			return nil, fmt.Errorf("line %d: %q: %w", i+1, line, err)
		}
		sales = append(sales, s)
	}
	return sales, nil
}

// Render writes a report sorted by revenue, highest first.
func Render(w io.Writer, sales []Sale) {
	slices.SortStableFunc(sales, func(a, b Sale) int { return b.Qty*b.Cents - a.Qty*a.Cents })
	total := 0
	fmt.Fprintf(w, "%-10s %5s %10s\n", "PRODUCT", "QTY", "REVENUE")
	for _, s := range sales {
		rev := s.Qty * s.Cents
		total += rev
		fmt.Fprintf(w, "%-10s %5d %10s\n", s.Product, s.Qty, money(rev))
	}
	fmt.Fprintf(w, "%-10s %5s %10s\n", "TOTAL", "", money(total))
}

func money(cents int) string { return fmt.Sprintf("$%d.%02d", cents/100, cents%100) }
```

The test: every `testdata/*.input` file is one test case, and its expected output is the `.golden` file next to it.

```go
package golden

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// go test ./golden -update rewrites the golden files.
var update = flag.Bool("update", false, "update .golden files")

func TestRender(t *testing.T) {
	// Every testdata/*.input file is one test case.
	inputs, err := filepath.Glob(filepath.Join("testdata", "*.input"))
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("no test inputs found") // catches a wrong path or a missing folder
	}
	for _, in := range inputs {
		name := strings.TrimSuffix(filepath.Base(in), ".input")
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(in)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sales, err := Parse(f)
			if err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			Render(&got, sales)

			golden := filepath.Join("testdata", name+".golden")
			if *update {
				if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("missing golden file (run with -update): %v", err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("output differs from %s\n--- got ---\n%s--- want ---\n%s", golden, got.Bytes(), want)
			}
		})
	}
}

func TestParseError(t *testing.T) {
	_, err := Parse(strings.NewReader("apple,3,120\nbanana,x,10\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("got %v; want an error mentioning line 2", err)
	}
}
```

The first run fails, because the golden files do not exist yet:

```bash
go test ./golden
```

```text
--- FAIL: TestRender (0.00s)
    --- FAIL: TestRender/basic (0.00s)
        report_test.go:47: missing golden file (run with -update): open testdata/basic.golden: no such file or directory
    --- FAIL: TestRender/empty (0.00s)
        report_test.go:47: missing golden file (run with -update): open testdata/empty.golden: no such file or directory
FAIL
FAIL	example.com/learn/golden	0.003s
FAIL
```

Create them with the custom `-update` flag, look at them, and commit them:

```bash
go test ./golden -update
cat golden/testdata/basic.golden
```

```text
ok  	example.com/learn/golden	0.002s
PRODUCT      QTY    REVENUE
cherry         1      $9.00
apple          3      $3.60
banana        12      $3.00
TOTAL                $15.60
```

From now on the test protects that output. Here is a run after someone changed a column width in `Render` by mistake:

```text
--- FAIL: TestRender (0.00s)
    --- FAIL: TestRender/basic (0.00s)
        report_test.go:50: output differs from testdata/basic.golden
            --- got ---
            PRODUCT      QTY    REVENUE
            cherry         1     $9.00
            apple          3     $3.60
            banana        12     $3.00
            TOTAL                $15.60
            --- want ---
            PRODUCT      QTY    REVENUE
            cherry         1      $9.00
            apple          3      $3.60
            banana        12      $3.00
            TOTAL                $15.60
FAIL
FAIL	example.com/learn/golden	0.002s
FAIL
```

Notes:

- Flags defined with the `flag` package in a test file become flags of the test binary. `go test ./golden -update` passes `-update` on to it. Put package-specific flags **after** the package list.
- `-update` with `./...` passes the flag to **every** package's test binary; packages that do not define it fail with "flag provided but not defined". Run it for one package at a time.
- **Always review** the diff of regenerated golden files. Blindly running `-update` turns any bug into the new "expected" output.
- The `len(inputs) == 0` check matters: without it, a typo in the glob pattern makes the test pass while testing nothing.
- On Windows, Git may convert `\n` to `\r\n` in checked-out text files, and the comparison fails. Add `testdata/** -text` (or `* text eol=lf`) to `.gitattributes`.
- For many small files in one test, the `golang.org/x/tools/txtar` format keeps several files in one text file.

### 2.3 Temporary files, in-memory file systems and artifacts

Tests often need files. Three tools cover almost everything:

| Tool | What it gives you |
| --- | --- |
| `t.TempDir()` | A fresh, empty directory, unique per call, **deleted automatically** after the test (and its subtests). Never write into `testdata` or the package directory from a test. |
| `fstest.MapFS` (`testing/fstest`) | An in-memory `fs.FS`. If your code reads through `fs.FS` instead of `os.Open`, tests need no disk at all. |
| `t.ArtifactDir()` (Go 1.26+) | A directory for files you want to **keep** for debugging (screenshots, dumps of actual output). Kept only with `go test -artifacts`; otherwise it is temporary. |

```go
// Package testfs counts lines in files, reading through an fs.FS
// so tests can use an in-memory file system.
package testfs

import (
	"bytes"
	"io/fs"
)

// CountLines returns the number of lines in every file matching pattern.
func CountLines(fsys fs.FS, pattern string) (map[string]int, error) {
	names, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(names))
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		n := bytes.Count(data, []byte("\n"))
		if len(data) > 0 && data[len(data)-1] != '\n' {
			n++ // last line without a trailing newline
		}
		counts[name] = n
	}
	return counts, nil
}
```

```go
package testfs

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCountLinesMapFS(t *testing.T) {
	// An in-memory file system: no disk, no cleanup, fully deterministic.
	fsys := fstest.MapFS{
		"logs/a.log":   {Data: []byte("one\ntwo\n")},
		"logs/b.log":   {Data: []byte("no newline at end")},
		"logs/c.log":   {Data: []byte("")},
		"logs/skip.md": {Data: []byte("not a log\n")},
	}
	got, err := CountLines(fsys, "logs/*.log")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"logs/a.log": 2, "logs/b.log": 1, "logs/c.log": 0}
	if !maps.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestCountLinesRealDisk(t *testing.T) {
	dir := t.TempDir() // a fresh directory, deleted automatically after the test
	if err := os.WriteFile(filepath.Join(dir, "x.log"), []byte("1\n2\n3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := CountLines(os.DirFS(dir), "*.log") // os.DirFS turns a real directory into an fs.FS
	if err != nil {
		t.Fatal(err)
	}
	if got["x.log"] != 3 {
		t.Errorf("got %v; want x.log: 3", got)
	}
}

func TestArtifacts(t *testing.T) {
	// Go 1.26+: a directory for files you want to keep for debugging,
	// such as screenshots or a dump of the actual output.
	dir := t.ArtifactDir()
	if err := os.WriteFile(filepath.Join(dir, "actual.txt"), []byte("debug output\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
```

```bash
go test -v ./testfs
go test -v -run Artifacts -artifacts ./testfs
```

```text
=== RUN   TestCountLinesMapFS
--- PASS: TestCountLinesMapFS (0.00s)
=== RUN   TestCountLinesRealDisk
--- PASS: TestCountLinesRealDisk (0.00s)
=== RUN   TestArtifacts
--- PASS: TestArtifacts (0.00s)
PASS
ok  	example.com/learn/testfs	0.003s
=== RUN   TestArtifacts
=== ARTIFACTS TestArtifacts _artifacts/testfs/TestArtifacts/1365735803
--- PASS: TestArtifacts (0.00s)
PASS
ok  	example.com/learn/testfs	0.002s
```

The `=== ARTIFACTS` line tells you where the files were kept (under `_artifacts/` in the current directory, or under `-outputdir`). `fstest.TestFS(fsys, "expected/file")` is also handy: it checks that **your own** `fs.FS` implementation follows all the rules of the interface.

---

## 3. Black-box tests

### 3.1 Two kinds of test package

A test file in the folder of package `cart` can declare one of two packages:

| `package cart` (white-box, "internal test") | `package cart_test` (black-box, "external test") |
| --- | --- |
| Compiled **into** the package | A **separate** package in the same folder |
| Sees unexported names (`prices`, `discount`) | Sees only the exported API, through `import "…/cart"` |
| Tests the implementation | Tests what users see |
| Can break when you refactor internals | Breaks only when the public behaviour changes |

The `_test` suffix is the only exception to the rule "one folder, one package". Both kinds can live side by side, and both are run by `go test`.

### 3.2 An example package with both

```go
// Package cart is a tiny shopping cart.
package cart

import "errors"

var ErrUnknownItem = errors.New("unknown item")

// Cart holds items and their quantities.
type Cart struct {
	items map[string]int
}

func New() *Cart { return &Cart{items: map[string]int{}} }

// Add puts qty units of sku in the cart. qty must be positive.
func (c *Cart) Add(sku string, qty int) {
	if qty <= 0 {
		return
	}
	c.items[sku] += qty
}

// Total returns the price in cents, using the price list.
func (c *Cart) Total() (int, error) {
	total := 0
	for sku, qty := range c.items {
		p, ok := prices[sku]
		if !ok {
			return 0, ErrUnknownItem
		}
		total += discount(p*qty, qty)
	}
	return total, nil
}

// prices and discount are unexported implementation details.
var prices = map[string]int{"pen": 150, "book": 1200}

// discount gives 10% off when buying 10 or more of one item.
func discount(cents, qty int) int {
	if qty >= 10 {
		return cents * 90 / 100
	}
	return cents
}
```

The black-box test only uses `cart.New`, `Add`, `Total` and `ErrUnknownItem`, exactly like a caller would:

```go
// Black-box test: package cart_test is a DIFFERENT package that lives in
// the same folder. It sees only the exported API, like a real user would.
package cart_test

import (
	"errors"
	"testing"

	"example.com/learn/blackbox/cart" // must import the package under test
)

func TestTotal(t *testing.T) {
	c := cart.New()
	c.Add("pen", 2)
	c.Add("book", 1)
	c.Add("pen", 0) // ignored
	got, err := c.Total()
	if err != nil {
		t.Fatal(err)
	}
	if want := 2*150 + 1200; got != want {
		t.Errorf("Total() = %d; want %d", got, want)
	}
}

func TestUnknownItem(t *testing.T) {
	c := cart.New()
	c.Add("laptop", 1)
	if _, err := c.Total(); !errors.Is(err, cart.ErrUnknownItem) {
		t.Errorf("err = %v; want ErrUnknownItem", err)
	}
}

func TestPriceHook(t *testing.T) {
	// SetPriceForTest only exists in test builds (see export_test.go).
	restore := cart.SetPriceForTest("laptop", 99_900)
	defer restore()

	c := cart.New()
	c.Add("laptop", 1)
	if got, _ := c.Total(); got != 99_900 {
		t.Errorf("Total() = %d; want 99900", got)
	}
}
```

A white-box test for a tricky unexported function:

```go
// White-box test: same package, can call unexported functions directly.
package cart

import "testing"

func TestDiscount(t *testing.T) {
	tests := []struct{ cents, qty, want int }{
		{1000, 9, 1000}, // just below the threshold
		{1000, 10, 900}, // exactly at the threshold
		{0, 10, 0},
	}
	for _, tc := range tests {
		if got := discount(tc.cents, tc.qty); got != tc.want {
			t.Errorf("discount(%d, %d) = %d; want %d", tc.cents, tc.qty, got, tc.want)
		}
	}
}
```

### 3.3 `export_test.go`: a back door for black-box tests

Sometimes a black-box test needs one internal hook: to set a price, read a counter, or replace a clock. The trick: a file named `export_test.go` in **package `cart`** (white-box) exports what the external tests need. Because its name ends in `_test.go`, it is compiled **only** when testing: the hook never becomes part of the real API.

```go
// export_test.go is in package cart (white-box) but, because the name
// ends in _test.go, it is compiled ONLY during `go test`. It exposes
// internals to the black-box tests without adding them to the real API.
package cart

// Discount exports discount for tests.
var Discount = discount

// SetPriceForTest adds a price and returns a function that removes it.
func SetPriceForTest(sku string, cents int) (restore func()) {
	old, had := prices[sku]
	prices[sku] = cents
	return func() {
		if had {
			prices[sku] = old
		} else {
			delete(prices, sku)
		}
	}
}
```

Examples also belong in the black-box package, because there they look exactly like user code in the documentation:

```go
package cart_test

import (
	"fmt"

	"example.com/learn/blackbox/cart"
)

// Examples in the _test package read exactly like user code in the docs.
func ExampleCart_Total() {
	c := cart.New()
	c.Add("pen", 10)
	total, _ := c.Total()
	fmt.Println(total, "=", cart.Discount(1500, 10))
	// Output: 1350 = 1350
}
```

```bash
go test -v ./blackbox/cart
go list -f '{{.TestGoFiles}} {{.XTestGoFiles}}' ./blackbox/cart
```

```text
=== RUN   TestDiscount
--- PASS: TestDiscount (0.00s)
=== RUN   TestTotal
--- PASS: TestTotal (0.00s)
=== RUN   TestUnknownItem
--- PASS: TestUnknownItem (0.00s)
=== RUN   TestPriceHook
--- PASS: TestPriceHook (0.00s)
=== RUN   ExampleCart_Total
--- PASS: ExampleCart_Total (0.00s)
PASS
ok  	example.com/learn/blackbox/cart	0.003s
[export_test.go internal_test.go] [cart_test.go example_test.go]
```

`go list` shows the split: `TestGoFiles` are compiled into package `cart`, `XTestGoFiles` ("external") form package `cart_test`. The name `export_test.go` is only a convention; any `_test.go` file in package `cart` would work.

### 3.4 Breaking import cycles

Black-box tests also solve a real problem. Suppose package `db` has a test that needs a helper from package `fixtures`, and `fixtures` imports `db`. A white-box test in `db` importing `fixtures` creates an import cycle (`db` → `fixtures` → `db`), which Go forbids. A test in `package db_test` is a different package, so `db_test` → `fixtures` → `db` is fine. Many standard library packages have `_test` packages for exactly this reason: their tests need helpers that themselves import the package under test.

### 3.5 Which one should you use?

- Prefer **black-box** tests for the behaviour of exported APIs. They document how to use the package and survive refactors.
- Use **white-box** tests for tricky internal functions (parsers, algorithms, edge cases that are hard to reach through the API).
- Use `export_test.go` sparingly. If black-box tests need many hooks, the API may be missing an option (such as an injectable clock).
- Coverage (`go test -cover`) counts lines run by **both** kinds.

---

## 4. Fakes, stubs and mocks

### 4.1 Test doubles

Code that talks to a database, an email service, the clock or a payment API is hard to test: the real thing is slow, costs money, is not always available, and is not deterministic. A **test double** stands in for the real dependency during a test. People use the words loosely, but they mean different things:

| Double | What it does | Checks | Example |
| --- | --- | --- | --- |
| **Dummy** | Fills a parameter; never really used | Nothing | A mailer that does nothing |
| **Stub** | Returns **canned answers** | Nothing | A store whose `Exists` always returns an error |
| **Spy** | Records **how it was called** | The test inspects the record afterwards | A mailer that keeps a list of sent emails |
| **Fake** | A **working**, simplified implementation | Behaves like the real thing | An in-memory map instead of PostgreSQL |
| **Mock** | Knows which calls to **expect** and fails the test itself if they differ | Calls, arguments, order, count | `gomock` mocks |

In Go, all of them work the same way: the code under test depends on a small **interface**, and the test passes in a different implementation.

### 4.2 The code under test

```go
// Package signup registers users. It depends on three things it does
// not control: a user store, a mailer and the clock.
package signup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrTaken = errors.New("email already registered")

type User struct {
	Email   string
	Created time.Time
}

// The interfaces are small and defined HERE, by the code that uses them,
// not by the database or email package.

//go:generate go tool mockgen -source=signup.go -destination=mock_signup_test.go -package=signup

type Store interface {
	Exists(ctx context.Context, email string) (bool, error)
	Save(ctx context.Context, u User) error
}

type Mailer interface {
	Send(ctx context.Context, to, subject string) error
}

type Service struct {
	Store  Store
	Mailer Mailer
	Now    func() time.Time // a function field is the smallest possible "interface"
}

func (s *Service) Register(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return User{}, fmt.Errorf("invalid email %q", email)
	}
	exists, err := s.Store.Exists(ctx, email)
	if err != nil {
		return User{}, fmt.Errorf("check email: %w", err)
	}
	if exists {
		return User{}, ErrTaken
	}
	u := User{Email: email, Created: s.Now()}
	if err := s.Store.Save(ctx, u); err != nil {
		return User{}, fmt.Errorf("save user: %w", err)
	}
	// A failed welcome email must not fail the signup.
	_ = s.Mailer.Send(ctx, email, "Welcome!")
	return u, nil
}
```

Three design choices make this testable:

1. **Interfaces are defined by the consumer** (`signup`), not by the database package, and they contain only the methods `signup` needs. "Accept interfaces, return structs."
2. Dependencies are **fields** (or constructor arguments), not package-level globals.
3. Time comes from an injected `Now func() time.Time`. A function field is the lightest form of dependency injection.

### 4.3 Hand-written stubs, spies and fakes

```go
package signup

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// ---- Stub: returns canned answers, records nothing. ----
type stubStore struct {
	exists bool
	err    error
}

func (s stubStore) Exists(context.Context, string) (bool, error) { return s.exists, s.err }
func (s stubStore) Save(context.Context, User) error             { return nil }

// ---- Dummy: satisfies the interface, must never matter. ----
type nopMailer struct{}

func (nopMailer) Send(context.Context, string, string) error { return nil }

// ---- Spy: records how it was called, so the test can check later. ----
type spyMailer struct {
	mu    sync.Mutex // safe if the code under test sends from goroutines
	calls []string
	err   error
}

func (m *spyMailer) Send(_ context.Context, to, subject string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, to+": "+subject)
	return m.err
}

// ---- Fake: a working, simplified implementation (in memory). ----
type memStore struct {
	mu    sync.Mutex
	users map[string]User
}

func newMemStore() *memStore { return &memStore{users: map[string]User{}} }

func (s *memStore) Exists(_ context.Context, email string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.users[email]
	return ok, nil
}

func (s *memStore) Save(_ context.Context, u User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.Email] = u
	return nil
}

var fixed = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func fixedNow() time.Time { return fixed }

func TestRegisterWithFake(t *testing.T) {
	store := newMemStore()
	mail := &spyMailer{}
	svc := &Service{Store: store, Mailer: mail, Now: fixedNow}

	u, err := svc.Register(t.Context(), "  Ana@Example.com ")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "ana@example.com" || !u.Created.Equal(fixed) {
		t.Errorf("got %+v", u)
	}
	// The fake keeps state, so a second signup really is a duplicate.
	if _, err := svc.Register(t.Context(), "ana@example.com"); !errors.Is(err, ErrTaken) {
		t.Errorf("second signup: err = %v; want ErrTaken", err)
	}
	// The spy tells us what was sent.
	if len(mail.calls) != 1 || mail.calls[0] != "ana@example.com: Welcome!" {
		t.Errorf("mail calls = %q", mail.calls)
	}
}

func TestRegisterStoreDown(t *testing.T) {
	down := errors.New("connection refused")
	svc := &Service{Store: stubStore{err: down}, Mailer: nopMailer{}, Now: fixedNow}
	_, err := svc.Register(t.Context(), "bo@example.com")
	if !errors.Is(err, down) { // %w kept the original error in the chain
		t.Errorf("err = %v; want it to wrap %v", err, down)
	}
}

func TestRegisterMailFailureIsIgnored(t *testing.T) {
	mail := &spyMailer{err: errors.New("smtp timeout")}
	svc := &Service{Store: newMemStore(), Mailer: mail, Now: fixedNow}
	if _, err := svc.Register(t.Context(), "cy@example.com"); err != nil {
		t.Errorf("err = %v; want nil even though the email failed", err)
	}
}
```

What each test shows:

- `TestRegisterWithFake`: the **fake** store keeps real state, so "registering twice fails" can be tested without a database. The **spy** mailer records the email so the test can check it.
- `TestRegisterStoreDown`: a **stub** makes the store fail. This is the easiest way to test error paths, which are hard to trigger with a real database.
- `TestRegisterMailFailureIsIgnored`: the spy can also return an error, checking that a failed email does not fail the signup.
- The fixed clock makes `Created` exactly predictable.
- `t.Context()` (Go 1.24+) is a context that is canceled just before the test's cleanups run.

### 4.4 A hand-written mock

A mock carries its **own expectations** and fails the test when they are not met. `t.Cleanup` is a neat place to verify "was it called at all?":

```go
package signup

import (
	"context"
	"testing"
)

// ---- Mock (hand-written): knows what calls to EXPECT and fails the test
// itself when they do not happen. ----
type mockMailer struct {
	t        *testing.T
	wantTo   string
	called   bool
	failWith error
}

func expectMail(t *testing.T, to string) *mockMailer {
	m := &mockMailer{t: t, wantTo: to}
	t.Cleanup(func() { // verification runs automatically at the end of the test
		if !m.called {
			t.Errorf("expected a mail to %s, but Send was never called", to)
		}
	})
	return m
}

func (m *mockMailer) Send(_ context.Context, to, _ string) error {
	m.t.Helper()
	if m.called {
		m.t.Errorf("Send called more than once")
	}
	m.called = true
	if to != m.wantTo {
		m.t.Errorf("Send(to=%q); want %q", to, m.wantTo)
	}
	return m.failWith
}

func TestRegisterSendsWelcome(t *testing.T) {
	svc := &Service{Store: newMemStore(), Mailer: expectMail(t, "di@example.com"), Now: fixedNow}
	if _, err := svc.Register(t.Context(), "DI@example.com"); err != nil {
		t.Fatal(err)
	}
}
```

### 4.5 Generated mocks with `go.uber.org/mock` (gomock)

For large interfaces, writing doubles by hand is tedious. `mockgen` generates mock types from an interface. The `go:generate` line in `signup.go` above uses the Go 1.24+ **tool directive**: once you run

```bash
go get -tool go.uber.org/mock/mockgen@latest   # records the tool in go.mod
go generate ./doubles/signup                     # runs the //go:generate line
```

the file `mock_signup_test.go` appears, containing `MockStore` and `MockMailer` (because its name ends in `_test.go`, it is only compiled in tests). Then:

```go
package signup

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
)

// Uses mocks generated by mockgen (see the go:generate line in signup.go).
func TestRegisterWithGomock(t *testing.T) {
	ctrl := gomock.NewController(t) // verifies all expectations when the test ends

	store := NewMockStore(ctrl)
	mailer := NewMockMailer(ctrl)

	gomock.InOrder(
		store.EXPECT().Exists(gomock.Any(), "eve@example.com").Return(false, nil),
		store.EXPECT().Save(gomock.Any(), User{Email: "eve@example.com", Created: fixed}).Return(nil),
		mailer.EXPECT().Send(gomock.Any(), "eve@example.com", "Welcome!").Return(errors.New("ignored")),
	)

	svc := &Service{Store: store, Mailer: mailer, Now: fixedNow}
	if _, err := svc.Register(t.Context(), "eve@example.com"); err != nil {
		t.Fatal(err)
	}
}
```

```bash
go test -v ./doubles/signup
```

```text
=== RUN   TestRegisterWithFake
--- PASS: TestRegisterWithFake (0.00s)
=== RUN   TestRegisterStoreDown
--- PASS: TestRegisterStoreDown (0.00s)
=== RUN   TestRegisterMailFailureIsIgnored
--- PASS: TestRegisterMailFailureIsIgnored (0.00s)
=== RUN   TestRegisterWithGomock
--- PASS: TestRegisterWithGomock (0.00s)
=== RUN   TestRegisterSendsWelcome
--- PASS: TestRegisterSendsWelcome (0.00s)
PASS
ok  	example.com/learn/doubles/signup	0.004s
```

When the code does not do what the mock expects, gomock explains exactly what differed:

```go
//go:build demo_fail

package signup

import (
	"testing"

	"go.uber.org/mock/gomock"
)

func TestGomockFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := NewMockStore(ctrl)
	store.EXPECT().Exists(gomock.Any(), "zed@example.com").Return(false, nil)
	store.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	// Bug in the test scenario: we register a different address.
	svc := &Service{Store: store, Mailer: nopMailer{}, Now: fixedNow}
	svc.Register(t.Context(), "amy@example.com")
}
```

```text
--- FAIL: TestGomockFailure (0.00s)
    signup.go:45: Unexpected call to *signup.MockStore.Exists([context.Background.WithCancel amy@example.com]) at doubles/signup/signup.go:45 because: 
        expected call at doubles/signup/gomock_fail_test.go:14 doesn't match the argument at index 1.
        Got: amy@example.com (string)
        Want: is equal to zed@example.com (string)
    controller.go:97: missing call(s) to *signup.MockStore.Exists(is anything, is equal to zed@example.com (string)) doubles/signup/gomock_fail_test.go:14
    controller.go:97: missing call(s) to *signup.MockStore.Save(is anything, is anything) doubles/signup/gomock_fail_test.go:15
    controller.go:97: aborting test due to missing call(s)
FAIL
FAIL	example.com/learn/doubles/signup	0.002s
FAIL
```

Useful gomock pieces: `gomock.Any()`, `gomock.Eq(x)`, `gomock.Not(x)`, `.Times(n)`, `.AnyTimes()`, `.DoAndReturn(func...)`, `gomock.InOrder(...)`. The controller checks for missing calls automatically when the test ends.

### 4.6 Which double should you use?

| Prefer | Because |
| --- | --- |
| **Fakes** for stateful dependencies (stores, caches, queues) | Tests check **results**, not call sequences, so they survive refactors. One fake serves hundreds of tests. |
| **Stubs** for error paths | One line per failure mode. |
| **Spies** to check outputs that leave the system (emails, events, metrics) | Simple and readable. |
| **Mocks** only when the **interaction itself** is the behaviour (an exact protocol, "must call X before Y", "must not call Z") | Mocks couple the test to the implementation: change *how* the code calls a dependency, and mock tests break even though the behaviour is the same. |

More rules of thumb:

- **Do not mock what you do not own.** Mocking `*sql.DB` or an AWS client method by method gives you tests that pass while production fails. Wrap the third-party API in your own small interface (`Store`, `BlobStore`) and fake **that**; test the wrapper itself against the real thing in an integration test ([section 11](#11-integration-tests)).
- For HTTP dependencies, a fake **server** (`httptest`, [section 5](#5-testing-http)) is usually better than a mocked client.
- For time, inject a clock or use `testing/synctest` ([section 6](#6-testingsynctest)).
- Make doubles safe for concurrent use (a mutex) if the code under test uses goroutines; otherwise `-race` will flag the double, not your code.
- Put shared fakes in a package such as `internal/storetest` so several packages can use them.

---

## 5. Testing HTTP

The `net/http/httptest` package gives you two tools:

| Tool | What it is | Use it to test |
| --- | --- | --- |
| `httptest.NewRecorder()` + `httptest.NewRequest(...)` | An in-memory `ResponseWriter` and a ready-made `*http.Request`. **No network.** | **Handlers** and **middleware**: call `h.ServeHTTP(rec, req)` directly |
| `httptest.NewServer(h)` / `NewTLSServer` / `NewTestServer(t, h)` (Go 1.27+) | A real HTTP server for your handler | **Clients** (code that calls an API), and end-to-end tests of a server |

### 5.1 The server under test

```go
// Package api is a small JSON HTTP API for notes.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type Server struct {
	mu    sync.Mutex
	notes map[int]Note
	next  int
	mux   *http.ServeMux
}

func NewServer() *Server {
	s := &Server{notes: map[int]Note{}, next: 1, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /notes/{id}", s.getNote) // Go 1.22+ patterns
	s.mux.HandleFunc("POST /notes", s.createNote)
	return s
}

// ServeHTTP makes *Server an http.Handler, so tests can call it directly.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func (s *Server) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	n, ok := s.notes[id]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) createNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil || in.Text == "" {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	n := Note{ID: s.next, Text: in.Text}
	s.notes[n.ID] = n
	s.next++
	s.mu.Unlock()
	w.Header().Set("Location", "/notes/"+strconv.Itoa(n.ID))
	writeJSON(w, http.StatusCreated, n)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// RequireToken is middleware that rejects requests without the right token.
func RequireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

### 5.2 Testing handlers with `ResponseRecorder`

```go
package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateAndGet(t *testing.T) {
	srv := NewServer()

	// 1. Build a request without any network. NewRequest panics on bad
	//    input, which is fine in tests.
	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"text":"buy milk"}`))
	rec := httptest.NewRecorder() // records status, headers and body

	srv.ServeHTTP(rec, req) // call the handler directly

	res := rec.Result() // an *http.Response, as a client would see it
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d; want 201", res.StatusCode)
	}
	if got := res.Header.Get("Location"); got != "/notes/1" {
		t.Errorf("Location = %q", got)
	}
	var created Note
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	// 2. Read it back through the router, which also tests the {id} pattern.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notes/1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d; body %q", rec.Code, rec.Body)
	}
	if got, want := rec.Body.String(), `{"id":1,"text":"buy milk"}`+"\n"; got != want {
		t.Errorf("body = %q; want %q", got, want)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name, method, target, body string
		wantStatus                 int
	}{
		{"not found", "GET", "/notes/42", "", http.StatusNotFound},
		{"bad id", "GET", "/notes/abc", "", http.StatusBadRequest},
		{"empty text", "POST", "/notes", `{"text":""}`, http.StatusBadRequest},
		{"broken json", "POST", "/notes", `{"text":`, http.StatusBadRequest},
		{"wrong method", "DELETE", "/notes/1", "", http.StatusMethodNotAllowed},
		{"unknown path", "GET", "/nope", "", http.StatusNotFound},
	}
	srv := NewServer()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body)))
			if rec.Code != tc.wantStatus {
				t.Errorf("%s %s = %d; want %d", tc.method, tc.target, rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestRequireToken(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "secret") })
	h := RequireToken("s3cr3t", next)

	for _, tc := range []struct {
		header string
		want   int
	}{{"", 401}, {"Bearer wrong", 401}, {"Bearer s3cr3t", 200}} {
		req := httptest.NewRequest("GET", "/", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("Authorization %q: status %d; want %d", tc.header, rec.Code, tc.want)
		}
	}
}

// End-to-end through a real HTTP server on a random local port.
func TestRealServer(t *testing.T) {
	ts := httptest.NewServer(NewServer())
	defer ts.Close()

	res, err := ts.Client().Post(ts.URL+"/notes", "application/json", strings.NewReader(`{"text":"hi"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 || res.Header.Get("Content-Type") != "application/json" {
		t.Errorf("got %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
}
```

```bash
go test -v ./httpt/api
```

```text
=== RUN   TestCreateAndGet
--- PASS: TestCreateAndGet (0.00s)
=== RUN   TestErrors
=== RUN   TestErrors/not_found
=== RUN   TestErrors/bad_id
=== RUN   TestErrors/empty_text
=== RUN   TestErrors/broken_json
=== RUN   TestErrors/wrong_method
=== RUN   TestErrors/unknown_path
--- PASS: TestErrors (0.00s)
    --- PASS: TestErrors/not_found (0.00s)
    --- PASS: TestErrors/bad_id (0.00s)
    --- PASS: TestErrors/empty_text (0.00s)
    --- PASS: TestErrors/broken_json (0.00s)
    --- PASS: TestErrors/wrong_method (0.00s)
    --- PASS: TestErrors/unknown_path (0.00s)
=== RUN   TestRequireToken
--- PASS: TestRequireToken (0.00s)
=== RUN   TestRealServer
--- PASS: TestRealServer (0.00s)
PASS
ok  	example.com/learn/httpt/api	0.010s
```

Things to notice:

- `httptest.NewRequest(method, target, body)` builds a server-side request. It **panics** on invalid input (fine in tests); the target can be a path like `/notes/1`. Set headers with `req.Header.Set`, and a context with `req.WithContext(ctx)`.
- `rec.Code`, `rec.Header()`, `rec.Body` (a `*bytes.Buffer`) give quick access. `rec.Result()` returns an `*http.Response` as a client would see it: status, headers as they were when the body was written, and the body.
- Testing through the **router** (`srv.ServeHTTP`) also tests the route patterns: a wrong method gives 405 and an unknown path 404, for free.
- If a handler never calls `WriteHeader`, the recorder reports 200, like a real server.
- Compare JSON carefully: `json.Encoder` adds a trailing newline, and field order follows the struct. For JSON with maps or unknown order, decode into a value (or `map[string]any`) and compare values, not strings.

### 5.3 Testing an HTTP client with a fake server

Code that **calls** an HTTP API needs the opposite: a fake **server** that plays the API. The client must let you set the base URL and the `*http.Client`:

```go
// Package weather is a client for a (pretend) remote weather API.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	BaseURL string       // injected, so tests can point it at a test server
	HTTP    *http.Client // injected, so tests can set timeouts
}

type Report struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_c"`
}

func (c *Client) Current(ctx context.Context, city string) (Report, error) {
	u := c.BaseURL + "/v1/current?city=" + url.QueryEscape(city)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Report{}, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return Report{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Report{}, fmt.Errorf("weather API: %s", res.Status)
	}
	var r Report
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return Report{}, fmt.Errorf("decode: %w", err)
	}
	return r, nil
}
```

```go
package weather

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCurrent(t *testing.T) {
	// A fake remote API: it also checks the request the client sends.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/current" || r.URL.Query().Get("city") != "São Paulo" {
			t.Errorf("unexpected request %s", r.URL) // Errorf is safe from the server goroutine; Fatal is not
			http.Error(w, "bad request", 400)
			return
		}
		fmt.Fprint(w, `{"city":"São Paulo","temp_c":27.5}`)
	}))
	defer ts.Close()

	c := &Client{BaseURL: ts.URL, HTTP: ts.Client()}
	got, err := c.Current(t.Context(), "São Paulo")
	if err != nil {
		t.Fatal(err)
	}
	if got.TempC != 27.5 {
		t.Errorf("got %+v", got)
	}
}

func TestCurrentErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"server error", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
			"weather API: 500 Internal Server Error"},
		{"bad json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"city":`) },
			"decode: unexpected EOF"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(tc.handler)
			defer ts.Close()
			c := &Client{BaseURL: ts.URL, HTTP: ts.Client()}
			_, err := c.Current(t.Context(), "x")
			if err == nil || err.Error() != tc.want {
				t.Errorf("err = %v; want %q", err, tc.want)
			}
		})
	}
}

func TestCurrentTimeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second): // a slow server...
		case <-r.Context().Done(): // ...that notices when the client gives up
		}
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	c := &Client{BaseURL: ts.URL, HTTP: ts.Client()}
	_, err := c.Current(ctx, "x")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v; want DeadlineExceeded", err)
	}
}
```

```bash
go test -v ./httpt/weather
```

```text
=== RUN   TestCurrent
--- PASS: TestCurrent (0.00s)
=== RUN   TestCurrentErrors
=== RUN   TestCurrentErrors/server_error
=== RUN   TestCurrentErrors/bad_json
--- PASS: TestCurrentErrors (0.00s)
    --- PASS: TestCurrentErrors/server_error (0.00s)
    --- PASS: TestCurrentErrors/bad_json (0.00s)
=== RUN   TestCurrentTimeout
--- PASS: TestCurrentTimeout (0.05s)
PASS
ok  	example.com/learn/httpt/weather	0.060s
```

- `httptest.NewServer` starts a real server on `127.0.0.1` with a random free port; `ts.URL` is its address, `ts.Client()` an `*http.Client` configured for it (and for `NewTLSServer`, one that trusts its test certificate). **Always `Close()` it** (`defer ts.Close()`). `Close` blocks until all outstanding requests on that server have finished.
- The handler runs in a **server goroutine**: use `t.Errorf` there, never `t.Fatal` (`FailNow` must be called from the test's own goroutine).
- Test the **failure modes**: 5xx status, broken JSON, timeouts, a closed connection (`hj, _ := w.(http.Hijacker); conn, _, _ := hj.Hijack(); conn.Close()`). These are exactly the cases that break in production.
- The timeout test above takes 50 ms of real time. Section 6.5 shows how to make such tests take zero time with `httptest.NewTestServer` and synctest.

### 5.4 `httptest.NewTestServer` (Go 1.27+)

`NewTestServer(t, handler)` is the newer, preferred constructor:

- It uses an **in-memory network** by default: no ports, no port exhaustion, and it works inside a synctest bubble.
- Its `Client()` sends **every** request to the test server, whatever host is in the URL (`https://api.weather.example/...` works), so code with hard-coded production URLs can still be tested if it accepts an `*http.Client`.
- It is shut down automatically by a `t.Cleanup`, and it fails the test if the handler panics.
- Call `server.Start()` if you really need a loopback listener (for example, to test with a non-Go client).

### 5.5 HTTP testing edge cases

| Case | What to do |
| --- | --- |
| Handler reads the body twice | The body is a stream; read it once (`io.ReadAll`) and reuse the bytes. |
| Need to test a streaming/flushing handler | `rec.Flushed` reports whether `Flush` was called; for real streaming use a test server and read the body incrementally. |
| Handler uses `r.PathValue("id")` | Only set when the request goes **through the mux**. Calling the handler func directly with `NewRequest("/notes/1")` gives an empty value. Use `req.SetPathValue("id", "1")` (Go 1.22+) or route through the mux. |
| Middleware | Wrap a tiny `next` handler and assert both that it was (or was not) called and what the middleware wrote. |
| Client must send headers/auth | Check `r.Header` inside the fake server handler; report with `t.Errorf`. |
| Redirects | The default client follows them. Set `CheckRedirect: func(...) error { return http.ErrUseLastResponse }` to inspect the 3xx itself. |
| `example.com` in tests | Since Go 1.26, `Server.Client()` of a loopback test server sends requests for `example.com` and its subdomains to the test server. |

---

## 6. testing/synctest

> **Requires Go 1.25+** (`synctest.Sleep` needs Go 1.27). In Go 1.24 the package existed only as an experiment behind `GOEXPERIMENT=synctest`, with a `Run` function that is now deprecated.

### 6.1 The problem: time and goroutines make tests slow and flaky

Testing code with timeouts, tickers, retries, debouncing or background goroutines traditionally meant either:

- **sleeping in the test** (`time.Sleep(2 * time.Second)` "to let things happen"): slow, and flaky on a busy CI machine where "things" take longer, or
- **rewriting the code** to take an injectable clock interface everywhere.

`testing/synctest` fixes this. It runs a function in an isolated **bubble** where:

1. **Time is fake.** Every bubble has its own clock, starting at midnight UTC on 2000-01-01. `time.Now`, `time.Sleep`, `time.After`, timers, tickers and `context.WithTimeout` all use it.
2. **Time only moves when every goroutine in the bubble is blocked.** Then the clock jumps straight to the next timer that would wake someone. A 30-second timeout takes zero real seconds.
3. **`synctest.Wait()`** blocks until every other goroutine in the bubble is **durably blocked**: "let everything that can run, run, then come back to me".

Your production code does not change at all: it keeps using the `time` package.

### 6.2 The API

| Function | Meaning |
| --- | --- |
| `synctest.Test(t, func(t *testing.T) { ... })` | Run `f` in a new bubble. Goroutines started inside belong to the bubble. When `f` returns, `Test` waits for all bubble goroutines to exit. |
| `synctest.Wait()` | Wait until all **other** goroutines in the bubble are durably blocked. |
| `synctest.Sleep(d)` (Go 1.27+) | Exactly `time.Sleep(d); synctest.Wait()`: advance the clock, then let everything settle. |

**Durably blocked** means blocked in a way that only another goroutine **in the same bubble** can end:

| Durably blocking (time can advance) | NOT durably blocking |
| --- | --- |
| Send/receive on a channel created in the bubble | Locking a `sync.Mutex` / `RWMutex` |
| `select` where every case is a bubble channel | Network I/O on real sockets, file I/O, system calls |
| `time.Sleep`, waiting on a bubble timer | Channels created **outside** the bubble |
| `sync.Cond.Wait`; `sync.WaitGroup.Wait` (if `Add`/`Go` was called in the bubble) | |

### 6.3 Example: a TTL cache with a background goroutine

```go
// Package cache is a TTL cache with a background goroutine that
// removes expired entries.
package cache

import (
	"sync"
	"time"
)

type entry struct {
	val     string
	expires time.Time
}

type Cache struct {
	mu   sync.Mutex
	data map[string]entry
	ttl  time.Duration
	stop chan struct{}
	done chan struct{}
}

// New starts a janitor goroutine that sweeps expired entries every interval.
func New(ttl, interval time.Duration) *Cache {
	c := &Cache{data: map[string]entry{}, ttl: ttl, stop: make(chan struct{}), done: make(chan struct{})}
	go c.janitor(interval)
	return c
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k] = entry{v, time.Now().Add(c.ttl)}
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.data[k]
	if !ok || time.Now().After(e.expires) {
		return "", false
	}
	return e.val, true
}

// Len counts stored entries, including expired ones not yet swept.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.data)
}

func (c *Cache) janitor(interval time.Duration) {
	defer close(c.done)
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case now := <-t.C:
			c.mu.Lock()
			for k, e := range c.data {
				if now.After(e.expires) {
					delete(c.data, k)
				}
			}
			c.mu.Unlock()
		case <-c.stop:
			return
		}
	}
}

// Close stops the janitor and waits for it to exit.
func (c *Cache) Close() {
	close(c.stop)
	<-c.done
}
```

```go
package cache

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now() // fake clock: 2000-01-01 00:00:00 UTC
		c := New(time.Minute, 10*time.Minute)
		defer c.Close() // the janitor must exit before the bubble ends

		c.Set("k", "v")

		time.Sleep(59 * time.Second) // returns instantly in real time
		if _, ok := c.Get("k"); !ok {
			t.Fatal("expired too early")
		}

		time.Sleep(2 * time.Second) // 61s after Set
		if _, ok := c.Get("k"); ok {
			t.Fatal("still there after the TTL")
		}
		t.Log("fake time passed:", time.Since(start))
	})
}

func TestJanitorSweeps(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(time.Minute, 10*time.Minute)
		defer c.Close()
		c.Set("a", "1")
		c.Set("b", "2")

		// Go 1.27+: Sleep = time.Sleep + Wait. After it, the janitor has
		// processed the tick at 10m and is blocked again.
		synctest.Sleep(10 * time.Minute)
		if n := c.Len(); n != 0 {
			t.Fatalf("Len = %d after the sweep; want 0", n)
		}
	})
}
```

```bash
go test -v ./synct/cache
```

```text
=== RUN   TestExpiry
    cache_test.go:26: fake time passed: 1m1s
--- PASS: TestExpiry (0.00s)
=== RUN   TestJanitorSweeps
--- PASS: TestJanitorSweeps (0.00s)
PASS
ok  	example.com/learn/synct/cache	0.003s
```

The test "waited" over a minute of cache TTL and ten minutes of janitor interval, and finished in about 0.00 s. The log shows exactly `1m1s` of fake time, every single run: no flakiness.

Why `synctest.Sleep` (and not just `time.Sleep`) in `TestJanitorSweeps`: `time.Sleep(10 * time.Minute)` wakes the test goroutine **and** the janitor's ticker at the same fake instant; which one runs first is not defined. `synctest.Sleep` also waits until the janitor has finished processing the tick and is blocked again, so `Len` is checked after the sweep.

### 6.4 Example: a debouncer

```go
// Package debounce calls a function once activity has stopped for a while.
package debounce

import (
	"sync"
	"time"
)

type Debouncer struct {
	mu    sync.Mutex
	delay time.Duration
	timer *time.Timer
	fn    func()
}

func New(delay time.Duration, fn func()) *Debouncer { return &Debouncer{delay: delay, fn: fn} }

// Trigger (re)starts the countdown. fn runs `delay` after the LAST Trigger.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, d.fn)
}
```

```go
package debounce

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestDebounce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		d := New(100*time.Millisecond, func() { calls.Add(1) })

		for range 5 { // a burst: one trigger every 50ms
			d.Trigger()
			time.Sleep(50 * time.Millisecond)
		}
		synctest.Wait()
		if n := calls.Load(); n != 0 {
			t.Fatalf("called %d times during the burst; want 0", n)
		}

		time.Sleep(50 * time.Millisecond) // now 100ms after the last Trigger
		synctest.Wait()                   // let the AfterFunc goroutine run
		if n := calls.Load(); n != 1 {
			t.Fatalf("called %d times; want exactly 1", n)
		}
	})
}
```

```text
=== RUN   TestDebounce
--- PASS: TestDebounce (0.00s)
PASS
ok  	example.com/learn/synct/debounce	0.003s
```

`time.AfterFunc` runs its function in a new goroutine. `synctest.Wait()` lets that goroutine run to completion before the test checks the counter.

### 6.5 HTTP inside a bubble

Real network sockets are not durably blocking, so a `httptest.NewServer` on a loopback port does not work in a bubble (time would never advance). Go 1.27's `httptest.NewTestServer` uses an in-memory network that does:

```go
package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"example.com/learn/httpt/weather"
)

// A "slow server" timeout test that takes no real time.
// httptest.NewTestServer (Go 1.27+) serves over an in-memory network that a
// synctest bubble understands. A real socket would not count as "durably
// blocked", so time would never advance.
func TestWeatherTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(30 * time.Second): // a very slow API
			case <-r.Context().Done(): // ...that stops when the client gives up
			}
		})) // closed automatically at the end of the test

		// The in-memory client sends EVERY request to srv, whatever the host.
		c := &weather.Client{BaseURL: "https://api.weather.example", HTTP: srv.Client()}

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		start := time.Now()
		_, err := c.Current(ctx, "Oslo")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v; want DeadlineExceeded", err)
		}
		t.Log("fake time waited:", time.Since(start))
	})
}
```

```text
=== RUN   TestWeatherTimeout
    client_test.go:38: fake time waited: 5s
--- PASS: TestWeatherTimeout (0.01s)
PASS
ok  	example.com/learn/synct/httpclient	0.011s
```

The client waited 5 seconds of fake time for a server that would take 30 seconds, and the test took a few milliseconds. For lower-level network code, `net.Pipe()` gives you an in-memory connection pair that also works in a bubble.

### 6.6 Deadlocks and leaks are reported, not hung

If every goroutine in a bubble is blocked and no timer can wake any of them, `synctest` knows nothing can ever happen, and fails the test **immediately** instead of hanging until the 10-minute `go test` timeout:

```go
//go:build demo_fail

package deadlock

import (
	"testing"
	"testing/synctest"
)

func TestForgotToSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		<-ch // nobody will ever send: in a bubble this is detected at once
	})
}

func TestLeakedGoroutine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		go func() {
			select {} // blocks forever, and the test forgot to stop it
		}()
	})
}
```

```text
--- FAIL: TestForgotToSend (0.00s)
panic: deadlock: all goroutines in bubble are blocked [recovered, repanicked]
```

```text
--- FAIL: TestLeakedGoroutine (0.00s)
panic: deadlock: main bubble goroutine has exited but blocked goroutines remain [recovered, repanicked]
```

The second message is why `cache_test.go` calls `defer c.Close()`: a bubble does not finish while its goroutines are still blocked. That makes synctest a goroutine **leak detector** too.

### 6.7 Rules and edge cases

| Rule | Detail |
| --- | --- |
| Do not touch bubble channels, timers or tickers from outside the bubble | It panics. Create them inside `synctest.Test`. |
| A `sync.WaitGroup` belongs to the bubble where `Add`/`Go` is first called | A **package-level** `var wg sync.WaitGroup` cannot be associated with a bubble (a `*WaitGroup` in a package variable can). |
| Mutex waits are not durable | Code that holds a mutex while waiting for time can make `Wait` return early. Usually fine, since mutexes are held briefly. |
| `t.Cleanup` functions registered in the bubble | Run inside the bubble, so they can use bubble channels. |
| Real I/O (files, sockets, `exec`) | Not durable; avoid it in bubbles, or replace it with in-memory versions. |
| `time.Now()` is 2000-01-01 at the start | Do not compare against real dates; compare against the start time. |
| `t.Parallel()`, `t.Run` and `t.Deadline` | Must not be called on the `t` passed into the bubble function. `t.Context()` works and is tied to the bubble. |
| Go 1.24 code with `synctest.Run` | Replace with `synctest.Test(t, ...)` and drop `GOEXPERIMENT=synctest`. |

---

## 7. Benchmarks and b.Loop

### 7.1 Writing a benchmark

A benchmark is a function `BenchmarkXxx(b *testing.B)` in a `_test.go` file. Since **Go 1.24**, the body is:

```go
func BenchmarkSomething(b *testing.B) {
	// setup (not measured)
	for b.Loop() {
		// code to measure
	}
	// cleanup (not measured)
}
```

The testing package calls the function once and lets `b.Loop()` return `true` as many times as needed to get a stable measurement (by default, about one second of running), then reports the time per iteration.

The code to benchmark, three ways to join strings:

```go
// Package concat joins strings in three different ways.
package concat

import "strings"

// Plus uses += in a loop: every step copies the whole string so far.
func Plus(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p
	}
	return s
}

// Builder grows one buffer.
func Builder(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

// BuilderGrow pre-sizes the buffer, so it allocates exactly once.
func BuilderGrow(parts []string) string {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	var b strings.Builder
	b.Grow(n)
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}
```

```go
package concat

import (
	"fmt"
	"strings"
	"testing"
)

func makeParts(n int) []string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = "word"
	}
	return parts
}

// The simplest benchmark: setup, then `for b.Loop()` (Go 1.24+).
func BenchmarkBuilder(b *testing.B) {
	parts := makeParts(100) // setup: not measured
	for b.Loop() {
		Builder(parts) // measured; the result is kept alive automatically
	}
}

// Sub-benchmarks compare implementations and input sizes in one table.
func BenchmarkConcat(b *testing.B) {
	impls := []struct {
		name string
		fn   func([]string) string
	}{
		{"plus", Plus},
		{"builder", Builder},
		{"grow", BuilderGrow},
		{"join", func(p []string) string { return strings.Join(p, "") }},
	}
	for _, size := range []int{10, 1000} {
		parts := makeParts(size)
		for _, impl := range impls {
			b.Run(fmt.Sprintf("impl=%s/n=%d", impl.name, size), func(b *testing.B) {
				b.ReportAllocs() // same as the -benchmem flag, for this benchmark
				for b.Loop() {
					impl.fn(parts)
				}
			})
		}
	}
}

// The old style (still valid, still common): loop to b.N yourself.
func BenchmarkBuilderOldStyle(b *testing.B) {
	parts := makeParts(100)
	b.ResetTimer() // exclude the setup above
	for i := 0; i < b.N; i++ {
		Builder(parts)
	}
}

// Custom metrics and throughput.
func BenchmarkJoinThroughput(b *testing.B) {
	parts := makeParts(1000)
	b.SetBytes(int64(4 * len(parts))) // bytes processed per op -> adds MB/s
	for b.Loop() {
		_ = strings.Join(parts, "")
	}
	b.ReportMetric(float64(len(parts)), "parts/op")
}

// RunParallel runs the body on GOMAXPROCS goroutines at once.
func BenchmarkBuilderParallel(b *testing.B) {
	parts := makeParts(100)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			Builder(parts)
		}
	})
}
```

Benchmarks are **not** run by a plain `go test`. Use `-bench` with a regular expression (`.` means all) and `-run '^$'` to skip the normal tests:

```bash
go test -run '^$' -bench . ./bench/concat
```

```text
goos: linux
goarch: amd64
pkg: example.com/learn/bench/concat
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkBuilder-4           	 1486196	       835.0 ns/op
BenchmarkConcat/impl=plus/n=10-4         	 3453577	       329.7 ns/op	     248 B/op	       9 allocs/op
BenchmarkConcat/impl=builder/n=10-4      	 9557325	       128.0 ns/op	     120 B/op	       4 allocs/op
BenchmarkConcat/impl=grow/n=10-4         	18042793	        61.89 ns/op	      48 B/op	       1 allocs/op
BenchmarkConcat/impl=join/n=10-4         	15589560	        78.38 ns/op	      48 B/op	       1 allocs/op
BenchmarkConcat/impl=plus/n=1000-4       	    1695	    786577 ns/op	 2137574 B/op	     999 allocs/op
BenchmarkConcat/impl=builder/n=1000-4    	  167410	      7320 ns/op	   12536 B/op	      12 allocs/op
BenchmarkConcat/impl=grow/n=1000-4       	  356374	      3491 ns/op	    4096 B/op	       1 allocs/op
BenchmarkConcat/impl=join/n=1000-4       	  220182	      5349 ns/op	    4096 B/op	       1 allocs/op
BenchmarkBuilderOldStyle-4               	 1823334	       640.5 ns/op
BenchmarkJoinThroughput-4                	  200967	      5690 ns/op	 703.04 MB/s	      1000 parts/op
BenchmarkBuilderParallel-4               	 2226073	       555.5 ns/op
PASS
ok  	example.com/learn/bench/concat	15.700s
```

How to read a line:

```text
BenchmarkConcat/impl=plus/n=1000-4    1695    786577 ns/op   2137574 B/op   999 allocs/op
│                                │    │       │              │              └ heap allocations per iteration
│                                │    │       │              └ bytes allocated per iteration
│                                │    │       └ average time per iteration
│                                │    └ number of iterations that were run
│                                └ GOMAXPROCS during the run (4 CPUs here)
└ name / sub-benchmark name
```

`+=` in a loop is quadratic: for 1000 parts it allocates 999 times and copies about 2 MB. `strings.Builder` with `Grow` allocates once. (The allocation columns appear because of `b.ReportAllocs()`; the `-benchmem` flag turns them on for every benchmark.)

### 7.2 Why `b.Loop` replaced `for i := 0; i < b.N; i++`

Before Go 1.24 you wrote `for i := 0; i < b.N; i++ { ... }`. That still works, but it has three traps that `b.Loop` removes:

| Problem with `b.N` loops | How `b.Loop` fixes it |
| --- | --- |
| The function is called **several times** with growing `b.N` (1, 100, 10 000...), so the setup before the loop runs several times too, and must be excluded with `b.ResetTimer()` | The function runs **once**; the timer starts at the first `b.Loop()` call and stops when it returns `false` |
| The compiler can **delete** the work if its result is unused | Calls inside `for b.Loop() { ... }` keep their arguments and results alive |
| Easy to use `b.N` for other things by mistake (as an input size) | `b.N` is only set after the loop, for custom metrics |

The second trap is the nastiest, because the benchmark looks great:

```go
package dce

import "testing"

// mix is small enough to be inlined, and has no side effects.
func mix(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	x ^= x >> 33
	return x
}

var input uint64 = 12345 // a variable: the compiler cannot assume its value

// WRONG: the result is unused and mix is inlined, so the compiler deletes
// the work. This times an empty loop.
func BenchmarkNaive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		mix(input)
	}
}

// Go 1.24+: inside `for b.Loop()`, arguments and results of calls are kept
// alive, so the work really happens on every iteration.
func BenchmarkLoop(b *testing.B) {
	for b.Loop() {
		mix(input)
	}
}

// b.Loop does NOT stop constant folding: with a constant argument the
// compiler computes mix(12345) once, at compile time.
func BenchmarkLoopConstant(b *testing.B) {
	for b.Loop() {
		mix(12345)
	}
}

// Feeding each result into the next call measures LATENCY (each call must
// wait for the previous one) instead of throughput.
var sink uint64

func BenchmarkChain(b *testing.B) {
	x := input
	for b.Loop() {
		x = mix(x)
	}
	sink = x
}
```

```text
goos: linux
goarch: amd64
pkg: example.com/learn/bench/dce
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkNaive-4          	1000000000	         0.1346 ns/op
BenchmarkLoop-4           	1000000000	         0.9250 ns/op
BenchmarkLoopConstant-4   	1000000000	         0.5273 ns/op
BenchmarkChain-4          	380971250	         3.150 ns/op
PASS
ok  	example.com/learn/bench/dce	2.811s
```

- `BenchmarkNaive` reports a fraction of a nanosecond: one CPU cycle is about 0.4 ns on this machine, so nothing is being computed. The compiler inlined `mix`, saw the result was unused, and deleted it.
- `BenchmarkLoop` does the real work: about 1 ns.
- `BenchmarkLoopConstant`: `b.Loop` keeps results alive, but it does **not** stop the compiler from computing `mix(12345)` at compile time. Benchmark with **realistic, non-constant inputs** (from a variable, a slice, a file).
- `BenchmarkChain` measures something different: each call waits for the previous result (latency, not throughput). Both can be the right question; know which one you are asking.

The rule `b.Loop` needs: the loop must be written exactly as `for b.Loop() { ... }`, and do not mix `b.Loop` and `b.N` loops in one benchmark. Before Go 1.24, the standard fix for dead code was a package-level **sink** variable (`sink = f(x)`).

### 7.3 The `testing.B` toolbox

| Method / flag | Use |
| --- | --- |
| `b.Run(name, func(b *testing.B))` | Sub-benchmarks: one per size or implementation. Names like `impl=plus/n=10` work well with benchstat. |
| `b.ReportAllocs()` / `-benchmem` | Add `B/op` and `allocs/op` columns. |
| `b.SetBytes(n)` | Bytes processed per iteration; adds an `MB/s` column. |
| `b.ReportMetric(v, "unit/op")` | Your own column (cache hit rate, items/op). |
| `b.RunParallel(func(pb *testing.PB) { for pb.Next() { ... } })` | Run the body on `GOMAXPROCS` goroutines: measures contention (locks, shared caches). |
| `b.StopTimer()` / `b.StartTimer()` | Exclude part of an iteration (expensive; avoid in tight loops). With `b.Loop`, setup outside the loop is excluded anyway. |
| `-benchtime=3s` or `-benchtime=1000x` | Run longer, or an exact number of iterations. |
| `-count=10` | Repeat each benchmark (needed for statistics). |
| `-cpu=1,2,4` | Repeat with different `GOMAXPROCS`. |
| `-cpuprofile cpu.out`, `-memprofile mem.out` | Write profiles; open with `go tool pprof cpu.out` (covered in 03.pro). |

### 7.4 Comparing results with benchstat

One run proves nothing: benchmark numbers are noisy (other programs, CPU frequency, caches). Run several times and let `benchstat` do the statistics:

```bash
go test -run '^$' -bench Concat -benchmem -count 6 -benchtime 200ms ./bench/concat > bench.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl bench.txt
```

```text
goos: linux
goarch: amd64
pkg: example.com/learn/bench/concat
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
                │      plus      │               builder                │                grow                 │                join                │
                │     sec/op     │    sec/op      vs base               │    sec/op     vs base               │   sec/op     vs base               │
Concat/n=10-4      256.55n ± 18%   103.95n ±  3%  -59.48% (p=0.002 n=6)   59.34n ±  3%  -76.87% (p=0.002 n=6)   75.46n ± 6%  -70.59% (p=0.002 n=6)
Concat/n=1000-4   759.446µ ±  9%    6.655µ ± 12%  -99.12% (p=0.002 n=6)   3.517µ ± 15%  -99.54% (p=0.002 n=6)   5.521µ ± 6%  -99.27% (p=0.002 n=6)
geomean             13.96µ          831.7n        -94.04%                 456.8n        -96.73%                 645.5n       -95.38%
```

`-col /impl` puts each `impl=` value in its own column and compares them with the first (`plus`). `± 4%` is the variation between runs; `p=0.002` says the difference is statistically significant (small p is good; benchstat prints `~` when the difference could be noise). The usual workflow is: `go test -bench … -count 10 > old.txt`, change the code, `… > new.txt`, then `benchstat old.txt new.txt`.

### 7.5 Benchmark edge cases and good practice

- Benchmark on a **quiet machine**, plugged in, with nothing else running. Laptops on battery throttle the CPU.
- Make sure the benchmark measures what users do: realistic input sizes and data shapes, warm caches if production has warm caches.
- A benchmark that fails a check should call `b.Fatal`; benchmarks can and should verify their results once (outside the loop).
- Benchmarks also run the package's `TestMain` and `init` functions.
- `-race` and `-cover` make code much slower: never publish numbers from such runs.
- Allocation counts are stable even when times are noisy; `allocs/op` regressions are great targets for CI checks (`testing.AllocsPerRun` in a normal test can assert them).

---

## 8. Fuzzing

### 8.1 What fuzzing is

A unit test checks inputs **you** thought of. A **fuzz test** checks a **property** on inputs the **computer** generates: millions of them, mutated from a seed corpus and guided by code coverage (inputs that reach new code are kept and mutated further). It is excellent at finding the edge cases nobody thinks of: empty strings, invalid UTF-8, huge numbers, digits where letters were expected.

Go has native fuzzing since **Go 1.18**. Coverage-guided fuzzing works on `amd64` and `arm64` (other architectures fuzz without coverage guidance).

### 8.2 A run-length encoder with a hidden bug

The first version of a run-length encoder: `"aaab"` becomes `"3a1b"`:

```go
// Encode replaces each run of a repeated character with count+character.
func Encode(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		b.WriteString(strconv.Itoa(j - i))
		b.WriteRune(runes[i])
		i = j
	}
	return b.String()
}

// Decode reverses Encode.
func Decode(s string) (string, error) {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && unicode.IsDigit(runes[j]) {
			j++
		}
		if j == i || j == len(runes) {
			return "", fmt.Errorf("malformed input at %d", i)
		}
		n, err := strconv.Atoi(string(runes[i:j]))
		if err != nil {
			return "", err
		}
		b.WriteString(strings.Repeat(string(runes[j]), n))
		i = j + 1
	}
	return b.String(), nil
}
```

The tests: a normal table test and a fuzz test for the same **round-trip property**, "decoding an encoded string gives back the original":

```go
package rle

import (
	"testing"
	"unicode/utf8"
)

// A normal table test: passes, and misses the bug.
func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"", "a", "aaab", "abc", "héééllo", "zzzzzzzzzzzz"} {
		got, err := Decode(Encode(s))
		if err != nil || got != s {
			t.Errorf("Decode(Encode(%q)) = %q, %v", s, got, err)
		}
	}
}

// The fuzz test: the same property, checked on generated inputs.
func FuzzRoundTrip(f *testing.F) {
	// Seed corpus: examples the fuzzer starts from (and that plain
	// `go test` runs as regular test cases).
	for _, s := range []string{"", "a", "aaab", "héééllo"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip("only valid UTF-8 is supported") // not a failure, just not interesting
		}
		enc := Encode(s)
		got, err := Decode(enc)
		if err != nil {
			t.Fatalf("Decode(%q) error: %v (input %q)", enc, err, s)
		}
		if got != s {
			t.Fatalf("round trip: %q -> %q -> %q", s, enc, got)
		}
	})
}
```

### 8.3 Anatomy of a fuzz test

| Part | Rule |
| --- | --- |
| `func FuzzXxx(f *testing.F)` | In a `_test.go` file, name starts with `Fuzz`. |
| `f.Add(args...)` | Adds a **seed** input. The argument types must match the fuzz function's parameters exactly (`f.Add(5)` for an `int64` parameter fails: use `f.Add(int64(5))`). |
| `f.Fuzz(func(t *testing.T, args...))` | Called exactly once. The first parameter is `*testing.T`; the others are the fuzzed values. |
| Allowed parameter types | `string`, `[]byte`, `bool`, `byte`, `rune`, `int`, `int8`…`int64`, `uint`, `uint8`…`uint64`, `float32`, `float64`. Build structs from these inside the function. |
| A failure | Any `t.Error`/`t.Fatal`, a **panic**, or `os.Exit`, or a call that runs too long (hang). |
| `t.Skip` | "Not an interesting input", not a failure. |
| The fuzz function | Must be fast, deterministic and free of global state; the same input must always give the same result. |

### 8.4 Running it

With a plain `go test`, a fuzz test is a **normal test**: it runs the seed inputs (and the files in `testdata/fuzz/FuzzXxx/`) once each. Both tests pass with the buggy code, because none of the seeds contain digits:

```bash
go test -v ./fuzz/rle
```

```text
=== RUN   TestRoundTrip
--- PASS: TestRoundTrip (0.00s)
=== RUN   FuzzRoundTrip
=== RUN   FuzzRoundTrip/seed#0
=== RUN   FuzzRoundTrip/seed#1
=== RUN   FuzzRoundTrip/seed#2
=== RUN   FuzzRoundTrip/seed#3
--- PASS: FuzzRoundTrip (0.00s)
    --- PASS: FuzzRoundTrip/seed#0 (0.00s)
    --- PASS: FuzzRoundTrip/seed#1 (0.00s)
    --- PASS: FuzzRoundTrip/seed#2 (0.00s)
    --- PASS: FuzzRoundTrip/seed#3 (0.00s)
PASS
ok  	example.com/learn/fuzz/rle	0.002s
```

To actually **fuzz**, pass `-fuzz` with a pattern that matches exactly **one** fuzz test, in **one** package. It runs until it finds a failure, you press Ctrl+C, or `-fuzztime` runs out:

```bash
go test -run '^$' -fuzz FuzzRoundTrip -fuzztime 30s ./fuzz/rle
```

One real run (fuzzing is random, so yours may find a different input):

```text
fuzz: elapsed: 0s, gathering baseline coverage: 0/4 completed
fuzz: elapsed: 0s, gathering baseline coverage: 4/4 completed, now fuzzing with 4 workers
fuzz: elapsed: 0s, execs: 26 (2776/sec), new interesting: 0 (total: 4)
--- FAIL: FuzzRoundTrip (0.01s)
    --- FAIL: FuzzRoundTrip (0.00s)
        rle_test.go:32: Decode("40") error: malformed input at 0 (input "0000")
    
    Failing input written to testdata/fuzz/FuzzRoundTrip/81476e3145e0ed8c
    To re-run:
    go test -run=FuzzRoundTrip/81476e3145e0ed8c
FAIL
exit status 1
FAIL	example.com/learn/fuzz/rle	0.012s
```

In 26 executions the fuzzer found that `"0000"` encodes to `"40"`, which `Decode` reads as "forty of... nothing". Any input containing digits is ambiguous in this format. The fuzzer then **minimized** the input (made it as small as possible while still failing) and saved it:

```bash
cat fuzz/rle/testdata/fuzz/FuzzRoundTrip/81476e3145e0ed8c
```

```text
go test fuzz v1
string("0000")
```

**Commit this file.** From now on a plain `go test` runs it as a regression test, forever.

### 8.5 Fixing the bug

The fix is a format change: put a `:` between the count and the character, so digits in the input are no longer ambiguous (`"0000"` becomes `"4:0"`):

```go
// Package rle implements run-length encoding: "aaab" <-> "3:a1:b".
package rle

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Encode replaces each run of a repeated character with "count:character",
// for example "aaab" -> "3:a1:b". The ':' separator makes digits in the
// input unambiguous: "0000" -> "4:0".
func Encode(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		b.WriteString(strconv.Itoa(j - i))
		b.WriteByte(':')
		b.WriteRune(runes[i])
		i = j
	}
	return b.String()
}

// Decode reverses Encode.
func Decode(s string) (string, error) {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && unicode.IsDigit(runes[j]) {
			j++
		}
		// We need at least one digit, then ':', then the character.
		if j == i || j+1 >= len(runes) || runes[j] != ':' {
			return "", fmt.Errorf("malformed input at %d", i)
		}
		n, err := strconv.Atoi(string(runes[i:j]))
		if err != nil {
			return "", err
		}
		b.WriteString(strings.Repeat(string(runes[j+1]), n))
		i = j + 2
	}
	return b.String(), nil
}
```

```bash
go test -v -run 'FuzzRoundTrip/81476e3145e0ed8c' ./fuzz/rle
go test -run '^$' -fuzz FuzzRoundTrip -fuzztime 10s ./fuzz/rle
```

```text
=== RUN   FuzzRoundTrip
=== RUN   FuzzRoundTrip/81476e3145e0ed8c
--- PASS: FuzzRoundTrip (0.00s)
    --- PASS: FuzzRoundTrip/81476e3145e0ed8c (0.00s)
PASS
ok  	example.com/learn/fuzz/rle	0.002s
```

```text
fuzz: elapsed: 0s, gathering baseline coverage: 0/58 completed
fuzz: elapsed: 0s, gathering baseline coverage: 58/58 completed, now fuzzing with 4 workers
fuzz: elapsed: 3s, execs: 52028 (17339/sec), new interesting: 5 (total: 63)
fuzz: elapsed: 6s, execs: 223887 (57286/sec), new interesting: 6 (total: 64)
fuzz: elapsed: 9s, execs: 223887 (0/sec), new interesting: 6 (total: 64)
fuzz: elapsed: 11s, execs: 223887 (0/sec), new interesting: 6 (total: 64)
PASS
ok  	example.com/learn/fuzz/rle	11.018s
```

"Baseline coverage: 58" means the fuzzer started from the 4 seeds, the saved failure, and the "interesting" inputs it generated and **cached** in earlier runs (in `$GOCACHE/fuzz`, not in your repository). The counters are updated in bursts, so a few lines with `0/sec` are normal.

### 8.6 What properties to fuzz

A fuzz test needs something to check without knowing the right answer. Good properties:

| Property | Example |
| --- | --- |
| **No panic** on any input | Parsers, decoders, anything fed with user input: just call it. |
| **Round trip** | `Decode(Encode(x)) == x`, `Unmarshal(Marshal(v)) == v`, `Parse(Format(t)) == t`. |
| **Oracle**: compare with another implementation | A fast version vs a simple slow one; your parser vs `strconv`. |
| **Invariants** of the output | Sorting returns the same elements in order; output is valid UTF-8; length never grows. |
| **Idempotence** | `Normalize(Normalize(x)) == Normalize(x)`. |

### 8.7 Fuzzing reference and edge cases

| Flag / fact | Meaning |
| --- | --- |
| `-fuzz=Name` | Fuzz the one target matching `Name`. Matching more than one is an error. Only one package at a time. |
| `-fuzztime=30s` or `-fuzztime=10000x` | How long, or how many executions. Default: forever. |
| `-fuzzminimizetime` | Time limit for minimizing a failing input (default 60 s). |
| `-parallel n` | Number of fuzzing worker processes (default `GOMAXPROCS`). |
| `-run=FuzzX/<file>` | Rerun one saved input. |
| `testdata/fuzz/FuzzX/` | Seed corpus and found failures: commit it. Files use the `go test fuzz v1` format, one value per line, in Go syntax. |
| `$GOCACHE/fuzz/` | The generated corpus: grows over time; clear with `go clean -fuzzcache`. |
| Slow inputs | A single execution that runs for 60 s is treated as a hang (`fuzzing process hung or terminated unexpectedly`) and reported as a failure. Keep each execution in the microsecond-to-millisecond range. |
| Memory | Each worker is a separate process; cap input sizes (`if len(s) > 1<<16 { t.Skip() }`) when the code is quadratic. |
| CI | Run the seeds on every commit (plain `go test`), and real fuzzing for a fixed time on a schedule (nightly). |

---

## 9. Examples as tests

### 9.1 Documentation that is tested

An **example function** is a function in a `_test.go` file whose name starts with `Example`. It is three things at once:

1. Documentation: `go doc` and pkg.go.dev show it next to the function it belongs to.
2. A test: if it ends with an `// Output:` comment, `go test` runs it and compares everything it printed to standard output with that comment.
3. Compiled code: even without an output comment it must compile, so documentation cannot rot silently.

### 9.2 A package and its examples

```go
// Package stack is a generic LIFO stack.
package stack

// Stack is a last-in, first-out collection. The zero value is ready to use.
type Stack[T any] struct{ items []T }

// Push adds v on top.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop removes and returns the top item. ok is false when the stack is empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Len returns the number of items.
func (s *Stack[T]) Len() int { return len(s.items) }

// Reverse returns a reversed copy of xs, using a stack.
func Reverse[T any](xs []T) []T {
	var s Stack[T]
	for _, x := range xs {
		s.Push(x)
	}
	out := make([]T, 0, len(xs))
	for v, ok := s.Pop(); ok; v, ok = s.Pop() {
		out = append(out, v)
	}
	return out
}
```

```go
package stack_test

import (
	"fmt"
	"maps"
	"slices"

	"example.com/learn/examples/stack"
)

// Example (no suffix) is the package-level example shown first in the docs.
func Example() {
	var s stack.Stack[string]
	s.Push("a")
	s.Push("b")
	top, _ := s.Pop()
	fmt.Println(top, s.Len())
	// Output: b 1
}

// ExampleReverse documents the function Reverse.
func ExampleReverse() {
	fmt.Println(stack.Reverse([]int{1, 2, 3}))
	fmt.Println(stack.Reverse([]string{}))
	// Output:
	// [3 2 1]
	// []
}

// ExampleStack_Pop documents the method Pop of type Stack.
// The suffix after a second underscore (lower-case) names a variant.
func ExampleStack_Pop_empty() {
	var s stack.Stack[int]
	v, ok := s.Pop()
	fmt.Println(v, ok)
	// Output: 0 false
}

// Map iteration order is random, so compare lines in any order.
func ExampleStack_Len() {
	sizes := map[string]int{}
	for _, name := range []string{"a", "bb", "ccc"} {
		var s stack.Stack[int]
		for range len(name) {
			s.Push(1)
		}
		sizes[name] = s.Len()
	}
	for _, k := range slices.Collect(maps.Keys(sizes)) {
		fmt.Println(k, sizes[k])
	}
	// Unordered output:
	// ccc 3
	// a 1
	// bb 2
}

// An example WITHOUT an output comment is compiled but not run.
// Useful for code that needs a network, a terminal or a real clock.
func ExampleStack() {
	var s stack.Stack[[]byte]
	s.Push([]byte("big payload"))
}
```

```bash
go test -v ./examples/stack
```

```text
=== RUN   Example
--- PASS: Example (0.00s)
=== RUN   ExampleReverse
--- PASS: ExampleReverse (0.00s)
=== RUN   ExampleStack_Pop_empty
--- PASS: ExampleStack_Pop_empty (0.00s)
=== RUN   ExampleStack_Len
--- PASS: ExampleStack_Len (0.00s)
PASS
ok  	example.com/learn/examples/stack	0.002s
```

`ExampleStack` has no output comment, so it was compiled but **not run**: it does not appear in the list.

### 9.3 Naming rules

The name decides where the example is shown in the documentation:

| Name | Documents |
| --- | --- |
| `Example()` | The package as a whole |
| `ExampleF()` | Function `F` |
| `ExampleT()` | Type `T` |
| `ExampleT_M()` | Method `M` of type `T` |
| `ExampleF_suffix()`, `ExampleT_M_suffix()` | A second example for the same thing; the suffix starts with a **lower-case** letter |

A wrong name is caught by `go vet`, which `go test` runs automatically, so the build fails:

```go
//go:build demo_vet

package stack_test

// Peek does not exist, so this example documents nothing.
func ExampleStack_Peek() {
	// Output:
}
```

```text
FAIL	example.com/learn/examples/stack [build failed]
FAIL
# example.com/learn/examples/stack_test
# [example.com/learn/examples/stack_test]
examples/stack/badname_example_test.go:6:1: ExampleStack_Peek refers to unknown field or method: Stack.Peek
```

### 9.4 Output comments

| Comment | Behaviour |
| --- | --- |
| `// Output: text` on one line, or `// Output:` followed by lines | Output must match exactly, after trimming leading and trailing white space of the whole output. |
| `// Unordered output:` | Same lines, any order. For maps, goroutines, anything without a fixed order. |
| `// Output:` with nothing after it | The example must print **nothing**. |
| No output comment | Compiled, not run. |

A mismatch shows both versions:

```go
//go:build demo_fail

package stack_test

import (
	"fmt"

	"example.com/learn/examples/stack"
)

func ExampleReverse_wrong() {
	fmt.Println(stack.Reverse([]int{1, 2, 3}))
	// Output: [1 2 3]
}
```

```text
--- FAIL: ExampleReverse_wrong (0.00s)
got:
[3 2 1]
want:
[1 2 3]
FAIL
FAIL	example.com/learn/examples/stack	0.002s
FAIL
```

Edge cases:

- Only **standard output** is compared. Text printed to `os.Stderr` (for example by `log`) is not.
- Output that changes between runs (times, random numbers, map order with `// Output:`, pointer addresses) makes the example flaky. Print stable values instead.
- A **whole-file example**: if an `_test.go` file contains exactly one example function plus other declarations (types, helper functions) and no tests or benchmarks, pkg.go.dev shows the entire file as the example.
- Write examples in the **black-box** package (`package stack_test`) so they show `stack.Reverse(...)` exactly as users write it.

---

## 10. Race detector

### 10.1 What a data race is

A **data race** happens when two goroutines access the same memory **at the same time**, at least one of them **writes**, and there is no synchronization (mutex, channel, atomic, WaitGroup...) between them. Its effects are undefined: lost updates, torn values, corrupted maps, crashes far from the bug. Races often stay hidden for months and appear only under load.

### 10.2 Finding races with `-race`

```go
// Package counter counts page views. It has a data race.
package counter

type Counter struct {
	views map[string]int
	total int
}

func New() *Counter { return &Counter{views: map[string]int{}} }

func (c *Counter) Hit(page string) {
	c.total++       // unsynchronized read-modify-write
	c.views[page]++ // unsynchronized map write
}

func (c *Counter) Total() int { return c.total }
```

```go
package counter

import (
	"sync"
	"testing"
)

func TestConcurrentHits(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1000 {
				c.Hit("/home")
			}
		})
	}
	wg.Wait()
	if got := c.Total(); got != 2000 {
		t.Errorf("Total = %d; want 2000", got)
	}
}
```

Without the race detector, the test **passes** (the two goroutines happened not to overlap this time):

```text
ok  	example.com/learn/race/counter	0.003s
```

With `-race`:

```bash
go test -race ./race/counter
```

```text
==================
WARNING: DATA RACE
Read at 0x00c0000402f8 by goroutine 9:
  example.com/learn/race/counter.(*Counter).Hit()
      race/counter/counter.go:12 +0x46
  example.com/learn/race/counter.TestConcurrentHits.func1()
      race/counter/counter_test.go:14 +0x41

Previous write at 0x00c0000402f8 by goroutine 10:
  example.com/learn/race/counter.(*Counter).Hit()
      race/counter/counter.go:12 +0x5e
  example.com/learn/race/counter.TestConcurrentHits.func1()
      race/counter/counter_test.go:14 +0x41
  ... (stack of where each goroutine was created, and more reports) ...
--- FAIL: TestConcurrentHits (0.00s)
    testing.go:1867: race detected during execution of test
FAIL
FAIL	example.com/learn/race/counter	0.010s
FAIL
```

How to read the report:

| Part | Meaning |
| --- | --- |
| `Read at 0x… by goroutine N` + stack | The access that was caught, with file and line (`counter.go:12` is `c.total++`) |
| `Previous write at 0x… by goroutine M` + stack | The conflicting access from the other goroutine |
| `Goroutine N created at` | Where each goroutine was started, to find the code path |
| `race detected during execution of test` | Any race fails the test, even if all checks passed |

The fix is ordinary synchronization:

```go
// Package fixed is the race-free version of counter.
package fixed

import "sync"

type Counter struct {
	mu    sync.Mutex
	views map[string]int
	total int
}

func New() *Counter { return &Counter{views: map[string]int{}} }

func (c *Counter) Hit(page string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.views[page]++
	c.total++
}

func (c *Counter) Total() int {
	c.mu.Lock() // reads need the lock too
	defer c.mu.Unlock()
	return c.total
}
```

```text
ok  	example.com/learn/race/fixed	1.011s
```

### 10.3 How it works and what it costs

- `-race` compiles the program with extra instrumentation around every memory access and synchronization operation (it is based on Google's ThreadSanitizer). At run time it tracks a **happens-before** relation using vector clocks and reports two accesses that are not ordered by it.
- It finds races that **actually happen during the run**. Code paths that are not executed are not checked, and there are no false positives: every report is a real race.
- Cost: typically **5–10x more memory** and **2–20x slower**. Use it in tests and CI, and maybe on a canary instance, not in normal production.
- It needs **cgo** (on Linux you need a C toolchain; `CGO_ENABLED=0 go test -race` fails with `-race requires cgo`) and a supported 64-bit platform (Linux, macOS, Windows and FreeBSD on amd64, Linux and macOS on arm64, and a few more).
- It works with every command: `go test -race`, `go run -race`, `go build -race`.

### 10.4 Options (`GORACE`)

| Setting | Meaning |
| --- | --- |
| `GORACE="halt_on_error=1"` | Exit at the first race instead of continuing |
| `GORACE="log_path=/tmp/race"` | Write reports to `/tmp/race.<pid>` instead of stderr |
| `GORACE="exitcode=66"` | Exit code when a race was found (66 is the default) |
| `GORACE="history_size=3"` | Remember more history (0–7) when reports show `failed to restore the stack` |
| `GORACE="strip_path_prefix=/home/me/"` | Shorter file paths in reports |

### 10.5 Race detector edge cases

| Case | Detail |
| --- | --- |
| "It passed with `-race`, so there are no races" | Only for the code paths and interleavings that ran. Run tests that use real concurrency (parallel subtests, many goroutines, `-count=10`). |
| `fatal error: concurrent map writes` | A different check: the runtime itself detects some concurrent map misuse, **with or without** `-race`, and crashes the program. Treat it as a race. |
| Races in test doubles | A spy or fake used from goroutines needs its own mutex (section 4). |
| Benign races | There are none in Go's memory model: "it is only a counter for statistics" is still undefined behaviour. Use `sync/atomic`. |
| `-race` and benchmarks | Valid for finding races in parallel benchmarks, but the timings are meaningless. |
| Too many goroutines or huge memory | `-race` programs need much more memory; very large tests may need to be split. |

---

## 11. Integration tests

### 11.1 Unit vs integration tests

| | Unit tests | Integration tests |
| --- | --- | --- |
| Tests | One package, with doubles for dependencies | Several parts together, with **real** dependencies: a database, a binary, a file system, a container |
| Speed | Milliseconds | Seconds to minutes |
| Needs | Nothing | Docker, credentials, network, build tools |
| Runs | On every save | Before merge, in CI, nightly |

You want both: fast unit tests for logic, and a smaller number of integration tests proving that the pieces really fit (SQL queries against a real database, a real HTTP round trip, the CLI binary with real flags).

The main question is: **how do you keep slow or environment-dependent tests out of the normal `go test ./...`?** Go gives you three switches.

### 11.2 Three ways to separate integration tests

```go
// Package kv is a tiny key-value store saved as JSON in a file.
package kv

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

type Store struct{ path string }

func Open(path string) *Store { return &Store{path: path} }

func (s *Store) load() (map[string]string, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil // a missing file is an empty store
	}
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	return m, json.Unmarshal(data, &m)
}

func (s *Store) Set(k, v string) error {
	m, err := s.load()
	if err != nil {
		return err
	}
	m[k] = v
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path) // atomic replace: never a half-written file
}

func (s *Store) Get(k string) (string, bool, error) {
	m, err := s.load()
	if err != nil {
		return "", false, err
	}
	v, ok := m[k]
	return v, ok, nil
}
```

```go
package kv

import (
	"os"
	"path/filepath"
	"testing"
)

// A unit test: fast, always runs.
func TestSetGet(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "kv.json"))
	if err := s.Set("a", "1"); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.Get("a"); v != "1" || !ok || err != nil {
		t.Fatalf("Get = %q %v %v", v, ok, err)
	}
}

// A slow test that is skipped with -short.
func TestManyWrites(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: skipped in -short mode")
	}
	s := Open(filepath.Join(t.TempDir(), "kv.json"))
	for i := range 200 {
		if err := s.Set("k", string(rune('a'+i%26))); err != nil {
			t.Fatal(err)
		}
	}
}

// A test that needs an external resource: it runs only when configured.
func TestBackupBucket(t *testing.T) {
	bucket := os.Getenv("KV_TEST_BUCKET")
	if bucket == "" {
		t.Skip("set KV_TEST_BUCKET to run this test")
	}
	t.Log("would upload a backup to", bucket)
}
```

| Switch | How | Good for |
| --- | --- | --- |
| `testing.Short()` | `go test -short` makes it `true`; tests call `t.Skip` | Slow tests that need nothing special: skipped during quick local runs |
| An **environment variable** | Skip unless `KV_TEST_BUCKET` (or `DATABASE_URL`...) is set | Tests that need credentials or a running service; CI sets the variable |
| A **build tag** | `//go:build integration` on the first line; run with `go test -tags integration` | Whole files of integration tests, including their imports and `TestMain` |

```bash
go test -short -v ./integration/kv
```

```text
=== RUN   TestSetGet
--- PASS: TestSetGet (0.00s)
=== RUN   TestManyWrites
    kv_test.go:23: slow: skipped in -short mode
--- SKIP: TestManyWrites (0.00s)
=== RUN   TestBackupBucket
    kv_test.go:37: set KV_TEST_BUCKET to run this test
--- SKIP: TestBackupBucket (0.00s)
PASS
ok  	example.com/learn/integration/kv	0.003s
```

### 11.3 A build-tagged integration test with `TestMain`

This test builds the real `kv` command once, then runs it as a separate process, exactly like a user would:

```go
// Command kv: kv set <key> <value> | kv get <key>. The file is $KV_FILE.
package main

import (
	"fmt"
	"io"
	"os"

	"example.com/learn/integration/kv"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "kv:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	path := os.Getenv("KV_FILE")
	if path == "" {
		path = "kv.json"
	}
	s := kv.Open(path)
	switch {
	case len(args) == 3 && args[0] == "set":
		return s.Set(args[1], args[2])
	case len(args) == 2 && args[0] == "get":
		v, ok, err := s.Get(args[1])
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("key %q not found", args[1])
		}
		fmt.Fprintln(out, v)
		return nil
	default:
		return fmt.Errorf("usage: kv set <key> <value> | kv get <key>")
	}
}
```

```go
//go:build integration

// This file is only compiled with: go test -tags integration ./...
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binary string // path of the kv binary built once for all tests

// TestMain runs once per package, before any test. Use it for expensive
// setup that all tests share: building a binary, starting a container.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "kv-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "kv")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build failed:", err)
		os.Exit(1)
	}

	code := m.Run() // run the tests

	os.RemoveAll(dir) // teardown (defers would NOT run after os.Exit)
	os.Exit(code)
}

// kvCmd runs the real binary as a separate process.
func kvCmd(t *testing.T, file string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, args...)
	cmd.Env = append(os.Environ(), "KV_FILE="+file)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func TestSetThenGet(t *testing.T) {
	file := filepath.Join(t.TempDir(), "store.json")

	if out, err := kvCmd(t, file, "set", "lang", "go"); err != nil {
		t.Fatalf("set: %v: %s", err, out)
	}
	out, err := kvCmd(t, file, "get", "lang")
	if err != nil || out != "go" {
		t.Fatalf("get = %q, %v; want \"go\"", out, err)
	}
}

func TestMissingKey(t *testing.T) {
	out, err := kvCmd(t, filepath.Join(t.TempDir(), "s.json"), "get", "nope")
	exitErr, ok := errors.AsType[*exec.ExitError](err) // Go 1.26+; errors.As before
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("err = %v; want exit code 1", err)
	}
	if want := `kv: key "nope" not found`; out != want {
		t.Errorf("output = %q; want %q", out, want)
	}
}
```

Without the tag the file is not even compiled:

```text
?   	example.com/learn/integration/cmd/kv	[no test files]
ok  	example.com/learn/integration/kv	0.034s
```

With the tag:

```bash
go test -tags integration -v ./integration/...
```

```text
=== RUN   TestSetThenGet
--- PASS: TestSetThenGet (0.00s)
=== RUN   TestMissingKey
--- PASS: TestMissingKey (0.00s)
PASS
ok  	example.com/learn/integration/cmd/kv	0.171s
=== RUN   TestSetGet
--- PASS: TestSetGet (0.00s)
=== RUN   TestManyWrites
--- PASS: TestManyWrites (0.04s)
=== RUN   TestBackupBucket
    kv_test.go:37: set KV_TEST_BUCKET to run this test
--- SKIP: TestBackupBucket (0.00s)
PASS
ok  	example.com/learn/integration/kv	0.040s
```

About `TestMain(m *testing.M)`:

- If a package defines it, `go test` calls it **instead of** running the tests directly. You call `m.Run()` to run them, and do setup before and teardown after.
- `os.Exit` skips deferred functions, so do teardown explicitly before it (as above), or move the body into a `run() int` helper that uses `defer` and call `os.Exit(run())`.
- Since Go 1.15 you may also just `return` from `TestMain`: the exit code of `m.Run()` is used automatically.
- `TestMain` is per package. `flag.Parse()` has already been called by `m.Run`; call it yourself first if `TestMain` needs custom flags.
- Prefer per-test setup with `t.Cleanup` and `t.TempDir` when the setup is cheap. `TestMain` is for the expensive, shared part (building a binary, starting one container for the whole package).

### 11.4 Real dependencies in containers

For databases, queues and caches, the common approach is to start the real service in Docker for the test:

- **Testcontainers** (`github.com/testcontainers/testcontainers-go`) starts a container from Go, waits until it is ready, gives you its address, and removes it at the end. Modules exist for PostgreSQL, MySQL, Redis, Kafka and many more.
- **docker compose** in CI, with the address passed through an environment variable; tests skip when it is not set.

Patterns that keep such tests reliable:

| Pattern | Why |
| --- | --- |
| Each test creates its **own data** (unique IDs, a fresh schema or database per test or package) | Tests do not depend on each other or on order. |
| Use transactions rolled back in `t.Cleanup` | Fast, clean isolation when the code under test allows it. |
| Run packages that share one database with `-p 1`, or give each package its own database | Packages run in parallel by default. |
| Wait for readiness (poll with a timeout), never `time.Sleep(5 * time.Second)` | Startup time varies wildly on CI. |
| Use `t.Context()` or a timeout for every external call | A hung dependency must not hang CI for 10 minutes (the default `go test -timeout`). |

### 11.5 Coverage from integration tests (Go 1.20+)

`go test -cover` only measures code run by tests in the same process. To measure what an integration test exercises in a **binary**, build it with `-cover` and set `GOCOVERDIR`:

```bash
go build -cover -o bin/kv ./integration/cmd/kv
mkdir covdata
GOCOVERDIR=covdata KV_FILE=bin/kv.json bin/kv set lang go
GOCOVERDIR=covdata KV_FILE=bin/kv.json bin/kv get lang
GOCOVERDIR=covdata KV_FILE=bin/kv.json bin/kv get missing
go tool covdata percent -i=covdata
```

```text
go
	example.com/learn/integration/cmd/kv		coverage: 82.4% of statements
	example.com/learn/integration/kv		coverage: 79.2% of statements
kv: key "missing" not found
```

`go tool covdata textfmt -i=covdata -o cov.out` converts it to the usual profile format, so `go tool cover -html=cov.out` works too. Integration and unit coverage can be merged with `go tool covdata merge`.

### 11.6 Testing a `main` package without a subprocess

Building a binary is the most realistic test, but slower. The `run(args, stdout) error` pattern used in `cmd/kv/main.go` (and in [17.projects](../../01.basics/17.projects/README.md)) lets an ordinary test call `run([]string{"get", "x"}, &buf)` directly. A common split: many fast tests against `run`, and a few integration tests against the real binary. For larger command-line tools, `github.com/rogpeppe/go-internal/testscript` runs script files that describe commands and expected output.

---

## 12. Assertion libraries

### 12.1 Go's default: no assertions

The standard library has no `assert` functions on purpose. The Go FAQ argues that assertions tend to make people skip writing good failure messages, and that plain `if` with `t.Errorf` keeps tests readable as normal Go code. Many Go projects (including the standard library) use no assertion library at all. Others use one happily. Both are fine; what matters is that **a failure message tells you what went wrong without opening the test file**.

All the libraries below are compared on the same buggy function (it forgets to lower-case tags):

```go
// Package profile builds user profiles.
package profile

import "strings"

type Profile struct {
	Name  string
	Email string
	Tags  []string
	Admin bool
}

// New normalizes the input. (It has a bug: tags are not lower-cased.)
func New(name, email string, tags ...string) Profile {
	return Profile{
		Name:  strings.TrimSpace(name),
		Email: strings.ToLower(email),
		Tags:  tags,
	}
}
```

### 12.2 Standard library only

```go
//go:build demo_fail

package profile

import (
	"reflect"
	"testing"
)

func TestStdlib(t *testing.T) {
	got := New(" Ana ", "ANA@X.IO", "Go", "SQL")
	want := Profile{Name: "Ana", Email: "ana@x.io", Tags: []string{"go", "sql"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("New() = %+v\nwant     %+v", got, want)
	}
}
```

```text
--- FAIL: TestStdlib (0.00s)
    stdlib_test.go:14: New() = {Name:Ana Email:ana@x.io Tags:[Go SQL] Admin:false}
        want     {Name:Ana Email:ana@x.io Tags:[go sql] Admin:false}
FAIL
FAIL	example.com/learn/assert/profile	0.004s
FAIL
go: downloading go.yaml.in/yaml/v3 v3.0.5
```

Fine for small values. For big structs, you have to spot the difference yourself. Remember `reflect.DeepEqual` treats a `nil` slice and an empty slice as **different**, and compares unexported fields too.

Small generic helpers remove most of the repetition without a dependency:

```go
package profile

import (
	"slices"
	"testing"
)

// Two tiny generic helpers cover most needs without a dependency.
func equal[T comparable](t testing.TB, got, want T) {
	t.Helper() // report the caller's line, not this one
	if got != want {
		t.Errorf("got %v; want %v", got, want)
	}
}

func equalSlices[T comparable](t testing.TB, got, want []T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestNewHelpers(t *testing.T) {
	p := New(" Ana ", "ANA@X.IO", "go")
	equal(t, p.Name, "Ana")
	equal(t, p.Email, "ana@x.io")
	equal(t, p.Admin, false)
	equalSlices(t, p.Tags, []string{"go"})
}
```

### 12.3 `github.com/google/go-cmp/cmp`: readable diffs

`cmp.Diff(want, got)` returns `""` when equal, and a diff otherwise. It is not an assertion library: you still write the `if` and the message.

```go
//go:build demo_fail

package profile

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGoCmp(t *testing.T) {
	got := New(" Ana ", "ANA@X.IO", "Go", "SQL")
	want := Profile{Name: "Ana", Email: "ana@x.io", Tags: []string{"go", "sql"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("New() mismatch (-want +got):\n%s", diff)
	}
}
```

```text
--- FAIL: TestGoCmp (0.00s)
    cmp_test.go:15: New() mismatch (-want +got):
          profile.Profile{
          	Name:  "Ana",
          	Email: "ana@x.io",
          	Tags: []string{
        - 		"go",
        + 		"Go",
        - 		"sql",
        + 		"SQL",
          	},
          	Admin: false,
          }
FAIL
FAIL	example.com/learn/assert/profile	0.004s
FAIL
```

Lines starting with `-` are from `want`, `+` from `got` (the convention is `cmp.Diff(want, got)` and the message says `(-want +got)`).

| go-cmp option (`cmpopts`) | Use |
| --- | --- |
| `cmpopts.EquateEmpty()` | Treat `nil` and empty slices/maps as equal |
| `cmpopts.SortSlices(less)` | Compare slices ignoring order |
| `cmpopts.IgnoreFields(T{}, "ID", "CreatedAt")` | Skip fields you cannot predict |
| `cmpopts.EquateApproxTime(time.Second)`, `cmpopts.EquateApprox(0, 1e-9)` | Tolerances for times and floats |
| `cmp.AllowUnexported(T{})` / `cmpopts.IgnoreUnexported(T{})` | `cmp` **panics** on unexported fields unless you choose one of these |
| `cmp.Comparer(func(a, b T) bool)` | Custom equality for a type |

The diff output is deliberately **unstable** (it randomly varies some spaces), so never compare diff strings themselves.

### 12.4 `github.com/stretchr/testify`: assert and require

The most popular assertion library:

```go
//go:build demo_fail

package profile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestify(t *testing.T) {
	got := New(" Ana ", "ANA@X.IO", "Go", "SQL")

	require.NotEmpty(t, got.Name)          // require: stop the test on failure (t.FailNow)
	assert.Equal(t, "ana@x.io", got.Email) // assert: report and continue (t.Errorf)
	assert.Equal(t, []string{"go", "sql"}, got.Tags, "tags must be lower-case")
	assert.False(t, got.Admin)
}
```

```text
--- FAIL: TestTestify (0.00s)
    testify_test.go:17: 
        	Error Trace:	assert/profile/testify_test.go:17
        	Error:      	Not equal: 
        	            	expected: []string{"go", "sql"}
        	            	actual  : []string{"Go", "SQL"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1,4 +1,4 @@
        	            	 ([]string) (len=2) {
        	            	- (string) (len=2) "go",
        	            	- (string) (len=3) "sql"
        	            	+ (string) (len=2) "Go",
        	            	+ (string) (len=3) "SQL"
        	            	 }
        	Test:       	TestTestify
        	Messages:   	tags must be lower-case
FAIL
FAIL	example.com/learn/assert/profile	0.005s
FAIL
```

| Package | On failure | Like |
| --- | --- | --- |
| `assert` | Reports and **continues** | `t.Errorf` |
| `require` | Reports and **stops** the test | `t.Fatalf` |

Notes on testify:

- The argument order is `(t, expected, actual)`. Swapping them gives confusing messages ("expected: Go, actual: go").
- `assert.Equal` uses `ObjectsAreEqual`: `bytes.Equal` for `[]byte`, otherwise `reflect.DeepEqual`. So `int(1)` and `int64(1)` are **not** equal; `assert.EqualValues` converts types first.
- Useful helpers: `ErrorIs`, `ErrorAs`, `ElementsMatch` (any order), `JSONEq`, `Eventually` (poll until true; prefer synctest for time), `InDelta`, `Len`, `Contains`, `Panics`.
- `require` calls `t.FailNow`, so like `t.Fatal` it must only be used in the test's own goroutine, never inside a goroutine you started or inside an HTTP handler of a test server.
- `testify/mock` and `testify/suite` exist too; most Go code prefers plain table tests and the doubles from section 4.

### 12.5 `github.com/matryer/is`: minimal

```go
//go:build demo_fail

package profile

import (
	"testing"

	"github.com/matryer/is"
)

func TestIs(t *testing.T) {
	is := is.New(t)
	got := New(" Ana ", "ANA@X.IO", "Go", "SQL")
	is.Equal(got.Email, "ana@x.io")
	is.Equal(got.Tags, []string{"go", "sql"}) // tags must be lower-case
}
```

```text
	is_test.go:15: [Go SQL] != [go sql] // tags must be lower-case
--- FAIL: TestIs (0.00s)
FAIL
FAIL	example.com/learn/assert/profile	0.004s
FAIL
```

`is` has a tiny API (`Equal`, `True`, `NoErr`, `Fail`), stops at the first failure, and uses the **comment on the failing line** as the message. It prints colours unless `NO_COLOR` is set or `-nocolor` is passed.

### 12.6 Choosing

| Option | Pick it when |
| --- | --- |
| Standard library + small helpers | You want zero dependencies and maximum clarity; libraries and the standard library itself do this |
| `go-cmp` | You compare structs, slices or nested data. Often combined with the standard library approach |
| `testify` | Your team already knows it, or you like one-line assertions; very common in applications |
| `is` | You want something smaller than testify |

Whatever you choose, use one style per project, put `want`/`got` (or `expected`/`actual`) in a consistent order, and make sure every failure message names the input that failed.

---

## 13. Quick reference

| You want to... | Do |
| --- | --- |
| Run tests in parallel | `t.Parallel()` first line; tune with `-parallel n` |
| Clean up after parallel subtests | `t.Cleanup(f)`, not `defer` |
| Find order dependence | `go test -shuffle=on`, `-count=5` |
| Store test inputs | `testdata/` (ignored by the build); paths are relative to the package dir |
| Regenerate golden files | custom `-update` flag: `go test ./pkg -update`, then review the diff |
| Temporary files | `t.TempDir()`; in-memory: `fstest.MapFS` |
| Keep debug files | `t.ArtifactDir()` + `go test -artifacts` (Go 1.26+) |
| Test only the public API | `package foo_test` in the same folder |
| Expose internals to external tests only | `export_test.go` in `package foo` |
| Replace a dependency | Small consumer-side interface + stub/spy/fake; mocks with `go tool mockgen` |
| Test a handler | `rec := httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))` |
| Test an HTTP client | `srv := httptest.NewTestServer(t, h)` (Go 1.27+) or `httptest.NewServer(h)`; use `srv.Client()` |
| Test timers/goroutines without sleeping | `synctest.Test(t, func(t *testing.T){ ... synctest.Wait() })` (Go 1.25+) |
| Advance fake time and settle | `synctest.Sleep(d)` (Go 1.27+) |
| Benchmark | `for b.Loop() { ... }` (Go 1.24+); `go test -run '^$' -bench . -benchmem` |
| Compare benchmark runs | `-count 10` twice, then `benchstat old.txt new.txt` |
| Fuzz | `FuzzX(f *testing.F)` + `f.Add` + `f.Fuzz`; `go test -fuzz FuzzX -fuzztime 30s ./pkg` |
| Re-run a fuzz failure | `go test -run FuzzX/<id> ./pkg`; commit `testdata/fuzz/` |
| Testable documentation | `ExampleT_M()` + `// Output:` (or `// Unordered output:`) |
| Find data races | `go test -race ./...` |
| Skip slow tests locally | `if testing.Short() { t.Skip(...) }` + `go test -short` |
| Separate integration tests | `//go:build integration` + `go test -tags integration ./...` |
| Shared expensive setup | `func TestMain(m *testing.M)` + `m.Run()` |
| Coverage of a built binary | `go build -cover` + `GOCOVERDIR=dir` + `go tool covdata percent -i=dir` |
| Readable struct diffs | `cmp.Diff(want, got)` |

| Version | Testing feature used in this topic |
| --- | --- |
| Go 1.15 | `TestMain` may return without `os.Exit` |
| Go 1.17 | `go test -shuffle` |
| Go 1.18 | Native fuzzing |
| Go 1.20 | `go build -cover`, `GOCOVERDIR`, `go tool covdata` |
| Go 1.22 | Per-iteration loop variables (no more `tc := tc`), `Request.SetPathValue` |
| Go 1.24 | `b.Loop`, `t.Context`, `t.Chdir`, `tool` directives in `go.mod` (`go tool mockgen`) |
| Go 1.25 | `testing/synctest`, `t.Output`, `t.Attr`, `sync.WaitGroup.Go` |
| Go 1.26 | `t.ArtifactDir` and `-artifacts`, `errors.AsType`, `cryptotest.SetGlobalRandom` |
| Go 1.27 | `synctest.Sleep`, `httptest.NewTestServer`, `go test` runs the `stdversion` vet check |

---

## 14. Common mistakes and gotchas

1. **`defer` cleanup in a test with parallel subtests.** It runs before the subtests. Use `t.Cleanup`.
2. **Sharing mutable state between parallel tests**, including package variables and test doubles without a mutex. Run with `-race`.
3. **`t.Setenv` or `t.Chdir` in a parallel test**: it panics.
4. **Forgetting that packages run in parallel** (`-p`) and sharing one database between them.
5. **Running `-update` and committing golden files without reading the diff.**
6. **Writing files into the package directory or `testdata`** from a test. Use `t.TempDir()`.
7. **A glob that matches nothing**, so a data-driven test silently tests nothing. Fail when there are no inputs.
8. **Mocking everything**, including third-party types, so tests check call sequences instead of behaviour. Prefer fakes; mock only interactions that matter.
9. **`t.Fatal` (or testify's `require`) from a goroutine or a test-server handler.** Use `t.Error`, or send the error back to the test goroutine.
10. **Forgetting `ts.Close()`** on `httptest.NewServer` (leaks goroutines and ports). `NewTestServer` closes itself.
11. **Calling a handler directly and expecting `r.PathValue` to be set.** Route through the mux or call `req.SetPathValue`.
12. **`time.Sleep` in tests to "wait for goroutines".** Slow and flaky. Use channels, `WaitGroup`, or `synctest.Wait`.
13. **Using real network sockets inside a synctest bubble**: time never advances. Use `httptest.NewTestServer` or `net.Pipe`.
14. **Benchmarks whose work the compiler deletes** (sub-nanosecond results), or with constant inputs that get folded. Use `b.Loop` and realistic, non-constant inputs.
15. **Comparing single benchmark runs.** Use `-count` and `benchstat`.
16. **Mismatched `f.Add` types** (`f.Add(1)` for an `int64` parameter) and fuzz functions that depend on global state or time.
17. **Not committing `testdata/fuzz/`** after the fuzzer finds a bug, so the regression test is lost.
18. **Examples with unstable output** (maps with `// Output:`, times, pointers).
19. **Believing `-race` proves there are no races.** It only checks what ran.
20. **`os.Exit` in `TestMain` before teardown**, or doing slow setup in `TestMain` that only some tests need.
21. **Swapping expected and actual** in testify, giving backwards messages.

## 15. Summary

- `t.Parallel()` pauses a test until the serial tests at its level finish, then runs it with the other parallel ones. Use `t.Cleanup` for shared resources, never `defer`, and keep process-wide state out of parallel tests.
- `testdata/` holds inputs and golden files; regenerate golden files with an `-update` flag and review the diff. Use `t.TempDir`, `fstest.MapFS` and (Go 1.26+) `t.ArtifactDir` for files.
- `package foo_test` tests the public API from outside; `export_test.go` exposes internals only to tests.
- Test doubles replace dependencies through small, consumer-defined interfaces: stubs for canned answers, spies to record, fakes for working in-memory versions, mocks for strict interaction checks.
- `httptest.NewRecorder` tests handlers without a network; `httptest.NewServer`/`NewTestServer` give clients a fake API to talk to.
- `testing/synctest` (Go 1.25+) runs tests in a bubble with a fake clock that jumps when all goroutines are blocked, so time-based code is tested instantly and deterministically; it also reports deadlocks and leaks.
- Benchmarks use `for b.Loop()` (Go 1.24+), report allocations, and are compared statistically with `benchstat`.
- Fuzz tests check properties on generated inputs; failures are minimized and saved in `testdata/fuzz` as permanent regression tests.
- Example functions with `// Output:` are documentation that `go test` verifies.
- `go test -race` finds data races that actually happen during the run; run it in CI.
- Integration tests use real dependencies and are separated with `-short`, environment variables or build tags; `TestMain` does shared setup; `go build -cover` measures binaries.
- Assertion libraries are optional; good failure messages are not. `go-cmp` is the go-to tool for diffs.

## 16. Practice questions

1. Write three tests where two are parallel and one is serial. Predict the `=== PAUSE` / `=== CONT` order of `go test -v`, then check. What changes with `-parallel 1`?
2. A test opens a database, starts three parallel subtests that use it, and closes it with `defer db.Close()`. What goes wrong and how do you fix it?
3. Add a golden-file test for a function that renders a Markdown table. Make the `-update` flag create missing files. How do you stop a teammate from accidentally committing a broken golden file?
4. Rewrite a test that uses `os.ReadFile("testdata/config.json")` so the code under test reads through an `fs.FS`, and test it with `fstest.MapFS`.
5. When would you choose `package cart` over `package cart_test` for a test? Give one example of each, and one case where `export_test.go` is the right tool.
6. For a `PaymentService` that depends on a payment gateway, write a stub that makes every charge fail, a spy that records charges, and a fake that keeps balances. Which test would you write with each one?
7. Write a handler test for `DELETE /notes/{id}` using `httptest.NewRecorder`, covering 204, 404 and 400. Then write a client test with a fake server that returns a 503 first and a 200 on the second request, to test retries.
8. Test a function `Retry(ctx, attempts, backoff, f)` that sleeps between attempts (1 s, 2 s, 4 s...) using `synctest`. Assert the exact fake time when each attempt happens.
9. Benchmark `fmt.Sprintf("%d", n)` against `strconv.Itoa(n)` with `b.Loop`, `ReportAllocs` and `-count 10`, and compare them with `benchstat`. Why should `n` not be a constant?
10. Write a fuzz test for a function `Clamp(x, lo, hi int) int`. Which properties can you check without knowing the right answer? What should happen when `lo > hi`?
11. Write an `ExampleParse` with `// Output:` and an `ExampleTally` that prints a map. Which output comment must the second one use, and why?
12. Write a program with a data race that `go test` (without `-race`) passes 100 times in a row. Find it with `-race`, fix it two different ways (mutex, atomic), and explain why "it is only a statistics counter" is not a valid excuse.
13. Set up an integration test for a PostgreSQL repository that is skipped unless `DATABASE_URL` is set, creates its own schema per test, and cleans up with `t.Cleanup`. How do you stop two packages' integration tests from clashing?
14. Take a failing `reflect.DeepEqual` comparison of two large structs and rewrite it with `cmp.Diff`, ignoring an `UpdatedAt` field and treating nil and empty slices as equal.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can test a handler, an HTTP client and time-based code without real sleeps or real network.
- [ ] You can choose between a stub, a spy, a fake and a mock, and justify the choice.
- [ ] You can write and read a benchmark, a fuzz test and a race report.
- [ ] You can keep integration tests out of the fast test run and still run them in CI.

---

[← 06.concurrency-patterns](../06.concurrency-patterns/README.md) | [↑ 02.advanced](../README.md) | [08.modules-in-depth →](../08.modules-in-depth/README.md)
