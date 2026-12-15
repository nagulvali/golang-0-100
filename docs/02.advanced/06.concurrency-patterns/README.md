# Concurrency patterns

> **Level:** Intermediate · **Lessons:** 7 · Part of [02.advanced](../README.md)

## Goal

Pipelines, fan-out/fan-in, worker pools, rate limiting and graceful shutdown.

[05.concurrency](../05.concurrency/README.md) gave you the building blocks: goroutines, channels, `select`, `sync`, `context` and `errgroup`. This topic shows how experienced Go programmers **combine** those blocks into a handful of patterns that appear in almost every real program: a stream of data flowing through stages (pipelines), work spread over many goroutines and gathered back (fan-out/fan-in), a fixed team of workers (worker pools), a cap on how much runs at once (semaphores), a cap on how often something runs (rate limiting), one event delivered to many listeners (pub/sub), and a clean exit when the program is told to stop (graceful shutdown).

Every pattern is shown with a complete program you can run, the output it printed, how it works, its edge cases, and the mistakes people make with it.

> All examples target **Go 1.27** (the current stable release) and were run to confirm the output shown. Lines that depend on timing say so; the numbers on your machine can differ slightly. Features that need a Go newer than 1.21 are marked with their version. Two examples use the official extension modules `golang.org/x/sync` (errgroup, semaphore) and `golang.org/x/time` (rate). Add them with `go get golang.org/x/sync golang.org/x/time`.

## Contents

