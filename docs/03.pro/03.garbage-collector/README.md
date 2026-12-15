# Garbage collector

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27** on linux/amd64 with 4 CPUs. Features that need a newer Go are marked with the version that added them. GC numbers (cycle counts, pause times, heap sizes) depend on your machine and change a little on every run; the examples say so and show typical values.

## Goal

Understand how Go finds and frees unused memory, why it almost never stops your program, how the new Green Tea collector makes it faster, how to tune it with `GOGC` and `GOMEMLIMIT`, and how to attach cleanup code to objects safely with `runtime.AddCleanup` and weak pointers. After this topic you can read a `gctrace` line, size a service's memory for a container, and avoid the classic finalizer bugs.

## Contents

- [Quick reference](#quick-reference)
  - [Go version notes for this topic](#go-version-notes-for-this-topic)
- [1. Mark and sweep](#1-mark-and-sweep)
  - [1.1 What "garbage" means](#11-what-garbage-means)
  - [1.2 The algorithm: mark, then sweep](#12-the-algorithm-mark-then-sweep)
  - [1.3 The tri-color abstraction](#13-the-tri-color-abstraction)
  - [1.4 Concurrent marking and the write barrier](#14-concurrent-marking-and-the-write-barrier)
  - [1.5 The phases of one GC cycle](#15-the-phases-of-one-gc-cycle)
  - [1.6 What kind of GC Go has (and does not have)](#16-what-kind-of-gc-go-has-and-does-not-have)
  - [1.7 Watching the GC: `gctrace`](#17-watching-the-gc-gctrace)
  - [1.8 Reading GC numbers from code: `runtime/metrics`](#18-reading-gc-numbers-from-code-runtimemetrics)
  - [1.9 `runtime.GC()` and friends](#19-runtimegc-and-friends)
  - [1.10 Edge cases](#110-edge-cases)
  - [1.11 Common mistakes](#111-common-mistakes)
  - [1.12 Practice](#112-practice)
- [2. The Green Tea GC](#2-the-green-tea-gc)
  - [2.1 The problem: marking is pointer chasing](#21-the-problem-marking-is-pointer-chasing)
  - [2.2 The idea: scan pages, not objects](#22-the-idea-scan-pages-not-objects)
  - [2.3 Why it is faster](#23-why-it-is-faster)
  - [2.4 What Green Tea applies to](#24-what-green-tea-applies-to)
  - [2.5 Measuring it yourself](#25-measuring-it-yourself)
  - [2.6 The opt-out, and its future](#26-the-opt-out-and-its-future)
  - [2.7 Edge cases](#27-edge-cases)
  - [2.8 Common mistakes](#28-common-mistakes)
  - [2.9 Practice](#29-practice)
- [3. GOGC and GOMEMLIMIT](#3-gogc-and-gomemlimit)
  - [3.1 When does the GC run?](#31-when-does-the-gc-run)
  - [3.2 GOGC: the time/space trade-off](#32-gogc-the-timespace-trade-off)
  - [3.3 Setting GOGC](#33-setting-gogc)
  - [3.4 GOMEMLIMIT: a soft memory limit (Go 1.19+)](#34-gomemlimit-a-soft-memory-limit-go-119)
  - [3.5 Sizing for containers](#35-sizing-for-containers)
  - [3.6 Why the limit is soft: the GC CPU limiter](#36-why-the-limit-is-soft-the-gc-cpu-limiter)
  - [3.7 Recipes](#37-recipes)
  - [3.8 Returning memory to the OS](#38-returning-memory-to-the-os)
  - [3.9 Edge cases](#39-edge-cases)
  - [3.10 Common mistakes](#310-common-mistakes)
  - [3.11 Practice](#311-practice)
- [4. Finalizers and runtime.AddCleanup](#4-finalizers-and-runtimeaddcleanup)
  - [4.1 Why attach code to the GC at all?](#41-why-attach-code-to-the-gc-at-all)
  - [4.2 `runtime.AddCleanup`](#42-runtimeaddcleanup)
  - [4.3 A complete resource wrapper](#43-a-complete-resource-wrapper)
  - [4.4 `runtime.SetFinalizer` and its traps](#44-runtimesetfinalizer-and-its-traps)
  - [4.5 Unreachable earlier than you think: `runtime.KeepAlive`](#45-unreachable-earlier-than-you-think-runtimekeepalive)
  - [4.6 Weak pointers (Go 1.24+)](#46-weak-pointers-go-124)
  - [4.7 `unique`: interning built on weak pointers (Go 1.23+)](#47-unique-interning-built-on-weak-pointers-go-123)
  - [4.8 Debugging: `GODEBUG=checkfinalizers=1` (Go 1.25+)](#48-debugging-godebugcheckfinalizers1-go-125)
  - [4.9 Edge cases](#49-edge-cases)
  - [4.10 Common mistakes](#410-common-mistakes)
  - [4.11 Practice](#411-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Run or write | Since |
| --- | --- | --- |
| Watch every GC cycle | `GODEBUG=gctrace=1 ./app` | |
| Trade memory for less GC CPU | `GOGC=200` (or `debug.SetGCPercent(200)`) | |
| Trade CPU for less memory | `GOGC=50` | |
| Turn the GC off (only with a limit!) | `GOGC=off GOMEMLIMIT=...` | 1.19 |
| Set a soft memory limit | `GOMEMLIMIT=900MiB` or `debug.SetMemoryLimit(900 << 20)` | 1.19 |
| Read GC statistics cheaply | `runtime/metrics` (`/gc/heap/live:bytes`, `/gc/heap/goal:bytes`, ...) | 1.16 |
| Force a full collection | `runtime.GC()` (blocks until done) | |
| Return free memory to the OS now | `debug.FreeOSMemory()` | |
| Run code after an object is unreachable | `runtime.AddCleanup(ptr, func(arg) {...}, arg)` | **1.24** |
| Cancel a cleanup | `c := runtime.AddCleanup(...); c.Stop()` | 1.24 |
| Keep an object alive until a point | `runtime.KeepAlive(x)` | |
| Refer to an object without keeping it alive | `weak.Make(p)`, `wp.Value()` | **1.24** |
| Deduplicate (intern) values | `unique.Make(v)` | 1.23 |
| Find finalizer/cleanup bugs | `GODEBUG=checkfinalizers=1` | 1.25 |
| Disable Green Tea (if you must) | build with `GOEXPERIMENT=nogreenteagc` | 1.26 |

### Go version notes for this topic

| Version | What changed in the GC |
| --- | --- |
| 1.5 | Concurrent mark and sweep: pauses drop from hundreds of milliseconds to a few milliseconds. |
| 1.8 | Hybrid write barrier: no more stack re-scanning, typical pauses under 100 µs. |
| 1.12 | Faster sweeping; `madvise` changes. |
| 1.14 | Asynchronous preemption: tight loops no longer delay the GC's stop-the-world. |
| 1.18 | The pacer counts stacks and globals in the heap goal (`GOGC` now applies to roots too). |
| 1.19 | `GOMEMLIMIT` and `debug.SetMemoryLimit`: a soft memory limit. |
| 1.21 | Less memory overuse with Linux transparent huge pages; up to 40% less tail latency from GC. |
| 1.23 | `unique` package. Timers become collectable even if never stopped. |
| 1.24 | `runtime.AddCleanup`, `weak` package. Faster small-object allocation. |
| 1.25 | Green Tea GC available as an experiment (`GOEXPERIMENT=greenteagc`). Cleanups run concurrently and in parallel. `GODEBUG=checkfinalizers=1`. |
| 1.26 | **Green Tea GC is the default**: 10 to 40% less GC CPU in GC-heavy programs; vector (SIMD) scanning on newer amd64 CPUs. `gctrace` reports scannable stacks and globals. |
| 1.27 | Size-specialised allocation makes small allocations up to 30% cheaper. The goroutine leak profile, built on the GC, is generally available. |

---

## 1. Mark and sweep

### 1.1 What "garbage" means

A heap object is **garbage** when the program can no longer reach it. The GC does not know or care whether you "still need" an object; it only asks: **can any running code still get to it by following pointers?**

The starting points are the **roots**:

- **Global variables** (package-level variables).
- **Goroutine stacks**: every local variable and argument that holds a pointer, in every goroutine.
- **Registers** of goroutines that are stopped mid-instruction.
- Some runtime-internal structures (finalizer queues, timers, ...).

Everything reachable from a root, directly or through any chain of pointers, is **live**. Everything else is garbage and its memory can be reused.

```text
roots                  heap
┌───────────┐
│ global a ─┼──────►  A ──► B
│           │         │
│ stack: p ─┼──┐      └───► C ──► D          live: A B C D (reachable)
└───────────┘  │
               └────► C

                      X ◄──► Y               garbage: X and Y point to each other, but no root reaches them
                      Z                      garbage
```

Two consequences:

1. **Cycles are not a problem.** `X` and `Y` point to each other, yet both are collected. (Reference-counting systems, like Python's main collector or Swift's ARC, struggle with cycles; Go does not.)
2. **A reachable object is never freed, even if you will never use it again.** A forgotten entry in a global map is a memory leak in Go. The GC cannot fix logic errors.

### 1.2 The algorithm: mark, then sweep

**Mark**: start from the roots, follow every pointer, and set a "mark" bit on every object you reach.
**Sweep**: walk the heap; every object without a mark bit is free memory.

A toy version on a fake heap shows the whole idea in 60 lines:

```go
package main

import (
	"fmt"
	"slices"
)

// A toy heap: objects with names and pointers to other objects.
type Object struct {
	Name   string
	Refs   []*Object
	marked bool
}

type Heap struct {
	objects []*Object
	roots   []*Object // globals and stack variables
}

func (h *Heap) New(name string, refs ...*Object) *Object {
	o := &Object{Name: name, Refs: refs}
	h.objects = append(h.objects, o)
	return o
}

// mark uses the tri-color idea: white = not marked, grey = in the work list,
// black = marked and all its references queued.
func (h *Heap) mark() {
	var grey []*Object
	for _, r := range h.roots {
		if !r.marked {
			r.marked = true
			grey = append(grey, r)
		}
	}
	for len(grey) > 0 {
		o := grey[len(grey)-1] // take a grey object...
		grey = grey[:len(grey)-1]
		for _, child := range o.Refs { // ...shade its children grey...
			if !child.marked {
				child.marked = true
				grey = append(grey, child)
			}
		}
		// ...and it is now black.
	}
}

// sweep frees every unmarked (white) object and clears the marks for next time.
func (h *Heap) sweep() (freed []string) {
	h.objects = slices.DeleteFunc(h.objects, func(o *Object) bool {
		if !o.marked {
			freed = append(freed, o.Name)
			return true
		}
		o.marked = false
		return false
	})
	return freed
}

func main() {
	h := &Heap{}
	d := h.New("D")
	c := h.New("C", d)
	b := h.New("B")
	a := h.New("A", b, c)
	x := h.New("X")
	y := h.New("Y", x)
	x.Refs = append(x.Refs, y) // X and Y point to each other: a cycle
	h.New("Z")

	h.roots = []*Object{a} // only A is reachable from a root
	h.mark()
	fmt.Println("freed:", h.sweep())

	var alive []string
	for _, o := range h.objects {
		alive = append(alive, o.Name)
	}
	fmt.Println("alive:", alive)
}
```

Output:

```text
freed: [X Y Z]
alive: [D C B A]
```

The real GC is the same idea, made fast, parallel and **concurrent** (running while your goroutines keep working).

### 1.3 The tri-color abstraction

Real collectors describe marking with three colours:

| Colour | Meaning |
| --- | --- |
| **White** | Not reached yet. At the end of marking, white = garbage |
| **Grey** | Reached (marked), but its pointers have not been scanned yet. Grey objects are in the GC's work queue |
| **Black** | Reached and fully scanned: all objects it points to are at least grey |

Marking starts with the roots grey and repeats "take a grey object, shade everything it points to grey, colour it black" until no grey objects remain. The core **invariant**: *a black object never points to a white object*. If that holds when the queue is empty, every white object is unreachable.

```text
step 0:   roots → (A grey)          B C D X Y Z white
step 1:   A black → B, C grey
step 2:   C black → D grey
step 3:   B black, D black          no grey left → X Y Z are white → garbage
```

### 1.4 Concurrent marking and the write barrier

Go's GC marks **while your goroutines run** (they are called the **mutator**, because they mutate the heap). That creates a danger: your code can move pointers around behind the GC's back.

```text
GC has scanned A (black). B is grey, W is white and only reachable through B.

    A(black)        B(grey) ──► W(white)

your goroutine:   A.ptr = B.ptr   (A now points to W)
                  B.ptr = nil     (B no longer does)

    A(black) ──► W(white)          B(grey)

GC scans B: finds nothing. A is already black and will not be rescanned.
W stays white and is FREED while A still points to it.  ← use-after-free
```

To prevent this, while marking is active the compiler-inserted **write barrier** runs on every pointer write to the heap. Go's **hybrid write barrier** (since Go 1.8) shades both the **old** pointer being overwritten and the **new** pointer being written:

```go
// what *slot = ptr does during marking (simplified)
shade(*slot) // the old value: an object we are disconnecting cannot be lost
shade(ptr)   // the new value: an object we are attaching cannot be lost
*slot = ptr
```

With it, W above is shaded grey when it is written into A, so it survives. Details:

- The barrier is a **check of a global flag** on every pointer write into the heap; it does the extra work only while the GC is in the mark phase. Outside marking, its cost is one predictable branch.
- Writes to **stack** slots have no barrier. Stacks are scanned once per cycle, and the hybrid barrier makes it unnecessary to rescan them.
- **New objects allocated during marking are black** immediately: they cannot be garbage in this cycle.
- Writing non-pointer data (ints, bytes) never needs a barrier. One more reason pointer-free data is cheaper.

### 1.5 The phases of one GC cycle

A Go GC cycle has two very short **stop-the-world** (STW) pauses and two long concurrent phases:

```text
          STW                                  STW
           │◄─ ~10-50 µs                        │◄─ ~10-50 µs
───────────┼────────────────────────────────────┼─────────────────────────────────────►  time
 off       │ sweep        │      MARK (concurrent)          │ mark       │   SWEEP (concurrent)
 (allocate │ termination  │  write barrier ON, workers use  │ termination│   write barrier OFF
  freely)  │              │  ~25% of GOMAXPROCS, assists    │            │   spans freed lazily
```

1. **Sweep termination (STW).** Stop all goroutines at a safe point, finish sweeping left over from the previous cycle (only if this cycle came early), turn on the write barrier. Start the world again.
2. **Mark (concurrent).**
   - Scan roots: globals, and each goroutine's stack (a goroutine is paused only while its own stack is scanned).
   - Drain the grey work queue: scan objects, shade what they point to.
   - **Background mark workers** run on about **25% of the Ps** (`GOMAXPROCS`), plus idle Ps help when they have nothing else to do.
   - **Mark assists**: a goroutine that allocates while marking is in progress must do some marking work itself, in proportion to what it allocates. This stops a fast allocator from outrunning the GC. Assists are why a GC-heavy program shows GC frames in your goroutines' CPU profiles.
3. **Mark termination (STW).** Check that no grey work remains anywhere, turn off the write barrier, compute statistics and the next heap goal. Start the world again.
4. **Sweep (concurrent).** Spans with unmarked objects are reclaimed: lazily, when a goroutine needs a span of that size class, and by a background sweeper goroutine. Fully empty spans go back to the heap.
5. **Off.** Allocate freely until the heap reaches the **heap goal** (section 3), then start again at step 1.

Two more background activities:

- The **scavenger** returns unused pages to the operating system (`madvise`), gradually, so that RSS goes down after a spike. `debug.FreeOSMemory()` forces a GC and returns as much as possible at once.
- If no GC has run for **2 minutes**, `sysmon` forces one (so that cleanups run and memory is returned even in an idle program).

### 1.6 What kind of GC Go has (and does not have)

| Property | Go's GC | Consequence |
| --- | --- | --- |
| Tracing (mark-sweep) | yes | Cycles are collected |
| **Concurrent** | yes | Most work happens while your program runs; STW pauses are typically well under a millisecond |
| Parallel | yes | Uses several cores for marking |
| **Precise** (type-accurate) | yes | It knows exactly which words are pointers (from type information and stack maps); an integer is never mistaken for a pointer. (Exception: goroutines stopped by async preemption have their innermost frame scanned conservatively.) |
| **Non-moving** (non-compacting) | yes | Objects never move, so pointers stay valid, `unsafe.Pointer` and cgo are simpler. Fragmentation is limited by size classes instead of compaction |
| **Non-generational** | yes | No separate "young" heap; every cycle marks the whole live heap. Go relies on escape analysis to keep short-lived values on the stack instead |
| Write barrier during marking | yes | Small cost on pointer writes while marking |
| Tunable | `GOGC`, `GOMEMLIMIT` | Only two knobs, on purpose |

Why non-generational? Generational collectors win when most objects die young. In Go, many short-lived objects never reach the heap at all (escape analysis), and a generational GC would need a write barrier **all the time**, not only during marking. The Go team has experimented with generational designs and so far they have not paid off; Green Tea (section 2) went after memory locality instead.

### 1.7 Watching the GC: `gctrace`

`GODEBUG=gctrace=1` prints one line per cycle to stderr. With a program that keeps about 10 MiB live and allocates 500 MiB of short-lived buffers:

```go
package main

import (
	"fmt"
	"runtime"
)

var (
	live [][]byte // long-lived data
	sink []byte   // forces short-lived buffers onto the heap
)

func main() {
	for range 10 { // ~10 MiB that stays alive
		live = append(live, make([]byte, 1<<20))
	}
	for range 50_000 { // ~500 MiB of garbage, 10 KiB at a time
		sink = make([]byte, 10<<10)
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Println("GC cycles:", ms.NumGC)
}
```

```bash
go build -o gcdemo . && GODEBUG=gctrace=1 ./gcdemo
```

Output (shortened; times and counts vary from run to run):

```text
gc 1 @0.000s 15%: 0.061+0.33+0.008 ms clock, 0.24+0.16/0.22/0.55+0.032 ms cpu, 4->4->4 MB, 4 MB goal, 0 MB stacks, 0 MB globals, 4 P
gc 2 @0.001s 15%: 0.072+0.15+0.003 ms clock, 0.29+0.054/0.10/0.053+0.013 ms cpu, 9->9->9 MB, 9 MB goal, 0 MB stacks, 0 MB globals, 4 P
gc 3 @0.002s 12%: 0.023+0.23+0.042 ms clock, 0.092+0.065/0.099/0.034+0.16 ms cpu, 17->20->12 MB, 18 MB goal, 0 MB stacks, 0 MB globals, 4 P
gc 4 @0.005s 5%: 0.033+0.65+0.061 ms clock, 0.13+0.044/0.042/0+0.24 ms cpu, 21->24->12 MB, 24 MB goal, 0 MB stacks, 0 MB globals, 4 P
...
GC cycles: 44
```

Read line 3 field by field:

| Field | Value | Meaning |
| --- | --- | --- |
| `gc 3` | | Third GC cycle |
| `@0.002s` | | Seconds since the program started |
| `12%` | | Share of CPU time spent in GC since the start |
| `0.023+0.23+0.042 ms clock` | STW + concurrent + STW | **Wall-clock** time of sweep termination (pause), concurrent mark, mark termination (pause). The two pauses here are 23 µs and 42 µs |
| `0.092+0.065/0.099/0.034+0.16 ms cpu` | STW + assist/background/idle + STW | **CPU** time: sweep termination, mark split into **assists** (your goroutines), **background** workers and **idle** workers, then mark termination |
| `17->20->12 MB` | start → end → live | Heap size when marking started, when it ended (the program kept allocating meanwhile), and the **live** (marked) heap |
| `18 MB goal` | | The heap goal this cycle aimed for (section 3) |
| `0 MB stacks` | | Scannable stack memory (counts toward the goal) |
| `0 MB globals` | | Scannable global memory |
| `4 P` | | `GOMAXPROCS` |

A line ending in `(forced)` was started by `runtime.GC()`. Things to look for:

- **High percentage** (the third field) over a long run: the GC takes much CPU. Reduce allocations, or raise `GOGC` / set `GOMEMLIMIT`.
- **Large assist time** compared to background time: goroutines are slowed down by assists; the allocation rate is high compared to the heap goal.
- **Live heap** (third MB number) growing cycle after cycle without coming down: a leak, or a cache without limits.
- **The heap goal close to the container limit**: time to set `GOMEMLIMIT`.

The format is not part of the compatibility promise; for monitoring, use `runtime/metrics`.

### 1.8 Reading GC numbers from code: `runtime/metrics`

`runtime/metrics` is the modern, cheap way to read runtime statistics (it does not stop the world, unlike `runtime.ReadMemStats`):

```go
package main

import (
	"fmt"
	"runtime/metrics"
)

var (
	live [][]byte
	sink []byte
)

func main() {
	for range 20 { // 20 MiB of live data
		live = append(live, make([]byte, 1<<20))
	}
	for range 20_000 { // 200 MiB of garbage
		sink = make([]byte, 10<<10)
	}

	names := []string{
		"/gc/cycles/total:gc-cycles",
		"/gc/heap/live:bytes",
		"/gc/heap/goal:bytes",
		"/gc/gogc:percent",
		"/gc/gomemlimit:bytes",
		"/gc/heap/allocs:bytes",
		"/gc/heap/allocs:objects",
		"/memory/classes/total:bytes",
	}
	s := make([]metrics.Sample, len(names))
	for i, n := range names {
		s[i].Name = n
	}
	metrics.Read(s)
	for _, x := range s {
		v := x.Value.Uint64()
		if v > 1<<20 && v != 1<<63-1 {
			fmt.Printf("%-30s %d MiB\n", x.Name, v>>20)
		} else {
			fmt.Printf("%-30s %d\n", x.Name, v)
		}
	}
}
```

Output (cycle counts and totals vary a little):

```text
/gc/cycles/total:gc-cycles     12
/gc/heap/live:bytes            21 MiB
/gc/heap/goal:bytes            43 MiB
/gc/gogc:percent               100
/gc/gomemlimit:bytes           9223372036854775807
/gc/heap/allocs:bytes          215 MiB
/gc/heap/allocs:objects        20405
/memory/classes/total:bytes    64 MiB
```

The goal (43 MiB) is about twice the live heap (21 MiB), exactly what `GOGC=100` asks for (section 3). The default memory limit is `math.MaxInt64`: no limit. Other useful metrics:

| Metric | Meaning |
| --- | --- |
| `/gc/scan/heap:bytes`, `/gc/scan/stack:bytes`, `/gc/scan/globals:bytes` | Scannable memory the next cycle must mark |
| `/sched/pauses/total/gc:seconds` | Histogram of GC stop-the-world pause times |
| `/cpu/classes/gc/total:cpu-seconds` | Total CPU used by the GC (`/cpu/classes/gc/mark/assist`, `.../dedicated`, `.../idle`, `.../pause` for the parts) |
| `/gc/heap/frees:objects` | Objects freed |
| `/memory/classes/heap/released:bytes` | Memory returned to the OS |
| `/gc/limiter/last-enabled:gc-cycle` | Last cycle where the GC CPU limiter kicked in (memory limit thrashing, section 3.6) |

`metrics.All()` lists every metric with its description. Export them to Prometheus or OpenTelemetry (most Go client libraries already do).

### 1.9 `runtime.GC()` and friends

| Function | What it does | When to use |
| --- | --- | --- |
| `runtime.GC()` | Runs a **full** cycle and **blocks** until marking is done and sweeping finished | Tests, benchmarks, demos. Almost never in production |
| `debug.FreeOSMemory()` | `runtime.GC()` plus returning as much memory to the OS as possible | After a one-off huge spike in a long-running process |
| `debug.SetGCPercent(n)` | Change `GOGC` at run time; returns the old value; `-1` means off | Section 3 |
| `debug.SetMemoryLimit(n)` | Change `GOMEMLIMIT` at run time; returns the old value; `-1` reads without changing | Section 3 |
| `runtime.ReadMemStats(&m)` | Detailed statistics; **stops the world** briefly | Debugging; prefer `runtime/metrics` |
| `runtime.KeepAlive(x)` | Keeps `x` reachable until this point | Section 4 |

### 1.10 Edge cases

- **"Unreachable" can happen earlier than you think.** A local variable is dead after its **last use**, not at the end of the function. The GC may free an object while the function that created it is still running (section 4.5).
- **Pointers inside an object keep the whole object alive.** A pointer to one element of a 100 MB array (`&big[5]`) keeps all 100 MB reachable. The same goes for sub-slices and substrings ([02.memory](../02.memory/README.md#22-strings-a-pointer-and-a-length)).
- **Pointer-free memory is nearly free for the marker.** A `[]int64` of 1 GB is one object with no pointers: marking it costs almost nothing (its span is "noscan"). A `[]*T` with 100 million pointers costs a lot. Storing indexes instead of pointers is a real optimisation for huge data structures.
- **Goroutines are roots.** A blocked goroutine keeps everything on its stack alive forever: goroutine leaks are memory leaks.
- **Maps never shrink**, so a map that once had a million entries keeps its memory after `delete`s.
- **Finalizers delay freeing** by at least one cycle (section 4).
- **`GOGC` and the heap goal include stacks and globals** since Go 1.18; programs with many goroutines or huge global tables get a larger goal.
- **RSS is not the heap.** The OS-reported memory includes freed-but-not-yet-returned pages, goroutine stacks, runtime metadata and fragmentation. Compare `/memory/classes/total:bytes` minus `/memory/classes/heap/released:bytes` with RSS.
- **cgo memory is invisible to the GC.** `C.malloc` memory is not counted in the heap goal or the memory limit.

### 1.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Calling `runtime.GC()` "to free memory" in a request handler | The GC runs by itself; forcing it costs a full cycle and pauses the caller |
| Using `ReadMemStats` in a hot monitoring loop | It stops the world; use `runtime/metrics` |
| Expecting memory to drop right after data becomes unreachable | It is freed at the next cycle, and returned to the OS gradually by the scavenger |
| Thinking cycles leak | They do not; reachability is what matters |
| Global caches and maps without eviction | Bound them (LRU, TTL), or use `weak` pointers (section 4) |
| Huge pointer-heavy structures (`map[string]*Node` with 50M entries) | Use indexes into slices, pointer-free structs, or arenas of values |
| Reading `gctrace` output with a parser | The format may change; use `runtime/metrics` |

### 1.12 Practice

1. Extend the toy collector with a function `h.Reachable(name)` and add a root that points to `X`. What gets freed now?
2. Run any of your programs with `GODEBUG=gctrace=1`. For one line, write down the pause times, the live heap and the goal.
3. Write a program whose live heap grows by 1 MiB per second forever. Watch the third MB number in `gctrace` and the `/gc/heap/live:bytes` metric.
4. Allocate a `[]int64` and a `[]*int64` with 10 million elements each and compare `/cpu/classes/gc/total:cpu-seconds` after 5 forced GCs.
5. Print the `/sched/pauses/total/gc:seconds` histogram after running a GC-heavy loop. What is the longest bucket with a non-zero count?

---

## 2. The Green Tea GC

> **Requires:** Go 1.26+ (it is the default). Available as an experiment in Go 1.25 with `GOEXPERIMENT=greenteagc`.

### 2.1 The problem: marking is pointer chasing

The classic mark phase works **object by object**: take a grey object from the work queue, scan it, push the objects it points to. The work queue is LIFO (a stack), so the next object scanned is whatever was pushed last, which is usually somewhere **random** in memory.

```text
classic marking: follow pointers wherever they go
heap memory:  [span 1: a b c d e f g h] [span 2: i j k l m n o p] [span 3: q r s t ...]
visit order:   a → q → e → l → b → s → j → ...      every step is a likely CPU cache miss
```

Profiles of real Go programs showed that the marker spends a large part of its time **waiting for memory**, not computing: the Go team measured that around a third or more of the CPU cycles in the scan loop were stalls on memory accesses. More cores did not help much, because they all compete for memory bandwidth and for the shared work queues. Hardware keeps getting more cores and wider vector units, but not faster memory, so the classic design was falling further behind.

### 2.2 The idea: scan pages, not objects

Green Tea (designed by Michael Knyszek and Austin Clements) changes the **unit of work** from an object to a **span** (an 8 KiB page of small objects of one size class):

1. When the marker finds a pointer to a small object, it **sets a mark bit** for the object in its span and **queues the span** (if it is not already queued). It does **not** scan the object yet.
2. The span work queue is **FIFO**: a span waits in the queue for a while, and during that time **more** of its objects get marked by other pointers.
3. When a span is taken from the queue, the marker scans **all** the objects of that span that are marked but not yet scanned, in **memory order**.

```text
Green Tea marking: accumulate, then sweep through each page once
pointers found:     a, q, e, l, b, s, j, ...   → set mark bits, queue span 1, span 3, span 2
scan span 1:        a b e      (contiguous, prefetch friendly)
scan span 3:        q s
scan span 2:        j l
```

Each span keeps **two bitmaps** inside the span itself: `marks` (seen) and `scans` (already scanned). When the span is dequeued, `marks AND NOT scans` gives the objects to scan, and `scans |= marks` records them as done. This keeps the GC **precise** while batching work, and the metadata is next to the objects (one cache line away), not in a separate table.

### 2.3 Why it is faster

| Effect | Why |
| --- | --- |
| **Better locality** | Objects of one span are scanned together and in address order; the hardware prefetcher can stream them |
| **Less metadata traffic** | One span header and one bitmap are loaded per batch, not per object |
| **Better multi-core scaling** | Work is shared as spans in per-P queues with work stealing, so there is less contention on shared queues |
| **Vector (SIMD) scanning** | On amd64 CPUs with AVX-512 (Intel Ice Lake, AMD Zen 4 and newer), the runtime uses vector instructions to scan a whole span of small objects at once: about 10% less GC overhead on top |
| **Size-class specialised kernels** | The scan loop can be specialised by object size |

The Go team measured **10 to 40% less GC CPU** on real programs that use the GC heavily, with a typical improvement around 10%, and more on newer CPUs.

### 2.4 What Green Tea applies to

- **Small objects from 16 to 512 bytes** use the span-batched path (`gcUsesSpanInlineMarkBits` in the runtime: objects whose pointer bitmap is stored in the span, 16 bytes or larger).
- **Objects under 16 bytes** without pointers come from the tiny allocator and never need scanning. Objects larger than 512 bytes and **large objects** (over 32 KiB) still use the classic object-by-object path: they are big enough that scanning one already uses whole cache lines.
- Pointer-free objects ("noscan") are never scanned in either design.
- Nothing changes in **what** is collected: reachability, the write barrier, the phases and the pacer (`GOGC`, `GOMEMLIMIT`) are the same. Green Tea only changes **how the mark phase does its work**.

So the programs that gain most are those with **many small, pointer-rich objects**: trees, linked structures, maps of small structs, ASTs, protobuf messages. Programs whose heap is mostly big byte slices see little difference (they had little marking work to begin with).

### 2.5 Measuring it yourself

Build the same program with and without Green Tea and compare the GC CPU:

```go
package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

type Node struct {
	Left, Right *Node
	Val         int
}

func build(depth int) *Node {
	if depth == 0 {
		return &Node{Val: 1}
	}
	return &Node{Left: build(depth - 1), Right: build(depth - 1), Val: depth}
}

func count(n *Node) int {
	if n == nil {
		return 0
	}
	return 1 + count(n.Left) + count(n.Right)
}

var keep *Node

func main() {
	start := time.Now()
	keep = build(20) // ~2 million live 24-byte nodes the GC must trace every cycle
	total := 0
	for range 40 {
		total += count(build(14)) // short-lived trees: garbage
	}
	s := []metrics.Sample{
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(s)
	fmt.Println("runtime:", runtime.Version())
	fmt.Printf("nodes: %d, GC cycles: %d, GC CPU: %.2fs, wall: %v\n",
		total+count(keep), s[1].Value.Uint64(), s[0].Value.Float64(), time.Since(start).Round(time.Millisecond))
}
```

```bash
go build -o greentea . && GOEXPERIMENT=nogreenteagc go build -o classic .
./greentea; ./classic
```

Output on a 4-core Intel Xeon with AVX-512 (three runs each; your numbers will differ):

```text
runtime: go1.27.5
nodes: 3407831, GC cycles: 5, GC CPU: 0.12s, wall: 141ms
runtime: go1.27.5-X:nogreenteagc
nodes: 3407831, GC cycles: 4, GC CPU: 0.16s, wall: 144ms

Green Tea GC CPU:  0.12s 0.11s 0.10s
classic GC CPU:    0.16s 0.16s 0.14s
```

About 25 to 30% less CPU spent in the GC for this pointer-heavy workload. Wall time barely changes here because the GC runs concurrently on otherwise idle cores; on a busy server, the saved CPU is CPU your requests get back.

For a real service, compare **`/cpu/classes/gc/total:cpu-seconds` per request**, or run your benchmarks both ways and compare with `benchstat` ([07.performance](../07.performance/README.md)).

### 2.6 The opt-out, and its future

- Green Tea is the default since Go 1.26. To build without it: `GOEXPERIMENT=nogreenteagc go build`.
- The binary then reports `go1.27.5-X:nogreenteagc` in `go version` and `runtime.Version()`.
- The Go 1.26 release notes said the opt-out was expected to be removed in Go 1.27. It is still accepted by Go 1.27.5, but it can disappear in any release. If you need it, **file an issue** with the Go team describing the regression, so it gets fixed before the opt-out goes away.
- Code can detect the experiment at build time with the build tag `goexperiment.greenteagc` (see [01.how-go-works](../01.how-go-works/README.md#310-writing-code-for-an-experiment-goexperiment-build-tags)), though application code has no reason to.

### 2.7 Edge cases

- **Single-core or tiny heaps**: there is little to batch, and the GC was cheap anyway. Expect no measurable change.
- **Very large objects** (big slices of pointers) are scanned the classic way, in chunks; Green Tea does not help them.
- **Heaps dominated by one huge map**: Swiss-table groups larger than 512 bytes fall outside the batched path.
- **Benchmarks that call `runtime.GC()`** measure forced, stop-the-world-ish cycles and can exaggerate or hide the difference; measure a realistic workload.
- **Memory use is unchanged**: Green Tea saves CPU, not heap. The heap goal is still decided by `GOGC` and `GOMEMLIMIT`.

### 2.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Turning Green Tea off "to be safe" | It is the default and well tested; only opt out for a measured regression, and report it |
| Expecting lower memory use from Green Tea | It reduces GC **CPU**; tune memory with `GOGC`/`GOMEMLIMIT` |
| Comparing two builds with a single run | Run each several times and compare with `benchstat` |
| Forgetting that `GOEXPERIMENT` is a build-time setting | Rebuild; setting it when running the binary does nothing |

### 2.9 Practice

1. Run the benchmark in 2.5 with `build(22)` and `GOMAXPROCS=1`, `2`, `4`. Does the advantage of Green Tea grow with more cores?
2. Change `Node` to hold a `[64]byte` payload (so nodes are about 88 bytes) and then a `[600]byte` payload (over 512 bytes). Compare GC CPU both ways for each. Explain the result with section 2.4.
3. Replace the pointer tree with a slice of nodes that use `int32` indexes instead of pointers. How much GC CPU is left, with either collector?
4. Use `GODEBUG=gctrace=1` on both builds and compare the "cpu" fields of the mark phase.

---

## 3. GOGC and GOMEMLIMIT

### 3.1 When does the GC run?

The GC does not run on a timer. It starts a new cycle when the heap has grown to the **heap goal** (also called the target heap size). The **pacer** computes that goal at the end of every cycle:

```text
Target heap memory = Live heap + (Live heap + GC roots) × GOGC / 100
```

- **Live heap**: the memory marked live in the last cycle.
- **GC roots**: scannable goroutine stacks and globals (included since Go 1.18).
- **GOGC**: a percentage, default **100**.

With 20 MiB live, 1 MiB of roots and `GOGC=100`: goal = 20 + 21 × 1 = 41 MiB. The program can allocate about 21 MiB of new objects before the next cycle. The pacer also starts marking a bit **before** the goal is reached, so that the concurrent mark finishes right around it.

A few more rules:

- The heap goal is never below **4 MiB** (the minimum heap), so small programs do not collect constantly.
- If no GC has happened for 2 minutes, one is forced.
- If a memory limit is set, the goal is also capped by it (3.4).

### 3.2 GOGC: the time/space trade-off

`GOGC` sets how much **extra** heap you accept in exchange for less frequent collection:

| `GOGC` | Heap goal (≈) | GC frequency | GC CPU | Memory |
| --- | --- | --- | --- | --- |
| 25 | live × 1.25 | 4× as often as 100 | high | low |
| 50 | live × 1.5 | 2× | higher | lower |
| **100** (default) | live × 2 | 1× | baseline | baseline |
| 200 | live × 3 | ½ | lower | higher |
| 400 | live × 5 | ¼ | low | high |
| `off` | unlimited | never (unless `GOMEMLIMIT`) | zero | grows forever |

The key insight: **the cost of one GC cycle depends mostly on the live heap** (what must be marked), not on how much garbage there is. So doubling `GOGC` roughly **halves the number of cycles** and the GC CPU, at the cost of more memory.

A measurement. A program with 10 MiB live data allocates 500 MiB of short-lived 10 KiB buffers, and records the peak of `/memory/classes/total:bytes` (all memory the runtime has from the OS):

```go
package main

import (
	"fmt"
	"runtime/metrics"
)

var (
	live [][]byte
	sink []byte
)

func main() {
	for range 10 { // 10 MiB live
		live = append(live, make([]byte, 1<<20))
	}
	peak := uint64(0)
	s := []metrics.Sample{{Name: "/memory/classes/total:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
	for i := range 50_000 { // 500 MiB of garbage
		sink = make([]byte, 10<<10)
		if i%1000 == 0 {
			metrics.Read(s)
			peak = max(peak, s[0].Value.Uint64())
		}
	}
	metrics.Read(s)
	fmt.Printf("GC cycles: %d, peak memory: ~%d MiB\n", s[1].Value.Uint64(), peak>>20)
}
```

```bash
go build -o gcpeak .
for e in "GOGC=100" "GOGC=400" "GOGC=off" "GOGC=off GOMEMLIMIT=64MiB" "GOGC=100 GOMEMLIMIT=64MiB" "GOGC=100 GOMEMLIMIT=16MiB"; do
  echo -n "$e: "; env $e ./gcpeak
done
```

Output (values vary a little between runs):

```text
GOGC=100: GC cycles: 44, peak memory: ~44 MiB
GOGC=400: GC cycles: 12, peak memory: ~88 MiB
GOGC=off: GC cycles: 0, peak memory: ~502 MiB
GOGC=off GOMEMLIMIT=64MiB: GC cycles: 11, peak memory: ~68 MiB
GOGC=100 GOMEMLIMIT=64MiB: GC cycles: 47, peak memory: ~44 MiB
GOGC=100 GOMEMLIMIT=16MiB: GC cycles: 309, peak memory: ~28 MiB
```

Read the table row by row:

1. **Default**: 44 cycles, about 44 MiB.
2. **`GOGC=400`**: a quarter of the cycles, twice the memory.
3. **`GOGC=off`**: no GC at all, and the program uses everything it ever allocated: 502 MiB.
4. **`GOGC=off` with a 64 MiB limit**: the GC only runs when memory approaches the limit. **Fewer cycles than the default** (11 vs 44) while staying near the limit. This is the most CPU-efficient setting when you know exactly how much memory you have.
5. **`GOGC=100` with a 64 MiB limit**: the limit is never reached, so it changes nothing.
6. **A 16 MiB limit**, below what the program needs (10 MiB live plus runtime overhead plus room to allocate): the GC runs **309 times** trying to stay under it, and still ends up at 28 MiB because the limit is **soft** (3.6). This is **thrashing**.

### 3.3 Setting GOGC

```bash
GOGC=200 ./server            # environment variable, read at startup
GOGC=off ./batch-job         # disables the GC (only safe with GOMEMLIMIT, or for short programs)
```

```go
import "runtime/debug"

old := debug.SetGCPercent(200) // returns the previous value; takes effect right away
debug.SetGCPercent(-1)         // off
```

`SetGCPercent` can be called at any time; it is cheap and useful for phases (raise it during a startup burst, lower it later).

### 3.4 GOMEMLIMIT: a soft memory limit (Go 1.19+)

`GOGC` alone has a weakness: it is **proportional**. If the live heap spikes (a big request, a cache warm-up), the heap goal doubles with it, and a container can run out of memory even though steady-state usage is small. Lowering `GOGC` for the rare spike wastes CPU all the rest of the time.

`GOMEMLIMIT` sets a limit on the **total memory the Go runtime uses**: heap, goroutine stacks, runtime metadata, everything the runtime got from the OS, minus memory already returned to it. In `runtime/metrics` terms:

```text
/memory/classes/total:bytes − /memory/classes/heap/released:bytes
```

When total memory approaches the limit, the GC runs **more often than `GOGC` would ask**, to stay under it. When memory is far from the limit, `GOGC` alone decides. You get the CPU efficiency of a high `GOGC` in the normal case and protection from spikes.

```bash
GOMEMLIMIT=900MiB ./server
GOMEMLIMIT=2GiB GOGC=off ./worker
```

Accepted units: `B`, `KiB`, `MiB`, `GiB`, `TiB` (binary, powers of 1024). A plain number means bytes. `KB`/`MB` are **not** accepted.

```go
import "runtime/debug"

old := debug.SetMemoryLimit(900 << 20) // bytes; returns the previous limit
current := debug.SetMemoryLimit(-1)     // a negative value only reads the current limit
```

The default limit is `math.MaxInt64`, effectively none.

### 3.5 Sizing for containers

For a service running alone in a container with a memory limit (Kubernetes `resources.limits.memory`):

1. Set `GOMEMLIMIT` to about **90 to 95%** of the container limit. Leave 5 to 10% headroom for memory the Go runtime does not know about: cgo allocations, memory-mapped files, the binary itself, thread stacks of the OS.
2. Keep `GOGC` at 100 (or raise it for less CPU, since the limit protects you), or set `GOGC=off` if the program is the only tenant and its live heap is well under the limit.
3. Monitor `/gc/heap/live:bytes`. If the live heap is close to the limit, no tuning helps: the GC will thrash. Give the container more memory or use less.

Kubernetes example. The simplest setup writes the value by hand, about 90% of the limit:

```yaml
resources:
  limits:
    memory: 1Gi
env:
  - name: GOMEMLIMIT
    value: "920MiB"      # ~90% of 1Gi, leaves headroom for non-Go memory
```

To follow the limit automatically, read it at startup and apply 90% in code:

```go
// containerLimit read from /sys/fs/cgroup/memory.max (cgroup v2) or from an
// env var filled with Kubernetes' resourceFieldRef: limits.memory
debug.SetMemoryLimit(int64(float64(containerLimit) * 0.9))
```

(Passing `limits.memory` straight into `GOMEMLIMIT` with `resourceFieldRef` works too, but then the Go limit equals the container limit, with no headroom.)

The Go runtime does **not** read the container's memory limit by itself (it does read the CPU limit for `GOMAXPROCS` since Go 1.25, see [04.scheduler](../04.scheduler/README.md#4-gomaxprocs-in-containers)). Libraries like `github.com/KimMachineGun/automemlimit` set `GOMEMLIMIT` from the cgroup.

### 3.6 Why the limit is soft: the GC CPU limiter

What should happen when the live heap itself exceeds the limit? A hard limit would make the GC run continuously, and the program would make no progress at all: an indefinite stall, worse than a crash.

So the limit is **soft**. The runtime caps the GC's CPU usage at roughly **50%** over a window of about `2 × GOMAXPROCS` CPU-seconds. When the GC would need more than that to stay under the limit, it stops trying, and memory grows past the limit. In the worst case, a misconfigured limit makes the program about **2× slower**, never stuck.

Consequences:

- `GOMEMLIMIT` does **not** prevent out-of-memory kills. It makes the GC work harder before you get there.
- Set it with headroom above the expected peak live heap.
- Watch `/gc/limiter/last-enabled:gc-cycle`: if it keeps changing, the limiter is active and the program is thrashing.

### 3.7 Recipes

| Situation | Settings |
| --- | --- |
| Default, unknown environment (CLI tools, libraries, desktop apps) | Nothing. Leave `GOGC=100`, no limit |
| Service alone in a container with a memory limit | `GOMEMLIMIT` = 90-95% of the container limit, `GOGC=100` |
| Same, and you want minimum GC CPU, live heap well under the limit | `GOMEMLIMIT` = 90-95% of the limit, `GOGC=off` |
| Memory is cheap, CPU is precious | `GOGC=200` to `400` |
| Memory is tight, CPU is plentiful | `GOGC=50` |
| Several programs share the memory | Keep a reasonable `GOGC`; a limit only for protection against spikes, not `GOGC=off` |
| Short batch job that allocates and exits | `GOGC=off` is fine if the total fits in memory |
| A program that must shrink after a spike | Nothing special; the scavenger returns memory gradually; `debug.FreeOSMemory()` if you must |

The old trick of allocating a large **"ballast"** (`ballast := make([]byte, 10<<30)`) to raise the heap goal is obsolete since Go 1.19: use `GOMEMLIMIT` with `GOGC=off` or a higher `GOGC` instead.

### 3.8 Returning memory to the OS

Freed heap memory first stays in the Go heap for reuse. The **scavenger** returns unused pages to the OS in the background, aiming to keep retained memory at about 10% over the heap goal, and more aggressively when a memory limit is close.

- On Linux it uses `madvise(MADV_DONTNEED)`: RSS drops immediately. `GODEBUG=madvdontneed=0` uses `MADV_FREE` instead (cheaper, but RSS only drops when the kernel needs the memory, which confuses monitoring).
- `GODEBUG=scavtrace=1` prints a line per cycle about scavenging.
- Linux **transparent huge pages** interact with this; Go 1.21+ handles the common kernel defaults well, and `GODEBUG=disablethp=1` disables huge pages for the heap if they cause overuse.
- Since Go 1.25 on Linux the runtime names its memory mappings (`[anon: Go: heap]` in `/proc/self/maps`), so you can see which memory belongs to the Go heap.

### 3.9 Edge cases

- **`GOGC=off` without a limit** means unlimited growth. Fine for a 2-second batch job, fatal for a server.
- **A memory limit below the runtime's own overhead** (a few MiB) cannot be met; the limiter kicks in immediately.
- **`GOMEMLIMIT` counts goroutine stacks.** A million goroutines at 8 KiB each is 8 GiB toward the limit.
- **cgo, `mmap`, and memory from `syscall`** are not counted; leave headroom.
- **Invalid values**: an unparsable `GOMEMLIMIT` (for example `1GB`) makes every start of the program crash with `fatal error: malformed GOMEMLIMIT` (the message continues with a pointer to `go doc runtime/debug.SetMemoryLimit`). A negative `GOGC` (like `-5`) is treated as `off`.
- **`debug.SetGCPercent` and `SetMemoryLimit` override the environment** from the moment they are called.
- **Tests and benchmarks** inherit `GOGC`/`GOMEMLIMIT` from the environment; set them explicitly when comparing results.
- **The heap goal is recomputed each cycle**, so a change takes full effect after the next GC.

### 3.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Setting `GOMEMLIMIT` equal to the container limit | Leave 5-10% headroom for non-Go memory |
| Using `GOMEMLIMIT` to "prevent OOM" when live heap is near the limit | The GC thrashes, then exceeds the limit anyway. Add memory or reduce usage |
| Writing `GOMEMLIMIT=1GB` | The program crashes at startup (`malformed GOMEMLIMIT`). Use binary units: `1GiB` |
| `GOGC=off` alone in a long-running service | Always pair it with `GOMEMLIMIT` |
| Lowering `GOGC` to fix a memory leak | A leak grows the live heap; `GOGC` only scales the extra. Find the leak with a heap profile |
| Using a heap ballast | `GOMEMLIMIT` replaced it in Go 1.19 |
| Tuning without measuring | Look at `gctrace` or `/cpu/classes/gc/total:cpu-seconds` and `/gc/heap/live:bytes` before and after |

### 3.11 Practice

1. Run the program in 3.2 with `GOGC` values 25, 50, 100, 200, 400, 800 and plot GC cycles against peak memory. Where is the curve's knee?
2. Find the smallest `GOMEMLIMIT` that keeps the GC under 100 cycles with `GOGC=off`.
3. Add a sudden 100 MiB live spike in the middle of the program. Compare `GOGC=100` alone with `GOGC=200 GOMEMLIMIT=180MiB`.
4. Write a small HTTP server that reads its container memory limit from `/sys/fs/cgroup/memory.max` and sets `debug.SetMemoryLimit` to 90% of it.
5. Show that `GOMEMLIMIT` counts goroutine stacks: start 100,000 blocked goroutines with a tight limit and watch the GC cycle count.

---

## 4. Finalizers and runtime.AddCleanup

### 4.1 Why attach code to the GC at all?

Some Go objects wrap a **resource the GC does not manage**: an OS file descriptor, a C allocation made through cgo, a handle in another process, a memory-mapped region. The right way to release such resources is **explicitly**: `defer f.Close()`. But as a safety net, a library may want to release the resource if the user forgets to, once the wrapper object becomes unreachable.

Go offers three tools for that, plus two related ones:

| Tool | Since | Purpose |
| --- | --- | --- |
| `runtime.SetFinalizer(obj, f)` | 1.0 | Run `f(obj)` once `obj` becomes unreachable. Old API with many traps |
| **`runtime.AddCleanup(ptr, f, arg)`** | **1.24** | Run `f(arg)` once `ptr`'s object becomes unreachable. The modern replacement |
| `runtime.KeepAlive(x)` | 1.7 | Make sure `x` stays reachable up to a point |
| `weak.Pointer[T]` (`weak.Make`) | 1.24 | Refer to an object **without** keeping it alive |
| `unique.Handle[T]` (`unique.Make`) | 1.23 | Canonicalise (intern) comparable values; built on weak pointers and cleanups |

**The rule that comes before everything else**: never rely on finalizers or cleanups to release resources. They may run late, or **never** (for example, if the program exits first, or the GC does not run). They are a safety net and a debugging aid. Always give your type a `Close` method.

### 4.2 `runtime.AddCleanup`

```go
func AddCleanup[T, S any](ptr *T, cleanup func(S), arg S) Cleanup
```

"Some time after `ptr` is no longer reachable, call `cleanup(arg)` in a separate goroutine." The pattern: `ptr` is the Go wrapper, `arg` is the raw resource (an fd number, a C pointer), **not** the wrapper itself.

```go
package main

import (
	"fmt"
	"runtime"
	"time"
	"weak"
)

type File struct {
	fd   int
	name string
}

func Open(name string, fd int) *File {
	f := &File{fd: fd, name: name}
	// The cleanup gets the fd (a copy), never f itself.
	runtime.AddCleanup(f, func(fd int) {
		fmt.Println("cleanup: closing fd", fd)
	}, f.fd)
	return f
}

func main() {
	f := Open("data.txt", 7)
	wp := weak.Make(f)
	fmt.Println("weak value while f is alive:", wp.Value().name)

	f = nil      // drop the only strong reference
	runtime.GC() // object unreachable: cleanup queued, weak pointer cleared
	time.Sleep(10 * time.Millisecond)

	fmt.Println("weak value after GC:", wp.Value())
}
```

Output:

```text
weak value while f is alive: data.txt
cleanup: closing fd 7
weak value after GC: <nil>
```

(`time.Sleep` gives the cleanup goroutine a moment to run; in real code you never wait for cleanups.)

Rules of `AddCleanup`:

1. **`ptr` must not be reachable from `cleanup` or `arg`.** If it is, the object can never become unreachable and the cleanup never runs. As a guard against the simplest case, `AddCleanup` **panics if `arg == ptr`**:

```text
runtime.AddCleanup: ptr is equal to arg, cleanup will never run
```

   The subtle case is a **closure that captures `ptr`** (`func(int) { fmt.Println(f.name) }`): no panic, the cleanup silently never runs.
2. **Several cleanups** can be attached to the same object, and to **interior pointers** (`&obj.field`).
3. Cleanups run in **no particular order**, even for objects that point to each other, and since Go 1.25 **concurrently and in parallel** with each other. A cleanup that blocks for a long time should start its own goroutine.
4. Objects in **cycles** are collected normally (unlike finalizers, 4.4).
5. The object's memory is freed **in the same cycle** it becomes unreachable; the cleanup does not delay it (unlike finalizers).
6. `AddCleanup` returns a `Cleanup` value with a **`Stop()`** method that cancels the cleanup (useful when the resource is released explicitly by `Close`). `Stop` only works if `ptr` is still reachable when you call it (keep it alive across the call).
7. A cleanup is **not guaranteed to run** before the program exits.
8. Not guaranteed for **zero-size** objects, for objects in **global variables initialised at package level** (may be linker-allocated), and for **tiny objects** (under 16 bytes and pointer-free) that share an allocation block with other live tiny objects.

The tiny-object trap, found by `GODEBUG=checkfinalizers=1`:

```text
WARNING: LIKELY CLEANUP/FINALIZER ISSUES

Value of type main.Res at 0x11d42b7560e8
  is in a tiny block with other (possibly long-lived) values

Has cleanup at 0x7f5c79a69bc0
  main.main.func1()
      /tmp/w/fin/main.go:13 +0x0
```

`type Res struct{ id int }` is 8 bytes without pointers, so it came from the tiny allocator and shares a 16-byte block with something else. Attach cleanups to real wrapper objects that contain a pointer or are at least 16 bytes.

### 4.3 A complete resource wrapper

Combining explicit `Close`, a safety-net cleanup, and `Stop`:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

type handle int // the raw resource, e.g. an OS file descriptor

func osClose(h handle) { fmt.Println("released handle", h) }

type Resource struct {
	name    string
	h       handle
	cleanup runtime.Cleanup
	once    sync.Once
}

func Acquire(name string, h handle) *Resource {
	r := &Resource{name: name, h: h}
	// Safety net: if the user forgets Close, release the handle after r is collected.
	r.cleanup = runtime.AddCleanup(r, func(h handle) {
		fmt.Println("leak detected: resource was not closed")
		osClose(h)
	}, h)
	return r
}

// Close releases the handle exactly once and cancels the safety net.
func (r *Resource) Close() {
	r.once.Do(func() {
		r.cleanup.Stop() // r is reachable here (it is the receiver)
		osClose(r.h)
	})
}

func main() {
	r := Acquire("db", 42)
	defer r.Close() // the normal path
	fmt.Println("using", r.name)
}
```

Output:

```text
using db
released handle 42
```

`os.File` in the standard library works the same way: `Close` releases the descriptor; a cleanup closes it only if you forget.

### 4.4 `runtime.SetFinalizer` and its traps

```go
func SetFinalizer(obj any, finalizer any)
```

"When `obj` becomes unreachable, call `finalizer(obj)`." It still works and you will see it in older code, but **new code should use `AddCleanup`**. The traps, all of which `AddCleanup` avoids:

| Trap | What happens |
| --- | --- |
| **Resurrection** | The finalizer receives `obj` itself, so `obj` becomes reachable again during the finalizer. The memory can only be freed in a **later** cycle: at least 2 cycles to free, and everything `obj` points to waits too |
| **Cycles leak** | If two objects with finalizers point to each other (or one points to itself), **neither finalizer ever runs and neither object is ever freed** |
| **One per object** | Only one finalizer per object; `SetFinalizer(obj, nil)` removes it |
| **Must be the start of an allocation** | `obj` must be a pointer to the beginning of an object from `new`, a composite literal or `make`; interior pointers panic or are ignored |
| **One goroutine** | All finalizers run sequentially on a single goroutine; one slow finalizer delays all others |
| **Ordering** | If A points to B and both have finalizers, only A's runs first; B's runs in a later cycle |

The cycle leak, demonstrated next to `AddCleanup`:

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

type Node struct {
	name string
	next *Node
}

func gc() { runtime.GC(); time.Sleep(20 * time.Millisecond) }

func main() {
	// SetFinalizer on two objects in a cycle: neither finalizer ever runs.
	a, b := &Node{name: "a"}, &Node{name: "b"}
	a.next, b.next = b, a
	runtime.SetFinalizer(a, func(n *Node) { fmt.Println("finalizer", n.name) })
	runtime.SetFinalizer(b, func(n *Node) { fmt.Println("finalizer", n.name) })
	a, b = nil, nil

	// AddCleanup on two objects in a cycle: both cleanups run.
	c, d := &Node{name: "c"}, &Node{name: "d"}
	c.next, d.next = d, c
	runtime.AddCleanup(c, func(name string) { fmt.Println("cleanup", name) }, "c")
	runtime.AddCleanup(d, func(name string) { fmt.Println("cleanup", name) }, "d")
	c, d = nil, nil

	gc()
	gc()
	fmt.Println("done")
}
```

Output (the two cleanup lines may appear in either order):

```text
cleanup c
cleanup d
done
```

The finalizers of `a` and `b` never run, and their memory is never freed.

If an object has **both** a finalizer and cleanups, the cleanups run only after the object has been finalized and becomes unreachable again.

### 4.5 Unreachable earlier than you think: `runtime.KeepAlive`

An object can become unreachable **while a method on it is still running**, as soon as the code no longer uses the object itself. This is the most surprising GC behaviour, and it bites code that extracts a raw resource (like an fd) and keeps using only that:

```go
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

var closed [10]atomic.Bool // pretend OS: closed[fd] is true once fd is closed

type File struct {
	fd   int
	name string
}

func Open(name string, fd int) *File {
	f := &File{fd: fd, name: name}
	runtime.AddCleanup(f, func(fd int) { closed[fd].Store(true) }, fd)
	return f
}

func read(fd int) string {
	runtime.GC() // a GC happens to run right now
	time.Sleep(10 * time.Millisecond)
	if closed[fd].Load() {
		return "read FAILED: fd already closed"
	}
	return "read ok"
}

func main() {
	f := Open("a.txt", 3)
	fmt.Println("without KeepAlive:", read(f.fd)) // f is not used after this line

	g := Open("b.txt", 4)
	fmt.Println("with KeepAlive:   ", read(g.fd))
	runtime.KeepAlive(g) // g stays reachable until here
}
```

Output:

```text
without KeepAlive: read FAILED: fd already closed
with KeepAlive:    read ok
```

After `f.fd` is read, `f` itself is never used again, so the GC may collect it and run its cleanup **while `read` is still using the fd**. `runtime.KeepAlive(g)` is a no-op function the compiler cannot optimise away; it makes `g` reachable until that line. Rule: **when you pass a raw resource taken from an object with a cleanup or finalizer to a function, call `runtime.KeepAlive(obj)` after the last use of the resource.** The standard library does exactly this in `os` and `net`.

### 4.6 Weak pointers (Go 1.24+)

A weak pointer refers to an object **without keeping it alive**:

```go
wp := weak.Make(p)   // p is a *T; wp is a weak.Pointer[T]
q := wp.Value()      // a strong *T if the object is still alive, nil once it was collected
```

- `weak.Make(nil)` gives a weak pointer whose `Value` is nil.
- Two weak pointers made from the same object (or interior pointers to the same place) compare **equal**, even after the object is gone, so they work as **map keys**.
- When the object becomes unreachable, all weak pointers to it start returning `nil` at the same moment, before any cleanup for it runs.
- If the object has a **finalizer**, weak pointers to it are cleared **before** the finalizer runs; a resurrected object does not get its weak pointers back.

Typical use: a **cache that does not keep its values alive**. Combine a map of weak pointers with a cleanup that removes the map entry:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"
)

type Image struct {
	name   string
	pixels []byte
}

// Cache maps names to images, but never keeps an image alive by itself.
type Cache struct {
	mu sync.Mutex
	m  map[string]weak.Pointer[Image]
}

func (c *Cache) Get(name string) *Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wp, ok := c.m[name]; ok {
		if img := wp.Value(); img != nil {
			return img // still alive: reuse it
		}
	}
	img := &Image{name: name, pixels: make([]byte, 1<<20)}
	wp := weak.Make(img)
	c.m[name] = wp
	runtime.AddCleanup(img, func(name string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.m[name] == wp { // only delete our own entry, not a newer one
			delete(c.m, name)
		}
	}, name)
	return img
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}

func main() {
	c := &Cache{m: map[string]weak.Pointer[Image]{}}
	a := c.Get("logo.png")
	b := c.Get("logo.png")
	fmt.Println("same image:", a == b, " entries:", c.Len())

	a, b = nil, nil // nobody uses the image any more
	runtime.GC()
	time.Sleep(10 * time.Millisecond)
	fmt.Println("entries after GC:", c.Len())
}
```

Output:

```text
same image: true  entries: 1
entries after GC: 0
```

This is the shape of a **canonicalisation map**: everyone asking for `"logo.png"` gets the same object while anyone still uses it, and the memory is released when nobody does.

### 4.7 `unique`: interning built on weak pointers (Go 1.23+)

For **comparable values** (strings, structs of comparable fields), the `unique` package does this for you:

```go
package main

import (
	"fmt"
	"unique"
)

func main() {
	a := unique.Make("us-east-1")
	b := unique.Make(string([]byte("us-east-1"))) // a different string with the same contents
	fmt.Println(a == b)                           // handles compare by pointer: very fast
	fmt.Println(a.Value())                        // get the value back
}
```

Output:

```text
true
us-east-1
```

`unique.Handle[T]` values are small (one pointer), compare in constant time, and the canonical copy is freed when no handle refers to it any more. Use it to deduplicate repeated strings from parsing (hostnames, label names, enum-like values) and save memory. `net/netip` uses it for IPv6 zone names.

### 4.8 Debugging: `GODEBUG=checkfinalizers=1` (Go 1.25+)

With `checkfinalizers=1`, the runtime runs extra checks during each GC and reports likely bugs: a finalizer or cleanup that can reach its own object (it will never run), objects in tiny blocks, and more. It also prints the length of the finalizer and cleanup queues once per GC (lines starting with `checkfinalizers:`), which shows when finalizers or cleanups fall behind.

```bash
GODEBUG=checkfinalizers=1 go test ./...
```

Example report for a finalizer whose closure refers to its object:

```text
WARNING: LIKELY CLEANUP/FINALIZER ISSUES

Value of type main.Node at 0x249656c1a030
  is reachable from finalizer

Has finalizer at 0x7f6c919e4070
  main.main.func1()
      /tmp/w/fin/main.go:20 +0x0
created at:
  main.main()
```

It is slow (it runs extra stop-the-world collections), so use it in tests and debugging, not in production.

### 4.9 Edge cases

- **Program exit does not run cleanups or finalizers.** `os.Exit` and returning from `main` skip them all.
- **A blocked or slow cleanup** delays the cleanup queue; a slow **finalizer** delays **all** finalizers (single goroutine).
- **Panics in a cleanup or finalizer crash the program** (they run in their own goroutine).
- **Cleanups run on a goroutine you do not control**: protect shared data with locks, as in the weak cache.
- **Objects allocated by `unique`, `sync.Pool`** and the runtime itself may have their own cleanups; do not attach finalizers to objects you did not allocate.
- **`SetFinalizer` on an object that already has one** panics; set `nil` first.
- **Interior pointer with `AddCleanup`** keeps working: `runtime.AddCleanup(&obj.buf[0], ...)` fires when the whole object is unreachable.
- **Go 1.27's goroutine leak profile** uses the same reachability machinery: goroutines blocked on channels or locks that are unreachable from any runnable goroutine are reported as leaked ([02.advanced/05.concurrency](../../02.advanced/05.concurrency/README.md#16-goroutine-leaks)).

### 4.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using finalizers or cleanups instead of `Close` | Always offer `Close`; the cleanup is only a safety net |
| Capturing the object in the cleanup closure | Pass what you need as `arg`; never reference `ptr` from the closure |
| Passing `ptr` as `arg` | Panics; pass the raw resource instead |
| Using `SetFinalizer` in new code | `AddCleanup` |
| Objects with finalizers pointing to each other | They leak; use `AddCleanup`, or break the cycle |
| Using a raw resource after the last use of its wrapper | `runtime.KeepAlive(wrapper)` after the last use |
| Attaching cleanups to tiny pointer-free values (`*int`, small structs) | Attach them to a real wrapper struct; check with `checkfinalizers=1` |
| A weak cache without a cleanup to remove dead entries | Entries with dead weak pointers pile up in the map forever |
| Waiting for a cleanup with `time.Sleep` in production code | Cleanups are not for control flow; use explicit signals |

### 4.11 Practice

1. Write a wrapper around a temporary file that deletes the file in `Close`, and also in a cleanup if `Close` was forgotten. Test both paths.
2. Reproduce the `SetFinalizer` cycle leak, measure the leaked memory with `/gc/heap/live:bytes` after many iterations, then switch to `AddCleanup`.
3. Remove `runtime.KeepAlive` from a function that passes an fd to a syscall-like function, and make the bug appear reliably with `runtime.GC()`.
4. Extend the weak cache with a statistics counter for hits and misses. Run a loop that requests 10 names randomly while keeping only the last 3 alive, and print the hit rate.
5. Use `unique.Make` to intern 1 million strings drawn from 100 distinct values. Compare `/gc/heap/live:bytes` with storing the strings directly.
6. Run a test suite with `GODEBUG=checkfinalizers=1` and fix whatever it reports.

---

## Summary

- Go's GC is a **concurrent, tri-color, mark-and-sweep** collector: precise, parallel, non-moving and non-generational. An object lives as long as it is **reachable** from roots (globals, goroutine stacks); cycles are collected.
- A cycle has two tiny **stop-the-world** pauses around a **concurrent mark** (25% of Ps plus assists from allocating goroutines, with a **write barrier** shading old and new pointers) and is followed by **concurrent sweeping**. Read it with `GODEBUG=gctrace=1`; monitor it with `runtime/metrics`.
- **Green Tea** (default since Go 1.26) scans **spans of small objects** in batches through a FIFO queue, with better locality, scaling and SIMD: 10 to 40% less GC CPU for pointer-rich heaps. It changes how marking works, not what is collected or how memory is tuned.
- The **heap goal** is `live + (live + roots) × GOGC/100`, minimum 4 MiB. **GOGC** trades CPU for memory. **GOMEMLIMIT** caps total runtime memory softly; the GC CPU limiter (about 50%) prevents a total stall. In containers, set `GOMEMLIMIT` to 90-95% of the limit.
- **`runtime.AddCleanup`** replaces `SetFinalizer`: no resurrection, no cycle leaks, several per object, cancellable. Never let the cleanup reach its object; use **`runtime.KeepAlive`** when you use a raw resource after the last use of its wrapper; never rely on cleanups instead of `Close`.
- **Weak pointers** (`weak.Make`) and **`unique.Make`** build caches and interning tables that do not keep values alive. **`GODEBUG=checkfinalizers=1`** finds common mistakes.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can explain reachability, the tri-color invariant and why the write barrier is needed.
- [ ] You can read every field of a `gctrace` line.
- [ ] You can explain what Green Tea changes and which programs benefit.
- [ ] You can compute the heap goal for a given live heap and `GOGC`, and choose `GOGC`/`GOMEMLIMIT` for a container.
- [ ] You can write a resource wrapper with `Close`, a cleanup safety net, `Stop` and `KeepAlive`.
- [ ] You have solved the practice questions in each section.

---

[← 02.memory](../02.memory/README.md) | [↑ 03.pro](../README.md) | [04.scheduler →](../04.scheduler/README.md)
