# Tooling

> **Level:** Advanced · **Lessons:** 8 · Part of [03.pro](../README.md)

## Goal

Formatting, linting, go fix, gopls, delve and supply-chain security.

Go is famous for its tools as much as for its language. A professional Go project uses the same small set every day: `gofmt` so nobody argues about style, `go vet` and linters to catch bugs the compiler accepts, `go fix` to move code to modern idioms automatically, `gopls` to navigate and refactor in any editor, Delve to debug, `govulncheck` and the module checksum database to keep dependencies safe, and a `Makefile` (or task runner) so that every developer and the CI run exactly the same commands. This topic shows each tool on real code, with the output it produces, the configuration you need, and the traps.

> All examples target **Go 1.27** (tested with go1.27.5 on linux/amd64) and the tool versions current at the time of writing: **staticcheck 2026.2.2**, **golangci-lint 2.16**, **gopls 0.25**, **Delve 1.27**, **govulncheck 1.11**. Every command was run to confirm the output shown; file paths, addresses, PIDs, timings and the order of some diagnostics differ on your machine. Third-party tools release often: check their changelogs when something behaves differently. Features newer than Go 1.21 are marked with their version; the big ones are the `tool` directive (Go 1.24), the rewritten `go fix` with modernizers (Go 1.26), and the new modernizers, the `%w` pointer check in vet, and `stdversion` in `go test` (Go 1.27).

## Contents

