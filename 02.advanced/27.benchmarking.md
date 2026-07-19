# Benchmarking in Go

## Introduction

Benchmarking is the process of measuring how fast code runs and how much memory it consumes. In Go, benchmarking is built into the standard tooling and works hand-in-hand with testing. It helps you answer questions such as: Is this implementation faster? Did this refactor introduce overhead? Which algorithm is more efficient?

This guide covers the fundamentals of measuring performance in Go, including benchmark syntax, common pitfalls, memory allocation analysis, comparison techniques, and how benchmarking fits into the broader performance workflow.

## Why this topic matters

Benchmarking matters because performance problems often appear only after code grows in complexity. Without measurement, optimization becomes guesswork.

Benchmarking helps you:

- compare implementations objectively
- identify hot paths in your code
- evaluate memory behavior
- guide trade-offs between simplicity and speed
- validate performance improvements with evidence

## Learning objectives

By the end of this topic, you should be able to:

- write benchmarks with the `testing` package
- run benchmarks with `go test -bench`
- interpret throughput and allocation metrics
- use `b.ResetTimer`, `b.StopTimer`, and `b.ReportAllocs`
- compare benchmarks reliably
- connect benchmarking with profiling and profiling-driven optimization

## Prerequisites

Before learning benchmarking, make sure you are comfortable with:

- basic Go syntax
- functions and loops
- testing basics
- basic understanding of complexity and memory allocation

## What is a benchmark?

A benchmark measures how a function performs across repeated executions. In Go, benchmarks use the `testing.B` type and are typically written in `_test.go` files.

```go
func BenchmarkConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = "hello" + "world"
	}
}
```

The `testing` framework chooses a suitable `b.N` automatically and runs the loop enough times to produce reliable timing data.

## Writing a benchmark

```go
package main

import "testing"

func BenchmarkSum(b *testing.B) {
	values := []int{1, 2, 3, 4, 5}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sum(values)
	}
}

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}
```

## Benchmark lifecycle helpers

Go provides several helpers for controlling benchmark behavior:

- `b.ResetTimer()` resets the timer before the measured section
- `b.StopTimer()` pauses timing around setup work
- `b.StartTimer()` resumes timing
- `b.ReportAllocs()` includes allocation statistics

Example:

```go
func BenchmarkSomething(b *testing.B) {
	data := prepareData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		process(data)
	}
}
```

## Benchmarking subcases

You can group related benchmarks using sub-benchmarks.

```go
func BenchmarkOperations(b *testing.B) {
	b.Run("small", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = doWork(10)
		}
	})

	b.Run("large", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = doWork(1000)
		}
	})
}
```

This is useful when the same function has different performance characteristics depending on input size.

## Running benchmarks

Use `go test -bench`:

```bash
go test -bench .
```

Useful flags:

- `-bench .` runs all benchmarks
- `-benchmem` includes memory allocation metrics
- `-run ^$` skips tests and only runs benchmarks
- `-count=5` repeats benchmarks for stability
- `-benchtime=1s` controls benchmark duration

## Interpreting results

A typical benchmark result looks like:

```text
BenchmarkSum-8    100000000    10.2 ns/op    0 B/op    0 allocs/op
```

Meaning:

- `ns/op`: average time per operation
- `B/op`: bytes allocated per operation
- `allocs/op`: allocations per operation

## Memory benchmarks

Some performance issues are about allocation pressure rather than raw speed. Use `b.ReportAllocs()` to see allocation behavior.

```go
func BenchmarkAllocate(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = make([]byte, 1024)
	}
}
```

## Benchmarking real code

Benchmarks should measure real behavior. Avoid accidentally measuring unrelated work such as setup, logging, or I/O that should be outside the timed region.

## Common benchmark mistakes

- measuring setup work instead of the target operation
- comparing benchmarks run under different conditions
- using unrealistic workloads
- ignoring allocations and memory behavior
- optimizing without understanding the bottleneck first

## Benchmarking vs microbenchmarking

A microbenchmark focuses on tiny code paths. This is useful, but it can be misleading if it does not reflect real workloads. Always relate the benchmark to the real usage scenario.

## Comparing implementations

Benchmarking is most useful when you compare alternatives fairly.

Example:

```go
func BenchmarkStringConcat(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = "a" + "b" + "c"
	}
}
```

Then compare with a builder-based approach or a preallocated buffer.

## Tooling around benchmarks

Useful tools include:

- `go test -benchmem`
- `benchstat` for comparing benchmark outputs
- `pprof` for deeper profiling

## Best practices

- benchmark the actual hot path
- keep benchmarks stable and reproducible
- use representative input sizes
- focus on measurable improvements
- combine benchmarking with profiling

## Practical exercises

Try these exercises:

1. benchmark a loop against a slice operation
2. compare a naive string concatenation approach with `strings.Builder`
3. add allocation reporting to a benchmark
4. benchmark different map lookup strategies
5. compare two sorting implementations

## Recommended learning order

1. write a simple benchmark
2. understand timer and allocation helpers
3. run benchmarks with flags and compare results
4. analyze memory and allocation behavior
5. use benchmarks together with profiling

## Related topics

- testing
- profiling
- concurrency
- data structures
- performance optimization

## Real-world relevance

Benchmarking is used in:

- API servers
- database drivers
- high-throughput pipelines
- CLI tools
- compiler and runtime-related code

## Summary

Benchmarking gives you evidence about performance. It turns vague concerns like “this feels slow” into measurable facts. When combined with profiling, benchmarking becomes one of the most valuable tools in a performance engineer’s toolkit.

The key ideas to remember are:

- benchmark the specific behavior you care about
- use representative inputs and stable setups
- look at both speed and allocations
- use benchmarks as evidence, not intuition

Mastering benchmarking helps you make smarter optimization decisions.
