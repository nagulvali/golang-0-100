# Channels in Go

## Introduction

Channels are one of Go's most important concurrency primitives. They provide a safe and expressive way for goroutines to communicate and synchronize with each other. Instead of sharing memory and coordinating manually, Go encourages passing data through channels.

This guide explores channels from the fundamentals to advanced usage patterns, including buffered channels, directional channels, select-based coordination, closing channels, and common design patterns.

## Why this topic matters

Channels matter because they help you:

- communicate safely between goroutines
- avoid shared mutable state where possible
- build pipelines and worker systems
- coordinate producer-consumer patterns
- write clearer concurrent code

In idiomatic Go, channels are often preferred over locks for communication.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a channel is
- create and use channels in goroutines
- distinguish between unbuffered and buffered channels
- use directional channels
- close channels safely and handle shutdown patterns
- apply channels in real-world concurrency designs

## Prerequisites

Before learning channels, make sure you are comfortable with:

- goroutines and basic concurrency concepts
- functions and control flow
- slices, maps, and structs
- basic synchronization concepts

## What is a channel?

A channel is a typed conduit through which you can send and receive values between goroutines.

```go
ch := make(chan int)

go func() {
	ch <- 42
}()

fmt.Println(<-ch)
```

This is one of the simplest and most important examples in Go.

## Creating channels

```go
ch := make(chan int)
```

The type of the channel determines the type of values it carries.

```go
strCh := make(chan string)
```

## Sending and receiving

### Send

```go
ch <- value
```

### Receive

```go
value := <-ch
```

A send or receive operation may block until the other side is ready.

## Unbuffered channels

An unbuffered channel has no capacity. A send blocks until another goroutine receives, and a receive blocks until a send is available.

```go
ch := make(chan int)

go func() {
	ch <- 1
}()

fmt.Println(<-ch)
```

This creates a synchronous handshake between goroutines.

## Buffered channels

A buffered channel has a fixed capacity.

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2
```

Buffered channels allow sends to proceed up to capacity without an immediate receiver.

### Example

```go
ch := make(chan int, 3)
ch <- 1
ch <- 2
fmt.Println(len(ch)) // 2
```

Buffered channels are useful when you want to reduce blocking between producers and consumers.

## Blocking behavior

Channels make synchronization explicit.

- sending to an unbuffered channel blocks until a receiver is ready
- receiving from an unbuffered channel blocks until a sender is ready
- buffered channels block only when full or empty

This makes channels ideal for coordination.

## Channel direction

You can specify whether a channel is intended only for sending or only for receiving.

```go
func sendValue(ch chan<- int, value int) {
	ch <- value
}

func readValue(ch <-chan int) int {
	return <-ch
}
```

This improves readability and prevents misuse.

## Closing channels

A sender can close a channel to signal that no more values will be sent.

```go
ch := make(chan int)

go func() {
	for i := 0; i < 3; i++ {
		ch <- i
	}
	close(ch)
}()

for v := range ch {
	fmt.Println(v)
}
```

### Important rules

- only the sender should close a channel
- receivers can test whether a channel is closed using `v, ok := <-ch`
- receiving from a closed channel returns the zero value immediately

## Range over channels

You can iterate over a channel until it is closed.

```go
for v := range ch {
	fmt.Println(v)
}
```

This is a very common pattern for consuming streams of data.

## Select with channels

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
		fmt.Println("from ch1:", msg1)
	case msg2 := <-ch2:
		fmt.Println("from ch2:", msg2)
	}
}
```

`select` is ideal for timeouts, multiplexing, and choosing among multiple sources.

## Timeouts with channels

```go
select {
case msg := <-ch:
	fmt.Println(msg)
case <-time.After(2 * time.Second):
	fmt.Println("timeout")
}
```

This pattern is common in network and service code.

## Producer-consumer pattern

One of the most common channel designs is producer-consumer.

```go
func producer(ch chan<- int) {
	for i := 0; i < 5; i++ {
		ch <- i
	}
	close(ch)
}

func consumer(ch <-chan int) {
	for v := range ch {
		fmt.Println(v)
	}
}
```

This pattern separates production from consumption cleanly.

## Fan-out and fan-in

### Fan-out

One input source can be distributed to multiple workers.

### Fan-in

Multiple channels can be merged into one output channel.

These are common in batch processing, stream handling, and data pipelines.

## Channels and goroutine coordination

Channels are widely used for synchronization.

```go
done := make(chan struct{})

go func() {
	// work
	close(done)
}()

<-done
```

A closed `struct{}` channel is often used as a signal.

## Channel pitfalls

### 1. Sending on a nil channel

```go
var ch chan int
ch <- 1 // blocks forever
```

### 2. Reading from a closed channel

A receive from a closed channel returns the zero value immediately. That can be surprising if you were expecting a real value.

### 3. Forgetting to close channels

Not closing channels can leave consumers waiting forever.

### 4. Blocking forever

Deadlocks can occur if goroutines are waiting on each other without progress.

## Best practices

- use channels to communicate, not to share memory
- close channels only from the sender side
- use buffered channels when they improve throughput
- prefer `range` over manual loop termination when possible
- use `select` for timeouts and multiplexing
- avoid unnecessary channel complexity

## Practical exercises

Try these exercises:

1. create an unbuffered channel and send/receive values between goroutines
2. build a buffered channel example
3. implement a producer-consumer program using channels
4. use `select` with a timeout
5. close a channel and range over it safely

## Recommended learning order

1. learn basic send/receive behavior
2. understand unbuffered vs buffered channels
3. use channel direction and closing semantics
4. apply `select` and timeout patterns
5. build producer-consumer and pipeline-style systems

## Related topics

- goroutines
- concurrency
- select
- worker pools
- pipelines
- context

## Real-world relevance

Channels are used in:

- web servers
- job queues
- event processing systems
- message pipelines
- background workers
- distributed processing components

## Summary

Channels are a core communication mechanism in Go. They help goroutines exchange data safely and coordinate work without relying on shared mutable state. Understanding channels is essential for writing idiomatic, scalable concurrent Go programs.

The key ideas to remember are:

- channels connect goroutines safely
- unbuffered channels synchronize send/receive
- buffered channels decouple producers and consumers
- closing channels signals completion
- `select` enables coordination among multiple channels

Mastering channels is a major step toward writing reliable concurrent Go code.
