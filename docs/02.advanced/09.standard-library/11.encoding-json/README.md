# encoding/json

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **encoding/json** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[11. encoding/json](../README.md#11-encodingjson)**.

## What it covers

- Marshal and Unmarshal
- Struct tags
- How unmarshalling matches fields
- Strict decoding with `json.Decoder`
- Streams: many JSON values, and JSON Lines
- Decoding into `any`, `json.Number` and `json.RawMessage`
- Maps, slices, byte slices and embedded structs
- Custom JSON with `Marshaler` and `Unmarshaler`
- Errors you will meet
- Other edge cases
- Common mistakes

## Prerequisites

- [Sorting and cmp](../10.sorting-and-cmp/README.md)

## Practice

Solve the questions in [11.12 Practice](../README.md#1112-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← Sorting and cmp](../10.sorting-and-cmp/README.md) | [↑ Standard library](../README.md) | [encoding/json/v2 →](../12.encoding-json-v2/README.md)
