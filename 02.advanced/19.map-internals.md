# Map Internals in Go

## Introduction

Maps are one of Go's most used built-in data structures. They store key-value pairs and provide fast lookup by key. Under the hood, maps are implemented as hash tables, and understanding their internals helps you write code that is correct, efficient, and predictable.

This guide explains how Go maps work internally, including hashing, buckets, growth, iteration, nil maps, and performance considerations.

## Why this topic matters

Maps matter because they are widely used in Go programs for:

- configuration and metadata
- caching
- indexes and lookup tables
- aggregation and counting
- JSON and protocol decoding

A good grasp of map internals helps avoid subtle bugs and performance problems.

## Learning objectives

By the end of this topic, you should be able to:

- understand what a map is and how it stores data
- explain how hashing and buckets work
- know how map growth happens
- understand iteration behavior and randomness
- avoid common map pitfalls
- reason about map performance and memory characteristics

## Prerequisites

Before learning map internals, make sure you are comfortable with:

- basic Go syntax
- slices, structs, and functions
- pointers and references
- basic hashing concepts
- basic performance thinking

## What is a map?

A map is a collection of key-value pairs. It provides constant-time average lookup, insertion, and deletion, assuming a good hash function and moderate load.

```go
m := map[string]int{
	"apple": 3,
	"banana": 5,
}
```

## Map representation

A Go map is a pointer to an internal runtime structure. When you create a map, you are not dealing with a simple array of key-value pairs directly; you are dealing with a hash table implementation.

## Hashing

When you access a map entry, Go computes a hash of the key and uses it to find the appropriate bucket.

The hash is used to:

- find the bucket
- reduce collisions
- support fast lookup

The exact hash algorithm depends on the key type and runtime implementation.

## Buckets and slots

The map is organized into buckets. Each bucket contains a small number of slots, each of which can hold a key/value pair.

A map lookup usually works like this:

1. hash the key
2. choose a bucket from the map's bucket array
3. inspect the slots in that bucket
4. compare the key to find a matching entry

## Collision handling

When two different keys hash to the same bucket, the map handles the collision by storing both entries in that bucket or in overflow storage. This is why maps remain efficient even with many entries.

## Growth and rehashing

As entries are added, the map may become too full. When this happens, the runtime grows the map and rehashes the entries into a larger structure.

This helps maintain performance. Without growth, lookup performance would degrade as the load factor increases.

## Load factor

The load factor describes how full a map is. A high load factor means more collisions and potentially slower lookups.

Go's runtime uses heuristics to grow the map before performance becomes poor.

## Nil maps

A nil map is a map variable that has no underlying map allocated.

```go
var m map[string]int
```

You cannot write to a nil map:

```go
m["x"] = 1 // panic
```

But reading from a nil map returns the zero value:

```go
fmt.Println(m["x"]) // 0
```

## Zero value of a map

The zero value of a map is `nil`.

```go
var m map[string]int
fmt.Println(m == nil) // true
```

## Map access semantics

```go
value, ok := m[key]
```

The `ok` result tells you whether the key exists. This is important because a missing key and a stored zero value are different cases.

## Iteration over maps

Map iteration is randomized. The iteration order is not guaranteed and can vary between runs.

```go
for k, v := range m {
	fmt.Println(k, v)
}
```

Do not assume a stable order when ranging over maps.

## Map iteration and mutation

Do not mutate a map while ranging over it. This can lead to undefined behavior or runtime issues.

```go
for k := range m {
	delete(m, k)
}
```

This is unsafe and should be avoided.

## Map values and references

Maps are reference types. Assigning one map to another variable shares the same underlying map.

```go
m1 := map[string]int{"a": 1}
m2 := m1
m2["b"] = 2
fmt.Println(m1["b"]) // 2
```

This is why modifying `m2` also affects `m1`.

## Maps and pointers

The map itself is a pointer-like reference, but the values stored inside the map are not automatically pointers. A map value can be a struct, slice, map, or pointer.

```go
m := map[string][]int{}
```

Be careful when storing mutable values and expecting independent copies.

## Performance considerations

Maps are usually very fast for lookup, but several factors matter:

- key type quality and hashing cost
- number of elements
- load factor
- allocation pressure during growth

For large maps, avoiding unnecessary rehashing and reducing repeated allocations can improve performance.

## Common map mistakes

### 1. Reading from a nil map

This is safe for reads but writing to a nil map panics.

### 2. Assuming iteration order

Map iteration order is intentionally randomized.

### 3. Mutating during iteration

Avoid modifying a map while ranging over it.

### 4. Using a map with uncomparable keys

Map keys must be comparable. Slices and maps cannot be used as map keys.

```go
var bad = map[[]int]int{} // invalid
```

## Best practices

- initialize maps before writing to them
- use `make(map[K]V)` when you need a map value
- check `ok` when reading values
- avoid excessive map growth in hot paths
- prefer small, focused maps over global shared state when possible

## Practical exercises

Try these exercises:

1. create a map and retrieve values with the `ok` idiom
2. iterate over a map and observe random order
3. demonstrate the effect of writing to a nil map
4. compare map lookup with slice lookup for a small dataset
5. create a map of structs and update values safely

## Recommended learning order

1. understand basic map syntax and semantics
2. learn hashing, buckets, and growth
3. study nil maps and zero values
4. understand iteration and mutation rules
5. apply performance-conscious design choices

## Related topics

- slices
- hash tables
- performance optimization
- memory management
- data structures

## Real-world relevance

Maps are used in:

- caches
- configuration systems
- request context and metadata
- registries and indexes
- graph and dependency representations

## Summary

Maps in Go are hash-table-based data structures that offer fast key-based lookup. Their internals include hashing, buckets, collision handling, growth, and rehashing. Understanding these details helps you use maps effectively and safely in real systems.

The key ideas to remember are:

- maps are hash tables
- keys must be comparable
- map iteration order is random
- nil maps cannot be written to
- growth and rehashing happen automatically

Mastering map internals makes you better at writing efficient and correct Go code.
