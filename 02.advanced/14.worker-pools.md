# Worker Pools in Go

## Introduction

A worker pool is a concurrency pattern that uses a fixed number of workers to process tasks from a shared queue or channel. Instead of creating a new goroutine for every task, a worker pool reuses a limited number of workers and distributes work efficiently.

This guide explains what worker pools are, why they are useful, how to design them, and how to apply them in real systems such as HTTP servers, job processors, and data pipelines.

## Why this topic matters

Worker pools matter because they help you:

- control concurrency and avoid resource exhaustion
- reuse goroutines instead of spawning too many
- balance load across workers
- build scalable and predictable systems
- process many independent tasks efficiently

They are especially valuable when work is expensive, numerous, or bursty.

## Learning objectives

By the end of this topic, you should be able to:

- understand the purpose of a worker pool
- design a basic worker-pool architecture
- implement worker pools using channels and goroutines
- handle shutdown and cancellation cleanly
- apply worker pools to real workloads
- recognize when a worker pool is the right pattern

## Prerequisites

Before learning worker pools, make sure you are comfortable with:

- goroutines
- channels
- `select`
- basic synchronization
- error handling

## What is a worker pool?

A worker pool is a set of worker goroutines that repeatedly receive tasks and process them. A dispatcher sends jobs to workers through a shared channel.

Conceptually:

- one or more producers create jobs
- a dispatcher sends jobs to a task channel
- a fixed number of workers receive jobs and process them
- results are collected or passed onward

## Why use a worker pool?

Without a worker pool, a program might create thousands of goroutines for thousands of tasks. That can lead to:

- excessive memory usage
- poor scheduling performance
- unstable behavior under load

A worker pool caps concurrency and improves predictability.

## Basic worker pool example

```go
package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("worker %d processing job %d\n", id, job)
		results <- job * 2
	}
}

func main() {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	const numWorkers = 3
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(workerID, jobs, results)
		}(w)
	}

	for j := 1; j <= 10; j++ {
		jobs <- j
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println("result:", result)
	}
}
```

## Structure of a worker pool

A worker pool typically has four parts:

1. a task channel
2. a result channel or output stream
3. a fixed number of worker goroutines
4. a mechanism to stop or close the system cleanly

## Designing a worker pool

### Input

Jobs are sent into a channel. The size of this channel can be buffered to absorb bursts.

### Workers

Workers usually run an infinite loop and receive jobs until the channel is closed.

### Output

Results may be sent to another channel, written to disk, or stored in memory.

### Shutdown

A worker pool should have a shutdown signal or close its input channel to stop workers gracefully.

## Buffered channels and worker pools

Buffered channels can make a worker pool more resilient to bursty input.

```go
jobs := make(chan int, 100)
```

This allows producers to push work quickly without blocking immediately.

However, buffering should be used thoughtfully to avoid unbounded memory growth.

## Worker pool with context cancellation

Worker pools often need to stop when the system is shutting down or when a deadline is reached.

```go
func worker(ctx context.Context, id int, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker %d stopping\n", id)
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			results <- job * 2
		}
	}
}
```

This makes the worker pool responsive to shutdown signals.

## Worker pools vs goroutines per task

A worker pool is better when:

- many tasks are expected
- you want to limit concurrency
- you want predictable resource use

A goroutine-per-task design is simpler for small or one-off workloads.

## Common worker pool patterns

### 1. Fixed-size pool

A fixed number of workers handles all jobs.

### 2. Dynamic pool

Workers may be added or removed based on load.

### 3. Priority pool

Jobs are prioritized before being processed.

### 4. Retry worker pool

Workers retry failed jobs with backoff.

## Handling errors in worker pools

Each worker can report errors through a results channel or a separate error channel.

```go
type Result struct {
	Job int
	Err error
}
```

This is important for production systems where job failures matter.

## Worker pool design guidelines

- choose a worker count based on CPU, I/O, and system limits
- use bounded channels to prevent memory blowups
- close the input channel when producers are done
- use `WaitGroup` or a stop signal to coordinate shutdown
- make each work item small and independent when possible

## Common mistakes

### 1. Starting too many workers

Too many workers can hurt performance due to context switching and memory usage.

### 2. Never closing the input channel

Workers may keep waiting forever.

### 3. Ignoring shutdown behavior

Without cancellation or shutdown support, a worker pool may hang during shutdown.

### 4. Using shared state without synchronization

If workers share mutable data, use locks or channel-based design.

## Practical exercises

Try these exercises:

1. build a worker pool that processes integers and returns squared values
2. add a context-based shutdown signal to stop workers cleanly
3. create a pool that handles both successes and errors
4. compare a worker pool with a simple goroutine-per-task approach
5. build a worker pool that reads from a file or HTTP endpoint

## Recommended learning order

1. understand the basic producer-worker model
2. implement a fixed worker pool with channels
3. add shutdown and context cancellation
4. handle results and errors
5. apply the pattern to real workloads

## Related topics

- goroutines
- channels
- context
- sync package
- pipelines
- concurrency patterns

## Real-world relevance

Worker pools are used in:

- web servers and request processing
- background job systems
- image and video processing pipelines
- data ingestion systems
- queue consumers
- batch processing services

## Summary

Worker pools are a practical concurrency pattern for processing many independent tasks with controlled parallelism. They help balance resource usage and make systems more predictable. Mastering worker pools is essential for building scalable and efficient Go services.

The key ideas to remember are:

- worker pools reuse a fixed number of workers
- channels are used to distribute jobs and collect results
- bounded concurrency improves stability
- shutdown and cancellation should be planned from the beginning

Worker pools are one of the most useful patterns in concurrent Go programming.
