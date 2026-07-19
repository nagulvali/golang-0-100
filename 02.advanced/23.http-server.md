# HTTP Servers in Go

## Introduction

HTTP is the most common application protocol on the web. In Go, the standard library provides everything you need to build fast, idiomatic HTTP servers and clients. Understanding how Go's HTTP stack works enables you to create APIs, web services, middleware, and full web applications.

This guide covers the fundamentals of HTTP servers in Go, including handlers, routers, requests, responses, middleware, routing, status codes, and best practices.

## Why this topic matters

HTTP servers matter because they power:

- REST APIs
- web applications
- microservices
- internal tools
- public-facing services

Virtually every modern backend service communicates over HTTP at some level.

## Learning objectives

By the end of this topic, you should be able to:

- understand the HTTP request/response cycle
- create a basic HTTP server in Go
- define handlers and routes
- work with query parameters, path variables, and request bodies
- use middleware and custom handlers
- build and structure production-quality HTTP services

## Prerequisites

Before learning HTTP servers, make sure you are comfortable with:

- basic Go syntax
- functions and structs
- interfaces
- basic networking concepts
- basic JSON handling

## HTTP basics

HTTP is a request-response protocol. A client sends a request to a server, and the server returns a response.

Common methods:

- `GET`
- `POST`
- `PUT`
- `PATCH`
- `DELETE`

Common status codes:

- `200 OK`
- `201 Created`
- `400 Bad Request`
- `404 Not Found`
- `500 Internal Server Error`

## The `net/http` package

Go's standard library provides the `net/http` package for building HTTP servers and clients.

Core types:

- `http.Handler`
- `http.ResponseWriter`
- `*http.Request`
- `http.Server`

## A minimal HTTP server

```go
package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world")
}

func main() {
	http.HandleFunc("/", hello)
	http.ListenAndServe(":8080", nil)
}
```

## Handlers and `ServeHTTP`

A handler is any type that implements the `http.Handler` interface:

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}
```

Example:

```go
type helloHandler struct{}

func (h helloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello")
}

func main() {
	http.Handle("/", helloHandler{})
	http.ListenAndServe(":8080", nil)
}
```

## Request handling

The `*http.Request` object gives access to:

- method: `r.Method`
- URL: `r.URL`
- headers: `r.Header`
- body: `r.Body`
- query params: `r.URL.Query()`

Example:

```go
func greet(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "method=%s path=%s\n", r.Method, r.URL.Path)
}
```

## Query parameters

```go
func search(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fmt.Fprintf(w, "name=%s\n", name)
}
```

## Path parameters

Go's standard library does not include built-in path parameter parsing. Many developers use a router library such as `gorilla/mux` or `chi`.

Example with `chi`:

```go
r := chi.NewRouter()
r.Get("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	fmt.Fprintln(w, id)
})
```

## Request body

```go
func createUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "received %s\n", string(body))
}
```

## Response writing

You can write text, JSON, or binary data to the response.

```go
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
```

## HTTP methods and routing

A typical route handler uses the request method to decide behavior.

```go
func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		fmt.Fprintln(w, "get user")
	case http.MethodPost:
		fmt.Fprintln(w, "create user")
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
```

## Middleware

Middleware wraps a handler and can perform actions before or after it runs.

```go
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("request received")
		next.ServeHTTP(w, r)
	})
}
```

Use it for:

- logging
- authentication
- tracing
- rate limiting
- recovery

## Custom `ResponseWriter`

Sometimes you need to wrap the standard response writer to log or transform the response.

```go
type loggingResponseWriter struct {
	http.ResponseWriter
}
```

## Error handling

Handlers should return informative status codes.

```go
if err != nil {
	http.Error(w, "internal server error", http.StatusInternalServerError)
	return
}
```

## JSON APIs

Go is very common for JSON APIs. Use `encoding/json`.

```go
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	user := User{ID: 1, Name: "Alice"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
```

## HTTP client

The `net/http` package also provides a client.

```go
resp, err := http.Get("https://example.com")
if err != nil {
	panic(err)
}
defer resp.Body.Close()
```

## Connection handling and timeouts

A well-built server should set timeouts for:

- read timeouts
- write timeouts
- idle connections
- keep-alive

```go
srv := &http.Server{
	Addr:              ":8080",
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      10 * time.Second,
	IdleTimeout:       30 * time.Second,
}
```

## Graceful shutdown

A production server should shut down gracefully.

```go
ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

defer cancel()

srv := &http.Server{Addr: ":8080"}

go func() {
	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}()

_ = srv.ListenAndServe()
```

## Best practices

- use `http.Server` for full control
- return appropriate status codes
- close request bodies
- avoid blocking handlers
- use middleware for cross-cutting concerns
- use context for cancellation and deadlines
- structure your handlers and services cleanly

## Practical exercises

Try these exercises:

1. build a basic hello server
2. implement a JSON API for users
3. add middleware for logging
4. add path parameters and query handling
5. implement graceful shutdown

## Recommended learning order

1. understand HTTP basics and handlers
2. build simple endpoints
3. add routing and JSON responses
4. use middleware and context
5. add production features like shutdown and timeouts

## Related topics

- network programming
- middleware
- JSON
- context
- REST APIs
- authentication

## Real-world relevance

HTTP servers are used in:

- REST APIs
- web applications
- internal dashboards
- microservices
- cloud APIs
- platform services

## Summary

Go's HTTP server support makes it easy to build fast and idiomatic web services. Once you understand handlers, routing, request/response lifecycle, middleware, and server configuration, you can build robust backends for modern applications.

The key ideas to remember are:

- HTTP is request/response based
- handlers process requests and write responses
- middleware composes behavior around handlers
- context and timeouts are essential in production
- a good server design separates transport concerns from business logic

Mastering HTTP servers is essential for becoming a strong Go backend developer.
