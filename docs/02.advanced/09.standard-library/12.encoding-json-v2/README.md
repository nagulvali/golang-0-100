# encoding/json/v2

> **Level:** Intermediate · **Reading time:** ~10 min · **Status:** ready · **Requires:** Go 1.27+
>
> Part of [02.advanced](../../README.md) › [09.standard-library](../README.md)

## Goal

By the end of this lesson you can explain **encoding/json/v2** in your own words and use it confidently in Go code.

## Read the lesson

This lesson is written in full, with runnable examples and their verified output (Go 1.27), in the topic README: **[12. encoding/json/v2](../README.md#12-encodingjsonv2)**.

## What it covers

- The API at a glance
- Defaults that changed from v1
- Struct tags in v2
- Custom encoding without methods: `WithMarshalers`
- Methods in v2: `MarshalJSONTo` and `UnmarshalJSONFrom`
- `jsontext`: tokens and raw values
- Using v2 options from v1 code, and migrating
- Common mistakes

## Prerequisites

- [encoding/json](../11.encoding-json/README.md)

## Practice

Solve the questions in [12.9 Practice](../README.md#129-practice), then check yourself against the topic's [summary](../README.md#summary).

## Further reading

- [Package documentation on pkg.go.dev](https://pkg.go.dev/std)
- [Go release notes](https://go.dev/doc/devel/release)

---

[← encoding/json](../11.encoding-json/README.md) | [↑ Standard library](../README.md) | [CSV, XML, gob, base64 and binary →](../13.csv-xml-gob-base64-binary/README.md)
