# Project: Greeting CLI

> **Level:** Beginner · **Time:** ~2–3 hours · **Status:** ready
>
> Part of [00.introduction](../../README.md) › [08.projects](../README.md)
>
> Tested with **Go 1.27** (go1.27.5).

## Goal

Build `greeting`, a command-line program that greets a user by name, in a chosen language, as many times as they ask:

```console
$ greeting
Hello, world!
$ greeting Gopher
Hello, Gopher!
$ greeting -lang es -times 2 Ana
¡Hola, Ana!
¡Hola, Ana!
$ greeting -shout -lang ja Vali
こんにちは、VALIさん！
```

## What you will practise

| Skill | Where it was taught |
| --- | --- |
| A module with two packages (`main` and `greet`) | [Modules first look](../../06.modules-first-look/README.md) |
| `go run`, `go build`, `go install`, cross-compiling | [First program](../../04.first-program/README.md), [The Go command](../../05.the-go-command/README.md) |
| `gofmt`, `go vet`, `go doc` | [The Go command](../../05.the-go-command/README.md#2-go-fmt-go-vet-and-go-doc) |
| Reading documentation (`flag`, `strings`, `slices`, `maps`) | [Reading the docs](../../07.reading-the-docs/README.md) |
| A first test suite with `go test` | explained below; taught in full in `01.basics/16.testing-basics` |

## Specification

### Command line

```text
greeting [flags] [name...]
```

| Flag | Type | Default | Meaning |
| --- | --- | --- | --- |
| `-lang` | string | `en` | Language code. Case-insensitive; surrounding spaces ignored |
| `-times` | int | `1` | How many times to print the greeting. Must be between 1 and 100 |
| `-shout` | bool | `false` | Print in capital letters |
| `-list` | bool | `false` | Print the supported language codes, one per line, sorted, then exit |
| `-version` | bool | `false` | Print `greeting <version>` then exit. The version comes from the build information that Go stamps into the binary |
| `-h`, `-help` | | | Print usage and exit with code 0 (provided by the `flag` package) |

Everything after the flags is the **name**. Several words are joined with a space (`greeting Ada Lovelace` greets `Ada Lovelace`). With no name, the name is `world`.

### Languages

| Code | Template (`%s` is the name) |
| --- | --- |
| `en` | `Hello, %s!` |
| `es` | `¡Hola, %s!` |
| `fr` | `Bonjour, %s !` (note the space before `!`) |
| `de` | `Hallo, %s!` |
| `hi` | `नमस्ते, %s!` |
| `ja` | `こんにちは、%sさん！` |

### Rules and edge cases (the tests check every one)

1. An **empty or blank name** (`""`, `"   "`) greets `world`. A name is **trimmed** of surrounding spaces.
2. A `%` inside the name is printed as is: `100%` → `Hello, 100%!`. (Be careful how you build the string.)
3. An **unknown language** is an error that **wraps** `greet.ErrUnknownLanguage` (so `errors.Is` works) and lists the supported codes. The empty language `""` is unknown too.
4. `-times` outside 1–100, or not a number, is a **usage error**.
5. **Flags after the name are not flags**: `greeting Ada -shout` greets `Ada -shout`. (This is how Go's `flag` package works: parsing stops at the first non-flag.)
6. `-shout=false` is accepted, and `-lang=de` as well as `-lang de`.
7. `-list` and `-version` work without any other argument and ignore the rest.

### Output streams and exit codes

| Situation | stdout | stderr | Exit code |
| --- | --- | --- | --- |
| Success | the greeting(s) | nothing | `0` |
| `-h` / `-help` | nothing | usage text | `0` |
| `-list`, `-version` | the list / the version | nothing | `0` |
| Unknown flag, invalid `-times`, unknown language | nothing | an error message (and usage for flag errors) | `2` |
| Any other failure | nothing | an error message | `1` |

Normal output goes to **stdout**, messages for humans about problems go to **stderr**. That lets people write `greeting > out.txt` and still see errors.

## Folder layout

```text
01.greeting-cli/
├── README.md        ← this spec
├── starter/         ← skeleton that compiles; its tests FAIL until you implement the code
│   ├── go.mod
│   ├── main.go            (TODO: milestone 2)
│   ├── main_test.go       (tests for the command line)
│   └── greet/
│       ├── greet.go       (TODO: milestone 1)
│       └── greet_test.go  (tests for the greetings)
└── reference/       ← a finished implementation (look only when you are done or stuck)
```

Set up your working copy outside this repository:

```console
$ cp -r starter ~/go-practice/greeting
$ cd ~/go-practice/greeting
$ go test ./...
--- FAIL: TestRun ...
--- FAIL: TestGreeting ...
```

Failing tests are the starting point: your job is to make them pass, one milestone at a time.

## Milestones

### Milestone 1: the `greet` package

Implement `Greeting` and `Languages` in `greet/greet.go`.

Hints:

- Store the templates in a `map[string]string` keyed by language code.
- `strings.ToLower` and `strings.TrimSpace` normalise the code and the name.
- `fmt.Errorf("%w: ...", ErrUnknownLanguage)` wraps an error so `errors.Is` finds it.
- `Sprintf(template, name)` is safe when `name` contains `%`, because the name is an **argument**, not part of the format string. Building the format string with `+` would not be.
- `Languages` must be **sorted**: map iteration order is random. Look at `go doc maps.Keys` and `go doc slices.Sorted`.

Check yourself:

```console
$ go test ./greet
ok  	example.com/greeting/greet	0.002s
```

### Milestone 2: the command line

Implement `run` in `main.go`. It receives the arguments **without the program name**, and the writers to use, and it **returns** the exit code. `main` only calls `os.Exit(run(...))`. Why? Because tests can call `run` with a `bytes.Buffer` instead of starting a process, and `os.Exit` would kill the test binary.

Hints:

- `fs := flag.NewFlagSet("greeting", flag.ContinueOnError)` gives you a parser that returns errors instead of exiting. Set `fs.SetOutput(stderr)`.
- `fs.String`, `fs.Int` and `fs.Bool` declare the flags; `fs.Parse(args)` reads them; `fs.Args()` are the leftover words.
- `errors.Is(err, flag.ErrHelp)` detects `-h`.
- `fmt.Fprintln(stdout, ...)` writes to any `io.Writer`.
- `for range n { ... }` repeats n times.
- `debug.ReadBuildInfo()` (package `runtime/debug`) gives the module version for `-version`; see [Stamping a version into the binary](../../04.first-program/README.md#27-stamping-a-version-into-the-binary).

Check yourself:

```console
$ go test ./...
ok  	example.com/greeting	0.003s
ok  	example.com/greeting/greet	0.002s
$ go run . -lang es -times 2 Ana
¡Hola, Ana!
¡Hola, Ana!
```

### Milestone 3: handle errors and edge cases properly

Walk through the **Rules and edge cases** list and try each one by hand:

```console
$ go build -o greeting . && ./greeting -lang xx; echo "exit code: $?"
greeting: unknown language: "xx" (supported: de, en, es, fr, hi, ja)
exit code: 2
$ ./greeting -times 0; echo "exit code: $?"
greeting: -times must be between 1 and 100, got 0
exit code: 2
$ ./greeting -nope; echo "exit code: $?"
flag provided but not defined: -nope
Usage: greeting [flags] [name...]
...
exit code: 2
$ ./greeting Ada -shout
Hello, Ada -shout!
```

Then add **one more test** of your own to `main_test.go` (for example `-lang FR`) and to `greet_test.go`. The tests in this project are **table-driven**: a slice of cases and one loop with `t.Run`. That is the Go way, and you will learn it fully in `01.basics/16.testing-basics`.

### Milestone 4: polish

- `gofmt -l .` prints nothing; `go vet ./...` is silent.
- `go test -race -cover ./...` passes. (The reference solution reaches 100% coverage in `greet` and about 83% in `main`; the missing lines are `main` itself and the `-version` branch.)
- Write a short `README.md` for **your** program: what it does, how to install it (`go install .`), the flags, an example.
- Add doc comments to every exported name. Check with `go doc ./greet`.
- Build it for three platforms and run `file` on the results:

```console
$ GOOS=windows GOARCH=amd64 go build -o dist/greeting-windows-amd64.exe .
$ GOOS=darwin  GOARCH=arm64 go build -o dist/greeting-darwin-arm64 .
$ GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/greeting-linux-amd64 .
$ file dist/*
dist/greeting-darwin-arm64:      Mach-O 64-bit arm64 executable, ...
dist/greeting-linux-amd64:       ELF 64-bit LSB executable, x86-64, ..., statically linked, ...
dist/greeting-windows-amd64.exe: PE32+ executable (console) x86-64, for MS Windows, ...
```

- Install it on your machine and run it from any folder: `go install .`, then `greeting Gopher`.

## What the reference solution looks like

Run the finished program and its tests (only after you tried yourself):

```console
$ cd reference
$ go test -race -cover ./...
ok  	example.com/greeting	1.016s	coverage: 82.9% of statements
ok  	example.com/greeting/greet	1.014s	coverage: 100.0% of statements
$ go build -o greeting . && ./greeting -shout -lang ja Vali
こんにちは、VALIさん！
$ ./greeting -version
greeting (devel)
```

`-version` prints `(devel)` when you build with a plain `go build` from a folder that is not a Git repository. Inside a Git repository with a tag (`git tag v0.1.0`), it prints `greeting v0.1.0` (Go 1.24 or newer).

## Stretch goals

1. **More languages.** Add Italian (`it`), Portuguese (`pt`), Arabic (`ar`) and Korean (`ko`). Which part of the program changes? Which tests?
2. **Time of day.** Add `-time` with `morning`, `evening` or `auto` (use `time.Now().Hour()`): "Good morning, Ana!".
3. **Names from a file or standard input.** With `-f names.txt` (or `-` for standard input), greet every line. Use `bufio.Scanner`. Handle a missing file with a clear error and exit code 1.
4. **Colours.** Print the greeting in colour with ANSI escape codes, but only when stdout is a terminal (`os.Stdout.Stat()` and `ModeCharDevice`) and the `NO_COLOR` environment variable is not set.
5. **Environment default.** Read the default language from the `GREETING_LANG` environment variable; the `-lang` flag overrides it. What if the variable has an invalid value?
6. **Version stamping.** Add `-ldflags "-X main.version=1.0.0"` support so releases show a clean version even when not built from a tag.
7. **An `Example` test.** Write an `ExampleGreeting` function in `greet/example_test.go` with an `// Output:` comment, then look at it with `go doc -ex ./greet`.
8. **Go further:** replace `flag` with sub-commands (`greeting say`, `greeting list`) and read how `flag.NewFlagSet` is used per command.

## Self-review checklist

- [ ] `go test -race ./...` passes and `gofmt -l .` and `go vet ./...` print nothing.
- [ ] Errors go to stderr and the right exit code is returned.
- [ ] `run` takes `io.Writer` arguments and never calls `os.Exit`.
- [ ] No global state is needed to test `run`.
- [ ] Every exported name has a doc comment.
- [ ] I can explain why `greeting Ada -shout` prints `Hello, Ada -shout!`.

---

[← The spec and Effective Go](../../07.reading-the-docs/README.md#2-the-spec-and-effective-go) | [↑ Projects](../README.md) | [Packages and imports →](../../../01.basics/01.program-structure/01.packages-and-imports/README.md)
