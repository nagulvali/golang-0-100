# Time in Go

## Introduction

Time is a core part of many Go programs: scheduling jobs, measuring performance, handling timestamps, working with deadlines, and interacting with distributed systems. Go's `time` package provides a rich set of types and utilities for representing instants, durations, formatting, parsing, time zones, and timers.

This chapter covers the `time.Time` and `time.Duration` types, clocks, parsing and formatting, UTC vs local time, time zones, arithmetic, deadlines, timers, tickers, rate limiting, sleep, and common time-related patterns.

## Learning objectives

- Understand the `time.Time` and `time.Duration` types
- Create, compare, and manipulate time values
- Parse and format timestamps with layouts
- Work with time zones and UTC/local time correctly
- Use timers, tickers, deadlines, and context for scheduling
- Measure latency and performance using `Since`, `Until`, and `time.Now()`
- Handle rolling windows, periodic work, backoff, and rate limiting
- Avoid common pitfalls with zero times, location data, and time math

## Core types

### `time.Time`

`time.Time` represents an instant in time with nanosecond precision. It is immutable and stores a location (`*time.Location`).

Common creation patterns:

```go
t := time.Now()
utc := time.Now().UTC()
```

Zero value:

```go
var zero time.Time
fmt.Println(zero.IsZero()) // true
```

### `time.Duration`

`time.Duration` is a signed integer type representing nanoseconds.

```go
d := 2 * time.Second
fmt.Println(d.String()) // "2s"
```

Duration constants:

```go
const (
    Nanosecond  = Duration(1)
    Microsecond = 1000 * Nanosecond
    Millisecond = 1000 * Microsecond
    Second      = 1000 * Millisecond
    Minute      = 60 * Second
    Hour        = 60 * Minute
)
```

## Creating and converting times

- `time.Now()` — current local time
- `time.Now().UTC()` — current UTC time
- `time.Date(year, month, day, hour, min, sec, nsec, loc)` — construct a time
- `time.Unix(sec, nsec)` — create from Unix epoch seconds and nanoseconds
- `time.UnixMilli`, `time.UnixMicro` — convenience constructors

Example:

```go
t := time.Date(2026, time.May, 16, 12, 30, 0, 0, time.UTC)
```

### Converting times

- `t.UTC()` — convert to UTC
- `t.Local()` — convert to local time zone
- `t.In(loc)` — convert to a specific location
- `t.Location()` — returns location
- `t.Zone()` — returns zone name and offset

## Comparing times

Use methods instead of comparison operators:

```go
if t1.Before(t2) { ... }
if t1.After(t2) { ... }
if t1.Equal(t2) { ... }
```

Note: `==` compares absolute time and location, while `Equal` compares instants in time ignoring location differences.

## Time arithmetic

- `t.Add(d)` — add a duration
- `t.AddDate(years, months, days)` — add calendar values
- `t.Sub(u)` — duration between times
- `t.Round(d)` and `t.Truncate(d)` — round to the nearest multiple of `d`
- `t.Add(-d)` — subtract duration

Example:

```go
d := 24 * time.Hour
next := t.Add(d)
ago := time.Now().Add(-7 * 24 * time.Hour)
```

## Parsing and formatting

Go uses layout strings based on a reference time: `Mon Jan 2 15:04:05 MST 2006`.

### Formatting

```go
now := time.Now()
fmt.Println(now.Format(time.RFC3339))
fmt.Println(now.Format("2006-01-02 15:04:05"))
```

Common layouts:

- `time.RFC3339`
- `time.RFC1123`
- `time.RFC1123Z`
- `time.RFC3339Nano`
- `time.Kitchen`

### Parsing

```go
s := "2026-05-16T12:30:00Z"
t, err := time.Parse(time.RFC3339, s)
```

Parse in a location:

```go
loc, _ := time.LoadLocation("America/New_York")
t, _ := time.ParseInLocation("2006-01-02 15:04:05", "2026-05-16 08:30:00", loc)
```

### Best practices for layouts

- Use named constants when possible
- Avoid manual string operations
- Keep layout examples in comments to avoid confusion
- Prefer RFC3339 for API-facing timestamps

## Time zones and locations

Use `time.LoadLocation()` to load a timezone from the IANA database.

```go
ny, err := time.LoadLocation("America/New_York")
nowNY := time.Now().In(ny)
```

UTC and local:

```go
t := time.Now().UTC()
local := t.Local()
```

### Location pitfalls

- `time.Now()` returns local time in the system default location
- `time.Parse()` uses UTC by default for layouts without zone information
- `time.Date(..., time.UTC)` explicitly creates UTC time
- `time.Date(..., time.Local)` uses local location
- `t.In(loc)` does not change the instant, only the representation

### Working with offsets

Use `time.FixedZone(name, offsetSeconds)` for fixed-offset time zones.

## Duration handling

Create durations with constants and arithmetic:

```go
d := 500 * time.Millisecond
if d < time.Second { ... }
```

Convert durations:

```go
fmt.Println(d.Seconds())
fmt.Println(d.Milliseconds())
fmt.Println(d.Nanoseconds())
```

Check duration signs:

```go
if d < 0 { ... }
```

### Rounding and truncating durations

```go
d = d.Round(time.Second)
d = d.Truncate(time.Minute)
```

### Parsing durations

```go
d, err := time.ParseDuration("1h30m")
```

## Timers, tickers, and sleeping

### `time.Sleep`

Sleep pauses the current goroutine.

```go
time.Sleep(100 * time.Millisecond)
```

Use `time.Sleep` for simple delays, but avoid it in production loops or tests unless necessary.

### `time.Timer`

