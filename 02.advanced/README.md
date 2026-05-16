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

- [ ] `01.deep-pointers` – Deep pointer concepts and memory references
- [ ] `02.memory-management` – Allocation, stack vs heap, and garbage collection
- [ ] `03.escape-analysis` – How Go decides where values live
- [ ] `04.interfaces` – Interface design and dynamic dispatch
- [ ] `05.empty-interface` – `interface{}` usage and type assertions
- [ ] `06.generics` – Type parameters, constraints, and generic functions
- [ ] `07.reflection` – Reflect package and runtime type information
- [ ] `08.concurrency` – Concurrency design patterns and safety
- [ ] `09.goroutines` – Goroutine lifecycle and scheduling
- [ ] `10.channels` – Channel communication and directionality
- [ ] `11.select` – Multiplexing channel operations
- [ ] `12.context` – Cancellation, deadlines, and request scope
- [ ] `13.sync-package` – Mutexes, RWMutex, WaitGroup, and once
- [ ] `14.worker-pools` – Worker pool architecture and task parallelism
- [ ] `15.pipeline-patterns` – Pipeline and stream processing in Go
- [ ] `16.atomic-operations` – Atomic primitives and concurrent safety
- [ ] `17.scheduler` – Go scheduler internals and goroutine management
- [ ] `18.garbage-collector` – GC behavior, tuning, and runtime impact
- [ ] `19.map-internals` – Map implementation and performance considerations
- [ ] `20.slice-internals` – Slice header, capacity, and growth behavior
- [ ] `21.interface-internals` – Interface value layout and runtime costs
- [ ] `22.network-programming` – TCP/UDP socket programming fundamentals
- [ ] `23.http-server` – Building HTTP servers and client usage
- [ ] `24.grpc` – gRPC services and protocol buffer integration
- [ ] `25.websocket` – WebSocket communication and real-time flows
- [ ] `26.testing` – Unit tests, table-driven tests, and test organization
- [ ] `27.benchmarking` – Writing benchmarks and measuring performance
- [ ] `28.profiling` – CPU, memory, and block profiling tools
- [ ] `29.race-conditions` – Race detection and concurrent debugging
- [ ] `30.design-patterns` – Go-centric design patterns and best practices

## Suggested projects

- **Concurrent worker pool**: Build a task runner that fetches data in parallel, processes results through channels, and handles cancellation with `context`.
- **Metrics-enabled HTTP service**: Create a small HTTP service with endpoint handlers, request logging, and simple profiling or benchmark tests.
