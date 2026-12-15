# Performance

> **Level:** Advanced · **Lessons:** 11 · Part of [03.pro](../README.md)

## Goal

Profiling, tracing and optimising Go programs.

Fast Go code is not written by guessing. It is the result of a loop: **measure, find the hot spot, change one thing, measure again**. This topic teaches every step of that loop with the tools that ship with Go: benchmarks and `benchstat` to measure, CPU, memory, block, mutex and goroutine-leak profiles to find where time and memory go, execution traces and the flight recorder to see what goroutines were doing, and then the fixes themselves: fewer allocations, inlining, bounds-check elimination, profile-guided optimisation, cache-friendly data layouts and SIMD. It ends with continuous profiling, which keeps this loop running in production.

> All examples target **Go 1.27** (the current stable release, tested with go1.27.5 on linux/amd64, 4 CPUs) and were run to confirm the output shown. **Benchmark numbers, profile percentages, sample counts, addresses and build IDs differ on every machine and on every run**: compare the *shape* of the results (which function is on top, which version is faster), not the exact numbers. Features newer than Go 1.21 are marked with their version; the big ones are `b.Loop` (Go 1.24), the trace flight recorder (Go 1.25), the flame-graph default in `pprof -http` (Go 1.26), and the `goroutineleak` profile and the portable `simd` package (Go 1.27).

## Contents

