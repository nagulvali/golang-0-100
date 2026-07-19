# Packages in Go

## Introduction

Packages are Go's unit of code organization and encapsulation. They group related code (types, functions, variables, constants) and define package-level visibility and APIs. Understanding packages, modules, and the Go toolchain (go command) is essential for building, publishing, and consuming reusable Go libraries and applications.

This guide covers package structure, naming, module system (`go mod`), visibility and exports, importing (aliases, dot, blank), package initialization, documentation, testing, publishing (pkg.go.dev, proxy), semantic import versioning, and practical workflows for developing and releasing packages.

## Why this matters

Packages make code modular, reusable, and maintainable. Proper package design affects API ergonomics, dependency management, build reproducibility, and long-term maintainability. Publishing packages correctly ensures users can reliably consume your code.

## Learning objectives

- Understand package and module concepts (`package` vs `module`)
- Create packages and modules, manage dependencies with `go mod`
- Control visibility with exported/unexported identifiers
- Import packages using aliases, dot imports, and blank imports; know when to use each
- Write package documentation and examples for `godoc`/pkg.go.dev
- Publish packages and manage versions (Semantic Import Versioning)
- Use `go test`, `go vet`, `go fmt`, `go doc`, and `golangci-lint` in package workflows
- Organize large projects (internal, cmd, pkg, api)

## Package basics: declaration and files

Every source file starts with a `package` clause. Files in the same directory that share the same package name belong to the same package.

```go
package mathutil

// exported function
func Add(a, b int) int { return a + b }

// unexported helper
func compute() {}
```

Package name best practices:

- Use a short, lower-case package name (e.g., `http`, `json`, `sql`).
- The package name is the identifier users import (unless using aliasing).
- For packages intended to be used as `pkg.Action`, choose a noun or domain name; for packages with types intended to be instantiated, package name can be the domain.

Directory layout:

- Each package is typically a directory under the module root.
- Keep package responsibilities focused — a package should have a single responsibility.

Example layout:

```
module github.com/you/project

/cmd/app/        # main packages for executables
/pkg/            # library packages intended for external use
/internal/       # packages only importable inside module
/api/            # protobufs, openapi, generated code
```

## Exports and visibility

- Identifiers (types, funcs, consts, vars) are exported if they start with an uppercase letter.
- Unexported identifiers (lowercase) are package-private.

Example:

```go
type client struct{}     // unexported type
type Client struct{}     // exported type

func newClient() *client {}
func NewClient() *Client {}
```

Use unexported fields and constructors to enforce invariants and control API surface.

## Package initialization and `init()`

Packages can define `init()` functions which run before `main()` and after dependencies' `init()`.

```go
func init() {
	// setup global state
}
```

Avoid heavy work in `init()` (network calls, heavy allocations). Prefer explicit initialization functions.

## Importing packages

Basic import:

```go
import "fmt"
fmt.Println("ok")
```

Multiple imports:

```go
import (
	"fmt"
	m "github.com/you/project/pkg/math"
)
```

Import forms:

- Alias import: `m "pkg/path"` — use short names or disambiguate
- Dot import: `. "pkg/path"` — brings exported identifiers into current namespace (use sparingly; mainly for tests or convenience)
- Blank import: `_ "pkg/path"` — import solely for side effects (e.g., registering drivers)

Examples:

```go
import _ "net/http/pprof" // registers pprof handlers via init()
. "github.com/stretchr/testify/assert" // used only in tests sometimes
```

## Modules and `go.mod`

Modules are the unit of versioned distribution. Initialize a module with `go mod init`.

```sh
go mod init github.com/you/project
```

Key `go mod` commands:

- `go mod tidy` — add/remove dependencies to match imports
- `go get` — add or upgrade modules
- `go list -m all` — list modules
- `go mod vendor` — vendor dependencies

`go.sum` records cryptographic checksums for module versions to ensure integrity.

## Semantic Import Versioning (v2+)

For modules with major versions >= v2, the module path must include the major version as a suffix (e.g., `github.com/you/project/v2`). This is required for proper versioning and import compatibility. See `go help modules` and the module design doc.

## Publishing packages and versions

