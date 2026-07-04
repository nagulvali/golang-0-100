# Goroutines in Go

## Introduction

Goroutines are one of the most important features of Go. They let you run functions concurrently with very little overhead, enabling programs to handle many tasks efficiently without the complexity of traditional thread management.

This guide explains what goroutines are, how they work, how they differ from threads, how to manage them safely, and how to use them in real-world programs.

## Why this topic matters

Goroutines matter because they allow you to:

- perform multiple tasks at once
- avoid blocking on slow operations such as I/O
- build responsive servers and workers
- write cleaner concurrent code
- scale applications with simple primitives

In Go, goroutines are the foundation of modern concurrent programming.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a goroutine is
- start goroutines using the `go` keyword
- reason about goroutine lifecycle and scheduling
- avoid common pitfalls with goroutine execution
- coordinate goroutines with channels and synchronization primitives
- use goroutines effectively in real programs

## Prerequisites

Before learning goroutines, make sure you are comfortable with:

- basic Go syntax and functions
- variables, loops, and control flow
- pointers, structs, and methods
- basic concurrency concepts
- packages and imports

## What is a goroutine?

A goroutine is a lightweight function execution that runs concurrently with other goroutines. It is managed by the Go runtime rather than the operating system directly.

You start a goroutine by putting the `go` keyword before a function call:

```go
go doWork()
```

This creates a new goroutine that runs independently of the current one.

## First goroutine example

```go
package main

import (
	"fmt"
	"time"
)

func printMessage() {
	fmt.Println("Hello from a goroutine")
}

func main() {
	go printMessage()
	time.Sleep(100 * time.Millisecond)
}
```

The `time.Sleep` is only used here to allow the goroutine to run before the program exits.

## Goroutines vs threads

Goroutines are not the same as OS threads.

Key differences:

- goroutines are much lighter than threads
- the Go runtime schedules goroutines efficiently
- many goroutines can exist in a small amount of memory
- goroutines are managed by the runtime, not directly by the OS

A typical Go program may have thousands or even millions of goroutines, while OS threads are much more expensive.

## How goroutines work

When you start a goroutine:

1. the Go runtime creates a new stack segment for it
2. the scheduler runs it when a processor becomes available
3. it executes independently until it completes or blocks

The runtime uses a scheduler to multiplex many goroutines over a smaller set of OS threads.

## Goroutine lifecycle

A goroutine has a simple lifecycle:

- created when the `go` statement is executed
- scheduled to run
- may block on I/O, channels, or synchronization
- completes and returns

A goroutine can finish successfully or exit because the program terminates.

## Goroutines and main

A program exits when the `main` function returns. If other goroutines are still running, they may be terminated.

```go
func main() {
	go func() {
		fmt.Println("work")
	}()
}
```

This example may not print anything before the program exits.

To make goroutines finish reliably, you need synchronization or a mechanism such as:

- channels
- `sync.WaitGroup`
- context cancellation

## Launching multiple goroutines

```go
package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	fmt.Println("worker", id, "started")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("worker", id, "finished")
}

func main() {
	for i := 0; i < 3; i++ {
		go worker(i)
	}
	time.Sleep(1 * time.Second)
}
```

This demonstrates how multiple goroutines can run concurrently.

## Goroutine arguments

When launching a goroutine, be careful with loop variables.

### Common mistake

```go
for i := 0; i < 3; i++ {
	go func() {
		fmt.Println(i)
	}()
}
```

In this case, all goroutines may capture the same final value of `i`.

### Correct pattern

```go
for i := 0; i < 3; i++ {
	go func(i int) {
		fmt.Println(i)
	}(i)
}
```

Passing the loop variable as a parameter creates a new value per goroutine.

## Goroutines and shared state

Goroutines can safely share memory only when access is synchronized.

```go
var counter int

func increment() {
	counter++
}
```

If several goroutines call `increment` at the same time, the result may be incorrect. This is a data race.

Use synchronization such as:

- `sync.Mutex`
- `sync.RWMutex`
- atomic operations
- channels

## Goroutines and channels

Channels are the most common way for goroutines to communicate. A goroutine can send results to a channel, and another goroutine can receive them.

```go
ch := make(chan int)

go func() {
	ch <- 42
}()

fmt.Println(<-ch)
```

This is a simple pattern for passing data between goroutines.

## Goroutines and `WaitGroup`

`sync.WaitGroup` is used to wait for a set of goroutines to complete.

```go
package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("worker", id, "done")
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()
}
```

`WaitGroup` is more robust than `time.Sleep` for waiting on goroutines.

## Goroutines and context

The `context` package is useful when a goroutine needs to be cancelled or timed out.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

go func() {
	<-ctx.Done()
	fmt.Println("cancelled")
}()
```

Contexts help manage long-running or nested goroutine work.

## Goroutine scheduling

Go's scheduler multiplexes many goroutines onto a smaller number of OS threads. It is designed to be efficient and to reduce the overhead of thread management.

Key ideas:

- goroutines are cooperatively scheduled at points such as channel operations and function calls
- the scheduler balances work across processors
- blocking operations can cause the runtime to switch to other goroutines

You usually do not need to manage scheduling directly.

## Goroutines in real applications

Goroutines are used in:

- web servers handling many requests
- file processing and I/O-heavy systems
- background job workers
- streaming applications
- API clients that call many services
- data pipelines and parsers

## Common mistakes

### 1. Forgetting that main can exit early

If your program exits before goroutines finish, they may never complete.

### 2. Sharing memory unsafely

Without synchronization, shared state can cause races.

### 3. Using `time.Sleep` for coordination

This is fine for examples but unreliable for real applications.

### 4. Capturing loop variables incorrectly

Always pass the loop variable into the goroutine explicitly when needed.

## Best practices

- keep goroutines focused on one task
- use channels for communication
- use synchronization primitives when sharing state
- avoid launching unnecessary goroutines
- structure work so it can be cancelled or stopped cleanly
- test concurrent code with the race detector

## Practical exercises

Try these exercises:

1. start 10 goroutines that print numbers and wait for them to finish
2. build a simple worker that processes tasks from a channel
3. create a program that uses `WaitGroup` with multiple goroutines
4. reproduce and fix a data race using a mutex
5. write a program that uses context cancellation

## Recommended learning order

1. understand the `go` keyword and basic goroutine creation
2. practice launching multiple goroutines
3. learn how goroutines communicate with channels
4. use `WaitGroup` and context for coordination
5. study scheduling, blocking, and real-world usage

## Related topics

- concurrency
- channels
- select
- sync package
- context
- worker pools
- race conditions

## Real-world relevance

Goroutines are central to scalable Go systems. They are the reason Go is so effective for network services, streaming systems, and high-concurrency applications.

## Summary

Goroutines are lightweight concurrent units of execution that make Go powerful for modern software development. They are simple to start, efficient to run, and form the foundation of Go's concurrency model.

The main ideas to remember are:

- goroutines are lightweight and cheap
- they run concurrently with the main program
- you must synchronize shared state
- channels and `WaitGroup` help manage their lifecycle
- they are essential for building scalable applications

Mastering goroutines is a major step toward writing idiomatic and high-performance Go code.
