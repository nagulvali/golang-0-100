# Scheduler

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> All examples are tested with **Go 1.27** on linux/amd64 with 4 CPUs. Features that need a newer Go are marked with the version that added them. Scheduler behaviour (which goroutine runs when, thread counts, timings) is **not** part of the language spec; where an example depends on it, the text says so. Do not build programs that rely on scheduling order.

## Goal

Understand how the Go runtime runs millions of goroutines on a handful of OS threads: the G-M-P model, how goroutines are preempted and how idle processors steal work, how goroutine stacks start tiny and grow, and how `GOMAXPROCS` is chosen, especially in containers. After this topic you can read `schedtrace` output, explain thread counts and CPU throttling, and avoid the classic scheduler pitfalls.

## Contents

- [Quick reference](#quick-reference)
  - [Go version notes for this topic](#go-version-notes-for-this-topic)
- [1. The G-M-P model](#1-the-g-m-p-model)
  - [1.1 Why Go needs its own scheduler](#11-why-go-needs-its-own-scheduler)
  - [1.2 The three letters](#12-the-three-letters)
  - [1.3 Goroutine states](#13-goroutine-states)
  - [1.4 The scheduling loop](#14-the-scheduling-loop)
  - [1.5 `runnext`: why the last goroutine created often runs first](#15-runnext-why-the-last-goroutine-created-often-runs-first)
  - [1.6 Blocking system calls: hand-off](#16-blocking-system-calls-hand-off)
  - [1.7 `sysmon`: the watchdog](#17-sysmon-the-watchdog)
  - [1.8 g0, m0 and system stacks](#18-g0-m0-and-system-stacks)
  - [1.9 `runtime.LockOSThread`](#19-runtimelockosthread)
  - [1.10 Goroutines have no IDs, and no priorities](#110-goroutines-have-no-ids-and-no-priorities)
  - [1.11 Timers and the netpoller](#111-timers-and-the-netpoller)
  - [1.12 Watching the scheduler: `runtime/metrics`](#112-watching-the-scheduler-runtimemetrics)
  - [1.13 Watching the scheduler: `schedtrace`](#113-watching-the-scheduler-schedtrace)
  - [1.14 Edge cases](#114-edge-cases)
  - [1.15 Common mistakes](#115-common-mistakes)
  - [1.16 Practice](#116-practice)
- [2. Preemption and work stealing](#2-preemption-and-work-stealing)
  - [2.1 Why preemption is needed](#21-why-preemption-is-needed)
  - [2.2 Cooperative preemption: the stack-check trick](#22-cooperative-preemption-the-stack-check-trick)
  - [2.3 Asynchronous preemption (Go 1.14+)](#23-asynchronous-preemption-go-114)
  - [2.4 Explicit yielding: `runtime.Gosched`](#24-explicit-yielding-runtimegosched)
  - [2.5 Work stealing](#25-work-stealing)
  - [2.6 Spinning threads](#26-spinning-threads)
  - [2.7 Fairness rules in one place](#27-fairness-rules-in-one-place)
  - [2.8 Edge cases](#28-edge-cases)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Goroutine stacks](#3-goroutine-stacks)
  - [3.1 Small stacks that grow](#31-small-stacks-that-grow)
  - [3.2 How a stack grows: copy to a bigger one](#32-how-a-stack-grows-copy-to-a-bigger-one)
  - [3.3 Why copying and not segments](#33-why-copying-and-not-segments)
  - [3.4 How a stack shrinks](#34-how-a-stack-shrinks)
  - [3.5 Maximum stack size and stack overflow](#35-maximum-stack-size-and-stack-overflow)
  - [3.6 Costs and practical advice](#36-costs-and-practical-advice)
  - [3.7 Edge cases](#37-edge-cases)
  - [3.8 Common mistakes](#38-common-mistakes)
  - [3.9 Practice](#39-practice)
- [4. GOMAXPROCS in containers](#4-gomaxprocs-in-containers)
  - [4.1 What GOMAXPROCS controls, and what it does not](#41-what-gomaxprocs-controls-and-what-it-does-not)
  - [4.2 The default value](#42-the-default-value)
  - [4.3 The container problem](#43-the-container-problem)
  - [4.4 How Go 1.25+ computes the default](#44-how-go-125-computes-the-default)
  - [4.5 When the automatic behaviour is off](#45-when-the-automatic-behaviour-is-off)
  - [4.6 What to do in practice](#46-what-to-do-in-practice)
  - [4.7 Edge cases](#47-edge-cases)
  - [4.8 Common mistakes](#48-common-mistakes)
  - [4.9 Practice](#49-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You want to... | Run or write | Since |
| --- | --- | --- |
| Read the number of Ps | `runtime.GOMAXPROCS(0)` | |
| Set it | `GOMAXPROCS=4 ./app` or `runtime.GOMAXPROCS(4)` | |
| Go back to the automatic default | `runtime.SetDefaultGOMAXPROCS()` | **1.25** |
| Count goroutines | `runtime.NumGoroutine()`, `/sched/goroutines:goroutines` | |
| Goroutines by state | `/sched/goroutines/{running,runnable,waiting,not-in-go}:goroutines` | **1.26** |
| OS threads in use | `/sched/threads/total:threads` | **1.26** |
| Scheduling latency histogram | `/sched/latencies:seconds` | 1.17 |
| Print scheduler state every second | `GODEBUG=schedtrace=1000 ./app` | |
| ... with every P, M and G | `GODEBUG=schedtrace=1000,scheddetail=1 ./app` | |
| Yield the processor | `runtime.Gosched()` | |
| Pin a goroutine to its OS thread | `runtime.LockOSThread()` / `UnlockOSThread()` | |
| Disable async preemption (debugging) | `GODEBUG=asyncpreemptoff=1` | 1.14 |
| Limit a goroutine's stack | `debug.SetMaxStack(bytes)` | |
| See everything the scheduler did | `runtime/trace` + `go tool trace` | |
| Ignore the container CPU limit | `GODEBUG=containermaxprocs=0` | 1.25 |
| Stop GOMAXPROCS from changing at run time | `GODEBUG=updatemaxprocs=0` | 1.25 |

### Go version notes for this topic

| Version | What changed in the scheduler |
| --- | --- |
| 1.1 | The G-M-P scheduler with per-P run queues and work stealing (Dmitry Vyukov's design). |
| 1.2 | Preemption at function calls (cooperative). |
| 1.4 | Contiguous, copying stacks replace segmented stacks. |
| 1.5 | `GOMAXPROCS` defaults to the number of CPUs (was 1). |
| 1.14 | **Asynchronous preemption** with signals: tight loops can be interrupted. Faster timers (per-P timer heaps). |
| 1.19 | Initial goroutine stack size adapts to the average stack use (`adaptivestackstart`). |
| 1.25 | **Container-aware `GOMAXPROCS`**: respects cgroup CPU limits, and updates when the limit or the CPU count changes. `runtime.SetDefaultGOMAXPROCS`. Trace flight recorder. |
| 1.26 | Scheduler metrics: goroutines by state, threads, goroutines created. `tracebacklabels` setting. |
| 1.27 | Goroutine leak profile is GA. Tracebacks show goroutine labels by default. |

---

## 1. The G-M-P model

### 1.1 Why Go needs its own scheduler

The operating system already schedules threads. Why does Go add another scheduler on top?

| OS threads | Goroutines |
| --- | --- |
| Stack of 1 to 8 MB reserved up front | Stack starts at 2 KiB and grows on demand |
| Created and switched by the kernel: a system call, then a context switch of 1 to 5 µs | Created and switched in user space by the runtime: roughly 100 to 300 ns |
| Tens of thousands per machine is a lot | Millions per process is normal |
| The kernel knows nothing about channels or locks | The runtime parks a goroutine blocked on a channel and wakes it directly |

So Go uses **M:N scheduling**: M goroutines are multiplexed onto N OS threads. The runtime decides which goroutine runs on which thread, and it can do smart things the kernel cannot: hand a value directly from a sender to a waiting receiver, run the receiver next on the same core, park thousands of goroutines waiting for network data without a single thread, and so on.

### 1.2 The three letters

| Letter | Runtime type | What it is | How many |
| --- | --- | --- | --- |
| **G** | `runtime.g` | A **goroutine**: its stack, saved registers (program counter, stack pointer), status, and what it is waiting for | As many as you create |
| **M** | `runtime.m` | A **machine**: an OS thread. Only an M executes code | Created as needed; usually a few more than `GOMAXPROCS`; max 10,000 by default (`debug.SetMaxThreads`) |
| **P** | `runtime.p` | A **processor**: the right to run Go code, plus local resources: a run queue of Gs, an allocation cache (`mcache`), timers, GC work buffers | Exactly **`GOMAXPROCS`** |

The central rule: **an M must hold a P to run Go code**. So `GOMAXPROCS` is the maximum number of goroutines **executing Go code at the same instant**. Threads blocked in system calls or in C code (cgo) do not hold a P, so there can be many more Ms than Ps.

```text
              global run queue (lock-protected): G G G
                               │
      ┌────────────────────────┼────────────────────────┐
      ▼                        ▼                        ▼
 ┌─────────┐              ┌─────────┐              ┌─────────┐
 │   P0    │              │   P1    │              │   P2    │      GOMAXPROCS = 3
 │ runnext │ G            │ runnext │ -            │ runnext │ -
 │ local q │ G G G        │ local q │ G            │ local q │ (empty → steals)
 │ mcache  │              │ mcache  │              │ mcache  │
 └────┬────┘              └────┬────┘              └────┬────┘
      │                        │                        │
   ┌──┴──┐                  ┌──┴──┐                  ┌──┴──┐
   │ M0  │ running G        │ M1  │ running G        │ M2  │ spinning, looking for work
   └─────┘                  └─────┘                  └─────┘

   M3 (no P): blocked in a read() system call with its G
   M4 (no P): sysmon, the monitor thread
   netpoller: Gs waiting for network I/O, no thread at all
```

Why the P exists (the original 2012 scheduler had only G and M): resources that should be per-CPU, not per-thread. If the allocation cache and run queue belonged to the M, then 1,000 threads blocked in system calls would each own a cache. With Ps, there are exactly `GOMAXPROCS` of them, and a thread that blocks **hands its P to another thread**.

### 1.3 Goroutine states

| State | Meaning | Where the G is |
| --- | --- | --- |
| **Runnable** | Ready to run, waiting for a P | In a P's `runnext` slot, a local run queue, or the global queue |
| **Running** | Executing on an M with a P | On the M |
| **Waiting** | Blocked: channel, mutex, `select`, `time.Sleep`, network I/O, `sync.Cond`, GC assist... | Nowhere: referenced from the thing it waits on (a channel's wait queue, a timer, the netpoller) |
| **Syscall** | In a system call; holds an M but not necessarily a P | On its M |
| **Dead** | Finished; kept in a free list to reuse its struct and stack | A per-P free list |

A waiting goroutine costs **no CPU** and no thread: just its stack and its `g` struct. That is why a server can have 100,000 idle connections, one goroutine each.

### 1.4 The scheduling loop

Each M with a P repeats: find a runnable G, run it until it blocks, yields, or is preempted, then find the next. The core is `runtime.schedule` → `findRunnable`, which looks in this order:

```text
findRunnable (simplified):
 1. Every 61st schedule on this P: take one G from the GLOBAL queue        ← fairness for the global queue
 2. runnext slot of this P                                                  ← "run this next" (see 1.5)
 3. LOCAL run queue of this P (256 slots, lock-free ring)
 4. GLOBAL run queue (takes a batch)
 5. NETPOLLER: any goroutines whose network I/O is ready?                   ← non-blocking check
 6. STEAL from other Ps: pick victims in random order, take HALF of their    ← work stealing (section 2)
    local queue (or their runnext, or ready timers)
 7. Nothing anywhere: check once more, release the P, and park the M (sleep)
```

Where new goroutines go:

- `go f()` puts the new G in the **`runnext`** slot of the current P (pushing the previous `runnext` into the local queue).
- When the local queue (256 entries) is full, **half of it** is moved to the global queue.
- Goroutines woken by the netpoller, by timers, or coming back from long system calls without a P go to a P's queue or the global queue.

### 1.5 `runnext`: why the last goroutine created often runs first

With `GOMAXPROCS=1` you can see the queue order. Five goroutines are created, then `main` blocks:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1) // one P: goroutines run one at a time, in scheduler order
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() { fmt.Print(i, " ") })
	}
	wg.Wait() // main blocks: the P picks the next goroutine
	fmt.Println()
}
```

Output (with Go 1.27; **an implementation detail**, never rely on it):

```text
4 0 1 2 3
```

Each `go` statement puts the new G into `runnext`, kicking the previous one into the local queue. So the last one created (4) is in `runnext` and runs first, then the local queue in FIFO order (0, 1, 2, 3).

The reason for `runnext`: in a producer-consumer pair, when goroutine A sends on a channel and wakes goroutine B, running B **next, on the same P** keeps the data hot in the CPU cache and makes ping-pong communication fast. To stop two goroutines from monopolising a P by waking each other forever, a G started from `runnext` **inherits the remaining time slice** of the current one, so the pair together is still preempted after about 10 ms.

### 1.6 Blocking system calls: hand-off

When a goroutine makes a **blocking** system call (a file read on Linux, `syscall.Read` on a pipe, `fsync`, DNS through cgo...), its M is stuck in the kernel. The P must not be stuck with it:

```text
before:            M0 + P0 running G1                       M1 idle
G1 calls read():   M0 enters the kernel holding P0
sysmon notices (≥ 20 µs, or immediately if work is waiting):
                   P0 is taken from M0 and handed to M1     ("hand-off")
                   M1 + P0 run other goroutines
read() returns:    M0 tries to get a P back (its old one, or any idle one);
                   if none is free, G1 goes to the global queue and M0 parks
```

So blocking system calls **cost threads**, not Ps. A program with many goroutines in blocking syscalls has many threads, and Go creates them on demand (up to the 10,000 limit, after which the program crashes with `thread exhaustion`).

The **network poller** avoids this for network I/O: sockets are non-blocking, and a goroutine that would block is parked and registered with epoll (Linux), kqueue (BSD/macOS) or IOCP (Windows). No thread waits. The difference is easy to see:

```go
package main

import (
	"fmt"
	"net"
	"runtime/metrics"
	"syscall"
	"time"
)

func threads() uint64 {
	s := []metrics.Sample{{Name: "/sched/threads/total:threads"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func main() {
	fmt.Println("threads at start:            ", threads())

	// 50 goroutines waiting on the network: parked in the netpoller, no threads needed.
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	for range 50 {
		go func() {
			c, err := net.Dial("tcp", ln.Addr().String())
			if err == nil {
				c.Read(make([]byte, 1)) // blocks: the server never writes
			}
		}()
	}
	for range 50 {
		go ln.Accept()
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after 50 blocked net reads:  ", threads())

	// 50 goroutines blocked in a raw blocking system call: each one holds an OS thread.
	for range 50 {
		var p [2]int
		syscall.Pipe(p[:]) // a blocking pipe, not registered with the netpoller
		go func() {
			buf := make([]byte, 1)
			syscall.Read(p[0], buf) // blocks the thread inside the kernel
		}()
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after 50 blocking syscalls:  ", threads())
}
```

Output (thread counts can differ by one or two):

```text
threads at start:             6
after 50 blocked net reads:   7
after 50 blocking syscalls:   54
```

100 goroutines waiting on sockets: one extra thread. 50 goroutines in blocking system calls: 50 extra threads. (Pipes and files opened with `os.Pipe`/`os.Open` use the poller where the OS supports it; the example uses raw `syscall` calls to show the blocking case. Regular files on Linux are always blocking.)

**cgo calls** behave like system calls: the M leaves its P while in C code (Go 1.26 made the cgo call overhead about 30% cheaper).

### 1.7 `sysmon`: the watchdog

`sysmon` is a special M that runs **without a P**, waking every 20 µs to 10 ms (it sleeps longer when the program is idle). Its jobs:

- **Retake Ps** from Ms stuck in system calls (hand-off, 1.6).
- **Preempt** goroutines that have run for more than **10 ms** (section 2).
- **Poll the network** if nobody has for more than 10 ms, so ready I/O is not delayed.
- **Force a GC** if none has run for 2 minutes.
- Wake the **scavenger** that returns memory to the OS.
- Re-check **`GOMAXPROCS`** about once per second (Go 1.25+, section 4).

### 1.8 g0, m0 and system stacks

- Every M has a special goroutine **`g0`** with a large, fixed-size stack (the OS thread's stack, or 16 KiB on some platforms). The scheduler itself, stack growth and parts of the GC run on `g0`, so that runtime code never needs to grow a goroutine stack.
- **`m0`** is the first thread of the process, and the main goroutine starts on it.
- Signal handling uses a dedicated signal stack (`gsignal`).

### 1.9 `runtime.LockOSThread`

`LockOSThread` wires the calling goroutine to its current OS thread: the goroutine always runs on that M, and no other goroutine runs on that M, until `UnlockOSThread` is called the same number of times.

Use it when the OS or a C library cares which **thread** you are on:

- GUI frameworks and OpenGL (must be called from the main thread: lock in an `init` function, which runs on the main thread).
- Linux namespaces (`setns`), per-thread credentials, thread-local state in C libraries.

Edge cases: if a locked goroutine **exits without unlocking**, its thread is **terminated** (because it may have been modified). Locked threads cost a full thread each. `LockOSThread` does not pin to a CPU core; that is the OS's job (`taskset`, `sched_setaffinity`).

### 1.10 Goroutines have no IDs, and no priorities

The scheduler deliberately exposes **no goroutine ID**, no priorities and no way to kill a goroutine. Reasons: IDs lead to thread-local storage and APIs that break when work moves to a new goroutine; priorities lead to priority inversion. Use `context` for cancellation and request-scoped values, and channels or `errgroup` to coordinate. For debugging, use `pprof` labels (`pprof.Do`), which since Go 1.27 also appear in tracebacks.

### 1.11 Timers and the netpoller

- **Timers** (`time.Sleep`, `time.After`, `time.NewTimer`, `context.WithTimeout`) live in per-P heaps. A sleeping goroutine is just "waiting"; the P that owns the timer wakes it when it is due, checking during scheduling and from the netpoller's wait timeout. Since Go 1.23 unreferenced timers are garbage collected even if never stopped.
- The **netpoller** is integrated into the scheduler: when a P runs out of work, it can block in `epoll_wait` until a socket is ready or the next timer is due, instead of spinning.

### 1.12 Watching the scheduler: `runtime/metrics`

Go 1.26 added metrics that describe the scheduler's state:

```go
package main

import (
	"fmt"
	"runtime/metrics"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	block := make(chan struct{})
	for range 100 { // 100 goroutines that wait
		wg.Go(func() { <-block })
	}
	for range 3 { // 3 goroutines that burn CPU for a while
		wg.Go(func() {
			end := time.Now().Add(50 * time.Millisecond)
			for time.Now().Before(end) {
			}
		})
	}
	time.Sleep(10 * time.Millisecond)

	names := []string{
		"/sched/gomaxprocs:threads",
		"/sched/goroutines:goroutines",
		"/sched/goroutines/running:goroutines",
		"/sched/goroutines/runnable:goroutines",
		"/sched/goroutines/waiting:goroutines",
		"/sched/goroutines-created:goroutines",
		"/sched/threads/total:threads",
	}
	s := make([]metrics.Sample, len(names))
	for i, n := range names {
		s[i].Name = n
	}
	metrics.Read(s)
	for _, x := range s {
		fmt.Printf("%-40s %d\n", x.Name, x.Value.Uint64())
	}
	close(block)
	wg.Wait()
}
```

<!-- run: GOMAXPROCS=2 go run . -->
Output of `GOMAXPROCS=2 go run .` (the counts include a few runtime-internal goroutines and vary slightly):

```text
/sched/gomaxprocs:threads                2
/sched/goroutines:goroutines             109
/sched/goroutines/running:goroutines     2
/sched/goroutines/runnable:goroutines    2
/sched/goroutines/waiting:goroutines     105
/sched/goroutines-created:goroutines     109
/sched/threads/total:threads             4
```

With 2 Ps, only 2 goroutines are **running**; the other CPU burners (and `main`, which is reading metrics on one of the Ps) show up as **runnable**: they are waiting for a P. A steadily high runnable count means the program wants more CPU than it has. The best single number for that is the `/sched/latencies:seconds` histogram: how long goroutines waited in run queues before running.

### 1.13 Watching the scheduler: `schedtrace`

```bash
GODEBUG=schedtrace=20 GOMAXPROCS=2 ./app
```

```text
SCHED 0ms: gomaxprocs=2 idleprocs=0 threads=4 spinningthreads=0 needspinning=1 idlethreads=0 runqueue=0 [ 0 0 ] schedticks=[ 0 2 ]
SCHED 25ms: gomaxprocs=2 idleprocs=0 threads=4 spinningthreads=0 needspinning=1 idlethreads=1 runqueue=1 [ 1 0 ] schedticks=[ 104 6 ]
SCHED 46ms: gomaxprocs=2 idleprocs=0 threads=4 spinningthreads=0 needspinning=1 idlethreads=1 runqueue=2 [ 0 22 ] schedticks=[ 105 89 ]
```

| Field | Meaning |
| --- | --- |
| `SCHED 25ms` | Time since start |
| `gomaxprocs` | Number of Ps |
| `idleprocs` | Ps with nothing to do. 0 means every P is busy |
| `threads` | Ms that exist |
| `spinningthreads` | Ms actively looking for work to steal |
| `needspinning` | The scheduler wants another spinning M |
| `idlethreads` | Parked Ms |
| `runqueue` | Gs in the **global** run queue |
| `[ 1 0 ]` | Gs in each P's **local** run queue |
| `schedticks` | Scheduling rounds per P |

Add `scheddetail=1` for a dump of every P, M and G (state, what it waits for). For a timeline of exactly what ran where, use the execution tracer: `runtime/trace` (or `go test -trace`) and `go tool trace`, or the Go 1.25 flight recorder ([07.performance](../07.performance/README.md)).

### 1.14 Edge cases

- **`main` returning ends the program**, whatever other goroutines are doing.
- **`runtime.NumGoroutine` includes** goroutines blocked forever (leaks). Watch it over time.
- **Many runnable goroutines do not mean parallelism**: only `GOMAXPROCS` run at once.
- **Thread limit**: more than 10,000 Ms (mostly from blocking syscalls or locked threads) crashes the program. Raise with `debug.SetMaxThreads`, but the real fix is to limit concurrent blocking calls.
- **The scheduler is not fair in the strict sense**: there are no guarantees about order or latency, only that every runnable goroutine eventually runs (preemption and the 61-tick global queue check ensure no starvation).
- **A goroutine that loops calling `runtime.Gosched()`** wastes CPU; block on something instead.
- **Deadlock detection** (`fatal error: all goroutines are asleep - deadlock!`) only fires when **every** goroutine is blocked and there are no timers or network waiters; most real deadlocks are not detected.

### 1.15 Common mistakes

| Mistake | Fix |
| --- | --- |
| Thinking one goroutine = one thread | Goroutines are multiplexed; threads are created for Ps, blocking syscalls and cgo |
| Creating a goroutine per item for tiny work (nanoseconds each) | The scheduling overhead dominates; batch work into chunks |
| Unlimited goroutines doing blocking file or cgo calls | Each holds a thread; limit with a semaphore or worker pool |
| Relying on goroutine start order | Use channels, `WaitGroup` or ordered result slots |
| Calling `runtime.Gosched()` to "let the other goroutine finish" | Not synchronisation; use channels or `WaitGroup` |
| `LockOSThread` without `UnlockOSThread` in a pool of goroutines | Threads are destroyed on exit; pair them with `defer` |
| Measuring concurrency with `top` threads count | Use `runtime/metrics` and `go tool trace` |

### 1.16 Practice

1. Run the `runnext` example with 10 goroutines. Then add `runtime.Gosched()` inside each goroutine before printing. Explain the new order (and remember it is not guaranteed).
2. Start 10,000 goroutines that `time.Sleep(time.Hour)`. How many threads does the process have (`/sched/threads/total:threads`)? Now make them do blocking `syscall.Read` on pipes instead, and watch what happens (stop before 10,000!).
3. Run a CPU-heavy program with `GODEBUG=schedtrace=100` and `GOMAXPROCS=1`, then `4`. Compare `idleprocs` and the local queue lengths.
4. Record an execution trace of a worker pool with `runtime/trace` and open it with `go tool trace`. Find a goroutine that waited in a run queue.
5. Write a program that hits the 10,000-thread limit with blocking syscalls, then fix it with a buffered-channel semaphore.

---

## 2. Preemption and work stealing

### 2.1 Why preemption is needed

A scheduler must be able to **take the CPU away** from a goroutine that runs for a long time. Without that:

- Other runnable goroutines on the same P **starve** (latency spikes in a server).
- The GC cannot **stop the world**: it needs every goroutine at a safe point, and one goroutine in an endless loop would block the whole program.

Go switches goroutines in two ways:

| | Cooperative | Asynchronous |
| --- | --- | --- |
| When | At "safe points" the code passes anyway: function calls (the stack check in every prologue), channel operations, blocking, `runtime.Gosched()` | Anywhere, interrupting the goroutine with an OS signal |
| Since | Always (function-call preemption since 1.2) | **Go 1.14** |
| Cost | Free: piggybacks on the stack check | A signal and saving all registers |

### 2.2 Cooperative preemption: the stack-check trick

Remember the prologue of every non-leaf function ([01.how-go-works](../01.how-go-works/README.md#15-seeing-the-machine-code)):

```text
CMPQ SP, 0x10(R14)   ; compare stack pointer with g.stackguard0
JBE  morestack       ; too small? call runtime.morestack
```

To preempt a goroutine, the runtime sets that goroutine's `stackguard0` to a special value (`stackPreempt`) that makes the comparison **always fail**. At its next function call, the goroutine enters `morestack`, which sees the special value and, instead of growing the stack, **yields to the scheduler**. So every function call is a potential preemption point, at zero extra cost.

The weakness: a loop **without function calls** never checks.

```go
for {
	i++ // no calls: before Go 1.14, this goroutine could never be preempted
}
```

Before Go 1.14, such a loop on `GOMAXPROCS=1` froze every other goroutine forever, and on any `GOMAXPROCS` it could block a GC stop-the-world, freezing the whole program.

### 2.3 Asynchronous preemption (Go 1.14+)

`sysmon` checks every P. If the same goroutine has been running for more than **10 ms** (`forcePreemptNS`), it asks for preemption: first the cooperative way (`stackguard0`), and also by sending the thread a **signal** (`SIGURG` on Unix; on Windows the thread is suspended). The signal handler checks whether the goroutine is at an **async safe point** (almost any instruction in Go code, except a few sequences like the middle of a write barrier). If so, it rewrites the goroutine's context to call `asyncPreempt`, which saves all registers and enters the scheduler.

Demonstration: one P, and a goroutine in a tight loop without calls.

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)
	go func() {
		for { // a tight loop with no function calls
		}
	}()
	time.Sleep(50 * time.Millisecond) // main gives up the only P
	fmt.Println("main got the CPU back")
}
```

Output:

```text
main got the CPU back
```

`main` sleeps, the spinning goroutine takes the only P, and after about 10 ms sysmon preempts it so that `main` can continue when its timer fires. Now disable asynchronous preemption:

```bash
go build -o spin . && GODEBUG=asyncpreemptoff=1 timeout 3 ./spin; echo "exit=$?"
```

```text
exit=124
```

Nothing is printed: the loop never reaches a safe point, `main` never runs again, and `timeout` kills the program after 3 seconds (exit code 124). This is exactly how Go behaved before 1.14.

Consequences of signal-based preemption:

- **`EINTR`**: system calls in your program (and in C libraries called through cgo) can be interrupted by `SIGURG`. The Go standard library retries automatically; raw `syscall` users and C code must handle `EINTR`.
- **Conservative scanning**: a goroutine stopped at an arbitrary instruction has no precise pointer map for its innermost frame, so the GC scans that frame conservatively (treats anything that looks like a pointer as one).
- **`GODEBUG=asyncpreemptoff=1`** exists for debugging (for example to rule out preemption as the cause of a bug). Do not use it in production.
- Some code is not async-preemptible: runtime functions, code marked `//go:nosplit`, assembly functions without the right metadata. A tight loop in assembly can still block the scheduler.

### 2.4 Explicit yielding: `runtime.Gosched`

`runtime.Gosched()` puts the current goroutine at the back of the **global** run queue and runs something else. It is a hint, never needed for correctness since Go 1.14, and **not a synchronisation primitive** ([02.memory](../02.memory/README.md#4-the-memory-model)). Legitimate uses are rare: a long computation that wants to be extra polite on `GOMAXPROCS=1`, or tests that want to shake up interleavings.

### 2.5 Work stealing

Every P has its own run queue, so most scheduling needs **no locks**. The price: one P can have 100 goroutines queued while another has none. **Work stealing** fixes that: a P that runs out of work takes work from others.

```text
P0 local queue:  G1 G2 G3 G4 G5 G6        P1 local queue: (empty)

P1 runs out of work → becomes a "spinning" M:
  1. check the global queue and the netpoller
  2. pick other Ps in random order (up to 4 rounds over all Ps)
  3. steal HALF of the victim's local queue:

P0 local queue:  G1 G2 G3                 P1 local queue: G4 G5 G6
```

Details from `runtime.findRunnable` and `stealWork`:

- Victims are visited in a **random order** (a random start and a random coprime step), so thieves spread out instead of all hitting P0.
- It steals **half** of the victim's queue in one go (amortises the cost, balances load quickly).
- In the last round it may also steal the victim's **`runnext`** G and run **ready timers** of other Ps.
- Stealing is lock-free: run queues are rings with atomic head/tail indexes.

### 2.6 Spinning threads

Waking a sleeping thread costs microseconds. To find new work fast without burning all CPUs, the scheduler keeps **at most `GOMAXPROCS / 2` (and usually just one) spinning Ms**: threads that hold a P and actively look for work for a short while before parking.

- When a goroutine becomes runnable (`go f()`, a channel wake-up) and there is an idle P but **no spinning M**, the runtime wakes one (`wakep`).
- A spinning M that finds work stops spinning and, if more work may exist, wakes another one, so parallelism ramps up quickly.
- A spinning M that finds nothing parks.

This is why a Go program that does a little work in a loop can show more CPU usage than expected in `top`: some of it is spinning. It trades a little CPU for lower latency.

### 2.7 Fairness rules in one place

| Mechanism | Prevents |
| --- | --- |
| Async preemption after 10 ms | One goroutine hogging a P |
| `runnext` inherits the time slice | Two ping-pong goroutines hogging a P |
| Global queue checked every 61 schedule calls | Goroutines in the global queue starving behind busy local queues |
| Work stealing | Idle Ps while others have queued work |
| Hand-off on blocking syscalls | A P stuck behind a blocked thread |
| `sync.Mutex` starvation mode (after 1 ms of waiting) | One goroutine never getting a contended lock ([02.advanced/05.concurrency](../../02.advanced/05.concurrency/README.md#911-fairness-and-starvation-mode)) |

### 2.8 Edge cases

- **Preemption is not instant**: up to about 10 ms plus sysmon's sleep. Latency-sensitive code should still avoid very long uninterruptible computations, or split them.
- **`GOMAXPROCS=1` is not "no concurrency"**: goroutines still interleave at any point; data races are still possible (and the race detector still finds them).
- **Signals and cgo**: C code running on a Go thread receives `SIGURG` too. Badly written C code that does not retry on `EINTR` can fail randomly.
- **Debuggers** see `SIGURG` often; Delve hides them, `gdb` needs `handle SIGURG nostop noprint`.
- **Work stealing has no notion of CPU affinity or NUMA**; goroutines move between threads and cores freely.
- **Spinning shows up in CPU profiles** as `runtime.findRunnable` / `runtime.stealWork`. A lot of it means many short-lived goroutines and frequent idling: batch the work.

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Sprinkling `runtime.Gosched()` to "fix" a hang or race | Find the real cause; Gosched is not synchronisation |
| Assuming a goroutine runs to completion before others start | Preemption can happen at almost any instruction |
| Running with `asyncpreemptoff=1` in production | Only for debugging |
| Ignoring `EINTR` in raw syscalls or C code | Retry interrupted calls |
| Long tight loops in assembly | Break them up; assembly is not async-preemptible |

### 2.10 Practice

1. Run the tight-loop program with `GODEBUG=asyncpreemptoff=1`, then add a call to a small `//go:noinline` function inside the loop. Does it still hang? Why not?
2. Start 8 CPU-bound goroutines from **one** goroutine with `GOMAXPROCS=4`, and use `GODEBUG=schedtrace=10` to watch the local queues balance out through stealing.
3. Write a ping-pong program with two goroutines and an unbuffered channel. Measure round trips per second with `GOMAXPROCS=1` and `GOMAXPROCS=4`. Explain the difference with `runnext`.
4. Use `go tool trace` on a program with a 50 ms CPU-bound loop and find the preemption points.

---

## 3. Goroutine stacks

### 3.1 Small stacks that grow

Every goroutine has its own stack for its local variables and call frames. An OS thread typically reserves 1 to 8 MiB for its stack up front. A goroutine starts with **2 KiB** (`stackMin` in the runtime), which is why you can have a million of them:

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	const n = 100_000
	var wg sync.WaitGroup
	block := make(chan struct{})
	for range n {
		wg.Go(func() { <-block })
	}
	runtime.ReadMemStats(&after)

	perG := (after.StackInuse - before.StackInuse) / n
	fmt.Println("goroutines:", runtime.NumGoroutine())
	fmt.Println("stack bytes per goroutine:", perG)
	close(block)
	wg.Wait()
}
```

Output:

```text
goroutines: 100001
stack bytes per goroutine: 2048
```

About 2 KiB of stack each (on some runs the average shows 2049 because of rounding), plus a few hundred bytes for the `g` struct itself. 100,000 goroutines use about 200 MB of stack; 100,000 OS threads with a typical 8 MiB default stack would reserve about 800 GB of address space.

Since Go 1.19, the starting size is **adaptive**: at each GC the runtime computes the average stack size actually used by goroutines and starts new goroutines with that (rounded to a power of 2). Programs whose goroutines always need 8 KiB stop paying for repeated growth. `GODEBUG=adaptivestackstart=0` turns it off.

### 3.2 How a stack grows: copy to a bigger one

Every function prologue checks whether the remaining stack is big enough for its frame (1.5 in [01.how-go-works](../01.how-go-works/README.md#15-seeing-the-machine-code)). If not, `runtime.morestack` runs on `g0` and:

1. Allocates a new stack **twice as large**.
2. **Copies** the whole old stack into it.
3. **Adjusts every pointer that points into the old stack** (in the frames themselves; it knows where they are from the compiler's stack maps).
4. Frees the old stack and continues the function on the new one.

```text
before (2 KiB, almost full)          after (4 KiB)
┌──────────────┐ hi                  ┌──────────────┐ hi
│ main frame   │                     │ main frame   │   copied
│  x = 42      │◄─┐                  │  x = 42      │◄─┐
│  p = &x ─────┼──┘                  │  p = &x ─────┼──┘ pointer ADJUSTED to the new address
│ f frame      │                     │ f frame      │
│ g frame      │                     │ g frame      │
└──────────────┘ lo ← needs more     │              │
                                     │ (free space) │
                                     └──────────────┘ lo
```

This is the reason for the escape-analysis invariant from [02.memory](../02.memory/README.md#12-what-escape-analysis-is): **no heap object may point into a stack**. The runtime only fixes pointers on the stack itself; a heap pointer into the stack would become dangling.

You can watch a variable's address change while a pointer to it stays valid:

```go
package main

import (
	"fmt"
	"unsafe"
)

//go:noinline
func grow(n int) int {
	var pad [256]byte
	if n == 0 {
		return 0
	}
	return grow(n-1) + int(pad[n%256])
}

func main() {
	x := 42
	p := &x // p points into main's stack frame
	before := uintptr(unsafe.Pointer(p))

	grow(10_000) // needs ~2.5 MB of stack: the stack is copied several times

	after := uintptr(unsafe.Pointer(p))
	fmt.Println("x still reads", *p)
	fmt.Println("address changed:", before != after)
}
```

Output:

```text
x still reads 42
address changed: true
```

`x` and `p` stayed on the stack (nothing escaped), the stack moved, and the runtime updated `p`. This is also why you must never store a stack address in a `uintptr` and use it later: a `uintptr` is not updated.

### 3.3 Why copying and not segments

Before Go 1.4, stacks were **segmented**: when a stack was full, a new segment was linked to it, and freed when the function returned. If a function call right at a segment boundary was made in a loop, every iteration allocated and freed a segment: the **hot split** problem, with unpredictable performance. Contiguous, copying stacks have:

- **Amortised O(1)** growth (doubling).
- **No hot split**: once grown, the stack stays big until the GC shrinks it.
- Simpler, faster function prologues.

The cost is the copy itself (proportional to the stack's size) and the requirement that the runtime know every pointer into the stack.

### 3.4 How a stack shrinks

During garbage collection, when the GC scans a goroutine's stack and sees that the goroutine uses **less than a quarter** of it, it **halves** the stack (copying again). A goroutine that once recursed deeply gets its memory back gradually:

```go
package main

import (
	"fmt"
	"runtime"
)

//go:noinline
func deep(n int) int {
	var pad [1024]byte
	if n == 0 {
		return 0
	}
	return deep(n-1) + int(pad[n%1024])
}

func stackKiB() uint64 {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.StackInuse >> 10
}

func main() {
	fmt.Println("stacks in use at start:     ", stackKiB(), "KiB")

	grown := make(chan struct{})
	release := make(chan struct{})
	go func() {
		deep(1000) // needs about 1 MiB of stack
		close(grown)
		<-release // stay alive, but no longer deep in recursion
	}()
	<-grown
	fmt.Println("after one goroutine recursed:", stackKiB(), "KiB")

	runtime.GC() // the GC shrinks stacks that use less than a quarter of their size
	runtime.GC()
	fmt.Println("after two GCs:               ", stackKiB(), "KiB")
	close(release)
}
```

Output (the last number varies between runs):

```text
stacks in use at start:      320 KiB
after one goroutine recursed: 2368 KiB
after two GCs:                896 KiB
```

The goroutine's 2 MiB stack is halved at each GC while it stays idle. `GODEBUG=gcshrinkstackoff=1` disables shrinking.

### 3.5 Maximum stack size and stack overflow

A goroutine's stack can grow up to **1 GB on 64-bit** platforms (250 MB on 32-bit). Beyond that, the program **crashes**; a stack overflow cannot be recovered with `recover`:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

func depth(n int) int {
	var pad [128]byte // make each frame bigger
	pad[n%128] = byte(n)
	return depth(n+1) + int(pad[0])
}

func main() {
	debug.SetMaxStack(1 << 20) // 1 MiB instead of the default 1 GB
	fmt.Println(depth(0))
}
```

Output (shortened; addresses vary):

```text
runtime: goroutine stack exceeds 1048576-byte limit
runtime: sp=0x2d4c7f2e0340 stack=[0x2d4c7f2e0000, 0x2d4c7f3e0000]
fatal error: stack overflow

runtime stack:
runtime.throw({0x49c801?, 0x200000008?})
...
goroutine 1 gp=... m=0 mp=... [running]:
main.depth(...)
...
exit status 2
```

`debug.SetMaxStack` (returns the previous limit) is useful in tests: an accidental infinite recursion then fails in milliseconds with a short trace, instead of growing to 1 GB first. With the default limit, an infinite recursion consumes 1 GB of memory before crashing; in a container with less memory, the OOM killer may get it first, leaving no Go stack trace at all.

### 3.6 Costs and practical advice

| Fact | Practical consequence |
| --- | --- |
| A goroutine costs ~2 to 8 KiB (stack) + ~400 B (`g` struct) | 1 million idle goroutines ≈ 2.5 to 8 GiB. Plan connection limits accordingly |
| Growth copies the whole stack | Deep recursion in a hot path is slow the first time; adaptive start sizes help |
| Stacks are GC roots | Many goroutines with big stacks mean more GC work (`/gc/scan/stack:bytes`); since Go 1.18 stacks also count toward the heap goal |
| Goroutines blocked forever keep their stacks | Leaked goroutines leak memory |
| Recursion depth is limited only by memory | Convert unbounded recursion on untrusted input (deep JSON, parse trees) to iteration, or add a depth limit |
| `cgo` code runs on the thread's own (system) stack | C code cannot overflow into Go stacks, but deep C recursion is limited by the thread stack size |

### 3.7 Edge cases

- **`//go:nosplit` functions** skip the stack check. They must use very little stack; the linker verifies chains of nosplit functions fit within a small reserved area. This is for runtime and low-level code only.
- **Pointers to stack values stored in `uintptr`** become wrong after a stack copy (3.2). Use real pointers.
- **`runtime.Stack(buf, all)`** prints stacks of goroutines into a buffer; `debug.PrintStack` prints the current one. `GOTRACEBACK=all` prints all goroutines on a crash; `GOTRACEBACK=crash` also dumps core.
- **Crashes with very deep stacks** print about the first and last 50 frames and say how many were left out (`...7385 frames elided...`).
- **Large local arrays** are fine up to the stack limits (128 KiB per variable, see [02.memory](../02.memory/README.md#15-size-limits-for-the-stack)); larger ones go to the heap automatically.
- **`tracebackancestors=N`** in GODEBUG adds the stack of the goroutine that created each goroutine to tracebacks, which helps find where a leaked goroutine came from.

### 3.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Recursion on user-controlled depth | Iterate with an explicit stack (slice), or limit depth |
| Expecting `recover` to catch a stack overflow | It is a fatal error; prevent it |
| Starting a goroutine per connection without limits | Each costs memory; limit concurrency and set timeouts |
| Storing addresses of stack variables as integers | Use pointers; the stack moves |
| Assuming goroutines are "free" | Cheap, not free: 2+ KiB, scheduling, GC scanning |

### 3.9 Practice

1. Measure stack memory per goroutine for goroutines that block right away, and for goroutines that first call a function using an 8 KiB local array, then block. Run the second case twice in the same process and explain the effect of adaptive stack start sizes.
2. Write an infinitely recursive function and run it with `debug.SetMaxStack(64 << 10)`. Read the crash output.
3. Rewrite a recursive tree walk as an iterative one using a slice as a stack. Compare memory and speed on a degenerate (linked-list-shaped) tree of depth 1,000,000.
4. Use `GODEBUG=gcshrinkstackoff=1` with the shrink example in 3.4 and compare the numbers.

---

## 4. GOMAXPROCS in containers

> **Requires:** Go 1.25+ for the container-aware default. The `go` line of your `go.mod` must also say 1.25 or later (see 4.5).

### 4.1 What GOMAXPROCS controls, and what it does not

`GOMAXPROCS` is the number of Ps: the maximum number of goroutines executing **Go code** simultaneously.

| It limits | It does not limit |
| --- | --- |
| Goroutines running Go code at the same instant | The number of goroutines |
| The parallelism of GC mark workers (25% of Ps) | The number of OS threads (blocking syscalls, cgo, `LockOSThread`) |
| | CPU used by threads in C code |

### 4.2 The default value

| Go version | Default `GOMAXPROCS` |
| --- | --- |
| before 1.5 | 1 |
| 1.5 to 1.24 | `runtime.NumCPU()`: the logical CPUs the process may run on (respects CPU affinity, like `taskset`), read **once** at startup |
| **1.25+** (Linux) | The **minimum** of the logical CPUs and the **cgroup CPU bandwidth limit**, rounded up, and at least 2; **updated** while the program runs |
| **1.25+** (other OSes) | Logical CPUs, **updated** while the program runs if they change |

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("NumCPU:              ", runtime.NumCPU())
	fmt.Println("GOMAXPROCS at start: ", runtime.GOMAXPROCS(0))

	prev := runtime.GOMAXPROCS(2) // set: returns the previous value
	fmt.Println("previous value:      ", prev)
	fmt.Println("after GOMAXPROCS(2): ", runtime.GOMAXPROCS(0))

	runtime.SetDefaultGOMAXPROCS() // back to the automatic default (Go 1.25+)
	fmt.Println("after SetDefault:    ", runtime.GOMAXPROCS(0))
}
```

<!-- run: GOMAXPROCS=1 go run . -->
Output of `GOMAXPROCS=1 go run .` on a 4-CPU machine without a container limit:

```text
NumCPU:               4
GOMAXPROCS at start:  1
previous value:       1
after GOMAXPROCS(2):  2
after SetDefault:     4
```

`runtime.GOMAXPROCS(0)` only reads. `runtime.GOMAXPROCS(n)` with `n > 0` sets it (this stops the world briefly) and returns the old value. `runtime.SetDefaultGOMAXPROCS()` (Go 1.25) throws away any value from the environment variable or earlier calls and goes back to the automatic, container-aware default, including future automatic updates.

### 4.3 The container problem

Containers limit CPU in two different ways, and before Go 1.25 the runtime only saw one of them:

| Mechanism | Kubernetes setting | What it does | What Go sees |
| --- | --- | --- | --- |
| **cpuset** (which cores) | CPU manager "static" policy, `taskset` | The process can only run on certain cores | `NumCPU()` (always respected) |
| **CPU bandwidth quota** (CFS) | `resources.limits.cpu` | In each period (usually 100 ms), the cgroup may use at most `quota` CPU time across all cores, then it is **throttled** until the next period | Only since **Go 1.25** |
| **CPU shares / weight** | `resources.requests.cpu` | Relative priority when CPUs are contended | **Never** (it is not a limit) |

The failure before Go 1.25: a pod with `limits.cpu: 2` on a 64-core node gets `GOMAXPROCS=64`. The program runs 64 threads in parallel; together they burn the 200 ms of CPU time allowed per 100 ms period in just ~3 ms of wall time, and then the **whole container is throttled for the remaining ~97 ms**. Every request in flight stalls for up to 97 ms: terrible tail latency, plus 64 GC workers' worth of overhead. The popular fix was `go.uber.org/automaxprocs`.

### 4.4 How Go 1.25+ computes the default

On Linux, the runtime reads the CPU bandwidth limit of the process's cgroup (`cpu.max` on cgroup v2; `cpu.cfs_quota_us` and `cpu.cfs_period_us` on cgroup v1):

```text
limit       = quota / period                   (e.g. 150000 / 100000 = 1.5 CPUs)
cgroupProcs = ceil(limit), but at least 2      (fractions round up; below 2 becomes 2)
GOMAXPROCS  = min(NumCPU, cgroupProcs)
```

Measured on a 4-CPU Linux machine by putting the process in a cgroup v1 with different quotas (period 100 ms):

| CPU limit (quota / period) | `NumCPU` | Default `GOMAXPROCS` | Why |
| --- | --- | --- | --- |
| none | 4 | 4 | no limit |
| 0.5 | 4 | 2 | below 2 → raised to 2 |
| 1.5 | 4 | 2 | rounded up |
| 2.5 | 4 | 3 | rounded up |
| 4 or more | 4 | 4 | capped by `NumCPU` |
| none, `taskset -c 0,1` | 2 | 2 | CPU affinity |

Why a minimum of 2: with a single P, one goroutine can block all others between preemptions, and the GC's background worker competes with the program for the only P; a fractional limit like 0.5 still allows bursts on two cores.

**The value is updated while the program runs.** About once per second, `sysmon` re-reads the CPU count and the cgroup limit. Changing the quota of a running process (as Kubernetes in-place pod resizing does) changes `GOMAXPROCS` within a second or two:

```text
17:07:02 GOMAXPROCS: 3        (limit 2.5 CPUs)
17:07:03 GOMAXPROCS: 3
17:07:04 GOMAXPROCS: 3
quota->4 at 17:07:04
17:07:05 GOMAXPROCS: 3
17:07:06 GOMAXPROCS: 4        (picked up the new limit)
17:07:07 GOMAXPROCS: 4
```

To keep reading updated limits, the runtime keeps the cgroup files open for the life of the process.

### 4.5 When the automatic behaviour is off

The container-aware default is a GODEBUG-controlled change ([01.how-go-works](../01.how-go-works/README.md#3-godebug-and-goexperiment)), so it depends on **how the program was built and started**:

| Situation | Container limit respected? | Updated at run time? |
| --- | --- | --- |
| Built with Go 1.25+, `go.mod` says `go 1.25` or later | yes | yes |
| Built with Go 1.27, but `go.mod` says `go 1.24` | **no** (`containermaxprocs=0`, `updatemaxprocs=0` by default) | **no** |
| `GOMAXPROCS=n` environment variable set | no: `n` is used | no |
| `runtime.GOMAXPROCS(n)` called | no: `n` from then on | no |
| `GODEBUG=containermaxprocs=0` | no | yes (CPU count only) |
| `GODEBUG=updatemaxprocs=0` | yes, at startup | no |
| `runtime.SetDefaultGOMAXPROCS()` called | yes again | yes again |
| Not Linux | no cgroups | yes (CPU count) |

The second row surprises people: the same Go 1.27 binary that gets `GOMAXPROCS=3` with `go 1.27` in `go.mod` gets `4` with `go 1.24`, in the same 2.5-CPU container:

```bash
# go.mod: go 1.24, built with Go 1.27, in a 2.5-CPU cgroup on a 4-CPU machine
./app
# NumCPU:     4
# GOMAXPROCS: 4
```

Check with `go list -f '{{.DefaultGODEBUG}}' .`: if it contains `containermaxprocs=0`, raise the `go` line, or add `godebug containermaxprocs=1` (and `updatemaxprocs=1`) to `go.mod`.

### 4.6 What to do in practice

1. **Use Go 1.25+ with a `go 1.25`+ line and remove `automaxprocs`** (or similar libraries). They set `GOMAXPROCS` manually, which disables the runtime's updates. (Newer versions of `automaxprocs` detect Go 1.25+ and do nothing; check yours.)
2. **Do not set the `GOMAXPROCS` environment variable** in container specs unless you have measured a reason. It freezes the value.
3. **Set CPU limits as whole numbers when you can.** A limit of 2.5 gives `GOMAXPROCS=3`, so 3 threads can still burst past the quota and be throttled briefly; Go chose to round up because rounding down wastes CPU that was paid for.
4. **CPU requests without limits** (a common Kubernetes practice to avoid throttling) are not considered: `GOMAXPROCS` = number of node CPUs. That is usually fine, since there is no quota to exhaust, but the program may use many cores when the node is idle and few when it is busy.
5. **Watch throttling**: `container_cpu_cfs_throttled_periods_total` (cAdvisor) and `/sched/gomaxprocs:threads`. Throttling with a correct `GOMAXPROCS` means you need a higher limit.
6. **Tune memory too**: the runtime does not read the container's **memory** limit; set `GOMEMLIMIT` ([03.garbage-collector](../03.garbage-collector/README.md#35-sizing-for-containers)).

When to set `GOMAXPROCS` manually anyway:

- To **reserve** cores for other processes on the same machine (sidecars, a database on the same host).
- For **benchmarks** that must be reproducible (`go test -cpu=1,2,4`).
- For programs that are mostly blocked in **cgo** or syscalls, where Ps matter less than threads.
- To deliberately run **single-threaded** (`GOMAXPROCS=1`) to test or debug a concurrency problem (it does not remove races).

### 4.7 Edge cases

- **`NumCPU` is read once at startup**; `GOMAXPROCS` defaults are re-evaluated, but `runtime.NumCPU()` itself keeps returning the startup value.
- **Fractional limits under 1** (e.g. 0.25 CPU) still give `GOMAXPROCS=2`; such a container will be throttled under load whatever you do.
- **Changing `GOMAXPROCS` stops the world** briefly. Doing it often (in a loop) hurts.
- **Values larger than `NumCPU`** are allowed (`GOMAXPROCS=64` on 4 cores) and only add overhead.
- **`GOMAXPROCS=0` or a negative or invalid value** in the environment is ignored (the default is used).
- **The GC uses 25% of `GOMAXPROCS`** for background marking (rounded, with fractional workers); with `GOMAXPROCS=2`, half a P on average goes to the GC during a cycle.
- **Windows and macOS** have no cgroups; only the CPU count (and affinity) matters, and it is re-read at run time since Go 1.25.
- **Tests**: `go test -cpu=1,4` runs each test or benchmark with those `GOMAXPROCS` values; `testing.B.SetParallelism` multiplies `GOMAXPROCS` for `RunParallel`.

### 4.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Hard-coding `GOMAXPROCS` in the Dockerfile or pod spec | Let Go 1.25+ choose and update it |
| Keeping `automaxprocs` after upgrading to Go 1.25+ | Remove it (or make sure it is a no-op) |
| Upgrading the toolchain but leaving `go 1.22` in `go.mod` | The container-aware default stays off; raise the `go` line or set `godebug` |
| Expecting `GOMAXPROCS` to follow CPU **requests** | Only limits (quotas) and affinity are considered |
| Setting `GOMAXPROCS` higher than the CPU limit "for more throughput" | More throttling and GC overhead; throughput usually drops |
| Using `runtime.NumCPU()` to size worker pools in containers | Use `runtime.GOMAXPROCS(0)`, which respects the limit |

### 4.9 Practice

1. Run the program from 4.2 in Docker with `--cpus=1.5`, `--cpus=0.5` and `--cpus=3`, built with `go 1.24` and then `go 1.25` in `go.mod`. Fill in a table like the one in 4.4.
2. In a container with `--cpus=2`, run a CPU-heavy benchmark with `GOMAXPROCS` set to 2 and to the number of host CPUs. Compare p99 latency and the throttling counters (`/sys/fs/cgroup/cpu.stat`).
3. Write a program that prints `GOMAXPROCS` every second, and change the container's CPU limit while it runs (`docker update --cpus`). How long until it notices?
4. Size a worker pool with `runtime.GOMAXPROCS(0)` instead of `runtime.NumCPU()` and explain the difference in a container.
5. Find out what `go list -f '{{.DefaultGODEBUG}}' .` prints for your main service, and whether it gets the container-aware default.

---

## Summary

- Go multiplexes many **G**oroutines onto a few OS threads (**M**) through **`GOMAXPROCS`** processors (**P**). An M needs a P to run Go code; each P has a local run queue (256) plus a `runnext` slot, and there is one global queue.
- The scheduler looks in `runnext`, the local queue, the global queue (every 61st time first), the **netpoller**, then **steals half** of another P's queue. Spinning Ms find new work quickly.
- **Blocking syscalls and cgo** hand the P to another thread (more threads); **network I/O** parks goroutines in the netpoller (no threads). `sysmon` watches everything without a P.
- **Preemption**: cooperative at function calls (via the stack check), and **asynchronous** with signals after 10 ms since Go 1.14, so tight loops cannot freeze the scheduler or the GC.
- **Goroutine stacks** start at 2 KiB (adaptive since 1.19), **grow by copying** to a double-sized stack with pointers fixed up, **shrink** during GC, and are capped at 1 GB (64-bit); overflow is fatal. Heap objects never point into stacks.
- **`GOMAXPROCS`** defaults (Go 1.25+, `go 1.25`+ in `go.mod`) to `min(NumCPU, ceil(cgroup CPU limit), at least 2)` and is **updated** about once a second. Setting it manually freezes it; `SetDefaultGOMAXPROCS` restores automatic mode. CPU requests are ignored; memory limits need `GOMEMLIMIT`.
- Observe with `runtime/metrics` (`/sched/...`), `GODEBUG=schedtrace`, and `go tool trace`.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can draw the G-M-P model and explain what happens when a goroutine blocks on a channel, on the network, and in a system call.
- [ ] You can explain why a tight loop could freeze a Go program before Go 1.14, and why it cannot now.
- [ ] You can describe how a goroutine stack grows and why heap objects must never point into it.
- [ ] You can predict `GOMAXPROCS` for a container with a given CPU limit and `go` line.
- [ ] You have solved the practice questions in each section.

---

[← 03.garbage-collector](../03.garbage-collector/README.md) | [↑ 03.pro](../README.md) | [05.reflection →](../05.reflection/README.md)