- [Three rules that every pattern below follows](#three-rules-that-every-pattern-below-follows)
- [1. Pipelines](#1-pipelines)
  - [1.1 What a pipeline is](#11-what-a-pipeline-is)
  - [1.2 The basic pipeline](#12-the-basic-pipeline)
  - [1.3 The leak: when the consumer stops early](#13-the-leak-when-the-consumer-stops-early)
  - [1.4 Stopping a pipeline early with `context`](#14-stopping-a-pipeline-early-with-context)
  - [1.5 Generic, reusable stages](#15-generic-reusable-stages)
  - [1.6 Errors inside a pipeline: carry them with the value](#16-errors-inside-a-pipeline-carry-them-with-the-value)
  - [1.7 Errors inside a pipeline: stop everything on the first error](#17-errors-inside-a-pipeline-stop-everything-on-the-first-error)
  - [1.8 Pipelines vs iterators](#18-pipelines-vs-iterators)
  - [1.9 Pipeline edge cases](#19-pipeline-edge-cases)
- [2. Fan-out and fan-in](#2-fan-out-and-fan-in)
  - [2.1 The idea](#21-the-idea)
  - [2.2 Fan-out and merge](#22-fan-out-and-merge)
  - [2.3 A generic, cancellable merge](#23-a-generic-cancellable-merge)
  - [2.4 Keeping the input order](#24-keeping-the-input-order)
  - [2.5 Fan-out with errors: `errgroup`](#25-fan-out-with-errors-errgroup)
  - [2.6 "First response wins"](#26-first-response-wins)
  - [2.7 Fan-out/fan-in edge cases](#27-fan-outfan-in-edge-cases)
- [3. Worker pools](#3-worker-pools)
  - [3.1 The idea](#31-the-idea)
  - [3.2 The classic pool](#32-the-classic-pool)
  - [3.3 `errgroup.SetLimit`: a pool in two lines](#33-errgroupsetlimit-a-pool-in-two-lines)
  - [3.4 A reusable, ordered, generic parallel map](#34-a-reusable-ordered-generic-parallel-map)
  - [3.5 Choosing the number of workers](#35-choosing-the-number-of-workers)
  - [3.6 Panics in workers](#36-panics-in-workers)
  - [3.7 Worker pool edge cases](#37-worker-pool-edge-cases)
- [4. Semaphores](#4-semaphores)
  - [4.1 The idea](#41-the-idea)
  - [4.2 A buffered channel is a semaphore](#42-a-buffered-channel-is-a-semaphore)
  - [4.3 A semaphore type with timeouts and `TryAcquire`](#43-a-semaphore-type-with-timeouts-and-tryacquire)
  - [4.4 Weighted semaphores: `golang.org/x/sync/semaphore`](#44-weighted-semaphores-golangorgxsyncsemaphore)
  - [4.5 Other ways to limit concurrency](#45-other-ways-to-limit-concurrency)
  - [4.6 Semaphore edge cases](#46-semaphore-edge-cases)
- [5. Rate limiting](#5-rate-limiting)
  - [5.1 Rate vs concurrency](#51-rate-vs-concurrency)
  - [5.2 The simplest limiter: a ticker](#52-the-simplest-limiter-a-ticker)
  - [5.3 Allowing bursts: a hand-made token bucket](#53-allowing-bursts-a-hand-made-token-bucket)
  - [5.4 The real thing: `golang.org/x/time/rate`](#54-the-real-thing-golangorgxtimerate)
  - [5.5 Per-client limits and HTTP middleware](#55-per-client-limits-and-http-middleware)
  - [5.6 Rate limiting algorithms](#56-rate-limiting-algorithms)
  - [5.7 Rate limiting edge cases](#57-rate-limiting-edge-cases)
- [6. Pub/sub](#6-pubsub)
  - [6.1 The idea](#61-the-idea)
  - [6.2 A generic broker](#62-a-generic-broker)
  - [6.3 Slow subscribers: pick a policy](#63-slow-subscribers-pick-a-policy)
  - [6.4 Topics](#64-topics)
  - [6.5 The same broker without locks: one owner goroutine](#65-the-same-broker-without-locks-one-owner-goroutine)
  - [6.6 Pub/sub edge cases](#66-pubsub-edge-cases)
- [7. Graceful shutdown](#7-graceful-shutdown)
  - [7.1 The idea](#71-the-idea)
  - [7.2 `signal.NotifyContext`: a signal becomes a canceled context](#72-signalnotifycontext-a-signal-becomes-a-canceled-context)
  - [7.3 Shutting down an HTTP server](#73-shutting-down-an-http-server)
  - [7.4 Draining a worker pool](#74-draining-a-worker-pool)
  - [7.5 Putting it together: the shutdown order](#75-putting-it-together-the-shutdown-order)
  - [7.6 Graceful shutdown edge cases](#76-graceful-shutdown-edge-cases)
- [8. Choosing the right pattern](#8-choosing-the-right-pattern)
- [9. Quick reference](#9-quick-reference)
- [10. Common mistakes and gotchas](#10-common-mistakes-and-gotchas)
- [11. Summary](#11-summary)
- [12. Practice questions](#12-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

### Three rules that every pattern below follows

Keep these in mind while reading. Almost every concurrency bug in pattern code breaks one of them.

| Rule | Why |
| --- | --- |
| **The goroutine that sends on a channel is the one that closes it** (and only once) | Sending on a closed channel panics, closing twice panics. Receivers never close. |
| **Every goroutine you start must have a way to stop** | A goroutine blocked forever on a send or receive is a *leak*: its memory is never freed. The usual way out is `ctx.Done()` or a closed channel. |
| **Someone must wait for every goroutine you start** | `sync.WaitGroup`, `errgroup.Group`, or a channel that is closed when the goroutine ends. Otherwise `main` may exit (killing work half way) or tests may report leaks. |

The examples share one module:

```text
patterns/
├── go.mod          module example.com/patterns (go 1.27)
├── pipe/basic/main.go
├── fan/basic/main.go
└── ...             one folder per program; run with: go run ./pipe/basic
```

---

## 1. Pipelines

### 1.1 What a pipeline is

A **pipeline** is a series of **stages** connected by channels. Each stage is a group of goroutines that:

1. receives values from an **inbound** channel,
2. does something with each value,
3. sends results on an **outbound** channel.

The first stage (the **source** or **generator**) has only an outbound channel. The last stage (the **sink**) has only an inbound channel.

```text
 source            stage              stage              sink
┌───────┐  chan  ┌───────┐   chan   ┌───────┐   chan   ┌───────┐
│  gen  │ ─────▶ │  sq   │ ───────▶ │ filter│ ───────▶ │ print │
└───────┘        └───────┘          └───────┘          └───────┘
   each box runs in its own goroutine, all at the same time
```

Why bother? Every stage works **at the same time** as the others: while stage 3 handles item 1, stage 2 already handles item 2 and stage 1 reads item 3. It is an assembly line. Stages are also small, independent and easy to test, and you can rearrange or reuse them.

### 1.2 The basic pipeline

```go
// A three-stage pipeline: generate -> square -> print.
package main

import "fmt"

// gen is the source stage. It owns `out`, so it is the one that closes it.
func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // tell the next stage "no more values"
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// sq is a middle stage: it reads from `in`, writes to its own `out`.
func sq(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in { // ends when the previous stage closes `in`
			out <- n * n
		}
	}()
	return out
}

func main() {
	// Stages compose like function calls.
	for v := range sq(gen(1, 2, 3, 4)) { // the sink stage
		fmt.Println(v)
	}

	// Because every stage has the same in/out type, stages can be chained.
	for v := range sq(sq(gen(2, 3))) {
		fmt.Println("fourth power:", v)
	}
}
```

Output:

```text
1
4
9
16
fourth power: 16
fourth power: 81
```

How it works, step by step:

- `gen` and `sq` **return immediately**. They start a goroutine and hand back the channel it will write to. The work happens in the background.
- Each stage returns `<-chan int` (receive-only). The caller can read but cannot send or close by accident: the compiler enforces the ownership rule.
- `for n := range in` ends only when the previous stage **closes** its channel. That is how "end of stream" flows down the pipeline: `gen` closes, so `sq` finishes its loop and closes, so the `for` in `main` ends.
- `defer close(out)` makes sure the channel is closed even if the stage returns early.
- Unbuffered channels mean each stage waits for the next one to be ready. This gives natural **back-pressure**: a fast producer can never run far ahead of a slow consumer.

### 1.3 The leak: when the consumer stops early

What if the consumer only needs part of the stream?

```go
// The classic pipeline leak: the consumer stops early and the
// producers stay blocked on a send forever.
package main

import (
	"fmt"
	"runtime"
	"time"
)

func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n // blocks forever once nobody reads
		}
	}()
	return out
}

func sq(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n // blocks forever once nobody reads
		}
	}()
	return out
}

func firstSquare() int {
	out := sq(gen(1, 2, 3, 4, 5))
	return <-out // take one value and walk away
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	fmt.Println("first square:", firstSquare())
	time.Sleep(50 * time.Millisecond) // give the stages time to block
	fmt.Println("goroutines after: ", runtime.NumGoroutine())
}
```

Output:

```text
goroutines before: 1
first square: 1
goroutines after:  3
```

`firstSquare` read one value and returned. `sq` is now stuck forever on `out <- 4`, and `gen` is stuck on `out <- 3`. Two goroutines are **leaked**. In a server that calls `firstSquare` on every request, that is two more stuck goroutines per request until the process runs out of memory.

Channels are not garbage-collected while a goroutine is blocked on them, and the goroutines are not stopped when nothing references them. **A blocked goroutine stays forever.**

### 1.4 Stopping a pipeline early with `context`

The fix: every send also listens for a "stop" signal. Today that signal is a `context.Context`.

```go
// A pipeline that can be stopped early with a context.
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func gen(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done(): // the consumer gave up: stop sending
				return
			}
		}
	}()
	return out
}

func sq(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	out := sq(ctx, gen(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10))
	for v := range out {
		fmt.Println(v)
		if v >= 9 {
			break // we only want values up to 9
		}
	}

	cancel() // 1. tell every stage to stop
	// 2. Drain: wait until the last stage has returned and closed `out`.
	for range out {
	}
	// Earlier stages see ctx.Done() too and exit a moment later.
	time.Sleep(10 * time.Millisecond)
	fmt.Println("goroutines left:", runtime.NumGoroutine())
}
```

Output:

```text
1
4
9
goroutines left: 1
```

The pattern for every send in every stage:

```go
select {
case out <- v:        // the next stage took the value
case <-ctx.Done():    // somebody canceled: stop now
	return
}
```

Notes:

- Receiving with `for n := range in` does not need a `select`: when the upstream stage stops, it closes `in` and the loop ends. Only the **blocking sends** need the escape hatch. (A stage that receives from a channel nobody will ever close does need `select` on the receive too.)
- `cancel()` alone does not wait for the goroutines to finish. If you need them **gone** (tests, shutdown, counting goroutines), drain the final channel or use a `WaitGroup`/`errgroup`, as section 1.7 does.
- Before contexts, Go code used a `done chan struct{}` that was closed to broadcast "stop". You will still see it in older code and in the [Go blog's pipelines article](https://go.dev/blog/pipelines). `ctx.Done()` is exactly that channel, plus deadlines, cause and values.

### 1.5 Generic, reusable stages

With generics (Go 1.18+) you can write a stage once and use it for any type:

```go
// Reusable, generic, cancellable pipeline stages.
package main

import (
	"context"
	"fmt"
	"strings"
)

// Source turns a slice into a channel.
func Source[T any](ctx context.Context, items ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, it := range items {
			select {
			case out <- it:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Map applies f to every value.
func Map[In, Out any](ctx context.Context, in <-chan In, f func(In) Out) <-chan Out {
	out := make(chan Out)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- f(v):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Filter keeps the values for which keep returns true.
func Filter[T any](ctx context.Context, in <-chan T, keep func(T) bool) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for v := range in {
			if !keep(v) {
				continue
			}
			select {
			case out <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Batch groups values into slices of up to size items.
// The last batch may be smaller.
func Batch[T any](ctx context.Context, in <-chan T, size int) <-chan []T {
	out := make(chan []T)
	go func() {
		defer close(out)
		batch := make([]T, 0, size)
		send := func() bool {
			select {
			case out <- batch:
				batch = make([]T, 0, size) // new slice: the receiver owns the old one
				return true
			case <-ctx.Done():
				return false
			}
		}
		for v := range in {
			batch = append(batch, v)
			if len(batch) == size && !send() {
				return
			}
		}
		if len(batch) > 0 { // flush the remainder
			send()
		}
	}()
	return out
}

// Collect is a sink: it gathers everything into a slice.
func Collect[T any](in <-chan T) []T {
	var all []T
	for v := range in {
		all = append(all, v)
	}
	return all
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	words := Source(ctx, "go", "", "is", "  ", "fun", "and", "fast", "")
	nonEmpty := Filter(ctx, words, func(s string) bool { return strings.TrimSpace(s) != "" })
	upper := Map(ctx, nonEmpty, strings.ToUpper)
	lengths := Map(ctx, upper, func(s string) string { return fmt.Sprintf("%s(%d)", s, len(s)) })

	for b := range Batch(ctx, lengths, 2) {
		fmt.Println(b)
	}

	nums := Source(ctx, 1, 2, 3, 4, 5, 6)
	evens := Filter(ctx, nums, func(n int) bool { return n%2 == 0 })
	fmt.Println(Collect(Map(ctx, evens, func(n int) float64 { return float64(n) / 4 })))
}
```

Output:

```text
[GO(2) IS(2)]
[FUN(3) AND(3)]
[FAST(4)]
[0.5 1 1.5]
```

Things to notice:

- `Map[In, Out]` changes the type flowing through the pipeline (`string` to `string`, `int` to `float64`).
- `Batch` sends a **new** slice each time. If it reused one slice with `batch = batch[:0]`, the receiver and the stage would share the same array and the receiver would see its batch being overwritten. Once you send a pointer, slice or map on a channel, **you have handed it over**: do not touch it again.
- `Batch` flushes the final, partial batch when the input closes. Forgetting the flush is a classic bug: the last few items silently disappear.
- A real batcher often also flushes on a timer (for example "every 100 items or every second, whichever comes first"). That is a `select` on `in`, a `time.Ticker` and `ctx.Done()`.

### 1.6 Errors inside a pipeline: carry them with the value

A stage cannot `return err` to its caller: it runs in a goroutine and its caller already returned. You have two choices. The first is to send the error downstream next to the value, and let the sink decide:

```go
// Errors travel down the pipeline together with the values.
package main

import (
	"fmt"
	"strconv"
)

// Result carries either a value or an error.
type Result[T any] struct {
	Val T
	Err error
}

func lines(items ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, s := range items {
			out <- s
		}
	}()
	return out
}

// parse never stops on a bad line: it forwards the error and keeps going.
func parse(in <-chan string) <-chan Result[int] {
	out := make(chan Result[int])
	go func() {
		defer close(out)
		for s := range in {
			n, err := strconv.Atoi(s)
			if err != nil {
				out <- Result[int]{Err: fmt.Errorf("parse %q: %w", s, err)}
				continue
			}
			out <- Result[int]{Val: n}
		}
	}()
	return out
}

// double passes errors through untouched.
func double(in <-chan Result[int]) <-chan Result[int] {
	out := make(chan Result[int])
	go func() {
		defer close(out)
		for r := range in {
			if r.Err == nil {
				r.Val *= 2
			}
			out <- r
		}
	}()
	return out
}

func main() {
	sum, bad := 0, 0
	for r := range double(parse(lines("1", "2", "x", "40", "3.5"))) {
		if r.Err != nil {
			fmt.Println("skip:", r.Err)
			bad++
			continue
		}
		sum += r.Val
	}
	fmt.Printf("sum=%d bad=%d\n", sum, bad)
}
```

Output:

```text
skip: parse "x": strconv.Atoi: parsing "x": invalid syntax
skip: parse "3.5": strconv.Atoi: parsing "3.5": invalid syntax
sum=86 bad=2
```

Use this when one bad item must not stop the others (log processing, batch imports with a "rejected rows" report).

### 1.7 Errors inside a pipeline: stop everything on the first error

The second choice: the first error cancels the whole pipeline. `errgroup.WithContext` gives you a context that is canceled as soon as any stage returns an error, plus `Wait`, which waits for all stages and returns the first error.

```go
// A pipeline where the FIRST error stops every stage, built with errgroup.
package main

import (
	"context"
	"fmt"
	"strconv"

	"golang.org/x/sync/errgroup"
)

func run(ctx context.Context, input []string) (int, error) {
	g, ctx := errgroup.WithContext(ctx) // ctx is canceled when any stage fails

	raw := make(chan string)
	nums := make(chan int)

	// Stage 1: source.
	g.Go(func() error {
		defer close(raw)
		for _, s := range input {
			select {
			case raw <- s:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 2: parse. A bad value is fatal for the whole pipeline.
	g.Go(func() error {
		defer close(nums)
		for s := range raw {
			n, err := strconv.Atoi(s)
			if err != nil {
				return fmt.Errorf("parse %q: %w", s, err)
			}
			select {
			case nums <- n:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 3: sink.
	sum := 0
	g.Go(func() error {
		for n := range nums {
			sum += n
		}
		return nil
	})

	// Wait returns the first non-nil error (not the context.Canceled
	// errors that the other stages return afterwards).
	if err := g.Wait(); err != nil {
		return 0, err
	}
	return sum, nil // safe to read: Wait happens after the sink finished
}

func main() {
	fmt.Println(run(context.Background(), []string{"1", "2", "3"}))
	fmt.Println(run(context.Background(), []string{"1", "oops", "3"}))
}
```

Output:

```text
6 <nil>
0 parse "oops": strconv.Atoi: parsing "oops": invalid syntax
```

Why it is correct:

- Each stage closes its output with `defer`, even when it returns an error, so the next stage's `range` always ends.
- Every send selects on `ctx.Done()`, so when the parse stage fails, the source stops instead of blocking forever.
- `g.Wait()` returns only after **all** stages returned. No leaks, and `sum` is safe to read (Wait establishes a happens-before edge).
- The other stages return `ctx.Err()` (`context.Canceled`) after the failure, but `Wait` reports only the **first** error, which is the real cause. Since x/sync uses `context.WithCancelCause`, `context.Cause(ctx)` also returns that first error.

### 1.8 Pipelines vs iterators

Since Go 1.23 you can also chain stages with **iterators** (`iter.Seq`, see [02.iterators](../02.iterators/README.md)). Choose by the question "do the stages need to run at the same time?"

| | Channel pipeline | Iterator chain (`iter.Seq`) |
| --- | --- | --- |
| Runs stages concurrently | Yes, each stage has its own goroutine | No, everything runs in the caller's goroutine |
| Cost per item | A channel send and receive plus goroutine switches (tens to hundreds of nanoseconds) | A function call (a few nanoseconds) |
| Early stop | Needs `ctx` or a done channel, or it leaks | Automatic: `break` stops the whole chain |
| Good for | Slow I/O stages, CPU work spread over cores, streaming between producers and consumers that run independently | Transforming in-memory data, lazy sequences |

Rule of thumb: start with a plain loop or an iterator. Reach for a channel pipeline when stages are slow and can overlap (network calls, disk, heavy CPU).

### 1.9 Pipeline edge cases

| Case | What happens / what to do |
| --- | --- |
| Empty input | The source closes immediately; every `range` ends; the sink gets nothing. Works with no special code. |
| A stage panics | The **whole program** crashes. A `recover` must run in that same goroutine (see [3.6](#36-panics-in-workers)). |
| Consumer stops reading | Leak, unless every send selects on `ctx.Done()` (section 1.4). |
| One slow stage | It becomes the bottleneck: the whole line moves at its speed. Fan it out ([section 2](#2-fan-out-and-fan-in)) or give channels a small buffer to smooth bursts. |
| Buffered channels between stages | Allow a stage to run ahead by up to `cap` items. They smooth bursts; they do **not** fix a stage that is permanently slower. |
| Order | A linear pipeline with one goroutine per stage **keeps order**. Fan-out breaks it. |
| Sending pointers/slices | The receiver now owns the value; the sender must not modify it afterwards. |
| Closing an input you do not own | Never. Only the sending stage closes; a receiver that closes causes "send on closed channel" panics upstream. |

---

## 2. Fan-out and fan-in

### 2.1 The idea

- **Fan-out**: several goroutines read from the **same** channel. Each value goes to exactly **one** of them (whichever is free). This spreads work across workers.
- **Fan-in** (also called *merge* or *multiplexing*): many channels are combined into **one** channel.

```text
                      ┌──────────┐
                 ┌──▶ │ worker 1 │ ──┐
┌───────┐  jobs  │    └──────────┘   │    ┌───────┐   one    ┌──────┐
│  gen  │ ───────┼──▶ │ worker 2 │ ──┼──▶ │ merge │ ───────▶ │ sink │
└───────┘        │    └──────────┘   │    └───────┘  channel └──────┘
                 └──▶ │ worker 3 │ ──┘
      fan-out         └──────────┘        fan-in
```

A channel with several receivers is **not** a broadcast. If you want every listener to get every value, that is pub/sub ([section 6](#6-pubsub)).

### 2.2 Fan-out and merge

```go
// Fan-out: several workers read from ONE channel.
// Fan-in:  merge their output channels back into ONE channel.
package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// slowSquare simulates 100ms of work per value.
func slowSquare(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			time.Sleep(100 * time.Millisecond)
			out <- n * n
		}
	}()
	return out
}

// merge is the fan-in step: one output channel that is closed
// only after ALL input channels are closed.
func merge(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Go(func() { // Go 1.25+: Add(1) + go + Done in one call
			for v := range c {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()  // every forwarder is done...
		close(out) // ...so nobody can send on out any more
	}()
	return out
}

func main() {
	start := time.Now()
	in := gen(1, 2, 3, 4, 5, 6)

	// Fan out to 3 workers that all read from `in`.
	w1, w2, w3 := slowSquare(in), slowSquare(in), slowSquare(in)

	var got []int
	for v := range merge(w1, w2, w3) {
		got = append(got, v)
	}
	slices.Sort(got) // arrival order is not guaranteed
	fmt.Println(got)
	fmt.Println("took about", time.Since(start).Round(100*time.Millisecond)) // 6 items * 100ms / 3 workers
}
```

Output (the time is approximate):

```text
[1 4 9 16 25 36]
took about 200ms
```

Six items that take 100 ms each finished in about 200 ms instead of 600 ms, because three workers ran in parallel.

How `merge` works:

1. One forwarding goroutine per input channel copies values into `out`.
2. A `WaitGroup` counts the forwarders.
3. A separate goroutine waits for all of them and **then** closes `out`. It must be a separate goroutine: if `merge` itself called `wg.Wait()`, it would block before returning `out`, and nobody could read from it, so nothing would ever finish (deadlock).
4. `out` is closed exactly once, by the only goroutine that knows all senders are done.

`wg.Go(f)` (Go 1.25+) is shorthand for `wg.Add(1); go func() { defer wg.Done(); f() }()`. On older Go, write the long form, and call `Add` **before** `go`, never inside the goroutine.

### 2.3 A generic, cancellable merge

```go
// A generic, cancellable fan-in.
package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
)

// Merge forwards every value from every input to one output.
// It stops early (and closes the output) when ctx is canceled.
func Merge[T any](ctx context.Context, inputs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Go(func() {
			for v := range in {
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func from[T any](items ...T) <-chan T {
	c := make(chan T, len(items))
	for _, it := range items {
		c <- it
	}
	close(c)
	return c
}

func main() {
	ctx := context.Background()

	var all []string
	for s := range Merge(ctx, from("a1", "a2"), from("b1"), from[string](), from("c1", "c2", "c3")) {
		all = append(all, s)
	}
	slices.Sort(all)
	fmt.Println(all)

	// Zero inputs: the output is closed right away, the range ends at once.
	n := 0
	for range Merge[int](ctx) {
		n++
	}
	fmt.Println("values from zero inputs:", n)
}
```

Output:

```text
[a1 a2 b1 c1 c2 c3]
values from zero inputs: 0
```

Edge cases this handles: zero inputs (the closer goroutine sees an empty WaitGroup and closes at once), empty inputs, inputs that close at different times, and cancellation (every forwarder stops on `ctx.Done()`).

If the number of input channels is only known at run time **and** keeps changing, you need `reflect.Select`, which can select over a slice of channels. It is slow and rarely needed; one forwarder goroutine per channel, like above, is the usual answer.

### 2.4 Keeping the input order

Fan-out loses order: a fast item overtakes a slow one. When order matters, there are two simple techniques.

**Technique 1: an index into a results slice.** If you can wait for all results, give each job its index and let the worker write into its own slot:

```go
// Fan-out that keeps the INPUT order in the result: each job
// carries its index and writes into its own slot.
package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

func main() {
	words := []string{"delta", "alpha", "echo", "bravo", "charlie"}
	results := make([]string, len(words)) // one slot per input

	jobs := make(chan int) // we send indexes, not values
	var wg sync.WaitGroup
	for range 3 { // 3 workers
		wg.Go(func() {
			for i := range jobs {
				// Longer words take longer, so they finish out of order.
				time.Sleep(time.Duration(len(words[i])) * 10 * time.Millisecond)
				results[i] = strings.ToUpper(words[i]) // each index written by exactly one goroutine: no race
			}
		})
	}
	for i := range words {
		jobs <- i
	}
	close(jobs)
	wg.Wait() // after Wait, every write to results is visible here

	fmt.Println(results)
}
```

Output:

```text
[DELTA ALPHA ECHO BRAVO CHARLIE]
```

Is writing to one slice from many goroutines a data race? No: a race needs two goroutines accessing **the same memory location**. Each element `results[i]` is a separate location, and each index is written by exactly one worker. `wg.Wait()` then makes all writes visible to `main`. (Appending to a shared slice from many goroutines **is** a race. Writing distinct, pre-allocated elements is not.)

**Technique 2: a reorder buffer.** If you need results **as a stream** in order, tag each item with a sequence number and hold early arrivals until the missing ones come in:

```go
// Streaming fan-out/fan-in that still emits results IN ORDER,
// using a small reorder buffer.
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type item struct {
	seq int
	val string
}

func main() {
	in := make(chan item)
	out := make(chan item)

	// Fan-out: 4 workers, random work time, so results arrive shuffled.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for it := range in {
				time.Sleep(time.Duration(rand.IntN(20)) * time.Millisecond)
				it.val = fmt.Sprintf("job-%d done", it.seq)
				out <- it
			}
		})
	}
	go func() {
		for i := range 8 {
			in <- item{seq: i}
		}
		close(in)
	}()
	go func() { wg.Wait(); close(out) }()

	// Fan-in with reordering: hold early arrivals until their turn.
	pending := map[int]string{}
	next := 0
	for it := range out {
		pending[it.seq] = it.val
		for { // flush everything that is now in order
			v, ok := pending[next]
			if !ok {
				break
			}
			fmt.Println(v)
			delete(pending, next)
			next++
		}
	}
}
```

Output (always in order, although the workers finish in a random order):

```text
job-0 done
job-1 done
job-2 done
job-3 done
job-4 done
job-5 done
job-6 done
job-7 done
```

The buffer holds at most "how far ahead the fastest worker got". If one item is very slow, everything behind it waits, which is the price of ordering.

### 2.5 Fan-out with errors: `errgroup`

When every task can fail and you want "all results or the first error", use `errgroup`:

```go
// Fan-out with errgroup: run tasks concurrently, stop on the first
// error, and get that error back.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

// fetch pretends to download a page. "bad" fails quickly;
// the others take 200ms but give up early when ctx is canceled.
func fetch(ctx context.Context, url string) (string, error) {
	if url == "bad" {
		time.Sleep(20 * time.Millisecond)
		return "", errors.New("404 not found")
	}
	select {
	case <-time.After(200 * time.Millisecond):
		return "<html>" + url + "</html>", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func fetchAll(ctx context.Context, urls []string) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	pages := make([]string, len(urls)) // ordered result, one slot per URL
	for i, url := range urls {
		g.Go(func() error {
			p, err := fetch(ctx, url)
			if err != nil {
				return fmt.Errorf("fetch %s: %w", url, err)
			}
			pages[i] = p
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return pages, nil
}

func main() {
	start := time.Now()
	pages, err := fetchAll(context.Background(), []string{"a", "b", "c"})
	fmt.Println(pages, err, time.Since(start).Round(100*time.Millisecond))

	start = time.Now()
	pages, err = fetchAll(context.Background(), []string{"a", "bad", "c"})
	fmt.Println(pages, err, time.Since(start).Round(100*time.Millisecond))
}
```

Output:

```text
[<html>a</html> <html>b</html> <html>c</html>] <nil> 200ms
[] fetch bad: 404 not found 0s
```

In the failing run, "bad" fails after 20 ms, the group's context is canceled, and the 200 ms fetches return early. The whole call takes about 20 ms instead of 200 ms.

Key facts about `errgroup.Group` (module `golang.org/x/sync/errgroup`):

| API | Meaning |
| --- | --- |
| `var g errgroup.Group` | A zero Group works. No limit, no context, no cancellation. |
| `g, ctx := errgroup.WithContext(parent)` | `ctx` is canceled the first time a function returns an error, or when `Wait` returns. |
| `g.Go(func() error)` | Starts the function in a goroutine. Blocks if a limit is set and reached. |
| `g.TryGo(func() error) bool` | Starts it only if below the limit; reports whether it started. |
| `g.SetLimit(n)` | At most `n` active goroutines (section 3.3). Must not be changed while goroutines are running. |
| `g.Wait() error` | Waits for all, returns the **first** non-nil error. |

Gotchas: use the `ctx` returned by `WithContext` inside the tasks (not the parent), or cancellation does nothing. A panic inside `g.Go` is **not** turned into an error: it crashes the program. And a Group is meant for one task; do not reuse it after `Wait`.

### 2.6 "First response wins"

Fan out the **same** request to several replicas and use the fastest answer. This cuts tail latency.

```go
// "First response wins": ask several replicas, use the fastest answer,
// and cancel the rest.
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

type reply struct {
	from string
	data string
}

func query(ctx context.Context, replica string, delay time.Duration) (reply, error) {
	select {
	case <-time.After(delay):
		return reply{replica, "result"}, nil
	case <-ctx.Done():
		return reply{}, ctx.Err()
	}
}

func first(ctx context.Context, delays map[string]time.Duration) reply {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // the losers stop as soon as we return

	// Buffered for ALL senders: a loser can always send and exit,
	// even after we stopped listening. An unbuffered channel would leak them.
	ch := make(chan reply, len(delays))
	for name, d := range delays {
		go func() {
			if r, err := query(ctx, name, d); err == nil {
				ch <- r
			}
		}()
	}
	return <-ch
}

func main() {
	r := first(context.Background(), map[string]time.Duration{
		"replica-1": 300 * time.Millisecond,
		"replica-2": 50 * time.Millisecond,
		"replica-3": 200 * time.Millisecond,
	})
	fmt.Println("winner:", r.from)
	time.Sleep(20 * time.Millisecond)
	fmt.Println("goroutines left:", runtime.NumGoroutine())
}
```

Output:

```text
winner: replica-2
goroutines left: 1
```

The important detail is `make(chan reply, len(delays))`. With an unbuffered channel, the two losers would block forever on `ch <- r` after `first` returned: a leak. With a buffer big enough for every sender, each loser can always complete its send and exit. Cancelling the context also makes the losers stop working early.

### 2.7 Fan-out/fan-in edge cases

| Case | What happens / what to do |
| --- | --- |
| Closing `out` in the forwarder | Wrong: the first forwarder to finish closes it, and the others panic with "send on closed channel". Close once, after `wg.Wait()`. |
| `wg.Wait()` before returning the channel | Deadlock: nobody reads yet, so the forwarders never finish. Wait in a separate goroutine. |
| How many workers? | CPU-bound: about `runtime.GOMAXPROCS(0)`. I/O-bound: more (tens to hundreds), limited by what the other side can handle. Measure. |
| One worker panics | The program crashes. Recover inside the worker if the work can panic ([3.6](#36-panics-in-workers)). |
| Unbounded fan-out (`go` per item, no limit) | Fine for 10 items, dangerous for a million. Limit with a pool, a semaphore or `errgroup.SetLimit`. |
| Results order | Not preserved. Use an index or a reorder buffer (2.4). |

---

## 3. Worker pools

### 3.1 The idea

A **worker pool** is fan-out with a **fixed number** of long-lived goroutines that take jobs from a shared queue (a channel). It bounds concurrency (never more than N jobs at once), reuses goroutines, and makes the "how much load can I put on the database?" question a single number.

```text
           jobs (chan Job)                  results (chan Result)
producer ─────────────────▶ worker 1 ─┐
           ┌──────────────▶ worker 2 ─┼──────────────────────────▶ collector
           └──────────────▶ worker 3 ─┘
```

Goroutines are cheap (a few KB each), so in Go you do not need a pool to *save goroutines*. You need it to **limit the load on something else**: CPU, memory, file descriptors, a database, a third-party API.

### 3.2 The classic pool

```go
// The classic worker pool: N workers, a jobs channel, a results channel.
package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Job struct {
	ID   int
	Text string
}

type Result struct {
	JobID  int
	Words  int
	Worker int
}

func worker(id int, jobs <-chan Job, results chan<- Result) {
	for j := range jobs { // exits when jobs is closed AND empty
		time.Sleep(50 * time.Millisecond) // pretend this is slow
		results <- Result{JobID: j.ID, Words: len(strings.Fields(j.Text)), Worker: id}
	}
}

func main() {
	texts := []string{
		"the quick brown fox", "jumps over", "the lazy dog",
		"go is fun", "worker pools", "limit concurrency", "a", "",
		"channels and goroutines", "done",
	}

	const numWorkers = 3
	jobs := make(chan Job, len(texts)) // buffered: the producer never waits
	results := make(chan Result, len(texts))

	// 1. Start a fixed number of workers.
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Go(func() { worker(w, jobs, results) })
	}

	// 2. Send all jobs, then close the channel: "no more work".
	start := time.Now()
	for i, t := range texts {
		jobs <- Job{ID: i, Text: t}
	}
	close(jobs)

	// 3. Close results once every worker has returned, in a separate
	//    goroutine, so main can start reading right away.
	go func() {
		wg.Wait()
		close(results)
	}()

	// 4. Collect.
	total := 0
	perWorker := map[int]int{}
	for r := range results {
		total += r.Words
		perWorker[r.Worker]++
	}
	fmt.Println("total words:", total)
	fmt.Println("jobs handled:", perWorker[1]+perWorker[2]+perWorker[3], "by", len(perWorker), "workers")
	fmt.Println("took about", time.Since(start).Round(50*time.Millisecond)) // ceil(10/3) rounds * 50ms
}
```

Output (the time is approximate):

```text
total words: 21
jobs handled: 10 by 3 workers
took about 200ms
```

The four steps, and why the order matters:

| Step | Detail |
| --- | --- |
| 1. Start N workers | Each runs `for j := range jobs`. They exit by themselves when `jobs` is closed and empty. |
| 2. Send jobs, then `close(jobs)` | The producer owns `jobs`, so it closes it. Without the close, the workers wait forever and so does `wg.Wait()`. |
| 3. Close `results` after `wg.Wait()`, **in its own goroutine** | Only when every worker has returned is it safe to close `results`. Doing `wg.Wait()` in `main` *before* reading results deadlocks when `results` is unbuffered (or smaller than the number of jobs): workers block sending results nobody reads. |
| 4. Range over `results` | Ends when `results` is closed. |

Buffer sizes: here both channels are buffered to `len(texts)` so the producer never waits. That is fine for a known, small batch. For an endless stream, keep `jobs` small (or unbuffered): that limits how much work is queued in memory and pushes back on the producer.

### 3.3 `errgroup.SetLimit`: a pool in two lines

For a batch of independent tasks, a bounded `errgroup` is a worker pool with error handling and cancellation built in:

```go
// errgroup.SetLimit turns errgroup into a bounded worker pool
// that also cancels the remaining work on the first error.
package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

func process(ctx context.Context, id int) error {
	if id == 7 {
		return fmt.Errorf("job %d: corrupt input", id)
	}
	select {
	case <-time.After(30 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func runAll(n, limit int) (started, maxInFlight int64, err error) {
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(limit) // at most `limit` goroutines at once; g.Go blocks when full

	var inFlight, peak, count atomic.Int64
	for id := range n {
		if ctx.Err() != nil {
			break // a job failed: do not start new ones
		}
		g.Go(func() error {
			count.Add(1)
			now := inFlight.Add(1)
			defer inFlight.Add(-1)
			for { // record the peak concurrency
				old := peak.Load()
				if now <= old || peak.CompareAndSwap(old, now) {
					break
				}
			}
			return process(ctx, id)
		})
	}
	err = g.Wait()
	return count.Load(), peak.Load(), err
}

func main() {
	started, peak, err := runAll(6, 3)
	fmt.Printf("ok run:     started=%d peak=%d err=%v\n", started, peak, err)

	started, peak, err = runAll(20, 3)
	fmt.Printf("failed run: started<20=%t peak=%d err=%v\n", started < 20, peak, err)
}
```

Output:

```text
ok run:     started=6 peak=3 err=<nil>
failed run: started<20=true peak=3 err=job 7: corrupt input
```

Here each task gets its own goroutine, but `g.Go` **blocks** while 3 are active, so there are never more than 3. Unlike the classic pool, no goroutine lives longer than its task. `SetLimit(n)` with `n < 0` means "no limit"; `n == 0` means `Go` blocks forever (nothing can ever start), which is almost always a bug.

### 3.4 A reusable, ordered, generic parallel map

Most real "pools" are "apply this function to every item, with at most N in flight, and give me the results in order". That is worth writing once:

```go
// A reusable, generic, ordered, cancellable "parallel map" helper.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// ParallelMap calls fn on every input using at most `workers` goroutines.
// Results come back in INPUT order. On the first error it cancels the
// rest and returns that error.
func ParallelMap[In, Out any](ctx context.Context, workers int, inputs []In,
	fn func(context.Context, In) (Out, error)) ([]Out, error) {

	if workers < 1 {
		workers = 1
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	out := make([]Out, len(inputs))
	idx := make(chan int)
	var wg sync.WaitGroup
	for range min(workers, len(inputs)) { // never start more workers than jobs
		wg.Go(func() {
			for i := range idx {
				v, err := fn(ctx, inputs[i])
				if err != nil {
					cancel(err) // only the first cause is kept
					continue    // keep draining idx so the sender never blocks
				}
				out[i] = v
			}
		})
	}

feed:
	for i := range inputs {
		select {
		case idx <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(idx)
	wg.Wait()

	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	ctx := context.Background()

	up, err := ParallelMap(ctx, 4, []string{"a", "b", "c", "d", "e"},
		func(_ context.Context, s string) (string, error) { return strings.ToUpper(s), nil })
	fmt.Println(up, err)

	_, err = ParallelMap(ctx, 2, []int{1, 2, -3, 4},
		func(_ context.Context, n int) (int, error) {
			if n < 0 {
				return 0, errors.New("negative input")
			}
			return n * n, nil
		})
	fmt.Println(err)

	empty, err := ParallelMap(ctx, 8, []int{}, func(_ context.Context, n int) (int, error) { return n, nil })
	fmt.Println(len(empty), err)
}
```

Output:

```text
[A B C D E] <nil>
negative input
0 <nil>
```

Design decisions you can reuse:

- `min(workers, len(inputs))` (Go 1.21 built-in `min`) never starts idle workers, and handles `len(inputs) == 0`.
- `context.WithCancelCause` (Go 1.20+) stores the **first** error as the cause; later `cancel(err)` calls are ignored.
- After an error the workers keep receiving (but skipping) so the feeder never blocks, and the feeder also stops on `ctx.Done()`.
- The function `fn` receives `ctx`, so long operations inside it can stop early too.

### 3.5 Choosing the number of workers

| Work type | Good starting point | Why |
| --- | --- | --- |
| CPU-bound (hashing, compression, parsing) | `runtime.GOMAXPROCS(0)` (number of usable CPUs) | More workers than cores only add switching. |
| I/O-bound (HTTP calls, DB queries, disk) | 10–100, then measure | Workers mostly wait; the limit is the remote side (connection pool size, API quota). |
| Mixed | Separate pools per stage | A pipeline of pools, each sized for its own bottleneck. |

`runtime.GOMAXPROCS(0)` reads the value without changing it. Since Go 1.25 it also respects container CPU limits (cgroups) on Linux.

### 3.6 Panics in workers

A panic that is not recovered **in the goroutine where it happens** crashes the entire program, even if `main` has a `recover`. If jobs run code you do not fully trust (plugins, user templates, a parser fed with user input), recover inside the worker and convert the panic to an error:

```go
// A panic in ONE worker goroutine crashes the WHOLE program,
// so workers that run untrusted or risky code recover and report.
package main

import (
	"fmt"
	"sync"
)

type result struct {
	job int
	val int
	err error
}

// safe runs f and turns a panic into an error.
func safe(job int, f func(int) int) (r result) {
	defer func() {
		if p := recover(); p != nil {
			r = result{job: job, err: fmt.Errorf("job %d panicked: %v", job, p)}
		}
	}()
	return result{job: job, val: f(job)}
}

func main() {
	risky := func(n int) int { return 100 / (n - 3) } // n == 3 divides by zero

	jobs := make(chan int)
	results := make(chan result)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for j := range jobs {
				results <- safe(j, risky)
			}
		})
	}
	go func() {
		for j := 1; j <= 5; j++ {
			jobs <- j
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()

	byJob := make([]result, 6)
	for r := range results {
		byJob[r.job] = r
	}
	for _, r := range byJob[1:] {
		if r.err != nil {
			fmt.Println("error:", r.err)
			continue
		}
		fmt.Printf("job %d = %d\n", r.job, r.val)
	}
}
```

Output:

```text
job 1 = -50
job 2 = -100
error: job 3 panicked: runtime error: integer divide by zero
job 4 = 100
job 5 = 50
```

Do not recover everything by reflex. A panic usually means a bug; hiding it can leave shared state half-updated. Recover at a clear boundary (one job), log it with the stack (`debug.Stack()`), and fail that job only.

### 3.7 Worker pool edge cases

| Case | What happens / what to do |
| --- | --- |
| Forgetting `close(jobs)` | Workers never exit; `wg.Wait()` blocks forever; "all goroutines are asleep - deadlock!" if nothing else runs. |
| Closing `jobs` twice, or from a worker | Panic. Only the producer closes it, once. |
| `wg.Add(1)` inside the goroutine | `Wait` can run before `Add` and return early. Call `Add` before `go`, or use `wg.Go` (Go 1.25+). |
| Workers capturing a loop variable | Safe since Go 1.22 (each iteration has its own variable). Before 1.22, `for w := 1; w <= n; w++ { go func(){ use(w) }() }` saw the final value. |
| Pool with 0 workers | Nobody reads `jobs`; the producer blocks forever. Validate the count. |
| Results bigger than memory | Do not collect into a slice; stream them to the next stage or to disk. |
| A job needs a timeout | Pass a per-job `context.WithTimeout(ctx, d)` and `defer cancel()` inside the worker loop body. |

---

## 4. Semaphores

### 4.1 The idea

A **semaphore** holds a number of **permits**. `Acquire` takes one (waiting if none are left) and `Release` gives it back. A semaphore with N permits lets at most N goroutines into a section of code at once.

Compared with a worker pool:

| | Worker pool | Semaphore |
| --- | --- | --- |
| Goroutines | N long-lived workers | One per task (cheap), at most N inside the limited part |
| Limits | The whole job | Only the part between Acquire and Release |
| Good when | Tasks arrive as a stream on a channel | You already have a loop or a handler and just want "not more than N at once" |

### 4.2 A buffered channel is a semaphore

A channel with capacity N can hold N values. Sending a value is "acquire" (it blocks when full); receiving one is "release".

```go
// A counting semaphore built from a buffered channel.
// One goroutine per task, but at most 3 run the critical part at once.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	sem := make(chan struct{}, 3) // capacity = max concurrency

	var inFlight, peak atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			sem <- struct{}{}        // acquire: blocks while 3 are inside
			defer func() { <-sem }() // release

			n := inFlight.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond) // the limited work, e.g. an API call
			inFlight.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("peak concurrency:", peak.Load())
	fmt.Println("free slots at the end:", cap(sem)-len(sem))
}
```

Output:

```text
peak concurrency: 3
free slots at the end: 3
```

Use `chan struct{}`: `struct{}` takes zero bytes, so the channel only counts.

Where to acquire matters. Acquiring **inside** the goroutine (as above) still creates all 10 goroutines up front, most of them waiting. That is fine for 10 or 10,000. For millions of items, acquire **before** `go` in the loop, so the loop itself waits and only N goroutines exist (section 4.4 does this).

### 4.3 A semaphore type with timeouts and `TryAcquire`

```go
// A small Semaphore type with context-aware and non-blocking acquire.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Semaphore struct{ slots chan struct{} }

func NewSemaphore(n int) *Semaphore {
	if n <= 0 {
		panic("semaphore size must be positive") // size 0 would block forever
	}
	return &Semaphore{slots: make(chan struct{}, n)}
}

// Acquire waits for a slot or for ctx to be done.
func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TryAcquire takes a slot only if one is free right now.
func (s *Semaphore) TryAcquire() bool {
	select {
	case s.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

// Release gives a slot back. Releasing more than you acquired is a bug.
func (s *Semaphore) Release() {
	select {
	case <-s.slots:
	default:
		panic("semaphore: release without acquire")
	}
}

func main() {
	s := NewSemaphore(2)

	fmt.Println("try 1:", s.TryAcquire())
	fmt.Println("try 2:", s.TryAcquire())
	fmt.Println("try 3:", s.TryAcquire()) // full

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := s.Acquire(ctx)
	fmt.Println("acquire with timeout:", err, errors.Is(err, context.DeadlineExceeded))

	s.Release()
	fmt.Println("after one release:", s.Acquire(context.Background()))

	s.Release()
	s.Release()
	defer func() { fmt.Println("recovered:", recover()) }()
	s.Release() // one too many
}
```

Output:

```text
try 1: true
try 2: true
try 3: false
acquire with timeout: context deadline exceeded true
after one release: <nil>
recovered: semaphore: release without acquire
```

- `Acquire(ctx)` respects deadlines and cancellation: a request handler should not wait for a permit longer than its own deadline.
- `TryAcquire` never blocks. Use it for "if busy, reject or degrade" (return HTTP 503, serve from cache).
- `Release` without a matching `Acquire` is a bug. Here it panics loudly instead of silently raising the limit.
- Always release with `defer` right after a successful acquire, so an early `return` or a panic does not lose a permit. A lost permit lowers the limit permanently; lose them all and everything blocks.

### 4.4 Weighted semaphores: `golang.org/x/sync/semaphore`

Sometimes tasks have different **sizes**: a 60 MB file should take more of the memory budget than a 10 MB file. `semaphore.Weighted` lets each `Acquire` take `n` units:

```go
// golang.org/x/sync/semaphore: a WEIGHTED semaphore. Each task can
// take a different number of units, e.g. megabytes of memory.
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

func main() {
	const budgetMB = 100
	sem := semaphore.NewWeighted(budgetMB)
	ctx := context.Background()

	files := []struct {
		name string
		mb   int64
	}{{"a.csv", 60}, {"b.csv", 30}, {"c.csv", 50}, {"d.csv", 10}}

	start := time.Now()
	var wg sync.WaitGroup
	for _, f := range files {
		// Acquire in the loop (not in the goroutine): this also stops us from
		// starting goroutines faster than the budget allows.
		if err := sem.Acquire(ctx, f.mb); err != nil {
			fmt.Println("acquire:", err)
			break
		}
		fmt.Printf("start %s (%dMB) at %v\n", f.name, f.mb, time.Since(start).Round(30*time.Millisecond))
		wg.Go(func() {
			defer sem.Release(f.mb)
			time.Sleep(30 * time.Millisecond) // "load" the file
		})
	}
	wg.Wait()

	fmt.Println("TryAcquire(100):", sem.TryAcquire(budgetMB)) // whole budget is free again
	fmt.Println("TryAcquire(1):  ", sem.TryAcquire(1))        // nothing left
	sem.Release(budgetMB)

	// Asking for MORE than the total can never succeed: it waits until ctx ends.
	tctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	fmt.Println("Acquire(150):", sem.Acquire(tctx, 150))
}
```

Output (times are approximate):

```text
start a.csv (60MB) at 0s
start b.csv (30MB) at 0s
start c.csv (50MB) at 30ms
start d.csv (10MB) at 30ms
TryAcquire(100): true
TryAcquire(1):   false
Acquire(150): context deadline exceeded
```

`a` (60) and `b` (30) fit in the 100 MB budget together. `c` (50) does not fit (90 + 50 > 100), so the loop waits until `a` releases its 60 MB at about 30 ms. Then `c` and `d` start (30 + 50 + 10 = 90). Note that `d` would have fit at time 0, but the loop acquires in order and was blocked on `c`. The semaphore itself is also **FIFO** for goroutines waiting at the same time: a big request at the head of the queue blocks smaller ones behind it, even if they would fit. That fairness stops big requests from starving forever, at the cost of some idle capacity.

| `semaphore.Weighted` method | Behaviour |
| --- | --- |
| `NewWeighted(n int64)` | Total capacity `n`. |
| `Acquire(ctx, n) error` | Waits for `n` units, or returns `ctx.Err()`. If `n` > capacity it can **never** succeed and waits until `ctx` is done. |
| `TryAcquire(n) bool` | Takes `n` units only if available right now **and** nobody is waiting. |
| `Release(n)` | Gives `n` back. Releasing more than held **panics** with `semaphore: released more than held`. |

### 4.5 Other ways to limit concurrency

| Tool | Use when |
| --- | --- |
| `chan struct{}` with capacity N | Simple, no dependency, one permit per task. |
| `semaphore.Weighted` | Tasks have different costs, or you want FIFO fairness and `ctx` support built in. |
| `errgroup.Group.SetLimit(n)` | You also want error collection and cancellation (section 3.3). |
| `http.Transport.MaxConnsPerHost`, `sql.DB.SetMaxOpenConns` | The library already has its own limit: configure it instead of wrapping calls. |

A `sync.Mutex` behaves like a semaphore with one permit. Use a mutex to **protect data** (one goroutine at a time touches it) and a semaphore to **limit how many** goroutines do something at once.

### 4.6 Semaphore edge cases

| Case | What happens |
| --- | --- |
| Capacity 0 (`make(chan struct{}, 0)`) | The first `Acquire` blocks forever (an unbuffered send with no receiver). Validate N > 0. |
| Forgetting `Release` on an error path | Permit lost forever. Use `defer`. |
| Acquire in one goroutine, release in another | Allowed (unlike a mutex there is no owner), but easy to get wrong. Keep them in the same function when you can. |
| Nested acquire of the same semaphore | Can deadlock: N goroutines each hold one permit and wait for a second. Acquire all you need at once (`Acquire(ctx, 2)` on a weighted semaphore). |
| Waiting longer than the request deadline | Use `Acquire(ctx)`, never a plain blocking send in request code. |

---

## 5. Rate limiting

### 5.1 Rate vs concurrency

These are different limits and are easy to mix up:

| Limit | Question it answers | Tool |
| --- | --- | --- |
| **Concurrency** limit | How many at the **same time**? | Worker pool, semaphore |
| **Rate** limit | How many per **second** (or minute)? | Ticker, token bucket (`golang.org/x/time/rate`) |

An API that allows "10 requests per second" does not care whether you send them one by one or 10 in parallel. A database that allows "20 connections" does not care how many queries per second you send over them. Real clients often need both.

### 5.2 The simplest limiter: a ticker

```go
// The simplest rate limiter: one request per tick.
package main

import (
	"fmt"
	"time"
)

func main() {
	requests := []string{"r1", "r2", "r3", "r4", "r5"}

	tick := time.NewTicker(100 * time.Millisecond) // 10 requests per second
	defer tick.Stop()                              // release the ticker when done

	start := time.Now()
	for _, r := range requests {
		<-tick.C // wait for the next tick before each request
		fmt.Println(r, "at", time.Since(start).Round(50*time.Millisecond))
	}
}
```

Output (times are approximate):

```text
r1 at 100ms
r2 at 200ms
r3 at 300ms
r4 at 400ms
r5 at 500ms
```

`time.NewTicker(d)` sends the current time on `tick.C` every `d`. Waiting for a tick before each request spaces them out evenly.

Facts about tickers:

- The first tick arrives **after** `d`, not immediately.
- If the receiver is slow, ticks are **dropped**, not queued: the channel holds at most one pending tick. You never get a burst of catch-up ticks.
- Call `Stop()` when you are done. Since Go 1.23, an unreferenced ticker is garbage-collected even without `Stop`, and timer channels are unbuffered (so `Reset`/`Stop` never leave a stale value). Go 1.27 made that behaviour permanent: the old `asynctimerchan` GODEBUG setting is gone. Calling `Stop` is still the clear, portable habit.
- `time.Tick(d)` returns just the channel; convenient in `main` or a loop that runs for the whole program, since you cannot stop it.

A plain ticker allows **no bursts**: even after an idle minute, the next request still waits for the next tick.

### 5.3 Allowing bursts: a hand-made token bucket

The **token bucket** algorithm: a bucket holds up to `b` tokens; tokens are added at rate `r`; each request takes one token and waits if there is none. A full bucket allows a burst of `b` requests at once, and the long-term average stays at `r`.

```go
// A bursty limiter: allow a burst of 3 right away, then 1 per 100ms.
// This is a hand-made token bucket.
package main

import (
	"fmt"
	"time"
)

func main() {
	tokens := make(chan struct{}, 3) // bucket size = burst
	for range cap(tokens) {
		tokens <- struct{}{} // start full
	}

	stop := make(chan struct{})
	defer close(stop)
	go func() { // refill one token per tick, never more than the bucket holds
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				select {
				case tokens <- struct{}{}:
				default: // bucket full: drop the token
				}
			case <-stop:
				return
			}
		}
	}()

	start := time.Now()
	for i := 1; i <= 6; i++ {
		<-tokens // take a token
		fmt.Printf("request %d at %v\n", i, time.Since(start).Round(50*time.Millisecond))
	}
}
```

Output (times are approximate):

```text
request 1 at 0s
request 2 at 0s
request 3 at 0s
request 4 at 100ms
request 5 at 200ms
request 6 at 300ms
```

The first three requests use the tokens the bucket started with; after that, requests proceed at one per 100 ms.

### 5.4 The real thing: `golang.org/x/time/rate`

You will rarely hand-roll a limiter. `golang.org/x/time/rate` is a correct, efficient token bucket that does not need a goroutine or a ticker (it computes how many tokens have accumulated from the elapsed time):

```go
// golang.org/x/time/rate: a production-ready token bucket.
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	// 10 events per second (one token every 100ms), bucket holds 3.
	lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 3)
	fmt.Println("limit:", lim.Limit(), "per second, burst:", lim.Burst())

	// 1. Allow: never waits. Good for "reject when busy" (HTTP 429).
	for i := 1; i <= 5; i++ {
		fmt.Printf("Allow #%d: %v\n", i, lim.Allow())
	}

	// 2. Wait: blocks until a token is available (or ctx ends).
	ctx := context.Background()
	start := time.Now()
	for i := 1; i <= 3; i++ {
		if err := lim.Wait(ctx); err != nil {
			fmt.Println("wait:", err)
			return
		}
		fmt.Printf("Wait #%d done at %v\n", i, time.Since(start).Round(50*time.Millisecond))
	}

	// 3. Reserve: take a token now, and learn how long you must wait for it.
	r := lim.Reserve()
	fmt.Println("Reserve OK:", r.OK(), "delay:", r.Delay().Round(50*time.Millisecond))
	r.Cancel() // changed our mind: give the token back

	// 4. Edge cases.
	fmt.Println("WaitN(5) with burst 3:", lim.WaitN(ctx, 5)) // can never succeed

	short, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	lim2 := rate.NewLimiter(1, 1) // 1 per second
	lim2.Allow()                  // use the only token
	fmt.Println("Wait with a 10ms deadline:", lim2.Wait(short))

	unlimited := rate.NewLimiter(rate.Inf, 0) // Inf ignores burst: everything allowed
	fmt.Println("Inf allows:", unlimited.Allow(), unlimited.AllowN(time.Now(), 1_000_000))

	blocked := rate.NewLimiter(10, 0) // burst 0 with a finite rate: nothing ever allowed
	fmt.Println("burst 0 allows:", blocked.Allow())
}
```

Output (times are approximate):

```text
limit: 10 per second, burst: 3
Allow #1: true
Allow #2: true
Allow #3: true
Allow #4: false
Allow #5: false
Wait #1 done at 100ms
Wait #2 done at 200ms
Wait #3 done at 300ms
Reserve OK: true delay: 100ms
WaitN(5) with burst 3: rate: Wait(n=5) exceeds limiter's burst 3
Wait with a 10ms deadline: rate: Wait(n=1) would exceed context deadline
Inf allows: true true
burst 0 allows: false
```

The three ways to use a `rate.Limiter`:

| Method | Blocks? | Use it to... |
| --- | --- | --- |
| `Allow()` / `AllowN(t, n)` | Never | Reject or drop when over the limit (HTTP 429, sampling logs). |
| `Wait(ctx)` / `WaitN(ctx, n)` | Yes, until a token is ready or `ctx` ends | Slow yourself down (a client calling a rate-limited API, a crawler). |
| `Reserve()` / `ReserveN(t, n)` | No; tells you how long to wait | Schedule work yourself; `Cancel()` returns the tokens if you change your mind. |

Other useful pieces: `rate.Every(interval)` converts "one per interval" to a `Limit`; `rate.Limit(10)` is 10 per second; `rate.Inf` means no limit; `SetLimit` and `SetBurst` change a live limiter (for example when the server sends a new quota); `Tokens()` shows how many are available now.

Edge cases from the output:

- `WaitN` with `n` larger than the burst returns an error immediately: the bucket can never hold that many tokens.
- `Wait` returns an error **right away** when it can tell the wait would pass the context deadline. It does not sleep until the deadline first.
- `rate.Inf` allows everything, whatever the burst.
- A finite rate with burst 0 allows **nothing**: the bucket can hold zero tokens.

### 5.5 Per-client limits and HTTP middleware

A server usually limits **each client** separately, so one noisy client cannot use everyone's quota. Keep one limiter per key in a map:

```go
// A per-client rate limiter used as HTTP middleware.
// Each client (here: an API key header) gets its own token bucket.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type client struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

type PerKeyLimiter struct {
	mu      sync.Mutex
	clients map[string]*client
	r       rate.Limit
	burst   int
}

func NewPerKeyLimiter(r rate.Limit, burst int) *PerKeyLimiter {
	return &PerKeyLimiter{clients: map[string]*client{}, r: r, burst: burst}
}

func (p *PerKeyLimiter) get(key string) *rate.Limiter {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, ok := p.clients[key]
	if !ok {
		c = &client{lim: rate.NewLimiter(p.r, p.burst)}
		p.clients[key] = c
	}
	c.lastSeen = time.Now()
	return c.lim
}

// Cleanup forgets clients idle for longer than maxIdle, so the map
// does not grow forever. Call it from a background ticker.
func (p *PerKeyLimiter) Cleanup(maxIdle time.Duration) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	removed := 0
	for k, c := range p.clients {
		if time.Since(c.lastSeen) > maxIdle {
			delete(p.clients, k) // deleting while ranging is allowed
			removed++
		}
	}
	return removed
}

func (p *PerKeyLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.RemoteAddr // fall back to the client address
		}
		if !p.get(key).Allow() {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	lim := NewPerKeyLimiter(1, 2) // 1 req/s per client, burst 2
	h := lim.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))

	call := func(key string) int {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-API-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := 1; i <= 3; i++ {
		fmt.Printf("alice #%d -> %d\n", i, call("alice"))
	}
	fmt.Printf("bob   #1 -> %d (a separate bucket)\n", call("bob"))

	time.Sleep(20 * time.Millisecond)
	fmt.Println("removed idle clients:", lim.Cleanup(10*time.Millisecond))
}
```

Output:

```text
alice #1 -> 200
alice #2 -> 200
alice #3 -> 429
bob   #1 -> 200 (a separate bucket)
removed idle clients: 2
```

Production notes:

- The map needs a mutex (handlers run concurrently) and a **cleanup** loop, or it grows with every client ever seen. Run `Cleanup` from a goroutine with a `time.Ticker`.
- Reply `429 Too Many Requests`, ideally with a `Retry-After` header.
- Choose the key carefully. `r.RemoteAddr` includes the port and, behind a proxy or load balancer, is the proxy's address. Use an authenticated user ID or API key when you can. Only trust `X-Forwarded-For` if your own proxy sets it.
- A per-process limiter only limits **that** process. With 5 replicas behind a load balancer, each one allows the full rate. For a global limit you need a shared store (Redis and similar) or limits at the gateway.

### 5.6 Rate limiting algorithms

| Algorithm | How it works | Bursts | Notes |
| --- | --- | --- | --- |
| Fixed window | Count requests per clock minute; reset at :00 | Up to 2x the limit at a window edge | Simplest; used for quotas ("1000 per day"). |
| Sliding log | Keep a timestamp per request, count those in the last minute | No | Exact but memory grows with the rate. |
| Sliding window counter | Weighted mix of current and previous window counts | Small | Good approximation, cheap. |
| **Token bucket** | Tokens refill at rate r up to b | Up to b | `x/time/rate`. The default choice. |
| Leaky bucket | Queue drained at a fixed rate | No (smooths output) | Like a ticker with a queue. |

### 5.7 Rate limiting edge cases

| Case | What to do |
| --- | --- |
| Creating a new limiter per request | It always starts full, so it limits nothing. Create it once and share it (a `*rate.Limiter` is safe for concurrent use). |
| Waiting without a deadline in a request handler | Use `Wait(r.Context())` so a client that disconnects stops waiting. |
| Clock jumps | `x/time/rate` uses `time.Now()`, which uses the monotonic clock for durations, so wall-clock changes do not break it. |
| The remote API returns 429 anyway | Back off and retry with exponential backoff and jitter; also respect `Retry-After`. |
| Limiting bytes, not requests | `WaitN(ctx, len(chunk))`, with a burst at least as large as the biggest chunk. |

---

## 6. Pub/sub

### 6.1 The idea

In **publish/subscribe**, publishers send messages to a **broker**, and the broker delivers a copy of each message to **every** subscriber. Publishers do not know who is listening. This is a broadcast, unlike fan-out where each value goes to one receiver.

```text
                          ┌──▶ subscriber A (its own channel)
publisher ──▶  broker  ───┼──▶ subscriber B (its own channel)
publisher ──▶           ──┘──▶ subscriber C (its own channel)
```

Typical uses inside one process: notifying caches to invalidate, pushing events to websocket clients, decoupling modules ("order paid" triggers email, analytics and shipping). Between processes you would use a message system (NATS, Kafka, Redis, Google Pub/Sub); the questions about slow consumers are the same.

A single Go channel cannot broadcast: each value is received once. So a broker keeps **one channel per subscriber** and sends each message to each of them.

### 6.2 A generic broker

```go
// A small, generic, in-process publish/subscribe broker.
package main

import (
	"fmt"
	"sync"
)

type Broker[T any] struct {
	mu     sync.RWMutex
	subs   map[chan T]struct{}
	closed bool
}

func NewBroker[T any]() *Broker[T] {
	return &Broker[T]{subs: map[chan T]struct{}{}}
}

// Subscribe returns a receive-only channel and a function to unsubscribe.
// buf is how many messages may queue up for a slow subscriber.
func (b *Broker[T]) Subscribe(buf int) (<-chan T, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan T, buf)
	if b.closed {
		close(ch) // subscribing to a closed broker: an already-closed channel
		return ch, func() {}
	}
	b.subs[ch] = struct{}{}

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() { // safe to call many times
			b.mu.Lock()
			defer b.mu.Unlock()
			if _, ok := b.subs[ch]; ok {
				delete(b.subs, ch)
				close(ch) // under the lock: Publish can never send on a closed channel
			}
		})
	}
	return ch, unsubscribe
}

// Publish delivers msg to every subscriber without ever blocking.
// A subscriber whose buffer is full misses the message.
// It returns how many subscribers received it.
func (b *Broker[T]) Publish(msg T) (delivered int) {
	b.mu.RLock() // many publishers may run at once
	defer b.mu.RUnlock()
	for ch := range b.subs {
		select {
		case ch <- msg:
			delivered++
		default: // slow subscriber: drop instead of blocking everyone
		}
	}
	return delivered
}

// Close closes every subscriber channel. Later Publish calls do nothing.
func (b *Broker[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for ch := range b.subs {
		close(ch)
		delete(b.subs, ch)
	}
}

func main() {
	b := NewBroker[string]()

	news, _ := b.Subscribe(10)
	audit, stopAudit := b.Subscribe(10)

	var newsGot []string
	var wg sync.WaitGroup
	wg.Go(func() {
		for m := range news { // ends when the broker closes the channel
			newsGot = append(newsGot, m)
		}
	})

	fmt.Println("delivered to", b.Publish("hello"))
	fmt.Println("delivered to", b.Publish("world"))

	stopAudit()
	stopAudit() // second call is harmless
	fmt.Println("delivered to", b.Publish("after unsubscribe"))

	for m := range audit { // buffered messages are still readable after close
		fmt.Println("audit got:", m)
	}

	b.Close()
	wg.Wait()
	fmt.Println("news  got:", newsGot)
	fmt.Println("delivered to", b.Publish("after close"))
	late, _ := b.Subscribe(1)
	_, ok := <-late
	fmt.Println("late subscriber channel open:", ok)
}
```

Output:

```text
delivered to 2
delivered to 2
delivered to 1
audit got: hello
audit got: world
news  got: [hello world after unsubscribe]
delivered to 0
late subscriber channel open: false
```

The design decisions, each of which prevents a real bug:

| Decision | Bug it prevents |
| --- | --- |
| Each subscriber gets its own **buffered** channel | A brief pause in one subscriber does not block the publisher. |
| `Publish` uses `select` with `default` | A stuck subscriber can never block the publisher (or all other subscribers). The cost: it **misses** messages. |
| Close a subscriber's channel **while holding the lock**, and remove it from the map first | `Publish` holds the read lock while sending, so it can never send on a channel that is being closed (that would panic). |
| `unsubscribe` wrapped in `sync.Once` | Calling it twice does not close the channel twice (panic). |
| Return `<-chan T` | Subscribers cannot close or send on their channel by mistake. |
| `Close` closes every channel | Subscribers' `range` loops end; nobody leaks. |
| `Publish` takes an `RLock` | Many publishers can run at once; only (un)subscribe needs the write lock. |

### 6.3 Slow subscribers: pick a policy

Every pub/sub system must decide what happens when a subscriber cannot keep up. There is no free answer; each policy loses something:

```go
// What to do when a subscriber is slow: four policies side by side.
// The subscriber never reads; its buffer holds 2; we publish 1..5.
package main

import (
	"fmt"
	"time"
)

// dropNewest: keep what is queued, lose the new message.
func dropNewest(ch chan int, v int) {
	select {
	case ch <- v:
	default:
	}
}

// dropOldest: make room by throwing away the oldest queued message.
// Only safe with a single publisher per channel (two publishers could
// race between the receive and the send).
func dropOldest(ch chan int, v int) {
	for {
		select {
		case ch <- v:
			return
		default:
			select {
			case <-ch: // discard oldest
			default:
			}
		}
	}
}

// blockWithTimeout: wait a little, then give up on this message.
func blockWithTimeout(ch chan int, v int) bool {
	t := time.NewTimer(10 * time.Millisecond)
	defer t.Stop()
	select {
	case ch <- v:
		return true
	case <-t.C:
		return false
	}
}

func drain(ch chan int) []int {
	var got []int
	for {
		select {
		case v := <-ch:
			got = append(got, v)
		default:
			return got
		}
	}
}

func main() {
	a := make(chan int, 2)
	for v := 1; v <= 5; v++ {
		dropNewest(a, v)
	}
	fmt.Println("drop newest:", drain(a))

	b := make(chan int, 2)
	for v := 1; v <= 5; v++ {
		dropOldest(b, v)
	}
	fmt.Println("drop oldest:", drain(b))

	c := make(chan int, 2)
	timeouts := 0
	for v := 1; v <= 5; v++ {
		if !blockWithTimeout(c, v) {
			timeouts++
		}
	}
	fmt.Println("timeout:    ", drain(c), "timed out:", timeouts)

	// Disconnect: after the first miss, the broker drops the subscriber
	// (closes its channel) and the subscriber must resubscribe.
	d := make(chan int, 2)
	connected := true
	for v := 1; v <= 5 && connected; v++ {
		select {
		case d <- v:
		default:
			close(d)
			connected = false
		}
	}
	var got []int
	for v := range d {
		got = append(got, v)
	}
	fmt.Println("disconnect: ", got, "connected:", connected)
}
```

Output:

```text
drop newest: [1 2]
drop oldest: [4 5]
timeout:     [1 2] timed out: 3
disconnect:  [1 2] connected: false
```

| Policy | Keeps | Loses | Good for |
| --- | --- | --- | --- |
| Block | Every message | Publisher speed: one slow subscriber stalls everyone | Small, trusted, in-process subscribers |
| Drop newest | The oldest queued messages | New messages | Metrics, logs, best-effort events |
| Drop oldest | The newest messages | Old ones | Latest-state updates (prices, positions, progress) |
| Block with timeout | Messages up to the timeout | Publisher speed (bounded) and some messages | A compromise |
| Disconnect | Publisher speed and honesty: the subscriber **knows** it missed data | The subscriber's connection | Websockets, clients that can resync from a snapshot |

### 6.4 Topics

Real brokers route by **topic** so subscribers only get what they asked for:

```go
// Topic-based pub/sub: subscribers choose which topics they want.
package main

import (
	"fmt"
	"slices"
	"sync"
)

type Message struct {
	Topic string
	Body  string
}

type TopicBroker struct {
	mu     sync.RWMutex
	topics map[string]map[chan Message]struct{}
}

func NewTopicBroker() *TopicBroker {
	return &TopicBroker{topics: map[string]map[chan Message]struct{}{}}
}

// Subscribe to one or more topics with a single channel.
func (b *TopicBroker) Subscribe(buf int, topics ...string) (<-chan Message, func()) {
	ch := make(chan Message, buf)
	b.mu.Lock()
	for _, t := range topics {
		if b.topics[t] == nil {
			b.topics[t] = map[chan Message]struct{}{}
		}
		b.topics[t][ch] = struct{}{}
	}
	b.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			for _, t := range topics {
				delete(b.topics[t], ch)
				if len(b.topics[t]) == 0 {
					delete(b.topics, t) // do not keep empty topics around
				}
			}
			close(ch)
		})
	}
}

func (b *TopicBroker) Publish(topic, body string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for ch := range b.topics[topic] { // nil map for an unknown topic: zero iterations
		select {
		case ch <- Message{topic, body}:
			n++
		default:
		}
	}
	return n
}

func (b *TopicBroker) Topics() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	names := make([]string, 0, len(b.topics))
	for t := range b.topics {
		names = append(names, t)
	}
	slices.Sort(names)
	return names
}

func main() {
	b := NewTopicBroker()
	orders, stopOrders := b.Subscribe(8, "order.created", "order.paid")
	emails, stopEmails := b.Subscribe(8, "user.signup", "order.paid")

	fmt.Println("topics:", b.Topics())
	fmt.Println("order.created ->", b.Publish("order.created", "#1"))
	fmt.Println("order.paid    ->", b.Publish("order.paid", "#1"))
	fmt.Println("user.signup   ->", b.Publish("user.signup", "ana"))
	fmt.Println("unknown       ->", b.Publish("nobody.listens", "?"))

	stopOrders()
	stopEmails()
	for m := range orders {
		fmt.Println("orders:", m.Topic, m.Body)
	}
	for m := range emails {
		fmt.Println("emails:", m.Topic, m.Body)
	}
	fmt.Println("topics after unsubscribe:", b.Topics())
}
```

Output:

```text
topics: [order.created order.paid user.signup]
order.created -> 1
order.paid    -> 2
user.signup   -> 1
unknown       -> 0
orders: order.created #1
orders: order.paid #1
emails: order.paid #1
emails: user.signup ana
topics after unsubscribe: []
```

Ranging over a `nil` map (an unknown topic) runs zero times, so `Publish` to a topic with no subscribers needs no special case. Empty topics are deleted on unsubscribe so the map does not grow forever.

### 6.5 The same broker without locks: one owner goroutine

Instead of a mutex, one goroutine can own the subscriber set, and all other goroutines talk to it through channels. Go folks call this "share memory by communicating"; elsewhere it is called the *actor* pattern.

```go
// The same broker without a mutex: ONE goroutine owns the subscriber
// set, and everyone else talks to it through channels ("share memory
// by communicating").
package main

import (
	"context"
	"fmt"
	"sync"
)

type Broker struct {
	subCh   chan chan string
	unsubCh chan chan string
	pubCh   chan string
	done    chan struct{}
}

func NewBroker(ctx context.Context) *Broker {
	b := &Broker{
		subCh:   make(chan chan string),
		unsubCh: make(chan chan string),
		pubCh:   make(chan string),
		done:    make(chan struct{}),
	}
	go b.loop(ctx)
	return b
}

func (b *Broker) loop(ctx context.Context) {
	defer close(b.done)
	subs := map[chan string]struct{}{} // only this goroutine touches subs
	for {
		select {
		case ch := <-b.subCh:
			subs[ch] = struct{}{}
		case ch := <-b.unsubCh:
			if _, ok := subs[ch]; ok {
				delete(subs, ch)
				close(ch)
			}
		case msg := <-b.pubCh:
			for ch := range subs {
				select {
				case ch <- msg:
				default: // slow subscriber: drop
				}
			}
		case <-ctx.Done():
			for ch := range subs {
				close(ch)
			}
			return
		}
	}
}

// Each method also watches b.done, so it never blocks after the loop exits.
func (b *Broker) Subscribe() chan string {
	ch := make(chan string, 4)
	select {
	case b.subCh <- ch:
	case <-b.done:
		close(ch)
	}
	return ch
}

func (b *Broker) Unsubscribe(ch chan string) {
	select {
	case b.unsubCh <- ch:
	case <-b.done:
	}
}

func (b *Broker) Publish(msg string) {
	select {
	case b.pubCh <- msg:
	case <-b.done:
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	b := NewBroker(ctx)

	s1, s2 := b.Subscribe(), b.Subscribe()
	counts := make([]int, 2)
	var wg sync.WaitGroup
	for i, ch := range []chan string{s1, s2} {
		wg.Go(func() {
			for range ch { // ends when the broker closes ch
				counts[i]++
			}
		})
	}

	b.Publish("a")
	b.Publish("b")
	b.Unsubscribe(s2) // s2 stops here
	b.Publish("c")

	cancel() // stop the broker: it closes the remaining subscriber channels
	wg.Wait()
	<-b.done
	fmt.Println("s1 received", counts[0], "messages")
	fmt.Println("s2 received", counts[1], "messages")

	b.Publish("ignored") // does not block after shutdown
	fmt.Println("broker stopped")
}
```

Output:

```text
s1 received 3 messages
s2 received 2 messages
broker stopped
```

| | Mutex broker (6.2) | Owner goroutine (6.5) |
| --- | --- | --- |
| Data races | Impossible if every access holds the lock | Impossible: only one goroutine touches the map |
| Speed | Faster (no channel round-trip per operation) | Every call is a channel send plus a context switch |
| Shutdown | Explicit `Close` | `ctx` cancel; every method must also watch `done` so it never blocks after the loop exits |
| Readability | Familiar | Event-loop style; easy to add timers and periodic work to the `select` |

Both are fine. A mutex is usually simpler for a small broker; the owner goroutine shines when the state machine has many events.

### 6.6 Pub/sub edge cases

| Case | What happens / what to do |
| --- | --- |
| Publish after `Close` | Must not panic. Track a `closed` flag under the lock. |
| Subscribe after `Close` | Return an already-closed channel so the subscriber's `range` ends at once. |
| Unsubscribe twice | Must not close twice. `sync.Once` or check the map first. |
| A subscriber that never unsubscribes and never reads | Its buffer fills; with drop policies it silently misses everything. Expose a "dropped" counter so you can see it. |
| Message is a pointer, map or slice | All subscribers share it. Treat messages as **immutable**, or send copies. |
| Ordering | Each subscriber sees one publisher's messages in publish order. Messages from different publishers interleave arbitrarily. |
| Deliver to subscribers in parallel? | Tempting (`go` per subscriber) but it breaks ordering and can create unbounded goroutines. Buffered channels per subscriber are the usual answer. |
| Wait for subscribers to finish on shutdown | Close their channels, then wait on a WaitGroup that the subscriber goroutines are part of. |

`sync.Cond.Broadcast` can also wake many waiters, but it carries no data and is easy to misuse. A channel per subscriber (or closing a channel to signal "something changed") is almost always clearer.

---

## 7. Graceful shutdown

### 7.1 The idea

When a program is asked to stop (Ctrl+C, `kill`, a Kubernetes rolling update, a systemd restart), a **graceful** shutdown:

1. stops taking **new** work (close the listener, stop reading the queue),
2. lets work **in progress** finish (in-flight requests, current jobs),
3. flushes and closes resources (buffers, files, database connections, telemetry),
4. exits, within a **deadline** (after which it stops waiting and exits anyway).

Without it, a deploy cuts requests in half, loses buffered log lines and leaves half-written files.

Signals you will meet:

| Signal | Sent by | Can be caught? |
| --- | --- | --- |
| `SIGINT` (`os.Interrupt`) | Ctrl+C in a terminal | Yes |
| `SIGTERM` (`syscall.SIGTERM`) | `kill <pid>`, Docker `stop`, Kubernetes, systemd | Yes |
| `SIGKILL` | `kill -9`, Kubernetes after the grace period (default 30 s) | **No**: the process dies instantly |
| `SIGHUP` | Terminal closed; often used for "reload config" | Yes |

On Windows, only `os.Interrupt` (Ctrl+C / Ctrl+Break) is delivered; `syscall.SIGTERM` exists so code compiles, but services are stopped differently.

### 7.2 `signal.NotifyContext`: a signal becomes a canceled context

```go
// Stop a long-running loop cleanly on Ctrl+C (SIGINT) or SIGTERM.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// ctx is canceled when SIGINT or SIGTERM arrives.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // restore default signal behavior when main returns

	fmt.Println("running, press Ctrl+C to stop")
	if err := work(ctx); err != nil {
		fmt.Println("work:", err)
	}
	// Go 1.26+: the cause says WHICH signal stopped us.
	fmt.Println("cause:", context.Cause(ctx))
	fmt.Println("cleanup done, bye")
}

func work(ctx context.Context) error {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for n := 1; ; n++ {
		select {
		case <-tick.C:
			fmt.Println("tick", n)
		case <-ctx.Done():
			fmt.Println("stopping after", n-1, "ticks")
			return ctx.Err()
		}
	}
}
```

Run it and press Ctrl+C after about a third of a second (here the signal is sent with `kill -INT`):

```text
running, press Ctrl+C to stop
tick 1
tick 2
tick 3
stopping after 3 ticks
work: context canceled
cause: interrupt signal received
cleanup done, bye
```

How it works:

- `signal.NotifyContext(parent, sigs...)` (Go 1.16+) returns a context that is canceled when one of the signals arrives. Pass it down to everything that should stop.
- Since **Go 1.26**, the context is canceled with a cause, so `context.Cause(ctx)` tells you which signal arrived (`interrupt signal received`, `terminated signal received`). `ctx.Err()` is still plain `context.Canceled`.
- After `NotifyContext`, Ctrl+C **no longer kills** the program; it only cancels the context. Calling `stop()` unregisters the handler and restores the default behaviour, so a **second** Ctrl+C kills the program immediately. That is exactly what users expect: "first Ctrl+C: clean exit; second Ctrl+C: I really mean it."
- Without any signal handling, Ctrl+C terminates the process at once: deferred functions do **not** run.

The older form, still common:

```go
sigs := make(chan os.Signal, 1) // MUST be buffered: signal delivery does not block
signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
sig := <-sigs
```

`signal.Notify` with an unbuffered channel can miss the signal; `go vet` reports it.

### 7.3 Shutting down an HTTP server

`http.Server.Shutdown(ctx)` closes the listeners (no new connections), closes idle connections, waits for active requests to finish, and returns. If `ctx` expires first it returns the context's error, and you can force the rest closed with `Close()`.

```go
// Graceful shutdown of an HTTP server: stop accepting new connections,
// let in-flight requests finish, then exit.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond) // a request that is "in flight" during shutdown
		fmt.Fprintln(w, "slow request finished")
	})

	srv := &http.Server{
		Addr:              "127.0.0.1:8089",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		// Every request context derives from this one. We do NOT pass the
		// signal ctx here, so a signal does not cancel in-flight requests.
		BaseContext: func(net.Listener) context.Context { return context.Background() },
	}
	srv.RegisterOnShutdown(func() { // e.g. tell websockets / long polls to finish
		log.Println("OnShutdown hook called")
	})

	// 1. Serve in the background. ListenAndServe returns ErrServerClosed
	//    as soon as Shutdown is called: that is the normal case, not an error.
	serveErr := make(chan error, 1)
	go func() {
		log.Println("listening on", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
		close(serveErr)
	}()

	// 2. Wait for a signal OR for the server to fail on its own.
	select {
	case err := <-serveErr:
		log.Fatalf("server failed: %v", err)
	case <-ctx.Done():
		log.Println("shutting down:", context.Cause(ctx))
	}
	stop() // a second Ctrl+C now kills the process immediately

	// 3. Shut down, but never wait forever.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("forced shutdown: %v", err)
		srv.Close() // hard close whatever is left
	}
	log.Println("server stopped cleanly")
}
```

A run: client A starts a slow request, the server gets SIGTERM 0.1 s later, then client B tries to connect.

```text
2026/12/14 16:31:27 listening on 127.0.0.1:8089
2026/12/14 16:31:28 shutting down: terminated signal received
2026/12/14 16:31:28 OnShutdown hook called
[client B] curl exit code 7 (7 = connection refused)
slow request finished
[client A] curl exit code 0
2026/12/14 16:31:28 server stopped cleanly
```

Read the timeline: the server got SIGTERM while A's request was running. It immediately stopped accepting connections (B is refused), but A's request finished normally, and only then did the program exit.

Details that matter:

| Detail | Why |
| --- | --- |
| `ListenAndServe` returns `http.ErrServerClosed` right after `Shutdown` starts | That is not a failure. Check with `errors.Is` and ignore it. Then **wait for `Shutdown` to return** before exiting `main`, or you cut off the requests it is waiting for. |
| Shutdown timeout | Keep it below your platform's kill timeout (Kubernetes `terminationGracePeriodSeconds`, default 30 s), or you get SIGKILLed mid-cleanup anyway. |
| Use a **fresh** context for `Shutdown` | The signal context is already canceled; passing it would make `Shutdown` give up instantly. |
| `BaseContext` | Request contexts derive from it. If you pass the signal context, every in-flight request is canceled the moment the signal arrives, which defeats the purpose. Use a context you cancel only after `Shutdown`'s deadline. |
| `Shutdown` does not wait for hijacked connections (websockets) | Use `RegisterOnShutdown` to tell them to close, and track them yourself. |
| Kubernetes and load balancers | Endpoints are removed asynchronously. Many services sleep a few seconds after SIGTERM (or fail their readiness probe first) before calling `Shutdown`, so the load balancer stops sending traffic. |

### 7.4 Draining a worker pool

The same steps apply to background workers: stop handing out jobs, let the current ones finish, wait with a deadline.

```go
// Graceful shutdown of a worker pool: on a signal, stop taking new jobs,
// finish the jobs already running, and give up after a deadline.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 1; w <= 2; w++ {
		wg.Go(func() {
			for j := range jobs { // exits when jobs is closed
				// A job is never interrupted half way: it runs to the end.
				time.Sleep(300 * time.Millisecond)
				fmt.Printf("worker %d finished job %d\n", w, j)
			}
		})
	}

	// Producer: hand out jobs until a signal arrives.
	next := 1
produce:
	for {
		select {
		case jobs <- next:
			next++
		case <-ctx.Done():
			break produce
		}
	}
	close(jobs) // no new jobs; workers finish what they hold, then return
	fmt.Println("signal received, waiting for running jobs")

	// Wait for the workers, but not longer than 2 seconds.
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		fmt.Println("all workers finished, exiting")
	case <-time.After(2 * time.Second):
		fmt.Println("timed out waiting for workers, exiting anyway")
		os.Exit(1)
	}
}
```

A run, with Ctrl+C (SIGINT) after 0.45 s (the order of the "worker" lines can differ from run to run):

```text
worker 2 finished job 1
worker 1 finished job 2
signal received, waiting for running jobs
worker 2 finished job 3
worker 1 finished job 4
all workers finished, exiting
```

Jobs 3 and 4 were already taken by the workers when the signal arrived; they ran to the end. Job 5 was never handed out.

Two decisions you must make for every queue:

| Question | Options |
| --- | --- |
| Jobs that are **queued** but not started? | Finish them all (close the queue and let workers drain it), drop them, or put them back (a durable queue such as a database row or a message broker that redelivers un-acknowledged messages). |
| Jobs **in progress** when the deadline hits? | Make jobs idempotent so they can safely run again after restart; pass a context so they can stop at a safe point; acknowledge a job only after it is done. |

### 7.5 Putting it together: the shutdown order

A typical service has an HTTP server, background workers and a database. Shut them down in the **reverse** order of their dependencies:

```go
func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	db := openDB()          // used by everything below
	defer db.Close()        // 4. closed last (defers run in reverse)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return workers.Run(gctx) })  // returns when gctx is canceled and jobs drain
	g.Go(func() error {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err      // a real failure: cancels gctx, which stops everything else
		}
		return nil
	})
	g.Go(func() error {
		<-gctx.Done()       // a signal, or another component failed
		stop()              // 2nd Ctrl+C kills immediately
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(sctx) // 1. stop HTTP first: no new work comes in
	})
	return g.Wait()          // 2-3. workers and server have finished
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Println(err)
		os.Exit(1)           // exit code only after all defers in run have finished
	}
}
```

The `run` + `main` split matters: `os.Exit` and `log.Fatal` exit **immediately, skipping deferred functions**. Keep them in `main`, after `run` has returned and its defers have done their cleanup.

### 7.6 Graceful shutdown edge cases

| Case | What happens / what to do |
| --- | --- |
| `log.Fatal` or `os.Exit` in the middle of the program | Defers do not run: files are not flushed, the DB is not closed. Return errors up to `main`. |
| A goroutine ignores `ctx` | Shutdown waits for it forever (or until the deadline). Every long-running loop must `select` on `ctx.Done()`. |
| Signal arrives during startup | The context is already canceled; components that check `ctx` exit right away. Make startup respect `ctx` too. |
| `context.WithoutCancel(ctx)` (Go 1.21+) | Keeps values (trace IDs) but drops cancellation: useful for cleanup work that must finish even though the request context is done. |
| `SIGKILL` | Cannot be caught. Design for it: idempotent jobs, transactions, write-then-rename for files. |
| Tests | Do not send real signals; pass a context you cancel yourself. `run(ctx)` taking a context makes that easy. |
| Docker `CMD ["sh", "-c", "./app"]` | The shell is PID 1 and may not forward SIGTERM to your app. Use the exec form `CMD ["./app"]`. |

---

## 8. Choosing the right pattern

| You need to... | Use |
| --- | --- |
| Process a stream in several steps that can overlap | Pipeline (1) |
| Speed up one slow step | Fan-out that step, fan-in the results (2) |
| Run a batch of tasks, at most N at once, stop on the first error | `errgroup` + `SetLimit` (3.3) |
| Long-lived workers reading a queue | Worker pool (3.2) |
| Limit concurrent access to one resource inside existing code | Semaphore (4) |
| Tasks with different costs sharing a budget | `semaphore.Weighted` (4.4) |
| At most N operations per second | `rate.Limiter` (5.4) |
| Reject excess requests per client | Per-key limiter + HTTP 429 (5.5) |
| Every listener gets every event | Pub/sub (6) |
| The fastest of several answers | First response wins, buffered channel (2.6) |
| Stop cleanly on Ctrl+C / SIGTERM | `signal.NotifyContext` + `Shutdown` + drain (7) |

And the most important rule: **if a plain loop is fast enough, use a plain loop.** Concurrency adds cost and complexity; measure before adding it.

---

## 9. Quick reference

```go
// Stage: own the output, close it, stop on ctx.
func stage(ctx context.Context, in <-chan T) <-chan U {
	out := make(chan U)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- f(v):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Fan-in: close once, after all forwarders end.
var wg sync.WaitGroup
for _, c := range inputs {
	wg.Go(func() { for v := range c { out <- v } })
}
go func() { wg.Wait(); close(out) }()

// Bounded parallelism with errors.
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(8)
for _, it := range items {
	g.Go(func() error { return do(ctx, it) })
}
err := g.Wait()

// Semaphore.
sem := make(chan struct{}, n)
sem <- struct{}{}        // acquire
defer func() { <-sem }() // release

// Rate limit.
lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 5)
if err := lim.Wait(ctx); err != nil { return err } // or lim.Allow()

// Graceful shutdown.
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
<-ctx.Done()
sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
_ = srv.Shutdown(sctx)
```

| Version | Feature used in this topic |
| --- | --- |
| Go 1.16 | `signal.NotifyContext` |
| Go 1.20 | `context.WithCancelCause`, `context.Cause` |
| Go 1.21 | `min`/`max` built-ins, `context.WithoutCancel`, `context.AfterFunc` |
| Go 1.22 | Per-iteration loop variables, `range` over an int, `math/rand/v2`, method+path patterns in `http.ServeMux` (`"GET /slow"`) |
| Go 1.23 | Unbuffered timer channels, unstopped timers are garbage-collected |
| Go 1.25 | `sync.WaitGroup.Go`, container-aware `GOMAXPROCS` |
| Go 1.26 | `signal.NotifyContext` sets a cause naming the signal |
| Go 1.27 | `asynctimerchan` GODEBUG removed: timer channels are always synchronous |

---

## 10. Common mistakes and gotchas

1. **A stage that sends without a way out.** Every blocking send in a goroutine needs `case <-ctx.Done():` (or a buffer big enough for every possible send), or an early-stopping consumer leaks it.
2. **Closing a channel from the receiver side**, or from one of several senders. Close only from the single owner, after all senders are done.
3. **`wg.Wait()` before reading results** from an unbuffered results channel: deadlock. Close results from a separate goroutine after `wg.Wait()`.
4. **`wg.Add(1)` inside the new goroutine.** `Wait` may run first. Add before `go`, or use `wg.Go` (Go 1.25+).
5. **Appending to a shared slice from many goroutines.** A data race. Write to pre-allocated `results[i]`, send on a channel, or lock.
6. **Expecting fan-out to keep order.** It does not. Use an index or a reorder buffer.
7. **Unbounded `go` per item** on large or untrusted input. Bound it with a pool, semaphore or `SetLimit`.
8. **Using errgroup's parent context inside tasks** instead of the derived `ctx`: the first error then cancels nothing.
9. **Expecting `recover` in `main` to catch a worker's panic.** Recover only works in the panicking goroutine.
10. **A new `rate.Limiter` per request**, or per-key limiters that are never cleaned up.
11. **Confusing a rate limit with a concurrency limit.** 10 per second is not 10 at once.
12. **A broker that sends on a channel after it was closed** by unsubscribe. Close under the same lock that `Publish` holds.
13. **Reusing a slice or map after sending it** on a channel. The receiver now owns it.
14. **Passing the already-canceled signal context to `srv.Shutdown`**: it returns at once and drops in-flight requests. Use a fresh timeout context.
15. **`log.Fatal`/`os.Exit` during shutdown**: deferred cleanup never runs.
16. **Treating `http.ErrServerClosed` as a failure**, or exiting `main` right after `ListenAndServe` returns instead of waiting for `Shutdown`.
17. **`signal.Notify` with an unbuffered channel**: signals can be lost.
18. **Adding concurrency without measuring.** Channels and goroutines cost more than a loop for small, fast work.

## 11. Summary

- A **pipeline** is stages linked by channels. Each stage owns and closes its output, and selects on `ctx.Done()` for every send. Errors either travel with the value or cancel the pipeline through `errgroup`.
- **Fan-out** spreads values from one channel over several workers; **fan-in** merges many channels into one, closing the output once after a `WaitGroup`. Order is lost unless you index or reorder.
- A **worker pool** is N long-lived workers on a jobs channel. Close jobs when done, close results after `wg.Wait()` in a separate goroutine. `errgroup.SetLimit` is the short form for batches.
- A **semaphore** (`chan struct{}` or `semaphore.Weighted`) limits how many goroutines run a section at once. Release with `defer`; acquire with a context in request code.
- **Rate limiting** caps operations per unit of time. Use `golang.org/x/time/rate`: `Allow` to reject, `Wait` to slow down, `Reserve` to schedule. Limit per client with a cleaned-up map.
- **Pub/sub** gives every subscriber its own buffered channel. Decide the slow-subscriber policy explicitly, close channels under the lock, and make unsubscribe and close idempotent.
- **Graceful shutdown**: `signal.NotifyContext`, stop new work, finish in-flight work with a deadline (`srv.Shutdown`, drain the pool), clean up in reverse order, and keep `os.Exit` in `main`.

## 12. Practice questions

1. Write a three-stage pipeline: read lines from a `[]string`, keep only lines that contain `"ERROR"`, and count them. Then make the consumer stop after the first 2 matches without leaking any goroutine. How do you prove there is no leak?
2. In `merge`, why must `close(out)` run in a separate goroutine after `wg.Wait()`? What exactly goes wrong if you call `wg.Wait()` directly in `merge` before `return out`?
3. Rewrite `fan/first` with an unbuffered channel and show (with `runtime.NumGoroutine`) that it leaks. Then fix it in a second way that does not use a buffer.
4. Build a worker pool that downloads URLs with 4 workers, where each download has its own 2-second timeout, and the whole batch stops on the first non-timeout error. Which parts come from `context`, which from `errgroup`?
5. You have 1,000,000 items and a function that takes 1 ms. Compare (a) one goroutine per item, (b) a semaphore acquired inside each goroutine, (c) a semaphore acquired before `go`, (d) a pool of 16 workers. Which ones bound memory, and why?
6. Implement `ParallelMap` so it returns **all** errors (use `errors.Join`) instead of stopping at the first one.
7. A third-party API allows 5 requests per second with bursts of 10, and at most 3 concurrent connections. Write a client wrapper that respects both limits. Which limiter waits first, and does the order matter?
8. Extend the per-key rate limiter with a background goroutine that calls `Cleanup` every minute and stops when a context is canceled. Make sure it is race-free (`go run -race`).
9. Add a "dropped messages" counter per subscriber to the generic broker, and a `Stats()` method that returns it. Which lock protects the counters?
10. Write an HTTP server with one endpoint that takes 3 seconds. Start a request, press Ctrl+C after 1 second: the request must complete. Press Ctrl+C twice quickly: the program must exit immediately. What makes the second Ctrl+C work?
11. Why is `os.Exit(1)` inside a function that has `defer db.Close()` a problem, and how does the `run(ctx) error` pattern fix it?
12. A pipeline stage sends `[]byte` buffers that it reuses from a `sync.Pool`. What can go wrong, and what rule fixes it?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can write a cancellable pipeline stage, a merge and a worker pool from memory, with no leaks and no deadlocks.
- [ ] You know when to use a pool, a semaphore, `errgroup.SetLimit` and a rate limiter.
- [ ] You can make an HTTP service shut down gracefully and explain each step.

---

[← 05.concurrency](../05.concurrency/README.md) | [↑ 02.advanced](../README.md) | [07.advanced-testing →](../07.advanced-testing/README.md)
