# Garbage Collector in Go

## Introduction

Garbage collection is the runtime mechanism that automatically finds and frees memory that is no longer used by a program. In Go, garbage collection is a core part of the runtime and is designed to make memory management mostly automatic while preserving performance and safety.

This guide explains how Go's garbage collector works, what it collects, how it relates to memory allocation, how it affects performance, and how you can write code that helps the garbage collector do its job well.

## Why this topic matters

Garbage collection matters because it affects:

- memory usage and growth
- pause times and latency
- allocation behavior
- application responsiveness
- how efficiently long-running services behave under load

Understanding GC helps you write more predictable applications and avoid memory-related performance issues.

## Learning objectives

By the end of this topic, you should be able to:

- understand what garbage collection is
- explain the purpose of garbage collection in Go
- understand how Go identifies live and dead memory
- reason about allocation, pointers, and reachability
- recognize common GC-related performance issues
- write code that is GC-friendly

## Prerequisites

Before learning the garbage collector, make sure you are comfortable with:

- pointers and references
- stacks vs heaps conceptually
- slices, maps, structs, and interfaces
- basic performance thinking
- concurrency basics

## What is garbage collection?

Garbage collection is the process of reclaiming memory that is no longer reachable from the program. When objects are no longer referenced, the runtime can reuse that memory for new allocations.

This removes the need for manual `free` calls in most Go programs.

## Why Go uses garbage collection

Go aims to balance:

- safety
- simplicity
- performance

Manual memory management is powerful but error-prone. GC makes it easier to write safe code without explicit deallocation.

## Reachability and liveness

The collector determines whether an object is still alive by checking whether it can be reached from a set of root objects.

Roots include:

- global variables
- local variables on stacks
- registers
- goroutine stacks
- objects referenced by other live objects

If an object cannot be reached from the roots, it is considered garbage.

## Allocation and the heap

Go allocates many values on the heap or stack depending on escape analysis and runtime decisions.

Objects that outlive the current function or are referenced from other parts of the program are usually allocated on the heap.

The garbage collector later reclaims heap memory that is no longer reachable.

## How the Go GC works

Modern Go uses a concurrent, tri-color mark-and-sweep collector. The process is conceptually:

1. mark roots as reachable
2. traverse object graph and mark reachable objects
3. sweep unmarked memory and reclaim it

### Mark phase

The collector starts from roots and traverses all reachable values. The object graph is explored recursively or iteratively.

### Sweep phase

Objects not marked as reachable are reclaimed.

## Tri-color marking

The collector uses colors to track object status:

- white: not yet discovered
- gray: discovered but children not yet processed
- black: fully processed and reachable

This approach allows the collector to avoid scanning everything repeatedly and helps make the process more efficient.

## Concurrent GC

Go's GC is designed to run concurrently with application code. This reduces the impact of GC pauses, especially in long-running services.

The collector may run in parallel with the mutator (the application) while tracking changes to memory.

## GC phases

A typical GC cycle includes:

- stop-the-world phase for some operations
- mark phase
- sweep phase
- cleanup and scheduling of next cycle

The exact implementation details vary with Go versions, but the overall goal remains the same: reclaim unreachable memory with minimal disruption.

## Heap growth and GC frequency

If your program allocates a lot of memory quickly, GC runs more frequently. This can affect performance and latency.

Common causes of frequent GC:

- large allocations
- short-lived objects
- excessive allocations in hot loops
- maps and slices that grow repeatedly

## Escape analysis

Escape analysis determines whether a value can stay on the stack or must be moved to the heap.

If a value escapes its creating function, it must live longer than the function and therefore needs heap allocation.

Example:

```go
func makeValue() *int {
	v := 42
	return &v
}
```

The variable `v` escapes because its address is returned, so it must be allocated on the heap.

## Stack vs heap

- stack allocation is cheap and fast
- heap allocation is more expensive and requires GC tracking
- values that remain local and do not escape can stay on the stack

The Go compiler tries hard to keep objects on the stack when possible.

## GC and pointers

The garbage collector must understand object references. It relies on the runtime knowing which values contain pointers and which do not.

This is why data layout and memory layout matter internally, and why the compiler/runtime work together to track reachable values.

## GC pause time

Pause time is the amount of time the application is briefly halted while the collector performs some work. Go aims to keep these pauses short, especially in server programs.

A program can still experience noticeable pause time if it allocates heavily or if the heap is large.

## Tuning GC behavior

You can influence GC behavior indirectly by:

- reducing allocations
- reusing objects
- using object pools where appropriate
- controlling heap growth
- avoiding unnecessary large temporary allocations

Runtime environment variables may also influence GC settings in some cases.

## Memory leaks in Go

Go does not have traditional memory leaks in the same way as manual memory management languages, but it can still retain memory accidentally.

Examples include:

- keeping references alive in global maps
- caching without limits
- long-lived slices that grow continuously
- goroutines that never exit
- channels that are never closed or drained

## GC-friendly coding practices

- reuse buffers where possible
- avoid unnecessary allocations in hot paths
- be careful with repeated map growth and slice growth
- return large objects only when necessary
- keep data structures bounded when possible
- profile memory usage before optimizing

## Profiling GC behavior

You can examine memory behavior using tools such as:

- `pprof`
- benchmarks
- heap profiles
- allocation profiles

Example:

```bash
go test -bench . -memprofile mem.out
```

These tools help identify where allocations are happening and whether GC costs are significant.

## GC and concurrency

The collector must work safely with concurrent goroutines. This is one reason Go uses runtime coordination and barriers to ensure that objects are not collected while still in use.

## Common misconceptions

### 1. GC makes memory management free

It reduces manual work, but poor allocation patterns can still hurt performance.

### 2. More garbage means the program is always broken

Some garbage is normal. The issue is whether allocation pressure is excessive or sustained.

### 3. GC always hurts performance

GC is designed to be efficient, but poor allocation patterns can make it costly.

## Practical exercises

Try these exercises:

1. write a program that allocates many short-lived objects and observe GC behavior
2. compare a stack-friendly implementation with one that causes escape
3. profile a small program using memory tools
4. build a program that retains objects unintentionally and analyze the effect

## Recommended learning order

1. understand reachability and allocation
2. learn escape analysis and stack vs heap
3. understand mark-and-sweep and tri-color GC
4. study GC performance and tuning
5. apply GC-friendly practices in real programs

## Related topics

- memory management
- escape analysis
- slices and maps
- interfaces
- profiling
- performance optimization

## Real-world relevance

Garbage collection is central to:

- web servers
- API backends
- cloud services
- long-running daemons
- data processing systems

Understanding GC helps you build applications that are both correct and performant.

## Summary

Go's garbage collector automatically reclaims memory that is no longer reachable. It works through mark-and-sweep mechanisms, reachability analysis, and concurrent execution to keep programs safe and efficient. Understanding how GC works helps you write code that uses memory more effectively and avoids surprising performance issues.

The key ideas to remember are:

- GC reclaims unreachable memory
- roots define what is still live
- escape analysis determines whether values go on the heap
- too many allocations can increase GC pressure
- GC is essential but should be understood for performance-sensitive code

Mastering garbage collection helps you reason about memory behavior and write more scalable Go programs.
