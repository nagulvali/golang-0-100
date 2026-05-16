# File Handling in Go

## Introduction

File I/O is a foundational part of systems programming and backend engineering. Go's standard library provides robust, composable APIs for working with files, directories, streams, and filesystem abstractions (`os`, `io`, `bufio`, `path/filepath`, `io/fs`, `embed`, and more). This guide covers all core concepts: opening/creating files, reading/writing (text and binary), buffering, streaming, file metadata, directories, symlinks, file modes and permissions, atomic writes, locking, working with archives, embedding assets, and best practices for correctness, performance, and security.

## Learning objectives

- Understand `os.File` and basic file operations (`Open`, `Create`, `OpenFile`, `Read`, `Write`, `Seek`, `Close`).
- Use higher-level helpers: `os.ReadFile`, `os.WriteFile`, `io.Copy`, `bufio` tools.
- Work with directories, globbing, walking file trees, and `io/fs` abstractions.
- Handle file metadata (`Stat`, `FileInfo`, modes, permissions) and ownership.
- Implement atomic file writes, safe temp-file patterns, and file syncing.
- Manage concurrency and locking strategies for files.
- Process large files with streaming and avoid common pitfalls (e.g., Scanner limits).
- Use `embed` and `fs.FS` for bundling assets and testing.
- Compress/decompress and archive files (gzip, tar, zip).
- Apply security best practices: path sanitization, least privilege, avoid TOCTOU pitfalls.

## Core APIs

- `os.Open(name)` — open read-only.
- `os.Create(name)` — create/truncate for writing.
- `os.OpenFile(name, flags, perm)` — fine-grained control (flags: `os.O_RDONLY`, `os.O_WRONLY`, `os.O_RDWR`, `os.O_CREATE`, `os.O_TRUNC`, `os.O_APPEND`, `os.O_EXCL`).
- `(*os.File).Read`, `Write`, `ReadAt`, `WriteAt`, `Seek`, `Close`, `Sync`.
- `os.ReadFile`, `os.WriteFile` — convenience for whole-file read/write (since Go 1.16; `ioutil` deprecated).
- `io.Copy(dst, src)` and `io.CopyBuffer` for streaming transfers.
- `bufio.Reader`, `bufio.Writer`, `bufio.Scanner` for buffered text processing.

Example: basic read

```go
f, err := os.Open("data.txt")
if err != nil { return err }
defer f.Close()
data, err := io.ReadAll(f)
```

Example: basic write (atomic safe pattern)

```go
tmp := filepath.Join(filepath.Dir(path), fmt.Sprintf(".%s.tmp", filepath.Base(path)))
if err := os.WriteFile(tmp, data, 0o644); err != nil { return err }
return os.Rename(tmp, path)
```

## Reading patterns

- Small files: `os.ReadFile` (reads whole file into memory).
- Large files / streaming: `os.Open` + `bufio.Reader` + `io.Copy` or incremental `Read` loops.
- Line-oriented text: `bufio.Scanner` (note: default max token 64K; use `Scanner.Buffer` to increase or `bufio.Reader.ReadString('\n')` for arbitrary line length).
- Binary formats: use `io.ReadFull` to read exact bytes into fixed-size buffers.
- Random-access: use `ReadAt`/`WriteAt` with `Seek` and file offsets.

Example: streaming copy

```go
in, _ := os.Open(src)
defer in.Close()
out, _ := os.Create(dst)
defer out.Close()
_, err := io.Copy(out, in)
out.Sync()
```

## Writing patterns

- Small writes: `os.WriteFile`.
- Append: `os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)` then `Write`.
- Buffered writes with `bufio.NewWriter` and `Flush` at the end.
- Atomic replace: write to temp file in same directory and `os.Rename` into place (rename is atomic on most OSes within the same filesystem).

Important: call `File.Sync()` to ensure data is flushed to stable storage when durability matters (e.g., databases). Remember `Sync` on the file only flushes the file's content; to ensure directory entry is stable, `fsync` the parent directory (open directory and call `Sync` on it) on platforms that require it.

## File metadata and modes

- `fi, err := os.Stat(path)` returns `FileInfo` with `fi.Mode()`, `fi.Size()`, `fi.ModTime()`, `fi.IsDir()`.
- Mode bits: use `ModePerm` (0o777) and methods like `Mode().IsRegular()`.
- Permissions: `os.Chmod(path, mode)`, `os.Chown(path, uid, gid)` (requires privileges on many systems).
- Creating files: third argument to `os.OpenFile`/`os.WriteFile` sets permission bits (subject to umask).

Check errors with `os.IsNotExist(err)`, `os.IsPermission(err)`.

## Directories and filesystem traversal

- `os.Mkdir`, `os.MkdirAll`, `os.Remove`, `os.RemoveAll`.
- Walk directories: `filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error { ... })` or `filepath.Walk` (older).
- `os.ReadDir` returns `[]os.DirEntry` — efficient for directory listings.
- `filepath.Glob` and `filepath.Match` for pattern matching.

Security tip: sanitize inputs when joining paths from user input. Use `filepath.Clean` and validate the final path is under an allowed base directory to avoid path traversal (e.g., `..`).

## Filesystems abstraction (`io/fs` and `embed`)

