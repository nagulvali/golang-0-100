# Welcome

> **Level:** Beginner · **Lessons:** 2 · Part of [00.introduction](../README.md)
>
> All commands and examples in this part are tested with **Go 1.27** (go1.27.5). Features that need a newer Go are marked with the version that added them.

## Goal

Understand how this repository is organised, how to read and practise each lesson, and which learning path fits your background and your goal. By the end of this topic you have a practice folder ready and a study plan you can stick to.

## Contents

- [Quick reference](#quick-reference)
- [1. How to use this repo](#1-how-to-use-this-repo)
  - [1.1 What this repository is](#11-what-this-repository-is)
  - [1.2 The map: eight parts](#12-the-map-eight-parts)
  - [1.3 How a part is laid out](#13-how-a-part-is-laid-out)
  - [1.4 How every section is written](#14-how-every-section-is-written)
  - [1.5 Conventions used in code blocks](#15-conventions-used-in-code-blocks)
  - [1.6 Make a practice module (do this now)](#16-make-a-practice-module-do-this-now)
  - [1.7 How to study a lesson (the loop that works)](#17-how-to-study-a-lesson-the-loop-that-works)
  - [1.8 When you are stuck](#18-when-you-are-stuck)
  - [1.9 Tracking your progress](#19-tracking-your-progress)
  - [1.10 Common mistakes](#110-common-mistakes)
  - [1.11 Practice](#111-practice)
- [2. Learning paths](#2-learning-paths)
  - [2.1 There is one road, with different speeds](#21-there-is-one-road-with-different-speeds)
  - [2.2 Pick a path by background](#22-pick-a-path-by-background)
  - [2.3 Pick a path by goal](#23-pick-a-path-by-goal)
  - [2.4 Pick a pace](#24-pick-a-pace)
  - [2.5 Habits that make any path faster](#25-habits-that-make-any-path-faster)
  - [2.6 Milestones: how to know you are on track](#26-milestones-how-to-know-you-are-on-track)
  - [2.7 Common mistakes](#27-common-mistakes)
  - [2.8 Practice](#28-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Do this |
| --- | --- |
| Know where to start | Read `00.introduction` in order, then `01.basics` |
| Read a lesson | Open the **topic** README (for example `03.setup/README.md`) and go to its numbered section |
| Run an example | Copy it into your practice module, then `go run .` |
| Check you understood | Answer the **Practice** questions at the end of every section |
| Look up a function quickly | `go doc strings.Cut` (see [go doc and pkg.go.dev](../07.reading-the-docs/README.md#1-go-doc-and-pkggodev)) |
| Try code without installing anything | [go.dev/play](https://go.dev/play) (see [Go Playground](../04.first-program/README.md#3-go-playground)) |
| Pick a study order | Section [2.3](#23-pick-a-path-by-goal) and [2.4](#24-pick-a-pace) |

---

## 1. How to use this repo

### 1.1 What this repository is

`golang-0-100` is a complete road map for learning Go, from "I have never written Go" (0) to "I can design, build, test, profile and run Go services in production" (100). It is written to be read **in order**. Every lesson only uses ideas from lessons before it, so you never have to jump ahead to understand something.

It is not a reference manual. The official [spec](https://go.dev/ref/spec) and [package docs](https://pkg.go.dev/std) are the reference, and the [Reading the docs](../07.reading-the-docs/README.md) topic teaches you to use them. This repo is the guided path that tells you **what to learn, in what order, why it matters, and what goes wrong**.

### 1.2 The map: eight parts

| Part | Folder | What you learn | You can... after it |
| --- | --- | --- | --- |
| 0 | `00.introduction` | What Go is, installing it, the `go` command, modules, reading docs | build, run and share a small program |
| 1 | `01.basics` | The whole core language: types, control flow, functions, slices, maps, structs, methods, interfaces, errors, packages, testing | write any everyday program and test it |
| 2 | `02.advanced` | Generics, iterators, advanced errors, interfaces in depth, concurrency and its patterns, advanced testing, modules in depth, the standard library | write concurrent, generic, well-tested libraries |
| 3 | `03.pro` | How Go works inside: compiler, memory, garbage collector, scheduler, reflection, `unsafe`/cgo, performance, tooling, idiomatic Go, security | reason about performance and correctness like a senior Go engineer |
| 4 | `04.dsa` | Data structures and algorithms in Go, and interview practice | solve algorithm problems in idiomatic Go |
| 5 | `05.backend-engineering` | Networking, HTTP servers and clients, REST, auth, gRPC, databases, caching, messaging, CLIs, observability, deployment | build and ship real back-end services |
| 6 | `06.design-patterns` | Go idioms, classic patterns the Go way, architecture, anti-patterns | structure large Go code bases |
| 7 | `07.system-design` | Building blocks, distributed systems, reliability, microservices, case studies | design systems, not just programs |

Each part ends with a **projects** topic that makes you combine everything in that part.

### 1.3 How a part is laid out

Every part follows the same layout:

```text
00.introduction/                  ← a PART
├── README.md                     ← list of topics in this part
├── 03.setup/                     ← a TOPIC
│   └── README.md                 ← a contents list, then THE FULL TEXT of every lesson
└── 08.projects/                  ← every part ends with projects
    └── 01.greeting-cli/
        └── README.md             ← a project spec with milestones
```

The important rule: **the topic README is where you read.** It contains every lesson of the topic as a numbered section (`## 1. ...`, `## 2. ...`), with all examples and their real output. The **Contents** list near the top links to every section, so you can jump straight to a lesson. In the parts that are still planned (`04.dsa` to `07.system-design`), each lesson has its own folder with an outline until its text is written.

Why one long file per topic? Because the lessons of one topic build on each other, and reading them in one place, with one search box (`Ctrl+F` / `Cmd+F`), is faster than clicking through many small files.

### 1.4 How every section is written

Each lesson section follows the same shape, so you always know where to look:

| Part of a section | What it gives you |
| --- | --- |
| Concept | What the thing is and **why** Go has it, in plain words |
| Syntax and examples | Small, complete programs you can run |
| Output | The exact output each program printed on Go 1.27 |
| Under the hood | How it really works, when that helps you use it correctly |
| Edge cases | The surprising corners, each one shown with code |
| Common mistakes | A table: the mistake on the left, the fix on the right |
| Practice | Questions and tasks to check yourself |

### 1.5 Conventions used in code blocks

**Go programs** are complete unless they say otherwise. You can paste them into a file and run them:

```go
package main

import "fmt"

func main() {
	fmt.Println("every example is a complete program")
}
```

Output:

```text
every example is a complete program
```

**Shell commands** start with `$`. Do not type the `$`. Lines without `$` are what the command printed:

```console
$ go version
go version go1.27.5 linux/amd64
```

Your output may differ in the parts that depend on your machine (`linux/amd64` might be `darwin/arm64` or `windows/amd64`; paths, times and hashes differ). Everything else should match. If it does not, read the error carefully: that is a lesson too.

**Windows users:** commands are written for a Unix shell (macOS, Linux, WSL, Git Bash). In PowerShell, most `go` commands are identical. Where the shell matters (setting environment variables, paths), both forms are shown:

```console
$ export GOBIN=$HOME/bin          # macOS / Linux / Git Bash
PS> $env:GOBIN = "$HOME\bin"      # Windows PowerShell
```

**Version markers.** When something needs a recent Go, it says so: "`wg.Go` (Go **1.25**+)". If your Go is older, that feature will not compile. [Multiple versions and toolchains](../03.setup/README.md#2-multiple-versions-and-toolchains) shows how to get the version you need.

**File names.** When an example has more than one file, each file starts with a comment naming it:

```go
// greet.go
package main

func greeting() string { return "hi" }
```

### 1.6 Make a practice module (do this now)

You will type and run hundreds of small programs. Keep them in one place, outside this repository, so you can experiment freely. You need Go installed for this step; if you have not installed it yet, do [Install Go](../03.setup/README.md#1-install-go) first and come back.

```console
$ mkdir -p ~/go-practice/hello
$ cd ~/go-practice/hello
$ go mod init example.com/hello
go: creating new go.mod: module example.com/hello
$ cat > main.go <<'EOF'
package main

import "fmt"

func main() {
	fmt.Println("practice module works")
}
EOF
$ go run .
practice module works
```

For each new experiment, either edit `main.go` or make a new folder with its own `go mod init`. The [Modules first look](../06.modules-first-look/README.md) topic explains exactly what `go mod init` does and why every program needs a module.

> **Tip:** `example.com/...` is a safe module name for practice code. The domain `example.com` is reserved for examples, so it can never clash with a real package.

### 1.7 How to study a lesson (the loop that works)

Reading about code is not the same as being able to write it. Use this loop for every section:

1. **Read the concept** once, quickly.
2. **Predict** what each example prints *before* you run it. Write the prediction down.
3. **Type** the example yourself. Do not copy and paste. Typing forces you to notice every symbol.
4. **Run** it and compare with your prediction. If you were wrong, find out why before moving on.
5. **Break it on purpose.** Remove an import, misspell a name, change a type. Read the error message. You will meet every one of these errors again in your own code, and recognising them quickly is a real skill.
6. **Answer the Practice questions** without looking back.
7. **Explain it** out loud or in a note in three sentences. If you cannot, re-read.

Here is a tiny prediction exercise to try the loop right now. What does this print?

```go
package main

import "fmt"

func main() {
	x := 10
	y := x
	y = y + 5
	fmt.Println(x, y)
	fmt.Println("x" + "y")
	fmt.Println(7 / 2, 7.0 / 2)
}
```

Output:

```text
10 15
xy
3 3.5
```

If you predicted `3.5` for `7 / 2`, good: you just found your first Go surprise. Dividing two integers gives an integer (the fraction is dropped). You will learn exactly why in `01.basics/03.basic-types`.

### 1.8 When you are stuck

Go in this order. Most problems are solved at step 1 or 2.

| Step | What to do |
| --- | --- |
| 1 | **Read the whole error message.** Go's errors name the file, line and column (`./main.go:6:2:`) and usually say exactly what is wrong. |
| 2 | **Look it up offline.** `go doc <package>.<Name>` shows the documentation of any function or type in seconds. |
| 3 | **Shrink the problem.** Copy the failing piece into a new tiny program (or the [Playground](https://go.dev/play)) and delete everything that is not needed to show the problem. |
| 4 | **Search the docs.** [pkg.go.dev](https://pkg.go.dev) for packages, [the spec](https://go.dev/ref/spec) for "is this allowed?" questions, [Effective Go](https://go.dev/doc/effective_go) and the [Go FAQ](https://go.dev/doc/faq) for "why is it like this?". |
| 5 | **Ask.** The [Go Forum](https://forum.golangbridge.org/), the Gophers Slack (`#newbies` channel, invite at [invite.slack.golangbridge.org](https://invite.slack.golangbridge.org/)), or r/golang. Share a Playground link: it lets people run your exact code. |

### 1.9 Tracking your progress

Every topic README ends with a **"You are ready to move on when"** checklist. Copy it into your own notes and tick items as you go. A good rule: do not start the next part until you can tick every box of the current one. Going faster by skipping checks only makes later parts slower.

Keep a short **error diary**: each time an error message confuses you, write the message, the cause and the fix in one line. After a month you will have your own personal FAQ, and you will notice you stop making the same mistakes.

### 1.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Reading lessons without running anything | Run every example; predict first, then run |
| Copy-pasting examples | Type them. The details (`:=` vs `=`, braces, capital letters) are the lesson |
| Jumping to concurrency or frameworks in week one | Finish `00.introduction` and `01.basics` first. Everything later assumes them |
| Practising inside the repository folder | Use a separate practice module (section [1.6](#16-make-a-practice-module-do-this-now)) |
| Skipping the Practice questions | They are the fastest way to find what you did not really understand |
| Learning from a tutorial written for Go 1.12 | Old tutorials use `GOPATH` and `interface{}` everywhere. This repo uses modern Go (1.27). Check the date of anything you read |

### 1.11 Practice

1. Name the eight parts of this repository and, in one sentence each, what you can do after finishing them.
2. Where do you read the full text of a lesson: in the part README, or in the topic README?
3. Create the practice module from section 1.6 and run it.
4. Predict the output of the program in section 1.7 before running it. Then change `7.0 / 2` to `float64(7) / 2` and predict again.
5. Start your error diary with one entry: delete the `import "fmt"` line from your practice program, run it, and record the error.

---

## 2. Learning paths

### 2.1 There is one road, with different speeds

All paths go through the same core: `00.introduction` → `01.basics` → the first half of `02.advanced`. That core is non-negotiable, because everything else is built on it. What changes between paths is **what you emphasise**, **what you can skim** because you already know it from another language, and **which later parts you go to first**.

```text
                         ┌─► 04.dsa ───────────────► (interviews)
00.intro ─► 01.basics ─► 02.advanced ─┼─► 05.backend ─► 06.patterns ─► 07.system-design
                         └─► 03.pro (performance, internals, tooling)
```

### 2.2 Pick a path by background

| Your background | Go fast through | Slow down on | Watch out for |
| --- | --- | --- | --- |
| **New to programming** | Nothing. Do every lesson and every exercise | Everything in `01.basics`; take your time on slices, pointers and interfaces | Do not rush to frameworks. A strong base is the shortest path |
| **Python / Ruby / JavaScript** | Control flow, functions, maps | Static types, slices vs arrays, pointers, interfaces, errors as values, the build step | No exceptions: errors are returned values. No classes: structs + methods + interfaces. Unused variables and imports are compile errors |
| **Java / C# / Kotlin** | Types, control flow, packages | Interfaces (implicit, small), composition instead of inheritance, goroutines instead of thread pools | Don't build deep class hierarchies or "getters for everything". No `try/catch`. No overloading. Generics exist but are used sparingly |
| **C / C++** | Pointers, memory, control flow | Slices, maps, garbage collection, interfaces, goroutines and channels | No pointer arithmetic (without `unsafe`). No header files, no `make` files. Memory is managed for you |
| **Rust** | Types, pattern of explicit errors, modules | Goroutines and channels, the garbage collector, interfaces, the "keep it simple" culture | No ownership or borrow checker. Data races are possible and you find them with `-race` |

### 2.3 Pick a path by goal

| Goal | Order after the core | Can postpone |
| --- | --- | --- |
| **Back-end / API developer** | `02.advanced` (all) → `05.backend-engineering` → `06.design-patterns` → `07.system-design` → `03.pro/07.performance` | `03.pro/06.unsafe-cgo-assembly`, most of `04.dsa` |
| **Cloud / DevOps / platform tooling** (CLIs, Kubernetes operators, infra tools) | `02.advanced` → `05.backend-engineering/13.clis`, `01.networking`, `15.deployment` → `03.pro/08.tooling` → `07.system-design` | `04.dsa`, `06.design-patterns/04.behavioural` |
| **Interviews / problem solving** | `02.advanced/01.generics` and `05.concurrency` → `04.dsa` (all) → `07.system-design` | `03.pro`, most of `05.backend-engineering` |
| **Performance / systems engineer** | `02.advanced` (all) → `03.pro` (all) → `04.dsa/12.advanced-structures` | `06.design-patterns/02.creational` |
| **"I want to know Go deeply"** | Everything, in folder order | Nothing |

### 2.4 Pick a pace

These plans assume you do every example and the practice questions. Hours are per week.

| Plan | Time | Weekly hours | What you get |
| --- | --- | --- | --- |
| **Fast track** | 4 weeks | 15–20 | `00`, `01`, and `02` up to concurrency. You can write and test real programs |
| **Standard** | 12 weeks | 8–10 | `00`–`02`, plus one goal path from 2.3 started. You are productive on a Go team |
| **Deep** | 6–9 months | 6–10 | The whole repository, including all projects |

A sample **fast track**:

| Week | Read | Build |
| --- | --- | --- |
| 1 | All of `00.introduction`; `01.basics` topics 01–07 | The [greeting CLI](../08.projects/README.md) |
| 2 | `01.basics` topics 08–17 | The `01.basics` projects |
| 3 | `02.advanced` topics 01–04 (generics, iterators, errors, interfaces) | Rewrite an earlier project with generics where it helps |
| 4 | `02.advanced` topics 05–07 (concurrency, patterns, testing) | A concurrent program with tests and `-race` |

### 2.5 Habits that make any path faster

- **A little every day beats a lot once a week.** Thirty minutes daily keeps the previous lesson fresh.
- **Build something at the end of every part.** The projects topics exist for this. Projects are where knowledge turns into skill.
- **Read real Go code.** The standard library is beautiful, readable Go. When a lesson uses `strings.Cut`, run `go doc -src strings.Cut` and read how it is written.
- **Use the tools from day one.** Let your editor run `gofmt` on save ([Editor and gopls](../03.setup/README.md#3-editor-and-gopls)), and run `go vet ./...` before you call something done.
- **Write tests early.** As soon as `01.basics/16.testing-basics` is done, write a test for every exercise.

### 2.6 Milestones: how to know you are on track

| After | You should be able to |
| --- | --- |
| `00.introduction` | Install Go, create a module, write/run/build/install a program, add a dependency, find any function's docs |
| `01.basics` | Write a 300-line program with structs, methods, interfaces, error handling and table-driven tests |
| `02.advanced` | Write a concurrent worker pool with cancellation and no data races; write a small generic library |
| `03.pro` | Profile a slow program, explain why something allocates, and fix it |
| `05.backend-engineering` | Ship an HTTP service with a database, auth, logging, metrics and graceful shutdown |
| `07.system-design` | Design a system on a whiteboard and defend each choice |

### 2.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| Skipping `01.basics` because "I already know programming" | Skim it fast instead, but do the exercises. Go's slices, interfaces and errors differ from every other language |
| Learning a web framework before the standard library | `net/http` is production-grade. Learn it first (`05.backend-engineering/02.http-servers`), then frameworks make sense |
| Writing Go "in the accent" of your previous language | Read `06.design-patterns/01.go-idioms` and `03.pro/09.idiomatic-go` once you know the basics |
| Changing path every week | Pick one goal from 2.3 and stick to it for at least a month |
| Only reading, never building | Do every projects topic |

### 2.8 Practice

1. Pick your background row in 2.2. Write down the two things you must slow down on.
2. Pick your goal in 2.3 and your pace in 2.4. Write your plan for the next four weeks with dates.
3. Decide when (time of day) and how long you will study each day.
4. Which three parts of the repository does every path share?

---

## Summary

- The repository has **eight parts** (`00`–`07`). Each part has **topics**; each topic has **lessons**.
- **Read in the topic README.** Its Contents list links to every lesson.
- Every section has the same shape: concept, examples with real output, under the hood, edge cases, common mistakes, practice.
- Keep a **practice module** outside the repo. **Predict, type, run, break, explain.**
- Everyone does `00` → `01` → most of `02`. After that, follow the **path for your goal** at a **pace** you can keep.

## You are ready to move on when

- [ ] You can explain how the repository is organised and where to read each lesson.
- [ ] You have a practice module and ran a program in it (or you will create it right after [Install Go](../03.setup/README.md#1-install-go)).
- [ ] You have chosen a learning path and a pace, and written down a plan.
- [ ] You have started an error diary.

---

[↑ 00.introduction](../README.md) | [02.why-go →](../02.why-go/README.md)
