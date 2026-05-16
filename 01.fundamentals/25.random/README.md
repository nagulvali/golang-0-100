# Random in Go

## Introduction

Randomness appears in many programs: simulations, games, load testing, fuzzing, randomized algorithms, sampling, unique identifiers, and security tokens. Go provides both deterministic pseudo-random generators in `math/rand` and cryptographically secure randomness in `crypto/rand`. This chapter explains how to use both safely, when to choose one over the other, and how to avoid common mistakes.

## Learning objectives

- Understand deterministic pseudo-random generation in `math/rand`
- Use `rand.Source`, `rand.Rand`, and seeding patterns
- Generate common distributions: integers, floats, permutations, shuffles, and normal/Gaussian samples
- Use cryptographically secure randomness from `crypto/rand`
- Choose between pseudo-random and secure random sources correctly
- Understand concurrency, reproducibility, and repeatability
- Apply best practices for IDs, tokens, and security-sensitive data
- Avoid bad patterns like using `math/rand` for authentication or unseeded generators in production

## Random sources in Go

### `math/rand`

`math/rand` is a deterministic pseudo-random number generator (PRNG). It is suitable for non-security use cases where reproducibility or speed matters.

Key functions:

- `rand.Int()` — non-negative int
- `rand.Intn(n)` — integer in `[0,n)`
- `rand.Float64()` — float64 in `[0.0, 1.0)`
- `rand.Perm(n)` — permutation of `[0,n)`
- `rand.Shuffle(n, swap)` — shuffle a slice
- `rand.NormFloat64()` — normal distribution with mean 0, stddev 1
- `rand.ExpFloat64()` — exponential distribution with mean 1

Example:

```go
import "math/rand"

func rollDie() int {
    return rand.Intn(6) + 1
}
```

### `crypto/rand`

`crypto/rand` returns cryptographically secure random values backed by the operating system. Use it for security-sensitive data: tokens, keys, nonces, passwords, and UUIDs.

Key functions:

- `rand.Read(b []byte)` — fill buffer with random bytes
- `rand.Int(rand.Reader, max)` — secure random integer in `[0,max)`

Example:

```go
import "crypto/rand"

func secureToken(n int) ([]byte, error) {
    b := make([]byte, n)
    _, err := rand.Read(b)
    return b, err
}
```

## Seeding and determinism

`math/rand` is deterministic unless seeded with a varying value. The default global source is seeded with `1`, so repeated programs produce the same sequence unless you call `rand.Seed`.

Seed once at program startup for non-security randomness:

```go
rand.Seed(time.Now().UnixNano())
```

For reproducible tests and simulations, create a local seeded source:

```go
src := rand.NewSource(42)
r := rand.New(src)
```

Then use `r.Intn`, `r.Float64`, etc. This is useful for deterministic replay and unit tests.

### When to avoid seeding with time

- In security contexts, never use `time.Now()` as a source of entropy.
- Use `crypto/rand` for unpredictable values.

## Common random generation patterns

### Random integers

```go
n := rand.Intn(100) // [0, 100)
```

For inclusive ranges:

```go
func randInt(min, max int) int {
    return rand.Intn(max-min+1) + min
}
```

### Random floats

```go
x := rand.Float64() // [0, 1)
```

Scale and offset:

```go
x := rand.Float64()*10 + 5 // [5, 15)
```

### Random booleans

```go
b := rand.Intn(2) == 0
```

### Random permutations and shuffling

Use `rand.Perm` and `rand.Shuffle` for order randomization.

```go
order := rand.Perm(10)

items := []string{"a", "b", "c"}
rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
```

### Normal and exponential distributions

Sample from common continuous distributions:

```go
x := rand.NormFloat64() // normal(0,1)

y := rand.ExpFloat64() // exponential mean 1
```

You can rescale these values:

```go
mean, stddev := 100.0, 15.0
sample := rand.NormFloat64()*stddev + mean
```

### Random sampling without replacement

Use `rand.Perm` and slicing for sampling without replacement.

```go
idx := rand.Perm(len(items))[:k]
```

For weighted sampling, implement a cumulative distribution or use a library.

## `rand.Source` and `rand.Rand`

