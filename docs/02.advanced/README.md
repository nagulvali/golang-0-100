# Advanced

This section takes Go beyond the basics and explores intermediate and advanced features. You will learn how Go works under the hood, how to write safe concurrent programs, and how to build efficient systems using generics, reflection, networking, and profiling.

## Learning overview

After mastering fundamentals, use this section to deepen your understanding of Go internals and advanced idioms. Topics include:

- Memory management, escape analysis, and pointer behavior
- Interfaces, polymorphism, and runtime type handling
- Generics and reusable abstraction patterns
- Concurrency primitives with goroutines, channels, and `select`
- Synchronization, cancellation, and context propagation
- Networking, HTTP servers, gRPC, and WebSocket communication
- Testing, benchmarking, profiling, and race detection
- Data structure internals for slices, maps, and interfaces

## Topic index

- [ ] [01.deep-pointers](01.deep-pointers.md) – Deep pointer concepts and memory references
- [ ] [02.memory-management](02.memory-management.md) – Allocation, stack vs heap, and garbage collection
- [ ] [03.escape-analysis](03.escape-analysis.md) – How Go decides where values live
- [ ] [04.interfaces](04.interfaces.md) – Interface design and dynamic dispatch
- [ ] [05.empty-interface](05.empty-interface.md) – `interface{}` usage and type assertions
- [ ] [06.generics](06.generics.md) – Type parameters, constraints, and generic functions
- [ ] [07.reflection](07.reflection.md) – Reflect package and runtime type information
- [ ] [08.concurrency](08.concurrency.md) – Concurrency design patterns and safety
- [ ] [09.goroutines](09.goroutines.md) – Goroutine lifecycle and scheduling
- [ ] [10.channels](10.channels.md) – Channel communication and directionality
- [ ] [11.select](11.select.md) – Multiplexing channel operations
- [ ] [12.context](12.context.md) – Cancellation, deadlines, and request scope
- [ ] [13.sync-package](13.sync-package.md) – Mutexes, RWMutex, WaitGroup, and once
- [ ] [14.worker-pools](14.worker-pools.md) – Worker pool architecture and task parallelism
- [ ] [15.pipeline-patterns](15.pipeline-patterns.md) – Pipeline and stream processing in Go
- [ ] [16.atomic-operations](16.atomic-operations.md) – Atomic primitives and concurrent safety
- [ ] [17.scheduler](17.scheduler.md) – Go scheduler internals and goroutine management
- [ ] [18.garbage-collector](18.garbage-collector.md) – GC behavior, tuning, and runtime impact
- [ ] [19.map-internals](19.map-internals.md) – Map implementation and performance considerations
- [ ] [20.slice-internals](20.slice-internals.md) – Slice header, capacity, and growth behavior
- [ ] [21.interface-internals](21.interface-internals.md) – Interface value layout and runtime costs
- [ ] [22.network-programming](22.network-programming.md) – TCP/UDP socket programming fundamentals
- [ ] [23.http-server](23.http-server.md) – Building HTTP servers and client usage
- [ ] [24.grpc](24.grpc.md) – gRPC services and protocol buffer integration
- [ ] [25.websocket](25.websocket.md) – WebSocket communication and real-time flows
- [ ] [26.testing](26.testing.md) – Unit tests, table-driven tests, and test organization
- [ ] [27.benchmarking](27.benchmarking.md) – Writing benchmarks and measuring performance
- [ ] [28.profiling](28.profiling.md) – CPU, memory, and block profiling tools
- [ ] [29.race-conditions](29.race-conditions.md) – Race detection and concurrent debugging
- [ ] [30.design-patterns](30.design-patterns.md) – Go-centric design patterns and best practices

## Suggested projects

For the complete practice track, see [31.challenges](31.challenges.md) and [32.projects](32.projects.md).

- **Concurrent worker pool**: Build a task runner that fetches data in parallel, processes results through channels, and handles cancellation with `context`.
- **Metrics-enabled HTTP service**: Create a small HTTP service with endpoint handlers, request logging, and simple profiling or benchmark tests.
