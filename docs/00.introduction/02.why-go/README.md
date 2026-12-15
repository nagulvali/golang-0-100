# Why Go

> **Level:** Beginner · **Lessons:** 3 · Part of [00.introduction](../README.md)
>
> All examples are tested with **Go 1.27** (go1.27.5). You do not need to understand every line of the example programs yet: they are here to show *what Go feels like*. Every feature they use is taught properly later.

## Goal

Know where Go came from, which problems it was designed to solve, what it deliberately left out, where it is used today, and how it compares with the languages you may already know. By the end you can explain in two minutes why a team would choose Go, and when it would not.

## Contents

- [Quick reference](#quick-reference)
- [1. History and design goals](#1-history-and-design-goals)
  - [1.1 The problem Go was created to solve](#11-the-problem-go-was-created-to-solve)
  - [1.2 The people](#12-the-people)
  - [1.3 Where Go's ideas came from](#13-where-gos-ideas-came-from)
  - [1.4 Timeline](#14-timeline)
  - [1.5 The design goals, one by one](#15-the-design-goals-one-by-one)
  - [1.6 What Go deliberately left out](#16-what-go-deliberately-left-out)
  - [1.7 The Go 1 compatibility promise](#17-the-go-1-compatibility-promise)
  - [1.8 Go's philosophy in a few proverbs](#18-gos-philosophy-in-a-few-proverbs)
  - [1.9 Common mistakes and myths](#19-common-mistakes-and-myths)
  - [1.10 Practice](#110-practice)
- [2. Where Go is used](#2-where-go-is-used)
  - [2.1 The short answer](#21-the-short-answer)
  - [2.2 Cloud and infrastructure: Go's home](#22-cloud-and-infrastructure-gos-home)
  - [2.3 Databases and storage](#23-databases-and-storage)
  - [2.4 Back-end services and APIs](#24-back-end-services-and-apis)
  - [2.5 Command-line tools](#25-command-line-tools)
  - [2.6 Networking and security](#26-networking-and-security)
  - [2.7 Other places you will find Go](#27-other-places-you-will-find-go)
  - [2.8 Where Go is not the best choice](#28-where-go-is-not-the-best-choice)
  - [2.9 Go in the job market](#29-go-in-the-job-market)
  - [2.10 Common mistakes](#210-common-mistakes)
  - [2.11 Practice](#211-practice)
- [3. Go vs other languages](#3-go-vs-other-languages)
  - [3.1 How to read this comparison](#31-how-to-read-this-comparison)
  - [3.2 The big table](#32-the-big-table)
  - [3.3 Go vs Python](#33-go-vs-python)
  - [3.4 Go vs JavaScript / TypeScript (Node.js)](#34-go-vs-javascript--typescript-nodejs)
  - [3.5 Go vs Java and C#](#35-go-vs-java-and-c)
  - [3.6 Go vs C and C++](#36-go-vs-c-and-c)
  - [3.7 Go vs Rust](#37-go-vs-rust)
  - [3.8 What Go costs you (honest trade-offs)](#38-what-go-costs-you-honest-trade-offs)
  - [3.9 Common mistakes when coming from another language](#39-common-mistakes-when-coming-from-another-language)
  - [3.10 Practice](#310-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| Question | Short answer |
| --- | --- |
| Who made Go? | Robert Griesemer, Rob Pike and Ken Thompson, at Google, starting in **2007** |
| When was it released? | Open-sourced on **10 November 2009**; **Go 1.0** on **28 March 2012** |
| How often is there a new version? | Every **6 months** (February and August). The two newest major versions get security fixes |
| Current version (Dec 2026) | **Go 1.27** (August 2026); Go 1.26 is still supported |
| Is it "Go" or "Golang"? | The language is **Go**. "golang" is the old website name (`golang.org`), still handy for web searches. The site is now [go.dev](https://go.dev) |
| Kind of language | Compiled, statically typed, garbage collected, with built-in concurrency |
| Main design goals | Simplicity, readability, fast builds, easy concurrency, good performance, great tooling, working at large scale |
| Famous programs written in Go | Docker, Kubernetes, Terraform, Prometheus, etcd, Hugo, Caddy, the GitHub CLI (`gh`) |
| Will my Go 1.0 code still compile? | Yes. The [Go 1 compatibility promise](https://go.dev/doc/go1compat) |

---

## 1. History and design goals

### 1.1 The problem Go was created to solve

In 2007, Google wrote most of its servers in C++, Java and Python. Each had a cost at Google's scale:

| Language | Pain at Google's scale in 2007 |
| --- | --- |
| C++ | Builds of large programs took **tens of minutes to hours**. The language was huge and complicated; no two teams used the same subset. Memory bugs. |
| Java | Verbose, heavy runtime, slow start-up, deep class hierarchies, complex build tools. |
| Python | Easy to write, but slow, and errors only appear when the code runs. |

At the same time, computers had changed. Machines now had **many cores**, programs were **networked servers** talking to thousands of clients at once, and code bases had **thousands of engineers** working on them. The popular languages had been designed before any of that was normal.

The story the creators tell: in September 2007, **Robert Griesemer, Rob Pike and Ken Thompson** were waiting for a large C++ program to compile, and started sketching on a whiteboard what a better language for this kind of work would look like. The goal was a language that is:

> as **easy to write** as a dynamic language like Python, as **safe and fast** as a compiled, statically typed language like C++ or Java, and built for **multicore, networked** computers and **large teams**.

### 1.2 The people

| Person | Known for before Go | Brought to Go |
| --- | --- | --- |
| **Ken Thompson** | Co-creator of Unix and the B language (C's predecessor), UTF-8 (with Pike) | Simplicity, C-like syntax, the first compiler |
| **Rob Pike** | Unix team at Bell Labs, Plan 9, UTF-8, the concurrent languages Newsqueak and Limbo | Goroutines and channels, simple syntax, the "less is more" philosophy |
| **Robert Griesemer** | Google's V8 JavaScript engine, the Java HotSpot VM, Strongtalk | The language specification, declarations, and much later the generics design |
| **Ian Lance Taylor** (joined 2008) | GCC and the GNU toolchain | `gccgo` (a second, independent compiler, which proved the spec was precise), generics |
| **Russ Cox** (joined 2008) | Plan 9 | Much of the toolchain, the module system, and leading the project for many years |

The Go gopher mascot was drawn by **Renée French**.

### 1.3 Where Go's ideas came from

Go was not invented from nothing. It took proven ideas and combined them:

| Idea in Go | Came from |
| --- | --- |
| Braces, expressions, `for`, pointers | **C** |
| `name type` declarations (`var x int`), packages, fast single-pass compilation | **Pascal, Modula-2, Oberon** (Niklaus Wirth's languages) |
| Goroutines and channels | **CSP**, "Communicating Sequential Processes", a 1978 paper by Tony Hoare, via Pike's languages Newsqueak, Alef and Limbo |
| Interfaces satisfied without declaring it | Similar to "duck typing" in dynamic languages, but checked by the compiler |
| Garbage collection, memory safety | Lisp, Java and most modern languages |

### 1.4 Timeline

| Date | Version | What it brought (only the headlines) |
| --- | --- | --- |
| Sep 2007 | | Design starts at Google |
| **10 Nov 2009** | | Announced publicly and open-sourced |
| **28 Mar 2012** | **1.0** | The first stable release and the **Go 1 compatibility promise** |
| Aug 2015 | 1.5 | The compiler is rewritten in Go itself (no more C); new low-latency concurrent garbage collector |
| Aug 2016 | 1.7 | `context` joins the standard library |
| Aug 2018 | 1.11 | **Modules** (`go.mod`) introduced; WebAssembly support |
| Sep 2019 | 1.13 | Error wrapping (`%w`, `errors.Is`, `errors.As`); the module proxy and checksum database on by default |
| Feb 2020 | 1.14 | Modules ready for production; goroutines can be preempted anywhere |
| Feb 2021 | 1.16 | Modules on by default; `embed`; native Apple Silicon (`darwin/arm64`) |
| Mar 2022 | **1.18** | **Generics**, fuzzing, workspaces (`go work`) |
| Aug 2023 | 1.21 | Built-in `min`, `max`, `clear`; `log/slog`, `slices`, `maps`; **toolchain management** (`toolchain` line, `GOTOOLCHAIN`) |
| Feb 2024 | 1.22 | Each loop iteration gets its own variable (fixes a classic bug); `for i := range 10` |
| Aug 2024 | 1.23 | **Iterators** (range over functions); opt-in telemetry |
| Feb 2025 | 1.24 | Generic type aliases; faster maps ("Swiss tables"); `tool` lines in `go.mod`; `testing.B.Loop` |
| Aug 2025 | 1.25 | `sync.WaitGroup.Go`; `testing/synctest`; container-aware `GOMAXPROCS`; experimental "Green Tea" garbage collector |
| Feb 2026 | 1.26 | `new(expr)`; Green Tea GC on by default; `go fix` rebuilt around "modernizers"; `errors.AsType` |
| **Aug 2026** | **1.27** | **Generic methods**; `encoding/json` backed by the new v2 engine; goroutine leak profile; `uuid` package; requires macOS 13+ |

Two things to notice in that table:

1. **Releases are predictable.** Since 2016 there has been a major release every February and August. Each one is supported (bug and security fixes in minor releases like 1.27.1, 1.27.2, ...) until **two newer** major releases exist. In December 2026 that means **1.27 and 1.26** are supported; 1.25 and older get no more fixes.
2. **The language changes slowly.** In 17 years, the big language additions are basically generics (1.18), the loop-variable fix (1.22), iterators (1.23) and generic methods (1.27). Most releases improve the tools, the runtime and the standard library instead.

You can check which version a program was built with:

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("built with:", runtime.Version())
	fmt.Println("running on:", runtime.GOOS+"/"+runtime.GOARCH)
}
```

Output (yours will show your OS and CPU):

```text
built with: go1.27.5
running on: linux/amd64
```

### 1.5 The design goals, one by one

#### Goal 1: simplicity and readability

Go has **25 keywords**. (C has 32+, Java about 50, C++ over 90.) You can read the whole language specification in an afternoon.

```text
break     default      func    interface  select
case      defer        go      map        struct
chan      else         goto    package    switch
const     fallthrough  if      range      type
continue  for          import  return     var
```

Code is read far more often than it is written, especially in large teams. Go optimises for the **reader**: there is usually one obvious way to write something, so any Go code base looks familiar. There is one loop keyword (`for`), one formatting style (`gofmt`), and very little "magic".

#### Goal 2: fast builds

Go compiles large programs in seconds. This came from deliberate design choices:

- **Dependencies are explicit and unused imports are errors.** The compiler never reads code it does not need.
- **No header files, no textual includes.** Each package is compiled once; compiled packages record what importers need to know.
- **The grammar is simple** and can be parsed without knowing types.
- **Results are cached.** The `go` command reuses everything that did not change ([go env and the build cache](../05.the-go-command/README.md#3-go-env-and-the-build-cache)).

#### Goal 3: concurrency that is easy to use

A **goroutine** is a function that runs at the same time as the rest of the program. Starting one costs a few kilobytes of memory, so a program can run hundreds of thousands. **Channels** let goroutines pass values to each other safely.

```go
package main

import (
	"fmt"
	"time"
)

func worker(id int, results chan<- string) {
	time.Sleep(time.Duration(id) * 10 * time.Millisecond) // pretend to do work
	results <- fmt.Sprintf("worker %d done", id)
}

func main() {
	results := make(chan string)
	for id := 1; id <= 3; id++ {
		go worker(id, results) // start 3 workers at the same time
	}
	for range 3 {
		fmt.Println(<-results) // wait for 3 results
	}
}
```

Output:

```text
worker 1 done
worker 2 done
worker 3 done
```

The three workers sleep 10, 20 and 30 ms **at the same time**, so the program takes about 30 ms in total, not 60. You will learn all of this in `02.advanced/05.concurrency`.

#### Goal 4: good performance, without the pain

Go compiles to **native machine code**. It is usually much faster than Python, Ruby or JavaScript, close to Java and C#, and slower than carefully written C, C++ or Rust. It has a **garbage collector**, so you never free memory by hand, and the collector is designed for **short pauses** (typically well under a millisecond), which matters for servers.

#### Goal 5: safety

- **Statically typed:** type errors are found when you compile, not in production.
- **Memory safe:** array and slice indexes are checked, there is no pointer arithmetic (outside the `unsafe` package), and memory is freed for you.
- **No uninitialised variables:** every variable starts at its **zero value** (`0`, `""`, `false`, `nil`).

```go
package main

import "fmt"

func main() {
	var count int
	var name string
	var ready bool
	var scores []int
	fmt.Println(count, name == "", ready, scores == nil, len(scores))

	nums := []int{1, 2, 3}
	i := 5
	if i < len(nums) {
		fmt.Println(nums[i])
	} else {
		fmt.Println("index", i, "is out of range, and Go would panic instead of reading random memory")
	}
}
```

Output:

```text
0 true false true 0
index 5 is out of range, and Go would panic instead of reading random memory
```

#### Goal 6: errors are values

Go has **no exceptions**. A function that can fail returns an `error` as its last result, and the caller checks it right there. This makes failure paths visible in the code instead of hidden.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, input := range []string{"42", "forty-two"} {
		n, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("could not convert:", err)
			continue
		}
		fmt.Println("converted:", n)
	}
}
```

Output:

```text
converted: 42
could not convert: strconv.Atoi: parsing "forty-two": invalid syntax
```

#### Goal 7: great tooling, included

One command, `go`, does everything: build, run, test, format, vet, fetch dependencies, show docs, profile. There is nothing extra to choose or configure to get started:

| Task | Go | In many other languages you choose between... |
| --- | --- | --- |
| Formatting | `gofmt` (one style for everyone) | several formatters and many style configs |
| Testing | `go test` | several test frameworks |
| Dependencies | `go mod`, `go get` | several package managers |
| Building | `go build` | Make, Maven, Gradle, CMake, webpack, ... |
| Docs | `go doc`, [pkg.go.dev](https://pkg.go.dev) | separate doc generators |

#### Goal 8: programming at scale

Many Go features only make sense when you picture a code base with thousands of engineers and millions of lines:

- `gofmt` ends all arguments about style.
- Unused imports and variables are **errors**, so code does not slowly fill with dead parts.
- Exported names start with a **capital letter**, so you see at a glance what a package exposes.
- Interfaces are satisfied **implicitly**, so packages do not need to depend on each other to work together.
- The **compatibility promise** means upgrading Go does not break your code.

#### Goal 9: easy deployment

`go build` produces a **single executable file**. It usually needs no runtime, no virtual machine, no interpreter and no shared libraries installed on the target machine. Copy the file, run it. You can build for another operating system from your laptop with two environment variables (`GOOS=windows GOARCH=amd64 go build`). This is a big reason Go took over container and cloud tooling.

### 1.6 What Go deliberately left out

Go is defined as much by what it does *not* have. Each omission was a choice, not an oversight.

| Not in Go | Why | What Go uses instead |
| --- | --- | --- |
| Classes and inheritance | Deep hierarchies are hard to change and understand | Structs, methods, **embedding** (composition), interfaces |
| Exceptions (`try`/`catch`) | Hidden control flow; easy to ignore failures | Returned `error` values; `panic` only for real bugs |
| Function and operator overloading | The same name meaning different things hurts readability | Different names (`Println`, `Printf`); methods |
| Implicit numeric conversions | A big source of subtle bugs in C | Explicit conversions: `float64(n)` |
| Ternary operator `a ? b : c` | Tends to be nested into unreadable expressions | A plain `if` / `else` |
| `while`, `do-while` | One loop is enough | `for` in all its forms |
| Macros, preprocessor | Code you read is not the code that runs | Plain code; `go generate` for real code generation |
| Pointer arithmetic | Memory-safety bugs | Slices; `unsafe` only in rare low-level code |
| Default/optional parameters | Hidden behaviour at call sites | Explicit arguments, option structs, variadic options |
| Generics (until 2022) | The designers waited ten years to find a design that kept Go simple and fast | Since **1.18**: type parameters, used sparingly |

> **A common misunderstanding:** "Go doesn't have generics" was true before 2022. Since Go 1.18 it does, and Go 1.27 added generic methods. Old blog posts and answers predate this.

### 1.7 The Go 1 compatibility promise

When Go 1.0 shipped, the team promised that **programs written to the Go 1 specification will keep compiling and running correctly** with every later Go 1.x release. That promise has been kept since 2012, and it is a big reason companies trust Go for long-lived systems. Code written for Go 1.0 still builds with Go 1.27.

There are honest exceptions, which are documented:

- **Security fixes** may change behaviour (for example, rejecting unsafe input that used to be accepted).
- **Bugs** in the spec or implementation may be fixed.
- Programs that depend on **unspecified behaviour** (like the order of iteration over a map, which is deliberately random) can see a change.

Since Go 1.21, when a behaviour change is needed, it is tied to the `go` line in your `go.mod` and can be controlled with **`GODEBUG`** settings, so upgrading your Go toolchain does not silently change how an old module behaves. You will meet this in `03.pro/01.how-go-works`.

There are no plans for a "Go 2" that breaks old code. The name "Go 2" was used for a while for the effort that produced generics and error wrapping, and those features arrived inside Go 1.x.

### 1.8 Go's philosophy in a few proverbs

Rob Pike's [Go Proverbs](https://go-proverbs.github.io/) sum up the culture. You will understand all of them by the end of `02.advanced`:

| Proverb | What it means for you |
| --- | --- |
| *Clear is better than clever.* | Write code your colleague understands on the first read |
| *Don't communicate by sharing memory, share memory by communicating.* | Prefer passing data over channels to many goroutines touching the same variable |
| *Errors are values.* | Errors are ordinary values you can inspect, wrap and program with |
| *The bigger the interface, the weaker the abstraction.* | Small interfaces (`io.Reader` has one method) are the most useful |
| *Make the zero value useful.* | A freshly declared variable should be ready to use |
| *A little copying is better than a little dependency.* | Don't add a library for ten lines of code |
| *Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.* | Stop arguing about formatting |

### 1.9 Common mistakes and myths

| Myth | Reality |
| --- | --- |
| "Go is Google's internal language" | It is open source, with a public proposal process and thousands of outside contributors. Google funds the core team |
| "Go has no generics" | It has had them since 1.18 (2022), and generic methods since 1.27 |
| "Go is slow because it has a garbage collector" | Go is fast enough for most servers, databases and tools; GC pauses are usually far below a millisecond |
| "Go is only for web back ends" | It is also used for CLIs, infrastructure, databases, networking, DevOps tools and more (section 2) |
| "Simple language = toy language" | Kubernetes, Docker and large parts of the internet's infrastructure are written in Go |
| Searching "go tutorial" and getting board-game results | Search "golang ..." instead |

### 1.10 Practice

1. Name Go's three creators and one thing each brought to the language.
2. What were the three languages Google mainly used in 2007, and one problem with each?
3. Explain, in your own words, why unused imports are a compile error.
4. Pick three things Go left out (section 1.6). For each, say what you use instead.
5. Which Go versions are supported today? How do you know when a version stops getting security fixes?
6. Run the `runtime.Version()` program. What does it print on your machine?

---

## 2. Where Go is used

### 2.1 The short answer

Go is used most where you need **networked programs that are fast, reliable, run for a long time, use many cores, and are easy to deploy**. That describes cloud infrastructure, back-end services and command-line tools, which is where Go is strongest.

### 2.2 Cloud and infrastructure: Go's home

A huge part of modern cloud infrastructure is written in Go. If you deploy software today, you almost certainly use Go programs every day:

| Area | Projects written in Go |
| --- | --- |
| Containers | **Docker** (Moby), **containerd**, **runc**, Podman, Buildah |
| Orchestration | **Kubernetes**, k3s, Helm, minikube, kind, Nomad |
| Infrastructure as code | **Terraform**, OpenTofu, Pulumi (engine), Packer |
| Service networking | Istio (control plane), Linkerd (control plane), Consul, Traefik, Caddy, CoreDNS, Cilium (agent) |
| Observability | **Prometheus**, Grafana (back end), Loki, Tempo, Jaeger, Thanos, the OpenTelemetry Collector |
| Secrets and identity | Vault, SPIFFE/SPIRE, Dex |
| CI/CD and GitOps | Argo CD, Flux, Drone, Tekton, Gitea, the GitLab Runner |

Most projects of the Cloud Native Computing Foundation (CNCF) are written in Go. There is a practical reason: these tools must be **single binaries** that run on any Linux server or container, start instantly, use many cores, and handle thousands of network connections. That is exactly what Go was built for.

### 2.3 Databases and storage

| Project | What it is |
| --- | --- |
| **etcd** | The key-value store at the heart of every Kubernetes cluster |
| **CockroachDB** | Distributed SQL database |
| **TiDB** | Distributed MySQL-compatible database |
| **Vitess** | Scaling layer for MySQL, created at YouTube |
| **InfluxDB** (versions 1 and 2) | Time-series database |
| **Dgraph** | Graph database |
| **NATS** | Messaging system |
| **MinIO** | S3-compatible object storage |
| **BoltDB / bbolt**, **BadgerDB** | Embedded key-value stores |

### 2.4 Back-end services and APIs

Go is a very common choice for web APIs, microservices and gRPC services. The standard library alone gives you a production-quality HTTP server. Here is a complete web service in the standard library. It uses `httptest` to send itself one request, so you can run it without a browser:

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "hello, " + name})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", hello)

	// A real program would call http.ListenAndServe(":8080", mux).
	// Here we start a test server so the example runs anywhere.
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/hello?name=Gopher")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, resp.Header.Get("Content-Type"))
	fmt.Print(string(body))
}
```

Output:

```text
200 application/json
{"message":"hello, Gopher"}
```

Twenty-five lines, no framework, no dependencies. Each incoming request is handled in its own goroutine automatically, so this server can handle many clients at once.

Companies that have written about large Go back ends include **Google** (many internal services, and Go powers parts of YouTube and Google Cloud), **Uber**, **Twitch**, **Dropbox**, **Cloudflare**, **PayPal**, **American Express**, **Monzo** (a bank whose back end is mostly Go), **ByteDance** and **Netflix**. You can find their case studies on [go.dev/solutions](https://go.dev/solutions/).

### 2.5 Command-line tools

Go produces a single file that runs on Windows, macOS and Linux, and starts in milliseconds. That makes it ideal for CLIs:

| Tool | What it does |
| --- | --- |
| **`gh`** | The official GitHub CLI |
| **Hugo** | Very fast static-site generator |
| **fzf** | Fuzzy finder for the terminal |
| **lazygit**, **k9s** | Terminal UIs for Git and Kubernetes |
| **kubectl**, **terraform**, **docker** | The CLIs of the platforms above |
| **golangci-lint** | Runs dozens of Go linters |
| **esbuild** | A JavaScript bundler, 10–100x faster than older JS-based bundlers |
| **Ollama** | Runs large language models locally |

Microsoft is also porting the **TypeScript compiler** to Go (the "TypeScript 7" native compiler, project `typescript-go`), reporting roughly 10x faster builds than the original JavaScript implementation. They chose Go because its structure was close to the existing code and it gave fast native code with garbage collection.

A tiny CLI, so you can see how little it takes:

```go
package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	name := flag.String("name", "world", "who to greet")
	shout := flag.Bool("shout", false, "print in capital letters")
	flag.Parse()

	msg := "hello, " + *name
	if *shout {
		msg = strings.ToUpper(msg)
	}
	fmt.Println(msg)
}
```

```console
$ go run . -name Gopher
hello, Gopher
$ go run . -name Gopher -shout
HELLO, GOPHER
$ go run . -help
Usage of /home/you/.cache/go-build/7e/7e3f...-d/greet:
  -name string
    	who to greet (default "world")
  -shout
    	print in capital letters
```

(The strange path after `Usage of` is where `go run` put the executable it built for you, inside the build cache. A binary made with `go build` prints `Usage of ./greet:` instead.)

You will build a full version of this in the [Greeting CLI project](../08.projects/README.md).

### 2.6 Networking and security

- **Cloudflare** runs many of its edge and internal services in Go.
- **Tailscale** (VPN) and the Go implementation of **WireGuard** (`wireguard-go`).
- **Caddy**: a web server with automatic HTTPS.
- Many security tools: scanners, proxies and certificate tools (for example `mkcert`, `step`, `nuclei`, `trivy`).

### 2.7 Other places you will find Go

| Area | Examples | Notes |
| --- | --- | --- |
| WebAssembly | `GOOS=js GOARCH=wasm`, `GOOS=wasip1 GOARCH=wasm` | Run Go in the browser or in WASI runtimes |
| Small devices | **TinyGo** | A separate compiler for microcontrollers and small WebAssembly output |
| Mobile | `gomobile` | Libraries for Android/iOS apps; full Go UIs are rare |
| Desktop GUIs | Fyne, Wails, Gio | Possible, but not Go's strength |
| Data pipelines | Many in-house ETL and streaming services | Fast and easy to deploy |
| Blockchain | go-ethereum (geth), Hyperledger Fabric, Cosmos SDK | Networking-heavy, so a good fit |

Go runs on many platforms. Ask your Go installation which ones it can build for:

```console
$ go tool dist list | wc -l
47
$ go tool dist list | cut -d/ -f1 | sort -u | tr '\n' ' '
aix android darwin dragonfly freebsd illumos ios js linux netbsd openbsd plan9 solaris wasip1 windows
```

Each line of `go tool dist list` is a `GOOS/GOARCH` pair such as `linux/amd64`, `darwin/arm64` or `windows/amd64`. You will cross-compile for them in [go run vs go build](../04.first-program/README.md#2-go-run-vs-go-build).

### 2.8 Where Go is not the best choice

Being honest about limits is part of choosing a tool well:

| Area | Why Go is usually not the first choice | Usually chosen instead |
| --- | --- | --- |
| Machine-learning research and training | The ecosystem (PyTorch, JAX, notebooks) lives in Python | Python (Go is fine for **serving** models and for tools around them) |
| Browser front ends | The browser speaks JavaScript; Go-to-WASM output is large | TypeScript/JavaScript |
| Native mobile apps | No first-class UI toolkit | Swift, Kotlin, Flutter, React Native |
| Hard real-time systems, OS kernels, tiny microcontrollers | A garbage collector and runtime are present | C, C++, Rust (TinyGo for some microcontrollers) |
| AAA game engines | Tight control of memory layout and latency; existing engines | C++, C#, Rust |
| Heavy number crunching with SIMD everywhere | Fewer libraries; SIMD support is still experimental (`GOEXPERIMENT=simd`) | C++, Rust, Fortran, Julia, Python + NumPy |

### 2.9 Go in the job market

Go jobs cluster around **back-end engineering**, **cloud/platform/DevOps engineering**, **site reliability (SRE)**, **infrastructure** and **fintech**. Typical job descriptions mention Go together with Kubernetes, Docker, gRPC, PostgreSQL, Kafka and cloud providers. That is exactly what `05.backend-engineering` and `07.system-design` in this repository prepare you for.

### 2.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Choosing Go for a front-end web UI | Use Go for the API and TypeScript for the UI |
| Assuming you need a web framework to build an API | Start with `net/http`; add a router or framework only if you need it |
| Rewriting a working Python ML notebook in Go | Keep research in Python; use Go for the service that serves results |
| Thinking "Go = microservices only" | A single well-structured Go program (a "modular monolith") is often the better first design |

### 2.11 Practice

1. Name five tools you use (or have heard of) that are written in Go.
2. Why are single static binaries such a good fit for containers?
3. Run the web-service example. Change it to also return the request's `User-Agent` header in the JSON.
4. Run the CLI example with `-name` and `-shout`. What happens if you pass `-shout=false`? And `-nme Gopher` (misspelled)?
5. Name two kinds of software where you would *not* pick Go, and why.

---

## 3. Go vs other languages

### 3.1 How to read this comparison

No language is "the best". Each one is a set of trade-offs. This section shows **what Go chooses** and **what it costs**, so you can explain the choice and avoid writing Go as if it were another language.

### 3.2 The big table

| | Go | Python | JavaScript/TypeScript (Node) | Java / C# | C++ | Rust |
| --- | --- | --- | --- | --- | --- | --- |
| Typing | Static, inferred locally | Dynamic (optional hints) | Dynamic (TS: static, erased) | Static | Static | Static, very expressive |
| Runs as | Native code | Interpreter (bytecode) | JIT in a VM | JIT in a VM | Native code | Native code |
| Memory | Garbage collected | GC (ref counting) | GC | GC | Manual / RAII | Ownership, no GC |
| Concurrency | Goroutines + channels, built in | Threads (GIL limits), `asyncio` | Event loop, `async`/`await`, workers | Threads, virtual threads (Java 21), `async` (C#) | Threads, libraries | Threads, `async` with a runtime crate |
| Errors | Returned `error` values | Exceptions | Exceptions, rejected promises | Exceptions | Exceptions or codes | `Result<T, E>` values |
| Generics | Yes (since 1.18), simple | Duck typing | Yes (TS) | Yes | Templates | Yes, traits |
| Inheritance | No (composition) | Yes | Prototypes / classes | Yes | Yes | No (traits) |
| Build speed | Very fast | No build | Fast (TS: medium) | Medium | Slow | Slow |
| Deploy | One binary | Interpreter + packages | Node + `node_modules` | JVM/.NET runtime (or native image) | Binary + libs | One binary |
| Start-up | Milliseconds | Tens of ms | Tens of ms | Hundreds of ms (JVM) | Milliseconds | Milliseconds |
| Learning curve | Small | Small | Small, deep ecosystem | Medium | Very large | Large |
| Formatting | One official style (`gofmt`) | Black/Ruff (choice) | Prettier (choice) | IDE/plug-ins | clang-format (config) | `rustfmt` |

### 3.3 Go vs Python

Python is easier for quick scripts, data science and notebooks. Go is better when the program must be **fast**, **concurrent**, **type-checked** and **easy to ship**.

The same task in both: count words in a sentence.

```python
# Python
from collections import Counter
words = "the cat and the hat".split()
print(Counter(words).most_common(1))  # [('the', 2)]
```

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	counts := map[string]int{}
	for _, w := range strings.Fields("the cat and the hat") {
		counts[w]++
	}
	best, bestN := "", 0
	for w, n := range counts {
		if n > bestN {
			best, bestN = w, n
		}
	}
	fmt.Println(best, bestN)
}
```

Output:

```text
the 2
```

Go is more verbose here, and that is typical for small scripts. The trade: if you had written `counts[w] += "1"`, Go would refuse to compile, while Python would only fail when that line runs.

| Python habit | Go way |
| --- | --- |
| `try` / `except` | `if err != nil { return err }` |
| Lists that hold anything | Slices of one type: `[]int`, `[]string` |
| Classes with `self` | Structs with methods |
| `pip install` + virtualenv | `go get` + `go.mod`; no virtual environments needed |
| Significant indentation | Braces; `gofmt` handles indentation |
| `None` | `nil` (only for pointers, slices, maps, channels, functions, interfaces) and zero values |

### 3.4 Go vs JavaScript / TypeScript (Node.js)

Both are popular for back ends. Node uses **one thread with an event loop** and `async`/`await`. Go uses **many goroutines** spread over all CPU cores, and code that *looks* blocking:

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func fetch(name string) string {
	time.Sleep(50 * time.Millisecond) // pretend this is a network call
	return name + " ok"
}

func main() {
	start := time.Now()
	names := []string{"users", "orders", "stock"}
	results := make([]string, len(names))

	var wg sync.WaitGroup
	for i, n := range names {
		wg.Go(func() { results[i] = fetch(n) }) // no async/await, no callbacks
	}
	wg.Wait()

	fmt.Println(results)
	fmt.Println("took under 100ms:", time.Since(start) < 100*time.Millisecond)
}
```

Output:

```text
[users ok orders ok stock ok]
took under 100ms: true
```

Three 50 ms "calls" ran at the same time, so the whole thing took about 50 ms. `wg.Go` needs Go **1.25**+.

| Node habit | Go way |
| --- | --- |
| `async function`, `await` | Ordinary functions; start goroutines with `go` or `wg.Go` |
| `Promise.all` | `sync.WaitGroup` or `errgroup` |
| `npm install`, `node_modules` | `go get`; dependencies in a shared module cache, not per project |
| CPU-heavy work blocks the event loop | Goroutines run on all cores |
| `undefined` and `null` | Zero values and `nil` |
| JSON objects anywhere | Structs with `json:"name"` tags |

### 3.5 Go vs Java and C#

Java and C# are mature and very capable, with huge ecosystems. Go's differences are mostly about **simplicity** and **deployment**:

- **No classes, no inheritance.** You compose small structs and depend on small interfaces.
- **Interfaces are implicit.** A type satisfies an interface just by having the methods. No `implements` keyword.
- **One binary, no VM.** Faster start-up and lower memory use; no JVM tuning.
- **Less ceremony.** No annotations, no dependency-injection frameworks needed, no getters/setters by default.

Implicit interfaces in action:

```go
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

// Neither type says "implements Shape". Having the method is enough.
func (r Rect) Area() float64   { return r.W * r.H }
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

func main() {
	shapes := []Shape{Rect{W: 3, H: 4}, Circle{R: 1}}
	for _, s := range shapes {
		fmt.Printf("%T area %.2f\n", s, s.Area())
	}
}
```

Output:

```text
main.Rect area 12.00
main.Circle area 3.14
```

| Java/C# habit | Go way |
| --- | --- |
| `class Dog extends Animal` | `type Dog struct { Animal }` (embedding), or better: an interface |
| `implements Comparable` | Just write the method |
| Checked/unchecked exceptions | `error` values |
| `getName()` / `setName()` | Exported field `Name`, or a method `Name()` (no `Get` prefix) |
| Big frameworks (Spring, ASP.NET) | Standard library + small libraries |
| Thread pools, `ExecutorService` | Goroutines; a worker pool when you need a limit |
| Method overloading | Different function names |

### 3.6 Go vs C and C++

Go feels like C in syntax, but it is memory-safe and garbage collected:

| C/C++ | Go |
| --- | --- |
| `malloc`/`free`, `new`/`delete`, smart pointers | The garbage collector frees memory |
| Pointer arithmetic | Not allowed (except with `unsafe`) |
| Buffer overflows | Index checks: out-of-range access panics with a clear message |
| Header files, `#include`, macros | Packages and `import` |
| Make / CMake / Bazel | `go build` |
| Undefined behaviour | Defined behaviour almost everywhere |
| Templates | Generics (simpler, less powerful) |

Go is usually somewhat slower than optimised C++, and the garbage collector means you do not control exactly when memory is freed. In return you get much faster development, faster builds and far fewer memory bugs.

### 3.7 Go vs Rust

These two are often compared because both are modern, compiled and produce single binaries.

| | Go | Rust |
| --- | --- | --- |
| Main goal | Simplicity and productivity for networked services | Maximum performance and safety without a GC |
| Memory | Garbage collector | Ownership and borrowing checked at compile time |
| Data races | Possible; found with the race detector (`-race`) | Prevented at compile time |
| Learning curve | Days to be productive | Weeks to months |
| Compile speed | Very fast | Slow |
| Raw speed | Fast | Faster, more predictable latency |
| Typical use | Services, cloud tools, CLIs | Systems software, browsers, embedded, performance-critical libraries |

A good summary: **Go optimises for the team's time; Rust optimises for the machine's time.** Both are excellent; many companies use both.

Here is a data race that Rust would reject at compile time. Go compiles it, but its race detector finds it:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { counter++ }) // many goroutines write one variable: a data race
	}
	wg.Wait()
	fmt.Println("counter is probably not 1000:", counter)
}
```

Running it normally prints a number that may be 1000 or less, and changes between runs. Running it with `go run -race .` prints a `WARNING: DATA RACE` report showing both conflicting lines and exits with status 66. You will learn to fix it (with a mutex, an atomic or a channel) in `02.advanced/05.concurrency`.

### 3.8 What Go costs you (honest trade-offs)

| Trade-off | What you will notice | Why it is accepted |
| --- | --- | --- |
| `if err != nil` everywhere | Error handling is verbose | Every failure path is visible and handled where it happens |
| Less expressive type system | No sum types/enums with data, no pattern matching | The language stays small and fast to compile |
| Garbage collector | Some CPU and memory overhead; no manual control of freeing | No memory-management bugs; short pauses |
| Simple generics | Less powerful than Rust traits or C++ templates | Readable code, fast compiles |
| Nil pointers exist | You can still get a `nil pointer dereference` panic | Simplicity; zero values everywhere |
| Fewer features in general | Sometimes you write a few more lines | Any Go programmer can read any Go code base |

### 3.9 Common mistakes when coming from another language

| Mistake | Fix |
| --- | --- |
| Building class hierarchies with embedding | Prefer small interfaces and plain structs |
| Using `panic` like an exception | Return an `error`; panic only for programmer bugs |
| Making a huge interface "for future flexibility" | Define small interfaces where they are **used**, not where types are defined |
| Ignoring errors with `_` | Handle or return every error |
| Writing getters/setters for every field | Use exported fields unless you need to protect an invariant |
| Starting goroutines with no way to stop them | Every goroutine needs a clear end (taught in `02.advanced/05.concurrency`) |
| Fighting `gofmt` | Let it format on save and forget about style |

### 3.10 Practice

1. Pick the language you know best. Write five lines comparing it with Go, using the table in 3.2.
2. In the `Shape` example, add a `Triangle` type with `Base` and `Height`. Do you need to change the `Shape` interface?
3. Run the data-race example normally three times, then with `go run -race .`. What do you see?
4. Convert one small script you wrote in another language into Go. What took more lines? What did the compiler catch?
5. Explain "Go optimises for the team's time" to a friend in two sentences.

---

## Summary

- Go was designed at Google from **2007** by **Griesemer, Pike and Thompson**, released in **2009**, and reached **1.0 in 2012**. New major versions come every **February and August**; the latest two are supported (today **1.27** and **1.26**).
- It was built for **multicore, networked servers** and **large teams**: simple and readable, fast to build, easy concurrency, safe, good performance, great tooling, single-binary deployment.
- It deliberately leaves out **inheritance, exceptions, overloading, implicit conversions, macros and pointer arithmetic**.
- The **Go 1 compatibility promise** means old code keeps working.
- Go dominates **cloud infrastructure** (Docker, Kubernetes, Terraform, Prometheus), is very popular for **back ends and CLIs**, and is not the first choice for ML research, browser UIs, mobile apps or hard real-time systems.
- Compared with other languages, Go trades some expressiveness and raw speed for **simplicity, fast builds, easy concurrency and easy deployment**.

## You are ready to move on when

- [ ] You can tell the story of why Go was created, in two minutes.
- [ ] You can list at least five design goals and five things Go left out on purpose.
- [ ] You can name ten real programs written in Go and two areas where Go is not the best choice.
- [ ] You can compare Go with a language you know, including its costs.
- [ ] You have run the example programs in this topic (after [installing Go](../03.setup/README.md#1-install-go), or in the [Playground](https://go.dev/play)).

---

[← 01.welcome](../01.welcome/README.md) | [↑ 00.introduction](../README.md) | [03.setup →](../03.setup/README.md)
