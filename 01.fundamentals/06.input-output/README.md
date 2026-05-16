# Go Input/Output

## Introduction

Input and output (I/O) is how Go programs communicate with users, files, and other systems. Go provides a rich standard library for formatted text I/O, buffered I/O, file access, and stream-oriented operations.

## Why This Topic Matters

I/O is a core part of almost every application. Learning Go’s I/O patterns helps you build command-line tools, services, and data pipelines that read from stdin, write to stdout, interact with files, and handle user input safely and efficiently.

## Learning Objectives

After reading this chapter, you should be able to:

- Use `fmt` for formatted input and output
- Read from and write to files with `os` and `io`
- Use buffered I/O with `bufio`
- Parse input with `bufio.Scanner`
- Handle command-line and environmental I/O
- Understand basic byte and rune handling
- Manage errors and closing resources

## Standard I/O with `fmt`

The `fmt` package is the most common way to print formatted output and read simple input.

### Writing output

```go
import "fmt"

func main() {
    fmt.Println("Hello, Go!")
    fmt.Printf("Number: %d, String: %s\n", 42, "example")
}
```

- `fmt.Println` prints values separated by spaces and adds a newline.
- `fmt.Print` prints values without a trailing newline.
- `fmt.Printf` formats output using verbs like `%d`, `%s`, `%v`, `%f`, `%t`, and `%T`.

### Reading input

#### `fmt.Scan`, `fmt.Scanln`, and `fmt.Sscan`

```go
var name string
var age int
fmt.Print("Enter your name: ")
fmt.Scan(&name)
fmt.Print("Enter your age: ")
fmt.Scan(&age)
fmt.Printf("Name=%s Age=%d\n", name, age)
```

- `fmt.Scan` reads space-separated values from `os.Stdin`.
- `fmt.Scanln` reads until a newline.
- `fmt.Sscan` reads from a string.

## Buffered I/O with `bufio`

For larger or line-oriented input, use `bufio`.

### Buffered reader

```go
import (
    "bufio"
    "fmt"
    "os"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Enter text: ")
    text, err := reader.ReadString('\n')
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Println("You typed:", text)
}
```

- `ReadString('\n')` reads through the newline character.
- `ReadBytes('\n')` returns raw bytes.
- `ReadLine()` returns a line without the delimiter.

### Buffered writer

```go
import (
    "bufio"
    "fmt"
    "os"
)

func main() {
    writer := bufio.NewWriter(os.Stdout)
    fmt.Fprintln(writer, "Hello buffered world")
    writer.Flush()
}
```

Always call `Flush` to ensure buffered data is written.

### Scanner for token-based reading

`bufio.Scanner` is ideal for reading line-by-line or word-by-word input.

```go
scanner := bufio.NewScanner(os.Stdin)
for scanner.Scan() {
    fmt.Println("Line:", scanner.Text())
}
if err := scanner.Err(); err != nil {
    fmt.Println("Scan error:", err)
}
```

Set custom split functions with `scanner.Split(bufio.ScanWords)`, `ScanLines`, or `ScanBytes`.

## File I/O with `os` and `io`

### Opening and creating files

```go
f, err := os.Open("example.txt")
if err != nil {
    log.Fatal(err)
}
defer f.Close()
```

```go
f, err := os.Create("output.txt")
if err != nil {
    log.Fatal(err)
}
defer f.Close()
```

- `os.Open` opens an existing file for reading.
- `os.Create` creates or truncates a file for writing.
- `os.OpenFile` provides flags such as `os.O_APPEND`, `os.O_RDWR`, and `os.O_CREATE`.

### Reading from files

Use `io.ReadAll` for small files or `bufio.Reader` for larger streams.

```go
import (
    "io"
    "os"
)

func main() {
    f, err := os.Open("example.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    data, err := io.ReadAll(f)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(data))
}
```

### Writing to files

```go
f, err := os.Create("output.txt")
if err != nil {
    log.Fatal(err)
}
defer f.Close()

_, err = f.WriteString("Hello file\n")
if err != nil {
    log.Fatal(err)
}
```

You can also use a buffered writer for better performance.

## Working with `io` Interfaces

The `io` package defines core interfaces used throughout Go.

- `io.Reader` reads bytes into a buffer
- `io.Writer` writes bytes from a buffer
- `io.ReadWriter`, `io.Closer`, `io.Seeker`

```go
func copyData(dst io.Writer, src io.Reader) error {
    _, err := io.Copy(dst, src)
    return err
}
```

`io.Copy` is a powerful utility for streaming data between readers and writers.

## Standard Streams

Go exposes standard streams through the `os` package.

- `os.Stdin` for standard input
- `os.Stdout` for standard output
- `os.Stderr` for standard error

Example:

```go
fmt.Fprintln(os.Stderr, "An error occurred")
```

## Command-Line and Environment I/O

Read command-line arguments with `os.Args`.

```go
args := os.Args[1:]
for i, arg := range args {
    fmt.Printf("arg[%d]=%s\n", i, arg)
}
```

Read environment variables with `os.Getenv`.

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}
```

## Error Handling in I/O

I/O operations often return an `error`.
Always check and handle it.

```go
n, err := f.Write([]byte("data"))
if err != nil {
    log.Fatal(err)
}
fmt.Printf("wrote %d bytes\n", n)
```

Common errors include `io.EOF`, permission errors, and file-not-found errors.

## Byte and Rune I/O

Use `[]byte` for raw binary data and `rune` for Unicode code points.

```go
b := []byte("Go")
fmt.Println(b)

r := []rune("Go")
fmt.Println(r)
```

`fmt.Fprintf`, `fmt.Fscan`, and `fmt.Fprintln` work with any `io.Writer` or `io.Reader`.

## Best Practices

- Prefer `fmt` for simple console I/O
- Use `bufio` for buffered reads or writes
- Close files with `defer f.Close()` immediately after opening
- Check errors on every I/O operation
- Use `io.Copy` for streaming from one source to another
- Avoid reading entire large files into memory unless necessary
- Use `os.OpenFile` and file modes when you need append or read/write access

## Summary

This chapter covers Go input/output comprehensively: formatted console I/O, buffered I/O, file access, readers and writers, standard streams, command-line I/O, and best practices. With these patterns, you can handle user interaction and data streams confidently in Go.