Publish by tagging versions in the VCS (git):

```sh
git tag v1.2.3
git push origin v1.2.3
```

Go tooling discovers versions via VCS tags. After tagging, `go get github.com/you/project@v1.2.3` will fetch that version. For v2+, ensure `module` path includes `/v2`.

Publish documentation on `pkg.go.dev` — it reads module source and documentation comments.

## `internal` packages and encapsulation

Create packages under `internal/` to make them importable only by packages inside the parent module tree.

```
github.com/you/project/internal/cache
```

This enforces encapsulation within a module.

## `cmd/` packages and publishing binaries

- Place main packages under `cmd/<app>`; each directory contains a `package main` with `func main()`.
- Use `go install ./cmd/app@latest` to build+install executable from module.

## Package documentation and examples

- Write package-level comments in a `doc.go` or top of a file.
- Use `godoc`/`pkg.go.dev` conventions: start package comment with the package name and provide usage examples.
- Example functions with `ExampleXxx` in `_test.go` files are published as runnable examples on pkg.go.dev.

Example:

```go
// Package mathutil provides helpers for common math operations.
package mathutil
```

## Testing packages

- Use `_test.go` files and `package foo_test` when you want to test the public API as an external user.
- Common commands: `go test ./...`, `go test -bench .`, `go test -race`.

Table-driven tests and table setups are idiomatic.

## Tools: formatting, vetting, linting

- `gofmt` / `go fmt` — formatting
- `go vet` — static checks
- `golangci-lint` — aggregate linters (recommended)
- `go list`, `go test`, `go build` for module/package introspection

## Import aliases and advanced import forms

- Aliases help avoid long package names or collisions: `httpx "net/http"`.
- Dot imports should be avoided in production code; they can be acceptable in tests for brevity.
- Blank imports are useful for side-effect registrations (database drivers, plugin registration).

## Versioning, compatibility, and dependency management

- Use semantic versioning for public modules.
- Use `go mod tidy` regularly to keep `go.mod` clean.
- For reproducible builds, rely on `go.sum` and Go proxy settings.

## Vendor and proxies

- `go env GOPROXY` controls module proxy settings; the default `https://proxy.golang.org` caches modules.
- Use `go mod vendor` to vendor dependencies (useful for air-gapped builds).

## Best practices for package design

- Keep package API small and focused; prefer multiple small packages over one large, monolithic package.
- Name packages for their exports: package `json` for JSON helpers, not `helpers`.
- Avoid cycles: package import graphs must be acyclic.
- Use `internal` packages to hide implementation details.
- Document exported types and functions; write examples for common usage patterns.

## Publishing checklist

1. Write clear package docs and examples.
2. Ensure module path is correct (`module github.com/you/project` or `/v2` for v2+).
3. Run `go test ./...` and fix failures.
4. Tag the repository: `git tag v1.0.0` and push.
5. Verify docs appear on `pkg.go.dev`.

## Troubleshooting common issues

- `go: module declares its path` error: ensure `module` path in `go.mod` matches the repository path (including `/v2` for v2+).
- `undefined: X` across packages: check export (capitalized) and imports.
- Dependency conflicts: use `go get` to upgrade/downgrade, and `go mod tidy` to clean up.

## Example: create and publish a package

```sh
mkdir -p ~/workspace/myproj
cd ~/workspace/myproj
git init
go mod init github.com/you/myproj
mkdir pkg
cat > pkg/hello/hello.go <<'Go'
package hello

// Hello returns a greeting.
func Hello(name string) string { return "Hello, " + name }
Go
go test ./... # add tests then run
git add .; git commit -m "initial"
git tag v0.1.0; git push origin --tags
```

Then users can `go get github.com/you/myproj/pkg/hello@v0.1.0`.

## Summary

Packages are foundational to Go code organization, distribution, and reuse. This guide covered package declaration, module management, imports, visibility, documentation, testing, versioning, publishing, and best practices. Follow the package design principles here to build clean, maintainable Go libraries and applications.

## References

- Go Modules: https://go.dev/ref/mod
- `go` command documentation: https://pkg.go.dev/cmd/go
- pkg.go.dev publishing docs: https://pkg.go.dev
