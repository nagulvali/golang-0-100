# Projects

> **Level:** Advanced · **Lessons:** 3 · Part of [03.pro](../README.md)
>
> Every line of code on this page was built, vetted and tested with **Go 1.27.5**, including the race detector (`go test -race`) and short fuzzing runs. Sample runs and profiles are real output from a 4-core Linux machine; your timings will differ. The minimum Go version of each project is given in its spec; features that need a newer Go are marked.

## Goal

Projects that need runtime knowledge and performance work.

The projects in [02.advanced › 10.projects](../../02.advanced/10.projects/README.md) practised concurrency, generics and the standard library. These three go further: you will make data **survive crashes** (durability, fsync, checksums, atomic renames), **implement a language** (lexing, parsing, evaluation, closures, resource limits), and **measure before you optimise** (benchmarks, pprof, allocation analysis, lock contention, PGO). Each one uses what you learned in this part: memory and escape analysis, the garbage collector, the scheduler, performance, idiomatic design and security.

## Contents

- [How to work through a project](#how-to-work-through-a-project)
- [Project 1: Key-value store with a WAL](#project-1-key-value-store-with-a-wal)
  - [Spec](#spec)
  - [Design](#design)
  - [What you will practise](#what-you-will-practise)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module)
  - [Milestone 2: the write-ahead log](#milestone-2-the-write-ahead-log)
  - [Milestone 3: test the log like a crash would](#milestone-3-test-the-log-like-a-crash-would)
  - [Milestone 4: the store](#milestone-4-the-store)
  - [Milestone 5: test the store's crash behaviour](#milestone-5-test-the-stores-crash-behaviour)
  - [Milestone 6: the TCP server](#milestone-6-the-tcp-server)
  - [Milestone 7: test the server over real TCP](#milestone-7-test-the-server-over-real-tcp)
  - [Milestone 8: the command](#milestone-8-the-command)
  - [Milestone 9: try it, and crash it](#milestone-9-try-it-and-crash-it)
  - [Edge cases handled](#edge-cases-handled)
  - [Stretch goals](#stretch-goals)
- [Project 2: Interpreter for a tiny language](#project-2-interpreter-for-a-tiny-language)
  - [Spec](#spec-1)
  - [Design](#design-1)
  - [What you will practise](#what-you-will-practise-1)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module-1)
  - [Milestone 2: the lexer](#milestone-2-the-lexer)
  - [Milestone 3: the syntax tree](#milestone-3-the-syntax-tree)
  - [Milestone 4: the parser](#milestone-4-the-parser)
  - [Milestone 5: values and scopes](#milestone-5-values-and-scopes)
  - [Milestone 6: the evaluator](#milestone-6-the-evaluator)
  - [Milestone 7: test the language](#milestone-7-test-the-language)
  - [Milestone 8: the command and the REPL](#milestone-8-the-command-and-the-repl)
  - [Milestone 9: try it](#milestone-9-try-it)
  - [Milestone 10: measure it](#milestone-10-measure-it)
  - [Edge cases handled](#edge-cases-handled-1)
  - [Stretch goals](#stretch-goals-1)
- [Project 3: Profile and optimise a slow service](#project-3-profile-and-optimise-a-slow-service)
  - [Spec](#spec-2)
  - [Design](#design-2)
  - [What you will practise](#what-you-will-practise-2)
  - [Milestone 1: module and the shared types](#milestone-1-module-and-the-shared-types)
  - [Milestone 2: the naive service, and tests that pin its behaviour](#milestone-2-the-naive-service-and-tests-that-pin-its-behaviour)
  - [Milestone 3: a benchmark that represents real work](#milestone-3-a-benchmark-that-represents-real-work)
  - [Milestone 4: CPU profile, step 1: compile the regular expressions once](#milestone-4-cpu-profile-step-1-compile-the-regular-expressions-once)
  - [Milestone 5: memory profile, step 2: stop allocating per line](#milestone-5-memory-profile-step-2-stop-allocating-per-line)
  - [Milestone 6: step 3: stream the input](#milestone-6-step-3-stream-the-input)
  - [Milestone 7: parallel benchmark and the mutex profile, step 4: remove the global lock](#milestone-7-parallel-benchmark-and-the-mutex-profile-step-4-remove-the-global-lock)
  - [Milestone 8: allocations per line, step 5: map keys from bytes](#milestone-8-allocations-per-line-step-5-map-keys-from-bytes)
  - [Milestone 9: the service, live profiling and a load test](#milestone-9-the-service-live-profiling-and-a-load-test)
  - [Milestone 10: profile-guided optimisation (PGO), measured honestly](#milestone-10-profile-guided-optimisation-pgo-measured-honestly)
  - [Edge cases handled](#edge-cases-handled-2)
  - [Stretch goals](#stretch-goals-2)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## How to work through a project

1. **Read the spec and the design first.** Close the page and sketch the packages, types, files on disk and goroutines yourself. Then compare.
2. **Follow the milestones in order.** Each ends with tests you can run.
3. **Type the code** rather than pasting it. When a line surprises you, find the topic it comes from in the "What you will practise" table.
4. **Run the checks after every milestone:**

   ```bash
   gofmt -l . && go vet ./... && go test -race ./...
   ```

5. **Break it on purpose.** Remove an `fsync`, a checksum, a lock, a depth limit or a pre-allocation, and see which test, fuzz run or benchmark notices.
6. **Do the stretch goals.** They are where you stop following and start designing.

All three projects use the same shape as before: logic in packages with no flags or printing, a thin `cmd/` that wires things up, and a `run(ctx, args, stdout, stderr) int` function that tests can call.

---

## Project 1: Key-value store with a WAL

### Spec

Build `kvd`, a TCP key-value server whose data **survives crashes**: a `kill -9`, a panic, or a power cut must never lose a write that the server acknowledged with `OK` (in the default durability mode) and must never leave the store unreadable.

| Requirement | Detail |
| --- | --- |
| Operations | `SET key value`, `GET key`, `DEL key`, `KEYS [prefix]`, `LEN`, `SNAPSHOT`, `PING`, `QUIT` over a line-based text protocol |
| Durability | every change is appended to a **write-ahead log** (WAL) before it is applied; with `-sync always`, it is `fsync`ed before the client gets `OK` |
| Crash recovery | on start-up, load the last **snapshot**, replay the WAL, and cut off a **torn** (half-written) record at the end |
| Corruption detection | every log record and the snapshot carry a **CRC-32C** checksum |
| Compaction | a snapshot writes the whole data set atomically (temp file + fsync + rename + directory fsync) and empties the WAL; it runs on request and automatically when the WAL grows past a limit |
| Concurrency | many clients at once; the store is safe for concurrent use (`-race` clean) |
| Limits | keys 1-256 printable ASCII bytes; request lines ≤ 64 KiB; idle connections closed after 5 minutes |
| Shutdown | Ctrl+C or SIGTERM stops accepting, closes connections, flushes the log |
| Minimum Go | **1.25** (`sync.WaitGroup.Go`); the benchmark uses `b.Loop` (1.24) and the `slog.DiscardHandler` (1.24) |

Out of scope (see stretch goals): replication, TTLs, binary protocol, transactions.

### Design

```text
kv/
├── go.mod                 module example.com/kv
├── wal/                   append-only log: framing, checksums, torn-tail recovery
│   ├── wal.go
│   └── wal_test.go        includes "cut the file at every byte" and a fuzz test
├── store/                 map + RWMutex + WAL + snapshots
│   ├── store.go
│   └── store_test.go      crash scenarios, concurrency, benchmark, fuzz
├── server/                TCP server and the text protocol
│   ├── server.go
│   └── server_test.go     real TCP connections on 127.0.0.1:0
└── cmd/kvd/
    ├── main.go            flags, signals, run()
    └── main_test.go
```

The data flow of a write, and what a crash at each step means:

```text
client: SET a 1
   │
   ▼
server.exec ──► store.Set ──► lock ──► wal.Append(record) ──► fsync ──► map[a]=1 ──► unlock ──► "OK"
                                         │                      │
                   crash here: record torn,                     crash here: record complete in the log,
                   cut off on restart;                          replayed on restart;
                   client never got OK → no loss                client may not have got OK, but the write
                                                                is durable (clients must treat a lost reply
                                                                as "unknown", and retry idempotently)
```

Files in the data directory:

| File | Contents |
| --- | --- |
| `wal` | records appended since the last snapshot |
| `snapshot` | the complete data set at the last snapshot |
| `snapshot.tmp` | a snapshot being written; if present at start-up, it is from a crash and is deleted |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| `fsync`, durability vs speed, the OS page cache | `wal.Append`, `SyncPolicy` | [07.performance](../07.performance/README.md) |
| Binary encoding: fixed-size big-endian headers, uvarints | `wal`, `store.encode` | [02.advanced › 09.standard-library](../../02.advanced/09.standard-library/README.md) |
| Checksums (`hash/crc32`, Castagnoli) | `wal`, snapshots | |
| Atomic file replacement: temp + fsync + rename + dir fsync | `store.snapshotLocked` | |
| `sync.RWMutex`, keeping two structures (log and map) in step | `store.write` | [02.memory](../02.memory/README.md) (memory model) |
| Network servers: accept loop, per-connection goroutines, deadlines, graceful shutdown with `context.AfterFunc` | `server.Serve` | [02.advanced › 06.concurrency-patterns](../../02.advanced/06.concurrency-patterns/README.md) |
| Resource limits against abuse | `bufio.Scanner.Buffer`, key checks, idle timeout | [10.security](../10.security/README.md) |
| Testing crashes deterministically | `TestTornTailAtEveryOffset`, `TestCrashBeforeLogReset` | [02.advanced › 07.advanced-testing](../../02.advanced/07.advanced-testing/README.md) |
| Fuzzing a decoder | `FuzzReplay`, `FuzzDecode` | |

### Milestone 1: set up the module

```bash
mkdir kv && cd kv
go mod init example.com/kv
mkdir -p wal store server cmd/kvd
```

Edit `go.mod` so it says `go 1.27` (or at least `go 1.25`):

`go.mod`:

```text
module example.com/kv

go 1.27
```

### Milestone 2: the write-ahead log

The WAL is the heart of durability. Three decisions shape it:

1. **Framing**: each record is `length | checksum | payload`. The length lets us find the next record; the checksum tells us whether the bytes are the ones we wrote.
2. **Recovery rule**: scan from the start; the **first** record that is incomplete or fails its checksum is where the valid log ends. Everything from there on is cut off. This is exactly what a crash during a write produces: a complete prefix followed by a partial record.
3. **When to fsync**: `Write` only copies bytes into the operating system's page cache. If the **process** crashes, the OS still writes them to disk. If the **machine** loses power, they are gone unless `fsync` (`f.Sync()` in Go) finished first. `SyncAlways` pays one disk flush per write for "no acknowledged write is ever lost"; `SyncNever` is about 100 times faster and can lose the last moments of writes on power loss.

Why CRC-32**C** (Castagnoli)? It detects the error patterns of storage and networks better than the older IEEE polynomial, and modern CPUs compute it with a single instruction (`crc32.MakeTable(crc32.Castagnoli)` uses it automatically).

Why `MaxRecordSize`? If a length field is corrupt (say `0xFFFFFFFF`), replay must not try to allocate 4 GiB. Any length over the maximum is treated as corruption. Here is the package:

`wal/wal.go`:

```go
// Package wal implements a write-ahead log: an append-only file of records
// that survives crashes.
//
// Each record is framed as
//
//	+----------------+----------------+-----------------+
//	| length uint32  | crc32c uint32  | payload (length)|
//	+----------------+----------------+-----------------+
//
// (both integers big-endian). The checksum covers the payload. On open, the
// log is scanned from the start; the first record that is incomplete or
// fails its checksum marks the end of the valid log, and everything from
// there on is cut off. This handles the common crash case: a record that was
// only partly written when the machine lost power.
//
// A Log is safe for concurrent use.
package wal

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

// MaxRecordSize is the largest payload Append accepts. It also protects
// replay from allocating huge buffers when a length field is corrupt.
const MaxRecordSize = 16 << 20 // 16 MiB

const headerSize = 8

var crcTable = crc32.MakeTable(crc32.Castagnoli)

// ErrClosed is returned by methods called after Close.
var ErrClosed = errors.New("wal: closed")

// ErrTooLarge is returned by Append for payloads over MaxRecordSize.
var ErrTooLarge = errors.New("wal: record too large")

// SyncPolicy says when appended records are flushed to stable storage.
type SyncPolicy int

const (
	// SyncAlways calls fsync after every Append: no acknowledged write is
	// ever lost, at the cost of one disk flush per write.
	SyncAlways SyncPolicy = iota
	// SyncNever leaves flushing to the operating system: much faster, but
	// a power failure can lose the last few seconds of writes. A crash of
	// the process alone loses nothing, because the data is in the OS cache.
	SyncNever
)

// Log is an open write-ahead log file.
type Log struct {
	mu     sync.Mutex
	f      *os.File
	policy SyncPolicy
	size   int64
	closed bool
}

// ReplayStats describes what Open found in an existing log.
type ReplayStats struct {
	Records   int   // valid records replayed
	Truncated int64 // bytes cut off after the last valid record
}

// Open opens (or creates) the log at path, calls apply for every valid
// record in order, cuts off any invalid tail, and returns the log ready for
// appending. If apply returns an error, Open stops and returns it.
//
// The payload passed to apply is only valid during the call.
func Open(path string, policy SyncPolicy, apply func(payload []byte) error) (*Log, ReplayStats, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, ReplayStats{}, err
	}
	stats, valid, err := replay(f, apply)
	if err != nil {
		f.Close()
		return nil, stats, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, stats, err
	}
	if info.Size() > valid {
		stats.Truncated = info.Size() - valid
		if err := f.Truncate(valid); err != nil {
			f.Close()
			return nil, stats, fmt.Errorf("wal: truncate torn tail: %w", err)
		}
		if err := f.Sync(); err != nil {
			f.Close()
			return nil, stats, err
		}
	}
	if _, err := f.Seek(valid, io.SeekStart); err != nil {
		f.Close()
		return nil, stats, err
	}
	return &Log{f: f, policy: policy, size: valid}, stats, nil
}

// replay reads records from the start of f. It returns the offset just
// after the last valid record.
func replay(f *os.File, apply func([]byte) error) (ReplayStats, int64, error) {
	var stats ReplayStats
	r := bufio.NewReader(f)
	var offset int64
	var hdr [headerSize]byte
	var buf []byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			return stats, offset, nil // clean EOF or torn header: end of log
		}
		n := binary.BigEndian.Uint32(hdr[0:4])
		sum := binary.BigEndian.Uint32(hdr[4:8])
		if n > MaxRecordSize {
			return stats, offset, nil // corrupt length
		}
		if cap(buf) < int(n) {
			buf = make([]byte, n)
		}
		buf = buf[:n]
		if _, err := io.ReadFull(r, buf); err != nil {
			return stats, offset, nil // torn payload
		}
		if crc32.Checksum(buf, crcTable) != sum {
			return stats, offset, nil // corrupt payload
		}
		if err := apply(buf); err != nil {
			return stats, offset, fmt.Errorf("wal: apply record %d: %w", stats.Records, err)
		}
		stats.Records++
		offset += headerSize + int64(n)
	}
}

// Append writes one record. When it returns nil, the record is in the log
// (and, with SyncAlways, on stable storage).
func (l *Log) Append(payload []byte) error {
	if len(payload) > MaxRecordSize {
		return ErrTooLarge
	}
	rec := make([]byte, headerSize+len(payload))
	binary.BigEndian.PutUint32(rec[0:4], uint32(len(payload)))
	binary.BigEndian.PutUint32(rec[4:8], crc32.Checksum(payload, crcTable))
	copy(rec[headerSize:], payload)

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	if _, err := l.f.Write(rec); err != nil {
		// A partial write leaves a torn record; the next Open cuts it off.
		return fmt.Errorf("wal: append: %w", err)
	}
	l.size += int64(len(rec))
	if l.policy == SyncAlways {
		if err := l.f.Sync(); err != nil {
			return fmt.Errorf("wal: sync: %w", err)
		}
	}
	return nil
}

// Size reports the current size of the log in bytes.
func (l *Log) Size() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.size
}

// Reset empties the log. Call it only after everything in the log has been
// saved somewhere else (a snapshot).
func (l *Log) Reset() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	if err := l.f.Truncate(0); err != nil {
		return err
	}
	if _, err := l.f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	l.size = 0
	return l.f.Sync()
}

// Sync flushes the log to stable storage.
func (l *Log) Sync() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	return l.f.Sync()
}

// Close syncs and closes the log. Calling Close twice returns ErrClosed.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	l.closed = true
	return errors.Join(l.f.Sync(), l.f.Close())
}
```

Notes:

- `Append` builds the whole record in one buffer and writes it with **one** `Write` call, so a crash can tear at most the last record.
- The payload passed to `apply` during replay is a reused buffer ("only valid during the call"), which avoids one allocation per record. Callers that keep it must copy it (the test uses `bytes.Clone`).
- After cutting off a torn tail, `Open` calls `f.Sync()` so the truncation itself is durable before new records are appended after it.
- `Close` returns both the sync and the close errors with `errors.Join`.

### Milestone 3: test the log like a crash would

The most valuable test here simulates **every possible crash point**: write three records, then for each byte offset from 0 to the file size, cut the file there, reopen it, and check that exactly the complete records come back and that new appends land after them. It is cheap (a few hundred tiny files) and catches off-by-one errors that random tests miss.

`wal/wal_test.go`:

```go
package wal

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func openCollect(t *testing.T, path string) (*Log, [][]byte, ReplayStats) {
	t.Helper()
	var got [][]byte
	l, stats, err := Open(path, SyncAlways, func(p []byte) error {
		got = append(got, bytes.Clone(p)) // p is only valid during the call
		return nil
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return l, got, stats
}

func TestAppendAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal")
	l, got, _ := openCollect(t, path)
	if len(got) != 0 {
		t.Fatalf("new log replayed %d records", len(got))
	}
	want := [][]byte{[]byte("one"), {}, []byte("three"), bytes.Repeat([]byte{0xff}, 10000)}
	for _, p := range want {
		if err := l.Append(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	l, got, stats := openCollect(t, path)
	defer l.Close()
	if stats.Records != len(want) || stats.Truncated != 0 {
		t.Fatalf("stats = %+v", stats)
	}
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("record %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// Every possible crash point: cut the file at each byte offset and check
// that replay returns exactly the complete records before the cut.
func TestTornTailAtEveryOffset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal")
	l, _, _ := openCollect(t, path)
	recs := []string{"alpha", "beta", "gamma"}
	var ends []int64 // file size after each record
	for _, r := range recs {
		if err := l.Append([]byte(r)); err != nil {
			t.Fatal(err)
		}
		ends = append(ends, l.Size())
	}
	l.Close()
	full, _ := os.ReadFile(path)

	for cut := 0; cut <= len(full); cut++ {
		p := filepath.Join(dir, fmt.Sprintf("cut-%d", cut))
		os.WriteFile(p, full[:cut], 0o600)
		l, got, stats := openCollect(t, p)

		wantN := 0
		for _, e := range ends {
			if int64(cut) >= e {
				wantN++
			}
		}
		if len(got) != wantN {
			t.Fatalf("cut at %d: replayed %d records, want %d", cut, len(got), wantN)
		}
		// The torn tail must be gone, so new appends follow valid data.
		if err := l.Append([]byte("after")); err != nil {
			t.Fatal(err)
		}
		l.Close()
		_, got, stats = openCollect(t, p)
		if len(got) != wantN+1 || string(got[wantN]) != "after" || stats.Truncated != 0 {
			t.Fatalf("cut at %d: after append got %d records, stats %+v", cut, len(got), stats)
		}
	}
}

func TestCorruptRecordStopsReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal")
	l, _, _ := openCollect(t, path)
	l.Append([]byte("good"))
	l.Append([]byte("flipped"))
	l.Append([]byte("lost"))
	l.Close()

	data, _ := os.ReadFile(path)
	data[headerSize+4+headerSize] ^= 0x01 // flip a bit in the 2nd payload
	os.WriteFile(path, data, 0o600)

	l, got, stats := openCollect(t, path)
	defer l.Close()
	if len(got) != 1 || string(got[0]) != "good" {
		t.Fatalf("got %q", got)
	}
	if stats.Truncated != int64(2*headerSize+len("flipped")+len("lost")) {
		t.Fatalf("truncated %d bytes", stats.Truncated)
	}
}

func TestApplyErrorStopsOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal")
	l, _, _ := openCollect(t, path)
	l.Append([]byte("x"))
	l.Close()
	boom := errors.New("boom")
	_, _, err := Open(path, SyncAlways, func([]byte) error { return boom })
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal")
	l, _, _ := openCollect(t, path)
	l.Append([]byte("old"))
	if err := l.Reset(); err != nil {
		t.Fatal(err)
	}
	l.Append([]byte("new"))
	l.Close()
	_, got, _ := openCollect(t, path)
	if len(got) != 1 || string(got[0]) != "new" {
		t.Fatalf("got %q", got)
	}
}

func TestLimitsAndClose(t *testing.T) {
	l, _, _ := openCollect(t, filepath.Join(t.TempDir(), "wal"))
	if err := l.Append(make([]byte, MaxRecordSize+1)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("big append: %v", err)
	}
	l.Close()
	if err := l.Append([]byte("x")); !errors.Is(err, ErrClosed) {
		t.Errorf("append after close: %v", err)
	}
	if err := l.Close(); !errors.Is(err, ErrClosed) {
		t.Errorf("second close: %v", err)
	}
}

// FuzzReplay: whatever bytes are in the file, Open must not panic, and
// must leave a log that accepts appends.
func FuzzReplay(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 1, 0, 0, 0, 0, 'x'})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4})
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(t.TempDir(), "wal")
		os.WriteFile(path, data, 0o600)
		l, _, err := Open(path, SyncNever, func([]byte) error { return nil })
		if err != nil {
			t.Fatal(err)
		}
		if err := l.Append([]byte("ok")); err != nil {
			t.Fatal(err)
		}
		l.Close()
	})
}
```

Run the tests and a short fuzz session:

```bash
go test -race ./wal/
go test -run XXX -fuzz FuzzReplay -fuzztime 10s ./wal/
```

```text
$ go test -race ./wal/
ok  	example.com/kv/wal	1.035s
```

A fuzz run explores thousands of corrupted files per second; any input that makes `Open` panic or fail is saved under `wal/testdata/fuzz/FuzzReplay/` and becomes a permanent regression test.

### Milestone 4: the store

The store keeps the data in a `map[string]string` guarded by a `sync.RWMutex`, and writes every change to the WAL **before** changing the map, while holding the write lock. Holding the lock across the append keeps the log order identical to the order of changes in memory, which is what makes replay correct.

Log record format: one byte for the operation (`S` set, `D` delete), the key length as a uvarint, the key, and the value (everything that is left). Uvarints use one byte for lengths below 128, so small keys cost little.

**Snapshots** bound the log. The order of steps is what makes them crash-safe; read the comment on `snapshotLocked` and convince yourself of each crash point. The subtle one: if the process dies after the new snapshot is renamed into place but **before** the log is emptied, the next start loads the new snapshot and then replays log records that are **already in it**. That is harmless, because replaying the same sets and deletes in the same order on top of their own result gives the same result (the operations are idempotent as a sequence).

The snapshot file has its own checksum. Unlike a torn log tail, a bad snapshot is **never** the result of a crash (it is only renamed into place when complete), so it means real corruption; `Open` refuses to start with `ErrCorruptSnapshot` instead of silently losing data. An operator can then restore from a backup.

`store/store.go`:

```go
// Package store is a persistent, in-memory key-value store.
//
// Every change is first appended to a write-ahead log (package wal) and only
// then applied to the in-memory map, so an acknowledged write survives a
// crash. A snapshot writes the whole map to a file and empties the log, so
// the log does not grow forever and recovery stays fast.
//
// Files in the data directory:
//
//	snapshot      the last complete snapshot (may be missing)
//	snapshot.tmp  a snapshot being written; ignored and removed on open
//	wal           changes made after the snapshot
//
// A Store is safe for concurrent use by multiple goroutines.
package store

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"example.com/kv/wal"
)

const (
	opSet byte = 'S'
	opDel byte = 'D'

	snapshotMagic = "KVSNAP1\n"
)

// ErrCorruptSnapshot is returned by Open when the snapshot file fails its
// checksum. Unlike a torn log tail, this is never expected after a crash
// (snapshots are renamed into place only when complete), so Open refuses to
// start instead of silently losing data.
var ErrCorruptSnapshot = errors.New("store: corrupt snapshot")

// ErrClosed is returned by methods called after Close.
var ErrClosed = errors.New("store: closed")

// Options configure a Store. The zero value is valid: fsync on every write,
// automatic snapshots when the log reaches 64 MiB.
type Options struct {
	// Sync is the log's sync policy. Default: wal.SyncAlways.
	Sync wal.SyncPolicy
	// SnapshotAfter triggers a snapshot when the log grows beyond this many
	// bytes. 0 means 64 MiB; a negative value disables automatic snapshots.
	SnapshotAfter int64
}

// Store is an open key-value store.
type Store struct {
	dir  string
	opts Options

	mu     sync.RWMutex
	data   map[string]string
	log    *wal.Log
	closed bool

	// Recovered describes what Open found on disk.
	Recovered Recovery
}

// Recovery reports what Open loaded.
type Recovery struct {
	SnapshotKeys   int   // keys loaded from the snapshot
	LogRecords     int   // log records replayed on top of it
	TruncatedBytes int64 // torn or corrupt bytes cut off the log's tail
}

// Open opens the store in dir, creating the directory if needed, and
// recovers its state from the snapshot and the log.
func Open(dir string, opts Options) (*Store, error) {
	if opts.SnapshotAfter == 0 {
		opts.SnapshotAfter = 64 << 20
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, opts: opts, data: make(map[string]string)}

	// A leftover temporary snapshot is an unfinished one: discard it.
	if err := os.Remove(s.path("snapshot.tmp")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	n, err := loadSnapshot(s.path("snapshot"), s.data)
	if err != nil {
		return nil, err
	}
	s.Recovered.SnapshotKeys = n

	l, stats, err := wal.Open(s.path("wal"), opts.Sync, s.applyRecord)
	if err != nil {
		return nil, err
	}
	s.log = l
	s.Recovered.LogRecords = stats.Records
	s.Recovered.TruncatedBytes = stats.Truncated
	return s, nil
}

func (s *Store) path(name string) string { return filepath.Join(s.dir, name) }

// Get returns the value stored under key.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

// Len reports the number of keys.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// Keys returns the keys that start with prefix, sorted.
func (s *Store) Keys(prefix string) []string {
	s.mu.RLock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	s.mu.RUnlock()
	slices.Sort(keys)
	return keys
}

// Set stores value under key. When Set returns nil, the change is in the log.
func (s *Store) Set(key, value string) error {
	return s.write(encode(opSet, key, value), func() { s.data[key] = value })
}

// Delete removes key. It reports whether the key existed. Deleting a
// missing key writes nothing.
func (s *Store) Delete(key string) (bool, error) {
	s.mu.RLock()
	_, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return false, nil
	}
	existed := false
	err := s.write(encode(opDel, key, ""), func() {
		_, existed = s.data[key] // re-check under the write lock
		delete(s.data, key)
	})
	return existed, err
}

// write appends rec to the log, then applies the change, under the write
// lock, so the log order is exactly the order of changes in memory.
func (s *Store) write(rec []byte, apply func()) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if err := s.log.Append(rec); err != nil {
		return err // not applied: memory and log stay in step
	}
	apply()
	if s.opts.SnapshotAfter > 0 && s.log.Size() >= s.opts.SnapshotAfter {
		return s.snapshotLocked()
	}
	return nil
}

// Snapshot writes the whole store to the snapshot file and empties the log.
func (s *Store) Snapshot() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	return s.snapshotLocked()
}

// snapshotLocked must be called with s.mu held for writing.
//
// Crash safety, step by step:
//  1. write snapshot.tmp and fsync it   (crash: tmp is ignored on open)
//  2. rename it over snapshot           (atomic on POSIX file systems)
//  3. fsync the directory               (makes the rename durable)
//  4. empty the log                     (crash before this: the log's records
//     are replayed on top of a snapshot that already contains them, which
//     gives the same result because replaying sets and deletes in order is
//     idempotent)
func (s *Store) snapshotLocked() error {
	tmp := s.path("snapshot.tmp")
	if err := writeSnapshot(tmp, s.data); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("store: write snapshot: %w", err)
	}
	if err := os.Rename(tmp, s.path("snapshot")); err != nil {
		return fmt.Errorf("store: install snapshot: %w", err)
	}
	if err := syncDir(s.dir); err != nil {
		return fmt.Errorf("store: sync dir: %w", err)
	}
	return s.log.Reset()
}

// Close flushes and closes the store.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	s.closed = true
	return s.log.Close()
}

// --- log records -----------------------------------------------------------

// encode builds a log record: op, uvarint len(key), key, value.
func encode(op byte, key, value string) []byte {
	b := make([]byte, 0, 1+binary.MaxVarintLen64+len(key)+len(value))
	b = append(b, op)
	b = binary.AppendUvarint(b, uint64(len(key)))
	b = append(b, key...)
	return append(b, value...)
}

func decode(rec []byte) (op byte, key, value string, err error) {
	if len(rec) < 2 {
		return 0, "", "", errors.New("record too short")
	}
	op = rec[0]
	n, size := binary.Uvarint(rec[1:])
	if size <= 0 || n > uint64(len(rec)-1-size) {
		return 0, "", "", errors.New("bad key length")
	}
	rest := rec[1+size:]
	return op, string(rest[:n]), string(rest[n:]), nil
}

// applyRecord replays one log record into s.data (used only by Open).
func (s *Store) applyRecord(rec []byte) error {
	op, key, value, err := decode(rec)
	if err != nil {
		return err
	}
	switch op {
	case opSet:
		s.data[key] = value
	case opDel:
		delete(s.data, key)
	default:
		return fmt.Errorf("unknown op %q", op)
	}
	return nil
}

// --- snapshots -------------------------------------------------------------

// Snapshot format: magic, uvarint count, then count times
// (uvarint len(key), key, uvarint len(value), value), then the CRC-32C of
// everything before it, big-endian.

func writeSnapshot(path string, data map[string]string) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	crc := crc32.New(crc32.MakeTable(crc32.Castagnoli))
	w := bufio.NewWriter(io.MultiWriter(f, crc))
	var tmp []byte
	put := func(s string) {
		tmp = binary.AppendUvarint(tmp[:0], uint64(len(s)))
		w.Write(tmp)
		w.WriteString(s)
	}
	w.WriteString(snapshotMagic)
	tmp = binary.AppendUvarint(tmp[:0], uint64(len(data)))
	w.Write(tmp)
	for k, v := range data {
		put(k)
		put(v)
	}
	if err := w.Flush(); err != nil { // bufio.Writer keeps the first error
		return err
	}
	if err := binary.Write(f, binary.BigEndian, crc.Sum32()); err != nil {
		return err
	}
	return f.Sync()
}

// loadSnapshot fills data from path and returns the number of keys. A
// missing file is an empty snapshot.
func loadSnapshot(path string, data map[string]string) (int, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if len(b) < len(snapshotMagic)+4 || string(b[:len(snapshotMagic)]) != snapshotMagic {
		return 0, ErrCorruptSnapshot
	}
	body, sum := b[:len(b)-4], binary.BigEndian.Uint32(b[len(b)-4:])
	if crc32.Checksum(body, crc32.MakeTable(crc32.Castagnoli)) != sum {
		return 0, ErrCorruptSnapshot
	}
	p := body[len(snapshotMagic):]
	next := func() (string, bool) {
		n, size := binary.Uvarint(p)
		if size <= 0 || n > uint64(len(p)-size) {
			return "", false
		}
		s := string(p[size : size+int(n)])
		p = p[size+int(n):]
		return s, true
	}
	count, size := binary.Uvarint(p)
	if size <= 0 {
		return 0, ErrCorruptSnapshot
	}
	p = p[size:]
	for range count {
		k, ok1 := next()
		v, ok2 := next()
		if !ok1 || !ok2 {
			return 0, ErrCorruptSnapshot
		}
		data[k] = v
	}
	if len(p) != 0 {
		return 0, ErrCorruptSnapshot
	}
	return int(count), nil
}

// syncDir fsyncs a directory so that a rename inside it is durable.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
```

Things to notice:

- `Delete` first checks with a **read** lock, so deleting a missing key costs no log write and no write lock. It then re-checks under the write lock, because another goroutine may have deleted the key in between.
- `writeSnapshot` writes through a `bufio.Writer` into an `io.MultiWriter` that feeds both the file and the CRC, so the checksum is computed while writing, without a second pass. `bufio.Writer` remembers the first write error, so one check at `Flush` is enough ("errors are values").
- `syncDir` fsyncs the **directory**: on Linux, a rename is durable only after the directory itself is synced.

### Milestone 5: test the store's crash behaviour

`store/store_test.go`:

```go
package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"example.com/kv/wal"
)

func mustOpen(t *testing.T, dir string, opts Options) *Store {
	t.Helper()
	s, err := Open(dir, opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s
}

func TestSetGetDelete(t *testing.T) {
	s := mustOpen(t, t.TempDir(), Options{})
	defer s.Close()

	if _, ok := s.Get("a"); ok {
		t.Fatal("empty store has a")
	}
	s.Set("a", "1")
	s.Set("b", "")         // empty values are allowed
	s.Set("a", "2")        // overwrite
	s.Set("", "empty key") // so are empty keys, at this level
	if v, _ := s.Get("a"); v != "2" {
		t.Errorf("a = %q", v)
	}
	if v, ok := s.Get("b"); !ok || v != "" {
		t.Errorf("b = %q, %v", v, ok)
	}
	if ok, err := s.Delete("a"); !ok || err != nil {
		t.Errorf("Delete(a) = %v, %v", ok, err)
	}
	if ok, err := s.Delete("a"); ok || err != nil {
		t.Errorf("second Delete(a) = %v, %v", ok, err)
	}
	if got := s.Keys(""); !slices.Equal(got, []string{"", "b"}) {
		t.Errorf("Keys = %q", got)
	}
}

func TestReopenReplaysLog(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{SnapshotAfter: -1})
	s.Set("x", "1")
	s.Set("y", "2")
	s.Delete("x")
	s.Set("z", "héllo\nwörld\x00") // any bytes
	s.Close()

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if s.Recovered.LogRecords != 4 || s.Recovered.SnapshotKeys != 0 {
		t.Errorf("Recovered = %+v", s.Recovered)
	}
	if _, ok := s.Get("x"); ok {
		t.Error("deleted key x came back")
	}
	if v, _ := s.Get("z"); v != "héllo\nwörld\x00" {
		t.Errorf("z = %q", v)
	}
}

func TestSnapshotThenLog(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{SnapshotAfter: -1})
	for i := range 100 {
		s.Set(fmt.Sprint("k", i), fmt.Sprint(i))
	}
	if err := s.Snapshot(); err != nil {
		t.Fatal(err)
	}
	s.Set("after", "snap")
	s.Delete("k0")
	s.Close()

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	want := Recovery{SnapshotKeys: 100, LogRecords: 2}
	if s.Recovered != want {
		t.Errorf("Recovered = %+v, want %+v", s.Recovered, want)
	}
	if s.Len() != 100 { // 100 - k0 + after
		t.Errorf("Len = %d", s.Len())
	}
}

func TestAutomaticSnapshot(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{SnapshotAfter: 1024})
	for i := range 200 {
		s.Set(fmt.Sprint("key", i), "some value")
	}
	s.Close()
	info, err := os.Stat(filepath.Join(dir, "wal"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() >= 1024 {
		t.Errorf("wal is %d bytes; automatic snapshot did not run", info.Size())
	}
	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if s.Len() != 200 || s.Recovered.SnapshotKeys == 0 {
		t.Errorf("Len = %d, Recovered = %+v", s.Len(), s.Recovered)
	}
}

// A crash between "rename snapshot" and "reset log" leaves a log whose
// records are already in the snapshot. Replaying them must be harmless.
func TestCrashBeforeLogReset(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{SnapshotAfter: -1})
	s.Set("a", "1")
	s.Set("b", "2")
	s.Delete("a")
	s.Set("a", "3")
	// Simulate: snapshot written and renamed, but the log not reset.
	if err := writeSnapshot(filepath.Join(dir, "snapshot"), s.data); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if v, _ := s.Get("a"); v != "3" || s.Len() != 2 {
		t.Errorf("a = %q, Len = %d", v, s.Len())
	}
}

func TestTornLogTailIsDropped(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{SnapshotAfter: -1})
	s.Set("kept", "yes")
	s.Close()
	f, _ := os.OpenFile(filepath.Join(dir, "wal"), os.O_APPEND|os.O_WRONLY, 0)
	f.Write([]byte{0, 0, 0, 50, 1, 2}) // half a record: the crash case
	f.Close()

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if v, _ := s.Get("kept"); v != "yes" || s.Recovered.TruncatedBytes != 6 {
		t.Errorf("kept = %q, Recovered = %+v", v, s.Recovered)
	}
}

func TestLeftoverTmpSnapshotIgnored(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{})
	s.Set("a", "1")
	s.Close()
	os.WriteFile(filepath.Join(dir, "snapshot.tmp"), []byte("half-written garbage"), 0o600)

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if v, _ := s.Get("a"); v != "1" {
		t.Errorf("a = %q", v)
	}
	if _, err := os.Stat(filepath.Join(dir, "snapshot.tmp")); !errors.Is(err, os.ErrNotExist) {
		t.Error("snapshot.tmp not removed")
	}
}

func TestCorruptSnapshotRefusesToOpen(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{})
	s.Set("a", "1")
	s.Snapshot()
	s.Close()
	p := filepath.Join(dir, "snapshot")
	b, _ := os.ReadFile(p)
	b[len(snapshotMagic)+2] ^= 0xff
	os.WriteFile(p, b, 0o600)

	if _, err := Open(dir, Options{}); !errors.Is(err, ErrCorruptSnapshot) {
		t.Fatalf("Open = %v, want ErrCorruptSnapshot", err)
	}
}

func TestClosed(t *testing.T) {
	s := mustOpen(t, t.TempDir(), Options{})
	s.Close()
	if err := s.Set("a", "b"); !errors.Is(err, ErrClosed) {
		t.Errorf("Set after Close = %v", err)
	}
	if err := s.Close(); !errors.Is(err, ErrClosed) {
		t.Errorf("second Close = %v", err)
	}
}

func TestConcurrentUse(t *testing.T) {
	dir := t.TempDir()
	s := mustOpen(t, dir, Options{Sync: wal.SyncNever, SnapshotAfter: 4096})
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Go(func() {
			for i := range 200 {
				key := fmt.Sprintf("w%d-%d", w, i)
				if err := s.Set(key, "v"); err != nil {
					t.Error(err)
					return
				}
				s.Get(key)
				if i%3 == 0 {
					s.Delete(key)
				}
			}
		})
	}
	wg.Go(func() {
		for range 20 {
			s.Keys("w1-")
			s.Snapshot()
		}
	})
	wg.Wait()
	want := s.Len()
	s.Close()

	s = mustOpen(t, dir, Options{})
	defer s.Close()
	if s.Len() != want || want != 8*(200-67) {
		t.Errorf("after reopen Len = %d, before = %d", s.Len(), want)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add(encode(opSet, "key", "value"))
	f.Add([]byte{'S', 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01})
	f.Fuzz(func(t *testing.T, rec []byte) {
		op, k, v, err := decode(rec)
		if err != nil {
			return
		}
		if got := encode(op, k, v); string(got) != string(rec) && len(rec) > 0 {
			// Non-minimal varints decode but re-encode differently; only check
			// that decoding the re-encoded record gives the same values.
			op2, k2, v2, err := decode(got)
			if err != nil || op2 != op || k2 != k || v2 != v {
				t.Fatalf("round trip: %q -> (%q,%q,%q) -> %q", rec, op, k, v, got)
			}
		}
	})
}

func BenchmarkSet(b *testing.B) {
	for _, bc := range []struct {
		name string
		sync wal.SyncPolicy
	}{{"always", wal.SyncAlways}, {"never", wal.SyncNever}} {
		b.Run("sync="+bc.name, func(b *testing.B) {
			s, err := Open(b.TempDir(), Options{Sync: bc.sync, SnapshotAfter: -1})
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			i := 0
			for b.Loop() { // Go 1.24+
				s.Set(fmt.Sprint("key", i%1000), "value")
				i++
			}
		})
	}
}
```

`TestCrashBeforeLogReset` and `TestLeftoverTmpSnapshotIgnored` reproduce the crash points of a snapshot by creating the files a crash would leave behind. `TestConcurrentUse` runs eight writers plus a goroutine taking snapshots, under the race detector, and then checks that a reopen gives the same data.

```text
$ go test -race ./store/
ok  	example.com/kv/store	1.094s
```

The benchmark shows the price of durability:

```text
$ go test -run XXX -bench . -benchtime 2000x ./store/
BenchmarkSet/sync=always-4         	    2000	     95064 ns/op
BenchmarkSet/sync=never-4          	    2000	       740.3 ns/op
```

About **95 µs** per write with an fsync (this machine's disk) versus **0.7 µs** without: two orders of magnitude. On a laptop SSD you may see 0.5 to 5 ms per fsync; on a cloud disk, more. This is why databases batch fsyncs (see the group-commit stretch goal).

### Milestone 6: the TCP server

The server reads one line per request with a `bufio.Scanner` whose buffer is capped at 64 KiB (a client cannot make it allocate more), sets a read deadline before each line (idle clients are dropped), and answers each line with one line.

Shutdown uses `context.AfterFunc` (Go 1.21+): when the context is cancelled, the listener is closed, which makes `Accept` return an error and ends the loop. The server then closes every tracked connection, which unblocks their `Scan` calls, and waits for all connection goroutines with a `WaitGroup`. No goroutine outlives `Serve`.

Every connection goroutine recovers panics: a bug triggered by one client must not take down the server for everyone (goroutines you start are **not** protected by anything else).

`server/server.go`:

```go
// Package server serves a store.Store over TCP with a simple text protocol.
//
// Each request is one line; each response is one line:
//
//	PING                 -> PONG
//	SET <key> <value>    -> OK              (value = rest of the line, may contain spaces)
//	GET <key>            -> VALUE <value>   or NOT_FOUND
//	DEL <key>            -> DELETED         or NOT_FOUND
//	KEYS [prefix]        -> KEYS <n> k1 k2 ...
//	LEN                  -> LEN <n>
//	SNAPSHOT             -> OK
//	QUIT                 -> BYE (and the connection closes)
//	anything else        -> ERR <message>
//
// Keys are 1 to 256 bytes of printable ASCII without spaces. Lines are at
// most MaxLineBytes long. Commands are case-insensitive.
package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"example.com/kv/store"
)

// MaxLineBytes limits a request line, and so the size of a value.
const MaxLineBytes = 64 << 10

const maxKeyBytes = 256

// Server serves one store. Create it with New and run it with Serve.
type Server struct {
	store       *store.Store
	log         *slog.Logger
	idleTimeout time.Duration

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	wg    sync.WaitGroup
}

// New returns a server for s. Connections that send nothing for
// idleTimeout are closed (0 means 5 minutes).
func New(s *store.Store, logger *slog.Logger, idleTimeout time.Duration) *Server {
	if idleTimeout == 0 {
		idleTimeout = 5 * time.Minute
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Server{store: s, log: logger, idleTimeout: idleTimeout, conns: make(map[net.Conn]struct{})}
}

// Serve accepts connections on ln until ctx is cancelled. It then closes the
// listener and all connections, waits for their goroutines to finish, and
// returns nil. Any other accept error is returned.
func (srv *Server) Serve(ctx context.Context, ln net.Listener) error {
	stop := context.AfterFunc(ctx, func() { ln.Close() })
	defer stop()

	var err error
	for {
		conn, aerr := ln.Accept()
		if aerr != nil {
			if ctx.Err() == nil {
				err = aerr
			}
			break
		}
		srv.track(conn, true)
		srv.wg.Go(func() {
			defer srv.track(conn, false)
			srv.handle(conn)
		})
	}

	srv.mu.Lock()
	for c := range srv.conns {
		c.Close() // unblocks their reads
	}
	srv.mu.Unlock()
	srv.wg.Wait()
	return err
}

func (srv *Server) track(c net.Conn, add bool) {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if add {
		srv.conns[c] = struct{}{}
	} else {
		delete(srv.conns, c)
		c.Close()
	}
}

func (srv *Server) handle(conn net.Conn) {
	defer func() { // a bug in one connection must not kill the server
		if r := recover(); r != nil {
			srv.log.Error("panic in connection", "remote", conn.RemoteAddr(), "panic", r)
		}
	}()
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 4096), MaxLineBytes)
	w := bufio.NewWriter(conn)
	for {
		conn.SetReadDeadline(time.Now().Add(srv.idleTimeout))
		if !sc.Scan() {
			if err := sc.Err(); errors.Is(err, bufio.ErrTooLong) {
				fmt.Fprintf(w, "ERR line longer than %d bytes\n", MaxLineBytes)
				w.Flush()
			}
			return // EOF, timeout, closed, or too long
		}
		reply, quit := srv.exec(sc.Text())
		w.WriteString(reply)
		w.WriteByte('\n')
		if err := w.Flush(); err != nil || quit {
			return
		}
	}
}

// exec runs one command line and returns the reply line.
func (srv *Server) exec(line string) (reply string, quit bool) {
	line = strings.TrimRight(line, "\r") // accept CRLF from telnet-like clients
	cmd, rest, _ := strings.Cut(line, " ")
	switch strings.ToUpper(cmd) {
	case "PING":
		return "PONG", false
	case "SET":
		key, value, ok := strings.Cut(rest, " ")
		if !ok {
			return "ERR usage: SET <key> <value>", false
		}
		if err := checkKey(key); err != nil {
			return "ERR " + err.Error(), false
		}
		if err := srv.store.Set(key, value); err != nil {
			srv.log.Error("set", "key", key, "err", err)
			return "ERR internal error", false
		}
		return "OK", false
	case "GET":
		if err := checkKey(rest); err != nil {
			return "ERR " + err.Error(), false
		}
		if v, ok := srv.store.Get(rest); ok {
			return "VALUE " + v, false
		}
		return "NOT_FOUND", false
	case "DEL":
		if err := checkKey(rest); err != nil {
			return "ERR " + err.Error(), false
		}
		ok, err := srv.store.Delete(rest)
		if err != nil {
			srv.log.Error("delete", "key", rest, "err", err)
			return "ERR internal error", false
		}
		if !ok {
			return "NOT_FOUND", false
		}
		return "DELETED", false
	case "KEYS":
		keys := srv.store.Keys(rest)
		return strings.TrimSpace(fmt.Sprintf("KEYS %d %s", len(keys), strings.Join(keys, " "))), false
	case "LEN":
		return fmt.Sprintf("LEN %d", srv.store.Len()), false
	case "SNAPSHOT":
		if err := srv.store.Snapshot(); err != nil {
			srv.log.Error("snapshot", "err", err)
			return "ERR internal error", false
		}
		return "OK", false
	case "QUIT":
		return "BYE", true
	case "":
		return "ERR empty command", false
	default:
		return fmt.Sprintf("ERR unknown command %q", cmd), false
	}
}

func checkKey(k string) error {
	if k == "" {
		return errors.New("missing key")
	}
	if len(k) > maxKeyBytes {
		return fmt.Errorf("key longer than %d bytes", maxKeyBytes)
	}
	for i := 0; i < len(k); i++ {
		if k[i] <= ' ' || k[i] > '~' {
			return errors.New("key must be printable ASCII without spaces")
		}
	}
	return nil
}
```

The protocol is deliberately simple. Its weak points are worth knowing (and fixing in a stretch goal): values cannot contain newlines, and `KEYS` with millions of keys produces one huge line.

### Milestone 7: test the server over real TCP

The tests start a real server on `127.0.0.1:0` (the OS picks a free port), talk to it with `net.Dial`, and stop it with `t.Cleanup`. A table covers the protocol, including the error replies; other tests cover the line limit, idle timeout, restart, 20 concurrent clients and shutdown with an open connection.

`server/server_test.go`:

```go
package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/kv/store"
	"example.com/kv/wal"
)

// start runs a server on a random local port and returns its address.
func start(t *testing.T, dir string) string {
	t.Helper()
	st, err := store.Open(dir, store.Options{Sync: wal.SyncNever})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- New(st, nil, time.Second).Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
		st.Close()
	})
	return ln.Addr().String()
}

type client struct {
	t    *testing.T
	conn net.Conn
	r    *bufio.Reader
}

func dial(t *testing.T, addr string) *client {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return &client{t: t, conn: c, r: bufio.NewReader(c)}
}

func (c *client) do(line string) string {
	c.t.Helper()
	if _, err := fmt.Fprintf(c.conn, "%s\n", line); err != nil {
		c.t.Fatal(err)
	}
	reply, err := c.r.ReadString('\n')
	if err != nil {
		c.t.Fatalf("%q: %v", line, err)
	}
	return strings.TrimSuffix(reply, "\n")
}

func TestProtocol(t *testing.T) {
	c := dial(t, start(t, t.TempDir()))
	tests := []struct{ in, want string }{
		{"PING", "PONG"},
		{"ping", "PONG"},
		{"GET name", "NOT_FOUND"},
		{"SET name Ada Lovelace", "OK"},
		{"GET name", "VALUE Ada Lovelace"},
		{"SET empty ", "OK"},
		{"GET empty", "VALUE "},
		{"SET novalue", "ERR usage: SET <key> <value>"},
		{"SET  x", "ERR missing key"},
		{"GET " + strings.Repeat("k", 300), "ERR key longer than 256 bytes"},
		{"SET bad\x01key v", "ERR key must be printable ASCII without spaces"},
		{"SET user:1 a", "OK"},
		{"SET user:2 b", "OK"},
		{"KEYS user:", "KEYS 2 user:1 user:2"},
		{"KEYS nothing", "KEYS 0"},
		{"LEN", "LEN 4"},
		{"DEL name", "DELETED"},
		{"DEL name", "NOT_FOUND"},
		{"SNAPSHOT", "OK"},
		{"GET user:1\r", "VALUE a"},
		{"", "ERR empty command"},
		{"FLY away", `ERR unknown command "FLY"`},
		{"QUIT", "BYE"},
	}
	for _, tt := range tests {
		if got := c.do(tt.in); got != tt.want {
			t.Errorf("%q -> %q, want %q", tt.in, got, tt.want)
		}
	}
	if _, err := c.r.ReadString('\n'); err == nil {
		t.Error("connection still open after QUIT")
	}
}

func TestLineTooLong(t *testing.T) {
	c := dial(t, start(t, t.TempDir()))
	got := c.do("SET big " + strings.Repeat("x", MaxLineBytes))
	if got != fmt.Sprintf("ERR line longer than %d bytes", MaxLineBytes) {
		t.Errorf("got %q", got)
	}
}

func TestIdleTimeout(t *testing.T) {
	c := dial(t, start(t, t.TempDir())) // idle timeout is 1s in start
	c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.r.ReadString('\n'); err == nil {
		t.Fatal("expected the server to close the idle connection")
	}
}

func TestDataSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	t.Run("write", func(t *testing.T) {
		c := dial(t, start(t, dir))
		c.do("SET city Lisbon")
	})
	t.Run("read", func(t *testing.T) {
		c := dial(t, start(t, dir))
		if got := c.do("GET city"); got != "VALUE Lisbon" {
			t.Errorf("got %q", got)
		}
	})
}

func TestManyClients(t *testing.T) {
	addr := start(t, t.TempDir())
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			c := dial(t, addr)
			for j := range 50 {
				key := fmt.Sprintf("c%d:%d", i, j)
				if got := c.do("SET " + key + " v"); got != "OK" {
					t.Errorf("SET %s = %q", key, got)
					return
				}
				if got := c.do("GET " + key); got != "VALUE v" {
					t.Errorf("GET %s = %q", key, got)
					return
				}
			}
		})
	}
	wg.Wait()
	if got := dial(t, addr).do("LEN"); got != "LEN 1000" {
		t.Errorf("LEN = %q", got)
	}
}

func TestShutdownClosesConnections(t *testing.T) {
	st, _ := store.Open(t.TempDir(), store.Options{})
	defer st.Close()
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- New(st, nil, time.Hour).Serve(ctx, ln) }()

	c := dial(t, ln.Addr().String())
	c.do("PING") // the connection is established and idle
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after cancel")
	}
	if _, err := c.r.ReadString('\n'); err == nil {
		t.Error("client connection still open")
	}
}
```

```text
$ go test -race ./server/
ok  	example.com/kv/server	2.049s
```

### Milestone 8: the command

`cmd/kvd/main.go`:

```go
// Kvd serves a persistent key-value store over TCP.
//
// Usage:
//
//	kvd [-addr 127.0.0.1:7379] [-dir data] [-sync always|never] [-snapshot-after 64MiB]
//
// Try it with netcat: printf 'SET a 1\nGET a\n' | nc 127.0.0.1 7379
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/kv/server"
	"example.com/kv/store"
	"example.com/kv/wal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, nil))
}

// run starts the server and blocks until ctx is cancelled. If ready is not
// nil, the listening address is sent on it once the server accepts
// connections (tests use this with -addr 127.0.0.1:0).
func run(ctx context.Context, args []string, stdout, stderr io.Writer, ready chan<- string) int {
	fs := flag.NewFlagSet("kvd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "127.0.0.1:7379", "listen address")
	dir := fs.String("dir", "data", "data directory")
	syncMode := fs.String("sync", "always", "when to fsync the log: always or never")
	snapAfter := fs.Int64("snapshot-after", 64<<20, "snapshot when the log exceeds this many bytes (negative: never)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	policy := wal.SyncAlways
	switch *syncMode {
	case "always":
	case "never":
		policy = wal.SyncNever
	default:
		fmt.Fprintf(stderr, "kvd: -sync must be always or never, not %q\n", *syncMode)
		return 2
	}

	logger := slog.New(slog.NewTextHandler(stdout, nil))
	st, err := store.Open(*dir, store.Options{Sync: policy, SnapshotAfter: *snapAfter})
	if err != nil {
		fmt.Fprintln(stderr, "kvd:", err)
		return 1
	}
	defer st.Close()
	logger.Info("recovered", "dir", *dir, "keys", st.Len(),
		"snapshot_keys", st.Recovered.SnapshotKeys,
		"log_records", st.Recovered.LogRecords,
		"truncated_bytes", st.Recovered.TruncatedBytes)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		fmt.Fprintln(stderr, "kvd:", err)
		return 1
	}
	logger.Info("listening", "addr", ln.Addr().String(), "sync", *syncMode)
	if ready != nil {
		ready <- ln.Addr().String()
	}

	if err := server.New(st, logger, 5*time.Minute).Serve(ctx, ln); err != nil && !errors.Is(err, net.ErrClosed) {
		fmt.Fprintln(stderr, "kvd:", err)
		return 1
	}
	logger.Info("shut down")
	return 0
}
```

`run` takes a `ready` channel so the test can start the server on port 0 and learn the real address:

`cmd/kvd/main_test.go`:

```go
package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func TestRunServesAndStops(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	var stdout, stderr bytes.Buffer
	ready := make(chan string, 1)
	done := make(chan int)
	go func() {
		done <- run(ctx, []string{"-addr", "127.0.0.1:0", "-dir", dir}, &stdout, &stderr, ready)
	}()
	addr := <-ready

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(conn, "SET greeting hello world\nGET greeting\n")
	r := bufio.NewReader(conn)
	for _, want := range []string{"OK\n", "VALUE hello world\n"} {
		if got, _ := r.ReadString('\n'); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	conn.Close()

	cancel()
	if code := <-done; code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "shut down") {
		t.Errorf("stdout: %s", stdout.String())
	}
}

func TestBadFlags(t *testing.T) {
	for _, args := range [][]string{{"-sync", "sometimes"}, {"-nope"}} {
		var stderr bytes.Buffer
		if code := run(context.Background(), args, &bytes.Buffer{}, &stderr, nil); code != 2 {
			t.Errorf("%v: exit code %d, want 2", args, code)
		}
	}
}
```

Run everything:

```text
$ go vet ./...
$ go test -race ./...
ok  	example.com/kv/cmd/kvd	1.014s
ok  	example.com/kv/server	2.059s
ok  	example.com/kv/store	1.105s
ok  	example.com/kv/wal	1.046s
```

### Milestone 9: try it, and crash it

Build and start the server, then talk to it with `nc` (netcat):

```text
$ go build -o kvd ./cmd/kvd
$ ./kvd -dir /tmp/kvdata &
time=2026-12-14T17:27:16.153Z level=INFO msg=recovered dir=/tmp/kvdata keys=0 snapshot_keys=0 log_records=0 truncated_bytes=0
time=2026-12-14T17:27:16.154Z level=INFO msg=listening addr=127.0.0.1:7379 sync=always

$ printf 'PING\nSET user:1 Ada Lovelace\nSET user:2 Alan Turing\nGET user:1\nKEYS user:\nDEL user:2\nGET user:2\nQUIT\n' | nc -q1 127.0.0.1 7379
PONG
OK
OK
VALUE Ada Lovelace
KEYS 2 user:1 user:2
DELETED
NOT_FOUND
BYE
```

Now **kill it without warning**, as a crash would, and look at the files:

```text
$ kill -9 %1
$ ls -l /tmp/kvdata
-rw------- 1 you you 71 Dec 14 17:27 wal
```

Three records (two sets and a delete) in 71 bytes. Restart: the log is replayed, the data is back, and a snapshot compacts it:

```text
$ ./kvd -dir /tmp/kvdata &
time=2026-12-14T17:27:18.041Z level=INFO msg=recovered dir=/tmp/kvdata keys=1 snapshot_keys=0 log_records=3 truncated_bytes=0
time=2026-12-14T17:27:18.041Z level=INFO msg=listening addr=127.0.0.1:7379 sync=always

$ printf 'GET user:1\nGET user:2\nSNAPSHOT\nQUIT\n' | nc -q1 127.0.0.1 7379
VALUE Ada Lovelace
NOT_FOUND
OK
BYE

$ ls -l /tmp/kvdata
-rw------- 1 you you 33 Dec 14 17:27 snapshot
-rw------- 1 you you  0 Dec 14 17:27 wal
$ kill -INT %1
time=2026-12-14T17:27:19.567Z level=INFO msg="shut down"
```

Finally, simulate a write torn by a power cut by appending half a record to the log, and restart:

```text
$ printf '\x00\x00\x00\x30garbage' >> /tmp/kvdata/wal
$ ./kvd -dir /tmp/kvdata &
time=2026-12-14T17:27:25.917Z level=INFO msg=recovered dir=/tmp/kvdata keys=1 snapshot_keys=1 log_records=0 truncated_bytes=11
$ printf 'GET user:1\nQUIT\n' | nc -q1 127.0.0.1 7379
VALUE Ada Lovelace
BYE
```

The 11 bad bytes were detected (the length says 48 bytes but only 7 follow) and cut off; the data is intact.

### Edge cases handled

| Case | Behaviour | Where |
| --- | --- | --- |
| Crash in the middle of writing a record | torn tail cut off on open; earlier records kept | `wal.replay`, `TestTornTailAtEveryOffset` |
| Bit flip inside a record | checksum fails; that record and everything after it dropped (reported as `truncated_bytes`) | `TestCorruptRecordStopsReplay` |
| Corrupt length field (huge) | treated as corruption, no huge allocation | `MaxRecordSize` |
| Crash while writing a snapshot | `snapshot.tmp` ignored and removed | `TestLeftoverTmpSnapshotIgnored` |
| Crash after renaming the snapshot, before emptying the log | records replayed on top of a snapshot that has them: same result | `TestCrashBeforeLogReset` |
| Corrupt snapshot | refuse to start (`ErrCorruptSnapshot`) | `TestCorruptSnapshotRefusesToOpen` |
| Write fails (disk full) | change **not** applied in memory; client gets `ERR internal error` | `store.write` |
| Delete of a missing key | no log record written | `store.Delete` |
| Keys and values with any bytes (store level) | stored exactly; the protocol restricts keys | `TestReopenReplaysLog` |
| Empty values | allowed (`SET k ` with a trailing space) | `TestProtocol` |
| Huge request line | `ERR line longer than ...`, connection closed | `TestLineTooLong` |
| Idle or slow clients | disconnected after the idle timeout | `TestIdleTimeout` |
| Panic while serving a connection | recovered and logged; other clients unaffected | `server.handle` |
| Shutdown with open connections | connections closed, goroutines joined, log flushed | `TestShutdownClosesConnections` |
| Use after `Close` | `ErrClosed` | `TestClosed`, `TestLimitsAndClose` |
| CRLF line endings | accepted | `TestProtocol` |

Limits worth knowing:

- The whole data set must fit in **memory** (and snapshots rewrite all of it). That is the design of Redis-style stores; for bigger data, see the LSM-tree stretch goal.
- `syncDir` works on Linux and macOS. On Windows, opening a directory for `Sync` fails; production code uses build tags to skip it there (Windows `MoveFileEx` has its own durability flags).
- Some disks and virtual machines **lie** about fsync (they acknowledge before the data is stable). No software can fix that; enterprise disks with power-loss protection can.
- A corrupt record in the **middle** of the log drops all later records too, because without a valid length there is no reliable way to find the next record. Real systems add record **sequence numbers** and periodic **sync markers** so they can tell a torn tail (normal) from mid-log corruption (alert a human).

### Stretch goals

1. **Group commit**: instead of one fsync per write, let concurrent writers append, then do **one** fsync for all of them and wake them up together (a goroutine that batches requests from a channel). Measure throughput with 1, 8 and 64 concurrent clients against `SyncAlways`.
2. **Non-blocking snapshots**: today `Snapshot` holds the write lock while writing the whole file. Instead, rotate to a new log file (`wal.000002`), copy the map under the lock (or use a persistent data structure), write the snapshot without the lock, then delete the old log.
3. **TTL**: `SET key value EX 60`. Store an absolute expiry time in the log record (never a relative one: replay happens later), check it on `GET`, and remove expired keys in the background.
4. **Binary-safe protocol**: implement the Redis RESP protocol (length-prefixed strings) so values may contain newlines, and test with `redis-cli`.
5. **Sequence numbers**: give every record a 64-bit sequence number and make replay detect gaps and duplicates. Report mid-log corruption separately from a torn tail.
6. **Replication**: a follower connects, receives the snapshot, then streams log records as they are appended. What happens when the follower falls behind or the leader restarts?
7. **LSM tree**: when the data no longer fits in memory, flush the map to sorted, immutable files (SSTables), merge them in the background, and add a Bloom filter per file. This is how LevelDB, RocksDB and Pebble work.
8. **Metrics**: expose operations per second, fsync latency (a histogram) and log size on an HTTP `/metrics` endpoint on a separate, localhost-only port.

---

## Project 2: Interpreter for a tiny language

### Spec

Build `tiny`, an interpreter for **Tiny**, a small dynamically typed language with integers, strings, booleans, `nil`, first-class functions and closures. It runs files and has an interactive prompt (REPL). Because people may paste programs from anywhere, it must be **safe to run untrusted code**: no input may crash, hang or exhaust the host.

A taste of Tiny:

```text
# Comments start with #.
let fib = fn(n) {
    if n < 2 { return n; }
    return fib(n - 1) + fib(n - 2);
};
print("fib(20) =", fib(20));

let makeCounter = fn() {
    let count = 0;
    return fn() { count = count + 1; return count; };
};
let next = makeCounter();
next(); next();
print(next());   # 3
```

| Feature | Detail |
| --- | --- |
| Values | 64-bit `int`, `string` (bytes, immutable), `bool`, `nil`, functions |
| Statements | `let x = e;` (declare), `x = e;` (assign), `if c { } else if c { } else { }`, `while c { }`, `return [e];`, `{ block }`, `e;` |
| Expressions | `+ - * / %`, `== != < > <= >=`, `&& ||` (short-circuit), unary `- !`, calls `f(a, b)`, function literals `fn(a, b) { }`, parentheses |
| Builtins | `print(...)`, `len(s)`, `str(v)`, `int(s)`, `type(v)` |
| Scoping | lexical: blocks and functions create scopes; functions capture the scope they were created in (closures) |
| Typing | dynamic and **strict**: conditions must be `bool`, `+` does not mix ints and strings, overflow is an error |
| Errors | syntax and run-time errors report `line:col`; the parser reports up to 10 syntax errors at once |
| Safety limits | parser nesting depth 200; run-time step budget, call depth 1000, string size 1 MiB, output 10 MiB, wall-clock timeout via `context` |
| Interfaces | `tiny file.tiny` runs a file; `tiny` starts a REPL with multi-line input |
| Minimum Go | **1.24** (`b.Loop` in the benchmark); the code itself needs 1.22 (range over int) |

### Design

An interpreter is a pipeline. Each stage has one job and its own package, and each can be tested alone:

```text
source text ──► lexer ──► tokens ──► parser ──► syntax tree (AST) ──► interp ──► output + result
"let x = 1+2;"           let x = 1 + 2 ;        LetStmt{x, Infix{+,1,2}}        walks the tree
```

```text
tiny/
├── go.mod                module example.com/tiny
├── lexer/                characters → tokens (with line:col positions)
├── ast/                  the tree node types and their String() form
├── parser/               tokens → tree; Pratt parsing for expressions; error recovery
├── interp/               walks the tree: values, scopes, closures, limits
├── cmd/tiny/             file runner and REPL
└── examples/             *.tiny programs
```

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| Hand-written lexer, byte-level string processing | `lexer` | [02.advanced › 09.standard-library](../../02.advanced/09.standard-library/README.md) |
| Interfaces with unexported marker methods (sealed sum types) | `ast.Stmt`, `ast.Expr` | [02.advanced › 04.interfaces-in-depth](../../02.advanced/04.interfaces-in-depth/README.md) |
| Recursive descent and Pratt parsing | `parser` | |
| `panic`/`recover` as a **private** control-flow tool inside one package | `parser.statement` | [02.advanced › 03.advanced-errors](../../02.advanced/03.advanced-errors/README.md) |
| Error types with positions, `errors.Join`, `errors.Is`/`As`, sentinel errors | `parser.Error`, `interp.RuntimeError` | |
| Type switches over a closed set of types | `interp.eval`, `interp.exec` | |
| Closures and environments, garbage collection of scopes | `interp.Env`, `interp.Func` | [03.garbage-collector](../03.garbage-collector/README.md) |
| Integer overflow detection | `interp.intOp` | [10.security › 1.4](../10.security/README.md#14-integer-overflow-and-conversions) |
| Resource limits for untrusted input, `context` cancellation | `interp.Config`, `parser.MaxNesting` | [10.security › 1.14](../10.security/README.md#114-denial-of-service-every-resource-needs-a-limit) |
| Fuzzing parsers and interpreters | `FuzzParse`, `FuzzRun` | [02.advanced › 07.advanced-testing](../../02.advanced/07.advanced-testing/README.md) |
| Allocation profiling of a hot loop | `BenchmarkFib` | [07.performance](../07.performance/README.md) |

### Milestone 1: set up the module

```bash
mkdir tiny && cd tiny
go mod init example.com/tiny
mkdir -p lexer ast parser interp cmd/tiny examples
```

`go.mod`:

```text
module example.com/tiny

go 1.27
```

### Milestone 2: the lexer

The lexer (also called scanner or tokenizer) reads characters and groups them into **tokens**: `let`, `x`, `=`, `1`, `+`, `2`, `;`. It throws away spaces and comments, decodes string escapes, and remembers the **position** of each token for error messages.

Design decisions:

- It works on **bytes**, not runes. Tiny's syntax is ASCII; non-ASCII bytes are allowed inside strings and comments, which is all a small language needs (Go's own scanner decodes UTF-8 because Go allows Unicode identifiers).
- Errors are **tokens** (`Illegal`, with the message in `Text`), so the lexer never fails; the parser reports them with a position.
- Keywords are looked up in a map after scanning a word, so `letter` is an identifier, not `let` + `ter`.
- Two-character operators (`==`, `<=`, `&&`) are tried before one-character ones.
- `12ab` is an error, not the number 12 followed by the identifier `ab`.

`lexer/lexer.go`:

```go
// Package lexer turns Tiny source code into tokens.
package lexer

import (
	"fmt"
	"strings"
)

// Kind is the kind of a token.
type Kind int

const (
	EOF Kind = iota
	Illegal

	Ident  // x, fib
	Int    // 42
	String // "hi"

	// Operators.
	Assign  // =
	Plus    // +
	Minus   // -
	Star    // *
	Slash   // /
	Percent // %
	Bang    // !
	Eq      // ==
	NotEq   // !=
	Lt      // <
	Gt      // >
	LtEq    // <=
	GtEq    // >=
	And     // &&
	Or      // ||

	// Punctuation.
	Comma     // ,
	Semicolon // ;
	LParen    // (
	RParen    // )
	LBrace    // {
	RBrace    // }

	// Keywords.
	Let
	Fn
	Return
	If
	Else
	While
	True
	False
	Nil
)

var kindNames = [...]string{
	EOF: "end of input", Illegal: "illegal", Ident: "identifier", Int: "integer", String: "string",
	Assign: "=", Plus: "+", Minus: "-", Star: "*", Slash: "/", Percent: "%", Bang: "!",
	Eq: "==", NotEq: "!=", Lt: "<", Gt: ">", LtEq: "<=", GtEq: ">=", And: "&&", Or: "||",
	Comma: ",", Semicolon: ";", LParen: "(", RParen: ")", LBrace: "{", RBrace: "}",
	Let: "let", Fn: "fn", Return: "return", If: "if", Else: "else", While: "while",
	True: "true", False: "false", Nil: "nil",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

var keywords = map[string]Kind{
	"let": Let, "fn": Fn, "return": Return, "if": If, "else": Else,
	"while": While, "true": True, "false": False, "nil": Nil,
}

var twoChar = map[string]Kind{"==": Eq, "!=": NotEq, "<=": LtEq, ">=": GtEq, "&&": And, "||": Or}

var oneChar = map[byte]Kind{
	'=': Assign, '+': Plus, '-': Minus, '*': Star, '/': Slash, '%': Percent, '!': Bang,
	'<': Lt, '>': Gt, ',': Comma, ';': Semicolon, '(': LParen, ')': RParen, '{': LBrace, '}': RBrace,
}

// Pos is a position in the source: 1-based line and column (in bytes).
type Pos struct{ Line, Col int }

func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Col) }

// Token is one lexical token. Text is the identifier name, the digits of an
// integer, the decoded value of a string, or the error message of an
// Illegal token.
type Token struct {
	Kind Kind
	Text string
	Pos  Pos
}

// Lexer produces tokens from source text, one at a time.
type Lexer struct {
	src       string
	off       int // current byte offset
	line, col int
}

// New returns a lexer for src.
func New(src string) *Lexer { return &Lexer{src: src, line: 1, col: 1} }

func (l *Lexer) peek(n int) byte {
	if l.off+n < len(l.src) {
		return l.src[l.off+n]
	}
	return 0
}

func (l *Lexer) advance() byte {
	c := l.src[l.off]
	l.off++
	if c == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return c
}

// Next returns the next token. After the end of input it keeps returning EOF.
func (l *Lexer) Next() Token {
	l.skipSpaceAndComments()
	pos := Pos{l.line, l.col}
	if l.off >= len(l.src) {
		return Token{Kind: EOF, Pos: pos}
	}
	c := l.peek(0)
	switch {
	case isLetter(c):
		start := l.off
		for l.off < len(l.src) && (isLetter(l.peek(0)) || isDigit(l.peek(0))) {
			l.advance()
		}
		word := l.src[start:l.off]
		if k, ok := keywords[word]; ok {
			return Token{Kind: k, Text: word, Pos: pos}
		}
		return Token{Kind: Ident, Text: word, Pos: pos}
	case isDigit(c):
		start := l.off
		for l.off < len(l.src) && isDigit(l.peek(0)) {
			l.advance()
		}
		if isLetter(l.peek(0)) {
			return Token{Kind: Illegal, Text: "invalid number", Pos: pos}
		}
		return Token{Kind: Int, Text: l.src[start:l.off], Pos: pos}
	case c == '"':
		return l.string(pos)
	}

	if l.off+1 < len(l.src) {
		if k, ok := twoChar[l.src[l.off:l.off+2]]; ok {
			l.advance()
			l.advance()
			return Token{Kind: k, Text: kindNames[k], Pos: pos}
		}
	}
	l.advance()
	if k, ok := oneChar[c]; ok {
		return Token{Kind: k, Text: string(c), Pos: pos}
	}
	return Token{Kind: Illegal, Text: fmt.Sprintf("unexpected character %q", c), Pos: pos}
}

func (l *Lexer) skipSpaceAndComments() {
	for l.off < len(l.src) {
		switch c := l.peek(0); {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			l.advance()
		case c == '#': // comment to end of line
			for l.off < len(l.src) && l.peek(0) != '\n' {
				l.advance()
			}
		default:
			return
		}
	}
}

func (l *Lexer) string(pos Pos) Token {
	l.advance() // opening quote
	var b strings.Builder
	for {
		if l.off >= len(l.src) || l.peek(0) == '\n' {
			return Token{Kind: Illegal, Text: "unterminated string", Pos: pos}
		}
		c := l.advance()
		switch c {
		case '"':
			return Token{Kind: String, Text: b.String(), Pos: pos}
		case '\\':
			if l.off >= len(l.src) {
				return Token{Kind: Illegal, Text: "unterminated string", Pos: pos}
			}
			switch e := l.advance(); e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '"', '\\':
				b.WriteByte(e)
			default:
				return Token{Kind: Illegal, Text: fmt.Sprintf("unknown escape \\%c", e), Pos: pos}
			}
		default:
			b.WriteByte(c)
		}
	}
}

func isLetter(c byte) bool { return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
func isDigit(c byte) bool  { return '0' <= c && c <= '9' }
```

`lexer/lexer_test.go`:

```go
package lexer

import "testing"

func TestTokens(t *testing.T) {
	src := `let x = 10; # comment
fn(a, b) { return a + b * -2 % 3; }
x == 1 != y <= z >= w && !t || f < > / "hi\n\"there\"" while if else true false nil`
	want := []struct {
		kind Kind
		text string
	}{
		{Let, "let"}, {Ident, "x"}, {Assign, "="}, {Int, "10"}, {Semicolon, ";"},
		{Fn, "fn"}, {LParen, "("}, {Ident, "a"}, {Comma, ","}, {Ident, "b"}, {RParen, ")"},
		{LBrace, "{"}, {Return, "return"}, {Ident, "a"}, {Plus, "+"}, {Ident, "b"}, {Star, "*"},
		{Minus, "-"}, {Int, "2"}, {Percent, "%"}, {Int, "3"}, {Semicolon, ";"}, {RBrace, "}"},
		{Ident, "x"}, {Eq, "=="}, {Int, "1"}, {NotEq, "!="}, {Ident, "y"}, {LtEq, "<="}, {Ident, "z"},
		{GtEq, ">="}, {Ident, "w"}, {And, "&&"}, {Bang, "!"}, {Ident, "t"}, {Or, "||"}, {Ident, "f"},
		{Lt, "<"}, {Gt, ">"}, {Slash, "/"}, {String, "hi\n\"there\""}, {While, "while"}, {If, "if"},
		{Else, "else"}, {True, "true"}, {False, "false"}, {Nil, "nil"}, {EOF, ""},
	}
	l := New(src)
	for i, w := range want {
		tok := l.Next()
		if tok.Kind != w.kind || tok.Text != w.text {
			t.Fatalf("token %d = %v %q at %v, want %v %q", i, tok.Kind, tok.Text, tok.Pos, w.kind, w.text)
		}
	}
	if tok := l.Next(); tok.Kind != EOF {
		t.Errorf("after EOF got %v", tok.Kind)
	}
}

func TestPositions(t *testing.T) {
	l := New("let a\n  = \"x\";")
	for _, want := range []Pos{{1, 1}, {1, 5}, {2, 3}, {2, 5}, {2, 8}, {2, 9}} {
		if got := l.Next().Pos; got != want {
			t.Errorf("pos %v, want %v", got, want)
		}
	}
}

func TestIllegal(t *testing.T) {
	for src, msg := range map[string]string{
		`"abc`:       "unterminated string",
		"\"ab\ncd\"": "unterminated string",
		`"a\q"`:      `unknown escape \q`,
		"12ab":       "invalid number",
		"@":          `unexpected character '@'`,
		"&":          `unexpected character '&'`,
	} {
		tok := New(src).Next()
		if tok.Kind != Illegal || tok.Text != msg {
			t.Errorf("%q: got %v %q, want Illegal %q", src, tok.Kind, tok.Text, msg)
		}
	}
}
```

### Milestone 3: the syntax tree

The parser's output is a tree of nodes. Two interfaces, `Stmt` and `Expr`, each with an unexported marker method (`stmt()`, `expr()`), make the set of node types **closed**: only this package can add node types, and the compiler stops you from putting an expression where a statement belongs.

Every node knows its position, and `String()` prints it back as Tiny code with **all parentheses explicit**: `1 + 2 * 3` becomes `(1 + (2 * 3))`. That makes parser tests readable, and gives the fuzz test a round-trip property to check.

`ast/ast.go`:

```go
// Package ast declares the syntax tree of Tiny programs.
package ast

import (
	"fmt"
	"strings"

	"example.com/tiny/lexer"
)

// Node is any node of the tree. String returns Tiny source code with full
// parentheses, which makes parser tests easy to read.
type Node interface {
	Pos() lexer.Pos
	String() string
}

// Stmt is a statement node.
type Stmt interface {
	Node
	stmt()
}

// Expr is an expression node.
type Expr interface {
	Node
	expr()
}

// --- statements ---

type Program struct{ Stmts []Stmt }

type LetStmt struct {
	At    lexer.Pos
	Name  string
	Value Expr
}

type AssignStmt struct {
	At    lexer.Pos
	Name  string
	Value Expr
}

type ReturnStmt struct {
	At    lexer.Pos
	Value Expr // nil for "return;"
}

type ExprStmt struct{ X Expr }

type BlockStmt struct {
	At    lexer.Pos
	Stmts []Stmt
}

type IfStmt struct {
	At   lexer.Pos
	Cond Expr
	Then *BlockStmt
	Else Stmt // nil, *BlockStmt or *IfStmt (else if)
}

type WhileStmt struct {
	At   lexer.Pos
	Cond Expr
	Body *BlockStmt
}

// --- expressions ---

type Ident struct {
	At   lexer.Pos
	Name string
}

type IntLit struct {
	At    lexer.Pos
	Value int64
}

type StringLit struct {
	At    lexer.Pos
	Value string
}

type BoolLit struct {
	At    lexer.Pos
	Value bool
}

type NilLit struct{ At lexer.Pos }

type PrefixExpr struct {
	At    lexer.Pos
	Op    lexer.Kind
	Right Expr
}

type InfixExpr struct {
	At          lexer.Pos // position of the operator
	Op          lexer.Kind
	Left, Right Expr
}

type CallExpr struct {
	At   lexer.Pos // position of "("
	Fn   Expr
	Args []Expr
}

type FuncLit struct {
	At     lexer.Pos
	Params []string
	Body   *BlockStmt
}

func (*LetStmt) stmt()    {}
func (*AssignStmt) stmt() {}
func (*ReturnStmt) stmt() {}
func (*ExprStmt) stmt()   {}
func (*BlockStmt) stmt()  {}
func (*IfStmt) stmt()     {}
func (*WhileStmt) stmt()  {}

func (*Ident) expr()      {}
func (*IntLit) expr()     {}
func (*StringLit) expr()  {}
func (*BoolLit) expr()    {}
func (*NilLit) expr()     {}
func (*PrefixExpr) expr() {}
func (*InfixExpr) expr()  {}
func (*CallExpr) expr()   {}
func (*FuncLit) expr()    {}

func (s *LetStmt) Pos() lexer.Pos    { return s.At }
func (s *AssignStmt) Pos() lexer.Pos { return s.At }
func (s *ReturnStmt) Pos() lexer.Pos { return s.At }
func (s *ExprStmt) Pos() lexer.Pos   { return s.X.Pos() }
func (s *BlockStmt) Pos() lexer.Pos  { return s.At }
func (s *IfStmt) Pos() lexer.Pos     { return s.At }
func (s *WhileStmt) Pos() lexer.Pos  { return s.At }
func (e *Ident) Pos() lexer.Pos      { return e.At }
func (e *IntLit) Pos() lexer.Pos     { return e.At }
func (e *StringLit) Pos() lexer.Pos  { return e.At }
func (e *BoolLit) Pos() lexer.Pos    { return e.At }
func (e *NilLit) Pos() lexer.Pos     { return e.At }
func (e *PrefixExpr) Pos() lexer.Pos { return e.At }
func (e *InfixExpr) Pos() lexer.Pos  { return e.At }
func (e *CallExpr) Pos() lexer.Pos   { return e.At }
func (e *FuncLit) Pos() lexer.Pos    { return e.At }

func (p *Program) String() string { return joinStmts(p.Stmts, " ") }

func (s *LetStmt) String() string    { return "let " + s.Name + " = " + s.Value.String() + ";" }
func (s *AssignStmt) String() string { return s.Name + " = " + s.Value.String() + ";" }
func (s *ReturnStmt) String() string {
	if s.Value == nil {
		return "return;"
	}
	return "return " + s.Value.String() + ";"
}
func (s *ExprStmt) String() string  { return s.X.String() + ";" }
func (s *BlockStmt) String() string { return "{ " + joinStmts(s.Stmts, " ") + " }" }
func (s *IfStmt) String() string {
	out := "if " + s.Cond.String() + " " + s.Then.String()
	if s.Else != nil {
		out += " else " + s.Else.String()
	}
	return out
}
func (s *WhileStmt) String() string { return "while " + s.Cond.String() + " " + s.Body.String() }

func (e *Ident) String() string      { return e.Name }
func (e *IntLit) String() string     { return fmt.Sprint(e.Value) }
func (e *StringLit) String() string  { return quote(e.Value) }
func (e *BoolLit) String() string    { return fmt.Sprint(e.Value) }
func (e *NilLit) String() string     { return "nil" }
func (e *PrefixExpr) String() string { return "(" + e.Op.String() + e.Right.String() + ")" }
func (e *InfixExpr) String() string {
	return "(" + e.Left.String() + " " + e.Op.String() + " " + e.Right.String() + ")"
}
func (e *CallExpr) String() string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = a.String()
	}
	return e.Fn.String() + "(" + strings.Join(args, ", ") + ")"
}
func (e *FuncLit) String() string {
	return "fn(" + strings.Join(e.Params, ", ") + ") " + e.Body.String()
}

func joinStmts(stmts []Stmt, sep string) string {
	parts := make([]string, len(stmts))
	for i, s := range stmts {
		parts[i] = s.String()
	}
	return strings.Join(parts, sep)
}

// quote writes s as a Tiny string literal, using only the escapes the lexer
// understands (Go's %q would produce \x01 or \u escapes Tiny cannot read).
func quote(s string) string { return `"` + escaper.Replace(s) + `"` }

var escaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)
```

### Milestone 4: the parser

Statements are parsed by **recursive descent**: one method per grammar rule, choosing what to do from the current token (`let` → `LetStmt`, `while` → `WhileStmt`, ...). The grammar is in the package comment.

Expressions are harder because of **precedence** (`*` binds tighter than `+`) and **associativity** (`a - b - c` means `(a - b) - c`). The parser uses **Pratt parsing** (also called precedence climbing). Each infix operator has a binding power. `expr(minPrec)` parses one operand, then keeps absorbing operators whose power is **greater than** `minPrec`; for each one it parses the right operand with `expr(thatOperatorsPower)`, so the right side only takes operators that bind more tightly. That single rule gives both precedence and left-associativity. Function calls are just the strongest "infix operator": `(`.

Tracing `1 + 2 * 3` by hand is the best way to understand it:

```text
expr(lowest)
  prefix → 1
  sees +  (sum > lowest)   → right = expr(sum)
                                  prefix → 2
                                  sees * (product > sum) → right = expr(product)
                                                                prefix → 3
                                                                sees ; → return 3
                                  left = (2 * 3)
                                  sees ; → return (2 * 3)
  left = (1 + (2 * 3))
  sees ; → return
```

**Error recovery**: when a statement has a syntax error, the parser records it and **panics** with a private `bail` value; `statement()` recovers it, skips tokens to the next `;` or `}` (synchronising), and continues with the next statement. So one typo does not hide the rest, and a 50-line program can report several errors at once. The `panic` never leaves the package: any other panic value is re-panicked, because it is a real bug. This is the "deliberately, inside one package, with a recover at the boundary" case from [09.idiomatic-go › 1.18](../09.idiomatic-go/README.md#118-dont-panic); `encoding/json` and `text/template` work the same way.

**Nesting limit**: a recursive-descent parser uses Go stack for each nesting level. Go stacks grow (up to 1 GB by default), and when they cannot, the program dies with a fatal error that **cannot be recovered**. An input of a million `(` would do exactly that. `MaxNesting` turns it into an ordinary syntax error.

`parser/parser.go`:

```go
// Package parser builds an ast.Program from Tiny source code.
//
// Grammar (EBNF):
//
//	program    = { statement } .
//	statement  = letStmt | returnStmt | ifStmt | whileStmt | block | assignStmt | exprStmt .
//	letStmt    = "let" ident "=" expr ";" .
//	assignStmt = ident "=" expr ";" .
//	returnStmt = "return" [ expr ] ";" .
//	ifStmt     = "if" expr block [ "else" ( ifStmt | block ) ] .
//	whileStmt  = "while" expr block .
//	block      = "{" { statement } "}" .
//	exprStmt   = expr ";" .
//	expr       = operators with precedence (lowest first):
//	             ||   &&   == !=   < > <= >=   + -   * / %   unary ! -   call (...)
//	primary    = int | string | "true" | "false" | "nil" | ident | "(" expr ")"
//	           | "fn" "(" [ ident { "," ident } ] ")" block .
//
// Expressions use Pratt parsing (precedence climbing): each operator has a
// binding power, and parseExpr(minPrec) keeps consuming operators that bind
// at least as tightly as minPrec.
package parser

import (
	"errors"
	"fmt"
	"strconv"

	"example.com/tiny/ast"
	"example.com/tiny/lexer"
)

// MaxNesting limits how deeply expressions and blocks may nest, so that a
// hostile input like "((((((..." cannot exhaust the parser's stack.
const MaxNesting = 200

// Error is a syntax error at a position.
type Error struct {
	Pos lexer.Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%v: syntax error: %s", e.Pos, e.Msg) }

// Parse parses a whole program. It returns all syntax errors found (joined
// with errors.Join), recovering at statement boundaries so one typo does not
// hide the next.
func Parse(src string) (*ast.Program, error) {
	p := &parser{lex: lexer.New(src)}
	p.next()
	p.next()
	prog := &ast.Program{}
	for p.tok.Kind != lexer.EOF {
		if s := p.statement(); s != nil {
			prog.Stmts = append(prog.Stmts, s)
		}
		if len(p.errs) >= 10 {
			break // enough
		}
	}
	if len(p.errs) > 0 {
		return nil, errors.Join(p.errs...)
	}
	return prog, nil
}

type parser struct {
	lex       *lexer.Lexer
	tok, peek lexer.Token // current and next token
	errs      []error
	depth     int
}

// bail is used with panic to unwind out of a statement after an error.
type bail struct{}

func (p *parser) next() {
	p.tok = p.peek
	p.peek = p.lex.Next()
}

func (p *parser) fail(pos lexer.Pos, format string, args ...any) {
	p.errs = append(p.errs, &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
	panic(bail{})
}

func (p *parser) expect(k lexer.Kind) lexer.Token {
	if p.tok.Kind == lexer.Illegal {
		p.fail(p.tok.Pos, "%s", p.tok.Text)
	}
	if p.tok.Kind != k {
		p.fail(p.tok.Pos, "expected %v, found %v", k, describe(p.tok))
	}
	t := p.tok
	p.next()
	return t
}

func describe(t lexer.Token) string {
	switch t.Kind {
	case lexer.Ident, lexer.Int:
		return fmt.Sprintf("%v %s", t.Kind, t.Text)
	case lexer.String:
		return fmt.Sprintf("string %q", t.Text)
	}
	return fmt.Sprintf("%q", t.Kind.String())
}

func (p *parser) enter(pos lexer.Pos) {
	p.depth++
	if p.depth > MaxNesting {
		p.fail(pos, "nesting deeper than %d", MaxNesting)
	}
}

func (p *parser) leave() { p.depth-- }

// statement parses one statement. On a syntax error it records it, skips
// to the next ";" or "}" and returns nil.
func (p *parser) statement() (s ast.Stmt) {
	depth := p.depth
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(bail); !ok {
				panic(r) // a real bug: do not hide it
			}
			p.depth = depth
			p.synchronize()
			s = nil
		}
	}()
	return p.stmt()
}

func (p *parser) synchronize() {
	for p.tok.Kind != lexer.EOF {
		k := p.tok.Kind
		p.next()
		if k == lexer.Semicolon {
			return
		}
		if k == lexer.RBrace {
			if p.tok.Kind == lexer.Semicolon { // "fn() { ... };"
				p.next()
			}
			return
		}
	}
}

func (p *parser) stmt() ast.Stmt {
	switch p.tok.Kind {
	case lexer.Let:
		at := p.tok.Pos
		p.next()
		name := p.expect(lexer.Ident).Text
		p.expect(lexer.Assign)
		v := p.expr(precLowest)
		p.expect(lexer.Semicolon)
		return &ast.LetStmt{At: at, Name: name, Value: v}
	case lexer.Return:
		at := p.tok.Pos
		p.next()
		var v ast.Expr
		if p.tok.Kind != lexer.Semicolon {
			v = p.expr(precLowest)
		}
		p.expect(lexer.Semicolon)
		return &ast.ReturnStmt{At: at, Value: v}
	case lexer.If:
		return p.ifStmt()
	case lexer.While:
		at := p.tok.Pos
		p.next()
		cond := p.expr(precLowest)
		return &ast.WhileStmt{At: at, Cond: cond, Body: p.block()}
	case lexer.LBrace:
		return p.block()
	case lexer.Ident:
		if p.peek.Kind == lexer.Assign {
			at := p.tok.Pos
			name := p.tok.Text
			p.next()
			p.next()
			v := p.expr(precLowest)
			p.expect(lexer.Semicolon)
			return &ast.AssignStmt{At: at, Name: name, Value: v}
		}
	}
	x := p.expr(precLowest)
	p.expect(lexer.Semicolon)
	return &ast.ExprStmt{X: x}
}

func (p *parser) ifStmt() *ast.IfStmt {
	at := p.expect(lexer.If).Pos
	cond := p.expr(precLowest)
	s := &ast.IfStmt{At: at, Cond: cond, Then: p.block()}
	if p.tok.Kind == lexer.Else {
		p.next()
		if p.tok.Kind == lexer.If {
			p.enter(p.tok.Pos) // long else-if chains nest too
			s.Else = p.ifStmt()
			p.leave()
		} else {
			s.Else = p.block()
		}
	}
	return s
}

func (p *parser) block() *ast.BlockStmt {
	at := p.expect(lexer.LBrace).Pos
	p.enter(at)
	defer p.leave()
	b := &ast.BlockStmt{At: at}
	for p.tok.Kind != lexer.RBrace && p.tok.Kind != lexer.EOF {
		b.Stmts = append(b.Stmts, p.stmt())
	}
	p.expect(lexer.RBrace)
	return b
}

// Binding powers, lowest first.
const (
	precLowest = iota
	precOr
	precAnd
	precEquality
	precCompare
	precSum
	precProduct
	precPrefix
	precCall
)

var infixPrec = map[lexer.Kind]int{
	lexer.Or: precOr, lexer.And: precAnd,
	lexer.Eq: precEquality, lexer.NotEq: precEquality,
	lexer.Lt: precCompare, lexer.Gt: precCompare, lexer.LtEq: precCompare, lexer.GtEq: precCompare,
	lexer.Plus: precSum, lexer.Minus: precSum,
	lexer.Star: precProduct, lexer.Slash: precProduct, lexer.Percent: precProduct,
	lexer.LParen: precCall,
}

// expr parses an expression whose operators bind more tightly than minPrec.
func (p *parser) expr(minPrec int) ast.Expr {
	p.enter(p.tok.Pos)
	defer p.leave()
	left := p.prefix()
	for {
		prec, ok := infixPrec[p.tok.Kind]
		if !ok || prec <= minPrec {
			return left
		}
		op := p.tok
		p.next()
		if op.Kind == lexer.LParen {
			left = &ast.CallExpr{At: op.Pos, Fn: left, Args: p.args()}
			continue
		}
		// Left-associative: the right side may only contain operators that
		// bind more tightly, so "a - b - c" is "(a - b) - c".
		right := p.expr(prec)
		left = &ast.InfixExpr{At: op.Pos, Op: op.Kind, Left: left, Right: right}
	}
}

func (p *parser) prefix() ast.Expr {
	t := p.tok
	switch t.Kind {
	case lexer.Int:
		p.next()
		n, err := strconv.ParseInt(t.Text, 10, 64)
		if err != nil {
			p.fail(t.Pos, "integer %s is too large", t.Text)
		}
		return &ast.IntLit{At: t.Pos, Value: n}
	case lexer.String:
		p.next()
		return &ast.StringLit{At: t.Pos, Value: t.Text}
	case lexer.True, lexer.False:
		p.next()
		return &ast.BoolLit{At: t.Pos, Value: t.Kind == lexer.True}
	case lexer.Nil:
		p.next()
		return &ast.NilLit{At: t.Pos}
	case lexer.Ident:
		p.next()
		return &ast.Ident{At: t.Pos, Name: t.Text}
	case lexer.Minus, lexer.Bang:
		p.next()
		return &ast.PrefixExpr{At: t.Pos, Op: t.Kind, Right: p.expr(precPrefix)}
	case lexer.LParen:
		p.next()
		x := p.expr(precLowest)
		p.expect(lexer.RParen)
		return x
	case lexer.Fn:
		p.next()
		p.expect(lexer.LParen)
		var params []string
		seen := map[string]bool{}
		for p.tok.Kind != lexer.RParen {
			if len(params) > 0 {
				p.expect(lexer.Comma)
			}
			id := p.expect(lexer.Ident)
			if seen[id.Text] {
				p.fail(id.Pos, "duplicate parameter %s", id.Text)
			}
			seen[id.Text] = true
			params = append(params, id.Text)
		}
		p.expect(lexer.RParen)
		return &ast.FuncLit{At: t.Pos, Params: params, Body: p.block()}
	case lexer.Illegal:
		p.fail(t.Pos, "%s", t.Text)
	}
	p.fail(t.Pos, "unexpected %v", describe(t))
	return nil // unreachable
}

func (p *parser) args() []ast.Expr {
	var args []ast.Expr
	for p.tok.Kind != lexer.RParen {
		if len(args) > 0 {
			p.expect(lexer.Comma)
		}
		args = append(args, p.expr(precLowest))
	}
	p.expect(lexer.RParen)
	return args
}
```

The tests check precedence through `String()`, error messages with exact positions, multiple errors, the nesting limit, and a fuzz test whose property is: *anything that parses must print to code that parses to the same tree*. The first version of this code broke that property: `StringLit.String()` used Go's `%q`, which writes escapes such as `\x01` that Tiny's lexer does not understand, so a string containing a control character would not re-parse. The fix is the small `quote` function at the end of `ast.go`; `TestStringRoundTrip` pins it, and the fuzz test guards against similar mistakes.

`parser/parser_test.go`:

```go
package parser

import (
	"strings"
	"testing"
)

func TestPrecedence(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1 + 2 * 3;", "(1 + (2 * 3));"},
		{"(1 + 2) * 3;", "((1 + 2) * 3);"},
		{"a - b - c;", "((a - b) - c);"},
		{"a / b * c % d;", "(((a / b) * c) % d);"},
		{"-a * b;", "((-a) * b);"},
		{"!a == b;", "((!a) == b);"},
		{"--a;", "(-(-a));"},
		{"a < b == c > d;", "((a < b) == (c > d));"},
		{"a || b && c || d;", "((a || (b && c)) || d);"},
		{"a + b(c, d * e)(f);", "(a + b(c, (d * e))(f));"},
		{"x <= 1 && y >= 2 != z;", "((x <= 1) && ((y >= 2) != z));"},
		{`let s = "a\tb";`, `let s = "a\tb";`},
		{"let f = fn(a, b) { return a; };", "let f = fn(a, b) { return a; };"},
		{"fn() { return; }();", "fn() { return; }();"},
		{"x = x + 1;", "x = (x + 1);"},
		{"if a { b; } else if c { d; } else { e; }", "if a { b; } else if c { d; } else { e; }"},
		{"while i < 3 { i = i + 1; }", "while (i < 3) { i = (i + 1); }"},
		{"{ let a = nil; true; false; }", "{ let a = nil; true; false; }"},
	}
	for _, tt := range tests {
		prog, err := Parse(tt.src)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.src, err)
			continue
		}
		if got := prog.String(); got != tt.want {
			t.Errorf("Parse(%q) = %s, want %s", tt.src, got, tt.want)
		}
	}
}

func TestErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"let = 5;", "1:5: syntax error: expected identifier, found \"=\""},
		{"let x 5;", "1:7: syntax error: expected =, found integer 5"},
		{"1 +;", `1:4: syntax error: unexpected ";"`},
		{"x = 1", `1:6: syntax error: expected ;, found "end of input"`},
		{"if x { y; ", `1:11: syntax error: expected }, found "end of input"`},
		{"print(1 2);", "1:9: syntax error: expected ,, found integer 2"},
		{`let s = "open;`, "1:9: syntax error: unterminated string"},
		{"let a = 99999999999999999999;", "1:9: syntax error: integer 99999999999999999999 is too large"},
		{"fn(a, a) {};", "1:7: syntax error: duplicate parameter a"},
		{"let x = 1 @ 2;", "1:11: syntax error: unexpected character '@'"},
	}
	for _, tt := range tests {
		_, err := Parse(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Parse(%q) error = %v\nwant %s", tt.src, err, tt.want)
		}
	}
}

func TestSeveralErrorsReported(t *testing.T) {
	_, err := Parse("let = 1;\nlet ok = 2;\nlet y 3;\n")
	if err == nil {
		t.Fatal("no error")
	}
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "1:5:") || !strings.HasPrefix(lines[1], "3:7:") {
		t.Errorf("errors:\n%v", err)
	}
}

func TestNestingLimit(t *testing.T) {
	deep := strings.Repeat("(", 10000) + "1" + strings.Repeat(")", 10000) + ";"
	_, err := Parse(deep)
	if err == nil || !strings.Contains(err.Error(), "nesting deeper than 200") {
		t.Errorf("err = %v", err)
	}
	if _, err := Parse(strings.Repeat("(", 50) + "1" + strings.Repeat(")", 50) + ";"); err != nil {
		t.Errorf("moderate nesting rejected: %v", err)
	}
	blocks := strings.Repeat("{", 300) + strings.Repeat("}", 300)
	if _, err := Parse(blocks); err == nil {
		t.Error("deep blocks accepted")
	}
}

// FuzzParse: no input may panic or hang the parser, and a successfully
// parsed program must re-parse to the same tree from its String form.
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"let x = 1 + 2 * 3;",
		"let f = fn(a) { if a < 2 { return a; } return f(a - 1); };",
		`while true { print("x\n"); }`,
		"((((", "}}}", `"\`, "fn(,) {}",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		prog, err := Parse(src)
		if err != nil {
			return
		}
		again, err := Parse(prog.String())
		if err != nil {
			t.Fatalf("re-parse of %q failed: %v", prog.String(), err)
		}
		if again.String() != prog.String() {
			t.Fatalf("round trip changed:\n%s\n%s", prog.String(), again.String())
		}
	})
}

func TestStringRoundTrip(t *testing.T) {
	src := "let s = \"a\x01b\\\\c\\\"d\\ne\";"
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(prog.String())
	if err != nil || again.String() != prog.String() {
		t.Fatalf("round trip: %v %q", err, prog.String())
	}
}
```

```text
$ go test -race ./lexer/ ./parser/
ok  	example.com/tiny/lexer	1.010s
ok  	example.com/tiny/parser	1.019s
```

### Milestone 5: values and scopes

A value is anything that implements `Value`: `Int`, `Str` and `Bool` are named Go types (so `Int(1) == Int(1)` with Go's `==`), `Nil` is a single shared value, `*Func` is a user function and `*Builtin` a Go function.

A **scope** (`Env`) is a map of variables plus a pointer to the enclosing scope. Lookup walks outward. `let` always creates a variable in the **current** scope (and refuses to declare the same name twice in one scope); assignment updates the **nearest** existing variable and fails if there is none, which catches typos that would silently create globals in some languages.

A **closure** is a function value plus the scope it was **created** in (`Func.Env`). When it is called, its new scope's parent is that creation scope, not the caller's: that is what lexical scoping means. The counter example works because each call to `makeCounter` creates a new scope holding a new `count`, and the returned function keeps a pointer to it; the garbage collector keeps that scope alive as long as the function is reachable.

`interp/value.go`:

```go
package interp

import (
	"fmt"
	"strconv"
	"strings"

	"example.com/tiny/ast"
)

// Value is a Tiny value: Int, Str, Bool, Nil, *Func or *Builtin.
type Value interface {
	Type() string
	// String is the value as print shows it (strings without quotes).
	String() string
}

type (
	Int  int64
	Str  string
	Bool bool
)

type nilValue struct{}

// Nil is the only value of type nil.
var Nil Value = nilValue{}

// Func is a function value: code plus the environment it was created in.
// Keeping the environment is what makes closures work.
type Func struct {
	Params []string
	Body   *ast.BlockStmt
	Env    *Env
}

// Builtin is a function implemented in Go.
type Builtin struct {
	Name string
	Fn   func(in *Interp, args []Value) (Value, error)
}

func (Int) Type() string        { return "int" }
func (Str) Type() string        { return "string" }
func (Bool) Type() string       { return "bool" }
func (nilValue) Type() string   { return "nil" }
func (*Func) Type() string      { return "function" }
func (*Builtin) Type() string   { return "function" }
func (v Int) String() string    { return strconv.FormatInt(int64(v), 10) }
func (v Str) String() string    { return string(v) }
func (v Bool) String() string   { return strconv.FormatBool(bool(v)) }
func (nilValue) String() string { return "nil" }
func (f *Func) String() string {
	return "fn(" + strings.Join(f.Params, ", ") + ")"
}
func (b *Builtin) String() string { return "builtin " + b.Name }

// Repr is the value as the REPL shows it: strings are quoted.
func Repr(v Value) string {
	if s, ok := v.(Str); ok {
		return (&ast.StringLit{Value: string(s)}).String()
	}
	return v.String()
}

// Env is a scope: a set of variables and the scope around it.
type Env struct {
	vars  map[string]Value
	outer *Env
}

// NewEnv returns a scope inside outer (nil for the global scope).
func NewEnv(outer *Env) *Env { return &Env{vars: make(map[string]Value), outer: outer} }

func (e *Env) lookup(name string) (Value, bool) {
	for ; e != nil; e = e.outer {
		if v, ok := e.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (e *Env) define(name string, v Value) error {
	if _, ok := e.vars[name]; ok {
		return fmt.Errorf("%s is already declared in this scope", name)
	}
	e.vars[name] = v
	return nil
}

func (e *Env) assign(name string, v Value) error {
	for ; e != nil; e = e.outer {
		if _, ok := e.vars[name]; ok {
			e.vars[name] = v
			return nil
		}
	}
	return fmt.Errorf("undefined variable %s", name)
}
```

### Milestone 6: the evaluator

`exec` runs a statement and `eval` computes an expression; both are big type switches over the node types. Control flow (`return`) is passed back up as a `(value, returned bool)` pair, so a `return` deep in nested blocks and loops unwinds to the function call that started them.

The parts that make it **safe for untrusted programs**:

| Threat | Defence |
| --- | --- |
| `while true { }` | every statement, call and loop iteration costs a **step**; the budget is per run |
| a slow program that stays under the budget | `ctx` is checked every 1024 steps; the CLI sets a timeout |
| `let f = fn() { return f(); }; f();` | **call depth** limit, checked before Go's own stack can overflow |
| `s = s + s` in a loop (doubling memory) | **maximum string length**, checked **before** allocating the result |
| `while true { print("spam"); }` | **output** budget |
| `9223372036854775807 + 1` | **overflow** detection; Go itself would silently wrap to a negative number |
| `1 / 0`, `MinInt64 / -1` | run-time errors; in Go the first panics and the second silently overflows |
| a builtin returning a Go error | wrapped in a `RuntimeError` with the call position |

The overflow checks are classic bit tricks. For `r = a + b`: overflow happened exactly when `a` and `b` have the same sign and `r` has the other one, which is what `(a^r)&(b^r) < 0` tests (the sign bit of `a^r` is set when `a` and `r` differ in sign). For multiplication, divide back: if `r/b != a`, information was lost.

`interp/interp.go`:

```go
// Package interp evaluates Tiny programs by walking their syntax tree.
//
// The interpreter is meant to run untrusted programs safely: every run has
// a step budget, a call-depth limit, a maximum string size and a context
// for cancellation, and integer overflow is an error instead of silently
// wrapping around.
package interp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"example.com/tiny/ast"
	"example.com/tiny/lexer"
)

// Errors for exceeded limits. Use errors.Is to check for them.
var (
	ErrStepLimit  = errors.New("step limit exceeded")
	ErrDepthLimit = errors.New("call depth limit exceeded")
	ErrTooLong    = errors.New("string too long")
	ErrOutputFull = errors.New("output limit exceeded")
)

// RuntimeError is an error raised while running a program.
type RuntimeError struct {
	Pos lexer.Pos
	Err error
}

func (e *RuntimeError) Error() string { return fmt.Sprintf("%v: runtime error: %v", e.Pos, e.Err) }
func (e *RuntimeError) Unwrap() error { return e.Err }

// Config limits a run. Zero fields get the defaults shown.
type Config struct {
	Stdout       io.Writer // where print writes; default io.Discard
	MaxSteps     int64     // statements + calls + loop iterations; default 10,000,000
	MaxDepth     int       // nested calls; default 1,000
	MaxStringLen int       // bytes; default 1 MiB
	MaxOutput    int64     // bytes written by print per Run; default 10 MiB
}

// Interp runs programs. Its global scope persists between Run calls, which
// is what a REPL needs. An Interp is not safe for concurrent use.
type Interp struct {
	cfg     Config
	globals *Env
	steps   int64
	depth   int
	output  int64
	ctx     context.Context
}

// New returns an interpreter with the builtins defined.
func New(cfg Config) *Interp {
	if cfg.Stdout == nil {
		cfg.Stdout = io.Discard
	}
	if cfg.MaxSteps == 0 {
		cfg.MaxSteps = 10_000_000
	}
	if cfg.MaxDepth == 0 {
		cfg.MaxDepth = 1000
	}
	if cfg.MaxStringLen == 0 {
		cfg.MaxStringLen = 1 << 20
	}
	if cfg.MaxOutput == 0 {
		cfg.MaxOutput = 10 << 20
	}
	in := &Interp{cfg: cfg, globals: NewEnv(nil)}
	for _, b := range builtins {
		in.globals.vars[b.Name] = b
	}
	return in
}

// Run executes prog in the global scope. It returns the value of the last
// expression statement (Nil if there is none), or the first error. The step
// budget is per Run.
func (in *Interp) Run(ctx context.Context, prog *ast.Program) (result Value, err error) {
	in.ctx, in.steps, in.depth, in.output = ctx, 0, 0, 0
	result = Nil
	for _, s := range prog.Stmts {
		if es, ok := s.(*ast.ExprStmt); ok {
			if err := in.step(es.Pos()); err != nil {
				return nil, err
			}
			if result, err = in.eval(es.X, in.globals); err != nil {
				return nil, err
			}
			continue
		}
		ret, returned, err := in.exec(s, in.globals)
		if err != nil {
			return nil, err
		}
		if returned {
			return ret, nil // "return" at top level ends the program
		}
	}
	return result, nil
}

// step charges one unit of the budget and checks for cancellation.
func (in *Interp) step(pos lexer.Pos) error {
	in.steps++
	if in.steps > in.cfg.MaxSteps {
		return &RuntimeError{pos, ErrStepLimit}
	}
	if in.steps%1024 == 0 {
		if err := in.ctx.Err(); err != nil {
			return &RuntimeError{pos, err}
		}
	}
	return nil
}

func errorf(pos lexer.Pos, format string, args ...any) error {
	return &RuntimeError{pos, fmt.Errorf(format, args...)}
}

// exec runs a statement. returned reports that a "return" was executed;
// ret is its value.
func (in *Interp) exec(s ast.Stmt, env *Env) (ret Value, returned bool, err error) {
	if err := in.step(s.Pos()); err != nil {
		return nil, false, err
	}
	switch s := s.(type) {
	case *ast.LetStmt:
		v, err := in.eval(s.Value, env)
		if err != nil {
			return nil, false, err
		}
		if err := env.define(s.Name, v); err != nil {
			return nil, false, &RuntimeError{s.At, err}
		}
	case *ast.AssignStmt:
		v, err := in.eval(s.Value, env)
		if err != nil {
			return nil, false, err
		}
		if err := env.assign(s.Name, v); err != nil {
			return nil, false, &RuntimeError{s.At, err}
		}
	case *ast.ExprStmt:
		if _, err := in.eval(s.X, env); err != nil {
			return nil, false, err
		}
	case *ast.ReturnStmt:
		if s.Value == nil {
			return Nil, true, nil
		}
		v, err := in.eval(s.Value, env)
		return v, err == nil, err
	case *ast.BlockStmt:
		return in.execBlock(s, NewEnv(env))
	case *ast.IfStmt:
		cond, err := in.cond(s.Cond, env)
		if err != nil {
			return nil, false, err
		}
		if cond {
			return in.execBlock(s.Then, NewEnv(env))
		}
		if s.Else != nil {
			return in.exec(s.Else, env)
		}
	case *ast.WhileStmt:
		for {
			cond, err := in.cond(s.Cond, env)
			if err != nil || !cond {
				return nil, false, err
			}
			ret, returned, err := in.execBlock(s.Body, NewEnv(env))
			if err != nil || returned {
				return ret, returned, err
			}
			if err := in.step(s.At); err != nil { // empty loops cost steps too
				return nil, false, err
			}
		}
	default:
		return nil, false, errorf(s.Pos(), "unknown statement %T", s)
	}
	return nil, false, nil
}

func (in *Interp) execBlock(b *ast.BlockStmt, env *Env) (Value, bool, error) {
	for _, s := range b.Stmts {
		ret, returned, err := in.exec(s, env)
		if err != nil || returned {
			return ret, returned, err
		}
	}
	return nil, false, nil
}

func (in *Interp) cond(x ast.Expr, env *Env) (bool, error) {
	v, err := in.eval(x, env)
	if err != nil {
		return false, err
	}
	b, ok := v.(Bool)
	if !ok {
		return false, errorf(x.Pos(), "condition must be bool, got %s", v.Type())
	}
	return bool(b), nil
}

func (in *Interp) eval(x ast.Expr, env *Env) (Value, error) {
	switch x := x.(type) {
	case *ast.IntLit:
		return Int(x.Value), nil
	case *ast.StringLit:
		return Str(x.Value), nil
	case *ast.BoolLit:
		return Bool(x.Value), nil
	case *ast.NilLit:
		return Nil, nil
	case *ast.Ident:
		if v, ok := env.lookup(x.Name); ok {
			return v, nil
		}
		return nil, errorf(x.At, "undefined variable %s", x.Name)
	case *ast.FuncLit:
		return &Func{Params: x.Params, Body: x.Body, Env: env}, nil
	case *ast.PrefixExpr:
		return in.prefix(x, env)
	case *ast.InfixExpr:
		return in.infix(x, env)
	case *ast.CallExpr:
		return in.call(x, env)
	}
	return nil, errorf(x.Pos(), "unknown expression %T", x)
}

func (in *Interp) prefix(x *ast.PrefixExpr, env *Env) (Value, error) {
	v, err := in.eval(x.Right, env)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case lexer.Bang:
		if b, ok := v.(Bool); ok {
			return !b, nil
		}
	case lexer.Minus:
		if n, ok := v.(Int); ok {
			if n == math.MinInt64 {
				return nil, errorf(x.At, "integer overflow")
			}
			return -n, nil
		}
	}
	return nil, errorf(x.At, "operator %v not defined for %s", x.Op, v.Type())
}

func (in *Interp) infix(x *ast.InfixExpr, env *Env) (Value, error) {
	left, err := in.eval(x.Left, env)
	if err != nil {
		return nil, err
	}
	// && and || evaluate the right side only when needed (short-circuit).
	if x.Op == lexer.And || x.Op == lexer.Or {
		l, ok := left.(Bool)
		if !ok {
			return nil, errorf(x.At, "operator %v needs bool operands, got %s", x.Op, left.Type())
		}
		if (x.Op == lexer.And && !bool(l)) || (x.Op == lexer.Or && bool(l)) {
			return l, nil
		}
		right, err := in.eval(x.Right, env)
		if err != nil {
			return nil, err
		}
		if _, ok := right.(Bool); !ok {
			return nil, errorf(x.At, "operator %v needs bool operands, got %s", x.Op, right.Type())
		}
		return right, nil
	}
	right, err := in.eval(x.Right, env)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case lexer.Eq:
		return Bool(equal(left, right)), nil
	case lexer.NotEq:
		return Bool(!equal(left, right)), nil
	}
	switch l := left.(type) {
	case Int:
		if r, ok := right.(Int); ok {
			return intOp(x, l, r)
		}
	case Str:
		if r, ok := right.(Str); ok {
			return in.strOp(x, l, r)
		}
	}
	return nil, errorf(x.At, "operator %v not defined for %s and %s", x.Op, left.Type(), right.Type())
}

func equal(a, b Value) bool {
	switch a := a.(type) {
	case *Func:
		b, ok := b.(*Func)
		return ok && a == b
	case *Builtin:
		b, ok := b.(*Builtin)
		return ok && a == b
	}
	return a == b // Int, Str, Bool, nil: comparable Go values; different types are never equal
}

// intOp does integer arithmetic and comparisons, reporting overflow and
// division by zero as errors instead of wrapping or panicking.
func intOp(x *ast.InfixExpr, a, b Int) (Value, error) {
	switch x.Op {
	case lexer.Plus:
		r := a + b
		if (a^r)&(b^r) < 0 { // both operands' signs differ from the result's
			return nil, errorf(x.At, "integer overflow")
		}
		return r, nil
	case lexer.Minus:
		r := a - b
		if (a^b)&(a^r) < 0 {
			return nil, errorf(x.At, "integer overflow")
		}
		return r, nil
	case lexer.Star:
		if a == 0 || b == 0 {
			return Int(0), nil
		}
		r := a * b
		if r/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
			return nil, errorf(x.At, "integer overflow")
		}
		return r, nil
	case lexer.Slash, lexer.Percent:
		if b == 0 {
			return nil, errorf(x.At, "division by zero")
		}
		if x.Op == lexer.Percent {
			return a % b, nil // MinInt64 % -1 is 0 in Go: no panic
		}
		if a == math.MinInt64 && b == -1 {
			return nil, errorf(x.At, "integer overflow")
		}
		return a / b, nil
	case lexer.Lt:
		return Bool(a < b), nil
	case lexer.Gt:
		return Bool(a > b), nil
	case lexer.LtEq:
		return Bool(a <= b), nil
	case lexer.GtEq:
		return Bool(a >= b), nil
	}
	return nil, errorf(x.At, "operator %v not defined for int and int", x.Op)
}

func (in *Interp) strOp(x *ast.InfixExpr, a, b Str) (Value, error) {
	switch x.Op {
	case lexer.Plus:
		if len(a)+len(b) > in.cfg.MaxStringLen {
			return nil, &RuntimeError{x.At, ErrTooLong}
		}
		return a + b, nil
	case lexer.Lt:
		return Bool(a < b), nil
	case lexer.Gt:
		return Bool(a > b), nil
	case lexer.LtEq:
		return Bool(a <= b), nil
	case lexer.GtEq:
		return Bool(a >= b), nil
	}
	return nil, errorf(x.At, "operator %v not defined for string and string", x.Op)
}

func (in *Interp) call(x *ast.CallExpr, env *Env) (Value, error) {
	fv, err := in.eval(x.Fn, env)
	if err != nil {
		return nil, err
	}
	args := make([]Value, len(x.Args))
	for i, a := range x.Args {
		if args[i], err = in.eval(a, env); err != nil {
			return nil, err
		}
	}
	if err := in.step(x.At); err != nil {
		return nil, err
	}
	switch f := fv.(type) {
	case *Builtin:
		v, err := f.Fn(in, args)
		if err != nil {
			var re *RuntimeError
			if errors.As(err, &re) {
				return nil, err
			}
			return nil, &RuntimeError{x.At, fmt.Errorf("%s: %w", f.Name, err)}
		}
		return v, nil
	case *Func:
		if len(args) != len(f.Params) {
			return nil, errorf(x.At, "wrong number of arguments: want %d, got %d", len(f.Params), len(args))
		}
		in.depth++
		defer func() { in.depth-- }()
		if in.depth > in.cfg.MaxDepth {
			return nil, &RuntimeError{x.At, ErrDepthLimit}
		}
		scope := NewEnv(f.Env) // the closure's scope, not the caller's
		for i, p := range f.Params {
			scope.vars[p] = args[i]
		}
		ret, returned, err := in.execBlock(f.Body, scope)
		if err != nil {
			return nil, err
		}
		if !returned {
			return Nil, nil
		}
		return ret, nil
	}
	return nil, errorf(x.At, "cannot call %s", fv.Type())
}

// writeOut implements print: the values separated by spaces, then a
// newline, within the output budget.
func (in *Interp) writeOut(args []Value) error {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	line := strings.Join(parts, " ") + "\n"
	in.output += int64(len(line))
	if in.output > in.cfg.MaxOutput {
		return ErrOutputFull
	}
	_, err := io.WriteString(in.cfg.Stdout, line)
	return err
}
```

`interp/builtins.go`:

```go
package interp

import (
	"fmt"
	"strconv"
)

var builtins = []*Builtin{
	{Name: "print", Fn: func(in *Interp, args []Value) (Value, error) {
		return Nil, in.writeOut(args)
	}},
	{Name: "len", Fn: func(in *Interp, args []Value) (Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("takes 1 argument, got %d", len(args))
		}
		s, ok := args[0].(Str)
		if !ok {
			return nil, fmt.Errorf("argument must be string, got %s", args[0].Type())
		}
		return Int(len(s)), nil
	}},
	{Name: "str", Fn: func(in *Interp, args []Value) (Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("takes 1 argument, got %d", len(args))
		}
		return Str(args[0].String()), nil
	}},
	{Name: "int", Fn: func(in *Interp, args []Value) (Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("takes 1 argument, got %d", len(args))
		}
		s, ok := args[0].(Str)
		if !ok {
			return nil, fmt.Errorf("argument must be string, got %s", args[0].Type())
		}
		n, err := strconv.ParseInt(string(s), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("cannot convert %q to int", string(s))
		}
		return Int(n), nil
	}},
	{Name: "type", Fn: func(in *Interp, args []Value) (Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("takes 1 argument, got %d", len(args))
		}
		return Str(args[0].Type()), nil
	}},
}
```

### Milestone 7: test the language

Table tests cover expressions, whole programs (closures, recursion, scoping, short-circuit evaluation), every run-time error with its exact position, each limit with `errors.Is`, cancellation, and REPL-style persistence. The fuzz test runs **any program that parses** under small limits and checks that it never panics and only fails with a `*RuntimeError`.

`interp/interp_test.go`:

```go
package interp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/tiny/parser"
)

// run parses and runs src with a fresh interpreter, returning what it
// printed, the REPL representation of the result, and the error text.
func run(t *testing.T, cfg Config, src string) (out, result, errText string) {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	var sb strings.Builder
	cfg.Stdout = &sb
	v, err := New(cfg).Run(context.Background(), prog)
	if err != nil {
		return sb.String(), "", err.Error()
	}
	return sb.String(), Repr(v), ""
}

func TestExpressions(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1 + 2 * 3;", "7"},
		{"(1 + 2) * 3;", "9"},
		{"7 / 2;", "3"},
		{"-7 / 2;", "-3"},
		{"-7 % 3;", "-1"},
		{"10 - 2 - 3;", "5"},
		{`"go" + "pher";`, `"gopher"`},
		{`"a" < "b";`, "true"},
		{"1 == 1;", "true"},
		{`1 == "1";`, "false"},
		{"nil == nil;", "true"},
		{"!true;", "false"},
		{"1 < 2 && 2 < 3;", "true"},
		{"false || 1 > 0;", "true"},
		{"len(\"héllo\");", "6"}, // bytes, like Go
		{`str(42) + "!";`, `"42!"`},
		{`int("-15") + 1;`, "-14"},
		{`type(fn() {});`, `"function"`},
		{`type(nil);`, `"nil"`},
		{"9223372036854775807;", "9223372036854775807"},
		{"-9223372036854775807 - 1;", "-9223372036854775808"},
	}
	for _, tt := range tests {
		_, got, errText := run(t, Config{}, tt.src)
		if errText != "" || got != tt.want {
			t.Errorf("%s = %s (err %q), want %s", tt.src, got, errText, tt.want)
		}
	}
}

func TestPrograms(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"variables and while", `
			let i = 0;
			let sum = 0;
			while i < 5 { i = i + 1; sum = sum + i; }
			print("sum", sum);`, "sum 15\n"},
		{"if else-if else", `
			let grade = fn(n) {
				if n >= 90 { return "A"; } else if n >= 80 { return "B"; } else { return "C"; }
			};
			print(grade(95), grade(85), grade(10));`, "A B C\n"},
		{"recursion", `
			let fib = fn(n) { if n < 2 { return n; } return fib(n - 1) + fib(n - 2); };
			print(fib(20));`, "6765\n"},
		{"closures keep their own state", `
			let counter = fn() {
				let n = 0;
				return fn() { n = n + 1; return n; };
			};
			let a = counter();
			let b = counter();
			a(); a();
			print(a(), b());`, "3 1\n"},
		{"higher-order functions", `
			let twice = fn(f, x) { return f(f(x)); };
			print(twice(fn(x) { return x * 3; }, 2));`, "18\n"},
		{"block scope shadows", `
			let x = "outer";
			{ let x = "inner"; print(x); }
			print(x);`, "inner\nouter\n"},
		{"assignment reaches outer scope", `
			let x = 1;
			{ x = 2; }
			print(x);`, "2\n"},
		{"function without return gives nil", `
			let f = fn() { 1 + 1; };
			print(f());`, "nil\n"},
		{"return in a loop", `
			let find = fn(limit) { let i = 0; while true { if i * i > limit { return i; } i = i + 1; } };
			print(find(50));`, "8\n"},
		{"short-circuit skips errors", `
			print(false && 1 / 0 == 0, true || undefined_name);`, "false true\n"},
		{"top-level return ends the program", `
			print("a"); return; print("b");`, "a\n"},
		{"comments", "# a comment\nprint(1); # another\n", "1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _, errText := run(t, Config{}, tt.src)
			if errText != "" || out != tt.want {
				t.Errorf("output %q, error %q; want %q", out, errText, tt.want)
			}
		})
	}
}

func TestRuntimeErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1 / 0;", "1:3: runtime error: division by zero"},
		{"5 % 0;", "1:3: runtime error: division by zero"},
		{"9223372036854775807 + 1;", "1:21: runtime error: integer overflow"},
		{"-9223372036854775807 - 2;", "1:22: runtime error: integer overflow"},
		{"4611686018427387904 * 2;", "1:21: runtime error: integer overflow"},
		{"let m = -9223372036854775807 - 1; m / -1;", "1:37: runtime error: integer overflow"},
		{"let m = -9223372036854775807 - 1; -m;", "1:35: runtime error: integer overflow"},
		{"x;", "1:1: runtime error: undefined variable x"},
		{"x = 1;", "1:1: runtime error: undefined variable x"},
		{"let a = 1; let a = 2;", "1:12: runtime error: a is already declared in this scope"},
		{`1 + "a";`, "1:3: runtime error: operator + not defined for int and string"},
		{`"a" - "b";`, "1:5: runtime error: operator - not defined for string and string"},
		{"-true;", "1:1: runtime error: operator - not defined for bool"},
		{"!1;", "1:1: runtime error: operator ! not defined for int"},
		{"if 1 { }", "1:4: runtime error: condition must be bool, got int"},
		{"1 && true;", "1:3: runtime error: operator && needs bool operands, got int"},
		{"true && 1;", "1:6: runtime error: operator && needs bool operands, got int"},
		{"let f = fn(a) {}; f();", "1:20: runtime error: wrong number of arguments: want 1, got 0"},
		{"5();", "1:2: runtime error: cannot call int"},
		{"len(1);", "1:4: runtime error: len: argument must be string, got int"},
		{`int("12x");`, `1:4: runtime error: int: cannot convert "12x" to int`},
		{"print(1);\nlet f = fn() { return 1 / 0; };\nf();", "2:25: runtime error: division by zero"},
	}
	for _, tt := range tests {
		_, _, errText := run(t, Config{}, tt.src)
		if errText != tt.want {
			t.Errorf("%s\n  error %q\n  want  %q", tt.src, errText, tt.want)
		}
	}
}

func TestLimits(t *testing.T) {
	check := func(name string, cfg Config, src string, target error) {
		t.Helper()
		prog, err := parser.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		_, err = New(cfg).Run(context.Background(), prog)
		if !errors.Is(err, target) {
			t.Errorf("%s: err = %v, want %v", name, err, target)
		}
	}
	check("infinite loop", Config{MaxSteps: 10_000}, "while true { }", ErrStepLimit)
	check("infinite recursion", Config{}, "let f = fn() { return f(); }; f();", ErrDepthLimit)
	check("string bomb", Config{MaxStringLen: 1 << 16}, `let s = "ab"; while true { s = s + s; }`, ErrTooLong)
	check("output flood", Config{MaxOutput: 1000}, `while true { print("spam"); }`, ErrOutputFull)
}

func TestContextCancel(t *testing.T) {
	prog, _ := parser.Parse("while true { }")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := New(Config{MaxSteps: 1 << 62}).Run(ctx, prog)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %v to stop", d)
	}
}

func TestGlobalsPersistBetweenRuns(t *testing.T) {
	in := New(Config{})
	for _, src := range []string{"let x = 40;", "x = x + 2;"} {
		prog, _ := parser.Parse(src)
		if _, err := in.Run(context.Background(), prog); err != nil {
			t.Fatal(err)
		}
	}
	prog, _ := parser.Parse("x;")
	if v, err := in.Run(context.Background(), prog); err != nil || Repr(v) != "42" {
		t.Errorf("x = %v, %v", v, err)
	}
}

// FuzzRun: any program that parses must run without panicking, within the
// limits, and either succeed or return a *RuntimeError.
func FuzzRun(f *testing.F) {
	f.Add("let f = fn(n) { if n < 2 { return n; } return f(n-1) + f(n-2); }; f(10);")
	f.Add(`let s = "x"; while len(s) < 100 { s = s + s; } print(s);`)
	f.Add("9223372036854775807 * -1 - 2;")
	f.Fuzz(func(t *testing.T, src string) {
		prog, err := parser.Parse(src)
		if err != nil {
			return
		}
		_, err = New(Config{MaxSteps: 20_000, MaxDepth: 100, MaxStringLen: 1 << 12, MaxOutput: 1 << 12}).Run(context.Background(), prog)
		var re *RuntimeError
		if err != nil && !errors.As(err, &re) {
			t.Fatalf("non-runtime error %T: %v", err, err)
		}
	})
}

func BenchmarkFib(b *testing.B) {
	prog, _ := parser.Parse("let fib = fn(n) { if n < 2 { return n; } return fib(n - 1) + fib(n - 2); }; fib(20);")
	for b.Loop() {
		if _, err := New(Config{}).Run(context.Background(), prog); err != nil {
			b.Fatal(err)
		}
	}
}
```

```text
$ go test -race ./interp/
ok  	example.com/tiny/interp	1.074s
```

Fuzz the parser and the interpreter for a while (the corpus grows in `testdata/fuzz`; commit interesting cases):

```bash
go test -run XXX -fuzz FuzzParse -fuzztime 1m ./parser/
go test -run XXX -fuzz FuzzRun -fuzztime 1m ./interp/
```

### Milestone 8: the command and the REPL

The REPL keeps one interpreter, so variables survive between inputs. To support multi-line input, it tries to parse what it has; if the only problem is "unexpected end of input", it shows a `..` prompt and keeps reading.

`cmd/tiny/main.go`:

```go
// Tiny runs programs written in the Tiny language.
//
// Usage:
//
//	tiny [flags] file.tiny   run a file
//	tiny [flags]             start an interactive prompt (REPL)
//
// Flags limit what a program may use, so untrusted code can run safely:
//
//	-timeout   wall-clock limit (default 5s)
//	-steps     step budget (default 10,000,000)
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"example.com/tiny/interp"
	"example.com/tiny/parser"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tiny", flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", 5*time.Second, "maximum run time per program or REPL input")
	steps := fs.Int64("steps", 10_000_000, "maximum steps per program or REPL input")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	in := interp.New(interp.Config{Stdout: stdout, MaxSteps: *steps})

	switch fs.NArg() {
	case 0:
		repl(ctx, in, *timeout, stdin, stdout)
		return 0
	case 1:
		src, err := os.ReadFile(fs.Arg(0))
		if err != nil {
			fmt.Fprintln(stderr, "tiny:", err)
			return 1
		}
		if err := exec(ctx, in, string(src), *timeout, nil); err != nil {
			fmt.Fprintf(stderr, "%s:%v\n", fs.Arg(0), err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(stderr, "usage: tiny [flags] [file]")
		return 2
	}
}

// exec parses and runs src. If show is not nil, it receives the result.
func exec(ctx context.Context, in *interp.Interp, src string, timeout time.Duration, show func(interp.Value)) error {
	prog, err := parser.Parse(src)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	v, err := in.Run(ctx, prog)
	if err != nil {
		return err
	}
	if show != nil {
		show(v)
	}
	return nil
}

// repl reads statements from stdin. An input that ends in the middle of a
// statement (an open "{", a missing ";") continues on the next line.
func repl(ctx context.Context, in *interp.Interp, timeout time.Duration, stdin io.Reader, stdout io.Writer) {
	sc := bufio.NewScanner(stdin)
	var pending strings.Builder
	prompt := ">> "
	for {
		fmt.Fprint(stdout, prompt)
		if !sc.Scan() {
			fmt.Fprintln(stdout)
			return
		}
		pending.WriteString(sc.Text())
		pending.WriteByte('\n')
		src := pending.String()
		if strings.TrimSpace(src) == "" {
			pending.Reset()
			continue
		}
		_, perr := parser.Parse(src)
		if perr != nil && strings.Contains(perr.Error(), "end of input") {
			prompt = ".. " // incomplete: read more
			continue
		}
		pending.Reset()
		prompt = ">> "
		err := exec(ctx, in, src, timeout, func(v interp.Value) {
			if v != interp.Nil {
				fmt.Fprintln(stdout, interp.Repr(v))
			}
		})
		if err != nil {
			fmt.Fprintln(stdout, "error:", err)
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
	}
}
```

`cmd/tiny/main_test.go`:

```go
package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "hello.tiny")
	os.WriteFile(p, []byte(`let name = "world"; print("hello,", name);`), 0o600)
	var out, errOut bytes.Buffer
	code := run(context.Background(), []string{p}, nil, &out, &errOut)
	if code != 0 || out.String() != "hello, world\n" {
		t.Errorf("code %d, out %q, err %q", code, out.String(), errOut.String())
	}
}

func TestRunFileErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(src), 0o600)
		return p
	}
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{write("syntax.tiny", "let = 1;")}, 1, "syntax.tiny:1:5: syntax error: expected identifier, found \"=\"\n"},
		{[]string{write("div.tiny", "print(1);\nprint(1 / 0);")}, 1, "div.tiny:2:9: runtime error: division by zero\n"},
		{[]string{"-steps", "1000", write("loop.tiny", "while true {}")}, 1, "loop.tiny:1:1: runtime error: step limit exceeded\n"},
		{[]string{"-timeout", "10ms", "-steps", "1000000000000", write("slow.tiny", "while true {}")}, 1, "slow.tiny:1:1: runtime error: context deadline exceeded\n"},
		{[]string{filepath.Join(dir, "missing.tiny")}, 1, "no such file or directory"},
		{[]string{"a", "b"}, 2, "usage: tiny [flags] [file]\n"},
	}
	for _, tt := range tests {
		var out, errOut bytes.Buffer
		code := run(context.Background(), tt.args, nil, &out, &errOut)
		got := strings.ReplaceAll(errOut.String(), dir+string(filepath.Separator), "")
		if code != tt.code || !strings.Contains(got, tt.want) {
			t.Errorf("%v: code %d, stderr %q; want %d, %q", tt.args, code, got, tt.code, tt.want)
		}
	}
}

func TestREPL(t *testing.T) {
	input := strings.Join([]string{
		"let x = 20;",
		"x * 2 + 2;",
		"let add = fn(a, b) {",
		"  return a + b;",
		"};",
		`add(x, 1);`,
		`"str" + "ing";`,
		"1 / 0;",
		"print(x);",
		"",
	}, "\n")
	var out bytes.Buffer
	code := run(context.Background(), nil, strings.NewReader(input), &out, &out)
	want := `>> >> 42
>> .. .. >> 21
>> "string"
>> error: 1:3: runtime error: division by zero
>> 20
>> 
`
	if code != 0 || out.String() != want {
		t.Errorf("code %d, output:\n%s\nwant:\n%s", code, out.String(), want)
	}
}
```

Run everything:

```text
$ go vet ./...
$ go test -race ./...
?   	example.com/tiny/ast	[no test files]
ok  	example.com/tiny/cmd/tiny	1.028s
ok  	example.com/tiny/interp	1.072s
ok  	example.com/tiny/lexer	1.010s
ok  	example.com/tiny/parser	1.020s
```

### Milestone 9: try it

Example programs:

`examples/fizzbuzz.tiny`:

```text
# FizzBuzz from 1 to 15.
let i = 1;
while i <= 15 {
    if i % 15 == 0 {
        print("FizzBuzz");
    } else if i % 3 == 0 {
        print("Fizz");
    } else if i % 5 == 0 {
        print("Buzz");
    } else {
        print(i);
    }
    i = i + 1;
}
```

`examples/closures.tiny`:

```text
# Functions are values, and they remember where they were created.
let makeAdder = fn(n) {
    return fn(x) { return x + n; };
};
let add10 = makeAdder(10);
print("add10(5) =", add10(5));

let compose = fn(f, g) { return fn(x) { return f(g(x)); }; };
let double = fn(x) { return x * 2; };
print("double(add10(1)) =", compose(double, add10)(1));

# A counter object built from a closure.
let counter = fn() {
    let count = 0;
    return fn() { count = count + 1; return count; };
};
let next = counter();
next(); next();
print("third call:", next());
```

`examples/primes.tiny`:

```text
# Print the primes below 50, using a helper function and early returns.
let isPrime = fn(n) {
    if n < 2 { return false; }
    let d = 2;
    while d * d <= n {
        if n % d == 0 { return false; }
        d = d + 1;
    }
    return true;
};

let line = "";
let n = 2;
while n < 50 {
    if isPrime(n) { line = line + str(n) + " "; }
    n = n + 1;
}
print(line);
```

`examples/bad.tiny`:

```text
let total = 0;
let add = fn(x) { total = total + x; };
add(5);
add("five");
```

```text
$ go build -o tiny ./cmd/tiny
$ ./tiny examples/fizzbuzz.tiny
1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz
$ ./tiny examples/closures.tiny
add10(5) = 15
double(add10(1)) = 22
third call: 3
$ ./tiny examples/primes.tiny
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47
$ ./tiny examples/bad.tiny
bad.tiny:2:33: runtime error: operator + not defined for int and string
$ echo $?
1
```

The limits at work:

```text
$ echo 'while true { }' > inf.tiny
$ ./tiny inf.tiny
inf.tiny:1:1: runtime error: step limit exceeded
$ ./tiny -timeout 100ms -steps 100000000000 inf.tiny
inf.tiny:1:1: runtime error: context deadline exceeded
```

A REPL session (input typed after the prompts):

```text
$ ./tiny
>> let fib = fn(n) {
..   if n < 2 { return n; }
..   return fib(n - 1) + fib(n - 2);
.. };
>> fib(25);
75025
>> fib("x");
error: 2:8: runtime error: operator < not defined for string and int
>> let s = "ab";
>> while true { s = s + s; }
error: 1:20: runtime error: string too long
>>
```

Note the position in the `fib("x")` error: `2:8` is inside `fib`'s body, which was typed in an **earlier** input (line 2 of that input). Positions refer to the code that failed, not to the line you just typed. A real REPL would also name the input; see the stretch goals.

### Milestone 10: measure it

```text
$ go test -run XXX -bench Fib -benchmem ./interp/
BenchmarkFib-4   	     186	   6596144 ns/op	 8757291 B/op	  109494 allocs/op
```

`fib(20)` makes 21,891 calls and takes about 6.6 ms here: about **300 ns and 5 allocations per call**. Where do the allocations come from? A new `Env` (with its map) for the function scope and for each block, the `args` slice, interface boxing of `Int` values larger than one byte... Run `go test -bench Fib -memprofile mem.out ./interp/` and `go tool pprof -top mem.out` to see them (the method is taught in Project 3). Tree-walking interpreters are simple but slow; the stretch goals show the standard ways to go faster.

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| Unterminated string, unknown escape, `12ab`, stray `@` | syntax error with position |
| Integer literal larger than int64 | syntax error |
| Missing `;`, `}` or `)` at the end of input | "expected ..., found end of input"; the REPL continues on the next line |
| Several syntax errors | up to 10 reported, recovering at `;` / `}` |
| `((((...` 10,000 deep | "nesting deeper than 200" instead of a fatal stack overflow |
| Duplicate parameter names `fn(a, a)` | syntax error |
| Undefined variable, assignment to an undeclared name, redeclaration in one scope | run-time errors |
| Shadowing in an inner block | allowed; the outer variable is unchanged |
| Overflow in `+ - * /` and unary `-`; `MinInt64 / -1` | run-time error; `MinInt64 % -1` is 0 |
| Division or modulo by zero | run-time error |
| Non-bool condition or `&&`/`||` operand | run-time error (no "truthiness") |
| `1 == "1"` | `false` (values of different types are never equal); `<` across types is an error |
| Function equality | by identity |
| Wrong number of arguments; calling a non-function | run-time error |
| Function that ends without `return` | returns `nil` |
| `return` at top level | ends the program |
| Infinite loop / recursion / string doubling / print flood | step, depth, size and output limits; `context` timeout |
| Any program at all | never panics (fuzzed) |

### Stretch goals

1. **Arrays and maps**: `[1, 2, 3]`, `a[0]`, `{"k": v}`, with `len`, `push`. Decide: are they values or references? What does `==` mean? Limit their size too.
2. **`break` and `continue`**: extend the `(value, returned)` pair into a small control-flow enum.
3. **Better errors**: a call-stack trace on run-time errors (`at fib (2:8)`, `called from 5:1`), and for syntax errors, print the source line with a `^` under the column.
4. **Static checks before running**: a resolver pass that finds undefined variables and resolves each name to (depth, index) once, so lookups no longer search maps. Measure the speed-up with `BenchmarkFib`.
5. **Faster execution**: compile the tree into Go closures (`func(*Frame) Value`), or into bytecode for a small stack-based virtual machine. Compare allocations and ns/op with the tree walker. Avoid interface boxing of small ints with a cache of preallocated values.
6. **Garbage**: write a program that creates a million closures in a loop and watch the Go garbage collector reclaim the scopes (`GODEBUG=gctrace=1`).
7. **Embedding**: let a Go program register its own builtins (`in.Define("now", ...)`) and call Tiny functions from Go: the basis of a plugin or configuration language.
8. **A playground server**: an HTTP endpoint that runs posted programs with strict limits, one goroutine per request, and a global concurrency limit. What else could an attacker try? (Memory from many small values, slow clients, huge request bodies...)

---

## Project 3: Profile and optimise a slow service

### Spec

You inherit `logstatsd`, a small HTTP service that analyses web access logs. Clients POST a batch of log lines and get back request counts, the most requested paths and latency percentiles. It is correct and well tested, but under load it answers in **1.6 seconds** per request and uses a whole CPU core for five requests a second. Your job is to make it fast **without changing a single result**, and to prove every step with measurements.

The real lesson is the method, not the tricks:

```text
1. Make it correct, and lock correctness in with tests (including "old == new").
2. Write a benchmark that represents real work.
3. Profile. Find the biggest cost. Do not guess.
4. Change one thing. Measure again (benchstat, several runs).
5. Keep the change only if the numbers say so. Repeat from 3.
6. Stop when it is fast enough for the goal, not when it is "optimal".
```

The input format, one request per line:

```text
2026-12-14T10:00:00Z GET /api/users/42?full=1 200 12.5ms
time (RFC 3339)      method path              status duration
```

| Requirement | Detail |
| --- | --- |
| API | `POST /analyze?top=N` with log lines as the body returns a JSON report; `GET /healthz` returns `ok` |
| Report | `requests`, `invalid`, `status` (`"2xx"` → count), `top_paths` (N most requested), `p50_ms`, `p95_ms`, `p99_ms` |
| Path normalisation | the query is dropped, empty segments are skipped, all-digit segments become `:id`: `//api/users/42/?x=1` → `/api/users/:id` |
| Valid line | exactly five fields separated by single spaces; a valid RFC 3339 time; a three-digit status; a non-negative Go duration (`12.5ms`, `1s`) |
| Invalid lines | counted in `invalid`, otherwise ignored; blank lines are skipped and not counted; a trailing `\r` is removed (Windows line endings) |
| Ordering | `top_paths` by count descending, ties by path ascending (results must be deterministic) |
| Percentiles | nearest-rank method, rounded to 0.001 ms; 0 when there are no requests |
| Limits | lines up to 64 KiB (longer: `400 line too long`); bodies up to 32 MiB (`413`); `top` 1-100 (`400`) |
| Profiling | `net/http/pprof` on a **separate, localhost-only** port |
| Goal | at least **20x** faster per request on the benchmark input, identical results on every input (fuzzed) |
| Minimum Go | **1.26** (`new(1)` with a value, in the final version); the benchmarks use `b.Loop` (1.24) |

### Design

```text
logstats/
├── go.mod                   module example.com/logstats
├── stats/
│   ├── report.go            Report type, shared helpers (topPaths, percentile)
│   ├── slow.go              AnalyzeSlow: the original, kept as the reference
│   ├── fast.go              Analyze: the optimised version
│   ├── gen.go               Generate: deterministic realistic input
│   ├── stats_test.go        examples, edge cases, slow == fast, fuzz
│   └── bench_test.go        serial and parallel benchmarks of both
├── server/                  HTTP handlers (takes either implementation)
│   ├── server.go
│   └── server_test.go
└── cmd/
    ├── logstatsd/           the service: -impl fast|slow, pprof on 127.0.0.1:6060
    │   ├── main.go
    │   └── main_test.go
    └── loadgen/             load generator: N clients for D seconds, latency percentiles
        └── main.go
```

Two decisions make the whole project safe:

1. **Keep the slow version.** `AnalyzeSlow` stays in the code as the *oracle*. Every test runs against both functions, and a fuzz test checks that they return identical reports for any input. An optimisation that changes a result is a bug, however fast it is.
2. **Make the implementation swappable** (`server.AnalyzeFunc`, `-impl` flag) so that you can compare them in the same binary, under the same load, with the same profiler.

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| Benchmarks with `b.Loop`, `b.SetBytes`, `b.ReportAllocs`, `b.RunParallel` | Milestone 3 | [07.performance](../07.performance/README.md) |
| `benchstat` and noise | Milestones 3-8 | [07.performance](../07.performance/README.md) |
| CPU, heap (`alloc_space`, `alloc_objects`), mutex and block profiles | Milestones 4-8 | [07.performance](../07.performance/README.md) |
| Escape analysis, allocation costs, the garbage collector | Milestones 5, 6, 8 | [02.memory](../02.memory/README.md), [03.garbage-collector](../03.garbage-collector/README.md) |
| Lock contention, scaling across cores | Milestone 7 | [04.scheduler](../04.scheduler/README.md) |
| Live profiling over HTTP; keeping pprof private | Milestone 9 | [10.security](../10.security/README.md) |
| Profile-guided optimisation (PGO) | Milestone 10 | [07.performance](../07.performance/README.md) |
| Differential fuzzing (old == new) | Milestone 2 | [02.advanced › 07.advanced-testing](../../02.advanced/07.advanced-testing/README.md) |

### Milestone 1: module and the shared types

```bash
mkdir logstats && cd logstats
go mod init example.com/logstats
```

`go.mod`:

```text
module example.com/logstats

go 1.27
```

`report.go` holds what both implementations share: the result type, the limits, and the two helpers whose behaviour is part of the spec (ordering and percentiles). Because both versions call the *same* `topPaths` and `percentile`, a difference in results can only come from parsing and counting.

`stats/report.go`:

```go
// Package stats analyses web access logs.
//
// Each input line has five space-separated fields:
//
//	2026-12-14T10:00:00Z GET /api/users/42?full=1 200 12.5ms
//	time (RFC 3339)      method path             status duration
//
// Analyze returns request counts per status class, the most requested
// paths (with numeric segments replaced by ":id" and the query removed), and
// latency percentiles. Lines that do not match are counted as invalid.
//
// AnalyzeSlow is the first, naive version, kept to compare against: both
// functions must always return the same Report.
package stats

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"sync/atomic"
)

// Report is the result of an analysis.
type Report struct {
	Requests int            `json:"requests"`
	Invalid  int            `json:"invalid"`
	Status   map[string]int `json:"status"` // "2xx" -> count
	TopPaths []PathCount    `json:"top_paths"`
	P50Ms    float64        `json:"p50_ms"`
	P95Ms    float64        `json:"p95_ms"`
	P99Ms    float64        `json:"p99_ms"`
}

// PathCount is a normalised path and how often it was requested.
type PathCount struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// LinesProcessed counts all lines ever analysed, for metrics.
var LinesProcessed atomic.Int64

// MaxLineBytes is the longest line Analyze accepts.
const MaxLineBytes = 64 << 10

// ErrLineTooLong is returned when a line is longer than MaxLineBytes.
var ErrLineTooLong = errors.New("stats: line too long")

// topPaths returns the n most frequent paths, ties broken by path.
func topPaths(counts map[string]int, n int) []PathCount {
	all := make([]PathCount, 0, len(counts))
	for p, c := range counts {
		all = append(all, PathCount{p, c})
	}
	slices.SortFunc(all, func(a, b PathCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.Path, b.Path)
	})
	return all[:min(n, len(all))]
}

// percentile returns the p-th percentile (nearest-rank method) of sorted,
// rounded to 0.001 ms. It returns 0 for no data.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	v := sorted[max(rank, 1)-1]
	return math.Round(v*1000) / 1000
}
```

Notes:

- `percentile` takes a **sorted** slice. Nearest rank: for 10 values, p50 is the 5th, p95 and p99 are the 10th. `max(rank, 1)` handles a tiny p on a short slice.
- `LinesProcessed` is a global `atomic.Int64`, a typical "metrics counter". You will see in milestone 7 how a shared counter can cost more than you think, and why one add per request is better than one per line.

### Milestone 2: the naive service, and tests that pin its behaviour

This is the code you inherited. Read it and count the problems before you read on; then use the profiler to see which ones actually matter.

`stats/slow.go`:

```go
package stats

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var slowMu sync.Mutex // guards slowLines

var slowLines int64

// AnalyzeSlow is the naive implementation. It is correct, and slow.
func AnalyzeSlow(r io.Reader, topN int) (Report, error) {
	slowMu.Lock()
	defer slowMu.Unlock()

	data, err := io.ReadAll(r)
	if err != nil {
		return Report{}, err
	}
	rep := Report{Status: map[string]int{}}
	counts := map[string]int{}
	var latencies []float64

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) > MaxLineBytes {
			return Report{}, ErrLineTooLong
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		slowLines++
		LinesProcessed.Add(1)
		re := regexp.MustCompile(`^(\S+) (\S+) (\S+) (\d{3}) (\S+)$`)
		m := re.FindStringSubmatch(line)
		if m == nil {
			rep.Invalid++
			continue
		}
		if _, err := time.Parse(time.RFC3339, m[1]); err != nil {
			rep.Invalid++
			continue
		}
		d, err := time.ParseDuration(m[5])
		if err != nil || d < 0 {
			rep.Invalid++
			continue
		}
		rep.Requests++
		rep.Status[fmt.Sprintf("%cxx", m[4][0])]++
		counts[normalizeSlow(m[3])]++
		latencies = append(latencies, float64(d)/float64(time.Millisecond))
	}

	rep.TopPaths = topPaths(counts, topN)
	rep.P50Ms = percentileSlow(latencies, 50)
	rep.P95Ms = percentileSlow(latencies, 95)
	rep.P99Ms = percentileSlow(latencies, 99)
	return rep, nil
}

func normalizeSlow(path string) string {
	path = strings.Split(path, "?")[0]
	out := ""
	for _, seg := range strings.Split(path, "/") {
		if seg == "" {
			continue
		}
		if regexp.MustCompile(`^[0-9]+$`).MatchString(seg) {
			out += "/:id"
		} else {
			out += "/" + seg
		}
	}
	if out == "" {
		out = "/"
	}
	return out
}

func percentileSlow(values []float64, p float64) float64 {
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	return percentile(sorted, p)
}
```

It works, and it is the kind of code that is written every day: clear, short and slow. Can you spot the costs?

| Line | Cost |
| --- | --- |
| `slowMu.Lock()` for the whole call | all requests are serialised: only one core is ever used |
| `io.ReadAll` + `strings.Split(string(data), "\n")` | the body is held in memory **three** times (bytes, string copy, slice of lines) |
| `regexp.MustCompile` inside the loop | the regular expression is **compiled again for every line**, and again for every path segment in `normalizeSlow` |
| `FindStringSubmatch` | allocates a `[]string` for each match |
| `fmt.Sprintf("%cxx", ...)` | formatting and an allocation per line, to build one of five strings |
| `out += ...` in `normalizeSlow` | a new string per segment |
| `percentileSlow` | copies and sorts the latencies **three times** |
| `slowLines++` | a second counter under the lock (harmless here, but redundant) |

You will not fix them in this order: the profiler will tell you which ones are worth fixing first.

Now the generator, so that tests and benchmarks have large realistic inputs that are the same on every run:

`stats/gen.go`:

```go
package stats

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

// Generate returns n log lines of realistic traffic, the same every time
// for the same seed. About 1 line in 200 is malformed.
func Generate(n int, seed uint64) string {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	paths := []string{
		"/", "/login", "/api/users/%d", "/api/users/%d/orders", "/api/orders/%d",
		"/static/app.js", "/static/style.css", "/api/search?q=go", "/health",
	}
	methods := []string{"GET", "GET", "GET", "POST", "PUT", "DELETE"}
	statuses := []int{200, 200, 200, 200, 201, 204, 301, 304, 400, 401, 404, 500, 503}
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

	var b strings.Builder
	for i := range n {
		if rng.IntN(200) == 0 {
			b.WriteString("garbage line without the right fields\n")
			continue
		}
		p := paths[min(rng.IntN(len(paths)), rng.IntN(len(paths)))] // skewed: low indexes are popular
		if strings.Contains(p, "%d") {
			p = fmt.Sprintf(p, rng.IntN(5000))
		}
		ms := rng.ExpFloat64() * 40 // most requests are fast, a few are slow
		fmt.Fprintf(&b, "%s %s %s %d %.1fms\n",
			start.Add(time.Duration(i)*time.Millisecond).Format(time.RFC3339),
			methods[rng.IntN(len(methods))], p, statuses[rng.IntN(len(statuses))], ms)
	}
	return b.String()
}
```

The tests. Every case runs against both implementations through the `impls` table. The sample covers each rule in the spec: query strings, double slashes, a blank line, a `\r\n` ending, a two-digit status, an invalid hour, a negative duration.

`stats/stats_test.go`:

```go
package stats

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

var impls = []struct {
	name string
	fn   func(r *strings.Reader, n int) (Report, error)
}{
	{"slow", func(r *strings.Reader, n int) (Report, error) { return AnalyzeSlow(r, n) }},
	{"fast", func(r *strings.Reader, n int) (Report, error) { return Analyze(r, n) }},
}

const sample = `2026-12-14T10:00:00Z GET /api/users/42 200 10ms
2026-12-14T10:00:01Z GET /api/users/7?full=1 200 30ms
2026-12-14T10:00:02Z POST /api/users/7/orders 201 50ms

2026-12-14T10:00:03Z GET //static//app.js 304 1.5ms
2026-12-14T10:00:04Z GET / 500 120ms
not a log line
2026-12-14T10:00:05Z GET /x 99 1ms
2026-12-14T99:00:05Z GET /x 200 1ms
2026-12-14T10:00:06Z GET /x 200 -5ms
2026-12-14T10:00:07Z GET /api/users/1 404 2ms` + "\r\n"

func TestAnalyzeSample(t *testing.T) {
	want := Report{
		Requests: 6,
		Invalid:  4,
		Status:   map[string]int{"2xx": 3, "3xx": 1, "4xx": 1, "5xx": 1},
		TopPaths: []PathCount{{"/api/users/:id", 3}, {"/", 1}, {"/api/users/:id/orders", 1}},
		P50Ms:    10,
		P95Ms:    120,
		P99Ms:    120,
	}
	for _, impl := range impls {
		t.Run(impl.name, func(t *testing.T) {
			got, err := impl.fn(strings.NewReader(sample), 3)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestEmptyInput(t *testing.T) {
	for _, impl := range impls {
		got, err := impl.fn(strings.NewReader(""), 5)
		want := Report{Status: map[string]int{}, TopPaths: []PathCount{}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, %v", impl.name, got, err)
		}
	}
}

func TestLineTooLong(t *testing.T) {
	long := "2026-12-14T10:00:00Z GET /" + strings.Repeat("a", MaxLineBytes) + " 200 1ms\n"
	for _, impl := range impls {
		if _, err := impl.fn(strings.NewReader(long), 5); !errors.Is(err, ErrLineTooLong) {
			t.Errorf("%s: err = %v", impl.name, err)
		}
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"/":                 "/",
		"":                  "/",
		"/?q=1":             "/",
		"/api/users/42":     "/api/users/:id",
		"/api//users/42/":   "/api/users/:id",
		"/a/1b/22/x?y=3":    "/a/1b/:id/x",
		"/007":              "/:id",
		"relative/9":        "/relative/:id",
		"/é/12":             "/é/:id",
		"/api/users/42?a/1": "/api/users/:id",
	} {
		if got := normalizeSlow(in); got != want {
			t.Errorf("normalizeSlow(%q) = %q, want %q", in, got, want)
		}
		if got := string(appendNormalized(nil, in)); got != want {
			t.Errorf("appendNormalized(%q) = %q, want %q", in, got, want)
		}
	}
}

// The optimised version must agree with the naive one on realistic data...
func TestSameResultOnGeneratedLogs(t *testing.T) {
	for seed := range uint64(5) {
		data := Generate(3000, seed)
		slow, err1 := AnalyzeSlow(strings.NewReader(data), 5)
		fast, err2 := Analyze(strings.NewReader(data), 5)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(slow, fast) {
			t.Fatalf("seed %d:\nslow %+v %v\nfast %+v %v", seed, slow, err1, fast, err2)
		}
	}
}

// ...and on anything a fuzzer can invent.
func FuzzSameResult(f *testing.F) {
	f.Add(sample)
	f.Add("2026-12-14T10:00:00Z GET /a\v 200 1ms\n")
	f.Add(" \r\n\r\r\n2026-12-14T10:00:00Z GET /1 200 1ms\r\r")
	f.Fuzz(func(t *testing.T, data string) {
		slow, err1 := AnalyzeSlow(strings.NewReader(data), 3)
		fast, err2 := Analyze(strings.NewReader(data), 3)
		if !errors.Is(err1, err2) || !reflect.DeepEqual(slow, fast) {
			t.Fatalf("input %q\nslow %+v %v\nfast %+v %v", data, slow, err1, fast, err2)
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	data := Generate(500, 1)
	want, _ := Analyze(strings.NewReader(data), 5)
	errs := make(chan error, 16)
	for range 16 {
		go func() {
			got, err := Analyze(strings.NewReader(data), 5)
			if err == nil && !reflect.DeepEqual(got, want) {
				err = fmt.Errorf("different result")
			}
			errs <- err
		}()
	}
	for range 16 {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}
```

The three tests that matter most for an optimisation project:

- **`TestSameResultOnGeneratedLogs`** compares both versions on generated logs (5 seeds, 3,000 lines each).
- **`FuzzSameResult`** is *differential fuzzing*: the fuzzer invents inputs (odd whitespace, tabs, `\v`, Unicode digits, `\r` in the middle, huge numbers, `-0s`...) and fails if the two reports or errors differ. The seeds include a vertical tab and stray `\r` characters, exactly the places where a hand-written parser tends to disagree with a regular expression. For example, `strings.Fields` would split on tabs and runs of spaces, but `\S+ \S+` needs exactly one space, so the fast parser uses `strings.Cut` and then rejects any field that still contains whitespace.
- **`TestConcurrentUse`** runs `Analyze` from 16 goroutines under `-race`; the fast version must stay safe without the global lock.

```bash
go test -race ./stats/
go test -run XXX -fuzz FuzzSameResult -fuzztime 30s ./stats/
```

(At this point `fast.go` can simply be `func Analyze(r io.Reader, topN int) (Report, error) { return AnalyzeSlow(r, topN) }`.)

### Milestone 3: a benchmark that represents real work

`stats/bench_test.go`:

```go
package stats

import (
	"strings"
	"testing"
)

var benchInput = Generate(10_000, 42) // about 650 KB

func BenchmarkAnalyze(b *testing.B) {
	for _, impl := range impls {
		b.Run("impl="+impl.name, func(b *testing.B) {
			b.SetBytes(int64(len(benchInput)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := impl.fn(strings.NewReader(benchInput), 5); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkAnalyzeParallel runs the analysis from many goroutines at once,
// as a server under load does.
func BenchmarkAnalyzeParallel(b *testing.B) {
	for _, impl := range impls {
		b.Run("impl="+impl.name, func(b *testing.B) {
			b.SetBytes(int64(len(benchInput)))
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if _, err := impl.fn(strings.NewReader(benchInput), 5); err != nil {
						b.Error(err)
						return
					}
				}
			})
		})
	}
}
```

Choices worth copying:

- **Realistic input** (10,000 lines, about 650 KB, about 1 line in 200 malformed), generated **once** at package level so that the benchmark measures only the analysis.
- **`b.SetBytes`** makes the benchmark report throughput (MB/s), easy to compare with the network or the disk.
- **`b.ReportAllocs`**: allocations are the second number you will optimise.
- **`b.Loop()`** (Go 1.24+) runs the body the right number of times, and keeps the compiler from optimising the call away.
- **A parallel benchmark** (`b.RunParallel`): a server handles many requests at once. A serial benchmark cannot show lock contention.

Run each benchmark several times and compare with `benchstat`, never with one run:

```bash
go install golang.org/x/perf/cmd/benchstat@latest
go test -run XXX -bench . -count 6 ./stats/ > old.txt
# ... change the code ...
go test -run XXX -bench . -count 6 ./stats/ > new.txt
benchstat old.txt new.txt
```

`-run XXX` skips the tests (no test is called `XXX`). `-count 6` gives benchstat enough samples to compute a confidence interval and a p-value. If benchstat prints `~`, the difference is **not statistically significant**: treat it as no change.

> **Noise.** The numbers on this page come from a shared 4-core cloud machine where the same benchmark varies by up to ±20 % between runs. On a laptop, close other programs and keep it plugged in. Compare only numbers measured on the same machine in the same session.

The starting point (the slow version, 6 runs each):

```text
BenchmarkAnalyze/impl=slow-4    7   161310253 ns/op   3.02 MB/s   163291019 B/op   1933399 allocs/op
```

**161 ms, 160 MB allocated and 1.9 million allocations** to analyse 650 KB of text, about 190 allocations per line.

### Milestone 4: CPU profile, step 1: compile the regular expressions once

Never guess. Ask the CPU profiler where the time goes:

```bash
go test -run XXX -bench 'Analyze$/impl=slow' -cpuprofile cpu.out ./stats/
go tool pprof -top -cum cpu.out
```

`-top -cum` sorts by **cumulative** time: the time spent in a function *and everything it calls*. It shows which call paths are expensive:

```text
Type: cpu
Duration: 1.51s, Total samples = 2.04s (134.95%)
      flat  flat%   sum%        cum   cum%
         0     0%     0%      1.35s 66.18%  example.com/logstats/stats.AnalyzeSlow
         0     0%     0%      1.35s 66.18%  example.com/logstats/stats.BenchmarkAnalyze.func1
         0     0%     0%      1.15s 56.37%  regexp.Compile (inline)
         0     0%     0%      1.15s 56.37%  regexp.MustCompile
         0     0%     0%      1.15s 56.37%  regexp.compile
         0     0%     0%      0.69s 33.82%  runtime.systemstack
     0.01s  0.49%  0.49%      0.57s 27.94%  runtime.mallocgc
         0     0%  0.49%      0.45s 22.06%  regexp/syntax.Parse (inline)
     0.03s  1.47%  1.96%      0.45s 22.06%  regexp/syntax.parse
     0.03s  1.47%  3.43%      0.40s 19.61%  runtime.growslice
         0     0%  3.43%      0.39s 19.12%  runtime.gcBgMarkWorker
```

How to read it:

- `AnalyzeSlow` is 66 % of all CPU samples; the rest (`gcBgMarkWorker`, `systemstack`) is mostly the **garbage collector** running on other cores, cleaning up after the 160 MB of garbage. Total samples (2.04 s) exceed the wall-clock duration (1.51 s) because the GC works in parallel.
- **56 % of the time is spent compiling regular expressions.** Not matching them: compiling.
- `flat` is the time in the function's own code; `cum` includes callees. A function with a big `cum` and a small `flat` is a "manager": look at what it calls.

`-list` shows the cost per source line (lines with no samples removed here):

```bash
go tool pprof -list 'stats.AnalyzeSlow$' cpu.out
```

```text
ROUTINE ======================== example.com/logstats/stats.AnalyzeSlow in .../stats/slow.go
         0      1.35s (flat, cum) 66.18% of Total
         .       10ms     30:	for _, line := range strings.Split(string(data), "\n") {
         .      900ms     40:		re := regexp.MustCompile(`^(\S+) (\S+) (\S+) (\d{3}) (\S+)$`)
         .      110ms     41:		m := re.FindStringSubmatch(line)
         .       10ms     50:		d, err := time.ParseDuration(m[5])
         .       10ms     56:		rep.Status[fmt.Sprintf("%cxx", m[4][0])]++
         .      300ms     57:		counts[normalizeSlow(m[3])]++
         .       10ms     62:	rep.P50Ms = percentileSlow(latencies, 50)
```

Line 40 costs 900 ms; matching (line 41) only 110 ms. `normalizeSlow` (line 57) costs 300 ms, also mostly from compiling its own regexp per segment. Other useful views: `go tool pprof -http :8000 cpu.out` opens a web UI with a flame graph (**View → Flame Graph**), and `-peek regexp.MustCompile` shows who calls a function.

**Step 1**, the smallest possible change: move both expressions to package level, so they are compiled once when the program starts.

```go
var (
	lineRE  = regexp.MustCompile(`^(\S+) (\S+) (\S+) (\d{3}) (\S+)$`)
	digitRE = regexp.MustCompile(`^[0-9]+$`)
)
// in the loop:   m := lineRE.FindStringSubmatch(line)
// in normalize:  if digitRE.MatchString(seg) {
```

A `*regexp.Regexp` is safe for concurrent use, so sharing it is fine. Result:

```text
step 0 (slow)          163.0 ms/op   155.7 MiB/op   1,933k allocs/op
step 1 (regexp once)    16.8 ms/op     4.9 MiB/op      69k allocs/op
```

**About 10x faster from moving two lines.** This is typical: the first profile of naive code often shows one silly hot spot. Fix it, then profile again, because the picture has changed.

### Milestone 5: memory profile, step 2: stop allocating per line

Profile step 1 again. CPU first:

```text
      flat  flat%   sum%        cum   cum%
      20ms  1.63%  1.63%     1050ms 85.37%  example.com/logstats/stats.Analyze
     320ms 26.02% 27.64%      630ms 51.22%  regexp.(*Regexp).doOnePass
         0     0% 27.64%      560ms 45.53%  regexp.(*Regexp).FindStringSubmatch
         0     0% 27.64%      210ms 17.07%  example.com/logstats/stats.normalizeStep
     200ms 16.26% 43.90%      200ms 16.26%  regexp/syntax.(*Inst).MatchRunePos
         0     0% 47.15%      110ms  8.94%  example.com/logstats/stats.percentileStep
```

(The step versions were written as `Analyze` with helpers renamed `normalizeStep` and `percentileStep`, so that they could replace `fast.go` one at a time.)

Matching is now half the time. Then the **memory** profile. `-memprofile` records allocation sites; `alloc_space` (bytes allocated, the default for `-top` in a benchmark profile) shows what makes the GC work:

```bash
go test -run XXX -bench 'Analyze$/impl=fast' -memprofile mem.out ./stats/
go tool pprof -sample_index=alloc_space -top -cum mem.out
```

```text
Type: alloc_space
Showing nodes accounting for 250.70MB, 96.40% of 260.05MB total
      flat  flat%   sum%        cum   cum%
   43.82MB 16.85% 16.85%   252.20MB 96.98%  example.com/logstats/stats.Analyze
   45.50MB 17.50% 34.35%    94.01MB 36.15%  regexp.(*Regexp).FindStringSubmatch
   51.79MB 19.91% 54.26%    51.79MB 19.91%  io.ReadAll
   48.50MB 18.65% 72.91%    48.50MB 18.65%  regexp.(*Regexp).doOnePass
   10.50MB  4.04% 76.95%       45MB 17.30%  example.com/logstats/stats.normalizeStep
         0     0% 76.95%    40.32MB 15.51%  strings.Split (inline)
   40.32MB 15.51% 92.46%    40.32MB 15.51%  strings.genSplit
   10.26MB  3.95% 96.40%    10.26MB  3.95%  example.com/logstats/stats.percentileStep
```

The totals are over all benchmark iterations; divide by the iteration count for per-call numbers. The shares are what matter: regexp matching 36 %, `ReadAll` 20 %, `Split` 16 %, normalisation 17 %. Use `-sample_index=alloc_objects` to count allocations instead of bytes (many small objects cost more GC work than a few big ones).

**Step 2** removes each of these costs, keeping `ReadAll` and the lock for now (one change at a time):

| Before | After | Why it is cheaper |
| --- | --- | --- |
| `lineRE.FindStringSubmatch(line)` | `fields(line)`: four `strings.Cut` calls + checks | no regexp engine, and the fields are **substrings** of the line (no copies) |
| `fmt.Sprintf("%cxx", code[0])` as a map key | `var status [10]int; status[code[0]-'0']++` | an array index instead of formatting + a map; the map is built once at the end |
| `normalizeSlow`: `Split`, regexp, `out += seg` | `appendNormalized(pathBuf[:0], path)` writes into a **reused** `[]byte` | one buffer for the whole call instead of new strings per segment |
| `percentileSlow` ×3: copy + sort each time | `slices.Sort(latencies)` once, then `percentile` ×3 | one sort instead of three, no copies |
| `latencies` grows from nil | `make([]float64, 0, 1024)` | fewer `growslice` calls |

The parser must accept *exactly* what the regular expression accepts. That is why the fuzz test exists. `fields` from the final code:

```go
func fields(line string) (ts, method, path, code, dur string, ok bool) {
	var f [5]string
	rest := line
	for i := range 4 {
		var found bool
		f[i], rest, found = strings.Cut(rest, " ")
		if !found {
			return
		}
	}
	f[4] = rest
	for _, s := range f {
		if s == "" || strings.ContainsAny(s, " \t\n\f\r") { // \S excludes exactly these
			return
		}
	}
	c := f[3]
	if len(c) != 3 || !isDigit(c[0]) || !isDigit(c[1]) || !isDigit(c[2]) {
		return
	}
	return f[0], f[1], f[2], f[3], f[4], true
}
```

Edge cases this must match: `\S` in Go's RE2 means "not one of `\t \n \f \r` and space": a vertical tab `\v` or a Unicode space (U+00A0) **is** `\S`. `\d` is ASCII only, so `١٢٣` (Arabic-Indic digits) is not a status code. `strings.Fields` would get both wrong.

```text
step 1 (regexp once)          16.8 ms/op   4.90 MiB/op   68.9k allocs/op
step 2 (no regexp, no copies)  4.31 ms/op   2.01 MiB/op    7.9k allocs/op
```

Another 4x. Allocations dropped by 9x.

### Milestone 6: step 3: stream the input

Profile step 2's memory: `io.ReadAll` is now **48 %** of all bytes allocated, and `strings.Split` another 7 %.

```text
   83.26MB 42.65% 42.65%   189.43MB 97.04%  example.com/logstats/stats.Analyze
   93.37MB 47.83% 90.48%    93.37MB 47.83%  io.ReadAll
   12.81MB  6.56% 97.04%    12.81MB  6.56%  strings.genSplit
```

`ReadAll` is worse than its share suggests: a 32 MiB request body would need 32 MiB for the bytes, 32 MiB for `string(data)`, plus the slice of line headers, **per concurrent request**. Ten clients sending large bodies could use a gigabyte. Streaming bounds memory by the longest line, not the body.

**Step 3** replaces `ReadAll` + `Split` with a `bufio.Scanner`:

```go
sc := bufio.NewScanner(r)
sc.Buffer(make([]byte, 0, 64<<10), MaxLineBytes+2)
for sc.Scan() {
	line := strings.TrimRight(sc.Text(), "\r")
	...
}
if err := sc.Err(); err != nil {
	if errors.Is(err, bufio.ErrTooLong) {
		return Report{}, ErrLineTooLong
	}
	return Report{}, err
}
```

Details that matter:

- **The default `Scanner` limit is 64 KiB per token**, and a longer line makes `Scan` stop with `bufio.ErrTooLong`. Set the limit explicitly with `Buffer`. The `+2` leaves room for a `\r` and for the check `len(line) > MaxLineBytes` to be done by our code, so both implementations reject exactly the same lines.
- `ScanLines` (the default split function) already drops a trailing `\r`; `TrimRight` is kept so the rule is visible and shared with the slow version.
- **Errors from the reader**, such as `http.MaxBytesError` when the body is too large, come out of `sc.Err()`. Never forget to check it: a loop that ends on an error looks exactly like a loop that ends at EOF.

The result shows a **trade-off**:

```text
step 2 (ReadAll)     4.31 ms/op   2.01 MiB/op    7.9k allocs/op
step 3 (Scanner)     4.15 ms/op   1.01 MiB/op   17.9k allocs/op
```

Bytes per call halved and memory is now bounded, but the **number** of allocations doubled: `sc.Text()` returns a new string for every line (the `Scanner` reuses its buffer, so it must copy). Speed is about the same (within noise). We keep it, because bounded memory under concurrency matters more for a server than 10,000 small short-lived allocations, and we will come back to the allocations in milestone 8.

### Milestone 7: parallel benchmark and the mutex profile, step 4: remove the global lock

So far all benchmarks ran one call at a time. A server does not. Run the parallel benchmark, which calls `Analyze` from `GOMAXPROCS` goroutines (4 here):

```text
                       single       parallel (per op, 4 goroutines)
step 3 (still locked)  4.15 ms/op   4.29 ms/op
```

With 4 cores, a parallel benchmark of code that scales should report about a quarter of the single time **per operation**. Step 3 does not improve at all. Something serialises the calls. The **mutex profile** finds it:

```bash
go test -run XXX -bench 'AnalyzeParallel/impl=fast' -mutexprofile mutex.out ./stats/
go tool pprof -top -cum mutex.out
```

```text
Type: delay
Showing nodes accounting for 4.22s, 99.90% of 4.23s total
      flat  flat%   sum%        cum   cum%
         0     0%     0%      4.23s 99.90%  example.com/logstats/stats.Analyze
         0     0%     0%      4.23s 99.90%  example.com/logstats/stats.BenchmarkAnalyzeParallel.func1.1
         0     0%     0%      4.23s 99.90%  testing.(*B).RunParallel.func1
     4.22s 99.90% 99.90%      4.22s 99.90%  sync.(*Mutex).Unlock
```

Two things to know about this profile:

- The mutex profile records **how long other goroutines waited**, and charges it to the goroutine that held the lock, at the moment it **unlocks**. So the cost appears on `Unlock` (here the deferred `slowMu.Unlock()`, which `-list` attributes to the function's `return` line). The **block** profile (`-blockprofile`) shows the same wait from the waiter's side, on `sync.(*Mutex).Lock`: 4.22 s there too.
- 4.22 s of waiting during a benchmark of about 1 s wall clock means that, on average, three goroutines were always waiting.

Why was the lock there at all? Only to protect the package-level counter `slowLines++`. A classic: one shared counter, protected by a lock held for the whole function, turns a parallel server into a serial one.

**Step 4**: delete the lock and the second counter; count lines in a local variable and add them to the atomic metric **once per call**:

```go
var lines int64 // local: no sharing, no lock
for sc.Scan() {
	...
	lines++
}
LinesProcessed.Add(lines) // one atomic add per request, not per line
```

Even an atomic add per line would cost: every core writes the same cache line, which bounces between cores ("cache-line contention"). One add per request is free in comparison.

```text
                       single       parallel
step 3 (locked)        4.15 ms/op   4.29 ms/op
step 4 (no lock)       4.34 ms/op   1.67 ms/op
```

Single-call speed is unchanged (within noise), but parallel throughput is **2.6x** higher. Why not 4x? The machine has 4 cores and the garbage collector, the benchmark framework and the rest of the system share them. `TestConcurrentUse` under `-race` proves the version without the lock is still correct.

### Milestone 8: allocations per line, step 5: map keys from bytes

The CPU profile no longer has one big hot spot, so look at **object counts**. The memory profile of step 4, by objects:

```bash
go tool pprof -sample_index=alloc_objects -top mem.out
```

```text
      flat  flat%   sum%        cum   cum%
   1810530 64.99% 64.99%    1810530 64.99%  bufio.(*Scanner).Text (inline)
    930229 33.39% 98.39%    2740759 98.39%  example.com/logstats/stats.Analyze
     43690  1.57%   100%      43690  1.57%  time.Time.Format
```

`sc.Text()` is one string per line (expected, see milestone 6). But `Analyze` itself still allocates about one object per line, and `-list` points at one line:

```go
counts[string(pathBuf)]++
```

The Go compiler has an optimisation for `m[string(b)]` where `b` is a `[]byte`: the **lookup** uses the bytes directly, without allocating a string. But `m[k]++` is a **read-modify-write**: it is compiled as a map *assignment*, and an assignment must store a real string key, so the conversion allocates every time, even when the key already exists. You can see it with `testing.AllocsPerRun`:

```go
package main

import (
	"fmt"
	"testing"
)

func main() {
	key := []byte("/api/users/:id")

	ints := map[string]int{"/api/users/:id": 1}
	ptrs := map[string]*int{"/api/users/:id": new(1)} // Go 1.26+

	lookup := testing.AllocsPerRun(1000, func() {
		_ = ints[string(key)] // read only
	})
	incr := testing.AllocsPerRun(1000, func() {
		ints[string(key)]++ // read-modify-write
	})
	viaPtr := testing.AllocsPerRun(1000, func() {
		if n := ptrs[string(key)]; n != nil {
			*n++
		} else {
			ptrs[string(key)] = new(1)
		}
	})
	fmt.Println("m[string(b)]          allocs:", lookup)
	fmt.Println("m[string(b)]++        allocs:", incr)
	fmt.Println("*ptrs[string(b)]++    allocs:", viaPtr)
	fmt.Println(ints["/api/users/:id"], *ptrs["/api/users/:id"])
}
```

Output:

```text
m[string(b)]          allocs: 0
m[string(b)]++        allocs: 1
*ptrs[string(b)]++    allocs: 0
1002 1002
```

(`AllocsPerRun` runs the function once more as a warm-up, hence 1 + 1001 = 1002.)

**Step 5**: store `*int` values. The common case (a path seen before) is a pure lookup, which does not allocate; only a **new** path allocates its key and its counter, and there are only a few dozen distinct paths. `new(1)` allocates an `int` with the value 1: **new with an expression needs Go 1.26** (before: `n := 1; counts[k] = &n`). At the end, the pointer map is converted to a plain `map[string]int` for `topPaths`.

```text
                         single       parallel     allocs/op   B/op
step 4 (counts[k]++)     4.34 ms/op   1.67 ms/op   17.9k       1.01 MiB
step 5 (pointer values)  3.85 ms/op   1.32 ms/op   10.0k        915 KiB
```

Allocations per call dropped from 17.9k to 10.0k: now **one per line** (the `sc.Text()` copy) plus a few. The serial time moved within noise (this machine measured 3.85-4.93 ms across sessions), but the parallel benchmark, where the garbage collector competes with the work for the same cores, improved by about 20 %. Fewer allocations usually show up first under load.

This is the final `Analyze`:

`stats/fast.go`:

```go
package stats

import (
	"bufio"
	"errors"
	"io"
	"slices"
	"strings"
	"time"
)

// Analyze reads log lines from r and returns the report with the topN most
// requested paths. It is safe for concurrent use.
func Analyze(r io.Reader, topN int) (Report, error) {
	sc := bufio.NewScanner(r) // stream: never hold the whole body in memory
	sc.Buffer(make([]byte, 0, 64<<10), MaxLineBytes+2)

	var (
		rep       Report
		status    [10]int                     // index = first digit of the status code
		counts    = make(map[string]*int, 64) // pointer values: see below
		latencies = make([]float64, 0, 1024)
		pathBuf   []byte // reused for every normalised path
		lines     int64
	)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if len(line) > MaxLineBytes {
			return Report{}, ErrLineTooLong
		}
		if isBlank(line) {
			continue
		}
		lines++
		ts, _, path, code, dur, ok := fields(line)
		if !ok {
			rep.Invalid++
			continue
		}
		if _, err := time.Parse(time.RFC3339, ts); err != nil {
			rep.Invalid++
			continue
		}
		d, err := time.ParseDuration(dur)
		if err != nil || d < 0 {
			rep.Invalid++
			continue
		}
		rep.Requests++
		status[code[0]-'0']++
		pathBuf = appendNormalized(pathBuf[:0], path)
		// A map lookup with string(bytes) as the key does not allocate;
		// m[string(b)]++ does (it is an assignment). So: look up, and
		// allocate a key only for a path seen for the first time.
		if n := counts[string(pathBuf)]; n != nil {
			*n++
		} else {
			counts[string(pathBuf)] = new(1) // Go 1.26+: new with a value
		}
		latencies = append(latencies, float64(d)/float64(time.Millisecond))
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return Report{}, ErrLineTooLong
		}
		return Report{}, err
	}
	LinesProcessed.Add(lines) // one atomic add per request, not per line

	rep.Status = make(map[string]int)
	for digit, n := range status {
		if n > 0 {
			rep.Status[string(rune('0'+digit))+"xx"] = n
		}
	}
	plain := make(map[string]int, len(counts))
	for p, n := range counts {
		plain[p] = *n
	}
	rep.TopPaths = topPaths(plain, topN)
	slices.Sort(latencies) // sort once for all three percentiles
	rep.P50Ms = percentile(latencies, 50)
	rep.P95Ms = percentile(latencies, 95)
	rep.P99Ms = percentile(latencies, 99)
	return rep, nil
}

// fields splits a line into exactly five non-empty fields separated by
// single spaces, with the same rules as the regular expression
// ^(\S+) (\S+) (\S+) (\d{3}) (\S+)$ used by AnalyzeSlow.
func fields(line string) (ts, method, path, code, dur string, ok bool) {
	var f [5]string
	rest := line
	for i := range 4 {
		var found bool
		f[i], rest, found = strings.Cut(rest, " ")
		if !found {
			return
		}
	}
	f[4] = rest
	for _, s := range f {
		if s == "" || strings.ContainsAny(s, " \t\n\f\r") {
			return
		}
	}
	c := f[3]
	if len(c) != 3 || !isDigit(c[0]) || !isDigit(c[1]) || !isDigit(c[2]) {
		return
	}
	return f[0], f[1], f[2], f[3], f[4], true
}

// appendNormalized appends the normalised form of path to dst: the query is
// dropped, empty segments are skipped, all-digit segments become ":id".
func appendNormalized(dst []byte, path string) []byte {
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	start := len(dst)
	for path != "" {
		var seg string
		seg, path, _ = strings.Cut(path, "/")
		if seg == "" {
			continue
		}
		dst = append(dst, '/')
		if allDigits(seg) {
			dst = append(dst, ":id"...)
		} else {
			dst = append(dst, seg...)
		}
	}
	if len(dst) == start {
		dst = append(dst, '/')
	}
	return dst
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return s != ""
}
```

And the overall comparison, serial benchmark, 6 runs each (`benchstat -col /impl`, which compares sub-benchmarks of one file):

```text
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
          │      slow      │                fast                │
          │     sec/op     │   sec/op     vs base               │
Analyze-4   164.002m ± 12%   3.845m ± 7%  -97.66% (p=0.002 n=6)

          │     slow      │                  fast                   │
          │      B/s      │      B/s        vs base                 │
Analyze-4   2.837Mi ± 11%   121.021Mi ± 7%  +4165.55% (p=0.002 n=6)

          │      slow       │                fast                 │
          │      B/op       │     B/op      vs base               │
Analyze-4   159467.5Ki ± 0%   915.2Ki ± 0%  -99.43% (p=0.002 n=6)

          │     slow      │                fast                │
          │   allocs/op   │  allocs/op   vs base               │
Analyze-4   1933.43k ± 0%   10.04k ± 0%  -99.48% (p=0.002 n=6)
```

**42x faster serially, 174x less memory, 193x fewer allocations**, and more than 100x faster under parallel load. Every step, summarised:

| Step | Change | Found with | Serial | Parallel | allocs/op | B/op |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | the original | | 163.0 ms | 185.0 ms | 1,933k | 155.7 MiB |
| 1 | compile regexps once | CPU profile | 16.8 ms | 16.6 ms | 68.9k | 4.9 MiB |
| 2 | no regexp, no `Sprintf`, reused buffer, one sort | CPU + `alloc_space` | 4.31 ms | 5.55 ms | 7.88k | 2.01 MiB |
| 3 | stream with `bufio.Scanner` | `alloc_space` | 4.15 ms | 4.29 ms | 17.86k | 1.01 MiB |
| 4 | remove the global lock | parallel benchmark + mutex profile | 4.34 ms | 1.67 ms | 17.86k | 1.01 MiB |
| 5 | pointer map values (`new(1)`) | `alloc_objects` | 3.85 ms | 1.32 ms | 10.04k | 915 KiB |

Run the checks after the last step (the fuzz seeds are run as normal test cases by `go test`):

```text
$ go vet ./...
$ go test -race ./stats/
ok  	example.com/logstats/stats	2.443s
```

### Milestone 9: the service, live profiling and a load test

The HTTP layer takes either implementation:

`server/server.go`:

```go
// Package server exposes the log analysis over HTTP.
//
//	POST /analyze?top=5   body: log lines   → 200 JSON stats.Report
//	GET  /healthz                            → 200 "ok"
package server

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/logstats/stats"
)

// MaxBodyBytes limits the size of one request body.
const MaxBodyBytes = 32 << 20

// AnalyzeFunc is stats.Analyze or stats.AnalyzeSlow.
type AnalyzeFunc func(r io.Reader, topN int) (stats.Report, error)

// New returns the service's handler.
func New(analyze AnalyzeFunc, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /analyze", func(w http.ResponseWriter, r *http.Request) {
		top := 5
		if s := r.URL.Query().Get("top"); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 100 {
				http.Error(w, "top must be 1-100", http.StatusBadRequest)
				return
			}
			top = n
		}
		body := http.MaxBytesReader(w, r.Body, MaxBodyBytes)
		rep, err := analyze(body, top)
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		case errors.Is(err, stats.ErrLineTooLong):
			http.Error(w, "line too long", http.StatusBadRequest)
			return
		case err != nil:
			logger.Error("analyze", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rep)
	})
	return mux
}
```

`server/server_test.go`:

```go
package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/logstats/stats"
)

func TestAnalyzeEndpoint(t *testing.T) {
	srv := httptest.NewServer(New(stats.Analyze, slog.New(slog.DiscardHandler)))
	defer srv.Close()

	body := "2026-12-14T10:00:00Z GET /api/users/1 200 10ms\n2026-12-14T10:00:01Z GET /api/users/2 404 30ms\n"
	resp, err := http.Post(srv.URL+"/analyze?top=1", "text/plain", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var rep stats.Report
	if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || rep.Requests != 2 || rep.TopPaths[0] != (stats.PathCount{Path: "/api/users/:id", Count: 2}) || rep.P95Ms != 30 {
		t.Errorf("status %d, report %+v", resp.StatusCode, rep)
	}
}

func TestErrors(t *testing.T) {
	srv := httptest.NewServer(New(stats.Analyze, slog.New(slog.DiscardHandler)))
	defer srv.Close()
	tests := []struct {
		method, path, body string
		code               int
	}{
		{"GET", "/analyze", "", http.StatusMethodNotAllowed},
		{"POST", "/analyze?top=0", "", http.StatusBadRequest},
		{"POST", "/analyze?top=x", "", http.StatusBadRequest},
		{"POST", "/analyze", strings.Repeat("x", stats.MaxLineBytes+10), http.StatusBadRequest},
		{"POST", "/analyze", strings.Repeat("a b c 200 1ms\n", MaxBodyBytes/14+1), http.StatusRequestEntityTooLarge},
		{"GET", "/healthz", "", http.StatusOK},
	}
	for _, tt := range tests {
		req, _ := http.NewRequest(tt.method, srv.URL+tt.path, strings.NewReader(tt.body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tt.code {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.path, resp.StatusCode, tt.code)
		}
	}
}
```

- `http.MaxBytesReader` limits the body; the error it returns comes out of `sc.Err()` in `Analyze` and is turned into **413**. `errors.As` with `*http.MaxBytesError` is the reliable test.
- `ErrLineTooLong` becomes **400**: it is the client's fault.

The command. Note the **two servers**: the API on `-addr`, and `net/http/pprof` on `-debug-addr`, which defaults to `127.0.0.1:6060`:

`cmd/logstatsd/main.go`:

```go
// Logstatsd serves the log analysis API.
//
// Usage:
//
//	logstatsd [-addr :8080] [-impl fast|slow] [-debug-addr 127.0.0.1:6060]
//
// The debug address serves net/http/pprof. It listens on localhost only by
// default: profiles reveal internals and must never be public.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/ handlers on http.DefaultServeMux
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/logstats/server"
	"example.com/logstats/stats"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("logstatsd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", ":8080", "API listen address")
	impl := fs.String("impl", "fast", "implementation: fast or slow")
	debugAddr := fs.String("debug-addr", "127.0.0.1:6060", "pprof listen address (empty: off)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	analyze := server.AnalyzeFunc(stats.Analyze)
	switch *impl {
	case "fast":
	case "slow":
		analyze = stats.AnalyzeSlow
	default:
		fmt.Fprintf(stderr, "logstatsd: unknown -impl %q\n", *impl)
		return 2
	}
	logger := slog.New(slog.NewTextHandler(stdout, nil))

	if *debugAddr != "" {
		dbg := &http.Server{Addr: *debugAddr, Handler: http.DefaultServeMux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if err := dbg.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("debug server", "err", err)
			}
		}()
		defer dbg.Close()
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(analyze, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      time.Minute,
		IdleTimeout:       2 * time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("listening", "addr", *addr, "impl", *impl, "debug", *debugAddr)

	select {
	case err := <-errc:
		fmt.Fprintln(stderr, "logstatsd:", err)
		return 1
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintln(stderr, "logstatsd: shutdown:", err)
		return 1
	}
	logger.Info("shut down")
	return 0
}
```

`cmd/logstatsd/main_test.go`:

```go
package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunStartsAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan int)
	go func() { done <- run(ctx, []string{"-addr", "127.0.0.1:0", "-debug-addr", ""}, &out, &errOut) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	if code := <-done; code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "shut down") {
		t.Errorf("output: %s", out.String())
	}
}

func TestBadImpl(t *testing.T) {
	var errOut bytes.Buffer
	if code := run(context.Background(), []string{"-impl", "turbo"}, &bytes.Buffer{}, &errOut); code != 2 {
		t.Errorf("exit %d", code)
	}
}
```

> **Never expose pprof publicly.** Importing `net/http/pprof` registers `/debug/pprof/` on `http.DefaultServeMux`. If the public server also used `DefaultServeMux` (for example `http.ListenAndServe(":8080", nil)`), anyone could download your heap (which contains request data and secrets), your command line, and could start 30-second CPU profiles to slow you down. Here the API has its own `ServeMux` and pprof listens on localhost only. To profile production, reach it through an SSH tunnel or an authenticated internal network.

The load generator: `-c` clients send `-lines` generated lines each, in a loop, for `-d`:

`cmd/loadgen/main.go`:

```go
// Loadgen sends analysis requests to logstatsd from many goroutines and
// reports throughput and latency.
//
// Usage:
//
//	loadgen [-url http://127.0.0.1:8080/analyze] [-c 8] [-d 10s] [-lines 10000]
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/logstats/stats"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:8080/analyze", "endpoint")
	conc := flag.Int("c", 8, "concurrent clients")
	dur := flag.Duration("d", 10*time.Second, "test duration")
	lines := flag.Int("lines", 10_000, "log lines per request")
	flag.Parse()

	body := stats.Generate(*lines, 42)
	ctx, cancel := context.WithTimeout(context.Background(), *dur)
	defer cancel()
	client := &http.Client{Timeout: time.Minute}

	var (
		mu        sync.Mutex
		latencies []time.Duration
		errors    int
		wg        sync.WaitGroup
	)
	start := time.Now()
	for range *conc {
		wg.Go(func() {
			for ctx.Err() == nil {
				t0 := time.Now()
				req, _ := http.NewRequestWithContext(ctx, "POST", *url, strings.NewReader(body))
				resp, err := client.Do(req)
				ok := err == nil && resp.StatusCode == http.StatusOK
				if err == nil {
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}
				if ctx.Err() != nil {
					return // the request was cut off by the end of the test
				}
				mu.Lock()
				if ok {
					latencies = append(latencies, time.Since(t0))
				} else {
					errors++
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)

	if len(latencies) == 0 {
		fmt.Fprintln(os.Stderr, "loadgen: no successful requests; errors:", errors)
		os.Exit(1)
	}
	slices.Sort(latencies)
	pct := func(p float64) time.Duration { return latencies[int(p/100*float64(len(latencies)-1))] }
	mb := float64(len(body)*len(latencies)) / (1 << 20)
	fmt.Printf("requests: %d ok, %d errors in %v\n", len(latencies), errors, elapsed.Round(time.Millisecond))
	fmt.Printf("throughput: %.1f req/s, %.1f MiB/s\n", float64(len(latencies))/elapsed.Seconds(), mb/elapsed.Seconds())
	fmt.Printf("latency: p50 %v  p90 %v  p99 %v  max %v\n",
		pct(50).Round(time.Microsecond), pct(90).Round(time.Microsecond),
		pct(99).Round(time.Microsecond), latencies[len(latencies)-1].Round(time.Microsecond))
}
```

```text
$ go vet ./...
$ go test -race ./server/ ./cmd/...
ok  	example.com/logstats/server	3.314s
?   	example.com/logstats/cmd/loadgen	[no test files]
ok  	example.com/logstats/cmd/logstatsd	1.112s
```

A sample request:

```text
$ go run ./cmd/logstatsd -addr 127.0.0.1:8080 &
time=2026-12-14T17:43:41.101Z level=INFO msg=listening addr=127.0.0.1:8080 impl=fast debug=127.0.0.1:6060
$ printf '2026-12-14T10:00:00Z GET /api/users/42 200 10ms\nbad\n2026-12-14T10:00:01Z GET /api/users/7?x=1 404 30ms\n' |
    curl -s --data-binary @- 'http://127.0.0.1:8080/analyze?top=3'
{"requests":2,"invalid":1,"status":{"2xx":1,"4xx":1},"top_paths":[{"path":"/api/users/:id","count":2}],"p50_ms":10,"p95_ms":30,"p99_ms":30}
```

(Use `--data-binary`, not `-d`: `curl -d` strips newlines, which would turn the whole body into one line.)

**The live comparison.** Start the server with `-impl slow`, run the load generator, then do the same with `-impl fast`. Both ran on the same 4-core machine as the load generator, with 8 clients for 10 seconds and 10,000 lines (about 650 KB) per request:

```bash
go build -o logstatsd ./cmd/logstatsd && go build -o loadgen ./cmd/loadgen
./logstatsd -addr 127.0.0.1:8080 -impl slow &
./loadgen -c 8 -d 10s
```

| `-impl` | Requests OK | Throughput | p50 | p90 | p99 | max |
| --- | --- | --- | --- | --- | --- | --- |
| slow | 49 | 4.9 req/s (2.3 MiB/s) | 1.597 s | 1.725 s | 1.729 s | 1.734 s |
| fast | 4,704 | 470.2 req/s (218.8 MiB/s) | 15.5 ms | 27.1 ms | 40.5 ms | 69.5 ms |

**96x more requests per second, and the median latency is 100x lower.** Under load the gap is larger than in the serial benchmark (42x), because the slow version also serialises on its lock and spends its spare cores on garbage collection, while 8 clients queue for one lock.

**Profiling the live server.** While the load generator runs, take a 5-second CPU profile over HTTP:

```bash
go tool pprof -top 'http://127.0.0.1:6060/debug/pprof/profile?seconds=5'
```

For the fast version (shortened):

```text
Type: cpu
Duration: 5s, Total samples = 15210ms (304.05%)
      flat  flat%   sum%        cum   cum%
    2110ms 13.87% 13.87%     2110ms 13.87%  indexbytebody
    1140ms  7.50% 21.37%     3000ms 19.72%  strings.IndexAny
    1000ms  6.57% 27.94%     1280ms  8.42%  slices.partitionOrdered[go.shape.float64]
     430ms  2.83% 40.57%     4740ms 31.16%  example.com/logstats/stats.fields
     430ms  2.83% 43.39%     1160ms  7.63%  time.ParseDuration
     390ms  2.56% 51.35%     2060ms 13.54%  internal/stringslite.Cut
```

"304 %" means three cores were busy: the service now scales. The remaining time is spread out over the real work: splitting fields (31 %, most of it `ContainsAny`), sorting latencies (8 %), parsing durations (8 %). There is no single obvious hot spot left, which is a good sign that you are near the point of diminishing returns. Other live endpoints:

| URL (under `/debug/pprof/`) | What you get |
| --- | --- |
| `profile?seconds=N` | CPU profile |
| `heap` | live heap (`inuse_space`) and allocations since start (`alloc_space`) |
| `allocs` | the same data as `heap`, with `alloc_space` as the default view |
| `goroutine?debug=2` | the stack of every goroutine, as text: the first thing to look at when a service hangs |
| `mutex`, `block` | contention, only after `runtime.SetMutexProfileFraction` / `runtime.SetBlockProfileRate` |
| `trace?seconds=N` | an execution trace for `go tool trace` (scheduler, GC, network waits) |
| `goroutineleak` | goroutines blocked forever on unreachable channels (**Go 1.27+**) |

### Milestone 10: profile-guided optimisation (PGO), measured honestly

PGO (Go 1.21+) feeds a CPU profile to the compiler, which then inlines and lays out the hot paths more aggressively. The workflow:

```bash
# 1. Collect a representative CPU profile (from production, or a realistic benchmark).
go test -run XXX -bench '^BenchmarkAnalyze$/impl=fast' -benchtime 3s -cpuprofile cpu.pprof ./stats/
# 2. Compare without and with the profile.
go test -run XXX -bench '^BenchmarkAnalyze$/impl=fast' -count 8 -pgo=off ./stats/ > nopgo.txt
go test -run XXX -bench '^BenchmarkAnalyze$/impl=fast' -count 8 -pgo=cpu.pprof ./stats/ > pgo.txt
benchstat nopgo.txt pgo.txt
```

The real result on this machine:

```text
                    │ /tmp/nopgo.txt │         /tmp/pgo.txt          │
                    │     sec/op     │    sec/op     vs base         │
Analyze/impl=fast-4     3.903m ± 12%   4.433m ± 14%  ~ (p=0.105 n=8)
```

**`~` means no statistically significant difference.** For this code PGO does not help measurably: the remaining time is in the standard library's assembly (`indexbytebody`), sorting and parsing, which inlining cannot improve much. The Go team reports typical gains of 2-14 % for large programs with many hot calls through interfaces and small functions. That is the honest lesson: try it, because it is cheap, and **believe benchstat, not hope**.

For a real service, the normal set-up is: collect a CPU profile from production with `/debug/pprof/profile?seconds=30`, save it as `default.pgo` in the **main package's directory** (`cmd/logstatsd/default.pgo`), and commit it. `go build` uses `default.pgo` automatically (`-pgo=auto` is the default since Go 1.21). Refresh it now and then; a stale profile does no harm, it just helps less.

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| Empty body, only blank lines | `requests: 0`, empty `status` and `top_paths`, percentiles 0 |
| `\r\n` line endings, last line without `\n` | handled the same as `\n` |
| Tabs, double spaces, Unicode spaces, `\v` between fields | same result as the regexp (`\S` semantics), checked by fuzzing |
| Status `99`, `1000`, `2x0`, Unicode digits | invalid |
| Invalid time (`T99:00`), negative duration, `12` without a unit | invalid |
| `//a//b/`, `/?q=1`, `/users/007` | `/a/b`, `/`, `/users/:id` |
| Many paths with the same count | ordered by path, so results are deterministic |
| Line longer than 64 KiB | `ErrLineTooLong` → 400 (same limit in both versions) |
| Body larger than 32 MiB | `MaxBytesError` from the reader, through `sc.Err()` → 413 |
| `top` missing / `0` / `101` / `abc` | default 5 / 400 / 400 / 400 |
| Many concurrent requests | no shared state except one atomic counter (`-race` clean) |
| pprof | separate listener, localhost only by default, `-debug-addr ""` disables it |
| Shutdown | `Shutdown` waits up to 10 s for in-flight requests |

### Stretch goals

1. **The next 20 %.** The last live profile says `strings.ContainsAny` is about 20 % of the time. Replace it with a single loop over the bytes that checks the five whitespace characters (and still match the regexp exactly: the fuzz test will tell you). Measure with benchstat.
2. **Zero allocations per line.** Use `sc.Bytes()` instead of `sc.Text()` and parse from `[]byte`. Hint: `time.Parse` and `time.ParseDuration` take strings, so you need either a conversion that the compiler can prove does not escape, or your own small parsers (check that they accept exactly the same inputs; `ParseDuration` accepts `1h2m3.5s`, `.5s`, `+1s`, `µs` and `us`).
3. **Faster percentiles.** Sorting 10,000 floats is now 8 %. Use a selection algorithm (quickselect) for the three ranks, or a fixed histogram of latency buckets if approximate percentiles are acceptable. Change the spec deliberately and document it.
4. **Execution trace.** Capture `go test -trace trace.out` for the parallel benchmark and open it with `go tool trace trace.out`. Find the GC pauses and see how many goroutines run at once in step 3 versus step 5.
5. **Flight recorder (Go 1.25+).** Use `runtime/trace.FlightRecorder` to keep the last few seconds of trace in memory, and write it to a file when a request takes longer than 200 ms. This is how you catch rare slow requests in production.
6. **GC tuning.** Run the load test with `GOGC=200` and `GOMEMLIMIT=256MiB`. How do throughput and memory change? When would you set them, and when is reducing allocations the better fix?
7. **Streaming JSON input.** Add `POST /analyze` with `Content-Type: application/x-ndjson`, one JSON object per line, decoded with `encoding/json/v2` or `jsontext.Decoder` (Go 1.27+). Benchmark it against the text format.
8. **Continuous benchmarking.** Add a CI job that runs the benchmarks on every pull request, compares them with the main branch using benchstat, and fails when `sec/op` grows by more than 10 % with p < 0.05.

---

## Summary

| Project | What it taught | Key techniques |
| --- | --- | --- |
| Key-value store with a WAL | making acknowledged data survive crashes | append-only log, CRC-32C framing, `fsync` policies, torn-tail recovery, atomic snapshot (temp + fsync + rename + dir fsync), `RWMutex`, fuzzing the decoder |
| Interpreter for a tiny language | turning text into behaviour, safely | lexer, Pratt parser with error recovery, AST, tree-walking evaluator, environments and closures, step/depth/size/output limits, `context` cancellation |
| Profile and optimise a slow service | measuring before changing | `b.Loop`, `benchstat`, CPU / heap / mutex / block profiles, live pprof, differential fuzzing, streaming, lock removal, allocation analysis, PGO |

Common threads:

- **Correctness first, then proof.** Each project has tests that pin behaviour (crash scenarios, golden programs, slow == fast) before anything clever is done.
- **Fuzz what parses untrusted input.** The WAL decoder, the Tiny parser and interpreter, and the log parser are all fuzzed.
- **Every resource has a limit.** Line lengths, body sizes, nesting depth, steps, output, idle time.
- **Small `cmd`, testable `run`.** Logic lives in packages; `main` only wires flags, signals and I/O.

## You are ready to move on when

- [ ] You can explain why a write is durable only after `fsync`, and why a rename also needs the directory to be synced.
- [ ] You can design a record format that detects corruption and recovers from a torn write.
- [ ] You can write a lexer and a recursive-descent (Pratt) parser for a small grammar, with useful error messages.
- [ ] You can implement closures with environments, and explain why an interpreter needs limits before it runs untrusted code.
- [ ] You can write a benchmark that represents real work and compare two versions with `benchstat`, including what `~` means.
- [ ] You can read `pprof -top -cum` and `-list` output, and choose between CPU, `alloc_space`, `alloc_objects`, mutex and block profiles.
- [ ] You can profile a running service safely, without exposing pprof to the internet.
- [ ] You can say when to stop optimising.

---

[← 10.security](../10.security/README.md) | [↑ 03.pro](../README.md)
