# The Go command

> **Level:** Beginner · **Lessons:** 3 · Part of [00.introduction](../README.md)
>
> All commands are tested with **Go 1.27** (go1.27.5). Timings and hashes will differ on your machine; everything else should match.

## Goal

Know the `go` command well enough to use it without thinking: build, run and install programs from your own code or straight from the internet, keep code formatted, catch bugs with `go vet`, modernise old code with `go fix`, read documentation with `go doc`, inspect and change settings with `go env`, and understand the build and test caches that make Go builds fast.

## Contents

- [Quick reference](#quick-reference)
  - [All the `go` sub-commands](#all-the-go-sub-commands)
- [1. go build, go run and go install](#1-go-build-go-run-and-go-install)
  - [1.1 Three commands, one job each](#11-three-commands-one-job-each)
  - [1.2 Packages and patterns: what the commands act on](#12-packages-and-patterns-what-the-commands-act-on)
  - [1.3 `go install` inside your module](#13-go-install-inside-your-module)
  - [1.4 `go install` a program from the internet](#14-go-install-a-program-from-the-internet)
  - [1.5 `go run pkg@version`: run a tool without installing it](#15-go-run-pkgversion-run-a-tool-without-installing-it)
  - [1.6 Build flags shared by all commands](#16-build-flags-shared-by-all-commands)
  - [1.7 `go clean`](#17-go-clean)
  - [1.8 `go tool` and tools as dependencies (Go 1.24+)](#18-go-tool-and-tools-as-dependencies-go-124)
  - [1.9 Common mistakes](#19-common-mistakes)
  - [1.10 Practice](#110-practice)
- [2. go fmt, go vet and go doc](#2-go-fmt-go-vet-and-go-doc)
  - [2.1 Three tools, three questions](#21-three-tools-three-questions)
  - [2.2 `gofmt`: one style for all Go code](#22-gofmt-one-style-for-all-go-code)
  - [2.3 `go vet`: bugs the compiler cannot see](#23-go-vet-bugs-the-compiler-cannot-see)
  - [2.4 `go fix`: bring old code up to date (Go 1.26+)](#24-go-fix-bring-old-code-up-to-date-go-126)
  - [2.5 `go doc`: documentation in the terminal](#25-go-doc-documentation-in-the-terminal)
  - [2.6 Common mistakes](#26-common-mistakes)
  - [2.7 Practice](#27-practice)
- [3. go env and the build cache](#3-go-env-and-the-build-cache)
  - [3.1 `go env`](#31-go-env)
  - [3.2 The build cache: why the second build is instant](#32-the-build-cache-why-the-second-build-is-instant)
  - [3.3 The test cache](#33-the-test-cache)
  - [3.4 Disk usage and cleaning](#34-disk-usage-and-cleaning)
  - [3.5 Common mistakes](#35-common-mistakes)
  - [3.6 Practice](#36-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Command |
| --- | --- |
| List all go commands | `go help` |
| Help for one command | `go help build`, `go help install`, ... |
| Build / run / install the package here | `go build` / `go run .` / `go install` |
| Install a tool from the internet | `go install golang.org/x/tools/gopls@latest` |
| Run a tool without installing it | `go run golang.org/x/example/hello@latest` |
| Check that everything compiles | `go build ./...` |
| Format all code | `go fmt ./...` (or `gofmt -w .`) |
| List files that are not formatted | `gofmt -l .` |
| Find likely bugs | `go vet ./...` |
| Modernise code to current idioms | `go fix -diff ./...`, then `go fix ./...` |
| Read docs of a function | `go doc strings.Cut` |
| Show one setting | `go env GOPATH` |
| Change a setting permanently | `go env -w GOBIN=$HOME/bin` (undo: `go env -u GOBIN`) |
| List packages in the module | `go list ./...` |
| Force tests to run again | `go test -count=1 ./...` |
| Delete the build cache | `go clean -cache` |
| Delete the test cache only | `go clean -testcache` |

### All the `go` sub-commands

```console
$ go help
Go is a tool for managing Go source code.

Usage:

	go <command> [arguments]

The commands are:

	bug         start a bug report
	build       compile packages and dependencies
	clean       remove object files and cached files
	doc         show documentation for package or symbol
	env         print Go environment information
	fix         apply fixes suggested by static checkers
	fmt         gofmt (reformat) package sources
	generate    generate Go files by processing source
	get         add dependencies to current module and install them
	install     compile and install packages and dependencies
	list        list packages or modules
	mod         module maintenance
	run         compile and run Go program
	telemetry   manage telemetry data and settings
	test        test packages
	tool        run specified go tool
	version     print Go version
	vet         report likely mistakes in packages
	work        workspace maintenance
```

| Command | Taught in |
| --- | --- |
| `build`, `run`, `install`, `clean`, `list` | this topic, section 1 (and [go run vs go build](../04.first-program/README.md#2-go-run-vs-go-build)) |
| `fmt`, `vet`, `fix`, `doc` | this topic, section 2 (and [Reading the docs](../07.reading-the-docs/README.md)) |
| `env`, the caches, `version` | this topic, section 3 (and [GOROOT, GOPATH, GOBIN and GOCACHE](../03.setup/README.md#4-goroot-gopath-gobin-and-gocache)) |
| `mod`, `get` | [Modules first look](../06.modules-first-look/README.md), then `02.advanced/08.modules-in-depth` |
| `test` | `01.basics/16.testing-basics`, `02.advanced/07.advanced-testing` |
| `tool` | section 1.8 below, and `03.pro/08.tooling` |
| `generate`, `work`, `bug`, `telemetry` | `03.pro/08.tooling`, `02.advanced/08.modules-in-depth`, [Install Go](../03.setup/README.md#112-telemetry-what-it-is-and-how-to-control-it) |

---

## 1. go build, go run and go install

### 1.1 Three commands, one job each

All three compile a program. They differ in what happens to the result:

| Command | Compiles | Result goes to | Runs it |
| --- | --- | --- | --- |
| `go build` | yes | the current folder (or `-o`) | no |
| `go run` | yes | the build cache (hidden) | **yes** |
| `go install` | yes | **`GOBIN`** (default `$(go env GOPATH)/bin`) | no |

[go run vs go build](../04.first-program/README.md#2-go-run-vs-go-build) covered `go build` and `go run` in depth: output names, arguments, cross-compiling, build flags and version stamping. This section adds **package patterns**, **`go install`**, **remote programs** and **`go list`**.

### 1.2 Packages and patterns: what the commands act on

Most `go` commands take a list of **packages**. You name them in several ways:

| Pattern | Means | Example |
| --- | --- | --- |
| (nothing) | the package in the current folder | `go build` |
| `.` | the package in the current folder | `go vet .` |
| `./path` | the package in that folder (relative paths need `./`) | `go run ./cmd/server` |
| `./...` | this folder and **all** folders below it | `go test ./...` |
| `./cmd/...` | every package under `cmd` | `go build ./cmd/...` |
| `example.com/app/store` | a package by import path | `go doc example.com/app/store` |
| `std` | the whole standard library | `go list std` |
| `all` | every package your module uses, including dependencies | `go list all` |

Things `./...` skips automatically: folders named `testdata`, folders whose names begin with `.` or `_`, and folders that contain their own `go.mod` (they are separate modules).

`go list` shows what a pattern matches without building anything:

```console
$ go list ./...
example.com/c
$ go list std | wc -l
384
$ go list -f '{{.Name}} {{.ImportPath}} {{.GoFiles}}' .
main example.com/c [main.go]
$ go list -m              # the current module
example.com/c
```

`-f` takes a template, so `go list` can answer almost any question about your code ("which files", "which imports", "which packages are tests"). You will use it more in `03.pro/08.tooling`.

> **Edge case: `go build path/to/dir` without `./`.** A path without `./` is treated as an **import path**, not a folder. `go build cmd/server` looks for a standard library package called `cmd/server`, and fails. Write `go build ./cmd/server`.

### 1.3 `go install` inside your module

Run inside your module, `go install` builds the main package(s) you name and copies the executables to `GOBIN`:

```console
$ cd ~/code/greet
$ go install .
$ ls "$(go env GOPATH)/bin"
greet
$ greet -name Gopher            # works from any folder, if GOPATH/bin is on PATH
hello, Gopher
```

| Detail | Behaviour |
| --- | --- |
| Name of the executable | Last element of the package path (`example.com/tools/greet` → `greet`), plus `.exe` on Windows |
| Non-main packages | Compiled (and cached) but nothing is installed |
| Standard library packages (`go install fmt`) | Does nothing visible, succeeds |
| Re-running after a change | Overwrites the old executable |
| `GOBIN` set | Installs there instead (see [GOBIN](../03.setup/README.md#44-gobin-where-go-install-puts-programs)) |
| Cross-compiling (`GOOS=windows`) | Goes to `GOPATH/bin/windows_amd64/`; refused if `GOBIN` is set |

### 1.4 `go install` a program from the internet

The most common use of `go install` is installing **tools**. Add `@version` to the import path of the program:

```console
$ go install golang.org/x/example/hello@latest
go: downloading golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
$ hello
Hello, world!
$ hello -h
usage: hello [options] [name]
  -g greeting
    	Greet with greeting (default "Hello")
  -r	Greet in reverse
```

The `@` part is a **version query**:

| Query | Meaning |
| --- | --- |
| `@latest` | The latest release (highest tag like `v1.4.2`). If the module has no tags, the latest commit |
| `@v1.4.2` | Exactly that version |
| `@v1.4` | The latest `v1.4.x` |
| `@v1` | The latest `v1.x.x` |
| `@master`, `@main` | The latest commit on that branch |
| `@7f05d217` | A specific commit |

How it works: with `@version`, `go install` works **outside of any module**, even if you are inside one. It downloads the program's module at that version, builds it with **its own `go.mod`** (ignoring yours), and installs it. Your project's `go.mod` is **never changed**.

> **Edge cases of `go install pkg@version`.**
>
> - **No version, outside a module:**
>   ```text
>   go: 'go install' requires a version when current directory is not in a module
>   	Try 'go install golang.org/x/example/hello@latest' to install the latest version
>   ```
> - **No version, inside a module** that does not depend on it:
>   ```text
>   no required module provides package golang.org/x/example/hello; to add it:
>   	go get golang.org/x/example/hello
>   ```
>   Without `@version`, `go install` uses **your** module's dependencies. Add `@latest` instead of following that advice, unless you really want the tool in your `go.mod` (section 1.8).
> - **Not a main package:**
>   ```text
>   package golang.org/x/example/hello/reverse is not a main package
>   ```
> - **The program's `go.mod` uses `replace` or `exclude`:** `go install pkg@version` refuses it, because those directives only apply when that module is the main module. The tool's authors must fix it; or clone the repository and run `go install .` inside it.
> - **The program needs a newer Go:** with `GOTOOLCHAIN=auto` (the default), a newer toolchain is downloaded and used automatically ([Multiple versions and toolchains](../03.setup/README.md#2-multiple-versions-and-toolchains)).
> - **Which version did I install?** `go version -m $(which hello)` shows the module and version.

### 1.5 `go run pkg@version`: run a tool without installing it

Since Go 1.17, `go run` accepts a version too. The program is built (and cached), then run, and nothing is installed:

```console
$ go run golang.org/x/example/hello@latest -g Hi Gopher
Hi, Gopher!
```

Handy for tools you use once, or to pin an exact tool version in a script or a `//go:generate` line, so everyone runs the same one.

### 1.6 Build flags shared by all commands

`build`, `run`, `install`, `test`, `vet`, `list` and others accept the same **build flags**. The ones you will use most:

| Flag | Meaning |
| --- | --- |
| `-o file` | Output file (`build`) |
| `-v` | Print package names as they are built |
| `-x` | Print every command executed |
| `-n` | Print the commands but don't run them |
| `-race` | Enable the data-race detector |
| `-tags a,b` | Enable build tags (files with `//go:build a`) |
| `-trimpath` | Remove local paths from the binary |
| `-ldflags '...'` | Flags for the linker (`-s -w`, `-X main.version=...`) |
| `-gcflags '...'` | Flags for the compiler (`-m` to see escape analysis, in `03.pro/02.memory`) |
| `-C dir` | Change to `dir` first. **Must be the first flag** |
| `-a` | Rebuild everything, ignoring the cache |
| `-mod=mod/readonly/vendor` | How to treat `go.mod` (taught in `02.advanced/08.modules-in-depth`) |
| `-p n` | How many builds to run in parallel (default: number of CPUs) |

Put flags you always want in `GOFLAGS` (for example `go env -w GOFLAGS=-trimpath`).

### 1.7 `go clean`

```console
$ go build && ls
c  go.mod  main.go  main_test.go
$ go clean && ls          # removes the executable that `go build` wrote here
go.mod  main.go  main_test.go
```

| Command | Deletes |
| --- | --- |
| `go clean` | Build output in the current folder (like the executable) |
| `go clean -i` | Also the installed executable in `GOBIN` |
| `go clean -cache` | The whole build cache |
| `go clean -testcache` | Cached test results only |
| `go clean -fuzzcache` | Cached fuzzing inputs |
| `go clean -modcache` | Every downloaded module **and every downloaded toolchain** |
| `go clean -n -cache` | Shows what it would delete, without deleting |

### 1.8 `go tool` and tools as dependencies (Go 1.24+)

`go tool` runs the low-level programs that ship with Go (`go tool compile`, `go tool link`, `go tool pprof`, `go tool trace`, `go tool dist`, `go tool fix`, ...). Run `go tool` with no arguments to list them.

Since **Go 1.24**, a module can also record **tools it depends on** in `go.mod` with a `tool` line, so everyone working on the project uses the same version:

```console
$ go get -tool golang.org/x/example/hello@latest
go: added golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
$ go tool hello
Hello, world!
$ go tool | tail -1
hello (golang.org/x/example/hello)
```

`go.mod` gained:

```text
tool golang.org/x/example/hello
```

This replaces the old `tools.go` file trick you may see in older projects. Remove a tool with `go get -tool golang.org/x/example/hello@none`. More in `02.advanced/08.modules-in-depth`.

### 1.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go get` to install a program | Since Go 1.17 `go get` only manages dependencies. Use `go install pkg@latest` |
| `go install pkg` (no version) for a tool | `go install pkg@latest` |
| `go build cmd/server` | `go build ./cmd/server` |
| Installed tool "not found" | Add `$(go env GOPATH)/bin` to `PATH` |
| Running `go build ./...` and looking for binaries | It writes none when there are several main packages. Use `-o bin/` |
| Putting `-C dir` after other flags | `-C` must be first: `go build -C ./app -o app .` |
| Thinking `go install pkg@version` changes `go.mod` | It never touches your module |

### 1.10 Practice

1. Install `golang.org/x/example/hello@latest`, run it with `-g Hey`, and find its version with `go version -m`.
2. Run the same program with `go run ...@latest` without installing.
3. In your practice module, run `go list ./...`, `go list -m` and `go list std | wc -l`.
4. Create `cmd/a/main.go` and `cmd/b/main.go`, then run `go install ./cmd/...`. What appears in `GOBIN`?
5. Add a tool to your module with `go get -tool`, run it with `go tool`, then remove it.
6. Try `go install golang.org/x/example/hello/reverse@latest`. Read the error and explain it.

---

## 2. go fmt, go vet and go doc

### 2.1 Three tools, three questions

| Tool | Question it answers | Changes your code? |
| --- | --- | --- |
| `gofmt` / `go fmt` | "Is this code laid out the standard way?" | yes (rewrites the layout) |
| `go vet` | "Does this code compile but probably have a bug?" | no (reports only) |
| `go fix` | "Can this code use newer, simpler idioms?" | yes (when you ask) |
| `go doc` | "What does this function/type/package do?" | no |

Run them often. A good habit before calling any change "done": `go fmt ./... && go vet ./... && go test ./...`.

### 2.2 `gofmt`: one style for all Go code

Go has **one** official layout, defined by a program, not by a style guide. There are no options to argue about. Almost all Go code in the world is formatted by `gofmt`, which means every code base looks familiar.

Messy but valid code:

```go
package main
import "fmt"
func   ugly( a int,b int )int{
if a>b {return a}
    return b }
var _ = fmt.Sprint
```

```console
$ gofmt -l .              # list files whose formatting differs
ugly.go
$ gofmt -d ugly.go        # show the changes as a diff
diff ugly.go.orig ugly.go
--- ugly.go.orig
+++ ugly.go
@@ -1,6 +1,12 @@
 package main
+
 import "fmt"
-func   ugly( a int,b int )int{
-if a>b {return a}
-    return b }
+
+func ugly(a int, b int) int {
+	if a > b {
+		return a
+	}
+	return b
+}
+
 var _ = fmt.Sprint
$ go fmt ./...            # rewrite every package; prints the files it changed
ugly.go
```

The result:

```go
package main

import "fmt"

func ugly(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

var _ = fmt.Sprint
```

| Command | What it does |
| --- | --- |
| `gofmt file.go` | Prints the formatted file; does not change it |
| `gofmt -w file.go` or `gofmt -w .` | Rewrites files in place |
| `gofmt -l .` | Lists files that need formatting (prints nothing if all are fine). Perfect for CI |
| `gofmt -d .` | Shows a diff |
| `gofmt -s` | Also **simplifies** code (see below) |
| `gofmt -r 'a[b:len(a)] -> a[b:]'` | Rewrites code using a pattern |
| `go fmt ./...` | Runs `gofmt -l -w` on the files of the named **packages** |

What `gofmt` decides for you:

- **Tabs** for indentation, **spaces** for alignment.
- Spaces around binary operators, depending on precedence (`a*b + c`).
- Braces placement, blank lines between declarations, one statement per line.
- Alignment of comments and struct fields in columns.
- Sorted imports inside each group (groups are separated by blank lines).

`gofmt -s` simplifies, for example, composite literals and unused range variables:

```console
$ gofmt -s -d simp.go
-var s = []struct{a int}{struct{a int}{1}}
-func f(){ for i, _ := range s { _ = i } }
+var s = []struct{ a int }{{1}}
+
+func f() {
+	for i := range s {
+		_ = i
+	}
+}
```

> **Edge cases of formatting.**
> - `gofmt` only formats code that **parses**. With a syntax error, it prints the error and changes nothing.
> - `gofmt` does not wrap long lines and does not remove unused imports. **`goimports`** (`go install golang.org/x/tools/cmd/goimports@latest`) is `gofmt` + add/remove imports; gopls does the same on save.
> - **Go 1.27** fixed a column-alignment bug, so running Go 1.27's `gofmt` on code formatted by older versions can produce a few whitespace-only changes. That's expected; commit them once.
> - Generated files (starting with `// Code generated ... DO NOT EDIT.`) are still formatted by `gofmt`, but tools like linters skip them.
> - CI check that fails if anything is unformatted: `test -z "$(gofmt -l .)"`.

### 2.3 `go vet`: bugs the compiler cannot see

The compiler checks that code is **legal**. `go vet` checks whether legal code **looks wrong**. Every program below compiles and runs, but each marked line is almost certainly a bug:

```go
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

func show(c Counter) { fmt.Println(c.n) } // copies the mutex

func main() {
	name := "Gopher"
	age := 13
	fmt.Printf("%d is %s years old\n", name, age) // arguments swapped
	fmt.Println("done\n")                          // double newline
	x := 10
	x = x // does nothing
	var c Counter
	show(c)
	if age == age { // always true
		fmt.Printf("missing arg %s\n") // no argument for %s
	}
}
```

Output of `go run .`. Look at the garbage it prints:

```text
%!d(string=Gopher) is %!s(int=13) years old
done

0
missing arg %!s(MISSING)
```

`go vet` finds the problems before they reach users:

```console
$ go vet ./...
# example.com/vet
./main.go:21:2: self-assignment of x
./main.go:13:13: show passes lock by value: example.com/vet.Counter contains sync.Mutex
./main.go:23:7: call of show copies lock value: example.com/vet.Counter contains sync.Mutex
./main.go:18:14: fmt.Printf format %d has arg name of wrong type string
./main.go:19:2: fmt.Println arg list ends with redundant newline
./main.go:25:27: fmt.Printf format %s reads arg #1, but call has 0 args
$ echo $?
1
```

`go vet` exits with status 1 when it finds something, so CI can fail the build. (The `age == age` comparison is not a `vet` check; gopls and staticcheck report it in your editor.)

The most useful analyzers `go vet` runs by default:

| Analyzer | Catches |
| --- | --- |
| `printf` | Wrong `Printf` verbs, wrong number of arguments, `Println` with format verbs, and (Go 1.27) `%w` given a pointer to an error type |
| `copylocks` | Copying a `sync.Mutex` (or a struct containing one) |
| `loopclosure` | Goroutines capturing loop variables (for modules before Go 1.22) |
| `lostcancel` | Forgetting to call the `cancel` of a `context.WithCancel` |
| `unreachable` | Code after a `return` or `panic` |
| `assign` | `x = x` |
| `bools` | `a == b \|\| a == b`, `x != 1 \|\| x != 2` |
| `structtag` | Malformed struct tags like `json:name` |
| `httpresponse` | Using an HTTP response before checking the error |
| `unusedresult` | Calling functions like `fmt.Sprintf` and ignoring the result |
| `stdmethods` | Methods like `String`, `Error`, `MarshalJSON` with the wrong signature |
| `tests` | Malformed test and example function names |
| `waitgroup` | `wg.Add(1)` called inside the new goroutine (Go 1.25) |
| `hostport` | `fmt.Sprintf("%s:%d", host, port)` instead of `net.JoinHostPort` (Go 1.25) |
| `stdversion` | Using a standard-library symbol newer than your `go.mod` version |

`go tool vet help` lists them all. You can turn one off (`go vet -printf=false ./...`) when it has a false positive, which is rare.

> **Edge cases of `go vet`.**
> - **`go test` runs a subset of vet automatically** (`atomic`, `bools`, `buildtag`, `directive`, `errorsas`, `ifaceassert`, `nilfunc`, `printf`, `stdversion` (added in Go 1.27), `stringintconv` and `tests`). A vet failure makes the test fail before it runs.
> - **`go run` and `go build` do not run vet.** That's why the program above runs and prints garbage.
> - vet reports **likely** bugs. It is designed to have almost no false positives, so treat every report as real until you have proven otherwise.

### 2.4 `go fix`: bring old code up to date (Go 1.26+)

Go keeps adding simpler ways to write common things. **`go fix`** (rebuilt in Go 1.26 on the same engine as `go vet`) rewrites code to use them. Each rewrite is called a **modernizer**, and none of them changes what the program does.

Old-style code:

```go
package main

import "fmt"

func describe(v interface{}) string {
	return fmt.Sprint(v)
}

func main() {
	for i := 0; i < 3; i++ {
		fmt.Println(describe(i))
	}
	a, b := 4, 7
	biggest := a
	if b > biggest {
		biggest = b
	}
	fmt.Println(biggest)
}
```

Output:

```text
0
1
2
7
```

Preview the fixes, then apply them:

```console
$ go fix -diff ./...
--- /home/you/fix/main.go (old)
+++ /home/you/fix/main.go (new)
@@ -2,18 +2,15 @@

 import "fmt"

-func describe(v interface{}) string {
+func describe(v any) string {
 	return fmt.Sprint(v)
 }

 func main() {
-	for i := 0; i < 3; i++ {
+	for i := range 3 {
 		fmt.Println(describe(i))
 	}
 	a, b := 4, 7
-	biggest := a
-	if b > biggest {
-		biggest = b
-	}
+	biggest := max(b, a)
 	fmt.Println(biggest)
 }
$ go fix ./...           # apply them
```

| Old idiom | `go fix` writes | Needs `go.mod` ≥ |
| --- | --- | --- |
| `interface{}` | `any` | 1.18 |
| `for i := 0; i < n; i++` (when `i` is not changed) | `for i := range n` | 1.22 |
| `if b > m { m = b }` | `m = max(m, b)` | 1.21 |
| loops searching a slice | `slices.Contains`, `slices.Index` | 1.21 |
| `strings.Index` + slicing | `strings.Cut` | 1.18 |
| `wg.Add(1); go func(){ defer wg.Done(); ... }()` | `wg.Go(func(){ ... })` (`waitgroupgo`, renamed in 1.27) | 1.25 |
| `atomic.AddInt64(&n, 1)` on a plain field | `atomic.Int64` (`atomictypes`, Go 1.27) | 1.19 |

> **Edge cases of `go fix`.**
> - It only uses features allowed by your module's `go` line. A module at `go 1.20` will not get `range n`.
> - `-diff` exits with status 1 when there are changes, which makes it usable as a CI check.
> - Before Go 1.26, `go fix` was an old tool that fixed pre-Go-1 APIs; tutorials that mention it are about something else.
> - `go tool fix help` lists the fixers; `go tool fix help <name>` explains one.

### 2.5 `go doc`: documentation in the terminal

`go doc` prints the documentation of any package, function, type or method, offline, in a second:

```console
$ go doc strings.Cut
package strings // import "strings"

func Cut(s, sep string) (before, after string, found bool)
    Cut slices s around the first instance of sep, returning the text before and
    after sep. The found result reports whether sep appears in s. If sep does
    not appear in s, cut returns s, "", false.

$ go doc fmt Println
package fmt // import "fmt"

func Println(a ...any) (n int, err error)
    Println formats using the default formats for its operands and writes to
    standard output. Spaces are always added between operands and a newline
    is appended. It returns the number of bytes written and any write error
    encountered.
```

| Command | Shows |
| --- | --- |
| `go doc strings` | Package overview and the list of exported names |
| `go doc -short strings` | One line per exported name |
| `go doc strings.Builder` | A type, with its methods |
| `go doc strings.Builder.WriteString` | One method |
| `go doc -all strings` | Everything in the package |
| `go doc -src strings.Repeat` | The **source code** |
| `go doc -ex strings` | Also lists runnable examples (Go 1.27) |
| `go doc -http` | Serves HTML docs for the current package and opens them in your browser (needs network the first time, to fetch the documentation server) |
| `go doc example.com/pkg@v1.2.3` | Docs of a specific module version (Go 1.27) |
| `go doc` (no arguments) | The package in the current folder |

Matching is forgiving: lower-case letters match either case (`go doc json.number` finds `json.Number`), and a package can be named by the last part of its path (`json` for `encoding/json`). A missing name exits with status 1:

```console
$ go doc strings.Nope
doc: no symbol Nope in package strings
```

[Reading the docs](../07.reading-the-docs/README.md) teaches how to read the documentation well, on the command line and on pkg.go.dev.

### 2.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Formatting by hand or arguing about style | `gofmt` on save; never discuss formatting again |
| Thinking `gofmt` will fix unused imports | It doesn't; `goimports` or gopls does |
| Running `go build` and assuming "it compiles, so it's fine" | Run `go vet ./...` too |
| Disabling a vet check because it "is noisy" | Read the report; it is nearly always a real bug |
| Running `go fix ./...` without looking | Run `go fix -diff ./...` first and review |
| Searching the web for every function | `go doc pkg.Name` is faster and always matches your Go version |

### 2.7 Practice

1. Write a badly formatted file and run `gofmt -l`, `gofmt -d`, then `gofmt -w`.
2. Copy the vet example. Run it with `go run .`, then `go vet ./...`. Fix every report until vet is silent.
3. Write a `Printf` that has `%v` but two arguments. What does `vet` say? What does the program print?
4. Write a loop `for i := 0; i < 10; i++` and use `interface{}` somewhere. Run `go fix -diff ./...`.
5. Using only `go doc`, find out what `strings.Fields` returns for `"  a  b  "`. Check by running it.
6. Use `go doc -src` to read the source of `strings.Repeat`. When does it panic?

---

## 3. go env and the build cache

### 3.1 `go env`

`go env` prints every setting the `go` command uses. The variables themselves are explained in [GOROOT, GOPATH, GOBIN and GOCACHE](../03.setup/README.md#4-goroot-gopath-gobin-and-gocache); here are the ways to use the command:

```console
$ go env | head -5            # everything, in shell syntax
AR='ar'
CC='gcc'
CGO_CFLAGS='-O2 -g'
CGO_CPPFLAGS=''
CGO_CXXFLAGS='-O2 -g'
$ go env GOOS GOARCH          # just these, one per line
linux
amd64
$ go env -json GOOS GOARCH    # as JSON, for scripts
{
	"GOARCH": "amd64",
	"GOOS": "linux"
}
$ go env -changed             # only what differs from the defaults (Go 1.23+)
$ go env -w GOFLAGS=-trimpath # save a setting
$ go env -u GOFLAGS           # remove it again
```

On Windows, `go env` prints `set NAME=value` lines (Command Prompt syntax) instead of `NAME='value'`.

Useful read-only values:

| Variable | Tells you |
| --- | --- |
| `GOVERSION` | The running toolchain, e.g. `go1.27.5` |
| `GOMOD` | The path of the `go.mod` in use, `/dev/null` (`NUL` on Windows) when outside a module |
| `GOWORK` | The `go.work` file in use, if any |
| `GOHOSTOS`, `GOHOSTARCH` | The machine you are on (vs. `GOOS`/`GOARCH`, the build target) |
| `GOEXE` | `.exe` when targeting Windows, empty otherwise |
| `GOTOOLDIR` | Where the compiler, linker and vet binaries are |

`GOMOD` is a quick way to answer "am I inside a module?":

```console
$ cd /tmp && go env GOMOD
/dev/null
$ cd ~/go-practice/hello && go env GOMOD
/home/you/go-practice/hello/go.mod
```

### 3.2 The build cache: why the second build is instant

Every time the `go` command compiles a package, it stores the compiled result in the **build cache** (`go env GOCACHE`). Before compiling anything, it computes a **hash of all the inputs**:

- the source files of the package (their content, not their timestamps),
- the compiled results (hashes) of every package it imports,
- the Go version, `GOOS`, `GOARCH`, build flags, build tags, relevant environment variables, cgo flags.

If an entry with that hash exists, the result is reused instead of compiled. Measured on a fresh, empty cache:

```console
$ export GOCACHE=$(mktemp -d)        # start with an empty cache
$ time go build -o /dev/null .
real	0m4.982s                     # compiles runtime, fmt, ... and your package
$ time go build -o /dev/null .
real	0m0.190s                     # everything reused: 26 times faster
```

The first build compiled the runtime and every standard-library package hello world uses. The second reused all of them. Change one file in your package and only **that package** (and packages that import it) are recompiled.

You can watch it with `-x`, which prints every step. On a warm cache, the compile steps are gone and the link step reads packages straight from the cache:

```console
$ go build -x -o /dev/null . 2>&1 | head -6
WORK=/tmp/go-build977302902
mkdir -p $WORK/b001/
cat >/tmp/go-build977302902/b001/importcfg.link << 'EOF' # internal
packagefile example.com/c=/home/you/.cache/go-build/cf/cfe8388d4f4d...-d
packagefile fmt=/home/you/.cache/go-build/a9/a90bef6500e0...-d
packagefile runtime=/home/you/.cache/go-build/c6/c675a1d79e74...-d
```

What lives in the cache:

```text
~/.cache/go-build/
├── README         ← "This directory holds cached build artifacts from the Go build system."
├── trim.txt       ← when the cache was last trimmed
├── 00/ ... ff/    ← 256 sub-folders of entries, named by hash
```

| Stored | Used by |
| --- | --- |
| Compiled packages | every build |
| Linked executables of `go run` and `go tool` (Go 1.24+) | `go run`, `go tool` |
| Test results | `go test` (section 3.3) |
| vet results | `go vet` |
| Fuzzing inputs | `go test -fuzz` |

Facts and edge cases:

- **It is safe to share** between all your projects and to use from several `go` commands at once.
- **It cleans itself**: entries not used for several days are deleted automatically. A cache of a few hundred MB to a few GB is normal.
- **It never needs cleaning for correctness**, because the key includes everything that affects the output. The one exception: changes to **C libraries** used through cgo are not detected; use `go clean -cache` or `go build -a` after changing them.
- **Timestamps don't matter.** Touching a file (`touch main.go`) does not cause a rebuild; changing its content does.
- **`GOCACHE=off` is not allowed** (since Go 1.12). Use a temporary folder instead.
- In **CI**, caching `$(go env GOCACHE)` and `$(go env GOMODCACHE)` between runs makes builds much faster. (`GOCACHEPROG`, Go 1.24+, lets a program provide the cache, for example a shared remote cache.)

### 3.3 The test cache

`go test` also caches **successful** test results. If nothing that affects the test changed, it prints `(cached)` instead of running it again:

```console
$ go test .
ok  	example.com/c	0.002s
$ go test .
ok  	example.com/c	(cached)
```

What counts as "affects the test": the test binary (so your code and its dependencies), the flags, **the environment variables the test reads**, and **the files it opens**. Here the test reads `MODE`:

```console
$ MODE=x go test .
ok  	example.com/c	0.002s          # MODE changed, so it ran again
$ MODE=x go test .
ok  	example.com/c	(cached)
```

How to make tests run again:

| Want | Do |
| --- | --- |
| Run every test now, ignore the cache | `go test -count=1 ./...` (the idiomatic way) |
| Forget all cached test results | `go clean -testcache` |
| See the output of a cached passing test | `go test -v` still shows the cached output |

> **Edge cases of the test cache.**
> - **Only "package list" mode is cached.** `go test .` or `go test ./...` can be cached; plain `go test` (no arguments, "local directory mode") **never** is.
> - **Failures are never cached.**
> - Only some flags are cacheable (`-run`, `-v`, `-short`, `-count=1` is *not*, by design). Unusual flags disable caching.
> - The cache does **not** notice changes in external things: a database, a network service, the current time. Use `-count=1` for tests that depend on them, and make unit tests not depend on them at all (taught in `01.basics/16.testing-basics`).

### 3.4 Disk usage and cleaning

```console
$ du -sh "$(go env GOCACHE)" "$(go env GOMODCACHE)"
650M	/home/you/.cache/go-build
1.2G	/home/you/go/pkg/mod
$ go clean -cache         # build cache: safe, just makes the next builds slower
$ go clean -testcache     # cached test results only
$ go clean -modcache      # downloaded modules and toolchains: re-downloaded when needed
```

None of these change your source code or `go.mod`.

### 3.5 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go clean -cache` every time something looks odd | It almost never helps. Read the error message |
| Believing a test passed just now when it shows `(cached)` | It passed earlier with identical inputs. Use `-count=1` to really run it |
| Tests that depend on a database or the clock and get cached | `-count=1`, or better, isolate them |
| Benchmarking build speed on the second build | The first, cold build is the honest number; later ones are cached |
| Deleting `~/.cache/go-build` while builds run | Use `go clean -cache` |
| Not caching `GOCACHE` and `GOMODCACHE` in CI | Cache both folders between runs |

### 3.6 Practice

1. Run `go env GOMOD` inside and outside a module. What is printed in each case?
2. Use `GOCACHE=$(mktemp -d)` and time the first and the second build of hello world.
3. Write a test, run `go test .` twice, and see `(cached)`. Then run it with `-count=1`.
4. Make the test read an environment variable with `os.Getenv`. Show that changing that variable makes the test run again.
5. Run plain `go test` (no arguments) twice. Is the second run cached? Why not?
6. How big are your build cache and module cache? Clean the build cache and rebuild a program.

---

## Summary

- **`go build`** writes an executable, **`go run`** builds and runs, **`go install`** builds and copies to `GOBIN`. Patterns (`.`, `./...`, `./cmd/...`, `std`, `all`) name what to act on; `go list` shows what they match.
- **`go install pkg@version`** installs tools from the internet without touching your `go.mod`; `go run pkg@version` runs them without installing; `go get -tool` + `go tool name` pins project tools (Go 1.24+).
- **`gofmt`** gives one standard layout (`-l` to list, `-d` to diff, `-w` to write, `-s` to simplify). **`go vet`** finds compiling-but-wrong code and exits 1. **`go fix`** applies modernizers (Go 1.26+). **`go doc`** shows docs and source offline.
- **`go env`** shows and saves settings (`-w`, `-u`, `-json`, `-changed`). The **build cache** keys results by a hash of all inputs, so rebuilds are fast and the cache never needs cleaning for correctness (except cgo C libraries). The **test cache** prints `(cached)`; `-count=1` forces a run.

## You are ready to move on when

- [ ] You can name what `go build`, `go run` and `go install` each do with the result.
- [ ] You can install a tool with `@latest`, run one with `go run ...@version`, and explain why neither changes `go.mod`.
- [ ] You run `gofmt -l`, `go vet ./...` and `go fix -diff ./...` without looking them up.
- [ ] You can find the docs and the source of any standard-library function with `go doc`.
- [ ] You can explain why the second build is fast and when a test shows `(cached)`.

---

[← 04.first-program](../04.first-program/README.md) | [↑ 00.introduction](../README.md) | [06.modules-first-look →](../06.modules-first-look/README.md)
