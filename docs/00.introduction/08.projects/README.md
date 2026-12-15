# Projects

> **Level:** Beginner · **Lessons:** 1 · Part of [00.introduction](../README.md)
>
> The reference solution is tested with **Go 1.27** (go1.27.5).

## Goal

Put everything from the introduction into practice in one small, real program: create a module, write packages, use the standard library, build for several platforms, format and vet the code, and run a first test suite.

## Contents

- [Projects](#projects-1)
- [How to work on a project](#how-to-work-on-a-project)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Projects

| Folder | Project | You practise | Status |
| --- | --- | --- | --- |
| [01.greeting-cli](01.greeting-cli/README.md) | Greeting CLI | `go mod init`, packages, `flag`, `go run`/`build`/`install`, `gofmt`, `go vet`, `go test`, cross-compiling | ready |

## How to work on a project

1. **Read the spec** in the project's README. Don't open `reference/` yet.
2. **Copy `starter/`** to a folder outside this repository (for example `~/go-practice/greeting`). It compiles, and its tests fail until you implement the code.
3. **Work milestone by milestone.** After each one: `gofmt -l .`, `go vet ./...`, `go test ./...`.
4. **Compare with `reference/`** only when you are done, or after being stuck for more than 30 minutes. Reading a finished solution is a legitimate way to learn: note what is different and why.
5. **Do the stretch goals.** That is where you learn the most.

## You are ready to move on when

- [ ] Your solution passes all the tests in `starter/`.
- [ ] `gofmt -l .` prints nothing and `go vet ./...` is silent.
- [ ] You can build the program for Windows, macOS and Linux with `GOOS`/`GOARCH`.
- [ ] You can explain every line of your program, including why `run` takes `io.Writer` arguments.

---

[← 07.reading-the-docs](../07.reading-the-docs/README.md) | [↑ 00.introduction](../README.md) | [01.basics →](../../01.basics/README.md)