- `io/fs` defines `fs.FS` — a read-only filesystem interface used broadly by the standard library.
- `embed` package (`//go:embed path`) allows bundling files into the binary; gives an `embed.FS` implementing `fs.FS`.
- Use `fs.Sub` to create subtrees and pass `fs.FS` to functions for testability and modularity.

Example embed:

```go
//go:embed templates/*
var templatesFS embed.FS

data, _ := templatesFS.ReadFile("templates/index.html")
```

## Symlinks and special files

- `os.Symlink(oldname, newname)` to create symlink; `os.Readlink` to read it.
- `os.Lstat` to get file info without following symlinks.
- Be cautious when following symlinks in security-sensitive contexts.

## Concurrency and locking

- The `os.File` object may be used concurrently for calls that are safe (concurrent Read is safe), but writes and mixed read/writes typically need synchronization at application level.
- Advisory file locking: platform-specific (no cross-platform standard in stdlib). Use `golang.org/x/sys/unix`'s `Flock` on Unix or third-party packages like `github.com/gofrs/flock` for cross-platform advisory locking.

Example using `github.com/gofrs/flock`:

```go
fl := flock.New("/var/lock/my.lock")
locked, err := fl.TryLock()
defer fl.Unlock()
```

## Atomic writes and crash safety

To avoid partial writes and corruption:

1. Create temp file in the same directory.
2. Write data and `Sync` the file.
3. Close file.
4. `os.Rename(tmp, target)`.
5. Optionally `Sync` the directory (open `.` and `Sync`).

This ensures the target is replaced atomically and avoids partial content.

## Streams, buffering, and performance

- Use `bufio.Reader`/`Writer` for efficiency when dealing with many small reads/writes.
- Use `io.CopyBuffer` with a reusable buffer to reduce allocations during large copies.
- Avoid `ioutil.ReadAll` on untrusted or huge files; stream instead.
- For very large files or special performance needs, consider memory-mapped files (`golang.org/x/exp/mmap`) but weigh portability and complexity.

## Handling text vs binary data

- Text: use `bufio.Scanner`/`bufio.Reader` and `encoding` packages (e.g., `encoding/csv`, `encoding/json`).
- Binary: read fixed-size chunks, use `binary.Read`/`binary.Write` for structured binary data.

CSV example:

```go
f, _ := os.Open("data.csv")
defer f.Close()
r := csv.NewReader(f)
for {
	record, err := r.Read()
	if err == io.EOF { break }
}
```

## Compression and archiving

- `compress/gzip`, `compress/zlib` for streams.
- `archive/tar` and `archive/zip` for packaging files.

Example: read gzip file

```go
f, _ := os.Open("file.gz")
defer f.Close()
gr, _ := gzip.NewReader(f)
defer gr.Close()
io.Copy(dst, gr)
```

Creating a zip archive: use `zip.NewWriter` and create file entries.

## Security and safety

- Validate and sanitize user-supplied paths; avoid accepting paths that allow directory traversal.
- Limit file sizes and enforce quotas when processing uploads.
- Open files with the least privilege required (don't create world-writeable files unless necessary).
- Consider scanning content for dangerous payloads when accepting uploads.
- Avoid TOCTOU race conditions: validate and operate on file descriptors rather than re-checking paths.

## Testing file-related code

- Use `t.TempDir()` in tests to get a temporary directory that is cleaned up automatically.
- Use `io/fs` and `embed` to inject virtual filesystems for unit tests.
- Use small sample files; avoid coupling tests to real filesystems when possible.

## Utilities and helpers

- `filepath.Abs`, `filepath.Base`, `Dir`, `Ext`, `Clean`, `Join` for path manipulation.
- `os.UserHomeDir`, `os.UserConfigDir`, `os.UserCacheDir` for user paths.
- `os.TempDir` for temporary files; prefer `os.CreateTemp`/`os.MkdirTemp` for creating unique temp files/dirs.
- `io.NopCloser` to adapt readers.

## Common gotchas

- `bufio.Scanner` token size limit (increase with `Scanner.Buffer` or use `bufio.Reader`).
- Forgetting `defer f.Close()` leading to descriptor leaks.
- Using `os.ReadFile` on very large files (OOM risk).
- Not calling `Sync` when durability is required.
- Relying on `os.Rename` across filesystems (it fails across different mounts).

## Examples

1. Read file lines safely (handles long lines):

```go
f, _ := os.Open("big.txt")
defer f.Close()
r := bufio.NewReader(f)
for {
	line, err := r.ReadString('\n')
	if err == io.EOF { break }
}
```

2. Append to file with lock (simplified):

```go
f, _ := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
defer f.Close()
f.WriteString("message\n")
f.Sync()
```

3. Extract tar.gz streaming without fully materializing:

```go
gr, _ := gzip.NewReader(in)
tr := tar.NewReader(gr)
for {
	hdr, err := tr.Next()
	if err == io.EOF { break }
	// process hdr.Name and copy file contents from tr to destination
}
```

## References

- `os` package: https://pkg.go.dev/os
- `io`, `bufio`, `io/fs`, `embed` packages in the standard library
- Go blog posts and community articles on file I/O patterns and atomic writes

## Summary

File handling in Go is powerful and composable. Favor streaming for large data, use `defer` for cleanup, apply atomic write patterns for safety, sanitize paths for security, and choose the right level of buffering for performance. Use the `io/fs` and `embed` abstractions to make code testable and modular.
