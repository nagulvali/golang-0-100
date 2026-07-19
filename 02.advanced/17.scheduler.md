# Scheduler in Go

## Introduction

The Go scheduler is the runtime component that decides which goroutines run on which operating-system threads and when. It is one of the reasons Go can efficiently support a huge number of concurrent goroutines with relatively low overhead.

This guide explains the scheduler at a high level, including goroutine scheduling, work stealing, preemption, blocking, and why the scheduler is important for performance and scalability.

## Why this topic matters

The scheduler matters because it affects:

- throughput of concurrent programs
- responsiveness of servers and workers
- CPU usage and latency
- how goroutines behave under load

Understanding the scheduler helps you write code that avoids pathological behavior and uses concurrency more effectively.

## Learning objectives

By the end of this topic, you should be able to:

- understand what the Go scheduler is
- explain how goroutines are scheduled
- understand the relationship between goroutines and OS threads
- describe work stealing and preemption in simple terms
- recognize how blocking, I/O, and system calls affect scheduling
- reason about scheduler-related performance issues

## Prerequisites

Before learning the scheduler, make sure you are comfortable with:

- goroutines
- channels
- concurrency basics
- basic CPU and memory concepts

## What is the scheduler?

The scheduler is the part of the Go runtime that decides which goroutine should run next. It manages the execution of many goroutines across a limited number of OS threads.

This is necessary because a Go program may have thousands or millions of goroutines, while the machine has far fewer CPU cores and OS threads available for active execution.

## Goroutines vs threads

A goroutine is much lighter than a thread. The scheduler can create and switch between many goroutines efficiently.

Key idea:

- OS threads are managed by the operating system
- goroutines are managed by the Go runtime

The runtime schedules goroutines onto threads dynamically.

## M:N scheduling model

Go uses an M:N scheduling model:

- M = OS thread
- N = goroutines

Many goroutines are multiplexed onto a smaller number of OS threads.

This allows Go to handle high concurrency efficiently without requiring a thread per goroutine.

## Scheduler basics

When a goroutine is created, it is added to the runtime's scheduling queues. The scheduler chooses a runnable goroutine and assigns it to a thread when possible.

A goroutine may stop running because:

- it blocks on a channel or lock
- it calls a system call or performs I/O
- it yields control by calling a function that causes rescheduling
- it reaches a preemption point

## Runnable, blocked, and sleeping states

A goroutine can be in different states:

- runnable: ready to execute
- blocked: waiting on a channel, mutex, or I/O
- sleeping: waiting for a timer or similar delay

The scheduler moves goroutines between these states as needed.

## Work stealing

The scheduler uses work-stealing to keep processors busy. If one processor's runnable queue is empty, it can steal work from another processor's queue.

This helps ensure that CPU cores remain utilized even when the workload is unevenly distributed.

## Preemption

Go uses preemption to prevent a single goroutine from monopolizing a processor for too long. The runtime can interrupt a running goroutine at safe points and let the scheduler run another runnable goroutine.

This improves fairness and responsiveness.

## Blocking and system calls

When a goroutine blocks on I/O or a system call, the scheduler can park it and run another goroutine. This is one reason Go can handle many concurrent operations efficiently.

Blocking operations can include:

- network I/O
- file I/O
- channel operations
- mutex waits
- sleeping

## Scheduling and CPU-bound work

The scheduler is excellent for concurrent I/O and many lightweight tasks, but CPU-bound work can still affect performance if too much work is done in a single goroutine or if many CPU-bound goroutines compete for the same cores.

This is why:

- too much CPU-bound work can limit scalability
- limiting concurrency can sometimes help
- profiling is important for performance-sensitive systems

## The role of the GOMAXPROCS environment

`GOMAXPROCS` controls the number of OS threads that can execute Go code simultaneously.

```go
runtime.GOMAXPROCS(4)
```

By default, it is the number of CPU cores available. In some workloads, changing it can improve performance or reduce contention.

## Scheduler and channels

Channels are a major source of scheduling interaction. When a goroutine sends or receives on a channel, it may block and allow another goroutine to run.

This makes channels a natural coordination mechanism in Go's scheduler model.

## Scheduler and locks

Blocking on a mutex can also cause a goroutine to stop running temporarily. The scheduler then selects another goroutine to run.

This is why lock contention can affect scalability.

## Why the scheduler matters for performance

Understanding the scheduler helps you:

- avoid creating excessive goroutines for tiny tasks
- avoid blocking in performance-sensitive loops
- use channels and synchronization primitives appropriately
- reason about latency and throughput

## Common misconceptions

### 1. “A goroutine is a thread”

This is not true. Goroutines are lighter and managed by the runtime.

### 2. “The scheduler guarantees perfect fairness”

The scheduler is efficient and responsive, but it is not a guarantee of strict ordering.

### 3. “More goroutines always means better performance”

Too many goroutines can increase overhead and reduce performance if they compete for limited resources.

## Best practices

- favor concurrency over unnecessary parallelism when it makes code simpler
- do not create huge numbers of goroutines for very small tasks
- use channels and context for coordination
- profile CPU-bound workloads if performance is a concern
- use bounded concurrency where appropriate

## Practical exercises

Try these exercises:

1. create many goroutines and observe behavior with and without synchronization
2. compare a worker pool with a goroutine-per-task approach
3. use `GOMAXPROCS` to change execution behavior
4. build a program that blocks on I/O and observe scheduling effects
5. profile a simple concurrent program

## Recommended learning order

1. understand goroutines and scheduling basics
2. learn channels and synchronization
3. study worker pools and pipelines
4. explore how blocking and I/O affect scheduling
5. profile and tune concurrency behavior in real programs

## Related topics

- goroutines
- channels
- concurrency
- worker pools
- context
- runtime and performance tuning

## Real-world relevance

The scheduler is important in:

- web servers
- message processing systems
- data pipelines
- background workers
- high-concurrency network daemons

## Summary

The Go scheduler is a crucial runtime component that allows many goroutines to run efficiently on a limited number of OS threads. It uses multiplexing, work stealing, and preemption to balance throughput and responsiveness. Understanding the scheduler gives you better intuition for how concurrent Go programs behave under load.

The key ideas to remember are:

- the scheduler maps many goroutines onto fewer OS threads
- goroutines are lighter than threads
- blocking operations let the scheduler run other work
- `GOMAXPROCS` affects available CPU execution threads
- scheduler behavior is central to performance and responsiveness

Mastering the scheduler helps you reason about concurrency more deeply and build more efficient Go applications.