A timer fires once after a duration.

```go
t := time.NewTimer(2 * time.Second)
<-t.C
```

Stop a timer before it fires:

```go
if !t.Stop() {
    <-t.C
}
```

Reset a timer safely:

```go
t.Reset(1 * time.Second)
```

### `time.Ticker`

A ticker fires repeatedly.

```go
ticker := time.NewTicker(1 * time.Second)
for range ticker.C {
    // periodic work
}
```

Stop tickers when done:

```go
ticker.Stop()
```

### `time.After` and `time.AfterFunc`

Simpler timer helpers:

```go
select {
case <-time.After(5 * time.Second):
    // timeout
case result := <-done:
}
```

`time.AfterFunc(d, fn)` runs a function after the duration expires.

## Deadlines and timeouts

Use deadlines and contexts for reliable cancellation.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

Time package deadlines:

```go
t, ok := ctx.Deadline()
```

Combine with channels:

```go
select {
case <-ctx.Done():
    return ctx.Err()
case <-workDone:
}
```

## Measuring elapsed time

Use `time.Now()` and `Since` / `Until`.

```go
start := time.Now()
// work
fmt.Println(time.Since(start))
```

Use `time.Since` instead of subtraction for clarity.

## Scheduling and rate limiting

### Periodic work

```go
ticker := time.NewTicker(1 * time.Minute)
defer ticker.Stop()
for range ticker.C {
    doWork()
}
```

### Backoff patterns

Use exponential backoff with jitter for retries.

```go
wait := time.Second
for i := 0; i < maxRetries; i++ {
    err := doWork()
    if err == nil { break }
    time.Sleep(wait)
    wait *= 2
    if wait > 30*time.Second { wait = 30 * time.Second }
}
```

### Rate limiting

Use `time.Ticker`, token buckets, or `golang.org/x/time/rate` for precise rate limiting.

```go
limiter := rate.NewLimiter(rate.Every(100*time.Millisecond), 1)
limiter.Wait(ctx)
```

## Time-related utilities

- `time.Sleep` — pause goroutine
- `time.After` — channel that fires once
- `time.NewTimer`, `time.NewTicker`
- `time.Tick` — convenience ticker (not stoppable)
- `time.Since`, `time.Until`
- `time.Now().Unix()`, `UnixMilli()`, `UnixMicro()`, `UnixNano()`
- `t.Format`, `time.Parse`, `time.ParseInLocation`
- `time.Date`, `time.LoadLocation`, `time.FixedZone`
- `t.Add`, `AddDate`, `Sub`, `Round`, `Truncate`
- `t.IsZero`, `t.Equal`, `Before`, `After`

## Common pitfalls

- Comparing times with `==` can be misleading because it includes location.
- `time.Parse` without a timezone returns UTC, which may be unexpected.
- `time.Now()` uses local timezone; use UTC for machine-readable timestamps.
- `time.Sleep` in tests can make tests slow and flaky.
- `time.Ticker` must be stopped to avoid leaks.
- `time.ParseDuration` accepts only specific units; `1m` means one minute, not one meter.
- Do not rely on `time.Now()` for monotonic elapsed time in distributed tracing; use `time.Since` or `time.Until` and preserve monotonic clock semantics.

## Monotonic clock

Go preserves monotonic clock readings in `time.Time` values created by `time.Now()`.

```go
start := time.Now()
end := time.Now()
elapsed := end.Sub(start)
```

Monotonic time is used only for durations, not for formatting or serialization.

## UTC vs local and serialization

Prefer `time.RFC3339` and UTC for API timestamps.

```go
fmt.Println(time.Now().UTC().Format(time.RFC3339))
```

To parse a serialized timestamp with zone:

```go
t, err := time.Parse(time.RFC3339, "2026-05-16T12:30:00Z")
```

## Example patterns

### Cron-like periodic task

```go
func runEvery(d time.Duration, stop <-chan struct{}) {
    ticker := time.NewTicker(d)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            doWork()
        case <-stop:
            return
        }
    }
}
```

### Timeout wrapper

```go
func withTimeout(d time.Duration, work func() error) error {
    done := make(chan error, 1)
    go func() { done <- work() }()
    select {
    case err := <-done:
        return err
    case <-time.After(d):
        return fmt.Errorf("timeout after %s", d)
    }
}
```

### Retry with jitter

```go
func retry(ctx context.Context, fn func() error) error {
    wait := 100 * time.Millisecond
    for {
        if err := fn(); err == nil {
            return nil
        }
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(wait + time.Duration(rand.Int63n(int64(wait)))):
        }
        wait *= 2
        if wait > 5*time.Second {
            wait = 5 * time.Second
        }
    }
}
```

## Best practices

- Use `time.Time` for instants and `time.Duration` for intervals.
- Preserve UTC for storage and API communication.
- Use `time.RFC3339` for JSON timestamps.
- Prefer `time.Now()` plus `Since`/`Until` for elapsed-time measurement.
- Stop timers and tickers to avoid goroutine leaks.
- Use contexts for timeouts and deadlines instead of raw `Sleep` when possible.
- Use `ParseInLocation` for inputs without explicit timezone information.
- Avoid mixing local time with UTC unless intentionally converting.

## References

- `time` package docs: https://pkg.go.dev/time
- Go blog posts on time formatting and timezone handling
- `golang.org/x/time` packages for rate limiting and additional utilities

## Summary

Go's `time` package is powerful but requires care. Understand the difference between instants and durations, use layouts for parsing and formatting, prefer UTC for APIs, and use timers and contexts for scheduling and deadlines. Mastering time in Go helps build reliable, predictable, and correct systems.
