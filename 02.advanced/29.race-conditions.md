# Race Conditions in Go

## Introduction

A race condition occurs when two or more goroutines access the same shared memory without proper synchronization, and at least one of them writes to it. Race conditions are subtle, intermittent, and often hard to reproduce. In Go, they are especially important because goroutines make concurrent execution easy, and shared state can become unsafe if not handled carefully.

This guide explains what race conditions are, how they appear, how to detect them, and how to prevent them using proper synchronization patterns.

## Why this topic matters

Race conditions are dangerous because they can produce:

- nondeterministic behavior
- intermittent failures
- data corruption
- flaky tests
- hard-to-debug production issues

In concurrent Go programs, race conditions are one of the most common sources of severe bugs.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a data race is
- recognize common patterns that introduce races
- use `go test -race` to detect races
- prevent races with mutexes, atomic operations, and channels
- reason about memory visibility and synchronization

## Prerequisites

Before learning race conditions, make sure you are comfortable with:

- goroutines and channels
- basic synchronization primitives
- shared state and mutable data
- basic testing concepts

## What is a data race?

A data race occurs when:

- two goroutines access the same variable concurrently
- one of the accesses is a write
- there is no synchronization that establishes a happens-before relationship

Example:

```go
package main

import "fmt"

func main() {
	counter := 0
	for i := 0; i < 1000; i++ {
		go func() {
			counter++
		}()
	}
	fmt.Println(counter)
}
```

The final value is not guaranteed to be correct because the increments race.

## Why races are hard to detect

Race bugs are often intermittent because the timing of goroutine scheduling changes from run to run. A program may appear correct most of the time and fail rarely under certain load conditions.

## The happens-before relationship

Go's memory model defines when one goroutine's actions are guaranteed to be visible to another. Synchronization mechanisms such as channels, mutexes, and atomic operations establish these guarantees.

Without synchronization, writes are not safely ordered.

## Detecting races with `go test -race`

The most important tool for this topic is the race detector.

```bash
go test -race ./...
```

This will report data races and give stack traces showing where they occur.

## Common race patterns

### Unsynchronized counter increments

```go
counter++
```

### Concurrent appends to a shared slice

```go
items = append(items, value)
```

### Reading and writing a shared map

Maps in Go are not safe for concurrent use without synchronization.

### Shared configuration or cache mutation

If many goroutines mutate the same structure, data races are likely.

## Preventing races

### Using a mutex

```go
var mu sync.Mutex
var counter int

func increment() {
	mu.Lock()
	counter++
	mu.Unlock()
}
```

### Using `sync.RWMutex`

Use `RWMutex` when many reads and few writes occur.

```go
var mu sync.RWMutex
var cache map[string]string

func read(key string) string {
	mu.RLock()
	defer mu.RUnlock()
	return cache[key]
}

func write(key, value string) {
	mu.Lock()
	defer mu.Unlock()
	cache[key] = value
}
```

### Using atomic operations

For simple counters and flags, `sync/atomic` is often better than a mutex.

```go
var counter atomic.Int64

func increment() {
	counter.Add(1)
}
```

### Using channels for ownership

Instead of sharing memory, let one goroutine own the state and use channels to communicate changes.

```go
type Message struct {
	Value int
}

func worker(messages <-chan Message, done chan<- struct{}) {
	for msg := range messages {
		_ = msg.Value
	}
	close(done)
}
```

## Maps and slices

Maps and slices are common sources of races.

- reading from a map concurrently with writing is unsafe
- appending to a slice from multiple goroutines can also cause races

If shared state is required, protect it or design ownership carefully.

## Race conditions vs deadlocks

A race condition is about unsynchronized access. A deadlock is about goroutines waiting on each other and making no progress. Both are concurrency problems, but they are different.

## False positives and limitations

The race detector can report issues that are not always harmful in the same way, but any reported race is worth investigating. Sometimes the instrumented code changes timing enough that the bug disappears, so you may need to run the detector repeatedly.

## Best practices

- prefer immutable data where possible
- keep shared mutable data minimal
- protect state with the right synchronization primitive
- use channels for ownership when practical
- test with the race detector in CI
- avoid writing to maps from multiple goroutines

## Common mistakes

- assuming incrementing a counter is safe
- sharing maps without protection
- reading a variable without understanding synchronization
- introducing locks but forgetting to unlock in all paths

## Practical exercises

Try these exercises:

1. write a program with a data race and detect it with `go test -race`
2. fix it using a mutex
3. fix it using `sync/atomic`
4. design a channel-based worker pattern for shared state
5. test a concurrent cache implementation for safety

## Recommended learning order

1. understand what a race is
2. reproduce one with a simple example
3. detect it with the race detector
4. fix it with mutexes or channels
5. move to atomic and ownership-based designs

## Related topics

- concurrency
- channels
- sync package
- atomic operations
- testing

## Real-world relevance

Race conditions are common in:

- web servers with shared state
- caches and registries
- background workers
- event processing systems
- real-time services

## Summary

Race conditions are one of the most important concurrency hazards in Go. They are subtle, but the race detector gives you a reliable way to expose them. Understanding synchronization, memory visibility, and ownership of state is essential for building safe concurrent systems.

The key ideas to remember are:

- races happen when unsynchronized shared state is accessed concurrently
- the race detector is your first line of defense
- mutexes, atomics, and channels are the main tools for prevention
- sharing less state reduces the chance of races

Mastering race-condition prevention makes your concurrent programs dramatically more reliable.
