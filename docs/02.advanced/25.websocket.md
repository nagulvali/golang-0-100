# WebSockets in Go

## Introduction

WebSockets provide a full-duplex communication channel over a single TCP connection. Unlike traditional HTTP requests, WebSockets allow both client and server to send data continuously after the initial handshake. They are widely used for chat apps, live dashboards, collaborative tools, gaming, and real-time streaming.

This guide covers the fundamentals of WebSockets in Go, including the handshake, client/server implementation, messaging patterns, connection lifecycle, and real-world considerations.

## Why this topic matters

WebSockets matter because they enable:

- real-time communication
- low-latency message exchange
- live updates and notifications
- bidirectional communication without repeatedly opening new HTTP requests

They are a core technology for interactive and real-time applications.

## Learning objectives

By the end of this topic, you should be able to:

- understand what WebSockets are and how they differ from HTTP
- establish a WebSocket connection in Go
- build simple WebSocket servers and clients
- handle messages, disconnects, and concurrency
- use WebSockets in practical real-time systems

## Prerequisites

Before learning WebSockets, make sure you are comfortable with:

- basic HTTP concepts
- Go networking basics
- goroutines and channels
- basic JSON handling

## What is a WebSocket?

A WebSocket connection starts as an HTTP handshake and then upgrades to a persistent, full-duplex connection. Once established, either side can send messages independently.

This is different from normal HTTP, where the client initiates each request and the server responds.

## WebSocket handshake

The handshake begins with an HTTP request that includes upgrade headers. If the server accepts the upgrade, the connection becomes a WebSocket.

Typical headers include:

- `Upgrade: websocket`
- `Connection: Upgrade`
- `Sec-WebSocket-Key`
- `Sec-WebSocket-Version`

## Why WebSockets are useful

WebSockets are ideal for:

- chat applications
- live feeds
- collaborative editing
- real-time dashboards
- multiplayer systems

## WebSocket server example

```go
package main

import (
	"fmt"
	"net/http"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

func handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	for {
		mt, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		fmt.Printf("received: %s\n", msg)
		if err := conn.WriteMessage(mt, msg); err != nil {
			break
		}
	}
}

func main() {
	http.HandleFunc("/ws", handler)
	http.ListenAndServe(":8080", nil)
}
```

## WebSocket client example

```go
package main

import (
	"fmt"
	"net/url"
	"github.com/gorilla/websocket"
)

func main() {
	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	if err := conn.WriteMessage(websocket.TextMessage, []byte("hello")); err != nil {
		panic(err)
	}

	_, msg, err := conn.ReadMessage()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(msg))
}
```

## Message types

WebSocket messages can be:

- text messages
- binary messages
- close frames
- ping/pong frames

In Go, the Gorilla WebSocket package commonly uses message types such as `TextMessage` and `BinaryMessage`.

## Broadcast patterns

A common real-time server pattern is to broadcast messages to many clients.

```go
type Hub struct {
	clients map[*websocket.Conn]bool
	broadcast chan []byte
}
```

The hub manages connected clients and forwards messages to them.

## Connection lifecycle

A WebSocket connection typically goes through:

1. client connects
2. server upgrades connection
3. messages are sent and received
4. client or server closes the connection

The server needs to handle disconnects gracefully.

## Heartbeats and ping/pong

To detect dead connections, servers often send ping/pong frames or periodic health checks.

```go
conn.SetPingHandler(func(appData string) error {
	return conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(time.Second))
})
```

## Concurrency and WebSockets

WebSockets often involve many goroutines because each connection may have its own reader loop. The server must coordinate message handling and avoid races.

Common patterns:

- one goroutine per connection
- broadcast channel shared across the hub
- mutex-protected client registry

## Authentication and authorization

Real-time services often require authentication before establishing a connection.

Typical approaches:

- token-based authentication in the handshake request
- authentication inside the first message after connect
- secure TLS usage in production

## Error handling

WebSocket code must handle:

- network disconnects
- invalid frames
- protocol mismatches
- writes to closed connections
- abrupt client closure

## Best practices

- use a hub or connection manager for many clients
- close connections cleanly
- handle read/write errors carefully
- use timeouts and ping/pong for liveness
- keep message formats explicit and versioned
- use TLS in production

## Practical exercises

Try these exercises:

1. build a simple echo WebSocket server
2. create a broadcast hub that forwards messages to all clients
3. implement a ping/pong heartbeat
4. add authentication to the handshake
5. connect a browser-based client to a Go server

## Recommended learning order

1. understand HTTP upgrade and the WebSocket handshake
2. build a simple echo server and client
3. learn message types and connection lifecycle
4. add broadcasts, heartbeats, and shutdown handling
5. deploy a production-ready real-time service

## Related topics

- network programming
- HTTP servers
- goroutines
- channels
- real-time systems

## Real-world relevance

WebSockets are used in:

- chat systems
- collaborative editing tools
- live dashboards
- multiplayer games
- streaming data applications
- trading and notification systems

## Summary

WebSockets provide a persistent, bidirectional channel for real-time communication. In Go, they pair well with goroutines and channels to build scalable live systems. Understanding the handshake, message model, lifecycle, and connection management is essential for building effective real-time services.

The key ideas to remember are:

- WebSockets upgrade an HTTP connection to a full-duplex channel
- messages can flow in both directions after the handshake
- a hub or connection manager is often needed for many clients
- heartbeats and disconnect handling are important for reliability
- TLS and authentication matter in production

Mastering WebSockets makes you much more capable in real-time backend development.
