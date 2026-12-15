# Modules in depth

> **Level:** Intermediate · **Lessons:** 11 · Part of [02.advanced](../README.md)
>
> Every command and program on this page was run with **Go 1.27.5**, and the output shown is the real output. Features that need a newer Go are marked with the version that added them.

## Goal

Versioning, MVS, workspaces, private modules, build constraints, embed and generate.

In [01.basics › 15.packages-and-modules](../../01.basics/15.packages-and-modules/README.md) you learned to create a module, add a dependency and read `go.mod`. This topic goes all the way down: how versions are numbered and chosen, how to override them, how to work on several modules at once, how to build offline and from private servers, how to make one codebase build differently per platform, how to ship files inside a binary, how to generate code, and how to publish a module other people can depend on.

## Contents

- [Quick reference](#quick-reference)
  - [Every `go.mod` directive](#every-gomod-directive)
  - [Everyday commands](#everyday-commands)
  - [Environment variables for modules](#environment-variables-for-modules)
- [The module lab: real modules on your disk](#the-module-lab-real-modules-on-your-disk)
  - [Step 1: the `mkproxy` tool](#step-1-the-mkproxy-tool)
  - [Step 2: the fake modules](#step-2-the-fake-modules)
  - [Step 3: point the go command at the lab](#step-3-point-the-go-command-at-the-lab)
- [1. Semver and v2 paths](#1-semver-and-v2-paths)
  - [1.1 What a module version looks like](#11-what-a-module-version-looks-like)
  - [1.2 Pre-releases and build metadata](#12-pre-releases-and-build-metadata)
  - [1.3 v0 and v1: the promise](#13-v0-and-v1-the-promise)
  - [1.4 Pseudo-versions: versions for commits without a tag](#14-pseudo-versions-versions-for-commits-without-a-tag)
  - [1.5 Version queries: what you can put after `@`](#15-version-queries-what-you-can-put-after-)
  - [1.6 The import compatibility rule](#16-the-import-compatibility-rule)
  - [1.7 Using v1 and v2 side by side](#17-using-v1-and-v2-side-by-side)
  - [1.8 Releasing v2 of your own module](#18-releasing-v2-of-your-own-module)
  - [1.9 Upgrading your code to someone's v2](#19-upgrading-your-code-to-someones-v2)
  - [1.10 `+incompatible` and `gopkg.in`](#110-incompatible-and-gopkgin)
  - [1.11 Edge cases](#111-edge-cases)
  - [1.12 Common mistakes](#112-common-mistakes)
  - [1.13 Practice](#113-practice)
- [2. Minimal version selection](#2-minimal-version-selection)
  - [2.1 The problem every package manager must solve](#21-the-problem-every-package-manager-must-solve)
  - [2.2 The MVS rule](#22-the-mvs-rule)
  - [2.3 Watch MVS work](#23-watch-mvs-work)
  - [2.4 Inspecting the graph](#24-inspecting-the-graph)
  - [2.5 Upgrading moves other modules up too](#25-upgrading-moves-other-modules-up-too)
  - [2.6 Downgrading can remove other modules](#26-downgrading-can-remove-other-modules)
  - [2.7 The `go` line is a requirement too (Go 1.21+)](#27-the-go-line-is-a-requirement-too-go-121)
  - [2.8 `go`, `toolchain` and `GOTOOLCHAIN` explained](#28-go-toolchain-and-gotoolchain-explained)
  - [2.9 Why your `go.mod` lists indirect dependencies](#29-why-your-gomod-lists-indirect-dependencies)
  - [2.10 `go.sum`: checksums, not a lock file](#210-gosum-checksums-not-a-lock-file)
  - [2.11 Edge cases](#211-edge-cases)
  - [2.12 Common mistakes](#212-common-mistakes)
  - [2.13 Practice](#213-practice)
- [3. Replace, exclude, retract](#3-replace-exclude-retract)
  - [3.1 `replace`: use different code](#31-replace-use-different-code)
  - [3.2 The rules of `replace`](#32-the-rules-of-replace)
  - [3.3 `exclude`: pretend a version does not exist](#33-exclude-pretend-a-version-does-not-exist)
  - [3.4 Deprecating a whole module](#34-deprecating-a-whole-module)
  - [3.5 `retract`: withdrawing your own versions](#35-retract-withdrawing-your-own-versions)
  - [3.6 `ignore`: folders the go command should skip (Go 1.25+)](#36-ignore-folders-the-go-command-should-skip-go-125)
  - [3.7 `godebug` and `//go:debug`: keep old behaviour (Go 1.21+)](#37-godebug-and-godebug-keep-old-behaviour-go-121)
  - [3.8 Common mistakes](#38-common-mistakes)
  - [3.9 Practice](#39-practice)
- [4. Workspaces](#4-workspaces)
  - [4.1 The problem](#41-the-problem)
  - [4.2 Creating a workspace](#42-creating-a-workspace)
  - [4.3 How a workspace resolves versions](#43-how-a-workspace-resolves-versions)
  - [4.4 The `go work` commands](#44-the-go-work-commands)
  - [4.5 `go work sync`](#45-go-work-sync)
  - [4.6 `GOWORK`, `go.work.sum` and `replace` in `go.work`](#46-gowork-goworksum-and-replace-in-gowork)
  - [4.7 Vendoring a workspace (Go 1.22+)](#47-vendoring-a-workspace-go-122)
  - [4.8 Commit `go.work` or not?](#48-commit-gowork-or-not)
  - [4.9 Edge cases](#49-edge-cases)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [5. Vendoring](#5-vendoring)
  - [5.1 What vendoring is](#51-what-vendoring-is)
  - [5.2 `go mod vendor`](#52-go-mod-vendor)
  - [5.3 When the vendor folder is used](#53-when-the-vendor-folder-is-used)
  - [5.4 Keeping `vendor/` in sync](#54-keeping-vendor-in-sync)
  - [5.5 What is (and is not) copied](#55-what-is-and-is-not-copied)
  - [5.6 The big gotcha: editing vendored code](#56-the-big-gotcha-editing-vendored-code)
  - [5.7 Common mistakes](#57-common-mistakes)
  - [5.8 Practice](#58-practice)
- [6. Private modules](#6-private-modules)
  - [6.1 How the go command downloads a module](#61-how-the-go-command-downloads-a-module)
  - [6.2 What goes wrong without configuration](#62-what-goes-wrong-without-configuration)
  - [6.3 `GOPRIVATE`, `GONOPROXY`, `GONOSUMDB`](#63-goprivate-gonoproxy-gonosumdb)
  - [6.4 The `GOPROXY` list in detail](#64-the-goproxy-list-in-detail)
  - [6.5 Authentication: letting `git` reach private repositories](#65-authentication-letting-git-reach-private-repositories)
  - [6.6 Private modules in CI and Docker](#66-private-modules-in-ci-and-docker)
  - [6.7 Running your own module proxy](#67-running-your-own-module-proxy)
  - [6.8 Vanity import paths](#68-vanity-import-paths)
  - [6.9 Common mistakes](#69-common-mistakes)
  - [6.10 Practice](#610-practice)
- [7. The tool directive (Go 1.24+)](#7-the-tool-directive-go-124)
  - [7.1 The problem](#71-the-problem)
  - [7.2 `go get -tool`](#72-go-get--tool)
  - [7.3 Running tools](#73-running-tools)
  - [7.4 The `tool` meta-pattern and managing tools](#74-the-tool-meta-pattern-and-managing-tools)
  - [7.5 Keeping tools out of your main dependency graph](#75-keeping-tools-out-of-your-main-dependency-graph)
  - [7.6 Edge cases](#76-edge-cases)
  - [7.7 Common mistakes](#77-common-mistakes)
  - [7.8 Practice](#78-practice)
- [8. Build constraints](#8-build-constraints)
  - [8.1 What they are](#81-what-they-are)
  - [8.2 Syntax](#82-syntax)
  - [8.3 The tags that are set for you](#83-the-tags-that-are-set-for-you)
  - [8.4 File name suffixes: constraints without a comment](#84-file-name-suffixes-constraints-without-a-comment)
  - [8.5 A complete example: per-OS code and a debug flag](#85-a-complete-example-per-os-code-and-a-debug-flag)
  - [8.6 `go1.N` constraints change the language version of a file](#86-go1n-constraints-change-the-language-version-of-a-file)
  - [8.7 The old `// +build` syntax](#87-the-old--build-syntax)
  - [8.8 Common patterns](#88-common-patterns)
  - [8.9 Edge cases](#89-edge-cases)
  - [8.10 Common mistakes](#810-common-mistakes)
  - [8.11 Practice](#811-practice)
- [9. go:embed](#9-goembed)
  - [9.1 What it is](#91-what-it-is)
  - [9.2 The three variable types](#92-the-three-variable-types)
  - [9.3 A complete example](#93-a-complete-example)
  - [9.4 Pattern rules](#94-pattern-rules)
  - [9.5 Where the directive may go](#95-where-the-directive-may-go)
  - [9.6 Working with `embed.FS`](#96-working-with-embedfs)
  - [9.7 Edge cases](#97-edge-cases)
  - [9.8 Common mistakes](#98-common-mistakes)
  - [9.9 Practice](#99-practice)
- [10. go generate](#10-go-generate)
  - [10.1 What it is](#101-what-it-is)
  - [10.2 The directive](#102-the-directive)
  - [10.3 Example 1: `stringer` with the tool directive](#103-example-1-stringer-with-the-tool-directive)
  - [10.4 Example 2: your own generator, variables and flags](#104-example-2-your-own-generator-variables-and-flags)
  - [10.5 Variables available to commands](#105-variables-available-to-commands)
  - [10.6 Flags](#106-flags)
  - [10.7 The "generated" marker](#107-the-generated-marker)
  - [10.8 Good practices](#108-good-practices)
  - [10.9 Common mistakes](#109-common-mistakes)
  - [10.10 Practice](#1010-practice)
- [11. Publishing a module](#11-publishing-a-module)
  - [11.1 Before the first release](#111-before-the-first-release)
  - [11.2 Releasing a version](#112-releasing-a-version)
  - [11.3 Published versions are forever](#113-published-versions-are-forever)
  - [11.4 Multi-module repositories](#114-multi-module-repositories)
  - [11.5 What goes into the module zip](#115-what-goes-into-the-module-zip)
  - [11.6 Checks before every release](#116-checks-before-every-release)
  - [11.7 Version information in binaries (Go 1.24+)](#117-version-information-in-binaries-go-124)
  - [11.8 Deprecating, moving and ending a module](#118-deprecating-moving-and-ending-a-module)
  - [11.9 Release checklist](#119-release-checklist)
  - [11.10 Common mistakes](#1110-common-mistakes)
  - [11.11 Practice](#1111-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

### Every `go.mod` directive

| Directive | Example | What it does | Since |
| --- | --- | --- | --- |
| `module` | `module example.com/shop/v2` | The module path. Every import path in the module starts with it. | |
| `go` | `go 1.25.0` | The **minimum** Go version needed. Also sets the language version for the module's files. | 1.12 (a hard minimum since **1.21**) |
| `toolchain` | `toolchain go1.27.5` | The toolchain the go command should prefer when working **in this module**. | **1.21** |
| `require` | `require example.com/a v1.2.0` | A minimum version of a dependency. | |
| `replace` | `replace example.com/a => ../a` | Use other code for a module (local folder, fork, other version). Main module only. | |
| `exclude` | `exclude example.com/a v1.3.0` | Pretend a version does not exist. Main module only. | |
| `retract` | `retract v1.0.1 // broken build` | Author says "do not use this version of **my** module". | **1.16** |
| `tool` | `tool golang.org/x/tools/cmd/stringer` | Records a command-line tool the module uses; run it with `go tool`. | **1.24** |
| `godebug` | `godebug panicnil=1` | Default GODEBUG settings for programs built in this module. | **1.23** |
| `ignore` | `ignore ./node_modules` | Folders the go command skips when matching `./...` and `all`. | **1.25** |
| `// Deprecated:` | comment above `module` | Marks the whole module as deprecated. | **1.17** |

### Everyday commands

| You want to... | Command |
| --- | --- |
| See every module in the build and its version | `go list -m all` |
| See which updates are available | `go list -m -u all` |
| See all published versions of a module | `go list -m -versions example.com/a` |
| Add or change a dependency | `go get example.com/a@v1.4.0` |
| Upgrade everything your packages import | `go get -u ./...` |
| Upgrade only patch versions | `go get -u=patch ./...` |
| Remove a dependency | `go get example.com/a@none` |
| Fix `go.mod`/`go.sum` to match your imports | `go mod tidy` |
| Check `go.mod` is tidy in CI (no changes made) | `go mod tidy -diff` (**1.23**) |
| Print the requirement graph | `go mod graph` |
| Ask why a module is needed | `go mod why -m example.com/a` |
| Edit `go.mod` from a script | `go mod edit -require=... -replace=... -exclude=...` |
| Copy dependencies into `vendor/` | `go mod vendor` |
| Check the module cache was not tampered with | `go mod verify` |
| Work on several modules together | `go work init ./a ./b` |
| Add a tool dependency | `go get -tool golang.org/x/tools/cmd/stringer` (**1.24**) |
| Run code generators | `go generate ./...` |
| See what a binary was built from | `go version -m ./mybinary` |

### Environment variables for modules

| Variable | Default | Meaning |
| --- | --- | --- |
| `GOPROXY` | `https://proxy.golang.org,direct` | Where to download modules from, in order. |
| `GOSUMDB` | `sum.golang.org` | Checksum database that confirms nobody changed a published version. |
| `GOPRIVATE` | empty | Module path patterns that are private: no proxy, no checksum database. |
| `GONOPROXY` / `GONOSUMDB` | value of `GOPRIVATE` | Fine-grained versions of `GOPRIVATE`. |
| `GOINSECURE` | empty | Patterns allowed to be fetched over plain HTTP. |
| `GOAUTH` | `netrc` | How to authenticate to private servers. (**1.24**) |
| `GOVCS` | `public:git\|hg,private:all` | Which version control tools may be used. |
| `GOFLAGS` | empty | Default flags, for example `-mod=mod`. |
| `GOWORK` | auto (search for `go.work`) | Path to a workspace file, or `off`. |
| `GOTOOLCHAIN` | `auto` | Whether the go command may switch to a newer toolchain. |
| `GOMODCACHE` | `$GOPATH/pkg/mod` | Where downloaded modules are stored. |

---

## The module lab: real modules on your disk

Most module behaviour only shows up when there are **several published versions** of several modules. You cannot publish test modules to the internet just to learn, so this section builds a tiny **module proxy in a folder**. The go command can read a proxy from a `file://` URL, so everything below (version lists, upgrades, retractions, deprecations) behaves exactly as it does with real modules from `proxy.golang.org`.

You need the lab for the hands-on parts of sections 1 to 6. It takes two minutes to set up.

### Step 1: the `mkproxy` tool

A module proxy is just a set of files: for each module, a `list` of versions and, for each version, a `.info`, a `.mod` and a `.zip`. This program builds them from ordinary folders.

```bash
mkdir -p ~/golab/mkproxy && cd ~/golab/mkproxy
go mod init lab/mkproxy
go get golang.org/x/mod@latest
```

`~/golab/mkproxy/main.go`:

```go
// mkproxy turns a folder of module sources into a GOPROXY folder.
//
// Input: one folder per module version, named <anything>@<version>,
// for example greet@v1.0.0. The module path comes from its go.mod.
//
// Usage: go run ./mkproxy <src> <proxy>
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: mkproxy <src> <proxy>")
	}
	src, out := os.Args[1], os.Args[2]
	dirs, err := os.ReadDir(src)
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range dirs {
		if d.IsDir() {
			if err := add(filepath.Join(src, d.Name()), out); err != nil {
				log.Fatalf("%s: %v", d.Name(), err)
			}
		}
	}
}

func add(dir, out string) error {
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return err
	}
	path := modfile.ModulePath(gomod)
	_, version, ok := strings.Cut(filepath.Base(dir), "@")
	if !ok {
		return fmt.Errorf("folder name must look like name@vX.Y.Z")
	}
	mv := module.Version{Path: path, Version: version}
	esc, err := module.EscapePath(path)
	if err != nil {
		return err
	}
	vdir := filepath.Join(out, esc, "@v")
	if err := os.MkdirAll(vdir, 0o755); err != nil {
		return err
	}
	base := filepath.Join(vdir, version)
	if err := os.WriteFile(base+".mod", gomod, 0o644); err != nil {
		return err
	}
	info := fmt.Sprintf(`{"Version":%q,"Time":%q}`, version, time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(base+".info", []byte(info), 0o644); err != nil {
		return err
	}
	f, err := os.Create(base + ".zip")
	if err != nil {
		return err
	}
	defer f.Close()
	if err := zip.CreateFromDir(f, mv, dir); err != nil {
		return err
	}
	list, err := os.OpenFile(filepath.Join(vdir, "list"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer list.Close()
	_, err = fmt.Fprintln(list, version)
	fmt.Printf("added %s@%s\n", path, version)
	return err
}
```

```bash
go build -o ~/golab/bin/mkproxy .
```

### Step 2: the fake modules

Save this as `~/golab/setup.sh` and run `bash ~/golab/setup.sh`. It creates 14 module versions:

| Module | Versions | Used to show |
| --- | --- | --- |
| `example.com/greet` | v1.0.0, v1.1.0, v1.2.0 (buggy), v1.2.1 (retracts v1.2.0) | queries, retraction, replace, workspaces |
| `example.com/greet/v2` | v2.0.0 | major version paths |
| `example.com/a` | v1.2.0 (needs c v1.3.0) | minimal version selection |
| `example.com/b` | v1.2.0 (needs c v1.4.0), v1.3.0 (needs c v1.5.0) | minimal version selection |
| `example.com/c` | v1.3.0, v1.4.0, v1.5.0 | minimal version selection |
| `example.com/oldlog` | v1.0.0, v1.1.0 (deprecated) | deprecation |
| `example.com/future` | v1.0.0 (needs Go 1.99) | the `go` line as a requirement |

```bash
#!/usr/bin/env bash
# setup.sh: builds the module lab in ~/golab.
set -euo pipefail
LAB=~/golab
rm -rf "$LAB/src" "$LAB/proxy" && mkdir -p "$LAB/src" && cd "$LAB/src"

# mod <folder@version> <module path> <go version> <file name> <Go source> [require...]
mod() {
	local dir=$1 path=$2 gover=$3 file=$4 src=$5
	shift 5
	mkdir -p "$dir"
	{
		echo "module $path"
		echo
		echo "go $gover"
		for r in "$@"; do echo; echo "require $r"; done
	} >"$dir/go.mod"
	printf '%s\n' "$src" >"$dir/$file"
}

for v in v1.3.0 v1.4.0 v1.5.0; do
	mod c@$v example.com/c 1.22 c.go "package c

// Version reports which version of c was compiled in.
func Version() string { return \"c $v\" }"
done

mod a@v1.2.0 example.com/a 1.22 a.go 'package a

import "example.com/c"

func Hello() string { return "a v1.2.0 uses " + c.Version() }' "example.com/c v1.3.0"

mod b@v1.2.0 example.com/b 1.22 b.go 'package b

import "example.com/c"

func Hello() string { return "b v1.2.0 uses " + c.Version() }' "example.com/c v1.4.0"

mod b@v1.3.0 example.com/b 1.22 b.go 'package b

import "example.com/c"

func Hello() string { return "b v1.3.0 uses " + c.Version() }' "example.com/c v1.5.0"

GOOD='package greet

// Hello returns a greeting.
func Hello(name string) string { return "Hello, " + name + "!" }'

mod greet@v1.0.0 example.com/greet 1.22 greet.go 'package greet

// Hello returns a greeting.
func Hello(name string) string { return "Hello, " + name }'
mod greet@v1.1.0 example.com/greet 1.22 greet.go "$GOOD"
mod greet@v1.2.0 example.com/greet 1.22 greet.go 'package greet

// Hello returns a greeting. (v1.2.0 has a bug: it ignores name.)
func Hello(name string) string { return "Hello, nobody!" }'
mod greet@v1.2.1 example.com/greet 1.22 greet.go "$GOOD"
printf '\nretract v1.2.0 // Hello ignores its argument.\n' >>greet@v1.2.1/go.mod

mod greet@v2.0.0 example.com/greet/v2 1.22 greet.go 'package greet

import "fmt"

// Hello returns a greeting in the given language.
// v2 changed the signature, so it is a new major version.
func Hello(name, lang string) (string, error) {
	switch lang {
	case "en":
		return "Hello, " + name + "!", nil
	case "es":
		return "¡Hola, " + name + "!", nil
	}
	return "", fmt.Errorf("unknown language %q", lang)
}'

LOG='package oldlog

import "fmt"

func Log(msg string) { fmt.Println("LOG:", msg) }'
mod oldlog@v1.0.0 example.com/oldlog 1.22 oldlog.go "$LOG"
mod oldlog@v1.1.0 example.com/oldlog 1.22 oldlog.go "$LOG"
sed -i.bak '1i\
// Deprecated: use log/slog from the standard library instead.
' oldlog@v1.1.0/go.mod && rm oldlog@v1.1.0/go.mod.bak

mod future@v1.0.0 example.com/future 1.99 future.go 'package future

func Hi() string { return "from the future" }'

"$LAB/bin/mkproxy" "$LAB/src" "$LAB/proxy"
```

### Step 3: point the go command at the lab

Run this in every terminal you use for the lab (or put it in `~/golab/lab.env` and `source` it):

```bash
export LAB=~/golab
export GOPROXY=file://$LAB/proxy   # download from the folder, not the internet
export GONOSUMDB=example.com       # these modules are not in the public checksum database
export GOMODCACHE=$LAB/modcache    # a separate cache you can delete at any time
export GOFLAGS=-modcacherw         # make that cache deletable with plain rm -rf
mkdir -p $LAB/work && cd $LAB/work
```

Check it works:

```bash
$ go list -m -versions example.com/greet
example.com/greet v1.0.0 v1.1.0 v1.2.1
```

v1.2.0 is missing from the list. That is not a bug: it is retracted, as you will see in [section 3](#35-retract-withdrawing-your-own-versions). To reset the lab at any time: `rm -rf $LAB/modcache $LAB/work/*`.

> The output on this page shows the lab at `/home/you/golab`. Your paths will differ.

---

## 1. Semver and v2 paths

### 1.1 What a module version looks like

Every released version of a Go module is a **git tag** (or the equivalent in another version control system) in [semantic versioning](https://semver.org) form, always with a leading `v`:

```text
v1.4.2
│ │ └─ PATCH: bug fixes only, nothing new in the API
│ └─── MINOR: new features, fully backwards compatible
└───── MAJOR: incompatible (breaking) changes
```

| You changed... | Bump | Example |
| --- | --- | --- |
| Fixed a bug, no API change | PATCH | v1.4.2 → v1.4.3 |
| Added a function, a field, a method, a package | MINOR (reset patch) | v1.4.2 → v1.5.0 |
| Removed or renamed anything exported, changed a signature, changed behaviour callers rely on | MAJOR (reset both) | v1.4.2 → v2.0.0 |

What counts as **breaking** in Go is stricter than many people expect:

| Change | Breaking? | Why |
| --- | --- | --- |
| Remove or rename an exported identifier | yes | callers stop compiling |
| Add a parameter to a function | yes | every call site breaks |
| Add a method to an **interface** | yes | other people's types no longer implement it |
| Add a field to a struct | usually no | but breaks callers that use **unkeyed** literals like `Point{1, 2}` |
| Add a new function, type or package | no | |
| Change a function's documented behaviour | yes, even if it compiles | callers relied on the old behaviour |
| Raise the `go` line in `go.mod` | not by semver rules, but it forces users onto a newer Go | treat it as a minor change and mention it in release notes |

### 1.2 Pre-releases and build metadata

Two optional suffixes exist:

- **Pre-release**: `v1.2.0-rc.1`, `v1.2.0-beta.2`, `v2.0.0-alpha`. It sorts **before** `v1.2.0`. `go get pkg@latest` never picks a pre-release if a normal release exists.
- **Build metadata**: `v1.2.0+build.5`. Ignored when comparing. The go command does not accept tags with metadata except the special `+incompatible` (see [1.10](#110-incompatible-and-gopkgin)).

Ordering is numeric per part, and pre-release parts made of digits compare as numbers. The package [`golang.org/x/mod/semver`](https://pkg.go.dev/golang.org/x/mod/semver) implements exactly the rules the go command uses:

```go
package main

import (
	"fmt"

	"golang.org/x/mod/semver"
)

func main() {
	vs := []string{
		"v1.10.0", "v1.2.0", "v1.2.0-rc.1", "v1.2.0-beta.2",
		"v1.2.0-beta.10", "v2.0.0", "v1.2.0+build.5", "v0.9.0",
	}
	semver.Sort(vs)
	fmt.Println(vs)

	fmt.Println(semver.Compare("v1.2.0", "v1.10.0"))             // -1: numeric, not alphabetic
	fmt.Println(semver.Compare("v1.2.0+a", "v1.2.0+b"))          // 0: build metadata is ignored
	fmt.Println(semver.Compare("v1.2.0-rc.1", "v1.2.0"))         // -1: pre-release < release
	fmt.Println(semver.IsValid("1.2.3"), semver.IsValid("v1.2")) // Go needs the "v"
	fmt.Println(semver.Canonical("v1.2"), semver.Major("v2.3.4"), semver.MajorMinor("v2.3.4"))
	fmt.Println(semver.Prerelease("v1.2.0-rc.1"), semver.Build("v1.2.0+build.5"))
}
```

Output:

```text
[v0.9.0 v1.2.0-beta.2 v1.2.0-beta.10 v1.2.0-rc.1 v1.2.0 v1.2.0+build.5 v1.10.0 v2.0.0]
-1
0
-1
false true
v1.2.0 v2 v2.3
-rc.1 +build.5
```

Note that `beta.2 < beta.10` (numbers), but `beta < rc` (letters, compared alphabetically). The `semver` package accepts the short form `v1.2`, but **git tags for releases must be complete** (`v1.2.0`), or the go command will not treat them as versions.

A real module shows all of this. `rsc.io/quote` has a pre-release on top of its releases:

```bash
$ go list -m -versions rsc.io/quote
rsc.io/quote v0.9.9-pre1 v1.0.0 v1.1.0 v1.2.0 v1.2.1 v1.3.0 v1.4.0 v1.5.0 v1.5.1 v1.5.2 v1.5.3-pre1
$ go list -m rsc.io/quote@latest
rsc.io/quote v1.5.2
$ go list -m rsc.io/quote@v1.5.3-pre1
rsc.io/quote v1.5.3-pre1
```

`@latest` skipped `v1.5.3-pre1`. You only get a pre-release by asking for it by name.

### 1.3 v0 and v1: the promise

| Major version | Promise to users |
| --- | --- |
| **v0.x.y** | None. Anything may change in any release. Use it while the API is still being designed. |
| **v1.x.y** | Stability. Within v1, every new version must work for every caller of an older v1. |
| **v2+** | A new, separate API. Allowed to break v1, but it gets a **new import path** (next sections). |

Going from v0 to v1 does **not** change the import path. It is a promise, not a mechanical change.

### 1.4 Pseudo-versions: versions for commits without a tag

When you depend on a commit that has no tag (`go get example.com/a@main` or `@4f2a1c9`), the go command invents a **pseudo-version**. It sorts correctly between real versions and encodes the commit time and hash:

```text
v0.0.0-20170915032832-14c0d48ead0c
│      │              └─ first 12 characters of the commit hash
│      └─ commit time, UTC, yyyymmddhhmmss
└─ base version
```

| Form | When it is used | Sorts... |
| --- | --- | --- |
| `vX.0.0-yyyymmddhhmmss-abcdef123456` | no tag with this major version before the commit | below every release of vX |
| `vX.Y.(Z+1)-0.yyyymmddhhmmss-abcdef123456` | the newest tag before the commit is the release `vX.Y.Z` | above vX.Y.Z, below vX.Y.(Z+1) |
| `vX.Y.Z-pre.0.yyyymmddhhmmss-abcdef123456` | the newest tag before the commit is the pre-release `vX.Y.Z-pre` | above vX.Y.Z-pre |

Try it on a real commit of `golang.org/x/text` from 2017. The go command found the tag `v0.1.0` before that commit, so it picked the second form:

```bash
$ go list -m golang.org/x/text@14c0d48ead0c
golang.org/x/text v0.1.1-0.20170915032832-14c0d48ead0c
```

Rules for pseudo-versions:

- **Never type them by hand.** Ask for the commit (`@14c0d48ead0c`, `@main`) and let the go command compute it.
- A branch name like `@main` is resolved **once**, to the commit it points at **now**. `go.mod` records the pseudo-version, not "main".
- Pseudo-versions are a smell in a released library: your users get an unreleased commit of your dependency. Ask the dependency for a tag.

### 1.5 Version queries: what you can put after `@`

`go get` and `go list -m` accept a **query** after `@`. In the lab:

| Query | Means |
| --- | --- |
| `@v1.2.1` | exactly this version |
| `@v1.1` or `@v1` | the newest release with that prefix (`v1.1.x`, `v1.x.y`) |
| `@latest` | newest release; if there are no releases, newest pre-release; if none, newest commit. Skips retracted versions |
| `@upgrade` | like `@latest`, but never downgrades (if you already use a newer pre-release, keep it) |
| `@patch` | newest patch of the minor version you already use |
| `@<v1.2.0`, `@>=v1.1.0` | newest (for `<`) or oldest (for `>`) version matching the comparison |
| `@4f2a1c9`, `@main`, `@my-branch` | a commit, resolved to a pseudo-version or a tag on that commit |
| `@none` | remove the dependency (and everything that needs it) |

```bash
$ cd $LAB/work && mkdir hello && cd hello
$ go mod init example.com/hello
go: creating new go.mod: module example.com/hello
```

`main.go`:

```go
package main

import (
	"fmt"

	"example.com/greet"
)

func main() {
	fmt.Println(greet.Hello("Gopher"))
}
```

```bash
$ go get example.com/greet@v1.0.0
go: downloading example.com/greet v1.0.0
go: added example.com/greet v1.0.0
$ go run .
Hello, Gopher
$ go get example.com/greet@latest
go: downloading example.com/greet v1.2.1
go: upgraded example.com/greet v1.0.0 => v1.2.1
$ go run .
Hello, Gopher!
$ go list -m 'example.com/greet@<v1.2.0'
example.com/greet v1.1.0
$ go get example.com/greet@v1.1
go: downloading example.com/greet v1.1.0
go: downgraded example.com/greet v1.2.1 => v1.1.0
$ go get example.com/greet@patch
$ go get example.com/greet@upgrade
go: upgraded example.com/greet v1.1.0 => v1.2.1
```

`@patch` did nothing because there is no `v1.1.x` newer than v1.1.0. Quote queries that contain `<` or `>`, or the shell treats them as redirections.

> `go get` writes `// indirect` next to a requirement until a package in your module actually imports it **and** you run `go mod tidy`. Run `go mod tidy` after `go get` and the comment goes away.

### 1.6 The import compatibility rule

This is the single most important idea in Go versioning:

> **If an old package and a new package have the same import path, the new package must be backwards compatible with the old package.**

It follows that a breaking change **needs a new import path**. Go does this with a **major version suffix**: from v2 on, the module path ends in `/vN`.

| Version | Module path in `go.mod` | Import path |
| --- | --- | --- |
| v0.x.y, v1.x.y | `example.com/greet` | `example.com/greet` |
| v2.x.y | `example.com/greet/v2` | `example.com/greet/v2` |
| v3.x.y | `example.com/greet/v3` | `example.com/greet/v3/sub/pkg` |

Because v1 and v2 have different paths, they are **different modules** to the go command. One program can use both at the same time, which is what lets a big ecosystem migrate one package at a time.

### 1.7 Using v1 and v2 side by side

In the lab, `example.com/greet/v2` changed the signature of `Hello`. The package **name** is still `greet` (the `/v2` is only in the path), so give one of them a different local name:

```go
package main

import (
	"fmt"

	"example.com/greet"            // v1: package name greet
	greetv2 "example.com/greet/v2" // v2: same package name, so rename it
)

func main() {
	fmt.Println(greet.Hello("Ana"))

	msg, err := greetv2.Hello("Ana", "es")
	fmt.Println(msg, err)

	_, err = greetv2.Hello("Ana", "fr")
	fmt.Println(err)
}
```

```bash
$ go mod tidy
go: finding module for package example.com/greet/v2
go: finding module for package example.com/greet
go: downloading example.com/greet/v2 v2.0.0
go: found example.com/greet in example.com/greet v1.2.1
go: found example.com/greet/v2 in example.com/greet/v2 v2.0.0
$ cat go.mod
module example.com/both

go 1.27.5

require (
	example.com/greet v1.2.1
	example.com/greet/v2 v2.0.0
)
$ go run .
Hello, Ana!
¡Hola, Ana! <nil>
unknown language "fr"
```

And the classic mistake, asking for v2 under the v1 path:

```bash
$ go get example.com/greet@v2.0.0
go: example.com/greet@v2.0.0: reading file:///home/you/golab/proxy/example.com/greet/@v/v2.0.0.info: no such file or directory
```

The lab proxy simply has no such file. The real proxy explains the problem. Here is the same mistake with `rsc.io/quote`, whose v3 lives at `rsc.io/quote/v3`:

```bash
$ GOPROXY=https://proxy.golang.org go get rsc.io/quote@v3.0.0
go: rsc.io/quote@v3.0.0: reading https://proxy.golang.org/rsc.io/quote/@v/v3.0.0.info: 404 Not Found
	server response: not found: rsc.io/quote@v3.0.0: invalid version: module contains a go.mod file, so module path must match major version ("rsc.io/quote/v3")
```

The fix is always the same: `go get example.com/greet/v2@v2.0.0` and change your imports.

`go list -m -versions` also treats them as separate modules:

```bash
$ go list -m -versions example.com/greet/v2
example.com/greet/v2 v2.0.0
$ go list -m -versions rsc.io/quote/v3
rsc.io/quote/v3 v3.0.0 v3.1.0
```

### 1.8 Releasing v2 of your own module

There are two layouts. Both work with every Go tool.

**Major branch** (recommended, used by most projects): the repository root becomes v2.

```bash
git switch -c v1             # keep a branch for v1 bug fixes (optional)
git switch main
go mod edit -module example.com/greet/v2
# change every import of your own packages inside the module:
#   "example.com/greet/internal/x"  ->  "example.com/greet/v2/internal/x"
grep -rl '"example.com/greet' --include='*.go' . | xargs perl -pi -e 's#"example.com/greet#"example.com/greet/v2#'
go build ./... && go test ./...
git commit -am "v2: new Hello signature"
git tag v2.0.0
git push origin main v2.0.0
```

**Major subdirectory**: v2 lives in a `v2/` folder next to v1, with its own `go.mod` (`module example.com/greet/v2`). Tags stay `v2.x.y`. This keeps both versions on one branch, at the cost of duplicated code. It is also the only layout that works for old GOPATH-mode users, which hardly matters any more.

```text
greet/
├── go.mod        module example.com/greet
├── greet.go
└── v2/
    ├── go.mod    module example.com/greet/v2
    └── greet.go
```

Checklist for a new major version:

1. Change the `module` line and **every** internal import (forgetting one means v2 imports v1 of itself).
2. Update the README and examples to the new import path.
3. Tag `v2.0.0`. Tag the commit where `go.mod` already says `/v2`, never before.
4. Keep fixing serious bugs in v1 for a while, so users can migrate at their pace.

### 1.9 Upgrading your code to someone's v2

There is no `go get -u` for major versions, on purpose: it is a code change, not a version bump.

```bash
go get example.com/greet/v2@latest
# change imports from example.com/greet to example.com/greet/v2 and fix the code
go mod tidy    # drops example.com/greet (v1) once nothing imports it
```

### 1.10 `+incompatible` and `gopkg.in`

Two exceptions you will meet in old code:

- **`+incompatible`**: a repository that tagged `v2.0.0` or higher **before** it had a `go.mod` file. The go command accepts it under the v1 path and marks it:

  ```bash
  $ go list -m -versions github.com/go-yaml/yaml
  github.com/go-yaml/yaml v2.0.0+incompatible v2.1.0+incompatible
  $ go list -m github.com/docker/docker@v20.10.0+incompatible
  github.com/docker/docker v20.10.0+incompatible
  ```

  Such a module gives you no compatibility promise across those "major" versions. Once a repository adds a `go.mod`, `+incompatible` versions are no longer offered for it.

- **`gopkg.in/yaml.v3`**: paths on `gopkg.in` end in `.vN` instead of `/vN`. Same idea, older spelling. `gopkg.in/yaml.v3` is still widely used.

### 1.11 Edge cases

- **Upper-case letters in module paths** are stored in the module cache with `!` before the lower-case letter, because some file systems ignore case: `github.com/BurntSushi/toml` is cached in `.../github.com/!burnt!sushi/toml@v1.4.0`. You never type this, but you will see it in paths.
- **A published version can never change.** The checksum database records the hash of every public version forever. If you delete and re-push a tag with different code, every user gets a `SECURITY ERROR` checksum mismatch. Fix mistakes with a new version and a [retraction](#35-retract-withdrawing-your-own-versions).
- **v0 → v1 keeps the path**, v1 → v2 changes it. There is never a `/v1` suffix and never a `/v0` suffix.
- **Major version suffix on a sub-package**: the suffix goes right after the module path: `example.com/greet/v2/format`, not `example.com/greet/format/v2`.
- **A pre-release of v2** still needs the `/v2` path: `example.com/greet/v2@v2.0.0-rc.1`.
- **Two major versions in one build means two copies of package state**: a global `var` in v1 and the same `var` in v2 are separate variables. Do not expect them to share registries, caches or flags.

### 1.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Tagging `v2.0.0` without changing the module path | Change `module` to `.../v2` and all internal imports, then tag |
| `go get example.com/x@v2.1.0` | `go get example.com/x/v2@v2.1.0` |
| Tag `1.2.0` or `v1.2` | Always the full form with `v`: `v1.2.0` |
| Re-tagging a published version | Publish a new patch version; retract the bad one |
| Adding a method to an exported interface in a minor release | It is a breaking change; add a new interface instead, or wait for v2 |
| Typing pseudo-versions by hand | Use `go get example.com/x@<commit>` |

### 1.13 Practice

1. In the lab, run `go list -m -retracted -versions example.com/greet` and explain the difference from the list without `-retracted`.
2. Put these in order without running code, then check with the `semver` program: `v1.0.0-rc.1`, `v1.0.0-alpha.beta`, `v1.0.0`, `v1.0.0-alpha`, `v1.0.0-rc.11`, `v1.0.0-rc.2`, `v0.99.0`.
3. For each change, choose PATCH, MINOR or MAJOR: add a field to an exported struct; add a method to an exported interface; make a function return a wrapped error instead of a sentinel; add a new package.
4. Write a program that uses both `rsc.io/quote` (v1) and `rsc.io/quote/v3` and prints `Hello()` from v1 and `HelloV3()` from v3.
5. Which pseudo-version form would a commit get if the newest tag before it is `v1.4.0-rc.1`?

---

## 2. Minimal version selection

### 2.1 The problem every package manager must solve

Your program needs `a` and `b`. Both need `c`, but they ask for different versions:

```text
              ┌──────────────┐
              │ example.com/ │
              │     mvs      │  (your module)
              └──┬────────┬──┘
          needs  │        │  needs
         a v1.2.0│        │b v1.2.0
                 ▼        ▼
          ┌────────┐    ┌────────┐
          │a v1.2.0│    │b v1.2.0│
          └───┬────┘    └───┬────┘
   needs c >= │             │ needs c >=
      v1.3.0  ▼             ▼ v1.4.0
             c v1.3.0     c v1.4.0        c v1.5.0 (also published)
```

Only **one** version of `c` (per major version) can be in the build. Which one?

- npm, pip, Cargo and others pick the **newest** version allowed by version ranges, then save the result in a **lock file** so tomorrow's build does not silently change.
- Go uses **Minimal Version Selection (MVS)**, which needs no ranges, no solver and no lock file.

### 2.2 The MVS rule

A `require` line means "**at least** this version". To build, Go:

1. Starts from your module's requirements.
2. Walks the graph, collecting every `require` of every module version it reaches.
3. For each module path, selects the **highest of the minimums** it saw.

That is all. For `c`, the minimums are v1.3.0 (from a) and v1.4.0 (from b), so Go picks **v1.4.0**, even though v1.5.0 exists. Nobody asked for v1.5.0, so it is not used.

Properties that fall out of this rule:

| Property | Why it matters |
| --- | --- |
| **Reproducible without a lock file** | The result depends only on `go.mod` files, which never change for a published version. A new release of `c` tomorrow changes nothing. |
| **High fidelity** | You build with the versions your dependencies were actually tested with, not newer ones they have never seen. |
| **Predictable upgrades** | Versions only change when **you** run `go get` or edit `go.mod`. |
| **Fast** | A simple graph walk, no SAT solving, no backtracking, no "unsatisfiable" errors. |
| **No upper bounds** | You cannot say "c below v2.0.0", and you never need to: a breaking `c` is `c/v2`, a different module. |

The price: security fixes in `c v1.5.0` do **not** reach you until someone asks for them. Upgrading is an explicit act (`go get -u`, Dependabot, Renovate, `govulncheck`).

### 2.3 Watch MVS work

In the lab, `a v1.2.0` needs `c v1.3.0`, `b v1.2.0` needs `c v1.4.0`, and `b v1.3.0` needs `c v1.5.0`.

```bash
$ cd $LAB/work && mkdir mvs && cd mvs && go mod init example.com/mvs
```

`main.go`:

```go
package main

import (
	"fmt"

	"example.com/a"
	"example.com/b"
)

func main() {
	fmt.Println(a.Hello())
	fmt.Println(b.Hello())
}
```

```bash
$ go get example.com/a@v1.2.0 example.com/b@v1.2.0
go: added example.com/a v1.2.0
go: added example.com/b v1.2.0
go: added example.com/c v1.4.0
$ go mod tidy
$ cat go.mod
module example.com/mvs

go 1.27.5

require (
	example.com/a v1.2.0
	example.com/b v1.2.0
)

require example.com/c v1.4.0 // indirect
$ go run .
a v1.2.0 uses c v1.4.0
b v1.2.0 uses c v1.4.0
```

Both `a` and `b` share **one** copy of `c`, v1.4.0: the maximum of the minimums. `c` appears in your `go.mod` as `// indirect` because none of **your** packages import it (more on that in [2.9](#29-why-your-gomod-lists-indirect-dependencies)).

### 2.4 Inspecting the graph

```bash
$ go mod graph
example.com/mvs example.com/a@v1.2.0
example.com/mvs example.com/b@v1.2.0
example.com/mvs example.com/c@v1.4.0
example.com/mvs go@1.27.5
example.com/a@v1.2.0 example.com/c@v1.3.0
example.com/a@v1.2.0 go@1.22
example.com/b@v1.2.0 example.com/c@v1.4.0
example.com/b@v1.2.0 go@1.22
example.com/c@v1.4.0 go@1.22
go@1.27.5 toolchain@go1.27.5
```

Each line is "**this module version** requires **that module version**". It shows the **requirements**, including `c@v1.3.0`, which is not selected. The **selected** versions, the build list, come from `go list -m all`:

```bash
$ go list -m all
example.com/mvs
example.com/a v1.2.0
example.com/b v1.2.0
example.com/c v1.4.0
$ go mod why -m example.com/c
# example.com/c
example.com/mvs
example.com/a
example.com/c
```

`go mod why -m` shows the shortest **import** chain from your packages to the module. Useful questions and the commands that answer them:

| Question | Command |
| --- | --- |
| Which version of X is used? | `go list -m example.com/x` |
| Who requires X, and at which version? | `go mod graph \| grep ' example.com/x@'` |
| Why is X in my build at all? | `go mod why -m example.com/x` |
| Which updates exist? | `go list -m -u all` |
| Everything, machine readable | `go list -m -json all` |
| Which Go file versions / packages? | `go list -deps -f '{{.ImportPath}} {{.Module}}' ./...` |

### 2.5 Upgrading moves other modules up too

```bash
$ go get example.com/b@v1.3.0
go: upgraded example.com/b v1.2.0 => v1.3.0
go: upgraded example.com/c v1.4.0 => v1.5.0
$ go run .
a v1.2.0 uses c v1.5.0
b v1.3.0 uses c v1.5.0
```

`b v1.3.0` needs `c >= v1.5.0`, so `c` was raised. `a` now runs with a newer `c` than it asked for, which is fine because `c` is v1 and promises compatibility.

The `-u` flag upgrades in bulk:

| Command | Upgrades |
| --- | --- |
| `go get example.com/b` | b to `@upgrade` (latest), plus whatever b now needs |
| `go get -u example.com/b` | b **and all of b's dependencies** to their latest |
| `go get -u ./...` | every dependency of every package in your module to its latest minor/patch |
| `go get -u=patch ./...` | the same, but patch releases only |
| `go get -t -u ./...` | also the dependencies of your tests |

```bash
$ go get -u=patch ./...
$ go get -u ./...
go: upgraded example.com/b v1.2.0 => v1.3.0
go: upgraded example.com/c v1.4.0 => v1.5.0
```

(Starting from a=v1.2.0, b=v1.2.0: there are no patch releases in the lab, so `-u=patch` changed nothing.)

### 2.6 Downgrading can remove other modules

Ask for a **lower** `c` than `b` needs:

```bash
$ go get example.com/c@v1.3.0
go: removed example.com/b v1.2.0
go: downgraded example.com/c v1.4.0 => v1.3.0
$ cat go.mod
module example.com/mvs

go 1.27.5

require example.com/a v1.2.0

require example.com/c v1.3.0 // indirect
```

Every version of `b` needs `c >= v1.4.0`, so the only way to honour "`c` at v1.3.0" was to **remove `b`** altogether. `go get` downgrades other modules as far as needed (here, all the way to "none"). Your code still imports `b`, so the next build tells you:

```bash
$ go build
main.go:7:2: no required module provides package example.com/b; to add it:
	go get example.com/b
```

`@none` is the extreme case: remove a module and everything that depends on it.

```bash
$ go get example.com/c@none
go: removed example.com/a v1.2.0
go: removed example.com/b v1.3.0
go: removed example.com/c v1.5.0
```

### 2.7 The `go` line is a requirement too (Go 1.21+)

Since Go 1.21 the `go` line in `go.mod` is a **minimum Go version**, and it takes part in MVS like any other requirement: `go@1.22` showed up in the `go mod graph` output above. If a dependency says `go 1.99`, your module needs Go 1.99:

```bash
$ GOTOOLCHAIN=local go get example.com/future@v1.0.0
go: downloading example.com/future v1.0.0
go: example.com/future@v1.0.0 requires go >= 1.99 (running go 1.27.5; GOTOOLCHAIN=local)
```

With the default `GOTOOLCHAIN=auto`, the go command tries to **download a newer toolchain** and re-run itself with it:

```bash
$ go get example.com/future@v1.0.0
go: example.com/future@v1.0.0 requires go >= 1.99 (running go 1.27.5)
go: switching to go >= 1.99: module golang.org/toolchain: reading file:///home/you/golab/proxy/golang.org/toolchain/@v/list: no such file or directory
```

(It failed only because there is no Go 1.99 and the lab proxy does not serve toolchains. With a real proxy and a real version, it downloads that toolchain and continues.)

The same applies to your own module:

```bash
$ cat go.mod
module example.com/tc

go 1.28
$ GOTOOLCHAIN=local go build
go: go.mod requires go >= 1.28 (running go 1.27.5; GOTOOLCHAIN=local)
```

Changing the `go` and `toolchain` lines:

```bash
$ go get go@1.27.0
go: upgraded go 1.26.0 => 1.27.0
$ go get toolchain@go1.27.5
go: added toolchain go1.27.5
$ cat go.mod
module example.com/tc

go 1.27.0

toolchain go1.27.5
$ go get toolchain@none
go: removed toolchain go1.27.5
$ go mod edit -go=1.25          # edits the line without checking anything
```

### 2.8 `go`, `toolchain` and `GOTOOLCHAIN` explained

| Setting | Meaning |
| --- | --- |
| `go 1.25.0` in go.mod | This module **needs** at least Go 1.25.0. It also sets the language version: files in the module cannot use language features newer than 1.25. |
| `toolchain go1.27.5` in go.mod | When working **inside this module**, prefer at least this toolchain. Ignored when the module is a dependency. Must not be lower than the `go` line. |
| `GOTOOLCHAIN=auto` (default) | Use the local Go, but switch to a newer one if `go.mod`/`go.work` needs it. |
| `GOTOOLCHAIN=local` | Never switch. Fail if the local Go is too old. Good for CI that pins its own Go. |
| `GOTOOLCHAIN=go1.27.5` | Always use exactly this version (downloading it if needed). |
| `GOTOOLCHAIN=go1.27.5+auto` | Use at least go1.27.5, switching higher if needed. |
| `GOTOOLCHAIN=path` | Like `local`, but may use a newer `go` found in `PATH`. |

Things worth knowing:

- Toolchains are downloaded as the module `golang.org/toolchain` from your `GOPROXY`, and verified with the checksum database.
- Before Go 1.21, the `go` line was only advisory. Old toolchains try to build newer modules and fail with confusing compile errors instead of a clear message.
- **Libraries should keep the `go` line as low as they honestly can.** Raising it forces every user to upgrade Go. Use the lowest version whose features you need, for example `go 1.23.0` if you use iterators.
- `go mod init` writes the current toolchain's version (with Go 1.27.5: `go 1.27.5`). Go **1.26.0** briefly wrote one minor version lower (`go 1.25.0`) to encourage compatible modules. Either way, lower it with `go get go@1.24` if you are writing a library.
- Since **Go 1.25**, `go get go@...` no longer adds a `toolchain` line by itself.

### 2.9 Why your `go.mod` lists indirect dependencies

Since **Go 1.17** (when the `go` line is 1.17 or higher), `go.mod` lists **every module that provides a package your build uses**, including indirect ones, marked `// indirect`. This enables **module graph pruning**: when Go loads your build, it reads the `go.mod` of your direct dependencies, but it does not need to dig through the whole history of every transitive dependency. Builds get faster and the result depends on less.

`go mod tidy` maintains this automatically, in two blocks: direct dependencies, then indirect ones. It also **fixes inconsistent files**. Suppose someone hand-edited `c` down to v1.3.0 while `b v1.2.0` still needs v1.4.0:

```bash
$ cat go.mod | tail -1
require example.com/c v1.3.0 // indirect
$ go mod tidy
$ cat go.mod | tail -1
require example.com/c v1.4.0 // indirect
```

**Go 1.27**: for modules whose `go` line is 1.27 or higher, `go mod tidy` also merges duplicate `require` blocks, so `go.mod` ends up with at most two: one direct, one indirect.

### 2.10 `go.sum`: checksums, not a lock file

`go.sum` holds a cryptographic hash for each module version the build has needed:

```bash
$ cat go.sum
example.com/greet v1.2.1 h1:+i3pQLVnxkgmrwoG9c7ayxiDsu6XHlQ1K4B9wgnT1wA=
example.com/greet v1.2.1/go.mod h1:vuCBmh/cDnt5vMC1/gE9YeHpavxOZcq2SH71oxa2i20=
```

| Line | Hash of |
| --- | --- |
| `example.com/greet v1.2.1 h1:...` | the whole module zip (all files) |
| `example.com/greet v1.2.1/go.mod h1:...` | only its `go.mod` (needed to walk the graph even when the code is not downloaded) |

- It is **not** a lock file. Versions come from `go.mod`. `go.sum` only guarantees that the **content** of each version is the content everyone else got. It may contain extra lines for versions no longer used; that is harmless, and `go mod tidy` removes them.
- The **checksum database** (`sum.golang.org`) is a public, append-only log of hashes for every public module version. The first time anyone in the world downloads a version, its hash is recorded. Your go command checks new `go.sum` lines against it, so a compromised proxy or a force-pushed tag is detected.
- **Commit both `go.mod` and `go.sum`.** Without `go.sum`:

  ```bash
  $ go build
  main.go:6:2: missing go.sum entry for module providing package example.com/greet (imported by example.com/hello); to add:
  	go get example.com/hello
  ```

`go mod verify` checks that the copies in your module cache still match `go.sum`:

```bash
$ go mod verify
all modules verified
$ echo "// sneaky" >> $LAB/modcache/example.com/greet@v1.2.1/greet.go
$ go mod verify
example.com/greet v1.2.1: dir has been modified (/home/you/golab/modcache/example.com/greet@v1.2.1)
$ go clean -modcache && go mod download && go mod verify
all modules verified
```

### 2.11 Edge cases

- **MVS selects per module path**, so `c` and `c/v2` are both selected independently.
- **Only the main module's `replace` and `exclude` apply** (section 3). A dependency's replaces are ignored, so its authors cannot force versions on you.
- **`go mod tidy` and `go build` never upgrade to "latest"** on their own. Only `go get` (or editing `go.mod`) changes versions. The one exception is tidy raising a version to make the file consistent, as in [2.9](#29-why-your-gomod-lists-indirect-dependencies).
- **Test dependencies of your dependencies** are part of the graph (`go mod graph`) but, thanks to pruning, not downloaded unless needed.
- **Since Go 1.16, builds do not edit `go.mod`** (`-mod=readonly` is the default). If something is missing, `go build` fails and tells you which `go get` to run.

### 2.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting new patch releases of dependencies to be picked up automatically | Upgrade explicitly: `go get -u=patch ./...`, plus a bot (Dependabot/Renovate) and `govulncheck` |
| Deleting `go.sum` to "fix" a conflict | Merge both sides, then run `go mod tidy` |
| Reading `go mod graph` as the list of used versions | It shows requirements. Use `go list -m all` for what is selected |
| Downgrading with `go get` and not reading the output | Watch for `removed` lines: a downgrade can delete modules you need |
| Raising the `go` line of a library for no reason | Keep it as low as the features you use allow |
| `GOTOOLCHAIN=auto` surprising CI with a download | Set `GOTOOLCHAIN=local` in CI and install the right Go yourself |

### 2.13 Practice

1. In the lab, compute by hand which version of `c` is selected for: (a) `a@v1.2.0` only, (b) `b@v1.3.0` only, (c) `a@v1.2.0` + `b@v1.2.0` + an explicit `c@v1.3.0`. Check with `go list -m all`.
2. Starting from a, b v1.2.0, run `go get example.com/c@v1.5.0`. What changed and why did nothing get removed?
3. Explain in two sentences why Go needs no lock file.
4. Create a module with `go 1.30`. Run `go build` with `GOTOOLCHAIN=local` and with the default. Read both messages.
5. Find one module in a real project where `go mod why -m` prints `(main module does not need module ...)`. What does that mean?

---

## 3. Replace, exclude, retract

Three directives change what MVS sees. Two of them (`replace`, `exclude`) are for **users** of a module and only work in the main module. One (`retract`) is for **authors** and travels with the module to everyone.

| Directive | Who writes it | Applies to | Effect |
| --- | --- | --- | --- |
| `replace` | you, the user | only when your module is the main module | use different code for a module |
| `exclude` | you, the user | only when your module is the main module | pretend a version does not exist |
| `retract` | the module's author | everyone who uses the module | hide a bad version from `@latest` and warn users |

### 3.1 `replace`: use different code

The forms:

```text
replace example.com/greet => ../greet-fork                         // every version → local folder
replace example.com/greet v1.2.1 => ../greet-fork                  // only v1.2.1 → local folder
replace example.com/greet => github.com/me/greet v1.2.2            // every version → a fork
replace example.com/greet v1.2.1 => example.com/greet v1.0.0       // one version → another version
```

| Right-hand side | Must have | Notes |
| --- | --- | --- |
| A **folder path** (starts with `./`, `../` or `/`) | a `go.mod` file in that folder | no version on the right; no `go.sum` lines needed |
| A **module path + version** | the version must exist | the code is downloaded and checked against `go.sum` |

Fixing a bug in a dependency before the author releases the fix is the most common use. In the lab:

```bash
$ cd $LAB/work && mkdir rep && cd rep && go mod init example.com/rep
$ go get example.com/greet@v1.2.1 && go mod tidy
# make a local copy of greet and change it
$ mkdir ../greet-fork && cp $GOMODCACHE/example.com/greet@v1.2.1/* ../greet-fork/
$ chmod -R u+w ../greet-fork && perl -pi -e 's/"Hello, "/"Hi there, "/' ../greet-fork/greet.go
$ go mod edit -replace example.com/greet=../greet-fork
$ cat go.mod
module example.com/rep

go 1.27.5

require example.com/greet v1.2.1

replace example.com/greet => ../greet-fork
$ go run .
Hi there, Gopher!
```

(`main.go` is the same `greet.Hello("Gopher")` program as in [1.5](#15-version-queries-what-you-can-put-after-).)

Note what did **not** change: the `require` line still says v1.2.1, and the import path in your code is still `example.com/greet`. `replace` swaps the **code** behind a module path. `go list -m` shows both:

```bash
$ go list -m example.com/greet
example.com/greet v1.2.1 => ../greet-fork
$ go list -m -json example.com/greet
{
	"Path": "example.com/greet",
	"Version": "v1.2.1",
	"Replace": {
		"Path": "../greet-fork",
		"Dir": "/home/you/golab/work/greet-fork",
		"GoMod": "/home/you/golab/work/greet-fork/go.mod",
		"GoVersion": "1.22"
	},
	"Dir": "/home/you/golab/work/greet-fork",
	"GoMod": "/home/you/golab/work/greet-fork/go.mod",
	"GoVersion": "1.22"
}
```

Removing the replacement and two failure cases:

```bash
$ go mod edit -dropreplace example.com/greet

$ go mod edit -replace example.com/greet=../nope
$ go build
main.go:6:2: example.com/greet@v1.2.1: replacement directory ../nope does not exist
$ go mod edit -dropreplace example.com/greet

$ go mod edit -replace example.com/greet@v1.2.1=example.com/greet@v1.0.0
$ go run .
main.go:6:2: missing go.sum entry for module providing package example.com/greet (imported by example.com/rep); to add:
	go get example.com/rep
$ go mod tidy        # adds the go.sum lines for v1.0.0
$ go run .
Hello, Gopher
```

A module-path replacement downloads code, so it needs `go.sum` lines. A folder replacement does not.

`replace` performs **no compatibility check**. Replacing `greet` with `greet/v2` is accepted, and you find out at compile time:

```bash
$ go mod edit -replace example.com/greet=example.com/greet/v2@v2.0.0
$ go mod tidy && go build
# example.com/rep
./main.go:10:26: not enough arguments in call to greet.Hello
	have (string)
	want (string, string)
```

### 3.2 The rules of `replace`

- **Only the main module's replaces count.** If a library you depend on has a `replace` in its `go.mod`, it is ignored when you build. This is why a library must never rely on `replace` to work: its users will not get the replacement. If you publish a module with a folder `replace`, users simply get the version in `require`.
- **The replacement keeps the original module path.** The fork's own `module` line is not used for imports; your code keeps importing `example.com/greet`.
- **A replaced module still needs a `require` line.** `replace` changes where code comes from; `require` still decides that the module is in the build. (`go mod tidy` adds a placeholder `v0.0.0-00010101000000-000000000000` requirement when you replace a module that has no published version.)
- **Version-specific beats version-less.** `replace m v1.2.1 => ...` applies only when MVS selects exactly v1.2.1. `replace m => ...` applies to whatever is selected.
- **Workspaces have their own `replace`**, which wins over every module's replaces (section 4).
- **Do not commit local folder replaces** to a shared branch. They point at paths that exist only on your disk, and CI fails with `replacement directory ... does not exist`. For a fork that others must use, push it and replace with a **module path + version**, or better, get the fix released upstream.

### 3.3 `exclude`: pretend a version does not exist

```text
exclude example.com/greet v1.2.1
exclude (
	example.com/c v1.4.0
	example.com/c v1.4.1
)
```

```bash
$ go get example.com/greet@v1.0.0
go: downgraded example.com/greet v1.2.1 => v1.0.0
$ go mod edit -exclude example.com/greet@v1.2.1
$ go get example.com/greet@latest
go: upgraded example.com/greet v1.0.0 => v1.1.0
$ go get example.com/greet@v1.2.1
go: example.com/greet@v1.2.1: excluded by go.mod
```

`@latest` became v1.1.0 because v1.2.1 is excluded and v1.2.0 is retracted.

**The surprising part.** What if a dependency **requires** an excluded version? Since Go 1.16, that requirement is simply **dropped**, not replaced by the next higher version. In the lab, `b v1.2.0` requires `c v1.4.0`:

```bash
$ cat go.mod
module example.com/mvs

go 1.27.5

require (
	example.com/a v1.2.0
	example.com/b v1.2.0
)

exclude example.com/c v1.4.0
$ go mod tidy
$ cat go.mod
module example.com/mvs

go 1.27.5

require (
	example.com/a v1.2.0
	example.com/b v1.2.0
)

require example.com/c v1.3.0 // indirect

exclude example.com/c v1.4.0
$ go run .
a v1.2.0 uses c v1.3.0
b v1.2.0 uses c v1.3.0
```

`b` now runs with `c v1.3.0`, **older** than it asked for. If `b` used something new in v1.4.0, the build would fail. When you exclude a version, also `go get` the version you want (`go get example.com/c@v1.5.0`) so the result is explicit.

Use `exclude` rarely: to block a version known to be broken or vulnerable that a dependency keeps pulling in. Like `replace`, it is ignored in dependencies' `go.mod` files.

### 3.4 Deprecating a whole module

An author marks a module deprecated with a comment **directly above** the `module` line, starting with `Deprecated:`. Only the comment in the **latest** version counts.

```text
// Deprecated: use log/slog from the standard library instead.
module example.com/oldlog

go 1.22
```

Users are told when they add or check it:

```bash
$ go get example.com/oldlog
go: downloading example.com/oldlog v1.1.0
go: module example.com/oldlog is deprecated: use log/slog from the standard library instead.
go: added example.com/oldlog v1.1.0
$ go list -m -u all
example.com/rep
example.com/greet v1.2.0 (retracted) [v1.2.1]
example.com/oldlog v1.1.0 (deprecated)
```

Deprecating a module is common when a module moves to a new path, for example after a fork becomes the official home. Deprecating a single **function** is different: put `// Deprecated: use X instead.` in its doc comment; editors and `staticcheck` warn about uses.

### 3.5 `retract`: withdrawing your own versions

You published v1.2.0 and it has a serious bug. You **cannot** delete it: proxies and the checksum database keep it forever, and deleting the tag only breaks people. Instead you publish a **new** version whose `go.mod` retracts the bad one:

```text
module example.com/greet

go 1.22

retract v1.2.0 // Hello ignores its argument.
```

The forms:

```text
retract v1.2.0                       // one version
retract [v1.0.0, v1.0.5]             // a closed range, both ends included
retract (
	v1.2.0 // Hello ignores its argument.
	[v1.3.0, v1.3.9] // Leaks connections; fixed in v1.3.10.
)
```

The comment is the **rationale**: users see it, so write it for them.

What retraction does and does not do:

| Retraction... | |
| --- | --- |
| hides the version from `go list -m -versions` and from `@latest`, `@upgrade`, `@patch` | yes |
| warns anyone who `go get`s it or has it in `go.mod` (`go list -m -u`) | yes |
| deletes the version | **no**, it is still downloadable |
| breaks builds that already use it | **no**, existing `go.mod` files keep working |
| needs a new release to carry it | **yes**: the go command reads retractions from the `go.mod` of the **latest** version |

In the lab, `v1.2.1` retracts `v1.2.0`:

```bash
$ go list -m -versions example.com/greet
example.com/greet v1.0.0 v1.1.0 v1.2.1
$ go list -m -retracted -versions example.com/greet
example.com/greet v1.0.0 v1.1.0 v1.2.0 v1.2.1
$ go get example.com/greet@v1.2.0
go: downloading example.com/greet v1.2.0
go: warning: example.com/greet@v1.2.0: retracted by module author: Hello ignores its argument.
go: to switch to the latest unretracted version, run:
	go get example.com/greet@latest
go: upgraded example.com/greet v1.0.0 => v1.2.0
$ go run .
Hello, nobody!
$ go list -m -u all
example.com/hello
example.com/greet v1.2.0 (retracted) [v1.2.1]
$ go build      # still builds: retraction never breaks you
```

`go list -m -u -json` puts the rationale in a `"Retracted"` field, which is handy for tools:

```json
	"Retracted": [
		"Hello ignores its argument."
	],
```

**Self-retraction.** If you tagged a version by accident (say `v1.0.0` on a half-finished branch), or tagged `v2.0.0` without the `/v2` path, you can publish one more version that retracts **itself and the mistake**: tag `v1.0.1` with `retract [v1.0.0, v1.0.1]`. The go command finds the retraction in the latest version and then hides both. `@latest` falls back to the newest version that is not retracted.

### 3.6 `ignore`: folders the go command should skip (Go 1.25+)

Front-end projects often keep `node_modules` inside the Go module. Some npm packages ship `.go` files, which then break `go build ./...`. Since Go 1.25:

```text
module example.com/ign

go 1.27.5

ignore ./node_modules
```

```bash
# before adding the ignore line
$ go list ./...
example.com/ign
example.com/ign/node_modules/pkg
example.com/ign/tools
# after
$ go list ./...
example.com/ign
example.com/ign/tools
```

- Ignored folders are skipped by the patterns `./...` and `all`, at any depth below the module root.
- `ignore ./x` (with `./`) matches only the folder at the module root; `ignore x` (without) matches a folder named `x` anywhere.
- Ignored folders are **still in the module zip** when you publish, and you can still build a package there by naming it: `go build ./node_modules/pkg` tries to compile it.
- Folders named `testdata`, and folders starting with `.` or `_`, were always ignored by `./...`; you do not need `ignore` for those.

### 3.7 `godebug` and `//go:debug`: keep old behaviour (Go 1.21+)

When Go changes a behaviour in a way that might break someone, it adds a **GODEBUG setting** to get the old behaviour back. The default depends on the `go` line of your **main module**: a module that says `go 1.20` gets 1.20 behaviour even when built with Go 1.27.

Example: since Go 1.21, `panic(nil)` turns into a `*runtime.PanicNilError`. The setting `panicnil=1` restores the old behaviour, where `recover()` returns plain `nil`.

```go
package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Printf("recovered: %v (%T)\n", r, r)
	}()
	panic(nil)
}
```

```bash
$ go run .
recovered: runtime error: panic called with nil argument (*runtime.PanicNilError)
```

Three ways to change it, from widest to narrowest:

```text
// 1. go.mod (Go 1.23+): applies to every program built in this module
godebug panicnil=1

// or a block, and "default" picks the defaults of an older Go:
godebug (
	default=go1.21
	panicnil=1
)
```

```go
// 2. At the top of a main package file (Go 1.21+), before "package main":
//go:debug panicnil=1
package main
```

```bash
# 3. At run time, for one run:
GODEBUG=panicnil=1 ./myprogram
```

With either of the first two:

```bash
$ go run .
recovered: <nil> (<nil>)
$ go list -f '{{.DefaultGODEBUG}}' .
panicnil=1
```

- `//go:debug` lines only take effect in package `main` (and in test files). In any other package the compiler silently ignores them and `go vet` reports `//go:debug directive only valid in package main or test`: a library must not change the behaviour of the whole program.
- **Go 1.27**: when a GODEBUG setting has been **removed** (for example `asynctimerchan`), the go command still accepts it in `go.mod` and `//go:debug` lines if it is set to the final default, and fails the build if it is set to the old value.
- The full list of settings is in the [GODEBUG history](https://go.dev/doc/godebug#history).

### 3.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Committing `replace ... => ../local-path` | Keep local replaces out of shared branches, or use a [workspace](#4-workspaces), which is not committed |
| Expecting your library's `replace` to apply to its users | It never does. Get the fix released, or require a fork's module path directly |
| Deleting a bad tag | Publish a new version that `retract`s it |
| Retracting in a commit without tagging a new version | The go command only reads retractions from the latest **published** version |
| Excluding a version and assuming the next one is chosen | The requirement is dropped; add an explicit `go get` for the version you want |
| Using `replace` for a module with a different API | It compiles only if the API matches; there is no check before the compiler |

### 3.9 Practice

1. Fork `example.com/greet` into a local folder, make `Hello` shout in upper case, and use it with `replace`. Then switch back with `-dropreplace`.
2. Add `exclude example.com/c v1.5.0` to a module that requires `b v1.3.0`. Predict the version of `c` after `go mod tidy` and check.
3. Write the `retract` block for: v1.4.0 (data race), every version from v1.5.0 to v1.5.3 (wrong default timeout), and the release you are about to tag, v1.5.4, because it only exists to retract the others.
4. Add `godebug default=go1.20` to a module and print `GODEBUG` defaults with `go list -f '{{.DefaultGODEBUG}}' .`.

---

## 4. Workspaces

### 4.1 The problem

You maintain an app and a library it uses. You add a function to the library and want to use it in the app **before** releasing the library. Options before Go 1.18:

- Release the library first (slow, and you release untested API).
- Add `replace example.com/greet => ../greet` to the app's `go.mod` (works, but it is easy to commit by accident and breaks CI).

A **workspace** (Go 1.18+) is a `go.work` file that tells the go command: "treat these local modules as if they were all the main module". It is your local setup, kept **out of** each module's `go.mod`.

### 4.2 Creating a workspace

The lab app below uses `greet.Bye`, a function that exists only in our local, unreleased copy of `greet`:

```text
ws/
├── app/            module example.com/app (requires example.com/greet v1.2.1)
│   ├── go.mod
│   └── main.go
└── greet/          module example.com/greet (local copy with a new Bye function)
    ├── go.mod
    └── greet.go
```

`app/main.go`:

```go
package main

import (
	"fmt"

	"example.com/greet"
)

func main() {
	fmt.Println(greet.Hello("Gopher"))
	fmt.Println(greet.Bye("Gopher")) // Bye exists only in our local copy of greet
}
```

Added to `greet/greet.go`:

```go
// Bye returns a farewell. (New, not released yet.)
func Bye(name string) string { return "Bye, " + name + "!" }
```

```bash
$ cd app && go run .
# example.com/app
./main.go:11:20: undefined: greet.Bye
$ cd ..
$ go work init ./app ./greet
$ cat go.work
go 1.27.5

use (
	./app
	./greet
)
$ go run ./app
Hello, Gopher!
Bye, Gopher!
$ cd app && go run .       # works from inside a module too
Hello, Gopher!
Bye, Gopher!
```

The go command looks for `go.work` in the current folder and every parent folder. `go env GOWORK` tells you which file is active (empty means none):

```bash
$ go env GOWORK
/home/you/golab/work/ws/go.work
```

### 4.3 How a workspace resolves versions

- Every module listed in `use` is a **main module**. Imports of `example.com/greet` resolve to the folder `./greet`, whatever version the app's `go.mod` requires.
- MVS runs over the **union** of all main modules' requirements.
- `replace` lines in `go.work` win over `replace` lines in the modules. If two modules replace the same module differently, the build fails until `go.work` settles it with its own `replace`.
- `go list -m` (no `all`) lists the main modules; the `work` pattern (Go 1.25+) lists all their packages:

```bash
$ go list -m
example.com/app
example.com/greet
$ go list work
example.com/app
example.com/greet
```

The union matters. In a second lab workspace, `app` requires `a v1.2.0` (which needs `c v1.3.0`) and the local `greet` requires `c v1.5.0`:

```bash
$ go list -m all
example.com/app
example.com/greet
example.com/a v1.2.0
example.com/c v1.5.0
$ go run ./app
Hello, Gopher!
a v1.2.0 uses c v1.5.0
$ cd app && GOWORK=off go run .
Hello, Gopher!
a v1.2.0 uses c v1.3.0
```

Inside the workspace, `a` runs with `c v1.5.0`. On its own, the app gets `c v1.3.0`. **Your tests in the workspace are not testing what CI or your users will build.**

### 4.4 The `go work` commands

| Command | Does |
| --- | --- |
| `go work init [dirs...]` | create `go.work` in the current folder, optionally with `use` lines |
| `go work use ./dir` | add a module folder (or remove it, if the folder no longer has a `go.mod`) |
| `go work use -r .` | add every module found under `.`, recursively, and drop ones that disappeared |
| `go work edit -replace=old=new`, `-dropreplace`, `-go=1.26`, `-dropuse=./dir` | edit the file from scripts |
| `go work edit -json` | print the file as JSON |
| `go work sync` | copy the workspace's selected versions back into each module's `go.mod` |
| `go work vendor` | vendor the dependencies of the whole workspace (Go **1.22+**) |

```bash
$ go work edit -json
{
	"Go": "1.27.5",
	"Use": [
		{
			"DiskPath": "./app"
		},
		{
			"DiskPath": "./greet"
		}
	]
}
```

A module folder that is not listed is refused, with the exact fix:

```bash
$ mkdir -p tools/lint && (cd tools/lint && go mod init example.com/lint)
$ go build ./tools/lint
directory tools/lint is contained in a module that is not one of the workspace modules listed in go.work. You can add the module to the workspace using:
	go work use tools/lint
$ go work use -r .
$ cat go.work
go 1.27.5

use (
	./app
	./greet
	./tools/lint
)
$ rm -rf tools && go work use -r .     # -r also removes folders that are gone
$ cat go.work
go 1.27.5

use (
	./app
	./greet
)
```

### 4.5 `go work sync`

`go work sync` pushes the versions selected by the workspace back into each module, so that each module builds with the same versions **on its own**:

```bash
$ cat app/go.mod
module example.com/app

go 1.27.5

require (
	example.com/a v1.2.0
	example.com/greet v1.2.1
)

require example.com/c v1.3.0 // indirect
$ go work sync
$ cat app/go.mod
module example.com/app

go 1.27.5

require (
	example.com/a v1.2.0
	example.com/greet v1.2.1
)

require example.com/c v1.5.0 // indirect
```

It only raises versions; it never touches the `require` of a module **in** the workspace (the app still says `greet v1.2.1`, because `greet` itself is local). It also does not update `go.sum`, so run `go mod tidy` in each module afterwards:

```bash
$ cd app && GOWORK=off go run .
../../../modcache/example.com/a@v1.2.0/a.go:3:8: example.com/c@v1.5.0: missing go.sum entry for go.mod file; to add it:
	go mod download example.com/c
$ GOWORK=off go mod tidy && GOWORK=off go run .
Hello, Gopher!
a v1.2.0 uses c v1.5.0
```

### 4.6 `GOWORK`, `go.work.sum` and `replace` in `go.work`

| Setting | Effect |
| --- | --- |
| (unset) | search the current folder and its parents for `go.work` |
| `GOWORK=off` | ignore any `go.work`: build this module on its own, exactly as CI and users do |
| `GOWORK=/path/to/other.work` | use that file (must end in `.work`). Its `use` paths are relative to **the file's folder** |

```bash
$ cp go.work /tmp/my.work
$ cd app && GOWORK=/tmp/my.work go run .
go: cannot load module /tmp/app listed in go.work file: open /tmp/app/go.mod: no such file or directory
go: cannot load module /tmp/greet listed in go.work file: open /tmp/greet/go.mod: no such file or directory
```

**`go.work.sum`** appears next to `go.work` when the workspace needs checksums that are not in any module's `go.sum` (for example after a `replace` in `go.work`):

```bash
$ go work edit -replace example.com/c=example.com/c@v1.4.0
$ cat go.work
go 1.27.5

use (
	./app
	./greet
)

replace example.com/c => example.com/c v1.4.0
$ go run ./app
go: downloading example.com/c v1.4.0
Hello, Gopher!
a v1.2.0 uses c v1.4.0
$ ls
app  go.work  go.work.sum  greet
```

### 4.7 Vendoring a workspace (Go 1.22+)

`go mod vendor` refuses to run in workspace mode:

```bash
$ cd app && go mod vendor
go: 'go mod vendor' cannot be run in workspace mode. Run 'go work vendor' to vendor the workspace or set 'GOWORK=off' to exit workspace mode.
```

`go work vendor` creates **one** `vendor/` folder next to `go.work`, with `## workspace` at the top of `vendor/modules.txt`. Section 5 explains vendoring.

### 4.8 Commit `go.work` or not?

| Situation | Advice |
| --- | --- |
| A library, or an app whose modules are released separately | **Do not commit** `go.work`. Add `go.work` and `go.work.sum` to `.gitignore`. Each module must build on its own |
| A monorepo where modules are always built and released together | Committing `go.work` is reasonable, so everyone gets the same setup. CI should still run `GOWORK=off go test ./...` in each module that is published |

Go itself warns against relying on a committed `go.work` for releases: a module's users never see your `go.work`.

### 4.9 Edge cases

- **`go mod tidy` ignores the workspace.** It works on the module in the current folder, using that module's own requirements. That is exactly why it can disagree with what you see in workspace builds.
- **`go get` in a workspace** edits the `go.mod` of the module that contains the current folder.
- `use` paths can be outside the folder of `go.work` (`use ../shared`), but then the workspace only works on machines with the same layout.
- Symlinks are not resolved: a symlink to a module folder and the folder itself are different `use` entries.
- The `go` line in `go.work` must be at least as high as the `go` line of every module in it; `go work use` raises it for you.

### 4.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Everything works locally, CI fails with `undefined: greet.Bye` | CI builds without your `go.work`. Release the library, then require the new version |
| A forgotten `go.work` in a parent folder changes builds in an unrelated project | Check `go env GOWORK`; use `GOWORK=off` |
| Running `go mod vendor` in a workspace | `go work vendor`, or `GOWORK=off go mod vendor` |
| Using `replace` in `go.mod` for local development | Use a workspace instead; it stays out of `go.mod` |
| Forgetting `go mod tidy` after `go work sync` | Run it in each module (`GOWORK=off`) |

### 4.11 Practice

1. Build the workspace from 4.2. Add a second function to the local `greet`, use it from the app, and confirm `GOWORK=off go build ./...` fails in `app`.
2. Use `go work use -r .` in a folder with three modules, then delete one and run it again.
3. Reproduce the "union" effect of 4.3 and explain why a test that passes in the workspace can fail in CI.
4. Put a `go.work` in your home folder by mistake and see which commands change behaviour. Then remove it.

---

## 5. Vendoring

### 5.1 What vendoring is

**Vendoring** copies the source of every dependency your build needs into a `vendor/` folder **inside your module**, so the build reads code from there instead of the module cache or the network.

| Reason to vendor | Reason not to |
| --- | --- |
| Builds without network access (air-gapped, some CI) | The repository grows, sometimes a lot |
| Every dependency change is visible in code review | Diffs of upgrades become huge |
| Survives a dependency disappearing from the internet | The module proxy already protects against that for public modules |
| Some companies require all source in one repository | Easy to forget to re-vendor after changing `go.mod` |

Most open-source projects do **not** vendor; the module proxy and checksum database give reproducibility already. Vendoring is common in large companies and in projects like Kubernetes.

### 5.2 `go mod vendor`

```bash
$ cd $LAB/work && mkdir ven && cd ven && go mod init example.com/ven
```

`main.go`:

```go
package main

import (
	"fmt"

	"example.com/a"
	"example.com/greet"
)

func main() {
	fmt.Println(greet.Hello("vendor"))
	fmt.Println(a.Hello())
}
```

```bash
$ go get example.com/greet@v1.2.1 example.com/a@v1.2.0 && go mod tidy
$ go mod vendor
$ find vendor -type f
vendor/example.com/a/a.go
vendor/example.com/c/c.go
vendor/example.com/greet/greet.go
vendor/modules.txt
$ cat vendor/modules.txt
# example.com/a v1.2.0
## explicit; go 1.22
example.com/a
# example.com/c v1.3.0
## explicit; go 1.22
example.com/c
# example.com/greet v1.2.1
## explicit; go 1.22
example.com/greet
```

`vendor/modules.txt` is the manifest: `# module version` lines, `## explicit` if the module is in your `go.mod` (and the dependency's `go` version), then the packages copied from it. The go command uses it to check that `vendor/` matches `go.mod`.

### 5.3 When the vendor folder is used

| Condition | Mode used by `go build`, `go test`, ... |
| --- | --- |
| `vendor/` exists **and** the `go` line is 1.14 or higher | `-mod=vendor` (automatic) |
| no `vendor/` | `-mod=readonly` |
| you pass `-mod=mod` | ignore `vendor/`, use the module cache, and allow updating `go.mod` |
| you pass `-mod=readonly` | ignore `vendor/`, use the module cache, never update `go.mod` |
| you pass `-mod=vendor` | use `vendor/` even if the conditions above say otherwise |

In vendor mode, the build never touches the network or the module cache, and the import of `example.com/greet` resolves to `vendor/example.com/greet`:

```bash
$ go list -f '{{.Dir}}' example.com/greet
/home/you/golab/work/ven/vendor/example.com/greet
```

### 5.4 Keeping `vendor/` in sync

Change `go.mod` without re-vendoring and the build stops:

```bash
$ go get example.com/greet@v1.1.0
go: downgraded example.com/greet v1.2.1 => v1.1.0
$ go build
go: inconsistent vendoring in /home/you/golab/work/ven:
	example.com/greet@v1.1.0: is explicitly required in go.mod, but not marked as explicit in vendor/modules.txt
	example.com/greet@v1.2.1: is marked as explicit in vendor/modules.txt, but not explicitly required in go.mod

	To ignore the vendor directory, use -mod=readonly or -mod=mod.
	To sync the vendor directory, run:
		go mod vendor
$ go mod vendor && go build      # fixed
```

The usual workflow: **every** `go get` or `go mod tidy` is followed by `go mod vendor`, and both are committed together. In CI, check with:

```bash
go mod tidy -diff && go mod vendor && git diff --exit-code vendor/
```

### 5.5 What is (and is not) copied

- **Only packages your build needs**: the packages imported (directly or indirectly) by your module's packages and tests. Unused packages of a dependency are not copied.
- **Not** the tests of dependencies (`_test.go` files), not their `testdata` folders, not their `go.mod`/`go.sum`.
- **Yes**: the other files in each copied package's folder (for example `go:embed` files, cgo `.c`/`.h` files, a `README.md`) and the module's `LICENSE`. In a test module whose package folder held `dep.go`, `dep_test.go`, `msg.txt`, `README.md`, `LICENSE`, `testdata/x` and an unused sub-package `unused/`, the vendor folder got:

  ```bash
  $ find vendor -type f | sort
  vendor/example.com/dep/LICENSE
  vendor/example.com/dep/README.md
  vendor/example.com/dep/dep.go
  vendor/example.com/dep/msg.txt
  vendor/modules.txt
  ```
- `go mod vendor -v` prints what it vendors; `-e` continues past errors; `-o dir` writes somewhere else (for other tools: the go command only ever uses a folder named `vendor` at the module root).

### 5.6 The big gotcha: editing vendored code

Nothing stops you from editing a file in `vendor/`, and the change is used:

```bash
$ perl -pi -e 's/Hello, /HACKED, /' vendor/example.com/greet/greet.go
$ go run .
HACKED, vendor!
a v1.2.0 uses c v1.3.0
$ go mod verify
all modules verified
```

`go mod verify` checks the **module cache**, not `vendor/`, so it does not notice. The next `go mod vendor` silently throws your change away. **Never patch `vendor/`.** To change a dependency, use a fork plus `replace` ([section 3](#31-replace-use-different-code)), and vendor the result.

### 5.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| `inconsistent vendoring` after `go get` | Run `go mod vendor` after every change to `go.mod` |
| Committing `go.mod` without `vendor/` (or the reverse) | Commit them together; check in CI |
| Patching code in `vendor/` | Fork and `replace`, then re-vendor |
| Expecting `-o third_party` to be used by builds | Only `vendor/` at the module root is used |
| `go mod vendor` in a workspace | `go work vendor` (Go 1.22+) |

### 5.8 Practice

1. Vendor the lab app, then build with the network disabled (`GOPROXY=off go build`). Then delete `vendor/` and try again with an empty module cache.
2. Find out which packages of a real dependency of yours were **not** vendored, by comparing `vendor/<module>` with `go env GOMODCACHE`.
3. Write the CI step that fails if someone changed `go.mod` without re-vendoring.

---

## 6. Private modules

### 6.1 How the go command downloads a module

For each module it needs, the go command:

1. Checks the **module cache** (`go env GOMODCACHE`). If the version is there, done.
2. Otherwise tries each entry of **`GOPROXY`** in order. The default is `https://proxy.golang.org,direct`:
   - `https://proxy.golang.org` is Google's public **module mirror**. It caches every public module version forever.
   - `direct` means "talk to the version control server yourself": for `github.com/acme/x`, run `git` against `https://github.com/acme/x`.
3. Checks the hash of what it downloaded against **`go.sum`**, and for versions not yet in `go.sum`, against the **checksum database** `GOSUMDB` (default `sum.golang.org`).

For a **private** module (on a company GitLab, a private GitHub repository, an internal server) both public services are wrong:

- `proxy.golang.org` cannot see it (and you do not want it to try: the request would leak the module path).
- `sum.golang.org` has never seen it, so verification fails.

### 6.2 What goes wrong without configuration

The lab proxy plays the part of a private server here. With the checksum database switched back on for `example.com`:

```bash
$ GONOSUMDB= go get example.com/greet@v1.1.0
go: downloading example.com/greet v1.1.0
go: example.com/greet@v1.1.0: verifying module: using key sum.golang.org+c987407f: example.com/greet@v1.1.0: reading https://sum.golang.org/lookup/example.com/greet@v1.1.0: 404 Not Found
	server response: not found: example.com/greet@v1.1.0: unrecognized import path "example.com/greet": reading https://example.com/greet?go-get=1: 404 Not Found
```

The download worked, but the go command refused to use it because it could not verify it publicly. Notice the second line: to answer the lookup, `sum.golang.org` itself tried to fetch `https://example.com/greet`. **That request leaked your module path to a public service.** For a private module, that alone is a reason to configure things properly.

### 6.3 `GOPRIVATE`, `GONOPROXY`, `GONOSUMDB`

| Variable | Matching modules... |
| --- | --- |
| `GOPRIVATE` | are fetched **directly** (skip `GOPROXY`) **and** not checked against `GOSUMDB`. Sets the defaults of the next two |
| `GONOPROXY` | are fetched directly, skipping the proxies |
| `GONOSUMDB` | are not checked against the checksum database (still checked against your `go.sum`) |

Each is a comma-separated list of glob patterns matched against **path prefixes**: `GOPRIVATE=*.corp.example.com,github.com/acme` matches `git.corp.example.com/team/x` and `github.com/acme/anything/sub`.

```bash
$ GOPRIVATE=example.com go env GOPRIVATE GONOPROXY GONOSUMDB
example.com
example.com
example.com
```

With only `GOPRIVATE`, the go command skips the (lab) proxy and goes **direct** to `https://example.com/greet?go-get=1`, which does not host our fake module:

```bash
$ GOPRIVATE=example.com go get example.com/greet@v1.1.0
go: downloading example.com/greet v1.1.0
go: example.com/greet@v1.1.0: unrecognized import path "example.com/greet": https fetch: Get "https://example.com/greet?go-get=1": ...
```

When your company runs **its own proxy** that serves the private modules, you want "private for the checksum database, but still through **our** proxy". `GONOPROXY=none` overrides the default that `GOPRIVATE` set:

```bash
$ GOPRIVATE=example.com GONOPROXY=none go get example.com/greet@v1.1.0
go: downloading example.com/greet v1.1.0
go: added example.com/greet v1.1.0
```

The three common setups:

```bash
# A. Private repos on GitHub/GitLab, no company proxy
go env -w GOPRIVATE='github.com/acme/*,gitlab.acme.internal'

# B. Company proxy that serves both public and private modules
go env -w GOPROXY=https://goproxy.acme.internal
go env -w GOPRIVATE='*.acme.internal'
go env -w GONOPROXY=none

# C. Company proxy for public modules, private ones fetched directly
go env -w GOPROXY=https://goproxy.acme.internal,direct
go env -w GOPRIVATE='*.acme.internal'
```

`go env -w` stores settings in the file shown by `go env GOENV`. Environment variables still win over it. `go env -u GOPRIVATE` removes a setting.

### 6.4 The `GOPROXY` list in detail

| Value | Meaning |
| --- | --- |
| `https://a,https://b` | try `a`; if it answers **404 or 410** (not found), try `b`. Any other error stops |
| `https://a\|https://b` | try `a`; on **any** error (including timeouts), try `b` |
| `direct` | fetch from the version control server |
| `off` | allow no downloads at all |
| `file:///path` | a proxy in a folder (the lab uses this) |

```bash
$ GOPROXY=off go get example.com/greet@v1.0.0
go: example.com/greet@v1.0.0: module lookup disabled by GOPROXY=off
```

`GOPROXY=off` is useful in CI to prove that the build uses only the module cache or `vendor/`. A build that needs nothing new still works:

```bash
$ GOPROXY=off go build && echo built-from-cache
built-from-cache
```

Other related settings:

| Variable | Use |
| --- | --- |
| `GOSUMDB=off` | disable the checksum database for **everything** (prefer `GONOSUMDB` for specific paths) |
| `GOSUMDB=sum.golang.google.cn` | use a mirror of the checksum database (where `sum.golang.org` is blocked) |
| `GOINSECURE=git.lab.internal` | allow plain HTTP and self-signed certificates for these paths (never for public code). Does not disable checksum verification |
| `GOVCS=private:git,public:git\|hg` | limit which version control tools may run for which paths |
| `GOFLAGS=-mod=mod` | default flags for every go command |

### 6.5 Authentication: letting `git` reach private repositories

With `direct`, the go command runs `git` with prompts **disabled**, so a missing password does not hang; it fails. A typical failure looks like this:

```text
go: github.com/acme/secret@v1.0.0: reading github.com/acme/secret/go.mod at revision v1.0.0: git ls-remote -q origin in ...: exit status 128:
	fatal: could not read Username for 'https://github.com': terminal prompts disabled
Confirm the import path was entered correctly.
If this is a private repository, see https://golang.org/doc/faq#git_https for additional information.
```

Pick one way to give `git` credentials:

```bash
# 1. HTTPS with a token in ~/.netrc (also used by the go command itself for HTTPS proxies)
cat >> ~/.netrc <<'EOF'
machine github.com
login my-username
password ghp_xxxxxxxxxxxxxxxxxxxx
EOF
chmod 600 ~/.netrc

# 2. Use SSH keys instead of HTTPS for one host
git config --global url."git@github.com:".insteadOf "https://github.com/"

# 3. A token baked into the URL (typical in CI)
git config --global url."https://x-access-token:${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"
```

**`GOAUTH` (Go 1.24+)** controls how the go command authenticates its **own** HTTPS requests (to private proxies and `?go-get=1` lookups). It is a semicolon-separated list:

| Value | Meaning |
| --- | --- |
| `netrc` (default) | use `~/.netrc` (or the file in `NETRC`) |
| `git /path/to/repo` | ask `git credential fill`, so your git credential helper (Keychain, Git Credential Manager) supplies the password |
| `/path/to/command args` | run a command that prints URLs and HTTP headers, for example a token helper for an artifact registry |
| `off` | no authentication |

### 6.6 Private modules in CI and Docker

```yaml
# GitHub Actions
env:
  GOPRIVATE: github.com/acme/*
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-go@v5
    with:
      go-version-file: go.mod
  - run: git config --global url."https://x-access-token:${{ secrets.ACME_READ_TOKEN }}@github.com/".insteadOf "https://github.com/"
  - run: go test ./...
```

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
ENV GOPRIVATE=github.com/acme/*
WORKDIR /src
COPY go.mod go.sum ./
# the token is mounted only for this step and never stored in an image layer
RUN --mount=type=secret,id=netrc,target=/root/.netrc go mod download
COPY . .
RUN go build -o /app ./cmd/app
```

Build with `docker build --secret id=netrc,src=$HOME/.netrc .`. Never `COPY` a `.netrc` or put a token in `ENV`: it ends up in the image.

### 6.7 Running your own module proxy

A company proxy caches public modules (faster, survives outages, lets you audit what is used) and serves private ones. Options: [Athens](https://github.com/gomods/athens), JFrog Artifactory, Sonatype Nexus, GitLab's package registry, Google Artifact Registry, or a plain static folder: any web server that serves the files described in `go help goproxy` is a proxy, which is exactly what the lab's `mkproxy` produces.

### 6.8 Vanity import paths

A module path does not have to name the code host. `go.acme.com/billing` can live on GitHub. When the go command fetches a path directly, it requests `https://go.acme.com/billing?go-get=1` and looks for a `go-import` meta tag in the HTML:

```html
<meta name="go-import" content="go.acme.com/billing git https://github.com/acme/billing">
```

The three fields are: the path prefix that is the repository root, the version control system, and the repository URL. Since **Go 1.25**, a fourth field names a **subdirectory** of the repository that holds the module root:

```html
<meta name="go-import" content="go.acme.com/billing git https://github.com/acme/monorepo go/billing">
```

The VCS field may also be `mod`, pointing at a module proxy URL instead of a repository. Vanity paths let you move code between hosts without breaking anyone's imports.

### 6.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `GOSUMDB=off` globally to "fix" a private module | Use `GONOSUMDB`/`GOPRIVATE` for the private paths only |
| `GOPRIVATE=github.com` | Too wide: every public GitHub module stops using the mirror and the checksum database. Use `github.com/acme/*` |
| Setting `GOPRIVATE` with a company proxy and wondering why it is bypassed | Also set `GONOPROXY=none` |
| Token in a `Dockerfile` `ENV` or `ARG` | Use a BuildKit secret mount |
| `GOINSECURE` for a public host | Never; it is for internal servers without proper TLS |
| Private module paths without a dot in the first element (`acme/billing`) | The first path element should be a domain you control |

### 6.10 Practice

1. With the lab, reproduce the three messages from 6.2 and 6.3 and explain each one.
2. Write the `go env -w` commands for: private modules under `gitlab.acme.internal`, fetched through `https://goproxy.acme.internal`, with public modules also through that proxy and a fallback to direct.
3. What is the difference between `GOPROXY=a,b` and `GOPROXY=a|b` when `a` times out?
4. Write a `go-import` meta tag for `go.example.dev/tools` stored in the `tools/` folder of `https://gitlab.com/ex/mono`.

---

## 7. The tool directive (Go 1.24+)

### 7.1 The problem

Projects depend on **programs**, not only packages: code generators (`stringer`, `mockgen`, `protoc-gen-go`), linters, migration tools. Everyone on the team should run the same version. Before Go 1.24 the common trick was a `tools.go` file:

```go
//go:build tools

package tools

import (
	_ "golang.org/x/tools/cmd/stringer"
)
```

The build tag kept it out of builds, the blank import kept the module in `go.mod`, and people ran `go run golang.org/x/tools/cmd/stringer`. It worked, but it was a hack.

### 7.2 `go get -tool`

Go 1.24 added a `tool` directive:

```bash
$ go mod init example.com/tooldemo
$ go get -tool golang.org/x/tools/cmd/stringer
go: added golang.org/x/mod v0.44.0
go: added golang.org/x/sync v0.25.0
go: added golang.org/x/tools v0.54.0
$ cat go.mod
module example.com/tooldemo

go 1.27.5

tool golang.org/x/tools/cmd/stringer

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
```

The `tool` line names a **package** (a `main` package). Its module and that module's dependencies are added as ordinary (indirect) requirements, and `go.sum` gets their hashes, so every developer and CI machine builds the exact same tool.

### 7.3 Running tools

```bash
$ go tool
asm
cgo
compile
cover
fix
link
preprofile
vet
stringer (golang.org/x/tools/cmd/stringer)
$ go tool stringer -help
Usage of stringer:
	stringer [flags] -type T [directory]
	stringer [flags] -type T files... # Must be a single package
For more information, see:
	https://pkg.go.dev/golang.org/x/tools/cmd/stringer
```

`go tool` with no arguments lists the toolchain's own tools plus your module's tools. Run a tool by the last element of its path (`stringer`) or by its full package path. If two tools have the same last element, use the full path.

The first run builds the tool; after that it comes from the build cache. `go tool -n` prints where the cached binary is:

```bash
$ go tool -n stringer
/root/.cache/go-build/d8/d83c050c33f6e3e3f010789be6a8a7847be719e0099988c5ca2a402bfda05ec9-d/stringer
```

### 7.4 The `tool` meta-pattern and managing tools

| Command | Does |
| --- | --- |
| `go get -tool example.com/cmd/x@v1.2.3` | add or change a tool |
| `go get -tool example.com/cmd/x@none` | remove the `tool` line (then `go mod tidy` drops unused requirements) |
| `go get tool` | upgrade **all** tools to their latest versions |
| `go list tool` | list the tools of the module |
| `go install tool` | install all tools into `GOBIN` (as normal binaries) |
| `go build tool` / `go test tool` | build or test all tools |
| `go mod edit -tool=path` / `-droptool=path` | edit the line without resolving anything |

```bash
$ go list tool
golang.org/x/tools/cmd/stringer
$ GOBIN=/tmp/scratch/bin go install tool && ls /tmp/scratch/bin
stringer
$ go get -tool golang.org/x/tools/cmd/stringer@none
$ go tool stringer
go: no such tool "stringer"
$ go mod tidy && cat go.mod
module example.com/tooldemo

go 1.27.5
```

### 7.5 Keeping tools out of your main dependency graph

Tool requirements are normal requirements. A tool needing `golang.org/x/sync v0.25.0` **raises** `x/sync` for your program too, by MVS. If that is unwelcome (big tools like linters pull in dozens of modules), keep tools in a **separate** module file with `-modfile`:

```bash
$ go mod init -modfile=tools.mod example.com/tooldemo
go: creating new go.mod (using -modfile path tools.mod): module example.com/tooldemo
$ go get -modfile=tools.mod -tool golang.org/x/tools/cmd/stringer
$ cat tools.mod
module example.com/tooldemo

go 1.27.5

tool golang.org/x/tools/cmd/stringer

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
$ go tool -modfile=tools.mod stringer -help
Usage of stringer:
	stringer [flags] -type T [directory]
```

`go.mod` stays clean; `tools.mod` and `tools.sum` hold the tools. Every command that touches tools then needs `-modfile=tools.mod`.

### 7.6 Edge cases

- A tool must be a `main` package:

  ```bash
  $ go get -tool golang.org/x/mod/semver
  package golang.org/x/mod/semver is not a main package
  ```
- `go tool` runs tools of the **main module** (or workspace). Tools declared by your dependencies are not available to you.
- Adding a tool can **raise your `go` line**, because the tool's module has its own minimum. In a module with `go 1.22`, adding `stringer` printed `go: upgraded go 1.22 => 1.26.0`, since `golang.org/x/tools v0.54.0` needs Go 1.26. Another reason to consider a separate `tools.mod`.
- The old `tools.go` pattern still works; migrate by running `go get -tool` for each import and deleting the file.
- For tools that must not run inside the module's build at all (a different Go version, a non-Go tool), use your OS package manager or `go install pkg@version` in CI instead.

### 7.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go install x@latest` in a README, so every developer gets a different version | `go get -tool x@vX.Y.Z`, then `go tool x` |
| A big linter upgrading your program's dependencies | Use a separate `-modfile=tools.mod` |
| Removing the `tool` line and leaving its requirements | Run `go mod tidy` after `@none` |
| Running `go tool x` outside the module | Run it from a folder inside the module |

### 7.8 Practice

1. Add `stringer` as a tool, use it with `go generate` (see [section 10](#10-go-generate)), then remove it and tidy.
2. Move all tools of a project of yours into `tools.mod`. Write the `Makefile` targets that run them.
3. Use `go version -m $(go tool -n stringer)` to see which module versions the cached tool binary was built from.

---

## 8. Build constraints

### 8.1 What they are

A **build constraint** (also "build tag") is a condition at the top of a `.go` file. If the condition is false, the go command acts as if the file did not exist. Use them for:

- platform-specific code (Windows vs Linux vs macOS)
- architecture-specific optimisations with a portable fallback
- optional features (`-tags debug`, `-tags integration`)
- files that are not part of the package at all (`//go:build ignore`)
- code that needs a newer Go version

### 8.2 Syntax

```go
//go:build linux && (amd64 || arm64) && !purego

package main
```

| Rule | Detail |
| --- | --- |
| Where | Before the `package` clause. Only blank lines and other `//` comments may come before it |
| Form | `//go:build` with **no space** after `//`, then a boolean expression |
| Operators | `&&`, `\|\|`, `!`, and parentheses |
| How many | At most one `//go:build` line per file |
| Tags | Words made of letters, digits, `_` and `.` |

A misplaced constraint (after `package`) is not just ignored, it is a compile error:

```go
package main

//go:build ignore

func hello() { println("misplaced constraint, so this file is compiled") }
```

```bash
$ go run .
# example.com/bc2
./misplaced.go:3:3: misplaced compiler directive
$ go vet .
misplaced.go:3:1: misplaced //go:build comment
```

The old comma syntax from `// +build` is a syntax error in `//go:build`:

```bash
$ cat misplaced.go | head -1
//go:build linux,amd64
$ go build
misplaced.go: parsing //go:build line: invalid syntax at ,
```

### 8.3 The tags that are set for you

| Tag | True when |
| --- | --- |
| `linux`, `windows`, `darwin`, `freebsd`, `js`, `wasip1`, `android`, `ios`, ... | `GOOS` has that value (`android` also satisfies `linux`; `ios` also satisfies `darwin`; `illumos` also satisfies `solaris`) |
| `amd64`, `arm64`, `386`, `arm`, `wasm`, `riscv64`, ... | `GOARCH` has that value |
| `unix` (Go 1.19+) | `GOOS` is a Unix-like system (Linux, macOS, BSDs, Solaris, AIX, Android, iOS...). Only in `//go:build` lines, **not** as a file name suffix |
| `amd64.v1` ... `amd64.v4`, `arm64.v8.0` ... | the `GOAMD64`/`GOARM64`/... feature level is at least that value |
| `cgo` | cgo is enabled (`CGO_ENABLED=1`) |
| `gc`, `gccgo` | which compiler |
| `go1.1` ... `go1.27` | the Go version is at least that (with Go 1.27, all of `go1.1` to `go1.27` are true) |
| `goexperiment.name` | the experiment `name` is enabled in `GOEXPERIMENT` |
| your own tags | listed with `-tags a,b` |

See every platform with `go tool dist list` (47 on Go 1.27), and the current values with `go env GOOS GOARCH`.

```go
//go:build amd64.v3

package main

const level = "v3"
```

```bash
$ go run .                 # default GOAMD64=v1
below v3 true
$ GOAMD64=v3 go run .
v3 true
```

(The program has a second file with `//go:build !amd64.v3` that sets `level = "below v3"`, and a pair of files with `//go:build unix` / `!unix` that set `unixy`.)

### 8.4 File name suffixes: constraints without a comment

| File name | Built only for |
| --- | --- |
| `x_linux.go` | `GOOS=linux` |
| `x_arm64.go` | `GOARCH=arm64` |
| `x_windows_amd64.go` | both |
| `x_test.go` | tests only (`go test`) |
| `x_linux_test.go` | tests on Linux |

The suffix must be the **last** part before `.go` (or before `_test.go`). The names must be known values: `x_unix.go` is **not** special (there is no `unix` GOOS), and neither is `x_mac.go`. A file named `linux.go` (no underscore before the OS) is not special either.

Files whose names start with `.` or `_` are always ignored, and so are folders named `testdata` and folders starting with `.` or `_`.

### 8.5 A complete example: per-OS code and a debug flag

```text
bc/
├── go.mod
├── main.go
├── debug_on.go          //go:build debug
├── debug_off.go         //go:build !debug
├── platform_linux.go    (suffix)
├── platform_windows.go  (suffix)
└── platform_other.go    //go:build !linux && !windows
```

`main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("platform:", platform())
	fmt.Println("debug:", debugEnabled)
}
```

`debug_on.go`:

```go
//go:build debug

package main

const debugEnabled = true
```

`debug_off.go`:

```go
//go:build !debug

package main

const debugEnabled = false
```

`platform_linux.go` (and `platform_windows.go` with `"windows"`):

```go
package main

func platform() string { return "linux" }
```

`platform_other.go`:

```go
//go:build !linux && !windows

package main

func platform() string { return "something else" }
```

```bash
$ go run .
platform: linux
debug: false
$ go run -tags debug .
platform: linux
debug: true
$ go list -f 'GoFiles: {{.GoFiles}}
Ignored: {{.IgnoredGoFiles}}' .
GoFiles: [debug_off.go main.go platform_linux.go]
Ignored: [debug_on.go platform_other.go platform_windows.go]
$ GOOS=darwin go list -f '{{.GoFiles}}' .
[debug_off.go main.go platform_other.go]
$ go list -tags debug -f '{{.GoFiles}}' .
[debug_on.go main.go platform_linux.go]
$ GOOS=windows GOARCH=arm64 go build -o app.exe .     # cross-compile: no extra tools needed
```

Design rules shown here:

- **Every combination must compile.** For each pair of files (`debug_on`/`debug_off`, the three `platform_*`), exactly one is selected, whatever the tags. Write the fallback with the negation of all the other conditions.
- **Keep the shared API in one place** (here: `platform()` and `debugEnabled` are used by `main.go`) and give each constrained file the same declarations.
- **Check other platforms without a machine for them**: `GOOS=windows go vet ./...` type-checks the Windows files from Linux.

### 8.6 `go1.N` constraints change the language version of a file

The `go` line in `go.mod` sets the language version for every file in the module. A `//go:build go1.N` constraint **raises** it for that one file, because the file can only be built by Go 1.N or newer anyway:

```text
module example.com/bc3

go 1.21
```

```go
package main

import "fmt"

func main() {
	for i := range 3 { // range over int needs Go 1.22
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

```bash
$ go run .
# example.com/bc3
./main.go:6:17: cannot range over 3 (untyped int constant): requires go1.22 or later (-lang was set to go1.21; check go.mod)
```

Add `//go:build go1.22` at the top and it compiles:

```bash
$ head -3 main.go
//go:build go1.22

package main
$ go run .
0 1 2
```

Libraries use this to offer new APIs (like iterators) to users on new Go versions while still supporting old ones with a `//go:build !go1.23` fallback file.

**Standard library symbols are different**: the compiler allows calling a function that is newer than your `go` line (the toolchain has it), but your users on older Go will not. `go vet` catches it, and since **Go 1.27** `go test` runs this check (`stdversion`) automatically:

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println(slices.Repeat([]int{1}, 3)) // slices.Repeat is new in Go 1.23
}
```

```bash
$ go build && echo built
built
$ go vet .
main.go:9:21: slices.Repeat requires go1.23 or later (module is go1.21)
```

### 8.7 The old `// +build` syntax

Before Go 1.17, constraints were written `// +build linux,amd64 darwin` (space = OR, comma = AND, separate lines = AND). The go command still understands them, but:

- `gofmt` adds the matching `//go:build` line automatically:

  ```bash
  $ gofmt -d misplaced.go
  diff misplaced.go.orig misplaced.go
  --- misplaced.go.orig
  +++ misplaced.go
  @@ -1,3 +1,4 @@
  +//go:build linux
   // +build linux

   package main
  ```

- A `// +build` line **must be followed by a blank line**, or it is treated as an ordinary comment and silently ignored. `//go:build` has no such rule.
- In modules with `go 1.17` or newer, delete the `// +build` lines; `go fix` does it for you.

### 8.8 Common patterns

```go
//go:build ignore

// This file is a generator run with "go run gen.go"; it is not part of the package.
package main
```

```go
//go:build integration

package store_test // run with: go test -tags integration ./...
```

```go
//go:build !purego && (amd64 || arm64)

package hash // fast assembly version; "-tags purego" forces the portable one
```

```go
//go:build cgo

package sqlite // only when cgo is available; a !cgo file can return an error
```

### 8.9 Edge cases

- **Constraints apply to whole files**, never to parts of a file. Move the code that differs into its own file.
- **Tags are not variables.** You cannot read them at run time. Set a constant in each constrained file (as `debugEnabled` above) if code needs to know.
- **`-tags` must be passed to every command**: `go build`, `go test`, `go vet`, `go list`, `gopls` (in your editor settings). Forgetting it in `go vet` means the tagged files are not checked.
- **Test files obey constraints too**, so `x_windows_test.go` only runs on Windows.
- **`go mod tidy` considers all platforms and tags** (except `ignore`), so dependencies used only on Windows still go into `go.mod`.
- **A file excluded by constraints can contain anything**, even syntax errors, and no command complains unless the constraint becomes true.

### 8.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `// go:build` (space) or `//go: build` | Exactly `//go:build` |
| Constraint after the `package` line | Move it to the top |
| `//go:build linux,amd64` | `//go:build linux && amd64` |
| `x_unix.go` expecting a Unix-only file | Use `//go:build unix` inside the file |
| Two files both selected for some platform: `redeclared in this block` | Make the conditions cover every case exactly once |
| No fallback file: `undefined: platform` on other systems | Add a file with the negated condition |
| CI never builds the tagged files | Run `go vet -tags integration ./...` and cross-OS `GOOS=... go vet ./...` |

### 8.11 Practice

1. Write `homedir_unix.go` (`//go:build unix`) and `homedir_windows.go` that return a home-folder path from `HOME` and `USERPROFILE`. Check both with `GOOS=windows go vet` and `GOOS=darwin go vet`.
2. Add a `-tags verbose` file that turns on extra logging through a constant.
3. Put `//go:build go1.23` on a file that uses `iter.Seq` in a module with `go 1.22`, and write the fallback file.
4. Explain why `// +build linux` directly followed by `package main` (no blank line) builds on Windows.

---

## 9. go:embed <!-- #9-goembed -->

### 9.1 What it is

The `//go:embed` directive (Go 1.16+) copies files from your module **into the compiled binary** at build time. The program then reads them from memory: no files to ship next to the binary, no "file not found" in production because someone forgot to copy a folder.

Typical uses: HTML templates and static web assets, SQL migrations, default configuration, test fixtures, version strings, license texts.

### 9.2 The three variable types

```go
import (
	"embed"
	_ "embed" // enough when you only embed into string or []byte
)

//go:embed version.txt
var version string // one file, as a string

//go:embed logo.png
var logo []byte // one file, as bytes

//go:embed static templates/*.tmpl
var files embed.FS // many files and folders, as a read-only file system
```

| Type | Holds | Patterns allowed |
| --- | --- | --- |
| `string` | the content of exactly **one** file | one file |
| `[]byte` | the content of exactly **one** file | one file |
| `embed.FS` | a tree of files and folders | any number of patterns, on one or several `//go:embed` lines |

### 9.3 A complete example

```text
emb/
├── go.mod
├── main.go
├── version.txt          1.4.2   (no newline at the end)
├── static/
│   ├── index.html
│   ├── .env             hidden file
│   ├── _drafts/a.md     folder starting with _
│   └── css/site.css
└── templates/
    └── hi.tmpl          Hi {{.}}!
```

```go
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"text/template"
)

//go:embed version.txt
var version string

//go:embed version.txt
var versionBytes []byte

//go:embed static
var static embed.FS // directory: skips files starting with . or _

//go:embed all:static
var allStatic embed.FS // all: keeps them

//go:embed templates/*.tmpl
var templates embed.FS

func list(name string, fsys fs.FS) {
	fmt.Print(name, ":")
	fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if !d.IsDir() {
			fmt.Print(" ", path)
		}
		return nil
	})
	fmt.Println()
}

func main() {
	fmt.Printf("version=%q bytes=%d\n", version, len(versionBytes))

	list("static", static)
	list("all:static", allStatic)

	data, err := static.ReadFile("static/index.html")
	fmt.Printf("%q %v\n", data, err)

	_, err = static.ReadFile("index.html") // paths include the folder name
	fmt.Println(err)

	sub, _ := fs.Sub(static, "static") // strip the prefix
	data, _ = fs.ReadFile(sub, "css/site.css")
	fmt.Printf("%q\n", data)

	t := template.Must(template.ParseFS(templates, "templates/*.tmpl"))
	t.ExecuteTemplate(os.Stdout, "hi.tmpl", "Gopher")
}
```

Output:

```text
version="1.4.2" bytes=5
static: static/css/site.css static/index.html
all:static: static/.env static/_drafts/a.md static/css/site.css static/index.html
"<h1>Hello</h1>\n" <nil>
open index.html: file does not exist
"body{}\n"
Hi Gopher!
```

Lessons from the output:

- **Paths inside an `embed.FS` keep the folder name** you embedded: `static/index.html`, not `index.html`. Use `fs.Sub` to get a view rooted at the folder.
- **Embedding a folder skips files and folders whose names start with `.` or `_`**, at any depth. This protects you from shipping `.env` or `.git` by accident. Use the `all:` prefix to include them, or name a hidden file **explicitly** in a pattern.
- `string` and `[]byte` keep the file exactly, including a trailing newline if there is one. `strings.TrimSpace` is common for version files.

### 9.4 Pattern rules

| Rule | Example |
| --- | --- |
| Paths are relative to the folder of the **Go source file**, use `/` on every OS | `//go:embed static/css/site.css` |
| Globs use `path.Match` syntax: `*`, `?`, `[a-z]`. There is **no** `**` | `//go:embed templates/*.tmpl` |
| Several patterns per line, separated by spaces; quote names with spaces | `//go:embed a.txt "my file.txt"` |
| Several lines stack up for one `embed.FS` variable | two `//go:embed` lines above one `var` |
| Every pattern must match at least one file or non-empty folder | otherwise a build error |
| No `..`, no leading `/`, no `.` or empty path elements | cannot escape the package folder |
| Cannot reach into another module (a folder containing `go.mod`) | the module zip would not contain it |
| Cannot embed symlinks or irregular files | |

Every mistake is a **build error**, which is the point: missing assets are caught before the program runs.

```text
pattern missing.txt: no matching files found
pattern ../x.txt: invalid pattern syntax
pattern empty: cannot embed directory empty: contains no embeddable files
pattern sub: cannot embed directory sub: contains no embeddable files   (sub/inner has its own go.mod)
invalid go:embed: multiple files for type string
go:embed cannot apply to var inside func
go:embed cannot apply to var with initializer
go:embed requires import "embed" (or import _ "embed", if package is not used)
```

### 9.5 Where the directive may go

- Directly above a **package-level** `var` declaration (comments and blank lines in between are fine).
- The variable must have **no initializer** and be of type `string`, `[]byte` or `embed.FS` (aliases allowed).
- The file must import `"embed"`, even if only as `_ "embed"`.
- It works in `_test.go` files too: a good way to load test fixtures.
- Both exported and unexported variables work; unexported keeps the files private to the package.

### 9.6 Working with `embed.FS`

`embed.FS` implements `fs.FS`, `fs.ReadDirFS` and `fs.ReadFileFS`, so the whole `io/fs` world works with it:

| Need | Code |
| --- | --- |
| Read one file | `fsys.ReadFile("static/index.html")` |
| List a folder | `fs.ReadDir(fsys, "static")` |
| Walk everything | `fs.WalkDir(fsys, ".", fn)` |
| Glob | `fs.Glob(fsys, "templates/*.tmpl")` |
| Strip a prefix | `sub, err := fs.Sub(fsys, "static")` |
| Serve over HTTP | `http.FileServerFS(sub)` (Go **1.22+**), or `http.FileServer(http.FS(sub))` |
| Parse templates | `template.ParseFS(fsys, "templates/*.tmpl")` |

Serving a static web site from the binary, tested with a real HTTP server on a random port:

```go
package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
)

//go:embed static
var static embed.FS

func main() {
	site, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(site)) // Go 1.22+

	srv := httptest.NewServer(mux) // a real server on a random port
	defer srv.Close()

	for _, path := range []string{"/", "/css/site.css", "/.env", "/nope"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%-14s %d %q\n", path, resp.StatusCode, body)
	}
}
```

Output:

```text
/              200 "<h1>Hello</h1>\n"
/css/site.css  200 "body{}\n"
/.env          404 "404 page not found\n"
/nope          404 "404 page not found\n"
```

`/` served `index.html` automatically, and `.env` was never embedded.

### 9.7 Edge cases

- **Files are read-only.** There is no way to write to an `embed.FS`.
- **Modification times are zero.** `info.ModTime().IsZero()` is `true` for every embedded file, so `http.FileServer` sends no `Last-Modified` header. Add your own caching headers (for example with a content hash in file names).

  ```go
  //go:embed data/.hidden data/*
  var f embed.FS
  // for each entry of fs.ReadDir(f, "data"): name, size, ModTime().IsZero()
  ```

  ```text
  .hidden 2 true
  a.txt 2 true
  ```

  (Naming `data/.hidden` explicitly embedded the hidden file without `all:`.)
- **Binary size grows by the size of the files.** Embedding a 200 MB video makes a 200 MB binary. Compress large assets yourself if needed.
- **Changing an embedded file triggers a rebuild**; the go command tracks embedded files for caching.
- **Embedded files are in the module zip and in `vendor/`**, so they work for users of your module.
- **No `**` glob**: `//go:embed static/**/*.css` does not do what it does in shells. Embed the folder instead.
- **Development without rebuilding**: a common pattern is to choose at start-up between `os.DirFS("static")` (live files, for development) and the embedded `fs.FS` (for release). Both are `fs.FS`, so the rest of the code does not care.

### 9.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| `ReadFile("index.html")` on an FS made from `//go:embed static` | Use `static/index.html` or `fs.Sub` |
| Surprised that `.well-known/` is missing | Use `all:static` or name it explicitly |
| `//go:embed ../assets` | Move the Go file (or a small `assets` package) next to the files |
| Embedding into a local variable | Must be package level |
| Forgetting `import _ "embed"` | Add it |
| Trailing newline in a version string | `strings.TrimSpace(version)` |

### 9.9 Practice

1. Embed a folder of SQL migrations (`migrations/*.sql`) and print their names in order with `fs.Glob`.
2. Build the static file server from 9.6 as a real program on `:8080` with a `-dev` flag that switches to `os.DirFS`.
3. Embed a JSON file with default settings and decode it at start-up; write a test that checks the embedded file is valid JSON.

---

## 10. go generate

### 10.1 What it is

`go generate` scans Go files for special comments and **runs the commands** in them. It exists to automate writing code that is tedious to write by hand: `String()` methods for enums, mocks, protocol buffer types, lookup tables, embedded version data.

Key facts:

- It runs **only when you run `go generate`**. `go build` and `go test` never run it.
- The generated files are **committed** to the repository. Users of your module never run your generators.
- It is a plain command runner: no dependency tracking, no "only if changed". It runs everything every time.

### 10.2 The directive

```go
//go:generate command arg1 arg2
```

- `//go:generate` with no space after `//`, at the start of a line, anywhere in a `.go` file (usually near the code it generates for).
- The command runs **in the folder of the file** that contains the directive.
- Arguments are split on spaces. Double-quoted strings are one argument (Go string syntax); single quotes are **not** special.
- Directives run in order: packages in the order given on the command line, files in a package in file-name order, directives in a file top to bottom. The first failure stops everything.

### 10.3 Example 1: `stringer` with the tool directive

`color/color.go`:

```go
package color

//go:generate go tool stringer -type=Color

// Color is a traffic-light colour.
type Color int

const (
	Red Color = iota
	Yellow
	Green
)
```

`main.go`:

```go
package main

import (
	"fmt"

	"example.com/tooldemo/color"
)

func main() {
	fmt.Println(color.Red, color.Green)
	fmt.Printf("%v %d %s\n", color.Yellow, color.Yellow, color.Color(7))
}
```

```bash
$ go get -tool golang.org/x/tools/cmd/stringer      # section 7
$ go run .                                           # before generating
0 2
1 1 %!s(color.Color=7)
$ go generate -x ./...
go tool stringer -type=Color
$ ls color
color.go
color_string.go
$ head -5 color/color_string.go
// Code generated by "stringer -type=Color"; DO NOT EDIT.

package color

import "strconv"
$ go run .
Red Green
Yellow 1 Color(7)
```

`stringer` wrote a `String() string` method, so `fmt` now prints names. It even handles unknown values (`Color(7)`). Re-run `go generate` whenever you add a constant.

### 10.4 Example 2: your own generator, variables and flags

```text
gen/
├── go.mod                       module example.com/gen
├── main.go
├── internal/gensquares/main.go  the generator (a normal Go program)
└── shapes/shapes.go             the directives
```

`shapes/shapes.go`:

```go
package shapes

//go:generate echo file=$GOFILE line=$GOLINE pkg=$GOPACKAGE os=$GOOS arch=$GOARCH dollar=$DOLLAR
//go:generate -command say echo SAY:
//go:generate say "hello   world" 'single'
//go:generate go run ../internal/gensquares -n 5 -o squares_gen.go
```

`internal/gensquares/main.go`:

```go
// Command gensquares writes a Go file with a table of square numbers.
// It is run by go generate; see shapes/shapes.go.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
)

func main() {
	n := flag.Int("n", 10, "how many squares")
	out := flag.String("o", "squares_gen.go", "output file")
	flag.Parse()

	pkg := os.Getenv("GOPACKAGE") // set by go generate

	var buf bytes.Buffer
	fmt.Fprintln(&buf, "// Code generated by gensquares; DO NOT EDIT.")
	fmt.Fprintln(&buf)
	fmt.Fprintf(&buf, "package %s\n\n", pkg)
	fmt.Fprintln(&buf, "// Squares holds i*i for i = 0..n-1.")
	fmt.Fprintf(&buf, "var Squares = [...]int{")
	for i := range *n {
		fmt.Fprintf(&buf, "%d, ", i*i)
	}
	fmt.Fprintln(&buf, "}")

	src, err := format.Source(buf.Bytes()) // gofmt the output
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`main.go`:

```go
package main

import (
	"fmt"

	"example.com/gen/shapes"
)

func main() {
	fmt.Println(shapes.Squares, len(shapes.Squares))
}
```

```bash
$ go generate -n ./...        # print the commands, run nothing
echo file=shapes.go line=3 pkg=shapes os=linux arch=amd64 dollar=$
echo SAY: hello   world 'single'
go run ../internal/gensquares -n 5 -o squares_gen.go
$ go generate ./...
file=shapes.go line=3 pkg=shapes os=linux arch=amd64 dollar=$
SAY: hello   world 'single'
$ cat shapes/squares_gen.go
// Code generated by gensquares; DO NOT EDIT.

package shapes

// Squares holds i*i for i = 0..n-1.
var Squares = [...]int{0, 1, 4, 9, 16}
$ go run .
[0 1 4 9 16] 5
```

Notice:

- `"hello   world"` stayed one argument with its spaces; `'single'` kept its quotes, because single quotes mean nothing to `go generate`.
- `-command say echo SAY:` defined an **alias** used by later directives in the same file.
- The generator lives in `internal/` so nobody imports it, and runs with `go run`, so it needs no installation.
- The generator runs `go/format.Source` so the output is gofmt-ed.

### 10.5 Variables available to commands

| Variable | Value |
| --- | --- |
| `$GOFILE` | the file name containing the directive (`shapes.go`) |
| `$GOLINE` | the line number of the directive |
| `$GOPACKAGE` | the package name (`shapes`, or `shapes_test` in an external test file) |
| `$GOARCH`, `$GOOS` | target architecture and OS |
| `$GOROOT` | the Go root of the go command that runs the generator |
| `$DOLLAR` | a literal `$` |
| `$PATH` | your `PATH`, with `$GOROOT/bin` added in front |
| `$ANYTHING` | any other environment variable, expanded by `go generate` itself (not by a shell) |

The same values are set as **environment variables** of the command, which is how `gensquares` read `GOPACKAGE`.

There is **no shell**: pipes, `&&`, `>` redirection and globbing do not work. Write `//go:generate sh -c "a | b"` if you really need a shell, but a small Go program is more portable (Windows has no `sh`).

### 10.6 Flags

| Flag | Does |
| --- | --- |
| `-n` | print commands, do not run them |
| `-x` | print commands as they run |
| `-v` | print the names of packages and files as they are processed |
| `-run regexp` | only run directives whose full text matches |
| `-skip regexp` | skip directives whose full text matches (wins over `-run`) |

```bash
$ go generate -run say ./...
SAY: hello   world 'single'
$ go generate -skip gensquares -v ./...
main.go
internal/gensquares/main.go
shapes/shapes.go
file=shapes.go line=3 pkg=shapes os=linux arch=amd64 dollar=$
SAY: hello   world 'single'
shapes/squares_gen.go
```

`go generate` also accepts build flags such as `-tags`; files excluded by build constraints are skipped.

### 10.7 The "generated" marker

A file is considered generated if it contains a line matching this regular expression **before the package clause**:

```text
^// Code generated .* DO NOT EDIT\.$
```

Tools respect it: `golint`-style linters skip such files, GitHub collapses them in pull request diffs, `gopls` warns when you edit them. Always write this line in your generators, exactly (`Code generated`, `DO NOT EDIT.` with the full stop).

### 10.8 Good practices

- **Commit generated files.** `go get` users and `go install` never run generators.
- **Check in CI that generated code is up to date**:

  ```bash
  go generate ./... && git diff --exit-code
  ```

- **Pin generator versions** with the `tool` directive (`go tool stringer`) or `go run example.com/cmd/x@v1.2.3`, so everyone generates the same output.
- **Name outputs clearly**: `*_string.go`, `*_gen.go`, `zz_generated.*.go`.
- **One directive per output**, next to the input it reads.
- Generators should be **deterministic** (sorted maps, no timestamps) so re-running them does not create diffs.

### 10.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting `go build` to run generators | Run `go generate ./...` yourself (or in a `make` target) |
| `//go:generate stringer ...` failing on a teammate's machine | Use `go tool stringer` with the tool directive |
| `>` or `|` in a directive | No shell: write a Go generator, or use `sh -c` |
| Editing a generated file | Change the input or the generator, then regenerate |
| Missing `// Code generated ... DO NOT EDIT.` | Add it exactly |
| Forgetting `$GOPACKAGE` for the package name | Read it from the environment, as `gensquares` does |

### 10.10 Practice

1. Add a fourth colour to the `stringer` example without regenerating. What does `fmt.Println` print? Regenerate and compare.
2. Change `gensquares` so the table size comes from a constant in `shapes.go` instead of a flag (hint: parse the file with `go/parser`).
3. Write a generator that embeds the current `git describe --tags` output into a `version_gen.go`. Then compare that approach with `runtime/debug.ReadBuildInfo` (see [11.7](#117-version-information-in-binaries-go-124)).

---

## 11. Publishing a module

### 11.1 Before the first release

| Step | Why |
| --- | --- |
| Choose the **module path** = where the code lives (`github.com/you/greet`), or a vanity path you control | Users fetch the code by this path. Changing it later breaks everyone |
| Pick the lowest honest `go` line (`go get go@1.24`) | It is the minimum Go your users need |
| Add a `LICENSE` file | pkg.go.dev only shows documentation for modules with a recognised open-source licence; without one, nobody may legally use the code |
| Write doc comments for the package and every exported identifier | They become the documentation on pkg.go.dev |
| Add testable examples (`func ExampleHello()`) | Shown on pkg.go.dev and checked by `go test` |
| `go mod tidy`, `go vet ./...`, `go test ./...` | A clean release |
| Put internals in `internal/` | Everything else is public API you must keep stable |

A typical layout:

```text
greet/
├── LICENSE
├── README.md
├── go.mod              module github.com/you/greet
├── go.sum
├── greet.go            package greet: the public API
├── greet_test.go
├── example_test.go     func ExampleHello()
├── internal/format/    private helpers
└── cmd/greet/main.go   optional command-line tool: go install github.com/you/greet/cmd/greet@latest
```

### 11.2 Releasing a version

```bash
git commit -am "Add Hello"
git tag v0.1.0
git push origin main v0.1.0
```

That is all the go command needs: a pushed tag. To make the version appear on the proxy and on pkg.go.dev right away, ask the proxy for it once:

```bash
GOPROXY=https://proxy.golang.org go list -m github.com/you/greet@v0.1.0
```

pkg.go.dev picks up new versions from the proxy within minutes. You can also request a page manually on pkg.go.dev.

Releases from then on:

| Release | Version |
| --- | --- |
| first public experiments | `v0.1.0`, `v0.2.0`, ... |
| a release candidate | `v1.0.0-rc.1` (not picked by `@latest`) |
| a stable API | `v1.0.0` |
| bug fixes | `v1.0.1` |
| new features | `v1.1.0` |
| breaking changes | `v2.0.0` with the `/v2` path ([1.8](#18-releasing-v2-of-your-own-module)) |

### 11.3 Published versions are forever

Once anyone fetches `v1.0.0` through the proxy, its content is cached and its hash is in the public checksum database. You cannot change it:

- Moving the tag to another commit makes every new download fail with a checksum mismatch (`SECURITY ERROR ... verifying module`).
- Deleting the repository does not delete the version from `proxy.golang.org`.

So: **never move or reuse a tag**. If a release is wrong, release a fixed version and [retract](#35-retract-withdrawing-your-own-versions) the bad one.

### 11.4 Multi-module repositories

A repository can hold several modules, each in a folder with its own `go.mod`. Tags for a module in a subfolder are **prefixed with the folder path**:

```text
repo/                        module github.com/you/repo           tags: v1.2.0
repo/tools/                  module github.com/you/repo/tools     tags: tools/v0.3.0
repo/plugins/s3/             module github.com/you/repo/plugins/s3 tags: plugins/s3/v1.0.0
repo/plugins/s3/v2/ (or major branch) module .../plugins/s3/v2    tags: plugins/s3/v2.0.0
```

- Files in a folder with its own `go.mod` belong to **that** module only; they are excluded from the parent module's zip.
- Each module is versioned and released separately. That flexibility costs coordination: prefer **one module per repository** unless parts really have different release cycles or very different dependencies.

### 11.5 What goes into the module zip

When the proxy builds the zip for a version, it includes every file in the module's folder tree **except**:

- folders containing their own `go.mod` (nested modules),
- files of vendored packages inside `vendor/` folders,
- version control folders such as `.git`,
- symbolic links and irregular files.

Limits: 500 MiB for the zip, 16 MiB for `go.mod`, 16 MiB for `LICENSE`; no two file names that differ only by case. `testdata` folders **are** included. Use the [`ignore` directive](#36-ignore-folders-the-go-command-should-skip-go-125) only to hide folders from `./...`; it does not remove them from the zip.

### 11.6 Checks before every release

```bash
go mod tidy -diff      # Go 1.23+: fails if go.mod/go.sum are not tidy, changes nothing
go vet ./...
go test -race ./...
govulncheck ./...      # go install golang.org/x/vuln/cmd/govulncheck@latest
```

`go mod tidy -diff` in practice:

```bash
$ go mod tidy -diff
diff current/go.mod tidy/go.mod
--- current/go.mod
+++ tidy/go.mod
@@ -1,5 +1,3 @@
 module example.com/pub
 
 go 1.27.5
-
-require example.com/greet v1.0.0
$ echo $?
1
```

To check you did not break the API, compare with the previous release using [`gorelease`](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) or [`apidiff`](https://pkg.go.dev/golang.org/x/exp/cmd/apidiff): they report removed or changed exported identifiers and suggest the next version number.

### 11.7 Version information in binaries (Go 1.24+)

Every Go binary records the module versions it was built from. Since **Go 1.24**, `go build` in a git checkout also stamps the **main module's version** from the git tag:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build info")
		return
	}
	fmt.Println("module:", info.Main.Path, info.Main.Version)
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" || s.Key == "vcs.modified" {
			fmt.Println(s.Key+":", s.Value[:min(len(s.Value), 7)])
		}
	}
}
```

In a git repository with the commit tagged `v1.2.3`:

```bash
$ go build -o pub . && ./pub
module: example.com/pub v1.2.3
vcs.revision: 9c66943
vcs.modified: false
$ go version -m pub
pub: go1.27.5
	path	example.com/pub
	mod	example.com/pub	v1.2.3
	build	-buildmode=exe
```

With uncommitted changes, the version gets `+dirty`:

```bash
$ echo changed > notes.txt && go build -o pub . && ./pub
module: example.com/pub v1.2.3+dirty
vcs.revision: 9c66943
vcs.modified: true
```

One commit after the tag, it becomes a pseudo-version:

```bash
$ rm notes.txt && git commit -qm more --allow-empty && go build -o pub . && ./pub
module: example.com/pub v1.2.4-0.20261214162803-1b335ce82a5e
vcs.revision: 1b335ce
vcs.modified: false
```

Without version control information (`go run`, or `-buildvcs=false`), it is `(devel)`:

```bash
$ go run .
module: example.com/pub (devel)
```

Put build output folders in `.gitignore`, or the binary itself makes the tree "dirty". This replaces most uses of `-ldflags "-X main.version=..."`.

### 11.8 Deprecating, moving and ending a module

| Situation | Do |
| --- | --- |
| Bad version released | release a fix + `retract` ([3.5](#35-retract-withdrawing-your-own-versions)) |
| Module replaced by another | `// Deprecated: use example.com/new instead.` above `module`, release a version ([3.4](#34-deprecating-a-whole-module)) |
| Repository renamed on GitHub | GitHub redirects, but the module path is still the old one; keep `module` unchanged, or publish under the new path as a new module and deprecate the old |
| v1 replaced by v2 | keep v1 working; deprecate it only when v2 is mature |

### 11.9 Release checklist

1. `go.mod`: correct path (with `/vN` for v2+), lowest honest `go` line, tidy.
2. Tests, vet, race detector, `govulncheck` pass.
3. Exported API reviewed: no accidental breaking changes (`gorelease`).
4. `LICENSE`, `README.md` with install and usage (`go get github.com/you/greet@latest`).
5. Tag `vX.Y.Z` on the exact commit, push the tag.
6. Fetch it through the proxy once; check pkg.go.dev.
7. Write release notes: what changed, minimum Go version, any retractions.

### 11.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `module greet` (no domain) for a public module | Use the full path where the code lives |
| Tagging before `go.mod` has the `/v2` path | Fix the path, tag `v2.0.1`, retract `v2.0.0` |
| Moving a tag after release | Never; release a new version |
| No `LICENSE` | Add one; pkg.go.dev hides docs without it |
| A `replace` in the published `go.mod`, expecting users to get it | Users ignore it; release the dependency fix instead |
| Huge test fixtures or binaries in the module | They are in every user's download; keep them small or in a separate module |

### 11.11 Practice

1. Publish a module to a GitHub repository of your own: tag `v0.1.0`, fetch it with `GOPROXY=https://proxy.golang.org go list -m`, find it on pkg.go.dev.
2. Release `v0.2.0` with a new function, then `v1.0.0`. Then make a breaking change and release `v2.0.0` correctly.
3. Tag a bad release on purpose, then retract it, and check `go list -m -versions` from another module.
4. Use the program from 11.7 to print the version of a binary built from a tagged commit, from a dirty tree, and from one commit after the tag.

---

## Summary

- A version is `vMAJOR.MINOR.PATCH`. Breaking changes need a new major version, and from v2 on a **new module path** ending in `/vN`, so v1 and v2 can live in one build.
- **MVS** picks, for each module, the **highest of the minimum versions** anyone requires. Builds are reproducible without a lock file, and versions change only when you run `go get`.
- The `go` line is a minimum Go version (Go 1.21+) and takes part in MVS; `toolchain` and `GOTOOLCHAIN` control automatic toolchain switching.
- `go.sum` and the checksum database guarantee that a version's content never changes.
- `replace` and `exclude` are for the main module only; `retract` and `// Deprecated:` are how authors warn every user.
- **Workspaces** (`go.work`) combine local modules for development without editing `go.mod`; always test with `GOWORK=off` too.
- **Vendoring** copies dependencies into `vendor/` for offline, reviewable builds; re-vendor after every `go.mod` change and never patch `vendor/`.
- **Private modules** need `GOPRIVATE` (and often `GONOPROXY`/`GONOSUMDB`) plus git credentials; `GOAUTH` (1.24+) handles HTTPS authentication.
- The **`tool` directive** (1.24+) pins command-line tools in `go.mod`; run them with `go tool`.
- **Build constraints** select files per OS, architecture, Go version or custom tag; every combination must compile.
- **`//go:embed`** puts files into the binary as a `string`, `[]byte` or `embed.FS`; folders skip `.` and `_` files unless you use `all:`.
- **`go generate`** runs commands from `//go:generate` comments; commit the output and mark it `// Code generated ... DO NOT EDIT.`
- **Publishing** is pushing a semver tag; published versions are immutable, so fix mistakes forward and retract.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can predict which version MVS selects for a small graph, and what a downgrade will remove.
- [ ] You can release v2 of a module, and upgrade a program from v1 to v2.
- [ ] You know when to use `replace`, a workspace, `exclude` and `retract`.
- [ ] You can configure the go command for a private Git server and a company proxy.
- [ ] You can write platform-specific files with a fallback, embed a web site, and write a code generator.
- [ ] You have solved the practice questions in each section, using the module lab.

---

[← 07.advanced-testing](../07.advanced-testing/README.md) | [↑ 02.advanced](../README.md) | [09.standard-library →](../09.standard-library/README.md)
