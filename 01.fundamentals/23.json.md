# JSON in Go

## Introduction

JSON is the most common data interchange format for web APIs, configuration files, storage, and event payloads. Go's `encoding/json` package is the standard way to encode and decode JSON, and it provides strong support for structs, tags, custom marshaling, streaming, and compatibility with dynamic data.

This chapter covers all core JSON concepts in Go: marshaling and unmarshaling, struct tags, custom encoding/decoding, dynamic vs typed data, streaming, performance, error handling, `json.RawMessage`, `map[string]interface{}`, anonymous structs, canonical JSON, validation, common patterns, and best practices.

## Learning objectives

- Understand how Go represents JSON with built-in types and structs
- Use `encoding/json` to marshal and unmarshal JSON data
- Apply struct tags, omitempty, custom field names, and inline fields
- Implement custom `MarshalJSON` and `UnmarshalJSON` methods
- Work with streaming JSON using `json.Decoder` and `json.Encoder`
- Handle unknown or flexible JSON shapes with `map[string]interface{}`, `interface{}`, and `json.RawMessage`
- Validate and normalize JSON input safely
- Optimize JSON performance and avoid common pitfalls
- Use helper utilities and standard library packages for JSON-centered workflows

## JSON basics in Go

Go maps JSON values to these Go types:

- JSON object -> `map[string]interface{}` or struct
- JSON array  -> `[]interface{}` or slice of typed values
- JSON string -> `string`
- JSON number -> `float64` when unmarshaled into `interface{}`
- JSON boolean -> `bool`
- JSON null -> `nil`

The principal functions are:

- `json.Marshal(v)` — encode Go value to JSON bytes
- `json.Unmarshal(data, &v)` — decode JSON bytes into Go value
- `json.NewEncoder(w)` and `json.NewDecoder(r)` — streaming encoding/decoding

Example:

```go
var data struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}
if err := json.Unmarshal(jsonBytes, &data); err != nil {
    return err
}
```

## Struct tags and field control

Struct tags are essential for JSON.

Key tag features:

- `json:"name"` — set JSON key name
- `json:"name,omitempty"` — omit empty zero values
- `json:"-"` — ignore field completely
- `json:",inline"` — support anonymous field embedding in some libraries (not supported by `encoding/json` directly)
- `json:"name,string"` — encode/decode numbers as JSON strings

Example with tags:

```go
type User struct {
    ID        int     `json:"id"`
    Name      string  `json:"name,omitempty"`
    Password string  `json:"-"`
    CreatedAt time.Time `json:"created_at"`
}
```

### Zero values and `omitempty`

`omitempty` omits zero values when encoding. Zero values depend on the type:

- numeric types: `0`
- boolean: `false`
- string: `""`
- slices, maps, pointers, interfaces: `nil`
- structs: never omitted by itself

Use `omitempty` carefully when decoding, as missing keys and null values may both result in zero values.

### Embedded structs

Embedded structs are flattened during marshaling when their fields are exported.

```go
type Metadata struct {
    CreatedAt time.Time `json:"created_at"`
}

type User struct {
    Metadata
    Name string `json:"name"`
}
```

### Unexported fields

Only exported fields (`Capitalized`) are marshaled or unmarshaled by `encoding/json`. Private fields are ignored.

## Marshaling and unmarshaling

### Simple marshal

```go
user := User{Name: "Alice", ID: 1}
bytes, err := json.Marshal(user)
```

### Pretty-print JSON

```go
bytes, err := json.MarshalIndent(user, "", "  ")
```

### Unmarshal into struct

```go
var user User
if err := json.Unmarshal(bytes, &user); err != nil {
    return err
}
```

### Unmarshal into maps and interfaces

Dynamic JSON can be decoded into:

- `map[string]interface{}` for objects
- `[]interface{}` for arrays
- `interface{}` for arbitrary JSON

```go
var raw map[string]interface{}
if err := json.Unmarshal(bytes, &raw); err != nil { }
```

Numbers in `interface{}` decoding become `float64`. If integers matter, decode into typed structs or use `json.Decoder.UseNumber()`.

### `json.Decoder` and `UseNumber`

Use `json.Decoder` for large inputs, streaming arrays, or multiple objects in a stream.

```go
dec := json.NewDecoder(reader)
dec.UseNumber()
var v interface{}
_ = dec.Decode(&v)
```

`UseNumber` preserves numbers as `json.Number` instead of `float64`, allowing integer or decimal parsing.

### Custom storage types

Custom types can implement `json.Marshaler` and `json.Unmarshaler`.

