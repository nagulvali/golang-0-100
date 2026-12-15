# How Go works

> **Level:** Advanced · **Lessons:** 3 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27** on linux/amd64. Features that need a newer Go are marked with the version that added them. Tool output (assembly, addresses, sizes, build IDs, timings) depends on your Go version, OS and CPU, so yours will look a little different; the shape stays the same.

## Goal

Know what really happens between `go build` and a running program: how the compiler, linker and runtime fit together, why old Go code keeps compiling with new toolchains, and how `GODEBUG` and `GOEXPERIMENT` let you switch behaviour on and off. This is the foundation for every other 03.pro topic: memory, the garbage collector, the scheduler and performance work all build on it.

## Contents

- [Quick reference](#quick-reference)
  - [Go version notes for this topic](#go-version-notes-for-this-topic)
- [1. How Go compiles](#1-how-go-compiles)
  - [1.1 The big picture](#11-the-big-picture)
  - [1.2 Watch the go command work](#12-watch-the-go-command-work)
  - [1.3 Inside the compiler: seven phases](#13-inside-the-compiler-seven-phases)
  - [1.4 Seeing the compiler's decisions: `-gcflags=-m`](#14-seeing-the-compilers-decisions--gcflags-m)
  - [1.5 Seeing the machine code](#15-seeing-the-machine-code)
  - [1.6 SSA: `GOSSAFUNC`](#16-ssa-gossafunc)
  - [1.7 The linker](#17-the-linker)
  - [1.8 Build info and version stamping](#18-build-info-and-version-stamping)
  - [1.9 Cross-compilation](#19-cross-compilation)
  - [1.10 Build constraints: one package, many platforms](#110-build-constraints-one-package-many-platforms)
  - [1.11 What happens when the program starts](#111-what-happens-when-the-program-starts)
  - [1.12 The runtime is part of your program](#112-the-runtime-is-part-of-your-program)
  - [1.13 Edge cases and facts worth knowing](#113-edge-cases-and-facts-worth-knowing)
  - [1.14 Common mistakes](#114-common-mistakes)
  - [1.15 Practice](#115-practice)
- [2. The Go 1 compatibility promise](#2-the-go-1-compatibility-promise)
  - [2.1 What the promise says](#21-what-the-promise-says)
  - [2.2 The exceptions written into the promise](#22-the-exceptions-written-into-the-promise)
  - [2.3 How Go changes the language without breaking you: the `go` line](#23-how-go-changes-the-language-without-breaking-you-the-go-line)
  - [2.4 The `go` line is a minimum, and toolchains switch themselves](#24-the-go-line-is-a-minimum-and-toolchains-switch-themselves)
  - [2.5 Release cycle and support](#25-release-cycle-and-support)
  - [2.6 How the standard library evolves without breaking you](#26-how-the-standard-library-evolves-without-breaking-you)
  - [2.7 Your own modules: the same promise, by convention](#27-your-own-modules-the-same-promise-by-convention)
  - [2.8 Edge cases](#28-edge-cases)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. GODEBUG and GOEXPERIMENT](#3-godebug-and-goexperiment)
  - [3.1 Two switches, two different jobs](#31-two-switches-two-different-jobs)
  - [3.2 GODEBUG: the setting format](#32-godebug-the-setting-format)
  - [3.3 Where the default value comes from](#33-where-the-default-value-comes-from)
  - [3.4 Setting GODEBUG defaults in your program](#34-setting-godebug-defaults-in-your-program)
  - [3.5 Compatibility settings you are likely to meet](#35-compatibility-settings-you-are-likely-to-meet)
  - [3.6 Runtime debugging settings](#36-runtime-debugging-settings)
  - [3.7 Related runtime environment variables](#37-related-runtime-environment-variables)
  - [3.8 GOEXPERIMENT: choosing an implementation at build time](#38-goexperiment-choosing-an-implementation-at-build-time)
  - [3.9 Experiments in Go 1.27](#39-experiments-in-go-127)
  - [3.10 Writing code for an experiment: `goexperiment.*` build tags](#310-writing-code-for-an-experiment-goexperiment-build-tags)
  - [3.11 GODEBUG vs GOEXPERIMENT vs build tags vs flags](#311-godebug-vs-goexperiment-vs-build-tags-vs-flags)
  - [3.12 Common mistakes](#312-common-mistakes)
  - [3.13 Practice](#313-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Run or write | Since |
| --- | --- | --- |
| See every command `go build` would run | `go build -n .` (print only) or `go build -x .` (print and run) | |
| See inlining and escape decisions | `go build -gcflags=-m .` (add `-m=2` for reasons) | |
| See the assembly the compiler made | `go build -gcflags=-S .` or `go tool objdump -s 'main\.main' ./app` | |
| See every SSA pass of one function | `GOSSAFUNC=add go build .` (writes `ssa.html`) | |
| Disable optimisations and inlining (for a debugger) | `go build -gcflags='all=-N -l' .` | |
| Cross-compile | `GOOS=windows GOARCH=arm64 go build .` | |
| List every OS/arch pair | `go tool dist list` | |
| Build a fully static binary | `CGO_ENABLED=0 go build .` | |
| Make the binary smaller | `go build -ldflags='-s -w' .` (drops symbol table and DWARF) | |
| Set a variable at link time | `go build -ldflags='-X main.version=v1.2.3' .` | |
| Read what a binary was built with | `go version -m ./app` or `debug.ReadBuildInfo()` | |
| Choose a minimum Go version for a module | `go 1.27` line in `go.mod` | |
| Run with a newer toolchain automatically | `toolchain go1.27.5` in `go.mod`, `GOTOOLCHAIN=auto` | 1.21 |
| See the GODEBUG defaults a program gets | `go list -f '{{.DefaultGODEBUG}}' .` | 1.21 |
| Pin one GODEBUG setting in source | `//go:debug panicnil=1` above `package main` | 1.21 |
| Pin GODEBUG settings for the module | `godebug ( default=go1.21 \n panicnil=1 )` in `go.mod` | 1.23 |
| Change a setting for one run | `GODEBUG=gctrace=1,schedtrace=1000 ./app` | |
| Build with an experiment | `GOEXPERIMENT=simd go build .` | |
| Turn a default-on experiment off | `GOEXPERIMENT=nogreenteagc go build .` | |
| Write code only for an experiment | `//go:build goexperiment.simd` | |
| See which experiments are on | `go env GOEXPERIMENT`, `go version ./app` shows `-X:name` | |

### Go version notes for this topic

| Version | What changed |
| --- | --- |
| 1.0 | The Go 1 compatibility promise. |
| 1.5 | The toolchain is written in Go (no more C compiler). The runtime's garbage collector becomes concurrent. |
| 1.7 | The SSA back end (first on amd64), making code noticeably faster. |
| 1.10 | The build cache (`GOCACHE`). |
| 1.11 | Modules. |
| 1.17 | Register-based calling convention on amd64 (arguments passed in registers). |
| 1.18 | Generics. `go version -m` shows VCS info and build settings. |
| 1.20 | Profile-guided optimisation (preview), stable in 1.21. |
| 1.21 | `GODEBUG` defaults follow the `go` line in `go.mod`; `//go:debug` directives; the `go` line is a hard minimum; toolchain switching with `GOTOOLCHAIN`. |
| 1.22 | Per-iteration loop variables, chosen by the `go` line. |
| 1.23 | `godebug` blocks in `go.mod` and `go.work`. |
| 1.24 | `tool` directive in `go.mod`. Executables run with `go run` and `go tool` are cached. |
| 1.25 | DWARF 5 debug info (opt out with `GOEXPERIMENT=nodwarf5`). Fixed a compiler bug that delayed nil checks. More slices allocated on the stack. |
| 1.26 | Green Tea GC on by default (`GOEXPERIMENT=nogreenteagc` to opt out). Revamped `go fix`. `go mod init` writes a `go` line one version lower than the toolchain. |
| 1.27 | Generic methods. Size-specialised allocation (`GOEXPERIMENT=nosizespecializedmalloc` to opt out). `encoding/json/v2` on by default (`GOEXPERIMENT=nojsonv2`). Removed GODEBUG settings are accepted in `go.mod` and `//go:debug` if they ask for the final default. |

---

## 1. How Go compiles

### 1.1 The big picture

Go is a **compiled** language: `go build` turns your source code into a single native **executable file** for one operating system and one CPU architecture. There is no virtual machine and no interpreter. When you run the file, the CPU executes machine code directly.

But a Go executable contains more than your code. It also contains the **Go runtime**: a library, written mostly in Go, that is linked into every program. The runtime gives you goroutines, the scheduler, channels, maps, the garbage collector, stack growth and panics.

```text
 your .go files ──┐
 imported packages├──► go command ──► compile (per package) ──► link ──► one executable
 runtime package ─┘                     (.a archives)                    ┌─────────────────────┐
                                                                         │ your code            │
                                                                         │ standard library code│
                                                                         │ runtime (GC, sched)  │
                                                                         │ type info, pclntab   │
                                                                         └─────────────────────┘
```

| Piece | What it is | Where it lives |
| --- | --- | --- |
| **go command** | The build driver: finds packages, decides what to rebuild, runs the tools, caches results | `go` |
| **compiler** (`gc`) | Turns **one package** of `.go` files into an object archive (`.a`) | `go tool compile` |
| **assembler** | Turns Go assembly files (`.s`) into object code (used by the runtime, crypto, math) | `go tool asm` |
| **linker** | Joins all the archives into one executable, lays out memory, writes metadata | `go tool link` |
| **cgo** | Generates glue when a package does `import "C"` | `go tool cgo` |
| **runtime** | The package `runtime`, linked into every binary | `$GOROOT/src/runtime` |

> "gc" here means **Go compiler**, not garbage collector. The other Go compiler is `gccgo`, which few people use today.

### 1.2 Watch the go command work

Take a tiny program:

```go
package main

import "fmt"

func add(a, b int) int { return a + b }

func main() {
	fmt.Println(add(2, 3))
}
```

Output:

```text
5
```

`go build -n` prints every command it would run, without running them. Shortened, it looks like this:

```bash
go build -n .
```

```text
mkdir -p $WORK/b001/
cat >$WORK/b001/importcfg << 'EOF' # internal
# import config
packagefile fmt=/root/.cache/go-build/a9/a90b...-d
packagefile runtime=/root/.cache/go-build/c6/c675...-d
EOF
cd /tmp/w/hello
/opt/go127/pkg/tool/linux_amd64/compile -o $WORK/b001/_pkg_.a -trimpath "$WORK/b001=>" -p main -lang=go1.27 -complete -buildid ... -goversion go1.27.5 -c=4 -nolocalimports -importcfg $WORK/b001/importcfg -pack ./main.go
cat >$WORK/b001/importcfg.link << 'EOF' # internal
packagefile example.com/hello=$WORK/b001/_pkg_.a
packagefile fmt=/root/.cache/go-build/a9/a90b...-d
packagefile runtime=/root/.cache/go-build/c6/c675...-d
packagefile errors=...
... (about 60 packages: everything fmt and runtime need)
EOF
/opt/go127/pkg/tool/linux_amd64/link -o $WORK/b001/exe/a.out -importcfg $WORK/b001/importcfg.link -buildmode=exe ... $WORK/b001/_pkg_.a
mv $WORK/b001/exe/a.out hello
```

What this tells you:

1. **The unit of compilation is the package**, not the file. All `.go` files of `main` go to one `compile` call.
2. The compiler only needs the **export data** of the packages you import directly (`fmt`, `runtime`), listed in `importcfg`. It never re-reads their source.
3. `fmt` and `runtime` were **not compiled again**. They came from the **build cache** (`go env GOCACHE`, here `/root/.cache/go-build`). Each cache entry is keyed by a hash of its inputs: source, flags, Go version, dependencies. Change any input and the hash changes.
4. The linker gets the **whole dependency graph** (about 60 packages for a hello-world with `fmt`) and writes one file.
5. `-lang=go1.27` comes from the `go` line in `go.mod`. It decides which **language features** the compiler accepts for this module (section 2).
6. `-c=4` lets the compiler use 4 goroutines to compile functions of this package in parallel. The go command also compiles independent packages in parallel.

Useful flags of `go build` itself:

| Flag | Effect |
| --- | --- |
| `-n` | Print the commands, do not run them |
| `-x` | Print the commands and run them |
| `-a` | Rebuild everything, ignoring the cache |
| `-work` | Keep the temporary `$WORK` directory and print where it is |
| `-o path` | Output file or directory |
| `-v` | Print package names as they are compiled |
| `-trimpath` | Remove your local file system paths from the binary (reproducible builds, no leaked home directory) |
| `-race` | Build with the race detector |
| `-gcflags='...'` | Flags for the compiler (`all=` prefix applies them to every package, not just the ones on the command line) |
| `-ldflags='...'` | Flags for the linker |
| `-tags a,b` | Extra build tags |
| `-pgo=file` | Profile-guided optimisation (default `auto`: uses `default.pgo` in the main package) |

`go run .` is just `go build` into a temporary directory followed by running the result. `go test` builds a special test binary from your package plus its `_test.go` files, then runs it.

### 1.3 Inside the compiler: seven phases

The compiler (`cmd/compile`) works one package at a time and goes through these phases:

```text
source ─► 1. parse ─► 2. type-check ─► 3. IR ("noding") ─► 4. middle end ─► 5. walk ─► 6. SSA ─► 7. machine code ─► .a file
             syntax      types2          unified IR         inline,          order,      generic     lower, regalloc,     object code
             trees                                          devirtualize,    desugar     passes      stack frames,        + export data
                                                            escape analysis                          liveness maps
```

| # | Phase | What happens | You can see it with |
| --- | --- | --- | --- |
| 1 | **Parsing** | Source is split into tokens and parsed into a syntax tree per file. Syntax errors come from here. | `go vet`, `gofmt -e` |
| 2 | **Type checking** | Every name is resolved, every expression gets a type, generic code is checked against its constraints. Most compile errors come from here. | the error messages |
| 3 | **IR construction** | The checked code is converted to the compiler's internal representation ("noding", using "unified IR", which is also the format used to export function bodies for inlining in other packages). | |
| 4 | **Middle end** | Dead code elimination, **devirtualisation** (turning an interface call into a direct call when the concrete type is known), **inlining** (copying small function bodies into the caller), **escape analysis** (deciding stack or heap, see [02.memory](../02.memory/README.md)). | `-gcflags=-m` |
| 5 | **Walk** | Complex statements are split into simple ones with temporaries, in the order of evaluation the spec requires. High-level constructs are lowered: a `switch` becomes a binary search or a jump table, map and channel operations become **calls into the runtime** (`m[k]` becomes a call to the map lookup code). | `-gcflags=-S` shows the calls |
| 6 | **Generic SSA** | Code is converted to **Static Single Assignment** form (every value assigned once), and about 30 machine-independent passes run: constant folding, common subexpression elimination, dead code elimination, nil-check elimination, **bounds-check elimination** (`prove`), branch elimination... Intrinsics (functions the compiler replaces with a single instruction, like `math/bits.TrailingZeros`) are applied here. | `GOSSAFUNC=f go build` |
| 7 | **Machine code** | `lower` rewrites generic operations into instructions of the target CPU, then register allocation, stack frame layout and **pointer liveness maps** (which stack slots hold live pointers at each point where the GC may look). The result is assembled into object code. | `-gcflags=-S`, `go tool objdump` |

Besides object code, the compiler writes **export data** for packages that import this one: the types of exported names, the bodies of functions small enough to inline, generic function bodies (so other packages can instantiate them), and a summary of escape analysis for each function's parameters. That is why inlining and escape analysis work **across packages**.

### 1.4 Seeing the compiler's decisions: `-gcflags=-m`

`-m` prints optimisation decisions: what was inlined and what escapes to the heap.

```bash
go build -gcflags=-m .
```

```text
# example.com/hello
./main.go:5:6: can inline add
./main.go:8:17: inlining call to add
./main.go:8:13: inlining call to fmt.Println
./main.go:8:13: ... argument does not escape
./main.go:8:17: ~r0 escapes to heap
```

Read it line by line:

- `can inline add`: `add` is small enough (its "cost" is under the budget of 80 nodes).
- `inlining call to add`: at the call site, the body of `add` was copied in. There is no call any more.
- `inlining call to fmt.Println`: `Println` itself is a tiny wrapper around `Fprintln`, so it was inlined too.
- `~r0 escapes to heap`: the result of `add` (`~r0` is the compiler's name for an unnamed result) is put into an `any` for `Println`, and that value escapes. Section 2 of [02.memory](../02.memory/README.md) explains why.

`-m=2` (or `-m -m`) adds the reasons:

```text
./main.go:5:6: can inline add with cost 4 as: func(int, int) int { return a + b }
./main.go:7:6: cannot inline main: function too complex: cost 85 exceeds budget 80
```

More compiler flags you will use:

| `-gcflags=` value | Meaning |
| --- | --- |
| `-m` / `-m=2` | Inlining and escape decisions (more detail with 2) |
| `-l` | Disable inlining (`-l=4` makes it more aggressive; not for production) |
| `-N` | Disable optimisations (for debuggers such as Delve) |
| `-S` | Print assembly |
| `-d=ssa/check_bce/debug=1` | Report every bounds check left in the code |
| `-d=checkptr` | Check `unsafe.Pointer` rules at run time (on by default with `-race`) |
| `all=-N -l` | Apply to every package, including dependencies |

### 1.5 Seeing the machine code

Disassemble the compiled `main.main` with `go tool objdump`:

```bash
go build -o hello . && go tool objdump -s 'main.main' hello
```

```text
TEXT main.main(SB) /tmp/w/hello/main.go
  main.go:7   CMPQ SP, 0x10(R14)        ; is there enough stack left?
  main.go:7   JBE 0x499e94              ; no: jump to runtime.morestack (grow the stack)
  main.go:7   PUSHQ BP
  main.go:7   MOVQ SP, BP
  main.go:7   SUBQ $0x38, SP            ; reserve this function's stack frame
  main.go:8   MOVUPS X15, 0x28(SP)
  main.go:8   MOVL $0x5, AX             ; add(2, 3) was inlined AND folded to the constant 5
  main.go:8   CALL runtime.convT64(SB)  ; put the int 5 into an interface (heap-allocates it)
  ...
```

(The comments after `;` are added for this lesson.) Four things to notice, each explained in a later topic:

1. **Every function starts with a stack check** (`CMPQ SP, 0x10(R14)`). Register `R14` holds the current goroutine on amd64; `0x10(R14)` is its stack limit. If the stack is too small, the function calls `runtime.morestack`, which **copies the goroutine's stack to a bigger one** ([04.scheduler, goroutine stacks](../04.scheduler/README.md#3-goroutine-stacks)). Tiny leaf functions are marked `NOSPLIT` and skip this check.
2. **Inlining plus constant folding** removed `add` completely: the compiler computed `2 + 3` at compile time.
3. Putting a non-constant-pointer value into an `any` calls a runtime helper like `convT64`, which may allocate ([02.memory](../02.memory/README.md#2-memory-layout-of-builtins)).
4. The same check at every function entry is also a **preemption point**: the scheduler can ask a goroutine to stop by making the check fail ([04.scheduler](../04.scheduler/README.md#2-preemption-and-work-stealing)).

`-gcflags=-S` prints the same code during compilation, in Go's own assembly syntax. Here is a function that is not inlined (`//go:noinline` forbids it):

```go
//go:noinline
func add2(a, b int) int { return a + b }
```

```text
main.add2 STEXT nosplit size=4 args=0x10 locals=0x0
	TEXT	main.add2(SB), NOSPLIT|NOFRAME|ABIInternal, $0-16
	ADDQ	BX, AX
	RET
```

The arguments arrive in registers `AX` and `BX`, the result leaves in `AX`. This is Go's **register-based calling convention** (`ABIInternal`, since Go 1.17 on amd64). The function needs no stack frame (`NOFRAME`) and no stack check (`NOSPLIT`).

### 1.6 SSA: `GOSSAFUNC`

To see every compiler pass for one function, set `GOSSAFUNC` to its name:

```bash
GOSSAFUNC=add go build .
# dumped SSA for add,1 to ./ssa.html
```

Open `ssa.html` in a browser. Each column is one stage: the source, the AST, the first SSA form, then every pass (`opt`, `generic cse`, `prove`, `lower`, `regalloc`, ...), and the final assembly (`genssa`). Click a value to highlight it in every column. It is the best way to answer "why did the compiler do that?". For a method, use `GOSSAFUNC='(*T).Method'`; for a generic function, `GOSSAFUNC='Map[go.shape.int]'`.

### 1.7 The linker

The linker (`cmd/link`) takes the archives of every package in the program and:

1. **Starts from `main.main` and the runtime entry points**, and keeps only the functions, types and data that are reachable. Unused functions from imported packages are dropped (dead code elimination). Using `reflect.Value.Method` / `MethodByName` with a non-constant name disables part of this for methods, which can make binaries much bigger.
2. **Lays out the sections** of the file: `.text` (code), `.rodata` (constants, type descriptors), `.data` (initialised globals), `.bss` (zeroed globals), `.gopclntab` (see below).
3. **Resolves symbols** and patches addresses.
4. Writes the **pclntab** ("PC line table"): for every instruction address, the function, file and line, the stack frame size and where the pointer maps are. The runtime needs it at run time for stack traces, `panic` messages, stack growth (to find pointers to fix) and the GC (to find pointers on stacks). This is why stripped Go binaries still print file and line numbers in panics.
5. Writes **build info**: module path, dependency versions, build settings (`go version -m` reads it).
6. Writes **DWARF** debug information for debuggers (DWARF 5 since Go 1.25).

By default a Go binary on Linux with no cgo is **statically linked**: it needs no shared libraries at all, which is why you can copy it into an empty (`scratch`) container image.

```bash
file hello
# hello: ELF 64-bit LSB executable, x86-64, ..., statically linked, Go BuildID=..., with debug_info, not stripped
ls -l hello                                  # 2342153 bytes
go build -ldflags='-s -w' -o hello-sw . && ls -l hello-sw   # 1511584 bytes
```

| `-ldflags=` value | Effect |
| --- | --- |
| `-s` | Omit the symbol table |
| `-w` | Omit DWARF debug info (debuggers stop working well; panics still show file:line thanks to pclntab) |
| `-X importpath.name=value` | Set a **string variable** (not a constant) at link time |
| `-linkmode=external` | Use the system linker (needed for some cgo setups) |
| `-extldflags '-static'` | Flags for the external linker, e.g. a static cgo binary |
| `-buildid=` | Set the build ID (empty for reproducible builds) |

Two edge cases of `-X`: it only works on **package-level `string` variables** that are not initialised by a function call (`var version = "dev"` works, `var version = getVersion()` silently does not), and you must use the full import path (`main.version` for the main package, `example.com/app/internal/build.Version` otherwise). Misspelled names are silently ignored.

### 1.8 Build info and version stamping

Every binary carries build information. A program can read its own:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

var version = "dev" // replaced at link time with -X main.version=...

func main() {
	fmt.Println("version:", version)
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return // built without module support
	}
	fmt.Println("go:     ", info.GoVersion)
	fmt.Println("module: ", info.Main.Path)
	for _, s := range info.Settings {
		switch s.Key {
		case "GOOS", "GOARCH", "CGO_ENABLED", "-ldflags":
			fmt.Printf("  %s=%s\n", s.Key, s.Value)
		}
	}
}
```

<!-- run: go mod edit -module example.com/app && CGO_ENABLED=0 go run -ldflags="-X main.version=v1.4.2" . -->
Output of `CGO_ENABLED=0 go run -ldflags="-X main.version=v1.4.2" .` in module `example.com/app`:

```text
version: v1.4.2
go:      go1.27.5
module:  example.com/app
  -ldflags=-X main.version=v1.4.2
  CGO_ENABLED=0
  GOARCH=amd64
  GOOS=linux
```

From outside, `go version -m ./app` prints the same information. When you build inside a Git repository, the settings also include `vcs.revision`, `vcs.time` and `vcs.modified` (turn off with `-buildvcs=false`), and since Go 1.24 `info.Main.Version` is set from the Git tag (for example `v1.4.2` or `v1.4.3-0.20261201...+dirty`), so you often do not need `-X` at all.

### 1.9 Cross-compilation

The Go toolchain can build for any supported target from any machine. You only set two environment variables:

```bash
GOOS=windows GOARCH=arm64 go build -o app.exe .   # PE32+ executable, Aarch64, for MS Windows
GOOS=darwin  GOARCH=arm64 go build -o app-mac .   # Mach-O 64-bit arm64 executable
GOOS=linux   GOARCH=386   go build -o app-386 .   # 32-bit x86
go tool dist list | wc -l                         # 47 targets in Go 1.27
```

| Variable | Examples | Notes |
| --- | --- | --- |
| `GOOS` | `linux`, `darwin`, `windows`, `freebsd`, `android`, `ios`, `js`, `wasip1` | target operating system |
| `GOARCH` | `amd64`, `arm64`, `386`, `arm`, `riscv64`, `ppc64le`, `s390x`, `loong64`, `wasm` | target CPU |
| `GOAMD64` | `v1` (default), `v2`, `v3`, `v4` | minimum x86-64 level; `v3` allows AVX2 etc. and can be faster, but the binary will not start on older CPUs |
| `GOARM64` | `v8.0` (default) ... `v9.5` | same idea for arm64 |
| `GOARM` | `5`, `6`, `7` | 32-bit ARM floating point |
| `CGO_ENABLED` | `0` or `1` | cgo is **turned off automatically** when cross-compiling unless you set it and provide a C cross-compiler (`CC`) |

Cross-compilation is easy because the compiler, assembler and linker are all written in Go and support every target, and the standard library does not depend on the system C library (on most platforms it calls the kernel directly; on macOS, Windows and some BSDs it calls system libraries in a controlled way).

### 1.10 Build constraints: one package, many platforms

The go command decides **which files belong to a package** before compiling:

1. **File name suffixes**: `file_linux.go`, `file_windows.go`, `file_arm64.go`, `file_linux_arm64.go` are only used for that `GOOS`/`GOARCH`. `_test.go` files are only used by `go test`.
2. **`//go:build` lines** at the top of a file, before `package`, followed by a blank line:

```go
//go:build linux && (amd64 || arm64) && !purego

package fastpath
```

Tags you can use: `GOOS` and `GOARCH` values, `unix`, `cgo`, `go1.N` (the toolchain is at least Go 1.N), `goexperiment.name` (section 3), `race`, `purego` (by convention: no assembly), and any custom tag you pass with `-tags`. Files whose names start with `_` or `.` are ignored, and so is any directory named `testdata`.

Build constraints are covered in depth in [02.advanced/08.modules-in-depth](../../02.advanced/08.modules-in-depth/README.md).

### 1.11 What happens when the program starts

The entry point of a Go binary is **not** `main.main`. It is the runtime's assembly entry (`_rt0_amd64_linux` on Linux amd64). Startup goes like this:

```text
OS starts process
  └─► runtime entry (assembly)
        ├─ set up g0 (the scheduler's own goroutine) and m0 (the first OS thread)
        ├─ check CPU features, read GODEBUG, GOGC, GOMEMLIMIT, GOMAXPROCS
        ├─ initialise the memory allocator and the GC
        ├─ create the Ps (GOMAXPROCS of them)
        └─ create the main goroutine, start the scheduler
              └─► runtime.main
                    ├─ start sysmon (a monitoring thread, no P)
                    ├─ run package initialisation: runtime first, then every package
                    │   in dependency order, each: package-level vars, then init() funcs
                    ├─ main.main()        ◄── your code
                    └─ exit(0) when main.main returns (other goroutines are not waited for)
```

Package initialisation order matters for edge cases:

```go
package main

import "fmt"

var a = b + 1 // depends on b, so b is initialised first
var b = f("b")
var c = f("c")

func f(name string) int {
	fmt.Println("init var", name)
	return 10
}

func init() { fmt.Println("init() #1, a =", a) }
func init() { fmt.Println("init() #2") }

func main() { fmt.Println("main") }
```

Output:

```text
init var b
init var c
init() #1, a = 11
init() #2
main
```

The rules:

- A package is initialised **once**, after all the packages it imports.
- Package-level variables are initialised in **dependency order**, and otherwise in the order they appear (`a` needs `b`, so `b` goes first; `c` comes after).
- Then every `init` function runs, in the order they appear in the files, and files are presented to the compiler in file-name order. A package can have many `init` functions; you cannot call them yourself.
- Everything runs in **one goroutine**, sequentially. An `init` may start goroutines, but `main.main` does not wait for them.
- Since Go 1.21 the order between packages is fully defined: packages are sorted by import path and initialised in dependency order.

`GODEBUG=inittrace=1` shows how long each package's initialisation took and how much it allocated (run the built binary, not `go run`, or you also see the go command's own trace):

```text
init internal/bytealg @0 ms, 0 ms clock, 0 bytes, 0 allocs
init runtime @0.013 ms, 0.033 ms clock, 0 bytes, 0 allocs
init errors @0.27 ms, 0 ms clock, 0 bytes, 0 allocs
init syscall @0.31 ms, 0.008 ms clock, 3328 bytes, 5 allocs
init os @0.32 ms, 0.007 ms clock, 416 bytes, 9 allocs
...
```

This is how you find a dependency that makes your CLI slow to start.

### 1.12 The runtime is part of your program

Because the runtime is linked in, many things that look like "language features" are actually calls into it:

| You write | The compiled code calls |
| --- | --- |
| `go f()` | `runtime.newproc` |
| `make(chan T, n)`, `ch <- v`, `<-ch` | `runtime.makechan`, `runtime.chansend1`, `runtime.chanrecv1` |
| `select { ... }` | `runtime.selectgo` |
| `m[k]`, `m[k] = v`, `delete(m, k)` | functions in `internal/runtime/maps` |
| `new(T)` / `&T{}` that escapes | `runtime.newobject` / `runtime.mallocgc` |
| `append` past capacity | `runtime.growslice` |
| `s1 + s2` | `runtime.concatstring2` |
| `any(x)` for a non-pointer `x` | `runtime.convT64`, `runtime.convTstring`, ... |
| `x.(T)`, type switch | type comparisons, `runtime.assertE2I` for interface targets |
| `panic`, `recover`, `defer` | `runtime.gopanic`, `runtime.gorecover`, open-coded defers or `runtime.deferproc` |
| writing a pointer into the heap while the GC is marking | the **write barrier** (`runtime.gcWriteBarrier`) |
| any function entry | the stack check, `runtime.morestack` |

You can see these calls in the `-S` output. This also explains costs: a map lookup is a function call plus hashing; a channel send takes a lock; boxing an `int` into an `any` may allocate.

### 1.13 Edge cases and facts worth knowing

- **Compiling is fast on purpose**: no header files, imports are explicit and cycles between packages are forbidden, unused imports are errors, and each package's export data is compact. Cycles are forbidden partly so that packages can be compiled independently in dependency order.
- **An unused variable or import is a compile error**, not a warning. Use `_ = x` or a blank import (`import _ "image/png"`) when you mean it.
- **Generics are compiled with "GC shape stenciling"**: one copy of the code per *shape* (all pointer types share one shape, `int` and `type MyInt int` share one), plus a hidden dictionary argument with type information. So generic code over pointer types does not duplicate code, but calls through type parameters can be slower than hand-written code.
- **Function literal names** (closures) are `main.main.func1`, `main.main.func1.1`, ... Since Go 1.27 the name no longer depends on inlining, and identical closures may share code. Never compare function pointers.
- **`go build` of a non-main package** compiles it and throws the result away (it only checks that it builds). Use `go build ./...` in CI for exactly that.
- **`-trimpath`** is needed for reproducible builds; without it, your local directory appears in the binary's file paths.
- **Reproducible builds**: since Go 1.21 the toolchain itself is perfectly reproducible, and the same source, same Go version, same flags and `-trimpath` give a bit-for-bit identical binary on any machine.
- **Changing only a comment** still changes the build cache key of that package, but downstream packages whose export data did not change are not recompiled (the go command compares export data hashes).
- **`go vet` runs automatically** as part of `go test` (a subset of checks), so some mistakes fail `go test` before any test runs.

### 1.14 Common mistakes

| Mistake | Fix |
| --- | --- |
| Thinking Go has a VM or JIT | It compiles ahead of time to native code; the runtime is a linked library |
| Benchmarking with `-gcflags=-N -l` left on | Those flags disable optimisation; only use them for debugging |
| Expecting `-X` to change a `const` or an `int` | Only package-level `string` variables, set to a constant or nothing |
| Cross-compiling a cgo program and getting a binary without the cgo parts | `CGO_ENABLED` defaults to 0 when cross-compiling; set it and a cross `CC`, or avoid cgo |
| Building with `GOAMD64=v3` and shipping to old servers | The binary crashes with "illegal instruction" or refuses to start; use `v1`/`v2` unless you control the hardware |
| Stripping with `-s -w` and then wondering why Delve shows nothing | Keep an unstripped build for debugging |
| Assuming `init` order across files is by importance | It is by file name, then position; do not depend on it, keep `init` small |
| Doing heavy work (network, big allocations) in `init` | It slows down every start, including tests and CLI `--help`. Initialise lazily with `sync.OnceValue` |
| Reading `-m` output as "everything that allocates" | It shows compile-time decisions only; measure real allocations with benchmarks (`-benchmem`) or `testing.AllocsPerRun` |

### 1.15 Practice

1. Run `go build -x` on a small program twice. Why does the second run print almost nothing? Now change one line and run it again.
2. Use `-gcflags=-m=2` to find a function in your own code that is *not* inlined. What is its cost? Make it inlinable and check again.
3. Write a function that sums a slice with an index loop. Use `-gcflags=-d=ssa/check_bce/debug=1` to see the bounds checks, then remove them (hint: `_ = s[len(s)-1]` or ranging).
4. Build the same program for `linux/amd64`, `windows/amd64` and `darwin/arm64` and compare the sizes. Then build with `-ldflags='-s -w'` and `-trimpath` and compare again.
5. Add a `version` variable to a CLI, set it with `-X`, and also print `debug.ReadBuildInfo().Main.Version`. Build it inside a Git repo with a tag and see which one you need.
6. Open `GOSSAFUNC` output for a function with a `switch` on 8 integer cases. Find the pass where it becomes a jump table or binary search.
7. Write a package with three `init` functions spread over two files named `b.go` and `a.go`. Predict the order, then check.

---

## 2. The Go 1 compatibility promise

### 2.1 What the promise says

When Go 1.0 was released in March 2012, the Go team published a short document, [*Go 1 and the Future of Go Programs*](https://go.dev/doc/go1compat). Its core sentence:

> It is intended that programs written to the Go 1 specification will continue to compile and run correctly, unchanged, over the lifetime of that specification.

In practice: code that compiled with Go 1.0 still compiles with Go 1.27, and it does the same thing. This is one of the main reasons companies choose Go: upgrading the toolchain is normally a non-event, and every upgrade gives you a faster compiler, faster GC and better standard library for free.

The promise covers:

| Covered | Not covered |
| --- | --- |
| The **language** as defined by the spec | Packages under `golang.org/x/...` (they have their own policies) |
| The **standard library** API: exported names keep their signatures and meaning | Anything named `internal`, `vendor`, or behind `unsafe` |
| Source code compatibility | **Binary** compatibility: you must recompile with each release |
| | Exact **performance** (it may get faster or, rarely, slower) |
| | The **tools'** flags and output formats (`go vet` checks, `gctrace` format, compiler error text) |
| | Behaviour that the documentation leaves unspecified: map iteration order, goroutine scheduling order, `select` choice, the exact capacity `append` chooses, `fmt` output of unexported pointer details |

### 2.2 The exceptions written into the promise

The original document lists cases where a change may still break a program. They are worth knowing because they happen:

1. **Security.** If a security problem in the spec or library can only be fixed by breaking compatibility, it will be broken. Example: `crypto/tls` disabling old protocol versions and cipher suites by default.
2. **Unspecified behaviour.** If your program depends on something the spec does not promise, it can change. Example: Go 1.0 made **map iteration order random on purpose** so that nobody would depend on it; Go 1.24 replaced the whole map implementation (Swiss tables) without breaking anyone who followed the spec.
3. **Specification errors.** If the spec itself is inconsistent or wrong, fixing it may change programs.
4. **Bugs.** If the compiler or library does not do what the spec or docs say, fixing the bug may change programs that relied on it. Example: Go 1.25 fixed a compiler bug (present since 1.21) that **delayed nil pointer checks**. A program that used `f.Name()` before checking `err` from `os.Open` used to "work" and now correctly panics.
5. **Struct literals and embedding.** Adding a field or method to a standard library type is allowed. That can break code that uses **unkeyed struct literals** (`image.Point{1, 2}` is fine for `Point`, but for library types that may grow, always use keys) or that embeds two types that suddenly both have a method with the same name.
6. **Dot imports** (`import . "pkg"`): a new name added to `pkg` can collide with one of yours.
7. **Unsafe.** Code using `unsafe` may break; that is the whole point of the name.

### 2.3 How Go changes the language without breaking you: the `go` line

The language has changed a lot since 1.0 (generics, `for range` over integers and functions, per-iteration loop variables...). New features are added in a backwards compatible way, and since Go 1.21 **the `go` line in `go.mod` controls the language version** of that module:

```text
module example.com/app

go 1.22
```

The `go` line means "this module needs at least Go 1.22, and its code is written for Go 1.22 semantics". The compiler gets `-lang=go1.22` for every package of that module (you saw `-lang=go1.27` in section 1.2):

- **New syntax is rejected** if the `go` line is too old. Using `for i := range 10` with `go 1.21` fails: `cannot range over 10 (untyped int constant): requires go1.22 or later (-lang was set to go1.21; check go.mod)`.
- **Changed semantics follow the `go` line.** The one big example is the loop variable change in Go 1.22: with `go 1.21` or older, a `for` loop has one variable shared by all iterations; with `go 1.22` or newer, each iteration has its own.

Each module in your build keeps its own semantics: a dependency with `go 1.20` still gets the old loop behaviour, even when your module says `go 1.27`. A single file can also lower (or raise, within the module's toolchain) its version with a build constraint such as `//go:build go1.21`.

A demonstration. One program, two `go` lines:

```go
package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Printf("recovered: %v (%T)\n", r, r)
	}()
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()
	panic(nil)
}
```

<!-- run: sed -i 's/^go .*/go 1.20/' go.mod && go run . && sed -i 's/^go .*/go 1.22/' go.mod && echo ---- && go run . -->
Output with `go 1.20` in `go.mod`, then with `go 1.22` (same toolchain, Go 1.27):

```text
3 3 3 
recovered: <nil> (<nil>)
----
0 1 2 
recovered: runtime error: panic called with nil argument (*runtime.PanicNilError)
```

Two behaviours changed, both chosen by the `go` line:

1. **Loop variables** (language change, Go 1.22): old code shares one `i`, so all closures print 3.
2. **`panic(nil)`** (runtime change, Go 1.21): it used to make `recover()` return `nil`, which looks exactly like "no panic". Since 1.21 it panics with a `*runtime.PanicNilError`. This one is controlled by a **GODEBUG setting**, `panicnil`, whose default comes from the `go` line (section 3).

### 2.4 The `go` line is a minimum, and toolchains switch themselves

Since Go 1.21:

- The `go` line is a **hard minimum**. A Go 1.27 toolchain refuses to build a module that says `go 1.29`:

```bash
GOTOOLCHAIN=local go run .
# go: go.mod requires go >= 1.29 (running go 1.27.5; GOTOOLCHAIN=local)
```

- With the default `GOTOOLCHAIN=auto`, the go command instead **downloads and runs the newer toolchain** it needs (from the module proxy, verified by the checksum database), then runs your command with it. A `toolchain go1.27.5` line in `go.mod` says "prefer at least this toolchain when working in this module"; it never lowers the version.
- Go versions are written `1.21.0` for the first release of 1.21 (`1.21` alone is the *language* version, older than any release of 1.21), `1.21rc1` for release candidates.

| `GOTOOLCHAIN` value | Meaning |
| --- | --- |
| `auto` (default) | Use the local toolchain unless `go.mod`/`go.work` needs a newer one; then switch |
| `local` | Always use the installed toolchain; fail if it is too old |
| `go1.27.5` | Always use exactly that version (downloading it if needed) |
| `go1.27.5+auto` | Use that version, or a newer one if `go.mod` needs it |
| `path` / `go1.27.5+path` | Like `auto`/`+auto`, but look for the toolchain on `PATH` instead of downloading |

Useful commands:

```bash
go get go@1.27.0          # raise the module's go line (and update dependencies' needs)
go get toolchain@go1.27.5 # set the toolchain line
go get go@none            # not allowed: the go line is required
go mod tidy               # keeps go and toolchain consistent with dependencies
```

If a dependency requires a newer Go than your `go` line, `go get` raises your `go` line for you, because your module can only be built by toolchains that also satisfy every dependency.

Since Go 1.26, `go mod init` writes a `go` line **one version older** than the toolchain (Go 1.27 writes `go 1.26.0`), so new modules work with both supported releases by default.

### 2.5 Release cycle and support

- A **major release** comes out every six months: February (1.24, 1.26, ...) and August (1.25, 1.27, ...).
- Each major release gets **minor releases** (1.27.1, 1.27.2, ...) with security fixes and critical bug fixes. They never add features.
- The Go team supports the **two most recent major releases**. When Go 1.27 came out (August 2026), Go 1.25 stopped getting security fixes. Plan to upgrade at least once a year.
- New features often start behind a `GOEXPERIMENT` in one release and become the default in the next (section 3).
- The [release notes](https://go.dev/doc/devel/release) list every change that might affect you. Read them before upgrading; search for "GODEBUG".

### 2.6 How the standard library evolves without breaking you

When the library needs a better API, the old one stays:

- **New functions next to old ones**: `strings.Cut` (1.18) next to `strings.Index`; `errors.Join` (1.20); `slices` and `maps` (1.21) next to `sort`.
- **Deprecation, not removal**: a `// Deprecated:` comment tells tools (`staticcheck`, `gopls`) to warn, but the code keeps working. `io/ioutil` has been deprecated since 1.16 and still compiles.
- **Version 2 packages**: `math/rand/v2` (1.22) next to `math/rand`; `encoding/json/v2` (on by default in Go 1.27) next to `encoding/json`. Both stay available forever.
- **Behaviour changes behind GODEBUG**: when a fix changes behaviour that existing programs might depend on, there is a GODEBUG setting to get the old behaviour back (section 3), and the default follows your `go` line.
- **`go fix` modernizers** (revamped in Go 1.26) rewrite your code to newer idioms automatically; `//go:fix inline` lets library authors ship automatic migrations from an old function to a new one.

### 2.7 Your own modules: the same promise, by convention

The Go 1 promise covers Go itself. For your own modules, **semantic import versioning** applies the same idea: within a major version (`v1.x.y`), do not break users; a breaking change needs a new major version with a new import path (`example.com/lib/v2`). See [02.advanced/08.modules-in-depth](../../02.advanced/08.modules-in-depth/README.md#1-semver-and-v2-paths).

Habits that keep *your* APIs compatible, copied from the standard library:

- Return structs as pointers and let callers use keyed literals, so you can add fields.
- Accept an options struct or functional options instead of adding parameters.
- Do not export interfaces that users are meant to implement if you plan to add methods (adding a method breaks every implementation).
- Document what is unspecified (ordering, exact error text) so that nobody depends on it.

### 2.8 Edge cases

- **Error strings are not part of the API.** Compare errors with `errors.Is`/`errors.As`, never with `err.Error() == "..."`. The text can change in any release.
- **Map order, `select` choice, goroutine order** are deliberately unpredictable. Tests that pass "by luck" break on a new release.
- **`go vet` gets stricter.** New checks can make `go test` fail after an upgrade (`go test` runs a subset of vet). Go 1.27 added the `stdversion` check to the `go test` set: it reports using a standard library symbol newer than your `go` line.
- **Compiler bug fixes can expose your bugs**: the Go 1.25 nil-check fix, or race-detector improvements, can make a long-broken program finally fail.
- **Dependencies have their own `go` lines.** Upgrading the toolchain does not change their semantics; raising *your* `go` line does not change theirs either.
- **The `go` line of a dependency can force your `go` line up** (`go get` does it automatically), which can change *your* semantics (loop variables, GODEBUG defaults). Read the diff of `go.mod` in code review.
- **`GOTOOLCHAIN=auto` downloads code**: in locked-down CI you may want `GOTOOLCHAIN=local` and an explicit toolchain install.

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Raising the `go` line "because the toolchain is newer" without reading release notes | The `go` line changes semantics and GODEBUG defaults; raise it on purpose and test |
| Setting the `go` line higher than needed in a library | Every user must then have at least that toolchain. Libraries should use the oldest version they really need |
| Comparing error strings | `errors.Is`, `errors.As`, sentinel errors, typed errors |
| Unkeyed struct literals of other packages' types | Always use field names: `http.Server{Addr: ":8080"}` |
| Depending on map iteration order | Sort the keys (`slices.Sorted(maps.Keys(m))`) |
| Thinking "compatible" means "same binary works" | Recompile with each Go release; there is no binary compatibility |
| Pinning an unsupported Go version for years | Only the two latest releases get security fixes |

### 2.10 Practice

1. Create a module with `go 1.21`, write a loop that captures the loop variable in goroutines, and observe the result. Change the line to `go 1.22` and compare.
2. In a module with `go 1.21`, try `for i := range 5`. Read the error. Fix it with `go get go@1.22`.
3. Run `go list -f '{{.DefaultGODEBUG}}' .` in modules with `go 1.20`, `go 1.24` and the current version. Explain why the lists get shorter.
4. Find a function in the standard library marked `Deprecated:` and its replacement. Run `staticcheck` or `go vet` on code that uses it.
5. Explain why `encoding/json/v2` is a new import path instead of new behaviour in `encoding/json`.

---

## 3. GODEBUG and GOEXPERIMENT

### 3.1 Two switches, two different jobs

| | `GODEBUG` | `GOEXPERIMENT` |
| --- | --- | --- |
| When it acts | **Run time** (also baked into the binary as defaults at build time) | **Build time** only |
| What it changes | Behaviour of the runtime and standard library: compatibility settings, debugging output, tuning | Which **implementation** gets compiled: new GC, new packages, new compiler features |
| Set by | Environment variable, `//go:debug`, `godebug` in `go.mod`, the `go` line | Environment variable when running `go build`/`go run`/`go test` |
| Format | `name=value,name=value` | `name,noname,name` |
| Typical use | Get old behaviour back after an upgrade; trace the GC or scheduler | Try a feature before it is final; opt out of a new default for one release |
| Lifetime | Compatibility settings are kept **at least 2 years (4 releases)** | Usually 1 to 2 releases, then the experiment becomes permanent or is deleted |

### 3.2 GODEBUG: the setting format

`GODEBUG` is a comma-separated list of `name=value` pairs:

```bash
GODEBUG=gctrace=1 ./app
GODEBUG=http2client=0,http2server=0 ./server
GODEBUG=schedtrace=1000,scheddetail=1 ./app
```

- **Unknown names are silently ignored** in the environment variable (a typo does nothing, and nothing tells you).
- If the same name appears twice, the last one wins.
- Programs read it at startup; most settings cannot be changed while the program runs. (A program can change its own `GODEBUG` with `os.Setenv("GODEBUG", ...)`, and some library settings do notice the change, but do not rely on it.)

There are two families of settings:

1. **Compatibility settings**, listed in the [GODEBUG history](https://go.dev/doc/godebug#history): they restore old behaviour after a change. Their defaults depend on your `go` line.
2. **Debugging and tuning settings** of the runtime, listed in the [runtime documentation](https://pkg.go.dev/runtime#hdr-Environment_Variables): they print diagnostics or change internals. Their defaults never depend on the `go` line.

### 3.3 Where the default value comes from

For a compatibility setting, the value a program uses is decided like this, later steps winning:

```text
1. defaults of the toolchain that built the program (Go 1.27 defaults)
2. amended to match the go line of the main module (or go.work)       ← "go 1.20" gives Go 1.20 behaviour
3. godebug block in go.mod / go.work of the main module               (Go 1.23+)
4. //go:debug lines in the main package's source files                (Go 1.21+)
   ─────────── all of the above is baked into the binary at build time ───────────
5. GODEBUG environment variable when the program runs                 ← always wins
```

Important details:

- Only the **main module** counts. The `go` line and `godebug` blocks of dependencies are ignored, because the main program decides how it wants to run.
- Programs whose `go` line is older than Go 1.20 get Go 1.20 behaviour (this mechanism started in 1.21).
- Settings introduced for **security fixes** apply the new behaviour to all versions; you have to opt out explicitly.
- When testing a package, `//go:debug` lines in its `_test.go` files apply to the test binary.

See what a program will get with `go list`. It prints **only the settings that differ** from the toolchain's own defaults:

```bash
# go.mod says: go 1.27
go list -f '{{.DefaultGODEBUG}}' .
# (empty line: nothing differs)

# go.mod says: go 1.22
go list -f '{{.DefaultGODEBUG}}' .
# containermaxprocs=0,cryptocustomrand=1,decoratemappings=0,gotestjsonbuildtext=1,httpcookiemaxnum=0,
# httpservecontentkeepheaders=1,httpservecontentmaxranges=1,multipathtcp=0,randseednop=0,rsa1024min=0,
# tlsmlkem=0,tlssecpmlkem=0,tlssha1=1,tracebacklabels=0,updatemaxprocs=0,urlmaxqueryparams=0,...
```

With `go 1.22`, the program keeps the old behaviour for everything changed in 1.23 to 1.27: for example `containermaxprocs=0` and `updatemaxprocs=0` mean **no container-aware GOMAXPROCS**, even though it was built with Go 1.27 ([04.scheduler](../04.scheduler/README.md#4-gomaxprocs-in-containers)). With `go 1.20` the list also has `panicnil=1` and `httpmuxgo121=1`.

This is a big, often missed effect of the `go` line: **raising it turns on every behaviour change since the old version at once**.

### 3.4 Setting GODEBUG defaults in your program

**Per main package, in source** (Go 1.21+): `//go:debug` lines **above** the `package` clause of a file in the main package (or a `_test.go` file):

```go
//go:debug panicnil=1
//go:debug httpmuxgo121=0
package main
```

**Per module, in `go.mod`** (Go 1.23+):

```text
module example.com/app

go 1.27

godebug (
	default=go1.21
	panicnil=1
)
```

`default=go1.21` means "for every setting not listed, use the Go 1.21 behaviour", independently of the `go` line. That lets you raise the `go` line (to use new syntax) while keeping old runtime behaviour, and then remove settings one by one.

Rules and edge cases:

- An **unknown** name in `//go:debug` or `go.mod` is a **build error** (unlike the environment variable):

```text
./x.go:1:1: invalid //go:debug: unknown //go:debug setting "nosuchsetting"
```

- The same setting twice in `//go:debug` lines is an error.
- `//go:debug` in a non-main package is ignored, and `go vet` reports it as misplaced.
- **Since Go 1.27**, a setting whose support was **removed** (for example `asynctimerchan`) is still accepted in `go.mod` and `//go:debug` if its value asks for the final default; asking for the old value is an error. Before 1.27 any removed setting broke the build.

A complete example: opting back in to the old `panic(nil)` behaviour, and counting how often the old behaviour was used.

```go
//go:debug panicnil=1
package main

import (
	"fmt"
	_ "os/exec" // any package that imports internal/godebug enables the counters
	"runtime/metrics"
)

func tryPanicNil() (r any) {
	defer func() { r = recover() }()
	panic(nil)
}

func main() {
	s := []metrics.Sample{{Name: "/godebug/non-default-behavior/panicnil:events"}}
	metrics.Read(s) // the counter starts counting once it has been read

	fmt.Printf("recovered: %v\n", tryPanicNil())
	fmt.Printf("recovered: %v\n", tryPanicNil())

	metrics.Read(s)
	fmt.Println("panicnil non-default events:", s[0].Value.Uint64())
}
```

Output:

```text
recovered: <nil>
recovered: <nil>
panicnil non-default events: 2
```

Run the same binary with `GODEBUG=panicnil=0` and the environment wins: both calls recover a `*runtime.PanicNilError` and the counter stays 0.

Most compatibility settings have a metric `/godebug/non-default-behavior/<name>:events`. Export these from production services before you remove a GODEBUG override: if the counter is always 0, the old behaviour is never actually used. Two edge cases visible in the example: runtime-level counters only work when the program links a package that uses `internal/godebug` (almost every real program does, through `net`, `os/exec`, `crypto/tls`...), and a counter only starts counting after the first `metrics.Read` of it.

### 3.5 Compatibility settings you are likely to meet

| Setting | Changed in | New default | Old behaviour with |
| --- | --- | --- | --- |
| `panicnil` | 1.21 | `panic(nil)` raises `*runtime.PanicNilError` | `panicnil=1` |
| `httpmuxgo121` | 1.22 | `http.ServeMux` supports methods and wildcards in patterns | `httpmuxgo121=1` |
| `asynctimerchan` | 1.23 | Timer channels are unbuffered (synchronous) | Removed in **1.27**: no way back |
| `winsymlink`, `winreadlinkvolume` | 1.23 | Windows symlink handling changes | `=0` |
| `randseednop` | 1.24 | `math/rand.Seed` does nothing | `randseednop=0` |
| `rsa1024min` | 1.24 | RSA keys shorter than 1024 bits are rejected | `rsa1024min=0` |
| `containermaxprocs` | 1.25 | `GOMAXPROCS` respects cgroup CPU limits | `containermaxprocs=0` |
| `updatemaxprocs` | 1.25 | `GOMAXPROCS` is updated when the CPU limit changes | `updatemaxprocs=0` |
| `decoratemappings` | 1.25 | Linux memory mappings are named `[anon: Go: heap]` etc. | `decoratemappings=0` |
| `tlssha1` | 1.25 | SHA-1 signatures rejected in TLS 1.2 | `tlssha1=1` |
| `urlstrictcolons` | 1.26 | `net/url` rejects malformed hosts with colons | `urlstrictcolons=0` |
| `tracebacklabels` | 1.27 (setting added in 1.26) | Tracebacks show `runtime/pprof` goroutine labels | `tracebacklabels=0` |
| `http2client`, `http2server` | (always on) | HTTP/2 enabled | `=0` to disable HTTP/2 |

Settings removed in Go 1.27, with no way back: `asynctimerchan`, `gotypesalias`, `tlsunsafeekm`, `tlsrsakex`, `tls3des`, `tls10server`, `x509keypairleaf`. The full, current list is in the [GODEBUG history](https://go.dev/doc/godebug#history).

### 3.6 Runtime debugging settings

These are your window into the runtime. They do not depend on the `go` line and are meant for diagnosis, not for leaving on in production (except where noted).

| Setting | What it does | Covered in |
| --- | --- | --- |
| `gctrace=1` | One line per GC cycle: heap sizes, pause and CPU times | [03.garbage-collector](../03.garbage-collector/README.md#17-watching-the-gc-gctrace) |
| `gcpacertrace=1` | Internal state of the GC pacer | 03.garbage-collector |
| `gcstoptheworld=1` / `2` | Make every GC fully stop-the-world (`2` also stops sweeping concurrently) | debugging GC bugs |
| `scavtrace=1` | How much memory is returned to the OS | 03.garbage-collector |
| `madvdontneed=0` | Return memory to Linux with `MADV_FREE` (RSS drops later) instead of `MADV_DONTNEED` | 03.garbage-collector |
| `schedtrace=X` | Scheduler summary every X ms | [04.scheduler](../04.scheduler/README.md#113-watching-the-scheduler-schedtrace) |
| `scheddetail=1` | With `schedtrace`: every P, M and G | 04.scheduler |
| `asyncpreemptoff=1` | Turn off signal-based preemption | [04.scheduler](../04.scheduler/README.md#2-preemption-and-work-stealing) |
| `inittrace=1` | Time and allocations of each package's `init` | section 1.11 |
| `invalidptr=0` | Do not crash on bad pointer values (temporary workaround only) | |
| `cgocheck=0` | Disable cheap cgo pointer checks | [06.unsafe-cgo-assembly](../06.unsafe-cgo-assembly/README.md) |
| `checkfinalizers=1` | Detect common finalizer and cleanup mistakes (Go 1.25+) | [03.garbage-collector](../03.garbage-collector/README.md#4-finalizers-and-runtimeaddcleanup) |
| `efence=1` | Every object on its own page, never reused: finds use-after-free in unsafe code (very slow) | |
| `clobberfree=1` | Overwrite freed memory with garbage | |
| `tracebackancestors=N` | Stack traces also show where goroutines were created | |
| `profstackdepth=N` | Max stack depth in profiles (default 128) | [07.performance](../07.performance/README.md) |
| `disablethp=1` | Disable transparent huge pages for the heap (Linux) | |
| `cpu.avx2=off`, `cpu.all=off` | Pretend the CPU lacks an instruction set extension | testing fallbacks |

The `net` and `net/http` packages have their own settings: `netdns=go` or `netdns=cgo` (choose the DNS resolver), `netdns=go+2` (resolver debug output), `http2debug=1` and `http2debug=2`.

The most useful one-liners:

```bash
GODEBUG=gctrace=1 ./app 2>&1 | head        # is the GC busy? how big is the live heap?
GODEBUG=schedtrace=1000 ./app              # are goroutines piling up in run queues?
GODEBUG=inittrace=1 ./cli --help           # why is startup slow?
GODEBUG=netdns=go+2 ./app                  # which resolver is used, and what does it ask?
```

### 3.7 Related runtime environment variables

These are not GODEBUG settings, but they work the same way (read at startup) and are covered in the next topics:

| Variable | Meaning | Topic |
| --- | --- | --- |
| `GOGC` | GC target percentage, default 100, `off` disables | [03.garbage-collector](../03.garbage-collector/README.md#3-gogc-and-gomemlimit) |
| `GOMEMLIMIT` | Soft memory limit, e.g. `512MiB` | 03.garbage-collector |
| `GOMAXPROCS` | Number of Ps (goroutines running Go code at once) | [04.scheduler](../04.scheduler/README.md#4-gomaxprocs-in-containers) |
| `GOTRACEBACK` | How much a crash prints: `none`, `single` (default), `all`, `system`, `crash` (core dump) | |

### 3.8 GOEXPERIMENT: choosing an implementation at build time

A `GOEXPERIMENT` is a flag compiled into the toolchain's view of the world. It changes **which code is built**: runtime files, compiler passes, or whole packages that only exist with the experiment.

```bash
GOEXPERIMENT=simd go build .                 # turn an experiment on
GOEXPERIMENT=nogreenteagc go build .         # turn a default-on experiment off ("no" prefix)
GOEXPERIMENT=simd,nogreenteagc go test ./... # several at once
go env GOEXPERIMENT                          # shows what differs from the default (empty = none)
```

Rules:

- It must be set when **building** (`go build`, `go run`, `go test`, `go install`). Setting it when running the binary does nothing.
- An unknown name is an error: `go: unknown GOEXPERIMENT bogus`.
- It is part of the build cache key, so packages are rebuilt for each combination.
- The binary records it: `go version ./app` prints `go1.27.5-X:simd`, `runtime.Version()` returns the same string, and `go version -m` lists `build GOEXPERIMENT=simd`.
- You can put it in your environment permanently with `go env -w GOEXPERIMENT=...`, but then every build is affected; prefer setting it per command or in a Makefile.

### 3.9 Experiments in Go 1.27

| Experiment | Default | What it does | Status |
| --- | --- | --- | --- |
| `greenteagc` | **on** | Green Tea garbage collector ([03.garbage-collector](../03.garbage-collector/README.md#2-the-green-tea-gc)) | Experiment in 1.25, default in 1.26. Opt out with `nogreenteagc` (the 1.26 notes planned to remove the opt-out in 1.27; it is still accepted by Go 1.27.5, but do not count on it) |
| `sizespecializedmalloc` | **on** | Compiler calls allocation routines specialised per size class; small allocations up to 30% cheaper | New default in 1.27; opt-out expected to be removed in 1.28 |
| `jsonv2` | **on** | `encoding/json/v2` and `encoding/json/jsontext`, and `encoding/json` implemented on top of v2 | Experiment in 1.25, default in 1.27; `nojsonv2` restores the old v1 implementation |
| `randomizedheapbase64` | **on** | Random heap start address on 64-bit (hardening for cgo programs) | Default since 1.26 |
| `dwarf5` | **on** (not on macOS, iOS, AIX) | DWARF 5 debug info | Default since 1.25 |
| `regabiargs`, `regabiwrappers` | **on** (64-bit platforms) | Register-based calling convention | Permanent on those platforms |
| `simd` | off | Packages `simd` (portable vectors) and `simd/archsimd` (architecture-specific) | Experimental API ([07.performance](../07.performance/README.md)) |
| `runtimesecret` | off | Package `runtime/secret`: erase temporaries that held secrets | Experimental since 1.26 |
| `arenas` | off | Package `arena`: manual memory regions | On hold; do not use |
| `cgocheck2` | off | Expensive, complete checks of cgo pointer rules | Debugging tool |
| `heapminimum512kib` | off | Minimum heap of 512 KiB instead of 4 MiB | Tuning experiment |
| `newinliner` | off | New inlining heuristics | Compiler work in progress |
| `preemptibleloops` | off | Compiler-inserted preemption checks in loops (alternative to signals) | For platforms without async preemption |
| `staticlockranking` | off | Checks the runtime's internal lock order | Runtime development |
| `fieldtrack` | off | Track struct field use | Internal |
| `loopvar` | off | Per-iteration loop variables for **all** modules, whatever their `go` line | Was used to test the 1.22 change before release |

`boringcrypto` (off) also exists, for special FIPS builds that use BoringSSL. Experiments that are gone, because they became permanent: `goroutineleakprofile` (1.26 experiment, a normal profile since 1.27, so `GOEXPERIMENT=goroutineleakprofile` is now an error), `swissmap` and `spinbitmutex` (1.24), `rangefunc` (1.23), `aliastypeparams`, `synctest`.

### 3.10 Writing code for an experiment: `goexperiment.*` build tags

Every experiment also defines a build tag `goexperiment.<name>` when it is on. Use it to provide two implementations, for example a SIMD fast path and a portable fallback:

`main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("green tea GC:", greenTea)
	fmt.Println("simd experiment:", simdOn)
}
```

`gt_on.go` and `gt_off.go`:

```go
//go:build goexperiment.greenteagc

package main

const greenTea = true
```

```go
//go:build !goexperiment.greenteagc

package main

const greenTea = false
```

(and the same pair for `goexperiment.simd`). Then:

```bash
go run .
# green tea GC: true
# simd experiment: false

GOEXPERIMENT=nogreenteagc,simd go run .
# green tea GC: false
# simd experiment: true
```

Edge cases:

- Packages that **only exist** with an experiment (like `simd/archsimd` or `runtime/secret`) can only be imported from files guarded by the tag, or the build fails without the experiment.
- The tag reflects the **build** setting, not the CPU: `goexperiment.simd` says the package exists, not that the CPU has AVX-512. Check `golang.org/x/sys/cpu` or the package's own feature flags at run time.
- Do not ship libraries that **require** an experiment; your users would all need to set it. Use the tag to add an optional fast path.

### 3.11 GODEBUG vs GOEXPERIMENT vs build tags vs flags

| You want to... | Use |
| --- | --- |
| Restore old library or runtime behaviour after an upgrade | `GODEBUG` (`//go:debug`, `godebug` in `go.mod`) |
| Get diagnostics from the runtime without rebuilding | `GODEBUG` env var (`gctrace`, `schedtrace`) |
| Try a new runtime implementation or experimental package | `GOEXPERIMENT` |
| Choose your own code paths at build time | `-tags` and `//go:build` |
| Change compiler or linker behaviour for a build | `-gcflags`, `-ldflags` |
| Tune memory or CPU use at run time | `GOGC`, `GOMEMLIMIT`, `GOMAXPROCS` |

### 3.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Misspelling a setting in the `GODEBUG` env var and thinking it works | The env var ignores unknown names. Put it in `//go:debug` once to let the compiler check the name |
| Setting `GOEXPERIMENT` when running a binary | It only affects builds; rebuild |
| Raising the `go` line and being surprised by new behaviour (GOMAXPROCS, TLS, HTTP mux) | Check `go list -f '{{.DefaultGODEBUG}}'` before and after; pin with `godebug` while you test |
| Leaving `gctrace`/`schedtrace` on in production | They write to stderr on every GC or every interval; use `runtime/metrics` for monitoring |
| Keeping an old `godebug` override forever | It may be removed after the 2-year support window; watch the `/godebug/non-default-behavior/` metrics and migrate |
| Putting `//go:debug` in a library package | Only the main package's (and tests') directives count |
| Shipping a library that needs `GOEXPERIMENT` | Guard experimental code with `goexperiment.*` tags and provide a fallback |
| Using `GOEXPERIMENT=noX` permanently to avoid a new default | Opt-outs are removed after a release or two; file an issue and fix the root cause |

### 3.13 Practice

1. Build a small HTTP server with `go 1.21` in `go.mod`, register `mux.HandleFunc("GET /x/{id}", ...)`, and observe what happens. Explain it using `httpmuxgo121`.
2. Write a program that prints the value of `/godebug/non-default-behavior/panicnil:events`. Run it with and without `GODEBUG=panicnil=1`.
3. Add `godebug ( default=go1.22 )` to a module's `go.mod` with `go 1.27`, and compare `go list -f '{{.DefaultGODEBUG}}'` with and without it.
4. Run any program with `GODEBUG=gctrace=1,inittrace=1` and explain three fields of each output line.
5. Build a program with `GOEXPERIMENT=nogreenteagc` and check `go version` on the binary. What does `runtime.Version()` return inside it?
6. Write a package with a `goexperiment.simd` file and a fallback file. Make sure `go vet ./...` passes with and without the experiment.

---

## Summary

- **`go build`** compiles each package once (cached by a hash of its inputs), then the **linker** combines your code, the standard library and the **runtime** into one native, usually static, executable.
- The **compiler** parses, type-checks, builds IR, inlines, devirtualises, runs **escape analysis**, lowers to **SSA**, optimises, allocates registers and emits machine code plus **export data** for importers. See its decisions with `-gcflags=-m`, `-S`, `GOSSAFUNC`.
- Every function entry has a **stack check** (stack growth and preemption), and many language operations are **calls into the runtime** (maps, channels, `go`, `append`, interface conversion, write barriers).
- **Startup**: runtime initialisation, then package initialisation in dependency order (vars, then `init`s), then `main.main`. When `main` returns, the program exits.
- **Cross-compiling** is `GOOS=... GOARCH=... go build`. `-ldflags='-s -w'`, `-trimpath`, `-X` and `debug.ReadBuildInfo` control and describe the binary.
- The **Go 1 compatibility promise**: source written for Go 1 keeps compiling and working, except for security fixes, bug fixes, spec fixes and code relying on unspecified behaviour. Recompile for every release.
- The **`go` line** in `go.mod` is the module's minimum Go version and its **language version**; it also sets the **GODEBUG defaults**. `GOTOOLCHAIN` switches toolchains automatically.
- **GODEBUG** restores old behaviour (`//go:debug`, `godebug` in `go.mod`, env var; env wins) and exposes runtime diagnostics (`gctrace`, `schedtrace`, `inittrace`). Compatibility settings live at least two years.
- **GOEXPERIMENT** selects implementations at build time (`greenteagc`, `sizespecializedmalloc`, `jsonv2` on by default in Go 1.27; `simd`, `runtimesecret` opt-in). Guard experimental code with `goexperiment.*` build tags.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can draw the path from `.go` files to a running `main.main`.
- [ ] You can use `-gcflags=-m`, `-S` and `go tool objdump` to answer "was this inlined?" and "does this allocate?".
- [ ] You can explain what the `go` line in `go.mod` changes, and what it does not.
- [ ] You know how to pin, inspect and remove a GODEBUG setting, and how to opt in or out of a GOEXPERIMENT.
- [ ] You have solved the practice questions in each section.

---

[↑ 03.pro](../README.md) | [02.memory →](../02.memory/README.md)
