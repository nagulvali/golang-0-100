# Introduction

This folder introduces Golang from first principles: what it is, why it exists, how the language evolved, and the tools you use every day as a Go developer.

## What is Golang?

Golang, often called Go, is a statically typed, compiled programming language designed for simplicity, performance, and productivity. It was created by Google engineers to provide fast compilation, a clean syntax, built-in concurrency support, and robust tooling for building modern server-side and cloud-native systems.

## Why Go?

- **Simplicity**: Go has a small, readable syntax that is easy to learn and maintain.
- **Performance**: Compiled binaries run fast and include minimal runtime overhead.
- **Concurrency**: Built-in goroutines and channels make concurrent programming accessible.
- **Tooling**: Go ships with a powerful toolchain for formatting, testing, building, and dependency management.
- **Deployment**: Static binaries are easy to deploy across platforms.
- **Ecosystem**: Strong standard library, mature web frameworks, cloud-native libraries, and growing community support.

## History

Go was started at Google in 2007 by Robert Griesemer, Rob Pike, and Ken Thompson. It was publicly announced in 2009 and has since become a popular language for backend services, DevOps tooling, distributed systems, and cloud infrastructure. The language was designed to address issues in existing systems languages while preserving performance and safety.

## Common Go use cases

- Web servers and REST APIs
- Microservices and distributed systems
- Command-line tools and utilities
- Cloud-native applications and infrastructure tooling
- Networking, proxies, and middleware
- DevOps automation and developer tools

## Go CLI tools

The Go toolchain is centered on the `go` command.

- `go run` – compile and execute Go programs in one step
- `go build` – compile packages and produce binaries
- `go test` – run tests and benchmarks
- `go fmt` – automatically format Go source code
- `go vet` – analyze code for common issues
- `go mod` – manage dependencies with modules
- `go env` – inspect Go environment variables

## Installation and environment

1. Download Go from the official website: https://go.dev/dl/
2. Install the appropriate package for your operating system.
3. Verify the installation with:

```bash
go version
go env
```

4. Configure your workspace if needed. With modules, a single project can live anywhere on your filesystem.

## Project structure and modules

Go uses modules to manage dependencies and versions. A module is defined by a `go.mod` file at the project root.

A simple Go project structure:

```text
00.introduction/
  main.go
  go.mod
  README.md
```

Use `go mod init <module-name>` to create a new module.

## Hello World example

The file `main.go` in this folder contains a basic Go program that prints `Hello, Go!`.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

## Learning path

This introduction establishes the foundation for the rest of the roadmap. After this section, move on to `01.fundamentals` to learn the core language features in depth.
