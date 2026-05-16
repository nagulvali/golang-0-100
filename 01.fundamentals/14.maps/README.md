# Maps in Go

## Introduction

Maps in Go are built-in unordered associative data structures (hash tables) that map keys to values. They are often used to implement dictionaries, sets, frequency counters, indexes, caches, and many other patterns where quick lookup by key is required.

This guide covers map basics, initialization, common patterns, performance considerations, concurrency, internals, and best practices — with practical examples you can apply immediately.

## Why this matters

Maps provide O(1) average-time lookups and are central to many algorithms and production systems. Mastering maps — their limitations, idioms, and performance trade-offs — is essential for writing idiomatic and efficient Go code.

## Learning objectives

- Understand map types and zero values
- Initialize maps safely (literals, `make`, capacity hints)
- Use map operations: lookup, insert, update, delete, iterate
- Know which types can be map keys and why
- Implement common patterns: sets, frequency counters, multi-maps, caches
- Handle concurrency safely with `sync.Map` or locks
- Recognize map internals and performance trade-offs
- Avoid common pitfalls (nil maps, iteration order, comparability)

## Basics: types, zero value, and initialization

A map type is written `map[K]V` where `K` is the key type and `V` is the value type.

Zero value (nil map):

```go
var m map[string]int
fmt.Println(m == nil) // true
// reads return the zero value for V
fmt.Println(m["missing"]) // 0
// writes to a nil map panic
// m["x"] = 1 // runtime panic: assignment to entry in nil map
```

Always initialize a map before writing to it:

```go
m := make(map[string]int)
m2 := map[string]int{"a": 1, "b": 2}

// preallocate backing size (capacity hint)
m3 := make(map[string]int, 100) // capacity hint; not a hard limit
```

Map literals can have explicit zero length or values:

```go
empty := map[string]int{}
nilmap := (map[string]int)(nil)
```

## Allowed key types

Map keys must be comparable types. Valid keys include:

- Booleans, numbers, strings
- Pointers
- Channels
- Interfaces (the dynamic value must be comparable)
- Structs and arrays — only if all their fields/elements are comparable

Invalid key types: slices, maps, and functions (they are not comparable).

Example: using a struct as a key:

```go
type Point struct{ X, Y int }
dist := map[Point]string{}
dist[Point{1,2}] = "A"
```

Be careful: using a mutable value (like a pointer) as a key uses its pointer value; changing the pointed-to data does not change the key's identity.

## Basic operations

Lookup with existence check (comma-ok):

```go
v, ok := m["key"]
if ok {
	// key present; v holds the value
}
```

Insert/update:

```go
m["k"] = 42
```

Delete:

```go
delete(m, "k")
// delete on missing key is safe (no panic)
```

Length:

```go
len(m)
```

Iteration (order is unspecified):

```go
for k, v := range m {
	fmt.Println(k, v)
}
```

Note: iteration order is intentionally random/unpredictable and must not be relied upon. To process keys in a deterministic order, extract keys, sort them, then iterate.

```go
keys := make([]string, 0, len(m))
for k := range m { keys = append(keys, k) }
sort.Strings(keys)
for _, k := range keys { fmt.Println(k, m[k]) }
```

## Common patterns

1. Set using `map[T]struct{}` (zero-sized sentinel):

```go
set := make(map[string]struct{})
set["alice"] = struct{}{}
if _, ok := set["alice"]; ok { /* present */ }
```

Using `struct{}` avoids extra memory for values and communicates intent.

2. Frequency/count map:

```go
counts := make(map[string]int)
for _, w := range words { counts[w]++ }
```

3. Multi-map (map to slice):

```go
mm := make(map[string][]int)
mm["a"] = append(mm["a"], 1)
```

4. Map of maps (nested maps):

```go
nested := make(map[string]map[string]int)
if nested["a"] == nil { nested["a"] = make(map[string]int) }
nested["a"]["x"] = 1
```

5. Memoization / cache (example):

```go
var fibCache = map[int]int{0:0, 1:1}
func fib(n int) int {
	if v, ok := fibCache[n]; ok { return v }
	v := fib(n-1) + fib(n-2)
	fibCache[n] = v
	return v
}
```

6. Grouping (group by key):

```go
groups := make(map[string][]Item)
for _, it := range items {
	key := it.Category
	groups[key] = append(groups[key], it)
}
```

## Map iteration and modification rules

- It is safe to delete map entries during a `for range` iteration.
- Adding new entries during iteration may or may not be observed in that iteration; the language spec leaves order unspecified. Avoid relying on newly added entries being iterated.
- Do not perform concurrent writes to a map from multiple goroutines without synchronization — doing so triggers a runtime panic.

