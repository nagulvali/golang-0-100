# gRPC in Go

## Introduction

gRPC is a high-performance, language-agnostic RPC framework that uses HTTP/2 and Protocol Buffers. It is widely used for service-to-service communication in microservice architectures because it provides strong contracts, efficient serialization, and built-in streaming support.

This guide explains what gRPC is, how it works, how to define services with Protocol Buffers, implement a server and client in Go, and use streaming and interceptors effectively.

## Why this topic matters

gRPC matters because it enables:

- efficient communication between services
- strict API contracts
- binary serialization with low overhead
- bidirectional streaming
- strong typing across languages and platforms

It is a common choice for internal service communication in modern distributed systems.

## Learning objectives

By the end of this topic, you should be able to:

- understand the core concepts behind gRPC
- define `.proto` services and messages
- generate Go code from protobuf definitions
- build a gRPC server and client in Go
- work with unary and streaming RPCs
- use interceptors, deadlines, and error handling

## Prerequisites

Before learning gRPC, make sure you are comfortable with:

- Go basics
- HTTP concepts
- protobuf basics or familiarity with schemas
- basic networking and concurrency

## What is gRPC?

gRPC is a modern RPC framework built on top of HTTP/2. It uses Protocol Buffers for serialization and strongly typed service definitions.

Core ideas:

- services expose methods
- clients call those methods remotely
- messages are encoded efficiently
- communication can be unary or streaming

## Why use gRPC?

Compared with plain JSON REST, gRPC offers:

- better performance and smaller payloads
- strongly typed contracts
- built-in streaming
- first-class support for load balancing and middleware-style interceptors

## Protocol Buffers

Protocol Buffers, or `proto`, define the service contract.

Example:

```proto
syntax = "proto3";

package greet;

option go_package = "./pb";

service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply);
}

message HelloRequest {
  string name = 1;
}

message HelloReply {
  string message = 1;
}
```

## Generating Go code

You typically generate server and client code with `protoc` and the Go plugin.

```bash
protoc --go_out=. --go-grpc_out=. greet.proto
```

This creates Go types and stubs for your service.

## gRPC server example

```go
package main

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	pb "yourmodule/pb"
)

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: fmt.Sprintf("hello %s", req.GetName())}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}

	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	fmt.Println("listening on :50051")
	if err := s.Serve(lis); err != nil {
		panic(err)
	}
}
```

## gRPC client example

```go
package main

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	pb "yourmodule/pb"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)
	resp, err := client.SayHello(context.Background(), &pb.HelloRequest{Name: "Alice"})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.GetMessage())
}
```

## Unary RPCs

Unary RPCs are simple request-response calls.

```go
rpc SayHello (HelloRequest) returns (HelloReply);
```

This is the most common pattern.

## Streaming RPCs

gRPC supports server streaming, client streaming, and bidirectional streaming.

### Server streaming

```proto
rpc ListItems (ListRequest) returns (stream Item);
```

### Client streaming

```proto
rpc UploadItems (stream Item) returns (UploadResponse);
```

### Bidirectional streaming

```proto
rpc Chat (stream ChatMessage) returns (stream ChatMessage);
```

## Interceptors

Interceptors wrap RPC calls and are used for logging, authentication, metrics, and tracing.

```go
func loggingInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInterceptor, handler grpc.UnaryHandler) (any, error) {
	fmt.Println("received call")
	return handler(ctx, req)
}
```

## Deadlines and cancellations

gRPC supports deadlines and cancellation through context.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
```

This is essential for preventing hanging calls.

## Error handling

gRPC uses rich error handling and status codes.

```go
status.Error(codes.InvalidArgument, "name is required")
```

Common status codes include:

- `NotFound`
- `InvalidArgument`
- `PermissionDenied`
- `Unavailable`
- `Internal`

## TLS and transport security

Production gRPC services often use TLS.

```go
grpc.Creds(credentials.NewTLS(config))
```

## gRPC vs REST

| Feature        | REST      | gRPC            |
| -------------- | --------- | --------------- |
| Transport      | HTTP/1.1  | HTTP/2          |
| Payload format | JSON/text | Protobuf/binary |
| Streaming      | limited   | first-class     |
| Strong typing  | weaker    | strong          |
| Performance    | good      | excellent       |

## Common mistakes

### 1. Ignoring deadlines

Long-running calls can hang without cancellation.

### 2. Using `WithInsecure` in production

Use TLS in real environments.

### 3. Forgetting to handle streaming lifecycle

Streams must be closed and monitored carefully.

### 4. Making services too chatty

gRPC is efficient, but poor API design can still create performance issues.

## Best practices

- define clear protobuf schemas
- use context for deadlines and cancellation
- keep services focused and cohesive
- use interceptors for cross-cutting concerns
- version your APIs carefully
- test both server and client behavior

## Practical exercises

Try these exercises:

1. create a unary gRPC service and client
2. add a server-streaming RPC
3. add a deadline to a client call
4. implement a simple interceptor
5. compare a gRPC call with a REST call for the same data

## Recommended learning order

1. understand gRPC and protobuf basics
2. define a simple service definition
3. generate Go stubs
4. implement server and client
5. add streaming, deadlines, and interceptors

## Related topics

- HTTP servers
- Protocol Buffers
- networking
- microservices
- streaming systems

## Real-world relevance

gRPC is used in:

- microservices
- internal platform services
- real-time systems
- APIs requiring high performance
- polyglot service communication

## Summary

gRPC is a powerful RPC framework for building efficient and strongly typed service-to-service communication. With Protocol Buffers and HTTP/2, it provides excellent performance and support for streaming. Mastering gRPC is essential for modern backend and distributed systems development.

The key ideas to remember are:

- gRPC uses HTTP/2 and Protocol Buffers
- services are defined with `.proto` files
- unary and streaming RPCs are supported
- context is fundamental for deadlines and cancellation
- interceptors and status codes help structure production services

Mastering gRPC makes you much more effective in microservice and high-performance backend development.
