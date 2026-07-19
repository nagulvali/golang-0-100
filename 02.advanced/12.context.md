# Context in Go

## Introduction

The `context` package provides a way to carry deadlines, cancellation signals, and request-scoped values through a program. It is one of the most important packages for writing responsive, cancellable, and well-behaved concurrent Go code.

This guide explains what `context` is, how to create and use it, how it interacts with goroutines and HTTP handlers, and how to design programs that stop work cleanly.

## Why this topic matters

`context` matters because real systems must handle:

- cancellation when a user aborts a request
- timeouts when operations take too long
- shutting down long-running tasks cleanly
- passing request-scoped metadata through layers of code

Without context, background work can continue long after it is no longer useful.

## Learning objectives

By the end of this topic, you should be able to:

- understand what `context` is and why it exists
- create contexts with `context.Background`, `context.TODO`, and derivations
- use cancellation, deadlines, and timeouts
- pass context through functions and goroutines
- use context in HTTP and service code
- follow best practices for context usage

## Prerequisites

Before learning `context`, make sure you are comfortable with:

- goroutines
- channels and `select`
- basic HTTP concepts
- error handling
- package imports

## What is `context`?

`context` is a mechanism for carrying request-scoped values and cancellation signals across API boundaries and between goroutines.

The package provides a simple interface:

```go
type Context interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}
```

Each context can be cancelled, have a deadline, and carry values.

## Creating contexts

### Background

```go
ctx := context.Background()
```

Use this as the root context for top-level operations.

### TODO

```go
ctx := context.TODO()
```

Use this when you are unsure which context to use yet.

## Cancellation with `WithCancel`

```go
ctx, cancel := context.WithCancel(context.Background())

defer cancel()

go func() {
	<-ctx.Done()
	fmt.Println("cancelled")
}()
```

Calling `cancel()` signals that the work should stop.

## Deadlines and timeouts

### WithTimeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

defer cancel()
```

### WithDeadline

```go
deadline := time.Now().Add(2 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
```

These are useful when operations should not hang indefinitely.

## Passing context through your code

A common pattern is to pass `context.Context` as the first argument to functions that may block or be cancelled.

```go
func doWork(ctx context.Context, name string) error {
	select {
	case <-time.After(2 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

This makes long-running work cancellable from the caller.

## Context and goroutines

Contexts are especially useful when launching goroutines.

```go
func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("worker", id, "stopped")
			return
		default:
			fmt.Println("worker", id, "working")
			time.Sleep(500 * time.Millisecond)
		}
	}
}
```

When the context is cancelled, the loop exits cleanly.

## Context values

You can attach values to a context using `context.WithValue`.

```go
type key string

const userKey key = "user"

func withUser(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, userKey, name)
}

func getUser(ctx context.Context) string {
	if v, ok := ctx.Value(userKey).(string); ok {
		return v
	}
	return ""
}
```

Context values are request-scoped and should be used sparingly.

## When to use context values

Context values are appropriate for:

- request IDs
- tracing data
- user identity
- correlation IDs

They are not a replacement for function parameters or explicit dependencies.

## Context in HTTP handlers

Go servers use context heavily.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	go func() {
		<-ctx.Done()
		fmt.Println("request cancelled")
	}()

	fmt.Fprintln(w, "ok")
}
```

When a client disconnects or the request times out, the context is cancelled.

## Context and database or external calls

When your program calls a database, remote API, or queue, it should usually pass the context so the operation can stop if the request is cancelled.

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

defer cancel()

// Example: db.QueryContext(ctx, ...)
```

This is especially important for server code.

## Cancellation propagation

One of the strongest features of `context` is cancellation propagation. When a parent context is cancelled, derived contexts are cancelled too.

```go
parent, cancel := context.WithCancel(context.Background())
child, childCancel := context.WithCancel(parent)

defer childCancel()

defer cancel()
```

Cancelling the parent cancels the child as well.

## Context and `select`

Contexts work very naturally with `select`.

```go
select {
case <-ctx.Done():
	fmt.Println("done")
case msg := <-ch:
	fmt.Println(msg)
}
```

This is a common pattern for cancelling work while waiting on other operations.

## Common mistakes

### 1. Using `context` values for everything

Context values are not meant to replace normal function parameters.

### 2. Ignoring `ctx.Err()`

When a context is cancelled, the caller should usually return the error.

### 3. Using `context.Background()` everywhere

This is okay at the top level, but derived contexts are more useful for deadlines and cancellation.

### 4. Forgetting to cancel derived contexts

A leak of contexts can keep goroutines alive longer than necessary.

### 5. Passing `nil` context

Functions often expect a non-nil context. Use `context.Background()` or `context.TODO()` when appropriate.

## Best practices

- pass `context.Context` as the first argument to functions that may block
- prefer `context.WithTimeout` for external calls
- cancel derived contexts when done
- keep context values small and request-scoped
- treat `ctx.Err()` as a first-class signal of cancellation
- avoid storing large objects in context values

## Practical exercises

Try these exercises:

1. create a context that times out after 1 second
2. start a goroutine that exits when the context is cancelled
3. pass a context through a function chain
4. use context in a simple HTTP handler
5. compare a cancelled operation with a normal one

## Recommended learning order

1. understand the purpose of `context`
2. create contexts with `Background`, `TODO`, `WithCancel`, `WithTimeout`
3. pass contexts through functions and goroutines
4. use context values carefully
5. apply context to HTTP and service code

## Related topics

- goroutines
- channels
- select
- cancellation and timeouts
- HTTP servers
- concurrency patterns

## Real-world relevance

`context` is used everywhere in production Go systems:

- web servers
- API clients
- database and cache access
- background workers
- streaming services
- graceful shutdown logic

## Summary

`context` is a fundamental building block for writing robust concurrent Go programs. It lets you propagate cancellation, deadlines, and request metadata through your system in a clean and consistent way. Mastering `context` is essential for building responsive, scalable, and well-behaved services.

The key ideas to remember are:

- `context` carries cancellation and deadlines
- derived contexts inherit cancellation from parents
- contexts are ideal for long-running operations and request-scoped values
- use them to stop work cleanly and avoid leaks

Mastering `context` helps you write more dependable Go applications.