```go
type Date time.Time

func (d Date) MarshalJSON() ([]byte, error) {
    s := fmt.Sprintf("%q", time.Time(d).Format("2006-01-02"))
    return []byte(s), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
    var s string
    if err := json.Unmarshal(data, &s); err != nil {
        return err
    }
    t, err := time.Parse("2006-01-02", s)
    if err != nil {
        return err
    }
    *d = Date(t)
    return nil
}
```

### `json.RawMessage`

`json.RawMessage` holds raw JSON bytes and delays decoding.

```go
type Envelope struct {
    Type string          `json:"type"`
    Data json.RawMessage `json:"data"`
}
```

Then decode `Data` later based on `Type`.

## Encoding/Decoding patterns

### Snake case / Camel case

Map JSON field names to Go style using tags. Use code generation or helper libraries for large DTOs.

### Optional fields and pointers

Use pointers to distinguish missing fields from zero values.

```go
type UpdateUser struct {
    Name *string `json:"name,omitempty"`
}
```

If `name` is absent, the pointer stays `nil`; if present and null, it becomes `nil`; if present and a string, it's non-nil.

### `omitempty` with slices and maps

Empty slices and maps marshal to `null` when nil, or to `[]` / `{}` when non-nil. To force empty arrays, initialize them to `[]T{}`.

### Raw JSON forwarding

Use `json.RawMessage` when proxying or transforming JSON without decoding all fields.

### Streaming arrays and multiple values

Decode JSON arrays incrementally to avoid loading the entire array into memory.

```go
dec := json.NewDecoder(reader)
if _, err := dec.Token(); err != nil { return err } // consume '['
for dec.More() {
    var item Item
    if err := dec.Decode(&item); err != nil { return err }
}
```

### Decoder disallow unknown fields

For strict decoding, use `Decoder.DisallowUnknownFields()`.

```go
dec := json.NewDecoder(reader)
dec.DisallowUnknownFields()
```

This helps catch typos or unexpected payloads.

## Working with different JSON types

### Numbers and `json.Number`

By default, unknown numbers decode to `float64`. Use `json.Number` to preserve formatting and avoid precision issues.

```go
dec.UseNumber()
var x interface{}
_ = dec.Decode(&x)
```

Then parse with `v.(json.Number).Int64()` or `.Float64()`.

### Null handling

`null` decodes to zero values for primitive types, `nil` for pointers, maps, slices, and interfaces.

To distinguish `null` from omitted fields, use pointers or custom unmarshaling.

### Boolean and string conversion

Encoded JSON must match field types. Use `json:"field,string"` to encode booleans or numbers as strings if the API requires it.

### Unmarshal into structs with custom field names

```go
type Event struct {
    EventType string `json:"event_type"`
    Payload   string `json:"payload,omitempty"`
}
```

### Nested structures

Structs can nest arbitrarily deep. The JSON document structure should match the Go types.

```go
type Address struct { Street string `json:"street"` }

type User struct {
    Name    string  `json:"name"`
    Address Address `json:"address"`
}
```

## Custom marshaling and unmarshaling

### `Marshaler` and `Unmarshaler`

Implement these interfaces when the default behavior is not enough.

```go
type Color struct { R, G, B uint8 }

func (c Color) MarshalJSON() ([]byte, error) {
    return json.Marshal(fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B))
}

func (c *Color) UnmarshalJSON(data []byte) error {
    var s string
    if err := json.Unmarshal(data, &s); err != nil { return err }
    // parse hex color
}
```

### Custom unmarshal with flattened structures

For APIs that vary by type, unmarshal into an intermediate raw message and switch on discriminators.

```go
type Message struct {
    Type string          `json:"type"`
    Body json.RawMessage `json:"body"`
}
```

### Avoid recursion in custom methods

When implementing `MarshalJSON` or `UnmarshalJSON`, use type aliases to avoid infinite recursion.

```go
type userAlias User
func (u User) MarshalJSON() ([]byte, error) {
    return json.Marshal(userAlias(u))
}
```

## Error handling and validation

### Decode errors

`json.Unmarshal` and `Decoder.Decode` return syntax and semantic errors. Use `errors.As(err, &json.SyntaxError{})` or `errors.As(err, &json.UnmarshalTypeError{})` to inspect details.

### Validate field values

`encoding/json` only checks structure and types. Validate semantic rules in custom unmarshal methods or after decoding.

```go
if user.Age < 0 { return fmt.Errorf("age must be non-negative") }
```

### Missing vs invalid data

Differentiate between absent keys, null values, and invalid types using pointers, custom types, or intermediate structs.

### Security considerations

- Do not trust unbounded JSON input from clients. Enforce size limits with `io.LimitReader`.
- Use `Decoder.DisallowUnknownFields()` for strict APIs.
- Reject large arrays and deeply nested structures if required.
- Do not use `json.Unmarshal` directly on untrusted input without boundaries.

