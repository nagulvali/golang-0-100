# Packages and modules

> **Level:** Beginner · **Lessons:** 4 · Part of [01.basics](../README.md)
>
> All commands and outputs are tested with **Go 1.27**. Features that need a newer Go are marked with the version that added them.

## Goal

Creating packages, internal packages, go.mod and third-party modules.

## Contents

- [The big picture in one table](#the-big-picture-in-one-table)
- [1. Creating packages](#1-creating-packages)
  - [1.1 Rules of a package](#11-rules-of-a-package)
  - [1.2 Exported vs unexported](#12-exported-vs-unexported)
  - [1.3 A complete multi-package project](#13-a-complete-multi-package-project)
  - [1.4 Using something unexported from outside](#14-using-something-unexported-from-outside)
  - [1.5 Documentation comments](#15-documentation-comments)
  - [1.6 Import forms](#16-import-forms)
  - [1.7 Import cycles are forbidden](#17-import-cycles-are-forbidden)
  - [1.8 Package initialisation order](#18-package-initialisation-order)
  - [1.9 Naming packages well](#19-naming-packages-well)
  - [1.10 Where code goes: a common layout](#110-where-code-goes-a-common-layout)
  - [1.11 Build constraints (file-level conditions)](#111-build-constraints-file-level-conditions)
  - [1.12 Common mistakes](#112-common-mistakes)
  - [1.13 Practice](#113-practice)
- [2. Internal packages](#2-internal-packages)
  - [2.1 The rule](#21-the-rule)
  - [2.2 What happens when you break it](#22-what-happens-when-you-break-it)
  - [2.3 Why use `internal`](#23-why-use-internal)
  - [2.4 Typical layouts](#24-typical-layouts)
  - [2.5 Edge cases](#25-edge-cases)
  - [2.6 Practice](#26-practice)
- [3. go.mod and go.sum](#3-gomod-and-gosum)
  - [3.1 Creating a module](#31-creating-a-module)
  - [3.2 Anatomy of `go.mod`](#32-anatomy-of-gomod)
  - [3.3 `go mod tidy`](#33-go-mod-tidy)
  - [3.4 `go.sum`](#34-gosum)
  - [3.5 Where modules come from](#35-where-modules-come-from)
  - [3.6 How versions are chosen: Minimal Version Selection](#36-how-versions-are-chosen-minimal-version-selection)
  - [3.7 Inspecting the module graph](#37-inspecting-the-module-graph)
  - [3.8 Semantic versions and pseudo-versions](#38-semantic-versions-and-pseudo-versions)
  - [3.9 `replace`: using a local copy or a fork](#39-replace-using-a-local-copy-or-a-fork)
  - [3.10 Workspaces: `go.work` (Go 1.18+)](#310-workspaces-gowork-go-118)
  - [3.11 Tool dependencies (Go 1.24+)](#311-tool-dependencies-go-124)
  - [3.12 Vendoring](#312-vendoring)
  - [3.13 Common mistakes](#313-common-mistakes)
  - [3.14 Practice](#314-practice)
- [4. Using third-party modules](#4-using-third-party-modules)
  - [4.1 Finding a package](#41-finding-a-package)
  - [4.2 Adding a dependency](#42-adding-a-dependency)
  - [4.3 Choosing versions with `go get`](#43-choosing-versions-with-go-get)
  - [4.4 Checking for updates](#44-checking-for-updates)
  - [4.5 Installing command-line tools: `go install`](#45-installing-command-line-tools-go-install)
  - [4.6 Major versions v2 and above](#46-major-versions-v2-and-above)
  - [4.7 Private modules](#47-private-modules)
  - [4.8 Keeping dependencies safe](#48-keeping-dependencies-safe)
  - [4.9 Removing a dependency](#49-removing-a-dependency)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## The big picture in one table

| Term | What it is | Example |
| --- | --- | --- |
| **Package** | A directory of `.go` files compiled together. The unit of code reuse and visibility. | `strings`, `example.com/shop/cart` |
| **Import path** | The unique name you `import` a package by. | `"example.com/shop/cart"` |
| **Module** | A tree of packages that is versioned and released together. Defined by a `go.mod` file at its root. | `example.com/shop` |
| **Module path** | The import path prefix for every package in the module. First line of `go.mod`. | `module example.com/shop` |
| **Version** | A semantic version tag of a module. | `v1.5.2`, `v2.0.0` |
| **go.sum** | Cryptographic checksums of every dependency version used. | `rsc.io/quote v1.5.2 h1:...` |
| **Workspace** | Several local modules developed together (`go.work`). | `go work init ./a ./b` |

```text
module  example.com/shop        (go.mod)
│
├── package main     example.com/shop/cmd/shop
├── package cart     example.com/shop/cart
├── package money    example.com/shop/money
└── package pricing  example.com/shop/internal/pricing
```

---

## 1. Creating packages

### 1.1 Rules of a package

1. **One directory = one package.** All `.go` files in a directory must have the same `package` clause. (The only exception is test files with a `_test` suffix, covered in [16.testing-basics](../16.testing-basics/README.md).)
2. The **package name** is the identifier after `package`. By convention it equals the last element of the directory path: `cart/` holds `package cart`.
3. The **import path** is the module path plus the directory: module `example.com/shop` + directory `cart` = `example.com/shop/cart`.
4. Files in the same package share **everything**: a function in `a.go` can use an unexported variable from `b.go` with no import.
5. `package main` with a `func main()` builds an **executable**. Any other package is a **library**.
6. Subdirectories are **separate** packages. `cart/` and `cart/discount/` have nothing special in common.

### 1.2 Exported vs unexported

Visibility in Go is decided by **the first letter of the name**:

| Name starts with | Visible | Example |
| --- | --- | --- |
| Upper-case letter | everywhere (**exported**) | `Cart`, `New`, `ErrBadQuantity`, `Item.Price` |
| Lower-case letter or `_` | only inside the same package (**unexported**) | `items`, `subtotal`, `defaultLimit` |

This applies to every identifier at package level: types, functions, variables, constants, **and** struct fields and methods.

### 1.3 A complete multi-package project

Let us build a small module step by step. Create the folder and the module:

```bash
mkdir shop && cd shop
go mod init example.com/shop
```

Final layout:

```text
shop/
├── go.mod
├── cmd/
│   └── shop/
│       └── main.go          package main
├── cart/
│   └── cart.go              package cart
├── money/
│   └── money.go             package money
└── internal/
    └── pricing/
        └── pricing.go       package pricing (see section 2)
```

`go.mod`:

```text
module example.com/shop

go 1.27
```

`money/money.go`:

```go
// Package money represents amounts of money as integer cents.
package money

import "fmt"

// Cents is an amount of money in cents. Using an integer avoids
// floating-point rounding errors.
type Cents int64

// String formats c as dollars, for example "$12.50".
func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	return fmt.Sprintf("%s$%d.%02d", sign, c/100, c%100)
}
```

`internal/pricing/pricing.go`:

```go
// Package pricing holds discount rules. It is internal: only code
// inside example.com/shop can import it.
package pricing

import "example.com/shop/money"

// Discount returns the discount for a subtotal: 10% off orders of $100 or more.
func Discount(subtotal money.Cents) money.Cents {
	if subtotal >= 100_00 {
		return subtotal / 10
	}
	return 0
}
```

`cart/cart.go`:

```go
// Package cart implements a shopping cart.
package cart

import (
	"errors"

	"example.com/shop/internal/pricing"
	"example.com/shop/money"
)

// ErrBadQuantity is returned by Add when the quantity is not positive.
var ErrBadQuantity = errors.New("quantity must be positive")

// Item is one line in the cart.
type Item struct {
	Name  string
	Price money.Cents
	Qty   int
}

// Cart is a shopping cart. The zero value is not ready to use; call New.
type Cart struct {
	items []Item // unexported: callers cannot touch it directly
}

// New returns an empty cart.
func New() *Cart {
	return &Cart{}
}

// Add puts qty units of an item in the cart.
func (c *Cart) Add(name string, price money.Cents, qty int) error {
	if qty <= 0 {
		return ErrBadQuantity
	}
	c.items = append(c.items, Item{name, price, qty})
	return nil
}

// Len reports how many lines the cart has.
func (c *Cart) Len() int { return len(c.items) }

// Total returns the price after discounts.
func (c *Cart) Total() money.Cents {
	sub := c.subtotal()
	return sub - pricing.Discount(sub)
}

// subtotal is unexported: a helper only this package can call.
func (c *Cart) subtotal() money.Cents {
	var sum money.Cents
	for _, it := range c.items {
		sum += it.Price * money.Cents(it.Qty)
	}
	return sum
}
```

`cmd/shop/main.go`:

```go
package main

import (
	"errors"
	"fmt"

	"example.com/shop/cart"
	"example.com/shop/money"
)

func main() {
	c := cart.New()
	c.Add("book", 25_00, 2)
	c.Add("pen", 1_99, 3)

	fmt.Println("lines:", c.Len())
	fmt.Println("total:", c.Total())

	err := c.Add("ghost", 1_00, 0)
	fmt.Println(errors.Is(err, cart.ErrBadQuantity), err)

	big := cart.New()
	big.Add("laptop", 999_00, 1)
	fmt.Println("with discount:", big.Total())

	fmt.Println(money.Cents(-1_05))
}
```

Run it from the module root:

```bash
go run ./cmd/shop
```

```text
lines: 2
total: $55.97
true quantity must be positive
with discount: $899.10
-$1.05
```

Useful commands from the module root:

| Command | What it does |
| --- | --- |
| `go build ./...` | compile every package in the module (`./...` means "this directory and everything below") |
| `go vet ./...` | look for suspicious code |
| `go list ./...` | list the import paths of all packages |
| `go run ./cmd/shop` | build and run one `main` package |
| `go doc ./cart` | show the package's documentation |
| `go doc ./cart Cart.Add` | show one symbol's documentation |

```bash
go list ./...
```

```text
example.com/shop/cart
example.com/shop/cmd/shop
example.com/shop/internal/pricing
example.com/shop/money
```

### 1.4 Using something unexported from outside

```go
// in another package
c := cart.New()
fmt.Println(c.items)
fmt.Println(c.subtotal())
```

```text
c.items undefined (cannot refer to unexported field items)
c.subtotal undefined (cannot refer to unexported method subtotal)
```

This is how packages protect their invariants: nobody outside `cart` can put an item with quantity 0 into `items`, because they can only go through `Add`.

### 1.5 Documentation comments

A comment directly above a declaration, with no blank line, is its **doc comment**. `go doc` and [pkg.go.dev](https://pkg.go.dev) show it.

| Rule | Example |
| --- | --- |
| Package comment starts with `Package <name>` and goes above `package` in **one** file (often `doc.go` for long ones) | `// Package cart implements a shopping cart.` |
| Each exported name gets a comment that starts with the name | `// New returns an empty cart.` |
| Write full sentences | |

```bash
go doc ./cart
```

```text
package cart // import "example.com/shop/cart"

Package cart implements a shopping cart.

var ErrBadQuantity = errors.New("quantity must be positive")
type Cart struct{ ... }
    func New() *Cart
type Item struct{ ... }
```

### 1.6 Import forms

| Form | Example | Use |
| --- | --- | --- |
| Normal | `import "strings"` | use as `strings.ToUpper` |
| Grouped | `import ( "fmt"; "os" )` on separate lines | the usual style; `gofmt` sorts them |
| Alias | `import str "strings"` | resolve a name clash, or a package whose name differs from its path |
| Blank `_` | `import _ "image/png"` | run the package's `init` only (registers a driver/format) |
| Dot `.` | `import . "math"` | use `Pi` without `math.`; **avoid**, it hides where names come from |

```go
package main

import (
	"fmt"
	. "math"             // dot import: Sqrt and Pi without a prefix (avoid in real code)
	mrand "math/rand/v2" // alias: the package name is "rand"
	str "strings"
)

func main() {
	fmt.Println(str.Repeat("go", 3))
	fmt.Println(Sqrt(16), Pi > 3)

	r := mrand.New(mrand.NewPCG(1, 2)) // seeded: same numbers every run
	_ = r.IntN(10)
	fmt.Println("rand ok")
}
```

Output:

```text
gogogo
4 true
rand ok
```

Things that are **compile errors**:

| Situation | Message |
| --- | --- |
| Importing a package and not using it | `"os" imported and not used` |
| Two imports with the same name (`math/rand` and `crypto/rand`) | `rand redeclared in this block` (fix with an alias) |
| Two packages importing each other | `import cycle not allowed` |
| Two different `package` clauses in one directory | `found packages cart (cart.go) and other (x.go) in .../cart` |

To keep an import while you are still writing code, use `var _ = os.Exit` or just let your editor manage imports (`goimports` / gopls does it automatically).

### 1.7 Import cycles are forbidden

If `cart` imports `money` and `money` imports `cart`, Go refuses to build:

```text
package example.com/shop/cart
	imports example.com/shop/internal/pricing from cart.go
	imports example.com/shop/money from pricing.go
	imports example.com/shop/cart from cycle.go: import cycle not allowed
```

How to break a cycle:

1. Move the shared type into a **third**, lower-level package that both import.
2. Merge the two packages if they are really one concept.
3. Let the lower package define a small **interface** and have the higher package satisfy it (dependency inversion, see [13.interfaces](../13.interfaces/README.md)).

### 1.8 Package initialisation order

When a program starts, Go initialises packages **dependencies first**, each package exactly once, even if many packages import it. Inside a package:

1. Package-level variables are initialised in **dependency order** (a variable that uses another is initialised after it), otherwise in the order they appear.
2. Then every `init()` function runs, in the order the files are presented to the compiler (alphabetical by file name), top to bottom within a file.
3. Finally `main.main` runs.

```go
package main

import "fmt"

var a = initA() // depends on b, so b is initialised first
var b = initB()

func initA() int { fmt.Println("init a"); return b + 1 }
func initB() int { fmt.Println("init b"); return 1 }

func init() { fmt.Println("init() #1, a =", a) }
func init() { fmt.Println("init() #2") } // several init funcs are allowed

func main() { fmt.Println("main") }
```

Output:

```text
init b
init a
init() #1, a = 2
init() #2
main
```

Keep `init` small. Prefer explicit setup functions that return errors (more in [07.functions](../07.functions/README.md)).

### 1.9 Naming packages well

| Do | Don't |
| --- | --- |
| short, lower case, one word: `cart`, `money`, `httpclient` | `shopping_cart`, `ShoppingCart`, `cartPackage` |
| name what it **provides**: `json`, `auth` | `util`, `common`, `helpers`, `misc`, `base` |
| avoid stutter: `cart.New`, `cart.Item` | `cart.NewCart`, `cart.CartItem` |
| keep directory name = package name | `go-yaml/` containing `package yaml` (works, but confuses readers; then alias the import) |

### 1.10 Where code goes: a common layout

There is no enforced layout, but this one is widespread:

| Directory | Holds |
| --- | --- |
| module root | `go.mod`, `README.md`, and for a single library, its main package |
| `cmd/<app>/` | one `main` package per executable |
| `internal/` | code private to this module (section 2) |
| `<feature>/` | public library packages, named by what they do |
| `testdata/` | files used by tests; ignored by the go tool |

Directories and files whose names start with `.` or `_`, and directories named `testdata`, are ignored by `./...` patterns.

Start small: a single `main.go` is a perfectly good Go project. Split into packages when a part becomes reusable or big enough to deserve its own API.

### 1.11 Build constraints (file-level conditions)

A file can be included only for some systems with a `//go:build` line at the top, or with a name suffix:

```go
//go:build linux || darwin

package sys
```

| File name | Built only on |
| --- | --- |
| `file_linux.go` | Linux |
| `file_windows_amd64.go` | Windows on amd64 |
| `file_test.go` | `go test` only |

### 1.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting lowercase functions to be callable from another package | Capitalise the name to export it |
| `import "cart"` instead of the full path | Use `"example.com/shop/cart"` (module path + directory) |
| Running `go run main.go` in a multi-file package | Use `go run .` or `go run ./cmd/shop` so all files are included |
| Creating a cycle between two packages | Move shared code to a lower package, or use an interface |
| A `util` package that grows forever | Name packages by purpose; put helpers next to their users |
| Exporting everything "just in case" | Export the minimum; you can always export more later, never less |

### 1.13 Practice

1. Recreate the `shop` module. Add a `Remove(name string) error` method to `Cart` that returns a new sentinel `ErrNotInCart`.
2. Move `Item` into its own package `catalog`. Did you create an import cycle? Why or why not?
3. Add a second executable `cmd/report` that prints a cart with three items.
4. Write a package comment for `money` and look at it with `go doc ./money`.

---

## 2. Internal packages

### 2.1 The rule

A package whose import path contains an element named **`internal`** can be imported **only** by code rooted at the **parent of that `internal` directory**.

```text
example.com/shop/
├── internal/pricing          ← importable by anything under example.com/shop/...
├── cart/
│   └── internal/rounding     ← importable only by example.com/shop/cart/...
└── cmd/shop
```

| Importer | `shop/internal/pricing` | `shop/cart/internal/rounding` |
| --- | --- | --- |
| `example.com/shop/cart` | yes | yes |
| `example.com/shop/cart/sub` | yes | yes |
| `example.com/shop/cmd/shop` | yes | **no** |
| `example.com/other` (another module) | **no** | **no** |

The **compiler enforces** this, not just convention.

### 2.2 What happens when you break it

A different module, `example.com/other`, tries to use the shop's internal package:

```go
package main

import (
	"fmt"

	"example.com/shop/internal/pricing"
)

func main() { fmt.Println(pricing.Discount(500_00)) }
```

```bash
go build .
```

```text
package example.com/other
	main.go:6:2: use of internal package example.com/shop/internal/pricing not allowed
```

### 2.3 Why use `internal`

| Reason | Explanation |
| --- | --- |
| **Freedom to change** | Anything exported from a normal package becomes public API that others may depend on. Code in `internal/` can be renamed or deleted at any time without breaking anyone outside your module. |
| **Share code between your own packages** | `cart` and `checkout` can both use `internal/pricing`, while the world cannot. |
| **A smaller public surface** | Users of your module see only what they should use. |

Exported names inside an internal package are still "exported" in the Go sense (capitalised), so sibling packages in your module can call them. `internal` adds a **second** wall around the package as a whole.

### 2.4 Typical layouts

```text
myapp/                        an application
├── cmd/myapp/main.go
└── internal/
    ├── config/
    ├── store/
    └── server/

mylib/                        a library
├── mylib.go                  public API (package mylib)
├── option.go
└── internal/
    └── parse/                helpers you do not want to support publicly
```

For an **application** (nothing imports it), putting almost everything in `internal/` is a common, clear choice. For a **library**, keep the public API at the top and push helpers into `internal/`.

### 2.5 Edge cases

- `internal` works at **any depth**: `a/b/internal/c` is importable only from `a/b/...`.
- The directory must be named exactly `internal`. `internals`, `_internal` or `Internal` have no special meaning.
- The rule is about **import paths**, so it also blocks other modules that list yours in their `go.mod`, even with a `replace` pointing at a local copy.
- A `main` package in `internal/` (for example `internal/tools/gen`) can still be run with `go run` from inside your module.
- Test files of the parent tree can import internal packages; test files elsewhere cannot.

### 2.6 Practice

1. Add `cart/internal/rounding` to the shop and try to import it from `cmd/shop`. Read the error.
2. Move `money` into `internal/money`. Which packages still compile? Why?
3. Explain when you would **not** put a package in `internal/`.

---

## 3. go.mod and go.sum

### 3.1 Creating a module

```bash
mkdir greetings && cd greetings
go mod init example.com/greetings
```

```text
go: creating new go.mod: module example.com/greetings
```

`go.mod` now contains:

```text
module example.com/greetings

go 1.27.1
```

The `go` line is filled in from the Go toolchain you used.

**Choosing a module path:**

| Situation | Module path |
| --- | --- |
| Code you will publish on GitHub | `github.com/<you>/<repo>`, so `go get` can find it |
| Code you will never publish | anything unique, e.g. `example.com/greetings` or just `greetings` |
| Major version 2 or higher | add `/v2`, `/v3`... at the end (section 4.6) |

### 3.2 Anatomy of `go.mod`

After adding a few dependencies (section 4), a `go.mod` looks like this:

```text
module example.com/greetings

go 1.27.1

require (
	golang.org/x/text v0.45.0
	rsc.io/quote v1.5.2
)

require rsc.io/sampler v1.3.0 // indirect
```

All directives:

| Directive | Meaning | Since |
| --- | --- | --- |
| `module <path>` | the module path; prefix of every package's import path | |
| `go 1.N[.P]` | the **minimum** Go version needed. Since 1.21 it is a hard requirement: an older toolchain refuses to build (or downloads a newer one). Also selects language features: e.g. per-iteration loop variables need `go 1.22` or later here. | 1.21 (strict) |
| `toolchain go1.N.P` | the **preferred** toolchain when running go commands in this module | 1.21 |
| `require <path> <version>` | a dependency and the **minimum** version needed | |
| `// indirect` | a dependency not imported directly by your code, needed by a dependency | |
| `replace <old> => <new>` | use a different version or a local directory instead | |
| `exclude <path> <version>` | never use this version | |
| `retract <version>` | (in **your** module) tell users a version you published is broken | 1.16 |
| `tool <path>` | track a developer tool, run with `go tool <name>` | **1.24** |
| `godebug key=value` | set default runtime GODEBUG behaviour | 1.23 |
| `ignore <dir>` | make the go command ignore a directory (e.g. `node_modules`) | **1.25** |

You can edit `go.mod` by hand, but usually the go command maintains it: `go get`, `go mod tidy`, `go mod edit`.

### 3.3 `go mod tidy`

`go mod tidy` makes `go.mod` and `go.sum` match your source code exactly:

- adds any missing modules your imports need,
- removes modules nothing imports any more,
- fixes the `// indirect` markers and splits direct and indirect requirements into two blocks,
- updates `go.sum`.

Run it after adding or removing imports, and before committing. It is safe to run at any time.

### 3.4 `go.sum`

`go.sum` lists a **checksum** for every module version your build might use:

```text
golang.org/x/text v0.45.0 h1:cld7bVBlRl50y3P0xk8sJHwwJGrV9w1Nl2dBJV9SHvs=
golang.org/x/text v0.45.0/go.mod h1:HyjXI45nxFL2/k49Jgo8aVuS9htpab6JRFtRaNntmaU=
rsc.io/quote v1.5.2 h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=
rsc.io/quote v1.5.2/go.mod h1:LzX7hefJvL54yjefDEDHNONDjII0t9xZLPXsUe+TKr0=
rsc.io/sampler v1.3.0 h1:7uVkIFmeBqHfdjD+gZwtXXI+RODJ2Wc4O7MPEh/QiW4=
rsc.io/sampler v1.3.0/go.mod h1:T1hPZKmBbMNahiBKFy5HrXp6adAjACjK9JXDnKaTXpA=
```

| Line type | Hash of |
| --- | --- |
| `<module> <version> h1:...` | the whole module's file tree |
| `<module> <version>/go.mod h1:...` | only its `go.mod` (needed to compute the dependency graph) |

Facts about `go.sum`:

- It is **not a lock file**. Versions are decided by `go.mod` (section 3.6). `go.sum` only verifies that downloaded code has not changed.
- It is normal for it to list **more** versions than you use: older versions appear because they were looked at while computing the graph.
- **Commit both `go.mod` and `go.sum`** to version control.
- Never edit it by hand. If it is wrong or missing entries, run `go mod tidy`.
- The first time any module version is downloaded, its hash is checked against the public **checksum database** `sum.golang.org`, so everyone in the world gets the same bytes for `v1.5.2`.

`go mod verify` re-checks that the copies in your local module cache still match:

```text
all modules verified
```

### 3.5 Where modules come from

| Setting | Default | Meaning |
| --- | --- | --- |
| `GOPROXY` | `https://proxy.golang.org,direct` | download modules through the Go module mirror, fall back to the source repository |
| `GOSUMDB` | `sum.golang.org` | checksum database to verify against |
| `GOPRIVATE` | empty | comma-separated path patterns (e.g. `github.com/mycompany/*`) to fetch directly and **not** check in the public database |
| `GOMODCACHE` | `$GOPATH/pkg/mod` | where downloaded modules are stored, read-only |
| `GOFLAGS=-mod=mod` / `-mod=vendor` | | how to treat `go.mod` and `vendor/` |

See them with `go env GOPROXY GOSUMDB GOPRIVATE`. Change one with `go env -w GOPRIVATE=github.com/mycompany/*`.

### 3.6 How versions are chosen: Minimal Version Selection

Go uses **Minimal Version Selection (MVS)**. Every `require` says "I need **at least** this version". For each module, the build uses the **highest of the minimums** that anyone in the graph asks for. It never picks a newer version just because it exists.

```text
your module   requires  A v1.2,  B v1.0
A v1.2        requires  C v1.3
B v1.0        requires  C v1.5
                         ─────
build uses:   A v1.2, B v1.0, C v1.5   (highest minimum for C)
```

Consequences:

- Builds are **reproducible** without a lock file: the same `go.mod` always gives the same versions.
- Versions only change when **you** run `go get` or edit `go.mod`.
- If one dependency needs C v1.5, everyone gets C v1.5. That is why the Go ecosystem takes backward compatibility seriously.

### 3.7 Inspecting the module graph

| Command | Shows |
| --- | --- |
| `go list -m all` | every module in the build and its selected version |
| `go list -m -u all` | the same, plus available upgrades in `[brackets]` |
| `go list -m -versions rsc.io/quote` | all published versions of a module |
| `go mod graph` | every "requires" edge |
| `go mod why rsc.io/sampler` | the import chain that pulls a module in |
| `go version -m ./mybinary` | the modules compiled into a built binary |

```bash
go mod why rsc.io/sampler
```

```text
# rsc.io/sampler
example.com/greetings/hello
rsc.io/quote
rsc.io/sampler
```

### 3.8 Semantic versions and pseudo-versions

Module versions follow **semantic versioning** `vMAJOR.MINOR.PATCH`:

| Part | Bump when | Example |
| --- | --- | --- |
| MAJOR | you break compatibility | `v1.9.0` → `v2.0.0` |
| MINOR | you add features compatibly | `v1.4.2` → `v1.5.0` |
| PATCH | you fix bugs compatibly | `v1.5.1` → `v1.5.2` |
| pre-release | not yet stable | `v1.6.0-rc.1` |

Other version forms you will see:

| Form | Meaning |
| --- | --- |
| `v0.x.y` | no stability promise at all yet |
| `v0.0.0-20170915032832-14c0d48ead0c` | **pseudo-version**: a specific commit with no tag (timestamp + commit hash) |
| `v2.0.0+incompatible` | a v2+ tag in a repo that never adopted modules (no `/v2` path) |

### 3.9 `replace`: using a local copy or a fork

```text
replace example.com/shop => ../shop
replace github.com/some/lib => github.com/me/lib-fork v1.2.4
```

Use cases: testing a fix in a dependency before it is released, or developing two modules side by side. `replace` only applies **in the main module**. It is ignored when your module is used as a dependency by someone else. Remove local `replace` lines before publishing, or use a workspace instead.

### 3.10 Workspaces: `go.work` (Go 1.18+)

When you develop several modules together, a workspace is cleaner than `replace` lines:

```bash
go work init ./shop ./other
```

`go.work`:

```text
go 1.27.1

use (
	./other
	./shop
)
```

Now `go build` in either folder uses the local copy of the other. Usually you **do not commit** `go.work`; it is a local developer setting. `go work use ./third` adds another module. `GOWORK=off` disables the workspace for one command.

### 3.11 Tool dependencies (Go 1.24+)

Developer tools (code generators, linters) can be tracked in `go.mod`:

```bash
go get -tool golang.org/x/tools/cmd/stringer@v0.53.0
```

This adds a `tool golang.org/x/tools/cmd/stringer` line (and its modules as `// indirect` requirements). Then run it with:

```bash
go tool stringer -type=Weekday
```

Everyone on the project uses exactly the same tool version. Before 1.24 people used a `tools.go` file with blank imports.

### 3.12 Vendoring

```bash
go mod vendor
```

copies all dependency source code into a `vendor/` directory. When `vendor/` exists and the `go` line is 1.14 or later, builds use it automatically. Use it when you must build without network access or need all source in your repository. Re-run `go mod vendor` after every dependency change.

### 3.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| Not committing `go.sum` | Commit it; builds on other machines need it |
| Editing `go.sum` by hand / deleting it to "fix" errors | Run `go mod tidy` |
| `go: cannot find main module` | You are outside a module; `cd` into it or run `go mod init` |
| `no required module provides package X` | Run `go get X` (or `go mod tidy`) |
| Forgetting a local `replace` when publishing | Remove it, or use `go.work` locally |
| Thinking `go.sum` pins versions | `go.mod` decides versions; `go.sum` only verifies |
| Old `go` line, so new language features fail to compile | Raise it with `go mod edit -go=1.27` (or `go get go@1.27`) |

### 3.14 Practice

1. Create a module, add one dependency, and read every line of `go.mod` and `go.sum`. Explain each.
2. Run `go mod graph` and draw the graph on paper.
3. Make a second local module, connect it with `replace`, then switch to `go.work` and remove the `replace`.
4. In the MVS example, what version of C is used if you add `require C v1.4`? And `C v1.7`?

---

## 4. Using third-party modules

### 4.1 Finding a package

- Search [pkg.go.dev](https://pkg.go.dev). Every public module is indexed there, with documentation, versions, license and the list of importers.
- The import path **is** the download location: `github.com/user/repo/pkg`.

Before you add a dependency, check:

| Question | Where to look |
| --- | --- |
| Is it maintained? Recent commits and releases? | repository, pkg.go.dev "Published" date |
| Is it stable? `v1+` or `v0`? | the version |
| Is the license acceptable? | pkg.go.dev "License" |
| How many dependencies does it pull in? | `go mod graph` after a trial `go get` |
| Known vulnerabilities? | `govulncheck` (4.8) |
| Could the standard library do this? | often yes: `slices`, `maps`, `log/slog`, `net/http`, `encoding/json`... |

A little copying is better than a little dependency.

### 4.2 Adding a dependency

Write the import first:

```go
package main

import (
	"fmt"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"rsc.io/quote"
)

func main() {
	fmt.Println(quote.Go())
	fmt.Println(cases.Title(language.English).String("hello, modules world"))
}
```

If you build before the modules are known:

```text
hello/main.go:6:2: no required module provides package golang.org/x/text/cases; to add it:
	go get golang.org/x/text/cases
hello/main.go:8:2: no required module provides package rsc.io/quote; to add it:
	go get rsc.io/quote
```

Add them with `go get` (or `go mod tidy`, which adds everything your imports need):

```bash
go get rsc.io/quote golang.org/x/text
```

```text
go: downloading rsc.io/quote v1.5.2
go: downloading golang.org/x/text v0.45.0
go: downloading rsc.io/sampler v1.3.0
go: added golang.org/x/text v0.45.0
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
```

```bash
go run ./hello
```

```text
Don't communicate by sharing memory, share memory by communicating.
Hello, Modules World
```

Versions in this README are the latest at the time of writing; yours may be newer.

### 4.3 Choosing versions with `go get`

| Command | Effect |
| --- | --- |
| `go get example.com/m` | add, or upgrade to `@latest` if needed |
| `go get example.com/m@v1.5.1` | exactly this version (upgrade **or downgrade**) |
| `go get example.com/m@latest` | latest tagged release |
| `go get example.com/m@upgrade` | latest, but never downgrade |
| `go get example.com/m@patch` | latest patch release of the current minor version |
| `go get example.com/m@master` / `@<commit>` | a branch or commit (becomes a pseudo-version) |
| `go get example.com/m@none` | remove the dependency |
| `go get -u ./...` | upgrade all direct and indirect dependencies to latest minor/patch |
| `go get -u=patch ./...` | upgrade all dependencies to latest patch only |
| `go get go@1.27` | raise the module's `go` line |

```text
$ go get rsc.io/quote@v1.5.1
go: downgraded rsc.io/quote v1.5.2 => v1.5.1

$ go get rsc.io/quote@latest
go: upgraded rsc.io/quote v1.5.1 => v1.5.2
```

`go get` only changes `go.mod`/`go.sum` and downloads code. It **does not install binaries** any more (since Go 1.18).

### 4.4 Checking for updates

```bash
go list -m -u all
```

```text
example.com/greetings
golang.org/x/mod v0.43.0 [v0.44.0]
golang.org/x/sync v0.25.0
golang.org/x/text v0.45.0
golang.org/x/tools v0.53.0 [v0.54.0]
rsc.io/quote v1.5.2
rsc.io/sampler v1.3.0 [v1.99.99]
```

`golang.org/x/mod`, `x/sync` and `x/tools` appear because `golang.org/x/text`'s own `go.mod` requires them. They are part of the module graph even though no package of theirs is compiled into your program.

The version in brackets is an available upgrade. Read the dependency's changelog before upgrading, then run your tests.

### 4.5 Installing command-line tools: `go install`

```bash
go install golang.org/x/tools/cmd/goimports@latest
```

- builds the program and puts the binary in `$(go env GOPATH)/bin` (or `GOBIN`). Add that directory to your `PATH`.
- with `@version`, it ignores the current module's `go.mod` entirely, so it works from any directory.
- for tools that a **project** needs, prefer `go get -tool` (3.11) so everyone shares the version.

### 4.6 Major versions v2 and above

The **import compatibility rule**: if a new version is not backward compatible, it must have a **new import path**. From v2 on, the major version is part of the module path:

```text
rsc.io/quote        → v1.x.y
rsc.io/quote/v3     → v3.x.y
```

Different major versions are different modules, so you can even use both in one program:

```go
package main

import (
	"fmt"

	"rsc.io/quote"
	quoteV3 "rsc.io/quote/v3"
)

func main() {
	fmt.Println(quote.Hello())
	fmt.Println(quoteV3.HelloV3())
	fmt.Println(quoteV3.GoV3())
}
```

```bash
go get rsc.io/quote/v3
go run ./hello
```

```text
Hello, world.
Hello, world.
Don't communicate by sharing memory, share memory by communicating.
```

Upgrading a major version means changing **import paths** in your code (`.../v2` → `.../v3`) and fixing whatever API changed. `go get -u` never does this for you.

If **you** publish v2 of a module, change the `module` line to `module github.com/you/lib/v2` and update the module's own internal imports.

### 4.7 Private modules

For code in private repositories:

```bash
go env -w GOPRIVATE=github.com/mycompany/*
```

Then `go get` fetches those paths directly with your git credentials and does not send their names to the public proxy or checksum database. Configure git to use SSH or a token for that host.

### 4.8 Keeping dependencies safe

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

`govulncheck` reports known vulnerabilities **only in code you actually call**, so its findings are relevant. Run it in CI.

Other good habits:

- Run `go mod tidy` and commit `go.mod` and `go.sum` together.
- Upgrade regularly in small steps, running tests after each.
- Prefer few, well-known dependencies.

### 4.9 Removing a dependency

1. Delete the imports from your code.
2. Run `go mod tidy`. The module disappears from `go.mod` and `go.sum`.

Or force it with `go get example.com/m@none`, which also downgrades anything that needed it.

### 4.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go get` to install a tool | Use `go install tool@version` (or `go get -tool`) |
| Importing `github.com/x/lib` and expecting v2 | Import `github.com/x/lib/v2` |
| Upgrading everything at once with `go get -u ./...` and not testing | Upgrade a few modules at a time, test each |
| Dependency for something tiny | Copy a few lines, or use the standard library |
| Private repo fails with `410 Gone` / `verifying module` errors | Set `GOPRIVATE` |
| Version mismatch between teammates | Commit `go.mod` and `go.sum`; MVS gives the same build |

### 4.11 Practice

1. Create a module that prints a quote from `rsc.io/quote/v3` and a title-cased sentence using `golang.org/x/text/cases`.
2. Downgrade `rsc.io/quote` to `v1.5.1`, look at the `go.mod` diff, then upgrade back.
3. Run `go list -m -u all` and `go mod why` on one indirect dependency.
4. Install `govulncheck` and run it on your module.

---

## Summary

- A **package** is a directory of files with the same `package` clause. Names starting with a capital letter are exported.
- The **import path** is the module path plus the directory. Cycles are forbidden.
- `internal/` packages can only be imported from the tree rooted at their parent. Use them to keep code private to your module.
- A **module** is defined by `go.mod`: its path, the minimum Go version and minimum versions of its dependencies. Minimal Version Selection makes builds reproducible.
- `go.sum` holds checksums. Commit it. Never edit it.
- Add dependencies with `go get` or `go mod tidy`, inspect them with `go list -m`, install tools with `go install` or `go get -tool`.
- Major versions v2+ live at a different import path ending in `/vN`.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can create a module with several packages and an `internal/` package from scratch.
- [ ] You can explain what each line of a `go.mod` and `go.sum` means.
- [ ] You can add, upgrade, downgrade and remove a dependency.

---

[← 14.errors](../14.errors/README.md) | [↑ 01.basics](../README.md) | [16.testing-basics →](../16.testing-basics/README.md)
