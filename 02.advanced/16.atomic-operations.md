# Atomic Operations in Go

## Introduction

Atomic operations are low-level operations that complete as a single indivisible step. In concurrent programming, they are used to safely update shared variables without using a lock in every case. In Go, the `sync/atomic` package provides primitives for atomic operations on integers and pointers.

This guide explains what atomic operations are, why they matter, the primitives in `sync/atomic`, and when to use them instead of mutexes or channels.

## Why this topic matters

Atomic operations matter because they help you:

- update shared state safely across goroutines
- avoid data races without heavy locking
- implement counters, flags, and reference updates efficiently
- build lock-free or low-contention concurrency patterns

They are especially useful when the shared state is simple and performance matters.

## Learning objectives

By the end of this topic, you should be able to:

- understand what atomicity means
- use the `sync/atomic` package
- perform atomic loads, stores, increments, and compares-and-swaps
- compare atomic operations with mutexes
- apply atomic operations safely in real code
- recognize when atomic operations are appropriate and when they are not

## Prerequisites

Before learning atomic operations, make sure you are comfortable with:

- goroutines
- shared state and race conditions
- mutexes and basic synchronization
- basic package imports

## What is atomicity?

An operation is atomic when it appears to happen all at once from the perspective of other goroutines. In other words, no other goroutine can observe a partially completed update.

For example, incrementing a shared integer is not atomic in the general sense because it involves reading, modifying, and writing the value. Without synchronization, two goroutines can interfere.

## Why atomic operations are needed

Consider this code:

```go
var counter int64

func increment() {
	counter++
}
```

If multiple goroutines call `increment`, the result can be incorrect. Atomic operations solve this by providing a safe way to update the variable.

## The `sync/atomic` package

The package provides functions for:

- `AddInt32`, `AddInt64`
- `LoadInt32`, `LoadInt64`, `LoadUint32`, `LoadUint64`
- `StoreInt32`, `StoreInt64`, `StoreUint32`, `StoreUint64`
- `CompareAndSwapInt32`, `CompareAndSwapInt64`
- `SwapInt32`, `SwapInt64`
- `AddUintptr`, `LoadPointer`, `StorePointer`, `SwapPointer`

## Atomic integer example

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var counter int64

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}

	wg.Wait()
	fmt.Println(atomic.LoadInt64(&counter))
}
```

This is safe because the increment is performed atomically.

## `Add` operations

```go
atomic.AddInt64(&counter, 1)
```

This increments the counter atomically. It is commonly used for metrics, request counts, and reference counting.

## Load and store operations

```go
atomic.StoreInt64(&counter, 10)
value := atomic.LoadInt64(&counter)
```

These operations are used to write and read values safely without a mutex.

## Compare-and-swap

Compare-and-swap (CAS) is a fundamental atomic primitive.

```go
old := atomic.LoadInt32(&value)
for {
	if atomic.CompareAndSwapInt32(&value, old, old+1) {
		break
	}
	old = atomic.LoadInt32(&value)
}
```

CAS is useful for lock-free algorithms and optimistic update patterns.

## Swap operations

```go
atomic.SwapInt64(&counter, 42)
```

This atomically replaces the current value with a new one and returns the previous value.

## Atomic pointers

The package also supports atomic pointer operations.

```go
var p atomic.Pointer[int]

v := 42
p.Store(&v)
fmt.Println(*p.Load())
```

This is useful for managing shared references safely.

## When to use atomic operations

Atomic operations are a good fit when:

- the shared state is a simple scalar such as an integer or pointer
- you need low contention and high performance
- you are implementing counters, flags, or status values
- you want to avoid locking for a simple update

## When not to use atomic operations

Atomic operations are not a good fit when:

- you need to update multiple fields together
- you need complex invariants or transactions
- the data structure is larger or more complex than a single value
- you need to coordinate multiple operations as one logical step

In those cases, a mutex or channel-based design may be clearer.

## Atomic operations vs mutexes

| Approach | Best when                                      | Trade-offs                                |
| -------- | ---------------------------------------------- | ----------------------------------------- |
| Atomic   | simple scalar updates                          | limited to simple values, less expressive |
| Mutex    | protecting shared state and complex structures | more overhead, more blocking              |
| Channels | coordinating goroutines and passing data       | less direct for shared numeric state      |

## Common mistakes

### 1. Using atomic operations for complex state

Atomic operations are not a drop-in replacement for full synchronization when multiple fields must stay consistent.

### 2. Mixing atomic and non-atomic access

If a variable is updated atomically, it should also be read atomically in the same logical context.

### 3. Assuming atomic means lock-free forever

Atomic operations are usually efficient, but they still have overhead and can be affected by contention.

## Best practices

- use atomics for simple shared counters or flags
- combine atomics with other synchronization when needed
- use `atomic.Load` and `atomic.Store` consistently
- prefer a mutex when the logic is more complex than a single value update
- keep the code readable and document the intended concurrency semantics

## Practical exercises

Try these exercises:

1. build a counter shared across multiple goroutines using `atomic.AddInt64`
2. implement a simple flag that is set atomically and read atomically
3. compare a mutex-based counter with an atomic counter
4. use `CompareAndSwap` to implement a retry loop
5. create a small reference-counting example

## Recommended learning order

1. understand the idea of atomicity
2. learn basic atomic load/store operations
3. practice `Add` and `CompareAndSwap`
4. compare atomic operations with mutexes and channels
5. use them in low-level concurrency design

## Related topics

- sync package
- mutexes
- data races
- concurrency patterns
- lock-free programming

## Real-world relevance

Atomic operations are used in:

- metrics collection
- reference counting
- state flags and counters
- low-level concurrency libraries
- performance-sensitive systems

## Summary

Atomic operations are a vital low-level concurrency tool in Go. They let you update shared variables safely and efficiently without always using a mutex. Understanding when to use them and when a stronger synchronization mechanism is better is an important part of building reliable concurrent software.

The key ideas to remember are:

- atomic operations complete as a single indivisible step
- `sync/atomic` provides safe primitives for simple shared values
- atomic operations are ideal for counters and flags
- more complex shared state usually needs a mutex or channel-based design

Mastering atomic operations helps you write efficient and correct concurrent code.
