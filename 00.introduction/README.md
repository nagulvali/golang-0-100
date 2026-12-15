# 00.introduction: Introduction

> **Level:** Beginner · **Topics:** 8 · **Lessons:** 20
>
> All commands and examples in this part are tested with **Go 1.27** (go1.27.5). Features that need a newer Go than your `go.mod` allows say so.

## Goal

Understand what Go is, install it, write and run your first program, and learn the tools you will use every day. After this part you can create a module, write and build a program with more than one package, add a dependency, format and vet your code, find any function's documentation yourself, and you have built a small command-line tool with tests.

## Topics

| Folder | What it covers | Lessons |
| --- | --- | --- |
| [01.welcome](01.welcome/README.md) | How this repository works and which learning path fits you. | 2 |
| [02.why-go](02.why-go/README.md) | Where Go came from, what problems it solves, where it is used today, and how it compares with other languages. | 3 |
| [03.setup](03.setup/README.md) | Install Go, manage versions and toolchains, set up an editor with gopls, and understand `GOROOT`, `GOPATH`, `GOBIN` and `GOCACHE`. | 4 |
| [04.first-program](04.first-program/README.md) | Write, run and build your first Go program; exit codes, cross-compiling, version stamping; the Playground. | 3 |
| [05.the-go-command](05.the-go-command/README.md) | The go command: build, run, install, fmt, vet, fix, doc, env, and the build and test caches. | 3 |
| [06.modules-first-look](06.modules-first-look/README.md) | Create a module, split it into packages, add and upgrade your first dependency, and read `go.mod` and `go.sum`. | 2 |
| [07.reading-the-docs](07.reading-the-docs/README.md) | Find answers yourself in `go doc`, pkg.go.dev, the spec, Effective Go and the standard library source. | 2 |
| [08.projects](08.projects/README.md) | A first small project: a greeting CLI with flags, packages and tests. | 1 |

## How to study this part

1. Work through the topics in order. **Read in the topic README**: it holds the full text of every lesson, with runnable examples and their real output. A lesson folder's own README is a short card with a link to its section.
2. Type every example yourself, predict its output before running it, and answer the **Practice** questions at the end of each section.
3. Keep a practice module outside this repository ([How to use this repo](01.welcome/README.md#16-make-a-practice-module-do-this-now)).
4. Finish with the project in the last topic. Start from its `starter/` folder and compare with `reference/` only when you are done.

## You are ready to move on to `01.basics` when

- [ ] `go version` prints 1.27 or newer, your editor formats on save, and `go install` programs run by name.
- [ ] You can write hello world from memory, build it for another operating system, and explain every line.
- [ ] You can create a module, add a second package and a dependency, and explain `go.mod` and `go.sum`.
- [ ] You run `gofmt -l`, `go vet ./...` and `go test ./...` out of habit.
- [ ] You can find the documentation and source of any standard library function in under a minute.
- [ ] Your solution to the greeting CLI passes all the tests.

---

[↑ Home](../README.md) | [01.basics →](../01.basics/README.md)
