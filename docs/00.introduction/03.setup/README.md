# Setup

> **Level:** Beginner · **Lessons:** 4 · Part of [00.introduction](../README.md)
>
> All commands are tested with **Go 1.27** (go1.27.5) on Linux. Where macOS or Windows behave differently, both are shown. The newest release when this was written (December 2026) is **go1.27.5**; always install the newest **patch** release of the newest major version from [go.dev/dl](https://go.dev/dl/).

## Goal

Install Go on any operating system and check it works, run several Go versions side by side, set up an editor with `gopls` so it formats, completes and checks your code as you type, and understand the environment variables (`GOROOT`, `GOPATH`, `GOBIN`, `GOCACHE`, `GOMODCACHE` and friends) that decide where Go keeps things.

## Contents

- [Quick reference](#quick-reference)
- [1. Install Go](#1-install-go)
  - [1.1 What you are installing](#11-what-you-are-installing)
  - [1.2 Check whether Go is already installed](#12-check-whether-go-is-already-installed)
  - [1.3 Pick the right download](#13-pick-the-right-download)
  - [1.4 Verify the download (optional, recommended)](#14-verify-the-download-optional-recommended)
  - [1.5 Install on macOS](#15-install-on-macos)
  - [1.6 Install on Windows](#16-install-on-windows)
  - [1.7 Install on Linux](#17-install-on-linux)
  - [1.8 Go in Docker](#18-go-in-docker)
  - [1.9 Check the installation properly](#19-check-the-installation-properly)
  - [1.10 Troubleshooting](#110-troubleshooting)
  - [1.11 Updating and uninstalling](#111-updating-and-uninstalling)
  - [1.12 Telemetry (what it is and how to control it)](#112-telemetry-what-it-is-and-how-to-control-it)
  - [1.13 Common mistakes](#113-common-mistakes)
  - [1.14 Practice](#114-practice)
- [2. Multiple versions and toolchains](#2-multiple-versions-and-toolchains)
  - [2.1 Why you would need more than one Go version](#21-why-you-would-need-more-than-one-go-version)
  - [2.2 Version names](#22-version-names)
  - [2.3 The `go` and `toolchain` lines in `go.mod`](#23-the-go-and-toolchain-lines-in-gomod)
  - [2.4 `GOTOOLCHAIN`: who decides which Go runs](#24-gotoolchain-who-decides-which-go-runs)
  - [2.5 Where downloaded toolchains go](#25-where-downloaded-toolchains-go)
  - [2.6 Changing a module's Go version](#26-changing-a-modules-go-version)
  - [2.7 Installing a specific version by name (the classic way)](#27-installing-a-specific-version-by-name-the-classic-way)
  - [2.8 Checking which version built a binary](#28-checking-which-version-built-a-binary)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Editor and gopls](#3-editor-and-gopls)
  - [3.1 What gopls is](#31-what-gopls-is)
  - [3.2 Install and update gopls](#32-install-and-update-gopls)
  - [3.3 VS Code](#33-vs-code)
  - [3.4 GoLand (JetBrains)](#34-goland-jetbrains)
  - [3.5 Neovim, Vim, Emacs, Zed, Helix, Sublime](#35-neovim-vim-emacs-zed-helix-sublime)
  - [3.6 Using gopls from the command line](#36-using-gopls-from-the-command-line)
  - [3.7 How gopls finds your code (and why it sometimes doesn't)](#37-how-gopls-finds-your-code-and-why-it-sometimes-doesnt)
  - [3.8 Other tools worth installing now](#38-other-tools-worth-installing-now)
  - [3.9 Common mistakes](#39-common-mistakes)
  - [3.10 Practice](#310-practice)
- [4. GOROOT, GOPATH, GOBIN and GOCACHE](#4-goroot-gopath-gobin-and-gocache)
  - [4.1 The big picture](#41-the-big-picture)
  - [4.2 GOROOT: where Go itself lives](#42-goroot-where-go-itself-lives)
  - [4.3 GOPATH: from "workspace" to "Go's home folder"](#43-gopath-from-workspace-to-gos-home-folder)
  - [4.4 GOBIN: where `go install` puts programs](#44-gobin-where-go-install-puts-programs)
  - [4.5 GOMODCACHE: the module cache](#45-gomodcache-the-module-cache)
  - [4.6 GOCACHE: the build cache](#46-gocache-the-build-cache)
  - [4.7 The other variables you will meet](#47-the-other-variables-you-will-meet)
  - [4.8 Setting variables: three levels](#48-setting-variables-three-levels)
  - [4.9 Reading the settings from a program](#49-reading-the-settings-from-a-program)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Command |
| --- | --- |
| Check Go is installed, and which version | `go version` |
| See where Go lives and where it puts things | `go env GOROOT GOPATH GOBIN GOCACHE GOMODCACHE` |
| See only the settings you changed | `go env -changed` |
| Make tools you install runnable by name | add `$(go env GOPATH)/bin` to your `PATH` |
| Run one command with another Go version | `GOTOOLCHAIN=go1.26.12 go version` |
| Make a module require a newer Go | `go get go@1.27.0` |
| Never download toolchains automatically | `go env -w GOTOOLCHAIN=local` |
| Install the language server | `go install golang.org/x/tools/gopls@latest` |
| Install the debugger | `go install github.com/go-delve/delve/cmd/dlv@latest` |
| Set a Go setting permanently | `go env -w NAME=value` (undo with `go env -u NAME`) |
| Free disk space | `go clean -cache` (build cache), `go clean -modcache` (downloaded modules **and toolchains**) |

---

## 1. Install Go

### 1.1 What you are installing

"Installing Go" means putting one folder on your disk, the **Go distribution**, and making its `bin` folder part of your `PATH`. That folder contains:

```text
go/                     ← this folder is GOROOT
├── bin/
│   ├── go              ← the go command: build, run, test, get, ... (go.exe on Windows)
│   └── gofmt           ← the formatter
├── pkg/tool/<os_arch>/ ← compiler, linker, vet, ... (called by the go command)
├── src/                ← the source of the standard library and of the toolchain itself
├── lib/, misc/, test/  ← extra files
├── go.env              ← the default settings (GOPROXY, GOSUMDB, GOTOOLCHAIN)
└── VERSION             ← e.g. go1.27.5
```

There is no separate runtime to install for the programs you build: everything a Go program needs is compiled into its executable.

### 1.2 Check whether Go is already installed

```console
$ go version
go version go1.27.5 linux/amd64
```

The output has three parts: the word `go version`, the **toolchain version** (`go1.27.5` = major release 1.27, patch 5), and the **platform** it runs on (`linux/amd64`, `darwin/arm64`, `windows/amd64`, ...).

If you see `command not found` (macOS/Linux) or `'go' is not recognized as an internal or external command` (Windows), Go is not installed or its `bin` folder is not on your `PATH`. If you see a version older than 1.26, upgrade: older versions get no security fixes and many examples in this repository will not compile.

### 1.3 Pick the right download

All official downloads are at **[go.dev/dl](https://go.dev/dl/)**. File names follow one pattern:

```text
go1.27.5.linux-amd64.tar.gz
│      │ │     │     └─ format: .tar.gz (Linux, macOS), .pkg (macOS installer), .msi (Windows installer), .zip (Windows)
│      │ │     └─ CPU architecture (GOARCH)
│      │ └─ operating system (GOOS)
│      └─ patch release
└─ major release
```

Find your architecture:

| Your machine | Command | Prints | Pick |
| --- | --- | --- | --- |
| Linux / macOS Intel or AMD 64-bit | `uname -m` | `x86_64` | `amd64` |
| Linux ARM 64-bit (Raspberry Pi 4/5 with 64-bit OS, AWS Graviton) | `uname -m` | `aarch64` | `arm64` |
| Mac with Apple Silicon (M1–M5) | `uname -m` | `arm64` | `darwin-arm64` |
| Windows | `echo $env:PROCESSOR_ARCHITECTURE` (PowerShell) | `AMD64` or `ARM64` | `amd64` or `arm64` |

> **Edge case: Rosetta on Apple Silicon.** If your terminal runs under Rosetta, `uname -m` prints `x86_64` on an M-series Mac. Use the `darwin-arm64` download anyway; an `amd64` Go runs but builds slower, emulated programs.

**Minimum operating systems for Go 1.27:**

| OS | Minimum |
| --- | --- |
| macOS | **13 Ventura** (Go 1.26 was the last to support macOS 12) |
| Windows | Windows 10 / Windows Server 2016 |
| Linux | Kernel 3.2 or later (any distribution from the last decade) |

### 1.4 Verify the download (optional, recommended)

The download page lists a **SHA256 checksum** next to each file. Compare it with the file you downloaded:

```console
$ sha256sum go1.27.5.linux-amd64.tar.gz          # Linux
$ shasum -a 256 go1.27.5.darwin-arm64.pkg         # macOS
PS> Get-FileHash go1.27.5.windows-amd64.msi       # Windows (SHA256 by default)
```

If the printed hash differs from the one on the page, the download is broken or has been tampered with. Download it again.

### 1.5 Install on macOS

**Option A: the official installer (simplest).**

1. Download `go1.27.5.darwin-arm64.pkg` (Apple Silicon) or `go1.27.5.darwin-amd64.pkg` (Intel).
2. Open it and follow the prompts. It installs Go to **`/usr/local/go`** and adds `/usr/local/go/bin` to your `PATH` through the file `/etc/paths.d/go`.
3. **Close and reopen** the terminal (the `PATH` change only applies to new terminals).
4. Check:

```console
$ go version
go version go1.27.5 darwin/arm64
$ which go
/usr/local/go/bin/go
```

**Option B: Homebrew.**

```console
$ brew install go
$ go version
```

Homebrew installs into its own prefix (`/opt/homebrew/...` on Apple Silicon) and upgrades with `brew upgrade go`. It usually gets new releases within a day or two.

> **Do not mix both.** If you install with the `.pkg` *and* Homebrew, whichever comes first in your `PATH` wins, and `go version` may not show the one you just upgraded. See [section 1.10](#110-troubleshooting).

### 1.6 Install on Windows

**Option A: the official MSI installer (simplest).**

1. Download `go1.27.5.windows-amd64.msi` (or `windows-arm64.msi` on ARM laptops).
2. Run it. It installs to **`C:\Program Files\Go`**, adds `C:\Program Files\Go\bin` to the system `PATH`, and adds `%USERPROFILE%\go\bin` (your `GOPATH\bin`) to your user `PATH`.
3. **Close every open terminal and editor window** and open a new one (Windows only reads `PATH` when a program starts).
4. Check in PowerShell or Command Prompt:

```console
PS> go version
go version go1.27.5 windows/amd64
PS> where.exe go
C:\Program Files\Go\bin\go.exe
```

**Option B: a package manager.**

```console
PS> winget install --id GoLang.Go     # winget (built into Windows 10/11)
PS> choco install golang               # Chocolatey
PS> scoop install go                   # Scoop
```

**WSL (Windows Subsystem for Linux).** WSL is a separate Linux system. Go installed on Windows is **not** visible inside WSL and the other way round. If you work inside WSL, install Go there using the Linux steps below.

### 1.7 Install on Linux

**Option A: the official tarball (recommended, always the newest version).**

```console
$ cd ~/Downloads
$ sudo rm -rf /usr/local/go                                 # remove any old version FIRST
$ sudo tar -C /usr/local -xzf go1.27.5.linux-amd64.tar.gz   # creates /usr/local/go
```

> **Edge case: never extract over an existing `/usr/local/go`.** Files deleted between versions would stay behind and produce strange compile errors. Always delete the old folder first, as above.

Add Go to your `PATH`. Put these lines at the end of `~/.profile` (or `~/.bashrc`, `~/.zshrc`, depending on your shell):

```bash
export PATH=$PATH:/usr/local/go/bin
export PATH=$PATH:$HOME/go/bin      # programs you install with `go install` (section 4)
```

Apply the change to the current terminal and check:

```console
$ source ~/.profile
$ go version
go version go1.27.5 linux/amd64
```

**No root access?** Extract into a folder in your home directory instead. Do not extract straight into `$HOME`: the archive creates a folder called `go`, and `~/go` is already the default `GOPATH` ([section 4.3](#43-gopath-from-workspace-to-gos-home-folder)). Use a sub-folder:

```console
$ mkdir -p ~/sdk && tar -C ~/sdk -xzf go1.27.5.linux-amd64.tar.gz   # → ~/sdk/go
$ echo 'export PATH=$HOME/sdk/go/bin:$HOME/go/bin:$PATH' >> ~/.profile
```

**Option B: the distribution's package manager.**

```console
$ sudo apt install golang-go      # Debian / Ubuntu
$ sudo dnf install golang         # Fedora / RHEL
$ sudo pacman -S go               # Arch
$ sudo snap install go --classic  # Snap
```

> **Edge case: distribution packages are often old.** A long-term-support distribution may ship a Go that is a year or more out of date. Check with `go version`. If it is older than the previous major release, use the tarball. (With an older but still recent Go installed, the `go` command can also download a newer toolchain by itself when a project needs one; see [section 2](#2-multiple-versions-and-toolchains).)

### 1.8 Go in Docker

You can build and run Go without installing it on your machine, using the official image:

```console
$ docker run --rm golang:1.27 go version
go version go1.27.5 linux/amd64
$ docker run --rm -v "$PWD":/src -w /src golang:1.27 go run .
```

Tags: `golang:1.27` (newest 1.27.x), `golang:1.27.5` (exact), `golang:1.27-alpine` (smaller), `golang:1.27-bookworm` (Debian). You will build small production images in `05.backend-engineering/15.deployment`.

### 1.9 Check the installation properly

`go version` only proves the `go` command runs. Check the environment too:

```console
$ go env GOROOT GOPATH GOOS GOARCH
/usr/local/go
/home/you/go
linux
amd64
```

Then build and run a real program. Create a folder anywhere (not inside the Go installation):

```console
$ mkdir -p ~/go-practice/check && cd ~/go-practice/check
$ go mod init example.com/check
go: creating new go.mod: module example.com/check
```

Create `main.go`:

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go works!")
	fmt.Println("version:", runtime.Version())
	fmt.Println("platform:", runtime.GOOS+"/"+runtime.GOARCH)
	fmt.Println("CPUs Go can use:", runtime.NumCPU() > 0)
}
```

```console
$ go run .
```

Output (version and platform will match your machine):

```text
Go works!
version: go1.27.5
platform: linux/amd64
CPUs Go can use: true
```

### 1.10 Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `go: command not found` / `'go' is not recognized` | Go's `bin` folder is not on `PATH`, or the terminal was opened before installing | Open a new terminal; check `PATH` contains `/usr/local/go/bin` (or `C:\Program Files\Go\bin`) |
| `go version` shows an old version after upgrading | Another `go` earlier in `PATH` (Homebrew, apt, an old tarball) | `which -a go` (macOS/Linux) or `where.exe go` (Windows) lists them all in order. Remove the extras or reorder `PATH` |
| Strange compile errors in the standard library after an upgrade | New tarball extracted over the old one | `sudo rm -rf /usr/local/go` and extract again |
| `go: go.mod requires go >= 1.27.0 (running go 1.26.12; GOTOOLCHAIN=local)` | Your Go is older than the project needs, and automatic downloads are switched off | Upgrade Go, or allow downloads: `go env -u GOTOOLCHAIN` ([section 2](#2-multiple-versions-and-toolchains)) |
| `warning: both GOPATH and GOROOT are the same directory` | `GOPATH` was set to the installation folder | Unset `GOPATH` (the default `~/go` is fine) |
| Tools you installed (`gopls`, `dlv`) are "not found" | `$(go env GOPATH)/bin` is not on `PATH` | Add it ([section 4.4](#44-gobin-where-go-install-puts-programs)) |
| Downloads fail behind a company proxy | Proxy or firewall blocks `proxy.golang.org` | Set `HTTPS_PROXY`, or your company's `GOPROXY` ([section 4.7](#47-the-other-variables-you-will-meet)) |
| macOS: "cannot be opened because the developer cannot be verified" on a downloaded binary | Gatekeeper | Use the official `.pkg`, or Homebrew |

### 1.11 Updating and uninstalling

- **Update:** install the new version exactly as you installed the first one. The `.pkg` and `.msi` installers remove the old version for you. With the tarball, delete `/usr/local/go` first.
- **Uninstall:**
  - macOS (`.pkg`): `sudo rm -rf /usr/local/go /etc/paths.d/go`
  - Windows: *Settings → Apps → Go Programming Language → Uninstall*
  - Linux (tarball): `sudo rm -rf /usr/local/go` and remove the `PATH` lines from your profile
  - Everything Go downloaded for you lives under `$(go env GOPATH)` (default `~/go`) and `$(go env GOCACHE)`. Delete those too for a full clean-up. The files in the module cache are read-only, so run `go clean -modcache` before deleting `~/go`, or `rm -rf` will complain.

### 1.12 Telemetry (what it is and how to control it)

Since Go 1.23 the toolchain can collect **anonymous usage counters** (which commands crash, which features are used) to help the Go team. By default it is **`local`**: counters are written only to a folder on your machine and **never uploaded**.

```console
$ go telemetry
local
$ go telemetry on     # allow weekly uploads of the anonymous reports
$ go telemetry off    # stop collecting completely
```

It is your choice. Nothing about how Go works changes either way.

### 1.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| Downloading the `amd64` build on an Apple Silicon Mac | Use `darwin-arm64` |
| Extracting a new tarball over the old one | Delete `/usr/local/go` first |
| Keeping the same terminal open after installing | Open a new terminal (or `source ~/.profile`) |
| Installing from apt and getting a two-year-old Go | Use the tarball, or let `GOTOOLCHAIN` fetch newer toolchains |
| Setting `GOROOT` by hand "because a tutorial said so" | Don't. Go finds its own `GOROOT`. Old tutorials predate this |
| Putting your projects inside `/usr/local/go` or `~/go/src` | Put them anywhere else, for example `~/code/myproject` |

### 1.14 Practice

1. Install Go 1.27 (or newer) and run `go version`. Write down exactly what it printed and explain each part.
2. Run `go env GOROOT GOPATH GOOS GOARCH`. Where is Go installed? Where will it put downloaded code?
3. Run `which -a go` or `where.exe go`. Is there more than one `go`? If so, which one runs?
4. Build and run the "Go works!" program from section 1.9.
5. Verify the SHA256 checksum of the file you downloaded.

---

## 2. Multiple versions and toolchains

### 2.1 Why you would need more than one Go version

- A project at work still requires Go 1.26 while your own projects use 1.27.
- You want to try a release candidate (`go1.28rc1`) before it ships.
- You maintain a library and must check it still builds with the oldest Go it supports.
- A bug appeared after an upgrade and you want to compare two versions.

Since **Go 1.21**, the `go` command handles this by itself. You install **one** Go, and it downloads and runs other versions (**toolchains**) when you or a project ask for them.

### 2.2 Version names

| Name | Meaning |
| --- | --- |
| `1.27` | A **language version** (the major release). In `go.mod`, `go 1.27` means "uses Go 1.27 language features" |
| `1.27.0`, `1.27.5` | **Releases**: `1.27.0` is the first release of 1.27, `1.27.5` the fifth patch |
| `1.28rc1` | A **release candidate** of 1.28 |
| `go1.27.5` | A **toolchain** name: the `go1.27.5` download, as printed by `go version` |

Ordering: `1.27 < 1.27rc1 < 1.27rc2 < 1.27.0 < 1.27.1 < ... < 1.28rc1 < 1.28.0`.

> **Edge case: versions before 1.21 had no `.0`.** The first release of Go 1.20 was called `go1.20`, not `go1.20.0`. From 1.21 on, first releases are `go1.21.0`, `go1.22.0`, and so on.

### 2.3 The `go` and `toolchain` lines in `go.mod`

Every module's `go.mod` file has a `go` line. It may also have a `toolchain` line:

```text
module example.com/hello

go 1.27.0

toolchain go1.27.5
```

| Line | Meaning | Since 1.21 it is... |
| --- | --- | --- |
| `go 1.27.0` | This module needs **at least** Go 1.27.0. It also selects the **language version**: features newer than this are compile errors, and some behaviours (like the per-iteration loop variable, added in 1.22) depend on it | a hard **minimum**. An older Go refuses to build the module |
| `toolchain go1.27.5` | *Suggests* a toolchain to use when the current one is older. It never forces a downgrade | optional; only matters when it is newer than the `go` line |

> **Edge case: before Go 1.21 the `go` line was only advisory.** An old Go would try to build a module that asked for a newer version and fail with confusing errors. Since 1.21 it is a hard requirement, and with `GOTOOLCHAIN=auto` the `go` command fetches the needed toolchain instead of failing.

### 2.4 `GOTOOLCHAIN`: who decides which Go runs

The `GOTOOLCHAIN` setting decides what the `go` command does when it starts. The default comes from `$GOROOT/go.env`:

```console
$ cat "$(go env GOROOT)/go.env"
# This file contains the initial defaults for go command configuration.
# Values set by 'go env -w' and written to the user's go/env file override these.
# The environment overrides everything else.

# Use the Go module mirror and checksum database by default.
# See https://proxy.golang.org for details.
GOPROXY=https://proxy.golang.org,direct
GOSUMDB=sum.golang.org

# Automatically download newer toolchains as directed by go.mod files.
# See https://go.dev/doc/toolchain for details.
GOTOOLCHAIN=auto
```

| Value | Behaviour |
| --- | --- |
| `auto` (default) | Use the installed Go, unless the current module's `go`/`toolchain` line needs something **newer**; then download that toolchain and run it. Short for `local+auto` |
| `local` | Always use the installed Go. If a module needs a newer one, fail with an error |
| `path` | Like `local`, but if a newer one is needed, look for it in `PATH` (as `go1.27.0`) instead of downloading. Short for `local+path` |
| `go1.26.12` | Always use exactly this toolchain (download it if needed), whatever `go.mod` says |
| `go1.26.12+auto` | Use `go1.26.12` as the base, but switch to something newer if a module needs it |
| `go1.26.12+path` | Use `go1.26.12` as the base, look in `PATH` for anything newer |

The rules in action. The installed Go is 1.27.5:

```console
$ cd project-with-go-1.26.0       # go.mod says: go 1.26.0
$ go version
go version go1.27.5 linux/amd64   # 1.27.5 is newer than needed: no switch, no downgrade

$ GOTOOLCHAIN=go1.26.12 go version
go: downloading go1.26.12 (linux/amd64)
go version go1.26.12 linux/amd64  # forced, so it runs 1.26.12

$ cd project-with-go-1.27.0       # go.mod says: go 1.27.0
$ GOTOOLCHAIN=go1.26.12+auto go version
go: downloading go1.27.0 (linux/amd64)
go version go1.27.0 linux/amd64   # base 1.26.12 is too old, so it switches to exactly the minimum

$ GOTOOLCHAIN=go1.26.12+path go version
go: cannot find "go1.27.0" in PATH

$ GOTOOLCHAIN=local go version    # in a module that says go 1.99
go: go.mod requires go >= 1.99 (running go 1.27.5; GOTOOLCHAIN=local)
```

Things to notice:

- **`auto` only ever switches up, never down.** A module asking for 1.26.0 is built with your 1.27.5. The language version stays 1.26 (from the `go` line), so 1.27-only features are still compile errors in that module.
- **It switches to the exact minimum needed**, not to the latest release.
- `go version` itself is affected, so it always tells you which toolchain *would* run in the current folder.

### 2.5 Where downloaded toolchains go

Toolchains are downloaded **as modules**, from the same module proxy as ordinary dependencies, and verified against the checksum database. They are stored in the module cache:

```console
$ GOTOOLCHAIN=go1.26.12 go env GOROOT
/home/you/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.12.linux-amd64
```

> **Edge case: `go clean -modcache` deletes downloaded toolchains too.** If you had switched to a downloaded toolchain (for example with `GOTOOLCHAIN=go1.27.5` in your environment), the next command downloads it again, or fails if you are offline.

> **Edge case: offline or locked-down machines.** With `GOTOOLCHAIN=auto` but no network access, a project that needs a newer Go fails at the download step. Either install that version, or set `GOTOOLCHAIN=local` and accept the error message that names the version you need.

### 2.6 Changing a module's Go version

Do not edit the `go` line by hand. Use `go get`, which also updates dependencies if needed:

```console
$ go get go@1.27.0
go: upgraded go 1.26.12 => 1.27.0
$ go get go@1.26
go: downgraded go 1.27.0 => 1.26.12     # "1.26" means "the newest 1.26.x"
$ go get go@1.27.0 toolchain@go1.27.5
go: upgraded go 1.26.12 => 1.27.0
go: added toolchain go1.27.5
$ go get toolchain@none
go: removed toolchain go1.27.5
```

> **Edge case: dependencies can raise your `go` line.** If you add a dependency whose `go.mod` says `go 1.27.5`, `go get` raises **your** module's `go` line to at least `1.27.5`, because your module cannot build with less than its dependencies need. It tells you: `go: upgraded go 1.27.0 => 1.27.5`.

> **Edge case: what `go mod init` writes.** `go mod init` writes the version of the toolchain you ran it with (`go 1.27.5`). Go **1.26.0 only** wrote one version lower (`go 1.25.0`); that was reverted in **1.26.1**. If you want new modules to work with older supported Go versions, lower it right after: `go get go@1.26.0`.

### 2.7 Installing a specific version by name (the classic way)

Before toolchain switching existed, the official way was the `golang.org/dl` wrappers, and they still work. Each one is a small program named after a version:

```console
$ go install golang.org/dl/go1.26.12@latest
$ go1.26.12 download            # downloads the real toolchain into ~/sdk/go1.26.12
$ go1.26.12 version
go version go1.26.12 linux/amd64
$ go1.26.12 run .
$ go install golang.org/dl/gotip@latest && gotip download   # the development version
```

This is also what `GOTOOLCHAIN=path` looks for: a `go1.27.0` command in your `PATH`.

Third-party version managers (`mise`, `asdf`, `goenv`, `gvm`, `g`) also exist. They change which `go` is first in your `PATH` per folder. With built-in toolchain switching you rarely need them; if you use one, remember it and `GOTOOLCHAIN` can both be in play.

### 2.8 Checking which version built a binary

`go version` can read the version out of any Go executable, even one you did not build:

```console
$ go version ./hello
./hello: go1.27.5
$ go version -m ./hello
./hello: go1.27.5
	path	example.com/hello
	mod	example.com/hello	(devel)
	build	-buildmode=exe
	build	-compiler=gc
	build	CGO_ENABLED=1
	build	GOARCH=amd64
	build	GOOS=linux
	build	GOAMD64=v1
	...
```

This is very useful for finding which servers still run binaries built with a Go version that has a known security bug.

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Editing the `go` line in `go.mod` by hand | `go get go@1.27.0` |
| Thinking the `go` line is "the version I used" | It is the **minimum** version the module needs, and its language version |
| Writing `go 1.27.5` in a library | Libraries should require the oldest Go they really need (often `1.N.0` of an older supported release), so more users can use them |
| Expecting `auto` to downgrade to an old project's version | It never downgrades. Force it with `GOTOOLCHAIN=go1.26.12` if you must test with the older one |
| Being surprised by `go: downloading go1.27.0` | That is `GOTOOLCHAIN=auto` doing its job. Use `GOTOOLCHAIN=local` to turn it off |
| Running `go clean -modcache` on a plane | It deletes downloaded toolchains too |

### 2.10 Practice

1. Run `go env GOTOOLCHAIN` and `cat "$(go env GOROOT)/go.env"`. Where does the default come from?
2. In a new module, run `go version` with `GOTOOLCHAIN=go1.26.12`. Where was it downloaded? (`GOTOOLCHAIN=go1.26.12 go env GOROOT`.)
3. Make a module, then `go get go@1.26`. What did it write in `go.mod`? Now use `for i := range 3` in `main.go` and `go run .` with the go line at `go 1.21`. What is the error, and why?
4. Set `GOTOOLCHAIN=local` and create a `go.mod` with `go 1.99`. Run `go build`. Read the error.
5. Run `go version -m` on a program you installed with `go install`.

---

## 3. Editor and gopls

### 3.1 What gopls is

**`gopls`** (pronounced "go please") is the official Go **language server**. A language server is a background program that understands your code and tells your editor about it, using the Language Server Protocol (LSP). Any editor that speaks LSP gets the same Go features:

| Feature | What it does |
| --- | --- |
| Diagnostics | Shows compile errors and `go vet` problems as red/yellow squiggles **while you type** |
| Completion | Suggests names, fields, methods, and adds the `import` for a package you use |
| Hover | Shows the documentation and type of anything under the cursor |
| Go to definition / implementation / type definition | Jumps to where something is declared or which types implement an interface |
| Find references | Lists every place a name is used |
| Rename | Renames a symbol everywhere, safely (not a text search) |
| Format on save | Runs `gofmt` and sorts/adds/removes imports |
| Code actions | "Fill struct", "extract function", "add missing method", apply `go fix` modernizers, ... |
| Inlay hints | Optional grey hints such as parameter names and inferred types |
| Signature help | Shows the parameters of the function you are calling |

### 3.2 Install and update gopls

Most editors install gopls for you. To install or update it yourself:

```console
$ go install golang.org/x/tools/gopls@latest
$ gopls version
golang.org/x/tools/gopls v0.25.0
```

It lands in `$(go env GOPATH)/bin`, which must be on your `PATH` ([section 4.4](#44-gobin-where-go-install-puts-programs)). Update it every few months the same way; new gopls releases add analyses and support for new Go versions. gopls is only supported when built with a recent Go, so after upgrading Go, reinstall gopls.

### 3.3 VS Code

1. Install [VS Code](https://code.visualstudio.com/).
2. Install the **Go** extension by the Go Team at Google (`golang.go`).
3. Open the **folder** that contains `go.mod` (*File → Open Folder*), not a single file.
4. Open a `.go` file. If the extension asks to install or update tools (`gopls`, `dlv`, `staticcheck`), click **Install All**. You can also run the command palette (`Ctrl+Shift+P` / `Cmd+Shift+P`) → **Go: Install/Update Tools**.

Recommended settings (*Preferences → Open User Settings (JSON)*):

```json
{
  "[go]": {
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  },
  "gopls": {
    "ui.semanticTokens": true,
    "ui.diagnostic.staticcheck": true,
    "ui.inlayhint.hints": {
      "parameterNames": true,
      "assignVariableTypes": false
    }
  }
}
```

| Setting | Effect |
| --- | --- |
| `editor.formatOnSave` | `gofmt` your file every time you save |
| `source.organizeImports` | Add missing imports and remove unused ones on save (so the "imported and not used" error mostly disappears) |
| `ui.diagnostic.staticcheck` | Extra checks from [staticcheck](https://staticcheck.dev), shown inline |
| `ui.inlayhint.hints` | Grey hints in the code; turn on what you find useful |

Useful shortcuts (defaults; Mac uses `Cmd` for `Ctrl`): `F12` go to definition, `Shift+F12` find references, `F2` rename, `Ctrl+Space` completion, `Ctrl+.` quick fixes, `F5` run with the debugger.

### 3.4 GoLand (JetBrains)

GoLand is a full IDE dedicated to Go, from JetBrains (free for non-commercial use, paid for commercial use). It does **not** use gopls; it has its own engine with equivalent features, plus a built-in debugger, test runner, database tools and refactorings. Open the folder that contains `go.mod`; GoLand detects the Go SDK from your `PATH` (*Settings → Go → GOROOT* to change it). Turn on *Settings → Tools → Actions on Save → Reformat code* and *Optimize imports*.

### 3.5 Neovim, Vim, Emacs, Zed, Helix, Sublime

All of these use gopls through their LSP support:

| Editor | How |
| --- | --- |
| **Neovim** (0.11+) | Built-in LSP. With `nvim-lspconfig` installed: `vim.lsp.enable('gopls')` |
| **Vim** | The `vim-go` plug-in (uses gopls), or an LSP plug-in such as `vim-lsp` |
| **Emacs** | `eglot` (built in since Emacs 29) or `lsp-mode`, with `go-mode` or `go-ts-mode` |
| **Zed** | Go support built in; uses gopls automatically |
| **Helix** | Built in; just have `gopls` on your `PATH` (`hx --health go` to check) |
| **Sublime Text** | The `LSP` and `LSP-gopls` packages |

A minimal Neovim configuration that formats and organises imports on save:

```lua
vim.lsp.enable('gopls')

vim.api.nvim_create_autocmd('BufWritePre', {
  pattern = '*.go',
  callback = function()
    -- organise imports, then format
    local params = vim.lsp.util.make_range_params(0, 'utf-8')
    params.context = { only = { 'source.organizeImports' } }
    local result = vim.lsp.buf_request_sync(0, 'textDocument/codeAction', params, 1000)
    for _, res in pairs(result or {}) do
      for _, action in pairs(res.result or {}) do
        if action.edit then vim.lsp.util.apply_workspace_edit(action.edit, 'utf-8') end
      end
    end
    vim.lsp.buf.format({ async = false })
  end,
})
```

### 3.6 Using gopls from the command line

gopls also works without an editor, which is handy for scripts and for understanding what your editor shows you:

```console
$ gopls check main.go
/home/you/vet/main.go:13:13-20: show passes lock by value: example.com/vet.Counter contains sync.Mutex
/home/you/vet/main.go:18:14-16: fmt.Printf format %d has arg name of wrong type string
/home/you/vet/main.go:21:2: self-assignment of x
/home/you/vet/main.go:24:5-15: identical expressions on the left and right side of the '==' operator
```

These are the same diagnostics your editor underlines (gopls runs the `go vet` analyzers plus a few extra ones). Other sub-commands: `gopls definition file.go:#offset`, `gopls references`, `gopls rename`, `gopls format`. Run `gopls help` for the list.

### 3.7 How gopls finds your code (and why it sometimes doesn't)

gopls works on **modules**. When you open a folder, it looks for `go.mod` (or `go.work`) in that folder or above it, and loads the packages it finds. Most "gopls doesn't work" problems come from this:

| Symptom | Cause | Fix |
| --- | --- | --- |
| "No packages found for open file" / no completion | You opened a single file or a folder with no `go.mod` above it | Open the module's root folder; run `go mod init` if there is no `go.mod` |
| It works in one project but not the other one in the same window | Two modules in one workspace | Open each module separately, or create a `go.work` that lists them: `go work init ./a ./b` |
| A file shows errors like "no packages found" while others work | The file has a **build constraint** (`//go:build linux` while you are on macOS, or `//go:build integration`) | That file is ignored for your platform. Set `"gopls": {"build.buildFlags": ["-tags=integration"]}` or `GOOS` in `"build.env"` |
| Red squiggles that `go build` doesn't show | gopls is older than your Go, or still loading | Update gopls; wait for indexing; *Go: Restart Language Server* |
| Imports are not added automatically | `organizeImports` on save is off | See the VS Code settings above |
| Everything is slow on a huge repository | gopls loads every package | Open a smaller folder, or set `"build.directoryFilters": ["-node_modules", "-vendor"]` |

To see what gopls is doing, turn on its log: in VS Code, *Output* panel → choose *gopls (server)*. On the command line, `gopls -rpc.trace -v check main.go`.

### 3.8 Other tools worth installing now

| Tool | Install | What it is for |
| --- | --- | --- |
| **Delve** (`dlv`) | `go install github.com/go-delve/delve/cmd/dlv@latest` | The Go debugger: breakpoints, stepping, inspecting variables. Editors use it for "Run and Debug" |
| **staticcheck** | `go install honnef.co/go/tools/cmd/staticcheck@latest` | The most widely used extra linter |
| **golangci-lint** | see [golangci-lint.run](https://golangci-lint.run/welcome/install/) | Runs many linters at once; common in CI |

You will learn all of them properly in `03.pro/08.tooling`. For now, gopls (+ format on save) is enough.

### 3.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Opening a single `.go` file in the editor | Open the folder that has `go.mod` |
| Opening the parent folder of many projects | Open one module, or use `go.work` |
| Formatting by hand | Turn on format-on-save; never think about formatting again |
| Never updating gopls | `go install golang.org/x/tools/gopls@latest` after each Go upgrade |
| Installing gopls with `go get` | `go get` only edits `go.mod` in modern Go. Use `go install ...@latest` |
| Ignoring yellow (warning) squiggles | They are usually `vet` findings: real bugs. Read them |

### 3.10 Practice

1. Install an editor with Go support and gopls. Open your practice module folder.
2. Type `fmt.Prin` and look at the completions. Choose `Println`. Did the `import "fmt"` appear by itself?
3. Hover over `Println`. What does the documentation say it returns?
4. Write `fmt.Printf("%d\n", "text")`. What does gopls underline, and what does it say?
5. Rename a variable with the editor's rename command (`F2` in VS Code). Then try *Find references*.
6. Run `gopls check main.go` on a file with a mistake.

---

## 4. GOROOT, GOPATH, GOBIN and GOCACHE

### 4.1 The big picture

The `go` command reads a few environment variables that decide **where things are**. You rarely need to change any of them. But knowing them explains where your programs, your downloads and your disk space went.

| Variable | What it points to | Default | Should you set it? |
| --- | --- | --- | --- |
| `GOROOT` | The Go installation (compiler, standard library) | Found automatically from where `go` runs | **No** |
| `GOPATH` | Your Go "home": downloaded modules and installed programs | `~/go` (`%USERPROFILE%\go` on Windows) | Usually no |
| `GOBIN` | Where `go install` puts programs | empty, meaning `$GOPATH/bin` | Optional |
| `GOMODCACHE` | Downloaded module source (and toolchains) | `$GOPATH/pkg/mod` | Rarely |
| `GOCACHE` | The build cache (compiled packages, test results) | your OS cache folder + `/go-build` | Rarely |
| `GOENV` | The file `go env -w` writes to | your OS config folder + `/go/env` | No |

See them all:

```console
$ go env GOROOT GOPATH GOBIN GOMODCACHE GOCACHE GOENV
/usr/local/go
/home/you/go

/home/you/go/pkg/mod
/home/you/.cache/go-build
/home/you/.config/go/env
```

(The empty line is `GOBIN`: not set, so `$GOPATH/bin` is used.)

### 4.2 GOROOT: where Go itself lives

`GOROOT` is the folder of the Go installation from [section 1.1](#11-what-you-are-installing). The standard library (`fmt`, `net/http`, ...) is compiled from `$GOROOT/src`.

```console
$ go env GOROOT
/usr/local/go
$ ls "$(go env GOROOT)/src/fmt"
doc.go
errors.go
errors_test.go
example_test.go
export_test.go
fmt_test.go
format.go
gostringer_example_test.go
print.go
scan.go
scan_test.go
state_test.go
stringer_example_test.go
stringer_test.go
```

That is the real source code of the `fmt` package you will use in your first program. You can read it any time; [Reading the docs](../07.reading-the-docs/README.md) shows how.

**Do not set `GOROOT`.** The `go` command works it out from its own location. Setting it by hand is the classic way to end up with a `go` from one version using the standard library of another, which produces bizarre errors. Old tutorials told you to set it; that has been unnecessary for many years.

```console
$ go env -w GOROOT=/somewhere
go: GOROOT cannot be modified
```

> **Edge case: a switched toolchain has its own GOROOT.** When `GOTOOLCHAIN` switches versions ([section 2.5](#25-where-downloaded-toolchains-go)), `go env GOROOT` prints the folder of the downloaded toolchain inside the module cache.

> **Edge case: `runtime.GOROOT()` is deprecated (Go 1.24).** Programs should not ask where Go was installed at run time; a compiled program usually runs on machines with no Go installed at all.

### 4.3 GOPATH: from "workspace" to "Go's home folder"

**History, because you will meet it in old tutorials.** Before modules (Go 1.11, default since 1.16), *all* Go code had to live inside `$GOPATH/src`, organised by import path:

```text
~/go/                          ← GOPATH, the OLD way (GOPATH mode)
├── src/github.com/you/app/    ← your code HAD to be here
├── src/github.com/lib/pq/     ← and every dependency, one version only
├── pkg/                       ← compiled packages
└── bin/                       ← installed programs
```

That made it impossible to have two versions of a dependency and forced every project into one folder tree. **Modules replaced it.** Today your code can live **anywhere**, and `GOPATH` is just where Go stores things for you:

```text
~/go/                          ← GOPATH, the MODERN meaning
├── bin/                       ← programs installed with `go install`  (GOBIN)
└── pkg/
    └── mod/                   ← downloaded modules, every version      (GOMODCACHE)
        ├── cache/download/    ← the original zip files and checksums
        ├── golang.org/toolchain@v0.0.1-go1.26.12.linux-amd64/   ← downloaded toolchains
        └── rsc.io/quote@v1.5.2/                                  ← one folder per module version
```

Rules and edge cases:

- **Leave it at the default** unless you have a reason (for example, your home folder is small, or on a network drive).
- **Must be absolute.** `go env -w GOPATH=relative` fails with `go: GOPATH entry is relative; must be absolute path: "relative"`.
- **Must not equal GOROOT.** Go warns: `warning: both GOPATH and GOROOT are the same directory`.
- **It can be a list** (`:`-separated on Unix, `;` on Windows). Only the **first** entry is used for `bin` and `pkg/mod`. This only made sense in GOPATH mode; avoid it.
- **Do not put your projects in `~/go/src`.** It still works but is a leftover of GOPATH mode and confuses tools. Use `~/code/project` or any folder you like.
- **GOPATH mode still exists** behind `GO111MODULE=off`, for very old code. You should never need it. `GO111MODULE` itself should be left unset (the default means "modules on").

### 4.4 GOBIN: where `go install` puts programs

`go install` builds a program and copies the executable into **`GOBIN`**, or `$GOPATH/bin` when `GOBIN` is empty:

```console
$ go install golang.org/x/example/hello@latest
go: downloading golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
$ ls "$(go env GOPATH)/bin"
gopls
hello
$ hello
Hello, world!
```

That last command only works if the folder is on your `PATH`. Add it once, permanently:

```bash
# macOS / Linux: add to ~/.profile, ~/.bashrc or ~/.zshrc
export PATH="$PATH:$(go env GOPATH)/bin"
```

```console
# Windows: the MSI installer already added %USERPROFILE%\go\bin to your PATH.
# If you changed GOPATH or GOBIN, add the new folder in:
#   Settings → System → About → Advanced system settings → Environment Variables
```

To send installs somewhere else:

```console
$ go env -w GOBIN=$HOME/bin
$ go install golang.org/x/example/hello@latest   # → ~/bin/hello
```

> **Edge case: cross-compiled installs.** With `GOOS`/`GOARCH` set to another platform, `go install` puts the binary in a sub-folder named after the platform, and refuses to install at all if `GOBIN` is set:
>
> ```console
> $ GOOS=windows go install .
> $ ls ~/go/bin/windows_amd64/
> greet.exe
> $ GOBIN=/tmp/gb GOOS=windows go install .
> go: cannot install cross-compiled binaries when GOBIN is set
> ```
>
> For cross-compiling, use `go build -o` instead ([go run vs go build](../04.first-program/README.md#2-go-run-vs-go-build)).

### 4.5 GOMODCACHE: the module cache

Every module you download is extracted **once** into `GOMODCACHE` (default `$GOPATH/pkg/mod`) and shared by all your projects. Two projects using `rsc.io/quote v1.5.2` share one copy. Different versions sit side by side.

```console
$ ls -ld "$(go env GOMODCACHE)/rsc.io/quote@v1.5.2"
dr-xr-xr-x 3 you you 4096 Dec 15 10:57 /home/you/go/pkg/mod/rsc.io/quote@v1.5.2
```

Notice `dr-xr-xr-x`: **files in the module cache are read-only**, on purpose. Their content is verified against `go.sum`, and editing them would silently change every project that uses that version. Consequences:

- Your editor's "go to definition" can open them, but cannot save changes. To change a dependency, use a `replace` directive ([Adding a dependency](../06.modules-first-look/README.md#2-adding-a-dependency)) or a workspace.
- `rm -rf ~/go/pkg/mod` fails with "Permission denied". Use `go clean -modcache`, which fixes the permissions first and deletes everything (including downloaded toolchains).
- If you really need writable files (some tools do), build with `-modcacherw`.

### 4.6 GOCACHE: the build cache

When the `go` command compiles a package, it stores the result in **`GOCACHE`**, keyed by a hash of everything that affects the result: the source files, the Go version, the flags, the target platform, the dependencies. The next build with the same inputs reuses it. This is why the second build of anything is nearly instant.

| OS | Default `GOCACHE` |
| --- | --- |
| Linux | `~/.cache/go-build` (or `$XDG_CACHE_HOME/go-build`) |
| macOS | `~/Library/Caches/go-build` |
| Windows | `%LocalAppData%\go-build` |

You never need to clean it for correctness: it is keyed so that a stale entry is impossible (one exception: changes to **C libraries** used through cgo are not detected). It also stores **test results** (so an unchanged test prints `(cached)`) and the executables made by `go run` (since Go 1.24). Go deletes entries not used for a while by itself. The full story, with measurements, is in [go env and the build cache](../05.the-go-command/README.md#3-go-env-and-the-build-cache).

```console
$ du -sh "$(go env GOCACHE)"
116M	/home/you/.cache/go-build
$ go clean -cache          # delete it all; the next build is slower, nothing else changes
```

> **Edge case: `GOCACHE=off` no longer works.** It was removed in Go 1.12, because the go command needs a cache. Use a temporary folder if you want a throw-away cache: `GOCACHE=$(mktemp -d) go build`.

### 4.7 The other variables you will meet

| Variable | What it does | Typical value |
| --- | --- | --- |
| `GOOS`, `GOARCH` | Target operating system and CPU for builds | `linux`, `amd64` (defaults to your machine) |
| `CGO_ENABLED` | Allow calling C code (needs a C compiler) | `1` if a C compiler is found, otherwise `0` |
| `GOPROXY` | Where modules are downloaded from | `https://proxy.golang.org,direct` |
| `GOSUMDB` | Checksum database that verifies downloads | `sum.golang.org` |
| `GOPRIVATE` | Module paths that are private: skip the proxy and checksum database | `github.com/yourcompany/*` |
| `GOFLAGS` | Flags added to every `go` command | `-mod=mod`, `-buildvcs=false` |
| `GOTOOLCHAIN` | Which toolchain runs ([section 2](#2-multiple-versions-and-toolchains)) | `auto` |
| `GOTMPDIR` | Where temporary build folders are made | empty (system temp folder) |
| `GOWORK` | Which `go.work` file is used | empty (search upward), or `off` |
| `GODEBUG`, `GOEXPERIMENT` | Runtime/compatibility settings and experimental features | covered in `03.pro/01.how-go-works` |

`go help environment` describes every one of them.

### 4.8 Setting variables: three levels

A setting can come from three places. **Higher in the list wins:**

1. **The process environment**, for one command or one shell: `GOOS=windows go build` or `export GOFLAGS=-mod=mod`.
2. **The user config file**, written by `go env -w` and stored at `go env GOENV`.
3. **The defaults**: `$GOROOT/go.env`, then built-in defaults.

```console
$ go env -w GOBIN=/tmp/mybin       # level 2: saved for all future commands
$ cat "$(go env GOENV)"
GOBIN=/tmp/mybin
$ go env -changed                  # everything that differs from the defaults
GOBIN='/tmp/mybin'
$ GOBIN=/tmp/override go env GOBIN # level 1 beats level 2
/tmp/override
$ GOBIN=/x go env -w GOBIN=/y      # writing level 2 while level 1 is set:
warning: go env -w GOBIN=... does not override conflicting OS environment variable
$ go env -u GOBIN                  # remove it from the config file
$ go env GOBIN                     # back to the default (empty → $GOPATH/bin)

```

| OS | `GOENV` file |
| --- | --- |
| Linux | `~/.config/go/env` |
| macOS | `~/Library/Application Support/go/env` |
| Windows | `%AppData%\go\env` |

`go env -w` checks values before saving them:

```console
$ go env -w GOOS=plan10
go: unsupported GOOS/GOARCH pair plan10/amd64
$ go env -w GOPATH=relative
go: GOPATH entry is relative; must be absolute path: "relative"
```

Use `go env -json` when a script needs to read settings:

```console
$ go env -json GOOS GOARCH
{
	"GOARCH": "amd64",
	"GOOS": "linux"
}
```

### 4.9 Reading the settings from a program

Your own programs can read environment variables with `os.Getenv`. This is handy to see that `go run` passes your environment through:

```go
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("GOOS of this binary:", runtime.GOOS)
	fmt.Println("GOARCH of this binary:", runtime.GOARCH)
	fmt.Printf("MY_SETTING=%q\n", os.Getenv("MY_SETTING"))

	v, ok := os.LookupEnv("MY_SETTING")
	fmt.Println("set?", ok, "value:", v)
}
```

Output (with `MY_SETTING` not set; platform depends on your machine):

```text
GOOS of this binary: linux
GOARCH of this binary: amd64
MY_SETTING=""
set? false value: 
```

```console
$ MY_SETTING=hello go run .
GOOS of this binary: linux
GOARCH of this binary: amd64
MY_SETTING="hello"
set? true value: hello
```

`os.Getenv` cannot tell "not set" from "set to an empty string"; `os.LookupEnv` can.

### 4.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Setting `GOROOT` in your shell profile | Remove it. Go finds itself |
| Setting `GOPATH` to the project folder | Leave the default; projects live anywhere |
| Keeping code in `~/go/src/...` because a tutorial said so | That is GOPATH mode, from before 2018. Use any folder with a `go.mod` |
| Installed tools are "not found" | Add `$(go env GOPATH)/bin` to `PATH` |
| `rm -rf ~/go/pkg/mod` fails | `go clean -modcache` |
| Editing a dependency's file inside the module cache | It is read-only on purpose. Use `replace` or a workspace |
| `go clean -cache` "to fix" a build | It almost never fixes anything (cgo C-library changes are the exception). Read the error instead |
| Setting `GO111MODULE=on` everywhere | Unnecessary since 1.16. Unset it |

### 4.11 Practice

1. Run `go env GOROOT GOPATH GOBIN GOMODCACHE GOCACHE GOENV`. Explain each line.
2. Install `golang.org/x/example/hello@latest` and run `hello`. If it is not found, fix your `PATH`.
3. Use `go env -w` to set `GOBIN` to another folder, install `hello` again, then undo it with `go env -u`. Check with `go env -changed`.
4. Try to delete one file inside `$(go env GOMODCACHE)`. What happens and why?
5. Check how big your build cache is. Run `go clean -cache`, then build a program twice and notice the difference in speed.
6. Run the `os.LookupEnv` program with and without `MY_SETTING=` (empty) set. What is the difference?

---

## Summary

- **Install** from [go.dev/dl](https://go.dev/dl/) (or a package manager that is up to date), put Go's `bin` and `$(go env GOPATH)/bin` on your `PATH`, open a new terminal, and check with `go version` and a real program. Never extract over an old install.
- **One Go is enough.** The `go` line in `go.mod` is the module's minimum version and language version; with `GOTOOLCHAIN=auto` the `go` command downloads a newer toolchain when a module needs one, never an older one. `go get go@1.N` changes a module's version.
- **gopls** gives every editor completion, diagnostics, hover docs, rename and format-on-save. Open the folder with `go.mod`, turn on format and organise-imports on save, and keep gopls updated.
- **Variables:** don't set `GOROOT`; `GOPATH` (default `~/go`) holds `bin` and `pkg/mod`; `GOBIN` is where `go install` writes; `GOMODCACHE` is read-only and cleaned with `go clean -modcache`; `GOCACHE` makes rebuilds fast and never needs cleaning for correctness. Environment beats `go env -w`, which beats the defaults.

## You are ready to move on when

- [ ] `go version` prints 1.27 (or newer) in a fresh terminal.
- [ ] You can explain each part of `go version` output and of `go env GOROOT GOPATH GOBIN GOCACHE`.
- [ ] You can run a command with another Go version using `GOTOOLCHAIN`, and explain when `auto` switches.
- [ ] Your editor formats on save, adds imports and shows errors while you type.
- [ ] Programs you install with `go install` run by name.
- [ ] You know why you should not set `GOROOT` and should not keep code in `~/go/src`.

---

[← 02.why-go](../02.why-go/README.md) | [↑ 00.introduction](../README.md) | [04.first-program →](../04.first-program/README.md)
