# Network Programming in Go

## Introduction

Network programming is the practice of writing programs that communicate over a network, typically using protocols such as TCP, UDP, HTTP, and WebSockets. Go is especially strong in this area because its standard library provides robust networking primitives, and its concurrency model makes it natural to handle many connections efficiently.

This guide covers the fundamentals of networking in Go, including TCP and UDP, sockets, clients and servers, connection handling, and common patterns used in distributed systems.

## Why this topic matters

Network programming matters because modern software is built around communication:

- web applications talk to clients and databases
- microservices exchange requests and events
- real-time systems stream data continuously
- distributed services coordinate over the network

Understanding networking helps you build reliable systems that speak to one another.

## Learning objectives

By the end of this topic, you should be able to:

- understand the basics of networking and network layers
- create TCP and UDP clients and servers in Go
- work with `net` package primitives such as `Listener`, `Dialer`, and `Conn`
- handle multiple connections and concurrency
- reason about packet vs stream protocols
- apply networking concepts to real systems

## Prerequisites

Before learning network programming, make sure you are comfortable with:

- basic Go syntax
- goroutines and channels
- error handling
- basic understanding of IP addresses, ports, and protocols

## Networking basics

At a high level, network communication involves:

- IP addressing
- ports
- transport protocols such as TCP and UDP
- application protocols such as HTTP, gRPC, and WebSockets

### TCP vs UDP

- TCP is connection-oriented, reliable, ordered, and stream-based
- UDP is connectionless, lightweight, and message-based

Go supports both well via the `net` package.

## The `net` package

The standard library's `net` package is the foundation for most Go network programming.

Common types and functions:

- `net.Listen` for listening on a TCP or UDP address
- `net.Dial` for connecting to a remote address
- `net.Conn` for a connection
- `net.Listener` for accepting incoming connections

## TCP server example

```go
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("listen error:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("listening on :9000")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	msg, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("read error:", err)
		return
	}
	fmt.Println("received:", msg)
	conn.Write([]byte("ack\n"))
}
```

## TCP client example

```go
package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("dial error:", err)
		os.Exit(1)
	}
	defer conn.Close()

	conn.Write([]byte("hello\n"))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("read error:", err)
		return
	}
	fmt.Println(string(buf[:n]))
}
```

## UDP server example

```go
package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 9001})
	if err != nil {
		fmt.Println("listen error:", err)
		os.Exit(1)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}
		fmt.Printf("received %q from %v\n", string(buf[:n]), addr)
		conn.WriteToUDP([]byte("ack"), addr)
	}
}
```

## Connection lifecycle

A connection usually goes through these phases:

1. establish connection
2. exchange data
3. close or timeout
4. handle errors and retries

In TCP, the connection is persistent until closed. In UDP, each datagram is independent.

## Protocol design

When designing networked applications, you must decide:

- whether to use TCP or UDP
- whether messages are line-oriented, framed, or length-prefixed
- how to detect the end of a message
- how to handle partial reads and writes

## Framing and message boundaries

TCP is byte-stream-based, not message-based. That means one `Write` may not correspond to one `Read`.

You need framing when messages matter.

Common strategies:

- newline-delimited protocols
- length-prefixed messages
- custom binary framing

## Concurrency with networking

Go's goroutines make it practical to handle many connections concurrently.

```go
for {
	conn, err := listener.Accept()
	if err != nil {
		break
	}
	go handleConn(conn)
}
```

This is one reason Go is popular for network servers.

## Timeouts and deadlines

Network operations can stall. Use deadlines and timeouts to avoid hanging forever.

```go
conn.SetDeadline(time.Now().Add(5 * time.Second))
```

This is essential for reliable services.

## Error handling

Network code must be resilient to:

- connection refused
- timeouts
- dropped packets
- EOF and partial reads
- connection resets

## Common networking patterns

### Client-server

A server listens and accepts connections; clients dial in and send requests.

### Peer-to-peer

Nodes connect directly to one another.

### Pub/sub or messaging

Systems use sockets or message protocols to exchange events.

## Security basics

When building network services, consider:

- TLS
- authentication
- authorization
- input validation
- rate limiting

## Practical exercises

Try these exercises:

1. write a TCP echo server
2. write a UDP echo server
3. handle multiple concurrent client connections
4. add a timeout to a client connection
5. implement a simple line-based protocol

## Recommended learning order

1. understand TCP vs UDP and sockets
2. build basic TCP client and server
3. add concurrency and timeouts
4. learn framing and protocol design
5. move to HTTP, gRPC, or WebSockets

## Related topics

- HTTP servers
- gRPC
- WebSockets
- networking protocols
- concurrency

## Real-world relevance

Network programming is used in:

- web backends
- message brokers
- real-time applications
- distributed systems
- monitoring agents
- game servers

## Summary

Network programming is the foundation of distributed software. Go's standard library and concurrency model make it practical to build performant servers and clients. Understanding TCP, UDP, framing, timeouts, and concurrency is essential for building modern networked systems.

The key ideas to remember are:

- TCP is reliable and stream-based
- UDP is lightweight and message-based
- sockets are the core abstraction
- framing is necessary for message protocols over TCP
- concurrency is essential for serving many clients

Mastering network programming helps you build serious Go services.
