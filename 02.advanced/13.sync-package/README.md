# The Sync Package in Go

## Introduction

The `sync` package provides synchronization primitives that help goroutines coordinate safely. It is a core part of Go's concurrency model and is used whenever multiple goroutines need to share data or coordinate work.

This guide covers the most important primitives in the `sync` package: `Mutex`, `RWMutex`, `WaitGroup`, `Once`, `Cond`, `Map`, and `Pool`. It also explains how and when to use them.

## Why this topic matters

The `sync` package matters because concurrent programs often need to:

- protect shared state
- wait for goroutines to finish
- coordinate startup and shutdown
- avoid duplicate initialization
- manage temporary resources efficiently

Without these primitives, concurrent code becomes fragile and error-prone.

## Learning objectives

By the end of this topic, you should be able to:

- understand why synchronization is needed
- use `Mutex` and `RWMutex` safely
- coordinate goroutines with `WaitGroup`
- ensure one-time initialization with `Once`
- use condition variables with `Cond`
- understand when to use `sync.Map` and `sync.Pool`
- avoid common synchronization mistakes

## Prerequisites

Before learning the `sync` package, make sure you are comfortable with:

- goroutines
- channels
- basic concurrency concepts
- shared state and race conditions

## Why synchronization is needed

When multiple goroutines access the same data, race conditions can happen. Synchronization primitives prevent unsafely overlapping access.

```go
var counter int

func increment() {
	counter++
}
```

If many goroutines call this function at once, the result can be incorrect.

## `sync.Mutex`

A mutex provides mutual exclusion. Only one goroutine can hold the lock at a time.

```go
package main

import (
	"fmt"
	"sync"
)

var (
	mu      sync.Mutex
	counter int
)

func increment() {
	mu.Lock()
	counter++
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			increment()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
```

A mutex is the standard tool for protecting shared mutable state.

## `sync.RWMutex`

`RWMutex` allows many readers or one writer. It is useful when reads are frequent and writes are less frequent.

```go
var (
	rwmu sync.RWMutex
	data int
)

func readData() int {
	rwmu.RLock()
	defer rwmu.RUnlock()
	return data
}

func writeData(v int) {
	rwmu.Lock()
	defer rwmu.Unlock()
	data = v
}
```

Use `RLock` for read-only access and `Lock` for writes.

## `sync.WaitGroup`

`WaitGroup` waits for a collection of goroutines to finish.

```go
var wg sync.WaitGroup

for i := 0; i < 3; i++ {
	wg.Add(1)
	go func(i int) {
		defer wg.Done()
		fmt.Println("worker", i)
	}(i)
}

wg.Wait()
```

This is ideal when a parent goroutine needs to wait for several child goroutines to complete.

## `sync.Once`

`Once` ensures that a piece of initialization runs exactly once, even if multiple goroutines call it.

```go
var once sync.Once
var initErr error

func initialize() error {
	once.Do(func() {
		initErr = setup()
	})
	return initErr
}
```

This is common for lazy initialization and one-time setup tasks.

## `sync.Cond`

`Cond` provides a condition variable that allows goroutines to wait until a condition changes.

```go
var (
	mu    sync.Mutex
	cond  = sync.NewCond(&mu)
	ready bool
)

func waitUntilReady() {
	mu.Lock()
	for !ready {
		cond.Wait()
	}
	mu.Unlock()
}

func setReady() {
	mu.Lock()
	ready = true
	cond.Signal()
	mu.Unlock()
}
```

`Cond` is more advanced and useful when one goroutine needs to wait for another to change shared state.

## `sync.Map`

`sync.Map` is a concurrent map implementation designed for concurrent access.

```go
var m sync.Map

m.Store("name", "Alice")
value, _ := m.Load("name")
fmt.Println(value)
```

It is useful when you need a map shared across many goroutines and want to avoid building a custom lock around a regular `map`.

## `sync.Pool`

`sync.Pool` is used to reuse temporary objects and reduce allocation overhead.

```go
var pool = sync.Pool{
	New: func() any {
		return &bytes.Buffer{}
	},
}

buf := pool.Get().(*bytes.Buffer)
buf.Reset()
// use buffer
pool.Put(buf)
```

This is helpful for short-lived objects that are repeatedly allocated and discarded.

## When to use each primitive

- use `Mutex` for simple shared-state protection
- use `RWMutex` when reads dominate and writes are fewer
- use `WaitGroup` to coordinate goroutine completion
- use `Once` for lazy, one-time initialization
- use `Cond` when goroutines need to wait for state changes
- use `sync.Map` for concurrent map access
- use `sync.Pool` for temporary object reuse

## Common synchronization problems

### 1. Forgetting to unlock

Always ensure your lock is released, usually with `defer`.

```go
mu.Lock()
defer mu.Unlock()
```

### 2. Deadlocks

Deadlocks happen when goroutines wait on each other in a cycle.

### 3. Locking too broadly

Holding a lock for too long reduces concurrency and can hurt performance.

### 4. Using `WaitGroup` incorrectly

`Add` should be called before launching goroutines, and `Done` should be called exactly once per goroutine.

## Best practices

- keep critical sections short
- prefer channels for communication over shared state when possible
- use `defer` to unlock or release resources
- avoid holding locks while doing long-running work
- choose the smallest synchronization primitive that fits the task
- test concurrent code with the race detector

## Practical exercises

Try these exercises:

1. protect a counter with a mutex and run it from many goroutines
2. implement a reader-writer pattern using `RWMutex`
3. use `WaitGroup` to wait for several workers
4. build a one-time initialization example with `Once`
5. write a simple `Cond` example for waiting on state changes

## Recommended learning order

1. understand why synchronization is needed
2. learn `Mutex` and `RWMutex`
3. use `WaitGroup` for goroutine coordination
4. study `Once` and `Cond`
5. learn `sync.Map` and `sync.Pool` for specialized patterns

## Related topics

- goroutines
- channels
- context
- race conditions
- concurrency design patterns

## Real-world relevance

The `sync` package is used in:

- web servers
- worker pools
- caches
- shared configuration objects
- concurrent data pipelines
- parallel processing systems

## Summary

The `sync` package is essential for building safe concurrent Go programs. These primitives let you coordinate goroutines, protect shared state, manage lifecycle, and optimize temporary allocations. Mastering them is a major step toward writing reliable concurrent software.

The key ideas to remember are:

- synchronization prevents data races
- `Mutex` and `RWMutex` protect shared resources
- `WaitGroup` waits for goroutines to finish
- `Once` handles one-time initialization
- `Cond`, `Map`, and `Pool` solve more specialized coordination and memory problems

Mastering the `sync` package helps you write robust and scalable Go applications.
