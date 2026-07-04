# Design Patterns in Go

## Introduction

Design patterns are reusable solutions to common software design problems. They are not rigid rules or frameworks; rather, they are shared patterns of thinking that help developers structure code for clarity, flexibility, and maintainability. In Go, design patterns should be applied idiomatically, often using interfaces, composition, and simple abstractions rather than heavy inheritance or class-based design.

This guide introduces the most important design patterns in Go, emphasizing patterns that fit the language's strengths: composition, interfaces, small concrete types, and explicit dependency flow.

## Why this topic matters

Design patterns matter because they help you:

- structure code in a maintainable way
- reduce duplication
- make systems easier to evolve
- communicate architectural intent clearly
- avoid over-engineering by choosing the right abstraction

Good design patterns make code easier to read and extend, especially as systems grow.

## Learning objectives

By the end of this topic, you should be able to:

- understand what design patterns are and when to use them
- recognize common creational, structural, and behavioral patterns
- apply idiomatic Go patterns such as options, functional options, and dependency injection
- choose between composition and abstraction
- avoid anti-patterns and over-engineering

## Prerequisites

Before learning design patterns, make sure you are comfortable with:

- Go structs and interfaces
- functions and methods
- packages and modules
- basic concurrency concepts
- basic error handling

## What are design patterns?

A design pattern is a general approach to solving a recurring problem. Patterns are not copied blindly. Instead, they provide a vocabulary for discussing solutions and a starting point for implementation.

In Go, many patterns are simpler than in object-oriented languages because Go favors:

- composition over inheritance
- interfaces over concrete inheritance hierarchies
- small, focused types
- explicit dependency injection

## The Go mindset

In Go, the best design often comes from:

- keeping types small and focused
- using interfaces where behavior matters
- preferring composition over embedding many responsibilities
- avoiding unnecessary abstractions

## Creational patterns

These patterns help create objects in a controlled way.

### Factory pattern

The factory pattern centralizes object creation.

```go
type Service interface {
	Do() string
}

type UserService struct{}

func (u *UserService) Do() string { return "user" }

type AdminService struct{}

func (a *AdminService) Do() string { return "admin" }

func NewService(kind string) Service {
	switch kind {
	case "admin":
		return &AdminService{}
	default:
		return &UserService{}
	}
}
```

### Builder pattern

The builder pattern is useful for constructing complex objects with many optional parameters.

```go
type Config struct {
	Host string
	Port int
}

type ConfigBuilder struct {
	config Config
}

func NewConfigBuilder() *ConfigBuilder { return &ConfigBuilder{} }

func (b *ConfigBuilder) WithHost(host string) *ConfigBuilder {
	b.config.Host = host
	return b
}

func (b *ConfigBuilder) WithPort(port int) *ConfigBuilder {
	b.config.Port = port
	return b
}

func (b *ConfigBuilder) Build() Config { return b.config }
```

### Functional options pattern

This is one of the most idiomatic Go patterns.

```go
type Server struct {
	host string
	port int
}

type Option func(*Server)

func WithHost(h string) Option {
	return func(s *Server) { s.host = h }
}

func WithPort(p int) Option {
	return func(s *Server) { s.port = p }
}

func NewServer(opts ...Option) *Server {
	s := &Server{host: "localhost", port: 8080}
	for _, opt := range opts {
		opt(s)
	}
	return s
}
```

This pattern avoids constructor overloads and makes configuration explicit.

## Structural patterns

These patterns help compose types and relationships.

### Adapter pattern

The adapter pattern allows incompatible interfaces to work together.

```go
type Target interface {
	Request() string
}

type Adaptee struct{}

func (a *Adaptee) SpecificRequest() string { return "adapted" }

type Adapter struct {
	*Adaptee
}

func (a *Adapter) Request() string { return a.SpecificRequest() }
```

### Decorator pattern

The decorator pattern adds behavior around an existing type.

```go
type Logger interface {
	Log(string)
}

type ConsoleLogger struct{}

func (c *ConsoleLogger) Log(msg string) { fmt.Println(msg) }

type LoggedLogger struct {
	Logger
}

func (l *LoggedLogger) Log(msg string) {
	fmt.Println("log:", msg)
	l.Logger.Log(msg)
}
```

### Composite pattern

