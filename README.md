# Go: From Fundamentals to Production

Learn Go through a practical, progressive tutorial. This page introduces the language, helps you run your first program, and points you to the complete learning path.

## What is Go?

Go (often called Golang) is a compiled, statically typed programming language created for simple, dependable software. It combines a small, readable language design with native performance and a powerful standard library.

Go is widely used for APIs, command-line tools, cloud infrastructure, distributed systems, and backend services. A Go application builds into a self-contained executable, which makes deployment straightforward.

## Why Go?

- **Simple and readable:** Go deliberately keeps its syntax and language features compact.
- **Fast feedback:** compilation, formatting, testing, and static checks are built into the everyday toolchain.
- **Native performance:** Go compiles to machine code and has an efficient runtime.
- **Built-in concurrency:** goroutines and channels make it practical to handle many independent tasks.
- **Strong standard library:** networking, HTTP, JSON, testing, file I/O, and profiling are available without a large framework.
- **Production-ready tooling:** `gofmt`, `go test`, `go vet`, profiling, and race detection encourage consistent, reliable code.

## Install Go

Install Go from [go.dev/dl](https://go.dev/dl), then confirm it is available:

```bash
go version
```

Create a new project and initialize a module:

```bash
mkdir hello-go
cd hello-go
go mod init example.com/hello-go
```

## Hello, World!

Create a file named `main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

Run the program:

```bash
go run .
```

`package main` identifies an executable program. The `main` function is where execution begins, and `fmt.Println` prints a line to the terminal.

## Core concepts to learn first

| Concept | What it means | Tutorial |
| --- | --- | --- |
| Variables and types | Store typed values; learn declarations, inference, and zero values | [01.variables](01.fundamentals/01.variables.md) |
| Constants and operators | Define fixed values and write expressions | [03.constants](01.fundamentals/03.constants.md) |
| Control flow | Make decisions and repeat work with `if`, `switch`, and `for` | [07.control-flow](01.fundamentals/07.control-flow.md) |
| Functions | Organize code into reusable, testable behavior | [09.functions](01.fundamentals/09.functions.md) |
| Collections | Work with arrays, slices, maps, and strings | [13.slices](01.fundamentals/13.slices.md) |
| Structs and methods | Model data and attach behavior to it | [17.structs](01.fundamentals/17.structs.md) |
| Errors | Handle expected failures explicitly and idiomatically | [20.error-handling](01.fundamentals/20.error-handling.md) |
| Files and JSON | Read, write, and exchange application data | [22.files](01.fundamentals/22.files.md) |

## Essential Go commands

```bash
go run .          # compile and run the current program
go build ./...    # compile all packages
go fmt ./...      # format source code
go test ./...     # run tests
go vet ./...      # report common mistakes
go mod tidy       # synchronize module dependencies
```

## Get started

Start with [Variables and declarations](01.fundamentals/01.variables.md), then follow the [Fundamentals index](01.fundamentals/README.md) in order.

## Learning path

| Stage | What you will learn | Start here |
| --- | --- | --- |
| Fundamentals | Syntax, types, control flow, collections, files, JSON, and errors | [Fundamentals index](01.fundamentals/README.md) |
| Advanced | Interfaces, generics, concurrency, networking, testing, and performance | [Advanced index](02.advanced/README.md) |
| Production | Architecture, data, observability, security, delivery, and distributed systems | [Pro-level index](03.pro-level/README.md) |

## Quick start roadmap

1. Work through the [Fundamentals](01.fundamentals/README.md) lessons in order.
2. Complete the [100 fundamentals challenges](01.fundamentals/26.challenges.md).
3. Build a project from [Fundamentals projects](01.fundamentals/27.projects.md).
4. Continue into [Advanced](02.advanced/README.md), then [Pro-level](03.pro-level/README.md).

## Full tutorial index

- [Fundamentals](01.fundamentals/README.md) — Variables through random values, plus challenges and projects.
- [Advanced](02.advanced/README.md) — Deep pointers, generics, concurrency, networking, testing, and performance.
- [Pro-level](03.pro-level/README.md) — Architecture, APIs, data stores, messaging, observability, security, CI/CD, and cloud-native delivery.

## How to use this repository

Each section has an index README for website navigation. Lessons and practice files use numbered Markdown filenames so they render in a predictable order when this repository is consumed as a submodule.
