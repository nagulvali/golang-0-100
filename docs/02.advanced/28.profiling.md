# Profiling in Go

## Introduction

Profiling is the process of collecting runtime data about a program so you can understand where time and memory are being spent. While benchmarking tells you that something is slow, profiling tells you why it is slow. Profiling is essential for diagnosing performance bottlenecks in real applications.

This guide covers CPU profiling, memory profiling, goroutine profiling, block profiling, and the use of Go's built-in profiling tools and `pprof` package.

## Why this topic matters

Profiling matters because performance issues are often hidden in the wrong part of the program. A system may appear slow because of a few hot functions, high allocation pressure, or lock contention. Profiling helps you localize the root cause instead of guessing.

## Learning objectives

By the end of this topic, you should be able to:

- understand the purpose of profiling
- generate CPU and memory profiles
- interpret `pprof` output
- identify hot functions and allocation hotspots
- use goroutine and block profiles effectively
- connect profiling with real-world optimization work

## Prerequisites

Before learning profiling, make sure you are comfortable with:

- basic Go programming
- benchmarking basics
- concurrency constructs such as goroutines and mutexes
- basic performance principles

## What is profiling?

Profiling collects statistical data about runtime behavior. The most common categories are:

- CPU profiles: where time is spent
- memory profiles: where allocations happen
- goroutine profiles: which goroutines exist and where they are blocked
- block profiles: where goroutines are blocked on synchronization
- mutex profiles: contention around locks

## CPU profiling

CPU profiling shows where execution time is spent.

Example:

```go
package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"time"
)

func main() {
	go func() {
		fmt.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	for {
		work()
		time.Sleep(10 * time.Millisecond)
	}
}

func work() {
	for i := 0; i < 1000000; i++ {
		_ = i * i
	}
}
```

Then run:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
```

## Memory profiling

Memory profiles tell you where allocations occur.

```bash
go tool pprof http://localhost:6060/debug/pprof/heap
```

This helps identify allocation-heavy code paths and opportunities to reduce garbage collection pressure.

## The `pprof` package

The `net/http/pprof` package exposes profiling endpoints over HTTP. This is convenient for services and long-running processes.

## Profiling with `go test`

You can also profile benchmarks and tests.

```bash
go test -cpuprofile cpu.out -memprofile mem.out -bench .
```

Then inspect them with `go tool pprof`.

## Flame graphs

Flame graphs provide a visual summary of where time is spent. They are excellent for spotting hot functions quickly. You can generate them with tooling such as `perf` or `go tool pprof` plus external graph tools.

## Goroutine profiling

Goroutine profiles show the currently running goroutines and their stacks. They are helpful for diagnosing leaks or blocked code.

```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

## Block profiling

Block profiles show where goroutines are blocked waiting on synchronization primitives.

```bash
go tool pprof http://localhost:6060/debug/pprof/block
```

This is especially useful for understanding contention in concurrent systems.

## Mutex contention

If your program uses many locks, contention can become a bottleneck. Profiling helps reveal whether contention is concentrated in one area.

## Sampling and accuracy

Profiling is usually statistical. That means the profile is an estimate of where time is spent. More sampling usually gives better accuracy, but also costs more overhead.

## Interpreting profiles

When reading a profile, look for:

- functions that dominate CPU time
- allocation-heavy paths
- code that creates excessive temporary objects
- synchronization points that cause blocking
- unexpected goroutine growth

## Common profiling mistakes

- profiling in the wrong workload or environment
- optimizing based on a single short sample
- ignoring allocations when the problem is memory pressure
- drawing conclusions from noisy data

## Profiling workflow

A good profiling workflow is:

1. reproduce the issue
2. create a realistic workload
3. collect a profile
4. identify the hotspot
5. change the implementation
6. measure again

## Best practices

- profile before optimizing
- measure realistic workloads
- compare before and after profiles
- focus on the highest-impact hotspot first
- keep the code simple while still efficient

## Practical exercises

Try these exercises:

1. profile a CPU-heavy function and identify the hottest path
2. profile a memory-intensive loop and reduce allocations
3. inspect goroutine profiles for a concurrent application
4. compare performance before and after a refactor
5. use block profiles to diagnose lock contention

## Recommended learning order

1. understand what profiling is and why it matters
2. collect CPU and memory profiles
3. inspect `pprof` output
4. study goroutine and block profiles
5. use profiling regularly in optimization work

## Related topics

- benchmarking
- race conditions
- concurrency
- garbage collection
- performance optimization

## Real-world relevance

Profiling is used in:

- web servers
- data processing systems
- compilers and runtimes
- game engines
- large backend services

## Summary

Profiling turns performance debugging from guesswork into evidence. When you can see where time and memory are spent, you can make targeted improvements that matter. In real systems, profiling is essential because the biggest bottlenecks often hide in surprising places.

The key ideas to remember are:

- benchmarking says there is a problem; profiling explains it
- CPU and memory profiles expose different kinds of bottlenecks
- goroutine and block profiles are essential for concurrent programs
- profiles should guide optimization, not replace reasoning

Mastering profiling makes you a much stronger systems-minded Go developer.