The composite pattern treats individual items and groups uniformly.

```go
type Component interface {
	Render() string
}

type Leaf struct{ Name string }

func (l Leaf) Render() string { return l.Name }

type Group struct{ Children []Component }

func (g Group) Render() string {
	var out string
	for _, child := range g.Children {
		out += child.Render() + "\n"
	}
	return out
}
```

## Behavioral patterns

These patterns deal with communication between objects and responsibilities.

### Strategy pattern

The strategy pattern allows switching algorithms at runtime.

```go
type Strategy interface {
	Do(int) int
}

type AddStrategy struct{}

func (AddStrategy) Do(v int) int { return v + 1 }

type MulStrategy struct{}

func (MulStrategy) Do(v int) int { return v * 2 }

type Context struct{ strategy Strategy }

func (c *Context) SetStrategy(s Strategy) { c.strategy = s }

func (c *Context) Execute(v int) int { return c.strategy.Do(v) }
```

### Observer pattern

The observer pattern notifies interested parties of changes.

```go
type Observer interface {
	Update(string)
}

type Subject struct{ observers []Observer }

func (s *Subject) Register(o Observer) { s.observers = append(s.observers, o) }

func (s *Subject) Notify(msg string) {
	for _, o := range s.observers {
		o.Update(msg)
	}
}
```

### Command pattern

The command pattern encapsulates actions as objects.

```go
type Command interface { Execute() }

type PrintCommand struct{ Message string }

func (c PrintCommand) Execute() { fmt.Println(c.Message) }
```

## Concurrency-oriented patterns

Go also has patterns that are especially important because of its concurrency model.

### Worker pool

Used to limit the number of concurrent workers processing tasks.

### Pipeline

Used to process data in stages.

### Fan-out/fan-in

Used to distribute work and collect results.

These patterns are covered in the concurrency section and are highly relevant in real systems.

## Dependency injection

Dependency injection is one of the most common and practical design techniques in Go.

```go
type Logger interface{ Print(string) }

type Service struct{ logger Logger }

func NewService(logger Logger) *Service { return &Service{logger: logger} }
```

This makes code easier to test and decouple from concrete implementations.

## Interface-based design

In Go, interfaces are often the right abstraction boundary. Prefer small interfaces and concrete types that implement them naturally.

```go
type Reader interface { Read([]byte) (int, error) }
```

This enables flexibility without over-designing.

## Composition over inheritance

Go does not have classical inheritance. The idiomatic alternative is embedding and composition.

```go
type Employee struct { Name string }

type Manager struct { Employee }
```

This allows behavior reuse without building rigid inheritance hierarchies.

## Anti-patterns to avoid

- overusing interfaces where a concrete type is enough
- creating deep inheritance-like hierarchies
- hiding dependencies behind unnecessary abstraction
- copying patterns blindly without understanding the problem
- over-engineering for hypothetical future needs

## Best practices

- prefer simple solutions first
- use interfaces to model behavior, not implementation detail
- favor composition and small types
- keep dependencies explicit
- make your code easy to test and change

## Practical exercises

Try these exercises:

1. implement a functional options-based HTTP server config
2. refactor a module to use dependency injection
3. apply the strategy pattern to a payment processor
4. build a simple worker pool for image processing
5. rewrite a tightly coupled design using interfaces and composition

## Recommended learning order

1. understand the role of patterns in software design
2. learn creational patterns
3. study structural patterns
4. learn behavioral patterns
5. apply patterns idiomatically in Go-based systems

## Related topics

- interfaces
- dependency injection
- concurrency
- clean architecture
- testing

## Real-world relevance

Design patterns are used in:

- service layers and repositories
- configuration and server setup
- middleware pipelines
- asynchronous workers
- library and framework design

## Summary

Design patterns help you solve recurring problems with established, understandable structure. In Go, the best approach is not to force classic object-oriented patterns, but to use idiomatic constructs such as interfaces, composition, and explicit dependency flow. Mastering patterns makes you more effective at designing systems that are flexible and maintainable.

The key ideas to remember are:

- patterns are tools, not laws
- Go favors composition and interfaces over heavy inheritance
- options, dependency injection, and composition are especially idiomatic
- good design improves readability and evolution

Mastering design patterns makes you a stronger architect and engineer.
