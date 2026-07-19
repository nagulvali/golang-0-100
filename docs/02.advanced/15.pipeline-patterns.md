# Pipeline Patterns in Go

## Introduction

A pipeline is a sequence of stages where data moves from one stage to the next, and each stage performs a specific operation. Pipelines are a powerful way to structure concurrent programs, especially when processing streams of data or coordinating several transformations.

This guide covers the fundamentals of pipelines, their design, common stages, fan-out and fan-in patterns, error handling, cancellation, and real-world use cases.

## Why this topic matters

Pipelines matter because they help you:

- split complex work into smaller, composable stages
- process data incrementally and concurrently
- improve readability and maintainability
- build streaming and transformation systems
- combine multiple goroutines and channels cleanly

They are a natural fit for I/O-heavy and data-processing workloads.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a pipeline is
- build single-stage and multi-stage pipelines
- use channels to connect pipeline stages
- design fan-out and fan-in architectures
- handle errors and cancellation in pipelines
- apply pipelines to practical go programs

## Prerequisites

Before learning pipeline patterns, make sure you are comfortable with:

- goroutines
- channels
- `select`
- worker pools
- basic error handling

## What is a pipeline?

A pipeline is a chain of processing stages. Each stage:

- receives input from an incoming channel
- performs work
- sends output to an outgoing channel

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

This forms a simple pipeline: generator -> square.

## Why pipelines are useful

Pipelines help you break a problem into steps that are:

- easy to reason about
- independently testable
- composable
- naturally concurrent

They are especially good for tasks like filtering, mapping, aggregation, or transformation.

## A simple pipeline example

```go
package main

import "fmt"

func generator(out chan<- int) {
	for i := 1; i <= 5; i++ {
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

func main() {
	gen := make(chan int)
	sq := make(chan int)

	go generator(gen)
	go square(gen, sq)

	for v := range sq {
		fmt.Println(v)
	}
}
```

## Pipeline stages

A good pipeline stage usually does one thing well.

Examples:

- input stage: read data from a file or API
- transform stage: uppercase strings, parse JSON, enrich records
- filter stage: remove invalid input
- aggregate stage: collect or summarize results

## Channel-based design

Channels are the glue of a pipeline. They connect stages while preserving order and enabling concurrency.

A stage can be written as:

```go
func stage(in <-chan T, out chan<- U) {
	for v := range in {
		out <- transform(v)
	}
	close(out)
}
```

This keeps the stage generic and reusable.

## Fan-out and fan-in

### Fan-out

Fan-out means sending work from one stage to multiple workers.

```go
func fanOut(in <-chan int, out []chan<- int) {
	for v := range in {
		for _, ch := range out {
			ch <- v
		}
	}
}
```

This is useful when you want several workers to process the same stream.

### Fan-in

Fan-in is the opposite: multiple upstream channels feed into one downstream channel.

```go
func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		ch := ch
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
```

These patterns are common in processing systems and distributed-style architectures.

## Pipeline with worker pools

You can combine pipelines and worker pools by letting a stage use a pool of workers.

```go
func workerStage(in <-chan int, out chan<- int, id int) {
	for v := range in {
		out <- v * v
	}
}
```

This gives you both modular structure and controlled concurrency.

## Error handling in pipelines

Pipelines should handle errors explicitly. A common pattern is to use a result structure.

```go
type Result struct {
	Value int
	Err   error
}
```

Then a stage can send `Result` values downstream.

```go
func stage(in <-chan int, out chan<- Result) {
	for v := range in {
		out <- Result{Value: v * v}
	}
	close(out)
}
```

For real systems, you may also use a separate error channel or a `multierror` approach.

## Cancellation in pipelines

Pipelines should stop cleanly when the upstream source is done or when a cancellation signal arrives.

```go
func stage(ctx context.Context, in <-chan int, out chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-in:
			if !ok {
				return
			}
			out <- v * v
		}
	}
}
```

This is especially important for long-running pipelines and APIs.

## Pipeline as composition

One of the biggest strengths of pipelines is that stages are composable.

```go
input := make(chan int)
intermediate := make(chan int)
output := make(chan int)

go generator(input)
go square(input, intermediate)
go cube(intermediate, output)
```

Each stage can be tested and reasoned about independently.

## Common pipeline patterns

### Map

Transform each input element.

### Filter

Drop elements that do not satisfy a condition.

### Reduce

Combine many elements into one result.

### Merge

Combine multiple streams into one.

### Split

Send data to multiple consumers.

## Common mistakes

### 1. Forgetting to close channels

A pipeline stage that does not close its output channel can leave downstream consumers blocked.

### 2. Creating unbounded buffering

Too much buffering can hide load issues and increase memory use.

### 3. Ignoring cancellation

Long pipelines should stop when the caller stops waiting.

### 4. Sharing state without synchronization

Stages should generally communicate through channels instead of shared mutable data.

## Best practices

- keep each stage focused on one responsibility
- make stages composable and reusable
- close channels from the sender side
- use context for cancellation where appropriate
- prefer bounded channels over unbounded buffering
- design stages to be testable in isolation

## Practical exercises

Try these exercises:

1. build a pipeline that generates numbers, filters even values, and squares them
2. add a fan-out stage with multiple workers
3. merge two streams into one output stream
4. add cancellation using context
5. create a pipeline with explicit error handling

## Recommended learning order

1. understand the producer-consumer idea
2. build a simple two-stage pipeline
3. add more stages and transformations
4. learn fan-out and fan-in
5. add cancellation and error handling

## Related topics

- goroutines
- channels
- worker pools
- select
- context
- concurrency patterns

## Real-world relevance

Pipelines are used in:

- ETL systems
- data transformation workflows
- stream processing systems
- message processing services
- log and event pipelines
- image and media processing

## Summary

Pipeline patterns are a powerful way to structure concurrent Go programs. By breaking work into composable stages and connecting them with channels, you can build efficient, readable, and scalable systems. Understanding pipelines is essential for building modern data-processing and service-oriented applications.

The key ideas to remember are:

- pipelines pass data through sequential stages
- channels connect stages
- fan-out and fan-in increase flexibility
- cancellation and error handling should be explicit
- pipelines are a strong compositional model for concurrent code

Mastering pipeline patterns will make you much more effective at designing concurrent systems in Go.
