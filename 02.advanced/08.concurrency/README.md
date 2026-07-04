# Concurrency in Go

## Introduction

Concurrency is one of the defining strengths of Go. It allows a program to perform multiple tasks independently and efficiently, whether those tasks are waiting for I/O, processing data, or handling many requests at the same time.

This guide explains concurrency from the ground up: what it means, how goroutines and channels work, how to coordinate work safely, and how to apply concurrency patterns in real applications.

## Why this topic matters

Concurrency matters because modern software often needs to:

- serve many users or requests at once
- avoid blocking while waiting for input/output
- parallelize independent work
- improve responsiveness and throughput

Go makes concurrency approachable with simple primitives such as goroutines, channels, and the `sync` package.

## Learning objectives

By the end of this topic, you should be able to:

- understand the difference between concurrency and parallelism
- create and manage goroutines
- communicate between goroutines using channels
- coordinate work with `select`, `sync.WaitGroup`, and contexts
- avoid race conditions and common concurrency bugs
- apply concurrency patterns in real programs

## Prerequisites

Before learning concurrency, make sure you are comfortable with:

- functions and control flow
- pointers, slices, maps, and structs
- error handling
- basic packages and imports
- interfaces and basic design concepts

## What is concurrency?

Concurrency is about structuring a program so that multiple tasks can make progress without necessarily running at exactly the same instant.

Parallelism is about executing multiple tasks at the same time, often on multiple CPU cores.

A useful mental model is:

- concurrency = dealing with lots of things at once
- parallelism = doing lots of things at once

## Why Go is good at concurrency

Go was designed with concurrency in mind. The language provides:

- goroutines for lightweight concurrent execution
- channels for safe communication
- the `sync` package for coordination
- the `context` package for cancellation and deadlines

These primitives are simple, expressive, and widely used in production systems.

## Goroutines

A goroutine is a lightweight thread managed by the Go runtime.

```go
package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("hello")
}

func main() {
	go sayHello()
	time.Sleep(100 * time.Millisecond)
}
```

The `go` keyword starts a new goroutine.

### Important notes

- goroutines are cheap compared to operating system threads
- a program exits when the main function returns, even if other goroutines are still running
- synchronization is needed when goroutines share data

## Goroutines and the main function

If the main function exits too early, background goroutines may be terminated.

```go
func main() {
	go func() {
		fmt.Println("running")
	}()
}
```

This may not print anything before the program exits.

To wait for goroutines, use:

- `time.Sleep` for simple demos
- `sync.WaitGroup` for robust coordination
- channels for communication

## Channels

Channels are the primary way goroutines communicate.

```go
ch := make(chan int)

go func() {
	ch <- 42
}()

value := <-ch
fmt.Println(value)
```

### Sending and receiving

```go
ch := make(chan string)

go func() {
	ch <- "hello"
}()

msg := <-ch
fmt.Println(msg)
```

Channels help avoid shared mutable state by passing messages between goroutines.

## Buffered vs unbuffered channels

### Unbuffered channel

```go
ch := make(chan int)
```

A send blocks until another goroutine receives.

### Buffered channel

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2
```

A buffered channel can hold values without an immediate receiver.

## Channel direction

You can restrict whether a channel is used for sending or receiving.

```go
func send(ch chan<- int, value int) {
	ch <- value
}

func receive(ch <-chan int) int {
	return <-ch
}
```

This improves clarity and safety.

## `select` statement

`select` lets a goroutine wait on multiple channel operations.

```go
func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		ch1 <- "one"
	}()

	go func() {
		ch2 <- "two"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Println("received from ch1:", msg1)
	case msg2 := <-ch2:
		fmt.Println("received from ch2:", msg2)
	}
}
```

`select` is especially useful in networking, timeouts, and multiplexing.

## `sync.WaitGroup`

`WaitGroup` waits for a collection of goroutines to finish.

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Println("goroutine", i)
		}(i)
	}

	wg.Wait()
}
```

This is the standard way to wait for multiple goroutines.

## `sync.Mutex`

A mutex provides mutual exclusion so only one goroutine can access a shared resource at a time.