- [The rules of optimisation](#the-rules-of-optimisation)
- [1. Measure first with benchstat](#1-measure-first-with-benchstat)
  - [1.1 Why one benchmark run proves nothing](#11-why-one-benchmark-run-proves-nothing)
  - [1.2 A quick benchmark refresher](#12-a-quick-benchmark-refresher)
  - [1.3 The A/B workflow](#13-the-ab-workflow)
  - [1.4 Reading benchstat output](#14-reading-benchstat-output)
  - [1.5 Noise is real: run an A/A test](#15-noise-is-real-run-an-aa-test)
  - [1.6 Comparing more than two versions, and grouping by key](#16-comparing-more-than-two-versions-and-grouping-by-key)
  - [1.7 Making benchmarks trustworthy](#17-making-benchmarks-trustworthy)
  - [1.8 Useful benchmark tools and flags](#18-useful-benchmark-tools-and-flags)
  - [1.9 Benchmarking in CI](#19-benchmarking-in-ci)
  - [1.10 Common mistakes](#110-common-mistakes)
  - [1.11 Practice](#111-practice)
- [2. CPU profiling](#2-cpu-profiling)
  - [2.1 What a CPU profile is](#21-what-a-cpu-profile-is)
  - [2.2 Three ways to get a CPU profile](#22-three-ways-to-get-a-cpu-profile)
  - [2.3 A slow program to profile](#23-a-slow-program-to-profile)
  - [2.4 Profiling a benchmark](#24-profiling-a-benchmark)
  - [2.5 Reading the table: flat vs cum](#25-reading-the-table-flat-vs-cum)
  - [2.6 `list`, `peek` and other text commands](#26-list-peek-and-other-text-commands)
  - [2.7 The web UI and flame graphs](#27-the-web-ui-and-flame-graphs)
  - [2.8 Fix, then measure](#28-fix-then-measure)
  - [2.9 Profiling a whole program with `runtime/pprof`, and labels](#29-profiling-a-whole-program-with-runtimepprof-and-labels)
  - [2.10 Comparing two profiles](#210-comparing-two-profiles)
  - [2.11 CPU profiling edge cases](#211-cpu-profiling-edge-cases)
  - [2.12 Practice](#212-practice)
- [3. Memory profiling](#3-memory-profiling)
  - [3.1 Two questions about memory](#31-two-questions-about-memory)
  - [3.2 How the heap profile works](#32-how-the-heap-profile-works)
  - [3.3 Allocation profile of a benchmark](#33-allocation-profile-of-a-benchmark)
  - [3.4 Finding memory that stays alive](#34-finding-memory-that-stays-alive)
  - [3.5 Watching a heap grow: compare two profiles](#35-watching-a-heap-grow-compare-two-profiles)
  - [3.6 The goroutine and goroutineleak profiles](#36-the-goroutine-and-goroutineleak-profiles)
  - [3.7 Numbers without a profile: MemStats, runtime/metrics, gctrace](#37-numbers-without-a-profile-memstats-runtimemetrics-gctrace)
  - [3.8 Memory profiling edge cases](#38-memory-profiling-edge-cases)
  - [3.9 Practice](#39-practice)
- [4. Block and mutex profiles](#4-block-and-mutex-profiles)
  - [4.1 Time spent waiting](#41-time-spent-waiting)
  - [4.2 Turning them on](#42-turning-them-on)
  - [4.3 Example: one lock for everything](#43-example-one-lock-for-everything)
  - [4.4 Reading the profiles](#44-reading-the-profiles)
  - [4.5 Did sharding help?](#45-did-sharding-help)
  - [4.6 Edge cases](#46-edge-cases)
  - [4.7 Practice](#47-practice)
- [5. Execution tracing and the flight recorder](#5-execution-tracing-and-the-flight-recorder) (Go 1.25+)
  - [5.1 Profiles vs traces](#51-profiles-vs-traces)
  - [5.2 Getting a trace](#52-getting-a-trace)
  - [5.3 A traced program with tasks, regions and logs](#53-a-traced-program-with-tasks-regions-and-logs)
  - [5.4 What `go tool trace` shows](#54-what-go-tool-trace-shows)
  - [5.5 What to look for in a trace](#55-what-to-look-for-in-a-trace)
  - [5.6 The flight recorder (Go 1.25+)](#56-the-flight-recorder-go-125)
  - [5.7 Reading traces programmatically](#57-reading-traces-programmatically)
  - [5.8 Tracing edge cases](#58-tracing-edge-cases)
  - [5.9 Practice](#59-practice)
- [6. Reducing allocations](#6-reducing-allocations)
  - [6.1 Why allocations cost time](#61-why-allocations-cost-time)
  - [6.2 Seeing what escapes: `-gcflags=-m`](#62-seeing-what-escapes--gcflags-m)
  - [6.3 Measuring, not guessing: `testing.AllocsPerRun`](#63-measuring-not-guessing-testingallocsperrun)
  - [6.4 The techniques](#64-the-techniques)
  - [6.5 `sync.Pool`](#65-syncpool)
  - [6.6 Reducing GC work without reducing allocations](#66-reducing-gc-work-without-reducing-allocations)
  - [6.7 Edge cases and warnings](#67-edge-cases-and-warnings)
  - [6.8 Practice](#68-practice)
- [7. Inlining and bounds checks](#7-inlining-and-bounds-checks)
  - [7.1 Inlining](#71-inlining)
  - [7.2 What prevents inlining](#72-what-prevents-inlining)
  - [7.3 Helping the inliner (and when not to)](#73-helping-the-inliner-and-when-not-to)
  - [7.4 Bounds checks](#74-bounds-checks)
  - [7.5 Did it matter?](#75-did-it-matter)
  - [7.6 Other compiler diagnostics](#76-other-compiler-diagnostics)
  - [7.7 Practice](#77-practice)
- [8. Profile guided optimisation](#8-profile-guided-optimisation)
  - [8.1 The idea](#81-the-idea)
  - [8.2 The workflow](#82-the-workflow)
  - [8.3 Example](#83-example)
  - [8.4 Measuring the gain](#84-measuring-the-gain)
  - [8.5 Practical questions](#85-practical-questions)
  - [8.6 Merging and checking profiles](#86-merging-and-checking-profiles)
  - [8.7 Pitfalls](#87-pitfalls)
  - [8.8 Practice](#88-practice)
- [9. Cache-friendly code](#9-cache-friendly-code)
  - [9.1 Memory is slow, caches are fast](#91-memory-is-slow-caches-are-fast)
  - [9.2 Four experiments](#92-four-experiments)
  - [9.3 Row-major vs column-major (2.5× slower)](#93-row-major-vs-column-major-25-slower)
  - [9.4 Array of structs vs struct of arrays (AoS vs SoA)](#94-array-of-structs-vs-struct-of-arrays-aos-vs-soa)
  - [9.5 Pointer chasing: linked list vs slice (~100× slower)](#95-pointer-chasing-linked-list-vs-slice-100-slower)
  - [9.6 False sharing (14× slower)](#96-false-sharing-14-slower)
  - [9.7 Struct layout and size](#97-struct-layout-and-size)
  - [9.8 Other cache-friendly habits](#98-other-cache-friendly-habits)
  - [9.9 Practice](#99-practice)
- [10. SIMD](#10-simd) (Go 1.26+)
  - [10.1 What SIMD is](#101-what-simd-is)
  - [10.2 SIMD in Go: the options](#102-simd-in-go-the-options)
  - [10.3 Example: a dot product three ways](#103-example-a-dot-product-three-ways)
  - [10.4 How the code works](#104-how-the-code-works)
  - [10.5 Floating-point results differ slightly](#105-floating-point-results-differ-slightly)
  - [10.6 Build setup and portability](#106-build-setup-and-portability)
  - [10.7 When SIMD is worth it](#107-when-simd-is-worth-it)
  - [10.8 Practice](#108-practice)
- [11. Continuous profiling](#11-continuous-profiling)
  - [11.1 Why profile all the time](#111-why-profile-all-the-time)
  - [11.2 Exposing profiles safely with `net/http/pprof`](#112-exposing-profiles-safely-with-nethttppprof)
  - [11.3 A tiny continuous profiler](#113-a-tiny-continuous-profiler)
  - [11.4 Making profiles useful](#114-making-profiles-useful)
  - [11.5 Edge cases](#115-edge-cases)
  - [11.6 Practice](#116-practice)
- [12. Quick reference](#12-quick-reference)
- [13. Common mistakes and gotchas](#13-common-mistakes-and-gotchas)
- [14. Summary](#14-summary)
- [15. Practice questions](#15-practice-questions)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

All examples live in one module, `example.com/perf`, with one folder per example. Commands are run from the module root. Section 8 uses a second small module, `example.com/pgo`, so that its profile does not affect the other examples.

```text
perf/
├── go.mod              module example.com/perf (go 1.27)
├── csv/                section 1: JoinInts, a benchmark to compare
├── wordfreq/           sections 2-3: a slow word counter to profile
├── cmd/wordfreq/       section 2: profiling a program with runtime/pprof and labels
├── cmd/leak/           section 3: a heap profile finds retained memory
├── cmd/goleak/         section 3: the goroutineleak profile
├── hits/               section 4: mutex contention and sharding
├── cmd/tracedemo/      section 5: execution trace with tasks and regions
├── cmd/flight/         section 5: the flight recorder
├── escape/, cmd/allocs/, pool/   section 6
├── inl/, bce/          section 7
├── cache/              section 9
├── vec/                section 10: SIMD dot product
└── cmd/server/, cmd/collector/   section 11
```

You need `benchstat` for several sections. Install it once (or run it with `go run golang.org/x/perf/cmd/benchstat@latest`):

```bash
go install golang.org/x/perf/cmd/benchstat@latest
```

Before you start, make sure you are comfortable with [benchmarks and `b.Loop`](../../02.advanced/07.advanced-testing/README.md#7-benchmarks-and-bloop). The memory sections build on [escape analysis](../02.memory/README.md) and [the garbage collector](../03.garbage-collector/README.md), and the scheduler views in the trace are explained in [the scheduler topic](../04.scheduler/README.md).

### The rules of optimisation

Keep these in mind for the whole topic:

1. **Make it correct first.** A fast wrong answer is worthless. Have tests before you optimise, and run them after every change.
2. **Only optimise what matters.** Most code is not hot. A 10× speed-up of a function that takes 1% of the time saves less than 1%. (This is [Amdahl's law](https://en.wikipedia.org/wiki/Amdahl%27s_law).)
3. **Measure, do not guess.** Intuition about performance is wrong surprisingly often, even for experts. Profiles tell you *where*; benchmarks tell you *how much*.
4. **Change one thing at a time**, and measure after each change, so you know which change helped.
5. **Prefer algorithmic wins.** Going from O(n²) to O(n log n), or doing less work, beats any micro-optimisation.
6. **Keep the code readable.** Every trick in sections 6-10 has a maintenance cost. Use it only where a profile proves it pays.

```text
           ┌──────────────────────────────────────────────┐
           │                                              │
           v                                              │
  1. benchmark (baseline) ──> 2. profile ──> 3. change one thing
                                                          │
  5. keep it or revert <── 4. benchmark again + benchstat ┘
```

---

## 1. Measure first with benchstat

### 1.1 Why one benchmark run proves nothing

A benchmark measures time on a real computer. Other programs, the operating system, CPU frequency scaling, temperature, cache state and the garbage collector all change the result a little on every run. If you run a benchmark once before and once after a change and see "5% faster", that 5% may be pure noise.

The fix is statistics: run each benchmark **many times** (`-count`), then let [`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) compute the median, the spread, and whether the difference between two sets of runs is statistically significant.

### 1.2 A quick benchmark refresher

A benchmark is a function `BenchmarkXxx(b *testing.B)` in a `_test.go` file. Since Go 1.24 the loop is written `for b.Loop() { ... }` (see [02.advanced section 7](../../02.advanced/07.advanced-testing/README.md#7-benchmarks-and-bloop) for the full story).

Here is a function to speed up. `JoinInts` turns `[]int{1, 2, 3}` into `"1,2,3"`. The first version is the "obvious" one:

```go
// csv/join.go (old version)
package csv

import "fmt"

// JoinInts turns []int{1, 2, 3} into "1,2,3".
func JoinInts(nums []int) string {
	s := ""
	for i, n := range nums {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%d", n)
	}
	return s
}
```

A test and a benchmark with two input sizes, as sub-benchmarks named `n=10` and `n=1000`:

```go
// csv/join_test.go
package csv

import (
	"fmt"
	"testing"
)

func TestJoinInts(t *testing.T) {
	if got := JoinInts([]int{1, -2, 30}); got != "1,-2,30" {
		t.Fatalf("got %q", got)
	}
	if got := JoinInts(nil); got != "" {
		t.Fatalf("got %q", got)
	}
}

func BenchmarkJoinInts(b *testing.B) {
	for _, n := range []int{10, 1000} {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i * 7919
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				JoinInts(nums)
			}
		})
	}
}
```

Naming sub-benchmarks `key=value` matters: `benchstat` understands those names and can group by them (section 1.6).

### 1.3 The A/B workflow

1. Run the benchmark many times on the **old** code and save the output.
2. Change the code. Run the tests.
3. Run the benchmark the same way on the **new** code and save the output.
4. Compare with `benchstat`.

```bash
go test -run '^$' -bench . -count 10 -benchtime 200ms ./csv > old.txt
# ... change the code ...
go test ./csv
go test -run '^$' -bench . -count 10 -benchtime 200ms ./csv > new.txt
benchstat old.txt new.txt
```

- `-run '^$'` runs no tests (no test name matches the empty regexp), so only benchmarks run.
- `-count 10` runs each benchmark 10 times. Use at least 6; 10 or more is better. `benchstat` warns when there are too few samples.
- `-benchtime 200ms` makes each of the 10 runs last about 200 ms instead of the default 1 s, to keep the total time short. You can also give an iteration count: `-benchtime 1000x`.

The new version builds the result in one `[]byte` with `strconv.AppendInt`:

```go
// csv/join.go (new version)
package csv

import "strconv"

// JoinInts turns []int{1, 2, 3} into "1,2,3".
func JoinInts(nums []int) string {
	buf := make([]byte, 0, len(nums)*8) // guess: ~8 bytes per number
	for i, n := range nums {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(n), 10)
	}
	return string(buf)
}
```

Raw output of one run looks like this (first lines of `old.txt`):

```text
goos: linux
goarch: amd64
pkg: example.com/perf/csv
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkJoinInts/n=10-4         	  133802	      1588 ns/op	     728 B/op	      36 allocs/op
BenchmarkJoinInts/n=10-4         	  181950	      1579 ns/op	     728 B/op	      36 allocs/op
BenchmarkJoinInts/n=10-4         	  158383	      1581 ns/op	     728 B/op	      36 allocs/op
BenchmarkJoinInts/n=10-4         	  172132	      1399 ns/op	     728 B/op	      36 allocs/op
```

The `-4` suffix is `GOMAXPROCS` (4 CPUs). The columns are: iterations run, time per iteration, bytes allocated per iteration, allocations per iteration. Even in these four lines, the time varies from 1399 to 1588 ns: that is the noise.

`benchstat old.txt new.txt`:

```text
goos: linux
goarch: amd64
pkg: example.com/perf/csv
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
                  │    old.txt     │               new.txt               │
                  │     sec/op     │   sec/op     vs base                │
JoinInts/n=10-4      1537.5n ±  9%   180.9n ± 7%  -88.23% (p=0.000 n=10)
JoinInts/n=1000-4   2984.25µ ± 10%   16.45µ ± 5%  -99.45% (p=0.000 n=10)
geomean               67.74µ         1.725µ       -97.45%

                  │    old.txt     │               new.txt                │
                  │      B/op      │     B/op      vs base                │
JoinInts/n=10-4         728.0 ± 0%     144.0 ± 0%  -80.22% (p=0.000 n=10)
JoinInts/n=1000-4   8083.39Ki ± 0%   16.00Ki ± 0%  -99.80% (p=0.000 n=10)
geomean               75.81Ki        1.500Ki       -98.02%

                  │    old.txt    │              new.txt               │
                  │   allocs/op   │ allocs/op   vs base                │
JoinInts/n=10-4       36.000 ± 0%   2.000 ± 0%  -94.44% (p=0.000 n=10)
JoinInts/n=1000-4   4005.000 ± 0%   2.000 ± 0%  -99.95% (p=0.000 n=10)
geomean                379.7        2.000       -99.47%
```

### 1.4 Reading benchstat output

| Part | Meaning |
| --- | --- |
| `1537.5n` | The **median** of the 10 runs (`n` = nanoseconds, `µ` = microseconds, `m` = milliseconds). The median ignores a few outliers better than the mean. |
| `± 9%` | The **confidence interval**: with 95% confidence, the true median is within ±9% of this value. Large values (over ~5-10%) mean a noisy machine: trust small differences less. |
| `-88.23%` | The change from the first column (the **base**) to this column. Negative is better for time and memory. |
| `p=0.000` | The **p-value** of a Mann-Whitney U test: the probability of seeing a difference this large if the code had not changed at all. Below `0.05` (the default `-alpha`), benchstat reports the change. |
| `~` | The difference is **not significant**: it could be noise. Treat it as "no change". |
| `n=10` | How many samples were used from each side. |
| `geomean` | The geometric mean over all rows: a one-number summary when you have many benchmarks. |
| `B/op`, `allocs/op` | Memory tables, present when you used `-benchmem` or `b.ReportAllocs()`. These are usually exactly stable (`± 0%`). |

Why is the new version so much faster? The old one allocated a new string on every `+=` (strings are immutable, so `s += x` copies all of `s`), which makes it O(n²) in the length, and `fmt.Sprintf` has to parse the format string and box `n` into an interface. The new version makes **2 allocations** whatever the size: the buffer and the final `string(buf)` copy.

### 1.5 Noise is real: run an A/A test

To see how noisy your machine is, compare the **same code** against itself. Here `new.txt` and `new2.txt` were produced by the same code, one minute apart:

```bash
benchstat -filter '.unit:sec/op' new.txt new2.txt
```

```text
goos: linux
goarch: amd64
pkg: example.com/perf/csv
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
                  │   new.txt   │              new2.txt              │
                  │   sec/op    │   sec/op     vs base               │
JoinInts/n=10-4     180.9n ± 7%   177.5n ± 6%       ~ (p=0.171 n=10)
JoinInts/n=1000-4   16.45µ ± 5%   17.48µ ± 4%  +6.30% (p=0.004 n=10)
geomean             1.725µ        1.762µ       +2.13%
```

The first row is `~`, as expected. The second row claims a **significant 6% slowdown on identical code**. That is not a bug in benchstat: the machine was simply busier during the second run (this example ran on a shared cloud VM). Lessons:

- A p-value says "unlikely to be random **if the runs were taken under the same conditions**". It cannot detect that the conditions changed between the two runs.
- Treat small differences (a few percent) with suspicion, especially with large `±`.
- To reduce this effect, **interleave** runs: run old, new, old, new... and concatenate the files, or use a tool that alternates them for you.

### 1.6 Comparing more than two versions, and grouping by key

`benchstat` accepts any number of files; each becomes a column, compared against the first. You can also put several implementations in **one** benchmark with `key=value` names and let benchstat turn a key into columns with `-col`:

```go
b.Run("impl=new", func(b *testing.B) { ... })
b.Run("impl=pooled", func(b *testing.B) { ... })
```

```bash
benchstat -col /impl results.txt
```

You will see this in section 6.5. The most useful flags:

| Flag | Example | Effect |
| --- | --- | --- |
| `-col` | `-col /impl` | Make one column per value of the `impl` key (instead of per file) |
| `-row` | `-row /n` | Make one row per value of `n` |
| `-filter` | `-filter '.name:JoinInts /n:1000'` | Use only matching benchmarks; `.unit:sec/op` selects one table |
| `-ignore` | `-ignore goos,goarch` | Treat results that differ in these config keys as the same |
| `-alpha` | `-alpha 0.01` | Require a stricter significance level |
| `-format csv` | | Machine-readable output for spreadsheets or CI |

Keys starting with `.` are built in: `.name` (benchmark name), `.fullname` (name with sub-benchmark parts), `.file` (input file), `.unit`. Keys starting with `/` are sub-benchmark name parts (`/n`, `/impl`). Plain keys such as `goos` or `cpu` come from the `key: value` header lines.

### 1.7 Making benchmarks trustworthy

| Problem | What happens | Fix |
| --- | --- | --- |
| The compiler deletes the work | Sub-nanosecond results | `b.Loop` keeps calls in the loop alive (Go 1.24+); with old `b.N` loops, store results in a package variable |
| Constant inputs | The compiler folds the whole computation | Build inputs outside the loop from non-constant data |
| Setup inside the timed loop | You measure setup, not the code | With `b.Loop`, anything before the loop is not timed. With `b.N`, call `b.ResetTimer()` after setup |
| `b.StopTimer`/`b.StartTimer` in every iteration | Very expensive calls; distort results | Restructure: prepare all inputs before the loop |
| Unrealistic data | You optimise for a case users never hit | Use real sizes and shapes; add several sizes as sub-benchmarks |
| Too few runs | `benchstat` cannot tell noise from change | `-count 10` or more |
| Noisy machine | Large `±`, flaky conclusions | Close other programs, plug in laptops, avoid shared VMs for final numbers, run A/A tests |
| Benchmarks with `-race` or `-cover` | Much slower, different code | Never publish such numbers |
| Changing CPU count | Results depend on `GOMAXPROCS` | Use `-cpu 1,4` to measure deliberately |
| Comparing across Go versions or machines | Different compiler, different hardware | Compare only runs from the same toolchain and machine, unless that is the point |

### 1.8 Useful benchmark tools and flags

| Tool | Use |
| --- | --- |
| `b.ReportAllocs()` or `-benchmem` | Add `B/op` and `allocs/op` columns |
| `b.SetBytes(n)` | Adds a `MB/s` column: throughput for `n` bytes processed per iteration (used in section 10) |
| `b.ReportMetric(v, "unit/op")` | Report your own metric, such as `items/op` or `hits/op`; benchstat compares it like any other |
| `b.RunParallel(func(pb *testing.PB){ for pb.Next() {...} })` | Run the body from many goroutines; for contention benchmarks (section 4) |
| `-cpu 1,2,4` | Run every benchmark with each `GOMAXPROCS` value |
| `-benchtime 2s` / `-benchtime 500x` | Run for a duration / an exact number of iterations |
| `-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`, `-trace` | Write profiles while benchmarking (sections 2-5) |
| `testing.AllocsPerRun(n, f)` | Allocation count in a normal test, so CI can **fail** when someone adds an allocation to a hot path |

An allocation guard in a test:

```go
func TestJoinIntsAllocs(t *testing.T) {
	nums := []int{1, 2, 3}
	if n := testing.AllocsPerRun(100, func() { JoinInts(nums) }); n > 2 {
		t.Errorf("JoinInts allocates %v times, want <= 2", n)
	}
}
```

(Since Go 1.25, `AllocsPerRun` panics if parallel tests are running at the same time: it reads a process-wide allocation counter, so other tests' allocations would make the result wrong.)

### 1.9 Benchmarking in CI

- Allocation counts are stable, so `AllocsPerRun` tests and `allocs/op` checks make good CI gates.
- Time is noisy on shared CI machines. Teams that track time in CI run benchmarks on dedicated hardware, keep a history, and alert only on large, repeated regressions.
- Save benchmark output as a build artifact so anyone can compare it later with `benchstat`.

### 1.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Comparing one run with one run | `-count 10` and `benchstat` |
| Optimising without a profile | Profile first (section 2); optimise the top of the profile |
| Believing a "significant" 3% change on a noisy machine | Re-run, interleave, run an A/A test |
| Benchmarking with tiny unrealistic inputs | Several realistic sizes as `key=value` sub-benchmarks |
| Forgetting to re-run the tests after optimising | `go test` before every benchmark run |
| Reporting `ns/op` without `allocs/op` | `b.ReportAllocs()`: allocations explain much of the time |

### 1.11 Practice

1. Write `Repeat(s string, n int) string` three ways (`+=`, `strings.Builder`, `strings.Builder` with `Grow`). Benchmark with sizes `n=1,10,1000` as sub-benchmarks and compare all three with one `benchstat -col /impl` call.
2. Run an A/A test on your own machine. How large is the `±` for a 50 ns benchmark? For a 5 ms one?
3. Use `b.ReportMetric` to report `words/op` for a word counter, and check that benchstat compares it.
4. Write an `AllocsPerRun` test that fails if `JoinInts` makes more than 2 allocations. Break it on purpose and watch it fail.

---

## 2. CPU profiling

### 2.1 What a CPU profile is

A **CPU profile** answers "where does my program spend CPU time?". The Go runtime asks the operating system to interrupt the program **100 times per second** of CPU time (a `SIGPROF` signal on Unix). At each interrupt it records the **stack** of the goroutine that was running: which function, called by which function, and so on. After a while, functions that use a lot of CPU appear in many samples.

Key facts:

- It is a **sampling** profiler: low overhead (a few percent), so it is safe to use in production, but short functions that run rarely may not appear at all.
- Each sample is worth 10 ms of CPU time. A 1-second profile of a single busy goroutine has about 100 samples. Profile long enough to get **thousands** of samples for a reliable picture.
- It measures **CPU time**, not wall-clock time. A goroutine waiting on the network, a lock, a channel or `time.Sleep` uses no CPU and does not appear. For waiting, use the block and mutex profiles (section 4) or a trace (section 5).
- With several busy goroutines, the total CPU time can be higher than the wall-clock duration (you will see `Total samples = 4.02s` in a `3.48s` profile on 4 CPUs).

### 2.2 Three ways to get a CPU profile

| Where | How |
| --- | --- |
| A benchmark or test | `go test -run '^$' -bench . -cpuprofile cpu.out ./pkg` |
| Your own program | `pprof.StartCPUProfile(w)` ... `pprof.StopCPUProfile()` from `runtime/pprof` |
| A running server | Import `net/http/pprof` and fetch `/debug/pprof/profile?seconds=30` (section 11) |

All three produce the same file format (gzipped protocol buffers), which you read with `go tool pprof`.

### 2.3 A slow program to profile

This package counts the most common words in a text. It has a performance bug that is easy to miss in code review:

```go
// wordfreq/wordfreq.go
// Package wordfreq counts how often each word appears in a text.
package wordfreq

import (
	"regexp"
	"sort"
	"strings"
)

type Pair struct {
	Word  string
	Count int
}

// Top returns the n most frequent words.
func Top(text string, n int) []Pair {
	counts := map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		for _, w := range words(line) {
			counts[strings.ToLower(w)]++
		}
	}
	pairs := make([]Pair, 0, len(counts))
	for w, c := range counts {
		pairs = append(pairs, Pair{w, c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Count != pairs[j].Count {
			return pairs[i].Count > pairs[j].Count
		}
		return pairs[i].Word < pairs[j].Word
	})
	if len(pairs) > n {
		pairs = pairs[:n]
	}
	return pairs
}

func words(line string) []string {
	re := regexp.MustCompile(`[A-Za-z']+`) // BUG: compiled on every call
	return re.FindAllString(line, -1)
}
```

```go
// wordfreq/wordfreq_test.go
package wordfreq

import (
	"strings"
	"testing"
)

var text = strings.Repeat("The quick brown fox jumps over the lazy dog.\nIt's a dog's life, the fox said.\n", 2000)

func TestTop(t *testing.T) {
	got := Top(text, 2)
	if got[0] != (Pair{"the", 6000}) || got[1] != (Pair{"fox", 4000}) {
		t.Fatalf("got %v", got)
	}
}

func BenchmarkTop(b *testing.B) {
	for b.Loop() {
		Top(text, 10)
	}
}
```

### 2.4 Profiling a benchmark

```bash
go test -run '^$' -bench Top -benchtime 3s -cpuprofile cpu.out ./wordfreq
```

```text
BenchmarkTop-4   	     330	  10522629 ns/op
```

Two files appear in the current directory: `cpu.out` (the profile) and `wordfreq.test` (the compiled test binary, kept because a profile was requested). Now open the profile. The text commands are best for learning; the web UI (2.7) is best for real work.

```bash
go tool pprof -top -cum -nodecount 14 wordfreq.test cpu.out
```

```text
Showing top 14 nodes out of 133
      flat  flat%   sum%        cum   cum%
         0     0%     0%      3.32s 82.59%  testing.(*B).run1.func1
         0     0%     0%      3.32s 82.59%  testing.(*B).runN
         0     0%     0%      3.31s 82.34%  example.com/perf/wordfreq.BenchmarkTop
     0.02s   0.5%   0.5%      3.31s 82.34%  example.com/perf/wordfreq.Top
         0     0%   0.5%      2.99s 74.38%  example.com/perf/wordfreq.words
         0     0%   0.5%      1.91s 47.51%  regexp.(*Regexp).FindAllString
         0     0%   0.5%      1.91s 47.51%  regexp.(*Regexp).allString.func1 (inline)
     0.05s  1.24%  1.74%      1.91s 47.51%  regexp.(*Regexp).matches.func1 (inline)
         0     0%  1.74%      1.91s 47.51%  slices.AppendSeq[go.shape.[]go.shape.string,go.shape.string] (inline)
         0     0%  1.74%      1.91s 47.51%  slices.Collect[go.shape.string] (inline)
     0.02s   0.5%  2.24%      1.53s 38.06%  regexp.(*Regexp).find
     0.11s  2.74%  4.98%      1.51s 37.56%  regexp.(*Regexp).backtrack
     0.01s  0.25%  5.22%      1.08s 26.87%  regexp.Compile (inline)
         0     0%  5.22%      1.08s 26.87%  regexp.MustCompile
```

### 2.5 Reading the table: flat vs cum

| Column | Meaning |
| --- | --- |
| `flat` | Time spent **in this function's own code** (the function was at the top of the stack) |
| `flat%` | `flat` as a percentage of all samples |
| `sum%` | Running total of `flat%` down the list |
| `cum` | Time spent in this function **plus everything it called** (it was anywhere on the stack) |
| `cum%` | `cum` as a percentage of all samples |
| `(inline)` | The function was inlined into its caller; pprof still shows it as a separate frame |

- **High `flat`**: this function's own code is expensive (a tight loop, hashing, copying).
- **High `cum`, low `flat`**: this function is expensive because of **what it calls**. Follow the calls down.
- `-top` sorts by `flat` (where the CPU actually burns). `-top -cum` sorts by `cum` (which high-level operation is expensive). Read both.

The table above tells a clear story: `words` takes 74% of all CPU. Inside it, `regexp.MustCompile` takes 27%, **compiling the same regular expression again for every line**, and matching takes 47%.

Why does `BenchmarkTop` show only 82%? The other 18% is the runtime working in the background (mostly the garbage collector, cleaning up after all those allocations), which runs on other goroutines and so is not under `BenchmarkTop` on the stack.

### 2.6 `list`, `peek` and other text commands

`-list regexp` shows source lines with their cost. It is the fastest way to find the expensive **line**:

```bash
go tool pprof -list 'wordfreq.words' wordfreq.test cpu.out
```

```text
Total: 4.02s
ROUTINE ======================== example.com/perf/wordfreq.words in /tmp/perf/wordfreq/wordfreq.go
         0      2.99s (flat, cum) 74.38% of Total
         .          .     39:func words(line string) []string {
         .      1.08s     40:	re := regexp.MustCompile(`[A-Za-z']+`) // BUG: compiled on every call
         .      1.91s     41:	return re.FindAllString(line, -1)
         .          .     42:}
```

`-peek regexp` shows who calls a function (above the line) and what it calls (below):

```bash
go tool pprof -peek 'regexp.MustCompile$' wordfreq.test cpu.out
```

```text
----------------------------------------------------------+-------------
      flat  flat%   sum%        cum   cum%   calls calls% + context 	 	 
----------------------------------------------------------+-------------
                                             1.08s   100% |   example.com/perf/wordfreq.words
         0     0%     0%      1.08s 26.87%                | regexp.MustCompile
                                             1.08s   100% |   regexp.Compile (inline)
----------------------------------------------------------+-------------
```

Without a `-command` flag, `go tool pprof cpu.out` opens an **interactive shell**. These are the commands you will use most:

| Command | Does |
| --- | --- |
| `top`, `top20`, `top -cum` | The table above |
| `list Func` | Annotated source of functions matching the regexp `Func` |
| `peek Func` | Callers and callees of matching functions |
| `disasm Func` | Annotated assembly (find the exact hot instruction) |
| `web` | Call graph in a browser (needs Graphviz installed) |
| `traces` | Every sampled stack, one by one |
| `tags` | Show profile labels (2.9) |
| `focus=Func` / `ignore=Func` | Keep only / drop samples whose stack contains `Func` |
| `hide=Func` / `show=Func` | Hide / show matching frames, keeping the samples |
| `granularity=lines` | Aggregate per source line instead of per function |
| `help` | All commands and options |

The same options work as flags: `go tool pprof -top -focus=words cpu.out`.

> **Binary or no binary?** Since Go 1.9 profiles include symbol names, so `go tool pprof cpu.out` works without the binary. Passing the binary (`wordfreq.test cpu.out`) is still needed for `disasm` and helps with `list` when the profile came from another machine.

### 2.7 The web UI and flame graphs

```bash
go tool pprof -http=:8081 cpu.out
```

This opens a browser with every view in one place. Since **Go 1.26 it opens on the flame graph** (before, it opened on the call graph, which is now under *View → Graph*).

How to read a **flame graph**:

```text
  ┌────────────────────────────────────────────────────────────────┐
  │ testing.(*B).runN                                              │  <- callers at the top
  ├────────────────────────────────────────────────────────────────┤
  │ wordfreq.Top                                                   │
  ├───────────────────────────────────────────────────────┬────────┤
  │ wordfreq.words                                        │ ToLower│
  ├──────────────────┬────────────────────────────────────┤        │
  │ regexp.MustCompile│ regexp.(*Regexp).FindAllString    │        │  <- callees below
  └──────────────────┴────────────────────────────────────┴────────┘
   width = share of CPU time        (left-to-right order means nothing)
```

- Each box is a function. **Width** is its `cum` time. A box's children (below it in pprof's UI) are what it called.
- Look for **wide boxes**, then look for what makes them wide.
- Colours and horizontal order carry no meaning. Click a box to zoom in; use the search box to highlight a function everywhere it appears.

Other views in the *View* menu: **Top** (the table), **Graph** (boxes and arrows; box size is `flat`, arrow thickness is time flowing through that call), **Peek**, **Source** (the `list` output for everything), and **Disassemble**.

> `-http=:8081` with only a port listens on **localhost** only. Since Go 1.27, `go tool trace -http` behaves the same way. To listen on all interfaces, write the address: `-http=0.0.0.0:8081`.

### 2.8 Fix, then measure

The profile pointed at `regexp.MustCompile` on every line. Version 1 compiles the expression once, at package level:

```go
var wordRE = regexp.MustCompile(`[A-Za-z']+`) // compiled once

func words(line string) []string {
	return wordRE.FindAllString(line, -1)
}
```

Profiling version 1 would show that matching is still the biggest cost, plus `strings.Split` and `strings.ToLower` allocations. Version 2 removes the regexp, the `Split` and most of the `ToLower` calls with a hand-written scanner, and uses `slices.SortFunc`:

```go
// Package wordfreq counts how often each word appears in a text.
package wordfreq

import (
	"cmp"
	"slices"
	"strings"
)

type Pair struct {
	Word  string
	Count int
}

// Top returns the n most frequent words.
func Top(text string, n int) []Pair {
	counts := map[string]int{}
	start := -1
	for i := 0; i <= len(text); i++ {
		if i < len(text) && isWordByte(text[i]) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			counts[lower(text[start:i])]++
			start = -1
		}
	}
	pairs := make([]Pair, 0, len(counts))
	for w, c := range counts {
		pairs = append(pairs, Pair{w, c})
	}
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Word, b.Word))
	})
	if len(pairs) > n {
		pairs = pairs[:n]
	}
	return pairs
}

func isWordByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '\''
}

// lower returns s unchanged (no allocation) when it is already lower case.
func lower(s string) string {
	for i := 0; i < len(s); i++ {
		if 'A' <= s[i] && s[i] <= 'Z' {
			return strings.ToLower(s)
		}
	}
	return s
}
```

The same test passes for all three versions. Comparing them (`-count 10 -benchmem`, one file per version):

```bash
benchstat wf_v0.txt wf_v1.txt wf_v2.txt
```

```text
      │  wf_v0.txt   │               wf_v1.txt               │              wf_v2.txt              │
      │    sec/op    │    sec/op      vs base                │   sec/op     vs base                │
Top-4   8811.4µ ± 9%   5632.3µ ± 11%  -36.08% (p=0.000 n=10)   646.7µ ± 5%  -92.66% (p=0.000 n=10)

      │   wf_v0.txt    │               wf_v1.txt                │              wf_v2.txt               │
      │      B/op      │      B/op       vs base                │     B/op      vs base                │
Top-4   5227.00Ki ± 0%   1606.56Ki ± 0%  -69.26% (p=0.000 n=10)   32.01Ki ± 0%  -99.39% (p=0.000 n=10)

      │  wf_v0.txt   │              wf_v1.txt               │              wf_v2.txt              │
      │  allocs/op   │  allocs/op    vs base                │  allocs/op   vs base                │
Top-4   74.028k ± 0%   26.010k ± 0%  -64.86% (p=0.000 n=10)   4.004k ± 0%  -94.59% (p=0.000 n=10)
```

A one-line fix gave 36%; rethinking the hot loop gave 13×. The remaining 4,004 allocations are `strings.ToLower` for the 4,000 capitalised words ("The" and "It's") in the input: the next profile would show exactly that.

> The regexp was not "slow": Go's `regexp` package guarantees linear time and is a fine default. The lesson is to **measure** before deciding, and that compiling a pattern belongs outside hot paths.

### 2.9 Profiling a whole program with `runtime/pprof`, and labels

For a command-line program, start the profiler at the beginning of `main` and stop it at the end:

```go
// cmd/wordfreq/main.go
// Command wordfreq prints the most common words of a generated text
// and can write a CPU profile.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"strings"

	"example.com/perf/wordfreq"
)

func main() {
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	flag.Parse()

	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close() // runs after StopCPUProfile (defers run in reverse order)
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile() // flushes the profile; do not skip it with os.Exit
	}

	small := strings.Repeat("the cat sat on the mat\n", 20_000)
	large := strings.Repeat("The quick brown fox jumps over the lazy dog.\n", 200_000)

	// Labels tag every sample taken while the function runs.
	ctx := context.Background()
	pprof.Do(ctx, pprof.Labels("input", "small"), func(context.Context) {
		fmt.Println(wordfreq.Top(small, 1))
	})
	pprof.Do(ctx, pprof.Labels("input", "large"), func(context.Context) {
		fmt.Println(wordfreq.Top(large, 1))
	})
}
```

```bash
go build -o bin/wordfreq ./cmd/wordfreq
./bin/wordfreq -cpuprofile cpu_main.out
go tool pprof -tags cpu_main.out
```

```text
[{the 40000}]
[{the 400000}]
 input: Total 560ms of 690ms (81.16%)
        520ms (75.36%): large
         40ms ( 5.80%): small
```

**Profile labels** (`pprof.Do`, `pprof.Labels`, `pprof.SetGoroutineLabels`) attach key/value pairs to every sample taken while the function runs, **including in goroutines started from inside it** (they inherit the labels). In a server, label by endpoint, tenant or job type; then filter:

```bash
go tool pprof -top -nodecount 5 -tagfocus input=small ./bin/wordfreq cpu_main.out
```

```text
Showing nodes accounting for 40ms, 5.80% of 690ms total
Showing top 5 nodes out of 31
      flat  flat%   sum%        cum   cum%
      10ms  1.45%  1.45%       20ms  2.90%  regexp.(*Regexp).tryBacktrack
      10ms  1.45%  2.90%       10ms  1.45%  regexp.(*bitState).shouldVisit (inline)
      10ms  1.45%  4.35%       10ms  1.45%  runtime.(*mspan).moveInlineMarks
      10ms  1.45%  5.80%       10ms  1.45%  strings.ToLower
         0     0%  5.80%       40ms  5.80%  example.com/perf/wordfreq.Top
```

`-tagfocus`, `-tagignore`, `-tagshow` and `-taghide` work like `focus`/`ignore` but on labels.

> Since Go 1.27, goroutine labels also appear in the header line of **panic tracebacks** for modules with `go 1.27` or later in `go.mod`. Do not put secrets in labels. You can turn this off with `GODEBUG=tracebacklabels=0`.

### 2.10 Comparing two profiles

To see what changed between two versions, subtract one profile from another:

```bash
go tool pprof -top -diff_base old_cpu.out new_cpu.out
```

Positive values grew in the new profile, negative values shrank. `-diff_base` is for comparing two different runs of the same thing. Use `-base` instead when the second profile **contains** the first (for example, two cumulative heap profiles from the same process, taken minutes apart): it subtracts to show only what happened in between.

### 2.11 CPU profiling edge cases

| Situation | What to know |
| --- | --- |
| Short programs (well under 1 s) | Too few samples. Loop the work, or use a benchmark with a longer `-benchtime`. |
| Only one CPU profile at a time | `StartCPUProfile` returns an error if a profile is already running (including one started by `net/http/pprof`). |
| `os.Exit` or `log.Fatal` | Deferred `StopCPUProfile` does not run, so the file is empty or truncated. Stop the profile before exiting. |
| Changing the rate | `runtime.SetCPUProfileRate(hz)` must be called **before** `StartCPUProfile`, and `StartCPUProfile` then prints a warning that the rate is already set. The default of 100 Hz is right for almost everyone. |
| Inlined functions | Shown as separate frames marked `(inline)`, with their own source lines. |
| Generic functions | Appear with GC-shape names such as `slices.Collect[go.shape.string]`. |
| cgo / C code | Shown as `runtime.cgocall`; C frames need extra setup (`runtime.SetCgoTraceback`). |
| `runtime.futex`, `runtime.madvise`, `runtime.mallocgc`, `gcBgMarkWorker` at the top | Time spent in the runtime: usually a sign of lock contention (futex), memory return to the OS (madvise) or garbage collection (malloc and GC). Look at memory (section 3) and contention (section 4). |
| Container CPU limits | The profile counts CPU time actually used; throttling by the container shows up as wall-clock time, not in the profile. A trace (section 5) shows it. |

### 2.12 Practice

1. Profile `wordfreq` version 1 and find the next biggest cost. Does it match the explanation in 2.8?
2. Write a program that sorts 10 million random integers three ways (`sort.Ints`, `slices.Sort`, a bubble sort on a small part). Profile it and read `top`, `top -cum` and the flame graph. Which view answers "which sort is slowest?" fastest?
3. Add `pprof.Do` labels to a worker pool with two job types and use `-tagfocus` to show each type's profile.
4. Take two profiles of the word counter (v0 and v2) and compare them with `-diff_base`. Which functions disappeared?

---

## 3. Memory profiling

### 3.1 Two questions about memory

Memory problems come in two kinds, and they need different views of the same profile:

| Question | Problem it finds | Profile view |
| --- | --- | --- |
| "Who **allocates** the most?" | Too much garbage: the garbage collector runs often and steals CPU; every allocation costs time | `alloc_space`, `alloc_objects` (everything allocated since the program started) |
| "Who **holds** the most memory right now?" | High memory use, leaks, out-of-memory kills | `inuse_space`, `inuse_objects` (live objects as of the last GC) |

In Go, allocating is cheap but not free, and every byte allocated must later be found and freed by the garbage collector (see [the garbage collector topic](../03.garbage-collector/README.md)). Fewer allocations usually means less CPU time, which is why the CPU profile in section 2 showed GC work.

### 3.2 How the heap profile works

- The runtime records a **sample** of allocations: on average one sample per `runtime.MemProfileRate` bytes allocated (default **512 KiB**). Each sample records the stack that allocated it and is scaled up, so the totals are estimates, not exact counts.
- Because it is sampled, it is cheap enough to leave on in production. That is why `heap` and `allocs` profiles are always available.
- To record **every** allocation (for tests, never production), set `runtime.MemProfileRate = 1` as the first line of `main`, or run `go test -memprofilerate=1`. Change the rate only once, as early as possible.
- The **in-use** numbers are as of the **most recently completed garbage collection**. Objects allocated since then are not yet counted. Call `runtime.GC()` before writing a heap profile if you want an up-to-date picture.
- One file holds all four sample types. The `heap` and `allocs` profiles are identical except for which type `pprof` shows by default: `heap` shows `inuse_space`, `allocs` shows `alloc_space`. Switch with `-sample_index=` (or the *Sample* menu in the web UI).

| `-sample_index=` | Shows |
| --- | --- |
| `inuse_space` | Bytes of live objects, by allocation site |
| `inuse_objects` | Number of live objects, by allocation site |
| `alloc_space` | Total bytes allocated since start |
| `alloc_objects` | Total number of allocations since start |

### 3.3 Allocation profile of a benchmark

`go test -memprofile` writes an allocation profile (and keeps the test binary):

```bash
go test -run '^$' -bench Top -benchtime 2s -memprofile mem.out ./wordfreq
go tool pprof -sample_index=alloc_space -top -nodecount 8 wordfreq.test mem.out
```

```text
Showing top 8 nodes out of 34
      flat  flat%   sum%        cum   cum%
  336.55MB 27.68% 27.68%   336.55MB 27.68%  slices.AppendSeq[go.shape.[]go.shape.string,go.shape.string]-range1
  255.03MB 20.98% 48.66%   255.03MB 20.98%  regexp/syntax.(*compiler).inst (inline)
  203.02MB 16.70% 65.36%   203.02MB 16.70%  regexp/syntax.(*parser).newRegexp (inline)
  145.02MB 11.93% 77.29%   837.59MB 68.90%  regexp.compile
  124.02MB 10.20% 87.50%   373.54MB 30.73%  regexp/syntax.parse
   45.50MB  3.74% 91.24%       98MB  8.06%  regexp/syntax.(*compiler).init (inline)
      41MB  3.37% 94.61%       41MB  3.37%  regexp/syntax.appendRange
   18.50MB  1.52% 96.13%    18.50MB  1.52%  regexp/syntax.(*Regexp).CapNames
```

Here `flat` is the memory allocated directly by that function. 69% of all allocated bytes come from compiling regular expressions: the same bug as in section 2, seen from the memory side. `list` works on memory profiles too:

```bash
go tool pprof -sample_index=alloc_space -list 'wordfreq.Top' wordfreq.test mem.out
```

```text
Total: 1.19GB
ROUTINE ======================== example.com/perf/wordfreq.Top in /tmp/perf/wordfreq/wordfreq.go
         0     1.19GB (flat, cum) 99.88% of Total
         .          .     16:func Top(text string, n int) []Pair {
         .          .     17:	counts := map[string]int{}
         .    13.83MB     18:	for _, line := range strings.Split(text, "\n") {
         .     1.17GB     19:		for _, w := range words(line) {
         .        5MB     20:			counts[strings.ToLower(w)]++
         .          .     21:		}
         .          .     22:	}
         .          .     23:	pairs := make([]Pair, 0, len(counts))
         .          .     24:	for w, c := range counts {
         .          .     25:		pairs = append(pairs, Pair{w, c})
```

`-sample_index=alloc_objects` ranks by **number** of allocations instead of bytes. Many small allocations can cost more CPU than one big one, so check both:

```text
      flat  flat%   sum%        cum   cum%
   4397390 25.51% 25.51%    4397390 25.51%  slices.AppendSeq[go.shape.[]go.shape.string,go.shape.string]-range1
   2936267 17.03% 42.55%    2936267 17.03%  regexp/syntax.(*compiler).inst
   1900746 11.03% 53.57%    1900746 11.03%  regexp/syntax.(*parser).newRegexp
   1785896 10.36% 63.94%    1785896 10.36%  regexp/syntax.appendRange
   1212434  7.03% 70.97%    1212434  7.03%  regexp/syntax.(*Regexp).CapNames
```

### 3.4 Finding memory that stays alive

A classic Go memory "leak" is not a leak in the C sense: memory is still **reachable**, so the garbage collector must keep it. A common cause is a small **substring** (or sub-slice) that keeps its huge parent alive, because a substring shares the parent's bytes.

```go
// cmd/leak/main.go
// Command leak shows how a heap profile finds memory that stays alive.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
)

// index keeps a short ID for every record it has seen.
var index = map[string]bool{}

func remember(record string) {
	id := record[:8] // BUG: the 8-byte substring keeps the whole 64 KiB record alive
	index[id] = true
}

func loadRecord(i int) string {
	return fmt.Sprintf("%08d", i) + strings.Repeat("x", 64<<10)
}

func main() {
	for i := range 2000 {
		remember(loadRecord(i))
	}

	runtime.GC() // the heap profile shows the state as of the last GC
	f, err := os.Create("heap.out")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := pprof.Lookup("heap").WriteTo(f, 0); err != nil {
		log.Fatal(err)
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Printf("records: %d, live heap: %d MiB\n", len(index), ms.HeapAlloc>>20)
}
```

```bash
go build -o bin/leak ./cmd/leak && ./bin/leak
go tool pprof -top -nodecount 4 bin/leak heap.out
```

```text
records: 2000, live heap: 141 MiB
Showing top 4 nodes out of 5
      flat  flat%   sum%        cum   cum%
  133.99MB 98.88% 98.88%   133.99MB 98.88%  main.loadRecord
       1MB  0.74% 99.62%        1MB  0.74%  runtime.mallocgc
         0     0% 99.62%   134.51MB 99.26%  main.main
         0     0% 99.62%   134.51MB 99.26%  runtime.main
```

2000 IDs of 8 bytes should take about 16 KB, yet 134 MB is live, all allocated in `loadRecord`. The heap profile shows **where live memory was allocated**, not who keeps it alive. Here the allocation site is the record, and the only thing that still points into the records is `index`, through the substrings. The fix copies the 8 bytes:

```go
	id := strings.Clone(record[:8]) // FIX: copy the 8 bytes; the record can be freed
```

```text
records: 2000, live heap: 1 MiB
Showing top 4 nodes out of 16
      flat  flat%   sum%        cum   cum%
     513kB 50.05% 50.05%      513kB 50.05%  runtime.mallocgc
  512.01kB 49.95%   100%   512.01kB 49.95%  internal/stringslite.Clone (inline)
         0     0%   100%   512.01kB 49.95%  main.main
         0     0%   100%   512.01kB 49.95%  main.remember (inline)
```

(512 kB is one sample of the 512 KiB sampling rate: the real number is about 16 KB. Small numbers in a sampled profile are rough.)

The same retention bug happens with:

| Pattern | Fix |
| --- | --- |
| `small := big[:8]` on a `[]byte` or `string` | `bytes.Clone`, `strings.Clone`, or `string(b[:8])` for bytes |
| A sub-slice of a big slice of pointers: `s = s[1:]` in a queue | The removed elements stay referenced by the backing array: set `s[0] = nil` before slicing, or use `slices.Delete`, which clears the tail |
| A map that only grows (a "cache" without eviction) | Bound it: LRU, TTL, or `weak` pointers (see [unique and weak](../../02.advanced/09.standard-library/README.md#24-unique-and-weak)) |
| Goroutines that never exit | Their stacks and everything they reference stay live: use the goroutine and goroutineleak profiles (3.6) |
| Timers and tickers never stopped | Since Go 1.23 an unreferenced timer can be collected, but a running `Ticker` referenced from a goroutine keeps running: call `Stop` |
| `sync.Pool` holding huge buffers | Do not `Put` oversized objects back (section 6.5) |

### 3.5 Watching a heap grow: compare two profiles

For a slow leak in a long-running service, take a heap profile, wait, take another, and subtract:

```bash
curl -s localhost:6060/debug/pprof/heap > heap1.out
# ... wait a few minutes under normal load ...
curl -s localhost:6060/debug/pprof/heap > heap2.out
go tool pprof -top -base heap1.out heap2.out
```

What grew between the two snapshots is your suspect. With `net/http/pprof` you can also ask the server to do the subtraction: `/debug/pprof/heap?seconds=60` returns a **delta** profile over 60 seconds.

### 3.6 The goroutine and goroutineleak profiles

Leaked goroutines are memory leaks too: each holds a stack (at least 2 KiB, often more) and keeps everything it references alive.

The **`goroutine`** profile lists the stacks of all current goroutines. It is invaluable for "the program is stuck" and "why are there 50,000 goroutines?":

```bash
curl -s 'localhost:6060/debug/pprof/goroutine?debug=1'   # grouped by identical stack, with counts
curl -s 'localhost:6060/debug/pprof/goroutine?debug=2'   # every goroutine, panic-style, with wait reasons and times
```

Since **Go 1.27** there is also the **`goroutineleak`** profile (it was an experiment behind `GOEXPERIMENT=goroutineleakprofile` in Go 1.26). It reports goroutines that are blocked on a channel, mutex, condition variable or similar that **no running goroutine can ever reach again**, so they can never wake up. The runtime finds them with a special garbage-collection pass: if the channel a goroutine waits on is unreachable from any goroutine that could still run, that goroutine is leaked. This is the classic early-return leak:

```go
// cmd/goleak/main.go
// Command goleak shows the goroutineleak profile (Go 1.27+).
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

func work(i int) (int, error) {
	if i == 2 {
		return 0, errors.New("item 2 failed")
	}
	return i * i, nil
}

type result struct {
	v   int
	err error
}

func processAll(items []int) ([]int, error) {
	ch := make(chan result) // unbuffered
	for _, it := range items {
		go func() {
			v, err := work(it)
			ch <- result{v, err} // blocks forever if nobody receives
		}()
	}
	var out []int
	for range items {
		r := <-ch
		if r.err != nil {
			return nil, r.err // early return: the other senders leak
		}
		out = append(out, r.v)
	}
	return out, nil
}

func main() {
	// Simulate one request handled by its own goroutine, as in a server.
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, err := processAll([]int{1, 2, 3, 4, 5, 6, 7, 8})
		fmt.Println("error:", err)
	}()
	<-done

	time.Sleep(100 * time.Millisecond) // let the leaked senders reach their send

	// Writing the profile runs a special GC cycle that finds goroutines
	// blocked on channels that no running goroutine can reach.
	pprof.Lookup("goroutineleak").WriteTo(os.Stdout, 1)
}
```

```text
error: item 2 failed
goroutineleak profile: total 5
5 @ 0x47d88a 0x41421c 0x413e17 0x4deee8 0x4835c1
#	0x4deee7	main.processAll.func1+0x87	/tmp/perf/cmd/goleak/main.go:29
```

The profile points at the exact line where the goroutines are stuck: the send on line 29. The **count changes from run to run**: it is 8 minus the number of results received before the error, and goroutines that have not reached their send yet are not counted. In 30 runs of this program it reported 5 most of the time, but anything from 0 to 7. Detection is best-effort; a goroutine is only reported once the runtime can prove it is stuck.

The fixes: give the channel room for every result (`make(chan result, len(items))`) so senders never block, or pass a `context` and `select` on `ctx.Done()` in the sender, or use `errgroup` (see [errgroup](../../02.advanced/05.concurrency/README.md#14-errgroup) and [goroutine leaks](../../02.advanced/05.concurrency/README.md#16-goroutine-leaks)).

Limits of `goroutineleak`:

- It cannot see leaks where the channel or mutex is reachable from a **global variable** or from a goroutine that is still running (for example, a channel stored in a long-lived struct). Those goroutines may never wake up, but the runtime cannot prove it.
- It is free when you do not use it: the detection runs only while the profile is being collected.
- It is available as `/debug/pprof/goroutineleak` through `net/http/pprof`.

In tests, [`go.uber.org/goleak`](https://pkg.go.dev/go.uber.org/goleak) is a popular package that fails a test if extra goroutines are still running at the end; `testing/synctest` also reports goroutines that are durably blocked at the end of a bubble.

### 3.7 Numbers without a profile: MemStats, runtime/metrics, gctrace

Sometimes you just want numbers:

```go
var ms runtime.MemStats
runtime.ReadMemStats(&ms) // stops the world briefly: do not call it in a hot loop
fmt.Println(ms.HeapAlloc, ms.TotalAlloc, ms.Mallocs, ms.NumGC)
```

| Field | Meaning |
| --- | --- |
| `HeapAlloc` | Bytes of live (and not yet swept) heap objects |
| `TotalAlloc` | Bytes allocated since start (only grows) |
| `Mallocs`, `Frees` | Allocation and free counts |
| `HeapSys`, `Sys` | Memory obtained from the OS |
| `NumGC`, `PauseTotalNs` | GC cycles and total stop-the-world pause time |

[`runtime/metrics`](https://pkg.go.dev/runtime/metrics) is the newer, cheaper, more complete interface (it does not stop the world). It is what metrics exporters use:

```go
samples := []metrics.Sample{
	{Name: "/gc/heap/allocs:bytes"},
	{Name: "/gc/heap/live:bytes"},
	{Name: "/sched/goroutines:goroutines"},
}
metrics.Read(samples)
for _, s := range samples {
	fmt.Println(s.Name, s.Value.Uint64())
}
```

`metrics.All()` lists every supported metric with a description.

`GODEBUG=gctrace=1` prints one line per garbage collection to standard error, with heap sizes before and after, and CPU time spent. It is the quickest way to see whether a program is GC-bound:

```bash
GODEBUG=gctrace=1 ./bin/leak 2>&1 | head -3
```

```text
gc 1 @0.003s 5%: 0.043+0.31+0.15 ms clock, 0.17+0.12/0.17/0.18+0.61 ms cpu, 3->3->0 MB, 4 MB goal, 0 MB stacks, 0 MB globals, 4 P
gc 2 @0.004s 6%: 0.041+0.26+0.12 ms clock, 0.16+0.007/0.083/0.12+0.51 ms cpu, 3->4->0 MB, 4 MB goal, 0 MB stacks, 0 MB globals, 4 P
gc 3 @0.005s 6%: 0.042+0.23+0.065 ms clock, 0.17+0.047/0.059/0.065+0.26 ms cpu, 3->3->0 MB, 4 MB goal, 0 MB stacks, 0 MB globals, 4 P
```

Read it as: GC number 1, 3 ms after start, the GC has used 5% of CPU time so far; the three clock times are the stop-the-world start, concurrent mark and stop-the-world end phases; `3->3->0 MB` is the heap size at GC start, at GC end, and the live heap; `4 MB goal` is the heap size that triggers the next GC; `4 P` is GOMAXPROCS.

The exact format is documented in the [`runtime` package docs](https://pkg.go.dev/runtime#hdr-Environment_Variables); the [garbage collector topic](../03.garbage-collector/README.md) explains how to read it and how to tune `GOGC` and `GOMEMLIMIT`.

### 3.8 Memory profiling edge cases

| Situation | What to know |
| --- | --- |
| Heap profile looks smaller than RSS (memory the OS reports) | The profile counts Go heap objects. RSS also includes goroutine stacks, memory the runtime holds but has not returned to the OS, fragmentation, the binary itself and cgo/C memory. |
| Stack allocations | Do not appear: only heap allocations are profiled. Escape analysis decides which is which (section 6). |
| Allocations in C code (cgo) | Invisible to the Go heap profile. |
| Tiny allocations | Objects under 16 bytes without pointers are combined into 16-byte blocks; counts can look odd. |
| No GC has run yet | The heap profile then reports all known allocations. |
| `MemProfileRate` changed mid-run | The totals become wrong: set it once, at the start. |
| `debug=1` text format | `go tool pprof` also accepts the text output of `?debug=1`, but the binary format is preferred. |

### 3.9 Practice

1. Profile `wordfreq` version 2 with `-memprofile` and `-memprofilerate=1`. Confirm that the remaining allocations come from `strings.ToLower`.
2. Write a queue `type Queue struct{ items []*Job }` whose `Pop` does `q.items = q.items[1:]`. Push and pop a million jobs that each hold 1 KiB, and show with a heap profile that memory is not released. Fix it.
3. Write a server handler that starts a goroutine per request and leaks it when the client disconnects. Find it with the `goroutine` profile, then with `goroutineleak`.
4. Print `/gc/heap/allocs:bytes` with `runtime/metrics` before and after a function call, and compare with `testing.AllocsPerRun`.

---

## 4. Block and mutex profiles

### 4.1 Time spent waiting

A CPU profile shows CPU **use**. But a slow concurrent program often uses little CPU: its goroutines spend their time **waiting** for each other. Two profiles find that waiting:

| Profile | Records | Stack shown | Off by default? |
| --- | --- | --- | --- |
| **Block** | Time goroutines spent **blocked** on `sync.Mutex`/`RWMutex` locks, `sync.WaitGroup.Wait`, `sync.Cond.Wait`, channel send/receive and `select` | Where the goroutine **waited** (for example `sync.(*Mutex).Lock`) | Yes |
| **Mutex** | **Contention** on `sync.Mutex`/`RWMutex` (and runtime-internal locks): how much delay the lock holder caused to waiters | Where the lock was **released** (`Unlock`), so you see the code that **held** the lock too long | Yes |

They answer different questions: the block profile says "where did goroutines wait?", the mutex profile says "whose critical section made others wait?". Neither includes time spent in network I/O, syscalls or `time.Sleep` (use a trace for those, section 5).

### 4.2 Turning them on

Both profiles are off by default because they add a small cost to every blocking event. Turn them on once, early in `main`:

```go
runtime.SetBlockProfileRate(10_000)  // aim for ~1 sample per 10µs spent blocked
runtime.SetMutexProfileFraction(100) // ~1 in 100 contention events
```

| Call | Argument | Notes |
| --- | --- | --- |
| `runtime.SetBlockProfileRate(rate)` | Nanoseconds: sample on average one blocking event per `rate` ns spent blocked. `1` = every event, `<= 0` = off | Events longer than `rate` are always recorded |
| `runtime.SetMutexProfileFraction(rate)` | Report on average 1 in `rate` contention events. `1` = every event, `0` = off, negative = only read the current value | Returns the previous value |

In tests, the flags turn them on for you (at full rate):

```bash
go test -run '^$' -bench Locked -mutexprofile mutex.out -blockprofile block.out ./hits
```

`-blockprofilerate` and `-mutexprofilefraction` set the rates if you need to. With `net/http/pprof`, the `/debug/pprof/block` and `/debug/pprof/mutex` endpoints return **empty profiles** unless the program set the rates.

### 4.3 Example: one lock for everything

A hit counter shared by many goroutines. The first version protects one map with one mutex; the second spreads keys over 64 shards, each with its own lock:

```go
// hits/hits.go
// Package hits counts page hits from many goroutines.
package hits

import (
	"hash/maphash"
	"sync"
)

// Locked uses one mutex for the whole map.
type Locked struct {
	mu sync.Mutex
	m  map[string]int
}

func NewLocked() *Locked { return &Locked{m: map[string]int{}} }

func (c *Locked) Inc(page string) {
	c.mu.Lock()
	c.m[page]++
	c.mu.Unlock()
}

// Sharded spreads keys over 64 independently locked shards.
type Sharded struct {
	seed   maphash.Seed
	shards [64]struct {
		mu sync.Mutex
		m  map[string]int
		_  [48]byte // 8 (mutex) + 8 (map pointer) + 48 = 64 bytes: one cache line per shard
	}
}

func NewSharded() *Sharded {
	s := &Sharded{seed: maphash.MakeSeed()}
	for i := range s.shards {
		s.shards[i].m = map[string]int{}
	}
	return s
}

func (c *Sharded) Inc(page string) {
	sh := &c.shards[maphash.String(c.seed, page)%uint64(len(c.shards))]
	sh.mu.Lock()
	sh.m[page]++
	sh.mu.Unlock()
}
```

```go
// hits/hits_test.go
package hits

import (
	"strconv"
	"testing"
)

var pages = func() []string {
	p := make([]string, 1024)
	for i := range p {
		p[i] = "/page/" + strconv.Itoa(i)
	}
	return p
}()

func bench(b *testing.B, inc func(string)) {
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			inc(pages[i%len(pages)])
			i++
		}
	})
}

func BenchmarkLocked(b *testing.B)  { bench(b, NewLocked().Inc) }
func BenchmarkSharded(b *testing.B) { bench(b, NewSharded().Inc) }
```

`b.RunParallel` runs the body in `GOMAXPROCS` goroutines at once, which is what creates contention.

### 4.4 Reading the profiles

```bash
go test -run '^$' -bench Locked -mutexprofile mutex.out -blockprofile block.out ./hits
go tool pprof -top -nodecount 6 hits.test mutex.out
```

```text
Showing nodes accounting for 1.62s, 100% of 1.62s total
Dropped 46 nodes (cum <= 0.01s)
      flat  flat%   sum%        cum   cum%
     1.61s 99.25% 99.25%      1.61s 99.64%  sync.(*Mutex).Unlock (inline)
     0.01s  0.75%   100%      0.01s  0.75%  runtime.unlock (inline)
         0     0%   100%      1.62s 99.77%  example.com/perf/hits.(*Locked).Inc
         0     0%   100%      1.61s 99.25%  example.com/perf/hits.(*Locked).Inc-fm
         0     0%   100%      1.62s 99.77%  example.com/perf/hits.bench.func1
         0     0%   100%      1.62s 99.77%  testing.(*B).RunParallel.func1
```

The unit is **delay**: in total, goroutines were held up for 1.62 s waiting for locks released in `(*Locked).Inc`. (`Inc-fm` is the compiler's name for the method value `NewLocked().Inc`.) The `runtime.unlock` line is contention on a lock inside the runtime itself; since Go 1.25 it is reported like `sync.Mutex`, at the end of the critical section.

```bash
go tool pprof -top -nodecount 6 hits.test block.out
```

```text
Dropped 5 nodes (cum <= 0.03s)
Showing top 6 nodes out of 22
      flat  flat%   sum%        cum   cum%
     2.28s 36.38% 36.38%      2.28s 36.38%  runtime.chanrecv1
     2.28s 36.32% 72.70%      2.28s 36.32%  sync.(*WaitGroup).Wait
     1.71s 27.30%   100%      1.71s 27.30%  sync.(*Mutex).Lock (inline)
         0     0%   100%      1.71s 27.30%  example.com/perf/hits.(*Locked).Inc
         0     0%   100%      1.71s 27.30%  example.com/perf/hits.(*Locked).Inc-fm
         0     0%   100%      1.71s 27.30%  example.com/perf/hits.BenchmarkLocked
```

The block profile shows **all** waiting, including the **expected** kind: `chanrecv1` and `WaitGroup.Wait` are the benchmark framework waiting for its worker goroutines to finish. That is normal: an idle worker pool waiting on a channel also shows up here. Look for waiting that **should not** be there: the 1.71 s in `Mutex.Lock` inside `Inc`.

Use `list` to find the exact line, `-focus` to hide the framework noise (`-focus=hits`), and the web UI flame graph to see the whole picture.

### 4.5 Did sharding help?

```bash
go test -run '^$' -bench . -cpu 1,4 -count 8 ./hits > hits.txt
benchstat -col .name hits.txt
```

```text
        │    Locked     │               Sharded               │
        │    sec/op     │    sec/op     vs base               │
*          23.25n ± 17%   25.88n ±  4%        ~ (p=0.083 n=8)
*-4       125.55n ± 15%   83.07n ± 39%  -33.83% (p=0.015 n=8)
geomean    54.03n         46.37n        -14.19%
```

Several lessons in four numbers:

- With **1 CPU** (`*` row) there is no contention, so sharding cannot help; the hashing even costs a little (not significant here).
- With **4 CPUs**, the single lock makes each `Inc` **5× slower** than with 1 CPU (125 ns vs 23 ns): goroutines queue up and the lock's cache line bounces between cores.
- Sharding cut that by a third, but did not bring it back to 23 ns. Every goroutine increments the **same 1,024 keys**, so cores still fight over the same map memory. Lock contention is gone; **data** contention remains. A profile of the sharded version would show it.

Ways to reduce contention, roughly from simplest to most work:

| Technique | When |
| --- | --- |
| Make the critical section **shorter**: compute outside the lock, lock only to publish | Always try first |
| `sync.RWMutex` | Many readers, few writers, and the read side is not tiny |
| `sync/atomic` counters | Single numbers (see [atomics](../../02.advanced/05.concurrency/README.md#12-atomics)) |
| Sharding / striping | Independent keys; many writers |
| Per-goroutine (or per-worker) state, merged at the end | Counters and statistics |
| `sync.Map` | Keys written once and read many times, or disjoint key sets per goroutine |
| Copy-on-write with `atomic.Pointer` | Rarely changing configuration read on every request |
| Channels to one owner goroutine | When ordering matters more than throughput |

### 4.6 Edge cases

| Situation | What to know |
| --- | --- |
| Empty block/mutex profile from `/debug/pprof/` | The rates were never set in the program |
| Mutex profile shows `Unlock` | By design: the stack is the **holder's** unlock site. Look up the stack for the function that held the lock |
| `RWMutex` | Readers waiting for a writer and writers waiting for readers are both reported |
| Rate `1` in production | Records every event: measurable overhead on busy servers. Use sampling (block: thousands of ns; mutex: 10-1000) |
| Values are scaled | Sampled events are scaled up to estimate totals, like the heap profile |
| Blocking on I/O | Not in the block profile. Network waits appear in a trace (`go tool trace -pprof=net`) |
| `select {}` or blocking forever | Appears only after the goroutine wakes up (the profile records events when the wait **ends**). Use the goroutine profile to see goroutines that are blocked **now** |

### 4.7 Practice

1. Change `Locked.Inc` to hold the lock while it also builds the key string with `fmt.Sprintf`. Look at the mutex profile: which line does it point to?
2. Replace the map in `Locked` with one `atomic.Int64` per page (precomputed `map[string]*atomic.Int64`, read-only after setup). Benchmark against the other two with `-cpu 1,2,4`.
3. Write a pipeline where one slow stage makes all others wait on channels. Find the slow stage with the block profile.
4. Explain why a perfect sharding scheme can still scale badly when all goroutines touch the same few keys.

---

## 5. Execution tracing and the flight recorder

### 5.1 Profiles vs traces

A profile **aggregates**: "40% of CPU time was in `parse`". It cannot tell you **when** things happened or **in what order**. An **execution trace** records individual runtime events with timestamps:

- goroutines being created, starting, blocking (and **why**: channel, mutex, syscall, network, GC assist...), unblocking and ending,
- which goroutine ran on which processor (P) and OS thread (M) at every moment,
- garbage collection phases, stop-the-world pauses, heap size changes,
- system calls,
- your own annotations: tasks, regions and log messages.

Use a trace when the question is about **latency** or **concurrency**: "why did this one request take 300 ms?", "why are 3 of my 8 CPUs idle?", "how long do goroutines wait before they get a CPU?", "do GC pauses line up with my latency spikes?".

Tracing costs more than profiling, but since Go 1.21 the overhead is low (a few percent of CPU), so short traces in production are fine. Traces are big: tens of MB per second for a busy server.

### 5.2 Getting a trace

| Where | How |
| --- | --- |
| A test or benchmark | `go test -trace trace.out ./pkg` |
| Your program | `trace.Start(w)` ... `trace.Stop()` from `runtime/trace` |
| A running server | `curl -o trace.out 'localhost:6060/debug/pprof/trace?seconds=5'` (via `net/http/pprof`) |
| The last few seconds before something went wrong | The **flight recorder** (5.6, Go 1.25+) |

Then open it:

```bash
go tool trace trace.out
```

This starts a local web server and opens the browser. (Since Go 1.27, `-http=:port` listens on localhost only, like pprof.)

### 5.3 A traced program with tasks, regions and logs

Eight "orders" are handled concurrently. Each one validates (CPU work) and then saves under a shared mutex, so the orders queue up:

```go
// cmd/tracedemo/main.go
// Command tracedemo writes an execution trace with user annotations.
package main

import (
	"context"
	"log"
	"os"
	"runtime/trace"
	"sync"
	"time"
)

func main() {
	f, err := os.Create("trace.out")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := trace.Start(f); err != nil {
		log.Fatal(err)
	}
	defer trace.Stop()

	var mu sync.Mutex // shared by all orders: a contention point
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { handleOrder(context.Background(), i, &mu) })
	}
	wg.Wait()
}

func handleOrder(ctx context.Context, id int, mu *sync.Mutex) {
	// A task groups all work for one logical operation, even across goroutines.
	ctx, task := trace.NewTask(ctx, "order")
	defer task.End()
	trace.Logf(ctx, "order", "id=%d", id)

	trace.WithRegion(ctx, "validate", func() {
		busy(2 * time.Millisecond)
	})
	trace.WithRegion(ctx, "save", func() {
		mu.Lock() // orders queue up here
		defer mu.Unlock()
		busy(3 * time.Millisecond)
	})
}

// busy burns CPU for d (unlike time.Sleep, which parks the goroutine).
func busy(d time.Duration) {
	for start := time.Now(); time.Since(start) < d; {
	}
}
```

The user annotation API in `runtime/trace`:

| API | Purpose |
| --- | --- |
| `ctx, task := trace.NewTask(ctx, "name")` ... `task.End()` | A **task** is one logical operation (a request, a job). Pass `ctx` to other goroutines and their regions belong to the same task. Tasks can nest. |
| `trace.WithRegion(ctx, "name", fn)` | A **region** is a time interval **within one goroutine**. |
| `r := trace.StartRegion(ctx, "name")` ... `r.End()` | Same, without a closure. Must end on the same goroutine, and regions must nest properly. |
| `trace.Log(ctx, category, msg)`, `trace.Logf(...)` | A timestamped message attached to the task. |
| `trace.IsEnabled()` | `true` while a trace is being recorded; use it to skip expensive annotation work. |

Annotations cost almost nothing when no trace is running, so you can leave them in production code.

### 5.4 What `go tool trace` shows

The web page lists these views (the names may vary a little between Go versions):

| View | Use it to see |
| --- | --- |
| **View trace by proc** | A timeline: one row per P (logical processor), showing which goroutine ran when; plus heap size, goroutine counts, GC and threads. Zoom with `W`/`S`, pan with `A`/`D`, click an event for its stack. |
| **View trace by thread** | Same, one row per OS thread: shows syscalls and cgo |
| **Goroutine analysis** | Every goroutine grouped by start function, with a breakdown of its time: executing, waiting for a CPU ("scheduler wait"), blocked on sync, on network, in syscalls, GC assist |
| **User-defined tasks** / **regions** | Latency distribution of your tasks and regions: find the slow `order` and jump to its timeline |
| **Network / Synchronization / Syscall blocking profile** | pprof-style profiles of where goroutines waited |
| **Scheduler latency profile** | Where goroutines waited between becoming runnable and actually running |
| **Minimum mutator utilization (MMU)** | How much of the CPU your code (not the GC) got over any time window: the GC's effect on latency |

You can get those blocking profiles on the command line too:

```bash
go tool trace -pprof=sync trace.out > sync.pprof
go tool pprof -top -nodecount 5 sync.pprof
```

```text
Showing top 5 nodes out of 8
      flat  flat%   sum%        cum   cum%
   73.56ms 73.70% 73.70%    73.56ms 73.70%  sync.(*Mutex).Lock
   26.25ms 26.30%   100%    26.25ms 26.30%  sync.(*WaitGroup).Wait
         0     0%   100%    73.56ms 73.70%  main.handleOrder
         0     0%   100%    73.56ms 73.70%  main.handleOrder.func2
         0     0%   100%    26.25ms 26.30%  main.main
```

The orders spent 74 ms in total waiting for the `save` lock: with 8 orders each holding it for 3 ms, the last one waits about 21 ms. `-pprof` accepts `net`, `sync`, `syscall` and `sched`.

`-d=footprint` prints how much space each kind of event takes, which helps when traces get too big:

```bash
go tool trace -d=footprint trace.out | head -8
```

```text
Event                Bytes  %       Count  %
-                    -      -       -      -
String               3434   60.34%  98     29.79%
Stack                1065   18.71%  33     10.03%
HeapAlloc            156    2.74%   24     7.29%
EventBatch           118    2.07%   8      2.43%
UserRegionEnd        105    1.85%   16     4.86%
GoStart              83     1.46%   20     6.08%
```

### 5.5 What to look for in a trace

| Symptom in the timeline | Likely cause |
| --- | --- |
| Gaps where Ps are idle while work is queued | Too little parallelism, a lock everyone waits for, or a single goroutine doing the work |
| Long "scheduler wait" in goroutine analysis | More runnable goroutines than CPUs, or `GOMAXPROCS` too low (for example a container CPU limit; see [the scheduler topic](../04.scheduler/README.md)) |
| Many tiny goroutine slices | Too fine-grained goroutines or channel ping-pong: batch the work |
| GC bars covering much of the time, "GC assist" in goroutines | Allocation pressure: reduce allocations (section 6) or tune `GOGC`/`GOMEMLIMIT` |
| Goroutines stuck in "syscall" | Slow disk, blocking cgo calls |
| One slow task among many fast ones | Find it in *User-defined tasks* and read its timeline: what was it waiting on? |

### 5.6 The flight recorder (Go 1.25+)

Full traces are great when you can reproduce a problem. But the worst problems are rare: one request in 100,000 takes 2 seconds, at 3 a.m. You cannot trace all day: the trace would be gigabytes.

The **flight recorder**, like an aircraft's black box, keeps the trace in a **ring buffer in memory**: only the last few seconds are kept and older data is thrown away. When your program notices something bad (a slow request, an error, a health check failure), it **writes out the buffer**, so you get a trace of the moments **leading up to** the problem.

```go
// cmd/flight/main.go
// Command flight keeps a flight recorder running and saves the last
// moments of execution when a request is unexpectedly slow (Go 1.25+).
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"runtime/trace"
	"sync"
	"time"
)

var (
	fr       *trace.FlightRecorder
	saveOnce sync.Once
)

func main() {
	fr = trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   2 * time.Second, // keep at least the last ~2 s of events
		MaxBytes: 8 << 20,         // but never more than ~8 MiB (MaxBytes wins)
	})
	if err := fr.Start(); err != nil {
		log.Fatal(err)
	}
	defer fr.Stop()

	for i := range 50 {
		handle(i)
	}
}

func handle(id int) {
	start := time.Now()
	work := time.Duration(1+rand.IntN(3)) * time.Millisecond
	if id == 37 {
		work = 120 * time.Millisecond // the rare slow request we want to explain
	}
	time.Sleep(work)

	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		saveOnce.Do(func() { snapshot(id, elapsed) }) // one snapshot is enough
	}
}

func snapshot(id int, elapsed time.Duration) {
	f, err := os.Create("flight.trace")
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	n, err := fr.WriteTo(f) // copies the ring buffer; the recorder keeps running
	if err != nil {
		log.Print(err)
		return
	}
	fmt.Printf("request %d took %v: saved %d bytes of trace\n", id, elapsed.Round(10*time.Millisecond), n)
}
```

```text
request 37 took 120ms: saved 6381 bytes of trace
```

(The byte count changes every run.) `flight.trace` is a normal trace file: open it with `go tool trace flight.trace`.

The API:

| API | Notes |
| --- | --- |
| `trace.NewFlightRecorder(cfg)` | Creates a recorder; nothing is recorded until `Start` |
| `FlightRecorderConfig.MinAge` | Keep at least this much history (a hint). `0` = implementation default, "on the order of seconds". Set it to a bit more than the window you need, for example 2× your request timeout. |
| `FlightRecorderConfig.MaxBytes` | Upper bound on the buffer size (a hint). **Takes precedence** over `MinAge`. `0` = implementation default. |
| `fr.Start()` | Begins recording. Returns an error if another flight recorder is already active. |
| `fr.WriteTo(w)` | Writes the current window. Recording continues. Returns an error if writing fails, if another `WriteTo` is in progress, or if the recorder is not running. |
| `fr.Stop()` | Stops recording. |
| `fr.Enabled()` | Whether this recorder is active |

Rules and edge cases:

- **Only one flight recorder** can be active per process at a time. It can run **at the same time** as a normal `trace.Start` trace (and as `/debug/pprof/trace`).
- Snapshot **sparingly**: use `sync.Once`, a rate limiter, or "at most one per minute". Each `WriteTo` copies megabytes.
- Write the snapshot from a goroutine that is not on the critical path if latency matters, and do not hold locks while writing.
- Memory use is roughly `MaxBytes` (plus some overhead): budget for it.
- Trigger ideas: a request slower than its SLO, a panic recovered in middleware, a sudden spike in goroutine count, an admin HTTP endpoint (`/debug/flight`) for manual snapshots.

### 5.7 Reading traces programmatically

For automation (for example, "alert if any task took more than 100 ms"), the [`golang.org/x/exp/trace`](https://pkg.go.dev/golang.org/x/exp/trace) package parses traces in Go code: you read events one by one, filter by type and compute your own statistics. Its API is experimental and may change.

### 5.8 Tracing edge cases

| Situation | What to know |
| --- | --- |
| `trace.Start` when a trace is already running | Returns an error (only one `trace.Start` consumer at a time; the flight recorder is separate) |
| The program exits without `trace.Stop` | The trace may be truncated. `go tool trace` can usually still read the complete parts. |
| Huge traces | Trace for a few seconds only; use the flight recorder; look at `-d=footprint` |
| Old traces | `go tool trace` reads traces from the same or older Go versions; use the matching toolchain if one fails to open |
| Browser | The timeline viewer is tested on Chrome/Chromium; other browsers may have problems |
| Regions on the wrong goroutine | `StartRegion` and `End` must be on the same goroutine, properly nested; otherwise the region is reported as broken |

### 5.9 Practice

1. Trace `tracedemo` and find in the timeline the moment where seven goroutines wait while one holds the lock. How long did the last order wait?
2. Remove the mutex and trace again. How does *Goroutine analysis* change?
3. Add a flight recorder to an HTTP server middleware that snapshots once when a request takes longer than 500 ms. Trigger it with a handler that sometimes sleeps.
4. Trace a program that allocates heavily and look for GC assist time. Then reduce allocations (section 6) and compare.

---

## 6. Reducing allocations

### 6.1 Why allocations cost time

Every heap allocation costs twice:

1. **Now**: `mallocgc` must find free memory, maybe zero it, and record it. A small allocation takes roughly 10-50 ns.
2. **Later**: the garbage collector must find and scan live objects, and the more you allocate, the more often it runs. A goroutine that allocates fast is even forced to help (**GC assist**), which shows up as latency.

Stack allocations are nearly free: the memory is released when the function returns. The compiler's **escape analysis** decides which values can live on the stack (see [stack vs heap](../02.memory/README.md)). Reducing allocations is therefore about two things: making values **not escape**, and making **fewer, bigger** allocations instead of many small ones.

> Go keeps making allocation cheaper: Go 1.25 and 1.26 put more slice backing arrays on the stack, Green Tea GC (default since Go 1.26) scans small objects faster, and Go 1.27 compiles calls to **size-specialised allocators**, making some small (< 80 byte) allocations up to 30% cheaper. The techniques below still matter, because the cheapest allocation is the one you do not make.

### 6.2 Seeing what escapes: `-gcflags=-m`

```go
// escape/escape.go
package escape

type Point struct{ X, Y int }

func NewPointValue(x, y int) Point { return Point{x, y} } // copied to the caller

func NewPointPtr(x, y int) *Point { return &Point{x, y} } // outlives the call

func Sum(nums []int) int { // nums does not escape
	t := 0
	for _, n := range nums {
		t += n
	}
	return t
}

func Local() int {
	buf := make([]int, 8) // constant size, does not escape: stack
	return Sum(buf)
}

func Dynamic(n int) int {
	buf := make([]int, n) // size unknown at compile time
	return Sum(buf)
}

var global *Point

func Store(p *Point) { global = p } // p leaks to the heap

func Boxed(x int) any { return x } // x is copied into an interface
```

```bash
go build -gcflags=-m ./escape
```

```text
# example.com/perf/escape
escape/escape.go:5:6: can inline NewPointValue
escape/escape.go:7:6: can inline NewPointPtr
escape/escape.go:9:6: can inline Sum
escape/escape.go:17:6: can inline Local
escape/escape.go:22:6: can inline Dynamic
escape/escape.go:29:6: can inline Store
escape/escape.go:31:6: can inline Boxed
escape/escape.go:19:12: inlining call to Sum
escape/escape.go:24:12: inlining call to Sum
escape/escape.go:7:44: &Point{...} escapes to heap
escape/escape.go:9:10: nums does not escape
escape/escape.go:18:13: make([]int, 8) does not escape
escape/escape.go:23:13: make([]int, n) does not escape
escape/escape.go:29:12: leaking param: p
escape/escape.go:31:32: x escapes to heap
```

| Message | Meaning |
| --- | --- |
| `escapes to heap` / `moved to heap: x` | This value is heap-allocated |
| `does not escape` | Stays on the stack (or is not allocated at all) |
| `leaking param: p` | The pointer passed in is stored somewhere that outlives the call, so **callers'** values passed here must be on the heap |
| `leaking param content` | What the parameter points to leaks, not the parameter itself |
| `can inline` / `inlining call to` | Inlining decisions (section 7); inlining changes escape results |

Use `-gcflags=-m=2` for the **reason** a value escapes, and `-gcflags='example.com/perf/escape=-m'` to limit the output to one package (`-gcflags=all=-m` covers dependencies too).

`make([]int, n) does not escape` is interesting: since **Go 1.25** the compiler gives a non-escaping `make` with a variable size a small stack buffer (32 bytes) and uses it when `n` is small enough; only larger sizes go to the heap.

### 6.3 Measuring, not guessing: `testing.AllocsPerRun`

`-m` output tells you what the compiler decided for one function in isolation; inlining can change the answer at each call site. The reliable check is to count. This program measures common patterns:

```go
// cmd/allocs/main.go
// Command allocs measures how many heap allocations common code makes.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"example.com/perf/escape"
)

var (
	sinkInt int
	sinkAny any
	sinkStr string
	m       = map[string]int{"go": 1}
	b       = []byte("go")
	sinkS   []int
	n       = 1000
	small   = 4   // variables, so the compiler cannot treat the
	big     = 100 // sizes below as constants
)

func report(name string, f func()) {
	fmt.Printf("%-34s %v\n", name, testing.AllocsPerRun(1000, f))
}

func main() {
	report("make([]int, small) (4 ints)", func() { sinkInt = escape.Dynamic(small) })
	report("make([]int, big) (100 ints)", func() { sinkInt = escape.Dynamic(big) })
	report("NewPointValue", func() { sinkInt = escape.NewPointValue(1, 2).X })
	report("NewPointPtr, inlined, not kept", func() { sinkInt = escape.NewPointPtr(1, 2).X })
	report("Boxed(7) (small ints are cached)", func() { sinkAny = escape.Boxed(7) })
	report("Boxed(n) (n=1000)", func() { sinkAny = escape.Boxed(n) })
	report("m[string(b)]", func() { sinkInt = m[string(b)] })
	report("string(b) == \"go\"", func() {
		if string(b) == "go" {
			sinkInt++
		}
	})
	report("s := string(b) (kept)", func() { sinkStr = string(b) })
	report("strconv.Itoa(n)", func() { sinkStr = strconv.Itoa(n) })
	report("fmt.Sprint(n)", func() { sinkStr = fmt.Sprint(n) })
	report("append without capacity (1000)", func() {
		var s []int
		for i := range 1000 {
			s = append(s, i)
		}
		sinkS = s // kept: must live on the heap
	})
	report("append with make(0, 1000)", func() {
		s := make([]int, 0, 1000)
		for i := range 1000 {
			s = append(s, i)
		}
		sinkS = s
	})
	report("strings.Builder, 100 writes", func() {
		var sb strings.Builder
		for range 100 {
			sb.WriteString("abc")
		}
		sinkStr = sb.String()
	})
	report("strings.Builder + Grow(300)", func() {
		var sb strings.Builder
		sb.Grow(300)
		for range 100 {
			sb.WriteString("abc")
		}
		sinkStr = sb.String()
	})
}
```

```text
make([]int, small) (4 ints)        0
make([]int, big) (100 ints)        1
NewPointValue                      0
NewPointPtr, inlined, not kept     0
Boxed(7) (small ints are cached)   0
Boxed(n) (n=1000)                  1
m[string(b)]                       0
string(b) == "go"                  0
s := string(b) (kept)              1
strconv.Itoa(n)                    1
fmt.Sprint(n)                      2
append without capacity (1000)     9
append with make(0, 1000)          1
strings.Builder, 100 writes        7
strings.Builder + Grow(300)        1
```

Line by line:

- **`make` with a variable size**: 4 ints (32 bytes) fit the stack buffer from 6.2; 100 ints do not.
- **`NewPointPtr`** returns a pointer, and `-m` said `&Point{...} escapes to heap`. Yet here it made **0** allocations: the call was **inlined**, and in the caller the pointer does not escape. Inlining (section 7) is one of the best allocation killers.
- **Boxing**: storing a non-pointer value in an interface (`any`, `error`, `fmt.Stringer`...) usually allocates. The runtime avoids it for zero values, single-byte values, and integers 0-255, which it keeps in a static table.
- **`[]byte` to `string` conversions** normally copy (and allocate), but the compiler skips the copy when the string does not outlive the expression: map lookups `m[string(b)]`, comparisons, `switch string(b)`, concatenation operands, and `for range string(b)`.
- **`strconv` vs `fmt`**: `fmt` takes `...any`, so arguments are boxed, plus the result string. `strconv.Itoa` only allocates the result (and not even that for 0-99, which are precomputed).
- **`append` growth**: without capacity, a 1000-element slice is reallocated 9 times as it grows (and every old array becomes garbage). One `make` with the right capacity: 1 allocation.
- **`strings.Builder`** grows like `append`; `Grow` with the final size removes the regrowth.

### 6.4 The techniques

| Technique | Example | Notes |
| --- | --- | --- |
| **Preallocate** slices and maps | `make([]T, 0, n)`, `make(map[K]V, n)`, `slices.Grow(s, n)` | Use when you know or can estimate the size |
| **Build strings once** | `strings.Builder` with `Grow`; `strconv.AppendInt` into a `[]byte` | Avoid `+=` in loops (section 1) |
| **Reuse buffers** | `buf = buf[:0]`; `clear(m)` keeps the map's memory | Do not keep the buffer if it grew huge once |
| **`sync.Pool`** for short-lived objects | 6.5 | Only for objects that are expensive to create and frequently thrown away |
| **Return values, not pointers**, for small structs | `func New() T` | Lets the caller keep it on the stack |
| **Pass a destination** | `func Encode(dst []byte, v T) []byte` (the `Append` style) | The caller chooses where memory comes from; see `strconv.AppendInt`, `time.AppendFormat`, `utf8.AppendRune` |
| **Avoid boxing** in hot paths | Concrete types and generics instead of `any`; avoid `fmt` | Logging with `slog` attributes of concrete types also helps |
| **Avoid `[]byte`↔`string` round trips** | Keep data as `[]byte` if you work on bytes; use the `bytes` package | The compiler removes some copies (6.3) |
| **Fewer pointers inside large data** | `[]T` instead of `[]*T`; indexes instead of pointers | Fewer objects, and the GC does not need to scan pointer-free memory at all |
| **Avoid closures that capture** in hot loops | A closure that captures variables and escapes allocates the captured variables | Often fine; check with `-m` |
| **Bigger chunks** | One `[]T` of 1000 elements instead of 1000 separate `new(T)` | Arenas of your own: allocate a block and hand out elements |
| **Avoid `defer` allocation**? | Not needed: `defer` has been nearly free since Go 1.14 | A myth from old Go versions |

### 6.5 `sync.Pool`

A `sync.Pool` is a cache of objects that the garbage collector may empty at any time. It lets you reuse temporary objects (buffers, encoders) across calls and goroutines:

```go
// pool/pool.go
package pool

import (
	"bytes"
	"io"
	"strconv"
	"sync"
)

type User struct {
	ID   int
	Name string
}

func writeUser(buf *bytes.Buffer, u User) {
	buf.WriteString(`{"id":`)
	buf.WriteString(strconv.Itoa(u.ID))
	buf.WriteString(`,"name":"`)
	buf.WriteString(u.Name)
	buf.WriteString(`"}`)
}

// RenderNew allocates a fresh buffer on every call.
func RenderNew(w io.Writer, u User) {
	var buf bytes.Buffer
	writeUser(&buf, u)
	w.Write(buf.Bytes())
}

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// RenderPooled reuses buffers through a sync.Pool.
func RenderPooled(w io.Writer, u User) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // a pooled object still holds old data: always reset it
	writeUser(buf, u)
	w.Write(buf.Bytes())
	if buf.Cap() <= 64<<10 { // do not keep huge buffers alive in the pool
		bufPool.Put(buf)
	}
}
```

```go
// pool/pool_test.go
package pool

import (
	"io"
	"testing"
)

var u = User{ID: 4242, Name: "gopher"}

func BenchmarkRender(b *testing.B) {
	b.Run("impl=new", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			RenderNew(io.Discard, u)
		}
	})
	b.Run("impl=pooled", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			RenderPooled(io.Discard, u)
		}
	})
}
```

```bash
go test -run '^$' -bench . -count 8 ./pool > pool.txt
benchstat -col /impl pool.txt
```

```text
         │     new     │               pooled                │
         │   sec/op    │    sec/op     vs base               │
Render-4   77.68n ± 6%   49.84n ± 24%  -35.83% (p=0.000 n=8)

         │     new     │              pooled               │
         │    B/op     │    B/op     vs base               │
Render-4   68.000 ± 0%   4.000 ± 0%  -94.12% (p=0.000 n=8)

         │    new     │              pooled               │
         │ allocs/op  │ allocs/op   vs base               │
Render-4   2.000 ± 0%   1.000 ± 0%  -50.00% (p=0.000 n=8)
```

In `RenderNew` the buffer escapes, because `buf.Bytes()` is passed to `w.Write`, an interface method the compiler cannot see into. The remaining allocation in the pooled version is `strconv.Itoa(4242)`; `strconv.AppendInt(buf.AvailableBuffer(), ...)` would remove it too.

`sync.Pool` rules:

1. **Always reset** objects you `Get`: they contain whatever the last user left.
2. **Never assume** `Get` returns a pooled object: the pool can be emptied at any GC. Provide `New` or handle `nil`.
3. **Do not `Put` huge objects**: one 100 MB request would keep a 100 MB buffer alive forever. Cap the size, as above.
4. **Do not use an object after `Put`**: another goroutine may already have it. Treat `Put` like `free`.
5. **Store pointers** in the pool. Storing a non-pointer value boxes it into an interface, which allocates, defeating the purpose (`staticcheck` reports this as SA6002).
6. It is **not a connection pool**: objects disappear without notice, so do not pool things that must be closed.
7. Benchmark it. For small, cheap objects, the pool overhead can be larger than the allocation it saves.

### 6.6 Reducing GC work without reducing allocations

Sometimes the number of objects matters more than the bytes:

- A `[]*Item` of a million items is a million objects the GC must trace; a `[]Item` is **one** object. If `Item` has no pointers at all (no strings, slices, maps, pointers), the GC does not even scan its contents.
- Large maps of `string` keys keep many pointers alive. Interning (`unique.Make`) or integer IDs reduce that.
- `GOGC` and `GOMEMLIMIT` trade memory for GC CPU time; see [GOGC and GOMEMLIMIT](../03.garbage-collector/README.md).

### 6.7 Edge cases and warnings

| Situation | What to know |
| --- | --- |
| Very large stack values | Values larger than 64 KiB (`make` with constant size) or 128 KiB (`var x [N]T`) always go to the heap, even if they do not escape |
| `-m` says "does not escape" but `AllocsPerRun` says 1 | Something else allocates (a callee, a conversion). Use the memory profile with `-memprofilerate=1` |
| Reflection, `fmt`, `encoding/json` | Use interfaces internally and allocate; avoid them in the hottest paths, or use code generation |
| `unsafe` conversions (`unsafe.String`, `unsafe.Slice`) to avoid copies | Only when you can guarantee the bytes are never modified afterwards; see [unsafe](../06.unsafe-cgo-assembly/README.md) |
| Micro-optimisations that make code unreadable | Only where a profile shows allocation in the hot path; leave a comment explaining why |

### 6.8 Practice

1. Run `go build -gcflags=-m=2` on a function that returns `&T{}` and read the explanation of why it escapes. Then call it from a function that only reads one field. Does it still allocate? Check with `AllocsPerRun`.
2. Rewrite `func Format(u User) string` using `fmt.Sprintf` into an `AppendUser(dst []byte, u User) []byte` function. Benchmark both with `-benchmem`.
3. Write a benchmark that shows `sync.Pool` making things **slower** (hint: a tiny object).
4. Take a `[]*Point` of one million points and a `[]Point`. Compare GC time with `GODEBUG=gctrace=1` while repeatedly allocating garbage.

---

## 7. Inlining and bounds checks

### 7.1 Inlining

**Inlining** replaces a function call with the body of the function. It removes the call overhead (a few nanoseconds: saving registers, jumping, setting up a frame), but its real value is that the inlined code can then be **optimised together with the caller**: constants propagate, dead branches disappear, values stop escaping (as you saw with `NewPointPtr` in 6.3), and bounds checks can be removed.

The Go compiler decides by itself. It gives every function a **cost** (roughly, the number of syntax-tree nodes) and inlines functions whose cost is at most the **budget of 80**. Calls to other functions add to the cost, and a few constructs make a function non-inlinable.

```go
// inl/inl.go
package inl

import "fmt"

func Add(a, b int) int { return a + b } // tiny: inlined

func Clamp(x, lo, hi int) int { // small, with branches: still inlined
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

//go:noinline
func AddNoInline(a, b int) int { return a + b } // the directive forbids it

func Big(xs []int) int { // too much code for the budget
	total := 0
	for i, x := range xs {
		switch {
		case x%15 == 0:
			total += x * 3
		case x%5 == 0:
			total += x * 2
		case x%3 == 0:
			total -= x
		default:
			total += i
		}
		if total > 1_000_000 {
			total %= 1_000_000
		}
		if total < -1_000_000 {
			total = -total % 1_000_000
		}
		total ^= x << (i % 7)
		total += Clamp(x, -10, 10) + Clamp(i, 0, 5) + Clamp(total, -99, 99)
	}
	return total
}

func Log(msg string) { fmt.Println("log:", msg) } // cost 80: just fits the budget

func WithRecover() (err error) { // defer: not inlined
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return nil
}

func Caller(x int) int {
	return Add(x, 1) + Clamp(x, 0, 100) // mid-stack: both calls disappear
}
```

`-gcflags=-m=2` prints every decision with its cost:

```bash
go build -gcflags=-m=2 ./inl 2>&1 | grep -E "cannot inline|can inline"
```

```text
inl/inl.go:5:6: can inline Add with cost 4 as: func(int, int) int { return a + b }
inl/inl.go:7:6: can inline Clamp with cost 14 as: func(int, int, int) int { if x < lo { return lo }; if x > hi { return hi }; return x }
inl/inl.go:18:6: cannot inline AddNoInline: marked go:noinline
inl/inl.go:20:6: cannot inline Big: function too complex: cost 136 exceeds budget 80
inl/inl.go:45:6: can inline Log with cost 80 as: func(string) { fmt.Println(... argument...) }
inl/inl.go:47:6: cannot inline WithRecover: unhandled op DEFER
inl/inl.go:48:8: cannot inline WithRecover.func1: call to recover
inl/inl.go:56:6: can inline Caller with cost 29 as: func(int) int { return Add(x, 1) + Clamp(x, 0, 100) }
```

And `-gcflags=-m` shows where calls were actually inlined:

```text
inl/inl.go:40:17: inlining call to Clamp
inl/inl.go:40:37: inlining call to Clamp
inl/inl.go:40:54: inlining call to Clamp
inl/inl.go:45:35: inlining call to fmt.Println
inl/inl.go:50:20: inlining call to fmt.Errorf
inl/inl.go:50:20: inlining call to errors.New
inl/inl.go:57:12: inlining call to Add
inl/inl.go:57:26: inlining call to Clamp
```

Notice:

- `Big` cannot be inlined, but the three `Clamp` calls **inside** it are.
- `Caller` is inlinable even though it calls two functions: this is **mid-stack inlining** (since Go 1.12). Inlined calls cost little, so a chain of small functions collapses into one.
- `fmt.Println` and `fmt.Errorf` are themselves small wrappers, so they inline (the work they call does not).

### 7.2 What prevents inlining

| Blocker | Message (in `-m=2`) |
| --- | --- |
| Cost over 80 | `function too complex: cost N exceeds budget 80` |
| `//go:noinline` | `marked go:noinline` |
| `defer` | `unhandled op DEFER` |
| `recover()` | `call to recover` |
| `go` statements | `unhandled op GO` |
| Calls through function values or interfaces | The **callee** is unknown, so it cannot be inlined (PGO can help, section 8) |
| Recursive functions | Never inlined into themselves (a caller may still inline one level) |
| Functions with `//go:norace`, `//go:nosplit`, `//go:uintptrkeepalive`, cgo calls | Special cases |

The list of blockers shrinks with almost every release: `select`, `for` loops, labelled `break`/`continue` and closures were blockers once and are inlinable now, so always check with `-m=2` instead of memorising. An experimental inliner that gives more budget to calls inside loops and less to calls on panic paths exists behind `GOEXPERIMENT=newinliner` (since Go 1.22, still off by default). **Profile-guided optimisation** (section 8) raises the budget to 2000 for call sites that a profile shows are hot.

### 7.3 Helping the inliner (and when not to)

- **Split the fast path from the slow path.** Keep the common case small and inlinable; move the rare, big case into a separate function:

```go
// Fast path is tiny and inlinable; the rare growth case is a separate call.
func (b *Buffer) AppendByte(c byte) {
	if len(b.buf) < cap(b.buf) {
		b.buf = append(b.buf, c)
		return
	}
	b.growAndAppend(c) // rare: its size no longer counts against AppendByte's budget
}
```

The standard library does this everywhere (`sync.Mutex.Lock` → `lockSlow`, `sync.Once.Do` → `doSlow`). Other advice:

- **Do not chase the budget by hand** in normal code. Readability wins unless a profile says this call matters.
- **`//go:noinline`** is for benchmarks and tests (to stop the compiler from optimising away what you measure), not for production tuning.
- `-gcflags=-l` disables inlining (used by debuggers; see [Delve in 08.tooling](../08.tooling/README.md#6-debugging-with-delve)). Never benchmark with it.

### 7.4 Bounds checks

Go is memory-safe: every `s[i]` checks `0 <= i < len(s)` and panics otherwise. The check is a compare and a branch, usually cheap and perfectly predicted. But in tight loops over bytes it can matter, and it blocks some other optimisations.

The compiler's **prove** pass removes checks it can prove are unnecessary: this is **bounds-check elimination (BCE)**. To see the checks that remain:

```go
// bce/bce.go
package bce

// SumRange: range never goes out of bounds, so no checks.
func SumRange(s []int) int {
	t := 0
	for _, v := range s {
		t += v
	}
	return t
}

// SumIndex: i < len(s) is proved by the loop condition.
func SumIndex(s []int) int {
	t := 0
	for i := 0; i < len(s); i++ {
		t += s[i]
	}
	return t
}

// Uint32 reads 4 bytes: the compiler checks every index.
func Uint32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// Uint32Hint checks once: after b[3] succeeds, b[0..2] are safe.
func Uint32Hint(b []byte) uint32 {
	_ = b[3] // bounds check hint
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// Dot: a[i] is safe (range over a), but b may be shorter than a.
func Dot(a, b []float64) float64 {
	t := 0.0
	for i := range a {
		t += a[i] * b[i]
	}
	return t
}

// DotHint: one check before the loop proves len(b) >= len(a).
func DotHint(a, b []float64) float64 {
	b = b[:len(a)] // panics here if b is too short, then no checks in the loop
	t := 0.0
	for i := range a {
		t += a[i] * b[i]
	}
	return t
}

// Lookup with a mask: i&255 is always < 256 == len(table).
func Lookup(table *[256]byte, i int) byte {
	return table[i&255]
}

// LookupUnsafe: any int could be out of range.
func LookupUnsafe(table []byte, i int) byte {
	return table[i]
}
```

```bash
go build -gcflags=-d=ssa/check_bce/debug=1 ./bce
```

```text
# example.com/perf/bce
bce/bce.go:23:17: Found IsInBounds
bce/bce.go:23:32: Found IsInBounds
bce/bce.go:23:50: Found IsInBounds
bce/bce.go:23:69: Found IsInBounds
bce/bce.go:28:7: Found IsInBounds
bce/bce.go:36:16: Found IsInBounds
bce/bce.go:43:7: Found IsSliceInBounds
bce/bce.go:58:14: Found IsInBounds
```

Each line is a check that is still in the machine code (`IsInBounds` for an index, `IsSliceInBounds` for a slice expression):

| Function | Checks | Why |
| --- | --- | --- |
| `SumRange`, `SumIndex` | none | The loop proves `i < len(s)` |
| `Uint32` (line 23) | 4 | Each index is checked separately |
| `Uint32Hint` (line 28) | 1 | After `_ = b[3]` succeeds, `len(b) >= 4` is known |
| `Dot` (line 36) | 1 per iteration | Nothing says `len(b) >= len(a)` |
| `DotHint` (line 43) | 1, before the loop | `b = b[:len(a)]` proves it; the loop is check-free |
| `Lookup` | none | `i&255` is in `[0, 255]` and the array has 256 elements |
| `LookupUnsafe` (line 58) | 1 | Nothing is known about `i` |

Patterns the prover understands: `for i := range s`, `for i := 0; i < len(s); i++`, a check of the **largest** index first, reslicing to a known length (`b = b[:n]`), masking with a constant smaller than the array length, `i % len(s)` with non-negative `i` (use `uint`), and comparisons already done in an `if`. The `encoding/binary` package (`binary.LittleEndian.Uint32(b)`) already uses the hint trick, and the compiler turns its four loads into **one** 32-bit load.

### 7.5 Did it matter?

```go
// bce/bce_test.go
package bce

import "testing"

var xs, ys = make([]float64, 1024), make([]float64, 1024)

func BenchmarkDot(b *testing.B) {
	b.Run("impl=checked", func(b *testing.B) {
		for b.Loop() {
			Dot(xs, ys)
		}
	})
	b.Run("impl=hint", func(b *testing.B) {
		for b.Loop() {
			DotHint(xs, ys)
		}
	})
}
```

```text
      │   checked   │              hint              │
      │   sec/op    │    sec/op     vs base          │
Dot-4   560.9n ± 6%   539.1n ± 14%  ~ (p=0.436 n=10)
```

**No significant difference.** On a modern CPU, a bounds check that never fails is a perfectly predicted branch, and this loop is limited by the chain of floating-point additions, not by the checks. This is the normal result: removing bounds checks helps in a few very tight loops over bytes (parsers, hashing, compression, image processing), and helps the compiler vectorise or combine loads. Measure before you clutter code with hints.

> `-gcflags=-B` disables all bounds checks. It is useful to measure the **upper limit** of what BCE could give you, and dangerous for anything else: out-of-range accesses then read or corrupt arbitrary memory.

### 7.6 Other compiler diagnostics

| Flag | Shows |
| --- | --- |
| `-gcflags=-m`, `-m=2` | Escape analysis and inlining |
| `-gcflags=-d=ssa/check_bce/debug=1` | Remaining bounds checks |
| `-gcflags=-d=nil` | Nil checks the compiler removed |
| `-gcflags=-S` | The generated assembly (see [reading Go assembly](../06.unsafe-cgo-assembly/README.md)) |
| `GOSSAFUNC=Name go build` | Writes `ssa.html`: every compiler pass for function `Name` |
| `go tool objdump -s 'Name' binary` | Disassembly of the final binary |
| `go build -gcflags=-json=0,dir` | Machine-readable optimisation report (used by editors such as `gopls`) |

`gopls` can show these diagnostics in your editor: enable the "compiler optimization details" code lens (see [gopls in 08.tooling](../08.tooling/README.md#5-gopls-power-features)).

### 7.7 Practice

1. Find the cost of `strings.HasPrefix` and `bytes.Equal` with `go build -gcflags=-m=2` on a file that calls them. Which standard library functions in your own hot path are not inlined, and why?
2. Write a function that is just over the budget. Split it into a fast path and a slow path, and confirm with `-m=2` that the fast path inlines.
3. Write a function that reads a big-endian `uint64` from `b[i:]`. Make it check-free with a reslice. Compare with `binary.BigEndian.Uint64`.
4. Benchmark a byte-counting loop (`count bytes equal to '\n'`) with and without a bounds check. Then compare with `bytes.Count`. Which wins, and why (hint: section 10)?

---

## 8. Profile guided optimisation

### 8.1 The idea

The compiler normally knows nothing about how your program runs: every call site looks equally important, so it uses one inlining budget for all of them and never guesses which concrete type sits behind an interface. **Profile-guided optimisation (PGO)** gives the compiler a **CPU profile from a real run**, so it can optimise the code that is actually hot.

PGO is fully supported since **Go 1.21**. Typical gains are **2-14%** of CPU time for real programs, for free, without changing code. What the compiler does with the profile today (the list grows over releases):

| Optimisation | What happens |
| --- | --- |
| **Hot inlining** | Call sites that are hot in the profile get an inlining budget of 2000 instead of 80, so bigger functions get inlined where it matters |
| **Devirtualisation** | For a hot interface (or function-value) call, if the profile shows one concrete type dominates, the compiler adds a fast path: `if c, ok := s.(Circle); ok { c.Area() (inlined) } else { s.Area() }` |

### 8.2 The workflow

```text
  1. build normally ──> 2. run in production (or a realistic load) ──> 3. collect a CPU profile
          ^                                                                    │
          └──── 5. rebuild: go build picks up default.pgo ── 4. save as default.pgo next to main
```

1. Build and deploy without PGO.
2. Let it run under **representative** load.
3. Collect a CPU profile: `curl -o cpu.pprof 'http://host:6060/debug/pprof/profile?seconds=30'` or `pprof.StartCPUProfile`.
4. Save it as **`default.pgo` in the main package's directory** and commit it to version control.
5. Build as usual. `go build` uses `-pgo=auto` by default, which picks up `default.pgo` from the main package's directory.
6. Repeat from time to time with profiles from the PGO-built binary.

### 8.3 Example

A small module with an interface call in a hot loop and a function too big to inline:

```go
// geo/geo.go (module example.com/pgo)
// Package geo computes statistics over shapes.
package geo

import "math"

type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }
func (r Rect) Area() float64   { return r.W * r.H }

// Score is called for every shape. It is too big to inline normally.
func Score(s Shape, weight float64) float64 {
	a := s.Area() // interface call: dynamic dispatch
	switch {
	case a > 1000:
		a = 1000 + math.Log(a-999)
	case a < 1:
		a = math.Sqrt(a)
	}
	if weight > 10 {
		weight = 10 + math.Log1p(weight-10)
	}
	if weight < 0 {
		weight = 0
	}
	v := a * weight
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

// Total sums the scores of all shapes.
func Total(shapes []Shape, weights []float64) float64 {
	t := 0.0
	for i, s := range shapes {
		t += Score(s, weights[i%len(weights)])
	}
	return t
}

// Make builds n shapes; most of them are circles.
func Make(n int) []Shape {
	out := make([]Shape, n)
	for i := range out {
		if i%10 == 0 {
			out[i] = Rect{float64(i % 7), float64(i % 13)}
		} else {
			out[i] = Circle{float64(i % 17)}
		}
	}
	return out
}
```

```go
// cmd/shapes/main.go
// Command shapes is a long-running workload we want to optimise with PGO.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"time"

	"example.com/pgo/geo"
)

func main() {
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}

	shapes := geo.Make(10_000)
	weights := []float64{0.5, 1, 2, 4, 8, 16}
	start := time.Now()
	runs, t := 0, 0.0
	for time.Since(start) < 5*time.Second { // a "production" run
		t += geo.Total(shapes, weights)
		runs++
	}
	fmt.Printf("%d runs, checksum %.0f\n", runs, t/float64(runs))
}
```

Collect the profile straight into `default.pgo`, then rebuild:

```bash
go build -o shapes ./cmd/shapes
./shapes -cpuprofile cmd/shapes/default.pgo
go build -o shapes ./cmd/shapes          # now uses cmd/shapes/default.pgo
go version -m shapes | grep pgo
```

```text
53942 runs, checksum 11734597
	build	-pgo=/tmp/perf/pgo/cmd/shapes/default.pgo
```

The binary records which profile it was built with. Compare the compiler's decisions without and with the profile:

```bash
go build -gcflags=example.com/pgo/geo=-m -pgo=off ./cmd/shapes 2>&1 | grep -E "Score|devirtual|Area"
```

```text
geo/geo.go:13:6: can inline Circle.Area
geo/geo.go:14:6: can inline Rect.Area
<autogenerated>:1: inlining call to Circle.Area
<autogenerated>:1: inlining call to Rect.Area
```

```bash
go build -gcflags=example.com/pgo/geo=-m -pgo=cmd/shapes/default.pgo ./cmd/shapes 2>&1 | grep -E "Score|devirtual|Area"
```

```text
geo/geo.go:18:13: PGO devirtualizing interface call s.Area to Circle.Area
geo/geo.go:13:6: can inline Circle.Area
geo/geo.go:14:6: can inline Rect.Area
geo/geo.go:17:6: can inline Score
geo/geo.go:18:13: inlining call to Circle.Area
geo/geo.go:42:13: inlining call to Score
<autogenerated>:1: inlining call to Circle.Area
<autogenerated>:1: inlining call to Rect.Area
```

With the profile, the compiler:

1. **Devirtualised** `s.Area()` to `Circle.Area` (90% of the shapes are circles) and inlined it.
2. **Inlined `Score`** into `Total`, although `Score` is over the normal budget, because the profile says that call is hot.

### 8.4 Measuring the gain

For tests and benchmarks of a non-main package, pass the profile with `-pgo=file` (`-pgo=auto` only looks next to main packages):

```bash
go test -run '^$' -bench . -count 10 -pgo=off ./geo > nopgo.txt
go test -run '^$' -bench . -count 10 -pgo=cmd/shapes/default.pgo ./geo > withpgo.txt
benchstat nopgo.txt withpgo.txt
```

```text
        │  nopgo.txt  │            withpgo.txt             │
        │   sec/op    │   sec/op     vs base               │
Total-4   86.72µ ± 4%   81.70µ ± 2%  -5.79% (p=0.000 n=10)
```

About 6% faster without touching the source code. Real services usually see 2-14%, depending on how much time is spent in calls that can be inlined or devirtualised.

### 8.5 Practical questions

| Question | Answer |
| --- | --- |
| Where does the profile go? | `default.pgo` in the **main package** directory. Each main package (each binary) can have its own. Or pass `-pgo=/path/to/file` explicitly. |
| Which profile format? | A normal pprof **CPU** profile. Other profile types are not used. |
| How long to profile? | Long enough to be representative: 30 s to a few minutes is typical. |
| What if the profile is from an older version of the code? | PGO is designed to be **robust to stale profiles**: renamed or changed functions just lose their optimisation; nothing breaks. Refresh profiles regularly (with each release, or monthly). |
| Profile from many instances? | Merge them: `go tool pprof -proto a.pprof b.pprof > merged.pprof`. Merged profiles from many machines represent the fleet better. |
| Profile from a PGO-built binary? | Fine, and recommended: the iterative workflow converges. Go's PGO is designed to avoid "oscillating" between builds. |
| Is the build slower? | Yes, somewhat, especially the first build (dependencies are rebuilt with the profile). Later builds are cached. |
| Is the binary bigger? | A little, because of extra inlining. |
| Does it change behaviour? | No. PGO only changes optimisation decisions, never semantics. |
| Turning it off | `go build -pgo=off` |
| Tests | `go test` also uses `-pgo=auto`, but tests rarely have a `default.pgo` next to them. Pass `-pgo=file` explicitly as above. |
| Libraries | A library cannot ship a profile for its users: the **main** package's profile applies to the whole build, including all dependencies. |

### 8.6 Merging and checking profiles

```bash
go tool pprof -proto a.pprof b.pprof > merged.pprof
go tool pprof -top -nodecount 3 merged.pprof
```

```text
File: shapes
Build ID: 4ce6efed216d629fadc67a86262eb0b188b0315f
Type: cpu
Time: 2026-12-14 17:11:59 UTC
Duration: 10s, Total samples = 10s (  100%)
Showing nodes accounting for 8.50s, 85.00% of 10s total
Dropped 16 nodes (cum <= 0.05s)
Showing top 3 nodes out of 13
      flat  flat%   sum%        cum   cum%
     3.36s 33.60% 33.60%      8.76s 87.60%  example.com/pgo/geo.Score
```

(Here the same 5-second profile was merged twice, so the durations add up to 10 s.)

### 8.7 Pitfalls

- **Unrepresentative profiles**: a profile of a benchmark or of startup only optimises that. Profile real traffic.
- **Expecting miracles**: PGO is a few percent. It complements, never replaces, the fixes from sections 2-7.
- **Forgetting to commit** `default.pgo`: CI builds then differ from local builds. Commit it, and say in the commit message where it came from.
- **One profile for several very different binaries**: each binary should get its own profile.
- **Huge profile files**: profiles of large services can be several MB; that is fine to commit, but do not commit dozens of them. Merge instead.

### 8.8 Practice

1. Add `default.pgo` to one of your own command-line tools. Compare the binary size and benchmark before and after.
2. Change `Make` so that 50% of shapes are `Rect`. Collect a new profile. Does the compiler still devirtualise? To which type?
3. Collect two profiles under different workloads, merge them, and build with the merged profile.
4. Explain why a library cannot benefit from PGO on its own.

---

## 9. Cache-friendly code

### 9.1 Memory is slow, caches are fast

A modern CPU can do several operations per nanosecond, but fetching data from main memory (RAM) takes around **100 ns**. To hide this, CPUs have small, fast **caches** close to each core. Typical numbers (they vary by CPU; treat them as orders of magnitude):

| Where the data is | Typical size | Typical latency |
| --- | --- | --- |
| Register | a few hundred bytes | 0 cycles |
| L1 cache (per core) | 32-64 KiB | ~1 ns (4-5 cycles) |
| L2 cache (per core) | 256 KiB-2 MiB | ~3-5 ns |
| L3 cache (shared) | 8-100+ MiB | ~10-20 ns |
| Main memory (RAM) | GBs | ~60-100+ ns |

Three facts drive everything in this section:

1. **Data moves in cache lines** of **64 bytes** (on most x86-64 and many ARM CPUs; 128 bytes on Apple M-series). Reading one byte brings its whole 64-byte line into the cache, so the neighbouring bytes are then free.
2. **The hardware prefetcher** detects sequential (and simple strided) access and loads the next lines **before** you ask. Sequential access over an array is fast even when it does not fit in the cache; random access is not.
3. **Cores share cache lines through a coherence protocol.** When one core writes to a line, other cores' copies are invalidated. Two cores writing to the same line take turns owning it, even if they write different bytes.

So: **use every byte you load, access memory in order, and do not let cores write to the same line**.

### 9.2 Four experiments

All four are in one package. Each benchmark compares two layouts of the same data:

```go
// Package cache shows how memory layout changes speed.
package cache

import (
	"sync"
	"sync/atomic"
)

const N = 2048

// Grid is N×N ints stored row by row (row-major), as Go stores arrays.
type Grid [N][N]int32

func (g *Grid) SumRows() (t int32) { // walks memory in order
	for r := range N {
		for c := range N {
			t += g[r][c]
		}
	}
	return t
}

func (g *Grid) SumCols() (t int32) { // jumps N*4 bytes on every step
	for c := range N {
		for r := range N {
			t += g[r][c]
		}
	}
	return t
}

// Array of structs: each particle's fields are together.
type Particle struct {
	X, Y, Z    float64
	VX, VY, VZ float64
	Mass       float64
	Alive      bool
}

func CountAliveAoS(ps []Particle) (n int) {
	for i := range ps {
		if ps[i].Alive { // loads a 64-byte cache line to use 1 byte
			n++
		}
	}
	return n
}

// Struct of arrays: each field is its own slice.
type Particles struct {
	X, Y, Z    []float64
	VX, VY, VZ []float64
	Mass       []float64
	Alive      []bool
}

func CountAliveSoA(ps *Particles) (n int) {
	for _, alive := range ps.Alive { // every byte loaded is used
		if alive {
			n++
		}
	}
	return n
}

// Linked list vs slice.
type Node struct {
	Val  int
	Next *Node
}

func SumList(n *Node) (t int) {
	for ; n != nil; n = n.Next {
		t += n.Val
	}
	return t
}

func SumSlice(s []int) (t int) {
	for _, v := range s {
		t += v
	}
	return t
}

// False sharing: counters that different goroutines write.
type Counters struct {
	c [4]atomic.Int64 // 8 bytes each: all four share one cache line
}

type PaddedCounters struct {
	c [4]struct {
		atomic.Int64
		_ [56]byte // fill the rest of the 64-byte line
	}
}

func Hammer(add func(i int), workers, perWorker int) {
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for range perWorker {
				add(w)
			}
		})
	}
	wg.Wait()
}
```

```go
package cache

import (
	"math/rand/v2"
	"testing"
)

var grid = new(Grid)

func BenchmarkGrid(b *testing.B) {
	b.Run("order=rows", func(b *testing.B) {
		for b.Loop() {
			grid.SumRows()
		}
	})
	b.Run("order=cols", func(b *testing.B) {
		for b.Loop() {
			grid.SumCols()
		}
	})
}

const P = 1 << 20 // about a million particles: 64 MiB as AoS

func BenchmarkAlive(b *testing.B) {
	aos := make([]Particle, P)
	soa := &Particles{Alive: make([]bool, P)}
	b.Run("layout=AoS", func(b *testing.B) {
		for b.Loop() {
			CountAliveAoS(aos)
		}
	})
	b.Run("layout=SoA", func(b *testing.B) {
		for b.Loop() {
			CountAliveSoA(soa)
		}
	})
}

func BenchmarkTraverse(b *testing.B) {
	const n = 1 << 18
	s := make([]int, n)
	// Allocate nodes, then link them in random order, as a long-lived
	// list ends up after many inserts and deletes.
	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{Val: i}
	}
	rand.Shuffle(n, func(i, j int) { nodes[i], nodes[j] = nodes[j], nodes[i] })
	for i := range n - 1 {
		nodes[i].Next = nodes[i+1]
	}
	head := nodes[0]
	b.Run("ds=slice", func(b *testing.B) {
		for b.Loop() {
			SumSlice(s)
		}
	})
	b.Run("ds=list", func(b *testing.B) {
		for b.Loop() {
			SumList(head)
		}
	})
}

func BenchmarkCounters(b *testing.B) {
	b.Run("layout=packed", func(b *testing.B) {
		var c Counters
		for b.Loop() {
			Hammer(func(i int) { c.c[i].Add(1) }, 4, 100_000)
		}
	})
	b.Run("layout=padded", func(b *testing.B) {
		var c PaddedCounters
		for b.Loop() {
			Hammer(func(i int) { c.c[i].Add(1) }, 4, 100_000)
		}
	})
}
```

```bash
go test -run '^$' -bench . -count 6 ./cache > cache.txt
benchstat -filter '.name:Grid' -col /order cache.txt
benchstat -filter '.name:Alive' -col /layout cache.txt
benchstat -filter '.name:Traverse' -col /ds cache.txt
benchstat -filter '.name:Counters' -col /layout cache.txt
```

```text
       │     rows     │                 cols                 │
       │    sec/op    │    sec/op     vs base                │
Grid-4   1.400m ± 53%   3.531m ± 15%  +152.17% (p=0.002 n=6)

        │     AoS     │                SoA                 │
        │   sec/op    │   sec/op     vs base               │
Alive-4   431.5µ ± 2%   284.4µ ± 6%  -34.08% (p=0.002 n=6)

           │    slice     │                  list                   │
           │    sec/op    │     sec/op      vs base                 │
Traverse-4   87.69µ ± 16%   8396.46µ ± 86%  +9475.54% (p=0.002 n=6)

           │    packed     │               padded               │
           │    sec/op     │   sec/op     vs base               │
Counters-4   10815.2µ ± 9%   765.5µ ± 5%  -92.92% (p=0.002 n=6)
```

The numbers are noisy (memory benchmarks are very sensitive to what else the machine does; in another run the AoS/SoA gap was 91%), but the direction is always the same. Same work, same data, only the **memory access pattern** changed.

### 9.3 Row-major vs column-major (2.5× slower)

Go stores `[N][N]int32` **row by row**: `g[0][0], g[0][1], ... g[0][N-1], g[1][0], ...`. `SumRows` walks memory in order: each 64-byte line gives 16 useful `int32`s and the prefetcher streams ahead. `SumCols` jumps `N*4 = 8 KiB` on every step: each access touches a different cache line, and uses only 4 bytes of it.

Rule: **make the innermost loop walk the last index**. The same applies to images (`pixels[y*width+x]`: loop over `x` inside), matrices and any 2D data you flatten into one slice.

### 9.4 Array of structs vs struct of arrays (AoS vs SoA)

`Particle` is 64 bytes (7 `float64` plus a `bool`, padded). To count alive particles, the AoS loop loads 64 bytes per particle to use **1** byte. The SoA layout keeps all `Alive` flags together, so one cache line holds 64 flags and every loaded byte is used.

| Layout | Good for | Bad for |
| --- | --- | --- |
| **AoS** `[]Particle` | Code that uses **all** fields of one item together (update one particle) | Loops that touch **one field** of many items |
| **SoA** `struct{ X, Y []float64; ... }` | Loops over one or two fields of many items; SIMD (section 10) | Adding/removing items (must update every slice); passing "one item" around |
| **Hot/cold split** | Keep frequently used fields in a small struct, rarely used ones in a separate struct or slice | Slightly more code |

Database engines, game engines and analytics code use SoA ("columnar") layouts for exactly this reason. For most business code, AoS is clearer and fine.

### 9.5 Pointer chasing: linked list vs slice (~100× slower)

`SumSlice` reads 262,144 ints sequentially: the prefetcher keeps the data flowing. `SumList` follows pointers. Each `n.Next` points to a **random** place in memory (the nodes were linked in shuffled order, like a long-lived list after many inserts and deletes), so the CPU cannot prefetch, and every step waits for main memory. Each node also carries an 8-byte pointer that is pure overhead.

The same cost hides in:

- `[]*T` instead of `[]T` (each element is a pointer to somewhere else),
- trees and graphs built from individually allocated nodes,
- maps (a hash lookup is a jump to a random bucket),
- interfaces holding pointers (one more indirection).

Prefer **slices of values**, **indexes instead of pointers** (`children []int32` into a node slice), and allocate related objects together. For small collections, a slice with a linear search often beats a map: for up to a few dozen elements, scanning a contiguous slice is faster than hashing.

### 9.6 False sharing (14× slower)

`Counters` has four `atomic.Int64` counters next to each other: 32 bytes, all in **one** cache line. Four goroutines each increment **their own** counter, so there is no logical sharing at all. But the hardware shares the line: every increment by one core invalidates the line in the other three cores, and they queue up to get it back. This is **false sharing**.

`PaddedCounters` puts each counter on its own 64-byte line with padding, and the slowdown disappears. In section 4 the `Sharded` counter used the same trick for its shards.

```go
type PaddedCounters struct {
	c [4]struct {
		atomic.Int64
		_ [56]byte // fill the rest of the 64-byte line
	}
}
```

Notes:

- `golang.org/x/sys/cpu` provides `cpu.CacheLinePad`, a padding type sized for the current architecture, so you do not hard-code 64.
- Pad only **written** data shared by goroutines on different cores. Padding read-only data wastes cache.
- Some CPUs prefetch pairs of lines (128 bytes). If padding to 64 bytes does not help enough, try 128.
- False sharing is invisible in CPU profiles (they show time in the increment itself). Suspect it when adding cores makes per-goroutine work **slower**.

### 9.7 Struct layout and size

The order of fields changes a struct's size because of alignment padding:

```go
type Bad struct {
	a bool  // 1 byte + 7 bytes padding
	b int64 // 8 bytes
	c bool  // 1 byte + 7 bytes padding
} // 24 bytes

type Good struct {
	b int64 // 8 bytes
	a bool  // 1 byte
	c bool  // 1 byte + 6 bytes padding
} // 16 bytes
```

Smaller structs mean more items per cache line. The [struct padding and alignment lesson](../02.memory/README.md) covers the rules; the `fieldalignment` analyzer (from `golang.org/x/tools`, also available in `gopls` and `golangci-lint` via `govet`) suggests a better order. Do not reorder fields of every struct: reorder hot, numerous ones.

### 9.8 Other cache-friendly habits

| Habit | Why |
| --- | --- |
| Process data in **batches** | One pass over a batch keeps it in cache; one item at a time through many stages evicts it between stages |
| Prefer smaller types where values allow (`int32`, `uint16`, `float32`) | Twice as many per cache line; SIMD lanes double too |
| Reuse buffers (section 6) | A reused buffer is already in cache; a fresh one is cold |
| Keep goroutines working on their own data | Merge results at the end instead of sharing a structure |
| Avoid huge working sets in hot loops | If it does not fit in L2/L3, restructure into blocks ("tiling"): process one block of a matrix at a time |
| Sorting before processing | Sorted keys turn random lookups into sequential ones |

### 9.9 Practice

1. Write a matrix multiplication `C = A × B` for 512×512 `float64` matrices with the `i, j, k` loop order and with `i, k, j`. Benchmark both. Explain the difference in terms of access patterns.
2. Measure `[]*Point` (individually allocated) vs `[]Point` for summing a field over a million points.
3. Remove the padding from `hits.Sharded` (section 4) and benchmark with `-cpu 4`. Is false sharing visible there?
4. Find the smallest field order for `struct { a bool; b float64; c int16; d *int; e bool }` and check it with `unsafe.Sizeof`.

---

## 10. SIMD

### 10.1 What SIMD is

**SIMD** (Single Instruction, Multiple Data) instructions work on a whole **vector** of values at once. One AVX2 instruction adds 8 `float32`s; one AVX-512 instruction adds 16. For loops that do the same arithmetic on many numbers (dot products, image filters, checksums, searching bytes, parsing), this can be several times faster.

```text
scalar:  a0+b0   a1+b1   a2+b2   a3+b3   a4+b4   a5+b5   a6+b6   a7+b7     8 instructions

SIMD:   ┌──────────────────────────────────────────────────────────────┐
        │ a0  a1  a2  a3  a4  a5  a6  a7 │ + │ b0  b1 ... b7 │          1 instruction
        └──────────────────────────────────────────────────────────────┘
```

| Vector width | Lanes of `float32` | x86-64 | ARM64 | WebAssembly |
| --- | --- | --- | --- | --- |
| 128 bits | 4 | SSE, AVX | Neon | SIMD128 |
| 256 bits | 8 | AVX, AVX2 | (SVE on some chips) | - |
| 512 bits | 16 | AVX-512 | (SVE on some chips) | - |

### 10.2 SIMD in Go: the options

For a long time Go had no SIMD in the language: the compiler does **not auto-vectorise** loops. You had three options, and they are still valid:

1. **Use the standard library.** Many functions are already written in SIMD assembly for the main architectures: `bytes.IndexByte`, `bytes.Count`, `bytes.Equal`, `strings.Index`, `strings.Count`, `crypto/sha256`, `crypto/aes`, `hash/crc32`, `math/big`, `encoding/hex`... Calling `bytes.Count(b, []byte{'\n'})` is much faster than a hand-written loop. **Always check this first.**
2. **Write Go assembly**, often generated with [avo](https://github.com/mmcloughlin/avo). Fast, but hard to write, review and port; one version per architecture.
3. **cgo** to a C library with intrinsics. The call overhead (tens of ns) kills the benefit for small inputs.

Since **Go 1.26** there is a fourth option: SIMD from Go code, through **experimental** packages:

| Package | Since | What it is |
| --- | --- | --- |
| [`simd/archsimd`](https://pkg.go.dev/simd/archsimd) | Go 1.26 (amd64); Go 1.27 adds arm64 Neon and WebAssembly 128-bit, and revises the amd64 API | **Architecture-specific** vector types with fixed sizes: `Float32x4`, `Float32x8`, `Float32x16`, `Int8x16`, `Uint64x8`... Each method maps to one instruction. Not portable. |
| [`simd`](https://pkg.go.dev/simd) | Go 1.27 | **Portable, vector-size-agnostic** types: `Float32s`, `Int8s`, `Uint16s`... The length is chosen at run time for the CPU (at least 128 bits); on hardware without SIMD support it is emulated in Go. |

Both are enabled only when you build with **`GOEXPERIMENT=simd`**. Their APIs are **not covered by the Go 1 compatibility promise**: they may change in the next release (Go 1.27 already revised the amd64 `archsimd` API). Use them for experiments and for code you are ready to update; keep a scalar fallback.

### 10.3 Example: a dot product three ways

The scalar version is plain Go and is always compiled:

```go
// Package vec computes dot products three ways.
package vec

// DotScalar is the plain Go version: one multiply-add per step.
func DotScalar(a, b []float32) float32 {
	b = b[:len(a)]
	var t float32
	for i := range a {
		t += a[i] * b[i]
	}
	return t
}
```

The portable version uses `simd.Float32s`. It works on **every** architecture; the file is only compiled with the experiment on (the `goexperiment.simd` build tag):

```go
//go:build goexperiment.simd

package vec

import "simd"

// DotPortable uses the portable simd package (Go 1.27+, GOEXPERIMENT=simd).
// It runs on every architecture; the vector width is chosen at run time.
func DotPortable(a, b []float32) float32 {
	b = b[:len(a)]
	var acc simd.Float32s // zero vector
	i := 0
	for ; i+acc.Len() <= len(a); i += acc.Len() {
		x := simd.LoadFloat32s(a[i:])
		y := simd.LoadFloat32s(b[i:])
		acc = x.MulAdd(y, acc) // acc = x*y + acc, lane by lane
	}
	// Reduce the lanes to one number.
	var lanes [16]float32 // big enough for the widest vector (512 bits)
	acc.Store(lanes[:])
	var t float32
	for _, v := range lanes[:acc.Len()] {
		t += v
	}
	// The tail: fewer elements than one vector.
	for ; i < len(a); i++ {
		t += a[i] * b[i]
	}
	return t
}
```

The architecture-specific version uses 256-bit `archsimd.Float32x8` and checks CPU features at run time:

```go
//go:build goexperiment.simd && amd64

package vec

import "simd/archsimd"

// DotAVX2 uses 256-bit registers directly (8 float32 lanes).
// It needs AVX2 and FMA (MulAdd is a fused multiply-add instruction):
// call it only when both features are present.
func DotAVX2(a, b []float32) float32 {
	b = b[:len(a)]
	var acc archsimd.Float32x8
	i := 0
	for ; i+8 <= len(a); i += 8 {
		x := archsimd.LoadFloat32x8(a[i:])
		y := archsimd.LoadFloat32x8(b[i:])
		acc = x.MulAdd(y, acc)
	}
	var lanes [8]float32
	acc.Store(lanes[:])
	t := lanes[0] + lanes[1] + lanes[2] + lanes[3] + lanes[4] + lanes[5] + lanes[6] + lanes[7]
	for ; i < len(a); i++ {
		t += a[i] * b[i]
	}
	return t
}

// Dot picks the best version for this CPU.
func Dot(a, b []float32) float32 {
	if archsimd.X86.AVX2() && archsimd.X86.FMA() {
		return DotAVX2(a, b)
	}
	return DotScalar(a, b)
}
```

A test that compares every version with the scalar one, and a benchmark (`b.SetBytes` adds a throughput column):

```go
//go:build goexperiment.simd && amd64

package vec

import (
	"fmt"
	"math"
	"simd"
	"testing"
)

func data(n int) (a, b []float32) {
	a, b = make([]float32, n), make([]float32, n)
	for i := range n {
		a[i] = float32(i%10) / 10
		b[i] = float32(i%7) / 7
	}
	return a, b
}

func TestDot(t *testing.T) {
	t.Logf("vector bits: %d, emulated: %v", simd.VectorBitSize(), simd.Emulated())
	for _, n := range []int{0, 1, 7, 8, 9, 31, 1000} {
		a, b := data(n)
		want := DotScalar(a, b)
		for name, f := range map[string]func(a, b []float32) float32{
			"portable": DotPortable, "avx2": DotAVX2,
		} {
			got := f(a, b)
			// Different addition order gives slightly different rounding.
			if math.Abs(float64(got-want)) > 1e-3*math.Max(1, math.Abs(float64(want))) {
				t.Errorf("%s n=%d: got %v, want %v", name, n, got, want)
			}
		}
	}
}

func BenchmarkDot(b *testing.B) {
	x, y := data(4096)
	for _, impl := range []struct {
		name string
		f    func(a, b []float32) float32
	}{{"scalar", DotScalar}, {"portable", DotPortable}, {"avx2", DotAVX2}} {
		b.Run(fmt.Sprintf("impl=%s", impl.name), func(b *testing.B) {
			b.SetBytes(int64(len(x) * 4 * 2))
			for b.Loop() {
				impl.f(x, y)
			}
		})
	}
}
```

```bash
GOEXPERIMENT=simd go test -v -run TestDot ./vec
```

```text
    dot_test.go:22: vector bits: 512, emulated: false
--- PASS: TestDot (0.00s)
PASS
ok  	example.com/perf/vec	0.002s
```

```bash
GOEXPERIMENT=simd go test -run '^$' -bench . -benchmem -count 8 ./vec > vec.txt
benchstat -col /impl vec.txt
```

```text
      │    scalar    │              portable              │                avx2                │
      │    sec/op    │   sec/op     vs base               │   sec/op     vs base               │
Dot-4   2200.0n ± 2%   500.0n ± 1%  -77.27% (p=0.000 n=8)   685.9n ± 6%  -68.82% (p=0.000 n=8)

      │    scalar    │               portable               │                 avx2                  │
      │     B/s      │     B/s       vs base                │      B/s       vs base                │
Dot-4   13.87Gi ± 2%   61.03Gi ± 4%  +339.95% (p=0.000 n=8)   44.50Gi ± 11%  +220.74% (p=0.000 n=8)

      │   scalar   │           portable            │             avx2              │
      │    B/op    │    B/op     vs base           │    B/op     vs base           │
Dot-4   0.000 ± 0%   0.000 ± 0%  ~ (p=1.000 n=8) ¹   0.000 ± 0%  ~ (p=1.000 n=8) ¹
¹ all samples are equal
```

(The `allocs/op` table, also all zeros, is left out.) On this CPU, which has AVX-512, the portable version chose **512-bit** vectors (16 lanes) and is **4.4× faster** than scalar; the hand-written AVX2 version (8 lanes) is 3.2× faster. The portable code beat the "specialised" code because it adapts to the hardware.

You can limit the portable vector size with `GODEBUG=simd=<bits>`, which is handy for testing the code paths you would get on other machines:

| `GODEBUG` | `VectorBitSize()` | `impl=portable` time on this machine |
| --- | --- | --- |
| (none) | 512 | ~500 ns |
| `simd=256` | 256 | ~770 ns |
| `simd=128` | 128 | ~1240 ns |

### 10.4 How the code works

- **Load**: `simd.LoadFloat32s(s)` / `archsimd.LoadFloat32x8(s)` copy one vector's worth of elements from a slice (the slice must be long enough). `Load...Part` variants load fewer elements, fill the rest with zeros, and return how many were loaded: useful for tails.
- **Operate**: methods do lane-by-lane arithmetic: `Add`, `Sub`, `Mul`, `MulAdd` (fused multiply-add), `Min`, `Max`, `Sqrt`, comparisons that return **masks** (`Less` → `Mask32s`), and `IfElse`/`Masked` to select with a mask.
- **Store**: `v.Store(s)` writes the lanes back to a slice; `StorePart` writes only as many as fit.
- **Reduce**: there is no single "sum all lanes" method in the portable package yet; store the lanes and add them, or use `archsimd` methods such as `ConcatAddPairsGrouped` (the Go source's `simd/sum_amd64_test.go` shows how).
- **Tail**: when the length is not a multiple of the vector length, finish the last elements with scalar code (or `Load...Part`).
- **Zero value**: a zero `simd.Float32s` is a valid zero vector; `Broadcast...(x)` makes a vector with every lane set to `x`.
- **CPU features**: an `archsimd` method's documentation names the instruction and the CPU feature it needs (`MulAdd`: `VFMADD213PS`, feature **FMA**). Running it on a CPU without that feature crashes with an illegal-instruction fault, so check `archsimd.X86.AVX2()`, `.FMA()`, `.AVX512()` etc. **before** calling such code. The portable `simd` package does that for you.
- **Conversion**: `v.ToArch()` returns the underlying `archsimd` value (as `any`), and `simd.Float32sFromArch(x)` goes the other way, so you can mix portable code with an architecture-specific fast path.

### 10.5 Floating-point results differ slightly

The SIMD versions add the numbers **in a different order** (8 or 16 partial sums, then combined), and `MulAdd` rounds once instead of twice. Floating-point addition is not associative, so the results can differ in the last bits from the scalar loop. That is why the test compares with a tolerance instead of `==`. Integer SIMD gives exactly the same results.

### 10.6 Build setup and portability

- Put SIMD code in files with `//go:build goexperiment.simd` (and `&& amd64` for `archsimd` x86 code), and keep a scalar implementation for builds without the experiment. The `vec` package above builds with and without `GOEXPERIMENT=simd`, and for other architectures.
- Set the experiment for a whole module in CI with `GOEXPERIMENT=simd go build ./...`, or in `go env -w GOEXPERIMENT=simd` for your machine.
- Check the [package documentation](https://pkg.go.dev/simd/archsimd) of your Go version: names and methods are still changing between releases. The documentation also lists **known bugs** of the experiment (for example, SIMD-dependent package-level variable initialisers do not work yet).
- `GOAMD64=v3` (or `v4`) lets the compiler assume AVX2 (or AVX-512) everywhere in the binary, which also improves some non-SIMD code, but the binary then refuses to run on older CPUs.

### 10.7 When SIMD is worth it

| Worth trying | Not worth it |
| --- | --- |
| Long loops over numeric slices (thousands of elements) | Short slices (the setup and tail dominate) |
| The loop is the top of a CPU profile | Code that is not hot |
| Data is contiguous (`[]float32`, SoA layout, section 9) | Pointer chasing, maps, `[]*T` |
| Same operation on every element, few branches | Complex per-element logic |
| The standard library has no function for it | `bytes`, `strings`, `crypto`, `hash` already do it |

### 10.8 Practice

1. Write `Sum(xs []float32) float32` with the portable `simd` package and compare it with a scalar loop for sizes 7, 64 and 100,000.
2. Write `CountGreater(xs []int32, limit int32) int` using `Greater` masks. (Hint: convert the mask to integers and add, or use `IfElse` to select 1 or 0.)
3. Run your benchmark with `GODEBUG=simd=128` and `simd=256`. How does throughput scale with vector width?
4. Compare a hand-written byte-counting loop with `bytes.Count`. Why is the standard library already fast here?

---

## 11. Continuous profiling

### 11.1 Why profile all the time

Benchmarks and one-off profiles find problems you already suspect. Production has the problems you do not: a rare input that triggers a slow path, a dependency upgrade that doubled allocations, a memory leak that takes three days to show, a regression in a release nobody benchmarked. **Continuous profiling** means collecting profiles from production **all the time** (for example 10 seconds of CPU profile every minute, from every instance), storing them with labels (service, version, host, region), and querying them later:

- "What did the CPU profile look like **before and after** the 14:00 deploy?" → `-diff_base`
- "Which function allocates most **across the whole fleet**?" → merged profiles
- "What was the heap doing **just before** the out-of-memory kill?" → the last heap profile
- "Give me a representative profile for **PGO**" → section 8

Go's profilers are sampling-based and cheap enough for this (typically 1-5% CPU while a CPU profile is being collected, and nothing while not).

### 11.2 Exposing profiles safely with `net/http/pprof`

Importing `net/http/pprof` for its side effect (`import _ "net/http/pprof"`) registers handlers on **`http.DefaultServeMux`**. That is convenient, and **dangerous** if your public server uses the default mux: anyone could read your command line and goroutine dumps (which can reveal flags, file paths and internals), learn your code's structure from profiles, and start expensive CPU profiles and traces again and again. Profiles are for operators only.

The safe pattern: register the handlers yourself on a **separate mux**, served on a **separate port** bound to **localhost** (or an internal network behind authentication):

```go
// Command server is an app with a private profiling endpoint.
package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"runtime"
)

func main() {
	// Opt in to the profiles that are off by default.
	runtime.SetBlockProfileRate(10_000)  // ~1 sample per 10µs spent blocked
	runtime.SetMutexProfileFraction(100) // ~1 in 100 contention events

	// The public app: its own mux, so pprof is NOT exposed on it.
	app := http.NewServeMux()
	app.HandleFunc("GET /hash", func(w http.ResponseWriter, r *http.Request) {
		sum := sha256.Sum256([]byte(r.URL.Query().Get("s")))
		for range 2000 { // pretend this is expensive work
			sum = sha256.Sum256(sum[:])
		}
		fmt.Fprintf(w, "%x\n", sum[:4])
	})

	// The debug server: only on localhost, on another port.
	debug := http.NewServeMux()
	debug.HandleFunc("/debug/pprof/", pprof.Index) // also serves heap, goroutine, block, ...
	debug.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	debug.HandleFunc("/debug/pprof/profile", pprof.Profile)
	debug.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	debug.HandleFunc("/debug/pprof/trace", pprof.Trace)
	go func() {
		log.Println(http.ListenAndServe("127.0.0.1:6060", debug))
	}()

	log.Fatal(http.ListenAndServe(":8080", app))
}
```

```bash
curl -s localhost:8080/debug/pprof/ -o /dev/null -w "%{http_code}\n"   # public port
```

```text
404
```

The index page at `127.0.0.1:6060/debug/pprof/` lists every profile the process offers:

```text
allocs
block
cmdline
goroutine
goroutineleak
heap
mutex
profile
symbol
threadcreate
trace
full
```

(`full` is the link to `goroutine?debug=2`, the full goroutine dump.) The endpoints and their useful parameters:

| Endpoint | Returns | Parameters |
| --- | --- | --- |
| `/debug/pprof/profile` | CPU profile | `seconds=30` (default 30) |
| `/debug/pprof/heap` | Heap profile (in-use by default) | `gc=1` runs a GC first; `seconds=N` returns a delta profile over N seconds |
| `/debug/pprof/allocs` | Same data, alloc view by default | `seconds=N` delta |
| `/debug/pprof/goroutine` | All goroutine stacks | `debug=1` text grouped, `debug=2` full dump |
| `/debug/pprof/goroutineleak` | Leaked goroutines (Go 1.27+) | `debug=1` text |
| `/debug/pprof/block`, `/mutex` | Block / mutex profiles (empty unless rates are set) | `seconds=N` delta |
| `/debug/pprof/threadcreate` | Stacks that created OS threads | |
| `/debug/pprof/trace` | Execution trace | `seconds=1` (default 1) |
| `/debug/pprof/cmdline`, `/symbol` | Command line, symbol lookup | |

`go tool pprof` can read straight from a URL:

```bash
go tool pprof -http=:8081 'http://127.0.0.1:6060/debug/pprof/profile?seconds=30'
```

It saves a copy of every profile it downloads under `$HOME/pprof/`, so you can open it again later.

Notes on the server example:

- The CPU and trace endpoints keep the request open for the whole duration: give your HTTP server's `WriteTimeout` (if you set one on the debug server) more time than the longest profile.
- Only **one** CPU profile can run at a time per process. A second request gets an error while the first is running.
- Remote access: tunnel with `ssh -L 6060:127.0.0.1:6060 host` or `kubectl port-forward pod/x 6060`, instead of exposing the port.

### 11.3 A tiny continuous profiler

The core of every continuous profiling system is just a loop that fetches profiles and stores them with a timestamp:

```go
// Command collector saves a CPU and a heap profile from a service
// every interval, the core idea of continuous profiling.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	target := flag.String("target", "http://127.0.0.1:6060", "pprof base URL")
	dir := flag.String("dir", "profiles", "where to store profiles")
	every := flag.Duration("every", time.Minute, "time between collections")
	seconds := flag.Int("seconds", 10, "CPU profile duration")
	rounds := flag.Int("rounds", 0, "stop after this many rounds (0 = forever)")
	flag.Parse()

	if err := os.MkdirAll(*dir, 0o755); err != nil {
		log.Fatal(err)
	}
	client := &http.Client{Timeout: time.Duration(*seconds)*time.Second + 30*time.Second}
	for round := 1; *rounds == 0 || round <= *rounds; round++ {
		stamp := time.Now().UTC().Format("20060102T150405Z")
		fetch(client, fmt.Sprintf("%s/debug/pprof/profile?seconds=%d", *target, *seconds),
			filepath.Join(*dir, "cpu-"+stamp+".pb.gz"))
		fetch(client, *target+"/debug/pprof/heap", filepath.Join(*dir, "heap-"+stamp+".pb.gz"))
		if *rounds == 0 || round < *rounds {
			time.Sleep(*every)
		}
	}
}

func fetch(c *http.Client, url, path string) {
	resp, err := c.Get(url)
	if err != nil {
		log.Print(err) // a collector must never crash because the target is down
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("%s: %s", url, resp.Status)
		return
	}
	f, err := os.Create(path)
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	n, err := io.Copy(f, resp.Body)
	if err != nil {
		log.Print(err)
		return
	}
	log.Printf("saved %s (%d bytes)", path, n)
}
```

Run against the server above, under load (any HTTP load generator works; a shell loop of `curl` is enough to try it):

```bash
./bin/collector -dir profiles -every 1s -seconds 2 -rounds 2
```

```text
saved profiles/cpu-20261214T171816Z.pb.gz (7789 bytes)
saved profiles/heap-20261214T171816Z.pb.gz (3836 bytes)
saved profiles/cpu-20261214T171819Z.pb.gz (6558 bytes)
saved profiles/heap-20261214T171819Z.pb.gz (4884 bytes)
```

```bash
go tool pprof -top -nodecount 6 profiles/cpu-20261214T171819Z.pb.gz
```

```text
Showing top 6 nodes out of 131
      flat  flat%   sum%        cum   cum%
     110ms 22.00% 22.00%      110ms 22.00%  internal/runtime/syscall/linux.Syscall6
      90ms 18.00% 40.00%       90ms 18.00%  crypto/internal/fips140/sha256.blockSHANI
      70ms 14.00% 54.00%       70ms 14.00%  runtime.futex
      60ms 12.00% 66.00%       60ms 12.00%  runtime.memmove
      20ms  4.00% 70.00%      180ms 36.00%  crypto/internal/fips140/sha256.(*Digest).Sum
      10ms  2.00% 72.00%       10ms  2.00%  context.parentCancelCtx
```

(The syscall time is the HTTP server reading and writing sockets for many tiny requests; the hashing is the handler's work.)

Real systems add storage (object storage or a database), retention policies, labels, a query UI, and diffing across time and versions. Use an existing one instead of growing your own:

| System | Model |
| --- | --- |
| [Grafana Pyroscope](https://grafana.com/oss/pyroscope/) | Open source. Pulls from `/debug/pprof` endpoints (via Grafana Alloy) or receives pushes from an SDK |
| [Parca](https://www.parca.dev/) | Open source. Pulls pprof endpoints, or profiles everything on a host with eBPF (no code changes) |
| [Google Cloud Profiler](https://cloud.google.com/profiler/docs) | Managed. An agent library inside your process uploads profiles |
| Datadog, Grafana Cloud, Elastic, others | Commercial agents with the same ideas |

Pull-based systems need only the endpoints from 11.2; push-based ones need an agent library linked into your binary. eBPF-based profilers see every process on a host, but usually only CPU, not Go heap or block profiles.

### 11.4 Making profiles useful

| Practice | Why |
| --- | --- |
| Attach **labels**: service, version (commit), instance, region | So you can compare versions and find a bad canary |
| Use **pprof labels** in code (`pprof.Do`) for endpoint, tenant or job type | Lets you ask "CPU of `/search` only" (section 2.9) |
| Enable **block and mutex** profiling with sampling rates | They are free until enabled, cheap when sampled, and invaluable during incidents |
| Keep heap profiles around incidents | Out-of-memory problems are easiest to explain with the last heap profile before the crash |
| Add the **flight recorder** (section 5.6) for latency incidents | Profiles say where CPU went; the trace says what one slow request waited for |
| Feed fleet profiles into **PGO** (section 8) | Free speed-ups from the data you already collect |
| Alert on resource metrics, investigate with profiles | Profiles are for "why", metrics are for "when" |

### 11.5 Edge cases

| Situation | What to know |
| --- | --- |
| Overhead | CPU profiling at 100 Hz costs a few percent while active; heap profiling is always on at its sampling rate; block/mutex cost depends on the rates you choose |
| Containers with CPU limits | Profiles show CPU used, not throttling. Since Go 1.25, `GOMAXPROCS` follows the container CPU limit by default (see [GOMAXPROCS in containers](../04.scheduler/README.md)) |
| Short-lived jobs | Pull-based collection may miss them: profile in-process (`pprof.StartCPUProfile`) and upload at exit |
| Symbolization | Go profiles include function names, so they can be read anywhere. Stripped binaries (`-ldflags=-s`) still have the function table Go needs; keep the binary for `disasm` |
| Sensitive data | Heap profiles hold stack traces only, not memory contents, but goroutine dumps and `cmdline` can reveal arguments and labels. Treat all profiles as internal data |
| Profile size | CPU profiles of busy services are a few hundred KB; plan retention accordingly |

### 11.6 Practice

1. Add the debug server from 11.2 to an HTTP service of yours and fetch a CPU, heap and goroutine profile from it. Confirm that the public port does not serve them.
2. Extend the collector to also save `goroutine?debug=1` and `mutex` profiles, and to delete files older than one hour.
3. Run the collector while you deploy a deliberately slower version of a handler. Use `-diff_base` to find the change.
4. Run Pyroscope or Parca locally with Docker, point it at your service, and explore the flame graphs over time.

---

## 12. Quick reference

| You want to... | Do |
| --- | --- |
| Compare two versions statistically | `go test -run '^$' -bench . -count 10 > old.txt`, change, `> new.txt`, `benchstat old.txt new.txt` |
| Compare implementations in one run | `b.Run("impl=x", ...)` + `benchstat -col /impl file.txt` |
| Guard allocations in CI | `testing.AllocsPerRun(100, f)` in a normal test |
| CPU profile of a benchmark | `go test -run '^$' -bench X -cpuprofile cpu.out ./pkg` |
| CPU profile of a program | `pprof.StartCPUProfile(f)` + `defer pprof.StopCPUProfile()` |
| Read a profile | `go tool pprof -top [-cum] cpu.out`, `-list Func`, `-peek Func`, `-http=:8081` (flame graph default since Go 1.26) |
| Compare profiles | `-diff_base old.out new.out` (different runs), `-base` (same process, later snapshot) |
| Slice a profile by labels | `pprof.Do(ctx, pprof.Labels("k","v"), f)` + `-tagfocus k=v` |
| Allocation profile | `go test -memprofile mem.out`; `-sample_index=alloc_space` / `alloc_objects` |
| Live memory | `pprof.Lookup("heap").WriteTo(f, 0)` after `runtime.GC()`; `-sample_index=inuse_space` |
| Find leaked goroutines | `pprof.Lookup("goroutineleak")` or `/debug/pprof/goroutineleak` (Go 1.27+); `goroutine?debug=2` |
| Waiting and contention | `runtime.SetBlockProfileRate(n)`, `runtime.SetMutexProfileFraction(n)`; `go test -blockprofile -mutexprofile` |
| Execution trace | `go test -trace t.out`, `trace.Start/Stop`, `/debug/pprof/trace?seconds=5`; `go tool trace t.out` |
| Annotate traces | `trace.NewTask`, `trace.WithRegion`, `trace.Logf` |
| Trace only when something goes wrong | `trace.NewFlightRecorder(cfg)`, `Start`, `WriteTo` on the event (Go 1.25+) |
| See escapes and inlining | `go build -gcflags=-m` (`-m=2` for reasons and costs) |
| See bounds checks | `go build -gcflags=-d=ssa/check_bce/debug=1` |
| Avoid allocations | Preallocate, `strings.Builder` + `Grow`, `strconv.Append*`, reuse buffers, `sync.Pool`, avoid boxing |
| PGO | Save a production CPU profile as `default.pgo` next to `main`; `go build` uses it (Go 1.21+); `-pgo=off` to disable |
| Cache-friendly | Inner loop on the last index; slices of values; SoA for field-wise loops; pad written per-core data to 64 bytes |
| SIMD | `GOEXPERIMENT=simd`; portable `simd` (Go 1.27+), `simd/archsimd` (Go 1.26+, amd64; arm64/wasm in 1.27); check the stdlib first |
| Production profiling | `net/http/pprof` handlers on a separate localhost mux; collect periodically or use Pyroscope/Parca |

| Version | Performance feature used in this topic |
| --- | --- |
| Go 1.9 | Profiles include symbols (no binary needed to read them) |
| Go 1.12 | Mid-stack inlining |
| Go 1.14 | Almost free `defer` |
| Go 1.21 | PGO generally available; low-overhead execution tracing |
| Go 1.22 | PGO devirtualisation interleaved with inlining; `GOEXPERIMENT=newinliner` preview |
| Go 1.24 | `b.Loop` |
| Go 1.25 | Trace flight recorder; container-aware `GOMAXPROCS`; more stack-allocated slices; `AllocsPerRun` panics with parallel tests |
| Go 1.26 | Green Tea GC by default; `pprof -http` opens the flame graph; `simd/archsimd` experiment (amd64); `goroutineleak` profile experiment |
| Go 1.27 | `goroutineleak` profile generally available; portable `simd` package and arm64/wasm `archsimd` (experiment); size-specialised small allocations; goroutine labels in tracebacks; `go tool trace -http=:port` listens on localhost |

---

## 13. Common mistakes and gotchas

1. **Optimising without a profile.** The slow part is rarely where you think. Profile first.
2. **Comparing single benchmark runs.** Use `-count 10` and `benchstat`, and distrust small changes on noisy machines.
3. **Benchmarks the compiler optimises away** (sub-nanosecond results). Use `b.Loop` and non-constant inputs.
4. **Reading only `flat` or only `cum`.** `flat` shows where CPU burns, `cum` shows which operation is expensive. Read both.
5. **Profiling for too short a time.** A 1-second profile has ~100 samples. Get thousands.
6. **Looking for waiting in a CPU profile.** Blocked goroutines use no CPU. Use block/mutex profiles or a trace.
7. **Forgetting `runtime.GC()` before a heap snapshot**, then misreading in-use numbers that are one GC cycle old.
8. **Confusing the allocation site with the owner.** The heap profile shows where live memory was allocated, not who keeps it alive.
9. **Keeping a small substring or sub-slice of a big buffer**, which keeps the whole buffer alive. Clone it.
10. **Expecting block and mutex profiles to have data** without calling `SetBlockProfileRate` / `SetMutexProfileFraction`.
11. **Calling `os.Exit` or `log.Fatal` while a CPU profile or trace is running**: the file is truncated.
12. **Exposing `net/http/pprof` on the public server** through `http.DefaultServeMux`.
13. **Snapshotting the flight recorder on every slow request.** Rate-limit it; each snapshot copies megabytes.
14. **Using `sync.Pool` without resetting objects**, putting huge objects back, or pooling non-pointer values.
15. **Sprinkling `//go:noinline` or bounds-check hints** without a benchmark showing a gain.
16. **A `default.pgo` from a benchmark or from startup only**: it optimises the wrong code. Use production profiles.
17. **Column-order loops over row-major data**, `[]*T` where `[]T` would do, and per-goroutine counters packed in one cache line.
18. **Using `simd/archsimd` instructions without checking CPU features**, or without a scalar fallback for builds without `GOEXPERIMENT=simd`.
19. **Comparing floating-point SIMD results with `==`.** The order of additions differs; compare with a tolerance.
20. **Making code unreadable for a 1% gain in code that is not hot.**

## 14. Summary

- Optimisation is a loop: benchmark, profile, change one thing, benchmark again, keep or revert. Correctness and readability come first; algorithmic wins come before micro-optimisations.
- `benchstat` turns noisy benchmark runs into medians, confidence intervals and significance tests. `~` means no detectable change. Run A/A tests to learn how noisy your machine is.
- CPU profiles sample stacks 100 times per CPU-second. `flat` is a function's own time, `cum` includes callees. `top`, `list`, `peek` and the flame graph (`-http`) find the hot code; labels slice profiles by request type.
- The heap profile samples allocations: `alloc_*` views find garbage producers, `inuse_*` views find what stays alive. The `goroutineleak` profile (Go 1.27+) finds goroutines blocked forever on unreachable channels and locks.
- Block and mutex profiles (off by default) show where goroutines wait and whose critical sections make them wait.
- Execution traces show what every goroutine did over time; tasks and regions add your own structure. The flight recorder (Go 1.25+) keeps the last seconds in memory and saves them when something goes wrong.
- Allocations cost CPU twice (allocating and collecting). Escape analysis (`-gcflags=-m`) and `AllocsPerRun` show them; preallocation, builders, `Append` APIs, buffer reuse and `sync.Pool` remove them.
- Inlining (budget 80, `-m=2` shows costs) removes calls and unlocks other optimisations; bounds-check elimination removes index checks the compiler can prove safe. Both matter only in hot code.
- PGO feeds a production CPU profile (`default.pgo`) to the compiler for hot inlining and devirtualisation: typically 2-14% for free.
- Memory access patterns can matter more than instructions: walk memory in order, use every byte of a cache line, avoid pointer chasing, and avoid false sharing.
- SIMD processes many values per instruction. Use the standard library's optimised functions first; Go 1.26+ adds the experimental `simd/archsimd` and Go 1.27 the portable `simd` package, behind `GOEXPERIMENT=simd`.
- Continuous profiling collects profiles from production all the time, safely exposed on a private endpoint, to explain regressions, leaks and incidents, and to feed PGO.

## 15. Practice questions

1. A teammate says "I made `Parse` 8% faster" and shows one run before and one after. What do you ask them to do, and what would make you trust the result?
2. In a CPU profile, `json.Unmarshal` has `flat` 2% and `cum` 45%. What does that tell you, and where do you look next?
3. A service's memory grows by 50 MB per hour. Describe, step by step, how you find the cause with heap profiles from `net/http/pprof`.
4. A worker pool processes 1,000 jobs per second with 32 workers, but the CPU is only 20% busy. Which profiles or tools do you use, and what would each one show if the problem were a shared lock? A slow downstream API? Too few workers?
5. Write a program with a goroutine leak caused by a forgotten `context` cancellation. Show it with the `goroutine` and `goroutineleak` profiles. Which one names the leaked goroutines directly?
6. Add tasks and regions to an HTTP handler that calls a database and a cache. Use the trace's *User-defined tasks* view to find the slowest request and explain where its time went.
7. Add a flight recorder to a server so that it saves a trace when a request exceeds its deadline, at most once per minute. How do you choose `MinAge` and `MaxBytes`?
8. Explain, with `-gcflags=-m` output, why `func New() *T { return &T{} }` may or may not allocate at a given call site.
9. Rewrite a `fmt.Sprintf`-based log line formatter as an `Append`-style function, and prove the improvement with `benchstat` and `allocs/op`.
10. Find a function in your code that is just over the inlining budget and is called in a hot loop. Is it worth splitting? Measure.
11. Set up PGO for a command of yours: collect a representative profile, build with it, and report the `benchstat` result and which call sites were devirtualised or inlined.
12. Write a benchmark that shows false sharing, fix it with padding, and explain why the CPU profile alone would not have shown the problem.
13. Implement `Sum([]float32)` with the portable `simd` package, test it against a scalar version with a tolerance, and benchmark it with three `GODEBUG=simd=` settings.
14. Design a continuous-profiling setup for a service running 20 replicas on Kubernetes: what do you expose, what do you collect, how often, how long you keep it, and who can access it?

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can prove a speed-up with `benchstat`, and recognise when a result is noise.
- [ ] You can find the hot code with a CPU profile, the garbage producers and the retained memory with a heap profile, and the contention with block and mutex profiles.
- [ ] You can read an execution trace and capture one from production with the flight recorder.
- [ ] You can remove allocations, check inlining and bounds checks, and set up PGO, and you know when each is worth it.
- [ ] You can explain how memory layout and SIMD affect speed, and expose profiles from a service safely.

---

[← 06.unsafe-cgo-assembly](../06.unsafe-cgo-assembly/README.md) | [↑ 03.pro](../README.md) | [08.tooling →](../08.tooling/README.md)
