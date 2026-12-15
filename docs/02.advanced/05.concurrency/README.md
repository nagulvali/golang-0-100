# Concurrency

> **Level:** Intermediate · **Lessons:** 16 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. Features that need a newer Go are marked with the version that added them. Programs that print in a different order on each run say so, and show how to make the order fixed.

## Goal

Goroutines, channels, select, the sync package, atomics and context. By the end of this topic you can run work at the same time safely, stop it cleanly, and find and fix races, deadlocks and leaks.

## Contents

- [Quick reference](#quick-reference)
  - [Go version notes for this topic](#go-version-notes-for-this-topic)
- [1. Concurrency vs parallelism](#1-concurrency-vs-parallelism)
  - [1.1 Two different ideas](#11-two-different-ideas)
  - [1.2 How Go runs your goroutines](#12-how-go-runs-your-goroutines)
  - [1.3 Concurrency without parallelism](#13-concurrency-without-parallelism)
  - [1.4 CPU-bound vs I/O-bound work](#14-cpu-bound-vs-io-bound-work)
  - [1.5 Amdahl's law: why it is never "N cores = N times faster"](#15-amdahls-law-why-it-is-never-n-cores--n-times-faster)
  - [1.6 When concurrency does not help](#16-when-concurrency-does-not-help)
  - [1.7 Go's philosophy: share memory by communicating](#17-gos-philosophy-share-memory-by-communicating)
  - [1.8 Common mistakes](#18-common-mistakes)
  - [1.9 Practice](#19-practice)
- [2. Goroutines](#2-goroutines)
  - [2.1 The `go` statement](#21-the-go-statement)
  - [2.2 Waiting for a goroutine](#22-waiting-for-a-goroutine)
  - [2.3 Arguments are evaluated when the `go` statement runs](#23-arguments-are-evaluated-when-the-go-statement-runs)
  - [2.4 Goroutines in a loop (and the Go 1.22 fix)](#24-goroutines-in-a-loop-and-the-go-122-fix)
  - [2.5 Getting results back](#25-getting-results-back)
  - [2.6 Goroutines are cheap](#26-goroutines-are-cheap)
  - [2.7 Under the hood: the scheduler](#27-under-the-hood-the-scheduler)
  - [2.8 Goroutines have no identity and cannot be killed](#28-goroutines-have-no-identity-and-cannot-be-killed)
  - [2.9 A panic in any goroutine crashes the whole program](#29-a-panic-in-any-goroutine-crashes-the-whole-program)
  - [2.10 `runtime.Goexit`](#210-runtimegoexit)
  - [2.11 No ordering unless you create it](#211-no-ordering-unless-you-create-it)
  - [2.12 Common mistakes](#212-common-mistakes)
  - [2.13 Practice](#213-practice)
- [3. WaitGroup and wg.Go](#3-waitgroup-and-wggo)
  - [3.1 What a `sync.WaitGroup` is](#31-what-a-syncwaitgroup-is)
  - [3.2 The classic pattern: `Add`, `go`, `defer Done`, `Wait`](#32-the-classic-pattern-add-go-defer-done-wait)
  - [3.3 `wg.Go` (Go 1.25+)](#33-wggo-go-125)
  - [3.4 Rule 1: call `Add` before starting the goroutine](#34-rule-1-call-add-before-starting-the-goroutine)
  - [3.5 Rule 2: never copy a WaitGroup](#35-rule-2-never-copy-a-waitgroup)
  - [3.6 Rule 3: the counter must never go negative](#36-rule-3-the-counter-must-never-go-negative)
  - [3.7 More facts about WaitGroup](#37-more-facts-about-waitgroup)
  - [3.8 Recursive work: goroutines that start goroutines](#38-recursive-work-goroutines-that-start-goroutines)
  - [3.9 Limiting concurrency with a semaphore](#39-limiting-concurrency-with-a-semaphore)
  - [3.10 Waiting with a timeout](#310-waiting-with-a-timeout)
  - [3.11 Common mistakes](#311-common-mistakes)
  - [3.12 Practice](#312-practice)
- [4. Channels](#4-channels)
  - [4.1 What a channel is](#41-what-a-channel-is)
  - [4.2 Unbuffered channels are a handshake](#42-unbuffered-channels-are-a-handshake)
  - [4.3 The memory guarantee](#43-the-memory-guarantee)
  - [4.4 Blocking forever = deadlock](#44-blocking-forever--deadlock)
  - [4.5 Workers sending results back](#45-workers-sending-results-back)
  - [4.6 Generators: a goroutine that produces values](#46-generators-a-goroutine-that-produces-values)
  - [4.7 Channels of channels: request and reply](#47-channels-of-channels-request-and-reply)
  - [4.8 `chan struct{}` for signals](#48-chan-struct-for-signals)
  - [4.9 Under the hood](#49-under-the-hood)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [5. Buffered channels](#5-buffered-channels)
  - [5.1 A channel with a queue](#51-a-channel-with-a-queue)
  - [5.2 Unbuffered vs buffered](#52-unbuffered-vs-buffered)
  - [5.3 Producer and consumer at different speeds](#53-producer-and-consumer-at-different-speeds)
  - [5.4 Capacity 1 for a single result: avoid a stuck sender](#54-capacity-1-for-a-single-result-avoid-a-stuck-sender)
  - [5.5 A buffered channel as a semaphore](#55-a-buffered-channel-as-a-semaphore)
  - [5.6 A worker pool fed by a buffered queue](#56-a-worker-pool-fed-by-a-buffered-queue)
  - [5.7 Choosing a buffer size](#57-choosing-a-buffer-size)
  - [5.8 `len` and `cap` are snapshots](#58-len-and-cap-are-snapshots)
  - [5.9 Common mistakes](#59-common-mistakes)
  - [5.10 Practice](#510-practice)
- [6. Direction and close](#6-direction-and-close)
  - [6.1 Directional channel types](#61-directional-channel-types)
  - [6.2 `close`: "no more values will be sent"](#62-close-no-more-values-will-be-sent)
  - [6.3 The rules of closing](#63-the-rules-of-closing)
  - [6.4 Who closes? The sender](#64-who-closes-the-sender)
  - [6.5 Many senders: close after `Wait`, in its own goroutine](#65-many-senders-close-after-wait-in-its-own-goroutine)
  - [6.6 Closing as a broadcast](#66-closing-as-a-broadcast)
  - [6.7 You do not have to close channels](#67-you-do-not-have-to-close-channels)
  - [6.8 Safe "close once" when several parties might close](#68-safe-close-once-when-several-parties-might-close)
  - [6.9 Return receive-only channels from your APIs](#69-return-receive-only-channels-from-your-apis)
  - [6.10 Common mistakes](#610-common-mistakes)
  - [6.11 Practice](#611-practice)
- [7. Select and timeouts](#7-select-and-timeouts)
  - [7.1 `select`: wait on several channel operations](#71-select-wait-on-several-channel-operations)
  - [7.2 Random choice is fair](#72-random-choice-is-fair)
  - [7.3 `default`: non-blocking send and receive](#73-default-non-blocking-send-and-receive)
  - [7.4 Timeouts with `time.After`](#74-timeouts-with-timeafter)
  - [7.5 Timers: `time.NewTimer`, `Stop`, `Reset`](#75-timers-timenewtimer-stop-reset)
  - [7.6 One deadline for the whole loop, not per iteration](#76-one-deadline-for-the-whole-loop-not-per-iteration)
  - [7.7 `break` inside `select` and labelled loops](#77-break-inside-select-and-labelled-loops)
  - [7.8 Tickers: repeating events](#78-tickers-repeating-events)
  - [7.9 Priority between cases](#79-priority-between-cases)
  - [7.10 `select {}` blocks forever](#710-select--blocks-forever)
  - [7.11 The `for`-`select` loop: the shape of a long-running goroutine](#711-the-for-select-loop-the-shape-of-a-long-running-goroutine)
  - [7.12 Edge cases](#712-edge-cases)
  - [7.13 Common mistakes](#713-common-mistakes)
  - [7.14 Practice](#714-practice)
- [8. Nil channels](#8-nil-channels)
  - [8.1 What a nil channel does](#81-what-a-nil-channel-does)
  - [8.2 Accidental nil channels](#82-accidental-nil-channels)
  - [8.3 Disabling a `select` case](#83-disabling-a-select-case)
  - [8.4 Sending only when you have something to send](#84-sending-only-when-you-have-something-to-send)
  - [8.5 Pausing and resuming a source](#85-pausing-and-resuming-a-source)
  - [8.6 Common mistakes](#86-common-mistakes)
  - [8.7 Practice](#87-practice)
- [9. Mutex and RWMutex](#9-mutex-and-rwmutex)
  - [9.1 The problem: a data race](#91-the-problem-a-data-race)
  - [9.2 `sync.Mutex`: one goroutine at a time](#92-syncmutex-one-goroutine-at-a-time)
  - [9.3 The idiomatic shape: mutex next to the data, `defer Unlock`](#93-the-idiomatic-shape-mutex-next-to-the-data-defer-unlock)
  - [9.4 Keep critical sections short](#94-keep-critical-sections-short)
  - [9.5 Mutexes are not re-entrant](#95-mutexes-are-not-re-entrant)
  - [9.6 Never copy a mutex, and never leak protected data](#96-never-copy-a-mutex-and-never-leak-protected-data)
  - [9.7 Maps are not safe for concurrent writes](#97-maps-are-not-safe-for-concurrent-writes)
  - [9.8 `sync.RWMutex`: many readers or one writer](#98-syncrwmutex-many-readers-or-one-writer)
  - [9.9 RWMutex rules and traps](#99-rwmutex-rules-and-traps)
  - [9.10 Several mutexes: always lock in the same order](#910-several-mutexes-always-lock-in-the-same-order)
  - [9.11 Fairness and starvation mode](#911-fairness-and-starvation-mode)
  - [9.12 Mutex or channel?](#912-mutex-or-channel)
  - [9.13 Common mistakes](#913-common-mistakes)
  - [9.14 Practice](#914-practice)
- [10. Once and OnceValue](#10-once-and-oncevalue)
  - [10.1 `sync.Once`: run something exactly once](#101-synconce-run-something-exactly-once)
  - [10.2 `sync.OnceFunc`, `OnceValue`, `OnceValues` (Go 1.21+)](#102-synconcefunc-oncevalue-oncevalues-go-121)
  - [10.3 Panics inside the once-function](#103-panics-inside-the-once-function)
  - [10.4 `Once` does not retry on error](#104-once-does-not-retry-on-error)
  - [10.5 One computation per key](#105-one-computation-per-key)
  - [10.6 Calling `Do` from inside `f` deadlocks](#106-calling-do-from-inside-f-deadlocks)
  - [10.7 `Once` vs `init()` vs a plain variable](#107-once-vs-init-vs-a-plain-variable)
  - [10.8 Common mistakes](#108-common-mistakes)
  - [10.9 Practice](#109-practice)
- [11. sync.Map, sync.Pool and sync.Cond](#11-syncmap-syncpool-and-synccond)
  - [11.1 `sync.Map`: a concurrent map for special cases](#111-syncmap-a-concurrent-map-for-special-cases)
  - [11.2 `sync.Pool`: reuse temporary objects](#112-syncpool-reuse-temporary-objects)
  - [11.3 `sync.Cond`: wait for a condition](#113-synccond-wait-for-a-condition)
  - [11.4 Common mistakes](#114-common-mistakes)
  - [11.5 Practice](#115-practice)
- [12. Atomics](#12-atomics)
  - [12.1 What atomic operations are](#121-what-atomic-operations-are)
  - [12.2 A counter](#122-a-counter)
  - [12.3 Compare-and-swap (CAS) loops](#123-compare-and-swap-cas-loops)
  - [12.4 Flags with `atomic.Bool`, bits with `And` / `Or`](#124-flags-with-atomicbool-bits-with-and--or)
  - [12.5 `atomic.Pointer[T]`: swap a whole value at once](#125-atomicpointert-swap-a-whole-value-at-once)
  - [12.6 `atomic.Value` and its panics](#126-atomicvalue-and-its-panics)
  - [12.7 The old function API and 64-bit alignment](#127-the-old-function-api-and-64-bit-alignment)
  - [12.8 Memory ordering](#128-memory-ordering)
  - [12.9 Atomics or mutex?](#129-atomics-or-mutex)
  - [12.10 Common mistakes](#1210-common-mistakes)
  - [12.11 Practice](#1211-practice)
- [13. Context](#13-context)
  - [13.1 Why `context` exists](#131-why-context-exists)
  - [13.2 `WithCancel` and the `Done` channel](#132-withcancel-and-the-done-channel)
  - [13.3 Timeouts and deadlines](#133-timeouts-and-deadlines)
  - [13.4 Cancellation flows down the tree](#134-cancellation-flows-down-the-tree)
  - [13.5 Saying *why*: `WithCancelCause` and `Cause` (Go 1.20+)](#135-saying-why-withcancelcause-and-cause-go-120)
  - [13.6 Checking the context inside long work](#136-checking-the-context-inside-long-work)
  - [13.7 `WithValue`: request-scoped data only](#137-withvalue-request-scoped-data-only)
  - [13.8 `AfterFunc` and `WithoutCancel` (Go 1.21+)](#138-afterfunc-and-withoutcancel-go-121)
  - [13.9 A realistic example: fan out with a shared timeout](#139-a-realistic-example-fan-out-with-a-shared-timeout)
  - [13.10 Context in HTTP servers and tests](#1310-context-in-http-servers-and-tests)
  - [13.11 The rules of context](#1311-the-rules-of-context)
  - [13.12 Common mistakes](#1312-common-mistakes)
  - [13.13 Practice](#1313-practice)
- [14. errgroup](#14-errgroup)
  - [14.1 What `errgroup` adds](#141-what-errgroup-adds)
  - [14.2 First error wins](#142-first-error-wins)
  - [14.3 `WithContext`: cancel the rest on the first failure](#143-withcontext-cancel-the-rest-on-the-first-failure)
  - [14.4 Limiting concurrency: `SetLimit` and `TryGo`](#144-limiting-concurrency-setlimit-and-trygo)
  - [14.5 Collecting results](#145-collecting-results)
  - [14.6 A pipeline with errgroup](#146-a-pipeline-with-errgroup)
  - [14.7 errgroup vs WaitGroup vs collecting all errors](#147-errgroup-vs-waitgroup-vs-collecting-all-errors)
  - [14.8 Panics and reuse](#148-panics-and-reuse)
  - [14.9 Common mistakes](#149-common-mistakes)
  - [14.10 Practice](#1410-practice)
- [15. Deadlocks and races](#15-deadlocks-and-races)
  - [15.1 Four kinds of concurrency bugs](#151-four-kinds-of-concurrency-bugs)
  - [15.2 Data race vs race condition](#152-data-race-vs-race-condition)
  - [15.3 The Go memory model in one table](#153-the-go-memory-model-in-one-table)
  - [15.4 Races can corrupt values, not just lose updates](#154-races-can-corrupt-values-not-just-lose-updates)
  - [15.5 The race detector in practice](#155-the-race-detector-in-practice)
  - [15.6 Deadlocks the runtime catches, and those it does not](#156-deadlocks-the-runtime-catches-and-those-it-does-not)
  - [15.7 The classic deadlock patterns](#157-the-classic-deadlock-patterns)
  - [15.8 Finding a hang: dump all goroutines](#158-finding-a-hang-dump-all-goroutines)
  - [15.9 Livelock and starvation](#159-livelock-and-starvation)
  - [15.10 Testing concurrent code deterministically with `testing/synctest` (Go 1.25+)](#1510-testing-concurrent-code-deterministically-with-testingsynctest-go-125)
  - [15.11 Common mistakes](#1511-common-mistakes)
  - [15.12 Practice](#1512-practice)
- [16. Goroutine leaks](#16-goroutine-leaks)
  - [16.1 What a goroutine leak is](#161-what-a-goroutine-leak-is)
  - [16.2 The usual causes](#162-the-usual-causes)
  - [16.3 Demonstrating and fixing a leak](#163-demonstrating-and-fixing-a-leak)
  - [16.4 Detecting leaks](#164-detecting-leaks)
  - [16.5 The goroutine leak profile (Go 1.27)](#165-the-goroutine-leak-profile-go-127)
  - [16.6 Catching leaks in tests](#166-catching-leaks-in-tests)
  - [16.7 Design rules that prevent leaks](#167-design-rules-that-prevent-leaks)
  - [16.8 Common mistakes](#168-common-mistakes)
  - [16.9 Practice](#169-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Write | Since |
| --- | --- | --- |
| Run a function concurrently | `go f(x)` | |
| Wait for a group of goroutines | `var wg sync.WaitGroup; wg.Go(f); wg.Wait()` | **1.25** |
| Same, the classic way | `wg.Add(1); go func() { defer wg.Done(); f() }()` | |
| Make a channel | `ch := make(chan int)` (unbuffered), `make(chan int, 10)` (buffered) | |
| Send / receive | `ch <- v` / `v := <-ch` / `v, ok := <-ch` | |
| Say "no more values" | `close(ch)` (only the sender closes) | |
| Read until closed | `for v := range ch { ... }` | |
| Wait on several channels | `select { case v := <-a: ...; case b <- x: ...; default: ... }` | |
| Time out | `case <-time.After(2 * time.Second):` or a `context.WithTimeout` | |
| Disable a `select` case | set that channel variable to `nil` | |
| Protect shared data | `mu.Lock(); defer mu.Unlock()` | |
| Many readers, few writers | `sync.RWMutex` with `RLock`/`RUnlock` | |
| Run something exactly once | `sync.Once`, `sync.OnceFunc`, `sync.OnceValue`, `sync.OnceValues` | 1.21 |
| A lock-free counter | `var n atomic.Int64; n.Add(1)` | 1.19 |
| Cancel work / set a deadline | `ctx, cancel := context.WithTimeout(ctx, d); defer cancel()` | |
| Say why it was cancelled | `context.WithCancelCause`, `context.Cause(ctx)` | 1.20 |
| Run tasks, stop on first error | `g, ctx := errgroup.WithContext(ctx); g.Go(f); err := g.Wait()` | x/sync |
| Limit how many run at once | `g.SetLimit(n)` or a semaphore channel `make(chan struct{}, n)` | x/sync |
| Find data races | `go run -race .` / `go test -race ./...` | |
| Find leaked goroutines | `pprof.Lookup("goroutineleak")` | **1.27** |
| Test time-based code instantly | `synctest.Test(t, func(t *testing.T) { ... })` | 1.25 |

### Go version notes for this topic

| Version | What changed for concurrency |
| --- | --- |
| 1.14 | Goroutines can be preempted at any point (a tight loop no longer freezes the scheduler). |
| 1.19 | Typed atomics: `atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`, ... The memory model was rewritten and made formal. |
| 1.20 | `context.WithCancelCause`, `context.Cause`. |
| 1.21 | `sync.OnceFunc`, `OnceValue`, `OnceValues`; `context.AfterFunc`, `WithoutCancel`, `WithDeadlineCause`, `WithTimeoutCause`. |
| 1.22 | Each loop iteration gets its own loop variable, which removes the classic "all goroutines see the last value" bug. |
| 1.23 | Timers and tickers are freed even if never stopped, and their channels are unbuffered (no stale ticks after `Stop`/`Reset`). `atomic` `And`/`Or`. `sync.Map.Clear`. |
| 1.24 | `sync.Map` uses a faster concurrent hash-trie. `testing.T.Context`. |
| 1.25 | `sync.WaitGroup.Go`. `testing/synctest` is stable. `GOMAXPROCS` respects container CPU limits. `go vet` reports `wg.Add` called inside the new goroutine. |
| 1.26 | Goroutine leak profile as an experiment (`GOEXPERIMENT=goroutineleakprofile`). |
| 1.27 | Goroutine leak profile is generally available. `synctest.Sleep`. The `asynctimerchan` setting is gone: timer channels are always unbuffered. Tracebacks show goroutine labels. |

---

## 1. Concurrency vs parallelism

### 1.1 Two different ideas

People often use the two words as if they meant the same thing. They do not.

| | Concurrency | Parallelism |
| --- | --- | --- |
| What it is | **Structuring** a program as independent tasks that can make progress in overlapping time | **Executing** several tasks at the **same instant** |
| It is about | Design: dealing with many things at once | Execution: doing many things at once |
| Needs more than one CPU core? | No. One core can switch between tasks | Yes. Two things only run at the same instant on two cores |
| Main benefit | Responsiveness, simpler code for many independent jobs, not wasting time while waiting (network, disk) | Speed for CPU-heavy work |
| Go tool | goroutines, channels, `select` | the Go scheduler running goroutines on several OS threads (`GOMAXPROCS`) |

Rob Pike, one of Go's creators, put it like this: *"Concurrency is about dealing with lots of things at once. Parallelism is about doing lots of things at once."*

An everyday picture:

- **One cook, three dishes (concurrency).** The cook puts water on to boil, chops vegetables while it heats, stirs the sauce, goes back to the pasta. Only one pair of hands, but all three dishes make progress.
- **Three cooks, three dishes (parallelism).** Each cook works on a dish at the same moment.
- A well-structured kitchen (concurrent design) can use more cooks if they show up. That is exactly what Go gives you: write the program as independent goroutines, and the runtime runs them in parallel when there are cores available.

```text
Concurrency on 1 core (interleaved):     Parallelism on 2 cores:
core 0: A A B B A C C B A                core 0: A A A A A
                                         core 1: B B B B B
```

### 1.2 How Go runs your goroutines

A **goroutine** is a function running independently (section 2). The Go runtime has a **scheduler** that maps many goroutines onto a few OS threads:

| Name | Meaning |
| --- | --- |
| **G** | a goroutine: its stack, its current instruction, its state |
| **M** | a machine: an OS thread |
| **P** | a processor: a "permission to run Go code". An M must hold a P to run a G |
| `GOMAXPROCS` | the number of Ps, so the maximum number of goroutines **executing Go code** at the same instant |

`GOMAXPROCS` defaults to the number of CPU cores the program may use. Since **Go 1.25**, on Linux it also respects a container's CPU limit (a cgroup limit), and the runtime re-checks the limit periodically. You can read the value with `runtime.GOMAXPROCS(0)` (an argument of 0 only reads), and set it with the `GOMAXPROCS` environment variable or `runtime.GOMAXPROCS(n)`.

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("CPU cores:      ", runtime.NumCPU())
	fmt.Println("GOMAXPROCS:     ", runtime.GOMAXPROCS(0))
	fmt.Println("goroutines now: ", runtime.NumGoroutine())
	fmt.Println("Go version:     ", runtime.Version())
}
```

Output (depends on your machine):

```text
CPU cores:       4
GOMAXPROCS:      4
goroutines now:  1
Go version:      go1.27.1
```

```bash
GOMAXPROCS=1 go run .   # only one goroutine executes Go code at any instant
```

### 1.3 Concurrency without parallelism

With `GOMAXPROCS=1` there is no parallelism at all, yet two goroutines still both make progress. Here they take turns by passing a "ball" through channels (channels are explained in section 4). Each player has its own inbox, so the order is fixed and the output is always the same:

```go
package main

import (
	"fmt"
	"runtime"
)

// player waits for the ball in its inbox, hits it, and sends it to the other side.
func player(name string, in <-chan int, out chan<- int, done chan<- bool) {
	for ball := range in {
		if ball > 6 {
			done <- true
			return
		}
		fmt.Println(name, "hits", ball)
		out <- ball + 1
	}
}

func main() {
	runtime.GOMAXPROCS(1) // one core's worth of execution: no parallelism

	toPing := make(chan int)
	toPong := make(chan int)
	done := make(chan bool)

	go player("ping", toPing, toPong, done)
	go player("pong", toPong, toPing, done)

	toPing <- 1 // serve to ping
	<-done      // somebody received ball 7 and stopped
}
```

Output:

```text
ping hits 1
pong hits 2
ping hits 3
pong hits 4
ping hits 5
pong hits 6
```

Only one goroutine runs at any instant, but both make progress: that is concurrency without parallelism. When `main` returns, the other player (still waiting in its `range`) is simply stopped with the program.

### 1.4 CPU-bound vs I/O-bound work

| Kind of work | Example | What concurrency gives you |
| --- | --- | --- |
| **I/O-bound** (waiting) | HTTP calls, database queries, reading files | Big wins even on one core: while one goroutine waits, others run. 100 requests that each take 100 ms can finish in about 100 ms instead of 10 s |
| **CPU-bound** (computing) | hashing, image resizing, compression | Speed-up limited by the number of cores. More goroutines than cores does not help further |

A simulated I/O-bound job. Each "request" sleeps 100 ms. Ten of them run together:

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func fetch(id int) { time.Sleep(100 * time.Millisecond) } // pretend network call

func main() {
	start := time.Now()
	for i := range 10 {
		fetch(i)
	}
	fmt.Println("sequential:", time.Since(start).Round(100*time.Millisecond))

	start = time.Now()
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() { fetch(i) })
	}
	wg.Wait()
	fmt.Println("concurrent:", time.Since(start).Round(100*time.Millisecond))
}
```

Output (times can be slightly different):

```text
sequential: 1s
concurrent: 100ms
```

A CPU-bound job: summing a large slice in 1 part and in `GOMAXPROCS` parts. The **sum** is always the same; the times depend on your machine:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x % 7 // a bit of work per element
	}
	return s
}

func parallelSum(xs []int, parts int) int {
	results := make([]int, parts) // one slot per goroutine: no sharing
	chunk := (len(xs) + parts - 1) / parts
	var wg sync.WaitGroup
	for p := range parts {
		lo := p * chunk
		hi := min(lo+chunk, len(xs))
		wg.Go(func() { results[p] = sum(xs[lo:hi]) })
	}
	wg.Wait()
	total := 0
	for _, r := range results {
		total += r
	}
	return total
}

func main() {
	xs := make([]int, 50_000_000)
	for i := range xs {
		xs[i] = i
	}

	t := time.Now()
	a := sum(xs)
	d1 := time.Since(t)

	n := runtime.GOMAXPROCS(0)
	t = time.Now()
	b := parallelSum(xs, n)
	d2 := time.Since(t)

	fmt.Println("same result:", a == b, a)
	fmt.Printf("1 goroutine: %v, %d goroutines: %v\n", d1.Round(time.Millisecond), n, d2.Round(time.Millisecond))
}
```

Output (on a 4-core machine; your times will differ):

```text
same result: true 149999997
1 goroutine: 506ms, 4 goroutines: 160ms
```

### 1.5 Amdahl's law: why it is never "N cores = N times faster"

If a fraction `p` of the work can run in parallel and the rest is sequential, the best speed-up on `n` cores is `1 / ((1 - p) + p/n)`.

| Parallel part `p` | 2 cores | 4 cores | 8 cores | ∞ cores |
| --- | --- | --- | --- | --- |
| 50% | 1.33× | 1.6× | 1.78× | 2× |
| 90% | 1.82× | 3.08× | 4.71× | 10× |
| 99% | 1.98× | 3.88× | 7.48× | 100× |

On top of that, goroutines cost a little to start, coordination (locks, channels) costs time, and cores share memory bandwidth and caches. **Measure** with benchmarks; do not guess.

### 1.6 When concurrency does not help

- The work is tiny. Starting a goroutine costs around a microsecond or less; for a 10 ns operation that is pure overhead.
- Everything waits on one shared lock. The goroutines just queue up.
- The order of results matters and every step depends on the previous one (a truly sequential algorithm).
- It makes the code harder to read and the speed is not needed. Simple sequential code is easier to get right.

### 1.7 Go's philosophy: share memory by communicating

> *Do not communicate by sharing memory; instead, share memory by communicating.* (Effective Go)

Go supports both styles:

| Style | Tool | Good for |
| --- | --- | --- |
| **Communicating** (CSP, "communicating sequential processes") | channels | passing ownership of data, pipelines, signalling, coordinating stages |
| **Sharing memory** with locks | `sync.Mutex`, atomics | protecting a small piece of state such as a cache, a counter or a map |

Neither is "always right". Section 9.12 has a table for choosing.

### 1.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting N goroutines to be N times faster | Only CPU-bound work with enough cores speeds up, and never linearly. Benchmark |
| Starting a goroutine per tiny item (one per number in a slice of millions) | Split the work into a few chunks, about one per core |
| Assuming the order goroutines run in | There is no guaranteed order. Synchronise explicitly |
| Hard-coding the number of workers to the number of cores on your laptop | Use `runtime.GOMAXPROCS(0)` for CPU-bound work; for I/O-bound work pick a limit based on what the other side can handle |

### 1.9 Practice

1. In your own words, explain the difference between concurrency and parallelism, with an example that has one and not the other.
2. Run the ping-pong program with `GOMAXPROCS(1)` and then without that line. Does the output change? Why not? (Hint: who can receive from each channel?)
3. Change the CPU-bound example to use 1, 2, 4, 8 and 16 parts. Plot the times. Where does it stop improving?
4. Using Amdahl's law, what is the best possible speed-up on 16 cores if 75% of the work is parallel?
5. Name two programs you use daily that are concurrent but do not need parallelism to be useful.

---

## 2. Goroutines

### 2.1 The `go` statement

A **goroutine** is a function call that runs independently of the code that started it. You start one by putting `go` in front of a function call:

```go
// no-run
go f(x, y)           // a named function
go obj.Method()      // a method
go func() { ... }()  // a function literal (note the () at the end: you are calling it)
```

The `go` statement returns **immediately**. The caller does not wait for `f` to finish, and does not get its return values (they are thrown away).

Every program starts with one goroutine: the one running `main`. **When `main` returns, the whole program exits**, and every other goroutine is stopped mid-flight. No cleanup, no deferred calls.

```go
package main

import "fmt"

func main() {
	go fmt.Println("hello from a goroutine")
	fmt.Println("main is done")
}
```

Output (usually):

```text
main is done
```

The goroutine was started but `main` returned before it got a chance to run. On some runs you may also see the hello line, because the timing is up to the scheduler. A program whose output depends on luck is a broken program. You must **wait** for the goroutines you start.

### 2.2 Waiting for a goroutine

The wrong way is to sleep and hope:

```go
// no-run
go work()
time.Sleep(time.Second) // WRONG: too long wastes time, too short loses work
```

The right ways are a channel (section 4), a `sync.WaitGroup` (section 3) or an `errgroup` (section 14). The smallest version uses a channel that the goroutine signals when it is finished:

```go
package main

import "fmt"

func main() {
	done := make(chan struct{}) // a channel used only as a signal

	go func() {
		fmt.Println("hello from a goroutine")
		close(done) // "I am finished"
	}()

	<-done // blocks until done is closed
	fmt.Println("main is done")
}
```

Output:

```text
hello from a goroutine
main is done
```

The order is now guaranteed: the receive `<-done` cannot finish before `close(done)`, and the print comes before the close in the goroutine.

### 2.3 Arguments are evaluated when the `go` statement runs

The function value and its arguments are evaluated **immediately**, in the starting goroutine. Only the call itself happens later. A closure, on the other hand, reads variables **when it runs**.

```go
package main

import (
	"fmt"
	"sync"
)

func show(label string, n int) { fmt.Println(label, n) }

func main() {
	var wg sync.WaitGroup
	x := 1

	wg.Add(1)
	go func(n int) { // n is a copy taken now: 1
		defer wg.Done()
		show("argument:", n)
	}(x)
	wg.Wait()

	x = 2
	wg.Add(1)
	go func() { // reads x when it runs
		defer wg.Done()
		show("closure: ", x)
	}()
	wg.Wait()
}
```

Output:

```text
argument: 1
closure:  2
```

If the closure runs while another goroutine changes `x`, that is a **data race** (section 15). Passing values as arguments, or giving each goroutine its own variable, avoids sharing.

### 2.4 Goroutines in a loop (and the Go 1.22 fix)

Since **Go 1.22**, every iteration of a `for` loop has its **own** copy of the loop variable. Closures and goroutines that capture `i` each see their own value:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() { fmt.Println("goroutine", i) })
	}
	wg.Wait()
}
```

Output (the order changes between runs):

```text
goroutine 2
goroutine 0
goroutine 1
```

Each value appears exactly once, but in any order. Before Go 1.22, `i` was **one** variable shared by all iterations, and code like this often printed `3 3 3` (and was a data race). You can still see the old rule, because a file can ask for an older language version with a build constraint. Here closures are stored and called later, so the result is deterministic:

```go
//go:build go1.21

// The line above makes this file use Go 1.21 language rules.
package main

import "fmt"

func main() {
	var funcs []func()
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() { fmt.Print(i, " ") })
	}
	for _, f := range funcs {
		f()
	}
	fmt.Println("<- Go 1.21 rules: one shared i")
}
```

Output:

```text
3 3 3 <- Go 1.21 rules: one shared i
```

Without the `//go:build go1.21` line (and with `go 1.22` or later in `go.mod`), it prints `0 1 2`. The language version comes from the `go` line in your `go.mod`, so an old module still gets the old behaviour until you raise that line. In old code you will see the fixes `i := i` or `go func(i int) {...}(i)`; they are harmless but no longer needed.

### 2.5 Getting results back

A goroutine's return values are discarded. To get a result out, send it on a channel, or write it into memory that nobody else touches until you have waited:

```go
package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	words := []string{"go", "is", "fun"}

	// Way 1: each goroutine writes its own slot of a pre-sized slice.
	upper := make([]string, len(words))
	var wg sync.WaitGroup
	for i, w := range words {
		wg.Go(func() { upper[i] = strings.ToUpper(w) })
	}
	wg.Wait() // after Wait, reading upper is safe
	fmt.Println(upper)

	// Way 2: send results on a channel.
	lengths := make(chan int)
	for _, w := range words {
		go func() { lengths <- len(w) }()
	}
	total := 0
	for range words { // receive exactly as many values as were sent
		total += <-lengths
	}
	fmt.Println("total letters:", total)
}
```

Output:

```text
[GO IS FUN]
total letters: 7
```

Way 1 keeps the order of the input. Writing **different elements** of a slice from different goroutines is safe; writing the **same** element, or appending to a shared slice, is a data race.

### 2.6 Goroutines are cheap

A goroutine starts with a small stack (a few kilobytes) that grows and shrinks as needed, and switching between goroutines happens in user space without asking the operating system. You can run hundreds of thousands at once:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	const n = 100_000
	var wg sync.WaitGroup
	release := make(chan struct{})

	for range n {
		wg.Go(func() { <-release }) // park until released
	}
	fmt.Println("goroutines alive:", runtime.NumGoroutine())

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("stack memory in use: ~%d MB\n", m.StackInuse>>20)

	close(release) // wake them all
	wg.Wait()
}
```

Output (numbers vary slightly):

```text
goroutines alive: 100001
stack memory in use: ~195 MB
```

The `+1` is `main` itself. About 2 KB per goroutine: cheap, but not free. A million stuck goroutines is a real memory problem (section 16).

| | Goroutine | OS thread |
| --- | --- | --- |
| Initial stack | a few KB, grows on demand | 1 to 8 MB, fixed |
| Created and switched by | the Go runtime | the operating system kernel |
| Creation cost | well under a microsecond | tens of microseconds |
| Typical count | thousands to millions | hundreds to a few thousand |
| Has an ID you can use? | no | yes |

### 2.7 Under the hood: the scheduler

You do not need these details to write correct code, but they explain behaviour you will observe:

- Each **P** (section 1.2) has a local run queue of runnable goroutines. There is also a global queue.
- An idle P **steals** half of another P's queue (work stealing), so busy and idle cores balance out.
- When a goroutine blocks on a channel, a mutex, a `time.Sleep` or the network, it is **parked** and its P runs another goroutine. Network I/O uses the **netpoller** (epoll/kqueue/IOCP), so a waiting network read costs no thread.
- When a goroutine makes a **blocking system call** (some file I/O, cgo), its thread M blocks with it, and the runtime hands the P to another thread so Go code keeps running.
- Since **Go 1.14**, a goroutine that runs for a long time without calling anything (a tight loop) is **preempted** asynchronously about every 10 ms, so it cannot starve others.
- `runtime.Gosched()` voluntarily yields the processor. You almost never need it.

### 2.8 Goroutines have no identity and cannot be killed

There is no goroutine ID in the API, no `Kill`, no `Join`, no way to ask "is goroutine X still running?". This is deliberate:

- To **wait** for a goroutine, use a channel, `WaitGroup` or `errgroup`.
- To **stop** a goroutine, ask it to stop: close a channel it watches, or cancel a `context.Context` (section 13). The goroutine must check and return by itself.
- To **identify** work in logs or profiles, pass an ID or use `pprof` labels.

```go
package main

import (
	"fmt"
	"time"
)

func worker(stop <-chan struct{}, done chan<- int) {
	n := 0
	for {
		select {
		case <-stop:
			done <- n // report and exit
			return
		default:
			n++ // do one unit of work
			time.Sleep(time.Millisecond)
		}
	}
}

func main() {
	stop := make(chan struct{})
	done := make(chan int)
	go worker(stop, done)

	time.Sleep(20 * time.Millisecond)
	close(stop) // politely ask the worker to stop
	n := <-done // wait until it has stopped
	fmt.Println("worker stopped after some work:", n > 0)
}
```

Output:

```text
worker stopped after some work: true
```

### 2.9 A panic in any goroutine crashes the whole program

An unrecovered panic in **any** goroutine ends the **whole process**, not just that goroutine. And `recover` only works in a deferred function **in the same goroutine** that panicked. A `recover` in `main` cannot catch a panic in a goroutine that `main` started.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	defer func() {
		// This does NOT catch the goroutine's panic.
		if r := recover(); r != nil {
			fmt.Println("recovered in main:", r)
		}
	}()

	go func() {
		var m map[string]int
		m["boom"] = 1 // panic: assignment to entry in nil map
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("never printed")
}
```

Output (exit status 2):

```text
panic: assignment to entry in nil map

goroutine 7 [running]:
main.main.func2()
...
```

If a goroutine runs code that might panic and the program must keep going (a server handling a request, for example), recover **inside** the goroutine and turn the panic into an error:

```go
package main

import (
	"fmt"
	"sync"
)

// safeGo runs f in a goroutine and converts a panic into an error.
func safeGo(wg *sync.WaitGroup, errs chan<- error, f func()) {
	wg.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				errs <- fmt.Errorf("recovered: %v", r)
			}
		}()
		f()
	})
}

func main() {
	var wg sync.WaitGroup
	errs := make(chan error, 2) // room for every possible error

	safeGo(&wg, errs, func() { fmt.Println("task 1 ok") })
	wg.Wait()
	safeGo(&wg, errs, func() {
		var xs []int
		_ = xs[3]
	})
	wg.Wait()
	close(errs)

	for err := range errs {
		fmt.Println(err)
	}
	fmt.Println("program still running")
}
```

Output:

```text
task 1 ok
recovered: runtime error: index out of range [3] with length 0
program still running
```

Do not blanket-recover everything. A panic usually means a bug; hiding it can leave your data in a broken state. Recover at clear boundaries (one request, one job), log it, and move on. Some failures are **fatal errors**, not panics, and can never be recovered: concurrent map writes, deadlock of all goroutines, out of memory.

### 2.10 `runtime.Goexit`

`runtime.Goexit()` stops the **calling** goroutine after running its deferred calls. Other goroutines are not affected. `t.FailNow` and `t.Fatal` in tests use it. It is rare in application code.

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println("deferred calls still run")
		fmt.Println("before Goexit")
		runtime.Goexit()
		fmt.Println("never printed")
	}()
	<-done
	fmt.Println("main continues")
}
```

Output:

```text
before Goexit
deferred calls still run
main continues
```

Calling `runtime.Goexit` in `main`'s goroutine does not end the program: it ends `main`'s goroutine, and the program crashes with a deadlock error once no other goroutines remain.

### 2.11 No ordering unless you create it

Without synchronisation, Go guarantees nothing about the **order** in which goroutines run, nor about when one goroutine **sees** another's writes:

```go
package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	var (
		mu    sync.Mutex
		order []int
		wg    sync.WaitGroup
	)
	for i := range 5 {
		wg.Go(func() {
			mu.Lock()
			order = append(order, i)
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Println("run order:", order)

	slices.Sort(order) // if you need a fixed order, impose it yourself
	fmt.Println("sorted:   ", order)
}
```

Output (the first line changes between runs):

```text
run order: [4 0 1 2 3]
sorted:    [0 1 2 3 4]
```

### 2.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| `main` returns before goroutines finish | Wait with a channel, `WaitGroup` or `errgroup` |
| `time.Sleep` to "wait" for goroutines | Never. Use real synchronisation |
| `go func() { ... }` without the final `()` | It is a call: `go func() { ... }()`. The compiler says "function must be invoked in go statement" |
| Expecting `go f()` to return `f`'s result | Send the result on a channel or write it to a slot you own |
| Recovering a goroutine's panic in `main` | `recover` must be deferred inside the panicking goroutine |
| Starting a goroutine without knowing how it will stop | Every goroutine needs an exit: a closed channel, a cancelled context, or the end of its work (section 16) |
| Relying on goroutine run order | Impose order with channels, sorting, or index-based slots |

### 2.13 Practice

1. Write a program that starts 10 goroutines, each printing its number, and make sure all 10 lines are printed. Run it several times and note the order.
2. Rewrite question 1 so the numbers always come out in order 0..9, while the work still happens concurrently.
3. Start a goroutine that panics, and use `safeGo` from 2.9 to keep the program alive. Print the error.
4. Create 1,000,000 goroutines that block on a channel. Measure the memory with `runtime.ReadMemStats`. Then release them.
5. Explain why `go fmt.Println(x)` prints the value `x` had when the `go` statement ran, but `go func() { fmt.Println(x) }()` may not.

---

## 3. WaitGroup and wg.Go

### 3.1 What a `sync.WaitGroup` is

A `sync.WaitGroup` waits for a **collection of goroutines** to finish. Inside it is a counter:

| Method | What it does |
| --- | --- |
| `wg.Add(n)` | add `n` to the counter (one per goroutine you are about to start) |
| `wg.Done()` | subtract 1 (call it when a goroutine finishes); same as `wg.Add(-1)` |
| `wg.Wait()` | block until the counter is 0 |
| `wg.Go(f)` **(Go 1.25+)** | `Add(1)`, start `f` in a new goroutine, and call `Done` when `f` returns |

The zero value is ready to use: `var wg sync.WaitGroup`. No constructor.

### 3.2 The classic pattern: `Add`, `go`, `defer Done`, `Wait`

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func download(name string) {
	time.Sleep(10 * time.Millisecond) // pretend to work
}

func main() {
	files := []string{"a.txt", "b.txt", "c.txt"}

	var wg sync.WaitGroup
	for _, f := range files {
		wg.Add(1) // BEFORE the go statement
		go func() {
			defer wg.Done() // runs even if download panics or returns early
			download(f)
		}()
	}
	wg.Wait() // blocks until all three have called Done
	fmt.Println("all", len(files), "downloads finished")
}
```

Output:

```text
all 3 downloads finished
```

You can also call `wg.Add(len(files))` once before the loop. Either way, the rule is: **`Add` must happen before `Wait` can possibly run, so call it in the starting goroutine, never inside the new goroutine.**

### 3.3 `wg.Go` (Go 1.25+)

`wg.Go(f)` does the `Add(1)` / `go` / `defer Done()` dance for you. It is shorter and impossible to get wrong in the usual ways (forgetting `Done`, calling `Add` in the wrong place):

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	squares := make([]int, 5)

	var wg sync.WaitGroup
	for i := range squares {
		wg.Go(func() {
			squares[i] = i * i // each goroutine writes only its own slot
		})
	}
	wg.Wait()

	fmt.Println(squares)
}
```

Output:

```text
[0 1 4 9 16]
```

`f` takes no arguments and returns nothing. To pass data in, capture variables in a closure (safe since Go 1.22, see 2.4); to get results out, write to a slot you own or send on a channel.

`go fix` (Go 1.26+) can rewrite the classic `Add`/`go`/`defer Done` pattern into `wg.Go` for you:

```bash
go fix ./...    # applies modernizers, including the WaitGroup.Go rewrite
```

### 3.4 Rule 1: call `Add` before starting the goroutine

If `Add` is inside the goroutine, `Wait` may run **before** the goroutine has even started, see a counter of 0, and return early:

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var finished atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		go func() {
			wg.Add(1) // WRONG: too late
			defer wg.Done()
			finished.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println("finished before Wait returned:", finished.Load(), "of 100")
}
```

Output (changes between runs):

```text
finished before Wait returned: 74 of 100
```

Running it with `-race` often also reports a `DATA RACE` inside the WaitGroup, because `Add` and `Wait` raced (whether it is caught depends on the timing of that run). `go vet` catches this exact mistake before you even run it (Go 1.25+):

```text
./main.go:14:10: WaitGroup.Add called from inside new goroutine
```

### 3.5 Rule 2: never copy a WaitGroup

A `WaitGroup` passed **by value** is a copy. `Done` on the copy does not affect the original, so `Wait` blocks forever:

```go
package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg sync.WaitGroup) { // WRONG: wg is a copy
	defer wg.Done()
	fmt.Println("worker", id, "done")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go worker(1, wg)
	wg.Wait() // waits for a Done that never reaches this wg
}
```

Output:

```text
worker 1 done
fatal error: all goroutines are asleep - deadlock!
```

`go vet` reports `worker passes lock by value: sync.WaitGroup contains sync.noCopy`. Pass a pointer (`wg *sync.WaitGroup`), or better, keep the `WaitGroup` in the function that owns it and let the closure call `Done` (or use `wg.Go`), so the worker does not need to know about it at all:

```go
// no-run
func worker(id int) { fmt.Println("worker", id, "done") } // knows nothing about sync

wg.Go(func() { worker(1) })
```

The same "do not copy" rule applies to every type in `sync`: `Mutex`, `RWMutex`, `Once`, `Cond`, `Map`, `Pool`, and structs that contain them.

### 3.6 Rule 3: the counter must never go negative

More `Done` calls than `Add` makes the counter negative, which panics:

```go
package main

import "sync"

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	wg.Done()
	wg.Done() // one too many
}
```

Output:

```text
panic: sync: negative WaitGroup counter
```

And the reverse (more `Add` than `Done`) makes `Wait` block forever: a deadlock if nothing else can run, a leak otherwise.

### 3.7 More facts about WaitGroup

| Fact | Detail |
| --- | --- |
| Several goroutines may call `Wait` | All of them are released when the counter hits 0 |
| `Wait` with counter 0 | Returns immediately |
| A goroutine started with `Go` may itself call `wg.Go` | Allowed while the counter is above 0 (the parent has not finished yet) |
| Reusing a WaitGroup | Allowed, but a new round of `Add`/`Go` must start **after** the previous `Wait` has returned |
| Memory guarantee | Everything a goroutine did before `Done` (or before `f` returned in `Go`) is visible to the code after `Wait` returns |
| `wg.Go` and panics | If `f` panics, `Go` does **not** call `Done`: the panic crashes the program as usual (2.9), instead of letting `Wait` return early and maybe exit cleanly before the panic is printed |
| `runtime.Goexit` in `f` | `Done` is still called |
| No error, no result, no cancel | A `WaitGroup` only counts. For errors and cancellation use `errgroup` (section 14) |

### 3.8 Recursive work: goroutines that start goroutines

Because the counter is above 0 while a task runs, a task may add more tasks. Here we walk a small tree concurrently:

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Node struct {
	Value    int
	Children []*Node
}

func sumTree(root *Node) int64 {
	var total atomic.Int64
	var wg sync.WaitGroup

	var visit func(n *Node)
	visit = func(n *Node) {
		total.Add(int64(n.Value))
		for _, c := range n.Children {
			wg.Go(func() { visit(c) }) // safe: our own task is still counted
		}
	}

	wg.Go(func() { visit(root) })
	wg.Wait()
	return total.Load()
}

func main() {
	tree := &Node{1, []*Node{
		{2, []*Node{{4, nil}, {5, nil}}},
		{3, []*Node{{6, nil}}},
	}}
	fmt.Println("sum:", sumTree(tree))
}
```

Output:

```text
sum: 21
```

For a huge tree this starts one goroutine per node. Section 3.9 shows how to limit that.

### 3.9 Limiting concurrency with a semaphore

Starting 10,000 goroutines that each open a network connection can overwhelm the other side. A **buffered channel used as a semaphore** caps how many run at the same time (section 5.5 explains why it works):

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const limit = 3
	sem := make(chan struct{}, limit)

	var running, maxSeen atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			sem <- struct{}{}        // acquire: blocks while 3 are running
			defer func() { <-sem }() // release

			n := running.Add(1)
			for { // remember the highest number seen
				m := maxSeen.Load()
				if n <= m || maxSeen.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond) // the real work
			running.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("max running at once:", maxSeen.Load())
}
```

Output:

```text
max running at once: 3
```

All 20 goroutines exist, but only 3 do work at a time. To avoid creating the waiting goroutines at all, acquire **before** `wg.Go`, in the loop. `errgroup.SetLimit` (section 14.4) does exactly that for you.

### 3.10 Waiting with a timeout

`Wait` has no timeout. Combine it with a channel and `select` (section 7):

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// waitTimeout waits for wg, or gives up after d. It reports whether wg finished.
func waitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false // note: the helper goroutine keeps waiting until wg finishes
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Go(func() { time.Sleep(10 * time.Millisecond) })
	fmt.Println("fast job finished:", waitTimeout(&wg, time.Second))

	wg.Go(func() { time.Sleep(time.Second) })
	fmt.Println("slow job finished:", waitTimeout(&wg, 20*time.Millisecond))
}
```

Output:

```text
fast job finished: true
slow job finished: false
```

Timing out the **wait** does not stop the **work**. To actually stop the work, the goroutines must watch a `context` (section 13).

### 3.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| `wg.Add(1)` inside the goroutine | Call `Add` before `go`, or use `wg.Go` |
| Forgetting `wg.Done()` on an early `return` | `defer wg.Done()` as the first line, or use `wg.Go` |
| Passing a `WaitGroup` by value | Pass `*sync.WaitGroup`, or keep it in the caller and use closures |
| `Add` count does not match the goroutines started | Add 1 per goroutine right next to the `go` statement |
| Appending to a shared slice from goroutines | Pre-size the slice and write by index, use a mutex, or use a channel |
| Expecting `Wait` to return errors | Use `errgroup` |
| Starting a new round of `Add` while a previous `Wait` is still in progress | Finish one round before starting the next, or use separate WaitGroups |

### 3.12 Practice

1. Rewrite the program in 3.2 with `wg.Go`. Then run `go vet` on a version where you moved `Add` into the goroutine.
2. Compute the lengths of 1,000 strings in parallel, storing each result at its index. Print the total.
3. Write `parallelMap[T, U any](xs []T, f func(T) U) []U` using `wg.Go`.
4. Change `sumTree` so that at most 4 goroutines visit nodes at once. Make sure it cannot deadlock (hint: do not hold a slot while waiting for a slot).
5. Explain what happens if a function started with `wg.Go` panics, and why `Go` does not call `Done` in that case.

---

## 4. Channels

### 4.1 What a channel is

A **channel** is a typed pipe that goroutines use to send values to each other **and** to synchronise. You create one with `make`:

```go
// no-run
ch := make(chan int)        // unbuffered channel of int
ch <- 42                    // send 42 (arrow points INTO the channel)
v := <-ch                   // receive a value (arrow points OUT of the channel)
v, ok := <-ch               // ok is false if the channel is closed and empty (section 6)
<-ch                        // receive and throw the value away
```

| Property | Detail |
| --- | --- |
| Typed | `chan int` carries only `int`s; `chan error`, `chan []byte`, `chan struct{}`, even `chan chan int` are fine |
| Reference-like | a channel value is a pointer to a runtime structure. Copying it (passing it to a function) gives another handle to the **same** channel |
| Zero value | `nil`. A nil channel blocks forever (section 8). Always `make` it |
| Comparable | two channel values are `==` if they come from the same `make` |
| Safe for concurrent use | any number of goroutines may send and receive on the same channel without a mutex |
| FIFO | values come out in the order they went in |

### 4.2 Unbuffered channels are a handshake

On an **unbuffered** channel (`make(chan T)` or `make(chan T, 0)`), a send blocks until another goroutine receives, and a receive blocks until another goroutine sends. Both sides meet: the value is handed over directly, and both continue.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go func() {
		fmt.Println("worker: preparing the value")
		time.Sleep(50 * time.Millisecond)
		fmt.Println("worker: sending")
		ch <- "result" // blocks until main receives
		// From here both goroutines run on; nothing orders their next prints.
	}()

	fmt.Println("main: waiting")
	v := <-ch // blocks until the worker sends
	fmt.Println("main: got", v)
}
```

Output:

```text
main: waiting
worker: preparing the value
worker: sending
main: got result
```

The first two lines can come in either order (they are in different goroutines with nothing ordering them); in practice `main` usually prints first. "main: got" is always after "worker: sending", because the receive cannot finish before the send starts. If the worker printed something **after** its send, that line could come before or after "main: got": once the handover is done, both goroutines run independently again.

### 4.3 The memory guarantee

A channel does more than move one value: it **publishes everything the sender did before the send** to the receiver. After `v := <-ch`, the receiver sees all writes the sender made before `ch <- v`. This is why you can safely hand a whole data structure to another goroutine:

```go
package main

import "fmt"

type Report struct {
	Title string
	Lines []string
}

func main() {
	ch := make(chan *Report)

	go func() {
		r := &Report{Title: "daily"}
		r.Lines = append(r.Lines, "sales up", "costs down") // written before the send
		ch <- r                                             // hand over ownership
		// From here on, this goroutine must not touch r again.
	}()

	r := <-ch // everything written before the send is visible here
	fmt.Println(r.Title, r.Lines)
}
```

Output:

```text
daily [sales up costs down]
```

Rules from the Go memory model (section 15.3 has the full list):

| Rule | Meaning |
| --- | --- |
| A send happens before the matching receive completes | the receiver sees what the sender wrote before sending |
| Closing a channel happens before a receive that returns because the channel is closed | `close(done)` publishes the closer's writes to everybody waiting on `done` |
| For an **unbuffered** channel, a receive happens before the matching send completes | the sender knows the receiver has taken the value |
| For a channel with capacity C, the k-th receive happens before the (k+C)-th send completes | this is what makes a buffered channel work as a semaphore (5.5) |

Sending a pointer shares memory. Treat a send as **passing ownership**: after sending, the sender stops using it.

### 4.4 Blocking forever = deadlock

If a send has no receiver that will ever come (or the other way round) and **no other goroutine can run**, the runtime stops the program:

```go
package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 1 // nobody will ever receive: main blocks forever
	fmt.Println(<-ch)
}
```

Output (exit status 2):

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
...
```

The fix depends on intent: receive in another goroutine, or use a buffered channel (section 5). The runtime only detects a deadlock when **every** goroutine is blocked. If one goroutine is stuck while others still run, nothing is reported: that is a **leak** (section 16).

### 4.5 Workers sending results back

A common shape: start N goroutines, each sends one result, and the receiver collects exactly N values. Results arrive in **completion order**, so send the index along if the order matters:

```go
package main

import (
	"fmt"
	"strings"
)

type result struct {
	index int
	value string
	err   error
}

func process(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("empty input")
	}
	return strings.ToUpper(s), nil
}

func main() {
	inputs := []string{"alpha", "", "gamma"}
	results := make(chan result)

	for i, in := range inputs {
		go func() {
			v, err := process(in)
			results <- result{index: i, value: v, err: err}
		}()
	}

	out := make([]result, len(inputs))
	for range inputs { // exactly one receive per goroutine
		r := <-results
		out[r.index] = r // put it back in input order
	}

	for _, r := range out {
		if r.err != nil {
			fmt.Printf("%d: error: %v\n", r.index, r.err)
			continue
		}
		fmt.Printf("%d: %s\n", r.index, r.value)
	}
}
```

Output:

```text
0: ALPHA
1: error: empty input
2: GAMMA
```

Sending the error **inside** the result keeps value and error together. Watch out: if the receiver stops early (for example on the first error), the remaining senders block forever on an unbuffered channel. Either always receive all N values, or make the channel buffered with capacity N (section 5.4).

### 4.6 Generators: a goroutine that produces values

A function can start a goroutine and return a channel that delivers its values:

```go
package main

import "fmt"

// fib returns a channel that delivers the first n Fibonacci numbers.
func fib(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // tells the receiver "no more values" (section 6)
		a, b := 0, 1
		for range n {
			ch <- a
			a, b = b, a+b
		}
	}()
	return ch
}

func main() {
	for v := range fib(10) {
		fmt.Print(v, " ")
	}
	fmt.Println()
}
```

Output:

```text
0 1 1 2 3 5 8 13 21 34
```

If the caller stops reading early (a `break` in the loop), the generator goroutine blocks on `ch <- a` forever. Section 16 shows how to give it a way out. For simple sequences that do not need concurrency, a range-over-func **iterator** (`iter.Seq`) is the better tool: no goroutine, no leak risk.

### 4.7 Channels of channels: request and reply

A channel can carry channels. This lets a client send a request **together with a private reply channel**. Here one goroutine owns a counter and nobody else touches it:

```go
package main

import "fmt"

type request struct {
	delta int
	reply chan int // where the owner sends the new value
}

func counterOwner(reqs <-chan request) {
	count := 0 // only this goroutine reads or writes count
	for r := range reqs {
		count += r.delta
		r.reply <- count
	}
}

func main() {
	reqs := make(chan request)
	go counterOwner(reqs)

	for _, d := range []int{5, -2, 10} {
		reply := make(chan int)
		reqs <- request{delta: d, reply: reply}
		fmt.Println("count is now", <-reply)
	}
	close(reqs) // lets counterOwner's range loop end
}
```

Output:

```text
count is now 5
count is now 3
count is now 13
```

This "owner goroutine" (also called a monitor goroutine) is the purest form of *share memory by communicating*. For a simple counter, a mutex or atomic is shorter and faster; the pattern shines when the owner manages complicated state or slow resources.

### 4.8 `chan struct{}` for signals

When the value does not matter, only the event, use `chan struct{}`. An empty struct takes zero bytes, and the type tells the reader "this is a signal":

```go
// no-run
done := make(chan struct{})
go func() { /* ... */ done <- struct{}{} }() // send one signal
<-done

// or, to signal any number of waiters at once:
close(done)
```

### 4.9 Under the hood

A channel is a pointer to a runtime struct (`hchan`) that holds a lock, a ring buffer (for buffered channels), and two queues of waiting goroutines: senders and receivers.

- A send to a channel with a **waiting receiver** copies the value straight to that receiver's stack and wakes it.
- Otherwise, if there is **buffer space**, the value is copied into the buffer.
- Otherwise the sender **parks** in the send queue until a receiver arrives.
- Receives mirror this. Values are **copied**: sending a large struct copies the whole struct; sending a pointer copies only the pointer.

Channel operations take a lock and may switch goroutines, so they cost more than a mutex-protected increment (tens to hundreds of nanoseconds). Use them to coordinate, not to protect a single integer.

### 4.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `var ch chan int` and then using it | It is nil and blocks forever. Use `make(chan int)` |
| Sending on an unbuffered channel with no receiver in the same goroutine | The send blocks forever. Receive in another goroutine, or buffer it |
| Receiving fewer values than were sent | The extra senders block forever (a leak). Receive them all, or buffer the channel |
| Assuming results arrive in start order | They arrive in completion order. Send an index and reorder |
| Sending a pointer and then changing the data | That is shared memory, a data race. Stop using it after the send, or send a copy |
| Using a channel to guard a counter | A `sync.Mutex` or `atomic.Int64` is simpler and faster |

### 4.11 Practice

1. Write a program where one goroutine sends the numbers 1 to 5 on a channel and `main` prints them. Make sure `main` knows when to stop.
2. Start 5 goroutines that each compute the square of their index and send it with the index. Print the results in index order.
3. Build the "owner goroutine" from 4.7 for a `map[string]int` with `get` and `set` requests.
4. Write a deliberately deadlocked program, read the runtime's error, and identify the line from the stack trace.
5. Why is it safe to send a `*Report` over a channel and read it on the other side without a mutex?

---

## 5. Buffered channels

### 5.1 A channel with a queue

`make(chan T, n)` with `n > 0` creates a **buffered** channel with room for `n` values:

| Operation | Blocks when |
| --- | --- |
| send `ch <- v` | the buffer is **full** (and no receiver is waiting) |
| receive `<-ch` | the buffer is **empty** (and no sender is waiting) |

`len(ch)` is the number of values queued right now; `cap(ch)` is the buffer size. Values still come out FIFO.

Because sends do not block until the buffer is full, a single goroutine can send and then receive:

```go
package main

import "fmt"

func main() {
	ch := make(chan string, 3)

	ch <- "a"
	ch <- "b"
	fmt.Println("len:", len(ch), "cap:", cap(ch))

	fmt.Println(<-ch) // FIFO: "a" first
	ch <- "c"
	ch <- "d"
	fmt.Println("len:", len(ch), "cap:", cap(ch))

	for len(ch) > 0 { // fine here: only this goroutine uses ch
		fmt.Print(<-ch, " ")
	}
	fmt.Println()
}
```

Output:

```text
len: 2 cap: 3
a
len: 3 cap: 3
b c d
```

One more send (`ch <- "e"`) while the buffer is full, with no other goroutine to receive, would be a deadlock.

### 5.2 Unbuffered vs buffered

| | Unbuffered `make(chan T)` | Buffered `make(chan T, n)` |
| --- | --- | --- |
| Send completes when | a receiver has taken the value | the value is in the buffer |
| Sender knows the value was received? | yes, at the moment the send returns | no |
| Synchronisation | strong: a rendezvous | loose: sender may run ahead by up to `n` |
| Typical use | handing over work with a guarantee, signals | queues, smoothing bursts, semaphores, "fire and forget" one result |

A buffer is **not** a performance knob to sprinkle around. It changes the program's meaning: with a buffer, a send that used to wait for the receiver no longer does.

### 5.3 Producer and consumer at different speeds

A buffer lets a fast producer run ahead of a slow consumer, up to the buffer size. The output shows the producer finishing its first sends immediately and then being held back:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int, 2)
	done := make(chan struct{})

	go func() { // slow consumer
		defer close(done)
		for v := range ch {
			time.Sleep(30 * time.Millisecond)
			fmt.Println("  consumed", v)
		}
	}()

	start := time.Now()
	for i := 1; i <= 4; i++ {
		ch <- i
		fmt.Printf("produced %d at ~%dms\n", i, time.Since(start).Milliseconds()/30*30)
	}
	close(ch)
	<-done
}
```

Output:

```text
produced 1 at ~0ms
produced 2 at ~0ms
produced 3 at ~0ms
  consumed 1
produced 4 at ~30ms
  consumed 2
  consumed 3
  consumed 4
```

Value 1 was taken by the consumer straight away, so 2 and 3 fit in the buffer. Value 4 had to wait until the consumer took 2.

### 5.4 Capacity 1 for a single result: avoid a stuck sender

A goroutine that sends exactly one result should get a channel with capacity 1. Then the send never blocks, even if nobody is listening any more (for example, the caller gave up after a timeout):

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

func slowQuery() int { time.Sleep(50 * time.Millisecond); return 42 }

func queryWithTimeout(d time.Duration, buffered bool) (int, bool) {
	var ch chan int
	if buffered {
		ch = make(chan int, 1) // the send always succeeds
	} else {
		ch = make(chan int) // the send waits for a receiver that may never come
	}
	go func() { ch <- slowQuery() }()

	select {
	case v := <-ch:
		return v, true
	case <-time.After(d):
		return 0, false // we stop listening
	}
}

func main() {
	for _, buffered := range []bool{false, true} {
		before := runtime.NumGoroutine()
		for range 10 {
			queryWithTimeout(10*time.Millisecond, buffered)
		}
		time.Sleep(100 * time.Millisecond) // let the slow queries finish
		fmt.Printf("buffered=%v: goroutines left behind: %d\n", buffered, runtime.NumGoroutine()-before)
	}
}
```

Output:

```text
buffered=false: goroutines left behind: 10
buffered=true: goroutines left behind: 0
```

With the unbuffered channel, every timed-out call leaves a goroutine blocked forever on `ch <- ...`: a **goroutine leak** (section 16). The buffered value is simply garbage collected with the channel.

### 5.5 A buffered channel as a semaphore

The capacity limits how many sends can be "in" the channel. Send to **acquire** a slot, receive to **release** it. At most `cap` goroutines can hold a slot. You saw this in 3.9; here it is as a small reusable type:

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Semaphore chan struct{}

func NewSemaphore(n int) Semaphore { return make(Semaphore, n) }
func (s Semaphore) Acquire()       { s <- struct{}{} }
func (s Semaphore) Release()       { <-s }

func main() {
	sem := NewSemaphore(2)
	var active, peak atomic.Int32
	var wg sync.WaitGroup

	for range 6 {
		sem.Acquire() // acquire BEFORE starting: at most 2 goroutines exist
		wg.Go(func() {
			defer sem.Release()
			n := active.Add(1)
			if n > peak.Load() {
				peak.Store(n) // fine for a demo; see 12.3 for a correct "max"
			}
			time.Sleep(10 * time.Millisecond)
			active.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("peak concurrency:", peak.Load())
}
```

Output:

```text
peak concurrency: 2
```

For weighted semaphores (one task takes 3 slots, another 1), see `golang.org/x/sync/semaphore`.

### 5.6 A worker pool fed by a buffered queue

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int, 100)    // queue of work
	results := make(chan int, 100) // room for every result

	var wg sync.WaitGroup
	for range 3 { // three workers
		wg.Go(func() {
			for j := range jobs { // until jobs is closed and drained
				results <- j * j
			}
		})
	}

	for i := 1; i <= 9; i++ {
		jobs <- i
	}
	close(jobs) // no more jobs: workers' range loops end

	wg.Wait()
	close(results) // all workers done: no more results

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println("sum of squares 1..9:", sum)
}
```

Output:

```text
sum of squares 1..9: 285
```

Here `results` has room for every result, so `wg.Wait()` before reading is safe. If it could not hold them all, the workers would block on `results <- ...`, `wg.Wait()` would never return, and the program would deadlock. The general fix is to close `results` from a separate goroutine (`go func() { wg.Wait(); close(results) }()`) and read in `main` at the same time; 6.5 shows it.

### 5.7 Choosing a buffer size

| Size | When |
| --- | --- |
| 0 (unbuffered) | default. You want the handshake, or you are not sure |
| 1 | a single result or signal that must never block the sender (5.4), or "latest value" mailboxes |
| N = number of senders | each sender sends exactly once and must never block |
| a measured size | smoothing bursts between stages of a pipeline; benchmark it |
| "very large, just in case" | almost always wrong. It hides deadlocks until production load fills it, and holds memory |

There are no **unbounded** channels in Go. If you think you need one, you usually need backpressure (let the producer slow down) or to drop work.

### 5.8 `len` and `cap` are snapshots

`len(ch)` can be out of date the moment you read it, because other goroutines are sending and receiving. Never write `if len(ch) < cap(ch) { ch <- v }` to avoid blocking: another goroutine can fill the slot in between. Use `select` with `default` (7.3) for a non-blocking send. `len` is fine for metrics and logging.

### 5.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Adding a buffer to "fix" a deadlock | It only delays it until the buffer fills. Fix the missing receiver |
| Unbuffered result channel + caller that may time out | Use capacity 1 (5.4) |
| `wg.Wait()` before draining a results channel that cannot hold all results | Close the results channel from a separate goroutine after `Wait`, read concurrently |
| `if len(ch) > 0 { v := <-ch }` with several receivers | Another receiver may take it first and you block. Use `select` with `default` |
| Treating a send on a buffered channel as "the receiver has it" | It only means it is in the buffer |

### 5.10 Practice

1. Predict, then check: `ch := make(chan int, 2); ch <- 1; ch <- 2; ch <- 3` in `main`. What happens?
2. Change the worker pool in 5.6 so `results` is unbuffered, and fix the resulting deadlock without adding a buffer.
3. Write a function `firstResponse(urls []string) string` that starts a goroutine per URL with a simulated random delay and returns the first answer, without leaking the others (hint: capacity).
4. Use a buffered channel as a semaphore to download 20 "files" with at most 4 at a time. Print the peak concurrency.
5. Explain why `len(ch)` is safe to call from many goroutines, but not useful for deciding whether a send will block.

---

## 6. Direction and close

### 6.1 Directional channel types

A channel type can be restricted to one direction:

| Type | Can | Cannot |
| --- | --- | --- |
| `chan T` | send, receive, close | |
| `chan<- T` (send-only) | send, close | receive |
| `<-chan T` (receive-only) | receive | send, **close** |

A bidirectional `chan T` converts **implicitly** to either direction, so you write `make(chan T)` and let function parameters narrow it. A directional channel can never be turned back into a bidirectional one.

```go
package main

import "fmt"

// produce can only send on out.
func produce(out chan<- int) {
	for i := range 3 {
		out <- i
	}
	close(out) // a send-only channel may be closed
}

// consume can only receive from in.
func consume(in <-chan int) int {
	sum := 0
	for v := range in {
		sum += v
	}
	return sum
}

func main() {
	ch := make(chan int)     // bidirectional
	go produce(ch)           // converts to chan<- int
	fmt.Println(consume(ch)) // converts to <-chan int
}
```

Output:

```text
3
```

Directions document intent and let the compiler catch mistakes:

| Code | Compiler error |
| --- | --- |
| `v := <-out` where `out chan<- int` | `invalid operation: cannot receive from send-only channel out` |
| `in <- 1` where `in <-chan int` | `invalid operation: cannot send to receive-only channel in` |
| `close(in)` where `in <-chan int` | `invalid operation: cannot close receive-only channel in` |

Reading the arrows: `chan<- T`, the arrow points **into** `chan` (you put values in). `<-chan T`, the arrow points **out of** `chan` (you take values out). When nesting, `<-` binds to the leftmost `chan`: `chan<- <-chan int` is a send-only channel of receive-only channels.

### 6.2 `close`: "no more values will be sent"

`close(ch)` marks a channel as closed. It does not destroy it or drop buffered values:

- Values already in the buffer can still be received.
- After the buffer is empty, every receive returns **immediately** with the **zero value** and `ok == false`.
- `for v := range ch` stops when the channel is closed **and** empty.

```go
package main

import "fmt"

func main() {
	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	close(ch)

	v, ok := <-ch
	fmt.Println(v, ok) // buffered value is still delivered
	v, ok = <-ch
	fmt.Println(v, ok)
	v, ok = <-ch
	fmt.Println(v, ok) // closed and empty: zero value, false
	v, ok = <-ch
	fmt.Println(v, ok) // and again, forever, without blocking
}
```

Output:

```text
10 true
20 true
0 false
0 false
```

`ok` is the only way to tell "a real zero was sent" from "the channel is closed". `range` checks it for you.

### 6.3 The rules of closing

| Operation | Open channel | Closed channel | `nil` channel |
| --- | --- | --- | --- |
| `ch <- v` | send (may block) | **panic: send on closed channel** | blocks forever |
| `<-ch` | receive (may block) | buffered values, then zero value with `ok=false`, never blocks | blocks forever |
| `close(ch)` | closes it | **panic: close of closed channel** | **panic: close of nil channel** |
| `len(ch)`, `cap(ch)` | current values | values left in the buffer, capacity | 0, 0 |

All three panics in one program, each recovered so you can see the messages:

```go
package main

import "fmt"

func try(name string, f func()) {
	defer func() { fmt.Printf("%-16s %v\n", name+":", recover()) }()
	f()
}

func main() {
	try("send on closed", func() {
		ch := make(chan int, 1)
		close(ch)
		ch <- 1
	})
	try("close twice", func() {
		ch := make(chan int)
		close(ch)
		close(ch)
	})
	try("close nil", func() {
		var ch chan int
		close(ch)
	})
}
```

Output:

```text
send on closed:  send on closed channel
close twice:     close of closed channel
close nil:       close of nil channel
```

There is no `isClosed(ch)` function, on purpose: the answer could change right after you got it. Design the program so only one party decides when to close.

### 6.4 Who closes? The sender

The guiding rule: **only the sender closes, and only when it will send no more.** The receiver never closes, because it cannot know whether a sender is about to send (which would panic).

| Situation | Who closes |
| --- | --- |
| One sender | that sender, with `defer close(ch)` |
| Many senders | nobody among them. A coordinator waits for all senders (`WaitGroup`) and then closes |
| Receiver wants senders to stop early | the receiver closes a **separate** `done` channel (or cancels a context) that the senders watch; the data channel is still closed by the sending side |
| Nobody needs to know the end | do not close at all. Closing is a message to receivers, not a cleanup step |

### 6.5 Many senders: close after `Wait`, in its own goroutine

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	results := make(chan string) // unbuffered on purpose

	var wg sync.WaitGroup
	for _, name := range []string{"a", "b", "c"} {
		wg.Go(func() {
			for i := range 2 {
				results <- fmt.Sprintf("%s%d", name, i)
			}
		})
	}

	// Close results when every sender is done. This must run in its own
	// goroutine: main is busy receiving below, and the senders cannot finish
	// until main receives.
	go func() {
		wg.Wait()
		close(results)
	}()

	count := 0
	for r := range results { // ends when results is closed
		_ = r
		count++
	}
	fmt.Println("received", count, "values")
}
```

Output:

```text
received 6 values
```

Putting `wg.Wait(); close(results)` directly in `main` **before** the `range` loop deadlocks: `main` waits for the senders, and the senders wait for `main` to receive.

### 6.6 Closing as a broadcast

A send wakes **one** receiver. A close wakes **all** receivers, now and in the future. That makes `close` the standard "stop" or "ready" signal for any number of goroutines:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	start := make(chan struct{})
	var wg sync.WaitGroup
	ready := make([]bool, 3)

	for i := range 3 {
		wg.Go(func() {
			<-start // all three block here
			ready[i] = true
		})
	}

	close(start) // releases all of them at once
	wg.Wait()
	fmt.Println(ready)
}
```

Output:

```text
[true true true]
```

`context.Context`'s `Done()` channel works exactly this way: cancelling closes it.

### 6.7 You do not have to close channels

An unclosed channel that nobody references any more is garbage collected like any other value. Close a channel **only** to tell receivers that no more values are coming (so `range` ends, or a broadcast fires). Unlike files, channels are not resources that must be released.

### 6.8 Safe "close once" when several parties might close

Sometimes, for example in a `Stop` method that may be called twice, several places could close the same channel. Guard it with `sync.Once` (section 10):

```go
package main

import (
	"fmt"
	"sync"
)

type Service struct {
	quit     chan struct{}
	stopOnce sync.Once
}

func NewService() *Service { return &Service{quit: make(chan struct{})} }

func (s *Service) Stop() {
	s.stopOnce.Do(func() { close(s.quit) }) // second Stop does nothing
}

func (s *Service) Stopped() bool {
	select {
	case <-s.quit:
		return true
	default:
		return false
	}
}

func main() {
	s := NewService()
	fmt.Println("stopped:", s.Stopped())
	s.Stop()
	s.Stop() // no panic
	fmt.Println("stopped:", s.Stopped())
}
```

Output:

```text
stopped: false
stopped: true
```

### 6.9 Return receive-only channels from your APIs

A function that owns a channel should return it as `<-chan T`. Callers then cannot send on it or close it, which keeps the "only the sender closes" rule enforced by the compiler. `time.After`, `time.Tick` and `ctx.Done()` all return `<-chan`.

```go
// no-run
func Watch(path string) <-chan Event { // the caller can only receive
	ch := make(chan Event)
	go func() {
		defer close(ch)
		// ... send events ...
	}()
	return ch
}
```

### 6.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| The receiver closes the channel | Only the sender closes. The receiver signals "stop" through a separate channel or a context |
| Each of many senders calls `close` | Close once, after `wg.Wait()`, in a coordinator goroutine |
| `wg.Wait(); close(ch)` in the same goroutine that must then receive | Put `wg.Wait(); close(ch)` in its own goroutine |
| Forgetting to close, so `for range ch` never ends | The sender must `close(ch)` when done (`defer close(ch)`) |
| Using `v := <-ch` on a channel that may be closed and treating `v` as real | Use `v, ok := <-ch` or `range` |
| Calling `close` to "free" a channel | Not needed. The GC frees it |
| Writing an `isClosed` helper with `recover` | Redesign: give one owner the right to close |

### 6.11 Practice

1. Write `func gen(nums ...int) <-chan int` and `func sq(in <-chan int) <-chan int`, then print `sq(gen(1, 2, 3))`. Each stage closes its own output.
2. Try to close a receive-only channel and read the compiler error.
3. Write a function that merges any number of `<-chan int` into one `<-chan int`, closing the output exactly once when all inputs are closed.
4. Make `Service.Stop` from 6.8 wait until a background goroutine has really exited, not only until the signal was sent.
5. A value of `0` came out of `<-ch`. How do you tell whether someone sent `0` or the channel is closed?

---

## 7. Select and timeouts

### 7.1 `select`: wait on several channel operations

`select` is like a `switch` whose cases are channel operations. It blocks until **one** of them can proceed, runs that case, and is done:

```go
// no-run
select {
case v := <-a:          // receive from a
	use(v)
case v, ok := <-b:      // receive with closed-check
	if !ok { /* b is closed */ }
case c <- x:            // send x to c
	// sent
case <-time.After(time.Second): // a timeout is just another channel
	// nothing happened for 1s
default:                // optional: runs if no other case is ready right now
}
```

How a `select` runs, step by step:

1. All channel expressions and all values to send are **evaluated once**, top to bottom, when the `select` starts (even for cases that will not be chosen).
2. If one or more cases are ready, one of them is picked **uniformly at random**. Not the first one.
3. If none is ready and there is a `default`, `default` runs.
4. Otherwise the goroutine blocks until some case becomes ready.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	fast := make(chan string)
	slow := make(chan string)

	go func() { time.Sleep(10 * time.Millisecond); fast <- "fast" }()
	go func() { time.Sleep(50 * time.Millisecond); slow <- "slow" }()

	for range 2 {
		select {
		case v := <-fast:
			fmt.Println("got", v)
		case v := <-slow:
			fmt.Println("got", v)
		}
	}
}
```

Output:

```text
got fast
got slow
```

### 7.2 Random choice is fair

When several cases are ready at the same time, Go picks randomly, so no channel can starve another:

```go
package main

import "fmt"

func main() {
	a := make(chan int, 1000)
	b := make(chan int, 1000)
	for range 1000 {
		a <- 1
		b <- 1
	}

	countA, countB := 0, 0
	for range 1000 {
		select { // both are always ready
		case <-a:
			countA++
		case <-b:
			countB++
		}
	}
	fmt.Println("a:", countA, "b:", countB)
}
```

Output (about half each, different every run):

```text
a: 492 b: 508
```

Never rely on the order of cases for priority. If you need priority, see 7.9.

### 7.3 `default`: non-blocking send and receive

With a `default` case, `select` never blocks. This gives you "try" operations:

```go
package main

import "fmt"

func trySend(ch chan<- int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false // buffer full (or no receiver waiting)
	}
}

func tryReceive(ch <-chan int) (int, bool) {
	select {
	case v := <-ch:
		return v, true
	default:
		return 0, false // nothing available right now
	}
}

func main() {
	ch := make(chan int, 2)
	fmt.Println(trySend(ch, 1), trySend(ch, 2), trySend(ch, 3)) // third does not fit

	for {
		v, ok := tryReceive(ch)
		if !ok {
			break
		}
		fmt.Println("received", v)
	}
}
```

Output:

```text
true true false
received 1
received 2
```

Typical uses: dropping a metric or log line when the queue is full instead of slowing down the request; checking "has stop been requested?" in the middle of work. Do **not** spin in a loop of `select { ... default: }` waiting for something: that burns a whole CPU core. Block instead.

### 7.4 Timeouts with `time.After`

`time.After(d)` returns a channel that receives the current time once, after `d`. As a `select` case it gives an operation a deadline:

```go
package main

import (
	"fmt"
	"time"
)

func fetch(delay time.Duration) <-chan string {
	ch := make(chan string, 1) // capacity 1: the sender never gets stuck (5.4)
	go func() {
		time.Sleep(delay)
		ch <- "data"
	}()
	return ch
}

func get(delay time.Duration) {
	select {
	case v := <-fetch(delay):
		fmt.Println("got", v)
	case <-time.After(30 * time.Millisecond):
		fmt.Println("timeout")
	}
}

func main() {
	get(5 * time.Millisecond)
	get(100 * time.Millisecond)
}
```

Output:

```text
got data
timeout
```

A timeout makes the **caller** stop waiting. It does **not** stop the work in the goroutine. To stop the work as well, pass a `context` (section 13) that the work checks.

### 7.5 Timers: `time.NewTimer`, `Stop`, `Reset`

`time.After` is a shortcut for `time.NewTimer(d).C`. Use a `*time.Timer` when you need to cancel or restart it:

| Call | Meaning |
| --- | --- |
| `t := time.NewTimer(d)` | fire once on `t.C` after `d` |
| `t.Stop()` | cancel; returns `false` if it had already fired or been stopped |
| `t.Reset(d)` | restart it to fire after `d` from now |
| `time.AfterFunc(d, f)` | call `f` in its own goroutine after `d`; returns a `*Timer` whose `Stop` cancels it |

**Go 1.23 changed timers** (for modules with `go 1.23` or later in `go.mod`; since Go 1.27 always):

1. A timer or ticker that is no longer referenced is garbage collected **even if it was never stopped**. So `time.After` in a loop no longer leaks memory until it fires.
2. Timer channels are **unbuffered** (capacity 0). After `Stop` or `Reset` returns, no stale value from the old timer can be received. The old "drain the channel before Reset" dance is no longer needed.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.NewTimer(20 * time.Millisecond)
	fmt.Println("stopped before firing:", t.Stop())

	t.Reset(10 * time.Millisecond) // reuse it; no draining needed on Go 1.23+
	<-t.C
	fmt.Println("fired after reset")

	fmt.Println("stop after firing:", t.Stop()) // already fired: false

	stop := time.AfterFunc(time.Hour, func() { fmt.Println("never") })
	fmt.Println("AfterFunc cancelled:", stop.Stop())
}
```

Output:

```text
stopped before firing: true
fired after reset
stop after firing: false
AfterFunc cancelled: true
```

### 7.6 One deadline for the whole loop, not per iteration

A `time.After` **inside** a loop's `select` restarts the clock every iteration. That is an "idle timeout" (no message for 1 s). For "the whole job must finish in 1 s", create the timer **once**:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	msgs := make(chan int)
	go func() {
		for i := 0; ; i++ {
			time.Sleep(10 * time.Millisecond) // a message every 10ms, forever
			msgs <- i
		}
	}()

	deadline := time.After(55 * time.Millisecond) // created once
	count := 0
loop:
	for {
		select {
		case <-msgs:
			count++
		case <-deadline:
			break loop // a plain break would only leave the select
		}
	}
	fmt.Println("stopped by the overall deadline; got at least 4 messages:", count >= 4)
}
```

Output:

```text
stopped by the overall deadline; got at least 4 messages: true
```

If the timeout were `case <-time.After(55 * time.Millisecond):` inside the loop, it would never fire, because a message arrives every 10 ms and each iteration starts a new 55 ms timer. (The producer goroutine is left blocked here; in real code give it a stop signal too.)

### 7.7 `break` inside `select` and labelled loops

`break` inside a `select` case leaves the **select**, not the surrounding `for`. Use a label (as above), a `return`, or a flag. This is one of the most common surprises in Go concurrency code. `continue` is fine: it applies to the `for`.

### 7.8 Tickers: repeating events

`time.NewTicker(d)` delivers a value on `t.C` every `d`. If the receiver is slow, ticks are **dropped**, not queued. Always `defer t.Stop()` (since Go 1.23 an unreferenced ticker is collected anyway, but stopping is clearer and stops it right away).

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	done := time.After(55 * time.Millisecond)
	ticks := 0
	for {
		select {
		case <-ticker.C:
			ticks++
		case <-done:
			fmt.Println("ticks:", ticks)
			return
		}
	}
}
```

Output:

```text
ticks: 5
```

On a heavily loaded machine you may see 4 or 6: timers are never early, but they can be late.

`ticker.Reset(d)` changes the period. `time.Tick(d)` returns just the channel; since Go 1.23 it is safe to use because the ticker is freed when unreachable, but you cannot stop it early.

### 7.9 Priority between cases

`select` is random. To prefer one channel (for example, handle `stop` before more work), check it first in its own non-blocking `select`:

```go
package main

import "fmt"

func main() {
	work := make(chan int, 10)
	stop := make(chan struct{})
	for i := range 10 {
		work <- i
	}
	close(stop) // stop is ready from the start, and so is work

	processed := 0
	for {
		select { // 1. high priority first
		case <-stop:
			fmt.Println("stopped; processed", processed)
			return
		default:
		}
		select { // 2. then wait for either
		case <-stop:
			fmt.Println("stopped; processed", processed)
			return
		case <-work:
			processed++
		}
	}
}
```

Output:

```text
stopped; processed 0
```

Without the first `select`, the loop would process a random number of items (often a few) before noticing `stop`.

### 7.10 `select {}` blocks forever

An empty `select` has no cases and blocks the goroutine forever without using CPU. Occasionally used at the end of `main` in a program where all work happens in other goroutines (servers). If no other goroutine can ever run, it is reported as a deadlock.

### 7.11 The `for`-`select` loop: the shape of a long-running goroutine

Most background goroutines look like this: loop forever, wait for work or a stop signal:

```go
package main

import (
	"fmt"
	"time"
)

func worker(jobs <-chan string, quit <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case j, ok := <-jobs:
			if !ok {
				fmt.Println("jobs closed, exiting")
				return
			}
			fmt.Println("job:", j)
		case <-tick.C:
			// periodic housekeeping would go here
		case <-quit:
			fmt.Println("quit requested, exiting")
			return
		}
	}
}

func main() {
	jobs := make(chan string)
	quit := make(chan struct{})
	done := make(chan struct{})
	go worker(jobs, quit, done)

	jobs <- "resize image"
	jobs <- "send email"
	close(quit)
	<-done // wait for the worker to really stop
}
```

Output:

```text
job: resize image
job: send email
quit requested, exiting
```

### 7.12 Edge cases

| Case | Behaviour |
| --- | --- |
| Same channel in two cases | Allowed; one is chosen at random when ready |
| A case's channel is `nil` | That case can never be chosen (section 8) |
| A case sends on a **closed** channel | If chosen, it panics. A send case on a closed channel is always "ready", so it **will** be chosen |
| A receive case on a closed channel | Always ready: returns the zero value at once. In a loop this spins; set the channel to `nil` after you see `ok == false` |
| Expressions in cases | All evaluated once on entry, including function calls like `<-fetch()` and the value in `ch <- compute()` |
| `select` with only `default` | Runs `default` immediately |
| `select` with one case and no `default` | Same as the plain channel operation |

### 7.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| `break` inside a select case to leave a loop | Use a labelled `break`, or `return` |
| `time.After` in the loop when you meant an overall deadline | Create the timer once before the loop, or use `context.WithTimeout` |
| Assuming the first case has priority | Choice is random; use the two-step pattern in 7.9 |
| Busy loop with `default` | Remove `default` and block, or add a ticker |
| Receiving from a closed channel in a `for`-`select` forever | Check `ok` and return, or set the channel to nil |
| Unbuffered result channel with a timeout | The sender leaks. Use capacity 1 |
| Draining a timer channel before `Reset` on Go 1.23+ | Not needed, and with an unbuffered channel the drain can block. Just call `Reset` |

### 7.14 Practice

1. Write `func withTimeout(f func() int, d time.Duration) (int, error)` that returns `errors.New("timeout")` if `f` takes longer than `d`. Make sure no goroutine is left blocked.
2. Write a goroutine that prints "tick" every 100 ms and stops when a `quit` channel is closed. Count the ticks.
3. Implement a "debounce": collect events from a channel and only act after 50 ms without new events.
4. Write a heartbeat: a worker sends on `heartbeat` every 20 ms while it works; the supervisor reports "worker stuck" if no heartbeat arrives for 100 ms.
5. Explain why `case ch <- compute():` calls `compute()` even if another case is chosen.

---

## 8. Nil channels

### 8.1 What a nil channel does

The zero value of a channel type is `nil`. A nil channel is not an error at compile time, and it behaves very specifically:

| Operation on a `nil` channel | Result |
| --- | --- |
| send `ch <- v` | blocks **forever** |
| receive `<-ch` | blocks **forever** |
| `close(ch)` | **panics**: close of nil channel |
| `len(ch)`, `cap(ch)` | 0 |
| `for range ch` | blocks forever |
| a `select` case on it | **never** chosen |

That last line is the useful one.

### 8.2 Accidental nil channels

Forgetting `make` is a classic bug. The program just hangs (or, if nothing else runs, the runtime reports a deadlock):

```go
package main

import "fmt"

type Server struct {
	requests chan string // nil until someone makes it
}

func main() {
	s := &Server{} // forgot: requests: make(chan string, 1)
	s.requests <- "hello"
	fmt.Println("never reached")
}
```

Output:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send (nil chan)]:
main.main()
...
```

The stack trace says `(nil chan)`, which points straight at the bug. Initialise channels in a constructor (`NewServer`).

### 8.3 Disabling a `select` case

Setting a channel variable to `nil` turns its `select` case off, because a nil case is never ready. This is the clean way to keep reading from several channels when one of them closes before the others:

```go
package main

import "fmt"

func source(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

// merge reads a and b until both are closed.
func merge(a, b <-chan int) []int {
	var out []int
	for a != nil || b != nil { // loop while at least one is still open
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // a is finished: never select it again
				continue
			}
			out = append(out, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			out = append(out, v)
		}
	}
	return out
}

func main() {
	got := merge(source(1, 2, 3), source(10, 20))
	sum := 0
	for _, v := range got {
		sum += v
	}
	fmt.Println(len(got), "values, sum", sum)
}
```

Output:

```text
5 values, sum 36
```

Without `a = nil`, after `a` is closed its case would be ready **all the time** (a closed channel returns zero values immediately), so the loop would spin and append zeros.

### 8.4 Sending only when you have something to send

The same trick works for send cases. Here a goroutine buffers values from `in` and forwards them to a slow `out`. The send case is enabled only while there is something pending:

```go
package main

import "fmt"

// buffer accepts values from in without blocking the producer,
// and forwards them to out in order.
func buffer(in <-chan int, out chan<- int) {
	defer close(out)
	var pending []int
	for in != nil || len(pending) > 0 {
		var sendCh chan<- int // nil: send case disabled
		var next int
		if len(pending) > 0 {
			sendCh = out // enable the send case
			next = pending[0]
		}
		select {
		case v, ok := <-in:
			if !ok {
				in = nil // stop receiving, keep sending what is left
				continue
			}
			pending = append(pending, v)
		case sendCh <- next:
			pending = pending[1:]
		}
	}
}

func main() {
	in := make(chan int)
	out := make(chan int)
	go buffer(in, out)

	for i := 1; i <= 5; i++ {
		in <- i // never blocks for long: buffer always accepts
	}
	close(in)

	for v := range out {
		fmt.Print(v, " ")
	}
	fmt.Println()
}
```

Output:

```text
1 2 3 4 5
```

Note that `next` is evaluated even when `sendCh` is nil (7.12): that is why it is set to a harmless zero when nothing is pending.

### 8.5 Pausing and resuming a source

Assigning a real channel back re-enables a case. Here a ticker is switched off and on through a `pause` control channel:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()

	pause := make(chan bool)
	go func() {
		time.Sleep(22 * time.Millisecond)
		pause <- true // pause
		time.Sleep(50 * time.Millisecond)
		pause <- false // resume
	}()

	ticks := ticker.C
	count := 0
	deadline := time.After(100 * time.Millisecond)
	for {
		select {
		case <-ticks: // nil while paused
			count++
		case p := <-pause:
			if p {
				ticks = nil
				fmt.Println("paused after", count >= 3, "(at least 3 ticks)")
			} else {
				ticks = ticker.C
				fmt.Println("resumed")
			}
		case <-deadline:
			fmt.Println("done")
			return
		}
	}
}
```

Output:

```text
paused after true (at least 3 ticks)
resumed
done
```

### 8.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Struct field of channel type never initialised | Make channels in a constructor; look for `(nil chan)` in stack traces |
| Closed channel left in a `select` loop | Set it to `nil` once `ok == false` |
| `close(ch)` on a channel that may be nil | Check, or make sure it is always made |
| Loop condition that never ends after setting both channels to nil | Loop on `for a != nil || b != nil` |
| Relying on a nil channel in a `select` with no other cases | `select` with only nil cases blocks forever |

### 8.7 Practice

1. Change `merge` in 8.3 to take any number of channels (`...<-chan int`). Hint: `reflect.Select` exists, but try a goroutine per input plus a `WaitGroup` instead.
2. Write a program that hangs on a nil channel and read the `(nil chan)` hint in the deadlock trace.
3. Use the nil-channel trick to write a rate-limited forwarder: forward at most one value from `in` to `out` per tick of a ticker.
4. In 8.4, what goes wrong if you do not set `in = nil` after it closes?

---

## 9. Mutex and RWMutex

### 9.1 The problem: a data race

When two goroutines access the same variable at the same time and at least one access is a write, you have a **data race**. The result is undefined: lost updates, torn values, crashes. `counter++` looks like one step but is three: load, add, store. Two goroutines can both load 5, both store 6, and one increment is lost.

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
		wg.Go(func() {
			counter++ // DATA RACE: unsynchronised read-modify-write
		})
	}
	wg.Wait()
	fmt.Println("counter:", counter)
}
```

Output (often less than 1000, different each run):

```text
counter: 984
```

Run it with the **race detector** and Go tells you exactly where:

```bash
go run -race .
```

```text
==================
WARNING: DATA RACE
Read at 0x00c000012128 by goroutine 8:
  main.main.func1()
      /path/main.go:13 +0x2e

Previous write at 0x00c000012128 by goroutine 7:
  main.main.func1()
      /path/main.go:13 +0x3e

Goroutine 8 (running) created at:
  sync.(*WaitGroup).Go()
      /usr/local/go/src/sync/waitgroup.go:238 +0x72
...
==================
counter: 838
Found 1 data race(s)
exit status 66
```

Even when the number happens to come out right, the program is wrong. Section 15 covers races in depth.

### 9.2 `sync.Mutex`: one goroutine at a time

A **mutex** (mutual exclusion lock) lets only one goroutine at a time run the code between `Lock` and `Unlock`, called the **critical section**:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var (
		mu      sync.Mutex
		counter int
		wg      sync.WaitGroup
	)
	for range 1000 {
		wg.Go(func() {
			mu.Lock()
			counter++ // only one goroutine at a time gets here
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Println("counter:", counter)
}
```

Output:

```text
counter: 1000
```

| Method | Meaning |
| --- | --- |
| `mu.Lock()` | wait until the mutex is free, then take it |
| `mu.Unlock()` | release it. Unlocking an unlocked mutex is a **fatal error** (cannot be recovered) |
| `mu.TryLock()` | take it if free and return `true`, else return `false` without waiting (Go 1.18). Rarely the right tool |

The zero value is an unlocked mutex. A mutex is not tied to a goroutine: one goroutine may lock it and another unlock it (allowed, but confusing; avoid).

The memory guarantee: everything a goroutine wrote before `Unlock` is visible to the next goroutine after its `Lock` returns.

### 9.3 The idiomatic shape: mutex next to the data, `defer Unlock`

Put the mutex in the struct, right above the fields it protects, and give the struct **pointer** receivers. Lock at the top of each method and `defer` the unlock, so every return path (and a panic) releases it:

```go
package main

import (
	"fmt"
	"sync"
)

// Inventory is safe for concurrent use.
type Inventory struct {
	mu    sync.Mutex     // guards items
	items map[string]int // name -> quantity
}

func NewInventory() *Inventory {
	return &Inventory{items: make(map[string]int)}
}

func (inv *Inventory) Add(name string, n int) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	inv.items[name] += n
}

// Take removes n items, or reports false if there are not enough.
func (inv *Inventory) Take(name string, n int) bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if inv.items[name] < n { // check and act under ONE lock
		return false
	}
	inv.items[name] -= n
	return true
}

func (inv *Inventory) Count(name string) int {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.items[name]
}

func main() {
	inv := NewInventory()
	inv.Add("apple", 100)

	var wg sync.WaitGroup
	var mu sync.Mutex
	taken := 0
	for range 150 { // 150 customers try to take 1 apple each
		wg.Go(func() {
			if inv.Take("apple", 1) {
				mu.Lock()
				taken++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("taken:", taken, "left:", inv.Count("apple"))
}
```

Output:

```text
taken: 100 left: 0
```

`Take` checks **and** updates under one lock. If it called `Count` and then a separate locked "subtract", two goroutines could both see 1 apple and both take it. That bug is a **race condition** (a logic race) even though every access is locked: section 15.2.

### 9.4 Keep critical sections short

While one goroutine holds the lock, all others that want it wait. Do slow work (network, disk, heavy computation, sending on channels) **outside** the lock:

```go
// no-run
// WRONG: holds the lock during a slow network call.
func (c *Cache) Get(key string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok {
		return v
	}
	v := fetchFromNetwork(key) // everyone else waits for this
	c.m[key] = v
	return v
}

// BETTER: lock only around the map accesses.
func (c *Cache) Get(key string) string {
	c.mu.Lock()
	v, ok := c.m[key]
	c.mu.Unlock()
	if ok {
		return v
	}
	v = fetchFromNetwork(key) // no lock held
	c.mu.Lock()
	c.m[key] = v // two goroutines may both fetch the same key; usually fine
	c.mu.Unlock()
	return v
}
```

If fetching the same key twice is not acceptable, use `golang.org/x/sync/singleflight`, or store a per-key `sync.OnceValue` (section 10.5).

### 9.5 Mutexes are not re-entrant

A goroutine that already holds a mutex and calls `Lock` again **blocks forever** waiting for itself. This often happens when one locked method calls another locked method:

```go
package main

import (
	"fmt"
	"sync"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func (a *Account) Withdraw(n int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Balance() < n { // Balance locks a.mu again: blocks forever
		return false
	}
	a.balance -= n
	return true
}

func main() {
	a := &Account{balance: 10}
	fmt.Println(a.Withdraw(5))
}
```

Output:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [sync.Mutex.Lock]:
...
```

The usual fix: an unexported helper that assumes the lock is already held, named so that is obvious:

```go
// no-run
func (a *Account) balanceLocked() int { return a.balance } // caller holds a.mu

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balanceLocked()
}

func (a *Account) Withdraw(n int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.balanceLocked() < n {
		return false
	}
	a.balance -= n
	return true
}
```

### 9.6 Never copy a mutex, and never leak protected data

- A struct containing a mutex must not be copied after first use. Use pointer receivers and pass pointers. `go vet` reports copies (`copylocks`). A value receiver like `func (c Counter) Inc()` locks a **copy**, protecting nothing.
- Returning a protected map or slice hands out a reference to the guarded memory. The caller then reads it without the lock: a data race. Return a **copy**:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

type Registry struct {
	mu    sync.Mutex
	names map[string]bool
}

// Snapshot returns a copy that the caller may use freely.
func (r *Registry) Snapshot() map[string]bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.names)
}

func (r *Registry) Add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names[name] = true
}

func main() {
	r := &Registry{names: map[string]bool{}}
	r.Add("ana")
	snap := r.Snapshot()
	r.Add("bo") // does not affect snap
	fmt.Println(slices.Sorted(maps.Keys(snap)), len(r.Snapshot()))
}
```

Output:

```text
[ana] 2
```

### 9.7 Maps are not safe for concurrent writes

A built-in map written by several goroutines at the same time is not just a data race: the runtime detects it and **kills the program** with a fatal error that `recover` cannot catch:

```go
package main

import "sync"

func main() {
	m := map[int]int{}
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			for j := range 10_000 {
				m[j] = i // concurrent writes
			}
		})
	}
	wg.Wait()
}
```

Output (exit status 2):

```text
fatal error: concurrent map writes
...
```

Concurrent **reads only** are fine. Any mix of reads and writes needs a `Mutex`, an `RWMutex`, or `sync.Map` (section 11).

### 9.8 `sync.RWMutex`: many readers or one writer

An `RWMutex` has two modes. Any number of goroutines can hold the **read** lock together, but the **write** lock is exclusive (no readers, no other writers):

| Method | Meaning |
| --- | --- |
| `RLock()` / `RUnlock()` | shared read lock |
| `Lock()` / `Unlock()` | exclusive write lock |
| `TryRLock()`, `TryLock()` | non-blocking attempts |
| `RLocker()` | a `sync.Locker` whose `Lock`/`Unlock` call `RLock`/`RUnlock` |

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Config struct {
	mu   sync.RWMutex
	vals map[string]string
}

func (c *Config) Get(key string) string {
	c.mu.RLock() // many Gets can run at the same time
	defer c.mu.RUnlock()
	time.Sleep(10 * time.Millisecond) // pretend reading is slow
	return c.vals[key]
}

func (c *Config) Set(key, val string) {
	c.mu.Lock() // waits for all readers to leave
	defer c.mu.Unlock()
	c.vals[key] = val
}

func main() {
	c := &Config{vals: map[string]string{"mode": "fast"}}

	start := time.Now()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = c.Get("mode") })
	}
	wg.Wait()
	// With a plain Mutex this would take ~100ms (10 × 10ms one after another).
	fmt.Println("10 readers in parallel took under 50ms:", time.Since(start) < 50*time.Millisecond)

	c.Set("mode", "safe")
	fmt.Println(c.Get("mode"))
}
```

Output:

```text
10 readers in parallel took under 50ms: true
safe
```

### 9.9 RWMutex rules and traps

- **Writers are not starved.** Once a writer calls `Lock`, new `RLock` calls wait until that writer has finished. Readers already inside finish first.
- **Therefore, recursive read locking can deadlock.** If a goroutine holds `RLock` and calls `RLock` again while a writer is waiting, the second `RLock` waits for the writer, and the writer waits for the first `RLock`. Never take `RLock` twice in one goroutine.
- You cannot **upgrade** a read lock to a write lock. Release the read lock, take the write lock, and **re-check** the condition, because the state may have changed in between.
- An `RWMutex` costs more than a `Mutex` per operation. It only pays off when reads clearly dominate **and** the critical sections are not tiny. For a map lookup that takes nanoseconds, a plain `Mutex` is often as fast or faster. Benchmark.

The "check, upgrade, re-check" pattern:

```go
package main

import (
	"fmt"
	"strings"
	"sync"
)

type Cache struct {
	mu sync.RWMutex
	m  map[string]string
}

func (c *Cache) Get(key string) string {
	c.mu.RLock()
	v, ok := c.m[key]
	c.mu.RUnlock()
	if ok {
		return v // fast path: read lock only
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok { // RE-CHECK: another goroutine may have filled it
		return v
	}
	v = strings.ToUpper(key) // compute and store
	c.m[key] = v
	return v
}

func main() {
	c := &Cache{m: map[string]string{}}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { c.Get("go") })
	}
	wg.Wait()
	fmt.Println(c.Get("go"), len(c.m))
}
```

Output:

```text
GO 1
```

### 9.10 Several mutexes: always lock in the same order

When an operation needs two locks (a transfer between two accounts), two goroutines taking them in opposite orders can deadlock: A holds lock 1 and waits for lock 2, B holds lock 2 and waits for lock 1. Fix: define a global order (by ID, for example) and always follow it:

```go
package main

import (
	"fmt"
	"sync"
)

type Account struct {
	ID      int
	mu      sync.Mutex
	Balance int
}

func Transfer(from, to *Account, amount int) {
	first, second := from, to
	if to.ID < from.ID { // always lock the lower ID first
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	from.Balance -= amount
	to.Balance += amount
}

func main() {
	a := &Account{ID: 1, Balance: 1000}
	b := &Account{ID: 2, Balance: 1000}

	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { Transfer(a, b, 1) }) // opposite directions at the same time
		wg.Go(func() { Transfer(b, a, 1) })
	}
	wg.Wait()
	fmt.Println(a.Balance, b.Balance, a.Balance+b.Balance)
}
```

Output:

```text
1000 1000 2000
```

Remove the ordering (`first, second := from, to` always) and the program will usually freeze with "all goroutines are asleep - deadlock!". (Transferring from an account to itself would lock the same mutex twice; real code must reject `from == to`.)

### 9.11 Fairness and starvation mode

`sync.Mutex` is mostly "first come, not necessarily first served": a goroutine that is already running can grab a just-released lock before a sleeping waiter wakes up, which is faster. To prevent unfairness, if a waiter has waited more than **1 ms**, the mutex switches to **starvation mode** and hands ownership directly to the waiter at the front of the queue until the queue is short again. You get good throughput normally and bounded waiting under contention, with no settings to tune.

### 9.12 Mutex or channel?

| Use a **mutex** (or atomic) when | Use a **channel** when |
| --- | --- |
| protecting the internal state of a struct (a cache, a counter, a map) | passing ownership of data from one goroutine to another |
| the critical section is short and local | coordinating stages of work (pipelines, worker pools) |
| many goroutines read and update the same thing | signalling events: done, cancel, ready |
| performance matters and there is nothing to "send" | you need `select` with timeouts or several sources |

A practical test: if you are sending on a channel only to update a variable owned by another goroutine and wait for the answer, a mutex is probably simpler.

### 9.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| Forgetting `Unlock` on an early return or panic | `defer mu.Unlock()` right after `Lock` |
| Value receiver on a type with a mutex | Use pointer receivers; run `go vet` |
| Calling a locking method from another locking method | Split into `xxxLocked` helpers |
| Check, unlock, then act | Check and act under the same lock, or re-check after re-locking |
| Holding a lock during I/O or a channel send | Copy what you need, unlock, then do the slow work |
| Returning internal maps or slices from locked methods | Return copies (`maps.Clone`, `slices.Clone`) |
| Taking two locks in different orders | Define one global order |
| `RLock` taken twice in one goroutine | Never nest read locks |
| Protecting **some** accesses of a variable | **Every** access, reads too, must hold the lock |

### 9.14 Practice

1. Build a `SafeCounter` with `Inc(key string)` and `Value(key string) int`. Hammer it from 100 goroutines and run with `-race`.
2. Write `BankAccount` with `Deposit`, `Withdraw` (fails if insufficient) and `Balance`. Show with a test that 1,000 concurrent withdrawals of 1 from a balance of 500 succeed exactly 500 times.
3. Benchmark a map guarded by `Mutex` against one guarded by `RWMutex` with 99% reads and 1% writes. Then try 50/50.
4. Reproduce the transfer deadlock from 9.10 by removing the ordering. Then fix it again.
5. Explain why a value receiver on a struct with a mutex compiles but protects nothing.

---

## 10. Once and OnceValue

### 10.1 `sync.Once`: run something exactly once

`once.Do(f)` calls `f` the first time `Do` is called on that `Once`, and never again. If several goroutines call `Do` at the same time, one runs `f` and the others **wait until `f` has returned**. After that, everyone sees what `f` did.

The classic use is lazy initialisation of something expensive, only when it is first needed:

```go
package main

import (
	"fmt"
	"sync"
)

type DB struct{ name string }

var (
	dbOnce sync.Once
	db     *DB
)

func getDB() *DB {
	dbOnce.Do(func() {
		fmt.Println("connecting...") // printed only once
		db = &DB{name: "main"}
	})
	return db
}

func main() {
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = getDB() })
	}
	wg.Wait()
	fmt.Println("db:", getDB().name)
}
```

Output:

```text
connecting...
db: main
```

### 10.2 `sync.OnceFunc`, `OnceValue`, `OnceValues` (Go 1.21+)

These wrap a function so that it runs at most once, and they bundle the result with the `Once`, so you do not need package-level variables:

| Function | Returns | Use for |
| --- | --- | --- |
| `sync.OnceFunc(f func())` | `func()` | one-time side effects |
| `sync.OnceValue(f func() T)` | `func() T` | a lazily computed value |
| `sync.OnceValues(f func() (T1, T2))` | `func() (T1, T2)` | a lazily computed value and an error |

```go
package main

import (
	"errors"
	"fmt"
	"sync"
)

var config = sync.OnceValue(func() map[string]string {
	fmt.Println("loading config")
	return map[string]string{"env": "prod"}
})

var loadKey = sync.OnceValues(func() (string, error) {
	fmt.Println("reading key")
	return "", errors.New("key file missing")
})

var initMetrics = sync.OnceFunc(func() { fmt.Println("metrics initialised") })

func main() {
	fmt.Println(config()["env"])
	fmt.Println(config()["env"]) // cached: no second "loading"

	for range 2 {
		k, err := loadKey()
		fmt.Printf("key=%q err=%v\n", k, err) // the ERROR is cached too
	}

	initMetrics()
	initMetrics()
}
```

Output:

```text
loading config
prod
prod
reading key
key="" err=key file missing
key="" err=key file missing
metrics initialised
```

### 10.3 Panics inside the once-function

`Once.Do` and the `OnceXxx` helpers behave **differently** when `f` panics:

| | `once.Do(f)` | `OnceFunc` / `OnceValue` / `OnceValues` |
| --- | --- | --- |
| First call | the panic propagates to the caller | the panic propagates to the caller |
| Later calls | `f` is considered **done**: nothing runs, no panic, your variables are left half-initialised | **re-panic with the same value** every time |

```go
package main

import (
	"fmt"
	"sync"
)

func call(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	f()
	fmt.Printf("%s: returned normally\n", name)
}

func main() {
	var once sync.Once
	bad := func() { panic("init failed") }
	call("Do #1", func() { once.Do(bad) })
	call("Do #2", func() { once.Do(bad) }) // silently does nothing

	onceBad := sync.OnceFunc(bad)
	call("OnceFunc #1", onceBad)
	call("OnceFunc #2", onceBad) // panics again
}
```

Output:

```text
Do #1: panic: init failed
Do #2: returned normally
OnceFunc #1: panic: init failed
OnceFunc #2: panic: init failed
```

The `OnceXxx` behaviour is safer: you cannot accidentally use a half-initialised value.

### 10.4 `Once` does not retry on error

`sync.Once` has no notion of failure. If the first attempt fails (the database was down for a second), every later caller gets the failed result forever. When you want "succeed once, but keep retrying until then", write it with a mutex:

```go
package main

import (
	"errors"
	"fmt"
	"sync"
)

// RetryOnce runs fn until it succeeds once, then caches the value.
type RetryOnce[T any] struct {
	mu   sync.Mutex
	done bool
	val  T
}

func (r *RetryOnce[T]) Get(fn func() (T, error)) (T, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.done {
		return r.val, nil
	}
	v, err := fn()
	if err != nil {
		var zero T
		return zero, err // not cached: the next call tries again
	}
	r.val, r.done = v, true
	return v, nil
}

func main() {
	attempts := 0
	connect := func() (string, error) {
		attempts++
		if attempts < 3 {
			return "", errors.New("connection refused")
		}
		return "conn#1", nil
	}

	var conn RetryOnce[string]
	for range 4 {
		v, err := conn.Get(connect)
		fmt.Printf("%q %v\n", v, err)
	}
	fmt.Println("attempts:", attempts)
}
```

Output:

```text
"" connection refused
"" connection refused
"conn#1" <nil>
"conn#1" <nil>
attempts: 3
```

### 10.5 One computation per key

`OnceValue` stored in a map gives you "compute each key once, even when many goroutines ask for the same key at the same time", without holding the map's lock during the computation:

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Memo struct {
	mu    sync.Mutex
	calls map[string]func() int
	f     func(string) int
}

func (m *Memo) Get(key string) int {
	m.mu.Lock()
	get, ok := m.calls[key]
	if !ok {
		get = sync.OnceValue(func() int { return m.f(key) })
		m.calls[key] = get
	}
	m.mu.Unlock()
	return get() // the expensive call runs outside the map lock, once per key
}

func main() {
	var computed atomic.Int32
	m := &Memo{calls: map[string]func() int{}, f: func(s string) int {
		computed.Add(1)
		return len(s)
	}}

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { m.Get("hello"); m.Get("go") })
	}
	wg.Wait()
	fmt.Println("hello:", m.Get("hello"), "computations:", computed.Load())
}
```

Output:

```text
hello: 5 computations: 2
```

### 10.6 Calling `Do` from inside `f` deadlocks

`Do` waits for `f` to return. If `f` calls `Do` on the **same** `Once`, it waits for itself:

```go
package main

import "sync"

var once sync.Once

func setup() {
	once.Do(setup) // waits for the outer Do, which waits for this call
}

func main() {
	once.Do(setup)
}
```

Output:

```text
fatal error: all goroutines are asleep - deadlock!
```

The same applies to a `OnceFunc` that calls itself.

### 10.7 `Once` vs `init()` vs a plain variable

| Approach | Runs | Good for |
| --- | --- | --- |
| `var x = compute()` at package level | at program start, before `main` | cheap, always-needed values |
| `func init()` | at program start, before `main` | registering things, checks that must run at start |
| `sync.Once` / `OnceValue` | on first use, from any goroutine | expensive or optional things (connections, big tables), and values that depend on configuration read in `main` |

Package initialisation runs in a single goroutine, so `init` needs no locking. Lazy initialisation can happen from many goroutines, which is exactly what `Once` handles.

### 10.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Checking `if x == nil { x = ... }` from many goroutines | Data race and double init. Use `Once` / `OnceValue` |
| Expecting `Once` to retry after a failure | It never does. Use `OnceValues` to cache the error, or a mutex for retry |
| Copying a struct that contains a `Once` | Use pointers; `go vet` warns |
| A `Once` per call (`var once sync.Once` inside the function) | It must live as long as the thing it guards: package level or in a struct |
| Recursive `Do` on the same `Once` | Deadlock. Restructure |
| Ignoring that `Once.Do` swallows a second panic | Prefer `OnceFunc`/`OnceValue`, which re-panic |

### 10.9 Practice

1. Write a `Logger()` function that creates a `*log.Logger` on first use with `sync.OnceValue`. Call it from 50 goroutines and confirm it is created once.
2. Rewrite `getDB` from 10.1 with `OnceValues` so that it returns `(*DB, error)`.
3. Show, with a program, that `Once.Do` does not run `f` again after a panic, but `OnceFunc` re-panics.
4. Extend `RetryOnce` so that concurrent callers do not all run `fn` at the same time while it is failing.

---

## 11. sync.Map, sync.Pool and sync.Cond

### 11.1 `sync.Map`: a concurrent map for special cases

`sync.Map` is a map that is safe for concurrent use without extra locking. Its zero value is an empty map, ready to use. Keys and values are `any`, so you lose type safety.

| Method | Meaning | Since |
| --- | --- | --- |
| `Load(k) (v any, ok bool)` | read | |
| `Store(k, v)` | write | |
| `LoadOrStore(k, v) (actual any, loaded bool)` | return the existing value, or store `v` | |
| `LoadAndDelete(k) (v any, loaded bool)` | remove and return | 1.15 |
| `Delete(k)` | remove | |
| `Swap(k, v) (previous any, loaded bool)` | store and return the old value | 1.20 |
| `CompareAndSwap(k, old, new) bool` | replace only if the current value equals `old` | 1.20 |
| `CompareAndDelete(k, old) bool` | delete only if the current value equals `old` | 1.20 |
| `Range(func(k, v any) bool)` | iterate; return `false` to stop | |
| `Clear()` | delete everything | 1.23 |

There is no `Len`. `Range` does **not** give a consistent snapshot: keys may be added or removed while it runs, and each key is visited at most once.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	var m sync.Map // zero value is ready

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() { m.Store(fmt.Sprintf("user%d", i), i*10) })
	}
	wg.Wait()

	v, ok := m.Load("user3")
	fmt.Println(v.(int), ok) // values come back as any: type-assert

	actual, loaded := m.LoadOrStore("user3", 999)
	fmt.Println(actual, loaded) // existing value kept

	fmt.Println(m.CompareAndSwap("user1", 10, 11)) // 10 -> 11
	fmt.Println(m.CompareAndSwap("user1", 10, 12)) // no longer 10

	var keys []string
	m.Range(func(k, v any) bool {
		keys = append(keys, fmt.Sprint(k, "=", v))
		return true // keep going
	})
	sort.Strings(keys) // Range order is random
	fmt.Println(keys)
}
```

Output:

```text
30 true
30 true
true
false
[user0=0 user1=11 user2=20 user3=30 user4=40]
```

**When to use it.** The documentation recommends `sync.Map` for two cases: (1) keys written once and read many times (caches that only grow), and (2) many goroutines reading, writing and overwriting **disjoint** sets of keys. In those cases it can reduce lock contention a lot. For everything else, a plain `map` with a `Mutex` or `RWMutex` is clearer, type-safe and often as fast. Since **Go 1.24** `sync.Map` is built on a concurrent hash-trie and performs better on mixed workloads, but the advice stands: measure first.

A typed wrapper hides the `any` conversions:

```go
package main

import (
	"fmt"
	"sync"
)

type TypedMap[K comparable, V any] struct{ m sync.Map }

func (t *TypedMap[K, V]) Load(k K) (V, bool) {
	v, ok := t.m.Load(k)
	if !ok {
		var zero V
		return zero, false
	}
	return v.(V), true
}

func (t *TypedMap[K, V]) Store(k K, v V) { t.m.Store(k, v) }

func (t *TypedMap[K, V]) LoadOrStore(k K, v V) (V, bool) {
	a, loaded := t.m.LoadOrStore(k, v)
	return a.(V), loaded
}

func main() {
	var sessions TypedMap[string, int]
	sessions.Store("abc", 42)
	id, ok := sessions.Load("abc")
	fmt.Println(id+1, ok) // id is an int: no type assertion at the call site
	_, ok = sessions.Load("zzz")
	fmt.Println(ok)
}
```

Output:

```text
43 true
false
```

`CompareAndSwap` and `CompareAndDelete` compare with `==`, so the values must be **comparable**; storing a slice and then calling `CompareAndSwap` on that key panics.

### 11.2 `sync.Pool`: reuse temporary objects

A `sync.Pool` is a cache of **interchangeable temporary objects**, to reduce allocations and garbage-collector work in hot paths:

| Member | Meaning |
| --- | --- |
| `New func() any` | creates an object when the pool is empty (optional; without it `Get` may return `nil`) |
| `Get() any` | take some object from the pool, or call `New` |
| `Put(x any)` | give an object back for reuse |

```go
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) }, // store POINTERS
}

func render(name string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()            // ALWAYS reset: it may hold a previous user's data
	defer bufPool.Put(buf) // give it back when done

	buf.WriteString("Hello, ")
	buf.WriteString(name)
	return buf.String() // String copies, so returning it is safe
}

func main() {
	var wg sync.WaitGroup
	results := make([]string, 3)
	for i, n := range []string{"Ana", "Bo", "Cy"} {
		wg.Go(func() { results[i] = render(n) })
	}
	wg.Wait()
	fmt.Println(results)
}
```

Output:

```text
[Hello, Ana Hello, Bo Hello, Cy]
```

Important rules:

- **Objects can vanish at any time.** The pool may drop objects during garbage collection (it keeps a "victim" copy for one extra GC cycle). Never use a pool for things that must be kept (connections, open files: use a real connection pool).
- **Reset before reuse**, and never keep using an object after `Put`.
- **Store pointers.** Putting a non-pointer value (a slice header, a struct) into `any` allocates, which defeats the purpose. `staticcheck` reports this (SA6002). Use `*bytes.Buffer`, `*[]byte`, `*MyStruct`.
- **Do not pool huge objects unconditionally.** A buffer that grew to 10 MB for one big request would be reused for small ones and pin the memory. Drop objects above a size limit instead of putting them back.
- A pool must not be copied after first use.
- `Get` gives no ordering guarantees: you may not get back what you just put.
- Only use it when profiling shows allocation pressure. It adds complexity.

### 11.3 `sync.Cond`: wait for a condition

A **condition variable** lets goroutines wait until some state becomes true, and lets others wake them up after changing that state. It is always used together with a lock (`c.L`):

| Method | Meaning |
| --- | --- |
| `sync.NewCond(l sync.Locker)` | create, with the lock that protects the state |
| `c.Wait()` | atomically unlock `c.L` and sleep; when woken, re-lock `c.L` before returning |
| `c.Signal()` | wake **one** waiting goroutine |
| `c.Broadcast()` | wake **all** waiting goroutines |

The rule: **always call `Wait` in a `for` loop that re-checks the condition.** When `Wait` returns, the condition might be false again: another goroutine may have got there first.

A bounded queue where `Put` waits while the queue is full and `Get` waits while it is empty:

```go
package main

import (
	"fmt"
	"sync"
)

type Queue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	items    []int
	max      int
}

func NewQueue(max int) *Queue {
	q := &Queue{max: max}
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(v int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == q.max { // loop, not if
		q.notFull.Wait()
	}
	q.items = append(q.items, v)
	q.notEmpty.Signal() // one getter can proceed
}

func (q *Queue) Get() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		q.notEmpty.Wait()
	}
	v := q.items[0]
	q.items = q.items[1:]
	q.notFull.Signal() // one putter can proceed
	return v
}

func main() {
	q := NewQueue(2)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; i <= 5; i++ {
			q.Put(i)
		}
	})

	sum := 0
	for range 5 {
		sum += q.Get()
	}
	wg.Wait()
	fmt.Println("sum:", sum)
}
```

Output:

```text
sum: 15
```

In most Go code a buffered channel does this job with far less code (a channel **is** a bounded queue). `sync.Cond` is useful when:

- many goroutines must be woken by one state change (`Broadcast`) **repeatedly** (a closed channel can only broadcast once);
- the condition is more complex than "there is an item" (for example "at least 10 items and not paused").

Its weakness: `Wait` cannot be combined with a timeout or a `context`. If you need cancellation, use channels.

### 11.4 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using `sync.Map` as the default concurrent map | Use `map` + `Mutex` unless you are in one of the two documented cases and have measured |
| Expecting `Range` to be a snapshot | It is not. Copy into a normal map under your own rules if you need one |
| Forgetting `Reset` on a pooled object | Always reset after `Get` (or before `Put`) |
| Pooling non-pointer values | Pool `*T` |
| Relying on objects staying in a `Pool` | They can be dropped at any GC |
| `if !cond { c.Wait() }` | Always `for !cond { c.Wait() }` |
| Calling `c.Wait()` without holding `c.L` | Lock first; `Wait` unlocks and re-locks for you |
| Changing the condition without holding the lock, then `Signal` | Change the state under `c.L`, then `Signal` or `Broadcast` |

### 11.5 Practice

1. Count words from 8 goroutines using `sync.Map` and `LoadOrStore` with `*atomic.Int64` values. Compare with `map` + `Mutex` in a benchmark.
2. Use a `sync.Pool` of `*[]byte` buffers (capacity 4 KB) in a function that formats log lines. Drop buffers larger than 64 KB instead of putting them back.
3. Write a "barrier" with `sync.Cond`: N goroutines call `Await()`, and all of them continue only when the N-th one arrives. Make it reusable for several rounds.
4. Rewrite the `Queue` from 11.3 using a buffered channel. Which is shorter? What can the `Cond` version do that the channel version cannot?

---

## 12. Atomics

### 12.1 What atomic operations are

The `sync/atomic` package offers operations on a single variable that happen **indivisibly**: no other goroutine can see them half done, and concurrent atomic operations on the same variable never race. They are implemented with special CPU instructions and do not block, so they are faster than a mutex for simple things like counters and flags.

Since **Go 1.19** the package has **types** whose methods are the preferred way:

| Type | Methods |
| --- | --- |
| `atomic.Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr` | `Load`, `Store`, `Add`, `Swap`, `CompareAndSwap`, `And`, `Or` (`And`/`Or` since 1.23) |
| `atomic.Bool` | `Load`, `Store`, `Swap`, `CompareAndSwap` |
| `atomic.Pointer[T]` | `Load`, `Store`, `Swap`, `CompareAndSwap` on a `*T` |
| `atomic.Value` | `Load`, `Store`, `Swap`, `CompareAndSwap` on any value (older; prefer `Pointer[T]`) |

The zero value of each is ready (0, `false`, `nil`). Like the `sync` types, they must not be copied after first use.

### 12.2 A counter

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var hits atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { hits.Add(1) })
	}
	wg.Wait()
	fmt.Println("hits:", hits.Load())

	fmt.Println("Add returns the new value:", hits.Add(10))
	fmt.Println("Swap returns the old value:", hits.Swap(0), "now", hits.Load())
	hits.Add(-5) // signed types can go down
	fmt.Println("after Add(-5):", hits.Load())
}
```

Output:

```text
hits: 1000
Add returns the new value: 1010
Swap returns the old value: 1010 now 0
after Add(-5): -5
```

For unsigned types, subtract with `Add(^uint64(n - 1))` (adds the two's complement), which is easy to get wrong; prefer a signed counter if it can go down.

### 12.3 Compare-and-swap (CAS) loops

`CompareAndSwap(old, new)` sets the value to `new` **only if** it is still `old`, and reports whether it did. A CAS **loop** builds any "read, compute, write" update without a lock: read, compute, try to swap, and retry if someone else changed it in between.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// storeMax sets m to v if v is larger.
func storeMax(m *atomic.Int64, v int64) {
	for {
		cur := m.Load()
		if v <= cur {
			return // nothing to do
		}
		if m.CompareAndSwap(cur, v) {
			return // we won
		}
		// someone changed m between Load and CAS: try again
	}
}

func main() {
	var best atomic.Int64
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Go(func() { storeMax(&best, int64(i*7%1000)) })
	}
	wg.Wait()
	fmt.Println("max:", best.Load())
}
```

Output:

```text
max: 999
```

Note that `if v > m.Load() { m.Store(v) }` would be **wrong**: two separate atomic operations are not one atomic operation, and a larger value could be overwritten between them.

### 12.4 Flags with `atomic.Bool`, bits with `And` / `Or`

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

const (
	FlagReady uint32 = 1 << iota
	FlagDirty
	FlagClosed
)

func main() {
	// A "run once" guard without sync.Once: only the first CAS wins.
	var started atomic.Bool
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if started.CompareAndSwap(false, true) {
				winners.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("winners:", winners.Load())

	// Bit flags (And/Or need Go 1.23+). Both return the OLD value.
	var flags atomic.Uint32
	flags.Or(FlagReady | FlagDirty)
	old := flags.And(^FlagDirty) // clear Dirty
	fmt.Printf("old=%03b now=%03b closed=%v\n", old, flags.Load(), flags.Load()&FlagClosed != 0)
}
```

Output:

```text
winners: 1
old=011 now=001 closed=false
```

The CAS guard is not a replacement for `sync.Once`: the losers do not **wait** for the winner to finish its work. Use `Once` when others need the result.

### 12.5 `atomic.Pointer[T]`: swap a whole value at once

For data that is read very often and replaced rarely (configuration, routing tables), build a **new** value and publish it with one atomic store. Readers `Load` the pointer and use the value without any lock. The rule: **never modify a value after publishing it**; always copy, change the copy, store the copy.

```go
package main

import (
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
)

type Config struct {
	Version int
	Limits  map[string]int
}

var current atomic.Pointer[Config]

func readLimit(name string) int {
	return current.Load().Limits[name] // no lock: the Config is never mutated
}

func updateLimit(name string, v int) {
	for {
		old := current.Load()
		next := &Config{Version: old.Version + 1, Limits: maps.Clone(old.Limits)}
		next.Limits[name] = v
		if current.CompareAndSwap(old, next) { // publish only if nobody else did
			return
		}
	}
}

func main() {
	current.Store(&Config{Version: 1, Limits: map[string]int{"rps": 100}})

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { _ = readLimit("rps") }) // readers
	}
	wg.Go(func() { updateLimit("rps", 200) }) // a writer
	wg.Go(func() { updateLimit("burst", 50) })
	wg.Wait()

	c := current.Load()
	fmt.Println("version:", c.Version, "rps:", c.Limits["rps"], "burst:", c.Limits["burst"])
}
```

Output:

```text
version: 3 rps: 200 burst: 50
```

### 12.6 `atomic.Value` and its panics

`atomic.Value` predates generics. It holds an `any` and has two sharp edges:

```go
package main

import (
	"fmt"
	"sync/atomic"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	f()
	fmt.Printf("%s: ok\n", name)
}

func main() {
	var v atomic.Value
	fmt.Println("empty Load:", v.Load()) // nil before the first Store

	try("store string", func() { v.Store("hello") })
	try("store int", func() { v.Store(42) }) // must always be the same concrete type
	try("store nil", func() { v.Store(nil) })
}
```

Output:

```text
empty Load: <nil>
store string: ok
store int: panic: sync/atomic: store of inconsistently typed value into Value
store nil: panic: sync/atomic: store of nil value into Value
```

Prefer `atomic.Pointer[T]`: typed, no type assertions, and no "same type" rule to remember.

### 12.7 The old function API and 64-bit alignment

Before Go 1.19 you wrote `atomic.AddInt64(&n, 1)` on a plain `int64` field. It still works, but:

- Nothing stops other code from reading `n` **without** an atomic, which is a data race.
- On 32-bit platforms (386, ARM, 32-bit MIPS), 64-bit atomic functions **panic** if the variable is not 8-byte aligned. Only the first word of an allocated struct, array or slice is guaranteed to be aligned, so field order mattered.

The typed `atomic.Int64` and `atomic.Uint64` are always correctly aligned, and their value can only be reached through atomic methods. `go fix` (Go 1.27+) has an `atomictypes` modernizer that rewrites old function calls on plain variables into the typed API.

### 12.8 Memory ordering

In Go, atomic operations are **sequentially consistent**: all goroutines observe all atomic operations in one single global order, and an atomic store that is observed by an atomic load **synchronises** like a channel send and receive. So publishing data with an atomic flag is safe **as long as the data is written before the store**:

```go
package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

var (
	data  string      // plain variable
	ready atomic.Bool // publishes data
)

func main() {
	go func() {
		data = "hello"    // 1. write the data
		ready.Store(true) // 2. then publish
	}()
	for !ready.Load() { // 3. observe the publish...
		time.Sleep(time.Millisecond)
	}
	fmt.Println(data) // 4. ...then the data write is visible
}
```

Output:

```text
hello
```

(Polling in a loop like this is for illustration. Real code would wait on a channel.)

### 12.9 Atomics or mutex?

| Use atomics for | Use a mutex for |
| --- | --- |
| a single counter, gauge or flag | updating **several** fields that must stay consistent with each other |
| publishing an immutable snapshot (`Pointer[T]`) | anything with a check-then-act over more than one variable |
| hot paths where profiling shows lock contention | everything else: it is easier to reason about |

Mixing is a trap: if a variable is accessed atomically **anywhere**, it must be accessed atomically **everywhere**. A plain read of a variable another goroutine updates atomically is still a data race.

### 12.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `if x.Load() < v { x.Store(v) }` | Use a CAS loop |
| Some accesses atomic, some plain | All accesses must be atomic (typed atomics enforce this) |
| Several atomics that must change together | Use a mutex, or put them in one struct behind an `atomic.Pointer` |
| Changing a struct after publishing it through `atomic.Pointer` | Treat published values as immutable: copy, modify, store |
| Copying a struct that contains `atomic.Int64` | Use pointers; `go vet` warns |
| `atomic.Value` with different concrete types | Use `atomic.Pointer[T]` |
| Using 64-bit atomic functions on unaligned fields on 32-bit platforms | Use `atomic.Int64` / `atomic.Uint64` |

### 12.11 Practice

1. Count requests per status code (200, 404, 500) with three `atomic.Int64` counters from 1,000 goroutines.
2. Write `storeMin` with a CAS loop and test it with `-race`.
3. Build a hot-reloadable feature-flag set with `atomic.Pointer[map[string]bool]`. Readers must never see a half-updated map.
4. Rewrite a struct that uses `atomic.AddInt64(&s.n, 1)` to use `atomic.Int64`. Try `go fix` on it.
5. Explain why two atomic operations in a row are not atomic together.

---

## 13. Context

### 13.1 Why `context` exists

A server handles a request by starting work: database queries, calls to other services, goroutines. If the client disconnects or the request takes too long, all of that work should **stop**, quickly and everywhere. The `context` package carries three things across API boundaries and goroutines:

1. a **cancellation signal** ("stop, nobody needs the result any more"),
2. a **deadline** ("stop at 12:00:05"),
3. **request-scoped values** (a request ID, an authenticated user).

```go
// no-run
type Context interface {
	Deadline() (deadline time.Time, ok bool) // when it will be cancelled, if set
	Done() <-chan struct{}                   // closed when cancelled
	Err() error                              // nil, Canceled or DeadlineExceeded
	Value(key any) any                       // request-scoped data
}
```

Contexts form a **tree**. You start from a root and derive children. Cancelling a parent cancels all of its descendants; cancelling a child never affects the parent.

| Function | Gives you |
| --- | --- |
| `context.Background()` | the empty root: never cancelled, no deadline, no values. Use in `main`, init and tests |
| `context.TODO()` | the same, but marks "I have not decided which context to use here yet" |
| `context.WithCancel(parent)` | a child and a `cancel` function |
| `context.WithTimeout(parent, d)` | a child cancelled automatically after `d` |
| `context.WithDeadline(parent, t)` | a child cancelled automatically at time `t` |
| `context.WithValue(parent, key, val)` | a child carrying one key-value pair |
| `context.WithCancelCause(parent)` (1.20) | like `WithCancel`, and `cancel(err)` records **why** |
| `context.WithTimeoutCause`, `WithDeadlineCause` (1.21) | a timeout with a custom cause |
| `context.WithoutCancel(parent)` (1.21) | keeps the values, drops cancellation |
| `context.AfterFunc(ctx, f)` (1.21) | run `f` in a new goroutine when `ctx` is cancelled |
| `context.Cause(ctx)` (1.20) | the cause of cancellation |

### 13.2 `WithCancel` and the `Done` channel

`ctx.Done()` returns a channel that is **closed** when the context is cancelled (a broadcast, 6.6). A goroutine watches it in a `select`:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func worker(ctx context.Context, results chan<- int) error {
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err() // tell the caller why we stopped
		case results <- i:
			time.Sleep(5 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // always: releases resources even if we cancel earlier

	results := make(chan int)
	errc := make(chan error, 1)
	go func() { errc <- worker(ctx, results) }()

	for v := range results {
		if v == 3 {
			break // we have enough
		}
	}
	cancel() // tell the worker to stop

	err := <-errc
	fmt.Println("worker stopped:", err)
	fmt.Println("is Canceled:", errors.Is(err, context.Canceled))
	fmt.Println("ctx.Err():", ctx.Err())
}
```

Output:

```text
worker stopped: context canceled
is Canceled: true
ctx.Err(): context canceled
```

Facts about `cancel`:

- It is safe to call **more than once** and from several goroutines; only the first call has an effect.
- It must be called **eventually**, even if the work finishes normally, otherwise the child stays registered with its parent until the parent is cancelled (a leak). `defer cancel()` right after creating the context is the rule. `go vet` (the `lostcancel` check) reports a cancel function that is never called.
- After cancellation, `ctx.Err()` returns `context.Canceled` and stays that way. Before cancellation it returns `nil`.

### 13.3 Timeouts and deadlines

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// slowOperation respects ctx: it gives up as soon as ctx is done.
func slowOperation(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "finished", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	deadline, ok := ctx.Deadline()
	fmt.Println("has deadline:", ok, "in the future:", time.Until(deadline) > 0)

	v, err := slowOperation(ctx, 10*time.Millisecond)
	fmt.Printf("fast: %q %v\n", v, err)

	v, err = slowOperation(ctx, time.Second)
	fmt.Printf("slow: %q %v\n", v, err)
	fmt.Println("is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))
}
```

Output:

```text
has deadline: true in the future: true
fast: "finished" <nil>
slow: "" context deadline exceeded
is DeadlineExceeded: true
```

The timeout covers **everything** done with that context: here both calls share the same 50 ms budget. A child can only make the deadline **earlier**: `WithTimeout(parent, 1*time.Hour)` under a parent that expires in 1 second still expires in 1 second.

`context.DeadlineExceeded` has a `Timeout() bool` method that returns `true`, so code that checks for `interface{ Timeout() bool }` (like `net.Error`) treats it as a timeout.

### 13.4 Cancellation flows down the tree

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	root, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()

	childA, cancelA := context.WithCancel(root)
	defer cancelA()
	childB, cancelB := context.WithCancel(root)
	defer cancelB()
	grandchild, cancelG := context.WithCancel(childA)
	defer cancelG()

	cancelA() // cancel one branch
	fmt.Println("after cancelA:  root", root.Err(), "| A", childA.Err(), "| B", childB.Err(), "| A's child", grandchild.Err())

	cancelRoot() // cancel the root
	fmt.Println("after cancelRoot: B", childB.Err())
}
```

Output:

```text
after cancelA:  root <nil> | A context canceled | B <nil> | A's child context canceled
after cancelRoot: B context canceled
```

### 13.5 Saying *why*: `WithCancelCause` and `Cause` (Go 1.20+)

`ctx.Err()` only says "canceled" or "deadline exceeded". With the `Cause` variants you can attach the real reason, and anyone holding the context can read it with `context.Cause(ctx)`:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrShutdown = errors.New("server shutting down")
var ErrTooSlow = errors.New("upstream too slow")

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrShutdown)
	fmt.Println(ctx.Err(), "|", context.Cause(ctx))

	ctx2, cancel2 := context.WithTimeoutCause(context.Background(), time.Millisecond, ErrTooSlow)
	defer cancel2()
	<-ctx2.Done()
	fmt.Println(ctx2.Err(), "|", context.Cause(ctx2))

	ctx3, cancel3 := context.WithCancel(context.Background())
	cancel3()
	fmt.Println(ctx3.Err(), "|", context.Cause(ctx3)) // no cause given: same as Err

	ctx4, cancel4 := context.WithCancelCause(context.Background())
	cancel4(nil) // nil cause means context.Canceled
	fmt.Println(context.Cause(ctx4), "| not cancelled yet:", context.Cause(context.Background()))
}
```

Output:

```text
context canceled | server shutting down
context deadline exceeded | upstream too slow
context canceled | context canceled
context canceled | not cancelled yet: <nil>
```

`ctx.Err()` keeps returning the standard values so existing checks like `errors.Is(err, context.Canceled)` still work; the cause is extra information. Children inherit the parent's cause.

### 13.6 Checking the context inside long work

Code that loops or takes a while should check the context regularly. Two ways:

```go
package main

import (
	"context"
	"fmt"
	"time"
)

// Check ctx.Err() between units of work (cheap, no select needed).
func sumSlowly(ctx context.Context, n int) (int, error) {
	sum := 0
	for i := range n {
		if err := ctx.Err(); err != nil {
			return sum, err // partial result plus the reason
		}
		sum += i
		time.Sleep(time.Millisecond)
	}
	return sum, nil
}

// sleepCtx is a time.Sleep that can be interrupted.
func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	sum, err := sumSlowly(ctx, 1000)
	fmt.Println("stopped early:", err, "| partial sum > 0:", sum > 0)

	err = sleepCtx(context.Background(), 5*time.Millisecond)
	fmt.Println("sleep finished:", err)
	err = sleepCtx(ctx, time.Hour) // ctx is already done: returns at once
	fmt.Println("sleep interrupted:", err)
}
```

Output:

```text
stopped early: context deadline exceeded | partial sum > 0: true
sleep finished: <nil>
sleep interrupted: context deadline exceeded
```

Most blocking functions in the standard library that take a context (`http.NewRequestWithContext`, `db.QueryContext`, `net.Dialer.DialContext`, `exec.CommandContext`) stop on their own when it is cancelled. Pass the context down; do not create a fresh `Background()` deep in the call stack.

### 13.7 `WithValue`: request-scoped data only

`context.WithValue(parent, key, value)` returns a child that carries one value. `ctx.Value(key)` looks up the chain from the child to the root.

```go
package main

import (
	"context"
	"fmt"
)

// An unexported key type prevents collisions with other packages.
type ctxKey int

const requestIDKey ctxKey = 0

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string) // comma-ok: missing or wrong type
	return id, ok
}

func handle(ctx context.Context) {
	if id, ok := RequestID(ctx); ok {
		fmt.Println("handling request", id)
	} else {
		fmt.Println("no request id")
	}
}

func main() {
	handle(context.Background())
	handle(WithRequestID(context.Background(), "req-42"))

	// A plain string key from another package cannot see our value:
	ctx := WithRequestID(context.Background(), "req-7")
	fmt.Println(ctx.Value("request-id"), ctx.Value(requestIDKey))
}
```

Output:

```text
no request id
handling request req-42
<nil> req-7
```

Rules for values:

| Do | Do not |
| --- | --- |
| Use an **unexported** key type (`type ctxKey int` or `type ctxKey struct{}`) | use `string` or built-in types as keys (`go vet` and staticcheck warn) |
| Provide typed accessor functions (`WithRequestID`, `RequestID`) | make callers type-assert themselves |
| Carry **request-scoped** data that crosses API boundaries: request IDs, trace spans, auth identity | pass optional function parameters, loggers you could inject, database handles, configuration |
| Treat values as immutable | store a map in a context and mutate it |

Lookups walk the chain linearly, so deep chains with many values are slow; that is fine for the few values a request carries.

### 13.8 `AfterFunc` and `WithoutCancel` (Go 1.21+)

`context.AfterFunc(ctx, f)` runs `f` in its own goroutine once `ctx` is cancelled. It returns `stop`, which unregisters `f` if it has not started yet (and reports whether it stopped it). It is handy for waking up code that cannot `select` on `Done`, such as a `sync.Cond` wait or a blocking read with a deadline.

`context.WithoutCancel(ctx)` returns a context with the same **values** but which is **never cancelled** and has no deadline. Use it for work that must finish even after the request ends, such as writing an audit log, but give it its own timeout.

```go
package main

import (
	"context"
	"fmt"
	"time"
)

type key struct{}

func main() {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), key{}, "user-9"))

	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		fmt.Println("AfterFunc: context cancelled, cleaning up")
		close(done)
	})
	_ = stop // call stop() to unregister f before it runs

	detached := context.WithoutCancel(ctx)

	cancel()
	<-done

	fmt.Println("original:", ctx.Err())
	fmt.Println("detached:", detached.Err(), "value still there:", detached.Value(key{}))

	// Give detached work its own bound.
	bg, cancelBg := context.WithTimeout(detached, 10*time.Millisecond)
	defer cancelBg()
	<-bg.Done()
	fmt.Println("detached with timeout:", bg.Err())
}
```

Output:

```text
AfterFunc: context cancelled, cleaning up
original: context canceled
detached: <nil> value still there: user-9
detached with timeout: context deadline exceeded
```

### 13.9 A realistic example: fan out with a shared timeout

Three "services" are queried in parallel; the whole thing must finish in 50 ms. The slow one is cancelled, and the function returns what it has:

```go
package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

func query(ctx context.Context, name string, latency time.Duration) (string, error) {
	select {
	case <-time.After(latency):
		return name + ": ok", nil
	case <-ctx.Done():
		return "", fmt.Errorf("%s: %w", name, ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	services := map[string]time.Duration{"users": 10 * time.Millisecond, "orders": 20 * time.Millisecond, "ads": time.Second}

	var mu sync.Mutex
	var lines []string
	var wg sync.WaitGroup
	for name, lat := range services {
		wg.Go(func() {
			res, err := query(ctx, name, lat)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				lines = append(lines, "error: "+err.Error())
				return
			}
			lines = append(lines, res)
		})
	}
	wg.Wait()
	slices.Sort(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
}
```

Output:

```text
error: ads: context deadline exceeded
orders: ok
users: ok
```

Section 14 shows the same thing with `errgroup`, which also cancels the others on the first error.

### 13.10 Context in HTTP servers and tests

- In an HTTP handler, `r.Context()` is cancelled when the client disconnects or the server shuts down. Pass it to everything the handler calls.
- In tests, `t.Context()` (**Go 1.24+**) returns a context that is cancelled just before the test's cleanup functions run.
- `signal.NotifyContext(ctx, os.Interrupt)` returns a context cancelled on Ctrl+C: a clean way to shut down a program.

```go
// no-run
func handler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, "SELECT ...") // stops if the client leaves
	// ...
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil { // run returns when ctx is cancelled
		log.Fatal(err)
	}
}
```

### 13.11 The rules of context

| Rule | Why |
| --- | --- |
| Pass `ctx` as the **first parameter**, named `ctx`: `func Do(ctx context.Context, ...)` | convention everyone follows; tools rely on it |
| Do **not** store a context in a struct (pass it per call) | a struct lives longer than one request; exception: a type that represents one operation |
| Never pass `nil`. Use `context.TODO()` if unsure | many functions call `ctx.Done()` and would panic |
| `defer cancel()` right after `WithCancel`/`WithTimeout`/`WithDeadline` | releases the timer and the parent's reference |
| Contexts are immutable and safe for concurrent use | share one `ctx` among any number of goroutines |
| Check `ctx.Err()` or `ctx.Done()` in long loops and blocking waits | cancellation is cooperative: nobody forces your goroutine to stop |
| Return `ctx.Err()` (or wrap it) when you stop because of cancellation | callers can test with `errors.Is(err, context.Canceled)` |

### 13.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Forgetting to call `cancel` | `defer cancel()`; `go vet` reports it |
| `context.Background()` deep inside a library | Accept `ctx` from the caller |
| Starting goroutines that ignore `ctx` | Every goroutine that may outlive the request must watch `ctx.Done()` |
| Using `WithValue` for optional parameters | Use real parameters or options |
| String keys for `WithValue` | Unexported key types |
| Expecting cancellation to stop CPU-bound code by itself | Check `ctx.Err()` periodically in the loop |
| Using the request's context for work that must finish after the response | `context.WithoutCancel` plus its own timeout |
| Comparing `err == context.Canceled` on wrapped errors | `errors.Is(err, context.Canceled)` |

### 13.13 Practice

1. Write `func fetchAll(ctx context.Context, urls []string) []string` that "fetches" each URL with a random delay and returns only those that finished before `ctx` expired.
2. Write a `Ticker(ctx, d) <-chan time.Time` that stops and closes its channel when `ctx` is cancelled.
3. Add a request ID to a context in an HTTP middleware and log it in the handler (use `httptest` to try it).
4. Use `WithCancelCause` so a worker that finds bad data cancels the others with a descriptive error, and print `context.Cause` in `main`.
5. Make `sumSlowly` from 13.6 check the context only every 1,000 iterations. Why might that be a good idea?

---

## 14. errgroup

### 14.1 What `errgroup` adds

`golang.org/x/sync/errgroup` is a small, widely used package from the Go team (in the `x/sync` module, not the standard library). An `errgroup.Group` is a `WaitGroup` that also:

- collects the **first error** returned by any goroutine,
- optionally **cancels a context** as soon as one goroutine fails, so the others can stop early,
- optionally **limits** how many goroutines run at once.

```bash
go get golang.org/x/sync/errgroup
```

| API | Meaning |
| --- | --- |
| `var g errgroup.Group` | a zero Group: no context, no limit |
| `g, ctx := errgroup.WithContext(parent)` | a Group plus a derived `ctx` that is cancelled when the first function returns an error, or when `Wait` returns |
| `g.Go(func() error)` | run the function in a new goroutine (blocks first if the limit is reached) |
| `g.TryGo(func() error) bool` | start it only if under the limit; report whether it started |
| `g.SetLimit(n)` | at most `n` active goroutines; negative means no limit |
| `g.Wait() error` | wait for all, return the first non-nil error (or nil) |

### 14.2 First error wins

```go
package main

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	var g errgroup.Group

	g.Go(func() error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	g.Go(func() error {
		time.Sleep(20 * time.Millisecond)
		return errors.New("disk full")
	})
	g.Go(func() error {
		time.Sleep(30 * time.Millisecond)
		return errors.New("network down") // later: not reported
	})

	err := g.Wait() // waits for ALL three, then returns the first error
	fmt.Println("error:", err)
}
```

Output:

```text
error: disk full
```

Without a context, the other goroutines are **not** stopped; `Wait` still waits for all of them. Only the **first** error is kept; the others are dropped. If you need all errors, see 14.7.

### 14.3 `WithContext`: cancel the rest on the first failure

```go
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

func download(ctx context.Context, name string, d time.Duration, fail bool) error {
	select {
	case <-time.After(d):
		if fail {
			return fmt.Errorf("%s: checksum mismatch", name)
		}
		fmt.Println(name, "done")
		return nil
	case <-ctx.Done():
		fmt.Println(name, "cancelled")
		return ctx.Err()
	}
}

func main() {
	g, ctx := errgroup.WithContext(context.Background())

	g.Go(func() error { return download(ctx, "a.zip", 10*time.Millisecond, false) })
	g.Go(func() error { return download(ctx, "b.zip", 20*time.Millisecond, true) })
	g.Go(func() error { return download(ctx, "c.zip", time.Second, false) })

	err := g.Wait()
	fmt.Println("Wait:", err)
	fmt.Println("cause:", context.Cause(ctx))
	fmt.Println("ctx after Wait:", ctx.Err(), "(it is always cancelled once Wait returns)")
}
```

Output:

```text
a.zip done
c.zip cancelled
Wait: b.zip: checksum mismatch
cause: b.zip: checksum mismatch
ctx after Wait: context canceled (it is always cancelled once Wait returns)
```

Things to notice:

- `c.zip` stopped right after `b.zip` failed, not after a full second.
- `c.zip` returned `context.Canceled`, but `Wait` reports the **first** error, the real one.
- In current versions of `x/sync`, the group's context is cancelled **with the error as its cause**, so `context.Cause(ctx)` tells you what went wrong.
- The derived `ctx` is cancelled when `Wait` returns, **even on success**. Never use it for work after `Wait`: use the parent context.

### 14.4 Limiting concurrency: `SetLimit` and `TryGo`

`SetLimit(n)` makes `Go` **block** when `n` goroutines are active, so a loop over a million items never has more than `n` goroutines alive:

```go
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	var g errgroup.Group
	g.SetLimit(3) // call before the first Go

	var active, peak atomic.Int32
	for range 12 {
		g.Go(func() error { // blocks here while 3 are running
			n := active.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			active.Add(-1)
			return nil
		})
	}
	fmt.Println("Wait:", g.Wait(), "peak:", peak.Load())

	// TryGo never blocks: it reports whether it could start the function.
	var h errgroup.Group
	h.SetLimit(1)
	release := make(chan struct{})
	fmt.Println("first TryGo:", h.TryGo(func() error { <-release; return nil }))
	fmt.Println("second TryGo:", h.TryGo(func() error { return nil })) // limit reached
	close(release)
	h.Wait()
}
```

Output:

```text
Wait: <nil> peak: 3
first TryGo: true
second TryGo: false
```

Edge cases: `SetLimit(0)` makes every `Go` block forever (and `TryGo` always return `false`); changing the limit while goroutines are active **panics**.

### 14.5 Collecting results

`Go` takes `func() error`, so results go through closures. Write each result into its own slot, as with `WaitGroup`:

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/sync/errgroup"
)

func fetchTitle(ctx context.Context, url string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if strings.Contains(url, "broken") {
		return "", fmt.Errorf("fetch %s: 404", url)
	}
	return "Title of " + url, nil
}

func fetchAll(ctx context.Context, urls []string) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	titles := make([]string, len(urls)) // one slot per URL
	for i, u := range urls {
		g.Go(func() error {
			t, err := fetchTitle(ctx, u)
			if err != nil {
				return err
			}
			titles[i] = t
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return titles, nil // safe to read after Wait
}

func main() {
	titles, err := fetchAll(context.Background(), []string{"a.com", "b.com", "c.com"})
	fmt.Println(titles, err)

	titles, err = fetchAll(context.Background(), []string{"a.com", "broken.com"})
	fmt.Println(titles, err)
}
```

Output:

```text
[Title of a.com Title of b.com Title of c.com] <nil>
[] fetch broken.com: 404
```

### 14.6 A pipeline with errgroup

Stages connected by channels, every stage in the same group. If any stage fails, the context is cancelled and every other stage stops, so nothing leaks:

```go
package main

import (
	"context"
	"fmt"
	"strconv"

	"golang.org/x/sync/errgroup"
)

func run(ctx context.Context, inputs []string) (int, error) {
	g, ctx := errgroup.WithContext(ctx)
	nums := make(chan int)

	// Stage 1: parse.
	g.Go(func() error {
		defer close(nums)
		for _, s := range inputs {
			n, err := strconv.Atoi(s)
			if err != nil {
				return fmt.Errorf("parse %q: %w", s, err)
			}
			select {
			case nums <- n:
			case <-ctx.Done(): // the consumer failed or was cancelled
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 2: sum.
	total := 0
	g.Go(func() error {
		for n := range nums {
			total += n
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return 0, err
	}
	return total, nil
}

func main() {
	fmt.Println(run(context.Background(), []string{"1", "2", "3"}))
	fmt.Println(run(context.Background(), []string{"1", "two", "3"}))
}
```

Output:

```text
6 <nil>
0 parse "two": strconv.Atoi: parsing "two": invalid syntax
```

Every send in a stage `select`s on `ctx.Done()`. Without that, a stage whose consumer has died would block on its send forever and `Wait` would never return.

### 14.7 errgroup vs WaitGroup vs collecting all errors

| Need | Tool |
| --- | --- |
| Just wait, no errors | `sync.WaitGroup` (`wg.Go`) |
| Wait, first error, maybe cancel the rest | `errgroup` (`WithContext`) |
| Wait and limit concurrency | `errgroup` with `SetLimit` |
| Wait and get **every** error | `WaitGroup` + a mutex-protected slice + `errors.Join` (below) |

```go
package main

import (
	"errors"
	"fmt"
	"sync"
)

func validate(id int) error {
	if id%2 == 1 {
		return fmt.Errorf("item %d: invalid", id)
	}
	return nil
}

func main() {
	errs := make([]error, 5) // one slot per task: no mutex needed
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() { errs[i] = validate(i) })
	}
	wg.Wait()

	err := errors.Join(errs...) // nils are skipped; nil if all are nil
	fmt.Println(err)
}
```

Output:

```text
item 1: invalid
item 3: invalid
```

### 14.8 Panics and reuse

- `errgroup` does **not** recover panics. A panic in a function passed to `Go` crashes the program, like any goroutine (2.9). Recover inside the function if a task may panic and you want an error instead.
- A `Group` is meant for **one** task. Do not reuse it after `Wait`: the context (if any) is already cancelled and the first error is stuck.
- The first call to `Go` must happen before `Wait`. Calling `Go` from inside a running task is fine (the group is still active), as long as it is not after `Wait` returned.
- `Wait` must be called. Forgetting it leaks the context created by `WithContext`.

### 14.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using the outer `ctx` inside `g.Go` functions instead of the group's `ctx` | Shadow it: `g, ctx := errgroup.WithContext(ctx)` and use that `ctx` inside |
| Using the group's `ctx` after `Wait` | It is cancelled. Use the parent context |
| Functions that ignore `ctx` | Cancellation only helps if tasks watch `ctx.Done()` or pass `ctx` on |
| Pipeline stages that send without `select` on `ctx.Done()` | A dead consumer leaves them blocked forever |
| `SetLimit` after `Go` with active goroutines | Call it first; changing it later panics |
| Expecting all errors from `Wait` | Only the first is returned |
| Appending to a shared slice from tasks | Index-based slots or a mutex |

### 14.10 Practice

1. Rewrite the fan-out example in 13.9 with `errgroup.WithContext`, so that the first failing service cancels the others.
2. Process 1,000 IDs with at most 8 in flight using `SetLimit`; make ID 500 fail and confirm that fewer than 1,000 tasks ran.
3. Build a three-stage pipeline (read lines → parse numbers → sum) with `errgroup` where any stage can fail without leaking goroutines.
4. Write a variant of `errgroup` that collects **all** errors and returns them with `errors.Join`.
5. What does `context.Cause(ctx)` return after a successful `Wait`? Check it.

---

## 15. Deadlocks and races

### 15.1 Four kinds of concurrency bugs

| Bug | What happens | Detected by |
| --- | --- | --- |
| **Data race** | two goroutines access the same memory at the same time, at least one writes, without synchronisation | the race detector (`-race`), at run time, when it happens |
| **Race condition** (logic race) | the result depends on timing, even though every access is synchronised (check-then-act) | tests, review, thinking. Tools cannot see intent |
| **Deadlock** | goroutines wait for each other forever | the runtime, **only** if every goroutine is blocked; otherwise nothing |
| **Livelock / starvation** | goroutines are busy but make no progress, or one never gets a turn | profiling, metrics |

### 15.2 Data race vs race condition

A data race is a memory-level bug: the program's behaviour is **undefined**. A race condition is a logic bug: each step is safe, but the combination is wrong.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Tickets struct {
	mu   sync.Mutex
	left int
}

func (t *Tickets) Left() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.left
}

func (t *Tickets) take() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.left--
}

// BuyRacy has no DATA race (every access is locked) but has a RACE CONDITION:
// between Left() and take() another goroutine can buy the last ticket.
func (t *Tickets) BuyRacy() bool {
	if t.Left() > 0 {
		time.Sleep(time.Millisecond) // widen the window, as real work would
		t.take()
		return true
	}
	return false
}

// Buy checks and acts under one lock: correct.
func (t *Tickets) Buy() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.left > 0 {
		t.left--
		return true
	}
	return false
}

func main() {
	for _, name := range []string{"BuyRacy", "Buy"} {
		t := &Tickets{left: 10}
		var sold atomic.Int32
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				ok := false
				if name == "BuyRacy" {
					ok = t.BuyRacy()
				} else {
					ok = t.Buy()
				}
				if ok {
					sold.Add(1)
				}
			})
		}
		wg.Wait()
		fmt.Printf("%-8s sold %d of 10, left %d\n", name, sold.Load(), t.Left())
	}
}
```

Output (the first line varies, but it is almost always wrong):

```text
BuyRacy  sold 100 of 10, left -90
Buy      sold 10 of 10, left 0
```

`go run -race` reports **nothing** for `BuyRacy`: there is no data race, only bad logic. The race detector cannot save you from this; design your locked operations to cover the whole check-and-act.

### 15.3 The Go memory model in one table

Without synchronisation, one goroutine is not guaranteed to **ever** see another goroutine's writes, or to see them in order. The **memory model** (go.dev/ref/mem) lists what creates a *happens-before* edge, which is what makes a write visible:

| If ... | then everything before it is visible to ... |
| --- | --- |
| a `go` statement | the new goroutine (the goroutine sees what its creator did before `go`) |
| a channel send | the matching receive |
| `close(ch)` | any receive that returns because `ch` is closed |
| a receive on an unbuffered channel | the matching send's completion |
| the k-th receive on a channel with capacity C | the (k+C)-th send's completion |
| `mu.Unlock()` | the next `mu.Lock()` (same for `RUnlock` → `Lock`, `Unlock` → `RLock`) |
| `f` returning in `once.Do(f)` | every `once.Do` call returning |
| `wg.Done()` (or `f` returning in `wg.Go(f)`) | `wg.Wait()` returning |
| an atomic write observed by an atomic read | that read |
| `cond.Signal`/`Broadcast` | the `Wait` it wakes |
| package `init` functions | `main` |

**Not** in the table: the end of a goroutine. A goroutine's exit is **not** synchronised with anything, so this is broken:

```go
// no-run
var a string
go func() { a = "hello" }()
time.Sleep(time.Second) // NOT synchronisation
fmt.Println(a)          // data race: may print "" in theory, and -race reports it
```

### 15.4 Races can corrupt values, not just lose updates

Values larger than a machine word (strings, slices, interfaces, structs) are written in several steps. A racing reader can see a **torn** value: a new pointer with an old length, an interface whose type does not match its data. Here a string is read while it is being written:

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	s := "short"
	var wg sync.WaitGroup
	torn := 0

	wg.Go(func() {
		for i := range 1_000_000 {
			if i%2 == 0 {
				s = "short"
			} else {
				s = "a much longer string value"
			}
		}
	})
	wg.Go(func() {
		for range 1_000_000 {
			v := s // racy read: pointer and length may come from different writes
			if v != "short" && v != "a much longer string value" {
				torn++
			}
		}
	})
	wg.Wait()
	fmt.Println("torn reads seen:", torn > 0)
}
```

Output (varies; on many runs it is `true`):

```text
torn reads seen: true
```

A torn interface or slice can make the program read random memory or crash. That is why Go says: **there is no such thing as a benign data race.**

### 15.5 The race detector in practice

```bash
go run -race .
go test -race ./...
go build -race -o app-race .   # a binary for staging or load tests
```

| Fact | Detail |
| --- | --- |
| What it finds | data races that **actually happen** during that run. Code paths not executed are not checked |
| False positives | none in practice: every report is a real race |
| Cost | typically 5 to 10 times the memory and 2 to 20 times slower. Do not ship it to production at full traffic |
| Exit code | 66 when a race was found (set with `GORACE="exitcode=N"`) |
| Options | `GORACE="halt_on_error=1"` stops at the first race; `log_path=/tmp/race` writes reports to files; `history_size=N` (0 to 7) remembers more history for hard cases |
| Platforms | 64-bit Linux, macOS, Windows, FreeBSD and some others (amd64, arm64, and more) |

How to get the most from it:

- Run `go test -race ./...` in CI, always.
- Write tests that actually exercise concurrent paths: many goroutines, `t.Parallel()`, loops.
- Read the report top to bottom: the two conflicting accesses (with stacks), then where each goroutine was created.

### 15.6 Deadlocks the runtime catches, and those it does not

The runtime prints `fatal error: all goroutines are asleep - deadlock!` only when **every** goroutine is blocked on something that can never happen. A goroutine that is sleeping, waiting on a timer or on the network does not count as stuck, so a real deadlock among a few goroutines usually goes **unreported**:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	var a, b sync.Mutex

	go func() {
		a.Lock()
		time.Sleep(10 * time.Millisecond)
		b.Lock() // waits for the other goroutine
	}()
	go func() {
		b.Lock()
		time.Sleep(10 * time.Millisecond)
		a.Lock() // waits for the first: deadlock between these two
	}()

	// main is still alive, so the runtime does not report anything.
	time.Sleep(100 * time.Millisecond)
	fmt.Println("goroutines stuck forever, but no error:", runtime.NumGoroutine()-1)
}
```

Output:

```text
goroutines stuck forever, but no error: 2
```

In a server, this looks like requests that hang forever, and memory that slowly grows.

### 15.7 The classic deadlock patterns

| Pattern | Example | Fix |
| --- | --- | --- |
| Send with no receiver | `ch <- v` on an unbuffered channel in the only goroutine | receive in another goroutine, or buffer (5.4) |
| Receive with no sender | `<-ch` where nobody will ever send or close | the sender must `close` when done |
| `range` over a channel nobody closes | `for v := range ch` never ends | close after the last send (`defer close(ch)`) |
| Waiting before reading | `wg.Wait()` then `range results` with unbuffered `results` | close from a separate goroutine (6.5) |
| Lock ordering | goroutine 1 locks A then B, goroutine 2 locks B then A | one global lock order (9.10) |
| Re-locking | a locked method calls another locked method | `xxxLocked` helpers (9.5) |
| Nested `RLock` with a waiting writer | `RLock` twice in one goroutine | never nest read locks (9.9) |
| Recursive `Once` | `once.Do` inside its own `f` | restructure (10.6) |
| Holding a lock while sending on a channel | the receiver needs the same lock to proceed | release the lock before sending |
| Nil channel | forgotten `make` | initialise in a constructor (8.2) |

### 15.8 Finding a hang: dump all goroutines

When a program hangs, ask it what every goroutine is doing:

- Press **Ctrl+\\** (sends `SIGQUIT`) on Linux and macOS: the program exits and prints every goroutine's stack, with what it waits on (`[chan send]`, `[sync.Mutex.Lock]`, `[select]`) and for how long (`3 minutes`).
- `GOTRACEBACK=all` (or `system`, `crash`) controls how much is printed on a crash.
- In a server, import `net/http/pprof` and open `/debug/pprof/goroutine?debug=2` for the same dump without stopping the program; `debug=1` groups identical stacks with a count, which makes 10,000 stuck goroutines easy to spot.
- From code: `pprof.Lookup("goroutine").WriteTo(os.Stderr, 2)`.
- Since Go 1.27, tracebacks also show goroutine **labels** (set with `pprof.Do`) in the header line, which helps tell request handlers apart.

```go
package main

import (
	"os"
	"runtime/pprof"
	"sync"
)

func main() {
	var mu sync.Mutex
	mu.Lock()
	ready := make(chan struct{})
	go func() {
		close(ready)
		mu.Lock() // stuck: main never unlocks
	}()
	<-ready
	pprof.Lookup("goroutine").WriteTo(os.Stdout, 1) // grouped summary
}
```

Output (addresses and paths differ; trimmed):

```text
goroutine profile: total 2
1 @ 0x440e11 0x47cb9d 0x4cc7d1 0x4cc4a5 0x4c9409 0x4de806 0x44aa27 0x483561
#	0x4cc7d0	runtime/pprof.writeRuntimeProfile+0xb0	.../src/runtime/pprof/pprof.go:848
#	0x4cc4a4	runtime/pprof.writeGoroutine+0x44	.../src/runtime/pprof/pprof.go:781
#	0x4c9408	runtime/pprof.(*Profile).WriteTo+0x148	.../src/runtime/pprof/pprof.go:405
#	0x4de805	main.main+0xe5				/path/main.go:18
#	0x44aa26	runtime.main+0x426			.../src/runtime/proc.go:302

1 @ 0x47d82a 0x45bfb2 0x45bf89 0x47e7c5 0x486b9a 0x4de865 0x4de847 0x4de846 0x483561
#	0x47e7c4	internal/sync.runtime_SemacquireMutex+0x24	.../src/runtime/sema.go:95
#	0x486b99	internal/sync.(*Mutex).lockSlow+0x159		.../src/internal/sync/mutex.go:149
#	0x4de864	internal/sync.(*Mutex).Lock+0x44		.../src/internal/sync/mutex.go:70
#	0x4de846	sync.(*Mutex).Lock+0x26				.../src/sync/mutex.go:46
#	0x4de845	main.main.func1+0x25				/path/main.go:15
```

The first group is `main` itself, writing the profile. The second is the stuck goroutine: it is inside `sync.(*Mutex).Lock`, called from `main.go:15`. The `1 @` prefix is the number of goroutines with that exact stack; in a real leak you would see something like `9412 @`.

### 15.9 Livelock and starvation

- **Livelock**: goroutines keep reacting to each other and never progress, like two people in a corridor who keep stepping aside the same way. Typical cause: retry loops that all back off for the same fixed time. Fix: randomised (jittered) backoff.
- **Starvation**: one goroutine rarely gets a resource because others keep grabbing it: a greedy goroutine that re-locks a mutex in a tight loop, or a `select` that always has a ready case for one channel. Go's mutex starvation mode (9.11) and random `select` choice (7.2) help, but long critical sections still starve everyone else.

### 15.10 Testing concurrent code deterministically with `testing/synctest` (Go 1.25+)

Timing-based tests are slow and flaky. `testing/synctest` runs a test function inside a **bubble** with a **fake clock**: time only advances when every goroutine in the bubble is blocked, and then jumps straight to the next timer. A test of a 5-second timeout finishes in microseconds and never flakes.

| API | Meaning |
| --- | --- |
| `synctest.Test(t, func(t *testing.T) {...})` | run the function in a bubble with a fake clock starting at 2000-01-01 00:00 UTC |
| `synctest.Wait()` | block until every other goroutine in the bubble is durably blocked |
| `synctest.Sleep(d)` **(1.27)** | `time.Sleep(d)` followed by `synctest.Wait()` |

When the test function returns, the bubble also checks for goroutines that are still blocked, and fails with `deadlock: main bubble goroutine has exited but blocked goroutines remain`. That makes it a built-in leak check (section 16).

```go
package cache

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Cache entries expire after ttl.
type Cache struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[string]entry
}

type entry struct {
	val     string
	expires time.Time
}

func New(ttl time.Duration) *Cache { return &Cache{ttl: ttl, m: map[string]entry{}} }

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[k] = entry{v, time.Now().Add(c.ttl)}
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok || time.Now().After(e.expires) {
		return "", false
	}
	return e.val, true
}

func TestExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(time.Hour)
		c.Set("k", "v")

		time.Sleep(59 * time.Minute) // instant: fake clock
		if _, ok := c.Get("k"); !ok {
			t.Fatal("expired too early")
		}

		time.Sleep(2 * time.Minute)
		if _, ok := c.Get("k"); ok {
			t.Fatal("should have expired")
		}
	})
}

func TestTimeoutFires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctxDone := make(chan struct{})
		go func() {
			time.Sleep(5 * time.Second)
			close(ctxDone)
		}()

		synctest.Sleep(4 * time.Second) // Go 1.27: sleep, then wait for the bubble to settle
		select {
		case <-ctxDone:
			t.Fatal("fired too early")
		default:
		}

		synctest.Sleep(time.Second)
		select {
		case <-ctxDone:
		default:
			t.Fatal("did not fire")
		}
	})
}
```

Output of `go test -v` (the times are real elapsed time):

```text
=== RUN   TestExpiry
--- PASS: TestExpiry (0.00s)
=== RUN   TestTimeoutFires
--- PASS: TestTimeoutFires (0.00s)
PASS
```

An hour and five seconds of fake time pass in about zero real time. Inside a bubble, goroutines blocked on channels **created in the bubble**, timers, `sync.WaitGroup` and `sync.Cond` count as "durably blocked"; mutexes and I/O (such as real network calls) do not. For networking, use in-memory fakes: Go 1.27 adds `httptest.NewTestServer`, an HTTP test server on a fake network that works inside a bubble. The `07.advanced-testing` topic covers `synctest` in depth.

### 15.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| "It passed `-race` once, so there are no races" | The detector only sees what ran. Exercise concurrent paths in tests, run `-race` in CI |
| "This race is harmless" (a flag, a counter for stats) | No benign races: use atomics |
| `time.Sleep` as synchronisation in code or tests | Channels, `WaitGroup`, `synctest` |
| Fixing a race condition by adding more locks around each step | Make the whole check-and-act one critical section |
| Assuming the runtime detects every deadlock | It only detects "everyone is asleep". Use timeouts, contexts and goroutine dumps |
| Ignoring a hang in production | Grab `/debug/pprof/goroutine?debug=2` before restarting |

### 15.12 Practice

1. Write a program with a data race on a `map[string]int` read by one goroutine and written by another. Run it with and without `-race`. Then fix it two ways (mutex, owner goroutine).
2. Turn the lock-ordering deadlock in 15.6 into one the runtime **does** detect (hint: what must `main` do?).
3. Write a race condition with no data race, other than the ticket example. Explain why `-race` stays silent.
4. Write a `synctest` test for a function that retries an operation 3 times with 1-second backoff, asserting that it gives up after exactly 3 seconds of fake time.
5. Start a program with a stuck goroutine, press Ctrl+\\ and find the stuck line in the dump.

---

## 16. Goroutine leaks

### 16.1 What a goroutine leak is

A **goroutine leak** is a goroutine that never finishes, because it is blocked forever or loops forever, while the program keeps running. It is the concurrency version of a memory leak:

- each leaked goroutine holds its stack (at least a few KB) and **everything it references** (buffers, connections, big structs), so the garbage collector cannot free them;
- leaks grow with traffic: one leak per request means thousands per hour;
- eventually: out of memory, too many open files, slow GC, crashes. And the runtime reports nothing, because other goroutines are still running (15.6).

**The rule that prevents almost all leaks: whenever you start a goroutine, know how and when it will stop.**

### 16.2 The usual causes

| Cause | Example | Fix |
| --- | --- | --- |
| Send that no one will receive | a worker sends its result after the caller timed out | buffered channel of capacity 1 (5.4), or `select` on `ctx.Done()` |
| Receive that no one will satisfy | `<-ch` where the sender returned early on an error path | the sender must always send or `close`; `select` on `ctx.Done()` |
| `range` over a channel that is never closed | a consumer of a producer that forgot `close` | `defer close(ch)` in the producer |
| Caller stops reading a generator | `break` out of `for v := range gen()` | give the generator a `ctx`/`done` channel, or use an iterator |
| Infinite loop with no exit | a `for { select { case <-tick.C: ... } }` without a quit case | add `case <-ctx.Done(): return` |
| Waiting on a lock or WaitGroup that is never released | missing `Unlock` or `Done` on an error path | `defer` the release |
| Blocking I/O without a deadline | a network read on a peer that never answers | timeouts on the connection, contexts on requests |
| `nil` channel | forgotten `make` | constructors |

### 16.3 Demonstrating and fixing a leak

Leak #1, the abandoned sender. The caller gives up, but the worker's send on an unbuffered channel can never complete:

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func search(term string) string {
	time.Sleep(30 * time.Millisecond) // slow backend
	return "result for " + term
}

// LEAKS when ctx expires first.
func leakySearch(ctx context.Context, term string) (string, error) {
	ch := make(chan string)
	go func() { ch <- search(term) }() // blocks forever if nobody receives
	select {
	case r := <-ch:
		return r, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// FIXED: capacity 1 lets the goroutine finish even if nobody receives.
func fixedSearch(ctx context.Context, term string) (string, error) {
	ch := make(chan string, 1)
	go func() { ch <- search(term) }()
	select {
	case r := <-ch:
		return r, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func measure(name string, f func(context.Context, string) (string, error)) {
	before := runtime.NumGoroutine()
	for range 20 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		f(ctx, "go")
		cancel()
	}
	time.Sleep(100 * time.Millisecond) // all searches are done by now
	fmt.Printf("%-12s goroutines leaked: %d\n", name, runtime.NumGoroutine()-before)
}

func main() {
	measure("leakySearch", leakySearch)
	measure("fixedSearch", fixedSearch)
}
```

Output:

```text
leakySearch  goroutines leaked: 20
fixedSearch  goroutines leaked: 0
```

Even with the fix, `search` keeps running for its full 30 ms after the caller gave up. If `search` accepted the `ctx`, it could stop early too: that is the complete fix.

Leak #2, the abandoned generator. The consumer `break`s, and the producer blocks forever on its next send. Fix: a `ctx` that the producer watches on every send:

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func leakyCount() <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; ; i++ {
			ch <- i // stuck once the consumer stops
		}
	}()
	return ch
}

func count(ctx context.Context) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; ; i++ {
			select {
			case ch <- i:
			case <-ctx.Done(): // the consumer is gone: exit
				return
			}
		}
	}()
	return ch
}

func main() {
	before := runtime.NumGoroutine()
	for v := range leakyCount() {
		if v == 3 {
			break
		}
	}
	time.Sleep(10 * time.Millisecond)
	fmt.Println("leaky generator left behind:", runtime.NumGoroutine()-before)

	before = runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	for v := range count(ctx) {
		if v == 3 {
			break
		}
	}
	cancel() // tell the producer to stop
	time.Sleep(10 * time.Millisecond)
	fmt.Println("ctx generator left behind:  ", runtime.NumGoroutine()-before)
}
```

Output:

```text
leaky generator left behind: 1
ctx generator left behind:   0
```

For sequences that do not need a goroutine at all, a range-over-func iterator (`iter.Seq[int]`) avoids the problem entirely: `break` simply stops calling the iterator.

### 16.4 Detecting leaks

| Tool | How | When |
| --- | --- | --- |
| `runtime.NumGoroutine()` | export it as a metric; a line that only goes up is a leak | production monitoring |
| goroutine profile | `/debug/pprof/goroutine?debug=1` groups goroutines by stack with a count: 9,000 goroutines on the same line stand out | investigating a live process |
| **goroutine leak profile** (Go 1.27; experiment in 1.26) | `pprof.Lookup("goroutineleak")` or `/debug/pprof/goroutineleak` lists goroutines that the GC **proves** can never wake up | tests, staging, production |
| `testing/synctest` | a test fails if goroutines in the bubble are still blocked when it ends | unit tests |
| `go.uber.org/goleak` | `defer goleak.VerifyNone(t)` or `goleak.VerifyTestMain(m)` fails tests that leave goroutines behind | unit tests, any Go version |

### 16.5 The goroutine leak profile (Go 1.27)

The runtime can find goroutines that are blocked on a channel, mutex, `WaitGroup` or `Cond` that **no running goroutine can ever reach**. Because nobody can reach the object, nobody can ever unblock them: they are leaked for sure. The check runs as part of a garbage collection when the profile is requested:

```go
package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

// leaky returns after a timeout, but its helper goroutine is stuck forever.
func leaky() int {
	ch := make(chan int) // unbuffered: the bug
	go func() {
		time.Sleep(20 * time.Millisecond) // slow work
		ch <- 42                          // nobody will ever receive
	}()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Millisecond):
		return -1
	}
}

func main() {
	for range 3 {
		leaky()
	}
	time.Sleep(50 * time.Millisecond) // let the helpers reach their send

	prof := pprof.Lookup("goroutineleak")
	prof.WriteTo(os.Stdout, 1) // 1 = grouped by stack; 2 = full traces
	fmt.Println("leaked:", prof.Count())
}
```

Output (addresses differ):

```text
goroutineleak profile: total 3
3 @ 0x47f06a 0x41421c 0x413e17 0x4e0836 0x484ec1
#	0x4e0835	main.leaky.func1+0x35	/path/main.go:15

leaked: 3
```

With `debug=2`, each leaked goroutine is printed like a panic trace, with the state `[chan send (leaked)]` and the line that created it.

Limits, from the Go 1.27 release notes: detection is based on reachability, so the runtime **may miss** leaks where the channel or lock is still reachable through a **global variable** or a local variable of a goroutine that is still runnable. It never reports a goroutine that could still be woken up. It also does not catch goroutines stuck in infinite loops, in `time.Sleep`, or in network I/O.

### 16.6 Catching leaks in tests

With `synctest` (Go 1.25+), a test fails if goroutines it started are still blocked at the end:

```go
package leaks

import (
	"testing"
	"testing/synctest"
	"time"
)

func startWorker(quit <-chan struct{}) {
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
			case <-quit:
				return
			}
		}
	}()
}

func TestWorkerStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quit := make(chan struct{})
		startWorker(quit)
		time.Sleep(5 * time.Second) // fake time
		close(quit)                 // remove this line and the test fails with a deadlock
		synctest.Wait()             // let the worker see quit and exit
	})
}
```

Output of `go test -v`:

```text
=== RUN   TestWorkerStops
--- PASS: TestWorkerStops (0.00s)
PASS
```

Without `close(quit)` the test fails:

```text
--- FAIL: TestWorkerStops (0.00s)
panic: deadlock: main bubble goroutine has exited but blocked goroutines remain [recovered, repanicked]
...
goroutine 22 [select (durable), synctest bubble 1]:
...
```

Outside a bubble, `go.uber.org/goleak` checks the same thing by comparing goroutines before and after a test.

### 16.7 Design rules that prevent leaks

1. **Every goroutine has an owner** that is responsible for stopping it, and a clear exit condition.
2. **Every blocking channel operation in a goroutine that may outlive its caller sits in a `select` with `ctx.Done()`** (or a quit channel).
3. **Single results go through a channel with capacity 1.**
4. **Producers close their output channels** (`defer close(out)`), consumers `range` over them.
5. **Long-running components have `Start` and `Stop` (or `Close`)**, and `Stop` waits until the goroutines have really exited (use a `WaitGroup`).
6. **Network and file operations have deadlines.**
7. **Prefer structured concurrency**: start goroutines and wait for them in the same function (`wg.Go` + `Wait`, `errgroup`), so none can escape.

A component that follows all of these:

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Poller struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
	polls  int
}

func StartPoller(parent context.Context, every time.Duration) *Poller {
	ctx, cancel := context.WithCancel(parent)
	p := &Poller{cancel: cancel}
	p.wg.Go(func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				p.mu.Lock()
				p.polls++
				p.mu.Unlock()
			case <-ctx.Done():
				return // the only exit, and it is guaranteed to be reachable
			}
		}
	})
	return p
}

// Stop asks the goroutine to exit and waits until it has.
func (p *Poller) Stop() {
	p.cancel()
	p.wg.Wait()
}

func main() {
	before := runtime.NumGoroutine()
	p := StartPoller(context.Background(), 5*time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	p.Stop()

	p.mu.Lock()
	fmt.Println("polled at least 3 times:", p.polls >= 3)
	p.mu.Unlock()
	fmt.Println("goroutines left behind:", runtime.NumGoroutine()-before)
}
```

Output:

```text
polled at least 3 times: true
goroutines left behind: 0
```

### 16.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| `go func() { ... }()` with no way to stop it | Pass a `ctx` and return on `ctx.Done()` |
| Unbuffered result channel combined with a timeout | Capacity 1 |
| `Stop()` that only signals, without waiting | Wait for the goroutine with a `WaitGroup` or done channel |
| Generator goroutines whose consumers can `break` | Context-aware generator, or an `iter.Seq` iterator |
| Trusting that the runtime will report it | It will not. Monitor `NumGoroutine`, use the leak profile and leak tests |
| `time.Sleep` loops for background work | A ticker plus a `select` on `ctx.Done()` |

### 16.9 Practice

1. Write a function that leaks one goroutine per call. Call it 1,000 times and watch `runtime.NumGoroutine()`. Then find it with the `goroutineleak` profile.
2. Fix the leak two different ways: with a buffered channel, and with a context.
3. Write a `synctest` test that fails when your component from question 1 leaks, and passes after the fix.
4. Add `Start`/`Stop` to a component that runs two background goroutines, and prove with a test that `Stop` leaves none behind.
5. Review a piece of concurrent code you wrote earlier in this topic: for each `go` statement, write down how that goroutine ends.

---

## Summary

- **Concurrency** is structure (many independent tasks); **parallelism** is simultaneous execution. Go's scheduler runs goroutines on `GOMAXPROCS` threads.
- **Goroutines** are cheap functions running independently. `main` returning ends everything. A panic in any goroutine crashes the program. They cannot be killed, only asked to stop.
- **Wait** with `sync.WaitGroup` (`wg.Go`, Go 1.25+), channels, or `errgroup`. Never with `time.Sleep`.
- **Channels** move values and synchronise. Unbuffered = handshake; buffered = queue. Only the **sender closes**; closing is a broadcast; a closed channel yields zero values with `ok == false`.
- **`select`** waits on several channel operations, picks randomly among ready ones, supports `default` and timeouts. A `nil` channel disables a case.
- **Mutexes** protect shared state: lock around the whole check-and-act, `defer Unlock`, never copy, never re-lock. `RWMutex` only when reads dominate and you have measured.
- **`sync.Once` / `OnceValue(s)`** for lazy one-time setup; **`sync.Map`**, **`sync.Pool`**, **`sync.Cond`** for their special cases; **atomics** for single counters, flags and immutable snapshots.
- **`context`** carries cancellation, deadlines and request values. Pass it first, `defer cancel()`, watch `ctx.Done()`, return `ctx.Err()`.
- **`errgroup`** = WaitGroup + first error + cancellation + limit.
- Find **data races** with `-race`; avoid **race conditions** by design; most **deadlocks** are not detected by the runtime. Dump goroutines to debug hangs.
- Prevent **goroutine leaks**: every goroutine needs a known exit. Detect them with `NumGoroutine`, the `goroutineleak` profile (Go 1.27) and `synctest` tests.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can write a worker pool with a bounded number of workers, error handling and cancellation, without looking.
- [ ] You can explain who closes a channel, and why.
- [ ] You know when to use a channel, a mutex or an atomic.
- [ ] For every goroutine you write, you can say how it stops.
- [ ] You run `go test -race ./...` without thinking about it.
- [ ] You have solved the practice questions in each section.

---

[← 04.interfaces-in-depth](../04.interfaces-in-depth/README.md) | [↑ 02.advanced](../README.md) | [06.concurrency-patterns →](../06.concurrency-patterns/README.md)
