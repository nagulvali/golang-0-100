# Defer, Panic, and Recover in Go

## Introduction

Go provides three related language features—`defer`, `panic`, and `recover`—that help manage cleanup, handle unrecoverable situations, and (optionally) resume execution after a panic. Used correctly, they simplify resource management and harden long-running programs. Misused, they can obfuscate control flow and hide bugs. This document explains each feature, how they interact, idiomatic patterns, common pitfalls, and practical examples.

## Learning objectives

- Explain `defer` semantics and ordering (LIFO) for deferred calls
- Use `defer` for resource cleanup, unlocking, and timing
- Understand `panic` semantics and when to use it (and when not to)
- Use `recover` to handle panics safely, and know its limitations
- Apply safe patterns for HTTP servers, goroutines, and libraries
- Avoid common mistakes (recovering in the wrong goroutine, swallowing errors, defer in loops)

## `defer` basics

`defer` schedules a function call to run after the surrounding function returns. Deferred calls execute in LIFO order (last deferred, first executed).

```go
func f() {
	defer fmt.Println("first")
	defer fmt.Println("second")
	fmt.Println("body")
}
// Output:
// body
// second
// first
```

Deferred function arguments are evaluated immediately, but the function call is executed later.

```go
i := 1
defer fmt.Println(i) // prints 1, because i is evaluated now
i = 2
```

Common `defer` uses:

- Close files, network connections, database rows: `defer f.Close()`
- Release locks: `mu.Lock(); defer mu.Unlock()`
- Stop timers or rollback transactions
- Measure elapsed time: `start := time.Now(); defer log.Printf("%s took", time.Since(start))`

Performance note: `defer` has small overhead. In tight loops where extremely high performance is required, prefer explicit cleanup; in most code `defer`'s clarity outweighs cost.

## `panic` basics

`panic` stops normal execution and begins unwinding the goroutine's stack, running deferred calls along the way. If `panic` reaches the top of the goroutine without being recovered, the program crashes and prints a stack trace.

Use `panic` for unrecoverable programmer errors (invariants violated), initialization failures that should stop the program, or as a last-resort when continuing is unsafe.

Do NOT use `panic` for ordinary error handling or expected runtime errors — prefer returning `error` values.

Example:

```go
func mustOpen(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	return f
}
```

## `recover` basics and rules

`recover` regains control of a panicking goroutine and returns the value passed to `panic`. `recover` only works if called directly by a deferred function in the same goroutine where the panic occurred. Calling `recover` outside of defers or in a different goroutine returns `nil`.

Pattern to convert panic into an error:

```go
func doSafe() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	// code that might panic
	return nil
}
```

Important: `recover` only intercepts panics in the same goroutine; it cannot stop a panic from crashing another goroutine. Use `defer`+`recover` inside each goroutine you launch if you need to prevent goroutine-level crashes from terminating the whole program.

## Idiomatic patterns

1. Resource cleanup:

```go
f, err := os.Open("file")
if err != nil { return err }
defer f.Close()
// use f
```

2. Locking:

```go
mu.Lock()
defer mu.Unlock()
// critical section
```

3. Recover at goroutine boundaries (server handlers, worker goroutines):

```go
go func() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("goroutine panic: %v\n%s", r, debug.Stack())
		}
	}()
	// work
}()
```

4. HTTP servers: recover in middleware to avoid crashing the server and return 500:

```go
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in handler: %v\n%s", rec, debug.Stack())
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
```

5. Named return values and `defer` mutation:

`defer` can modify named return values because deferred functions run after the return values are set but before the function returns.

```go
func f() (err error) {
	defer func() { err = fmt.Errorf("wrapped: %w", err) }()
	return errors.New("orig")
}
// f() returns: wrapped: orig
```

Use this feature sparingly — it can be powerful for consistent error wrapping, but it also hides control flow.

## Common pitfalls and how to avoid them

- Recovering in the wrong place: `recover` must run in a deferred function on the same goroutine. Recovering in a different goroutine is ineffective.
- Swallowing errors: don't `recover` and silently ignore panics that indicate bugs. Always log or transform to an appropriate error.
- `defer` in loops: defers execute at function return; in long loops `defer` inside the loop may accumulate many deferred calls and leak resources. Prefer explicit closes inside loops or limit scope.

Bad example:

```go
for _, f := range files {
	fd, _ := os.Open(f)
	defer fd.Close() // defers pile up until function exit
}
```

Better:

```go
for _, f := range files {
	fd, _ := os.Open(f)
	func() {
		defer fd.Close()
		// process fd
	}()
}
```

- Panic vs error: prefer returning errors for expected runtime conditions; reserve panic for programmer errors or unrecoverable conditions.
- Panics do not cross goroutines: a panic in one goroutine does not automatically panic others; top-level panics that are not recovered crash the program.

## Debugging panics

- Use `runtime/debug.Stack()` to capture stack traces in `recover` handlers.
- Rely on the program's printed stack trace when the runtime aborts for diagnosing the root cause.

Example with stack:

```go
defer func() {
	if r := recover(); r != nil {
		log.Printf("panic: %v\n%s", r, debug.Stack())
	}
}()
```

## When to recover and when not to

- Recover in top-level goroutines (server handlers, worker loops) to keep the process alive and to convert panics into structured logs/errors.
- Avoid recovering deep inside library code; libraries should return errors and leave the decision to recover/log to the application.

## Examples

1. Simple cleanup with defer:

```go
func copyFile(dst, src string) error {
	in, err := os.Open(src)
	if err != nil { return err }
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil { return err }
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
```

2. Recover and report in a goroutine:

```go
go func() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("worker crashed: %v\n%s", r, debug.Stack())
		}
	}()
	// do work that might panic
}()
```

3. Wrap panics into errors at API boundary:

```go
func safeRun(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}
```

## Summary and best practices

- Use `defer` for cleanup and unlocks; be mindful of its LIFO order and argument evaluation timing.
- Use `panic` sparingly for unrecoverable programmer errors, not for ordinary control flow.
- Use `recover` at goroutine boundaries or top-level handlers to prevent a single panic from crashing the program, and always log or convert the panic to an error.
- Avoid `defer` accumulation in long-running loops; prefer small scopes for deferred cleanup.
- Prefer returning errors from libraries and let the application layer decide whether to recover.

## References

- The Go Programming Language Specification: `defer` statements
- Go blog posts and official docs on panic and recover
- `runtime/debug` package for stack traces
