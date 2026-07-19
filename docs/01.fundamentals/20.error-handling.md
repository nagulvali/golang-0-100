# Error Handling in Go

## Introduction

Error handling in Go is explicit: functions return error values which callers check and propagate. This design prioritizes clarity, explicit control flow, and simplicity over exceptions. Go provides the built-in `error` interface and a rich ecosystem of patterns and libraries for organizing, wrapping, annotating, and handling errors across small programs and large codebases.

This document covers the `error` interface, sentinel errors, wrapping and unwrapping, `errors` and `fmt` helper functions, `%w` verb, typed errors, sentinel vs dynamic errors, propagation patterns, retries, categorization, logging vs handling, best practices, and useful libraries.

## Learning objectives

- Understand the `error` interface and idiomatic return patterns
- Use `errors.New`, `fmt.Errorf`, `errors.Is`, `errors.As`, and `errors.Unwrap`
- Wrap errors with context without losing ability to inspect underlying causes
- Create sentinel and typed errors appropriately
- Design error handling strategies for libraries and applications
- Use retry/backoff, timeouts, and circuit-breakers in error-prone operations
- Integrate errors with logging, observability, and user-facing messages

## The `error` interface

The `error` interface is:

```go
type error interface { Error() string }
```

Functions return `error` as an extra return value:

```go
func ReadFile(path string) ([]byte, error)
```

Caller checks the returned error:

```go
data, err := ReadFile("x.txt")
if err != nil {
	return err
}
```

## Creating errors

- `errors.New("message")` — simple error with static message.
- `fmt.Errorf("format: %v", err)` — formatted error; use `%w` to wrap for unwrapping.
- `errors.Wrap` used to exist in pkg/errors; since Go 1.13, prefer `%w` and the standard library.

Example wrapping:

```go
if err := do(); err != nil {
	return fmt.Errorf("do failed: %w", err)
}
```

## Wrapping, unwrapping, inspection

- `errors.Unwrap(err)` returns the next wrapped error.
- `errors.Is(err, target)` checks whether `err` or any wrapped error equals `target` (uses `==` or `Is` method).
- `errors.As(err, &target)` finds the first error in the chain that can be assigned to `target`'s type and sets `target`.

```go
if errors.Is(err, io.EOF) { /* handle EOF */ }

var pathErr *os.PathError
if errors.As(err, &pathErr) { fmt.Println(pathErr.Path) }
```

Always wrap with `%w` when you want to preserve the causal chain for inspection; otherwise use `%v` for message-only formatting.

## Sentinel errors vs typed errors

- Sentinel errors (package-level `var ErrNotFound = errors.New("not found")`) are easy to compare with `errors.Is`, but can lead to brittle code if overused across packages.
- Typed errors (define a struct type implementing `Error()`) let you include structured information and use `errors.As` for extraction.

Example typed error:

```go
type NotFoundError struct{ Key string }
func (e NotFoundError) Error() string { return fmt.Sprintf("not found: %s", e.Key) }

// usage
return NotFoundError{Key: k}
```

Prefer typed errors for libraries where callers need access to structured fields; prefer sentinel errors for simple one-off checks.

## Error wrapping best practices

- Add context at the boundary where you can meaningfully enrich the error (file path, operation name, resource id).
- Avoid wrapping multiple times without adding value.
- When writing libraries, wrap errors with `%w` only when you expect callers to inspect them; otherwise return the original error or a typed error.

Good example:

```go
func LoadConfig(path string) error {
	b, err := os.ReadFile(path)
	if err != nil { return fmt.Errorf("read config %s: %w", path, err) }
	// parse...
}
```

## Creating error chains and preserving causes

With `%w` and `errors.Is`/`errors.As`, you can allow higher-level code to detect low-level conditions while preserving contextual messages.

```go
if err := run(); err != nil {
	if errors.Is(err, sql.ErrNoRows) { /* handle not found */ }
}
```

## Logging vs returning errors

- Libraries should return errors; deciding to log or not is the application's responsibility.
- Applications should log errors with sufficient context and observability metadata (request id, user id, trace id), and decide whether to expose sanitized messages to users.

## Retry, backoff, and transient errors

- Classify errors as transient or permanent. Only retry transient errors.
- Use libraries like `github.com/cenkalti/backoff/v4` or build simple exponential backoff with jitter.

Example pattern:

```go
for i := 0; i < maxAttempts; i++ {
	err := op()
	if err == nil { break }
	if !isTransient(err) { return err }
	time.Sleep(backoff(i))
}
```

## Context, timeouts, and cancellation

