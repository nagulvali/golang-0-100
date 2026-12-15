# Modules first look

> **Level:** Beginner · **Lessons:** 2 · Part of [00.introduction](../README.md)
>
> All commands are tested with **Go 1.27** (go1.27.5). Dependency examples use `rsc.io/quote`, a tiny module the Go team publishes for exactly this purpose, so the versions and outputs shown are stable.

## Goal

Know what a module is and create one with `go mod init`, choosing a good module path. Split your code into packages inside the module. Add, upgrade, downgrade and remove a third-party dependency, read `go.mod` and `go.sum`, and understand where the code comes from and how Go makes sure nobody tampered with it. Modules in depth (versioning, publishing, workspaces, vendoring, private modules) come later in `02.advanced/08.modules-in-depth`.

## Contents

- [Quick reference](#quick-reference)
- [1. go mod init](#1-go-mod-init)
  - [1.1 Packages and modules](#11-packages-and-modules)
  - [1.2 `go mod init`](#12-go-mod-init)
  - [1.3 Choosing a module path](#13-choosing-a-module-path)
  - [1.4 Several packages in one module](#14-several-packages-in-one-module)
  - [1.5 `internal`: packages only your module may use](#15-internal-packages-only-your-module-may-use)
  - [1.6 Where `go.mod` is looked for](#16-where-gomod-is-looked-for)
  - [1.7 Commit `go.mod` (and `go.sum`)](#17-commit-gomod-and-gosum)
  - [1.8 Common mistakes](#18-common-mistakes)
  - [1.9 Practice](#19-practice)
- [2. Adding a dependency](#2-adding-a-dependency)
  - [2.1 Finding a package](#21-finding-a-package)
  - [2.2 Import it, then `go mod tidy`](#22-import-it-then-go-mod-tidy)
  - [2.3 Reading `go.mod`](#23-reading-gomod)
  - [2.4 Reading `go.sum`](#24-reading-gosum)
  - [2.5 Where the code comes from](#25-where-the-code-comes-from)
  - [2.6 `go get`: choose versions](#26-go-get-choose-versions)
  - [2.7 How Go picks versions: Minimal Version Selection](#27-how-go-picks-versions-minimal-version-selection)
  - [2.8 Major versions are different modules](#28-major-versions-are-different-modules)
  - [2.9 Inspecting dependencies](#29-inspecting-dependencies)
  - [2.10 Removing a dependency](#210-removing-a-dependency)
  - [2.11 Using a local copy: `replace`](#211-using-a-local-copy-replace)
  - [2.12 Common mistakes](#212-common-mistakes)
  - [2.13 Practice](#213-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Command |
| --- | --- |
| Start a module | `go mod init github.com/you/project` |
| Add the dependencies your imports need (and remove unused ones) | `go mod tidy` |
| Add a dependency, latest version | `go get rsc.io/quote` |
| A specific version | `go get rsc.io/quote@v1.5.2` |
| Upgrade one dependency | `go get rsc.io/quote@latest` |
| Upgrade only to bug-fix releases | `go get -u=patch ./...` |
| Remove a dependency | delete the imports, then `go mod tidy` (or `go get rsc.io/quote@none`) |
| See all dependencies and their versions | `go list -m all` |
| See which have newer versions | `go list -m -u all` |
| See all versions of a module | `go list -m -versions rsc.io/quote` |
| Why is this module here? | `go mod why -m golang.org/x/text` |
| Check downloaded code was not modified | `go mod verify` |
| Use a local copy of a dependency | `go mod edit -replace example.com/lib=../lib` |
| Would `tidy` change anything? (CI check) | `go mod tidy -diff` |

---

## 1. go mod init

### 1.1 Packages and modules

Two words you need to keep apart:

| Word | What it is | Defined by |
| --- | --- | --- |
| **Package** | A folder of `.go` files that are compiled together and share a name (`package greet`). The unit of **code organisation** and **visibility** | the `package` line in each file |
| **Module** | A tree of folders (one or more packages) that is **versioned and released together**. The unit of **dependency management** | a `go.mod` file at the root of the tree |

```text
hello/                       ← the MODULE root (has go.mod)
├── go.mod                   ← module example.com/hello
├── main.go                  ← package main        import path: example.com/hello
├── greet/
│   └── greet.go             ← package greet       import path: example.com/hello/greet
└── internal/
    └── secret/
        └── secret.go        ← package secret      import path: example.com/hello/internal/secret
```

A package's **import path** is the **module path + the folder path** inside the module. That is how you import your own packages and how others import yours.

Every program you build, even hello world, belongs to a module. Without one, `go build` and `go run .` fail:

```text
go: go.mod file not found in current directory or any parent directory; see 'go help modules'
```

### 1.2 `go mod init`

```console
$ mkdir hello && cd hello
$ go mod init example.com/hello
go: creating new go.mod: module example.com/hello
$ cat go.mod
module example.com/hello

go 1.27.5
```

That's it: a module is a folder with this file. The two lines mean:

| Line | Meaning |
| --- | --- |
| `module example.com/hello` | The **module path**: the name of the module, and the prefix of every import path inside it |
| `go 1.27.5` | The **minimum Go version** needed, and the **language version** the code is compiled with ([Multiple versions and toolchains](../03.setup/README.md#23-the-go-and-toolchain-lines-in-gomod)) |

As you add dependencies, `go.mod` grows `require` lines, and a second file, `go.sum`, appears (section 2).

> **Edge case: which Go version `go mod init` writes.** It writes the version of the toolchain you run (`go 1.27.5` here). Go **1.26.0** briefly wrote one release lower (`go 1.25.0`); Go 1.26.1 restored the old behaviour. To support older Go versions, lower the line right after: `go get go@1.26.0`.

### 1.3 Choosing a module path

The module path should be **where the code can be downloaded from**, if it will ever be shared. The `go` command uses it to find the code.

| Situation | Good module path |
| --- | --- |
| Code on GitHub at `github.com/alice/todo` | `github.com/alice/todo` |
| GitLab, Bitbucket, your own Git server | `gitlab.com/alice/todo`, `git.company.com/team/todo` |
| Your own domain | `alice.dev/todo` (needs a small HTML page that tells Go where the repository is; see `02.advanced/08.modules-in-depth`) |
| Practice code, never published | `example.com/todo` (`example.com` is reserved for examples and never conflicts) |
| A quick throw-away program | `todo` works too, but see the edge cases |

Rules, each one tested:

```console
$ go mod init
go: cannot determine module path for source directory /home/you/mi (outside GOPATH, module path must be specified)

Example usage:
	'go mod init example.com/m' to initialize a v0 or v1 module
	'go mod init example.com/m/v2' to initialize a v2 module

Run 'go help mod init' for more information.

$ go mod init "my module"
go: malformed module path "my module": invalid char ' '
$ go mod init example.com/x/
go: malformed module path "example.com/x/": trailing slash
$ go mod init example.com/x@v1
go: malformed module path "example.com/x@v1": invalid char '@'
$ go mod init example.com/x/v1
go: invalid module path "example.com/x/v1": major version suffixes must be in the form of /vN and are only allowed for v2 or later:
	go mod init example.com/x/v2
$ go mod init example.com/a        # in a folder that already has go.mod
go: /home/you/mi/go.mod already exists
```

> **Edge cases of module paths.**
> - **The argument is required** (except in old GOPATH folders or when an old `// import` comment can be used). There is no "use the folder name" default.
> - **Upper-case letters are allowed** (`github.com/You/MyApp`) but avoid them: on case-insensitive file systems (macOS, Windows) the module cache stores them escaped (`!you/!my!app`), and people will type the path wrong. Use lower case.
> - **A path without a dot in the first element** (`hello`, `todo`) is fine for programs you never publish. But never use the name of a **standard library package**. `go mod init strings` succeeds, and then:
>   ```text
>   ambiguous import: found package strings in multiple modules:
>   	strings (/home/you/mf)
>   	 (/usr/local/go/src/strings)
>   ```
> - **Version 2 and above** must end in `/v2`, `/v3`, ... (`example.com/x/v2`). `/v0` and `/v1` are not allowed. Explained in `02.advanced/08.modules-in-depth`.

### 1.4 Several packages in one module

Let's give the hello module a second package. Create `greet/greet.go`:

```go
// Package greet builds greetings.
package greet

import "strings"

// Hello returns a friendly greeting for name.
func Hello(name string) string {
	return "Hello, " + title(name) + "!"
}

// title is not exported: only code inside package greet can call it.
func title(s string) string {
	if s == "" {
		return "stranger"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
```

And use it from `main.go`, importing it by **module path + folder**:

```go
package main

import (
	"fmt"

	"example.com/hello/greet"
)

func main() {
	fmt.Println(greet.Hello("gopher"))
	fmt.Println(greet.Hello(""))
}
```

```console
$ go run .
Hello, Gopher!
Hello, stranger!
$ go list ./...
example.com/hello
example.com/hello/greet
```

Rules shown by this example:

| Rule | Detail |
| --- | --- |
| One folder = one package | All `.go` files in `greet/` must say `package greet` (test files may also use `package greet_test`) |
| The package name is the last part of the import path, by convention | `example.com/hello/greet` → `package greet`, used as `greet.Hello` |
| Only **exported** (capitalised) names are visible outside a package | `greet.title(...)` fails: `name title not exported by package greet` |
| No relative imports | `import "./greet"` fails: `"./greet" is relative, but relative import paths are not supported in module mode` |
| No short imports of your own packages | `import "greet"` fails: `package greet is not in std (/usr/local/go/src/greet)`. Use the full path |
| Imports are grouped | Standard library first, then a blank line, then everything else (`gofmt` keeps each group sorted) |
| A package cannot import itself, and imports cannot form a cycle | `a` imports `b` imports `a` is a compile error: `import cycle not allowed` |

### 1.5 `internal`: packages only your module may use

A folder named **`internal`** makes everything below it private to the code **rooted at the parent of `internal`**. In the tree from 1.1, `example.com/hello/internal/secret` can be imported by any package in the `hello` module, but **not** by another module. This lets you split code into packages without promising anything to the outside world. You will use it a lot when you build services (`01.basics/15.packages-and-modules`).

### 1.6 Where `go.mod` is looked for

The `go` command looks for `go.mod` in the **current folder and then each parent folder**, and uses the first one it finds. Everything below that folder is part of the module, **except** folders that contain their own `go.mod`: they are **separate modules**.

```text
~/code/app/            go.mod: module example.com/app
├── main.go            ← in example.com/app
├── store/store.go     ← in example.com/app (package example.com/app/store)
└── tools/
    ├── go.mod         ← a NESTED module: example.com/app/tools
    └── gen.go         ← NOT part of example.com/app; `./...` from ~/code/app skips it
```

> **Edge cases of module boundaries.**
> - A nested `go.mod` cuts the tree: `go build ./...` in the parent does not see the nested module's packages, and the parent cannot import them without a `require` (or a workspace). Beginners create one by accident by running `go mod init` in a sub-folder. One repository = one module is the right default.
> - `go env GOMOD` prints which `go.mod` is in use (`/dev/null` or `NUL` outside a module).
> - A `go.work` file can combine several modules for local development (`go work init ./a ./b`). That is a topic for `02.advanced/08.modules-in-depth`.

### 1.7 Commit `go.mod` (and `go.sum`)

Both files are part of your source code. **Commit them to Git.** They make your build reproducible: anyone who clones the repository builds with exactly the same dependency versions.

### 1.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Running `go mod init` without a path | Give a path: `go mod init github.com/you/project` |
| Using a standard-library name as module path | Use a path with a domain, e.g. `example.com/strings` |
| `go mod init` in every sub-folder | One `go.mod` at the repository root |
| Importing your own package as `"./greet"` or `"greet"` | `"example.com/hello/greet"` (module path + folder) |
| Folder name and package name differ without reason | Keep them the same |
| Editing `go.mod` by hand to "fix" things | Use `go get`, `go mod tidy`, `go mod edit` |
| Not committing `go.mod`/`go.sum` | Commit both |

### 1.9 Practice

1. Create a module `example.com/calc` with a package `calc/mathx` that has an exported `Add` and an unexported `check` function. Use `Add` from `main`.
2. Try to call `mathx.check` from `main`. Write down the error.
3. Try `import "./mathx"` and `import "mathx"`. Write down both errors.
4. Run `go mod init` in an existing module's sub-folder. What does `go build ./...` from the root do now? Delete the extra `go.mod`.
5. Run `go mod init strings` in a new folder, write hello world, and run it. Explain the error.
6. Create `internal/config` in your module and import it from `main`. It works. Why couldn't another module import it?

---

## 2. Adding a dependency

### 2.1 Finding a package

Before adding a library, check the standard library: it covers HTTP, JSON, SQL interfaces, crypto, compression, templates, testing and much more. When you do need a third-party package, search on **[pkg.go.dev](https://pkg.go.dev)**. Each package page shows its documentation, versions, license, which packages import it ("Imported by") and whether it has known vulnerabilities. [Reading the docs](../07.reading-the-docs/README.md) shows how to judge a package there.

We'll use `rsc.io/quote`, which returns famous Go quotes.

### 2.2 Import it, then `go mod tidy`

The usual workflow: **write the import in your code first**, then let Go find the module.

```go
package main

import (
	"fmt"

	"rsc.io/quote"
)

func main() {
	fmt.Println(quote.Go())
}
```

Running it before the dependency is added fails, and tells you what to do:

```console
$ go run .
main.go:6:2: no required module provides package rsc.io/quote; to add it:
	go get rsc.io/quote
```

`go mod tidy` adds every missing module your imports need (and removes ones you no longer use):

```console
$ go mod tidy
go: finding module for package rsc.io/quote
go: downloading rsc.io/quote v1.5.2
go: found rsc.io/quote in rsc.io/quote v1.5.2
go: downloading rsc.io/sampler v1.3.0
go: downloading golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
$ go run .
Don't communicate by sharing memory, share memory by communicating.
```

Output:

```text
Don't communicate by sharing memory, share memory by communicating.
```

You asked for one module and got three: `rsc.io/quote` needs `rsc.io/sampler`, which needs `golang.org/x/text`. These are **indirect dependencies**.

### 2.3 Reading `go.mod`

```text
module example.com/q

go 1.27.5

require rsc.io/quote v1.5.2

require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/sampler v1.3.0 // indirect
)
```

| Part | Meaning |
| --- | --- |
| `require rsc.io/quote v1.5.2` | Your code imports `rsc.io/quote` and needs **at least** version v1.5.2 |
| `// indirect` | Your code does not import this module directly; something you depend on needs it |
| Two `require` blocks | `go mod tidy` keeps direct and indirect dependencies in separate blocks (since Go 1.17); for modules at `go 1.27`+ it also merges any extra blocks into these two |
| `v0.0.0-20170915032832-14c0d48ead0c` | A **pseudo-version**: a commit with no version tag, written as `v0.0.0-<UTC time>-<12-char commit hash>` |

Versions follow **semantic versioning**: `vMAJOR.MINOR.PATCH`.

| Change | Example | Promise |
| --- | --- | --- |
| PATCH | v1.5.1 → v1.5.2 | bug fixes only |
| MINOR | v1.5.2 → v1.6.0 | new features, nothing broken |
| MAJOR | v1.6.0 → v2.0.0 | may break your code, so it gets a **new import path** (`.../v2`) |
| v0.x.y | v0.3.1 | no promises at all yet |

### 2.4 Reading `go.sum`

```text
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c h1:qgOY6WgZOaTkIIMiVjBQcw93ERBE4m30iBm00nkL0i8=
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c/go.mod h1:NqM8EUOU14njkJ3fqMW+pc6Ldnwhi/IjpwHt7yyuwOQ=
rsc.io/quote v1.5.2 h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=
rsc.io/quote v1.5.2/go.mod h1:LzX7hefJvL54yjefDEDHNONDjII0t9xZLPXsUe+TKr0=
rsc.io/sampler v1.3.0 h1:7uVkIFmeBqHfdjD+gZwtXXI+RODJ2Wc4O7MPEh/QiW4=
rsc.io/sampler v1.3.0/go.mod h1:T1hPZKmBbMNahiBKFy5HrXp6adAjACjK9JXDnKaTXpA=
```

`go.sum` is **not a lock file**: versions are chosen from `go.mod`. `go.sum` holds a **cryptographic hash** (`h1:` = SHA-256 of the files) of each module version, and of its `go.mod` file (the `/go.mod` lines). Every time the `go` command downloads or uses a module, it checks the hash. If the code changed, even by one byte, the build stops:

```console
$ go run .        # after someone changed a hash in go.sum (or the code on the server changed)
verifying rsc.io/quote@v1.5.2: checksum mismatch
	downloaded: h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=
	go.sum:     h1:XXXXysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=

SECURITY ERROR
This download does NOT match an earlier download recorded in go.sum.
The bits may have been replaced on the origin server, or an attacker may
have intercepted the download attempt.

For more information, see 'go help module-auth'.
```

And if `go.sum` is missing an entry (for example you deleted it):

```console
$ go run .
main.go:6:2: missing go.sum entry for module providing package rsc.io/quote (imported by example.com/s); to add:
	go get example.com/s
```

Running `go mod tidy` puts all entries back. Commit `go.sum`; never edit it by hand.

### 2.5 Where the code comes from

```text
           go get / go mod tidy
                    │
                    ▼
  ┌──────────────────────────────┐   1. ask for rsc.io/quote@v1.5.2
  │  module proxy                │◄───────────────────────────────────
  │  proxy.golang.org            │   (GOPROXY)  returns the .zip and .mod
  └──────────────────────────────┘
  ┌──────────────────────────────┐   2. "what is the hash of v1.5.2?"
  │  checksum database           │◄───────────────────────────────────
  │  sum.golang.org              │   (GOSUMDB)  a public, append-only log
  └──────────────────────────────┘
                    │ 3. hashes match → write go.sum, extract into the module cache
                    ▼
        $(go env GOMODCACHE)/rsc.io/quote@v1.5.2/    (read-only, shared by all projects)
```

- **The module proxy** (`GOPROXY=https://proxy.golang.org,direct`) is a cache run by Google that keeps a copy of every public module version that was ever requested. If the author deletes their repository, your build still works. `direct` means "if the proxy doesn't have it, download from the source repository (Git)".
- **The checksum database** (`GOSUMDB=sum.golang.org`) is a public log of the hash of every module version. It guarantees that **you get the same code as everyone else**, even the first time you download a version.
- **The module cache** is the local copy ([GOMODCACHE](../03.setup/README.md#45-gomodcache-the-module-cache)). After the first download, builds work offline.
- **Private code** (your company's repositories) must not go through the public proxy or checksum database: set `go env -w GOPRIVATE=github.com/yourcompany/*`. Details in `02.advanced/08.modules-in-depth`.

### 2.6 `go get`: choose versions

`go mod tidy` picks the **latest** version of anything missing. `go get` lets you choose:

```console
$ go get rsc.io/quote@v1.3.0           # a specific version (here: a downgrade)
go: downgraded rsc.io/quote v1.5.2 => v1.3.0
$ go get rsc.io/quote@latest           # the newest release
go: upgraded rsc.io/quote v1.3.0 => v1.5.2
$ go list -m -versions rsc.io/quote    # which versions exist?
rsc.io/quote v0.9.9-pre1 v1.0.0 v1.1.0 v1.2.0 v1.2.1 v1.3.0 v1.4.0 v1.5.0 v1.5.1 v1.5.2 v1.5.3-pre1
```

| Command | Effect |
| --- | --- |
| `go get example.com/mod` | Add or upgrade to the latest version |
| `go get example.com/mod@v1.2.3` | Exactly v1.2.3 (up or down) |
| `go get example.com/mod@latest` | The latest release (pre-releases like `-pre1` are skipped) |
| `go get example.com/mod@master` | The latest commit on a branch (gives a pseudo-version) |
| `go get example.com/mod@none` | Remove it (and anything that requires it) |
| `go get -u ./...` | Upgrade **all** dependencies of your packages to their latest minor/patch |
| `go get -u=patch ./...` | Upgrade all to the latest **patch** only (safer) |
| `go get go@1.27.0` | Change the module's Go version ([section 2.6 of Setup](../03.setup/README.md#26-changing-a-modules-go-version)) |

Seeing what could be upgraded, without changing anything (newer versions in brackets):

```console
$ go list -m -u all
example.com/quotes
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c [v0.45.0]
rsc.io/quote v1.5.2
rsc.io/sampler v1.3.0 [v1.99.99]
```

> **Edge case: `-u` can change behaviour even without a major version change.** `rsc.io/sampler` deliberately ships a misbehaving v1.99.99 to demonstrate this. With `quote.Hello()`:
>
> ```console
> $ go run .
> Hello, world.
> $ go get -u ./...
> go: upgraded golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c => v0.45.0
> go: upgraded rsc.io/sampler v1.3.0 => v1.99.99
> $ go run .
> 99 bottles of beer on the wall, 99 bottles of beer, ...
> ```
>
> Upgrades are a code change: run your tests after every upgrade, and prefer `-u=patch` when you just want fixes. To go back: `go get rsc.io/sampler@v1.3.0`.

> **Edge case: `go get` before `go mod tidy` may mark direct dependencies `// indirect`.** `go get` records versions; it doesn't analyse your imports. Run `go mod tidy` afterwards and it fixes the comments and the `go.sum` entries. Good habit: `go get ...` then `go mod tidy`.

> **Edge case: adding a dependency can raise your `go` line.** If the new module's `go.mod` says a newer `go` version than yours, `go get` raises yours: `go: upgraded go 1.27.0 => 1.27.5`.

### 2.7 How Go picks versions: Minimal Version Selection

When several modules require the same dependency at different versions, Go picks the **highest of the minimum versions required**. Never something newer that nobody asked for.

```text
your module  requires  A v1.2.0   and   B v1.0.0
A v1.2.0     requires  C v1.3.0
B v1.0.0     requires  C v1.5.0
                                        → Go uses C v1.5.0 (the highest minimum), even if C v1.9.0 exists
```

This is called **Minimal Version Selection** (MVS). It makes builds **reproducible without a lock file**: the same `go.mod` always gives the same versions, today and in five years. Newer versions only arrive when someone runs `go get` and commits the change.

### 2.8 Major versions are different modules

A **new major version** (v2+) has a **different import path**, so you can even use two major versions side by side:

```go
package main

import (
	"fmt"

	"rsc.io/quote"
	quoteV3 "rsc.io/quote/v3"
)

func main() {
	fmt.Println(quote.Go())
	fmt.Println(quoteV3.GoV3())
}
```

```console
$ go get rsc.io/quote/v3
go: downloading rsc.io/quote/v3 v3.1.0
go: added rsc.io/quote/v3 v3.1.0
$ go run .
Don't communicate by sharing memory, share memory by communicating.
Don't communicate by sharing memory, share memory by communicating.
```

`go get rsc.io/quote@v3.1.0` does **not** work: v3 lives at the path `rsc.io/quote/v3`. Without the alias, the package name would be `quote` for both, so one of them must be renamed in the import (`quoteV3 "rsc.io/quote/v3"`).

### 2.9 Inspecting dependencies

```console
$ go list -m all                      # every module in the build
example.com/q
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
rsc.io/quote v1.5.2
rsc.io/sampler v1.3.0
$ go mod why -m golang.org/x/text      # why is it needed? the import chain
# golang.org/x/text
example.com/q
rsc.io/quote
rsc.io/sampler
golang.org/x/text/language
$ go mod graph                         # who requires what
example.com/q go@1.27.5
example.com/q golang.org/x/text@v0.0.0-20170915032832-14c0d48ead0c
example.com/q rsc.io/quote@v1.5.2
example.com/q rsc.io/sampler@v1.3.0
go@1.27.5 toolchain@go1.27.5
rsc.io/quote@v1.5.2 rsc.io/sampler@v1.3.0
rsc.io/sampler@v1.3.0 golang.org/x/text@v0.0.0-20170915032832-14c0d48ead0c
$ go mod verify                         # are the files in the module cache unchanged?
all modules verified
```

> **Edge case: `go mod why` without `-m`** asks about a **package**, not a module, and `golang.org/x/text` (the module root) is not a package anybody imports: `(main module does not need package golang.org/x/text)`. Use `-m` for modules.

### 2.10 Removing a dependency

Delete the imports from your code, then:

```console
$ go mod tidy
$ cat go.mod
module example.com/q

go 1.27.5
```

`go mod tidy` removed every module nobody imports any more, and their `go.sum` lines. `go get rsc.io/quote@none` removes one module explicitly (and your build fails if code still imports it).

Use `go mod tidy -diff` (Go 1.23+) in CI to check that `go.mod` and `go.sum` are tidy: it prints what would change and exits with status 1, without changing anything.

### 2.11 Using a local copy: `replace`

To try a change in a dependency, or to use a module that isn't published yet, point its path at a local folder:

```console
$ go mod edit -replace example.com/mylib=../mylib
$ go mod tidy
$ cat go.mod
module example.com/h

go 1.27.5

require example.com/mylib v0.0.0-00010101000000-000000000000

replace example.com/mylib => ../mylib
```

```console
$ go run .
hi from local mylib
```

`v0.0.0-00010101000000-000000000000` is a placeholder version for a module that only exists locally. `replace` only applies when your module is the one being built; it is ignored when someone else depends on your module. Remove it before publishing: `go mod edit -dropreplace example.com/mylib`.

### 2.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go get` to install a command-line tool | `go install tool@latest` ([go build, go run and go install](../05.the-go-command/README.md#14-go-install-a-program-from-the-internet)) |
| Adding a dependency for ten lines of code | Check the standard library; *a little copying is better than a little dependency* |
| `go get -u ./...` right before a release | Upgrade early, run the tests, prefer `-u=patch` |
| Editing `go.sum` or deleting it to "fix" an error | Run `go mod tidy`; a checksum mismatch is a **security** error, investigate it |
| `go get rsc.io/quote@v3.1.0` | Major versions are separate paths: `go get rsc.io/quote/v3` |
| Forgetting to commit `go.sum` | CI fails with `missing go.sum entry`. Commit it |
| Leaving `replace ../mylib` in a published module | Drop it; it breaks for everyone else (and for `go install mod@version`) |
| Private repositories through the public proxy | Set `GOPRIVATE` |

### 2.13 Practice

1. Make a module that prints `quote.Go()` and `quote.Hello()`. Add the dependency with `go mod tidy`, then read `go.mod` and `go.sum`.
2. Downgrade `rsc.io/quote` to `v1.3.0`, then upgrade back to `@latest`. Watch `go.mod` change.
3. Run `go list -m -u all`. Then run `go get -u ./...` and `go run .`. What happened to `quote.Hello()`? Fix it with `go get rsc.io/sampler@v1.3.0`.
4. Add `rsc.io/quote/v3` next to v1 and use both.
5. Change one character of a hash in `go.sum` and run the program. Read the whole security error. Restore it with `go mod tidy`... does it? (Hint: delete the bad line first.)
6. Create a local module `example.com/mylib` in a sibling folder and use it with `replace`.
7. Remove all imports of `rsc.io/quote`, run `go mod tidy -diff`, then `go mod tidy`.

---

## Summary

- A **package** is a folder of files compiled together; a **module** is a tree of packages versioned together, defined by **`go.mod`**. Import path = module path + folder.
- `go mod init <path>`: use where the code will live (`github.com/you/repo`) or `example.com/...` for practice. Never a standard-library name; `/vN` only for v2+. One `go.mod` per repository.
- Write the import, then **`go mod tidy`**. **`go get mod@version`** upgrades, downgrades (`@v1.3.0`), or removes (`@none`). `go list -m all`, `-u`, `-versions`, `go mod why -m` and `go mod graph` inspect.
- **`go.mod`** = requirements (with `// indirect` for transitive ones). **`go.sum`** = hashes that make tampering a **SECURITY ERROR**. Commit both.
- Code comes from the **module proxy**, is checked against the **checksum database**, and is stored read-only in the **module cache**. **MVS** picks the highest required minimum, so builds are reproducible.
- New major versions have new import paths (`rsc.io/quote/v3`). `replace` points a module at a local folder.

## You are ready to move on when

- [ ] You can explain the difference between a package and a module.
- [ ] You can create a module with a good path and use a second package inside it.
- [ ] You can add, upgrade, downgrade and remove a dependency, and explain each line of `go.mod`.
- [ ] You can explain what `go.sum` protects against and what happens on a checksum mismatch.
- [ ] You know why `go get -u` is a code change that needs tests.

---

[← 05.the-go-command](../05.the-go-command/README.md) | [↑ 00.introduction](../README.md) | [07.reading-the-docs →](../07.reading-the-docs/README.md)