## Performance and common pitfalls

### Avoid `json.Unmarshal` on huge payloads

For large JSON documents, stream decode with `json.Decoder` instead of loading entire payload into memory.

### `bufio.Reader` with `json.Decoder`

Wrap network or file readers with buffered readers for better performance.

### Reuse buffers and encoders

Create reusable `json.Encoder` objects for repeated writes and use `bytes.Buffer` or `sync.Pool` for temporary buffers.

### Struct field order

`encoding/json` does not preserve field order by default, and the output order of struct fields is the order in the type definition.

### Null vs empty object/array

Be explicit when encoding empty collections. Use `make([]T, 0)` for empty arrays instead of nil when the consumer expects `[]`.

### Floating-point precision

Avoid decoding JSON numbers into `interface{}` if precision matters; use typed fields or `json.Number`.

## Streaming JSON

### Decoder streaming

`json.Decoder` can read multiple values from a single stream.

```go
dec := json.NewDecoder(reader)
for {
    var item Item
    if err := dec.Decode(&item); err == io.EOF { break }
    else if err != nil { return err }
}
```

### Encoder streaming

Use `json.Encoder` to write one object at a time with optional indentation.

```go
enc := json.NewEncoder(writer)
enc.SetIndent("", "  ")
for _, item := range items {
    if err := enc.Encode(item); err != nil { return err }
}
```

### JSON Lines (newline-delimited JSON)

For newline-delimited JSON, use `Decoder` or `json.Encoder.Encode` and read line-by-line.

## Utilities and helpers

### `json.RawMessage`

Delay parsing or preserve raw JSON data.

### `json.Valid`

Quickly verify whether bytes are valid JSON.

### `encoding/json` helper functions

- `json.Marshal`
- `json.MarshalIndent`
- `json.Unmarshal`
- `json.NewDecoder`
- `json.NewEncoder`
- `json.Valid`

### Safe input limits

```go
r := io.LimitReader(reader, maxBytes)
_ = json.NewDecoder(r).Decode(&v)
```

### Empty JSON handling

Use `omitempty` and explicit zero-value initialization to control output. For example, `[]T{}` encodes to `[]`, while `nil` encodes to `null`.

## Practical JSON patterns

### API request and response DTOs

Define request and response structs with JSON tags and validation after decode.

### Patch/unmarshal into existing structures

To update an object partially, decode into an intermediate map or struct with pointer fields.

### Proxying JSON

Forward JSON payloads without decoding by using `json.RawMessage` or streaming copy from request body to response writer.

### Versioned payloads

Use discriminated unions and raw messages to support multiple versions.

## Example workflows

### Decode into typed struct

```go
type CreateUserReq struct {
    Username string `json:"username"`
    Email    string `json:"email"`
    Age      int    `json:"age"`
}

var req CreateUserReq
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    return err
}
```

### Decode into dynamic data

```go
var payload map[string]interface{}
if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
    return err
}
```

### Encode response with `Encoder`

```go
w.Header().Set("Content-Type", "application/json")
enc := json.NewEncoder(w)
enc.SetEscapeHTML(false)
enc.SetIndent("", "  ")
if err := enc.Encode(response); err != nil {
    return err
}
```

### Custom time format

```go
type MyTime time.Time
func (t MyTime) MarshalJSON() ([]byte, error) {
    return json.Marshal(time.Time(t).Format(time.RFC3339))
}
func (t *MyTime) UnmarshalJSON(data []byte) error {
    var s string
    if err := json.Unmarshal(data, &s); err != nil { return err }
    parsed, err := time.Parse(time.RFC3339, s)
    if err != nil { return err }
    *t = MyTime(parsed)
    return nil
}
```

## Best practices

- Prefer typed structs for well-known JSON schemas.
- Use pointers for optional or nullable fields.
- Add `json:"-"` for fields that should not be serialized.
- Use `json.Decoder` for streaming and `Decoder.DisallowUnknownFields()` for strict input validation.
- Avoid `interface{}` when you can model the structure with typed fields.
- Validate decoded values explicitly.
- Use `json.RawMessage` to delay decoding or preserve raw payloads.
- Keep structs small and focused on single responsibilities.
- Do not trust unbounded JSON payloads from external clients.

## References

- `encoding/json` package docs: https://pkg.go.dev/encoding/json
- Go blog posts about JSON encoding and decoding
- Community articles on strict JSON APIs and streaming JSON

## Summary

JSON support in Go is powerful and flexible. Master the `encoding/json` package, struct tags, custom marshalers, streaming decode/encode, and validation patterns. Use typed structs when possible, fall back to raw or dynamic representations for flexible payloads, and always guard against malicious or oversized input.