## Concurrency: `sync.Map` and locking

Maps are not safe for concurrent write access. Options:

1. Use a mutex (recommended for most cases):

```go
type SafeMap struct{ mu sync.RWMutex; m map[string]int }
func (s *SafeMap) Get(k string) (int, bool) {
	s.mu.RLock(); v, ok := s.m[k]; s.mu.RUnlock(); return v, ok
}
func (s *SafeMap) Set(k string, v int) {
	s.mu.Lock(); s.m[k] = v; s.mu.Unlock()
}
```

2. Use `sync.Map` (specialized concurrent map in stdlib):

```go
var sm sync.Map
sm.Store("k", 42)
v, ok := sm.Load("k")
sm.Delete("k")
sm.Range(func(key, value interface{}) bool { fmt.Println(key, value); return true })
```

`sync.Map` performs well for certain access patterns (many goroutines, few writes). It stores `interface{}` keys/values so use types carefully and avoid excessive type assertions.

## Map internals and performance

- Maps are implemented as hash tables. The runtime manages resizing and hashing.
- `make(map[K]V, n)` gives a capacity hint to reduce rehashing, but it's not an exact capacity guarantee.
- For large maps, consider preallocating with a hint to avoid repeated allocations.
- Hashing cost: keys that are cheap to hash (strings, integers) are fast; complex keys (large structs) are more expensive.
- Load factor and rehashing are managed by the runtime; worst-case operations can be O(n) during a resize.

Memory notes:

- A map keeps memory for its internal buckets even after deletions; to release memory you may re-create the map:

```go
newM := make(map[K]V, len(m))
for k, v := range m { newM[k] = v }
m = newM
```

## Equality and copying

- Maps are not comparable (cannot use `==`) except for `nil` checks.
- To compare maps for content equality, compare lengths and each key/value pair, or use `reflect.DeepEqual` for convenience in tests.
- Copying a map value copies the header (reference to the same data). To clone the underlying data, allocate a new map and copy entries.

```go
func clone[K comparable, V any](m map[K]V) map[K]V {
	out := make(map[K]V, len(m))
	for k, v := range m { out[k] = v }
	return out
}
```

## JSON and encoding

- Maps marshal to JSON objects when using `encoding/json`, but only when the key type is `string`. Non-string keys need conversion to strings first.

```go
// valid
json.Marshal(map[string]int{"a":1})
// invalid directly
// json.Marshal(map[int]int{1:10}) // will error: json: unsupported type: map[int]int
```

## Useful helper functions and utilities

1. Keys slice (sorted):

```go
func SortedKeys(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m { ks = append(ks, k) }
	sort.Strings(ks)
	return ks
}
```

2. Map keys to slice of values (invert mapping):

```go
func Invert(m map[string]string) map[string][]string {
	out := make(map[string][]string)
	for k, v := range m { out[v] = append(out[v], k) }
	return out
}
```

3. Set difference/union/intersection helpers (for `map[T]struct{}` sets)

```go
func SetUnion(a, b map[string]struct{}) map[string]struct{} {
	out := make(map[string]struct{}, len(a)+len(b))
	for k := range a { out[k] = struct{}{} }
	for k := range b { out[k] = struct{}{} }
	return out
}
```

## Common pitfalls and gotchas

- Writing to a nil map panics — initialize with `make`.
- Map iteration order is random; sort keys for deterministic behavior.
- Keys must be comparable; slices, maps, and funcs are invalid keys.
- Concurrent map writes without synchronization cause runtime panics.
- Deleting while iterating is allowed, but be cautious with complex modifications.
- `make(map[K]V, n)` is a hint; it does not fix the capacity exactly.

## Best practices

- Use `map[T]struct{}` for sets.
- Pre-size maps when you have an estimate of the final size.
- Avoid using maps with large composite keys; prefer single integer/string keys or hashed identifiers.
- Document whether functions modify or return new maps. If retaining data across goroutine boundaries, copy or synchronize access.
- Prefer `sync.RWMutex` with a plain `map` for most concurrent use cases; use `sync.Map` for specialized concurrent patterns.

## Summary

Maps are indispensable for Go programming. This guide covered their creation, operations, allowed key types, idioms (sets, multi-maps, grouping), concurrency strategies, internals, performance tips, JSON considerations, and common pitfalls. Use the patterns and helper functions here to write safe, idiomatic, and efficient map-based code.

## References and further reading

- Go spec: maps — https://golang.org/ref/spec#Map_types
- runtime implementation notes and blog posts on Go maps and hashing