`rand.Source` defines a source of pseudo-random numbers. `rand.NewSource(seed)` creates a new source.

Use `rand.New` to create an independent PRNG:

```go
src := rand.NewSource(time.Now().UnixNano())
r := rand.New(src)
```

This allows separate generators in different packages or goroutines.

### Thread safety

The global `math/rand` functions are safe for concurrent use, but a custom `rand.Rand` is not safe for concurrent access unless you wrap it with a mutex.

If you need concurrent random access with a custom generator, use `rand.New(rand.NewSource(seed))` with external locking or use `sync.Pool` of generators.

## Cryptographic randomness

Use `crypto/rand` whenever unpredictability is required.

Generate secure bytes:

```go
b := make([]byte, 32)
if _, err := rand.Read(b); err != nil { return err }
```

Generate a secure integer in `[0,max)`:

```go
n, err := rand.Int(rand.Reader, big.NewInt(100))
```

This is the right choice for:

- session keys
- CSRF tokens
- API credentials
- salts and IVs
- UUID v4 generation

### Avoid using `math/rand` for security

`math/rand` is predictable when the seed is known. Do not use it for authentication, authorization, token generation, or any cryptographic material.

## Random IDs and tokens

For secure tokens, prefer `crypto/rand` with encoding.

```go
func secureHex(n int) (string, error) {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil { return "", err }
    return hex.EncodeToString(b), nil
}
```

For UUIDs, use a dedicated library or implement RFC 4122 using crypto randomness.

## Randomness in tests

Use deterministic local PRNGs to make tests reproducible.

```go
func TestShuffle(t *testing.T) {
    src := rand.NewSource(123)
    r := rand.New(src)
    r.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
    // assert deterministic result
}
```

Avoid relying on the global `rand` state in tests unless you explicitly seed and restore it.

## Best practices and pitfalls

- Use `math/rand` for simulations, games, randomized data, and non-security randomness.
- Use `crypto/rand` for all security-sensitive randomness.
- Seed `math/rand` explicitly for production programs if you need non-repeatable sequences.
- Use a local seeded `rand.Rand` for reproducible tests and simulations.
- Do not use `rand.Intn(0)` or other zero-length ranges; validate ranges first.
- Avoid `rand.Seed(time.Now().UnixNano())` in libraries; application code should manage seeding.
- Be careful when shuffling shared slices concurrently.
- Prefer `crypto/rand` over insecure randomness for any token or ID second guessable by attackers.

## Utilities and helpers

- `rand.NewSource(seed)` — create a seeded source
- `rand.New(src)` — create custom PRNG from source
- `rand.New(rand.NewSource(seed))` — independent generator
- `rand.Seed(seed)` — seed global generator
- `rand.Int`, `rand.Intn`, `rand.Int63`, `rand.Int63n`
- `rand.Float32`, `rand.Float64`, `rand.NormFloat64`, `rand.ExpFloat64`
- `rand.Perm`, `rand.Shuffle`
- `crypto/rand.Read`, `crypto/rand.Int`
- `math/big.NewInt` — use with `crypto/rand.Int`

## Example patterns

### Shuffle a slice safely

```go
items := []int{1, 2, 3, 4, 5}
rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
```

### Sample a random element

```go
func randomChoice(strings []string) string {
    return strings[rand.Intn(len(strings))]
}
```

### Generate a secure random hex token

```go
func randomToken(length int) (string, error) {
    b := make([]byte, length)
    if _, err := rand.Read(b); err != nil { return "", err }
    return hex.EncodeToString(b), nil
}
```

### Repeatable simulation

```go
src := rand.NewSource(42)
r := rand.New(src)
for i := 0; i < 5; i++ {
    fmt.Println(r.Intn(100))
}
```

## References

- `math/rand` package docs: https://pkg.go.dev/math/rand
- `crypto/rand` package docs: https://pkg.go.dev/crypto/rand
- `math/big` package docs: https://pkg.go.dev/math/big

## Summary

Go provides both deterministic pseudo-random generation and cryptographically secure random sources. Use `math/rand` for simulations, shuffling, sampling, and repeatable tests. Use `crypto/rand` for tokens, keys, and anything that must be unpredictable. Always choose the right source for your use case and avoid common security mistakes.