```go
var mu sync.Mutex
var counter int

func increment() {
	mu.Lock()
	counter++
	mu.Unlock()
}
```

Without a mutex, data races can occur.

## `sync.RWMutex`

`RWMutex` allows multiple readers or one writer.

```go
var mu sync.RWMutex
var data int

func readData() int {
	mu.RLock()
	defer mu.RUnlock()
	return data
}

func writeData(v int) {
	mu.Lock()
	defer mu.Unlock()
	data = v
}
```

Use `RWMutex` when reads are common and writes are less frequent.

## Data races

A data race occurs when two goroutines access the same memory without synchronization.

```go
var count int

func increment() {
	count++
}
```

If multiple goroutines call this function at once, the result may be incorrect.

The Go race detector helps catch these issues:

```bash
go run -race main.go
```

## `context` package

The `context` package is used for cancellation, deadlines, and request-scoped values.

```go
ctx, cancel := context.WithCancel(context.Background())

defer cancel()

go func() {
	<-ctx.Done()
	fmt.Println("cancelled")
}()
```

Contexts are essential in servers, APIs, and long-running jobs.

## Worker pools

A worker pool is a common concurrency pattern where a fixed number of workers process tasks from a shared channel.

```go
type Job func()

func worker(id int, jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		job()
	}
}
```

This pattern is useful for limiting concurrency and making systems more predictable.

## Pipelines

A pipeline passes data through stages, where each stage processes and forwards results.

```go
func generator(out chan<- int) {
	for i := 0; i < 5; i++ {
		out <- i
	}
	close(out)
}

func square(in <-chan int, out chan<- int) {
	for v := range in {
		out <- v * v
	}
	close(out)
}
```

Pipelines are a powerful model for stream processing and data transformation.

## Fan-in and fan-out

- fan-out: one source sends work to many workers
- fan-in: many sources send results to one collector

These are useful for partitioning workload and combining results.

## Concurrency patterns in real applications

Go concurrency is used heavily in:

- HTTP servers and APIs
- background workers and job processors
- chat systems and streaming services
- data pipelines
- message brokers and queue consumers
- real-time monitoring systems

## Common mistakes

### 1. Forgetting to synchronize shared state

Shared variables require synchronization.

### 2. Starting goroutines without a stop mechanism

Use contexts or channels to cancel work.

### 3. Reading from a closed channel

Reading from a closed channel returns zero values, which can be confusing.

### 4. Using `time.Sleep` as a synchronization tool

It is okay for demos, but not reliable in production.

### 5. Creating too many goroutines

Too much concurrency can hurt performance and increase memory use.

## Best practices

- prefer communication over shared state
- keep goroutines focused on a single task
- use channels to coordinate work
- use `sync.WaitGroup` for lifecycle management
- use `context` for cancellation and deadlines
- test with the race detector
- design for graceful shutdown

## Practical exercises

Try these exercises:

1. launch several goroutines that print numbers and wait for them with `WaitGroup`
2. build a simple worker pool
3. implement a pipeline that squares numbers
4. write a program that uses `select` with timeouts
5. reproduce a race condition and fix it with a mutex

## Recommended learning order

1. learn what goroutines are
2. understand channels and buffered channels
3. use `select` and `WaitGroup`
4. learn mutexes and race conditions
5. apply contexts and worker pools
6. study pipelines and real-world concurrency systems

## Related topics

- goroutines
- channels
- select
- context
- sync package
- worker pools
- pipelines
- race conditions

## Real-world relevance

Concurrency is central to scalable systems. It helps servers handle many requests, background jobs run reliably, and systems respond quickly under load.

## Summary

Concurrency in Go is a powerful way to write responsive, efficient, and scalable programs. With goroutines, channels, and synchronization primitives, you can structure applications that process many tasks safely and effectively.

The most important ideas to remember are:

- concurrency is about composition of independent tasks
- goroutines are lightweight units of execution
- channels are the main communication mechanism
- synchronization is required when sharing state
- contexts help manage cancellation and deadlines

Mastering concurrency is a major step toward building modern Go systems.