- Use `context.Context` for cancellation and deadlines; pass it into functions that perform I/O or long-running operations.
- Check `ctx.Err()` and return promptly when canceled.

```go
func Fetch(ctx context.Context, url string) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	_, err := http.DefaultClient.Do(req)
	return err
}
```

## Classifying errors and categories

- Create helper functions to classify errors (e.g., `IsTemporary(err)`, `IsUnauthorized(err)`).
- Expose typed errors or sentinel errors for callers to inspect.

Example:

```go
var ErrTemporary = errors.New("temporary")
func IsTemporary(err error) bool { return errors.Is(err, ErrTemporary) }
```

## Retrying with respect to context and idempotency

- Only retry idempotent operations by default (GET, PUT); for non-idempotent operations consider idempotency keys.
- Respect `context.Context` when waiting between retries.

## Error aggregation and multi-error

- For batch operations, you may want to collect multiple errors; use `golang.org/x/sync/errgroup` for parallel error handling, or `hashicorp/go-multierror` / `golang.org/x/exp/multierr` to aggregate.

Example using errgroup:

```go
var eg errgroup.Group
for _, url := range urls {
	url := url
	eg.Go(func() error { return fetch(url) })
}
if err := eg.Wait(); err != nil { /* at least one failed */ }
```

## Recover, panic, and when to use

- Panics are for unrecoverable programmer errors or initialization failures; do not use panics for normal error handling.
- Use `defer` with `recover()` in top-level goroutines (e.g., HTTP server handlers) to convert panics into errors/logs and avoid crashing the process.

Example recover wrapper:

```go
func safeHandler(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Errorf("panic: %v", rec)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		h(w, r)
	}
}
```

## Error handling in libraries vs applications

- Libraries: return errors (prefer typed errors for callers to inspect), keep logs out of libraries.
- Applications/CLI: handle and log errors, present user-friendly messages, map errors to exit codes or HTTP statuses.

## Mapping errors to HTTP statuses

- Define a mapping layer to convert internal errors to appropriate HTTP statuses and sanitized messages.

```go
func HTTPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound): http.Error(w, "not found", 404)
	case errors.Is(err, ErrUnauthorized): http.Error(w, "unauthorized", 401)
	default: http.Error(w, "internal error", 500)
	}
}
```

## Useful libraries and packages

- Standard library: `errors`, `fmt`, `context`
- `golang.org/x/sync/errgroup` — handle groups of goroutines
- `github.com/hashicorp/go-multierror` or `go.uber.org/multierr` — aggregate multiple errors
- `github.com/cenkalti/backoff/v4` — backoff/retry strategies
- `github.com/pkg/errors` — historical package with stack trace helpers (modern Go uses standard errors with `%w`)

## Examples and patterns

1. Propagate with context:

```go
func Read(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil { return nil, fmt.Errorf("read %s: %w", path, err) }
	return b, nil
}
```

2. Typed error with extraction:

```go
type ValidationError struct{ Field, Reason string }
func (e ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Reason) }

var err error = ValidationError{"email", "invalid"}
var ve ValidationError
if errors.As(err, &ve) { fmt.Println(ve.Field) }
```

3. Retry with backoff (simplified):

```go
for i := 0; i < 5; i++ {
	if err := call(); err == nil { break }
	if !isTransient(err) { return err }
	time.Sleep(time.Duration(i*i) * 50 * time.Millisecond)
}
```

4. Aggregate errors from parallel tasks:

```go
var mu sync.Mutex
var multi error
wg := sync.WaitGroup{}
for _, t := range tasks {
	wg.Add(1)
	go func(tt Task) {
		defer wg.Done()
		if err := tt.Run(); err != nil {
			mu.Lock(); multi = multierr.Append(multi, err); mu.Unlock()
		}
	}(t)
}
wg.Wait()
```

## Best practices

- Check errors explicitly and propagate with context using `%w` when appropriate.
- Prefer typed errors for libraries and sentinel errors for simple checks.
- Keep logging in the application layer; libraries should return errors instead of logging.
- Use `errors.Is` and `errors.As` for robust error inspection.
- Avoid panic for expected error conditions; reserve panic for programmer errors.
- Use `context` for cancellation and deadlines and respect it in all I/O operations.

## Summary

Effective error handling in Go combines explicit checks, contextual wrapping, structured (typed) errors where needed, and clear separation of library and application responsibilities. Use the standard `errors` utilities for wrapping and inspection, integrate with logging and observability at the application boundary, and prefer retries/backoff only for transient, idempotent operations.

## References

- `errors` package: https://pkg.go.dev/errors
- Go blog: Error handling and Go 1.13 updates
- `context` package: https://pkg.go.dev/context
