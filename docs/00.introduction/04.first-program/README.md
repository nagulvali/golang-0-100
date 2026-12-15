# First program

> **Level:** Beginner · **Lessons:** 3 · Part of [00.introduction](../README.md)
>
> All examples are tested with **Go 1.27** (go1.27.5). Every error message shown is the real message printed by Go 1.27.

## Goal

Write your first Go program and understand every single line of it. Know exactly what `go run` and `go build` do, how to pass arguments, set exit codes, build for other operating systems and stamp a version into a binary. Use the Go Playground to try and share code without installing anything, and know its limits.

## Contents

- [Quick reference](#quick-reference)
- [1. Hello world](#1-hello-world)
  - [1.1 Create the project](#11-create-the-project)
  - [1.2 Line by line](#12-line-by-line)
  - [1.3 Why `Println` starts with a capital letter](#13-why-println-starts-with-a-capital-letter)
  - [1.4 Three ways to print](#14-three-ways-to-print)
  - [1.5 Semicolons and the brace rule](#15-semicolons-and-the-brace-rule)
  - [1.6 Comments](#16-comments)
  - [1.7 Code runs before `main`: package variables and `init`](#17-code-runs-before-main-package-variables-and-init)
  - [1.8 How a program ends: exit codes](#18-how-a-program-ends-exit-codes)
  - [1.9 Reading command-line arguments and input](#19-reading-command-line-arguments-and-input)
  - [1.10 A program with more than one file](#110-a-program-with-more-than-one-file)
  - [1.11 File names that change what is compiled](#111-file-names-that-change-what-is-compiled)
  - [1.12 The beginner error catalogue](#112-the-beginner-error-catalogue)
  - [1.13 Formatting: let `gofmt` do it](#113-formatting-let-gofmt-do-it)
  - [1.14 Common mistakes](#114-common-mistakes)
  - [1.15 Practice](#115-practice)
- [2. go run vs go build](#2-go-run-vs-go-build)
  - [2.1 Go is compiled](#21-go-is-compiled)
  - [2.2 The difference](#22-the-difference)
  - [2.3 What you can pass to `go run` and `go build`](#23-what-you-can-pass-to-go-run-and-go-build)
  - [2.4 Build for any operating system (cross-compiling)](#24-build-for-any-operating-system-cross-compiling)
  - [2.5 Static binaries and `CGO_ENABLED`](#25-static-binaries-and-cgo_enabled)
  - [2.6 Binary size and other build flags](#26-binary-size-and-other-build-flags)
  - [2.7 Stamping a version into the binary](#27-stamping-a-version-into-the-binary)
  - [2.8 When to use which](#28-when-to-use-which)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Go Playground](#3-go-playground)
  - [3.1 What it is](#31-what-it-is)
  - [3.2 The buttons](#32-the-buttons)
  - [3.3 Things that work differently in the Playground](#33-things-that-work-differently-in-the-playground)
  - [3.4 More than one file, and `go.mod`](#34-more-than-one-file-and-gomod)
  - [3.5 Tests and examples run too](#35-tests-and-examples-run-too)
  - [3.6 Sharing code well](#36-sharing-code-well)
  - [3.7 Edge cases and gotchas](#37-edge-cases-and-gotchas)
  - [3.8 Alternatives](#38-alternatives)
  - [3.9 Common mistakes](#39-common-mistakes)
  - [3.10 Practice](#310-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Command |
| --- | --- |
| Create a module for a new program | `go mod init example.com/hello` |
| Compile and run in one step | `go run .` |
| Pass arguments to the program | `go run . arg1 arg2 -flag` |
| Build an executable in this folder | `go build` (writes `hello`, or `hello.exe` on Windows) |
| Choose the output name | `go build -o bin/hello .` |
| Build for Windows from macOS/Linux | `GOOS=windows GOARCH=amd64 go build -o hello.exe .` |
| A fully static Linux binary | `CGO_ENABLED=0 go build .` |
| Smaller binary (no debug info) | `go build -ldflags="-s -w" .` |
| Set a variable at build time | `go build -ldflags="-X main.version=1.2.3" .` |
| See the Go version inside a binary | `go version -m ./hello` |
| Try code in the browser | [go.dev/play](https://go.dev/play) |

---

## 1. Hello world

### 1.1 Create the project

Every Go program lives in a **module**: a folder with a `go.mod` file. You will learn all about modules in [Modules first look](../06.modules-first-look/README.md); for now, two commands are enough:

```console
$ mkdir hello
$ cd hello
$ go mod init example.com/hello
go: creating new go.mod: module example.com/hello
```

`go.mod` now contains:

```text
module example.com/hello

go 1.27.5
```

Create a file named `main.go` in the same folder:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

Run it:

```console
$ go run .
Hello, World!
```

Output:

```text
Hello, World!
```

That's a complete Go program. Now let's understand every line.

### 1.2 Line by line

```go
package main
```

Every Go file starts with a **package clause**. A package is a group of `.go` files in one folder that are compiled together. The name `main` is special: it tells Go that this package is a **program** (an executable), not a library. Library packages have other names, like `fmt` or `strings`.

```go
import "fmt"
```

This makes the standard library package **`fmt`** (short for "format", pronounced "fumpt" or "format") available in this file. `fmt` prints and formats text. The quoted string is the package's **import path**. For standard library packages it is short (`"fmt"`, `"net/http"`); for other packages it looks like a URL (`"github.com/google/uuid"`).

```go
func main() {
```

`func` declares a function. The function named **`main`** in package `main` is the **entry point**: the program starts by running it, and **the program ends when `main` returns**. It takes no arguments and returns nothing. The opening brace `{` must be on the same line (section 1.5 explains why).

```go
	fmt.Println("Hello, World!")
```

This calls the function **`Println`** from package `fmt`. You always refer to things from another package as `package.Name`. `Println` prints its arguments followed by a **newline**. `"Hello, World!"` is a **string literal** in double quotes. The line is indented with a **tab**; that is the official Go style, and `gofmt` does it for you.

```go
}
```

The end of `main`. When it is reached, the program exits with status 0 (success).

### 1.3 Why `Println` starts with a capital letter

In Go, a name that starts with a **capital letter** is **exported**: visible outside its package. A lower-case name is private to its package. `fmt.Println` is exported, so you can call it. If you write `fmt.println`, you get:

```text
./main.go:6:6: undefined: fmt.println (but have Println)
```

Go is **case-sensitive** everywhere: `main`, `Main` and `MAIN` are three different names. This one rule replaces the `public`/`private` keywords of other languages.

### 1.4 Three ways to print

```go
package main

import "fmt"

func main() {
	fmt.Print("Hello", "World", 42, "\n")
	fmt.Print("a", 1, 2, "b", "\n")
	fmt.Println("Hello", "World", 42)
	fmt.Printf("Hello, %s! You are %d.\n", "Gopher", 16)
	fmt.Println("नमस्ते", "こんにちは", "👋")
}
```

Output:

```text
HelloWorld42
a1 2b
Hello World 42
Hello, Gopher! You are 16.
नमस्ते こんにちは 👋
```

| Function | Spaces between arguments | Newline at the end | Use it for |
| --- | --- | --- | --- |
| `fmt.Print` | only between two arguments when **neither is a string** (see `1 2` above) | no | rarely; when you control every character |
| `fmt.Println` | **always** | **yes** | quick, everyday output |
| `fmt.Printf` | you write them in the **format string** | only if you write `\n` | formatted output |

`Printf` replaces each **verb** (`%s`, `%d`, ...) with the next argument. The most common verbs:

| Verb | Prints | Example → output |
| --- | --- | --- |
| `%v` | any value in a default format | `Printf("%v", 3.5)` → `3.5` |
| `%d` | an integer | `Printf("%d", 42)` → `42` |
| `%s` | a string | `Printf("%s", "go")` → `go` |
| `%q` | a quoted string | `Printf("%q", "go")` → `"go"` |
| `%f`, `%.2f` | a floating-point number | `Printf("%.2f", 3.14159)` → `3.14` |
| `%t` | a boolean | `Printf("%t", true)` → `true` |
| `%T` | the **type** of the value | `Printf("%T", 42)` → `int` |
| `%%` | a literal `%` | `Printf("100%%")` → `100%` |

You will learn all the verbs in `01.basics/05.input-and-output`.

Go source files are **UTF-8**, and strings can hold any Unicode text, including emoji, as the last line shows.

### 1.5 Semicolons and the brace rule

Go's grammar uses semicolons to end statements, but you almost never type them. The compiler **inserts a semicolon at the end of a line** automatically when the line ends with an identifier, a literal, a closing bracket or one of a few keywords (`return`, `break`, ...).

That is why the opening brace must be on the same line:

```go
func main()
{
	fmt.Println("hi")
}
```

The line `func main()` ends with `)`, so a semicolon is inserted after it. That makes it a function declaration with no body, and the `{` on line 6 starts nothing:

```text
./main.go:6:1: syntax error: unexpected semicolon or newline before {
```

The same rule explains where you can break long lines. Break **after** an operator, never before:

```go
package main

import "fmt"

func main() {
	fmt.Println("one"); fmt.Println("two") // legal, but gofmt splits it into two lines
	total := 1 +
		2 // fine: the line ends with "+", so no semicolon is inserted
	fmt.Println(total)
}
```

Output:

```text
one
two
3
```

Breaking before the `+` does not do what you want:

```go
	x := 1
		+ 2      // a separate statement: "+2", which does nothing
```

```text
./main.go:7:3: +2 (untyped int constant 2) is not used
```

### 1.6 Comments

```go
package main

import "fmt"

// main is the entry point of the program.
// A comment directly above a declaration documents it (a "doc comment").
func main() {
	fmt.Println("comments are ignored by the compiler") // to the end of the line

	/* A block comment
	   can span several lines. */
	fmt.Println("done")
}
```

Output:

```text
comments are ignored by the compiler
done
```

Go code uses `//` almost everywhere. Comments placed directly before a declaration become its **documentation**, shown by `go doc` and on pkg.go.dev ([Reading the docs](../07.reading-the-docs/README.md)).

### 1.7 Code runs before `main`: package variables and `init`

`main` is where *your* program logic starts, but two things run before it: package-level variable initialisation, then every `init` function, in the order they appear:

```go
package main

import "fmt"

var greeting = makeGreeting()

func makeGreeting() string {
	fmt.Println("1. package-level variables are initialised")
	return "hello"
}

func init() {
	fmt.Println("2. first init runs")
}

func init() {
	fmt.Println("3. second init runs")
}

func main() {
	fmt.Println("4. main runs:", greeting)
}
```

Output:

```text
1. package-level variables are initialised
2. first init runs
3. second init runs
4. main runs: hello
```

Imported packages are initialised **before** the package that imports them, so `fmt` is fully ready before any of this runs. `init` is useful for one-time setup, but keep it rare and simple; most programs need none. The full rules are in `01.basics/07.functions`.

### 1.8 How a program ends: exit codes

A program reports success or failure to whoever started it (your shell, a script, CI, Kubernetes) with an **exit code**: `0` means success, anything else means failure.

| How the program ends | Exit code |
| --- | --- |
| `main` returns | `0` |
| `os.Exit(n)` | `n` (deferred functions are **not** run) |
| An unrecovered **panic** (a crash) | `2`, and a stack trace on standard error |
| Killed by a signal (`Ctrl+C`) | depends on the OS (typically 130 for `Ctrl+C` in a shell) |

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("deferred: never printed, because os.Exit skips defers")
	fmt.Println("before exit")
	os.Exit(3)
}
```

```console
$ go build -o exitdemo . && ./exitdemo; echo "exit code: $?"
before exit
exit code: 3
$ go run .
before exit
exit status 3
```

> **Edge case: `go run` reports the exit code differently.** With `go run`, the `go` command prints `exit status 3` and then **itself** exits with status `1`, not `3`. If a script needs the real exit code, build the binary and run it.

A panic, for example writing to a `nil` map:

```go
package main

func main() {
	var m map[string]int
	m["x"] = 1
}
```

```console
$ go run .
panic: assignment to entry in nil map

goroutine 1 [running]:
main.main()
	/home/you/hello/main.go:5 +0x28
exit status 2
```

The message tells you **what** went wrong and the stack trace tells you **where** (`main.go:5`). Panics are for bugs; normal failures are returned as `error` values (taught in `01.basics/14.errors`).

### 1.9 Reading command-line arguments and input

Arguments after the program name are in `os.Args`. `os.Args[0]` is the program itself:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("number of arguments:", len(os.Args)-1)
	for i, arg := range os.Args[1:] {
		fmt.Printf("arg %d: %q\n", i+1, arg)
	}
}
```

```console
$ go run . hello "two words" 42
number of arguments: 3
arg 1: "hello"
arg 2: "two words"
arg 3: "42"
```

Reading a line the user types (standard input):

```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Print("What is your name? ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println("\nno input:", err)
		return
	}
	name := strings.TrimSpace(line)
	fmt.Printf("Hello, %s!\n", name)
}
```

```console
$ go run .
What is your name? Gopher
Hello, Gopher!
$ echo "Ada" | go run .
What is your name? Hello, Ada!
$ go run . < /dev/null
What is your name? 
no input: EOF
```

The second run shows input coming from a pipe (the typed text is not echoed, so the output joins up). The third shows the **edge case** of no input at all: `ReadString` returns `io.EOF`, which a careful program handles. For flags such as `-name Gopher`, use the `flag` package (you will use it in the [Greeting CLI project](../08.projects/README.md)).

### 1.10 A program with more than one file

A package can be split across many files in the same folder. They all share the same package name and can use each other's names freely, no import needed:

```go
// main.go
package main

import "fmt"

func main() {
	fmt.Println(greeting("Gopher"))
}
```

```go
// greet.go
package main

func greeting(name string) string {
	return "Hello, " + name + "!"
}
```

```console
$ go run .
Hello, Gopher!
$ go run main.go
# command-line-arguments
./main.go:6:14: undefined: greeting
```

`go run .` compiles **every** `.go` file of the package in the folder. `go run main.go` compiles **only** `main.go`, so `greeting` is missing. This is the most common beginner surprise with multiple files, and the reason to prefer `go run .` ([section 2.3](#23-what-you-can-pass-to-go-run-and-go-build)).

### 1.11 File names that change what is compiled

The name of a `.go` file usually does not matter (`main.go` is just a convention). But some names have special meaning:

| File name | Effect |
| --- | --- |
| `xxx_test.go` | A **test** file: ignored by `go build` and `go run`, used by `go test` |
| `xxx_linux.go`, `xxx_windows.go`, `xxx_darwin.go`, ... | Only compiled for that **operating system** |
| `xxx_amd64.go`, `xxx_arm64.go`, ... | Only compiled for that **CPU architecture** |
| `xxx_linux_arm64.go` | Only for that OS **and** architecture |
| starting with `_` or `.` | **Ignored** completely |
| a file with `//go:build ignore` at the top | Ignored unless named explicitly |

So these surprising errors can happen with a one-file program:

```console
$ ls
go.mod  main_windows.go
$ go run .            # on Linux or macOS
package example.com/hello: build constraints exclude all Go files in /home/you/hello

$ ls
go.mod  hello_test.go
$ go run .
example.com/hello: no non-test Go files in /home/you/hello

$ ls
go.mod  _main.go
$ go run .
no Go files in /home/you/hello
```

### 1.12 The beginner error catalogue

You will see all of these in your first week. Each was produced by changing one thing in the hello-world program. Recognise them and you will fix them in seconds.

| You wrote | Go says | Why |
| --- | --- | --- |
| `import "os"` but never used `os` | `"os" imported and not used` | Unused imports are **errors**, to keep code clean and builds fast. Remove it (your editor can do it on save) |
| `x := 5` and never used `x` | `declared and not used: x` | Unused local variables are errors too. Use it or delete it. `_ = x` silences it while experimenting |
| `{` on the next line | `syntax error: unexpected semicolon or newline before {` | Semicolon insertion (section 1.5) |
| `fmt.println(...)` | `undefined: fmt.println (but have Println)` | Lower-case names are not exported |
| `'hi'` in single quotes | `more than one character in rune literal` | Single quotes are for **one character** (a rune). Strings use `"..."` or `` `...` `` |
| `package hello` instead of `package main` | `package example.com/hello is not a main package` | Only package `main` can be run |
| `func Main()` instead of `func main()` | `function main is undeclared in the main package` | The entry point must be called exactly `main` |
| `func main(args []string)` or `func main() int` | `func main must have no arguments and no return values` | Use `os.Args` for arguments and `os.Exit` for the exit code |
| No `go.mod` in the folder | `go: go.mod file not found in current directory or any parent directory; see 'go help modules'` | Run `go mod init` first |

Here is the first one exactly as you will see it. The format is always `file:line:column: message`:

```text
# example.com/hello
./main.go:5:2: "os" imported and not used
```

The first line names the package being compiled. `./main.go:5:2` means file `main.go`, line 5, column 2. Most editors let you click it.

### 1.13 Formatting: let `gofmt` do it

You never need to think about indentation, spaces around operators, or alignment. `gofmt` decides:

```console
$ cat ugly.go
package main
import "fmt"
func   main( ){
fmt.Println( "Hello, World!" )}
$ gofmt -w ugly.go       # -w rewrites the file
$ cat ugly.go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

With format-on-save in your editor ([Editor and gopls](../03.setup/README.md#3-editor-and-gopls)) this happens automatically. More in [go fmt, go vet and go doc](../05.the-go-command/README.md#2-go-fmt-go-vet-and-go-doc).

### 1.14 Common mistakes

| Mistake | Fix |
| --- | --- |
| Forgetting `go mod init` | Every program needs a `go.mod` |
| Opening brace on its own line | Keep `{` on the same line as `func`, `if`, `for` |
| `fmt.println` | `fmt.Println`: exported names start with a capital letter |
| Single quotes for strings | `"double quotes"` |
| Breaking a line before an operator | Break after it |
| `go run main.go` with several files | `go run .` |
| Naming your only file `main_test.go` or `main_windows.go` | Call it `main.go` |
| Using `os.Exit` after `defer` and expecting the defer to run | `os.Exit` skips defers. Return from `main` instead, or run cleanup first |
| Using the built-in `println` instead of `fmt.Println` | The built-in writes to **standard error**, its format is not guaranteed, and it may be removed. It exists for debugging the runtime |

### 1.15 Practice

1. Write hello world from memory, without looking. Run it.
2. Make each mistake in the error catalogue (1.12) once and read the message. Add the ones that surprised you to your error diary.
3. Change the program to print your name, your age with `%d`, and the type of your age with `%T`.
4. Split your program into two files, as in 1.10. Run it with `go run .` and with `go run main.go`. Explain the difference.
5. Write a program that prints all its command-line arguments in reverse order.
6. Write a program that exits with status 4 if it gets no arguments. Check the status with `echo $?` after building it.
7. Predict the output of `fmt.Print("x", 1, 2, true, "y")`, then run it.

---

## 2. go run vs go build

### 2.1 Go is compiled

Go is a **compiled** language: before a program can run, the compiler translates the source code into **machine code** for a specific operating system and CPU, and the linker packs it, with the Go runtime and all the packages it uses, into **one executable file**.

```text
main.go ─┐
greet.go ─┼─► compile (each package) ─► link ─► hello   (one executable, ~2 MB)
fmt, os ──┘     results cached in GOCACHE
```

`go run` and `go build` both do this. The difference is what happens to the executable.

### 2.2 The difference

| | `go run .` | `go build` |
| --- | --- | --- |
| Compiles the program | yes | yes |
| Where the executable goes | a cache folder; you never see it | the current folder (or `-o` path) |
| Runs it | **yes**, immediately | no |
| Passes arguments | everything after the package goes to your program | no (there is nothing to run) |
| Exit code | prints `exit status N`, and itself exits with `1` | your binary returns its real code when you run it |
| Use it for | development: edit → run → edit | producing a program to ship, install or run many times |

```console
$ go run .
Hello, World!

$ go build
$ ls
go.mod  hello  main.go
$ ./hello
Hello, World!
$ ls -la hello
-rwxr-xr-x 1 you you 2354961 Dec 15 10:55 hello
```

The binary is named after the **last element of the module path** (`example.com/hello` → `hello`). On Windows it is `hello.exe` and you run it with `.\hello.exe`. The file runs on its own: you can copy it to another machine with the same OS and CPU and run it there, **with no Go installed**.

> **Edge case: `go run` is not slower to start your program.** Both commands compile first and reuse the build cache. Since Go 1.24, the executable `go run` builds is also cached, so running an unchanged program a second time skips linking too.

```console
$ go run -n .         # -n prints what would be done, without doing it
/home/you/.cache/go-build/9b/9b1316aa1da7...-d/hello
```

### 2.3 What you can pass to `go run` and `go build`

Both take either **packages** or a list of **files**:

| Argument | Meaning |
| --- | --- |
| `.` | The package in the current folder (recommended) |
| `./cmd/server` | The package in that folder |
| `example.com/hello` | A package by import path |
| `./...` | This folder **and every folder below it** (build only, see below) |
| `main.go greet.go` | Exactly these files, treated as one package |
| `example.com/tool@v1.2.3` | A remote program at a version (run only; see [go build, go run and go install](../05.the-go-command/README.md#1-go-build-go-run-and-go-install)) |

Arguments for **your** program come after the package:

```console
$ go run . a b "c d"
hello from greet.go 3 args: [a b c d]
$ go run . -v --name=x          # flags after the package belong to your program
hello from greet.go 2 args: [-v --name=x]
$ go run -race .                # flags before the package belong to `go run`
```

Rules for what `go build` writes:

| You run | It writes |
| --- | --- |
| `go build` or `go build .` (a `main` package) | an executable named after the package path |
| `go build ed.go rx.go` | an executable named after the **first file** (`ed`) |
| `go build ./...` when it matches **exactly one** `main` package | that one executable |
| `go build ./...` with **several** `main` packages, or a non-main package | **nothing**: it only checks that everything compiles |
| `go build -o out/ ./...` (note the trailing `/`) | every executable, into `out/` |
| `go build -o bin/app .` | exactly `bin/app` (folders are created) |

> **Edge case: `go build ./...` as a quick "does everything compile?" check.** Because it discards the results when there are several programs, it is a fast way to check a whole repository. `go vet ./...` checks even more ([go fmt, go vet and go doc](../05.the-go-command/README.md#2-go-fmt-go-vet-and-go-doc)).

### 2.4 Build for any operating system (cross-compiling)

Set `GOOS` (operating system) and `GOARCH` (CPU) and Go builds for that platform, from any machine, with no extra tools:

```console
$ GOOS=windows GOARCH=amd64 go build -o hello.exe .
$ GOOS=darwin  GOARCH=arm64 go build -o hello-mac .
$ GOOS=linux   GOARCH=arm64 go build -o hello-pi .
$ file hello.exe hello-mac
hello.exe: PE32+ executable (console) x86-64, for MS Windows, 16 sections
hello-mac: Mach-O 64-bit arm64 executable, flags:<|DYLDLINK|PIE>
```

In PowerShell:

```console
PS> $env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -o hello-linux .
PS> Remove-Item Env:GOOS, Env:GOARCH        # don't forget, or every later build targets Linux
```

Common targets:

| `GOOS/GOARCH` | Machine |
| --- | --- |
| `linux/amd64` | Most servers and cloud VMs, Intel/AMD PCs running Linux |
| `linux/arm64` | AWS Graviton, Raspberry Pi 4/5 (64-bit OS), ARM servers |
| `darwin/arm64` | Apple Silicon Macs |
| `darwin/amd64` | Intel Macs |
| `windows/amd64` | Most Windows PCs |
| `windows/arm64` | ARM Windows laptops |
| `js/wasm`, `wasip1/wasm` | WebAssembly |

`go tool dist list` prints all of them (47 in Go 1.27).

> **Edge case: cgo stops cross-compiling.** If your program (or a dependency) uses C code through **cgo**, cross-compiling needs a C cross-compiler. When cross-compiling, Go turns cgo off by default (`CGO_ENABLED=0`), so packages that *require* C fail to build. Pure-Go programs never hit this.

### 2.5 Static binaries and `CGO_ENABLED`

On Linux, a plain hello world is already **statically linked**: it depends on nothing outside itself. But a few standard packages (notably `net` for DNS, and `os/user`) use the system's C library when cgo is available, which makes the binary **dynamically linked**:

```console
$ go build -o n . && file n             # a program that imports "net"
n: ELF 64-bit LSB executable, x86-64, ..., dynamically linked, interpreter /lib64/ld-linux-x86-64.so.2, ...
$ CGO_ENABLED=0 go build -o n . && file n
n: ELF 64-bit LSB executable, x86-64, ..., statically linked, ...
```

A static binary runs in the tiniest containers (`FROM scratch`, distroless) and on any Linux distribution. That is why you will see `CGO_ENABLED=0` in most Dockerfiles for Go services. The pure-Go versions of `net` and `os/user` work fine for almost all programs.

### 2.6 Binary size and other build flags

```console
$ go build -o hello . && ls -la hello
-rwxr-xr-x 1 you you 2354961 Dec 15 10:55 hello
$ go build -ldflags="-s -w" -o hello-small . && ls -la hello-small
-rwxr-xr-x 1 you you 1523872 Dec 15 10:55 hello-small
```

Why is hello world 2.3 MB? The binary contains the **Go runtime** (garbage collector, goroutine scheduler, memory allocator), the parts of `fmt` and its dependencies that are used, and **debug information**. A bigger program does not grow proportionally: a real web server is often 10–20 MB.

| Flag | Effect |
| --- | --- |
| `-o path` | Output file (or folder if it ends with `/`) |
| `-ldflags="-s -w"` | Drop the symbol table and DWARF debug info: about 35% smaller. Stack traces still work; debuggers do not |
| `-trimpath` | Remove your local folder paths from the binary (privacy, reproducible builds). Stack traces show `example.com/hello/main.go` instead of `/home/you/hello/main.go` |
| `-race` | Build with the data-race detector (slower; for testing) |
| `-v` | Print the names of packages as they are compiled |
| `-x` | Print every command the build runs |
| `-a` | Rebuild everything, ignoring the cache (rarely needed) |
| `-buildvcs=false` | Don't stamp Git information into the binary |
| `-C dir` | Change to `dir` first (must be the first flag) |

`-trimpath` in action, on a program that panics:

```console
$ go build -o p . && ./p
...
main.main()
	/home/you/hello/main.go:3 +0x25
$ go build -trimpath -o p . && ./p
...
main.main()
	example.com/hello/main.go:3 +0x25
```

### 2.7 Stamping a version into the binary

Two ways to know which version of your program is running.

**1. Set a variable at link time with `-X`.** The variable must be a package-level `string` variable (not a constant), named with its full package path:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

var version = "dev" // can be replaced at build time with -ldflags "-X main.version=..."

func main() {
	fmt.Println("version variable:", version)
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build info")
		return
	}
	fmt.Println("module version:", info.Main.Version)
	for _, s := range info.Settings {
		if s.Key == "vcs.modified" {
			fmt.Println("uncommitted changes:", s.Value)
		}
	}
}
```

Output with `go run .`:

```text
version variable: dev
module version: (devel)
```

```console
$ go build -ldflags="-X main.version=1.2.3" -o app . && ./app
version variable: 1.2.3
module version: (devel)
```

**2. Let Go stamp it from Git.** When you `go build` inside a Git repository, Go records the commit, its time and whether there were uncommitted changes. Since **Go 1.24** it also sets the **module version** from the Git tag:

```console
$ git init && git add . && git commit -m init
$ go build -o app . && ./app
version variable: dev
module version: v0.0.0-20261215111039-e75a7a42ebbb      # a "pseudo-version": time + commit
uncommitted changes: false
$ git tag v1.4.0
$ go build -o app . && ./app
version variable: dev
module version: v1.4.0
uncommitted changes: false
$ touch notes.txt                                         # any untracked or changed file
$ go build -o app . && ./app
version variable: dev
module version: v1.4.0+dirty
uncommitted changes: true
```

> **Edge cases of VCS stamping.**
> - `go run` never stamps VCS information (it always shows `(devel)`).
> - **Untracked files** count as changes, so a stray file (or the binary you just built inside the repository!) makes the version `+dirty`. Build into a folder that Git ignores.
> - In CI without the `.git` folder, or without the `git` command, the build fails with `error obtaining VCS status`. Add `-buildvcs=false`.
> - `go version -m ./app` shows the same information for any binary.

### 2.8 When to use which

| Situation | Use |
| --- | --- |
| Trying something, edit-run loops | `go run .` |
| A script-like tool you run once | `go run .` (or `go run example.com/tool@latest`) |
| You need the real exit code in a script | `go build`, then run the binary |
| Shipping to a server, a container or a colleague | `go build` (with `CGO_ENABLED=0`, `-trimpath`, maybe `-ldflags="-s -w"`) |
| Installing a tool on your own machine | `go install` ([go build, go run and go install](../05.the-go-command/README.md#1-go-build-go-run-and-go-install)) |
| Checking that a whole repository compiles | `go build ./...` (and `go vet ./...`) |

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Committing the built binary to Git | Add it to `.gitignore`; build into `bin/` |
| Forgetting `./` when running a binary on macOS/Linux | `./hello` (the current folder is not on `PATH`) |
| `GOOS=windows` stays set in PowerShell | Remove it after cross-compiling |
| Expecting `go build ./...` to produce binaries for many programs | Use `go build -o bin/ ./...` |
| Checking `$?` after `go run` | It is `1` for any failure. Build and run the binary |
| Using `-ldflags -X main.Version` when the variable is `version` | `-X` silently does nothing if the name doesn't match exactly (case-sensitive). Print the variable to check |
| Using `-X` on a `const` | Only `var`s of type `string` can be set |

### 2.10 Practice

1. Build your hello world. How big is the binary? Build it again with `-ldflags="-s -w"` and compare.
2. Cross-compile for `windows/amd64`, `darwin/arm64` and `linux/arm64`. Use `file` (macOS/Linux) to check each.
3. Write a program with `var version = "dev"`, set it with `-X`, and print it.
4. Put your program in a Git repository, tag it `v0.1.0`, build, and run `go version -m` on the binary. Find `vcs.revision`.
5. Make a folder with two programs, `cmd/a` and `cmd/b`. What does `go build ./...` produce? And `go build -o bin/ ./...`?
6. Run a program with a panic using `go run .`, then build it and run the binary. Compare the exit codes with `echo $?`.

---

## 3. Go Playground

### 3.1 What it is

The **Go Playground** at **[go.dev/play](https://go.dev/play)** is a web page where you can write, run, format and share Go programs **without installing anything**. Your code is sent to Go's servers, compiled, vetted and run in a sandbox, and the output is sent back.

Use it to:

- try something quickly, on any computer or phone;
- **share code** when asking a question (people can run your exact code with one click);
- check how something behaves in a **different Go version**;
- run the examples in this repository before you have installed Go.

### 3.2 The buttons

| Button / control | What it does |
| --- | --- |
| **Run** (`Shift+Enter`) | Compile (with `go vet`), run, and show the output below |
| **Format** | Run `gofmt` on your code. With **Imports** ticked, it also adds and removes imports automatically |
| **Share** | Save the code and give you a permanent link like `https://go.dev/play/p/AbCdEf12345` |
| Version menu | Choose **Go 1.27**, **Go 1.26** (the two supported releases), or **Go dev branch** (the unreleased next version) |
| Examples menu | Ready-made programs: hello world, concurrency, generics, tests, multiple files, ... |

### 3.3 Things that work differently in the Playground

The Playground is a sandbox, so some things are deliberately limited:

| Thing | In the Playground |
| --- | --- |
| **Time** | The clock starts at **2009-11-10 23:00:00 UTC** (the day Go was announced), and `time.Sleep` does not really wait. This makes output deterministic so results can be cached |
| **Network** | No access to the internet |
| **Files** | No access to any real file system; nothing persists between runs |
| **Standard input** | There is none (reading `os.Stdin` gets end-of-file immediately) |
| **Resources** | Limited run time, CPU and memory. Long or heavy programs are killed |
| **Output** | Only standard output and standard error are shown |
| **Randomness** | Real randomness is available (`math/rand/v2` is seeded randomly), but since output for identical code is cached, a shared link may show the same "random" result |
| **Benchmarks** | Not supported |

The time behaviour surprises everyone the first time:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	fmt.Println("now:", start.UTC().Format(time.DateTime))
	time.Sleep(2 * time.Hour)
	fmt.Println("slept for", time.Since(start))
}
```

Output **in the Playground** (instant, even though it "sleeps" 2 hours):

```text
now: 2009-11-10 23:00:00
slept for 2h0m0s
```

On your machine, the same program prints today's date and really waits two hours (press `Ctrl+C` to stop it). Never draw conclusions about **performance** or **timing** from the Playground.

### 3.4 More than one file, and `go.mod`

You can put several files in one Playground program. Start each file with a line `-- filename --`. This format is called **txtar**:

```text
package main

import (
	"fmt"

	"play.ground/greet"
)

func main() {
	fmt.Println(greet.Hello("Gopher"))
}
-- go.mod --
module play.ground
-- greet/greet.go --
package greet

func Hello(name string) string {
	return "Hello, " + name + "!"
}
```

Output:

```text
Hello, Gopher!
```

The first file (before any `-- name --` line) is `prog.go`. Files can be in sub-folders (`greet/greet.go`), which makes them separate packages. Adding a `go.mod` lets you name the module; you can also `require` public third-party modules in it, and the Playground downloads them from the module proxy.

### 3.5 Tests and examples run too

If the program has **no `main` function** but has tests or examples, the Playground runs them as `go test` would:

```text
package main

import "testing"

func Add(a, b int) int { return a + b }

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
}
```

Output:

```text
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
PASS
```

### 3.6 Sharing code well

When you ask for help (forum, Slack, Stack Overflow, a colleague), a Playground link is the best way to show a problem:

1. Reduce the code to the **smallest program** that still shows the problem.
2. Click **Format** so it looks like normal Go.
3. Click **Run** so you can describe the actual output.
4. Click **Share** and post the link, together with what you **expected** and what **happened**.

> **Edge case: shared code is public.** Anyone who has the link can see the code, and links do not expire. **Never paste secrets** (API keys, passwords, private company code) into the Playground.

### 3.7 Edge cases and gotchas

| Gotcha | Explanation |
| --- | --- |
| Extra warnings above the output | The Playground runs `go vet` before running and shows what it finds. A `Printf` with a wrong verb is reported there, while locally `go run` would run it silently |
| Unused imports or variables | Still compile errors. Use **Format** with **Imports** ticked to fix imports |
| Goroutine output order looks fixed | It is deterministic in the Playground; on a real machine it may vary |
| `time.Now()` is always 2009 | By design (section 3.3) |
| A program that never ends | Killed after a timeout, with `timeout running program` |
| Output is cut off | There is an output size limit; print less |
| A shared link shows code from an old Go version | The link stores the code, not the version. Pick a version before running |

### 3.8 Alternatives

| Tool | When |
| --- | --- |
| Your own machine (`go run .`) | Anything real: timing, files, network, benchmarks |
| [goplay.tools](https://goplay.tools) | A community playground with a richer editor and more options. Same sandbox ideas |
| Your editor's "Run" button | Same as `go run`, with debugging |

### 3.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Measuring speed in the Playground | Benchmark locally (`go test -bench`, taught in `01.basics/16.testing-basics`) |
| Expecting HTTP requests to work | There is no network; use `httptest` to simulate, or run locally |
| Pasting a huge program when asking for help | Shrink it to the smallest example that shows the problem |
| Sharing secrets in a link | Never paste secrets; links are public and permanent |

### 3.10 Practice

1. Open [go.dev/play](https://go.dev/play), run hello world, then click **Share** and open the link in a private browser window.
2. Run the `time.Sleep(2 * time.Hour)` program in the Playground and then on your machine (stop it with `Ctrl+C`). Explain the difference.
3. Remove the `import "fmt"` line, tick **Imports**, and click **Format**. What happened?
4. Build the two-file `greet` program with txtar in the Playground.
5. Write a function and a test for it, with no `main`, and run it in the Playground.
6. Switch the version to **Go 1.26** and write a generic method (a method with its own type parameters, new in Go 1.27). What error do you get? Switch back to 1.27.

---

## Summary

- A Go program is a **module** (`go.mod`) with a package **`main`** that has a function **`main`**. Execution starts after package variables and `init` functions, and ends when `main` returns (exit code 0), at `os.Exit(n)` (defers skipped) or at a panic (exit code 2).
- Exported names start with a **capital letter**. Semicolons are inserted automatically, so `{` stays on the same line and lines break after operators. Unused imports and variables are **errors**.
- `go run .` compiles and runs (all files of the package); `go build` writes an executable. Cross-compile with `GOOS`/`GOARCH`; `CGO_ENABLED=0` makes static binaries; `-ldflags="-s -w"` shrinks them; `-trimpath` hides local paths; `-X` and Git tags stamp versions.
- The **Playground** runs, formats and shares code in the browser, with a fixed clock (2009-11-10 23:00 UTC), no network, no files and limited resources.

## You are ready to move on when

- [ ] You can write hello world from memory and explain each line.
- [ ] You recognise every error in the beginner error catalogue.
- [ ] You can explain the difference between `go run .` and `go run main.go`.
- [ ] You can build a binary for another operating system and stamp a version into it.
- [ ] You know the exit code of a normal return, `os.Exit(3)` and a panic.
- [ ] You can share a working Playground link, and know what does not work there.

---

[← 03.setup](../03.setup/README.md) | [↑ 00.introduction](../README.md) | [05.the-go-command →](../05.the-go-command/README.md)