- [1. gofmt and goimports](#1-gofmt-and-goimports)
  - [1.1 One style for everyone](#11-one-style-for-everyone)
  - [1.2 Seeing what gofmt changes](#12-seeing-what-gofmt-changes)
  - [1.3 gofmt flags](#13-gofmt-flags)
  - [1.4 `-s`: simplify](#14--s-simplify)
  - [1.5 `-r`: rewrite rules](#15--r-rewrite-rules)
  - [1.6 goimports: gofmt plus import management](#16-goimports-gofmt-plus-import-management)
  - [1.7 Formatting in CI](#17-formatting-in-ci)
  - [1.8 Edge cases](#18-edge-cases)
  - [1.9 Practice](#19-practice)
- [2. go vet](#2-go-vet)
  - [2.1 What vet is for](#21-what-vet-is-for)
  - [2.2 A file full of bugs that compile](#22-a-file-full-of-bugs-that-compile)
  - [2.3 The analyzers](#23-the-analyzers)
  - [2.4 vet inside `go test`](#24-vet-inside-go-test)
  - [2.5 `stdversion`: using APIs newer than your `go` line](#25-stdversion-using-apis-newer-than-your-go-line)
  - [2.6 Extra analyzers with `-vettool`](#26-extra-analyzers-with--vettool)
  - [2.7 Other flags](#27-other-flags)
  - [2.8 Edge cases](#28-edge-cases)
  - [2.9 Practice](#29-practice)
- [3. staticcheck and golangci-lint](#3-staticcheck-and-golangci-lint)
  - [3.1 Beyond vet](#31-beyond-vet)
  - [3.2 Code that passes vet but not the linters](#32-code-that-passes-vet-but-not-the-linters)
  - [3.3 Configuring staticcheck](#33-configuring-staticcheck)
  - [3.4 golangci-lint v2](#34-golangci-lint-v2)
  - [3.5 Duplicates, `uniq-by-line` and limits](#35-duplicates-uniq-by-line-and-limits)
  - [3.6 Fixing automatically, formatting, and only new issues](#36-fixing-automatically-formatting-and-only-new-issues)
  - [3.7 Silencing findings](#37-silencing-findings)
  - [3.8 Which linters to enable](#38-which-linters-to-enable)
  - [3.9 Running linters in CI and editors](#39-running-linters-in-ci-and-editors)
  - [3.10 Edge cases](#310-edge-cases)
  - [3.11 Practice](#311-practice)
- [4. go fix and modernizers](#4-go-fix-and-modernizers) (Go 1.26+)
  - [4.1 What `go fix` is now](#41-what-go-fix-is-now)
  - [4.2 Old-fashioned code](#42-old-fashioned-code)
  - [4.3 Fixes follow your `go` version](#43-fixes-follow-your-go-version)
  - [4.4 The modernizers in Go 1.27](#44-the-modernizers-in-go-127)
  - [4.5 `//go:fix inline`: automatic API migrations](#45-gofix-inline-automatic-api-migrations)
  - [4.6 Using go fix safely](#46-using-go-fix-safely)
  - [4.7 Edge cases](#47-edge-cases)
  - [4.8 Practice](#48-practice)
- [5. gopls power features](#5-gopls-power-features)
  - [5.1 Install and check](#51-install-and-check)
  - [5.2 The demo file](#52-the-demo-file)
  - [5.3 Navigation](#53-navigation)
  - [5.4 Safe rename](#54-safe-rename)
  - [5.5 Code actions and refactoring](#55-code-actions-and-refactoring)
  - [5.6 Diagnostics, analyzers and hints](#56-diagnostics-analyzers-and-hints)
  - [5.7 Inlay hints and code lenses](#57-inlay-hints-and-code-lenses)
  - [5.8 Settings](#58-settings)
  - [5.9 Other useful features](#59-other-useful-features)
  - [5.10 Edge cases](#510-edge-cases)
  - [5.11 Practice](#511-practice)
- [6. Debugging with Delve](#6-debugging-with-delve)
  - [6.1 The buggy program](#61-the-buggy-program)
  - [6.2 Ways to start Delve](#62-ways-to-start-delve)
  - [6.3 A first session: breakpoints, stepping, printing](#63-a-first-session-breakpoints-stepping-printing)
  - [6.4 Conditional breakpoints: stop only when it matters](#64-conditional-breakpoints-stop-only-when-it-matters)
  - [6.5 Stack, frames and goroutines](#65-stack-frames-and-goroutines)
  - [6.6 Breakpoint power tools](#66-breakpoint-power-tools)
  - [6.7 Moving around](#67-moving-around)
  - [6.8 Debugging tests, binaries and servers](#68-debugging-tests-binaries-and-servers)
  - [6.9 dlv trace: printf debugging without editing code](#69-dlv-trace-printf-debugging-without-editing-code)
  - [6.10 Editor integration](#610-editor-integration)
  - [6.11 Edge cases](#611-edge-cases)
  - [6.12 Practice](#612-practice)
- [7. govulncheck and supply-chain security](#7-govulncheck-and-supply-chain-security)
  - [7.1 govulncheck: only the vulnerabilities you actually reach](#71-govulncheck-only-the-vulnerabilities-you-actually-reach)
  - [7.2 Fixing it](#72-fixing-it)
  - [7.3 Modes and flags](#73-modes-and-flags)
  - [7.4 go.sum and the checksum database](#74-gosum-and-the-checksum-database)
  - [7.5 The module proxy and private modules](#75-the-module-proxy-and-private-modules)
  - [7.6 Reading what is inside a binary](#76-reading-what-is-inside-a-binary)
  - [7.7 Reproducible and locked-down builds](#77-reproducible-and-locked-down-builds)
  - [7.8 Reviewing dependencies before you add them](#78-reviewing-dependencies-before-you-add-them)
  - [7.9 A CI job for supply-chain checks](#79-a-ci-job-for-supply-chain-checks)
  - [7.10 Practice](#710-practice)
- [8. Makefiles and task runners](#8-makefiles-and-task-runners)
  - [8.1 The project](#81-the-project)
  - [8.2 A complete Makefile for a Go project](#82-a-complete-makefile-for-a-go-project)
  - [8.3 Using it](#83-using-it)
  - [8.4 Makefile rules you must know](#84-makefile-rules-you-must-know)
  - [8.5 Pinning tools with the tool directive (Go 1.24+)](#85-pinning-tools-with-the-tool-directive-go-124)
  - [8.6 Alternatives: Task, just, Mage, and plain scripts](#86-alternatives-task-just-mage-and-plain-scripts)
  - [8.7 CI calls the same targets](#87-ci-calls-the-same-targets)
  - [8.8 Edge cases](#88-edge-cases)
  - [8.9 Practice](#89-practice)
- [9. Quick reference](#9-quick-reference)
- [10. Common mistakes and gotchas](#10-common-mistakes-and-gotchas)
- [11. Summary](#11-summary)
- [12. Practice questions](#12-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

Most examples live in one module, `example.com/tool`, with one folder per example; commands run from its root. Sections 7 and 8 use two tiny modules of their own (`example.com/vulnapp` and `example.com/hello`), because they are about whole modules.

```text
tool/
├── go.mod              module example.com/tool (go 1.27)
├── .golangci.yml       section 3
├── fmtdemo/            section 1: badly formatted code
├── vetdemo/            section 2: bugs that compile
├── shadowdemo/         section 2: a custom vet analyzer
├── lintdemo/           section 3: code that passes vet but not linters
├── oldstyle/           section 4: old-fashioned code for go fix
├── mathx/, app/        section 4: //go:fix inline API migration
├── shapes/             section 5: gopls
└── cmd/avg/            section 6: a bug to find with Delve
```

Install the third-party tools used here once (each is a normal Go program; section 8.5 shows how to pin them per project instead):

```bash
go install golang.org/x/tools/cmd/goimports@latest
go install golang.org/x/tools/gopls@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
```

`go install` puts binaries in `$(go env GOPATH)/bin` (usually `~/go/bin`): make sure it is on your `PATH`. golangci-lint recommends its prebuilt binaries over `go install`; both work.

---

## 1. gofmt and goimports

### 1.1 One style for everyone

`gofmt` formats Go source code in **the** standard style: tabs for indentation, spaces for alignment, a fixed placement of braces and blank lines. It has almost no options, on purpose. Every Go project looks the same, code reviews never discuss style, and diffs only show real changes. The Go proverb says: *"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite."*

Rule for professional work: **all code is gofmt-ed, always**. Configure your editor to format on save (gopls does it), and fail CI when a file is not formatted.

### 1.2 Seeing what gofmt changes

A file written without care:

```go
package fmtdemo
import "fmt"
import "strings"
type User struct{
Name string
Age int
Email string `json:"email"`
}
func Greet(u User)string{
if u.Name==""{return "hello, stranger"}
s:=[]string{"hello",u.Name}
for i:=0;i<len(s);i++{ s[i]=strings.TrimSpace(s[i]) }
return fmt.Sprintf("%s, %s",s[0],s[1])
}
var m = map[string]User{"a": User{Name: "A"}, "b": User{Name: "B"}}
```

It compiles. `gofmt -l` **lists** files that are not formatted, and `-d` shows a **diff** instead of changing anything:

```bash
gofmt -l .
gofmt -d fmtdemo/messy.go
```

```text
fmtdemo/messy.go
diff fmtdemo/messy.go.orig fmtdemo/messy.go
--- fmtdemo/messy.go.orig
+++ fmtdemo/messy.go
@@ -1,15 +1,23 @@
 package fmtdemo
+
 import "fmt"
 import "strings"
-type User struct{
-Name string
-Age int
-Email string `json:"email"`
-}
-func Greet(u User)string{
-if u.Name==""{return "hello, stranger"}
-s:=[]string{"hello",u.Name}
-for i:=0;i<len(s);i++{ s[i]=strings.TrimSpace(s[i]) }
-return fmt.Sprintf("%s, %s",s[0],s[1])
-}
+
+type User struct {
+	Name  string
+	Age   int
+	Email string `json:"email"`
+}
+
+func Greet(u User) string {
+	if u.Name == "" {
+		return "hello, stranger"
+	}
+	s := []string{"hello", u.Name}
+	for i := 0; i < len(s); i++ {
+		s[i] = strings.TrimSpace(s[i])
+	}
+	return fmt.Sprintf("%s, %s", s[0], s[1])
+}
+
 var m = map[string]User{"a": User{Name: "A"}, "b": User{Name: "B"}}
```

Notice what gofmt does **not** do: it does not merge the two `import` lines, does not reorder or remove imports, does not rename anything, and does not wrap long lines. It only changes layout.

### 1.3 gofmt flags

| Flag | Effect |
| --- | --- |
| (none) | Print the formatted file to standard output |
| `-l` | List files whose formatting differs (no output = all formatted) |
| `-d` | Print a diff |
| `-w` | Rewrite the files in place |
| `-s` | **Simplify** code as well (see below) |
| `-r 'pattern -> replacement'` | Rewrite expressions matching a pattern |
| `-e` | Report all syntax errors, not just the first 10 |

`gofmt` works on files and directories (recursively). The `go fmt ./...` command runs `gofmt -l -w` on the packages you name and prints the files it changed.

### 1.4 `-s`: simplify

`-s` applies a few safe simplifications. The most common one removes repeated type names in composite literals:

```bash
gofmt -s -d fmtdemo/messy.go | tail -4
```

```text
+	return fmt.Sprintf("%s, %s", s[0], s[1])
+}
+
+var m = map[string]User{"a": {Name: "A"}, "b": {Name: "B"}}
```

Other `-s` rewrites: `s[a:len(s)]` → `s[a:]`, and `for x, _ = range v` → `for x = range v`. Many teams run `gofmt -s` everywhere; `golangci-lint`'s gofmt formatter does it by default.

### 1.5 `-r`: rewrite rules

`-r` replaces every expression matching a pattern. Single lowercase letters in the pattern are wildcards that match any expression:

```bash
gofmt -r 'strings.TrimSpace(a) -> strings.Trim(a, " ")' -d fmtdemo/messy.go
```

The diff contains this line:

```text
+		s[i] = strings.Trim(s[i], " ")
```

`-r` is purely syntactic: it does not know types or imports. For anything smarter, use `go fix` with `//go:fix inline` (section 4) or gopls rename (section 5).

### 1.6 goimports: gofmt plus import management

[`goimports`](https://pkg.go.dev/golang.org/x/tools/cmd/goimports) does everything gofmt does, **and** manages imports:

- adds missing imports (it searches the standard library, your module and the module cache),
- removes unused imports,
- merges separate `import` declarations into one block, sorts them, and groups standard library imports first.

```go
package fmtdemo

import (
	"os"
	"example.com/tool/internal/util"
	"github.com/google/go-cmp/cmp"
	"fmt"
)

func Show(a, b any) {
	fmt.Fprintln(os.Stdout, cmp.Diff(a, b), util.X)
	_ = filepath.Join("a", "b")
}
```

`filepath` is used but not imported, and the imports are in random order. `goimports -local example.com/tool` fixes both and puts your own module's packages in a **third group**:

```bash
goimports -local example.com/tool fmtdemo/imports.go
```

```go
package fmtdemo

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/go-cmp/cmp"

	"example.com/tool/internal/util"
)
```

And on `messy.go`, goimports merges the two import lines that gofmt left alone:

```go
import (
	"fmt"
	"strings"
)
```

| goimports flag | Effect |
| --- | --- |
| `-l`, `-d`, `-w` | Same as gofmt |
| `-local prefix` | Put imports starting with `prefix` after third-party imports (comma-separated list allowed) |
| `-format-only` | Do not add or remove imports; only format and group |

Notes:

- When two packages have the same name (for example two `log` packages), goimports may pick the wrong one. Check new imports it adds.
- gopls does the same work on save (`source.organizeImports`), with the same `-local` setting (`"local"` in its settings).
- [`gofumpt`](https://github.com/mvdan/gofumpt) is a popular, **stricter** formatter (a superset of gofmt rules: no empty lines at the start of blocks, grouped `var`s, and more). It is optional; gopls and golangci-lint can use it.

### 1.7 Formatting in CI

`gofmt -l` prints nothing when everything is formatted, but its exit status is 0 either way, so CI needs to check the output:

```bash
test -z "$(gofmt -s -l .)" || { echo "run gofmt -s -w ."; gofmt -s -l .; exit 1; }
```

Section 8 has a `fmt-check` Makefile target that does the same, and `golangci-lint fmt --diff` (section 3) does it for all configured formatters.

### 1.8 Edge cases

| Situation | What to know |
| --- | --- |
| Generated code | Format it too (most generators call `go/format`). Files with a `// Code generated ... DO NOT EDIT.` header are still formatted by gofmt, but skipped by most linters |
| Syntax errors | gofmt refuses to format a file that does not parse, and reports the error |
| Different Go versions | The formatting rules are stable, but **Go 1.27 fixed column-alignment logic** that varied across CPU architectures. Running Go 1.27's gofmt on already formatted code can produce small whitespace changes in a few files. Update all developers and CI together |
| Long lines | gofmt never wraps lines. Break them yourself where it helps readability |
| `go/format` package | The same formatter as a library: `format.Source(src)` for code generators |
| Vendored code | `gofmt -l .` walks into `vendor/` and `testdata/`; use `go fmt ./...` (which works on packages) or exclude them |

### 1.9 Practice

1. Take any small Go file, delete all indentation and most spaces, and run `gofmt -d`. Which changes surprised you?
2. Write a composite literal of `[]Point{Point{1, 2}, Point{3, 4}}` and simplify it with `gofmt -s`.
3. Use `gofmt -r 'a[b:len(a)] -> a[b:]' -l .` on a project. Did it find anything?
4. Add a CI step (or a git pre-commit hook) that fails when a file is not formatted.

---

## 2. go vet

### 2.1 What vet is for

The compiler rejects code that is **invalid**. `go vet` reports code that is **valid but almost certainly wrong**: a `Printf` with the wrong number of arguments, a mutex copied by value, a forgotten `cancel`, an `errors.As` that can never match. Its checks are chosen to have **very few false positives**, so a vet warning is worth fixing, not silencing.

```bash
go vet ./...            # all packages of the module
go vet ./pkg            # one package
go vet -printf=false ./...          # all analyzers except printf
go vet -copylocks -lostcancel ./... # only these two
```

`go vet` exits with status 1 when it finds something, so it works directly in CI.

### 2.2 A file full of bugs that compile

```go
// Package vetdemo contains bugs that compile but that go vet finds.
package vetdemo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

type NotFound struct{ Key string }

func (e *NotFound) Error() string { return "not found: " + e.Key }

type Counter struct {
	mu sync.Mutex
	n  int
}

type Config struct {
	Name string `json:"name"`
	Port int    `json:"port,omitempty" yaml:port`
}

func Report(name string, count int) string {
	return fmt.Sprintf("%s has %d items, %d errors", name, count)
}

type Timeout struct{ Op string }

func (t Timeout) Error() string { return t.Op + ": timeout" }

func Wrap(op string) error {
	return fmt.Errorf("request failed: %w", &Timeout{op}) // *Timeout, but Timeout is the error
}

func Value(c Counter) int { // copies the mutex
	return c.n
}

func Fetch(ctx context.Context) error {
	ctx, _ = context.WithTimeout(ctx, time.Second) // cancel func discarded
	return ctx.Err()
}

func Dial(host string, port int) (net.Conn, error) {
	return net.Dial("tcp", fmt.Sprintf("%s:%d", host, port)) // breaks with IPv6
}

func Process(items []string) {
	var wg sync.WaitGroup
	for _, it := range items {
		go func() {
			wg.Add(1) // too late: Wait may already have returned
			defer wg.Done()
			_ = it
		}()
	}
	wg.Wait()
}

func Parse(data []byte) Config {
	var c Config
	json.Unmarshal(data, c) // not a pointer
	return c
}

func IsNotFound(err error) bool {
	var nf NotFound
	return errors.As(err, &nf) // *NotFound implements error, NotFound does not
}

func Sum(xs []int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
	fmt.Println("done") // never runs
	return 0
}

func Check(x int) bool {
	return x > 0 || x > 0
}

func Stamp(t time.Time) string {
	return t.Format("2006-02-01")
}
```

```bash
go build ./vetdemo && echo "compiles fine"
go vet ./vetdemo
```

```text
compiles fine
vetdemo/vetdemo.go:25:2: struct field tag `json:"port,omitempty" yaml:port` not compatible with reflect.StructTag.Get: bad syntax for struct tag value
vetdemo/vetdemo.go:29:39: fmt.Sprintf format %d reads arg #3, but call has 2 args
vetdemo/vetdemo.go:37:37: %w wants operand of error type Timeout, not pointer type *Timeout (defeats errors.Is)
vetdemo/vetdemo.go:40:14: Value passes lock by value: example.com/tool/vetdemo.Counter contains sync.Mutex
vetdemo/vetdemo.go:45:7: the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak
vetdemo/vetdemo.go:50:37: address format "%s:%d" does not work with IPv6
vetdemo/vetdemo.go:57:10: WaitGroup.Add called from inside new goroutine
vetdemo/vetdemo.go:67:16: call of Unmarshal passes non-pointer as second argument
vetdemo/vetdemo.go:73:9: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type
vetdemo/vetdemo.go:82:2: unreachable code
vetdemo/vetdemo.go:87:9: redundant or: x > 0 || x > 0
vetdemo/vetdemo.go:91:19: 2006-02-01 should be 2006-01-02
```

(vet runs analyzers in parallel, so the order of the lines changes between runs; it is sorted by line here.) Twelve real bugs, all in code that compiles:

| Line | Analyzer | Bug | Fix |
| --- | --- | --- | --- |
| 25 | `structtag` | `yaml:port` has no quotes, so `reflect` cannot read **any** tag on that field (even `json`) | `yaml:"port"` |
| 29 | `printf` | Three verbs, two arguments: prints `%!d(MISSING)` | Pass the third argument |
| 37 | `printf` (new check in **Go 1.27**) | Wrapping `*Timeout` when the **value** type `Timeout` implements `error`: `errors.As(err, &Timeout{})` and type switches on `Timeout` will not match | Wrap `Timeout{op}`, not `&Timeout{op}` |
| 40 | `copylocks` | Passing a struct with a `sync.Mutex` by value copies the lock; the copy protects nothing | Pass `*Counter` |
| 45 | `lostcancel` | The timer and goroutine behind the context leak until the timeout fires | `ctx, cancel := ...; defer cancel()` |
| 50 | `hostport` (Go 1.25+) | `"::1:80"` is not a valid IPv6 address with port | `net.JoinHostPort(host, strconv.Itoa(port))` |
| 57 | `waitgroup` (Go 1.25+) | `Add` inside the goroutine may run after `Wait` returned | `Add` before `go`, or `wg.Go(f)` (Go 1.25+) |
| 67 | `unmarshal` | `Unmarshal` into a value cannot change it, so it always returns an error | `json.Unmarshal(data, &c)` |
| 73 | `errorsas` | `NotFound` (non-pointer) does not implement `error`; this `As` can never succeed | `var nf *NotFound` |
| 82 | `unreachable` | Code after `return` never runs | Delete it, or fix the control flow |
| 87 | `bools` | `x > 0 \|\| x > 0`: a copy-paste mistake, probably meant another condition | Fix the condition |
| 91 | `timeformat` | Go's reference date is `2006-01-02`; `2006-02-01` swaps month and day | `"2006-01-02"` |

### 2.3 The analyzers

`go tool vet help` lists them. In Go 1.27:

| Analyzer | Finds |
| --- | --- |
| `appends` | `append(s)` with no values to append |
| `asmdecl`, `framepointer` | Mismatches between Go assembly and Go declarations |
| `assign` | Useless self-assignments `x = x` |
| `atomic` | `x = atomic.AddInt64(&x, 1)` (non-atomic assignment of an atomic result) |
| `bools` | Redundant or impossible boolean expressions |
| `buildtag` | Malformed `//go:build` lines, misplaced build tags |
| `cgocall` | Passing Go pointers to C in ways the cgo rules forbid |
| `composites` | Unkeyed fields in composite literals of **imported** struct types (they break when the struct gains a field) |
| `copylocks` | Locks (`sync.Mutex`, `sync.WaitGroup`, anything with a `Lock` method...) copied by value |
| `defers` | `defer log.Println(time.Since(start))`: the argument is evaluated **at the defer**, not at return |
| `directive` | Misplaced or misspelled `//go:debug` directives |
| `errorsas` | Invalid second argument to `errors.As` |
| `hostport` | `fmt.Sprintf("%s:%d", host, port)` passed to `net.Dial` |
| `httpresponse` | Using `resp` before checking the error of `http.Get` and friends |
| `ifaceassert` | Interface-to-interface assertions that can never succeed |
| `loopclosure` | Loop variables captured by goroutines (only reports code in modules **before Go 1.22**, where variables were shared between iterations) |
| `lostcancel` | Discarded `cancel` functions from `context.With*` |
| `nilfunc` | `if f == nil` where `f` is a function **declaration** (always false) |
| `printf` | Format string / argument mismatches in `fmt`, `log`, `testing` and **your own** printf-like wrappers (detected automatically) |
| `shift` | Shifts by more than the width of the integer |
| `sigchanyzer` | `signal.Notify` with an unbuffered channel (signals can be lost) |
| `slog` | Mismatched key/value pairs in `log/slog` calls |
| `stdmethods` | Methods named like well-known ones with the wrong signature (`String() int`, `WriteTo(...)`, `MarshalJSON`...) |
| `stdversion` | Standard library symbols newer than the module's `go` version (2.5) |
| `stringintconv` | `string(i)` with an integer (makes a rune, not a decimal string) |
| `structtag` | Malformed struct tags, duplicate `json`/`xml` names |
| `testinggoroutine` | `t.Fatal` called from a goroutine started by a test |
| `tests` | Malformed test, benchmark, fuzz and example names and signatures |
| `timeformat` | The `2006-02-01` layout mistake |
| `unmarshal` | Non-pointer arguments to `json`/`xml`/`gob` unmarshal functions |
| `unreachable` | Code that can never run |
| `unsafeptr` | Invalid `uintptr` to `unsafe.Pointer` conversions |
| `unusedresult` | Ignored results of functions like `fmt.Sprintf`, `errors.New`, `strings.TrimSpace` |
| `waitgroup` | `wg.Add` called inside the new goroutine |

`go tool vet help NAME` prints the full documentation of one analyzer, with examples.

### 2.4 vet inside `go test`

`go test` runs a **high-confidence subset** of vet on every package before running the tests, and fails the package if it finds something. In Go 1.27 the subset is: `atomic`, `bools`, `buildtag`, `directive`, `errorsas`, `ifaceassert`, `nilfunc`, `printf`, `stdversion` (new in Go 1.27), `stringintconv` and `tests`. For the package above:

```bash
go test ./vetdemo
```

```text
# example.com/tool/vetdemo
# [example.com/tool/vetdemo]
vetdemo/vetdemo.go:87:9: redundant or: x > 0 || x > 0
vetdemo/vetdemo.go:73:9: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type
vetdemo/vetdemo.go:29:39: fmt.Sprintf format %d reads arg #3, but call has 2 args
vetdemo/vetdemo.go:37:37: %w wants operand of error type Timeout, not pointer type *Timeout (defeats errors.Is)
FAIL	example.com/tool/vetdemo [build failed]
FAIL
```

`go test -vet=off` disables this (only for speed in special cases), and `go test -vet=all` runs every analyzer. The subset is not a replacement for running `go vet ./...` in CI.

### 2.5 `stdversion`: using APIs newer than your `go` line

A module that says `go 1.24` promises to build with Go 1.24. If its code calls `strings.CutLast` (added in Go 1.27), it still compiles with a Go 1.27 toolchain, but breaks for users on 1.24-1.26:

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	dir, file, ok := strings.CutLast("a/b/c.txt", "/")
	fmt.Println(dir, file, ok)
}
```

```bash
go build . && echo build-ok
go vet .
```

```text
build-ok
main.go:9:27: strings.CutLast requires go1.27 or later (module is go1.24)
```

Either raise the `go` line in `go.mod` (`go get go@1.27`) or avoid the new API. Since Go 1.27, `go test` runs this check too.

### 2.6 Extra analyzers with `-vettool`

`go vet -vettool=PROGRAM` runs a different analysis program instead of the built-in one. Any program built with the [`golang.org/x/tools/go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) framework (`singlechecker` or `multichecker`) works. A classic example is **shadow**, which is not part of vet because it has false positives:

```go
package shadowdemo

import "os"

func Load(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if len(data) == 0 {
		data, err := os.ReadFile(path + ".default") // shadows data and err
		if err != nil {
			return nil, err
		}
		_ = data
	}
	return data, err
}
```

```bash
go install golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest
go vet ./shadowdemo && echo "plain vet: no findings"
go vet -vettool=$(which shadow) ./shadowdemo
```

```text
plain vet: no findings
shadowdemo/s.go:8:3: declaration of "data" shadows declaration at line 6
shadowdemo/s.go:8:9: declaration of "err" shadows declaration at line 6
```

The bug: `:=` inside the `if` declares **new** `data` and `err`, so the default file's content is thrown away and `Load` returns the empty `data`. Writing your own analyzer is a good way to enforce project-specific rules; the same analyzers can then run in `gopls` and `golangci-lint`.

### 2.7 Other flags

| Flag | Effect |
| --- | --- |
| `-NAME`, `-NAME=false` | Enable only / disable one analyzer |
| `-json` | Machine-readable output |
| `-c=N` | Show N lines of context around each problem |
| `-printf.funcs=Logf,Errorf` | Treat these functions as printf-like (usually automatic) |
| `-tags=integration` | Build tags, like `go build` |
| `-vettool=prog` | Use another analysis tool |

### 2.8 Edge cases

| Situation | What to know |
| --- | --- |
| A finding you are sure is wrong | Very rare. Rewrite the code so the intent is clear (usually possible); vet has no "ignore" comment |
| Files behind build tags | vet only checks files in the current build. Run it with each important tag set (`-tags`) and `GOOS` |
| Generated code | vet checks it too: fix the generator |
| `loopclosure` silent in new code | Correct: since Go 1.22, each loop iteration has its own variable (see `go.mod`'s `go` line) |
| Speed | vet type-checks everything, so it takes about as long as a build; results are cached |

### 2.9 Practice

1. Write a printf-like wrapper `func logf(format string, args ...any)` that calls `fmt.Printf`. Call it with a wrong argument count. Does vet notice?
2. Add `defer fmt.Println("took", time.Since(start))` to a function and read what the `defers` analyzer says.
3. Write a test named `Testparse` and one with a wrong signature. What does `go test` say?
4. Install the `shadow` analyzer and run it on a project of yours. How many reports are real bugs?

---

## 3. staticcheck and golangci-lint

### 3.1 Beyond vet

`go vet` is deliberately conservative. **Linters** go further: they find deprecated APIs, dead code, simplifications, style problems, unchecked errors, security smells and performance traps. Two tools cover almost every Go project:

| Tool | What it is |
| --- | --- |
| [**staticcheck**](https://staticcheck.dev) | One linter with ~150 carefully designed checks and very few false positives. The most respected Go linter; also built into gopls |
| [**golangci-lint**](https://golangci-lint.run) | A **runner** that executes 100+ linters (including staticcheck and vet) in one process, with one configuration file, caching, and output formats for CI. The de-facto standard in Go CI |

### 3.2 Code that passes vet but not the linters

```go
// Package lintdemo contains code that compiles and passes go vet,
// but that linters complain about.
package lintdemo

import (
	"errors"
	"io/ioutil"
	"strings"
	"sync"
	"time"
)

var pool = sync.Pool{New: func() any { return make([]byte, 0, 1024) }}

func Title(s string) string {
	return strings.Title(s) // deprecated since Go 1.18
}

func Read(path string) (string, error) {
	b, err := ioutil.ReadFile(path) // io/ioutil is deprecated: use os.ReadFile
	return string(b), err
}

func Validate(name string) error {
	if name == "" {
		return errors.New("Name is empty.") // error strings: no capital, no period
	}
	return nil
}

func Contains(xs []string, x string) bool {
	found := false
	for _, v := range xs {
		if v == x {
			found = true
			break
		}
	}
	return found
}

func Elapsed(start time.Time) float64 {
	d := time.Now().Sub(start) // time.Since(start)
	return d.Seconds()
}

func Count(s string) int {
	n := len(s)
	n = strings.Count(s, "a") // overwrites len(s) before anyone reads it
	if strings.Index(s, "b") != -1 {
		n++
	}
	return n
}

func Buffer() []byte {
	b := pool.Get().([]byte)
	b = b[:0]
	pool.Put(b) // a slice is not a pointer: allocates
	return b
}

func helper() int { return 42 } // never used
```

```bash
go vet ./lintdemo && echo "go vet: clean"
staticcheck ./lintdemo
```

```text
go vet: clean
lintdemo/lintdemo.go:7:2: io/ioutil has been deprecated since Go 1.19: As of Go 1.16, the same functionality is now provided by package [io] or package [os], and those implementations should be preferred in new code. See the specific function documentation for details.  (SA1019)
lintdemo/lintdemo.go:16:9: strings.Title has been deprecated since Go 1.18 and an alternative has been available since Go 1.0: The rule Title uses for word boundaries does not handle Unicode punctuation properly. Use golang.org/x/text/cases instead.  (SA1019)
lintdemo/lintdemo.go:26:10: error strings should not be capitalized (ST1005)
lintdemo/lintdemo.go:26:10: error strings should not end with punctuation or newlines (ST1005)
lintdemo/lintdemo.go:43:7: should use time.Since instead of time.Now().Sub (S1012)
lintdemo/lintdemo.go:48:2: this value of n is never used (SA4006)
lintdemo/lintdemo.go:50:5: should use strings.Contains(s, "b") instead (S1003)
lintdemo/lintdemo.go:59:11: argument should be pointer-like to avoid allocations (SA6002)
lintdemo/lintdemo.go:63:6: func helper is unused (U1000)
```

staticcheck exits with status 1 when it reports anything. Every check has an ID; the first letters say what kind of check it is:

| Prefix | Category | Examples above |
| --- | --- | --- |
| `SA` | **staticcheck**: real bugs and misuse | SA1019 deprecated API, SA4006 value never used, SA6002 `sync.Pool` of non-pointers |
| `S` | **simple**: code that can be simpler | S1012 `time.Since`, S1003 `strings.Contains` |
| `ST` | **stylecheck**: style conventions | ST1005 error strings (lowercase, no punctuation, because they get wrapped: `"load: name is empty"`) |
| `QF` | **quickfix**: refactorings offered in the editor (gopls) | |
| `U1000` | **unused**: unused functions, types, fields, constants | `helper` |

Explain any check from the command line:

```bash
staticcheck -explain SA6002
```

```text
Storing non-pointer values in sync.Pool allocates memory

A sync.Pool is used to avoid unnecessary allocations and reduce the
amount of work the garbage collector has to do.

When passing a value that is not a pointer to a function that accepts
an interface, the value needs to be placed on the heap, which means an
additional allocation. Slices are a common thing to put in sync.Pools,
and they're structs with 3 fields (length, capacity, and a pointer to
an array). In order to avoid the extra allocation, one should store a
pointer to the slice instead.
```

Notice what **neither** tool flagged: the hand-written `Contains` loop. That is not a bug or a style issue; it is old-fashioned code, and turning it into `slices.Contains` is the job of `go fix` (section 4).

### 3.3 Configuring staticcheck

By default staticcheck enables all checks except a few noisy style checks (such as ST1000, "missing package comment"). Configure it with a `staticcheck.conf` file in the module root or in any directory (it applies to that directory and below):

```toml
checks = ["all", "-ST1000", "-ST1003"]  # all checks except these
initialisms = ["ID", "URL", "HTTP", "JSON", "API"]
```

Silence **one** finding with a comment on the line before; a reason is **required**:

```go
//lint:ignore U1000 kept for the next release
func helper() int { return 42 }
```

`//lint:file-ignore U1000 reason` at the top of a file ignores a check for the whole file. staticcheck reports ignore directives that no longer match anything, so they do not rot.

Useful flags: `-checks "all,-ST1003"` (override the config), `-f json` or `-f sarif` (output format), `-tests=false` (skip test files), `-go 1.24` (target Go version), `-tags`.

### 3.4 golangci-lint v2

golangci-lint runs many linters at once. Its configuration format changed in **v2** (released in 2025); v1 files are not accepted, and `golangci-lint migrate` converts them. A good starting `.golangci.yml`:

```yaml
version: "2"

run:
  timeout: 5m
  tests: true

linters:
  default: standard # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - bodyclose     # HTTP response bodies must be closed
    - errorlint     # errors.Is/As instead of == and type assertions
    - gosec         # security problems
    - misspell      # common English spelling mistakes
    - revive        # style rules (successor of golint)
    - unconvert     # unnecessary type conversions
    - usestdlibvars # http.MethodGet instead of "GET", etc.
  settings:
    errcheck:
      check-type-assertions: true
    govet:
      enable:
        - shadow
    staticcheck:
      checks: ["all", "-ST1000"]
  exclusions:
    presets:
      - std-error-handling # do not require checking errors of fmt.Println, Close...
    rules:
      - path: _test\.go
        linters: [gosec, errcheck]

formatters:
  enable:
    - gofmt
    - goimports
  settings:
    goimports:
      local-prefixes:
        - example.com/tool

issues:
  max-issues-per-linter: 0 # report everything
  max-same-issues: 0
  uniq-by-line: false # show every issue, even several on one line
```

```bash
golangci-lint config verify   # validate the file against the schema
golangci-lint run ./...
```

The structure of a v2 file:

| Key | Purpose |
| --- | --- |
| `version: "2"` | Required |
| `linters.default` | Starting set: `standard` (errcheck, govet, ineffassign, staticcheck, unused), `all`, `none` or `fast` |
| `linters.enable` / `linters.disable` | Add to / remove from the starting set |
| `linters.settings.<linter>` | Per-linter options |
| `linters.exclusions` | Presets (`comments`, `std-error-handling`, `common-false-positives`, `legacy`), rules by `path`/`text`/`linters`, `generated: lax/strict/disable`, `paths` to skip |
| `formatters.enable` / `formatters.settings` | Formatters (`gofmt`, `goimports`, `gofumpt`, `gci`, `golines`) are separate from linters in v2 |
| `issues` | Limits (`max-issues-per-linter`, `max-same-issues`, `uniq-by-line`), `new-from-rev` |
| `run` | `timeout`, `tests`, `build-tags`, `go` version |
| `output` | Formats: `text`, `json`, `sarif`, `checkstyle`, `junit-xml`, `code-climate`, `html`... each with its own `path` |

Running it on `lintdemo` with the configuration above:

```bash
golangci-lint run ./lintdemo/...
```

```text
lintdemo/lintdemo.go:57:7: Error return value is not checked (errcheck)
lintdemo/lintdemo.go:20:12: G304: Potential file inclusion via variable (gosec)
lintdemo/lintdemo.go:20:12: inline: Call of ioutil.ReadFile should be inlined (govet)
lintdemo/lintdemo.go:48:2: ineffectual assignment to n (ineffassign)
lintdemo/lintdemo.go:15:1: exported: exported function Title should have comment or be unexported (revive)
lintdemo/lintdemo.go:19:1: exported: exported function Read should have comment or be unexported (revive)
lintdemo/lintdemo.go:24:1: exported: exported function Validate should have comment or be unexported (revive)
lintdemo/lintdemo.go:26:21: error-strings: error strings should not be capitalized or end with punctuation or a newline (revive)
lintdemo/lintdemo.go:31:1: exported: exported function Contains should have comment or be unexported (revive)
lintdemo/lintdemo.go:42:1: exported: exported function Elapsed should have comment or be unexported (revive)
lintdemo/lintdemo.go:47:1: exported: exported function Count should have comment or be unexported (revive)
lintdemo/lintdemo.go:56:1: exported: exported function Buffer should have comment or be unexported (revive)
lintdemo/lintdemo.go:7:2: SA1019: io/ioutil has been deprecated since Go 1.19: As of Go 1.16, the same functionality is now provided by package [io] or package [os], and those implementations should be preferred in new code. See the specific function documentation for details. (staticcheck)
lintdemo/lintdemo.go:16:9: SA1019: strings.Title has been deprecated since Go 1.18 and an alternative has been available since Go 1.0: The rule Title uses for word boundaries does not handle Unicode punctuation properly. Use golang.org/x/text/cases instead. (staticcheck)
lintdemo/lintdemo.go:26:10: ST1005: error strings should not end with punctuation or newlines (staticcheck)
lintdemo/lintdemo.go:26:10: ST1005: error strings should not be capitalized (staticcheck)
lintdemo/lintdemo.go:43:7: S1012: should use time.Since instead of time.Now().Sub (staticcheck)
lintdemo/lintdemo.go:48:2: SA4006: this value of n is never used (staticcheck)
lintdemo/lintdemo.go:50:5: S1003: should use strings.Contains(s, "b") instead (staticcheck)
lintdemo/lintdemo.go:59:11: SA6002: argument should be pointer-like to avoid allocations (staticcheck)
lintdemo/lintdemo.go:63:6: func helper is unused (unused)
21 issues:
* errcheck: 1
* gosec: 1
* govet: 1
* ineffassign: 1
* revive: 8
* staticcheck: 8
* unused: 1
```

(The real output also prints each source line with a `^` under the column; it is left out here.) Compared with staticcheck alone, golangci-lint added:

- **errcheck**: `pool.Get().([]byte)` is an unchecked type assertion (enabled by `check-type-assertions`); it panics if the pool ever holds another type.
- **gosec** G304: reading a file whose path comes from a variable. A real issue if `path` comes from users (path traversal); otherwise a false positive you exclude with a reason.
- **govet**'s `inline` analyzer: `ioutil.ReadFile` carries a `//go:fix inline` directive (section 4.5), so callers can be rewritten to `os.ReadFile` automatically.
- **revive**: exported functions without doc comments. Noisy in this demo; real projects either write the comments or disable the rule.

### 3.5 Duplicates, `uniq-by-line` and limits

By default golangci-lint shows **at most one issue per line** (`uniq-by-line: true`), at most 50 issues per linter and 3 identical ones. That keeps output short, but it can **hide** real findings: in the `vetdemo` package from section 2, the default output dropped the `copylocks` and `lostcancel` reports because `revive` and `gosec` had already reported something on those lines. The configuration above turns those limits off, which is what you want in CI.

### 3.6 Fixing automatically, formatting, and only new issues

```bash
golangci-lint run --fix ./...      # apply fixes that linters offer
golangci-lint fmt ./...            # run the configured formatters (gofmt, goimports...)
golangci-lint fmt --diff ./...     # show what fmt would change; non-zero exit if anything
```

On `lintdemo`, `--fix` made these changes, all safe:

```text
7c7
< 	"io/ioutil"
---
> 	"os"
20c20
< 	b, err := ioutil.ReadFile(path) // io/ioutil is deprecated: use os.ReadFile
---
> 	b, err := os.ReadFile(path) // io/ioutil is deprecated: use os.ReadFile
43c43
< 	d := time.Now().Sub(start) // time.Since(start)
---
> 	d := time.Since(start) // time.Since(start)
50c50
< 	if strings.Index(s, "b") != -1 {
---
> 	if strings.Contains(s, "b") {
```

Adopting a linter on an old code base produces thousands of findings. Instead of fixing them all at once, report **only issues in new code**:

```bash
golangci-lint run --new-from-rev=origin/main ./...
```

or set `issues.new-from-rev` (or `new-from-merge-base`) in the config. New code stays clean; old code is fixed over time.

### 3.7 Silencing findings

```go
func helper() int { return 42 } //nolint:unused // kept for the next release
```

- Always name the linter (`//nolint:unused`, not a bare `//nolint`), and always give a reason after `//`.
- Enable the **`nolintlint`** linter to report `//nolint` comments that are unused, lack a reason or a linter name.
- A `//nolint` on its own line before a declaration applies to the whole declaration (function, type...).
- Prefer **exclusion rules** in the config for whole categories (`path: _test\.go`, `text: "G304"`), with a comment explaining why.

### 3.8 Which linters to enable

`default: standard` is a good, low-noise start. Linters that many teams add:

| Linter | Catches |
| --- | --- |
| `bodyclose` | HTTP response bodies that are never closed (connection leaks) |
| `errorlint` | `err == ErrX` and `err.(*T)` where `errors.Is`/`errors.As` is needed for wrapped errors |
| `gosec` | Security smells: weak crypto, SQL built with `Sprintf`, file permissions, unchecked paths |
| `revive` | Configurable style rules (successor of the old `golint`) |
| `misspell` | Typos in comments and strings |
| `unconvert` | Unnecessary conversions |
| `usestdlibvars` | `"GET"` → `http.MethodGet`, `200` → `http.StatusOK` |
| `nolintlint` | Sloppy `//nolint` comments |
| `copyloopvar` | `x := x` copies in loops, unnecessary since Go 1.22 |
| `contextcheck`, `noctx` | Functions that drop the caller's `context`, HTTP requests without context |
| `sqlclosecheck`, `rowserrcheck` | `sql.Rows` not closed, `rows.Err()` not checked |
| `exhaustive` | `switch` on an enum-like type that misses cases |
| `gocritic` | A large set of diagnostics, style and performance checks |
| `modernize` | The `go fix` modernizers (section 4) reported as lint issues |

Enable a linter only when the team agrees to fix what it reports. A linter whose output everybody ignores is worse than no linter.

### 3.9 Running linters in CI and editors

- **CI**: run `golangci-lint run ./...` with a **pinned version** (the official GitHub Action `golangci/golangci-lint-action` takes a `version:`). Different versions report different issues, so developers and CI must use the same one.
- **Editor**: gopls already runs vet and (optionally) staticcheck checks as you type (`"staticcheck": true` in gopls settings, section 5). golangci-lint has editor integrations and can also be run on save.
- **Pre-commit**: run `golangci-lint run --new-from-rev=HEAD --fix` in a git hook to catch issues before they are pushed.

### 3.10 Edge cases

| Situation | What to know |
| --- | --- |
| golangci-lint built with an older Go than your code | It cannot load packages that use newer language features. Use a release built with your Go version (or newer) |
| "context loading failed" / type errors | The code must compile: golangci-lint needs type information. Run `go build ./...` first |
| Build tags | Set `run.build-tags` or `--build-tags`, or code behind tags is not linted |
| Generated files | Excluded by default (`exclusions.generated: lax` looks for "generated"/"DO NOT EDIT" headers) |
| Slow runs on big repos | Results are cached (`golangci-lint cache status`); `--fast-only` runs only fast linters |
| Conflicting formatters | Enabling both `gofumpt` and `gci` with different settings can make them fight; pick one import grouping tool |

### 3.11 Practice

1. Run `staticcheck ./...` on one of your projects. Pick three findings and read their explanation with `-explain`.
2. Write a `.golangci.yml` v2 for a team project that enables `standard` plus three linters of your choice, and excludes `gosec` from tests. Validate it with `golangci-lint config verify`.
3. Introduce a bug that only `errcheck` finds (an unchecked `f.Close()` on a file you wrote to). Why is that one actually dangerous?
4. Use `--new-from-rev` on a branch so that only issues in your changes are reported.

---

## 4. go fix and modernizers

### 4.1 What `go fix` is now

Go evolves: `any` replaced `interface{}` (Go 1.18), `min` and `max` became built-ins (1.21), loops can range over integers (1.22), `slices` and `maps` arrived (1.21), `strings.Cut` (1.18), `sync.WaitGroup.Go` (1.25), `errors.AsType` and `new(expr)` (1.26)... Code written before those features still works (the compatibility promise), but it is longer and harder to read than it needs to be.

Since **Go 1.26**, `go fix` is the home of **modernizers**: analyzers that find old idioms and rewrite them to the modern equivalent, **without changing behaviour**. It is built on the same analysis framework as `go vet`, so the same analyzers also appear as hints in gopls and as the `modernize` linter in golangci-lint. (The old `go fix` fixers, for pre-Go 1 API changes, were removed.) Go 1.27 added the `atomictypes`, `embedlit`, `slicesbackward` and `unsafefuncs` modernizers, removed `fmtappendf`, and renamed `waitgroup` to `waitgroupgo`.

```bash
go fix -diff ./...   # show what would change; exit status 1 if anything would
go fix ./...         # apply the fixes
go fix -rangeint -minmax ./...   # only these modernizers
go fix -any=false ./...          # all except this one
go tool fix help                 # list the fixers
go tool fix help minmax          # documentation of one fixer
```

### 4.2 Old-fashioned code

```go
// Package oldstyle is written the way Go code looked years ago.
package oldstyle

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type Event struct {
	Name  string
	Owner *string // optional
	Tags  map[string]string
}

func Describe(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return "?"
}

func Clamp(x, lo, hi int) int {
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	return x
}

func Biggest(a, b int) int {
	var m int
	if a > b {
		m = a
	} else {
		m = b
	}
	return m
}

func HasAdmin(roles []string) bool {
	for _, r := range roles {
		if r == "admin" {
			return true
		}
	}
	return false
}

func CopyTags(e Event) map[string]string {
	out := make(map[string]string)
	for k, v := range e.Tags {
		out[k] = v
	}
	return out
}

func Squares(n int) []int {
	var out []int
	for i := 0; i < n; i++ {
		out = append(out, i*i)
	}
	return out
}

func KeyValue(s string) (string, string) {
	i := strings.Index(s, "=")
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i+1:]
}

func StripV(s string) string {
	if strings.HasPrefix(s, "v") {
		return strings.TrimPrefix(s, "v")
	}
	return s
}

func SortNames(names []string) {
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
}

func CountWords(text string) int {
	n := 0
	for _, w := range strings.Fields(text) {
		if w != "" {
			n++
		}
	}
	return n
}

func Run(jobs []func()) {
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			job()
		}()
	}
	wg.Wait()
}

var hits int64

func Hit() { atomic.AddInt64(&hits, 1) }

type NotFound struct{ Key string }

func (e *NotFound) Error() string { return e.Key + " not found" }

func Missing(err error) (string, bool) {
	var nf *NotFound
	if errors.As(err, &nf) {
		return nf.Key, true
	}
	return "", false
}

func Ptr(s string) *string { return &s }

func NewEvent(name, owner string) Event {
	return Event{Name: name, Owner: Ptr(owner)}
}

func Last(xs []string) []string {
	var out []string
	for i := len(xs) - 1; i >= 0; i-- {
		out = append(out, xs[i])
	}
	return out
}
```

All of this compiles and is correct. `go fix -diff` shows how it looks in modern Go (paths shortened):

```diff
--- oldstyle/oldstyle.go (old)
+++ oldstyle/oldstyle.go (new)
@@ -3,7 +3,8 @@
 
 import (
 	"errors"
-	"sort"
+	"maps"
+	"slices"
 	"strings"
 	"sync"
 	"sync/atomic"
@@ -15,7 +16,7 @@
 	Tags  map[string]string
 }
 
-func Describe(v interface{}) string {
+func Describe(v any) string {
 	if s, ok := v.(string); ok {
 		return s
 	}
@@ -34,61 +35,50 @@
 
 func Biggest(a, b int) int {
 	var m int
-	if a > b {
-		m = a
-	} else {
-		m = b
-	}
+	m = max(a, b)
 	return m
 }
 
 func HasAdmin(roles []string) bool {
-	for _, r := range roles {
-		if r == "admin" {
-			return true
-		}
-	}
-	return false
+	return slices.Contains(roles, "admin")
 }
 
 func CopyTags(e Event) map[string]string {
 	out := make(map[string]string)
-	for k, v := range e.Tags {
-		out[k] = v
-	}
+	maps.Copy(out, e.Tags)
 	return out
 }
 
 func Squares(n int) []int {
 	var out []int
-	for i := 0; i < n; i++ {
+	for i := range n {
 		out = append(out, i*i)
 	}
 	return out
 }
 
 func KeyValue(s string) (string, string) {
-	i := strings.Index(s, "=")
-	if i < 0 {
+	before, after, ok := strings.Cut(s, "=")
+	if !ok {
 		return s, ""
 	}
-	return s[:i], s[i+1:]
+	return before, after
 }
 
 func StripV(s string) string {
-	if strings.HasPrefix(s, "v") {
-		return strings.TrimPrefix(s, "v")
+	if after, ok := strings.CutPrefix(s, "v"); ok {
+		return after
 	}
 	return s
 }
 
 func SortNames(names []string) {
-	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
+	slices.Sort(names)
 }
 
 func CountWords(text string) int {
 	n := 0
-	for _, w := range strings.Fields(text) {
+	for w := range strings.FieldsSeq(text) {
 		if w != "" {
 			n++
 		}
@@ -99,41 +56,39 @@
 func Run(jobs []func()) {
 	var wg sync.WaitGroup
 	for _, job := range jobs {
-		wg.Add(1)
-		go func() {
-			defer wg.Done()
+		wg.Go(func() {
 			job()
-		}()
+		})
 	}
 	wg.Wait()
 }
 
-var hits int64
+var hits atomic.Int64
 
-func Hit() { atomic.AddInt64(&hits, 1) }
+func Hit() { hits.Add(1) }
 
 type NotFound struct{ Key string }
 
 func (e *NotFound) Error() string { return e.Key + " not found" }
 
 func Missing(err error) (string, bool) {
-	var nf *NotFound
-	if errors.As(err, &nf) {
+	if nf, ok := errors.AsType[*NotFound](err); ok {
 		return nf.Key, true
 	}
 	return "", false
 }
 
-func Ptr(s string) *string { return &s }
+//go:fix inline
+func Ptr(s string) *string { return new(s) }
 
 func NewEvent(name, owner string) Event {
-	return Event{Name: name, Owner: Ptr(owner)}
+	return Event{Name: name, Owner: new(owner)}
 }
 
 func Last(xs []string) []string {
 	var out []string
-	for i := len(xs) - 1; i >= 0; i-- {
-		out = append(out, xs[i])
+	for _, x := range slices.Backward(xs) {
+		out = append(out, x)
 	}
 	return out
 }
```

Every change, one by one:

| Function | Modernizer | Before → after |
| --- | --- | --- |
| `Describe` | `any` | `interface{}` → `any` |
| `Biggest` | `minmax` | `if/else` assignment → `max(a, b)` |
| `HasAdmin` | `slicescontains` | Search loop → `slices.Contains` |
| `CopyTags` | `mapsloop` | Copy loop → `maps.Copy` |
| `Squares` | `rangeint` | `for i := 0; i < n; i++` → `for i := range n` |
| `KeyValue` | `stringscut` | `strings.Index` + slicing → `strings.Cut` |
| `StripV` | `stringscutprefix` | `HasPrefix` + `TrimPrefix` → `CutPrefix` |
| `SortNames` | `slicessort` | `sort.Slice` with `<` → `slices.Sort` (the unused `sort` import is removed) |
| `CountWords` | `stringsseq` | Range over `strings.Fields` → `strings.FieldsSeq` (no slice allocated) |
| `Run` | `waitgroupgo` | `wg.Add(1)` + `go` + `defer wg.Done()` → `wg.Go` |
| `hits`, `Hit` | `atomictypes` (Go 1.27) | `int64` + `atomic.AddInt64` → `atomic.Int64` (only because `hits` is used **only** atomically) |
| `Missing` | `errorsastype` | `errors.As` with a variable → `errors.AsType[*NotFound]` |
| `Ptr`, `NewEvent` | `newexpr` | `return &s` helper → `new(s)` (Go 1.26), and the helper gets `//go:fix inline` so its callers are rewritten too |
| `Last` | `slicesbackward` (Go 1.27) | Backward index loop → `slices.Backward` |

Notice what it did **not** change: `Clamp` (two separate `if`s are not the pattern `minmax` recognises) and the `Run` closure body (`wg.Go(func() { job() })` could be `wg.Go(job)`, but that is a different simplification). Modernizers are conservative: when in doubt, they leave code alone.

After `go fix ./...`, the code builds and passes `go vet`, and running `go fix -diff` again prints nothing: the result is stable.

### 4.3 Fixes follow your `go` version

A modernizer only uses features available at the **`go` version of the file** (from `go.mod`, or a `//go:build go1.N` line). The same file in a module that says `go 1.21` gets fewer changes:

| Modernizer | Needs | Applied with `go 1.21`? |
| --- | --- | --- |
| `any`, `minmax`, `slicescontains`, `stringscut`, `stringscutprefix`, `slicessort`, `atomictypes` | ≤ 1.21 | yes |
| `rangeint` | 1.22 | no |
| `slicesbackward` (iterators) | 1.23 | no |
| `stringsseq` | 1.24 | no |
| `waitgroupgo` | 1.25 | no |
| `errorsastype`, `newexpr` | 1.26 | no |

(`mapsloop` was also skipped at `go 1.21` in this example.) So: **raise the `go` line first** (when your users' Go versions allow it), then run `go fix`.

### 4.4 The modernizers in Go 1.27

| Fixer | Rewrites |
| --- | --- |
| `any` | `interface{}` → `any` |
| `atomictypes` | Plain variables used with `sync/atomic` functions → `atomic.Int64` etc. |
| `buildtag`, `plusbuild` | Fix `//go:build` lines; remove obsolete `// +build` lines |
| `embedlit` | `T{U: U{x: 1}}` → `T{x: 1}`: Go 1.27 lets composite literals set promoted fields of embedded structs directly |
| `errorsastype` | `errors.As(err, &v)` → `errors.AsType[T](err)` |
| `forvar` | Remove `x := x` inside `range` loops (unneeded since Go 1.22) |
| `hostport` | `fmt.Sprintf("%s:%d")` addresses → `net.JoinHostPort` |
| `inline` | Calls to functions marked `//go:fix inline` (4.5) |
| `mapsloop` | Loops copying maps → `maps.Copy`, `maps.Collect`... |
| `minmax` | `if/else` → `min`/`max` (not for floats: NaN behaviour differs) |
| `newexpr` | Pointer helper functions → `new(expr)` |
| `omitzero` | Suggests `omitzero` instead of `omitempty` for struct-typed JSON fields where `omitempty` has no effect |
| `rangeint` | Three-clause loops → `for i := range n` |
| `reflecttypefor` | `reflect.TypeOf(uint32(0))` → `reflect.TypeFor[uint32]()`, and `reflect.TypeOf((*io.Reader)(nil)).Elem()` → `reflect.TypeFor[io.Reader]()` |
| `slicesbackward` | Backward loops → `slices.Backward` |
| `slicescontains` | Search loops → `slices.Contains`/`ContainsFunc` |
| `slicessort` | `sort.Slice` with simple `<` → `slices.Sort` |
| `stditerators` | `Len()`/`At(i)` loops → iterator methods where the API has them |
| `stringsbuilder` | `+=` string building in loops → `strings.Builder` |
| `stringscut`, `stringscutprefix` | `Index`/`HasPrefix` patterns → `Cut`, `CutPrefix`, `CutSuffix` |
| `stringsseq` | Ranging over `Split`/`Fields` → `SplitSeq`/`FieldsSeq` |
| `testingcontext` | `context.WithCancel` in tests → `t.Context()` |
| `unsafefuncs` | `unsafe.Pointer(uintptr(p) + off)` → `unsafe.Add` and friends |
| `waitgroupgo` | `Add(1)`/`go`/`Done` → `wg.Go` |

### 4.5 `//go:fix inline`: automatic API migrations

You maintain a package and want to rename a function or constant without breaking users. Keep the old name as a thin wrapper and mark it with **`//go:fix inline`**:

```go
// Package mathx has small numeric helpers.
package mathx

// Clamp limits x to the range [lo, hi].
func Clamp(x, lo, hi int) int { return min(max(x, lo), hi) }

// Limit is the old name of Clamp.
//
// Deprecated: use Clamp.
//
//go:fix inline
func Limit(x, lo, hi int) int { return Clamp(x, lo, hi) }

// MaxRetries is the old name of DefaultRetries.
//
//go:fix inline
const MaxRetries = DefaultRetries

// DefaultRetries is how often a request is retried.
const DefaultRetries = 3
```

A user of the package:

```go
// Package app uses mathx.
package app

import "example.com/tool/mathx"

func Volume(v int) int { return mathx.Limit(v, 0, 11) }

func Attempts() int { return mathx.MaxRetries + 1 }
```

When the **user** runs `go fix` (or sees the gopls hint and accepts it), every call is replaced by the wrapper's body:

```bash
go fix -diff ./app
```

```diff
--- app/app.go (old)
+++ app/app.go (new)
@@ -3,6 +3,6 @@
 
 import "example.com/tool/mathx"
 
-func Volume(v int) int { return mathx.Limit(v, 0, 11) }
+func Volume(v int) int { return mathx.Clamp(v, 0, 11) }
 
-func Attempts() int { return mathx.MaxRetries + 1 }
+func Attempts() int { return mathx.DefaultRetries + 1 }
```

Rules:

- The directive works on **functions** whose body is a single call or expression (the inliner handles parameters, side effects and evaluation order correctly, adding temporary variables when needed) and on **constants** defined as another constant.
- The inliner is a **source-level** inliner: it keeps comments and formatting and adds or removes imports.
- Combine it with a `// Deprecated:` comment so that staticcheck (SA1019) and gopls also warn users.
- The standard library uses it: `ioutil.ReadFile` has `//go:fix inline`, which is why golangci-lint's `govet` reported `inline: Call of ioutil.ReadFile should be inlined` in section 3.
- This is different from compiler inlining (performance topic, section 7). It changes **source code**, once.

### 4.6 Using go fix safely

1. Start from a clean git working tree, so `git diff` shows exactly what changed.
2. Run `go fix -diff ./...` and read it, or `go fix ./...` and review the diff.
3. Build, vet and test. Fixes are designed not to change behaviour; report a bug if one does.
4. Commit fixes **separately** from other changes, so reviewers can skim them.
5. Fix one modernizer at a time (`go fix -rangeint ./...`) if the full diff is too big to review.
6. `go fix -diff` exits with status 1 when there are fixes, so CI can enforce "no old idioms" (or use golangci-lint's `modernize` linter).

### 4.7 Edge cases

| Situation | What to know |
| --- | --- |
| Generated files | Not fixed: fix the generator instead |
| Code behind build tags | Only files in the current build are fixed; run with `-tags` and other `GOOS`/`GOARCH` values |
| Vendored or module-cache code | Never modified; `go fix` only changes packages in your main module |
| Floating-point `min`/`max` | Not rewritten: built-in `min`/`max` handle NaN and -0 differently from comparisons |
| `atomictypes` | Only applied when **every** access to the variable is atomic |
| Custom fixers | `go fix -fixtool=prog` runs your own analysis tool with fixes, like `go vet -vettool` |
| Before Go 1.26 | The modernizers existed as `golang.org/x/tools/gopls/internal/analysis/modernize/cmd/modernize` and in gopls; `go fix` in Go 1.25 and older only had the historical fixers |

### 4.8 Practice

1. Run `go fix -diff ./...` on one of your older projects. Which modernizer produces the most changes?
2. Change `go.mod` from `go 1.27` to `go 1.22` and run `go fix -diff` again. Which fixes disappear and why?
3. Rename a function in a library of yours using `//go:fix inline` on the old name, and migrate a caller with `go fix`.
4. Write a loop that sums a slice backwards and see whether `slicesbackward` rewrites it. What about a loop that also uses the index?

---

## 5. gopls power features

`gopls` (pronounced "go please") is the official Go **language server**. Your editor (VS Code with the Go extension, GoLand uses its own engine, Neovim, Emacs, Helix, Zed, Sublime) talks to it over the Language Server Protocol (LSP) and gets completion, navigation, diagnostics, refactoring and formatting from it. Because every editor uses the same server, everything in this section works the same everywhere; only the key bindings differ.

gopls also has a **command-line interface** (`gopls <command>`), which is what this section uses so that you can see exact output. In daily life you will trigger the same features from your editor.

### 5.1 Install and check

```bash
go install golang.org/x/tools/gopls@latest
gopls version
```

```text
golang.org/x/tools/gopls v0.25.0
```

- The VS Code Go extension installs and updates gopls for you. Other editors need it on `PATH`.
- gopls supports the **two most recent Go releases** for building it, but it can analyse code for older Go versions. If your editor says "gopls was built with an old Go", reinstall it with a newer toolchain.
- gopls works per **module** (or per `go.work` workspace). Open the folder that contains `go.mod` (or `go.work`), not a parent folder full of unrelated modules, or many features silently stop working.
- Diagnostics come from the **same analyzers** as `go vet` plus extra ones (section 5.6). If gopls shows an error that `go build` does not, check that your editor uses the same `GOFLAGS`, build tags and Go version as your terminal.

### 5.2 The demo file

All examples use this file. Line numbers matter because the CLI takes `file:line:column` positions.

```go
// Package shapes is used to try gopls features.
package shapes

import "math"

// Shape is anything with an area.
type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

// Total adds up the areas.
func Total(shapes []Shape) float64 {
	t := 0.0
	for i := 0; i < len(shapes); i++ {
		t += shapes[i].Area()
	}
	return t
}

func Report(shapes []Shape) string {
	total := Total(shapes)
	if total > 100 {
		return "big"
	}
	return "small"
}
```

### 5.3 Navigation

| Feature | Editor (VS Code default) | CLI | What it answers |
| --- | --- | --- | --- |
| Go to definition | F12 / Ctrl+click | `gopls definition f.go:L:C` | Where is this declared? |
| Find references | Shift+F12 | `gopls references f.go:L:C` | Who uses this? |
| Go to implementation | Ctrl+F12 | `gopls implementation f.go:L:C` | Which types implement this interface (or which interfaces does this type implement)? |
| Call hierarchy | Shift+Alt+H | `gopls call_hierarchy f.go:L:C` | Who calls this function and what does it call? |
| Type definition | (menu) | not in CLI | Jump to the type of a variable |
| Document symbols | Ctrl+Shift+O | `gopls symbols f.go` | Outline of a file |
| Workspace symbols | Ctrl+T | `gopls workspace_symbol q` | Fuzzy-find any symbol |
| Highlight | (automatic) | `gopls highlight f.go:L:C` | Every use of this identifier in the function |
| Signature help | (while typing a call) | `gopls signature f.go:L:C` | Parameters of the call you are typing |
| Hover | mouse over | not used here | Type, doc comment, size and offsets of fields |

**Definition** of `Total` from its call on line 29:

```bash
gopls definition shapes/shapes.go:29:11
```

```text
/tmp/tool/shapes/shapes.go:20:6-11: defined here as func Total(shapes []Shape) float64
Total adds up the areas.
```

**Implementations** of the `Shape` interface (line 7, column 6 is the `S` of `Shape`). In Go, types implement interfaces implicitly, so "who implements this?" cannot be answered by text search; gopls answers it from type information:

```bash
gopls implementation shapes/shapes.go:7:6
```

```text
/tmp/tool/shapes/shapes.go:11:6-12
/tmp/tool/shapes/shapes.go:15:6-12
```

Those are `Circle` and `Square`. It works in both directions: on a concrete type it lists the interfaces the type satisfies, and on an interface **method** it lists the concrete methods.

**Call hierarchy** of `Total`:

```bash
gopls call_hierarchy shapes/shapes.go:20:6
```

```text
caller[0]: ranges 29:11-16 in /tmp/tool/shapes/shapes.go from/to function Report in /tmp/tool/shapes/shapes.go:28:6-12
identifier: function Total in /tmp/tool/shapes/shapes.go:20:6-11
callee[0]: ranges 23:18-22 in /tmp/tool/shapes/shapes.go from/to function Area in /tmp/tool/shapes/shapes.go:8:2-6
```

Note the callee is the **interface method** `Shape.Area`, because the call is dynamic. Use "implementation" on it to see the concrete targets.

**Symbols** in a file:

```bash
gopls symbols shapes/shapes.go
```

```text
Shape Interface 7:6-7:11
	Area Method 8:2-8:6
Circle Struct 11:6-11:12
	R Field 11:21-11:22
(Circle).Area Method 13:17-13:21
Square Struct 15:6-15:12
	Side Field 15:21-15:25
(Square).Area Method 17:17-17:21
Total Function 20:6-20:11
Report Function 28:6-28:12
```

**Workspace symbols** are fuzzy and include the standard library and dependencies. `gopls workspace_symbol Area` starts with the three `Area` methods and then lists dozens of fuzzy matches such as `CompareAndSwap` from `sync/atomic`:

```text
/tmp/tool/shapes/shapes.go:8:2-6 Shape.Area Method
/tmp/tool/shapes/shapes.go:13:17-21 Circle.Area Method
/tmp/tool/shapes/shapes.go:17:17-21 Square.Area Method
...
```

**Highlight** of `t` (line 21) shows the declaration and every use:

```bash
gopls highlight shapes/shapes.go:21:2
```

```text
/tmp/tool/shapes/shapes.go:21:2-3
/tmp/tool/shapes/shapes.go:23:3-4
/tmp/tool/shapes/shapes.go:25:9-10
```

> **Note:** in gopls v0.25.0 the **CLI** `gopls references` failed on this module with `package not found` while the editor feature worked. If a CLI command misbehaves, try the same feature from the editor before assuming your code is wrong. The CLI is mostly a debugging aid; the editor integration is the main product.

### 5.4 Safe rename

Rename (F2 in VS Code) is **type-aware**: it changes exactly the identifier you picked, in every package of the workspace, and nothing else with the same spelling. It also updates the doc comment that starts with the name. `-d` shows the diff instead of writing files:

```bash
gopls rename -d shapes/shapes.go:20:6 Sum
```

```diff
--- /tmp/tool/shapes/shapes.go.orig
+++ /tmp/tool/shapes/shapes.go
@@ -16,8 +16,8 @@
 
 func (s Square) Area() float64 { return s.Side * s.Side }
 
-// Total adds up the areas.
+// Sum adds up the areas.
-func Total(shapes []Shape) float64 {
+func Sum(shapes []Shape) float64 {
 	t := 0.0
 	for i := 0; i < len(shapes); i++ {
 		t += shapes[i].Area()
@@ -26,7 +26,7 @@
 }
 
 func Report(shapes []Shape) string {
-	total := Total(shapes)
+	total := Sum(shapes)
 	if total > 100 {
 		return "big"
 	}
```

Rename rules and edge cases:

| Situation | What gopls does |
| --- | --- |
| New name already used in the same scope | Refuses with a conflict error, nothing changes |
| Renaming an interface method | Also renames the methods of every type that implements it (and asks, in some editors) |
| Renaming a concrete method that satisfies an interface | Refuses or renames the interface too, so the type keeps satisfying it |
| Exported name used by other modules | Only your workspace is changed; other modules will break. Use `//go:fix inline` (section 4.5) for a gentle migration |
| Renaming a package (on the `package` clause) | Renames the directory and updates imports |
| Name in a string, comment (other than the doc comment) or a `reflect` lookup | **Not** changed: search for those by hand |
| Code excluded by build tags | Not seen, so not changed. Rename on each `GOOS`/tag set, or check with `grep` |
| Struct field with JSON tags | Field renamed, tag unchanged, so the JSON stays the same |

### 5.5 Code actions and refactoring

A **code action** is anything in the light-bulb menu (Ctrl+. in VS Code). Which ones appear depends on the selection. Listing the actions for the loop body of `Total` (lines 22 to 24):

```bash
gopls codeaction shapes/shapes.go:22:2-24:3
```

```text
command	"Add test for Total" [source.addTest]
command	"Browse amd64 assembly for Total" [source.assembly]
command	"Browse documentation for func Total" [source.doc]
command	"Browse free symbols" [source.freesymbols]
command	"Split package \"shapes\"" [source.splitPackage]
command	"Show compiler optimization details for \"shapes\"" [source.toggleCompilerOptDetails]
command	"Extract function" [refactor.extract.function]
command	"Browse gopls feature documentation" [gopls.doc.features]
```

Running **Extract function** on that selection:

```bash
gopls codeaction -exec -kind=refactor.extract.function -diff shapes/shapes.go:22:2-24:3
```

```diff
--- /tmp/tool/shapes/shapes.go.orig
+++ /tmp/tool/shapes/shapes.go
@@ -17,13 +17,18 @@
 func (s Square) Area() float64 { return s.Side * s.Side }
 
 // Total adds up the areas.
-func Total(shapes []Shape) float64 {
-	t := 0.0
-	for i := 0; i < len(shapes); i++ {
-		t += shapes[i].Area()
-	}
-	return t
-}
+func Total(shapes []Shape) float64 {
+	t := 0.0
+	t = newFunction(shapes, t)
+	return t
+}
+
+func newFunction(shapes []Shape, t float64) float64 {
+	for i := 0; i < len(shapes); i++ {
+		t += shapes[i].Area()
+	}
+	return t
+}
 
 func Report(shapes []Shape) string {
 	total := Total(shapes)
```

gopls worked out that the block reads `shapes` and `t` and writes `t`, so it passed both in and returned the new `t`. Rename `newFunction` right after (the editor puts the cursor on it).

The most useful actions, by kind:

| Kind | Action | When it appears |
| --- | --- | --- |
| `refactor.extract.function` / `.method` | Extract a selection into a function or method | Select statements |
| `refactor.extract.variable` / `.constant` | Extract an expression into a local variable or constant (also "all occurrences") | Select an expression |
| `refactor.extract.toNewFile` | Move selected top-level declarations to a new file | Select declarations |
| `refactor.inline.call` | Inline a function call (the same inliner as `//go:fix inline`) | Cursor on a call |
| `refactor.inline.variable` | Replace a variable with its value | Cursor on a use |
| `refactor.rewrite.*` | Fill struct literal, fill switch cases, implement interface, invert if, split/join lines, remove unused parameter, move parameter, add struct tags, convert string literal raw/interpreted, eliminate dot import | Cursor in the relevant syntax |
| `quickfix` | Fixes for diagnostics: add missing import, create undeclared function, implement missing methods (`stubMethods`), fill return values, remove unused variable | On a diagnostic |
| `source.organizeImports` | Same as goimports | Whole file, usually on save |
| `source.addTest` | Generate a table-driven test skeleton for the function | Cursor on a function |
| `source.doc`, `source.freesymbols`, `source.assembly` | Open a browser page: package docs, which outside names a selection uses, generated assembly | Anywhere |
| `source.toggleCompilerOptDetails` | Show compiler decisions (escapes to heap, inlining, bounds checks) as diagnostics | Anywhere in a package |
| `source.splitPackage` | Interactive tool for splitting a package into smaller ones | Anywhere |

"Remove unused parameter" and "move parameter" update **every call site** in the workspace, which is the safe way to change a function signature.

**Implementing an interface** is the action you will use most: write `var _ Shape = (*Triangle)(nil)` and the quick fix on the error "missing method Area" generates stubs for every missing method.

**Compiler optimization details** connect gopls to the performance topic: toggle it, and every allocation that escapes to the heap, every inlining decision and every bounds check appears as an annotation, without running `go build -gcflags=-m` by hand (see [07.performance, section 6](../07.performance/README.md#6-reducing-allocations) and [section 7](../07.performance/README.md#7-inlining-and-bounds-checks)).

### 5.6 Diagnostics, analyzers and hints

gopls runs `go vet`-style analyzers as you type, plus extra ones. The **modernize** analyzers from `go fix` (section 4) show up as **hints**, which most editors draw as a faint underline:

```bash
gopls check -severity=hint shapes/shapes.go
```

```text
/tmp/tool/shapes/shapes.go:22:6-34: for loop can be modernized using range over int
```

The quick fix applies the same change `go fix` would make (`for i := range len(shapes)`).

Analyzers that are **off by default** and worth knowing: `shadow` (variable shadowing, section 2), `fieldalignment` (struct padding; noisy), `appendclipped`, `slicesdelete`, and most staticcheck checks. Turn them on per project in the settings (section 5.8).

**Staticcheck inside gopls:** set `"staticcheck": true` and the staticcheck analyzers run in the editor too. Useful, but it costs CPU on large workspaces; many teams keep it off in the editor and run staticcheck in CI and `make lint` instead.

### 5.7 Inlay hints and code lenses

**Inlay hints** are grey annotations the editor draws inside the code. All are off by default; each has a name:

| Hint | Shows |
| --- | --- |
| `assignVariableTypes` | Inferred type after `x := ...` |
| `compositeLiteralFields` | Field names in `Point{1, 2}` |
| `compositeLiteralTypes` | Element types in nested literals |
| `constantValues` | Values of `iota` constants |
| `functionTypeParameters` | Inferred type arguments of generic calls |
| `ignoredError` | Marks calls whose error result is discarded |
| `parameterNames` | Parameter names at call sites: `copy(dst: a, src: b)` |
| `rangeVariableTypes` | Types of range variables |

**Code lenses** are clickable links above code:

| Lens | Where | Does |
| --- | --- | --- |
| `test` | above `TestXxx` / `BenchmarkXxx` | run test / run benchmark / debug test |
| `generate` | above `//go:generate` | run `go generate` |
| `tidy`, `upgrade_dependency`, `vendor` | in `go.mod` | `go mod tidy`, check for upgrades, `go mod vendor` |
| `run_govulncheck`, `vulncheck` | in `go.mod` | run govulncheck and show findings on `require` lines |
| `regenerate_cgo` | cgo files | refresh cgo type information |

### 5.8 Settings

Settings go in your editor configuration under the `gopls` key. For VS Code (`.vscode/settings.json`, which you can commit so the whole team shares it):

```json
{
  "go.useLanguageServer": true,
  "gopls": {
    "gofumpt": false,
    "local": "example.com/tool",
    "staticcheck": false,
    "analyses": {
      "shadow": true,
      "unusedparams": true
    },
    "hints": {
      "parameterNames": true,
      "assignVariableTypes": true,
      "compositeLiteralFields": true
    },
    "codelenses": {
      "test": true,
      "tidy": true,
      "vulncheck": true
    },
    "directoryFilters": ["-**/node_modules", "-testdata/big"],
    "buildFlags": ["-tags=integration"],
    "vulncheck": "Imports",
    "semanticTokens": true
  }
}
```

| Setting | Purpose |
| --- | --- |
| `gofumpt` | Format with the stricter `gofumpt` style instead of `gofmt` |
| `local` | Import prefix that goimports puts in its own group (match your golangci-lint `local-prefixes`) |
| `staticcheck` | Run staticcheck analyzers in the editor |
| `analyses` | Turn individual analyzers on or off by name |
| `hints`, `codelenses` | As in 5.7 |
| `directoryFilters` | Exclude folders from the workspace (`-` prefix); speeds up huge repos |
| `buildFlags` | Build tags and flags, so code behind tags is analysed |
| `env` | Extra environment, such as `{"GOFLAGS": "-mod=mod"}` or `GOOS` |
| `vulncheck` | `"Imports"` checks your imports against the vulnerability DB continuously (section 7) |

Neovim, Helix and others take the same keys in their LSP config (for example `settings = { gopls = { ... } }` in `nvim-lspconfig`).

### 5.9 Other useful features

- **Completion** includes *postfix snippets*: type `items.range` and pick the completion to get a full `for ... range` loop; `err.iferr` produces `if err != nil { return ... }` with the right zero values. Other postfix snippets include `append`, `copy`, `len`, `keys`, `sort`, `reverse`, `print`, `var` and `ifnotnil`.
- **Unimported completion**: typing `strings.Cu` suggests `strings.Cut` and adds the import.
- **Go to `go.mod` / `go.work`** features: hover on a module path shows its version; diagnostics warn about missing `require` lines and outdated `go` lines.
- **Templates and `go.work`**: gopls understands `text/template` files (with a setting) and multi-module workspaces.
- **`gopls mcp`** runs gopls as an MCP (Model Context Protocol) server, so AI coding assistants can ask gopls for definitions, references and diagnostics instead of guessing from text.
- **Logs**: if gopls is slow or wrong, run your editor's "Go: Show language server output" (or start gopls with `-rpc.trace -logfile=/tmp/gopls.log`). Most "gopls is broken" problems are a wrong workspace folder or an editor that uses a different `go` binary.

### 5.10 Edge cases

| Problem | Cause and fix |
| --- | --- |
| "No packages found" / features dead in some files | The folder you opened is not a module root; open the module, or add a `go.work` that lists all modules |
| Errors only in the editor | Different build tags, `GOOS`, `GOFLAGS` or Go version from the terminal; set `buildFlags`/`env` |
| File with `//go:build ignore` has no features | gopls only analyses files in the current build; set `buildFlags` for it or accept it |
| Huge monorepo, high memory | Use `directoryFilters`, open a sub-module, or use `go.work` to load fewer modules |
| Generated files edited by rename | Generated files (`// Code generated ... DO NOT EDIT.`) are changed like any file; regenerate after renaming the source |
| Rename misses reflection/JSON/SQL names | Those are strings; search for them yourself |
| gopls out of date after `go install` of a new Go | Reinstall gopls with the new toolchain |

### 5.11 Practice

1. Open a project in your editor, put the cursor on an interface, and list its implementations. Then do the reverse from a concrete type.
2. Turn on `parameterNames` and `assignVariableTypes` hints for a day. Which one do you keep?
3. Select three statements in a long function and extract them into a function. What did gopls pass as parameters and what did it return?
4. Write `var _ io.Reader = (*myType)(nil)` for a new type and use the quick fix to generate the missing method.
5. Toggle "compiler optimization details" on a hot function. Which values escape?

---

## 6. Debugging with Delve

`fmt.Println` debugging works, but it means editing, rebuilding and rerunning for every question. **Delve** (`dlv`) is the Go debugger: it stops a running program, shows variables with their real Go types (maps, slices, interfaces, goroutines), and steps line by line. It understands goroutines and the Go runtime far better than `gdb`, which is why the Go team recommends it.

```bash
go install github.com/go-delve/delve/cmd/dlv@latest
dlv version
```

```text
Delve Debugger
Version: 1.27.2
Build: $Id: 360e7b2181d3da54115aaee4f569954bca95cfe3 $
```

Every editor's "Debug" button (VS Code, GoLand, Neovim's nvim-dap, Zed) runs Delve underneath, so the concepts here carry over directly. The terminal interface is shown because it is the same everywhere and lets you see exactly what happens.

### 6.1 The buggy program

```go
// Command avg prints the average order value per customer. It has a bug.
package main

import "fmt"

type Order struct {
	Customer string
	Cents    int
}

func averages(orders []Order) map[string]int {
	sum := map[string]int{}
	count := map[string]int{}
	for _, o := range orders {
		sum[o.Customer] += o.Cents
		count[o.Customer]++
	}
	avg := map[string]int{}
	for c, s := range sum {
		avg[c] = s / count[c]
	}
	return avg
}

func main() {
	orders := []Order{
		{"ana", 1200}, {"bob", 500}, {"ana", 800}, {"Bob", 700},
	}
	avg := averages(orders)
	fmt.Println("ana:", avg["ana"], "bob:", avg["bob"])
}
```

```bash
go run ./cmd/avg
```

```text
ana: 1000 bob: 500
```

Bob placed two orders (500 and 700 cents), so his average should be 600, not 500. Let us find out why with Delve instead of adding prints.

### 6.2 Ways to start Delve

| Command | Starts | Use for |
| --- | --- | --- |
| `dlv debug ./cmd/avg -- args` | Builds the main package with optimisations off, then runs it under the debugger | Your own program, the usual case |
| `dlv test ./pkg -- -test.run TestX` | Builds the test binary and debugs it | A failing test |
| `dlv exec ./bin/app -- args` | Debugs an existing binary | A binary you built yourself (see 6.8 for flags) |
| `dlv attach PID` | Attaches to a running process | A server that is misbehaving right now |
| `dlv core ./bin/app core.123` | Opens a core dump (post-mortem, read-only) | A crash in production (`GOTRACEBACK=crash`) |
| `dlv trace ./cmd/avg 'regexp'` | Runs and prints every call to matching functions, no prompt | Quick "is this called and with what?" |
| `dlv debug --headless --listen=:2345 --api-version=2` | Runs a debug server without a prompt | Remote debugging, containers, editor integration |
| `dlv connect :2345` | Terminal client for a headless server | Connect to the above |

Arguments after `--` go to your program, not to Delve. `dlv debug` and `dlv test` build with `-gcflags='all=-N -l'` (no optimisation, no inlining), so every variable is visible and every line can hold a breakpoint.

### 6.3 A first session: breakpoints, stepping, printing

Start the program under the debugger. Delve stops before `main` runs and gives you a `(dlv)` prompt:

```text
$ dlv debug ./cmd/avg
Type 'help' for list of commands.
(dlv) config source-list-line-count 2
(dlv) break main.averages
Breakpoint 1 set at 0x4b6496 for main.averages() ./cmd/avg/main.go:11
(dlv) continue
> [Breakpoint 1] main.averages() ./cmd/avg/main.go:11 (hits goroutine(1):1 total:1) (PC: 0x4b6496)
     9:	}
    10:	
=>  11:	func averages(orders []Order) map[string]int {
    12:		sum := map[string]int{}
    13:		count := map[string]int{}
```

`config source-list-line-count 2` only makes the listing shorter (the default shows 5 lines on each side). `=>` marks the next line to run. Now step over lines with `next`:

```text
(dlv) next
> main.averages() ./cmd/avg/main.go:12 (PC: 0x4b64be)
    10:	
    11:	func averages(orders []Order) map[string]int {
=>  12:		sum := map[string]int{}
    13:		count := map[string]int{}
    14:		for _, o := range orders {
(dlv) next
(dlv) next
(dlv) next
> main.averages() ./cmd/avg/main.go:15 (PC: 0x4b66b3)
    13:		count := map[string]int{}
    14:		for _, o := range orders {
=>  15:			sum[o.Customer] += o.Cents
    16:			count[o.Customer]++
    17:		}
(dlv) print o
main.Order {Customer: "ana", Cents: 1200}
(dlv) args
orders = []main.Order len: 4, cap: 4, [...]
~r0 = map[string]int nil
(dlv) locals
sum = map[string]int []
count = map[string]int []
o = main.Order {Customer: "ana", Cents: 1200}
```

(The listings after the middle two `next` commands are left out.) `args` shows parameters and the unnamed result `~r0`; `locals` shows local variables that are in scope. `[...]` means "not expanded": print the variable itself to see the elements.

### 6.4 Conditional breakpoints: stop only when it matters

Stopping on every iteration of a big loop is slow. A **conditional breakpoint** stops only when an expression is true. Give the breakpoint a name (`avg2`) to refer to it later:

```text
(dlv) break avg2 main.go:20
Breakpoint avg2 set at 0x4b67d2 for main.averages() ./cmd/avg/main.go:20
(dlv) condition avg2 c == "bob"
(dlv) continue
> [avg2] main.averages() ./cmd/avg/main.go:20 (hits goroutine(1):1 total:1) (PC: 0x4b67d2)
    18:		avg := map[string]int{}
    19:		for c, s := range sum {
=>  20:			avg[c] = s / count[c]
    21:		}
    22:		return avg
(dlv) print sum
map[string]int [
	"ana": 2000, 
	"bob": 500, 
	"Bob": 700, 
]
(dlv) print c
"bob"
(dlv) print s
500
(dlv) print count[c]
1
(dlv) print orders[3].Customer
"Bob"
```

There is the bug: `"bob"` and `"Bob"` are different map keys, so Bob's orders are split into two customers. The fix is to normalise the key (`strings.ToLower(o.Customer)`) or to fix the data at its source. Delve found it without editing the program.

Notes on `print`:

- It takes **Go expressions**: fields, indexes, map lookups with any key type, slicing (`print s[1:3]`), pointer dereference (`print *p`), comparisons, arithmetic, type conversions and casts (`print uint8(x)`).
- It prints **one** expression per command; `print a, b` is not supported.
- `print len(sum)` and `print cap(s)` work. Calling **your** functions needs `call f(x)`, which runs code in the stopped program; use it with care because it can change state or deadlock.
- Long strings and big slices are truncated; `config max-string-len 1000` and `config max-array-values 1000` raise the limits, or print a sub-slice such as `print s[100:110]`.
- A format verb changes the display: `print %x n` prints a number in hexadecimal.

### 6.5 Stack, frames and goroutines

```text
(dlv) bt
0  0x00000000004b67d2 in main.averages
   at ./cmd/avg/main.go:20
1  0x00000000004b6a05 in main.main
   at ./cmd/avg/main.go:29
2  0x0000000000450dc7 in runtime.main
   at /root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/src/runtime/proc.go:302
3  0x0000000000489c21 in runtime.goexit
   at /root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/src/runtime/asm_amd64.s:1264
(dlv) goroutines
* Goroutine 1 - User: ./cmd/avg/main.go:20 main.averages (0x4b67d2) (thread 20578)
  Goroutine 2 - User: .../src/runtime/proc.go:475 runtime.gopark (0x484b31) [force gc (idle)]
  Goroutine 17 - User: .../src/runtime/proc.go:475 runtime.gopark (0x484b31) [GC sweep wait]
  Goroutine 18 - User: .../src/runtime/proc.go:475 runtime.gopark (0x484b31) [GC scavenge wait]
  Goroutine 19 - User: .../src/runtime/proc.go:475 runtime.gopark (0x484b31) [GOMAXPROCS updater (idle)]
  Goroutine 20 - User: .../src/runtime/proc.go:475 runtime.gopark (0x484b31) [finalizer wait]
[6 goroutines]
```

(The long toolchain paths in the goroutine list are shortened to `...`.)

- `bt` (backtrace) shows the call stack; `frame N cmd` runs a command in another frame, for example `frame 1 locals` to see `main`'s variables.
- `goroutines` lists all goroutines; `*` marks the current one. Even a one-goroutine program has runtime goroutines (GC workers, the finalizer, and since Go 1.25 the GOMAXPROCS updater).
- `goroutine 18` switches to another goroutine; `goroutine 18 bt` shows its stack without switching.
- `goroutines -group userloc` groups thousands of goroutines by where they are blocked, which is the fastest way to understand a deadlock or a leak. `goroutines -with user`, `-with label key=value` and `-without` filter them, and `goroutines -t` adds each goroutine's stack.
- `threads` / `thread N` work on OS threads, which you rarely need.

### 6.6 Breakpoint power tools

**Actions on a breakpoint** print something every time it is hit, without stopping your thinking to type it again:

```text
(dlv) break avg2 main.go:20
Breakpoint avg2 set at 0x4b67d2 for main.averages() ./cmd/avg/main.go:20
(dlv) condition avg2 c == "bob"
(dlv) on avg2 print count[c]
(dlv) continue
> [avg2] main.averages() ./cmd/avg/main.go:20 (hits goroutine(1):1 total:1) (PC: 0x4b67d2)
	count[c]: 1
    19:		for c, s := range sum {
=>  20:			avg[c] = s / count[c]
    21:		}
(dlv) breakpoints
Breakpoint runtime-fatal-throw (enabled) at 0x4849e4,0x44d764,0x4654ee for (multiple functions)() <multiple locations>:0 (0)
Breakpoint unrecovered-panic (enabled) at 0x44dc24 for runtime.fatalpanic() /root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/src/runtime/panic.go:1472 (0)
	print runtime.curg._panic.arg
Breakpoint avg2 (enabled) at 0x4b67d2 for main.averages() ./cmd/avg/main.go:20 (1)
	cond c == "bob"
	print count[c]
(dlv) clear avg2
Breakpoint avg2 cleared at 0x4b67d2 for main.averages() ./cmd/avg/main.go:20
```

The two built-in breakpoints are useful by themselves: Delve **stops automatically on an unrecovered panic or a fatal error** (such as "concurrent map writes" or "all goroutines are asleep"), with the stack intact, so `bt`, `locals` and `goroutines` show what went wrong.

**Watchpoints** stop when memory changes, wherever the write comes from. Set one on a variable that is in scope:

```text
(dlv) break main.go:16
Breakpoint 1 set at 0x4b66e0 for main.averages() ./cmd/avg/main.go:16
(dlv) continue
(dlv) watch -w o.Cents
Watchpoint o.Cents set at 0x151d7d2a2ab0
(dlv) continue
> watchpoint on [o.Cents] main.averages() ./cmd/avg/main.go:15 (hits goroutine(1):1 total:1) (PC: 0x4b66b3)
    14:		for _, o := range orders {
=>  15:			sum[o.Customer] += o.Cents
    16:			count[o.Customer]++
```

The loop copied the next order into `o`; Delve stopped on the line **after** the write. Watchpoints use hardware debug registers, so there are only a few (4 on amd64), they watch at most 8 bytes, they cannot watch map elements (`watch -w sum["ana"]` fails with `key not found` or a similar error, because map entries move), and a watchpoint on a stack variable is removed when its function returns. `-r` watches reads, `-rw` both.

Other breakpoint commands:

| Command | Effect |
| --- | --- |
| `break file.go:N`, `break pkg.Func`, `break (*T).Method` | Set a breakpoint (`b` for short); a location can also be `+5` (lines from here) or a regexp `/^main\./` |
| `condition -hitcount name > 100` | Stop only after the 100th hit (`==`, `!=`, `<`, `<=`, `>=` and `% n` for every n-th hit also work; `-per-g-hitcount` counts per goroutine) |
| `condition -clear name` | Remove the condition |
| `toggle name` | Disable or enable without deleting |
| `trace loc` | A "tracepoint": prints when hit but does not stop |
| `on name stack 5` / `on name goroutine` / `on name trace` | Other actions besides `print` (supported: `print`, `stack`, `goroutine`, `trace`, `cond`) |
| `clearall` | Delete all breakpoints |

### 6.7 Moving around

| Command | Short | Effect |
| --- | --- | --- |
| `continue` | `c` | Run until a breakpoint, panic or exit |
| `next` | `n` | Run the current line, stepping **over** calls |
| `step` | `s` | Step **into** the call on this line |
| `stepout` | `so` | Run until the current function returns, and show its return values |
| `step-instruction` | `si` | One CPU instruction (for assembly) |
| `restart` | `r` | Restart the program, keeping breakpoints (`restart -- newargs` changes arguments) |
| `rev next`, `rewind` | | Go **backwards**, only when recording with `rr` (`dlv debug --backend=rr`, Linux only) |
| `list` | `ls` | Show source around the current line, or `list main.go:30` |
| `set x = 5` | | Change a variable (only numeric variables and pointers) |
| `display -a len(sum)` | | Print an expression after every stop |
| `exit` | `q` | Quit (and kill the program if Delve started it) |

Pressing **Enter** repeats the last command, which makes repeated `next` quick. If the program has already exited, commands answer `Process N has exited with status 0`: type `restart`.

### 6.8 Debugging tests, binaries and servers

**A failing test.** `dlv test` takes the package directory and passes everything after `--` to the test binary:

```text
$ dlv test ./cmd/avg -- -test.run TestAverages
(dlv) break main.TestAverages
Breakpoint 1 set at 0x5d2613 for example.com/tool/cmd/avg.TestAverages() ./cmd/avg/main_test.go:5
(dlv) continue
(dlv) next
> example.com/tool/cmd/avg.TestAverages() ./cmd/avg/main_test.go:6 (PC: 0x5d2622)
     5:	func TestAverages(t *testing.T) {
=>   6:		got := averages([]Order{{"ana", 1200}, {"Ana", 800}})
     7:		if got["ana"] != 1000 {
(dlv) step
> example.com/tool/cmd/avg.averages() ./cmd/avg/main.go:11 (PC: 0x5d21f6)
    10:	
=>  11:	func averages(orders []Order) map[string]int {
    12:		sum := map[string]int{}
(dlv) stepout
> example.com/tool/cmd/avg.TestAverages() ./cmd/avg/main_test.go:6 (PC: 0x5d26c5)
Values returned:
	~r0: map[string]int [
		"ana": 1200, 
		"Ana": 800, 
	]

     5:	func TestAverages(t *testing.T) {
=>   6:		got := averages([]Order{{"ana", 1200}, {"Ana", 800}})
     7:		if got["ana"] != 1000 {
```

`stepout` shows the **return values**, which proves the test fails for the same case-sensitivity reason. Notice that inside a test binary package `main` is shown with its import path (`example.com/tool/cmd/avg.TestAverages`), but `break main.TestAverages` still works.

Test flags need the `-test.` prefix after `--` (`-test.run`, `-test.v`, `-test.count`), because Delve runs the compiled test binary directly, not `go test`.

**An existing binary.** Optimised code moves and removes variables, so `print` may say a variable is "optimized away" and lines are skipped. Build without optimisation and keep symbols:

```bash
go build -gcflags='all=-N -l' -o bin/avg ./cmd/avg
dlv exec ./bin/avg
```

Debugging an optimised binary still works for stacks and goroutines; just expect missing locals. Never strip debug info (`-ldflags='-s -w'`) on a binary you want to debug.

**A running server.** `dlv attach PID` stops the whole process while you are at the prompt, so **never do it on a production server that serves traffic** unless you accept the pause. Linux may also forbid attaching (`ptrace_scope`); you then need root or `CAP_SYS_PTRACE`. In containers, run the program under a headless Delve instead:

```bash
dlv exec ./bin/app --headless --listen=:2345 --api-version=2 --accept-multiclient --continue
```

and connect your editor (or `dlv connect host:2345`) to port 2345. **Only listen on localhost or a private network**: anyone who reaches the port can run code in your process.

**Crashes after the fact.** With `GOTRACEBACK=crash` (and core dumps enabled by `ulimit -c unlimited` on Linux), a fatal error writes a core file that `dlv core ./bin/app core.PID` opens: you can inspect every goroutine's stack and variables after the process is gone. Go 1.27 also prints **goroutine labels** (set with `pprof.Do`) in tracebacks, which helps you see which request a crashing goroutine was handling; `GODEBUG=tracebacklabels=0` turns that off.

### 6.9 dlv trace: printf debugging without editing code

```bash
dlv trace ./cmd/avg 'main.averages'
```

```text
> goroutine(1): main.averages([]main.Order len: 4, cap: 4, [...])
>> goroutine(1): main.averages => (map[string]int [...])
ana: 1000 bob: 500
Process 20771 has exited with status 0
```

`>` lines are calls with their arguments, `>>` lines are returns with results. The argument is a regular expression, so `dlv trace ./cmd/app 'mypkg\.'` traces every function in a package. `--stack 5` adds a stack trace to each call. Delve's tracing is implemented with breakpoints and is slow; for high-frequency functions use the execution tracer (performance topic) instead.

### 6.10 Editor integration

In VS Code, the Go extension creates `.vscode/launch.json` entries like this:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug avg",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/avg",
      "args": [],
      "env": { "APP_ENV": "dev" }
    },
    {
      "name": "Attach to headless dlv",
      "type": "go",
      "request": "attach",
      "mode": "remote",
      "port": 2345,
      "host": "127.0.0.1"
    }
  ]
}
```

`mode` is `debug`, `test`, `exec` or `remote` (for attach), matching the `dlv` subcommands. Click in the gutter for breakpoints, right-click for conditional ones and **logpoints** (the editor equivalent of `on name print`). The "debug test" code lens above each `TestXxx` starts `dlv test` with the right `-test.run`.

### 6.11 Edge cases

| Problem | Cause and fix |
| --- | --- |
| Variable shows "optimized away" or lines are skipped | Binary built with optimisations; use `dlv debug` or `-gcflags='all=-N -l'` |
| Breakpoint never hit in a function | The function was inlined (build with `-l`), or the code is not on the path you think: check with `dlv trace` |
| `could not find symbol value for x` | The variable is not in scope on the current line (for example before it is declared, or after `stepout` left the frame); `next` once more or use `frame N` |
| `could not launch process: ... operation not permitted` | ptrace blocked: Docker needs `--cap-add=SYS_PTRACE` (and often `--security-opt seccomp=unconfined`) |
| macOS asks for developer tools permission | Allow it once (`DevToolsSecurity -enable`) |
| Program reads from stdin | Use `--tty` or `dlv debug --redirect stdin:input.txt` (`-r`) |
| Deadlock: program hangs | Press Ctrl+C at the prompt to stop it, then `goroutines -group userloc` |
| Debugging with `-race` | Works (`dlv debug --build-flags=-race`), but slower |
| Different Go version | Delve supports recent Go releases only; update Delve after upgrading Go |
| Generics | Breakpoints on generic functions stop in every instantiation; `print` shows instantiated types |

### 6.12 Practice

1. Reproduce the session in 6.3 and 6.4 on the `avg` program, then fix the bug and confirm with `dlv test` that `TestAverages` passes.
2. Set a breakpoint with `condition -hitcount` so that it stops on the third order only.
3. Write a program that deadlocks two goroutines on two mutexes. Run it under Delve, stop it with Ctrl+C and find both goroutines with `goroutines -group userloc`.
4. Make a program panic with a nil map write. Run it under `dlv debug` and use the automatic `unrecovered-panic` stop to print the local variables of the panicking frame.
5. Use `dlv trace` with a regular expression to list every function your program calls in its own package.

---

## 7. govulncheck and supply-chain security

Your program is mostly other people's code. "Supply-chain security" means two questions: **are the dependencies I use exactly the ones I think they are** (nobody swapped the code), and **do they have known vulnerabilities that affect me**. Go answers the first with `go.sum`, the checksum database and the module proxy, all built into the `go` command, and the second with `govulncheck`.

> **About the outputs in this section:** the machine used to write this README could not reach `vuln.go.dev`, so govulncheck ran against a small local copy of the Go vulnerability database (`-db file:///...`) containing two real entries for `golang.org/x/text`, GO-2021-0113 and GO-2022-1059, built from the official OSV files. Against the full database the same program shows **more** entries (x/text v0.3.6 has several advisories), but the format, the reasoning and the exit codes are exactly what you will see.

### 7.1 govulncheck: only the vulnerabilities you actually reach

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```

Most scanners say "you depend on module X version Y, which has CVE Z". govulncheck goes further: the Go vulnerability database records **which functions** are vulnerable, and govulncheck analyses your **call graph** to report only vulnerabilities your code can actually reach. That removes most of the noise that makes people ignore scanners.

The demo module `example.com/vulnapp` depends on an old `golang.org/x/text`:

```text
module example.com/vulnapp

go 1.27

require golang.org/x/text v0.3.6
```

```go
// Command vulnapp prints the base language of a tag.
package main

import (
	"fmt"
	"os"

	"golang.org/x/text/language"
)

func main() {
	tag := language.MustParse(os.Args[1]) // vulnerable in x/text < v0.3.7
	base, _ := tag.Base()
	fmt.Println(base)
}
```

```bash
govulncheck ./...
echo "exit=$?"
```

```text
=== Symbol Results ===

Vulnerability #1: GO-2021-0113
    Out-of-bounds read in golang.org/x/text/language
  More info: https://pkg.go.dev/vuln/GO-2021-0113
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.6
    Fixed in: golang.org/x/text@v0.3.7
    Example traces found:
      #1: main.go:12:27: vulnapp.main calls language.MustParse

Your code is affected by 1 vulnerability from 1 module.
This scan also found 1 vulnerability in packages you import and 0
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
Use '-show verbose' for more details.
exit=3
```

How to read it:

- **Symbol Results** are the ones that matter: your code calls a vulnerable function. The trace shows the exact line (`main.go:12:27`) and call chain.
- "1 vulnerability in packages you import ... doesn't appear to call" is a **package-level** finding: the vulnerable package is imported, but the vulnerable function is not reachable. Usually safe, but upgrade anyway when you can.
- **Fixed in** tells you the minimum version to move to.
- **Exit code 3** means "vulnerabilities found" in text mode. That is what makes CI fail. Exit code 0 means none were found; other non-zero codes are tool errors.

`-show verbose` lists everything, grouped by how close it is to your code:

```bash
govulncheck -show verbose ./...
```

```text
Fetching vulnerabilities from the database...

Checking the code against the vulnerabilities...

The package pattern matched the following root package:
  example.com/vulnapp
Govulncheck scanned the following 2 modules and the go1.27.5 standard library:
  example.com/vulnapp
  golang.org/x/text@v0.3.6

=== Symbol Results ===

Vulnerability #1: GO-2021-0113
    Out-of-bounds read in golang.org/x/text/language
  More info: https://pkg.go.dev/vuln/GO-2021-0113
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.6
    Fixed in: golang.org/x/text@v0.3.7
    Example traces found:
      #1: main.go:12:27: vulnapp.main calls language.MustParse

=== Package Results ===

Vulnerability #1: GO-2022-1059
    Denial of service via crafted Accept-Language header in
    golang.org/x/text/language
  More info: https://pkg.go.dev/vuln/GO-2022-1059
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.6
    Fixed in: golang.org/x/text@v0.3.8

=== Module Results ===

No other vulnerabilities found.

Your code is affected by 1 vulnerability from 1 module.
This scan also found 1 vulnerability in packages you import and 0
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
```

The three levels:

| Level | Meaning | Action |
| --- | --- | --- |
| Symbol | Your code reaches a vulnerable function | Fix now |
| Package | You import the vulnerable package, but the vulnerable function is unreachable | Upgrade soon; a future code change could make it reachable |
| Module | A module in your build list has the vulnerability, but you do not import the affected package | Low risk; upgrade with your normal dependency updates |

Note that the **standard library** is scanned too: many real findings are fixed by upgrading Go itself (a new patch release such as 1.27.5 → 1.27.6), not a dependency.

### 7.2 Fixing it

Upgrade to the "Fixed in" version (or later) and scan again:

```bash
go get golang.org/x/text@v0.3.8
govulncheck ./...
echo "exit=$?"
```

```text
go: upgraded golang.org/x/text v0.3.6 => v0.3.8
No vulnerabilities found.
exit=0
```

When there is **no fix** yet: check whether your inputs can trigger the bug (the advisory describes it), avoid the vulnerable function if you can (the trace shows where you call it), or replace the dependency. Do not just silence the scanner: govulncheck has no "ignore" list on purpose. If you must accept a risk, record it in your CI configuration with a comment and a date to review it.

### 7.3 Modes and flags

```bash
go build -o vulnapp .
govulncheck -mode binary ./vulnapp
```

```text
=== Symbol Results ===

Vulnerability #1: GO-2021-0113
    Out-of-bounds read in golang.org/x/text/language
  More info: https://pkg.go.dev/vuln/GO-2021-0113
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.6
    Fixed in: golang.org/x/text@v0.3.7
    Vulnerable symbols found:
      #1: language.MustParse
      #2: language.Parse

Your code is affected by 1 vulnerability from 1 module.
...
```

Binary mode needs no source code: it reads the module versions and symbols embedded in a compiled Go binary, so you can scan a binary you downloaded or one in a container image. It is less precise (it sees which vulnerable symbols are **linked in**, not the call path) and it cannot see anything if the binary was built without module information.

| Flag | Values | Use |
| --- | --- | --- |
| `-mode` | `source` (default), `binary`, `extract` | What to scan; `extract` writes a small summary of a binary to scan elsewhere |
| `-scan` | `symbol` (default), `package`, `module` | How deep to analyse; `module` is fast and noisy, like other scanners |
| `-show` | `traces`, `color`, `version`, `verbose` (comma-separated) | More output; `traces` shows full call stacks instead of one example |
| `-format` | `text` (default), `json`, `sarif`, `openvex` | Machine-readable output for CI and security dashboards |
| `-test` | | Also analyse test files |
| `-tags` | `-tags=integration` | Build tags, like `go build` |
| `-db` | URL | Another database (default `https://vuln.go.dev`), such as a mirror or `file:///path` |
| `-C dir` | | Run in another directory |

**JSON and SARIF always exit 0** (even when they find vulnerabilities), because they are meant to be processed by other tools; the consumer decides whether to fail. The JSON stream starts with the configuration and an SBOM of the scanned modules:

```text
{
  "config": {
    "protocol_version": "v1.0.0",
    "scanner_name": "govulncheck",
    "scanner_version": "v1.11.0",
    "db": "file:///tmp/vulndb",
    ...
    "go_version": "go1.27.5",
    "scan_level": "symbol",
    "scan_mode": "source"
  }
}
{
  "SBOM": {
    "go_version": "go1.27.5",
    "modules": [
      {
        "path": "example.com/vulnapp"
      },
      {
        "path": "golang.org/x/text",
        "version": "v0.3.6"
      },
      ...
```

govulncheck also runs **inside gopls** (`"vulncheck": "Imports"` and the `vulncheck` code lens in section 5), which marks vulnerable `require` lines in `go.mod` as you edit.

**Edge cases:**

- govulncheck analyses the code for **your** `GOOS`/`GOARCH` and build tags. A vulnerability in `_windows.go` code is not reachable on a Linux scan. Run it with `GOOS=windows` (and `-tags`) for every platform you ship.
- Reflection, `plugin` and calls through `unsafe` or assembly are invisible to the call graph; such reachability may be missed.
- The result depends on the database **today**: the same code can pass now and fail tomorrow when a new advisory is published. That is why CI should also scan on a **schedule**, not only on pull requests.
- Vulnerabilities in non-Go code (C libraries via cgo, your base container image) are out of scope; use a container or OS scanner for those.

### 7.4 go.sum and the checksum database

Every time the `go` command downloads a module, it hashes the module's files and its `go.mod`, and records the hashes in **go.sum**:

```text
golang.org/x/text v0.3.8 h1:nAL+RVCQ9uMn3vJZbV+MRnydTJFPf8qqY42YiA6MrqY=
golang.org/x/text v0.3.8/go.mod h1:E6s5w1FMmriuDzIBO73fBruAKo1PCIq6d2Q6DHfQ8WQ=
```

- The first line is the hash of the module's **whole file tree**; the `/go.mod` line is the hash of just its `go.mod` (needed for version selection without downloading the full module).
- `h1:` is the hash algorithm version (SHA-256 over a sorted file list).
- On every later build, the files are hashed again and compared: if a module changed (a re-tagged release, a compromised proxy, a corrupted cache), the build **fails** with `SECURITY ERROR` and `checksum mismatch`.
- **Commit go.sum.** It is not a lock file in the npm sense (versions are chosen from `go.mod`), it is a **security record**. `go mod tidy` adds missing lines and removes unused ones (after the upgrade above, it removed the v0.3.6 lines).

But who checks the **first** download? That is the job of the **checksum database**, `sum.golang.org`: a public, append-only log (a transparency log, like Certificate Transparency) of the hash of every public module version ever fetched. When you add a dependency, the `go` command checks its hash against the log. Everyone in the world therefore gets the **same bytes** for `golang.org/x/text@v0.3.8`; an attacker who compromises a repository cannot quietly serve different code to you than to everyone else, and the original author cannot change a release after the fact.

```bash
go mod verify
```

```text
all modules verified
```

`go mod verify` re-hashes the modules in your local cache and compares them with `go.sum`, detecting changes to files in the cache (someone "debugging" inside `~/go/pkg/mod`, disk corruption).

### 7.5 The module proxy and private modules

```bash
go env GOPROXY GOSUMDB
```

```text
https://proxy.golang.org,direct
sum.golang.org
```

`proxy.golang.org` is a cache of public modules run by Google. It keeps a copy of every version it has served, so a deleted GitHub repository or a force-pushed tag does not break your build (or change it). `direct` after the comma means "fall back to the version control system if the proxy does not have it".

**Private modules** (your company's `git.corp.example.com/...`) must not be sent to the public proxy or checksum database: the proxy cannot reach them, and asking the public log about them would **leak their names**. Tell Go which module paths are private:

```bash
go env -w GOPRIVATE='git.corp.example.com/*,github.com/myorg/*'
```

| Variable | Effect |
| --- | --- |
| `GOPRIVATE` | Glob list of private module paths; the default for both variables below |
| `GONOPROXY` | Paths fetched directly from version control, never through `GOPROXY` |
| `GONOSUMDB` | Paths not checked against the checksum database (still recorded in go.sum) |
| `GOPROXY` | Comma- or pipe-separated list of proxies; `off` forbids downloads entirely (good for hermetic builds) |
| `GOSUMDB` | Checksum database name; `off` disables it (do not do this globally) |
| `GOINSECURE` | Allow plain HTTP for some paths; does **not** disable checksum checks |
| `GOAUTH` (Go 1.24+) | How the `go` command authenticates to private proxies and servers (`netrc`, `git`, or a custom command) |
| `GOVCS` | Which version control systems may be used for which paths (default allows only git and hg for public modules) |

Companies often run their own proxy (Athens, JFrog Artifactory, a GOPROXY-compatible cache) and set `GOPROXY=https://goproxy.corp.example.com,direct`: builds keep working when the internet does not, and every module that enters the company is in one place to audit.

### 7.6 Reading what is inside a binary

Every Go binary built with modules embeds its module versions and build settings. `go version -m` prints them, so you can always tell what a deployed binary contains, even without its source:

```bash
go version -m ./vulnapp
```

```text
./vulnapp: go1.27.5
	path	example.com/vulnapp
	mod	example.com/vulnapp	(devel)	
	dep	golang.org/x/text	v0.3.8	h1:nAL+RVCQ9uMn3vJZbV+MRnydTJFPf8qqY42YiA6MrqY=
	build	-buildmode=exe
	build	-compiler=gc
	build	CGO_ENABLED=1
	build	CGO_CFLAGS=
	build	CGO_CPPFLAGS=
	build	CGO_CXXFLAGS=
	build	CGO_LDFLAGS=
	build	GOARCH=amd64
	build	GOOS=linux
	build	GOAMD64=v1
```

Built inside a git repository (the Makefile project of section 8), the binary also records the commit, and since **Go 1.24** the main module's version comes from the git tag instead of `(devel)`:

```text
	path	example.com/hello/cmd/hello
	mod	example.com/hello	v0.1.0	
	build	-buildmode=exe
	build	-trimpath=true
	build	vcs=git
	build	vcs.revision=a9200d848e063036c5061805b3547ae50c9e9f81
	build	vcs.time=2026-12-14T17:35:51Z
	build	vcs.modified=false
```

(Excerpt.) `vcs.modified=true` means the binary was built from uncommitted changes; a release pipeline can refuse to ship such a binary. The same information is available at run time from `debug.ReadBuildInfo()` in `runtime/debug`, which is how a `/version` endpoint can report exactly what is running. `-buildvcs=false` turns VCS stamping off (needed in some CI checkouts without `.git`).

### 7.7 Reproducible and locked-down builds

- **`-mod=readonly` is the default** for `go build` and `go test`: if `go.mod` needs changes, the build fails instead of silently editing it. Only `go get` and `go mod tidy` change `go.mod`. Never set `GOFLAGS=-mod=mod` in CI: it hides an untidy `go.mod`.
- **Check tidiness in CI**: `go mod tidy -diff` (Go 1.23+) prints what tidy would change and exits non-zero, without modifying files.
- **`-trimpath`** removes your local file system paths from the binary, so two machines produce the same bytes and binaries do not leak directory names.
- **Go toolchain builds are reproducible**: the same source, Go version, `GOOS`/`GOARCH`, flags and `CGO_ENABLED=0` give a byte-identical binary on any machine, which lets others verify your release.
- **`go mod vendor`** copies dependencies into `vendor/` for fully offline builds and easy code review of dependency changes; `-mod=vendor` is then the default. It costs repository size.
- **Pin the toolchain.** The `go` line in `go.mod` is a **minimum** (since Go 1.21); a `toolchain go1.27.5` line names the preferred version. With the default `GOTOOLCHAIN=auto`, an older local Go downloads the required toolchain (verified through the checksum database, like a module). `GOTOOLCHAIN=local` forbids that; CI images often set it so the build fails loudly instead of downloading.
- **`go test` runs the `stdversion` check (Go 1.27)**: it reports uses of standard-library features newer than the `go` line in `go.mod` (for example `strings.CutLast` in a module that says `go 1.24`), which would otherwise break users on older Go.

### 7.8 Reviewing dependencies before you add them

govulncheck covers **known** bugs. For new dependencies, a short review catches most risks:

```bash
go mod why golang.org/x/text/language   # why is this in my build?
go list -m -versions golang.org/x/text   # which versions exist?
go list -m -u all                        # which dependencies have updates?
go mod graph                             # who requires what
```

```text
# golang.org/x/text/language
example.com/vulnapp
golang.org/x/text/language
```

Before adding a module, check: is it maintained (recent commits, answered issues)? How many **transitive** dependencies does it pull in (`go mod graph | wc -l` before and after)? Does it use `unsafe`, cgo, `init()` side effects or network access at import? Is the module path the real one (typosquatting: `github.com/sirupsen/logrus` vs `github.com/Sirupsen/logrus`)? The OpenSSF Scorecard and deps.dev show this information for public modules. A little copying is better than a little dependency (Go proverb).

### 7.9 A CI job for supply-chain checks

GitHub Actions example (the same steps work in any CI):

```yaml
name: security
on:
  pull_request:
  push:
    branches: [main]
  schedule:
    - cron: "0 6 * * 1"   # every Monday: catch newly published advisories
jobs:
  vuln:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go mod verify
      - run: go mod tidy -diff
      - run: go tool govulncheck ./...   # pinned with the tool directive, section 8.5
```

The official `golang/govulncheck-action` does the same in one step and can upload SARIF results to GitHub code scanning. Dependabot or Renovate keep dependencies current with pull requests; govulncheck tells you which of those updates are urgent.

### 7.10 Practice

1. Run `govulncheck ./...` on your largest project. How many results are Symbol, Package and Module level?
2. Downgrade a dependency to an old version with a known issue (pick one from pkg.go.dev/vuln), confirm govulncheck reports it, then upgrade with `go get` and confirm the exit code is 0.
3. Run `go version -m` on a Go binary you did not build (for example `gopls` or `dlv` in `~/go/bin`). Which Go version and dependencies does it contain? Scan it with `-mode binary`.
4. Set `GOPRIVATE` for a fake path and run `go env` to see how `GONOPROXY` and `GONOSUMDB` change.
5. Edit a file inside `$(go env GOMODCACHE)` (make it writable first with `chmod`), run `go mod verify`, and read the error. Restore it with `go clean -modcache` afterwards.

---

## 8. Makefiles and task runners

A project accumulates commands: format, vet, lint, test with race detector, build with version flags, cross-compile, scan for vulnerabilities. Typing them from memory leads to "works on my machine" and a CI that checks something different from what developers run. The fix is to write them down **once**, in a file in the repository, and have everyone (including CI) run the same names: `make test`, `make lint`, `make ci`.

Go itself needs no build system (`go build` is enough), so a Go Makefile is not about compiling: it is a **menu of project commands**. `make` is the traditional choice because it is installed almost everywhere; Task, just and Mage are popular alternatives (8.6).

### 8.1 The project

`example.com/hello` is a tiny command with one internal package:

```text
hello/
├── go.mod
├── Makefile
├── .gitignore          bin/  dist/  coverage.out
├── cmd/hello/main.go
└── internal/greet/
    ├── greet.go
    └── greet_test.go
```

```go
// Command hello prints a greeting and its build version.
package main

import (
	"flag"
	"fmt"

	"example.com/hello/internal/greet"
)

// Set at build time with -ldflags "-X main.version=...".
var (
	version = "dev"
	commit  = "none"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Printf("hello %s (%s)\n", version, commit)
		return
	}
	fmt.Println(greet.Hello(flag.Arg(0)))
}
```

### 8.2 A complete Makefile for a Go project

```makefile
# Makefile for the hello command. Run `make help` to list the targets.

# Variables. `?=` lets the caller override them: make build VERSION=v1.2.3
BINARY  ?= hello
PKG     := ./cmd/hello
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)
GO      ?= go

# Targets that are not files. Without this, a file called "test" would
# make `make test` think there is nothing to do.
.PHONY: help fmt fmt-check vet lint test race cover vuln build run release clean ci

.DEFAULT_GOAL := help

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  %-10s %s\n", $$1, $$2}'

fmt: ## Format all Go files
	gofmt -s -w .

fmt-check: ## Fail if any file is not formatted
	@out=$$(gofmt -s -l .); if [ -n "$$out" ]; then echo "not formatted:"; echo "$$out"; exit 1; fi

vet: ## Run go vet
	$(GO) vet ./...

lint: ## Run staticcheck (pinned in go.mod with a tool directive)
	$(GO) tool staticcheck ./...

test: ## Run the tests
	$(GO) test ./...

race: ## Run the tests with the race detector
	$(GO) test -race ./...

cover: ## Run the tests and show coverage per function
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

vuln: ## Check dependencies for known vulnerabilities
	$(GO) tool govulncheck ./...

build: ## Build bin/$(BINARY) with version information
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(PKG)

run: build ## Build and run (pass arguments with ARGS="...")
	./bin/$(BINARY) $(ARGS)

release: ## Cross-compile for several platforms into dist/
	@for target in linux/amd64 linux/arm64 darwin/arm64 windows/amd64; do \
		os=$${target%/*}; arch=$${target#*/}; ext=""; \
		if [ "$$os" = windows ]; then ext=.exe; fi; \
		echo "building $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
			-o dist/$(BINARY)-$$os-$$arch$$ext $(PKG) || exit 1; \
	done

clean: ## Remove build output
	rm -rf bin dist coverage.out

ci: fmt-check vet lint test ## Everything CI runs
```

> **Tabs, not spaces.** Every recipe line (the indented commands) must start with a **tab** character. Spaces give the famous `Makefile:NN: *** missing separator. Stop.` Configure your editor to keep tabs in files named `Makefile`.

### 8.3 Using it

Running `make` with no target prints the help, because `.DEFAULT_GOAL := help` and the `help` target extracts every `## comment`:

```bash
make
```

```text
  help       Show this help
  fmt        Format all Go files
  fmt-check  Fail if any file is not formatted
  vet        Run go vet
  lint       Run staticcheck (pinned in go.mod with a tool directive)
  test       Run the tests
  race       Run the tests with the race detector
  cover      Run the tests and show coverage per function
  vuln       Check dependencies for known vulnerabilities
  build      Build bin/$(BINARY) with version information
  run        Build and run (pass arguments with ARGS="...")
  release    Cross-compile for several platforms into dist/
  clean      Remove build output
  ci         Everything CI runs
```

Build with the version taken from `git describe` (the repository has a tag `v0.1.0`):

```bash
make build
./bin/hello -version
```

```text
go build -trimpath -ldflags "-s -w -X main.version=v0.1.0 -X main.commit=a9200d8" -o bin/hello ./cmd/hello
hello v0.1.0 (a9200d8)
```

`-X main.version=...` sets a **package-level string variable** at link time; it is the standard way to stamp a version into a Go binary. It only works on `string` variables (not constants), initialised to a constant value, and the name must be the full import path for non-main packages (`-X example.com/hello/internal/build.Version=...`). A typo silently does nothing.

Variables declared with `?=` can be overridden from the command line or the environment:

```bash
make build VERSION=v9.9.9
./bin/hello -version
```

```text
go build -trimpath -ldflags "-s -w -X main.version=v9.9.9 -X main.commit=a9200d8" -o bin/hello ./cmd/hello
hello v9.9.9 (a9200d8)
```

Pass program arguments through a variable:

```bash
make run ARGS=gopher
```

```text
go build -trimpath -ldflags "-s -w -X main.version=v0.1.0 -X main.commit=a9200d8" -o bin/hello ./cmd/hello
./bin/hello gopher
hello, gopher
```

Coverage per function (output shortened):

```bash
make cover
```

```text
go tool cover -func=coverage.out
example.com/hello/cmd/hello/main.go:17:		main		0.0%
example.com/hello/internal/greet/greet.go:5:	Hello		100.0%
total:						(statements)	33.3%
```

Cross-compiling is just environment variables: Go can build for any supported platform from any other, without extra toolchains, as long as `CGO_ENABLED=0`:

```bash
make release
ls dist
```

```text
building linux/amd64
building linux/arm64
building darwin/arm64
building windows/amd64
hello-darwin-arm64  hello-linux-amd64  hello-linux-arm64  hello-windows-amd64.exe
```

The whole CI pipeline in one command:

```bash
make ci
```

```text
go vet ./...
go tool staticcheck ./...
go test ./...
?   	example.com/hello/cmd/hello	[no test files]
ok  	example.com/hello/internal/greet	(cached)
```

`fmt-check` prints nothing when all is well (`@` hides the command). With a badly formatted file, `make ci` stops at the first failing target:

```text
not formatted:
internal/greet/bad.go
make: *** [Makefile:25: fmt-check] Error 1
```

and `make` exits with status **2** (make's code for "a recipe failed"), so CI fails.

### 8.4 Makefile rules you must know

| Rule | Why |
| --- | --- |
| `.PHONY: test build ...` | Targets are normally **files**. If a file or directory named `test` exists, `make test` says "is up to date" and does nothing. `.PHONY` says "these are commands, always run them" |
| Each recipe line runs in a **new shell** | `cd sub` on one line does not affect the next. Join with `&&` or `;` and `\` for multi-line shell code (see `release`) |
| `$$` in recipes | `$` is make's variable sign; `$$x` passes `$x` to the shell (see `fmt-check`, `release`) |
| `@` prefix | Do not echo the command (keep it for noise like `help`, not for real work, so logs show what ran) |
| `:=` vs `=` vs `?=` | `:=` evaluates once, now; `=` evaluates on every use (slow with `$(shell ...)`); `?=` sets only if not already set by the environment or command line |
| `$(shell ...)` | Runs at parse time, for every `make` invocation, even `make help`: keep it cheap |
| A failing command stops the target | Exit status non-zero ends make. Prefix with `-` to ignore errors on purpose (rarely right) |
| Prerequisites run first | `run: build` builds before running; `ci: fmt-check vet lint test` runs them in order (with `make -j` they may run **in parallel**) |
| `make -n target` | Dry run: print the commands without running them, which is useful before trying a target that deletes things |
| GNU make vs BSD make | macOS ships GNU make 3.81 (old, but fine for this file); BSD systems may need `gmake`. Windows needs make from MSYS2, Chocolatey or WSL (one reason to consider a Go-based runner, 8.6) |

**Do not reimplement the go command in make.** Rules like `bin/hello: $(shell find . -name '*.go')` that track dependencies are pointless: `go build` already caches and rebuilds only what changed. Let make be a menu; let `go` do the building.

### 8.5 Pinning tools with the tool directive (Go 1.24+)

The Makefile runs `go tool staticcheck` and `go tool govulncheck`, not `staticcheck`. Those tools are **declared in go.mod**, so every developer and CI run the **same version**, with no separate install step and no "works with my staticcheck":

```bash
go get -tool honnef.co/go/tools/cmd/staticcheck@v0.8.2
```

```text
go: added github.com/BurntSushi/toml v1.4.1-0.20240526193622-a339e1f7089c
go: added golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678
go: added golang.org/x/mod v0.41.0
go: added golang.org/x/sync v0.23.0
go: added golang.org/x/tools v0.51.0
go: added honnef.co/go/tools v0.8.2
```

This adds a `tool` line and the tool's dependencies (as `// indirect`) to `go.mod`. The hello project's `go.mod` with two tools:

```text
module example.com/hello

go 1.27

tool (
	golang.org/x/vuln/cmd/govulncheck
	honnef.co/go/tools/cmd/staticcheck
)

require (
	github.com/BurntSushi/toml v1.4.1-0.20240526193622-a339e1f7089c // indirect
	golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/vuln v1.11.0 // indirect
	honnef.co/go/tools v0.8.2 // indirect
)
```

```bash
go tool                # lists the built-in tools, then the module's tools
```

```text
...
vet
govulncheck (golang.org/x/vuln/cmd/govulncheck)
staticcheck (honnef.co/go/tools/cmd/staticcheck)
```

| Task | Command |
| --- | --- |
| Add a tool | `go get -tool path/to/cmd@version` |
| Run it | `go tool staticcheck ./...` (short name = last path element) or the full path |
| Upgrade all tools | `go get tool` (the word `tool` is a package pattern meaning "all tools of this module") |
| Remove a tool | `go get -tool path/to/cmd@none` (then `go mod tidy` drops its unused requirements) |
| Install all tools to `GOBIN` | `go install tool` |
| See the binary path | `go tool -n staticcheck` |

Things to know:

- `go tool` builds the tool on first use and **caches** the binary in the build cache; later runs start instantly.
- The tool's dependencies share your module's **dependency graph**: the tool can raise the version of a library your code also uses (minimal version selection picks the highest required). If that is a problem, keep tools in a separate module, for example `tools/go.mod`, and run them with `go tool -modfile=tools/go.mod staticcheck`.
- Before Go 1.24 the convention was a `tools.go` file with `//go:build tools` and blank imports (`_ "honnef.co/go/tools/cmd/staticcheck"`), plus `go run pkg@version` or `go install`. You will still see it in older projects; migrate with `go get -tool`.
- golangci-lint recommends installing its prebuilt binary rather than building from source, so many teams pin it in CI by version (the `golangci-lint-action` takes a `version:`) rather than as a `tool`.

### 8.6 Alternatives: Task, just, Mage, and plain scripts

All three below were run on the same project to produce the outputs shown (Task 3.55, just 1.59, Mage 1.17).

**Task** (`go install github.com/go-task/task/v3/cmd/task@latest`) uses a YAML `Taskfile.yml`. It is a single Go binary, works the same on Windows, and has built-in "only rebuild if sources changed" checks:

```yaml
version: '3'

vars:
  BINARY: hello
  VERSION:
    sh: git describe --tags --always --dirty 2>/dev/null || echo dev
  COMMIT:
    sh: git rev-parse --short HEAD 2>/dev/null || echo none

tasks:
  default:
    cmds:
      - task --list

  vet:
    desc: Run go vet
    cmds:
      - go vet ./...

  lint:
    desc: Run staticcheck
    cmds:
      - go tool staticcheck ./...

  test:
    desc: Run the tests
    cmds:
      - go test ./...

  build:
    desc: Build bin/{{.BINARY}}
    sources:
      - ./**/*.go
      - go.mod
    generates:
      - bin/{{.BINARY}}
    cmds:
      - go build -trimpath -ldflags "-s -w -X main.version={{.VERSION}} -X main.commit={{.COMMIT}}" -o bin/{{.BINARY}} ./cmd/hello

  ci:
    desc: Everything CI runs
    cmds:
      - task: vet
      - task: lint
      - task: test
```

```text
$ task
task: [default] task --list
task: Available tasks for this project:
* build:       Build bin/hello
* ci:          Everything CI runs
* lint:        Run staticcheck
* test:        Run the tests
* vet:         Run go vet
$ task build
task: [build] go build -trimpath -ldflags "-s -w -X main.version=v0.1.0 -X main.commit=a9200d8" -o bin/hello ./cmd/hello
$ task build
task: Task "build" is up to date
```

The second `build` did nothing, because of `sources`/`generates` checksums. Variables use Go `text/template` syntax (double braces around `.NAME`), and `sh:` runs a shell command for a dynamic value.

**just** (`brew install just`, `cargo install just`, or prebuilt binaries) is a "command runner" with Makefile-like syntax but none of make's file-target baggage: no `.PHONY`, real recipe arguments, and comments become help text:

```make
# Recipes for hello. Run `just` to list them.

binary := "hello"
version := `git describe --tags --always --dirty 2>/dev/null || echo dev`

# List the recipes
default:
    @just --list

# Run go vet
vet:
    go vet ./...

# Run the tests
test:
    go test ./...

# Build bin/hello with version information
build:
    go build -trimpath -ldflags "-s -w -X main.version={{version}}" -o bin/{{binary}} ./cmd/hello

# Build and run with arguments: just run gopher
run *args: build
    ./bin/{{binary}} {{args}}

# Everything CI runs
ci: vet test
```

```text
$ just
Available recipes:
    build     # Build bin/hello with version information
    ci        # Everything CI runs
    default   # List the recipes
    run *args # Build and run with arguments: just run gopher
    test      # Run the tests
    vet       # Run go vet
$ just run gopher
go build -trimpath -ldflags "-s -w -X main.version=v0.1.0" -o bin/hello ./cmd/hello
./bin/hello gopher
hello, gopher
```

Recipes may be indented with spaces (consistently). Backticks run a shell command, and double braces insert a variable.

**Mage** (`go install github.com/magefile/mage@latest`) lets you write build tasks **in Go**. Each exported function in a file with the `mage` build tag is a target, and its doc comment is the help text:

```go
//go:build mage

// Build tasks for hello, written in Go. Run `mage -l` to list them.
package main

import (
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default is the target run by a plain `mage`.
var Default = Build

// Vet runs go vet.
func Vet() error { return sh.RunV("go", "vet", "./...") }

// Test runs the tests.
func Test() error { return sh.RunV("go", "test", "./...") }

// Build builds bin/hello with version information.
func Build() error {
	version, err := sh.Output("git", "describe", "--tags", "--always", "--dirty")
	if err != nil {
		version = "dev"
	}
	ldflags := "-s -w -X main.version=" + version
	return sh.RunV("go", "build", "-trimpath", "-ldflags", ldflags, "-o", "bin/hello", "./cmd/hello")
}

// CI runs vet and the tests, then builds.
func CI() {
	mg.SerialDeps(Vet, Test)
	mg.Deps(Build)
}
```

```text
$ mage -l
Build tasks for hello, written in Go. Run 'mage -l' to list them.

Targets:
  build*    builds bin/hello with version information.
  ci        runs vet and the tests, then builds.
  test      runs the tests.
  vet       runs go vet.

* default target
$ mage -v build
Running target: Build
exec: git "describe" "--tags" "--always" "--dirty"
exec: go "build" "-trimpath" "-ldflags" "-s -w -X main.version=v0.1.0-dirty" "-o" "bin/hello" "./cmd/hello"
```

- `//go:build mage` keeps the file out of your normal build; `mage` compiles and caches it.
- The magefile imports `github.com/magefile/mage`, so it is a **dependency in your go.mod**. Adding it made the working tree "dirty", which is why the version became `v0.1.0-dirty`: `--dirty` marks builds from uncommitted changes, as intended.
- `mg.Deps` runs dependencies in **parallel**, once each; `mg.SerialDeps` runs them in order.
- Errors are ordinary Go errors; a returned error fails the target with exit code 1.

**Plain scripts** (`scripts/test.sh`) or **`go run ./internal/tools/build`** are fine for small projects: no extra tool at all, and `go run` works on every platform.

| | make | Task | just | Mage | scripts |
| --- | --- | --- | --- | --- | --- |
| Install needed | Usually preinstalled on Linux/macOS | Go or binary | Binary | Go | No |
| Windows | Needs extra setup | Native | Native | Native | `.sh` needs bash |
| Language | Make + shell | YAML + shell | Make-like + shell | Go | shell |
| Skip work when unchanged | File timestamps | Checksums (`sources`) | No | `target.Path` helpers | Manual |
| Recipe arguments | `VAR=value` | `CLI_ARGS`, vars | Real parameters | Function arguments | `$1` |
| Best for | The default everybody knows | Cross-platform teams | Simple command menus | Complex logic, Go-only teams | Tiny projects |

Whatever you choose: keep the **names** conventional (`test`, `lint`, `build`, `ci`), make `help` the default, and make CI call the same target developers use.

### 8.7 CI calls the same targets

```yaml
name: ci
on: [push, pull_request]
jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0         # full history, so git describe finds tags
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: make ci
      - run: make race
      - run: make vuln
      - run: make build
```

- `go-version-file: go.mod` uses the `go` / `toolchain` line, so CI and developers use the same Go.
- `fetch-depth: 0` matters: shallow clones have no tags, so `git describe` would print just a commit hash.
- `setup-go` caches the module and build caches by default, so `go tool staticcheck` is only compiled on the first run.
- Run `make race` separately: the race detector needs cgo and is several times slower, and you want its failure reported on its own.

### 8.8 Edge cases

| Problem | Cause and fix |
| --- | --- |
| `missing separator` | Spaces instead of a tab in a recipe |
| `make: 'test' is up to date.` | Missing `.PHONY` and a file or folder named `test` exists |
| Version shows only a hash | No tags reachable (shallow CI clone, or no tag yet); use `fetch-depth: 0` or tag a release |
| Version ends in `-dirty` | Uncommitted changes, or build output not in `.gitignore` |
| `-X` value not applied | Wrong symbol name, variable is a `const`, or it is not a `string` |
| `make` on Windows fails | No GNU make or no POSIX shell: use WSL, Task, just or Mage |
| `go tool staticcheck` very slow the first time | It is compiling the tool; cached afterwards (cache it in CI too) |
| Cross-compiling with cgo fails | `CGO_ENABLED=1` needs a C cross-compiler for each target; keep `CGO_ENABLED=0` unless you need cgo |
| `make -j` runs `ci` steps out of order | Prerequisites are parallel under `-j`; use sub-makes or `.NOTPARALLEL` if order matters |
| Stripped binary cannot be debugged | `-s -w` removes symbol and DWARF tables (smaller files, no Delve). Use it for releases, not for `dlv exec` (section 6.8) |

### 8.9 Practice

1. Add the Makefile from 8.2 to one of your projects. Which targets did you change, and why?
2. Add a `generate` target that runs `go generate ./...` and make `build` depend on it.
3. Pin `staticcheck` with `go get -tool`, delete your globally installed copy from `~/go/bin`, and confirm `make lint` still works.
4. Create a file named `test` in the project root, remove `test` from `.PHONY`, and run `make test`. Explain the output. Then restore `.PHONY`.
5. Write the same `ci` target in Task or just and compare the two files. Which one would your team read more easily?

---

## 9. Quick reference

| You want to... | Do |
| --- | --- |
| Format code | `gofmt -s -w .` or `goimports -w -local example.com/mod .`; usually on save in the editor |
| Fail CI on unformatted code | `test -z "$(gofmt -s -l .)"` or `golangci-lint fmt --diff ./...` |
| Mechanical rewrite | `gofmt -r 'pattern -> replacement' -d .` |
| Find bugs that compile | `go vet ./...` (a subset also runs inside `go test`) |
| Extra vet analyzers | `go vet -vettool=$(which shadow) ./...` |
| Deeper static analysis | `staticcheck ./...`; `staticcheck -explain SA1019`; configure in `staticcheck.conf` |
| Many linters at once | `golangci-lint run ./...` with a v2 `.golangci.yml`; `config verify`; `--fix`; `--new-from-rev=origin/main` |
| Silence a finding | `//nolint:lintername // reason` (golangci-lint), `//lint:ignore SA1019 reason` (staticcheck) |
| Modernise code | `go fix -diff ./...`, then `go fix ./...` (Go 1.26+); one fixer: `go fix -rangeint ./...` |
| Migrate callers of a renamed API | `//go:fix inline` on the old function or constant; users run `go fix` |
| Navigate | gopls: definition, references, implementation, call hierarchy, workspace symbols |
| Refactor safely | gopls rename (F2), extract function/variable, inline call, remove unused parameter, implement interface |
| Inlay hints, code lenses | `"hints"` and `"codelenses"` in the `gopls` editor settings |
| Debug a program | `dlv debug ./cmd/app -- args`; `break`, `condition`, `continue`, `next`, `step`, `stepout`, `print`, `locals`, `bt`, `goroutines` |
| Debug a test | `dlv test ./pkg -- -test.run TestName` |
| Debug a binary or a running process | `go build -gcflags='all=-N -l'` + `dlv exec`; `dlv attach PID`; `dlv core bin core` |
| Remote / container debugging | `dlv exec bin --headless --listen=127.0.0.1:2345 --api-version=2`; `dlv connect` or editor attach |
| Print calls without a debugger session | `dlv trace ./cmd/app 'regexp'` |
| Known vulnerabilities | `govulncheck ./...` (exit 3 = found); `-show verbose`; `-mode binary bin`; `-format sarif` |
| Verify module cache | `go mod verify` |
| Check tidiness in CI | `go mod tidy -diff` (Go 1.23+) |
| Private modules | `go env -w GOPRIVATE='corp.example.com/*'` |
| What is inside a binary | `go version -m bin`; `debug.ReadBuildInfo()` at run time |
| Stamp a version | `go build -ldflags "-X main.version=$(git describe --tags --always --dirty)"` |
| Pin project tools | `go get -tool pkg@version`; `go tool name`; `go get tool` to upgrade |
| One command menu | Makefile with `.PHONY`, `help` as default goal, `ci` target; or Task, just, Mage |

| Version | Tooling feature used in this topic |
| --- | --- |
| Go 1.10 | `go vet` runs automatically in `go test` (a high-confidence subset) |
| Go 1.13 | Module proxy and checksum database on by default (`proxy.golang.org`, `sum.golang.org`); `GOPRIVATE` |
| Go 1.16 | `-mod=readonly` is the default for build commands |
| Go 1.18 | VCS information stamped into binaries (`vcs.revision`, `vcs.modified`); `go version -m` shows it |
| Go 1.21 | `go` line is a minimum requirement; `toolchain` line and `GOTOOLCHAIN` automatic toolchain downloads |
| Go 1.23 | `go mod tidy -diff` |
| Go 1.24 | `tool` directive in `go.mod`, `go get -tool`, `go tool name`; main module version from the VCS tag; `GOAUTH`; vet `tests` and `printf` checks for non-constant format strings |
| Go 1.25 | vet `waitgroup` and `hostport` analyzers; GOMAXPROCS updater goroutine visible in Delve |
| Go 1.26 | `go fix` rewritten around modernizers and `//go:fix inline`; `pprof -http` opens the flame graph |
| Go 1.27 | New modernizers `atomictypes`, `embedlit`, `slicesbackward`, `unsafefuncs` (`fmtappendf` removed, `waitgroup` renamed `waitgroupgo`); vet `printf` reports `%w` with a pointer to an error type; `go test` runs the `stdversion` check; gofmt alignment fix; goroutine labels in tracebacks |

---

## 10. Common mistakes and gotchas

1. **Arguing about formatting** instead of running `gofmt` on save. Settle it once with a CI check.
2. **Running gofmt but not goimports** (or the reverse), so imports flip between grouping styles. Pick one formatter configuration, with the same `-local` prefix in the editor, goimports and golangci-lint.
3. **Thinking `go test` runs all of vet.** It runs a small high-confidence subset; run `go vet ./...` in CI too.
4. **Ignoring vet's `copylocks`, `lostcancel` or `printf` reports** as style issues. They are real bugs.
5. **Using `-vettool` and expecting the standard analyzers too.** `-vettool` replaces them; run plain `go vet` separately.
6. **Bare `//nolint` without a linter name or reason**, which hides future findings. Enable `nolintlint`.
7. **Unpinned linter versions**, so CI breaks on a new release, or reports differ between developers and CI.
8. **Trusting golangci-lint's defaults in CI**: `uniq-by-line` and the per-linter limits can hide real issues.
9. **Enabling every linter** on an existing project, getting 5,000 issues, and turning them all off again. Add linters gradually, or use `--new-from-rev`.
10. **Running `go fix` on a dirty working tree** and mixing its diff with your own changes.
11. **Expecting `go fix` to modernise beyond your `go` line.** Fixes only use features your `go.mod` version allows.
12. **Renaming with search and replace** instead of gopls, which renames by type information and also updates implementing methods.
13. **Opening a parent directory with many modules in the editor**, then concluding gopls is broken. Open the module or use `go.work`.
14. **Debugging an optimised binary** and being confused by "optimized away" variables or skipped lines.
15. **`dlv attach` on a production server**: it stops the whole process while you type.
16. **Exposing a headless Delve on `0.0.0.0`**: anyone who reaches the port can run code in your process.
17. **Forgetting `--` before program or test arguments** (`dlv test ./pkg -- -test.run X`) or the `-test.` prefix.
18. **Treating govulncheck's package and module results as urgent** (or ignoring its symbol results because they look like the others). Read the level.
19. **Scanning only on pull requests.** New advisories arrive for unchanged code; run govulncheck on a schedule.
20. **Disabling `GOSUMDB` globally** to make private modules work. Set `GOPRIVATE` instead.
21. **Not committing `go.sum`**, or editing it by hand. It is your record of exactly which code you built.
22. **Spaces instead of tabs in a Makefile**, missing `.PHONY`, or `cd` on one recipe line expected to affect the next.
23. **A Makefile that reimplements dependency tracking** that `go build` already does better.
24. **Shallow CI clones** that make `git describe` versions useless, or release binaries built from a dirty tree.
25. **Installing tools with `@latest` in CI.** Pin them with the `tool` directive or explicit versions.

## 11. Summary

- **gofmt** gives every Go file the same layout; `-s` simplifies, `-r` rewrites, `-l`/`-d` check without changing. **goimports** also adds, removes and groups imports. Format on save and check in CI.
- **go vet** finds bugs that compile: wrong printf verbs, copied locks, lost cancels, unreachable code, bad struct tags, unkeyed fields, misuse of `sync.WaitGroup`, and more. A subset runs in `go test`; `-vettool` adds analyzers such as `shadow`. Since Go 1.27 `go test` also reports APIs newer than your `go` line.
- **staticcheck** adds hundreds of precise checks (SA bugs, S simplifications, ST style, QF quick fixes) and explains each one. **golangci-lint v2** runs many linters and formatters from one versioned config; pin its version and turn off the output limits in CI.
- **go fix** (Go 1.26+) applies **modernizers** that move code to newer idioms allowed by your `go` line, and performs `//go:fix inline` API migrations that library authors annotate. Review the diff and commit it separately.
- **gopls** powers every editor: type-aware navigation (definition, implementation, call hierarchy), safe rename, extract and inline refactorings, quick fixes, hints, code lenses, vulnerability checks and compiler optimisation details, all configured under the `gopls` settings key.
- **Delve** debugs programs, tests, binaries, live processes and core dumps. Conditional breakpoints, breakpoint actions, watchpoints, `stepout` return values, goroutine grouping and `dlv trace` answer questions without editing code. Debug unoptimised builds, and never expose a headless server.
- **Supply-chain security** is built in: `go.sum` and the checksum database make every download verifiable, the module proxy keeps versions immutable, `GOPRIVATE` keeps private modules private, binaries carry their own dependency list, and **govulncheck** reports the known vulnerabilities your code actually reaches.
- **Makefiles and task runners** turn the project's commands into a shared menu that developers and CI both use. Pin tools with the `tool` directive (Go 1.24+), stamp versions with `-ldflags -X`, and keep CI calling the same targets.

## 12. Practice questions

1. Your team's pull requests are full of whitespace and import-order changes. Design the full fix: editor settings, formatter flags, the CI check, and how you handle the one-time reformat commit.
2. Explain, for each of these vet analyzers, a bug it catches and why the compiler accepts the code: `printf`, `copylocks`, `lostcancel`, `loopclosure` (and why it is quiet with `go 1.22` or later), `structtag`, `waitgroup`.
3. What is the difference between `go vet -vettool=shadow ./...` and `go vet ./...`? How do you run both in CI?
4. Write a `.golangci.yml` (v2) for a new service: which linters do you enable, which settings do you change from the defaults for CI, and how do you exclude generated code?
5. A library you maintain renames `Client.Do` to `Client.Send`. Show how `//go:fix inline` lets users migrate, and explain what happens to users who never run `go fix`.
6. Your `go.mod` says `go 1.21`. Which `go fix` modernizers will **not** apply, and what happens to them when you raise the line to `go 1.27`?
7. Using gopls only, find every type in your project that implements `io.Writer`, then rename one of its methods. What does gopls refuse or change automatically, and why?
8. A test fails only when run with `-count=100`. How do you use Delve with a conditional breakpoint or `-hitcount` to stop on the failing iteration?
9. A server is stuck: requests hang and CPU is idle. Describe how you would use `dlv attach` (on a staging copy) and `goroutines -group userloc` to find the deadlock, and why you would not do this on the production instance.
10. govulncheck reports one Symbol-level and three Package-level vulnerabilities. Which do you fix first, how, and what do you do if no fixed version exists yet?
11. Explain what protects you if someone force-pushes a modified `v1.2.3` tag of a dependency, and what goes wrong if a developer sets `GOSUMDB=off` to "fix" a private-module error. What is the correct fix?
12. Given a deployed binary and nothing else, how do you find which Go version, which dependency versions and which git commit it was built from?
13. Write a Makefile (or Taskfile) with `help`, `fmt-check`, `lint`, `test`, `race`, `vuln`, `build` and `ci` targets, tools pinned in `go.mod`, and a version stamped from git. Then write the CI workflow that uses it.
14. Compare make, Task, just and Mage for a team that develops on Windows, macOS and Linux. Which would you choose and why?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] Your editor formats and organises imports on save, and CI fails on unformatted code.
- [ ] You can read and act on `go vet`, staticcheck and golangci-lint findings, and configure golangci-lint v2 for a project.
- [ ] You can modernise a codebase with `go fix` and migrate an API with `//go:fix inline`.
- [ ] You navigate and refactor with gopls instead of text search.
- [ ] You can debug a program, a test and a stuck process with Delve.
- [ ] You run govulncheck in CI, understand `go.sum`, the checksum database and `GOPRIVATE`, and can inspect a binary with `go version -m`.
- [ ] Your project has one command menu (Makefile or task runner) with pinned tools, used by developers and CI alike.

---

[← 07.performance](../07.performance/README.md) | [↑ 03.pro](../README.md) | [09.idiomatic-go →](../09.idiomatic-go/README.md)
