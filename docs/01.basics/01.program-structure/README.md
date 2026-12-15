# Program structure

> **Level:** Beginner · **Lessons:** 3 · Part of [01.basics](../README.md)
>
> **Go version:** written for Go 1.27 (current stable). Anything that needs a newer Go than 1.18 is marked like this: *(Go 1.22+)*.

## Goal

How a Go program is organised into packages, files and scopes.

After this topic you can read any Go file and say what every line at the top means, where each name is visible, which names other packages can use, and in what order the program starts up.

## Contents

- [1. Packages and imports](#1-packages-and-imports)
  - [1.1 The smallest Go program](#11-the-smallest-go-program)
  - [1.2 What a package is](#12-what-a-package-is)
  - [1.3 Modules and import paths](#13-modules-and-import-paths)
  - [1.4 The five ways to import](#14-the-five-ways-to-import)
  - [1.5 Unused imports are errors](#15-unused-imports-are-errors)
  - [1.6 Order of declarations in a file](#16-order-of-declarations-in-a-file)
  - [1.7 Program start-up: variables, init and main](#17-program-start-up-variables-init-and-main)
  - [1.8 How a program ends](#18-how-a-program-ends)
  - [1.9 Semicolons and gofmt](#19-semicolons-and-gofmt)
  - [1.10 Which files belong to a package](#110-which-files-belong-to-a-package)
- [2. Comments and godoc](#2-comments-and-godoc)
  - [2.1 Two kinds of comments](#21-two-kinds-of-comments)
  - [2.2 Doc comments](#22-doc-comments)
  - [2.3 Doc comment syntax](#23-doc-comment-syntax)
  - [2.4 Reading docs with go doc](#24-reading-docs-with-go-doc)
  - [2.5 Directives: comments the toolchain reads](#25-directives-comments-the-toolchain-reads)
  - [2.6 Testable examples](#26-testable-examples)
- [3. Scope and visibility](#3-scope-and-visibility)
  - [3.1 Blocks and scope](#31-blocks-and-scope)
  - [3.2 Exported and unexported names](#32-exported-and-unexported-names)
  - [3.3 Package scope versus file scope](#33-package-scope-versus-file-scope)
  - [3.4 Predeclared names can be shadowed](#34-predeclared-names-can-be-shadowed)
  - [3.5 Scope is not lifetime](#35-scope-is-not-lifetime)
  - [3.6 Labels have their own scope](#36-labels-have-their-own-scope)
  - [3.7 Internal packages](#37-internal-packages)
- [4. Common mistakes](#4-common-mistakes)
- [5. Summary](#5-summary)
- [6. Practice](#6-practice)
- [Further reading](#further-reading)

> Every complete program in this file was compiled and run with Go 1.27. Where you see **Output**, that is exactly what the program prints.

---

## 1. Packages and imports

### 1.1 The smallest Go program

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}
```

Output:

```text
Hello, Go!
```

Line by line:

| Line | Meaning |
| --- | --- |
| `package main` | This file belongs to the package called `main`. Every Go file starts with a `package` clause. |
| `import "fmt"` | Use the standard library package `fmt` (formatted I/O). |
| `func main() { ... }` | The entry point. When the program starts, Go runs `main.main`. |
| `fmt.Println(...)` | Call the exported function `Println` from package `fmt`. |

Two rules make a program **runnable** (a "command"):

1. The package must be named `main`.
2. It must declare `func main()` with **no parameters and no results**.

If either is missing, you get a library package, not a program. Some exact errors:

```text
package main without func main  ->  function main is undeclared in the main package
func main() int                  ->  func main must have no arguments and no return values
func main(args []string)         ->  func main must have no arguments and no return values
```

Command-line arguments and the exit code are not passed through `main`'s signature. You use `os.Args` and `os.Exit` instead:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("program name is in os.Args[0]")
	fmt.Println("number of extra arguments:", len(os.Args)-1)
}
```

Output (when run with no arguments):

```text
program name is in os.Args[0]
number of extra arguments: 0
```

How to run a program:

| Command | What it does |
| --- | --- |
| `go run main.go` | Compile into a temp dir and run. Good for one file. |
| `go run .` | Compile and run the `main` package in the current directory (all its files). |
| `go build` | Build a binary in the current directory, named after the module or folder. |
| `go build -o app` | Build a binary called `app`. |
| `go install` | Build and put the binary in `$GOBIN` (default `$HOME/go/bin`). |

### 1.2 What a package is

A **package** is Go's unit of code organisation and reuse.

- **One directory = one package.** All `.go` files in a directory (except tests, see below) must have the **same** `package` name.
- A package can be split across as many files as you like. Files of one package see each other's top-level names **without importing anything**.
- The package name is usually the **last element of the directory path**: code in `myapp/internal/store` starts with `package store`. This is a convention, not a rule, but break it only with a good reason.
- The only exception to "one package per directory" is the external test package: files ending in `_test.go` may use `package store_test` to test `store` from the outside.

```text
myapp/
├── go.mod              module example.com/myapp
├── main.go             package main
├── helpers.go          package main      (same dir => same package)
└── store/
    ├── store.go        package store
    ├── cache.go        package store
    └── store_test.go   package store  or  package store_test
```

If two files in one directory disagree, the build stops:

```text
found packages store (store.go) and cache (cache.go) in /home/me/myapp/store
```

**Package naming rules of thumb** (from the Go team's style guide):

| Do | Don't |
| --- | --- |
| short, lower case, one word: `http`, `strconv`, `store` | `my_package`, `myPackage`, `MyPackage` |
| name for what it provides: `json`, `sort` | vague names: `util`, `common`, `helpers`, `misc` |
| avoid repeating the package in names: `store.New`, `http.Client` | `store.NewStore`, `http.HTTPClient` |

### 1.3 Modules and import paths

A **module** is a collection of packages that are versioned together. It is defined by a `go.mod` file at its root:

```text
module example.com/myapp

go 1.27
```

- `module example.com/myapp` is the **module path**. It is the prefix of every import path inside the module.
- `go 1.27` is the minimum Go version for this module. It also switches language features on or off (for example, the per-iteration loop variable from Go 1.22 only applies to modules that say `go 1.22` or later).

The **import path** of a package is the module path plus the directory:

| Directory | Import path | Package name |
| --- | --- | --- |
| `myapp/` | `example.com/myapp` | `main` |
| `myapp/store/` | `example.com/myapp/store` | `store` |
| `myapp/internal/db/` | `example.com/myapp/internal/db` | `db` |

Create a module with:

```text
$ mkdir myapp && cd myapp
$ go mod init example.com/myapp
go: creating new go.mod: module example.com/myapp
```

Standard library packages have short paths without a dot: `fmt`, `os`, `math/rand/v2`, `net/http`. Third-party packages start with a domain: `github.com/google/uuid`.

> **Import path is not the package name.** You import a *path* and then use the *name* that the package declares. They are usually the same last word, but not always:
>
> | Import path | Name you use in code |
> | --- | --- |
> | `"math/rand/v2"` | `rand` (the `/v2` major-version suffix is skipped) |
> | `"gopkg.in/yaml.v3"` | `yaml` |
> | `"github.com/mattn/go-sqlite3"` | `sqlite3` (whatever its `package` clause says) |
>
> When the name is not obvious, add an alias (next section) so readers do not have to guess.

Modules get their own full topic later ([15.packages-and-modules](../15.packages-and-modules/README.md)). For now, remember: **you need a `go.mod`** to import your own packages.

### 1.4 The five ways to import

```go
import "fmt"                    // 1. single import
import (                        // 2. grouped import (the normal style)
	"fmt"
	"strings"
)
import str "strings"            // 3. alias: use str.ToUpper
import . "strings"              // 4. dot import: use ToUpper with no prefix
import _ "image/png"            // 5. blank import: only run the package's init
```

**1 and 2. Normal imports.** `gofmt` sorts each group alphabetically. The usual convention is standard library first, then a blank line, then third-party:

```go
import (
	"fmt"
	"os"

	"github.com/google/uuid"
	"example.com/myapp/store"
)
```

**3. Alias imports** rename the package inside this file only. Use them to resolve a clash or to clarify an odd name:

```go
package main

import (
	crand "crypto/rand"
	"fmt"
	mrand "math/rand/v2"
)

func main() {
	b := make([]byte, 4)
	_, _ = crand.Read(b) // crypto/rand
	n := mrand.IntN(1)   // math/rand/v2, always 0 here
	fmt.Println(len(b), n)
}
```

Output:

```text
4 0
```

**4. Dot imports** put all exported names of the package into your file's scope. It saves typing, but readers can no longer tell where a name comes from, and it can create name clashes. Avoid it in normal code. It is occasionally used in tests.

```go
package main

import (
	"fmt"
	. "strings"
)

func main() {
	fmt.Println(ToUpper("dot import")) // strings.ToUpper, no prefix
}
```

Output:

```text
DOT IMPORT
```

**5. Blank imports** (`_`) import a package only for its **side effects**: its package-level variables are initialised and its `init` functions run, but you cannot refer to any of its names. Typical uses:

| Blank import | Why |
| --- | --- |
| `_ "image/png"` | registers the PNG decoder so `image.Decode` can read PNG files |
| `_ "github.com/lib/pq"` | registers the `postgres` driver with `database/sql` |
| `_ "embed"` | required in a file that uses `//go:embed` with a `string` or `[]byte` variable |
| `_ "net/http/pprof"` | registers profiling HTTP handlers |

Rules and edge cases:

- You **cannot import a `main` package**. `import "example.com/myapp"` (where that directory is `package main`) fails with `is a program, not an importable package`.
- **Import cycles are forbidden.** If `a` imports `b`, then `b` (or anything `b` imports) cannot import `a`. The error is `import cycle not allowed`. Fix it by moving the shared code into a third package, or by using an interface.
- Imports are **per file** (section 3.3). Importing `fmt` in `a.go` does not make `fmt` available in `b.go` of the same package.
- You may import the same package twice under different names (`import ("strings"; s "strings")`), but there is no good reason to.
- A local name for an import must not clash with a top-level name in the same package: `import "fmt"` plus `var fmt = 1` at package level gives `fmt already declared through import of package`.

### 1.5 Unused imports are errors

Go refuses to compile a file that imports a package and does not use it:

```go
package main

import (
	"fmt"
	"os" // not used
)

func main() {
	fmt.Println("hi")
}
```

```text
./main.go:5:2: "os" imported and not used
```

The same is true for **unused local variables** (`declared and not used: x`). Unused package-level variables, constants, functions and function parameters are allowed.

Why? Unused imports slow builds and hide dead code. The fix is easy:

- Delete the import, or
- Run `goimports` (or let your editor do it on save). It adds missing imports and removes unused ones.
- While debugging, you can keep an import alive temporarily with `var _ = os.Exit`, but remove it before committing.

### 1.6 Order of declarations in a file

The order of parts inside a `.go` file is fixed:

```go
// 1. optional build constraint and package doc comment
// 2. package clause (exactly one)
package main

// 3. import declarations (zero or more), all before any other declaration
import "fmt"

// 4. top-level declarations, in ANY order: const, var, type, func
func main() {
	fmt.Println(greeting, answer())
}

func answer() int { return limit * 2 } // uses limit, declared below: fine

const limit = 21

var greeting = "the answer is"
```

Output:

```text
the answer is 42
```

At **package level, order does not matter**: you can use a function, type, constant or variable before it appears in the file, or from another file of the same package. Inside a function, though, a name is only usable **after** its declaration.

Only these can appear at the top level: `const`, `var`, `type`, `func` (and `import` at the start). Statements like `x := 1`, `if`, `for` or `fmt.Println()` are not allowed at package level:

```text
x := 1      at package level  ->  syntax error: non-declaration statement outside function body
```

### 1.7 Program start-up: variables, init and main

Before `main` runs, Go **initialises packages**. The exact order:

1. Imported packages are initialised first, **depth first**. If `main` imports `a` and `a` imports `b`, the order is `b`, then `a`, then `main`. Each package is initialised **exactly once**, even if many packages import it.
2. Inside one package, **package-level variables** are initialised next. A variable is initialised after the variables it depends on, regardless of where they appear in the source.
3. Then every `init()` function in the package runs, in the order they appear in the source (files are presented to the compiler sorted by file name, so `a.go` before `b.go`).
4. Finally, `main.main` runs.

```go
package main

import "fmt"

var a = b + 1 // depends on b, so b is initialised first
var b = f("b")

func f(name string) int {
	fmt.Println("initialising", name)
	return 41
}

func init() {
	fmt.Println("first init, a =", a)
}

func init() { // a package may have many init functions
	fmt.Println("second init")
}

func main() {
	fmt.Println("main, a + b =", a+b)
}
```

Output:

```text
initialising b
first init, a = 42
second init
main, a + b = 83
```

Facts about `init`:

| Fact | Detail |
| --- | --- |
| Signature | `func init()`: no parameters, no results. |
| How many | Any number per file and per package. |
| Calling it | Not allowed. `init()` in your code gives `undefined: init`. |
| Referring to it | Not allowed either; you cannot take `init` as a value. |
| Runs | Once, automatically, on one goroutine, before `main`. |
| Use it for | Registering drivers or codecs, checking config, filling lookup tables that cannot be a simple expression. |
| Avoid | Heavy work, network calls, anything that can fail in ways the caller cannot handle. Prefer explicit setup functions called from `main`. |

**Edge cases**

- **Initialisation cycles** are compile errors: `var x = y; var y = x` gives `initialization cycle for x`.
- Dependencies are found through function bodies too. In the example above, if `f` read `a`, you would get an initialisation cycle.
- If an `init` panics, the program crashes before `main` runs.
- Package-level variables with no initialiser get their **zero value** (see [02.variables-and-constants](../02.variables-and-constants/README.md#2-zero-values)) before any initialiser runs.

### 1.8 How a program ends

| How | What happens |
| --- | --- |
| `main` returns | Program exits with status 0. **Other goroutines are stopped immediately**, finished or not. |
| `os.Exit(code)` | Exits at once with `code`. **Deferred functions do not run.** |
| Unrecovered `panic` | Deferred functions of the panicking goroutine run, then the program prints the panic and a stack trace and exits with status 2. |
| `log.Fatal(...)` | Prints the message, then calls `os.Exit(1)`. Deferred functions do not run. |

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("this deferred line never prints")
	fmt.Println("exiting with code 3")
	os.Exit(3)
}
```

Output (and the exit status is 3):

```text
exiting with code 3
```

A good pattern is to keep `main` tiny, put the real work in `run() error`, and only call `os.Exit` in `main`, so that `run`'s defers always execute:

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

func run() error {
	defer fmt.Println("cleanup runs")
	return errors.New("something failed")
}

func main() {
	if err := run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
```

Output:

```text
cleanup runs
error: something failed
```

### 1.9 Semicolons and gofmt

Go's grammar uses semicolons, but you almost never type them. The lexer **inserts a semicolon automatically at the end of a line** if the line's last token is:

- an identifier, or a literal (number, string, rune), or
- one of the keywords `break`, `continue`, `fallthrough`, `return`, or
- one of `++`, `--`, `)`, `]`, `}`.

This one rule explains several Go "style" rules that are really syntax:

```go
// WRONG: a semicolon is inserted after "main()", so the brace is orphaned.
func main()
{
}
// error: syntax error: unexpected semicolon or newline before {

// WRONG: semicolon inserted after "true"
if x > 0
{
}

// RIGHT
func main() {
}
```

When you break a long expression or argument list across lines, end the line with an operator or a comma, never leave the line ending in an identifier:

```go
total := price +
	tax // fine: line ends with "+"

fmt.Println(
	"a",
	"b", // trailing comma is REQUIRED here, otherwise a semicolon is inserted
)
```

You may write several statements on one line with explicit semicolons (`a := 1; b := 2`), but `gofmt` will usually split them.

**gofmt**: every Go file in the wild is formatted with `gofmt` (tabs for indentation, aligned comments, sorted imports). Run `gofmt -w .` or `go fmt ./...`, or let your editor do it on save. There is no style debate in Go; the tool decides.

### 1.10 Which files belong to a package

When you build a directory, the `go` tool chooses files by these rules:

| File | Included? |
| --- | --- |
| `name.go` | Yes. |
| `name_test.go` | Only by `go test`. |
| Names starting with `_` or `.` (`_draft.go`, `.tmp.go`) | Never. Handy for parking code. |
| `name_linux.go`, `name_windows.go`, `name_amd64.go`, `name_linux_arm64.go` | Only when building for that OS / architecture. |
| A file with `//go:build tag` at the top | Only when the build constraint is true. |
| Files in a subdirectory | No. A subdirectory is a **different** package. |
| Directories named `testdata`, or starting with `_` or `.` | Ignored by the `go` tool. |

A build constraint must come before the `package` clause and be followed by a blank line:

```go
//go:build linux && !arm64

package store
```

Build constraints use `&&`, `||`, `!` and parentheses. The old `// +build` syntax is obsolete; `gofmt` converts it.

---

## 2. Comments and godoc

### 2.1 Two kinds of comments

```go
// A line comment runs to the end of the line.

/* A block comment
   can span lines. */

x := 1 /* can also sit inside a line */ + 2
```

Edge cases:

- **Block comments do not nest.** `/* outer /* inner */ still here */` ends at the first `*/`, so `still here */` becomes a syntax error. Use `//` on each line to comment out code; editors do this with one key.
- Comment markers inside strings are just text: `"// not a comment"`.
- A block comment that contains a newline acts like a newline for semicolon insertion. A block comment without newlines acts like a space.
- Idiomatic Go uses `//` almost everywhere. `/* */` is used for large package docs or to disable code temporarily.

### 2.2 Doc comments

A **doc comment** is a comment placed **immediately before** a top-level `package`, `const`, `func`, `type` or `var` declaration, with **no blank line** in between. Tools such as `go doc`, [pkg.go.dev](https://pkg.go.dev) and your editor's hover show it.

```go
// Package temperature converts between temperature scales.
//
// All functions accept and return float64 values.
package temperature

// AbsoluteZeroC is the lowest possible temperature in degrees Celsius.
const AbsoluteZeroC = -273.15

// Celsius is a temperature in degrees Celsius.
type Celsius float64

// ToFahrenheit converts c to degrees Fahrenheit.
//
// It does not check for values below absolute zero.
func ToFahrenheit(c Celsius) float64 {
	return float64(c)*9/5 + 32
}

// This comment is NOT a doc comment because of the blank line below.

func helper() {}
```

Conventions (followed by the standard library and checked by linters):

| Rule | Example |
| --- | --- |
| Start with the name being documented, as a full sentence. | `// ToFahrenheit converts c to ...` |
| Package comment starts with `Package name`. | `// Package temperature converts ...` |
| Only **one** file should carry the package comment. For long docs put it in a file named `doc.go` that holds only the comment and the `package` line. | |
| Document every exported name. | Unexported names are documented when it helps maintainers. |
| For boolean-returning funcs, say what `true` means. | `// IsValid reports whether t is ...` |
| Mark deprecated APIs with a paragraph starting `Deprecated:`. Tools then warn users. | `// Deprecated: Use NewClient instead.` |
| Grouped declarations: a comment above the group documents the group; comments on each line document each item. | see below |

```go
// Weekdays used by the scheduler.
const (
	Monday  = 1 // first working day
	Tuesday = 2
)
```

`// TODO(name): ...` and `// BUG(name): ...` are common notes. `BUG` notes are collected into a "Bugs" section by `go doc`.

### 2.3 Doc comment syntax

Since Go 1.19 doc comments support a small, readable syntax. It looks fine as plain text and renders nicely on pkg.go.dev.

```go
// Package shapes computes areas.
//
// # Overview
//
// A heading is a line that starts with "# " and sits alone, with blank
// comment lines around it.
//
// Plain paragraphs are separated by a blank comment line.
//
// Lists use a dash, star, plus or a number:
//   - squares
//   - circles
//
// Indented lines are shown as code:
//
//	area := shapes.Square(3)
//	fmt.Println(area)
//
// Doc links point to other identifiers: [Square], [fmt.Println],
// [math.Pi]. Plain URLs become links: https://go.dev/doc/comment.
//
// [Named links] are defined at the end like this.
//
// [Named links]: https://go.dev/doc/comment#links
package shapes
```

Quick reference:

| You write | You get |
| --- | --- |
| blank `//` line | new paragraph |
| `// # Title` | heading (mostly used in long package docs) |
| `//   - item` or `// 1. item` | list |
| a line indented by a tab after `//` | code block |
| `[Name]`, `[pkg.Name]`, `[pkg.Type.Method]` | link to that identifier |
| `[Text]` plus a line `// [Text]: URL` | named link |
| a bare `https://...` | link |

`gofmt` rewrites doc comments into this canonical form (for example, it indents code blocks with a tab).

### 2.4 Reading docs with go doc

`go doc` prints documentation from the source on your machine, offline:

```text
$ go doc strings.Cut
package strings // import "strings"

func Cut(s, sep string) (before, after string, found bool)
    Cut slices s around the first instance of sep, returning the text before and
    after sep. The found result reports whether sep appears in s. If sep does
    not appear in s, cut returns s, "", false.
```

| Command | Shows |
| --- | --- |
| `go doc fmt` | package doc and a summary of exported names |
| `go doc fmt.Printf` | one function |
| `go doc -all strings` | everything exported |
| `go doc -src strings.Cut` | the source code |
| `go doc -u ./store` | include unexported names, for your own package |
| `go doc` (in a package dir) | the current package |

[pkg.go.dev](https://pkg.go.dev) shows the same docs for any public module, rendered as HTML.

### 2.5 Directives: comments the toolchain reads

A comment of the form `//go:name` (**no space** after `//`) is a **directive** for the tools, not documentation. They are not shown in docs.

| Directive | Purpose |
| --- | --- |
| `//go:build expr` | build constraint (section 1.10) |
| `//go:generate cmd args` | command run by `go generate` (code generators such as `stringer`) |
| `//go:embed pattern` | embed files into a variable at compile time |
| `//go:noinline`, `//go:nosplit` | compiler hints, for low-level code only |
| `//go:linkname` | access unexported symbols in other packages; strongly discouraged |
| `//line file:line` | used by code generators to adjust error positions |

`// go:generate` with a space is just a comment and is silently ignored. That is a classic bug.

```go
package main

import (
	_ "embed"
	"fmt"
)

//go:embed main.go
var source string // the content of main.go, baked in at build time

func main() {
	fmt.Println(len(source) > 0)
}
```

Output:

```text
true
```

### 2.6 Testable examples

Documentation examples live in `_test.go` files as functions named `Example`, `ExampleFunc`, `ExampleType_Method`. If they end with an `// Output:` comment, **`go test` runs them and fails when the output differs**, so the docs can never go stale. They also appear on pkg.go.dev under the function.

```go
// file: temperature/example_test.go
package temperature_test

import (
	"fmt"

	"example.com/myapp/temperature"
)

func ExampleToFahrenheit() {
	fmt.Println(temperature.ToFahrenheit(100))
	// Output: 212
}
```

```text
$ go test ./temperature
ok  	example.com/myapp/temperature	0.002s
```

Use `// Unordered output:` when lines may come in any order (for example, from a map).

---

## 3. Scope and visibility

**Scope** answers "where in the source can I use this name?". **Visibility** answers "can other packages use it?".

### 3.1 Blocks and scope

A **block** is a sequence of declarations and statements. Go has explicit blocks (anything between `{` and `}`) and implicit blocks:

| Block | Contains | A name declared here is visible in |
| --- | --- | --- |
| Universe | Predeclared names: `int`, `string`, `true`, `nil`, `len`, `append`, `make`, `error`, `any` ... | all Go code |
| Package | All files of one package | all files of that package |
| File | One file | only that file. **Only imports** live here. |
| Function | parameters, results, body | the function body |
| `if`, `for`, `switch` | the statement, including its init clause | the whole statement, including `else` branches |
| Each `case` / `default` clause | the clause body | that clause only |
| Explicit `{ }` | | until the closing `}` |

```go
package main

import "fmt"

var level = "package" // package block

func main() {
	fmt.Println(level) // package

	level := "function" // a NEW variable that shadows the package one
	fmt.Println(level)

	{
		level := "inner block"
		fmt.Println(level)
	}
	fmt.Println(level) // back to the function-level one

	if n := 10; n > 5 { // n is visible in the if AND the else
		fmt.Println("if:", n)
	} else {
		fmt.Println("else:", n)
	}
	// fmt.Println(n) // error: undefined: n

	switch x := 2; x {
	case 2:
		msg := "only in this case"
		fmt.Println(msg)
	}
}
```

Output:

```text
package
function
inner block
function
if: 10
only in this case
```

Rules:

- Inside a function, a name is in scope **from the end of its declaration** to the end of the innermost block. So `x := x + 1` in an inner block uses the **outer** `x` on the right-hand side.
- You cannot declare the same name twice **in the same block** (`x redeclared in this block`), but an inner block may declare a name that hides an outer one. That is **shadowing**, covered in depth in [02.variables-and-constants](../02.variables-and-constants/README.md#4-shadowing).
- Package-level names are visible in the whole package, even before their declaration (section 1.6).

```go
package main

import "fmt"

func main() {
	x := 1
	{
		x := x + 10 // right side uses the outer x (1)
		fmt.Println("inner:", x)
	}
	fmt.Println("outer:", x)
}
```

Output:

```text
inner: 11
outer: 1
```

### 3.2 Exported and unexported names

Go has no `public`, `private` or `protected` keywords. Visibility is decided by **the first character of the name**:

- Starts with an **upper-case letter** (Unicode class Lu): **exported**. Other packages can use it.
- Anything else (lower-case letter, `_`, or a letter with no case): **unexported**. Only code in the same package can use it.

This applies to every top-level name **and** to struct fields, methods and interface methods.

```go
package shop

type Product struct { // exported type
	Name  string  // exported field
	price float64 // unexported field: other packages cannot read or set it
}

func New(name string, price float64) Product { // exported constructor
	return Product{Name: name, price: price}
}

func (p Product) Price() float64    { return p.price } // exported getter
func (p Product) discount() float64 { return 0.1 }     // unexported method

const MaxItems = 100 // exported
var taxRate = 0.2    // unexported
```

From another package:

```go
p := shop.New("pen", 1.5)
fmt.Println(p.Name)    // ok
fmt.Println(p.Price()) // ok
fmt.Println(p.price)   // error: p.price undefined (type shop.Product has no field or method price, but does have method Price)
p.discount()           // error: p.discount undefined (cannot refer to unexported method discount)
_ = shop.taxRate       // error: undefined: shop.taxRate
```

Edge cases worth knowing:

| Case | Result |
| --- | --- |
| `_count` | unexported (`_` is not upper case) |
| `Ärger` | exported (`Ä` is upper case) |
| `π`, `名前` | **unexported**: Greek lower-case pi and CJK characters have no upper case. So you cannot export a name that starts with a CJK letter. |
| Exported struct with only unexported fields | Other packages can hold and pass it, but cannot build it with field values. `shop.Product{}` (the zero value) is still allowed. |
| Exported function returning an unexported type | Compiles. Callers can use the value with `:=` and call its exported methods, but cannot name the type. Linters warn; avoid it in public APIs. |
| Unexported type with exported fields | The fields are still accessible through values you receive (useful with JSON, which needs exported fields). |
| Package name | The package name itself has no visibility; it is just the import's local name. |

**Naming style.** Go uses `MixedCaps` / `mixedCaps`, never underscores. Keep initialisms in one case: `userID`, `HTTPServer`, `ParseURL`, not `userId` or `HttpServer`. Short names are fine for short scopes (`i`, `r`, `buf`); longer scopes deserve longer names.

### 3.3 Package scope versus file scope

All files of a package share **one package block**. But **imports belong to the file**.

```text
calc/
├── add.go
└── print.go
```

```go
// add.go
package calc

import "fmt"

func Add(a, b int) int {
	fmt.Println("adding") // fmt is imported in THIS file
	return a + b
}
```

```go
// print.go
package calc

func Show(n int) {
	fmt.Println(n) // error: undefined: fmt  (this file did not import it)
	_ = Add(n, 1)  // fine: Add is in the package block
}
```

Consequences:

- Each file lists its own imports.
- Two files can import different packages under the same alias without conflict.
- A top-level name is shared, so declaring `func Add` in both files is an error: `Add redeclared in this block`.
- `init` is special: you can have many `init` functions, even in the same file.

### 3.4 Predeclared names can be shadowed

`int`, `string`, `len`, `true`, `nil`, `error`, `max` and the others are **not keywords**. They are ordinary names declared in the universe block, so you can hide them. This compiles, which is exactly why it is dangerous:

```go
package main

import "fmt"

func main() {
	len := 3      // hides the builtin len
	true := false // legal, and terrible
	fmt.Println(len, true)
	// fmt.Println(len("abc"))
	// error: invalid operation: cannot call len (variable of type int): int is not a function
}
```

Output:

```text
3 false
```

Go has only **25 keywords**, and those can never be used as names:

```text
break     default      func    interface  select
case      defer        go      map        struct
chan      else         goto    package    switch
const     fallthrough  if      range      type
continue  for          import  return     var
```

Common accidental shadows: naming a variable `len`, `cap`, `new`, `copy`, `max`, `min` *(builtins since Go 1.21)*, `string`, or naming a variable after an imported package (`url := url.Parse(...)` hides the `url` package for the rest of the block).

### 3.5 Scope is not lifetime

Scope is about the **source text**. Lifetime is about **memory at run time**. A variable lives as long as something can still reach it, even after its name has gone out of scope. Returning a pointer to a local variable is safe and common in Go:

```go
package main

import "fmt"

func newCounter() *int {
	count := 0    // count's NAME is only in scope inside newCounter...
	return &count // ...but the VARIABLE lives on because we return its address
}

func main() {
	p := newCounter()
	*p += 5
	fmt.Println(*p)
}
```

Output:

```text
5
```

The compiler's **escape analysis** decides whether `count` lives on the stack or the heap. You never free memory by hand; the garbage collector does it.

### 3.6 Labels have their own scope

Labels (used by `break`, `continue` and `goto`) live in a separate namespace and are scoped to the **whole function body**, not a block. A label may have the same name as a variable without conflict, and an unused label is a compile error (`label L defined and not used`).

```go
package main

import "fmt"

func main() {
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			fmt.Println(i, j)
		}
	}
}
```

Output:

```text
0 0
1 0
```

Labels are covered fully in [06.control-flow](../06.control-flow/README.md).

### 3.7 Internal packages

Capitalisation controls visibility between packages. To hide an entire **package** from the outside world, put it under a directory named `internal`. A package at `a/b/internal/x` can be imported only by code rooted at `a/b`:

```text
example.com/myapp/
├── internal/auth/        importable by anything under example.com/myapp/...
├── api/                  may import example.com/myapp/internal/auth
└── cmd/server/           may import example.com/myapp/internal/auth

github.com/someone/else   may NOT import example.com/myapp/internal/auth
                          error: use of internal package ... not allowed
```

This lets you share code between your own packages without making it a public API that you must keep stable.

---

## 4. Common mistakes

| Mistake | What happens | Fix |
| --- | --- | --- |
| Opening brace on its own line | `syntax error: unexpected semicolon or newline before {` | Put `{` at the end of the line. |
| Unused import or local variable | Compile error | Remove it, use `goimports`. |
| Two package names in one directory | `found packages a and b` | One directory, one package (except `_test`). |
| Using a name from an import declared in another file | `undefined: fmt` | Imports are per file; import it here too. |
| Lower-case field when encoding JSON | Field silently missing from the output | Exported fields only are seen by other packages, including `encoding/json`. |
| `// go:generate` with a space | Directive ignored | No space: `//go:generate`. |
| Blank line between doc comment and declaration | Comment does not show in docs | Remove the blank line. |
| Calling `init()` yourself | `undefined: init` | Move the logic into a normal function. |
| Heavy work or failing logic in `init` | Hard-to-debug start-up crashes, slow tests | Do setup explicitly from `main`. |
| `os.Exit` or `log.Fatal` with pending defers | Defers skipped (files not flushed, locks not released) | Return an error from `run()`; exit only in `main`. |
| Shadowing a package name: `url := url.Parse(x)` | Package unusable for the rest of the block | Use another name: `u, err := url.Parse(x)`. |
| Import cycle | `import cycle not allowed` | Move shared code to a new package or depend on an interface. |
| Importing a `main` package | `is a program, not an importable package` | Move reusable code to a non-main package. |

---

## 5. Summary

- A Go program is a set of **packages**. One directory is one package. A runnable program has `package main` and `func main()` with no parameters and no results.
- A **module** (`go.mod`) gives packages their import path: module path + directory.
- Imports can be normal, aliased, dot (`.`) or blank (`_`). Imports are **per file**. Unused imports and unused local variables do not compile.
- At package level, declarations can appear in any order. Start-up order: imported packages first, then package variables by dependency, then `init` functions, then `main`.
- When `main` returns, the program ends, including all goroutines. `os.Exit` skips defers.
- Semicolons are inserted automatically at line ends; that is why `{` stays on the same line. `gofmt` formats everything.
- Comments are `//` and `/* */` (no nesting). A comment right above a declaration is its **doc comment**. Directives look like `//go:name` with no space.
- Scope follows blocks: universe, package, file (imports), function, and the implicit blocks of `if`, `for`, `switch` and each `case`.
- **Upper-case first letter = exported.** That rule covers types, functions, variables, constants, fields and methods. `internal/` hides whole packages.
- Predeclared names such as `len` and `true` can be shadowed; keywords cannot.

---

## 6. Practice

1. Create a module `example.com/hello` with a package `greet` that exports `Hello(name string) string` and keeps a helper `format` unexported. Call it from `main`. Then try to call `greet.format` and read the error.
2. Write a program with two package-level variables, where the first depends on the second, and two `init` functions that print. Predict the output before you run it.
3. Why does this not compile? Fix it without changing what it prints.
   ```go
   func main()
   {
   	fmt.Println("hi")
   }
   ```
4. Put a `defer fmt.Println("bye")` in `main` and then call `os.Exit(0)`. Does "bye" print? Rewrite it using the `run() error` pattern so it does.
5. Is a function named `_Init` exported? What about `Über`? `ΔTime`? `数`? Explain why.
6. Write a doc comment for a function `Clamp(v, lo, hi int) int` that includes a code example block and a link to `[math.Max]`. Check it with `go doc`.
7. Write an `ExampleClamp` test with an `// Output:` comment and make `go test` pass, then change the expected output and watch it fail.
8. In one function, declare `x := 1`, then shadow it in an `if` block, then print both. Draw the scopes as nested boxes.

## Further reading

- [Go spec: Packages](https://go.dev/ref/spec#Packages)
- [Go spec: Program initialization and execution](https://go.dev/ref/spec#Program_initialization_and_execution)
- [How to write Go code](https://go.dev/doc/code)
- [Go Doc Comments](https://go.dev/doc/comment)
- [Testable examples](https://go.dev/blog/examples)
- [Go spec: Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [Go spec: Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)

---

[↑ 01.basics](../README.md) | [02.variables-and-constants →](../02.variables-and-constants/README.md)
