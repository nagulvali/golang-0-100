# Standard library

> **Level:** Intermediate · **Lessons:** 24 · Part of [02.advanced](../README.md)
>
> All examples are tested with **Go 1.27**. Features that need a newer Go than 1.21 are marked with the version that added them.

## Goal

A guided tour of the packages you will use every day: formatting and text, bytes and I/O, files and paths, time, numbers, sorting, data formats (JSON, CSV, XML, binary), regular expressions, templates, logging, command-line flags, processes and signals, cryptography, compression, data structures, UUIDs, hashing and memory-aware interning. Each lesson explains the package from first use to its edge cases, with runnable programs and their real output.

## How to use this README

- It is long on purpose: **every lesson is written in full here**, and each lesson folder links to its section.
- Read it in order the first time. Later, jump to a section from the [table of contents](#table-of-contents) or the [quick reference](#quick-reference).
- Every program that starts with `package main` is complete: copy it into a `main.go` and `go run .` it. The `Output:` block under it is the real output from Go 1.27. Where output depends on time, randomness or your machine, the block is labelled *Example output*.
- Each section ends with a **Common mistakes** table and **Practice** questions.

## Lessons

| Folder | Lesson | Section in this README | Requires | Status |
| --- | --- | --- | --- | --- |
| [01.fmt-in-depth](01.fmt-in-depth/README.md) | fmt in depth | [1. fmt in depth](#1-fmt-in-depth) |  | ready |
| [02.strings-builder-cut-cutlast](02.strings-builder-cut-cutlast/README.md) | strings: Builder, Cut and CutLast | [2. strings: Builder, Cut and CutLast](#2-strings-builder-cut-and-cutlast) | CutLast: Go 1.27+ | ready |
| [03.unicode-and-utf8](03.unicode-and-utf8/README.md) | Unicode and UTF-8 | [3. Unicode and UTF-8](#3-unicode-and-utf-8) |  | ready |
| [04.bytes-and-bufio](04.bytes-and-bufio/README.md) | Bytes and bufio | [4. Bytes and bufio](#4-bytes-and-bufio) |  | ready |
| [05.io-fundamentals](05.io-fundamentals/README.md) | io fundamentals | [5. io fundamentals](#5-io-fundamentals) |  | ready |
| [06.files-os-and-os-root](06.files-os-and-os-root/README.md) | Files, os and os.Root | [6. Files, os and os.Root](#6-files-os-and-osroot) | os.Root: Go 1.24+ | ready |
| [07.paths-and-io-fs](07.paths-and-io-fs/README.md) | Paths and io/fs | [7. Paths and io/fs](#7-paths-and-iofs) |  | ready |
| [08.time](08.time/README.md) | Time | [8. Time](#8-time) |  | ready |
| [09.math-big-and-rand-v2](09.math-big-and-rand-v2/README.md) | math, math/big and math/rand/v2 | [9. math, math/big and math/rand/v2](#9-math-mathbig-and-mathrandv2) | rand/v2: Go 1.22+ | ready |
| [10.sorting-and-cmp](10.sorting-and-cmp/README.md) | Sorting and cmp | [10. Sorting and cmp](#10-sorting-and-cmp) | Go 1.21+ | ready |
| [11.encoding-json](11.encoding-json/README.md) | encoding/json | [11. encoding/json](#11-encodingjson) |  | ready |
| [12.encoding-json-v2](12.encoding-json-v2/README.md) | encoding/json/v2 | [12. encoding/json/v2](#12-encodingjsonv2) | Go 1.27+ | ready |
| [13.csv-xml-gob-base64-binary](13.csv-xml-gob-base64-binary/README.md) | CSV, XML, gob, base64 and binary | [13. CSV, XML, gob, base64 and binary](#13-csv-xml-gob-base64-and-binary) |  | ready |
| [14.regexp](14.regexp/README.md) | regexp | [14. regexp](#14-regexp) |  | ready |
| [15.text-and-html-templates](15.text-and-html-templates/README.md) | text/template and html/template | [15. text/template and html/template](#15-texttemplate-and-htmltemplate) |  | ready |
| [16.log-slog](16.log-slog/README.md) | log/slog | [16. log/slog](#16-logslog) | Go 1.21+ | ready |
| [17.flag](17.flag/README.md) | flag | [17. flag](#17-flag) |  | ready |
| [18.os-exec-and-signals](18.os-exec-and-signals/README.md) | os/exec and signals | [18. os/exec and signals](#18-osexec-and-signals) |  | ready |
| [19.crypto-essentials](19.crypto-essentials/README.md) | Crypto essentials | [19. Crypto essentials](#19-crypto-essentials) |  | ready |
| [20.compression-and-archives](20.compression-and-archives/README.md) | Compression and archives | [20. Compression and archives](#20-compression-and-archives) |  | ready |
| [21.container-heap-list-ring](21.container-heap-list-ring/README.md) | container/heap, list and ring | [21. container/heap, list and ring](#21-containerheap-list-and-ring) |  | ready |
| [22.uuid](22.uuid/README.md) | The uuid package | [22. The uuid package](#22-the-uuid-package) | Go 1.27+ | ready |
| [23.hashing-and-maphash](23.hashing-and-maphash/README.md) | Hashing and hash/maphash | [23. Hashing and hash/maphash](#23-hashing-and-hashmaphash) |  | ready |
| [24.unique-and-weak](24.unique-and-weak/README.md) | unique and weak | [24. unique and weak](#24-unique-and-weak) | Go 1.24+ | ready |

## Quick reference

| You want to... | Use | Section |
| --- | --- | --- |
| Format a value for humans / for Go code | `fmt.Sprintf("%v", x)` / `"%#v"` | [1](#1-fmt-in-depth) |
| Build a string in a loop | `var b strings.Builder; b.WriteString(...)` | [2](#2-strings-builder-cut-and-cutlast) |
| Split `key=value` | `k, v, ok := strings.Cut(s, "=")` | [2](#2-strings-builder-cut-and-cutlast) |
| Split at the last separator (Go 1.27+) | `strings.CutLast(s, "/")` | [2](#2-strings-builder-cut-and-cutlast) |
| Count characters, not bytes | `utf8.RuneCountInString(s)` | [3](#3-unicode-and-utf-8) |
| Read a file line by line | `sc := bufio.NewScanner(f); for sc.Scan() { sc.Text() }` | [4](#4-bytes-and-bufio) |
| Write many small pieces to a file | `w := bufio.NewWriter(f)` + `w.Flush()` | [4](#4-bytes-and-bufio) |
| Copy a stream | `io.Copy(dst, src)` | [5](#5-io-fundamentals) |
| Read a whole (small) file | `os.ReadFile(path)` | [6](#6-files-os-and-osroot) |
| Open user-supplied paths safely (Go 1.24+) | `root, _ := os.OpenRoot(dir); root.Open(name)` | [6](#6-files-os-and-osroot) |
| Join OS paths / URL paths | `filepath.Join` / `path.Join` | [7](#7-paths-and-iofs) |
| Walk a directory tree | `filepath.WalkDir(root, fn)` | [7](#7-paths-and-iofs) |
| Format a date | `t.Format(time.RFC3339)`, `t.Format("2006-01-02")` | [8](#8-time) |
| Measure elapsed time | `start := time.Now(); ...; time.Since(start)` | [8](#8-time) |
| Big integers / exact fractions | `math/big.Int`, `big.Rat` | [9](#9-math-mathbig-and-mathrandv2) |
| A random number (not for secrets) | `rand.IntN(n)` from `math/rand/v2` | [9](#9-math-mathbig-and-mathrandv2) |
| Sort by several keys | `slices.SortFunc(s, func(a, b T) int { return cmp.Or(...) })` | [10](#10-sorting-and-cmp) |
| Struct to JSON and back | `json.Marshal(v)`, `json.Unmarshal(b, &v)` | [11](#11-encodingjson) |
| Strict JSON with modern defaults (Go 1.27+) | `encoding/json/v2` | [12](#12-encodingjsonv2) |
| Read/write CSV | `csv.NewReader(r)`, `csv.NewWriter(w)` | [13](#13-csv-xml-gob-base64-and-binary) |
| Base64 for URLs and tokens | `base64.RawURLEncoding.EncodeToString(b)` | [13](#13-csv-xml-gob-base64-and-binary) |
| Match a pattern | `` var re = regexp.MustCompile(`...`) `` at package level | [14](#14-regexp) |
| Render HTML safely | `html/template` | [15](#15-texttemplate-and-htmltemplate) |
| Structured logs | `slog.New(slog.NewJSONHandler(os.Stdout, nil))` | [16](#16-logslog) |
| Command-line options | `flag.Int("port", 8080, "usage")` + `flag.Parse()` | [17](#17-flag) |
| Run another program with a timeout | `exec.CommandContext(ctx, "git", "status")` | [18](#18-osexec-and-signals) |
| Shut down on Ctrl+C / SIGTERM | `ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` | [18](#18-osexec-and-signals) |
| A secure random token | `crypto/rand.Text()` | [19](#19-crypto-essentials) |
| Encrypt data | AES-GCM with `cipher.NewGCMWithRandomNonce` | [19](#19-crypto-essentials) |
| gzip a stream | `zw := gzip.NewWriter(w); ...; zw.Close()` | [20](#20-compression-and-archives) |
| A priority queue | `container/heap` | [21](#21-containerheap-list-and-ring) |
| A UUID (Go 1.27+) | `uuid.NewV7()` for keys, `uuid.New()` otherwise | [22](#22-the-uuid-package) |
| A checksum | `crc32.ChecksumIEEE(b)` | [23](#23-hashing-and-hashmaphash) |
| Deduplicate repeated strings in memory | `unique.Make(s)` | [24](#24-unique-and-weak) |

## Table of contents

- [1. fmt in depth](#1-fmt-in-depth)
  - [1.1 The three families of functions](#11-the-three-families-of-functions)
  - [1.2 The general verbs: `%v`, `%+v`, `%#v`, `%T`, `%%`](#12-the-general-verbs-v-v-v-t-)
  - [1.3 Verbs for each kind of value](#13-verbs-for-each-kind-of-value)
  - [1.4 Width, precision and flags](#14-width-precision-and-flags)
  - [1.5 Explicit argument indexes](#15-explicit-argument-indexes)
  - [1.6 What happens when the format is wrong](#16-what-happens-when-the-format-is-wrong)
  - [1.7 How fmt decides what to print: the interface chain](#17-how-fmt-decides-what-to-print-the-interface-chain)
  - [1.8 The infinite recursion trap in `String()`](#18-the-infinite-recursion-trap-in-string)
  - [1.9 Value vs pointer receivers and printing](#19-value-vs-pointer-receivers-and-printing)
  - [1.10 `Errorf` and `%w`](#110-errorf-and-w)
  - [1.11 Scanning: reading formatted input](#111-scanning-reading-formatted-input)
  - [1.12 Performance notes](#112-performance-notes)
  - [1.13 Common mistakes](#113-common-mistakes)
  - [1.14 Practice](#114-practice)
- [2. strings: Builder, Cut and CutLast](#2-strings-builder-cut-and-cutlast)
  - [2.1 Why string concatenation in a loop is slow](#21-why-string-concatenation-in-a-loop-is-slow)
  - [2.2 `strings.Builder`](#22-stringsbuilder)
  - [2.3 `Cut`, `CutPrefix`, `CutSuffix` and `CutLast`](#23-cut-cutprefix-cutsuffix-and-cutlast)
  - [2.4 Iterating over parts without building a slice (Go 1.24+)](#24-iterating-over-parts-without-building-a-slice-go-124)
  - [2.5 Split edge cases everyone hits](#25-split-edge-cases-everyone-hits)
  - [2.6 Comparing, searching and counting](#26-comparing-searching-and-counting)
  - [2.7 Transforming strings](#27-transforming-strings)
  - [2.8 `strings.Reader`](#28-stringsreader)
  - [2.9 Common mistakes](#29-common-mistakes)
  - [2.10 Practice](#210-practice)
- [3. Unicode and UTF-8](#3-unicode-and-utf-8)
  - [3.1 The mental model in one picture](#31-the-mental-model-in-one-picture)
  - [3.2 `unicode/utf8`: encoding and decoding by hand](#32-unicodeutf8-encoding-and-decoding-by-hand)
  - [3.3 Invalid UTF-8 and `utf8.RuneError`](#33-invalid-utf-8-and-utf8runeerror)
  - [3.4 Working at rune boundaries: truncating and reversing safely](#34-working-at-rune-boundaries-truncating-and-reversing-safely)
  - [3.5 The `unicode` package: classifying runes](#35-the-unicode-package-classifying-runes)
  - [3.6 Case mapping and case folding](#36-case-mapping-and-case-folding)
  - [3.7 Unicode tables, versions and categories](#37-unicode-tables-versions-and-categories)
  - [3.8 Beyond runes: graphemes, normalization and width](#38-beyond-runes-graphemes-normalization-and-width)
  - [3.9 UTF-16 (`unicode/utf16`)](#39-utf-16-unicodeutf16)
  - [3.10 Common mistakes](#310-common-mistakes)
  - [3.11 Practice](#311-practice)
- [4. Bytes and bufio](#4-bytes-and-bufio)
  - [4.1 Package `bytes`: the strings API for `[]byte`](#41-package-bytes-the-strings-api-for-byte)
  - [4.2 `bytes.Buffer`: a growable read/write buffer](#42-bytesbuffer-a-growable-readwrite-buffer)
  - [4.3 Why `bufio` exists](#43-why-bufio-exists)
  - [4.4 `bufio.Writer` and the `Flush` you must not forget](#44-bufiowriter-and-the-flush-you-must-not-forget)
  - [4.5 `bufio.Reader`](#45-bufioreader)
  - [4.6 `bufio.Scanner`: the easy way to read lines, words or records](#46-bufioscanner-the-easy-way-to-read-lines-words-or-records)
  - [4.7 Common mistakes](#47-common-mistakes)
  - [4.8 Practice](#48-practice)
- [5. io fundamentals](#5-io-fundamentals)
  - [5.1 The core interfaces](#51-the-core-interfaces)
  - [5.2 The `Read` contract (read this twice)](#52-the-read-contract-read-this-twice)
  - [5.3 Helpers you should use instead of raw `Read` loops](#53-helpers-you-should-use-instead-of-raw-read-loops)
  - [5.4 Composing readers and writers](#54-composing-readers-and-writers)
  - [5.5 `io.Pipe`: connect a writer to a reader in memory](#55-iopipe-connect-a-writer-to-a-reader-in-memory)
  - [5.6 Writing your own Reader and Writer](#56-writing-your-own-reader-and-writer)
  - [5.7 Seeking](#57-seeking)
  - [5.8 Closing: who closes what](#58-closing-who-closes-what)
  - [5.9 Common errors in package `io`](#59-common-errors-in-package-io)
  - [5.10 Common mistakes](#510-common-mistakes)
  - [5.11 Practice](#511-practice)
- [6. Files, os and os.Root](#6-files-os-and-osroot)
  - [6.1 Whole-file helpers: `os.ReadFile` and `os.WriteFile`](#61-whole-file-helpers-osreadfile-and-oswritefile)
  - [6.2 Opening files: `Open`, `Create`, `OpenFile`](#62-opening-files-open-create-openfile)
  - [6.3 Working with an `*os.File`](#63-working-with-an-osfile)
  - [6.4 File information: `Stat`, `Lstat` and `FileMode`](#64-file-information-stat-lstat-and-filemode)
  - [6.5 Checking whether a file exists](#65-checking-whether-a-file-exists)
  - [6.6 Directories](#66-directories)
  - [6.7 Writing a file atomically](#67-writing-a-file-atomically)
  - [6.8 `os.Root`: safe access inside one directory (Go 1.24+)](#68-osroot-safe-access-inside-one-directory-go-124)
  - [6.9 Environment variables](#69-environment-variables)
  - [6.10 Process information and exiting](#610-process-information-and-exiting)
  - [6.11 Common mistakes](#611-common-mistakes)
  - [6.12 Practice](#612-practice)
- [7. Paths and io/fs](#7-paths-and-iofs)
  - [7.1 Manipulating paths with `path/filepath`](#71-manipulating-paths-with-pathfilepath)
  - [7.2 Validating untrusted paths](#72-validating-untrusted-paths)
  - [7.3 Package `path`: slash-separated paths](#73-package-path-slash-separated-paths)
  - [7.4 Walking a directory tree](#74-walking-a-directory-tree)
  - [7.5 The `io/fs` abstraction](#75-the-iofs-abstraction)
  - [7.6 Why `fs.FS` matters: write once, run on disk, embed or tests](#76-why-fsfs-matters-write-once-run-on-disk-embed-or-tests)
  - [7.7 Common mistakes](#77-common-mistakes)
  - [7.8 Practice](#78-practice)
- [8. Time](#8-time)
  - [8.1 `time.Time` and `time.Duration`](#81-timetime-and-timeduration)
  - [8.2 Arithmetic and comparison](#82-arithmetic-and-comparison)
  - [8.3 The zero time](#83-the-zero-time)
  - [8.4 Formatting and parsing with the reference time](#84-formatting-and-parsing-with-the-reference-time)
  - [8.5 Time zones and locations](#85-time-zones-and-locations)
  - [8.6 Daylight saving time: when a day is not 24 hours](#86-daylight-saving-time-when-a-day-is-not-24-hours)
  - [8.7 Unix timestamps](#87-unix-timestamps)
  - [8.8 The monotonic clock: measuring elapsed time correctly](#88-the-monotonic-clock-measuring-elapsed-time-correctly)
  - [8.9 Timers, tickers and `time.After`](#89-timers-tickers-and-timeafter)
  - [8.10 Time and JSON, databases and tests](#810-time-and-json-databases-and-tests)
  - [8.11 Common mistakes](#811-common-mistakes)
  - [8.12 Practice](#812-practice)
- [9. math, math/big and math/rand/v2](#9-math-mathbig-and-mathrandv2)
  - [9.1 Package `math`: constants and limits](#91-package-math-constants-and-limits)
  - [9.2 Everyday functions](#92-everyday-functions)
  - [9.3 Floating-point edge cases: NaN, infinities and -0](#93-floating-point-edge-cases-nan-infinities-and--0)
  - [9.4 `math/bits`: bit tricks and overflow-checked arithmetic](#94-mathbits-bit-tricks-and-overflow-checked-arithmetic)
  - [9.5 `math/big`: arbitrary precision](#95-mathbig-arbitrary-precision)
  - [9.6 `math/rand/v2`: pseudo-random numbers (Go 1.22+)](#96-mathrandv2-pseudo-random-numbers-go-122)
  - [9.7 Common mistakes](#97-common-mistakes)
  - [9.8 Practice](#98-practice)
- [10. Sorting and cmp](#10-sorting-and-cmp)
  - [10.1 Sorting ordered values: `slices.Sort`](#101-sorting-ordered-values-slicessort)
  - [10.2 The `cmp` package](#102-the-cmp-package)
  - [10.3 Sorting by a key: `slices.SortFunc`](#103-sorting-by-a-key-slicessortfunc)
  - [10.4 Stability](#104-stability)
  - [10.5 The comparison function must be consistent](#105-the-comparison-function-must-be-consistent)
  - [10.6 Searching sorted slices](#106-searching-sorted-slices)
  - [10.7 Sorting map keys](#107-sorting-map-keys)
  - [10.8 The older `sort` package](#108-the-older-sort-package)
  - [10.9 Performance notes](#109-performance-notes)
  - [10.10 Common mistakes](#1010-common-mistakes)
  - [10.11 Practice](#1011-practice)
- [11. encoding/json](#11-encodingjson)
  - [11.1 Marshal and Unmarshal](#111-marshal-and-unmarshal)
  - [11.2 Struct tags](#112-struct-tags)
  - [11.3 How unmarshalling matches fields](#113-how-unmarshalling-matches-fields)
  - [11.4 Strict decoding with `json.Decoder`](#114-strict-decoding-with-jsondecoder)
  - [11.5 Streams: many JSON values, and JSON Lines](#115-streams-many-json-values-and-json-lines)
  - [11.6 Decoding into `any`, `json.Number` and `json.RawMessage`](#116-decoding-into-any-jsonnumber-and-jsonrawmessage)
  - [11.7 Maps, slices, byte slices and embedded structs](#117-maps-slices-byte-slices-and-embedded-structs)
  - [11.8 Custom JSON with `Marshaler` and `Unmarshaler`](#118-custom-json-with-marshaler-and-unmarshaler)
  - [11.9 Errors you will meet](#119-errors-you-will-meet)
  - [11.10 Other edge cases](#1110-other-edge-cases)
  - [11.11 Common mistakes](#1111-common-mistakes)
  - [11.12 Practice](#1112-practice)
- [12. encoding/json/v2](#12-encodingjsonv2)
  - [12.1 The API at a glance](#121-the-api-at-a-glance)
  - [12.2 Defaults that changed from v1](#122-defaults-that-changed-from-v1)
  - [12.3 Struct tags in v2](#123-struct-tags-in-v2)
  - [12.4 Custom encoding without methods: `WithMarshalers`](#124-custom-encoding-without-methods-withmarshalers)
  - [12.5 Methods in v2: `MarshalJSONTo` and `UnmarshalJSONFrom`](#125-methods-in-v2-marshaljsonto-and-unmarshaljsonfrom)
  - [12.6 `jsontext`: tokens and raw values](#126-jsontext-tokens-and-raw-values)
  - [12.7 Using v2 options from v1 code, and migrating](#127-using-v2-options-from-v1-code-and-migrating)
  - [12.8 Common mistakes](#128-common-mistakes)
  - [12.9 Practice](#129-practice)
- [13. CSV, XML, gob, base64 and binary](#13-csv-xml-gob-base64-and-binary)
  - [13.1 Reading CSV](#131-reading-csv)
  - [13.2 Writing CSV](#132-writing-csv)
  - [13.3 XML](#133-xml)
  - [13.4 gob: Go-to-Go binary encoding](#134-gob-go-to-go-binary-encoding)
  - [13.5 base64, base32 and hex](#135-base64-base32-and-hex)
  - [13.6 `encoding/binary`: numbers as bytes](#136-encodingbinary-numbers-as-bytes)
  - [13.7 The `encoding` interfaces: make your type work everywhere](#137-the-encoding-interfaces-make-your-type-work-everywhere)
  - [13.8 PEM blocks](#138-pem-blocks)
  - [13.9 Common mistakes](#139-common-mistakes)
  - [13.10 Practice](#1310-practice)
- [14. regexp](#14-regexp)
  - [14.1 Compiling and matching](#141-compiling-and-matching)
  - [14.2 The method naming scheme](#142-the-method-naming-scheme)
  - [14.3 Capture groups and named groups](#143-capture-groups-and-named-groups)
  - [14.4 Replacing](#144-replacing)
  - [14.5 RE2 syntax cheat sheet](#145-re2-syntax-cheat-sheet)
  - [14.6 Anchoring: the validation bug](#146-anchoring-the-validation-bug)
  - [14.7 Escaping user input with `QuoteMeta`](#147-escaping-user-input-with-quotemeta)
  - [14.8 Performance and when not to use regexp](#148-performance-and-when-not-to-use-regexp)
  - [14.9 A practical example: parsing log lines](#149-a-practical-example-parsing-log-lines)
  - [14.10 Common mistakes](#1410-common-mistakes)
  - [14.11 Practice](#1411-practice)
- [15. text/template and html/template](#15-texttemplate-and-htmltemplate)
  - [15.1 Parse and execute](#151-parse-and-execute)
  - [15.2 Actions reference](#152-actions-reference)
  - [15.3 Pipelines, functions and comparisons](#153-pipelines-functions-and-comparisons)
  - [15.4 Whitespace control](#154-whitespace-control)
  - [15.5 Named templates, layouts and files](#155-named-templates-layouts-and-files)
  - [15.6 Missing keys and nil values](#156-missing-keys-and-nil-values)
  - [15.7 Template data from methods, functions and iterators](#157-template-data-from-methods-functions-and-iterators)
  - [15.8 `html/template`: contextual auto-escaping](#158-htmltemplate-contextual-auto-escaping)
  - [15.9 Common mistakes](#159-common-mistakes)
  - [15.10 Practice](#1510-practice)
- [16. log/slog](#16-logslog)
  - [16.1 The classic `log` package in two minutes](#161-the-classic-log-package-in-two-minutes)
  - [16.2 slog basics](#162-slog-basics)
  - [16.3 JSON output, levels and the default logger](#163-json-output-levels-and-the-default-logger)
  - [16.4 Attributes: typed, grouped and reused](#164-attributes-typed-grouped-and-reused)
  - [16.5 Child loggers: `With` and `WithGroup`](#165-child-loggers-with-and-withgroup)
  - [16.6 Changing the level at run time: `LevelVar`](#166-changing-the-level-at-run-time-levelvar)
  - [16.7 `ReplaceAttr`: rename, redact and reformat](#167-replaceattr-rename-redact-and-reformat)
  - [16.8 `LogValuer`: types that control how they are logged](#168-logvaluer-types-that-control-how-they-are-logged)
  - [16.9 Source locations, context and multiple handlers](#169-source-locations-context-and-multiple-handlers)
  - [16.10 Writing a custom handler](#1610-writing-a-custom-handler)
  - [16.11 Performance tips](#1611-performance-tips)
  - [16.12 Common mistakes](#1612-common-mistakes)
  - [16.13 Practice](#1613-practice)
- [17. flag](#17-flag)
  - [17.1 Defining and parsing flags](#171-defining-and-parsing-flags)
  - [17.2 Syntax rules and edge cases](#172-syntax-rules-and-edge-cases)
  - [17.3 Usage and help text](#173-usage-and-help-text)
  - [17.4 Custom flag types](#174-custom-flag-types)
  - [17.5 Subcommands with `FlagSet`](#175-subcommands-with-flagset)
  - [17.6 Inspecting flags, defaults from environment, and testing](#176-inspecting-flags-defaults-from-environment-and-testing)
  - [17.7 Common mistakes](#177-common-mistakes)
  - [17.8 Practice](#178-practice)
- [18. os/exec and signals](#18-osexec-and-signals)
  - [18.1 Running a command](#181-running-a-command)
  - [18.2 No shell: arguments are passed as-is](#182-no-shell-arguments-are-passed-as-is)
  - [18.3 Exit codes and errors](#183-exit-codes-and-errors)
  - [18.4 Input, output, working directory and environment](#184-input-output-working-directory-and-environment)
  - [18.5 Streaming output with pipes](#185-streaming-output-with-pipes)
  - [18.6 Timeouts and cancellation: `CommandContext`](#186-timeouts-and-cancellation-commandcontext)
  - [18.7 Receiving signals: `os/signal`](#187-receiving-signals-ossignal)
  - [18.8 Graceful shutdown with `signal.NotifyContext`](#188-graceful-shutdown-with-signalnotifycontext)
  - [18.9 Sending signals and other process control](#189-sending-signals-and-other-process-control)
  - [18.10 Common mistakes](#1810-common-mistakes)
  - [18.11 Practice](#1811-practice)
- [19. Crypto essentials](#19-crypto-essentials)
  - [19.1 Secure randomness: `crypto/rand`](#191-secure-randomness-cryptorand)
  - [19.2 Hash functions: `crypto/sha256` and friends](#192-hash-functions-cryptosha256-and-friends)
  - [19.3 Message authentication: HMAC](#193-message-authentication-hmac)
  - [19.4 Storing passwords](#194-storing-passwords)
  - [19.5 Symmetric encryption: AES-GCM](#195-symmetric-encryption-aes-gcm)
  - [19.6 Digital signatures: Ed25519](#196-digital-signatures-ed25519)
  - [19.7 Post-quantum cryptography](#197-post-quantum-cryptography)
  - [19.8 Constant-time helpers: `crypto/subtle`](#198-constant-time-helpers-cryptosubtle)
  - [19.9 What to use](#199-what-to-use)
  - [19.10 Common mistakes](#1910-common-mistakes)
  - [19.11 Practice](#1911-practice)
- [20. Compression and archives](#20-compression-and-archives)
  - [20.1 gzip: compress and decompress](#201-gzip-compress-and-decompress)
  - [20.2 Streaming compression of files](#202-streaming-compression-of-files)
  - [20.3 Zip bombs: always limit decompressed size](#203-zip-bombs-always-limit-decompressed-size)
  - [20.4 Creating a zip archive](#204-creating-a-zip-archive)
  - [20.5 Reading a zip archive safely](#205-reading-a-zip-archive-safely)
  - [20.6 tar and `.tar.gz`](#206-tar-and-targz)
  - [20.7 HTTP compression](#207-http-compression)
  - [20.8 Common mistakes](#208-common-mistakes)
  - [20.9 Practice](#209-practice)
- [21. container/heap, list and ring](#21-containerheap-list-and-ring)
  - [21.1 How `container/heap` works](#211-how-containerheap-works)
  - [21.2 A priority queue with updates](#212-a-priority-queue-with-updates)
  - [21.3 A generic heap wrapper](#213-a-generic-heap-wrapper)
  - [21.4 `container/list` and an LRU cache](#214-containerlist-and-an-lru-cache)
  - [21.5 `container/ring`](#215-containerring)
  - [21.6 Common mistakes](#216-common-mistakes)
  - [21.7 Practice](#217-practice)
- [22. The uuid package](#22-the-uuid-package)
  - [22.1 The API](#221-the-api)
  - [22.2 Parsing and validation](#222-parsing-and-validation)
  - [22.3 v4 or v7?](#223-v4-or-v7)
  - [22.4 UUIDs in JSON, maps and databases](#224-uuids-in-json-maps-and-databases)
  - [22.5 Migrating from `github.com/google/uuid`](#225-migrating-from-githubcomgoogleuuid)
  - [22.6 Common mistakes](#226-common-mistakes)
  - [22.7 Practice](#227-practice)
- [23. Hashing and hash/maphash](#23-hashing-and-hashmaphash)
  - [23.1 The `hash` interfaces](#231-the-hash-interfaces)
  - [23.2 Checksums: CRC-32, CRC-64 and Adler-32](#232-checksums-crc-32-crc-64-and-adler-32)
  - [23.3 FNV: a simple stable hash](#233-fnv-a-simple-stable-hash)
  - [23.4 `hash/maphash`: fast, seeded hashing for in-memory structures](#234-hashmaphash-fast-seeded-hashing-for-in-memory-structures)
  - [23.5 `maphash.Hasher` and `ComparableHasher` (Go 1.27+)](#235-maphashhasher-and-comparablehasher-go-127)
  - [23.6 Choosing a hash](#236-choosing-a-hash)
  - [23.7 Common mistakes](#237-common-mistakes)
  - [23.8 Practice](#238-practice)
- [24. unique and weak](#24-unique-and-weak)
  - [24.1 `unique`: interning values](#241-unique-interning-values)
  - [24.2 A realistic interning example](#242-a-realistic-interning-example)
  - [24.3 `weak`: pointers that do not keep objects alive](#243-weak-pointers-that-do-not-keep-objects-alive)
  - [24.4 `runtime.AddCleanup`: react when an object dies](#244-runtimeaddcleanup-react-when-an-object-dies)
  - [24.5 Putting them together: a cache that never leaks](#245-putting-them-together-a-cache-that-never-leaks)
  - [24.6 Common mistakes](#246-common-mistakes)
  - [24.7 Practice](#247-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

---

## 1. fmt in depth

`fmt` formats values into text and parses text back into values. You have used `fmt.Println` since day one; this section covers the whole package so you never have to guess what a verb, flag or edge case does.

### 1.1 The three families of functions

Every printing function comes in three flavours that differ only in **where the text goes**:

| Destination | Plain | With newline | With format string |
| --- | --- | --- | --- |
| Standard output | `Print` | `Println` | `Printf` |
| Any `io.Writer` | `Fprint` | `Fprintln` | `Fprintf` |
| Return a `string` | `Sprint` | `Sprintln` | `Sprintf` |
| Append to a `[]byte` (Go 1.19+) | `Append` | `Appendln` | `Appendf` |
| Return an `error` | | | `Errorf` |

`Print*`, `Fprint*` return `(n int, err error)`: the number of bytes written and any write error. For standard output you normally ignore both; for files and network connections you should check `err`.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Print("a", "b", 1, 2, "c", "\n") // spaces only between operands when neither is a string
	fmt.Println("a", "b", 1, 2, "c")     // always spaces, plus newline

	n, err := fmt.Fprintf(os.Stdout, "%s=%d\n", "x", 42)
	fmt.Println(n, err)

	s := fmt.Sprintf("%03d", 7)
	fmt.Println(s)

	buf := []byte("log: ")
	buf = fmt.Appendf(buf, "user %d logged in", 12)
	fmt.Println(string(buf))
}
```

Output:

```text
ab1 2c
a b 1 2 c
x=42
5 <nil>
007
log: user 12 logged in
```

The spacing rules are the first surprise:

- **`Print`/`Sprint`/`Fprint`** add a space between two operands **only when neither of them is a string**. That is why `"a", "b"` became `ab` but `1, 2` became `1 2`.
- **`Println`** always puts one space between operands and ends with `\n`.

### 1.2 The general verbs: `%v`, `%+v`, `%#v`, `%T`, `%%`

| Verb | Meaning |
| --- | --- |
| `%v` | the value in a default format |
| `%+v` | like `%v`, but structs show field names |
| `%#v` | Go-syntax representation (you could paste it into code) |
| `%T` | Go-syntax type of the value |
| `%%` | a literal percent sign |

```go
package main

import "fmt"

type Point struct {
	X, Y int
}

type User struct {
	Name  string
	Tags  []string
	Admin bool
	Pos   *Point
}

func main() {
	u := User{Name: "ana", Tags: []string{"go", "db"}, Pos: &Point{1, 2}}

	fmt.Printf("%v\n", u)
	fmt.Printf("%+v\n", u)
	fmt.Printf("%#v\n", u.Tags)
	fmt.Printf("%#v\n", Point{1, 2})
	fmt.Printf("%T %T %T\n", u, u.Pos, u.Tags)
	fmt.Printf("100%%\n")

	m := map[string]int{"b": 2, "a": 1, "c": 3}
	fmt.Println(m) // map keys are printed in sorted order
	var p *Point
	var e error
	fmt.Println(p, e, []int(nil), map[string]int(nil))
	fmt.Printf("%#v %#v\n", []int(nil), []int{})
}
```

Example output (the pointer address differs on every run):

```text
{ana [go db] false 0xc000012345}
{Name:ana Tags:[go db] Admin:false Pos:0xc000012345}
[]string{"go", "db"}
main.Point{X:1, Y:2}
main.User *main.Point []string
100%
map[a:1 b:2 c:3]
<nil> <nil> [] map[]
[]int(nil) []int{}
```

Things to remember:

- A pointer **inside** a struct prints as an address. Only a pointer to a struct **at the top level** prints as `&{...}` (`fmt.Println(&Point{1, 2})` prints `&{1 2}`).
- **Maps print in sorted key order** (since Go 1.12), so map output is stable and testable.
- `%v` cannot tell a nil slice from an empty one (both print `[]`). `%#v` can.

> The pointer address above will differ every run. Never compare printed pointers in tests.

### 1.3 Verbs for each kind of value

**Booleans**

| Verb | Output for `true` |
| --- | --- |
| `%t` | `true` |
| `%v` | `true` |

**Integers**

| Verb | Meaning | `42` prints as |
| --- | --- | --- |
| `%d` | base 10 | `42` |
| `%b` | base 2 | `101010` |
| `%o` | base 8 | `52` |
| `%O` | base 8 with `0o` prefix | `0o52` |
| `%x` / `%X` | base 16, lower/upper case | `2a` / `2A` |
| `%c` | the character with that code point | `*` |
| `%q` | single-quoted, escaped character literal | `'*'` |
| `%U` | Unicode format | `U+002A` |

**Floats and complex numbers**

| Verb | Meaning | `1234.5678` prints as |
| --- | --- | --- |
| `%f` / `%F` | decimal, no exponent (default precision 6) | `1234.567800` |
| `%e` / `%E` | scientific notation | `1.234568e+03` |
| `%g` / `%G` | `%e` for large exponents, `%f` otherwise, shortest exact form | `1234.5678` |
| `%x` / `%X` | hexadecimal float | `0x1.34a456d5cfaadp+10` |
| `%b` | decimalless scientific with power of two | `5429686605069355p-42` |

**Strings and byte slices**

| Verb | Meaning | `"hé"` prints as |
| --- | --- | --- |
| `%s` | the raw bytes | `hé` |
| `%q` | double-quoted, Go-escaped | `"hé"` |
| `%+q` | double-quoted, ASCII only | `"hé"` |
| `%#q` | back-quoted if possible | `` `hé` `` |
| `%x` | hex of each byte | `68c3a9` |
| `% x` | hex with spaces between bytes | `68 c3 a9` |

**Pointers, channels, functions:** `%p` prints the address in hex with a `0x` prefix.

```go
package main

import "fmt"

func main() {
	n := 42
	fmt.Printf("%d %b %o %O %x %X %c %q %U %#U\n", n, n, n, n, n, n, n, n, n, n)

	f := 1234.5678
	fmt.Printf("%f | %.2f | %e | %g | %x\n", f, f, f, f, f)
	fmt.Printf("%g %g %g\n", 100000.0, 1e21, 0.000001)

	s := "hé"
	fmt.Printf("%s | %q | %+q | %#q | %x | % x | % X\n", s, s, s, s, s, s, s)

	b := []byte("Go")
	fmt.Printf("%s %v %x %q\n", b, b, b, b)

	r := 'é'
	fmt.Printf("%c %d %q %U\n", r, r, r, r)

	c := complex(1, -2)
	fmt.Printf("%v %.1f\n", c, c)

	fmt.Printf("%t %v\n", true, false)
}
```

Output:

```text
42 101010 52 0o52 2a 2A * '*' U+002A U+002A '*'
1234.567800 | 1234.57 | 1.234568e+03 | 1234.5678 | 0x1.34a456d5cfaadp+10
100000 1e+21 1e-06
hé | "hé" | "h\u00e9" | `hé` | 68c3a9 | 68 c3 a9 | 68 C3 A9
Go [71 111] 476f "Go"
é 233 'é' U+00E9
(1-2i) (1.0-2.0i)
true false
```

Notice:

- `%v` on a `[]byte` prints the numbers; `%s` prints the text. Pick the one you mean.
- `%c` and `%q` on an **integer** treat it as a code point. This is how you print a rune as a character.
- `%#U` prints both the code point and the character: `U+002A '*'`.

### 1.4 Width, precision and flags

The full shape of a verb is:

```text
%[flags][width][.precision]verb
```

| Part | Example | Meaning |
| --- | --- | --- |
| width | `%8d` | pad to at least 8 characters (right-aligned by default) |
| precision (floats) | `%.2f` | 2 digits after the decimal point |
| precision (`%g`) | `%.3g` | 3 significant digits in total |
| precision (strings) | `%.3s` | at most 3 **runes** of the string |
| precision (integers) | `%.4d` | at least 4 digits, zero padded |
| `-` | `%-8s` | left-align (pad on the right) |
| `+` | `%+d` | always print a sign; for `%q`, ASCII-only output |
| `0` | `%08.3f` | pad with leading zeros instead of spaces (numbers only) |
| ` ` (space) | `% d` | leave a space for an omitted `+`; `% x` puts spaces between bytes |
| `#` | `%#x` | alternate form: `0x` prefix, `0` prefix for `%o`, back quotes for `%#q`, Go syntax for `%#v` |
| `*` | `%*d` | take the width (or precision with `.*`) from the next argument |

```go
package main

import "fmt"

func main() {
	fmt.Printf("|%6d|%-6d|%06d|%+d|% d|\n", 42, 42, 42, 42, 42)
	fmt.Printf("|%8.3f|%-8.2f|%08.3f|\n", 3.14159, 3.14159, -3.14159)
	fmt.Printf("|%.3g|%.10g|\n", 3.14159, 1.0/3)
	fmt.Printf("|%10s|%-10s|%.2s|\n", "go", "go", "golang")
	fmt.Printf("|%.4d|%6.4d|\n", 7, 7)
	fmt.Printf("|%#x|%#o|%#b|\n", 255, 8, 5)

	// width and precision from arguments
	fmt.Printf("|%*d|%-*d|%.*f|\n", 5, 1, 5, 2, 2, 3.14159)

	// a simple aligned table
	rows := []struct {
		name  string
		price float64
	}{{"apple", 1.5}, {"watermelon", 12.25}, {"fig", 0.4}}
	for _, r := range rows {
		fmt.Printf("%-12s %8.2f\n", r.name, r.price)
	}
}
```

Output:

```text
|    42|42    |000042|+42| 42|
|   3.142|3.14    |-003.142|
|3.14|0.3333333333|
|        go|go        |go|
|0007|  0007|
|0xff|010|0b101|
|    1|2    |3.14|
apple            1.50
watermelon      12.25
fig              0.40
```

**Edge case: width counts runes, not display columns.** `%-6s` pads `"日本"` with 4 spaces because it has 2 runes, but each of those characters takes two columns in most terminals, so the table will look misaligned. For East Asian text or emoji, you need a third-party width library (or `text/tabwriter` with care).

**Edge case: the `0` flag** is ignored for strings, and for a left-aligned (`-`) value.

### 1.5 Explicit argument indexes

`%[n]verb` uses the n-th argument (1-based). After it, the next verb continues with argument n+1. This lets you print one value several times.

```go
package main

import "fmt"

func main() {
	fmt.Printf("%[1]d %[1]x %[1]o %[1]b\n", 64)
	fmt.Printf("%[2]s %[1]s\n", "world", "hello")
	fmt.Printf("%d %d %[1]d %d\n", 1, 2) // after %[1]d, the next verb uses argument 2
	fmt.Printf("%[3]*.[2]*[1]f|\n", 12.0, 2, 6)
}
```

Output:

```text
64 40 100 1000000
hello world
1 2 1 2
 12.00|
```

### 1.6 What happens when the format is wrong

`fmt` never panics on a bad format. It writes an error marker into the output instead, so mistakes are visible but not fatal. `go vet` catches most of these at build time, and runs automatically as part of `go test`.

| Problem | Example | Output |
| --- | --- | --- |
| Wrong type for verb | `Printf("%d", "hi")` | `%!d(string=hi)` |
| Too few arguments | `Printf("%d %d", 1)` | `1 %!d(MISSING)` |
| Too many arguments | `Printf("%d", 1, 2)` | `1%!(EXTRA int=2)` |
| Bad argument index | `Printf("%[3]d", 1)` | `%!d(BADINDEX)` |
| Non-int for `*` | `Printf("%*d", "x", 1)` | `%!(BADWIDTH)1` |
| Unknown verb | `Printf("%z", 1)` | `%!z(int=1)` |
| Nil pointer receiver panics in `String()` | | `<nil>` |
| Other panic inside `String()` | | `%!v(PANIC=String method: ...)` |

```go
package main

import "fmt"

type Bad struct{}

func (Bad) String() string { panic("boom") }

type Safe struct{ name string }

func (s *Safe) String() string { return s.name } // would panic on a nil *Safe

func main() {
	fmt.Printf("%d\n", "hi")
	fmt.Printf("%d %d\n", 1)
	fmt.Printf("%d\n", 1, 2)
	fmt.Printf("%[3]d\n", 1)
	fmt.Printf("%z\n", 1)
	fmt.Printf("%v\n", Bad{})
	var s *Safe
	fmt.Printf("%v\n", s) // fmt catches the nil-pointer panic and prints <nil>
}
```

Output:

```text
%!d(string=hi)
1 %!d(MISSING)
1
%!(EXTRA int=2)%!d(BADINDEX)
%!z(int=1)
%!v(PANIC=String method: boom)
<nil>
```

Look at the third line: the `EXTRA` marker is appended **after** everything else, including the `\n` in the format, so it lands at the start of the next line. When output looks shifted by one line, check for an extra argument.

### 1.7 How fmt decides what to print: the interface chain

When the verb is `%v` (or `%s`, `%q`, `%x`, `%X`), `fmt` checks the operand for these interfaces, **in this order**, and uses the first one it finds:

1. **`fmt.Formatter`** (`Format(f fmt.State, verb rune)`): full control, used for **every** verb.
2. For `%#v` only: **`fmt.GoStringer`** (`GoString() string`).
3. **`error`** (`Error() string`).
4. **`fmt.Stringer`** (`String() string`).

Only if none matches does it use reflection to print the value field by field. Verbs such as `%d` skip steps 3 and 4: `%d` on a type with a `String` method prints the number.

```go
package main

import (
	"errors"
	"fmt"
)

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

type Token string

func (t Token) String() string   { return "Token(***)" }
func (t Token) GoString() string { return `Token("***")` }

type Both struct{}

func (Both) String() string { return "stringer" }
func (Both) Error() string  { return "error wins" }

func main() {
	c := Celsius(21.456)
	fmt.Println(c)                    // String()
	fmt.Printf("%v %s %d\n", c, c, 3) // %v and %s use String()
	fmt.Printf("%.2f\n", c)           // %f does NOT use String(): formats the float
	fmt.Printf("%v %#v\n", Token("secret"), Token("secret"))
	fmt.Println(Both{})
	fmt.Println(errors.New("plain error"))

	// String methods are found on elements of slices and maps too
	fmt.Println([]Celsius{1, 2.5})
}
```

Output:

```text
21.5°C
21.5°C 21.5°C 3
21.46
Token(***) Token("***")
error wins
plain error
[1.0°C 2.5°C]
```

#### Implementing `fmt.Formatter`

Implement `Format` when one type should print differently depending on the verb and flags, the way `%v` and `%+v` of some error libraries print a short message or a full stack.

```go
package main

import (
	"fmt"
	"strings"
)

type Money struct {
	Cents    int64
	Currency string
}

func (m Money) Format(f fmt.State, verb rune) {
	switch verb {
	case 'v', 's':
		s := fmt.Sprintf("%d.%02d %s", m.Cents/100, m.Cents%100, m.Currency)
		if f.Flag('+') {
			s = "Money{" + s + "}"
		}
		if w, ok := f.Width(); ok && len(s) < w {
			pad := strings.Repeat(" ", w-len(s))
			if f.Flag('-') {
				s += pad
			} else {
				s = pad + s
			}
		}
		fmt.Fprint(f, s)
	case 'd':
		fmt.Fprint(f, m.Cents)
	default:
		// delegate the standard "bad verb" message
		fmt.Fprintf(f, "%%!%c(Money=%d)", verb, m.Cents)
	}
}

func main() {
	m := Money{12345, "EUR"}
	fmt.Printf("%v\n%+v\n%d\n|%14v|\n|%-14v|\n%x\n", m, m, m, m, m, m)
}
```

Output:

```text
123.45 EUR
Money{123.45 EUR}
12345
|    123.45 EUR|
|123.45 EUR    |
%!x(Money=12345)
```

`fmt.State` gives you `Width()`, `Precision()`, `Flag(c)` and is itself an `io.Writer`. `fmt.FormatString(state, verb)` (Go 1.20+) rebuilds the original directive such as `%-14v`, which is handy when you want to wrap a value and forward the same directive to it.

### 1.8 The infinite recursion trap in `String()`

Calling `Sprintf("%v", t)` inside `t`'s own `String` method calls `String` again, forever, until the stack overflows. Convert to a type **without** the method first.

```go
package main

import "fmt"

type Level int

// WRONG: func (l Level) String() string { return fmt.Sprintf("Level(%v)", l) } // infinite recursion

func (l Level) String() string {
	return fmt.Sprintf("Level(%d)", int(l)) // convert, or use %d which ignores String()
}

type Config struct {
	Name string
	Port int
}

func (c Config) String() string {
	type plain Config // same fields, no methods
	return fmt.Sprintf("Config%+v", plain(c))
}

func main() {
	fmt.Println(Level(3))
	fmt.Println(Config{"api", 8080})
}
```

Output:

```text
Level(3)
Config{Name:api Port:8080}
```

`go vet` reports the first form as "Sprintf format %v with arg l causes recursive String method call".

### 1.9 Value vs pointer receivers and printing

If `String` has a **pointer** receiver, a value of type `T` does not have that method (see [12.methods](../../01.basics/12.methods/README.md)). `fmt` then prints the fields instead:

```go
package main

import "fmt"

type V struct{ n int }

func (v *V) String() string { return fmt.Sprintf("V#%d", v.n) }

func main() {
	v := V{7}
	fmt.Println(v)  // value: no String method in its method set
	fmt.Println(&v) // pointer: String is used
	fmt.Println([]V{{1}}, []*V{{2}})
}
```

Output:

```text
{7}
V#7
[{1}] [V#2]
```

Rule of thumb: give `String` a **value receiver** unless the type is large or must not be copied.

### 1.10 `Errorf` and `%w`

`fmt.Errorf` builds an error. With the `%w` verb, the resulting error **wraps** its operand, so `errors.Is` and `errors.As` can see through it. Since Go 1.20 a single `Errorf` can contain several `%w` verbs.

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
)

var ErrQuota = errors.New("quota exceeded")

func main() {
	err := fmt.Errorf("upload %q: %w", "a.txt", fs.ErrNotExist)
	fmt.Println(err)
	fmt.Println(errors.Is(err, fs.ErrNotExist))

	flat := fmt.Errorf("upload: %v", fs.ErrNotExist) // %v: text only, chain is lost
	fmt.Println(errors.Is(flat, fs.ErrNotExist))

	both := fmt.Errorf("sync failed: %w; also %w", fs.ErrPermission, ErrQuota)
	fmt.Println(both)
	fmt.Println(errors.Is(both, fs.ErrPermission), errors.Is(both, ErrQuota))

	fmt.Println(errors.Unwrap(err) == fs.ErrNotExist)
	fmt.Println(errors.Unwrap(both)) // nil: multi-%w errors implement Unwrap() []error instead
}
```

Output:

```text
upload "a.txt": file does not exist
true
false
sync failed: permission denied; also quota exceeded
true true
true
<nil>
```

Edge cases:

- `%w` with a `nil` operand prints `%!w(<nil>)` and wraps nothing.
- `%w` with a non-error operand prints `%!w(int=1)`. `go vet` flags it.
- `%w` is only meaningful in `Errorf`. In `Printf` it acts like `%v` but `vet` complains.

### 1.11 Scanning: reading formatted input

The `Scan` family is the mirror image of `Print`. Each returns `(n int, err error)` where `n` is how many items were successfully stored.

| Function | Reads from | Newlines |
| --- | --- | --- |
| `Scan`, `Fscan`, `Sscan` | stdin / reader / string | treated as spaces |
| `Scanln`, `Fscanln`, `Sscanln` | stdin / reader / string | stop at newline; must end at newline or EOF |
| `Scanf`, `Fscanf`, `Sscanf` | stdin / reader / string | must match the format exactly |

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var name string
	var age int
	n, err := fmt.Sscan("ana 31", &name, &age)
	fmt.Println(n, err, name, age)

	var x, y int
	n, err = fmt.Sscanf("pos=10,20", "pos=%d,%d", &x, &y)
	fmt.Println(n, err, x, y)

	var hex int
	fmt.Sscanf("ff", "%x", &hex)
	fmt.Println(hex)

	// a type error stops scanning; n tells you how far it got
	n, err = fmt.Sscan("7 seven", &x, &y)
	fmt.Println(n, err)

	// Fscan reads whitespace-separated tokens across lines
	r := strings.NewReader("1 2\n3\n4 5")
	sum := 0
	for {
		var v int
		if _, err := fmt.Fscan(r, &v); err != nil {
			fmt.Println("stopped:", err)
			break
		}
		sum += v
	}
	fmt.Println("sum:", sum)
}
```

Output:

```text
2 <nil> ana 31
2 <nil> 10 20
255
1 expected integer
stopped: EOF
sum: 15
```

For line-oriented input (reading a file or user input line by line), `bufio.Scanner` from [section 4](#4-bytes-and-bufio) is faster and simpler. Use `fmt.Scan*` for small, structured inputs such as competitive-programming style data.

### 1.12 Performance notes

- `fmt` uses reflection and interface boxing. In a hot loop, `strconv.Itoa`, `strconv.AppendInt` or `strings.Builder` are several times faster than `Sprintf`.
- `fmt.Append*` (Go 1.19+) avoids the allocation of a new string when you already have a buffer.
- `fmt.Sprint(x)` for a single string `x` still allocates; just use `x`.
- Since Go 1.26, `fmt.Errorf("constant text")` with no arguments allocates about as little as `errors.New`.

### 1.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| Using `Println` with a format string: `Println("x=%d", x)` | Use `Printf`. `vet` reports "Println call has possible Printf formatting directive". |
| Forgetting `\n` at the end of `Printf` | `Printf` never adds a newline. |
| `%v` inside the type's own `String()` | Convert to the underlying type or a method-less copy. |
| Expecting `%v` of a struct field pointer to show the pointee | Only top-level pointers to structs print `&{...}`. Print `*p` or use a `String` method. |
| `String()` on a pointer receiver, printing a value | Use a value receiver, or print `&v`. |
| `%d` on a value whose `String()` you wanted | `%d` ignores `String`; use `%v` or `%s`. |
| Wrapping errors with `%v` | Use `%w` so `errors.Is/As` work. |
| Assuming width aligns Unicode text | Width counts runes, not terminal columns. |
| Comparing printed pointer addresses or `%p` in tests | Addresses change every run. |

### 1.14 Practice

1. Print the numbers 0 to 15 as a table with columns for decimal, binary (4 digits, zero padded), octal and hex (`%#x`).
2. Write a `Percent float64` type whose `String()` prints `12.5%`. Make sure `%.1f` on it still prints the raw number.
3. Using `%[n]` indexes, print `"x is 255 (0xff, 0b11111111)"` with a single argument.
4. Implement `fmt.Formatter` for a `Matrix [][]float64` type so that `%v` prints one row per line and `%.2v` uses 2 decimals.
5. Use `fmt.Sscanf` to parse `"2026-12-14"` into three ints. What happens with `"2026-12"`?

---

## 2. strings: Builder, Cut and CutLast

[01.basics › strings package](../../01.basics/04.strings-runes-bytes/README.md) introduced `Contains`, `Split`, `Join` and friends. This section goes further: building strings efficiently, splitting them with the `Cut` family, the iterator functions added in Go 1.24, and every edge case that bites people in production.

### 2.1 Why string concatenation in a loop is slow

Strings are **immutable**. `s += "x"` cannot change `s`; it allocates a brand-new string, copies the old bytes and the new bytes into it, and throws the old one away. In a loop of `n` iterations that copies roughly `n²/2` bytes.

```go
s := ""
for i := 0; i < 10000; i++ {
	s += "x" // allocates and copies every time: O(n²)
}
```

`strings.Builder` fixes this. It keeps a growing `[]byte` internally and turns it into a string **without copying** when you call `String()`.

### 2.2 `strings.Builder`

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder // the zero value is ready to use

	b.WriteString("Hello")
	b.WriteByte(',')
	b.WriteRune(' ')
	b.WriteRune('世')
	b.Write([]byte("界"))
	fmt.Fprintf(&b, " %d+%d=%d", 2, 2, 4) // *Builder is an io.Writer

	fmt.Println(b.String())
	fmt.Println("len:", b.Len(), "bytes")

	b.Reset() // empty it (and drop the buffer)
	fmt.Printf("%q %d\n", b.String(), b.Len())
}
```

Output:

```text
Hello, 世界 2+2=4
len: 19 bytes
"" 0
```

| Method | What it does |
| --- | --- |
| `WriteString(s)` | append a string |
| `WriteByte(c)` | append one byte |
| `WriteRune(r)` | append the UTF-8 encoding of a rune |
| `Write(p)` | append a byte slice (makes `*Builder` an `io.Writer`) |
| `String()` | return the contents (no copy) |
| `Len()` | number of **bytes** written so far |
| `Cap()` | current capacity of the internal buffer |
| `Grow(n)` | make sure at least `n` more bytes fit without reallocating |
| `Reset()` | empty the builder |

All `Write*` methods return an `error` that is **always nil**; they exist only to satisfy interfaces like `io.Writer` and `io.StringWriter`.

#### Pre-sizing with `Grow`

When you know (or can estimate) the final size, call `Grow` once. The builder then allocates exactly once.

```go
package main

import (
	"fmt"
	"strings"
)

func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	n := len(sep) * (len(parts) - 1)
	for _, p := range parts {
		n += len(p)
	}
	var b strings.Builder
	b.Grow(n)
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		b.WriteString(sep)
		b.WriteString(p)
	}
	return b.String()
}

func main() {
	fmt.Println(join([]string{"a", "bb", "ccc"}, ", "))
	var b strings.Builder
	b.Grow(64)
	fmt.Println(b.Len(), b.Cap() >= 64)
}
```

Output:

```text
a, bb, ccc
0 true
```

This is exactly how `strings.Join` is implemented, so prefer `strings.Join` when you already have a slice.

#### Never copy a non-empty Builder

A `Builder` remembers its own address. Copying a builder that has content and then writing to the copy **panics**, because two builders would share one buffer and `String()` would no longer be safe.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()

	var a strings.Builder
	a.WriteString("hi")
	b := a // copies the struct, including the internal pointer
	b.WriteString("!")
}
```

Output:

```text
recovered: strings: illegal use of non-zero Builder copied by value
```

Pass a builder around as `*strings.Builder`, never by value. `go vet` does not catch this copy; only the runtime check does, and only when the copy is written to, so treat it as a rule to remember. Copying an **empty** builder is fine.

#### Builder vs `bytes.Buffer` vs `+`

| Tool | Use it when |
| --- | --- |
| `+` / `+=` | joining a **fixed, small** number of strings: `a + "/" + b`. The compiler handles this in one allocation. |
| `fmt.Sprintf` | formatting is needed and speed does not matter |
| `strings.Join` | you already have a `[]string` |
| `strings.Builder` | building a string piece by piece, in a loop |
| `bytes.Buffer` | you also need to **read** from it, or you want `[]byte` in the end (see [section 4](#4-bytes-and-bufio)) |

### 2.3 `Cut`, `CutPrefix`, `CutSuffix` and `CutLast`

Before Go 1.18 you split `key=value` with `Index` and slicing, which is easy to get wrong (off-by-one, forgetting `-1`). The `Cut` family does it in one call and tells you whether the separator was found.

| Function | Since | Returns | Splits at |
| --- | --- | --- | --- |
| `strings.Cut(s, sep)` | 1.18 | `before, after string, found bool` | **first** `sep` |
| `strings.CutLast(s, sep)` | **1.27** | `before, after string, found bool` | **last** `sep` |
| `strings.CutPrefix(s, prefix)` | 1.20 | `after string, found bool` | leading `prefix` |
| `strings.CutSuffix(s, suffix)` | 1.20 | `before string, found bool` | trailing `suffix` |

The same four functions exist in package `bytes` for `[]byte`.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	// Cut: split at the FIRST separator
	k, v, ok := strings.Cut("user=ana=admin", "=")
	fmt.Printf("%q %q %v\n", k, v, ok)

	// CutLast (Go 1.27+): split at the LAST separator
	dir, file, ok := strings.CutLast("/srv/www/index.html", "/")
	fmt.Printf("%q %q %v\n", dir, file, ok)

	name, ext, _ := strings.CutLast("archive.tar.gz", ".")
	fmt.Println(name, ext)

	host, port, _ := strings.CutLast("[::1]:8080", ":")
	fmt.Println(host, port)

	// separator not found: before is the whole string, after is ""
	a, b, ok := strings.Cut("no-separator", "=")
	fmt.Printf("%q %q %v\n", a, b, ok)
	a, b, ok = strings.CutLast("no-separator", "=")
	fmt.Printf("%q %q %v\n", a, b, ok)

	// CutPrefix / CutSuffix
	rest, ok := strings.CutPrefix("Bearer abc123", "Bearer ")
	fmt.Printf("%q %v\n", rest, ok)
	rest, ok = strings.CutPrefix("Basic xyz", "Bearer ")
	fmt.Printf("%q %v\n", rest, ok) // not found: s is returned unchanged

	base, ok := strings.CutSuffix("report.csv", ".csv")
	fmt.Printf("%q %v\n", base, ok)
}
```

Output:

```text
"user" "ana=admin" true
"/srv/www" "index.html" true
archive.tar gz
[::1] 8080
"no-separator" "" false
"no-separator" "" false
"abc123" true
"Basic xyz" false
"report" true
```

Edge cases of the `Cut` family:

- **Not found:** `Cut` and `CutLast` return `(s, "", false)`. `CutPrefix` and `CutSuffix` return `(s, false)`. You always get a usable value back, so `before, _, _ := strings.Cut(line, "#")` is a one-liner "strip comment".
- **Empty separator:** `Cut(s, "")` returns `("", s, true)` because the empty string is found at index 0. `CutLast(s, "")` returns `(s, "", true)` because the last empty match is at the end.
- **Separator at the edges:** `Cut("=x", "=")` gives `("", "x", true)`; `Cut("x=", "=")` gives `("x", "", true)`. Check `found`, not whether `after` is empty.
- **No allocation:** the results are sub-slices of `s`, so `Cut` never copies.
- **Keeping a tiny piece of a huge string keeps the huge string alive.** If you cut a 10-byte key out of a 100 MB string and store only the key, the whole 100 MB stays in memory. Use `strings.Clone(key)` (Go 1.20+) to copy just the piece.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	show := func(before, after string, found bool) { fmt.Printf("%q %q %v\n", before, after, found) }
	show(strings.Cut("abc", ""))
	show(strings.CutLast("abc", ""))
	show(strings.Cut("=x", "="))
	show(strings.Cut("x=", "="))

	// typical use: parse "key: value" headers
	for _, line := range []string{"Host: example.com", "Accept:*/*", "bad header"} {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			fmt.Printf("skip %q\n", line)
			continue
		}
		fmt.Printf("%s => %s\n", strings.TrimSpace(name), strings.TrimSpace(value))
	}
}
```

Output:

```text
"" "abc" true
"abc" "" true
"" "x" true
"x" "" true
Host => example.com
Accept => */*
skip "bad header"
```

### 2.4 Iterating over parts without building a slice (Go 1.24+)

`strings.Split` and `strings.Fields` return a `[]string`, which allocates. Go 1.24 added iterator versions that hand you one piece at a time. Use them with `for range` (see [02.iterators](../02.iterators/README.md)).

| Iterator (Go 1.24+) | Slice version |
| --- | --- |
| `strings.Lines(s)` | (none; keeps the `\n`) |
| `strings.SplitSeq(s, sep)` | `strings.Split` |
| `strings.SplitAfterSeq(s, sep)` | `strings.SplitAfter` |
| `strings.FieldsSeq(s)` | `strings.Fields` |
| `strings.FieldsFuncSeq(s, f)` | `strings.FieldsFunc` |

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	text := "first line\nsecond line\nno newline at end"
	for line := range strings.Lines(text) {
		fmt.Printf("%q\n", line) // each line KEEPS its trailing "\n"
	}

	for part := range strings.SplitSeq("a,b,,c", ",") {
		fmt.Printf("[%s]", part)
	}
	fmt.Println()

	for w := range strings.FieldsSeq("  many   spaces\there ") {
		fmt.Printf("<%s>", w)
	}
	fmt.Println()

	isSep := func(r rune) bool { return !unicode.IsLetter(r) }
	for w := range strings.FieldsFuncSeq("hi! how-are_you?", isSep) {
		fmt.Printf("<%s>", w)
	}
	fmt.Println()
}
```

Output:

```text
"first line\n"
"second line\n"
"no newline at end"
[a][b][][c]
<many><spaces><here>
<hi><how><are><you>
```

Strip the newline of each line with `strings.TrimSuffix(line, "\n")` (and `"\r\n"` for Windows files), or use `bufio.Scanner`, which removes it for you.

### 2.5 Split edge cases everyone hits

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.Split("a,b,c", ","))
	fmt.Printf("%q\n", strings.Split("", ","))     // NOT an empty slice: one empty string
	fmt.Printf("%q\n", strings.Split("a,b,", ",")) // trailing empty element
	fmt.Printf("%q\n", strings.Split("abc", ""))   // empty sep splits into UTF-8 characters
	fmt.Printf("%q\n", strings.SplitN("a,b,c,d", ",", 2))
	fmt.Printf("%q\n", strings.SplitN("a,b", ",", 0)) // n == 0: nil
	fmt.Printf("%q\n", strings.SplitAfter("a,b,c", ","))
	fmt.Printf("%q\n", strings.Fields(""))         // Fields of empty: empty slice
	fmt.Printf("%q\n", strings.Fields("  a  b  ")) // no empty strings, ever

	fmt.Println(len(strings.Split("", ",")), len(strings.Fields("")))
}
```

Output:

```text
["a" "b" "c"]
[""]
["a" "b" ""]
["a" "b" "c"]
["a" "b,c,d"]
[]
["a," "b," "c"]
[]
["a" "b"]
1 0
```

The most common bug: `strings.Split(input, ",")` on an empty input gives `[""]`, a slice with **one** element. If an empty input should mean "no items", check for it first, or use `strings.FieldsFunc(s, func(r rune) bool { return r == ',' })`, which never produces empty strings.

### 2.6 Comparing, searching and counting

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.EqualFold("Go", "GO"))          // case-insensitive, Unicode aware
	fmt.Println(strings.EqualFold("straße", "STRASSE")) // simple folding only: false
	fmt.Println(strings.Compare("a", "b"), "a" < "b")

	fmt.Println(strings.Index("chicken", "ken"), strings.LastIndex("go gopher", "go"))
	fmt.Println(strings.IndexAny("golang", "ny"), strings.IndexByte("golang", 'l'))
	fmt.Println(strings.IndexRune("chicken", 'k'), strings.IndexFunc("Hello", func(r rune) bool { return r == 'l' }))
	fmt.Println(strings.Index("abc", "z")) // -1 when not found

	fmt.Println(strings.Count("cheese", "e"), strings.Count("five", "")) // "" counts rune boundaries: 4+1
	fmt.Println(strings.ContainsAny("hello", "xyz"), strings.ContainsRune("hello", 'e'))
	fmt.Println(strings.ContainsFunc("abc1", func(r rune) bool { return r >= '0' && r <= '9' }))
	fmt.Println(strings.HasPrefix("golang", "go"), strings.HasSuffix("golang", "ng"))
}
```

Output:

```text
true
false
-1 true
4 3
4 2
4 2
-1
3 5
false true
true
true true
```

Prefer `==` over `strings.Compare`; it is clearer and just as fast. `Compare` exists for symmetry with `bytes.Compare` and for passing to sort functions (`cmp.Compare` is the generic version, see [section 10](#10-sorting-and-cmp)).

### 2.7 Transforming strings

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	fmt.Println(strings.ToUpper("héllo"), strings.ToLower("ÀB"), strings.ToTitle("ǆ"))
	fmt.Println(strings.Repeat("ab", 3), strings.Repeat("x", 0) == "")

	fmt.Println(strings.Replace("oink oink oink", "k", "ky", 2))
	fmt.Println(strings.ReplaceAll("oink oink", "oink", "moo"))
	fmt.Println(strings.Replace("abc", "", "-", -1)) // empty old: inserted between every rune

	// Replacer: many replacements in one pass, safe for concurrent use
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	fmt.Println(r.Replace("a < b && c > d"))

	// Map: transform or drop each rune (return -1 to drop)
	noDigits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return -1
		}
		return r
	}, "a1b2c3")
	fmt.Println(noDigits)

	fmt.Printf("%q\n", strings.TrimSpace("  \t hi \n"))
	fmt.Printf("%q\n", strings.Trim("xxhixx", "x"))
	fmt.Printf("%q\n", strings.Trim("abchicba", "abc"))    // a SET of characters, not a prefix
	fmt.Printf("%q\n", strings.TrimPrefix("abchi", "abc")) // an exact prefix
	fmt.Printf("%q\n", strings.TrimLeft("aaab", "a"))
	fmt.Printf("%q\n", strings.TrimFunc("123abc456", unicode.IsDigit))
}
```

Output:

```text
HÉLLO àb ǅ
ababab true
oinky oinky oink
moo moo
-a-b-c-
a &lt; b &amp;&amp; c &gt; d
abc
"hi"
"hi"
"hi"
"hi"
"b"
"abc"
```

**`Trim` vs `TrimPrefix` is the #1 transform bug.** `strings.TrimLeft(s, "https://")` removes any of the characters `h t p s : /` from the left, so `"https://shop.com"` becomes `"op.com"`. Use `TrimPrefix` to remove an exact prefix.

**Replacer rules:** pairs are tried in argument order at each position, and replacements are not re-scanned. `NewReplacer("a", "b", "b", "a")` swaps `a` and `b` correctly in one pass, something two `ReplaceAll` calls cannot do.

**`strings.Title` is deprecated:** it does not handle Unicode word boundaries. Use `golang.org/x/text/cases` for proper title casing.

### 2.8 `strings.Reader`

`strings.NewReader(s)` gives you an `io.Reader` (plus `io.Seeker`, `io.ReaderAt`, `io.ByteScanner`, `io.RuneScanner` and `io.WriterTo`) over a string, without copying it. It is how you feed a string to any function that expects a reader, which you will do constantly in tests.

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("hello, reader")
	fmt.Println(r.Len(), r.Size())

	buf := make([]byte, 5)
	n, _ := r.Read(buf)
	fmt.Println(n, string(buf[:n]), r.Len())

	r.Seek(-6, io.SeekEnd)
	rest, _ := io.ReadAll(r)
	fmt.Println(string(rest))

	r.Reset("new data") // reuse the reader
	b, _ := r.ReadByte()
	fmt.Println(string(b))
}
```

Output:

```text
13 13
5 hello 8
reader
n
```

### 2.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `s += x` in a loop | `strings.Builder` (or `strings.Join` if you have a slice) |
| Copying a `strings.Builder` by value | Pass `*strings.Builder` |
| `strings.Split("", ",")` expected to be empty | It returns `[""]`; check for empty input first |
| `TrimLeft(s, "prefix")` | `TrimPrefix(s, "prefix")` |
| `Index` + slicing with off-by-one errors | `Cut`, `CutLast`, `CutPrefix`, `CutSuffix` |
| Using `LastIndex` + slicing to split on the last separator | `CutLast` (Go 1.27+) |
| Lowercasing both sides to compare | `strings.EqualFold` (no allocation) |
| Holding a small `Cut` result from a huge string | `strings.Clone(part)` |
| `len(s)` as "number of characters" | `utf8.RuneCountInString(s)` (see [section 3](#3-unicode-and-utf-8)) |

### 2.10 Practice

1. Write `parseQuery(q string) map[string]string` for `"a=1&b=2&flag"` using only `strings.SplitSeq` and `strings.Cut`. A key without `=` maps to `""`.
2. Use `strings.CutLast` to write `splitExt(name string) (base, ext string)` so that `"a.tar.gz"` gives `("a.tar", ".gz")` and `".bashrc"` gives `(".bashrc", "")`.
3. Build a 10 000 line CSV string with `strings.Builder` and `Grow`. Compare its speed with `+=` using `testing.Benchmark`.
4. Write a `Replacer` that turns `:)` into `🙂` and `:(` into `🙁`. Why is it safe to share one `*strings.Replacer` between goroutines?
5. Count the words in a text with `strings.FieldsSeq` without creating a `[]string`.

---

## 3. Unicode and UTF-8

[01.basics › strings and UTF-8](../../01.basics/04.strings-runes-bytes/README.md) showed that a Go string is a sequence of **bytes**, usually holding UTF-8 text, and that a `rune` is a Unicode code point. This section covers the packages that work on that text correctly: `unicode/utf8`, `unicode` and `unicode/utf16`, plus the cases where even runes are not enough.

### 3.1 The mental model in one picture

```text
text:        "héllo👋"
characters:   h   é      l   l   o   👋
code points:  68  E9     6C  6C  6F  1F44B           (runes)
UTF-8 bytes:  68  C3 A9  6C  6C  6F  F0 9F 91 8B     (len = 10)
```

| Question | Answer in Go |
| --- | --- |
| How many bytes? | `len(s)` |
| How many code points? | `utf8.RuneCountInString(s)` |
| How many user-visible characters? | not in the standard library (grapheme clusters, see 3.8) |
| How many terminal columns? | not in the standard library (East Asian width) |

UTF-8 uses 1 to 4 bytes per code point:

| Code point range | Bytes | Example |
| --- | --- | --- |
| U+0000 to U+007F | 1 | `A` |
| U+0080 to U+07FF | 2 | `é`, `ж` |
| U+0800 to U+FFFF | 3 | `世`, `€` |
| U+10000 to U+10FFFF | 4 | `👋`, `𝄞` |

### 3.2 `unicode/utf8`: encoding and decoding by hand

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo👋"
	fmt.Println(len(s), utf8.RuneCountInString(s))

	// Decode the first rune and its size in bytes
	r, size := utf8.DecodeRuneInString(s[1:])
	fmt.Printf("%c %d\n", r, size)

	// Decode the LAST rune: walk backwards
	r, size = utf8.DecodeLastRuneInString(s)
	fmt.Printf("%c %d\n", r, size)

	// How many bytes would a rune need?
	fmt.Println(utf8.RuneLen('A'), utf8.RuneLen('é'), utf8.RuneLen('世'), utf8.RuneLen('👋'), utf8.RuneLen(-1))

	// Encode a rune into bytes
	buf := make([]byte, utf8.UTFMax) // UTFMax == 4
	n := utf8.EncodeRune(buf, '€')
	fmt.Printf("% x\n", buf[:n])

	// Append a rune to a byte slice (Go 1.18+)
	b := utf8.AppendRune([]byte("price: "), '€')
	fmt.Println(string(b))

	// Is this byte the start of a rune?
	fmt.Println(utf8.RuneStart(s[1]), utf8.RuneStart(s[2]))
}
```

Output:

```text
10 6
é 2
👋 4
1 2 3 4 -1
e2 82 ac
price: €
true false
```

### 3.3 Invalid UTF-8 and `utf8.RuneError`

A Go string can hold **any** bytes, including bytes that are not valid UTF-8 (a file in Latin-1, a truncated network read, binary data). When Go decodes such bytes it produces `utf8.RuneError` (U+FFFD, shown as `�`) and advances **one byte**.

```go
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	bad := "a\xffb\xe4\xb8" // \xff is never valid; \xe4\xb8 is a truncated 3-byte rune
	fmt.Println(utf8.ValidString(bad), utf8.ValidString("héllo"))

	for i, r := range bad {
		fmt.Printf("%d:%q ", i, r)
	}
	fmt.Println()

	r, size := utf8.DecodeRuneInString("\xff")
	fmt.Println(r == utf8.RuneError, size)

	// A REAL U+FFFD in the text decodes to RuneError too, but with size 3
	r, size = utf8.DecodeRuneInString("�")
	fmt.Println(r == utf8.RuneError, size)

	// Empty input: RuneError with size 0
	r, size = utf8.DecodeRuneInString("")
	fmt.Println(r == utf8.RuneError, size)

	// Clean up invalid sequences
	fmt.Printf("%q\n", strings.ToValidUTF8(bad, "?"))

	// Converting a rune that is not a valid code point gives "�"
	fmt.Printf("%q %q %v\n", string(rune(0xD800)), string(rune(-1)), utf8.ValidRune(0xD800))
}
```

Output:

```text
false true
0:'a' 1:'�' 2:'b' 3:'�' 4:'�' 
true 1
true 3
true 0
"a?b?"
"�" "�" false
```

Key facts:

- **`range` over a string never panics.** Bad bytes become `RuneError` one byte at a time: the truncated 2-byte sequence at index 3 produced **two** errors.
- `strings.ToValidUTF8` replaces each **run** of invalid bytes with one replacement, which is why `\xe4\xb8` became a single `?`.
- To tell a real `U+FFFD` from a decoding error, look at the **size**: an error has size 1 (or 0 for empty input).
- Surrogate halves (`U+D800` to `U+DFFF`) and values above `U+10FFFF` are not valid runes. `utf8.ValidRune` reports this.
- Converting `[]byte` to `string` **does not** validate. Validate input from outside your program with `utf8.Valid` if it matters.
- `encoding/json` replaces invalid UTF-8 with `U+FFFD` when marshalling (v1) or rejects it (v2 default, see [section 12](#12-encodingjsonv2)).

### 3.4 Working at rune boundaries: truncating and reversing safely

Slicing a string by byte index can cut a multi-byte character in half.

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

// truncate returns at most max bytes of s without splitting a rune.
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max-- // step back to the start of the rune
	}
	return s[:max]
}

// truncateRunes returns at most n runes.
func truncateRunes(s string, n int) string {
	i := 0
	for pos := range s { // pos is the byte index of each rune
		if i == n {
			return s[:pos]
		}
		i++
	}
	return s
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	s := "日本語テキスト"
	fmt.Printf("%q\n", s[:4])          // broken: cuts 本 in half
	fmt.Printf("%q\n", truncate(s, 4)) // safe: 日 only
	fmt.Printf("%q\n", truncateRunes(s, 3))
	fmt.Println(reverse("héllo, 世界"))
	fmt.Println(reverse("é")) // e + combining accent: reversal by rune breaks it
}
```

Output:

```text
"日\xe6"
"日"
"日本語"
界世 ,olléh
́e
```

The last line shows the limit of runes: `"é"` is **one** visible character (é) made of **two** code points. Reversing by rune moves the accent in front of the `e`. See 3.8.

### 3.5 The `unicode` package: classifying runes

| Function | True for |
| --- | --- |
| `unicode.IsLetter(r)` | letters in any script: `a`, `é`, `ж`, `世` |
| `unicode.IsDigit(r)` | decimal digits in any script: `0`, `٣` (Arabic-Indic 3) |
| `unicode.IsNumber(r)` | any number: digits plus `½`, `Ⅷ`, `²` |
| `unicode.IsSpace(r)` | `' '`, `\t`, `\n`, `\v`, `\f`, `\r`, U+0085, U+00A0 and other Unicode spaces |
| `unicode.IsUpper/IsLower/IsTitle(r)` | case categories |
| `unicode.IsPunct(r)` | punctuation: `!`, `,`, `¿` |
| `unicode.IsSymbol(r)` | symbols: `+`, `$`, `©`, `€` |
| `unicode.IsMark(r)` | combining marks such as U+0301 |
| `unicode.IsControl(r)` | control characters |
| `unicode.IsGraphic(r)`, `IsPrint(r)` | visible characters (`IsPrint` allows only ASCII space as a space) |
| `unicode.Is(table, r)`, `unicode.In(r, tables...)` | membership in a script or category table |

```go
package main

import (
	"fmt"
	"unicode"
)

func main() {
	for _, r := range "aZ9٣½  !€́世" {
		fmt.Printf("%U letter=%-5v digit=%-5v number=%-5v space=%-5v punct=%-5v symbol=%-5v mark=%v\n",
			r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsNumber(r),
			unicode.IsSpace(r), unicode.IsPunct(r), unicode.IsSymbol(r), unicode.IsMark(r))
	}

	fmt.Println(unicode.Is(unicode.Han, '世'), unicode.Is(unicode.Latin, '世'))
	fmt.Println(unicode.In('ж', unicode.Latin, unicode.Cyrillic))
	fmt.Println(unicode.Is(unicode.Greek, 'λ'))
}
```

Output:

```text
U+0061 letter=true  digit=false number=false space=false punct=false symbol=false mark=false
U+005A letter=true  digit=false number=false space=false punct=false symbol=false mark=false
U+0039 letter=false digit=true  number=true  space=false punct=false symbol=false mark=false
U+0663 letter=false digit=true  number=true  space=false punct=false symbol=false mark=false
U+00BD letter=false digit=false number=true  space=false punct=false symbol=false mark=false
U+0020 letter=false digit=false number=false space=true  punct=false symbol=false mark=false
U+00A0 letter=false digit=false number=false space=true  punct=false symbol=false mark=false
U+0021 letter=false digit=false number=false space=false punct=true  symbol=false mark=false
U+20AC letter=false digit=false number=false space=false punct=false symbol=true  mark=false
U+0301 letter=false digit=false number=false space=false punct=false symbol=false mark=true
U+4E16 letter=true  digit=false number=false space=false punct=false symbol=false mark=false
true false
true
true
```

**Edge case: `IsDigit` is not "is 0-9".** It accepts digits from every script, and `strconv.Atoi("٣")` will then fail. When you mean ASCII digits, write `r >= '0' && r <= '9'`.

### 3.6 Case mapping and case folding

```go
package main

import (
	"fmt"
	"unicode"
)

func main() {
	fmt.Printf("%c %c %c\n", unicode.ToUpper('é'), unicode.ToLower('Ж'), unicode.ToTitle('ǆ'))
	fmt.Printf("%c\n", unicode.ToUpper('ß')) // no single-rune uppercase: unchanged
	fmt.Printf("%c %c\n", unicode.To(unicode.UpperCase, 'a'), unicode.TurkishCase.ToUpper('i'))

	// SimpleFold walks the orbit of equivalent runes: K -> k -> K (Kelvin sign) -> K
	r := 'K'
	for i := 0; i < 4; i++ {
		fmt.Printf("%U ", r)
		r = unicode.SimpleFold(r)
	}
	fmt.Println()
}
```

Output:

```text
É ж ǅ
ß
A İ
U+004B U+006B U+212A U+004B 
```

- `unicode` only does **one rune to one rune** mappings. Full case mapping like `ß` to `SS` needs `golang.org/x/text/cases`.
- `strings.EqualFold` uses simple folding, so `"K"` (Kelvin sign U+212A) equals `"k"`, but `"ß"` does not equal `"ss"`.
- Language-specific rules (Turkish dotted/dotless i) are in `unicode.TurkishCase` and `unicode.AzeriCase`.

### 3.7 Unicode tables, versions and categories

- `unicode.Version` tells you which Unicode version the tables follow. Go 1.27 upgraded from Unicode 15 to **Unicode 17**, so newer emoji and scripts are classified correctly.
- Tables are exported by category (`unicode.L`, `unicode.Lu`, `unicode.Nd`, ...), by script (`unicode.Latin`, `unicode.Han`, ...) and by property (`unicode.White_Space`, ...). The maps `unicode.Categories`, `unicode.Scripts` and `unicode.Properties` let you look them up by name.
- Go 1.25 added `unicode.CategoryAliases` (`"Letter"` for `"L"`), the `Cn` (unassigned) and `LC` (cased letter) categories, and made `unicode.C` include unassigned code points.

```go
package main

import (
	"fmt"
	"unicode"
)

func main() {
	fmt.Println(unicode.Version)
	fmt.Println(unicode.CategoryAliases["Letter"], unicode.CategoryAliases["Decimal_Number"])
	_, ok := unicode.Scripts["Cyrillic"]
	fmt.Println(ok, unicode.Is(unicode.Categories["Sc"], '€'))
}
```

Output:

```text
17.0.0
L Nd
true true
```

### 3.8 Beyond runes: graphemes, normalization and width

The standard library stops at code points. Three real-world problems need more:

| Problem | Example | Where to look |
| --- | --- | --- |
| **Grapheme clusters**: one visible character made of several runes | `"é"` (é), `"👍🏽"`, flags like `"🇯🇵"`, family emoji | `github.com/rivo/uniseg` |
| **Normalization**: the same text with different bytes | `"é"` (U+00E9) vs `"é"` | `golang.org/x/text/unicode/norm` |
| **Display width**: columns in a terminal | `世` takes 2 columns | `golang.org/x/text/width`, `github.com/mattn/go-runewidth` |

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	composed := "é"    // é as one code point
	decomposed := "é" // e + combining acute accent
	fmt.Println(composed, decomposed, composed == decomposed)
	fmt.Println(utf8.RuneCountInString(composed), utf8.RuneCountInString(decomposed))

	flag := "🇯🇵"
	thumbs := "👍🏽"
	fmt.Println(utf8.RuneCountInString(flag), utf8.RuneCountInString(thumbs))
}
```

Output:

```text
é é false
1 2
2 2
```

Both strings print as `é`, but they are not `==`, and the "one character" emoji are two runes each. Normalize user input (usually to NFC) before comparing or using it as a map key.

### 3.9 UTF-16 (`unicode/utf16`)

You meet UTF-16 when talking to Windows APIs, JavaScript string lengths or some binary formats. Code points above U+FFFF become a **surrogate pair** of two 16-bit units.

```go
package main

import (
	"fmt"
	"unicode/utf16"
)

func main() {
	units := utf16.Encode([]rune("a👋"))
	fmt.Printf("%04X\n", units)
	fmt.Println(string(utf16.Decode(units)))
	fmt.Println(utf16.IsSurrogate(rune(units[1])), utf16.RuneLen('👋'))

	hi, lo := utf16.EncodeRune('👋')
	fmt.Printf("%X %X %c\n", hi, lo, utf16.DecodeRune(hi, lo))
}
```

Output:

```text
[0061 D83D DC4B]
a👋
true 2
D83D DC4B 👋
```

`utf16.RuneLen` was added in Go 1.23. A JavaScript `"a👋".length` is 3 because it counts UTF-16 units.

### 3.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `len(s)` as the character count | `utf8.RuneCountInString(s)` (and graphemes for user-visible count) |
| `s[i]` to get "the i-th character" | It is a **byte**. Range over the string, or convert to `[]rune` once. |
| `s[:n]` to truncate user text | Cut at a rune boundary (3.4) |
| `unicode.IsDigit` to validate numbers | Check `'0' <= r && r <= '9'` |
| Comparing user text byte by byte | Normalize first (`x/text/unicode/norm`) |
| Converting `[]rune(s)` inside a loop | Convert once outside the loop; it allocates |
| Assuming the text is valid UTF-8 | `utf8.ValidString` or `strings.ToValidUTF8` at the boundary |

### 3.11 Practice

1. Write `isASCII(s string) bool` that does not allocate. (Hint: check bytes against `utf8.RuneSelf`.)
2. Write `capitalize(s string) string` that uppercases only the first **rune**, so `"élan"` becomes `"Élan"`.
3. Count letters, digits, spaces and others in a mixed-script string.
4. Write a function that replaces each invalid byte in a `[]byte` with `\xNN` text so the bad bytes are visible in logs.
5. Why does `strings.ToUpper("ß")` return `"SS"` in some languages but Go returns `"ß"` from `unicode.ToUpper`? Which package should you reach for?

---

## 4. Bytes and bufio

`bytes` is the `[]byte` twin of `strings`, plus the very useful `bytes.Buffer`. `bufio` wraps any reader or writer with a buffer so that many small reads and writes become a few big ones, and gives you `bufio.Scanner`, the standard way to read input line by line.

### 4.1 Package `bytes`: the strings API for `[]byte`

Almost every function in `strings` has a `bytes` twin with the same name and behaviour: `Contains`, `Index`, `Split`, `Fields`, `Cut`, `CutLast` (Go 1.27+), `CutPrefix`, `TrimSpace`, `ToUpper`, `ReplaceAll`, `Lines`/`SplitSeq` (Go 1.24+) and so on. Use `bytes` when your data is already a `[]byte` (file contents, network packets) so you do not pay for a conversion to `string`.

```go
package main

import (
	"bytes"
	"fmt"
)

func main() {
	data := []byte("GET /index.html HTTP/1.1\r\nHost: example.com\r\n")

	line, rest, _ := bytes.Cut(data, []byte("\r\n"))
	fields := bytes.Fields(line)
	fmt.Printf("%s | %s | %s\n", fields[0], fields[1], fields[2])

	name, value, _ := bytes.Cut(bytes.TrimSpace(rest), []byte(":"))
	fmt.Printf("%s=%s\n", name, bytes.TrimSpace(value))

	fmt.Println(bytes.HasPrefix(data, []byte("GET")), bytes.Count(data, []byte("\r\n")))
	fmt.Printf("%s\n", bytes.ToUpper([]byte("shout")))
}
```

Output:

```text
GET | /index.html | HTTP/1.1
Host=example.com
true 2
SHOUT
```

The few things that differ from `strings`:

| Thing | Why |
| --- | --- |
| `bytes.Equal(a, b)` | slices cannot be compared with `==` (except to `nil`). `Equal` treats `nil` and empty as equal. |
| `bytes.Compare(a, b)` | ordering of byte slices |
| `bytes.Clone(b)` (Go 1.20+) | copy a slice; returns `nil` for `nil` input |
| `bytes.Runes(b)` | decode into `[]rune` |
| results are sub-slices | `bytes.TrimSpace`, `bytes.Cut`, `bytes.Fields` return slices that **share memory** with the input |

```go
package main

import (
	"bytes"
	"fmt"
)

func main() {
	var nilSlice []byte
	empty := []byte{}
	fmt.Println(bytes.Equal(nilSlice, empty), nilSlice == nil, empty == nil)

	// results share memory with the input
	buf := []byte("  hello  ")
	trimmed := bytes.TrimSpace(buf)
	trimmed[0] = 'J'
	fmt.Printf("%q %q\n", trimmed, buf)

	safe := bytes.Clone(bytes.TrimSpace([]byte("  world  ")))
	fmt.Printf("%q\n", safe)
}
```

Output:

```text
true true false
"Jello" "  Jello  "
"world"
```

Changing `trimmed` changed `buf`: they are views of the same array. Clone when you keep a piece and the original buffer will be reused (very common with `bufio.Scanner`, see 4.6).

### 4.2 `bytes.Buffer`: a growable read/write buffer

A `bytes.Buffer` is a byte slice with a read position. Writes append at the end; reads consume from the front. The zero value is an empty buffer ready to use. `*bytes.Buffer` implements `io.Reader`, `io.Writer`, `io.ByteScanner`, `io.RuneScanner`, `io.ReaderFrom`, `io.WriterTo` and `io.StringWriter`.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	var buf bytes.Buffer
	buf.WriteString("hello ")
	buf.Write([]byte("world"))
	buf.WriteByte('!')
	fmt.Fprintf(&buf, " %d", 2026)
	fmt.Println(buf.String(), buf.Len())

	// Reading consumes from the front
	p := make([]byte, 5)
	n, _ := buf.Read(p)
	fmt.Printf("read %q, %d left: %q\n", p[:n], buf.Len(), buf.String())

	word, err := buf.ReadString(' ')
	fmt.Printf("%q %v\n", word, err)

	fmt.Printf("next 3: %q\n", buf.Next(3))

	// Copy the rest somewhere else
	buf.WriteTo(os.Stdout)
	fmt.Println()

	// Reading an empty buffer returns io.EOF
	_, err = buf.Read(p)
	fmt.Println(err == io.EOF)

	// Peek (Go 1.26+) looks ahead without consuming
	b := bytes.NewBufferString("abcdef")
	peek, _ := b.Peek(3)
	fmt.Printf("%s %d\n", peek, b.Len())
}
```

Output:

```text
hello world! 2026 17
read "hello", 12 left: " world! 2026"
" " <nil>
next 3: "wor"
ld! 2026
true
abc 6
```

| Method | What it does |
| --- | --- |
| `bytes.NewBuffer(b)`, `NewBufferString(s)` | start with existing content (the buffer takes ownership of `b`) |
| `Write`, `WriteString`, `WriteByte`, `WriteRune` | append |
| `Read`, `ReadByte`, `ReadRune`, `ReadBytes(delim)`, `ReadString(delim)` | consume from the front |
| `UnreadByte`, `UnreadRune` | step back after the last read |
| `Next(n)` | return and consume the next `n` bytes |
| `Peek(n)` (Go 1.26+) | return the next `n` bytes without consuming |
| `Bytes()`, `String()` | the **unread** part |
| `Len()`, `Cap()`, `Available()` | sizes |
| `Grow(n)`, `Truncate(n)`, `Reset()` | manage capacity and contents |
| `ReadFrom(r)`, `WriteTo(w)` | bulk transfer with an `io.Reader`/`io.Writer` |

**Edge case: `Bytes()` aliases the buffer.** The slice returned by `Bytes()` (and `Next`, `Peek`) is valid only until the next write, read or `Reset`. Copy it if you keep it.

```go
package main

import (
	"bytes"
	"fmt"
)

func main() {
	var buf bytes.Buffer
	buf.WriteString("first")
	view := buf.Bytes()

	buf.Reset()
	buf.WriteString("SECOND")
	fmt.Printf("%s\n", view) // the old view now shows new data
}
```

Output:

```text
SECON
```

`view` still has length 5, but the bytes underneath it were overwritten by the second write.

**Edge case: do not copy a `bytes.Buffer` value** after use, for the same reason as `strings.Builder`: pass `*bytes.Buffer`.

### 4.3 Why `bufio` exists

Every `Read` or `Write` on an `*os.File` or a network connection is a **system call**, which is expensive. Writing a file one byte at a time means one system call per byte. `bufio` puts a memory buffer (4096 bytes by default) in front: small reads and writes hit the buffer, and only full buffers go to the operating system.

```text
your code ──small writes──▶ [ bufio.Writer 4 KiB ] ──one big write──▶ os.File
os.File ──one big read──▶ [ bufio.Reader 4 KiB ] ──small reads──▶ your code
```

### 4.4 `bufio.Writer` and the `Flush` you must not forget

```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush() // without this, nothing may ever be printed

	for i := 1; i <= 3; i++ {
		fmt.Fprintf(w, "line %d\n", i)
	}
	fmt.Fprintln(w, "buffered:", w.Buffered(), "available:", w.Available())
}
```

Output:

```text
line 1
line 2
line 3
buffered: 21 available: 4075
```

Rules for `bufio.Writer`:

- Data sits in memory until the buffer is full or you call **`Flush`**. If the program exits first, it is lost. Always `Flush` (and check its error) before closing the underlying file.
- Once a write fails, the `Writer` remembers the error and every later write returns it. Check the error from `Flush` at the end, and you have checked them all.
- `bufio.NewWriterSize(w, n)` picks a different buffer size. If `w` is already a `*bufio.Writer` with at least that size, it is returned as is.
- A `bufio.Writer` is **not** safe for concurrent use.

Correct pattern for files:

```go
func writeLines(path string, lines []string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	w := bufio.NewWriter(f)
	for _, l := range lines {
		w.WriteString(l)
		w.WriteByte('\n')
	}
	return w.Flush() // reports any write error that happened above
}
```

### 4.5 `bufio.Reader`

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	r := bufio.NewReader(strings.NewReader("héllo world\nsecond line\nlast"))

	peek, _ := r.Peek(2) // look without consuming
	fmt.Printf("peek %q\n", peek)

	ch, size, _ := r.ReadRune()
	fmt.Printf("rune %c size %d\n", ch, size)
	r.UnreadRune() // put it back

	line, err := r.ReadString('\n') // includes the delimiter
	fmt.Printf("%q %v\n", line, err)

	word, _ := r.ReadBytes(' ')
	fmt.Printf("%q\n", word)

	for {
		line, err := r.ReadString('\n')
		fmt.Printf("%q err=%v\n", line, err)
		if err == io.EOF {
			break // the last line has no '\n' but is still returned WITH io.EOF
		}
	}
}
```

Output:

```text
peek "h\xc3"
rune h size 1
"héllo world\n" <nil>
"second "
"line\n" err=<nil>
"last" err=EOF
```

**The edge case that loses data:** when the input does not end with the delimiter, `ReadString` returns the remaining text **and** `io.EOF` together. Process `line` before checking `err`, or you drop the last line.

| Method | Notes |
| --- | --- |
| `ReadString(delim)`, `ReadBytes(delim)` | include the delimiter; allocate a new result |
| `ReadSlice(delim)` | no allocation, but the result is overwritten by the next read; fails with `bufio.ErrBufferFull` if the line is longer than the buffer |
| `ReadLine()` | low-level; use `Scanner` or `ReadString` instead |
| `ReadRune()`, `UnreadRune()`, `ReadByte()`, `UnreadByte()` | one item at a time; only the last read can be unread |
| `Peek(n)` | look ahead; `n` cannot exceed the buffer size |
| `Discard(n)` | skip bytes |
| `Buffered()` | bytes already in the buffer |
| `Reset(r)` | reuse with a new source |

### 4.6 `bufio.Scanner`: the easy way to read lines, words or records

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	input := "alpha\r\nbeta\n\ngamma" // Windows line ending, an empty line, no final newline
	sc := bufio.NewScanner(strings.NewReader(input))
	n := 0
	for sc.Scan() {
		n++
		fmt.Printf("%d: %q\n", n, sc.Text()) // newline (and \r) removed
	}
	if err := sc.Err(); err != nil { // nil at a normal EOF
		fmt.Println("error:", err)
	}

	words := bufio.NewScanner(strings.NewReader("the quick  brown\tfox"))
	words.Split(bufio.ScanWords)
	count := 0
	for words.Scan() {
		count++
	}
	fmt.Println("words:", count)

	runes := bufio.NewScanner(strings.NewReader("añb"))
	runes.Split(bufio.ScanRunes)
	for runes.Scan() {
		fmt.Printf("[%s]", runes.Text())
	}
	fmt.Println()
}
```

Output:

```text
1: "alpha"
2: "beta"
3: ""
4: "gamma"
words: 4
[a][ñ][b]
```

Built-in split functions:

| Split function | Token |
| --- | --- |
| `bufio.ScanLines` (default) | one line, without `\n` or a trailing `\r` |
| `bufio.ScanWords` | space-separated words (`unicode.IsSpace`) |
| `bufio.ScanRunes` | one UTF-8 character (invalid bytes become U+FFFD) |
| `bufio.ScanBytes` | one byte |

#### Long lines: `bufio.ErrTooLong`

By default a token may be at most **64 KiB** (`bufio.MaxScanTokenSize`). A longer line makes `Scan` return `false` and `Err()` return `bufio.ErrTooLong`. Logs, minified JSON and CSV exports hit this all the time. Call `Buffer` **before** the first `Scan` to raise the limit.

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	long := strings.Repeat("x", 100_000)

	sc := bufio.NewScanner(strings.NewReader(long))
	for sc.Scan() {
	}
	fmt.Println("default:", sc.Err())

	sc = bufio.NewScanner(strings.NewReader(long))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024) // start at 64 KiB, grow up to 1 MiB
	for sc.Scan() {
		fmt.Println("line length:", len(sc.Text()))
	}
	fmt.Println("with Buffer:", sc.Err())
}
```

Output:

```text
default: bufio.Scanner: token too long
line length: 100000
with Buffer: <nil>
```

#### `Bytes()` is reused, `Text()` copies

`sc.Bytes()` returns a view into the scanner's buffer that is overwritten by the next `Scan`. If you store it, clone it. `sc.Text()` returns a fresh string and is always safe.

```go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
)

func main() {
	sc := bufio.NewScanner(strings.NewReader("aaa\nbbb\nccc\n"))
	sc.Buffer(make([]byte, 4), 4) // a tiny buffer makes the reuse visible
	var wrong, right [][]byte
	for sc.Scan() {
		wrong = append(wrong, sc.Bytes())              // all point into the same buffer
		right = append(right, bytes.Clone(sc.Bytes())) // independent copies
	}
	fmt.Printf("%s\n%s\n", wrong, right)
}
```

Output:

```text
[ccc ccc ccc]
[aaa bbb ccc]
```

#### Writing your own split function

A `SplitFunc` receives the unread data and whether the input has ended, and returns how far to advance, the token, and an error. Return `0, nil, nil` to ask for more data.

```go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
)

// scanCommaSeparated splits on commas and trims spaces.
func scanCommaSeparated(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil // no more tokens
	}
	if i := bytes.IndexByte(data, ','); i >= 0 {
		return i + 1, bytes.TrimSpace(data[:i]), nil
	}
	if atEOF {
		return len(data), bytes.TrimSpace(data), nil // last token without a comma
	}
	return 0, nil, nil // need more data
}

func main() {
	sc := bufio.NewScanner(strings.NewReader("red, green,blue ,  yellow"))
	sc.Split(scanCommaSeparated)
	for sc.Scan() {
		fmt.Printf("%q ", sc.Text())
	}
	fmt.Println()
}
```

Output:

```text
"red" "green" "blue" "yellow" 
```

To stop scanning early from inside a split function without an error, return the token together with `bufio.ErrFinalToken`.

#### `Scanner` or `Reader`?

| Use `bufio.Scanner` when | Use `bufio.Reader` when |
| --- | --- |
| reading lines/words/records one by one | you need to mix line reads with byte/rune reads |
| line length has a known upper bound | lines can be arbitrarily large |
| you want `\r\n` handled for you | you need the exact bytes, delimiters included |

### 4.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| Forgetting `Flush` on a `bufio.Writer` | `defer w.Flush()` for stdout; `return w.Flush()` for files |
| Ignoring `sc.Err()` after the loop | Always check it; `ErrTooLong` silently ends the loop otherwise |
| Lines over 64 KiB with `Scanner` | `sc.Buffer(...)` before the first `Scan` |
| Storing `sc.Bytes()` | `bytes.Clone` it or use `sc.Text()` |
| Dropping the last line from `ReadString` | Handle the returned data before checking `io.EOF` |
| Wrapping the same reader in two `bufio.Reader`s | The first one may have buffered data the second never sees; create one and pass it around |
| Comparing slices with `==` | `bytes.Equal` |
| Keeping `buf.Bytes()` after more writes | Copy it first |

### 4.8 Practice

1. Write `tail(r io.Reader, n int) []string` that returns the last `n` lines using a `bufio.Scanner` and a ring of `n` strings.
2. Read a file of `key=value` lines with `bufio.Scanner`, skipping blank lines and lines starting with `#`.
3. Write a split function that splits input into sentences on `.`, `!` or `?`.
4. Write 1 000 000 numbers to a file with and without `bufio.Writer` and compare the time.
5. Implement `wc` (lines, words, bytes) reading standard input with a single pass.

---

## 5. io fundamentals

Package `io` defines the small interfaces that every source and destination of bytes in Go implements: files, network connections, HTTP bodies, compressors, hashes, buffers. Learn these well and you can plug any of them into any other. [01.basics › common interfaces](../../01.basics/13.interfaces/README.md#5-common-standard-library-interfaces) introduced `io.Reader` and `io.Writer`; here is the full picture.

### 5.1 The core interfaces

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }
type Closer interface { Close() error }
type Seeker interface { Seek(offset int64, whence int) (int64, error) }
```

and their combinations: `ReadWriter`, `ReadCloser`, `WriteCloser`, `ReadWriteCloser`, `ReadSeeker`, `ReadSeekCloser`, `WriteSeeker`, `ReadWriteSeeker`.

Optional, more specialised interfaces:

| Interface | Method | Implemented by (examples) |
| --- | --- | --- |
| `io.ReaderAt` | `ReadAt(p, off)` | `*os.File`, `*strings.Reader`, `*bytes.Reader` |
| `io.WriterAt` | `WriteAt(p, off)` | `*os.File` |
| `io.ReaderFrom` | `ReadFrom(r)` | `*os.File`, `*bytes.Buffer`, `*bufio.Writer` |
| `io.WriterTo` | `WriteTo(w)` | `*bytes.Buffer`, `*strings.Reader`, `*bufio.Reader` |
| `io.ByteReader`, `io.ByteScanner` | `ReadByte`, `UnreadByte` | `*bufio.Reader`, `*bytes.Buffer` |
| `io.RuneReader`, `io.RuneScanner` | `ReadRune`, `UnreadRune` | `*bufio.Reader`, `*strings.Reader` |
| `io.StringWriter` | `WriteString(s)` | `*os.File`, `*bufio.Writer`, `*strings.Builder` |

### 5.2 The `Read` contract (read this twice)

`Read(p)` reads **up to** `len(p)` bytes into `p` and returns how many it read. The rules:

1. It may return **fewer** bytes than `len(p)` even when more data is coming (a network packet arrived, a pipe had little data). This is normal, not an error.
2. It may return `n > 0` **and** a non-nil error in the same call, for example the last bytes together with `io.EOF`. **Always process `p[:n]` before looking at `err`.**
3. At the end of the data it returns `0, io.EOF` (or `n > 0, io.EOF`). `io.EOF` is not a failure; it is the normal end signal.
4. `0, nil` is allowed but discouraged; treat it as "nothing happened" and call again.
5. A `Read` must not keep `p` after it returns.

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("Hello, Gophers!")
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			fmt.Printf("%q ", buf[:n]) // 1. use the data first
		}
		if errors.Is(err, io.EOF) {
			fmt.Println("<EOF>") // 2. normal end
			break
		}
		if err != nil {
			fmt.Println("real error:", err) // 3. a real problem
			break
		}
	}
}
```

Output:

```text
"Hell" "o, G" "ophe" "rs!" <EOF>
```

The `Write` contract is stricter: `Write` must return a non-nil error if it writes fewer than `len(p)` bytes, and it must not modify `p`.

### 5.3 Helpers you should use instead of raw `Read` loops

| Helper | What it does | End-of-data behaviour |
| --- | --- | --- |
| `io.ReadAll(r)` | read everything into memory | returns `nil` error at EOF |
| `io.ReadFull(r, buf)` | fill `buf` exactly | `io.EOF` if nothing was read, `io.ErrUnexpectedEOF` if only part was read |
| `io.ReadAtLeast(r, buf, min)` | read at least `min` bytes | like `ReadFull` |
| `io.Copy(dst, src)` | stream everything from `src` to `dst` | returns `nil` error at EOF |
| `io.CopyN(dst, src, n)` | stream exactly `n` bytes | `io.EOF` if `src` had fewer |
| `io.CopyBuffer(dst, src, buf)` | `Copy` with your own buffer | |
| `io.WriteString(w, s)` | write a string, using `StringWriter` when available | |

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	all, err := io.ReadAll(strings.NewReader("everything"))
	fmt.Printf("%q %v\n", all, err)

	header := make([]byte, 4)
	_, err = io.ReadFull(strings.NewReader("PK\x03\x04rest"), header)
	fmt.Printf("% x %v\n", header, err)

	_, err = io.ReadFull(strings.NewReader("PK"), header)
	fmt.Println(err, errors.Is(err, io.ErrUnexpectedEOF))

	_, err = io.ReadFull(strings.NewReader(""), header)
	fmt.Println(err)

	n, err := io.Copy(os.Stdout, strings.NewReader("copied to stdout\n"))
	fmt.Println(n, err)

	n, err = io.CopyN(os.Stdout, strings.NewReader("abcdef"), 3)
	fmt.Println("", n, err)
	n, err = io.CopyN(io.Discard, strings.NewReader("ab"), 3)
	fmt.Println(n, err)
}
```

Output:

```text
"everything" <nil>
50 4b 03 04 <nil>
unexpected EOF true
EOF
copied to stdout
17 <nil>
abc 3 <nil>
2 EOF
```

**`io.ReadAll` reads everything into memory.** Never call it on input you do not control (an HTTP request body, an upload) without a limit; wrap the reader with `io.LimitReader` or `http.MaxBytesReader` first. Since Go 1.26 `ReadAll` is about twice as fast and returns a minimally sized slice, but the memory risk is the same.

**`io.Copy` uses fast paths.** If `src` implements `io.WriterTo` or `dst` implements `io.ReaderFrom`, `Copy` calls that instead of using a 32 KiB buffer. Copying file to file or file to socket on Linux can then use `copy_file_range` or `sendfile` and never move the data through your program.

### 5.4 Composing readers and writers

These adapters let you build pipelines out of small pieces.

| Adapter | Result |
| --- | --- |
| `io.LimitReader(r, n)` | reads at most `n` bytes, then `io.EOF` |
| `io.MultiReader(r1, r2, ...)` | reads `r1` to the end, then `r2`, ... (concatenation) |
| `io.TeeReader(r, w)` | everything read from `r` is also written to `w` |
| `io.MultiWriter(w1, w2, ...)` | every write goes to all writers (like `tee`) |
| `io.NewSectionReader(ra, off, n)` | a window of `n` bytes starting at `off` of an `io.ReaderAt` |
| `io.NewOffsetWriter(wa, off)` (Go 1.20+) | writes to an `io.WriterAt` starting at `off` |
| `io.NopCloser(r)` | turns a `Reader` into a `ReadCloser` whose `Close` does nothing |
| `io.Discard` | a `Writer` that throws everything away |

```go
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// Limit
	limited := io.LimitReader(strings.NewReader("0123456789"), 4)
	b, _ := io.ReadAll(limited)
	fmt.Printf("%s\n", b)

	// Concatenate
	multi := io.MultiReader(strings.NewReader("head-"), strings.NewReader("body-"), strings.NewReader("tail"))
	b, _ = io.ReadAll(multi)
	fmt.Printf("%s\n", b)

	// Hash while copying: read once, two destinations
	var saved bytes.Buffer
	h := sha256.New()
	tee := io.TeeReader(strings.NewReader("payload"), h)
	io.Copy(&saved, tee)
	fmt.Printf("%s %x\n", saved.String(), h.Sum(nil)[:4])

	// Write to two places at once
	var logCopy bytes.Buffer
	w := io.MultiWriter(os.Stdout, &logCopy)
	fmt.Fprintln(w, "to both")
	fmt.Printf("copy has %d bytes\n", logCopy.Len())

	// Section of a ReaderAt
	sec := io.NewSectionReader(strings.NewReader("HEADER|data|FOOTER"), 7, 4)
	b, _ = io.ReadAll(sec)
	fmt.Printf("%s size=%d\n", b, sec.Size())
}
```

Output:

```text
0123
head-body-tail
payload 239f59ed
to both
copy has 8 bytes
data size=4
```

### 5.5 `io.Pipe`: connect a writer to a reader in memory

`io.Pipe()` returns a connected `*PipeReader` and `*PipeWriter`. Each `Write` blocks until a `Read` consumes the data. Use it when one function wants to **write** its output and another wants to **read** it, for example streaming a JSON encoding into an HTTP request body without building it in memory. The writer must run in a separate goroutine.

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
)

func main() {
	pr, pw := io.Pipe()

	go func() {
		enc := json.NewEncoder(pw)
		for i := 1; i <= 3; i++ {
			if err := enc.Encode(map[string]int{"n": i}); err != nil {
				pw.CloseWithError(err) // the reader will receive this error
				return
			}
		}
		pw.Close() // the reader gets io.EOF
	}()

	data, err := io.ReadAll(pr) // in real code: http.Post(url, "application/json", pr)
	fmt.Printf("%s%v\n", data, err)
}
```

Output:

```text
{"n":1}
{"n":2}
{"n":3}
<nil>
```

Forgetting to `Close` the writer leaves the reader blocked forever. `CloseWithError` passes a failure to the reading side.

### 5.6 Writing your own Reader and Writer

Implementing these interfaces is how you make your types work with the whole ecosystem.

```go
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// upperReader wraps a Reader and upper-cases ASCII letters.
type upperReader struct{ r io.Reader }

func (u upperReader) Read(p []byte) (int, error) {
	n, err := u.r.Read(p)
	for i := 0; i < n; i++ { // only touch p[:n]
		if 'a' <= p[i] && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err // pass the error through unchanged
}

// countingWriter counts the bytes written through it.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// infinite is a Reader that never ends: it must be limited by the caller.
type infinite byte

func (b infinite) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(b)
	}
	return len(p), nil
}

func main() {
	cw := &countingWriter{w: os.Stdout}
	io.Copy(cw, upperReader{strings.NewReader("hello, io!\n")})
	fmt.Println("bytes:", cw.n)

	b, _ := io.ReadAll(io.LimitReader(infinite('z'), 5))
	fmt.Println(string(b))
}
```

Output:

```text
HELLO, IO!
bytes: 11
zzzzz
```

### 5.7 Seeking

`Seek(offset, whence)` moves the read/write position. `whence` is `io.SeekStart`, `io.SeekCurrent` or `io.SeekEnd`. It returns the new absolute offset.

```go
package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("0123456789")

	pos, _ := r.Seek(3, io.SeekStart)
	b := make([]byte, 2)
	r.Read(b)
	fmt.Println(pos, string(b))

	pos, _ = r.Seek(-3, io.SeekEnd)
	rest, _ := io.ReadAll(r)
	fmt.Println(pos, string(rest))

	pos, _ = r.Seek(0, io.SeekCurrent) // "where am I?"
	fmt.Println(pos)

	_, err := r.Seek(-1, io.SeekStart)
	fmt.Println(err)

	// ReadAt does not use or change the position
	r.ReadAt(b, 8)
	fmt.Println(string(b))
}
```

Output:

```text
3 34
7 789
10
strings.Reader.Seek: negative position
89
```

### 5.8 Closing: who closes what

- **Whoever opens a resource closes it.** If your function receives an `io.Reader`, do not close it; the caller owns it.
- Close in a `defer` right after a successful open, **after** checking the open error.
- For **writers**, `Close` can report the final write error (for example, the disk filled up while flushing). Check it.
- Wrappers like `gzip.Writer` must be closed **before** the underlying file, or the output is truncated (see [section 20](#20-compression-and-archives)).
- Calling `Close` twice is undefined unless the type documents it. `*os.File` returns an error the second time.

### 5.9 Common errors in package `io`

| Error | Meaning |
| --- | --- |
| `io.EOF` | normal end of input |
| `io.ErrUnexpectedEOF` | input ended in the middle of something (a fixed-size record, a JSON value) |
| `io.ErrShortWrite` | a writer accepted fewer bytes than asked but returned no error |
| `io.ErrShortBuffer` | the buffer is too small for the data |
| `io.ErrNoProgress` | many calls to `Read` returned `0, nil` |
| `io.ErrClosedPipe` | read or write on a closed pipe |

Compare with `errors.Is(err, io.EOF)` rather than `==` when the error may be wrapped. Functions that return `io.EOF` itself (like `Read`) document that they never wrap it, so `err == io.EOF` is fine there.

### 5.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| Ignoring `n` when `err != nil` | Process `p[:n]` first |
| Assuming one `Read` fills the buffer | Use `io.ReadFull` |
| Treating `io.EOF` as an error to report | It means "done" |
| `io.ReadAll` on untrusted input | Wrap with `io.LimitReader` |
| Closing a reader you were given | The opener closes |
| Not closing the write side of an `io.Pipe` | `pw.Close()` or `pw.CloseWithError(err)` |
| Writing your own copy loop | `io.Copy` (and get the fast paths for free) |

### 5.11 Practice

1. Write a `rot13Reader` and use it with `io.Copy(os.Stdout, ...)`.
2. Write `func readRecord(r io.Reader) ([]byte, error)` for records made of a 2-byte big-endian length followed by that many bytes. Return `io.ErrUnexpectedEOF` for truncated records.
3. Use `io.MultiWriter` to write logs to stdout and to a file at the same time.
4. Using `io.Pipe`, stream a large generated CSV into a `gzip.Writer` and count the compressed bytes with your `countingWriter`.
5. Explain why `io.Copy(dst, src)` returns `nil` (not `io.EOF`) when it finishes successfully.

---

## 6. Files, os and os.Root

Package `os` is Go's portable interface to the operating system: files, directories, environment variables, process information. Go 1.24 added `os.Root`, a safe way to work inside one directory without path-traversal bugs. All examples here work inside a temporary directory, so you can run them anywhere.

### 6.1 Whole-file helpers: `os.ReadFile` and `os.WriteFile`

For files that comfortably fit in memory, these two functions are all you need.

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "notes.txt")

	// creates or truncates the file; 0o644 = rw-r--r-- (before umask)
	err := os.WriteFile(path, []byte("first line\nsecond line\n"), 0o644)
	fmt.Println("write:", err)

	data, err := os.ReadFile(path)
	fmt.Printf("read: %q %v\n", data, err)

	_, err = os.ReadFile(filepath.Join(dir, "missing.txt"))
	fmt.Println(err != nil, errors.Is(err, fs.ErrNotExist))

	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println("op:", pe.Op, "| err:", pe.Err)
	}
}
```

Output:

```text
write: <nil>
read: "first line\nsecond line\n" <nil>
true true
op: open | err: no such file or directory
```

`io/ioutil` (`ioutil.ReadFile`, `ioutil.WriteFile`, `ioutil.ReadDir`, `ioutil.TempDir`, ...) is **deprecated** since Go 1.16. Its functions now live in `os` and `io`. You will see it in old code; do not use it in new code.

### 6.2 Opening files: `Open`, `Create`, `OpenFile`

| Function | Same as | Use for |
| --- | --- | --- |
| `os.Open(name)` | `OpenFile(name, O_RDONLY, 0)` | reading |
| `os.Create(name)` | `OpenFile(name, O_RDWR\|O_CREATE\|O_TRUNC, 0o666)` | writing a new file (truncates an existing one!) |
| `os.OpenFile(name, flag, perm)` | | everything else |

Flags for `OpenFile` (combine with `|`):

| Flag | Meaning |
| --- | --- |
| `os.O_RDONLY`, `os.O_WRONLY`, `os.O_RDWR` | exactly one of these: access mode |
| `os.O_APPEND` | every write goes to the end of the file |
| `os.O_CREATE` | create the file if it does not exist |
| `os.O_EXCL` | with `O_CREATE`: fail if the file already exists |
| `os.O_TRUNC` | empty the file when opening |
| `os.O_SYNC` | synchronous I/O |

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	logPath := filepath.Join(dir, "app.log")

	// append-only log file, created if missing
	for _, msg := range []string{"start", "work", "stop"} {
		f, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Fprintln(f, msg)
		f.Close()
	}
	data, _ := os.ReadFile(logPath)
	fmt.Printf("%q\n", data)

	// create only if it does not exist yet (lock files, "never overwrite")
	_, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	fmt.Println(errors.Is(err, fs.ErrExist))
}
```

Output:

```text
"start\nwork\nstop\n"
true
```

### 6.3 Working with an `*os.File`

An `*os.File` is an `io.Reader`, `io.Writer`, `io.Seeker`, `io.ReaderAt`, `io.WriterAt`, `io.Closer`, `io.ReaderFrom` and `io.WriterTo`, so everything from [section 5](#5-io-fundamentals) applies.

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "data.txt")

	f, err := os.Create(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	f.WriteString("hello file\n")
	f.Write([]byte("line two\n"))
	f.WriteAt([]byte("HELLO"), 0) // overwrite at an offset

	f.Seek(0, io.SeekStart) // go back to the beginning to read
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fmt.Println(">", sc.Text())
	}

	info, _ := f.Stat()
	fmt.Println(filepath.Base(f.Name()), info.Size(), "bytes")

	f.Truncate(5)
	if err := f.Sync(); err != nil { // flush OS buffers to disk
		fmt.Println(err)
	}
	b, _ := os.ReadFile(path)
	fmt.Printf("%q\n", b)
}
```

Output:

```text
> HELLO file
> line two
data.txt 20 bytes
"HELLO"
```

- **`Close` errors matter for writes.** Some file systems (NFS, full disks) report write failures only at `Close`. For files you write, check the error of `Close` (see the `writeLines` pattern in [section 4.4](#44-bufiowriter-and-the-flush-you-must-not-forget)).
- **`Sync`** asks the OS to put the data on the physical disk. Without it, a power loss right after `Close` can still lose recent writes. Databases and anything that must survive a crash call `Sync`.
- Concurrent `ReadAt`/`WriteAt` on one `*os.File` are safe. Concurrent `Read`/`Write` share the file offset and will interleave unpredictably.
- Open files use OS file descriptors, which are limited (often 1024 per process). Forgetting `Close` in a loop leads to "too many open files".

### 6.4 File information: `Stat`, `Lstat` and `FileMode`

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("12345"), 0o640)
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0o750)
	link := filepath.Join(dir, "link")
	os.Symlink(file, link)

	for _, p := range []string{file, sub, link} {
		st, _ := os.Stat(p)   // follows symlinks
		lst, _ := os.Lstat(p) // does not follow symlinks
		fmt.Printf("%-5s name=%-5s dir=%-5v perm=%v type=%v symlink=%v\n",
			filepath.Base(p), st.Name(), st.IsDir(), st.Mode().Perm(),
			lst.Mode().Type(), lst.Mode()&os.ModeSymlink != 0)
	}
	st, _ := os.Stat(file)
	fmt.Println("size:", st.Size(), "regular:", st.Mode().IsRegular())

	mode := os.FileMode(0o755) | os.ModeDir
	fmt.Println(mode, mode.IsDir(), mode.IsRegular(), mode.Perm())
}
```

Output:

```text
a.txt name=a.txt dir=false perm=-rw-r----- type=---------- symlink=false
sub   name=sub   dir=true  perm=-rwxr-x--- type=d--------- symlink=false
link  name=link  dir=false perm=-rw-r----- type=L--------- symlink=true
size: 5 regular: true
drwxr-xr-x true false -rwxr-xr-x
```

`fs.FileInfo` (returned by `Stat`) has `Name()`, `Size()`, `Mode()`, `ModTime()`, `IsDir()` and `Sys()` (the platform-specific raw data, such as `*syscall.Stat_t` on Unix).

**Permissions and umask.** The `perm` you pass to `WriteFile`, `OpenFile` and `Mkdir` is filtered by the process umask (usually `022`), so `0o666` becomes `0o644`. Use `f.Chmod` / `os.Chmod` after creation if you need exact bits. On Windows only the "read-only" bit is meaningful.

### 6.5 Checking whether a file exists

There is no `os.Exists`, on purpose: the answer can change right after you check (a race known as TOCTOU, time-of-check to time-of-use). Usually you should just **try the operation and handle the error**. When you truly need the check:

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err // permission denied, I/O error...: we do not know
}

func main() {
	fmt.Println(exists(os.TempDir()))
	fmt.Println(exists("/definitely/not/here"))
}
```

Output:

```text
true <nil>
false <nil>
```

Prefer `errors.Is(err, fs.ErrNotExist)` over the older `os.IsNotExist(err)`: `os.IsNotExist` does **not** unwrap errors wrapped with `%w`.

### 6.6 Directories

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(root)

	fmt.Println(os.Mkdir(filepath.Join(root, "a", "b"), 0o755) != nil)  // parent missing: error
	fmt.Println(os.MkdirAll(filepath.Join(root, "a", "b", "c"), 0o755)) // creates all parents
	fmt.Println(os.MkdirAll(filepath.Join(root, "a", "b", "c"), 0o755)) // already exists: still nil

	os.WriteFile(filepath.Join(root, "a", "z.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(root, "a", "m.txt"), nil, 0o644)

	entries, _ := os.ReadDir(filepath.Join(root, "a")) // sorted by name
	for _, e := range entries {
		fmt.Println(e.Name(), e.IsDir(), e.Type())
	}

	// Rename is a move; it replaces the target file if it exists (on Unix)
	fmt.Println(os.Rename(filepath.Join(root, "a", "m.txt"), filepath.Join(root, "moved.txt")))

	fmt.Println(os.Remove(filepath.Join(root, "a")) != nil) // not empty: error
	fmt.Println(os.RemoveAll(filepath.Join(root, "a")))     // removes everything inside
	fmt.Println(os.RemoveAll(filepath.Join(root, "nope")))  // missing path: nil, not an error
}
```

Output:

```text
true
<nil>
<nil>
b true d---------
m.txt false ----------
z.txt false ----------
<nil>
true
<nil>
<nil>
```

`os.ReadDir` returns `[]fs.DirEntry`, which is cheaper than `[]fs.FileInfo`: it often does not need an extra system call per entry. Call `entry.Info()` only when you need size or modification time.

To walk a whole tree, use `filepath.WalkDir` or `fs.WalkDir` from [section 7](#7-paths-and-iofs). To copy a whole tree, `os.CopyFS(dir, fsys)` (Go 1.23+) copies any `fs.FS` into a directory.

### 6.7 Writing a file atomically

If your program crashes halfway through `os.WriteFile`, the file is left half written. The standard fix: write to a temporary file **in the same directory**, `Sync` it, then `Rename` it over the target. On POSIX systems `rename` is atomic, so readers see either the old file or the new one, never a mix.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func writeFileAtomic(path string, data []byte, perm os.FileMode) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name()) // clean up on any failure
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp.Name(), perm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	target := filepath.Join(dir, "config.json")

	fmt.Println(writeFileAtomic(target, []byte(`{"v":1}`), 0o644))
	fmt.Println(writeFileAtomic(target, []byte(`{"v":2}`), 0o644))
	b, _ := os.ReadFile(target)
	entries, _ := os.ReadDir(dir)
	fmt.Println(string(b), len(entries))
}
```

Output:

```text
<nil>
<nil>
{"v":2} 1
```

`os.CreateTemp(dir, pattern)` replaces the last `*` in the pattern with a random string. `os.MkdirTemp` does the same for directories. With `dir == ""` they use `os.TempDir()`.

### 6.8 `os.Root`: safe access inside one directory (Go 1.24+)

Imagine a server that serves files from `./uploads`, using a name from the request:

```go
os.Open(filepath.Join("uploads", name)) // name = "../../etc/passwd" escapes!
```

Cleaning the path is not enough either: a **symbolic link** inside `uploads` can still point outside. This class of bug is called **path traversal**. `os.Root` solves it at the operating-system level: you open a directory once, and every operation through the `Root` is guaranteed to stay inside it, even through symlinks, and even if the directory is renamed while you use it.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	base, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(base)
	uploads := filepath.Join(base, "uploads")
	os.Mkdir(uploads, 0o755)
	os.WriteFile(filepath.Join(base, "secret.txt"), []byte("top secret"), 0o600)
	os.Symlink(filepath.Join(base, "secret.txt"), filepath.Join(uploads, "sneaky"))

	root, err := os.OpenRoot(uploads)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer root.Close()

	// normal use: create and read files inside the root
	f, _ := root.Create("hello.txt")
	f.WriteString("hi from inside")
	f.Close()
	data, _ := root.ReadFile("hello.txt") // Root.ReadFile: Go 1.25+
	fmt.Println(string(data))

	root.Mkdir("sub", 0o755)

	// escape attempts all fail
	for _, name := range []string{"../secret.txt", "/etc/passwd", "sneaky", "sub/../../secret.txt"} {
		_, err := root.Open(name)
		fmt.Printf("%-20s -> %v\n", name, err)
	}

	// ".." that stays inside is fine
	_, err = root.Stat("sub/../hello.txt")
	fmt.Println("sub/../hello.txt ->", err)
}
```

Output:

```text
hi from inside
../secret.txt        -> openat ../secret.txt: path escapes from parent
/etc/passwd          -> openat /etc/passwd: path escapes from parent
sneaky               -> openat sneaky: path escapes from parent
sub/../../secret.txt -> openat sub/../../secret.txt: path escapes from parent
sub/../hello.txt -> <nil>
```

What `os.Root` offers:

| Since | Methods |
| --- | --- |
| Go 1.24 | `OpenRoot`, `Open`, `Create`, `OpenFile`, `Mkdir`, `Remove`, `Stat`, `Lstat`, `OpenRoot` (sub-root), `FS`, `Name`, `Close`, and `os.OpenInRoot(dir, name)` |
| Go 1.25 | `Chmod`, `Chown`, `Chtimes`, `Lchown`, `Link`, `MkdirAll`, `ReadFile`, `Readlink`, `RemoveAll`, `Rename`, `Symlink`, `WriteFile` |

Rules and edge cases:

- Absolute paths are rejected, even ones that point inside the root.
- Symlinks are followed **only if** the target stays inside the root.
- `..` is allowed when the result stays inside the root.
- `root.FS()` returns an `fs.FS` (also implementing `fs.StatFS`, `fs.ReadFileFS`, `fs.ReadDirFS` and, since Go 1.25, `fs.ReadLinkFS`), so you can pass a safe file system to `http.FileServerFS` or `template.ParseFS`.
- `os.OpenInRoot(dir, name)` is a one-shot helper: open one file safely without keeping a `Root`.
- On platforms without the needed system calls (such as `js/wasm`), `os.Root` does a best-effort check. On Linux, macOS, BSDs and Windows the guarantee is real.
- `os.Root` is not a security sandbox for **untrusted code**; it protects your code from untrusted **paths**.

Rule of thumb: **whenever a file name comes from a user, a network request, an archive or a config file, open it through an `os.Root`.**

### 6.9 Environment variables

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	os.Setenv("APP_PORT", "8080")
	fmt.Println(os.Getenv("APP_PORT"))
	fmt.Printf("%q\n", os.Getenv("NOT_SET")) // "" for missing AND for set-but-empty

	os.Setenv("EMPTY", "")
	v, ok := os.LookupEnv("EMPTY")
	fmt.Printf("%q %v\n", v, ok)
	v, ok = os.LookupEnv("NOT_SET")
	fmt.Printf("%q %v\n", v, ok)

	fmt.Println(os.ExpandEnv("listening on :${APP_PORT} and $APP_PORT, default=${PORT:-80}"))
	fmt.Println(os.Expand("hello $name", func(k string) string { return "<" + k + ">" }))

	os.Unsetenv("APP_PORT")
	_, ok = os.LookupEnv("APP_PORT")
	fmt.Println(ok)
}
```

Output:

```text
8080
""
"" true
"" false
listening on :8080 and 8080, default=
hello <name>
false
```

- `os.Getenv` cannot tell "unset" from "empty". Use `os.LookupEnv` when the difference matters.
- `os.ExpandEnv` understands `$VAR` and `${VAR}` only, not shell syntax like `${VAR:-default}`; the line above shows the unsupported form expanding to an empty string.
- `os.Environ()` returns all variables as `"KEY=value"` strings.
- `os.Setenv` affects the current process and child processes started afterwards, never the parent shell.

### 6.10 Process information and exiting

| Function | Returns |
| --- | --- |
| `os.Args` | command-line arguments; `os.Args[0]` is the program name |
| `os.Getpid()`, `os.Getppid()` | process and parent process IDs |
| `os.Hostname()` | machine name |
| `os.Getwd()`, `os.Chdir(dir)` | current working directory |
| `os.Executable()` | path of the running binary |
| `os.UserHomeDir()`, `os.UserConfigDir()`, `os.UserCacheDir()` | per-user directories, platform aware |
| `os.TempDir()` | default temp directory |
| `os.Exit(code)` | stop immediately with an exit code |

**`os.Exit` does not run deferred functions.** Files are not flushed, `bufio.Writer`s are not flushed, `defer` cleanup does not run. A common pattern is to keep `main` tiny:

```go
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	// all real work here; defers run normally when run returns
	return nil
}
```

Exit codes: `0` means success, anything else means failure. `log.Fatal` calls `os.Exit(1)`; an unrecovered panic exits with code `2`.

### 6.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| `defer f.Close()` before checking the open error | Check `err` first; `f` is nil on error |
| `os.Create` on a file you meant to append to | `OpenFile(..., O_APPEND\|O_CREATE\|O_WRONLY, 0o644)` |
| Ignoring the `Close` error after writing | Return it (named result + defer pattern) |
| `defer f.Close()` inside a loop over many files | Close in each iteration, or move the body into a function |
| `filepath.Join(base, userInput)` to "sandbox" a path | `os.Root` / `os.OpenInRoot` |
| `os.IsNotExist(err)` on wrapped errors | `errors.Is(err, fs.ErrNotExist)` |
| Expecting exact permission bits | They are masked by umask; `Chmod` afterwards |
| Partial files after a crash | Write to temp + `Sync` + `Rename` |
| `os.Exit` with pending defers | Return an error to `main` and exit there |

### 6.12 Practice

1. Write `copyFile(dst, src string) error` with `io.Copy` that preserves the source permissions and reports `Close` errors.
2. Write a function that rotates a log: rename `app.log` to `app.log.1`, `app.log.1` to `app.log.2`, ... keeping 5 files.
3. Build a tiny "file server" function `serve(root *os.Root, name string) ([]byte, error)` and show that `../x` and symlink escapes fail.
4. Write a lock file helper with `O_CREATE|O_EXCL` that fails if another instance is running.
5. Print a table of all `APP_*` environment variables, sorted by name.

---

## 7. Paths and io/fs

Go has **two** path packages and one file-system abstraction:

| Package | Separator | Use for |
| --- | --- | --- |
| `path` | always `/` | URLs, `fs.FS` paths, `embed`, archive entries, anything that is not an OS path |
| `path/filepath` | the OS separator (`/` on Unix, `\` on Windows) | real file paths on disk |
| `io/fs` | always `/` | read-only file systems: disk, embedded files, zip archives, test fakes |

Mixing them up is the classic portability bug: `path.Join` on Windows file paths, or `filepath.Join` to build a URL.

### 7.1 Manipulating paths with `path/filepath`

The output below is from Linux or macOS. On Windows the separator is `\`.

```go
package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	p := filepath.Join("srv", "www", "..", "static", "css", "site.min.css")
	fmt.Println(p)
	fmt.Println(filepath.Dir(p), "|", filepath.Base(p), "|", filepath.Ext(p))

	dir, file := filepath.Split("/a/b/c.txt")
	fmt.Printf("%q %q\n", dir, file)

	fmt.Println(filepath.Clean("a//b/./c/../d/"), filepath.Clean(""), filepath.Clean("/../x"))
	fmt.Printf("%q %q %q\n", filepath.Join("a", "", "/b/", "c"), filepath.Join(), filepath.Join("", ""))
	fmt.Println(filepath.IsAbs("/etc"), filepath.IsAbs("etc"))

	rel, err := filepath.Rel("/home/ana/projects", "/home/ana/docs/a.txt")
	fmt.Println(rel, err)
	_, err = filepath.Rel("/abs", "relative")
	fmt.Println(err)

	fmt.Printf("%q %q %q %q %q\n", filepath.Base(""), filepath.Base("/"), filepath.Dir(""), filepath.Ext("Makefile"), filepath.Ext(".bashrc"))

	fmt.Println(filepath.ToSlash(p), filepath.SplitList("/bin:/usr/bin"))
}
```

Output:

```text
srv/static/css/site.min.css
srv/static/css | site.min.css | .css
"/a/b/" "c.txt"
a/b/d . /x
"a/b/c" "" ""
true false
../docs/a.txt <nil>
Rel: can't make relative relative to /abs
"." "/" "." "" ".bashrc"
srv/static/css/site.min.css [/bin /usr/bin]
```

| Function | Notes |
| --- | --- |
| `Join(elem...)` | joins with the separator and **cleans** the result; empty elements are ignored |
| `Clean(p)` | removes `.`, resolves `..`, collapses `//`; `Clean("")` is `"."` |
| `Dir`, `Base`, `Ext`, `Split` | `Ext` includes the dot; `Ext(".bashrc")` is `".bashrc"` |
| `Abs(p)` | joins with the current directory and cleans |
| `Rel(base, target)` | relative path from `base` to `target`; both must be absolute or both relative |
| `IsAbs(p)` | on Windows, `\foo` is **not** absolute (no drive letter) |
| `IsLocal(p)` (Go 1.20+) | true if `p` is relative and stays inside the current directory (lexically) |
| `Localize(p)` (Go 1.23+) | converts a `/`-separated path into a safe OS path, or errors |
| `ToSlash`, `FromSlash` | convert separators |
| `VolumeName(p)` | `"C:"` on Windows, `""` elsewhere |
| `EvalSymlinks(p)` | resolves all symlinks |
| `Match(pattern, name)`, `Glob(pattern)` | shell-style patterns: `*`, `?`, `[a-z]` (no `**`) |

### 7.2 Validating untrusted paths

```go
package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	for _, p := range []string{"a/b.txt", "../etc/passwd", "a/../../x", "/abs", "", ".", "a/../b"} {
		fmt.Printf("%-15q IsLocal=%v\n", p, filepath.IsLocal(p))
	}

	ok, err := filepath.Match("*.go", "main.go")
	fmt.Println(ok, err)
	ok, _ = filepath.Match("*.go", "cmd/main.go") // * does not cross separators
	fmt.Println(ok)
	_, err = filepath.Match("[", "x")
	fmt.Println(err)
}
```

Output:

```text
"a/b.txt"       IsLocal=true
"../etc/passwd" IsLocal=false
"a/../../x"     IsLocal=false
"/abs"          IsLocal=false
""              IsLocal=false
"."             IsLocal=true
"a/../b"        IsLocal=true
true <nil>
false
syntax error in pattern
```

`filepath.IsLocal` is a **lexical** check: it cannot see symlinks. For real protection when opening files, use `os.Root` from [section 6.8](#68-osroot-safe-access-inside-one-directory-go-124). `IsLocal` is still useful for validating names before you store them, for example entries in an archive you are extracting.

### 7.3 Package `path`: slash-separated paths

`path` has the same functions (`Join`, `Clean`, `Base`, `Dir`, `Ext`, `Split`, `IsAbs`, `Match`) but always uses `/`. Use it for URLs and for `fs.FS` names.

```go
package main

import (
	"fmt"
	"net/url"
	"path"
)

func main() {
	u, _ := url.Parse("https://example.com/api/v1/")
	u.Path = path.Join(u.Path, "users", "42")
	fmt.Println(u)

	fmt.Println(path.Clean("/a/../../b"), path.Base("img/logo.png"), path.Ext("x.tar.gz"))
}
```

Output:

```text
https://example.com/api/v1/users/42
/b logo.png .gz
```

### 7.4 Walking a directory tree

`filepath.WalkDir(root, fn)` calls `fn` for every file and directory under `root`, in lexical order. It is faster than the older `filepath.Walk` because it does not `Stat` every entry.

```go
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root, _ := os.MkdirTemp("", "walk")
	defer os.RemoveAll(root)
	for _, p := range []string{"src/main.go", "src/util/str.go", "src/util/str_test.go", "node_modules/x/index.js", "README.md"} {
		full := filepath.Join(root, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte("x"), 0o644)
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // could not read this entry; returning err stops the walk
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() && d.Name() == "node_modules" {
			fmt.Println("skip dir:", rel)
			return filepath.SkipDir // do not descend into it
		}
		if !d.IsDir() && strings.HasSuffix(path, ".go") {
			fmt.Println("go file:", filepath.ToSlash(rel))
		}
		return nil
	})
	fmt.Println("err:", err)
}
```

Output:

```text
skip dir: node_modules
go file: src/main.go
go file: src/util/str.go
go file: src/util/str_test.go
err: <nil>
```

The callback's return value controls the walk:

| Return | Effect |
| --- | --- |
| `nil` | continue |
| `filepath.SkipDir` (= `fs.SkipDir`) | on a directory: skip its contents. On a file: skip the remaining files in its directory. |
| `filepath.SkipAll` (= `fs.SkipAll`, Go 1.20+) | stop the whole walk, and `WalkDir` returns `nil` |
| any other error | stop, and `WalkDir` returns that error |

Edge cases:

- If `err != nil` is passed to your function, `d` may be `nil` when the root itself failed. Check `err` first.
- `WalkDir` does **not** follow symbolic links to directories (to avoid loops).
- The walk reads each directory fully before descending, so huge directories use memory proportional to their entry count.

### 7.5 The `io/fs` abstraction

`fs.FS` is a read-only file system interface with a single method:

```go
type FS interface {
	Open(name string) (fs.File, error)
}
```

Optional interfaces add faster paths: `fs.ReadFileFS`, `fs.ReadDirFS`, `fs.StatFS`, `fs.GlobFS`, `fs.SubFS`, and `fs.ReadLinkFS` (Go 1.25+). The helper functions `fs.ReadFile`, `fs.ReadDir`, `fs.Stat`, `fs.Glob`, `fs.Sub`, `fs.WalkDir` work with **any** `fs.FS` and use the optional interfaces when present.

Where `fs.FS` values come from:

| Source | Gives you |
| --- | --- |
| `os.DirFS("dir")` | a directory on disk |
| `root.FS()` | a directory on disk, traversal-safe (`os.Root`) |
| `embed.FS` | files compiled into the binary (`//go:embed`) |
| `zip.Reader` / `zip.OpenReader` | a zip archive |
| `fstest.MapFS` | an in-memory file system for tests |
| `fs.Sub(fsys, "dir")` | a subtree of another `fs.FS` |

**Path rules in an `fs.FS`:** names are always slash-separated, unrooted, and clean: `"a/b.txt"`. No leading `/`, no `..`, no `./`, no trailing slash. The root is `"."`. `fs.ValidPath(name)` checks these rules.

```go
package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"
)

func main() {
	fsys := fstest.MapFS{
		"config/app.yaml":   {Data: []byte("port: 8080\n")},
		"config/db.yaml":    {Data: []byte("host: db\n")},
		"templates/a.html":  {Data: []byte("<h1>A</h1>")},
		"templates/b.html":  {Data: []byte("<h1>B</h1>")},
		"templates/x/c.txt": {Data: []byte("c")},
	}

	data, err := fs.ReadFile(fsys, "config/app.yaml")
	fmt.Printf("%q %v\n", data, err)

	matches, _ := fs.Glob(fsys, "templates/*.html")
	fmt.Println(matches)

	entries, _ := fs.ReadDir(fsys, "templates")
	for _, e := range entries {
		fmt.Println(" ", e.Name(), e.IsDir())
	}

	sub, _ := fs.Sub(fsys, "config") // a view rooted at config/
	data, _ = fs.ReadFile(sub, "db.yaml")
	fmt.Printf("%q\n", data)

	fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if !d.IsDir() {
			fmt.Print(p, " ")
		}
		return nil
	})
	fmt.Println()

	for _, name := range []string{"a/b.txt", "/a", "a/../b", "./a", "a/", "."} {
		fmt.Printf("%q:%v ", name, fs.ValidPath(name))
	}
	fmt.Println()
	_, err = fsys.Open("/config/app.yaml")
	fmt.Println(err)
}
```

Output:

```text
"port: 8080\n" <nil>
[templates/a.html templates/b.html]
  a.html false
  b.html false
  x true
"host: db\n"
config/app.yaml config/db.yaml templates/a.html templates/b.html templates/x/c.txt 
"a/b.txt":true "/a":false "a/../b":false "./a":false "a/":false ".":true 
open /config/app.yaml: file does not exist
```

### 7.6 Why `fs.FS` matters: write once, run on disk, embed or tests

Write your function against `fs.FS` instead of the real disk, and the **same code** works with a directory, embedded files and an in-memory test fake.

```go
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"
)

// countLines counts the lines of every *.txt file in fsys.
func countLines(fsys fs.FS) (map[string]int, error) {
	result := map[string]int{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".txt") {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		result[p] = strings.Count(string(b), "\n")
		return nil
	})
	return result, err
}

func main() {
	// 1. in-memory, perfect for tests
	fmt.Println(countLines(fstest.MapFS{
		"a.txt":     {Data: []byte("1\n2\n")},
		"dir/b.txt": {Data: []byte("1\n")},
		"c.md":      {Data: []byte("ignored\n")},
	}))

	// 2. a real directory
	dir, _ := os.MkdirTemp("", "fs")
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "x.txt"), []byte("a\nb\nc\n"), 0o644)
	fmt.Println(countLines(os.DirFS(dir)))

	// 3. embedded files: var content embed.FS with //go:embed *.txt
	//    countLines(content) works the same way.
}
```

Output:

```text
map[a.txt:2 dir/b.txt:1] <nil>
map[x.txt:3] <nil>
```

`fstest.TestFS(fsys, "expected/file")` checks that an `fs.FS` implementation follows all the rules. Run it in your tests when you write your own file system.

**Note on `os.DirFS`:** it does not protect against symlinks that point outside the directory. Since Go 1.24, prefer `root.FS()` from an `os.Root` when the files can be changed by others.

### 7.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| `path.Join` for disk paths | `filepath.Join` |
| `filepath.Join` for URLs or `fs.FS` names | `path.Join` |
| Leading `/` in an `fs.FS` name | `fs.FS` names are unrooted: `"static/app.js"` |
| `strings.Split(p, "/")` to get the file name | `filepath.Base` |
| Assuming `filepath.Clean` makes user input safe | `os.Root` for opening, `filepath.IsLocal` for validation |
| Using `**` in `Glob` | Not supported; use `WalkDir` with `Match` |
| Using `filepath.Walk` in new code | `filepath.WalkDir` (faster) |
| Writing functions that take a directory string | Take an `fs.FS`; it is testable with `fstest.MapFS` |

### 7.8 Practice

1. Write `findLargest(fsys fs.FS, n int)` that returns the `n` largest files and their sizes.
2. Implement `du`: total size per top-level directory, using `filepath.WalkDir` and `d.Info()`.
3. Write `safeJoin(base, name string) (string, error)` with `filepath.IsLocal` and `filepath.Localize`, and list the inputs it rejects.
4. Test a function that reads `templates/*.tmpl` using `fstest.MapFS`, then run it against `os.DirFS("templates")`.
5. Write a `WalkDir` callback that stops the whole walk as soon as it finds a file named `STOP`.

---

## 8. Time

Package `time` handles instants (`time.Time`), lengths of time (`time.Duration`), time zones (`*time.Location`), formatting and parsing, and timers. Time is full of edge cases (time zones, daylight saving time, month lengths, leap years, clock jumps), and this section walks through all of them.

### 8.1 `time.Time` and `time.Duration`

- A **`time.Time`** is an instant with nanosecond precision, plus a location used for display. Pass and store it **by value**, not as a pointer.
- A **`time.Duration`** is an `int64` count of **nanoseconds**. It can represent about ±292 years.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, time.March, 14, 15, 9, 26, 535_000_000, time.UTC)
	fmt.Println(t)
	fmt.Println(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond())
	fmt.Println(t.Weekday(), t.YearDay())
	year, week := t.ISOWeek()
	fmt.Println(year, week)

	d := 90*time.Minute + 30*time.Second
	fmt.Println(d, d.Hours(), d.Minutes(), int64(d))
	fmt.Println(time.Duration(1500)*time.Microsecond, 2*time.Second/3)

	fmt.Println(d.Truncate(time.Hour), d.Round(time.Hour))
	fmt.Println(time.Duration(0), -5*time.Second, d.Abs())
}
```

Output:

```text
2026-03-14 15:09:26.535 +0000 UTC
2026 March 14 15 9 26 535000000
Saturday 73
2026 11
1h30m30s 1.5083333333333333 90.5 5430000000000
1.5ms 666.666666ms
1h0m0s 2h0m0s
0s -5s 1h30m30s
```

Duration constants: `time.Nanosecond`, `Microsecond`, `Millisecond`, `Second`, `Minute`, `Hour`. There is **no** `Day` constant, on purpose: a day is not always 24 hours (see 8.6).

**The multiplication trap:** you can multiply a constant by a `Duration`, but not an `int` variable.

```go
n := 5
time.Sleep(n * time.Second)                // compile error: int * Duration
time.Sleep(time.Duration(n) * time.Second) // correct
time.Sleep(5 * time.Second)                // fine: 5 is an untyped constant
```

### 8.2 Arithmetic and comparison

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(36 * time.Hour)

	fmt.Println(end)
	fmt.Println(end.Sub(start), start.Sub(end))
	fmt.Println(end.After(start), end.Before(start), end.Compare(start))

	// AddDate works with calendar units and normalizes overflow
	fmt.Println(start.AddDate(0, 1, 0).Format(time.DateOnly))
	jan31 := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(jan31.AddDate(0, 1, 0).Format(time.DateOnly)) // Feb 31 -> Mar 3!

	// time.Date normalizes out-of-range values the same way
	fmt.Println(time.Date(2026, 2, 30, 0, 0, 0, 0, time.UTC).Format(time.DateOnly))
	fmt.Println(time.Date(2026, 13, 1, 25, 0, 0, 0, time.UTC))

	// last day of a month: day 0 of the next month
	lastFeb := time.Date(2028, 3, 0, 0, 0, 0, 0, time.UTC)
	fmt.Println(lastFeb.Format(time.DateOnly))

	// start of day / hour
	t := time.Date(2026, 5, 17, 13, 47, 12, 0, time.UTC)
	fmt.Println(t.Truncate(time.Hour), t.Round(time.Hour))
	y, m, d := t.Date()
	fmt.Println(time.Date(y, m, d, 0, 0, 0, 0, t.Location()))
}
```

Output:

```text
2026-01-02 21:00:00 +0000 UTC
36h0m0s -36h0m0s
true false 1
2026-02-01
2026-03-03
2026-03-02
2027-01-02 01:00:00 +0000 UTC
2028-02-29
2026-05-17 13:00:00 +0000 UTC 2026-05-17 14:00:00 +0000 UTC
2026-05-17 00:00:00 +0000 UTC
```

**`AddDate` normalizes, it does not clamp.** Adding one month to January 31 gives March 3 (or March 2 in a leap year), not February 28. If you need "same day next month, or the last day if it does not exist", compute it yourself:

```go
func addMonthsClamped(t time.Time, months int) time.Time {
	y, m, d := t.Date()
	first := time.Date(y, m+time.Month(months), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}
```

**Compare times with `Equal`, not `==`.** `==` compares the internal fields, including the location and the monotonic reading, so the same instant can be "unequal":

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	utc := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	tokyo := utc.In(time.FixedZone("JST", 9*60*60))
	fmt.Println(utc, "|", tokyo)
	fmt.Println(utc == tokyo, utc.Equal(tokyo))

	// as map keys, normalize first
	m := map[time.Time]string{utc: "launch"}
	fmt.Println(m[tokyo] == "", m[tokyo.UTC()])
}
```

Output:

```text
2026-06-01 12:00:00 +0000 UTC | 2026-06-01 21:00:00 +0900 JST
false true
true launch
```

### 8.3 The zero time

The zero `time.Time` is January 1, year 1, 00:00:00 UTC. Check for it with `IsZero()`.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	var t time.Time
	fmt.Println(t, t.IsZero())
	fmt.Println(t.Unix()) // a huge negative number, not 0!
	fmt.Println(time.Unix(0, 0).UTC(), time.Unix(0, 0).IsZero())
}
```

Output:

```text
0001-01-01 00:00:00 +0000 UTC true
-62135596800
1970-01-01 00:00:00 +0000 UTC false
```

The Unix epoch (1970) is **not** the zero time. When a database column or JSON field may be missing, use `*time.Time` or check `IsZero()`, and use the `omitzero` JSON tag (Go 1.24+, see [section 11](#11-encodingjson)) to omit zero times.

### 8.4 Formatting and parsing with the reference time

Go does not use `%Y-%m-%d` codes. Instead you write the **reference time** in the layout you want:

```text
Mon Jan 2 15:04:05 MST 2006
  1   2  3  4  5       6    (month 1, day 2, hour 3 PM, minute 4, second 5, year 6, zone -7)
```

| Element | Layout tokens |
| --- | --- |
| Year | `2006`, `06` |
| Month | `01`, `1`, `Jan`, `January` |
| Day | `02`, `2`, `_2` (space padded), `002` (day of year, Go 1.20+) |
| Weekday | `Mon`, `Monday` |
| Hour | `15` (24h), `03`, `3` (12h) |
| Minute, second | `04`, `4`, `05`, `5` |
| Fraction | `.000` (fixed digits), `.999` (trailing zeros dropped), `,000` also allowed |
| AM/PM | `PM`, `pm` |
| Zone | `MST` (abbreviation), `-0700`, `-07:00`, `-07`, `Z0700`, `Z07:00` (`Z` for UTC) |

Predefined layouts:

| Constant | Layout |
| --- | --- |
| `time.RFC3339` | `2006-01-02T15:04:05Z07:00` (use this for APIs) |
| `time.RFC3339Nano` | `2006-01-02T15:04:05.999999999Z07:00` |
| `time.DateTime` (Go 1.20+) | `2006-01-02 15:04:05` |
| `time.DateOnly` (Go 1.20+) | `2006-01-02` |
| `time.TimeOnly` (Go 1.20+) | `15:04:05` |
| `time.Kitchen` | `3:04PM` |
| `time.RFC1123` | `Mon, 02 Jan 2006 15:04:05 MST` (HTTP dates use `http.TimeFormat`) |

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, 7, 4, 9, 5, 3, 120_000_000, time.FixedZone("EDT", -4*60*60))

	fmt.Println(t.Format(time.RFC3339))
	fmt.Println(t.Format(time.RFC3339Nano))
	fmt.Println(t.Format(time.DateTime), "|", t.Format(time.DateOnly), "|", t.Format(time.Kitchen))
	fmt.Println(t.Format("02/01/2006 15:04"))
	fmt.Println(t.Format("Monday, January 2, 2006 at 3:04pm (MST)"))
	fmt.Println(t.Format("2006-01-02T15:04:05.000Z07:00"), t.UTC().Format("2006-01-02T15:04:05Z07:00"))
	fmt.Println(t.Format("Jan _2 | day 002 of 2006"))

	// classic mistake: wrong reference numbers are copied literally
	fmt.Println(t.Format("YYYY-MM-DD"), "|", t.Format("2006-02-01"))
}
```

Output:

```text
2026-07-04T09:05:03-04:00
2026-07-04T09:05:03.12-04:00
2026-07-04 09:05:03 | 2026-07-04 | 9:05AM
04/07/2026 09:05
Saturday, July 4, 2026 at 9:05am (EDT)
2026-07-04T09:05:03.120-04:00 2026-07-04T13:05:03Z
Jul  4 | day 185 of 2026
YYYY-MM-DD | 2026-04-07
```

The last line shows the two classic bugs: `YYYY-MM-DD` is not a layout (it is printed literally), and `2006-02-01` swaps day and month because `02` means **day** and `01` means **month**.

#### Parsing

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t, err := time.Parse(time.RFC3339, "2026-07-04T09:05:03-04:00")
	fmt.Println(t, err)

	// a layout without a zone parses as UTC
	t, _ = time.Parse(time.DateTime, "2026-07-04 09:05:03")
	fmt.Println(t, t.Location())

	// ParseInLocation: interpret a zone-less string in a given location
	ny := time.FixedZone("EST", -5*60*60)
	t, _ = time.ParseInLocation(time.DateTime, "2026-01-15 08:00:00", ny)
	fmt.Println(t, "=", t.UTC())

	// errors are descriptive
	_, err = time.Parse(time.DateOnly, "2026-02-30")
	fmt.Println(err)
	_, err = time.Parse(time.DateOnly, "26-1-5")
	fmt.Println(err)

	// fractional seconds are accepted after seconds even if the layout has none
	t, _ = time.Parse(time.TimeOnly, "10:11:12.345")
	fmt.Println(t.Nanosecond())

	d, err := time.ParseDuration("1h15m30.5s")
	fmt.Println(d, err)
	d, _ = time.ParseDuration("-1.5h")
	fmt.Println(d, d.Minutes())
	_, err = time.ParseDuration("1d")
	fmt.Println(err)
}
```

Output:

```text
2026-07-04 09:05:03 -0400 -0400 <nil>
2026-07-04 09:05:03 +0000 UTC UTC
2026-01-15 08:00:00 -0500 EST = 2026-01-15 13:00:00 +0000 UTC
parsing time "2026-02-30": day out of range
parsing time "26-1-5" as "2006-01-02": cannot parse "26-1-5" as "2006"
345000000
1h15m30.5s <nil>
-1h30m0s -90
time: unknown unit "d" in duration "1d"
```

- `time.Parse` **validates** ranges: February 30 is rejected (unlike `time.Date`, which normalizes).
- When the string has a zone **abbreviation** like `EST` that does not match the local zone, Go cannot know its offset and records a fabricated location with offset 0. Prefer numeric offsets (`-05:00`) or RFC 3339 in data formats.
- `ParseDuration` accepts `ns`, `us` (or `µs`), `ms`, `s`, `m`, `h`. There is no `d` for days.

### 8.5 Time zones and locations

```go
package main

import (
	"fmt"
	"time"
	_ "time/tzdata" // embed the zone database (about 450 KB) so LoadLocation works everywhere
)

func main() {
	instant := time.Date(2026, 12, 14, 16, 0, 0, 0, time.UTC)

	for _, name := range []string{"America/New_York", "Europe/Berlin", "Asia/Kolkata", "Australia/Sydney"} {
		loc, err := time.LoadLocation(name)
		if err != nil {
			fmt.Println(err)
			continue
		}
		local := instant.In(loc) // same instant, different wall clock
		name, offset := local.Zone()
		fmt.Printf("%-17s %s  %-4s %+gh\n", loc, local.Format("2006-01-02 15:04"), name, float64(offset)/3600)
	}

	_, err := time.LoadLocation("Mars/Olympus")
	fmt.Println(err)

	fmt.Println(time.UTC, time.FixedZone("UTC+5:30", 5*3600+1800))
}
```

Output:

```text
America/New_York  2026-12-14 11:00  EST  -5h
Europe/Berlin     2026-12-14 17:00  CET  +1h
Asia/Kolkata      2026-12-14 21:30  IST  +5.5h
Australia/Sydney  2026-12-15 03:00  AEDT +11h
unknown time zone Mars/Olympus
UTC UTC+5:30
```

- **`t.In(loc)` never changes the instant**, only how it is displayed. `t.UTC()` and `t.Local()` are shortcuts.
- `time.LoadLocation` reads the IANA time zone database from the OS. Minimal Docker images (`scratch`, some `distroless`) do not have it. Import `time/tzdata` or build with `-tags timetzdata` to embed it.
- `time.Local` is the machine's zone (from the `TZ` environment variable or the system). Servers should usually store and compute in **UTC** and convert to a user's zone only for display.
- `time.FixedZone` creates a zone with a constant offset and no daylight saving rules.

### 8.6 Daylight saving time: when a day is not 24 hours

```go
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"
)

func main() {
	ny, _ := time.LoadLocation("America/New_York")

	// 2026-03-08: clocks jump from 02:00 to 03:00 in New York
	before := time.Date(2026, 3, 7, 12, 0, 0, 0, ny)
	plus24h := before.Add(24 * time.Hour)
	plus1day := before.AddDate(0, 0, 1)
	fmt.Println(plus24h.Format("Jan 2 15:04 MST"))  // 24 elapsed hours
	fmt.Println(plus1day.Format("Jan 2 15:04 MST")) // same wall-clock time next day
	fmt.Println(plus1day.Sub(before))               // only 23 hours passed

	// 02:30 does not exist on that day; Go picks an offset for you
	missing := time.Date(2026, 3, 8, 2, 30, 0, 0, ny)
	fmt.Println(missing.Format("15:04 MST"))

	// 2026-11-01: 01:30 happens twice; time.Date picks the first (EDT)
	twice := time.Date(2026, 11, 1, 1, 30, 0, 0, ny)
	fmt.Println(twice.Format("15:04 MST"), twice.Add(time.Hour).Format("15:04 MST"))
}
```

Output:

```text
Mar 8 13:00 EDT
Mar 8 12:00 EDT
23h0m0s
01:30 EST
01:30 EDT 01:30 EST
```

Rules:

- `Add(24 * time.Hour)` means "24 hours of real time later". `AddDate(0, 0, 1)` means "the same clock time tomorrow". Choose deliberately; for "remind me tomorrow at 9" use `AddDate`.
- A wall-clock time that **does not exist** (inside the spring-forward gap) or **exists twice** (in the fall-back hour) is ambiguous. The `time.Date` docs say the result is correct in one of the two zones but which one is not guaranteed. Above, the non-existent 02:30 came out as 01:30 EST. If this matters (scheduling, billing), detect it by checking that `t.Hour()` and `t.Minute()` are what you asked for.
- For durations in **days** between two dates, convert both to UTC midnight first, or count with `AddDate` in a loop.

### 8.7 Unix timestamps

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, 1, 2, 3, 4, 5, 600_700_800, time.UTC)
	fmt.Println(t.Unix(), t.UnixMilli(), t.UnixMicro(), t.UnixNano())

	fmt.Println(time.Unix(1767323045, 0).UTC())
	fmt.Println(time.UnixMilli(1767323045600).UTC())
	fmt.Println(time.UnixMicro(1767323045600700).UTC())
	fmt.Println(time.Unix(0, 1767323045600700800).UTC())
}
```

Output:

```text
1767323045 1767323045600 1767323045600700 1767323045600700800
2026-01-02 03:04:05 +0000 UTC
2026-01-02 03:04:05.6 +0000 UTC
2026-01-02 03:04:05.6007 +0000 UTC
2026-01-02 03:04:05.6007008 +0000 UTC
```

`time.Unix` returns a time in the **local** zone; call `.UTC()` for stable output. `UnixNano` overflows for dates before 1678 or after 2262.

### 8.8 The monotonic clock: measuring elapsed time correctly

`time.Now()` returns a `Time` with **two** readings: the wall clock (which can jump when NTP corrects it or an admin changes it) and a **monotonic** clock (which only moves forward). `Sub`, `Since`, `Until`, `Before`, `After` and `Equal` use the monotonic reading when **both** times have one, so measured durations are never negative or wrong because of clock changes.

```go
package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	time.Sleep(20 * time.Millisecond)
	elapsed := time.Since(start)
	fmt.Println(elapsed >= 20*time.Millisecond)

	fmt.Println(strings.Contains(start.String(), "m=+"))          // monotonic reading is shown in String()
	fmt.Println(strings.Contains(start.Round(0).String(), "m=+")) // Round(0) strips it
}
```

Output:

```text
true
true
false
```

- The monotonic reading is stripped by `t.Round(0)`, `t.UTC()`, `t.In(...)`, `t.Truncate(...)`, `t.AddDate(...)`, and by serialization (JSON, database). This is why a `Time` read back from a database is not `==` to the one you stored. Use `Equal`.
- Always measure elapsed time with `time.Since(start)` where `start` came from `time.Now()`.

### 8.9 Timers, tickers and `time.After`

| API | Fires | Typical use |
| --- | --- | --- |
| `time.Sleep(d)` | blocks the goroutine | simple pauses |
| `time.After(d)` | once, on a channel | timeouts in `select` |
| `time.NewTimer(d)` | once, on `t.C`; can `Stop` and `Reset` | cancellable timeouts |
| `time.AfterFunc(d, f)` | once, runs `f` in its own goroutine | deferred callbacks |
| `time.NewTicker(d)` | repeatedly on `t.C`; `Stop` and `Reset` | periodic work |
| `time.Tick(d)` | repeatedly; no way to stop | short programs only |

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	// timeout with select
	result := make(chan string)
	go func() {
		time.Sleep(50 * time.Millisecond)
		result <- "slow result"
	}()
	select {
	case r := <-result:
		fmt.Println(r)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("timed out")
	}

	// periodic work
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for i := 1; i <= 3; i++ {
		<-ticker.C
		fmt.Println("tick", i)
	}

	// a cancellable timer
	t := time.NewTimer(time.Hour)
	fmt.Println("stopped before firing:", t.Stop())

	// AfterFunc
	done := make(chan struct{})
	time.AfterFunc(5*time.Millisecond, func() {
		fmt.Println("callback ran")
		close(done)
	})
	<-done
}
```

Output:

```text
timed out
tick 1
tick 2
tick 3
stopped before firing: true
callback ran
```

**Timer changes in Go 1.23 (and final in Go 1.27):** for modules that declare `go 1.23` or later,

1. Timers and tickers that are no longer referenced are garbage collected even if you did not call `Stop`. Calling `Stop` is still good practice but no longer required to avoid leaks, and `time.After` in a loop no longer leaks memory.
2. Timer channels are **unbuffered** (synchronous). After `Stop` or `Reset` returns, no stale value can be received from `t.C`. The old "drain the channel after `Stop`" dance (`if !t.Stop() { <-t.C }`) is no longer needed, and in new code can even block forever.

Go 1.27 removed the `asynctimerchan` GODEBUG setting, so the new behaviour now applies to every program built with Go 1.27, whatever its `go.mod` says.

In real services, prefer `context.WithTimeout` (see [05.concurrency](../05.concurrency/README.md)) to bare timers: it also cancels the work, not just your waiting.

### 8.10 Time and JSON, databases and tests

- `time.Time` marshals to JSON as an RFC 3339 string with nanoseconds: `"2026-01-02T03:04:05.6007008Z"`. Unmarshalling accepts RFC 3339.
- `time.Duration` marshals as an **integer of nanoseconds** in `encoding/json` v1, which surprises people. Store `d.String()` or seconds explicitly. `encoding/json/v2` refuses to encode a `time.Duration` at all unless you choose a format, which forces you to decide; see [section 12](#12-encodingjsonv2).
- Code that calls `time.Now()` directly is hard to test. Pass a `now func() time.Time` (or a clock interface) into your type, or test with `testing/synctest` (Go 1.25+, see [07.advanced-testing](../07.advanced-testing/README.md)), which gives each test a fake clock.

### 8.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| `t1 == t2` | `t1.Equal(t2)` |
| `YYYY-MM-DD` as a layout | `2006-01-02` (or `time.DateOnly`) |
| Swapping `01` (month) and `02` (day) | Remember "1 2 3 4 5 6 7": month, day, hour, min, sec, year, zone |
| `n * time.Second` with an `int` variable | `time.Duration(n) * time.Second` |
| `AddDate(0, 1, 0)` expecting a clamped month end | Clamp yourself (8.2) |
| `Add(24*time.Hour)` for "tomorrow" across DST | `AddDate(0, 0, 1)` |
| `LoadLocation` fails in a container | `import _ "time/tzdata"` |
| Storing local times | Store UTC; convert for display |
| `time.Tick` in a long-running function | `time.NewTicker` + `defer t.Stop()` |
| Checking `t.Unix() == 0` for "not set" | `t.IsZero()` |
| Draining a timer channel after `Stop` in new code | Not needed since Go 1.23 semantics |

### 8.12 Practice

1. Write `age(birth, now time.Time) int` that is correct on birthdays and for people born on February 29.
2. Write `businessDaysBetween(a, b time.Time) int` that skips Saturdays and Sundays.
3. Print the current time in five time zones as a table, using `time/tzdata`.
4. Parse log timestamps like `14/Dec/2026:16:20:56 +0000` (the Apache format). What is the layout?
5. Implement a retry loop with exponential backoff (100ms, 200ms, 400ms, ... max 5s) using `time.NewTimer` and a `select` on a `done` channel.

---

## 9. math, math/big and math/rand/v2

Three packages for numbers: `math` for floating-point functions and limits, `math/big` for numbers of any size and exact fractions, and `math/rand/v2` for (non-cryptographic) random numbers. For cryptographic randomness, see [section 19](#19-crypto-essentials).

### 9.1 Package `math`: constants and limits

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Pi, math.E, math.Sqrt2)
	fmt.Println(math.MaxInt64, math.MinInt64, math.MaxUint32)
	fmt.Println(math.MaxInt, math.MaxInt8, math.MaxUint16) // MaxInt matches the size of int
	fmt.Println(math.MaxFloat64, math.SmallestNonzeroFloat64)
	fmt.Println(math.MaxFloat32)

	var u uint64 = math.MaxUint64 // too big for an untyped int in Println: give it a type
	fmt.Println(u)
}
```

Output:

```text
3.141592653589793 2.718281828459045 1.4142135623730951
9223372036854775807 -9223372036854775808 4294967295
9223372036854775807 127 65535
1.7976931348623157e+308 5e-324
3.4028234663852886e+38
18446744073709551615
```

The integer limits are **untyped constants**. `fmt.Println(math.MaxUint64)` does not compile ("constant overflows int") because an untyped constant passed to `any` becomes an `int`. Give it a type first.

### 9.2 Everyday functions

| Function | Notes |
| --- | --- |
| `math.Abs`, `math.Sqrt`, `math.Cbrt`, `math.Pow(x, y)`, `math.Exp`, `math.Log`, `math.Log2`, `math.Log10` | `float64` in, `float64` out |
| `math.Floor`, `math.Ceil`, `math.Trunc` | toward -∞, +∞, 0 |
| `math.Round` | half away from zero: `2.5 → 3`, `-2.5 → -3` |
| `math.RoundToEven` | banker's rounding: `2.5 → 2`, `3.5 → 4` |
| `math.Mod(x, y)` | remainder with the sign of `x` (like `%`) |
| `math.Remainder(x, y)` | IEEE remainder: `x - y*round(x/y)` |
| `math.Hypot(x, y)` | `sqrt(x²+y²)` without overflow |
| `math.Max`, `math.Min` | handle NaN and ±0 per IEEE; for plain values the built-ins `max`, `min` (Go 1.21+) are simpler |
| `math.Sin`, `Cos`, `Tan`, `Atan2`, ... | radians |
| `math.Float64bits`, `math.Float64frombits` | raw IEEE 754 bits |

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	for _, x := range []float64{2.5, 3.5, -2.5, 2.4999} {
		fmt.Printf("%5v: Floor=%v Ceil=%v Trunc=%v Round=%v RoundToEven=%v\n",
			x, math.Floor(x), math.Ceil(x), math.Trunc(x), math.Round(x), math.RoundToEven(x))
	}
	fmt.Println(math.Mod(7, 3), math.Mod(-7, 3), math.Remainder(7, 3))
	fmt.Println(math.Pow(2, 10), math.Sqrt(2), math.Hypot(3, 4), math.Log2(1024))

	// rounding to N decimal places (for display, prefer fmt's %.2f)
	price := 2.675
	fmt.Println(math.Round(price*100)/100, fmt.Sprintf("%.2f", price))

	// built-in min and max (Go 1.21+) work on any ordered type
	fmt.Println(min(3, 1, 2), max(2.5, 1.0), min("b", "a"))
}
```

Output:

```text
  2.5: Floor=2 Ceil=3 Trunc=2 Round=3 RoundToEven=2
  3.5: Floor=3 Ceil=4 Trunc=3 Round=4 RoundToEven=4
 -2.5: Floor=-3 Ceil=-2 Trunc=-2 Round=-3 RoundToEven=-2
2.4999: Floor=2 Ceil=3 Trunc=2 Round=2 RoundToEven=2
1 -1 1
1024 1.4142135623730951 5 10
2.68 2.67
1 2.5 a
```

`2.675` cannot be stored exactly in binary; it is really `2.67499999999999982236431605997495353221893310546875`. `%.2f` rounds that exact value and gives `2.67`. `math.Round(price*100)` first multiplies, and the multiplication itself rounds to `267.5`, so you get `2.68`. Two "obvious" ways to round disagree, which is why money is never stored in `float64` (see 9.5).

### 9.3 Floating-point edge cases: NaN, infinities and -0

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	a, b := 0.1, 0.2
	fmt.Println(a+b == 0.3, a+b)
	fmt.Println(0.1+0.2 == 0.3) // constants are exact: computed at compile time!

	// comparing floats: use a tolerance
	almostEqual := func(a, b float64) bool { return math.Abs(a-b) <= 1e-9*max(math.Abs(a), math.Abs(b)) }
	fmt.Println(almostEqual(a+b, 0.3))

	zero := 0.0
	fmt.Println(1/zero, -1/zero, zero/zero) // float division by zero does not panic

	nan := math.NaN()
	fmt.Println(nan == nan, math.IsNaN(nan), nan < 1, nan > 1) // NaN is not equal to anything
	fmt.Println(math.IsInf(math.Inf(1), 1), math.Inf(-1) < -math.MaxFloat64)

	negZero := math.Copysign(0, -1)
	fmt.Println(negZero, negZero == 0, math.Signbit(negZero), 1/negZero)

	// NaN as a map key: every NaN is a NEW key
	m := map[float64]int{}
	m[nan] = 1
	m[nan] = 2
	fmt.Println(len(m), m[nan])

	// converting out-of-range floats to int is implementation-defined: avoid it
	fmt.Println(math.Sqrt(-1), math.Log(-1), math.Log(0))
}
```

Output:

```text
false 0.30000000000000004
true
true
+Inf -Inf NaN
false true false false
true true
-0 true true -Inf
2 0
NaN NaN -Inf
```

Remember:

- Constant expressions like `0.1+0.2` are evaluated **exactly** by the compiler, so `0.1+0.2 == 0.3` is true. The rounding error only appears with variables at run time.
- **Integer** division by zero panics at run time (and is a compile error for constants). **Float** division by zero gives `±Inf` or `NaN`.
- `NaN != NaN`. Use `math.IsNaN`. `slices.Sort` places NaNs first; `slices.Contains(s, math.NaN())` is always false.
- Converting `NaN`, `Inf` or out-of-range floats to integers gives an unspecified value. Check ranges first.
- Integers **wrap around** on overflow silently (`int8(127) + 1 == -128`). Use `math/bits` or `math/big` when overflow matters.

### 9.4 `math/bits`: bit tricks and overflow-checked arithmetic

```go
package main

import (
	"fmt"
	"math/bits"
)

func main() {
	var x uint32 = 0b1011_0000
	fmt.Println(bits.OnesCount32(x), bits.LeadingZeros32(x), bits.TrailingZeros32(x), bits.Len32(x))
	fmt.Printf("%08b %032b\n", bits.Reverse8(0b0000_0110), bits.RotateLeft32(1, -1))

	// detect overflow in unsigned addition and multiplication
	sum, carry := bits.Add64(1<<63, 1<<63, 0)
	fmt.Println(sum, carry)
	hi, lo := bits.Mul64(1<<40, 1<<40) // 128-bit result in two halves
	fmt.Println(hi, lo)

	fmt.Println(bits.UintSize) // 32 or 64
}
```

Output:

```text
3 24 4 8
01100000 10000000000000000000000000000000
0 1
65536 0
64
```

### 9.5 `math/big`: arbitrary precision

| Type | Holds | Use for |
| --- | --- | --- |
| `big.Int` | integers of any size | factorials, cryptography, IDs over 64 bits |
| `big.Rat` | exact fractions `a/b` | exact arithmetic with fractions |
| `big.Float` | floats with chosen precision | high-precision calculations |

The API is unusual: methods set the **receiver** to the result and return it, so you can reuse memory and chain calls. `z.Add(x, y)` means `z = x + y`.

```go
package main

import (
	"fmt"
	"math/big"
)

func main() {
	// factorial of 50 does not fit in uint64
	f := big.NewInt(1)
	for i := int64(2); i <= 50; i++ {
		f.Mul(f, big.NewInt(i))
	}
	fmt.Println(f)
	fmt.Println(f.BitLen(), "bits,", len(f.String()), "digits")

	// parse, compute, compare
	a, ok := new(big.Int).SetString("123456789012345678901234567890", 10)
	fmt.Println(ok)
	b, _ := new(big.Int).SetString("ff", 16)
	sum := new(big.Int).Add(a, b)
	fmt.Println(sum, sum.Cmp(a), a.Sign())

	// 2^100 mod 1_000_000_007
	r := new(big.Int).Exp(big.NewInt(2), big.NewInt(100), big.NewInt(1_000_000_007))
	fmt.Println(r)

	fmt.Println(big.NewInt(97).ProbablyPrime(20), big.NewInt(91).ProbablyPrime(20))
	fmt.Println(a.Text(36), f.IsInt64(), big.NewInt(42).Int64())
}
```

Output:

```text
30414093201713378043612608166064768844377641568960512000000000000
215 bits, 65 digits
true
123456789012345678901234568145 1 1
976371285
true false
byw97um9s91dlz68tsi false 42
```

#### Division modes, and `Int.Divide` (Go 1.27+)

Integer division with negative numbers can round in different ways. Go's `/` and `%` (and `big.Int.Quo`/`Rem`) **truncate** toward zero; `big.Int.Div`/`Mod` use **Euclidean** division (remainder never negative). Go 1.27 added `Int.Divide(x, y, r, mode)`, which returns quotient and remainder with the rounding you choose: `big.Trunc`, `big.Floor`, `big.Round` or `big.Ceil`.

```go
package main

import (
	"fmt"
	"math/big"
)

func main() {
	x, y := big.NewInt(-7), big.NewInt(2)

	fmt.Println("Go operators:", -7/2, -7%2)
	q, r := new(big.Int).QuoRem(x, y, new(big.Int))
	fmt.Println("QuoRem (truncated):", q, r)
	q, m := new(big.Int).DivMod(x, y, new(big.Int))
	fmt.Println("DivMod (Euclidean):", q, m)

	for _, mode := range []big.RoundingMode{big.Trunc, big.Floor, big.Round, big.Ceil} {
		q, r := new(big.Int).Divide(x, y, new(big.Int), mode) // Go 1.27+
		fmt.Printf("Divide %-13v q=%v r=%v\n", mode, q, r)
	}
}
```

Output:

```text
Go operators: -3 -1
QuoRem (truncated): -3 -1
DivMod (Euclidean): -4 1
Divide ToZero        q=-3 r=-1
Divide ToNegativeInf q=-4 r=1
Divide ToNearestEven q=-4 r=1
Divide ToPositiveInf q=-3 r=-1
```

The modes print as `ToZero`, `ToNegativeInf`, ... because `big.Trunc`, `big.Floor`, `big.Round` and `big.Ceil` are aliases of the `big.Float` rounding modes. `big.Round` rounds the quotient to the nearest integer with ties to even, so -3.5 becomes -4.

#### Exact fractions with `big.Rat` and precise floats with `big.Float`

```go
package main

import (
	"fmt"
	"math/big"
)

func main() {
	// 1/10 + 2/10 is EXACTLY 3/10 with Rat
	sum := new(big.Rat).Add(big.NewRat(1, 10), big.NewRat(2, 10))
	fmt.Println(sum, sum.Cmp(big.NewRat(3, 10)) == 0, sum.FloatString(5))

	r, _ := new(big.Rat).SetString("2.675")
	fmt.Println(r, r.FloatString(2)) // rounds half away from zero, exactly

	// big.Float with 200 bits of precision
	two := new(big.Float).SetPrec(200).SetInt64(2)
	sqrt2 := new(big.Float).SetPrec(200).Sqrt(two)
	fmt.Println(sqrt2.Text('f', 50))
}
```

Output:

```text
3/10 true 0.30000
107/40 2.68
1.41421356237309504880168872420969807856967187537695
```

Pitfalls of `math/big`:

- **Never copy a `big.Int` by value** (`a := *b`). The copy shares the internal slice. Use `new(big.Int).Set(b)`.
- The zero value is usable (`var z big.Int` is 0), but most code uses `*big.Int`.
- Operations allocate; in loops reuse result variables (`z.Mul(z, x)`).
- For **money**, store integer cents in an `int64` (or use a decimal library). `big.Rat` is exact but slower and has no notion of decimal places.

### 9.6 `math/rand/v2`: pseudo-random numbers (Go 1.22+)

`math/rand/v2` is the modern random package. Use it instead of `math/rand` in new code.

```go
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// top-level functions: automatically and randomly seeded, safe for concurrent use
	fmt.Println(rand.IntN(6)+1 >= 1) // a dice roll: 1..6
	n := rand.N(100)                 // generic: any integer type
	d := rand.N(5 * 1000)            // works for time.Duration too
	fmt.Println(n < 100, d < 5000)
	fmt.Println(rand.Float64() < 1.0) // [0.0, 1.0)

	words := []string{"a", "b", "c", "d"}
	rand.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })
	fmt.Println(len(words), len(rand.Perm(5)))
}
```

Output:

```text
true
true true
true
4 5
```

The output is the same on every run here because only the **properties** of the random values are printed. The values themselves change every run.

#### Reproducible randomness with a seeded source

For simulations, tests and games where you need the **same** sequence every time, create your own generator from a seeded source:

```go
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	r1 := rand.New(rand.NewPCG(42, 1024)) // PCG: fast, small state
	r2 := rand.New(rand.NewPCG(42, 1024)) // same seed
	for range 3 {
		fmt.Println(r1.IntN(1000), r2.IntN(1000)) // identical pairs
	}

	c := rand.New(rand.NewChaCha8([32]byte{1, 2, 3})) // ChaCha8: stronger, still seedable
	fmt.Println(c.IntN(1000) >= 0)

	fmt.Println(r1.N(10)) // the generic N method on *Rand (Go 1.27+)
}
```

Output:

```text
941 941
496 496
902 902
true
5
```

What changed from `math/rand` (v1):

| v1 (`math/rand`) | v2 (`math/rand/v2`) |
| --- | --- |
| `rand.Intn(n)` | `rand.IntN(n)` (capital N), or generic `rand.N(n)` |
| `rand.Seed(x)` | removed. Since Go 1.24 v1's `Seed` does nothing (`GODEBUG=randseednop=0` restores it). Use `rand.New(rand.NewPCG(...))` |
| `rand.Read` | removed. Use `crypto/rand.Read` |
| `rand.NewSource` | `rand.NewPCG`, `rand.NewChaCha8` |
| Global generator seeded with 1 before Go 1.20 | always randomly seeded |

Edge cases: `IntN(0)` and `N(0)` **panic** (`n` must be > 0). The global functions are safe for concurrent use, but a `*rand.Rand` you create is **not**; give each goroutine its own or protect it with a mutex.

> **Never use `math/rand` or `math/rand/v2` for secrets** (passwords, tokens, keys, session IDs). Their output can be predicted. Use `crypto/rand` ([section 19](#19-crypto-essentials)), for example `crypto/rand.Text()` for a random token.

### 9.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| `a == b` for floats | Compare with a tolerance |
| `x == math.NaN()` | `math.IsNaN(x)` |
| `float64` for money | integer cents (`int64`) or a decimal type |
| `math.Round(x*100)/100` for display | `fmt.Sprintf("%.2f", x)` |
| Ignoring integer overflow | `math/bits.Add64/Mul64`, or `math/big` |
| `b := *a` for a `big.Int` | `b := new(big.Int).Set(a)` |
| `rand.Seed(time.Now().UnixNano())` | Not needed; seeding is automatic |
| `math/rand` for tokens | `crypto/rand` |
| Sharing one `*rand.Rand` between goroutines | One per goroutine, or the global functions |

### 9.8 Practice

1. Write `fib(n int) *big.Int` and print the 500th Fibonacci number and its digit count.
2. Write `addChecked(a, b int64) (int64, bool)` that reports overflow, without `math/big`.
3. Simulate 1 000 000 dice rolls with a seeded PCG generator and print the frequency of each face; check that the run is reproducible.
4. Use `big.Rat` to sum 1/1 + 1/2 + ... + 1/20 exactly, then print it as a decimal with 10 places.
5. Write `roundHalfEven(x float64, places int) float64` and test it with `0.125`, `0.135`, `2.5`.

---

## 10. Sorting and cmp

Since Go 1.21 the generic `slices` package is the way to sort, and the `cmp` package gives you the comparison helpers. The older `sort` package still works and you will see it in existing code, so this section covers both.

### 10.1 Sorting ordered values: `slices.Sort`

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	nums := []int{5, 2, 8, 1, 9, 3}
	slices.Sort(nums) // in place, ascending
	fmt.Println(nums)

	words := []string{"pear", "Apple", "banana", "apple", "Banana"}
	slices.Sort(words) // byte order: uppercase letters sort before lowercase!
	fmt.Println(words)

	fmt.Println(slices.IsSorted(nums), slices.Min(nums), slices.Max(nums))

	slices.Reverse(nums) // descending: sort, then reverse
	fmt.Println(nums)

	// sorted copy without changing the original
	orig := []int{3, 1, 2}
	sorted := slices.Sorted(slices.Values(orig)) // Go 1.23+
	fmt.Println(orig, sorted)
}
```

Output:

```text
[1 2 3 5 8 9]
[Apple Banana apple banana pear]
true 1 9
[9 8 5 3 2 1]
[3 1 2] [1 2 3]
```

`slices.Sort` works for any **ordered** type (`cmp.Ordered`: integers, floats, strings). It is not stable, which does not matter for plain values. Strings compare **byte by byte**, so `"Z" < "a"` and `"é" > "z"`. For human-friendly ordering of names in a language, use `golang.org/x/text/collate`.

### 10.2 The `cmp` package

| Function | Returns |
| --- | --- |
| `cmp.Compare(a, b)` | `-1` if `a < b`, `0` if equal, `+1` if `a > b` |
| `cmp.Less(a, b)` | `a < b` |
| `cmp.Or(vals...)` (Go 1.22+) | the first argument that is not the zero value |
| `cmp.Ordered` | the constraint for types that support `<` |

Floats: `cmp.Compare` and `cmp.Less` treat **NaN as less than every other value** and equal to itself, so sorting slices with NaN is well-defined (NaNs go first). `-0.0` and `0.0` compare equal.

```go
package main

import (
	"cmp"
	"fmt"
	"math"
)

func main() {
	fmt.Println(cmp.Compare(1, 2), cmp.Compare("b", "a"), cmp.Compare(2.0, 2.0))
	fmt.Println(cmp.Less(math.NaN(), -math.MaxFloat64), cmp.Compare(math.NaN(), math.NaN()))

	// cmp.Or: first non-zero value, perfect for defaults
	port := ""
	fmt.Println(cmp.Or(port, "8080"))
	fmt.Println(cmp.Or(0, 0, 3, 4))
}
```

Output:

```text
-1 1 0
true 0
8080
3
```

### 10.3 Sorting by a key: `slices.SortFunc`

`slices.SortFunc(s, cmpFn)` sorts with a comparison function that returns a negative number, zero or a positive number, exactly like `cmp.Compare`.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Employee struct {
	Name   string
	Dept   string
	Salary int
}

func main() {
	staff := []Employee{
		{"Bob", "eng", 120}, {"alice", "ops", 95}, {"Carol", "eng", 120},
		{"dave", "eng", 100}, {"Eve", "ops", 95},
	}

	// by salary, descending: swap the arguments
	slices.SortFunc(staff, func(a, b Employee) int { return cmp.Compare(b.Salary, a.Salary) })
	fmt.Println(staff)

	// multiple keys: dept ascending, then salary descending, then name
	// cmp.Or returns the first non-zero comparison
	slices.SortFunc(staff, func(a, b Employee) int {
		return cmp.Or(
			cmp.Compare(a.Dept, b.Dept),
			cmp.Compare(b.Salary, a.Salary),
			strings.Compare(a.Name, b.Name),
		)
	})
	for _, e := range staff {
		fmt.Printf("%-4s %3d %s\n", e.Dept, e.Salary, e.Name)
	}

	// case-insensitive by name
	slices.SortFunc(staff, func(a, b Employee) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	for _, e := range staff {
		fmt.Print(e.Name, " ")
	}
	fmt.Println()
}
```

Output:

```text
[{Bob eng 120} {Carol eng 120} {dave eng 100} {alice ops 95} {Eve ops 95}]
eng  120 Bob
eng  120 Carol
eng  100 dave
ops   95 Eve
ops   95 alice
alice Bob Carol dave Eve 
```

The `cmp.Or` pattern is the idiomatic multi-key sort: each `Compare` returns 0 when the keys tie, so `cmp.Or` falls through to the next key.

For the case-insensitive sort, `strings.ToLower` allocates on every comparison. For large slices, compute the keys once (decorate-sort) or compare rune by rune with `unicode.ToLower`.

### 10.4 Stability

A sort is **stable** if equal elements keep their original order. `slices.Sort` and `slices.SortFunc` are **not** stable. Use `slices.SortStableFunc` when the order of ties matters, for example when sorting by a second key after an earlier sort, or to keep "insertion order" among equals.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Order struct {
	ID       int
	Priority int
}

func main() {
	orders := []Order{{1, 2}, {2, 1}, {3, 2}, {4, 1}, {5, 2}, {6, 1}}

	slices.SortStableFunc(orders, func(a, b Order) int { return cmp.Compare(a.Priority, b.Priority) })
	fmt.Println(orders) // within each priority, IDs stay in original order
}
```

Output:

```text
[{2 1} {4 1} {6 1} {1 2} {3 2} {5 2}]
```

### 10.5 The comparison function must be consistent

The sort algorithm assumes your function describes a **strict weak ordering**:

- `cmp(a, a) == 0`
- if `cmp(a, b) < 0` then `cmp(b, a) > 0`
- if `a < b` and `b < c` then `a < c`

A function that breaks these rules (random results, comparing with `<=`, mixing keys inconsistently, comparing floats with NaN using `<`) does not crash: it silently produces a **wrong order**.

```go
// WRONG: returns only -1 or 1, never 0, so equal elements look unequal.
func(a, b int) int { if a <= b { return -1 }; return 1 }

// WRONG: subtraction can overflow for large values.
func(a, b int) int { return a - b }

// RIGHT
func(a, b int) int { return cmp.Compare(a, b) }
```

### 10.6 Searching sorted slices

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type User struct {
	ID   int
	Name string
}

func main() {
	nums := []int{10, 20, 30, 40, 50}

	i, found := slices.BinarySearch(nums, 30)
	fmt.Println(i, found)
	i, found = slices.BinarySearch(nums, 35) // not found: i is the insertion point
	fmt.Println(i, found)

	// insert while keeping the slice sorted
	nums = slices.Insert(nums, i, 35)
	fmt.Println(nums)

	users := []User{{3, "c"}, {7, "g"}, {9, "i"}} // sorted by ID
	i, found = slices.BinarySearchFunc(users, 7, func(u User, id int) int { return cmp.Compare(u.ID, id) })
	fmt.Println(i, found, users[i].Name)

	// sort + Compact = unique values
	tags := []string{"go", "db", "go", "api", "db"}
	slices.Sort(tags)
	tags = slices.Compact(tags)
	fmt.Println(tags, strings.Join(tags, ","))
}
```

Output:

```text
2 true
3 false
[10 20 30 35 40 50]
1 true g
[api db go] api,db,go
```

`BinarySearch` on an **unsorted** slice returns meaningless results; it does not check. For one-off lookups on unsorted data, `slices.Index` / `slices.IndexFunc` / `slices.Contains` (linear scan) are simpler.

### 10.7 Sorting map keys

Maps are unordered, and their iteration order changes on purpose between runs. To print or process a map in a stable order, sort its keys.

```go
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pears": 3, "apples": 7, "kiwis": 7, "figs": 1}

	for _, k := range slices.Sorted(maps.Keys(stock)) { // Go 1.23+
		fmt.Printf("%s=%d ", k, stock[k])
	}
	fmt.Println()

	// by value descending, then key
	keys := slices.Collect(maps.Keys(stock))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(cmp.Compare(stock[b], stock[a]), cmp.Compare(a, b))
	})
	fmt.Println(keys)
}
```

Output:

```text
apples=7 figs=1 kiwis=7 pears=3 
[apples kiwis pears figs]
```

### 10.8 The older `sort` package

You will meet these in existing code. Each has a `slices` replacement that is faster and type-safe.

| `sort` package | Modern equivalent |
| --- | --- |
| `sort.Ints(s)`, `sort.Strings(s)`, `sort.Float64s(s)` | `slices.Sort(s)` |
| `sort.Slice(s, func(i, j int) bool {...})` | `slices.SortFunc(s, func(a, b T) int {...})` |
| `sort.SliceStable(...)` | `slices.SortStableFunc(...)` |
| `sort.Sort(data)` with `sort.Interface` (`Len`, `Less`, `Swap`) | `slices.SortFunc` |
| `sort.Sort(sort.Reverse(data))` | swap the arguments in the compare function |
| `sort.SearchInts(s, x)` | `slices.BinarySearch(s, x)` |
| `sort.Search(n, func(i int) bool)` | still useful: binary search over **any** monotonic predicate |

```go
package main

import (
	"fmt"
	"sort"
)

type byLen []string

func (s byLen) Len() int           { return len(s) }
func (s byLen) Less(i, j int) bool { return len(s[i]) < len(s[j]) }
func (s byLen) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func main() {
	people := []string{"Christina", "Al", "Bo", "Dmitri"}
	sort.Slice(people, func(i, j int) bool { return people[i] < people[j] }) // less, not compare
	fmt.Println(people)

	words := byLen{"banana", "kiwi", "apple", "fig"}
	sort.Sort(sort.Reverse(words))
	fmt.Println(words)

	// sort.Search: smallest i in [0, n) where f(i) is true
	// e.g. the first square >= 1000
	i := sort.Search(100, func(i int) bool { return i*i >= 1000 })
	fmt.Println(i, i*i)
}
```

Output:

```text
[Al Bo Christina Dmitri]
[banana apple kiwi fig]
32 1024
```

Note the different conventions: `sort.Slice` takes a **less** function on **indexes** returning `bool`; `slices.SortFunc` takes a **compare** function on **elements** returning `int`.

### 10.9 Performance notes

- `slices.Sort` uses pattern-defeating quicksort (pdqsort): `O(n log n)` worst case, and fast on already-sorted or reversed input.
- `slices.SortFunc` is generic and avoids the interface calls and reflection-based swapping of `sort.Slice`; it is often 2 to 3 times faster.
- Sorting large structs moves a lot of memory. Sort a slice of pointers or indexes instead when elements are big.
- If you only need the top `k` elements of a huge slice, a heap ([section 21](#21-containerheap-list-and-ring)) is `O(n log k)` instead of `O(n log n)`.

### 10.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `return a - b` as a compare function | `cmp.Compare(a, b)` (no overflow) |
| Returning only -1/1 from a compare function | Return 0 for equal elements |
| Expecting `slices.SortFunc` to keep tie order | `slices.SortStableFunc` |
| `BinarySearch` on unsorted data | Sort first, or use `slices.Index` |
| Sorting strings "alphabetically" for humans with `slices.Sort` | `x/text/collate` |
| Calling `strings.ToLower` inside the comparator for millions of items | Precompute keys |
| Relying on map iteration order | Sort the keys |
| Using `sort.Slice` with the wrong slice in the closure | `slices.SortFunc` gets the elements directly |

### 10.11 Practice

1. Sort a slice of `time.Time` from newest to oldest using `Time.Compare`.
2. Sort products by category, then price ascending, then name, using `cmp.Or`.
3. Write `topK(nums []int, k int) []int` with `slices.SortFunc` and compare its speed with a heap-based version for k = 10, n = 1 000 000.
4. Use `sort.Search` to find the integer square root of a number without `math.Sqrt`.
5. Given word frequencies in a map, print the 5 most frequent words, breaking ties alphabetically.

---

## 11. encoding/json

`encoding/json` converts Go values to JSON (**marshal**) and JSON back to Go values (**unmarshal**). It is the package you will use most in web services. This section covers the classic API, which is stable and used everywhere. [Section 12](#12-encodingjsonv2) covers the new `encoding/json/v2`.

> **Go 1.27 note:** `encoding/json` is now implemented on top of the v2 engine. Behaviour is preserved, but **error message text** may differ from older Go versions, so never compare error strings in tests. Building with `GOEXPERIMENT=nojsonv2` restores the old implementation for now.

### 11.1 Marshal and Unmarshal

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	City string `json:"city"`
	Zip  string `json:"zip"`
}

type User struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Email   string   `json:"email"`
	Tags    []string `json:"tags"`
	Address Address  `json:"address"`
	Active  bool     `json:"active"`
	secret  string   // unexported: never encoded or decoded
}

func main() {
	u := User{ID: 1, Name: "Ana", Email: "ana@example.com", Tags: []string{"admin"},
		Address: Address{"Lisbon", "1000"}, Active: true, secret: "x"}

	b, err := json.Marshal(u)
	fmt.Println(string(b), err)

	pretty, _ := json.MarshalIndent(u, "", "  ")
	fmt.Println(string(pretty))

	var back User
	err = json.Unmarshal(b, &back) // must pass a POINTER
	fmt.Printf("%+v %v\n", back, err)
}
```

Output:

```text
{"id":1,"name":"Ana","email":"ana@example.com","tags":["admin"],"address":{"city":"Lisbon","zip":"1000"},"active":true} <nil>
{
  "id": 1,
  "name": "Ana",
  "email": "ana@example.com",
  "tags": [
    "admin"
  ],
  "address": {
    "city": "Lisbon",
    "zip": "1000"
  },
  "active": true
}
{ID:1 Name:Ana Email:ana@example.com Tags:[admin] Address:{City:Lisbon Zip:1000} Active:true secret:} <nil>
```

The Go ↔ JSON type mapping:

| Go | JSON |
| --- | --- |
| `bool` | `true` / `false` |
| integers, floats | number |
| `string` | string (invalid UTF-8 replaced by U+FFFD) |
| struct | object (exported fields only) |
| `map[string]T` (or integer or `TextMarshaler` keys) | object, **keys sorted** |
| slice, array | array (`[]byte` is a **base64 string**) |
| nil slice, nil map, nil pointer, nil interface | `null` |
| pointer | the value it points to |
| `any` (`interface{}`) | whatever it holds |
| `chan`, `func`, `complex` | **error**: unsupported type |

### 11.2 Struct tags

The tag `json:"name,opt1,opt2"` controls each field.

| Tag | Effect |
| --- | --- |
| `json:"user_id"` | use this name in JSON |
| `json:"-"` | always skip the field |
| `json:"-,"` | use the literal name `-` |
| `json:",omitempty"` | skip if `false`, `0`, `""`, nil pointer/interface, or empty slice/map/array |
| `json:",omitzero"` (Go 1.24+) | skip if the zero value, or if `IsZero()` returns true |
| `json:",string"` | encode a number or bool **inside a string**: `"42"` |
| no tag | use the Go field name |

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Item struct {
	ID        int64     `json:"id,string"` // as a string: safe for JavaScript
	Name      string    `json:"name"`
	Note      string    `json:"note,omitempty"`    // "" is omitted
	Count     int       `json:"count,omitempty"`   // 0 is omitted: maybe NOT what you want
	Price     *float64  `json:"price,omitempty"`   // nil omitted, but a pointer to 0 is kept
	Tags      []string  `json:"tags,omitempty"`    // nil AND empty are omitted
	CreatedAt time.Time `json:"created,omitempty"` // omitempty does NOT omit a zero time!
	UpdatedAt time.Time `json:"updated,omitzero"`  // omitzero does (Go 1.24+)
	Internal  string    `json:"-"`
	Untagged  bool
}

func main() {
	zero := 0.0
	b, _ := json.Marshal(Item{ID: 9007199254740993, Name: "pen", Price: &zero, Tags: []string{}, Internal: "x"})
	fmt.Println(string(b))
}
```

Output:

```text
{"id":"9007199254740993","name":"pen","price":0,"created":"0001-01-01T00:00:00Z","Untagged":false}
```

**`omitempty` vs `omitzero`:**

- `omitempty` thinks in JSON terms ("empty" values). It cannot omit a struct (a zero `time.Time` is a struct), and it omits `0` and `false` even when they are meaningful.
- `omitzero` (Go 1.24+) thinks in Go terms: it omits the **zero value** of the type, or calls `IsZero() bool` if the type has one (which is how it handles `time.Time`). An empty but non-nil slice is **not** zero, so it is kept.
- When `0` is a valid value you must send, use neither, or use a pointer (`*int`) to distinguish "not set" (`nil`) from "zero".

**The `string` option and big integers.** JavaScript numbers are 64-bit floats and cannot represent integers above 2^53 exactly. IDs like Twitter/Snowflake IDs are often sent as strings for that reason; `json:",string"` does it for you.

### 11.3 How unmarshalling matches fields

- Field names match **case-insensitively** in v1: `"NAME"`, `"name"` and `"Name"` all fill `Name`. An exact match is preferred. (This is a v1 quirk; v2 is case-sensitive by default.)
- **Unknown fields are ignored** silently.
- **Missing fields keep their current value.** Unmarshal into a struct that already has data and only the fields present in the JSON change.
- `null` sets a pointer, slice, map or interface to `nil`, and leaves other types unchanged.
- A type mismatch (`"age": "ten"` into an `int`) returns `*json.UnmarshalTypeError`, but **Unmarshal keeps going** and fills the other fields.

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Config struct {
	Host    string
	Port    int
	Debug   bool
	Plugins []string
}

func main() {
	c := Config{Host: "localhost", Port: 80, Plugins: []string{"a"}}
	err := json.Unmarshal([]byte(`{"PORT": 8080, "unknown": 1, "plugins": null}`), &c)
	fmt.Printf("%+v %v plugins-nil=%v\n", c, err, c.Plugins == nil)

	var c2 Config
	err = json.Unmarshal([]byte(`{"Host": "x", "Port": "ten", "Debug": true}`), &c2)
	fmt.Printf("%+v\n", c2) // the other fields were still filled
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		fmt.Println("field:", te.Field, "| JSON type:", te.Value, "| Go type:", te.Type)
	}
}
```

Output:

```text
{Host:localhost Port:8080 Debug:false Plugins:[]} <nil> plugins-nil=true
{Host:x Port:0 Debug:true Plugins:[]}
field: Port | JSON type: string | Go type: int
```

### 11.4 Strict decoding with `json.Decoder`

`json.NewDecoder(r)` reads JSON from an `io.Reader` (an HTTP body, a file) and has options that `Unmarshal` lacks.

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Request struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func decodeStrict(r io.Reader, v any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // typos in field names become errors
	if err := dec.Decode(v); err != nil {
		return err
	}
	// Decode reads ONE value. Make sure nothing follows it.
	if dec.More() {
		return fmt.Errorf("unexpected data after JSON value")
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("unexpected data after JSON value")
	}
	return nil
}

func main() {
	var req Request
	fmt.Println(decodeStrict(strings.NewReader(`{"name":"a","count":2}`), &req), req)
	fmt.Println(decodeStrict(strings.NewReader(`{"name":"a","cuont":2}`), &req) != nil)
	fmt.Println(decodeStrict(strings.NewReader(`{"name":"a"} {"name":"b"}`), &req))
	fmt.Println(decodeStrict(strings.NewReader(`{"name":"a"} garbage`), &req) != nil)

	// json.Unmarshal rejects trailing data, but a plain Decoder.Decode does not
	fmt.Println(json.Unmarshal([]byte(`{"name":"a"} x`), &req) != nil)
}
```

Output:

```text
<nil> {a 2}
true
unexpected data after JSON value
true
true
```

In an HTTP handler, always limit the body before decoding: `r.Body = http.MaxBytesReader(w, r.Body, 1<<20)`.

### 11.5 Streams: many JSON values, and JSON Lines

A `Decoder` can read a sequence of values. This is how you process **JSON Lines** (one JSON object per line, common for logs and data exports) without loading everything into memory. `json.Encoder` writes one value per call, each followed by a newline.

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type Event struct {
	Type string `json:"type"`
	N    int    `json:"n"`
}

func main() {
	input := `{"type":"click","n":1}
{"type":"view","n":5}
{"type":"click","n":2}`

	dec := json.NewDecoder(strings.NewReader(input))
	total := map[string]int{}
	for {
		var e Event
		err := dec.Decode(&e)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("bad line:", err)
			return
		}
		total[e.Type] += e.N
	}
	fmt.Println(total)

	enc := json.NewEncoder(os.Stdout)
	enc.Encode(Event{"click", 3})
	enc.SetIndent("", " ")
	enc.Encode(map[string]int{"b": 1, "a": 2})
}
```

Output:

```text
map[click:3 view:5]
{"type":"click","n":3}
{
 "a": 2,
 "b": 1
}
```

To stream a huge JSON **array** element by element, use `dec.Token()` to consume the opening `[`, then `dec.More()` and `dec.Decode(&elem)` in a loop.

### 11.6 Decoding into `any`, `json.Number` and `json.RawMessage`

When you do not know the structure in advance, decode into `any` or `map[string]any`. The JSON types become:

| JSON | Go (in `any`) |
| --- | --- |
| object | `map[string]any` |
| array | `[]any` |
| string | `string` |
| number | **`float64`** |
| `true`/`false` | `bool` |
| `null` | `nil` |

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func main() {
	data := []byte(`{"id": 12345678901234567890, "price": 9.99, "tags": ["a"], "meta": null}`)

	var m map[string]any
	json.Unmarshal(data, &m)
	fmt.Printf("%T %v\n", m["id"], m["id"]) // float64: precision LOST
	fmt.Printf("%T %T %v\n", m["tags"], m["price"], m["meta"])

	// UseNumber keeps numbers as json.Number (a string)
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var m2 map[string]any
	dec.Decode(&m2)
	n := m2["id"].(json.Number)
	fmt.Println(n.String())
	_, err := n.Int64()
	fmt.Println(err != nil) // too big for int64
	f, _ := m2["price"].(json.Number).Float64()
	fmt.Println(f)

	// RawMessage: delay decoding part of the document
	var envelope struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	json.Unmarshal([]byte(`{"type":"user","payload":{"name":"Ana"}}`), &envelope)
	fmt.Println(envelope.Type, string(envelope.Payload))
	if envelope.Type == "user" {
		var u struct{ Name string }
		json.Unmarshal(envelope.Payload, &u)
		fmt.Println(u.Name)
	}
}
```

Output:

```text
float64 1.2345678901234567e+19
[]interface {} float64 <nil>
12345678901234567890
true
9.99
user {"name":"Ana"}
Ana
```

`json.RawMessage` is the standard tool for **polymorphic JSON** (a `type` field that decides the shape of the rest). It also works for marshalling: a `RawMessage` field is copied into the output verbatim.

### 11.7 Maps, slices, byte slices and embedded structs

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Base struct {
	ID      int    `json:"id"`
	Created string `json:"created"`
}

type Post struct {
	Base         // embedded: fields are promoted into the parent object
	Title string `json:"title"`
	ID    string `json:"id"` // the shallower field wins over Base.ID
}

func main() {
	b, _ := json.Marshal(map[int]string{10: "ten", 2: "two"}) // int keys become strings, sorted as strings
	fmt.Println(string(b))

	b, _ = json.Marshal(struct {
		Nil   []int
		Empty []int
		Data  []byte
		M     map[string]int
	}{Empty: []int{}, Data: []byte("hi")})
	fmt.Println(string(b)) // nil slice -> null, []byte -> base64

	b, _ = json.Marshal(Post{Base: Base{1, "today"}, Title: "Hello", ID: "p-1"})
	fmt.Println(string(b))

	b, _ = json.Marshal("<a href='x'>&</a>") // HTML characters are escaped by default
	fmt.Println(string(b))

	_, err := json.Marshal(map[string]any{"f": func() {}})
	fmt.Println(err)
}
```

Output:

```text
{"10":"ten","2":"two"}
{"Nil":null,"Empty":[],"Data":"aGk=","M":null}
{"created":"today","title":"Hello","id":"p-1"}
"\u003ca href='x'\u003e\u0026\u003c/a\u003e"
json: unsupported type: func()
```

- A **nil slice** encodes as `null`, an **empty slice** as `[]`. If clients expect `[]`, initialize slices with `make([]T, 0)` or `[]T{}`.
- Map keys are sorted, so output is deterministic.
- `<`, `>`, `&` are escaped as `<` etc. so JSON can be embedded in HTML safely. Turn it off with `enc.SetEscapeHTML(false)` on an `Encoder`.

### 11.8 Custom JSON with `Marshaler` and `Unmarshaler`

Implement `MarshalJSON() ([]byte, error)` and `UnmarshalJSON([]byte) error` to fully control a type's JSON. If the type is naturally a string, implementing `encoding.TextMarshaler`/`TextUnmarshaler` is simpler and also works for map keys, XML, flags and more.

```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Duration encodes as "1h30m" instead of nanoseconds.
type Duration struct{ time.Duration }

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("duration must be a string: %w", err)
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = v
	return nil
}

// Color is a string-like type: TextMarshaler is enough.
type Color int

const (
	Red Color = iota
	Green
)

var colorNames = []string{"red", "green"}

func (c Color) MarshalText() ([]byte, error) { return []byte(colorNames[c]), nil }
func (c *Color) UnmarshalText(b []byte) error {
	for i, n := range colorNames {
		if strings.EqualFold(n, string(b)) {
			*c = Color(i)
			return nil
		}
	}
	return fmt.Errorf("unknown color %q", b)
}

type Job struct {
	Timeout Duration      `json:"timeout"`
	Color   Color         `json:"color"`
	ByColor map[Color]int `json:"by_color"` // TextMarshaler keys work in maps
}

func main() {
	b, _ := json.Marshal(Job{Duration{90 * time.Minute}, Green, map[Color]int{Red: 1}})
	fmt.Println(string(b))

	var j Job
	err := json.Unmarshal([]byte(`{"timeout":"2s","color":"RED","by_color":{"green":5}}`), &j)
	fmt.Println(j.Timeout, colorNames[j.Color], j.ByColor[Green], err)

	err = json.Unmarshal([]byte(`{"color":"blue"}`), &j)
	fmt.Println(err)
}
```

Output:

```text
{"timeout":"1h30m0s","color":"green","by_color":{"red":1}}
2s red 5 <nil>
unknown color "blue"
```

Rules for custom methods:

- Put `MarshalJSON` on the **value** receiver so both `T` and `*T` use it. Put `UnmarshalJSON` on the **pointer** receiver (it must modify the value).
- `MarshalJSON` must return **valid JSON**; the encoder checks it and compacts it.
- `UnmarshalJSON` receives the raw bytes, which can be `null`. By convention, treat `null` as "do nothing".
- **Infinite recursion trap:** calling `json.Marshal(x)` on the same type inside its own `MarshalJSON` recurses forever. Convert to a type alias without methods first: `type plain T; json.Marshal(plain(x))`.

```go
type User struct {
	Name     string
	Password string
}

// Add a computed field and hide another, reusing default encoding.
func (u User) MarshalJSON() ([]byte, error) {
	type plain User // same fields, NO methods: no recursion
	return json.Marshal(struct {
		plain
		Password string `json:"Password,omitempty"` // shadows and hides it
		Initial  string `json:"initial"`
	}{plain: plain(u), Initial: u.Name[:1]})
}
```

### 11.9 Errors you will meet

| Error type | When |
| --- | --- |
| `*json.SyntaxError` | malformed JSON; has `Offset` (byte position) |
| `*json.UnmarshalTypeError` | JSON value of the wrong type for the Go field; has `Field`, `Value`, `Type`, `Offset` |
| `*json.InvalidUnmarshalError` | you passed a non-pointer or nil pointer to `Unmarshal` |
| `*json.UnsupportedTypeError` | marshalling a channel, function or complex number |
| `*json.UnsupportedValueError` | marshalling `NaN` or `±Inf` |
| `*json.MarshalerError` | your `MarshalJSON` returned an error |
| `io.ErrUnexpectedEOF` | the input ended in the middle of a value |

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

func main() {
	var v map[string]int

	err := json.Unmarshal([]byte(`{"a": 1,}`), &v)
	var se *json.SyntaxError
	fmt.Println(errors.As(err, &se), se.Offset)

	err = json.Unmarshal([]byte(`{"a": 1}`), v) // not a pointer
	var ie *json.InvalidUnmarshalError
	fmt.Println(errors.As(err, &ie))

	_, err = json.Marshal(math.NaN())
	var ue *json.UnsupportedValueError
	fmt.Println(errors.As(err, &ue))

	fmt.Println(json.Valid([]byte(`{"ok":true}`)), json.Valid([]byte(`{ok:true}`)))
}
```

Output:

```text
true 9
true
true
true false
```

Check errors with `errors.As` and the types above, never by comparing `err.Error()` text (it changed in Go 1.27).

### 11.10 Other edge cases

- **Duplicate keys** in the input: v1 silently keeps the **last** one. (v2 rejects duplicates.)
- **Unmarshalling into an interface that holds a non-pointer** replaces it with a `map[string]any`; to decode into a concrete type, the interface must hold a pointer to it.
- **Arrays** (`[3]int`): extra JSON elements are dropped, missing ones are zeroed.
- **Integers**: a number with an exponent or a fraction (`1e2`, `1.5`) is rejected for integer fields with an `UnmarshalTypeError`, even when its value is a whole number.
- **Large numbers into `int8`**: out-of-range values are an `UnmarshalTypeError`, not a silent overflow.
- `time.Time` uses RFC 3339 with nanoseconds; `time.Duration` is encoded as an **integer of nanoseconds**.
- `json.Compact`, `json.Indent` and `json.HTMLEscape` reformat existing JSON bytes without decoding.
- Performance: `encoding/json` uses reflection and caches per-type encoders. Decoding was rewritten in Go 1.27 (v2 engine) and is significantly faster.

### 11.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Lowercase field names, so nothing is encoded | Export the field; set the JSON name with a tag |
| `json.Unmarshal(data, v)` without `&` | Pass a pointer |
| Ignoring the `Unmarshal` error | It may have partially filled the value; check it |
| `omitempty` on a `time.Time` | `omitzero` (Go 1.24+) |
| `omitempty` dropping a meaningful `0` or `false` | No `omitempty`, or a pointer type |
| Expecting `[]` but getting `null` | Initialize the slice |
| Decoding numbers into `any` and losing precision | `Decoder.UseNumber()` or a concrete type |
| Typos in input field names going unnoticed | `Decoder.DisallowUnknownFields()` |
| `json.Marshal(x)` inside `x`'s own `MarshalJSON` | Convert to a method-less type first |
| Reading an unlimited request body | `http.MaxBytesReader` |

### 11.12 Practice

1. Design a `Product` struct whose JSON has `id` (string-encoded int64), `price_cents`, optional `discount` (pointer) and an `updated_at` that is omitted when zero.
2. Decode `{"type":"circle","radius":2}` and `{"type":"rect","w":2,"h":3}` into a `Shape` interface using `json.RawMessage`.
3. Write a JSON Lines filter: read events from stdin, keep those with `"level":"error"`, write them to stdout.
4. Implement `MarshalJSON` for a `Money` type that encodes `12345` cents as `"123.45"` and parses it back.
5. Write a strict `decodeJSON(r io.Reader, v any) error` for HTTP handlers: size limit, unknown fields rejected, trailing data rejected, friendly error messages.

---

## 12. encoding/json/v2

> **Requires Go 1.27+.** In Go 1.25 and 1.26 these packages existed only behind `GOEXPERIMENT=jsonv2`. In Go 1.27 they are part of the standard library and need no flag.

`encoding/json/v2` is a redesign of the JSON package that fixes long-standing problems of v1: surprising defaults, case-insensitive matching, silent acceptance of duplicate keys and invalid UTF-8, no way to customise encoding of types you do not own, and slow streaming. It comes with a lower-level companion, `encoding/json/jsontext`, that handles JSON syntax (tokens and raw values) without reflection.

| Package | Layer | Use it for |
| --- | --- | --- |
| `encoding/json/v2` | **semantic**: Go values ↔ JSON | everyday marshalling and unmarshalling |
| `encoding/json/jsontext` | **syntactic**: bytes ↔ tokens | streaming, reformatting, building JSON by hand |
| `encoding/json` (v1) | semantic, legacy API | existing code. Since Go 1.27 it runs on the v2 engine. |

You do not have to migrate existing code. New code can import v2 directly; it is common to import it with a name to avoid confusion:

```go
import jsonv2 "encoding/json/v2"
```

### 12.1 The API at a glance

```go
func Marshal(in any, opts ...Options) ([]byte, error)
func MarshalWrite(out io.Writer, in any, opts ...Options) error
func MarshalEncode(out *jsontext.Encoder, in any, opts ...Options) error

func Unmarshal(in []byte, out any, opts ...Options) error
func UnmarshalRead(in io.Reader, out any, opts ...Options) error
func UnmarshalDecode(in *jsontext.Decoder, out any, opts ...Options) error
```

Every function accepts **options**, so behaviour is configured per call rather than by global state or special types.

```go
package main

import (
	"fmt"
	"os"
	"strings"

	"encoding/json/jsontext"
	"encoding/json/v2"
)

type User struct {
	Name  string   `json:"name"`
	Email string   `json:"email,omitzero"`
	Tags  []string `json:"tags"`
}

func main() {
	b, err := json.Marshal(User{Name: "Ana"})
	fmt.Println(string(b), err)

	var u User
	err = json.Unmarshal([]byte(`{"name":"Bo","tags":["x"]}`), &u)
	fmt.Printf("%+v %v\n", u, err)

	// streaming: write to / read from io.Writer and io.Reader
	json.MarshalWrite(os.Stdout, u, jsontext.WithIndent("  "))
	fmt.Println()
	err = json.UnmarshalRead(strings.NewReader(`{"name":"Cy"}`), &u)
	fmt.Printf("%+v %v\n", u, err)
}
```

Output:

```text
{"name":"Ana","tags":[]} <nil>
{Name:Bo Email: Tags:[x]} <nil>
{
  "name": "Bo",
  "tags": [
    "x"
  ]
}
{Name:Cy Email: Tags:[x]} <nil>
```

Notice two things:

- The first line: the **nil** `Tags` slice was encoded as `[]`, not `null`. That is one of the changed defaults.
- The last line: `Tags` is still `[x]` from the previous decode. Like v1, v2 **merges** into the existing value: members missing from the input leave fields untouched. Decode into a fresh zero value when you do not want that.

### 12.2 Defaults that changed from v1

| Behaviour | v1 (`encoding/json`) | v2 (`encoding/json/v2`) | v2 option to get v1 behaviour |
| --- | --- | --- | --- |
| Field name matching | case-insensitive | **case-sensitive** | `MatchCaseInsensitiveNames(true)` or tag `case:ignore` |
| Nil slice | `null` | **`[]`** | `FormatNilSliceAsNull(true)` |
| Nil map | `null` | **`{}`** | `FormatNilMapAsNull(true)` |
| Duplicate object names | last one wins | **error** | `jsontext.AllowDuplicateNames(true)` |
| Invalid UTF-8 | replaced with U+FFFD | **error** | `jsontext.AllowInvalidUTF8(true)` |
| HTML characters `<>&` | escaped as `<` | **not escaped** | `jsontext.EscapeForHTML(true)` |
| Map key order | sorted | **unspecified** (faster) | `Deterministic(true)` |
| `time.Duration` | integer nanoseconds | **error** (no default format) | `json.FormatDurationAsNano(true)` from v1 package |
| `[N]byte` arrays | JSON array of numbers | base64 string | `json.FormatByteArrayAsArray(true)` from v1 package |
| Unmarshal of JSON array into a Go array | any length | **exact length required** | `json.UnmarshalArrayFromAnyLength(true)` from v1 package |
| `omitempty` | Go-centric: false, 0, "" and empty | JSON-centric: omits values that **encode** as `null`, `""`, `{}` or `[]` | use `omitzero` for Go zero values |
| `MarshalJSON` on pointer receiver | called only for addressable values | always called | |

```go
package main

import (
	"errors"
	"fmt"
	"time"

	"encoding/json/jsontext"
	"encoding/json/v2"
)

type Account struct {
	UserName string `json:"userName"`
}

func main() {
	var a Account

	// case-sensitive by default
	err := json.Unmarshal([]byte(`{"username":"x"}`), &a)
	fmt.Printf("%q %v\n", a.UserName, err)
	err = json.Unmarshal([]byte(`{"username":"x"}`), &a, json.MatchCaseInsensitiveNames(true))
	fmt.Printf("%q %v\n", a.UserName, err)

	// duplicate names rejected
	err = json.Unmarshal([]byte(`{"userName":"a","userName":"b"}`), &a)
	fmt.Println(err)

	// invalid UTF-8 rejected
	var s string
	err = json.Unmarshal([]byte("\"\xff\""), &s)
	fmt.Println(err)

	// unknown members: ignored by default, or rejected on request
	err = json.Unmarshal([]byte(`{"userName":"a","extra":1}`), &a, json.RejectUnknownMembers(true))
	fmt.Println(err, errors.Is(err, json.ErrUnknownName))

	// time.Duration has no default representation
	_, err = json.Marshal(5 * time.Second)
	fmt.Println(err)

	// HTML is not escaped; nil map is {}
	b, _ := json.Marshal(map[string]any{"html": "<b>", "m": map[string]int(nil)}, json.Deterministic(true))
	fmt.Println(string(b))
	b, _ = json.Marshal("<b>", jsontext.EscapeForHTML(true))
	fmt.Println(string(b))
}
```

Output:

```text
"" <nil>
"x" <nil>
jsontext: duplicate object member name "userName"
jsontext: invalid UTF-8 after offset 1
json: cannot unmarshal JSON string into Go main.Account: unknown object member name "extra" true
json: cannot marshal from Go time.Duration: no default representation
{"html":"<b>","m":{}}
"\u003cb\u003e"
```

v2 errors are much more precise: they include the Go type, the JSON **path** (a JSON Pointer such as `/userName`) and the byte offset. As with v1, check them with `errors.As` (`*json.SemanticError`, `*jsontext.SyntacticError`) or `errors.Is` (`json.ErrUnknownName`), not by text.

### 12.3 Struct tags in v2

v2 keeps `omitzero`, `omitempty`, `string` and `-` and adds two options:

| Tag option | Meaning |
| --- | --- |
| `json:"name"` | JSON name. Names can be single-quoted to allow commas or special characters: `json:"'a,b'"` |
| `omitzero` | omit if the Go zero value, or `IsZero()` is true (same as v1 Go 1.24+) |
| `omitempty` | omit if the value would **encode** as `null`, `""`, `{}` or `[]` |
| `string` | encode numbers inside JSON strings |
| `case:ignore` / `case:strict` | per-field name matching when unmarshalling |
| `embed` | promote the fields of this field into the parent object, or catch **all unknown members** when the field is a `map[string]T` or `jsontext.Value` |

Go 1.27 removed some options that existed only in the experiment: the `format` and `unknown` tag options, `DiscardUnknownMembers` and the `SkipFunc` sentinel. `inline` was renamed to `embed`. If you find older examples using them, they will not compile or will fail at run time.

```go
package main

import (
	"fmt"

	"encoding/json/jsontext"
	"encoding/json/v2"
)

type Meta struct {
	Version int `json:"version"`
}

type Doc struct {
	Meta  `json:",embed"`           // fields promoted: {"version":...}
	Title string                    `json:"title,case:ignore"` // "TITLE" or "title" both match
	Extra map[string]jsontext.Value `json:",embed"`            // every unknown member lands here
}

func main() {
	var d Doc
	err := json.Unmarshal([]byte(`{"version":2,"TITLE":"Go","author":"rob","stars":5}`), &d)
	fmt.Println(d.Version, d.Title, err)
	for _, k := range []string{"author", "stars"} {
		fmt.Println(k, "=", string(d.Extra[k]))
	}

	// the unknown members are written back out: a lossless round trip
	b, _ := json.Marshal(d, json.Deterministic(true))
	fmt.Println(string(b))
}
```

Output:

```text
2 Go <nil>
author = "rob"
stars = 5
{"version":2,"title":"Go","author":"rob","stars":5}
```

The `embed` fallback is the clean solution for "keep the fields I do not understand" (for example when you modify one field of a config file and must write the rest back unchanged).

### 12.4 Custom encoding without methods: `WithMarshalers`

In v1, the only way to change how a type is encoded is to give it a method, which is impossible for types you do not own (`time.Duration`, `net.IP`, a third-party struct). v2 lets the **caller** supply functions per type.

```go
package main

import (
	"fmt"
	"strings"
	"time"

	"encoding/json/v2"
)

type Job struct {
	Name    string        `json:"name"`
	Timeout time.Duration `json:"timeout"`
	Retries int           `json:"retries"`
}

func main() {
	// encode/decode every time.Duration as a string like "1m30s"
	durMarshal := json.MarshalFunc(func(d time.Duration) ([]byte, error) {
		return json.Marshal(d.String())
	})
	durUnmarshal := json.UnmarshalFunc(func(b []byte, d *time.Duration) error {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		v, err := time.ParseDuration(s)
		*d = v
		return err
	})

	b, err := json.Marshal(Job{"backup", 90 * time.Second, 3}, json.WithMarshalers(durMarshal))
	fmt.Println(string(b), err)

	var j Job
	err = json.Unmarshal([]byte(`{"name":"x","timeout":"2m","retries":1}`), &j, json.WithUnmarshalers(durUnmarshal))
	fmt.Println(j.Timeout, err)

	// a marshaler for strings: upper-case every string in the output
	upper := json.MarshalFunc(func(s string) ([]byte, error) {
		return json.Marshal(strings.ToUpper(s))
	})
	b, _ = json.Marshal(map[string]any{"a": "hello", "b": []string{"x", "y"}}, json.WithMarshalers(upper), json.Deterministic(true))
	fmt.Println(string(b))
}
```

Output:

```text
{"name":"backup","timeout":"1m30s","retries":3} <nil>
2m0s <nil>
{"A":"HELLO","B":["X","Y"]}
```

Look at the last line: the string marshaler also changed the map **keys** `a` and `b`, because object names are strings too. Caller-supplied functions are powerful, so keep their types narrow (a named type such as `type Secret string` is safer than all `string`s).

Combine several with `json.JoinMarshalers(m1, m2)`. A marshal function may return `errors.ErrUnsupported` to fall back to the default encoding for a particular value.

### 12.5 Methods in v2: `MarshalJSONTo` and `UnmarshalJSONFrom`

v1's `MarshalJSON() ([]byte, error)` still works in v2. v2 adds streaming versions that write directly to the encoder and avoid an extra allocation and validation pass:

```go
type MarshalerTo interface {
	MarshalJSONTo(*jsontext.Encoder) error
}
type UnmarshalerFrom interface {
	UnmarshalJSONFrom(*jsontext.Decoder) error
}
```

```go
package main

import (
	"fmt"

	"encoding/json/jsontext"
	"encoding/json/v2"
)

// Point encodes as a two-element array [x, y].
type Point struct{ X, Y int }

func (p Point) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteValue(jsontext.Value(fmt.Sprintf("[%d,%d]", p.X, p.Y)))
}

func (p *Point) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var xy [2]int
	if err := json.UnmarshalDecode(dec, &xy); err != nil {
		return err
	}
	p.X, p.Y = xy[0], xy[1]
	return nil
}

func main() {
	b, _ := json.Marshal([]Point{{1, 2}, {3, 4}})
	fmt.Println(string(b))

	var pts []Point
	err := json.Unmarshal([]byte(`[[5,6],[7,8]]`), &pts)
	fmt.Println(pts, err)

	err = json.Unmarshal([]byte(`[[1,2,3]]`), &pts) // arrays must have the exact length
	fmt.Println(err != nil)
}
```

Output:

```text
[[1,2],[3,4]]
[{5 6} {7 8}] <nil>
true
```

Order of precedence when encoding: caller functions from `WithMarshalers` → `MarshalJSONTo` → `MarshalJSON` → `AppendText` → `MarshalText` → default encoding.

### 12.6 `jsontext`: tokens and raw values

`jsontext` works at the level of JSON syntax. Its `Decoder` and `Encoder` read and write **tokens** (`{`, `}`, `[`, `]`, strings, numbers, literals) and **values** (complete JSON values as raw bytes). This is what you use for true streaming of huge documents, for reformatting, and for building JSON without structs.

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"encoding/json/jsontext"
	"encoding/json/v2"
)

func main() {
	// 1. stream a big array: decode one element at a time
	in := `{"items": [{"n":1}, {"n":2}, {"n":3}], "done": true}`
	dec := jsontext.NewDecoder(strings.NewReader(in))
	sum := 0
	for {
		tok, err := dec.ReadToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		if tok.Kind() == '"' && tok.String() == "items" {
			dec.ReadToken() // consume '['
			for dec.PeekKind() != ']' {
				var item struct {
					N int `json:"n"`
				}
				if err := json.UnmarshalDecode(dec, &item); err != nil {
					fmt.Println(err)
					return
				}
				sum += item.N
			}
		}
	}
	fmt.Println("sum:", sum)

	// 2. build JSON token by token
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf)
	enc.WriteToken(jsontext.BeginObject)
	enc.WriteToken(jsontext.String("ok"))
	enc.WriteToken(jsontext.True)
	enc.WriteToken(jsontext.String("count"))
	enc.WriteToken(jsontext.Int(3))
	enc.WriteToken(jsontext.EndObject)
	fmt.Print(buf.String())

	// 3. reformat raw JSON
	v := jsontext.Value(`{"b":1,  "a":[1,2]}`)
	v.Indent(jsontext.WithIndent("  "))
	os.Stdout.Write(v)
	fmt.Println()
	v.Compact()
	fmt.Println(string(v), v.IsValid())
}
```

Output:

```text
sum: 6
{"ok":true,"count":3}
{
  "b": 1,
  "a": [
    1,
    2
  ]
}
{"b":1,"a":[1,2]} true
```

`jsontext.Value` is the v2 name for raw JSON bytes; `encoding/json.RawMessage` is now an alias of it.

### 12.7 Using v2 options from v1 code, and migrating

The v1 package gained its own option functions (`json.DefaultOptionsV1()`, `json.FormatDurationAsNano`, `json.OmitEmptyWithLegacySemantics`, and others) so you can call v2 with **exact v1 behaviour** and then turn the legacy behaviours off one by one:

```go
package main

import (
	"fmt"
	"time"

	jsonv1 "encoding/json"
	"encoding/json/v2"
)

type Cfg struct {
	Name    string
	Timeout time.Duration
	Tags    []string
}

func main() {
	c := Cfg{Name: "<svc>", Timeout: time.Second}

	b1, _ := jsonv1.Marshal(c)
	b2, _ := json.Marshal(c, jsonv1.DefaultOptionsV1()) // v2 engine, v1 semantics
	fmt.Println(string(b1))
	fmt.Println(string(b2))

	_, err := json.Marshal(c) // pure v2 defaults
	fmt.Println(err != nil)
}
```

Output:

```text
{"Name":"\u003csvc\u003e","Timeout":1000000000,"Tags":null}
{"Name":"\u003csvc\u003e","Timeout":1000000000,"Tags":null}
true
```

A safe migration path:

1. Keep using `encoding/json`. In Go 1.27 it already runs on the v2 engine with v1 semantics, and unmarshalling is faster.
2. In new code, or one package at a time, switch to `encoding/json/v2` calls with `jsonv1.DefaultOptionsV1()`. Behaviour is identical.
3. Remove legacy options one at a time (for example drop case-insensitive matching), with tests at each step.
4. Watch for: nil slices becoming `[]`, duplicate keys and invalid UTF-8 now rejected, `time.Duration` needing an explicit format, and map order no longer sorted unless `Deterministic(true)`.

### 12.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Expecting v1's case-insensitive matching | Match names exactly, or use `case:ignore` / `MatchCaseInsensitiveNames(true)` |
| Marshalling a `time.Duration` with no format | Add a `MarshalFunc`, or `jsonv1.FormatDurationAsNano(true)` |
| Expecting sorted map keys in tests | `json.Deterministic(true)` |
| Using `format:` or `inline` tags from experiment-era blog posts | Removed or renamed in Go 1.27 (`inline` → `embed`) |
| Comparing error strings | `errors.As` with `*json.SemanticError` / `*jsontext.SyntacticError` |
| Using v2 in a module that must build with Go 1.26 or older | Requires Go 1.27 (or the 1.25/1.26 experiment flag) |

### 12.9 Practice

1. Take the strict decoder from 11.12 and rewrite it with `json.UnmarshalRead` and `json.RejectUnknownMembers(true)`. Which checks are no longer needed?
2. Write a config loader that keeps unknown keys in an `embed` map and writes the file back with only `version` changed.
3. Using `WithMarshalers`, encode every `float64` with exactly 2 decimals without touching the struct definitions.
4. Use `jsontext.Decoder` to count the objects in a 1 GB JSON array without loading it into memory.
5. Marshal the same struct with v1, v2 and v2 + `DefaultOptionsV1()` and explain every difference.

---

## 13. CSV, XML, gob, base64 and binary

The `encoding/...` packages convert between Go values and other formats. JSON got two sections of its own; this one covers the rest you will meet in real projects.

| Package | Format | Typical use |
| --- | --- | --- |
| `encoding/csv` | comma-separated values | spreadsheets, data exports |
| `encoding/xml` | XML | SOAP, RSS/Atom feeds, config files, legacy APIs |
| `encoding/gob` | Go-specific binary | Go-to-Go communication, caches |
| `encoding/base64`, `encoding/base32`, `encoding/hex` | binary as text | tokens, data URLs, hashes |
| `encoding/binary` | fixed-size binary numbers, varints | file formats, network protocols |
| `encoding/pem` | `-----BEGIN ...-----` blocks | certificates and keys |
| `encoding` | `TextMarshaler`, `BinaryMarshaler`, `TextAppender`, `BinaryAppender` interfaces | making your types work with all of the above |

### 13.1 Reading CSV

```go
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

func main() {
	data := `name,age,city
"Smith, John",42,"New
York"
Ana,31,Lisbon
"She said ""hi""",25,Rome
`
	r := csv.NewReader(strings.NewReader(data))

	header, _ := r.Read()
	fmt.Println("header:", header)

	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		line, _ := r.FieldPos(0)
		fmt.Printf("line %d: %q\n", line, rec)
	}

	// ReadAll for small files
	all, err := csv.NewReader(strings.NewReader("a,b\nc,d\n")).ReadAll()
	fmt.Println(all, err)
}
```

Output:

```text
header: [name age city]
line 2: ["Smith, John" "42" "New\nYork"]
line 4: ["Ana" "31" "Lisbon"]
line 5: ["She said \"hi\"" "25" "Rome"]
[[a b] [c d]] <nil>
```

`encoding/csv` follows RFC 4180: fields with commas, quotes or newlines are wrapped in double quotes, and a quote inside a quoted field is written twice (`""`).

Reader options and edge cases:

| Field | Default | Effect |
| --- | --- | --- |
| `Comma` | `','` | field separator; set `'\t'` for TSV or `';'` for European Excel exports |
| `Comment` | `0` (none) | lines starting with this rune are skipped |
| `FieldsPerRecord` | `0` | `0`: all records must have the same count as the first; `> 0`: exactly this many; `< 0`: any count |
| `LazyQuotes` | `false` | accept a stray `"` inside an unquoted field instead of failing |
| `TrimLeadingSpace` | `false` | ignore leading spaces in a field |
| `ReuseRecord` | `false` | reuse the returned slice between calls (faster, but copy it if you keep it) |

```go
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
)

func main() {
	r := csv.NewReader(strings.NewReader("a;b;c\n# comment\n1;2\n"))
	r.Comma = ';'
	r.Comment = '#'
	_, err := r.ReadAll()
	var pe *csv.ParseError
	fmt.Println(errors.As(err, &pe), errors.Is(err, csv.ErrFieldCount), pe.Line)

	r = csv.NewReader(strings.NewReader("a,b\n1,2,3\n"))
	r.FieldsPerRecord = -1 // allow ragged rows
	recs, err := r.ReadAll()
	fmt.Println(recs, err)

	_, err = csv.NewReader(strings.NewReader(`a,b"c`)).Read()
	fmt.Println(err)
	r = csv.NewReader(strings.NewReader(`a,b"c`))
	r.LazyQuotes = true
	rec, err := r.Read()
	fmt.Printf("%q %v\n", rec, err)
}
```

Output:

```text
true true 3
[[a b] [1 2 3]] <nil>
parse error on line 1, column 4: bare " in non-quoted-field
["a" "b\"c"] <nil>
```

Two more real-world gotchas:

- **Byte order mark:** files saved by Excel often start with `\xEF\xBB\xBF`. The CSV reader does not strip it, so the first header becomes `"﻿name"`. Trim it: `strings.TrimPrefix(header[0], "﻿")`.
- **No type conversion:** every field is a `string`. Convert with `strconv` and report the line number from `r.FieldPos` on errors.

### 13.2 Writing CSV

```go
package main

import (
	"encoding/csv"
	"os"
)

func main() {
	w := csv.NewWriter(os.Stdout)
	w.Write([]string{"name", "note"})
	w.Write([]string{"Ana", `says "hi", then leaves`})
	w.Write([]string{"Bo", "multi\nline"})
	w.Write([]string{"", " leading space"})
	w.Flush() // csv.Writer is buffered: Flush, then check Error
	if err := w.Error(); err != nil {
		panic(err)
	}
}
```

Output:

```text
name,note
Ana,"says ""hi"", then leaves"
Bo,"multi
line"
," leading space"
```

The writer quotes only when needed: fields containing the separator, a quote, `\r` or `\n`, or starting with a space (so readers with `TrimLeadingSpace` do not lose it). Set `w.UseCRLF = true` for `\r\n` line endings (what Excel on Windows expects), and `w.Comma` for another separator. **Always `Flush` and check `w.Error()`**: write errors are only reported there.

**CSV injection:** a cell starting with `=`, `+`, `-` or `@` is executed as a formula by spreadsheet programs. When exporting user-provided data for Excel, prefix such cells with `'`.

### 13.3 XML

`encoding/xml` works like `encoding/json`: struct tags map fields to elements and attributes.

| Tag | Meaning |
| --- | --- |
| `xml:"name"` | child element `<name>` |
| `xml:"name,attr"` | attribute `name="..."` |
| `xml:",chardata"` | the element's text content |
| `xml:",innerxml"` | raw inner XML (decode only, or verbatim on encode) |
| `xml:",comment"` | an XML comment |
| `xml:"a>b>c"` | nested path: `<a><b><c>...</c></b></a>` |
| `xml:",omitempty"` | skip empty values |
| `xml:"-"` | skip the field |
| `XMLName xml.Name \`xml:"root"\`` | the element's own name |

```go
package main

import (
	"encoding/xml"
	"fmt"
	"os"
)

type Book struct {
	XMLName xml.Name `xml:"book"`
	ID      string   `xml:"id,attr"`
	Lang    string   `xml:"lang,attr,omitempty"`
	Title   string   `xml:"title"`
	Authors []string `xml:"authors>author"`
	Price   Price    `xml:"price"`
	Note    string   `xml:",comment"`
}

type Price struct {
	Currency string  `xml:"currency,attr"`
	Value    float64 `xml:",chardata"`
}

func main() {
	b := Book{ID: "b1", Title: "Go & You", Authors: []string{"Ana", "Bo"},
		Price: Price{"EUR", 29.9}, Note: " bestseller "}

	out, _ := xml.MarshalIndent(b, "", "  ")
	os.Stdout.WriteString(xml.Header)
	fmt.Println(string(out))

	var back Book
	err := xml.Unmarshal(out, &back)
	fmt.Printf("%s %q %v %v %v\n", back.ID, back.Title, back.Authors, back.Price, err)
}
```

Output:

```text
<?xml version="1.0" encoding="UTF-8"?>
<book id="b1">
  <title>Go &amp; You</title>
  <authors>
    <author>Ana</author>
    <author>Bo</author>
  </authors>
  <price currency="EUR">29.9</price>
  <!-- bestseller -->
</book>
b1 "Go & You" [Ana Bo] {EUR 29.9} <nil>
```

Notes:

- `&` was escaped to `&amp;` automatically. `xml.Header` is the standard `<?xml ...?>` line; `Marshal` does not add it.
- Unknown elements and attributes are ignored when unmarshalling.
- For large documents, stream with `xml.NewDecoder(r)` and `dec.Token()`, then `dec.DecodeElement(&v, &start)` for each element you care about.
- Namespaces are supported through `xml.Name{Space, Local}` but are notoriously awkward; test with real documents.
- `encoding/xml` does **not** process DTDs or external entities, so it is not vulnerable to XXE attacks. Set `dec.Strict = false` (and `AutoClose`, `Entity`) only for sloppy HTML-like input.

### 13.4 gob: Go-to-Go binary encoding

`encoding/gob` serializes Go values in a compact, self-describing binary format. Both sides must be Go. It is used by `net/rpc` and is handy for caches and saving program state.

```go
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

type Snapshot struct {
	Name   string
	Counts map[string]int
	Shapes []Shape // interface values need gob.Register
	hidden int     // unexported: not encoded
}

type SnapshotV2 struct { // a different type with compatible field names
	Name   string
	Counts map[string]int64 // int -> int64 is fine
	Extra  bool             // missing in the stream: left as zero
}

func main() {
	gob.Register(Square{}) // tell gob the concrete type behind the interface

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(Snapshot{Name: "s1", Counts: map[string]int{"a": 1}, Shapes: []Shape{Square{2}}, hidden: 9})
	fmt.Println(err, buf.Len() > 0)

	var s Snapshot
	err = gob.NewDecoder(bytes.NewReader(buf.Bytes())).Decode(&s)
	fmt.Println(s.Name, s.Counts, s.Shapes[0].Area(), s.hidden, err)

	var v2 SnapshotV2
	err = gob.NewDecoder(bytes.NewReader(buf.Bytes())).Decode(&v2)
	fmt.Printf("%+v %v\n", v2, err)
}
```

Output:

```text
<nil> true
s1 map[a:1] 4 0 <nil>
{Name:s1 Counts:map[a:1] Extra:false} <nil>
```

gob rules:

- Fields are matched **by name**; types only need to be compatible (int sizes, pointers vs values). Extra or missing fields are fine, which makes gob tolerant of schema changes.
- Zero values are **not transmitted**, so decoding into a non-empty struct leaves old values in fields whose new value is zero. Decode into a fresh value.
- Interface values require `gob.Register` with the concrete type on both sides.
- An `Encoder` sends each type's description **once**. Keep one encoder per stream; do not create a new encoder per message on the same connection.
- Not for untrusted input from other languages, and not a stable storage format across languages. For that, use JSON or Protocol Buffers.

### 13.5 base64, base32 and hex

```go
package main

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

func main() {
	data := []byte("hello?>")

	fmt.Println(base64.StdEncoding.EncodeToString(data))    // + and /, padded with =
	fmt.Println(base64.URLEncoding.EncodeToString(data))    // - and _, safe in URLs
	fmt.Println(base64.RawURLEncoding.EncodeToString(data)) // no padding: JWT style
	fmt.Println(base64.RawStdEncoding.EncodeToString(data))

	dec, err := base64.StdEncoding.DecodeString("aGVsbG8/Pg==")
	fmt.Printf("%s %v\n", dec, err)

	_, err = base64.StdEncoding.DecodeString("aGVsbG8/Pg") // missing padding
	fmt.Println(err)
	_, err = base64.URLEncoding.DecodeString("aGVsbG8/Pg==") // wrong alphabet
	fmt.Println(err)

	fmt.Println(base32.StdEncoding.EncodeToString(data), base32.HexEncoding.WithPadding(base32.NoPadding).EncodeToString(data))

	h := hex.EncodeToString(data)
	fmt.Println(h)
	back, _ := hex.DecodeString(h)
	fmt.Println(string(back))
	fmt.Print(hex.Dump(data)) // like `hexdump -C`

	// append variants avoid allocations (Go 1.22+)
	buf := base64.StdEncoding.AppendEncode([]byte("data:"), data)
	fmt.Println(string(buf), base64.StdEncoding.EncodedLen(len(data)))
}
```

Output:

```text
aGVsbG8/Pg==
aGVsbG8_Pg==
aGVsbG8_Pg
aGVsbG8/Pg
hello?> <nil>
illegal base64 data at input byte 8
illegal base64 data at input byte 7
NBSWY3DPH47A==== D1IMOR3F7SV0
68656c6c6f3f3e
hello?>
00000000  68 65 6c 6c 6f 3f 3e                              |hello?>|
data:aGVsbG8/Pg== 12
```

| Encoding | Alphabet extras | Padding | Use for |
| --- | --- | --- | --- |
| `base64.StdEncoding` | `+ /` | `=` | MIME, PEM, general |
| `base64.URLEncoding` | `- _` | `=` | URLs, file names |
| `base64.RawURLEncoding` | `- _` | none | JWT, URL tokens |
| `base64.RawStdEncoding` | `+ /` | none | |
| `hex` | `0-9a-f` | | hashes, debugging |

Decoding with the wrong variant (`Std` vs `URL`, padded vs raw) is the most common base64 bug. If you must accept both, try one and fall back to the other, or normalise the input first. `base64.NewEncoder`/`NewDecoder` stream large data; remember to `Close` the encoder to write the final partial block.

### 13.6 `encoding/binary`: numbers as bytes

Binary file formats and network protocols store numbers as fixed-size byte sequences in a defined **byte order**: **big-endian** (most significant byte first; "network byte order") or **little-endian** (x86, ARM).

```go
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type Header struct {
	Magic   [4]byte
	Version uint16
	Flags   uint16
	Length  uint32
}

func main() {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, 0x0A0B0C0D)
	fmt.Printf("big:    % x\n", b)
	binary.LittleEndian.PutUint32(b, 0x0A0B0C0D)
	fmt.Printf("little: % x\n", b)
	fmt.Printf("%#x\n", binary.LittleEndian.Uint32(b))

	// Append variants (Go 1.19+)
	out := binary.BigEndian.AppendUint16(nil, 0xCAFE)
	out = binary.BigEndian.AppendUint64(out, 1)
	fmt.Printf("% x\n", out)

	// Read and write whole fixed-size structs
	var buf bytes.Buffer
	h := Header{Magic: [4]byte{'G', 'O', 'B', 'N'}, Version: 2, Flags: 1, Length: 512}
	binary.Write(&buf, binary.BigEndian, h)
	fmt.Printf("% x (%d bytes, Size=%d)\n", buf.Bytes(), buf.Len(), binary.Size(h))

	var h2 Header
	err := binary.Read(&buf, binary.BigEndian, &h2)
	fmt.Printf("%s %+v %v\n", h2.Magic[:], h2, err)

	// Encode/Decode/Append into byte slices without an io.Writer (Go 1.23+)
	enc, _ := binary.Append(nil, binary.LittleEndian, uint16(258))
	fmt.Printf("% x\n", enc)
}
```

Output:

```text
big:    0a 0b 0c 0d
little: 0d 0c 0b 0a
0xa0b0c0d
ca fe 00 00 00 00 00 00 00 01
47 4f 42 4e 00 02 00 01 00 00 02 00 (12 bytes, Size=12)
GOBN {Magic:[71 79 66 78] Version:2 Flags:1 Length:512} <nil>
02 01
```

`binary.Read`/`Write` work only with **fixed-size** data: numbers, arrays, and structs of those. No `int`/`uint` (their size varies), no slices inside structs, no strings. They use reflection; for hot paths, call `PutUint32`/`Uint32` directly.

#### Varints

Variable-length integers use fewer bytes for small numbers: 1 byte for 0 to 127, up to 10 bytes for a `uint64`. Protocol Buffers and many formats use them.

```go
package main

import (
	"encoding/binary"
	"fmt"
)

func main() {
	for _, v := range []uint64{1, 127, 128, 300, 1 << 40} {
		b := binary.AppendUvarint(nil, v)
		back, n := binary.Uvarint(b)
		fmt.Printf("%-14d -> % x (%d bytes) -> %d\n", v, b, n, back)
	}

	// signed varints use zig-zag encoding so small negatives stay small
	b := binary.AppendVarint(nil, -3)
	v, n := binary.Varint(b)
	fmt.Printf("% x %d %d\n", b, v, n)

	// errors: n == 0 means buffer too small, n < 0 means overflow
	_, n = binary.Uvarint([]byte{0x80})
	fmt.Println(n)
}
```

Output:

```text
1              -> 01 (1 bytes) -> 1
127            -> 7f (1 bytes) -> 127
128            -> 80 01 (2 bytes) -> 128
300            -> ac 02 (2 bytes) -> 300
1099511627776  -> 80 80 80 80 80 20 (6 bytes) -> 1099511627776
05 -3 1
0
```

### 13.7 The `encoding` interfaces: make your type work everywhere

Package `encoding` defines interfaces that many encoders look for:

| Interface | Used by |
| --- | --- |
| `TextMarshaler` / `TextUnmarshaler` | JSON (as strings and map keys), XML, `flag.TextVar`, `slog`, YAML/TOML libraries |
| `TextAppender` (Go 1.24+) | same, without allocating |
| `BinaryMarshaler` / `BinaryUnmarshaler` | gob, some caches |
| `BinaryAppender` (Go 1.24+) | same, without allocating |

Implement `MarshalText`/`UnmarshalText` once, and your type serializes the same way in JSON, XML, flags and logs. Many standard types already do: `time.Time`, `net/netip.Addr`, `big.Int`, `slog.Level`, `regexp.Regexp` (text only), and `uuid.UUID` (Go 1.27+).

```go
package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/netip"
	"strings"
)

type Level int

func (l Level) MarshalText() ([]byte, error) {
	return []byte([]string{"low", "high"}[l]), nil
}

func (l *Level) UnmarshalText(b []byte) error {
	switch strings.ToLower(string(b)) {
	case "low":
		*l = 0
	case "high":
		*l = 1
	default:
		return fmt.Errorf("bad level %q", b)
	}
	return nil
}

type Alert struct {
	Level Level      `json:"level" xml:"level,attr"`
	From  netip.Addr `json:"from" xml:"from"`
}

func main() {
	a := Alert{Level: 1, From: netip.MustParseAddr("10.0.0.7")}
	j, _ := json.Marshal(a)
	x, _ := xml.Marshal(a)
	fmt.Println(string(j))
	fmt.Println(string(x))

	var back Alert
	err := json.Unmarshal([]byte(`{"level":"LOW","from":"::1"}`), &back)
	fmt.Println(back.Level, back.From, err)
}
```

Output:

```text
{"level":"high","from":"10.0.0.7"}
<Alert level="high"><from>10.0.0.7</from></Alert>
0 ::1 <nil>
```

### 13.8 PEM blocks

PEM is the `-----BEGIN CERTIFICATE-----` format: base64 data with a type and optional headers. `encoding/pem` reads and writes it; the `crypto/x509` package parses what is inside.

```go
package main

import (
	"encoding/pem"
	"fmt"
	"os"
)

func main() {
	block := &pem.Block{Type: "MESSAGE", Headers: map[string]string{"Author": "gopher"}, Bytes: []byte("hello, pem")}
	pem.Encode(os.Stdout, block)

	data := pem.EncodeToMemory(block)
	p, rest := pem.Decode(data)
	fmt.Println(p.Type, p.Headers["Author"], string(p.Bytes), len(rest))
}
```

Output:

```text
-----BEGIN MESSAGE-----
Author: gopher

aGVsbG8sIHBlbQ==
-----END MESSAGE-----
MESSAGE gopher hello, pem 0
```

`pem.Decode` returns `nil` if it finds no block; `rest` holds the remaining input so you can loop over files with several blocks (a certificate chain).

### 13.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| Splitting CSV lines with `strings.Split(line, ",")` | `encoding/csv` handles quotes and embedded newlines |
| Forgetting `Flush` / `Error()` on `csv.Writer` | Always both |
| Excel BOM breaking the first header | Trim `﻿` |
| Using `gob` between Go and another language | JSON or Protocol Buffers |
| Creating a new `gob.Encoder` per message on one stream | One encoder per stream |
| Mixing `StdEncoding` and `URLEncoding` | Use the variant the other side uses; prefer `RawURLEncoding` for tokens |
| `binary.Write` with `int` or slices in a struct | Use fixed-size types (`int32`, `[16]byte`) |
| Guessing the byte order | Read the format's spec; network protocols are big-endian |

### 13.10 Practice

1. Read a CSV of `name,score` with a header, skip comment lines, convert scores with `strconv.Atoi` and report bad rows with their line number.
2. Parse an RSS feed (`<rss><channel><item><title>...`) with `encoding/xml` into structs and print the titles.
3. Save a `map[string][]int` to a file with `gob` and load it back.
4. Write `encodeToken(b []byte) string` and `decodeToken(s string) ([]byte, error)` with `base64.RawURLEncoding`.
5. Define a binary record format (magic, version, length, payload) and write and read it with `encoding/binary`. Reject files with the wrong magic.

---

## 14. regexp

Package `regexp` implements regular expressions using Google's **RE2** syntax. Its big promise: matching runs in time **linear** in the size of the input, so a malicious pattern or input can never make it hang (no "catastrophic backtracking"). The price: no backreferences (`\1`) and no lookarounds (`(?=...)`, `(?<=...)`).

### 14.1 Compiling and matching

```go
package main

import (
	"fmt"
	"regexp"
)

// Compile once at package level: MustCompile panics on a bad pattern,
// which is what you want for a constant pattern.
var reDate = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)

func main() {
	fmt.Println(reDate.MatchString("released 2026-08-19"))
	fmt.Println(reDate.FindString("released 2026-08-19 and 2026-12-14"))
	fmt.Println(reDate.FindAllString("released 2026-08-19 and 2026-12-14", -1))
	fmt.Println(reDate.FindStringIndex("released 2026-08-19"))
	fmt.Printf("%q\n", reDate.FindString("no date here")) // "" when nothing matches

	// for user-supplied patterns, use Compile and handle the error
	_, err := regexp.Compile(`a(b`)
	fmt.Println(err)

	// quick one-off check (compiles every call: avoid in loops)
	ok, _ := regexp.MatchString(`^go+gle$`, "gooogle")
	fmt.Println(ok)
}
```

Output:

```text
true
2026-08-19
[2026-08-19 2026-12-14]
[9 19]
""
error parsing regexp: missing closing ): `a(b`
true
```

Always write patterns as **raw strings** (backquotes) so that `\d` is not interpreted as a Go string escape.

### 14.2 The method naming scheme

There are 16 `Find` methods, named by a pattern you can decode:

```text
Find(All)?(String)?(Submatch)?(Index)?
```

| Part | Meaning |
| --- | --- |
| `All` | all non-overlapping matches; takes `n` (`-1` for no limit) |
| `String` | input and output are `string` instead of `[]byte` |
| `Submatch` | also return capture groups |
| `Index` | return byte positions instead of text |

Examples: `FindStringSubmatch`, `FindAllStringSubmatchIndex`, `FindAllIndex`.

### 14.3 Capture groups and named groups

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`(?P<user>[\w.]+)@(?P<domain>[\w.]+)`)

	m := re.FindStringSubmatch("contact: ana.silva@example.com")
	fmt.Printf("%q\n", m) // [whole match, group 1, group 2]
	fmt.Println(re.NumSubexp(), re.SubexpNames())

	user := m[re.SubexpIndex("user")]
	domain := m[re.SubexpIndex("domain")]
	fmt.Println(user, "at", domain)

	all := re.FindAllStringSubmatch("a@x.io, b@y.io", -1)
	for _, mm := range all {
		fmt.Println(mm[1], mm[2])
	}

	// optional group that did not participate: empty string, and -1 in Index results
	opt := regexp.MustCompile(`(\d+)(px)?`)
	fmt.Printf("%q %v\n", opt.FindStringSubmatch("12"), opt.FindStringSubmatchIndex("12"))

	// (?:...) groups without capturing
	nc := regexp.MustCompile(`(?:https?://)?([\w.]+)`)
	fmt.Printf("%q\n", nc.FindStringSubmatch("https://go.dev"))
}
```

Output:

```text
["ana.silva@example.com" "ana.silva" "example.com"]
2 [ user domain]
ana.silva at example.com
a x.io
b y.io
["12" "12" ""] [0 2 0 2 -1 -1]
["https://go.dev" "go.dev"]
```

Named groups use `(?P<name>...)` or, since Go 1.22, also `(?<name>...)`.

### 14.4 Replacing

```go
package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	re := regexp.MustCompile(`(\w+)@(\w+)\.com`)
	s := "ana@corp.com, bo@mail.com"

	// $1, ${1}, ${name} refer to groups in the replacement
	fmt.Println(re.ReplaceAllString(s, "$2:$1"))
	fmt.Println(re.ReplaceAllString(s, "${1}_x")) // braces needed: "$1_x" means group named "1_x"
	fmt.Println(re.ReplaceAllString(s, "$1_x"))   // empty! no such group

	// literal replacement: no $ expansion
	fmt.Println(re.ReplaceAllLiteralString(s, "$HIDDEN"))

	// a function computes each replacement
	fmt.Println(re.ReplaceAllStringFunc(s, strings.ToUpper))

	// collapse whitespace
	ws := regexp.MustCompile(`\s+`)
	fmt.Printf("%q\n", ws.ReplaceAllString("  too   many\t\nspaces ", " "))

	// split
	fmt.Printf("%q\n", regexp.MustCompile(`\s*[,;]\s*`).Split("a , b;c ;d", -1))
}
```

Output:

```text
corp:ana, mail:bo
ana_x, bo_x
, 
$HIDDEN, $HIDDEN
ANA@CORP.COM, BO@MAIL.COM
" too many spaces "
["a" "b" "c" "d"]
```

The `$1_x` trap: in a replacement template, `$name` takes the **longest** sequence of letters, digits and underscores as the name. `$1_x` refers to a group named `1_x`, which does not exist, so it expands to an empty string. Use `${1}_x`.

`ReplaceAllStringFunc` gives you the whole match only. To compute a replacement from **groups**, use `FindAllStringSubmatchIndex` and build the result yourself, or use `re.Expand`.

### 14.5 RE2 syntax cheat sheet

| Syntax | Matches |
| --- | --- |
| `.` | any character except `\n` (unless flag `s`) |
| `[abc]`, `[^abc]`, `[a-z]` | character classes |
| `\d`, `\w`, `\s` and `\D`, `\W`, `\S` | ASCII digit, word char `[0-9A-Za-z_]`, whitespace, and their negations |
| `\pL`, `\p{Greek}`, `\PL` | Unicode categories and scripts (Go 1.25+ also accepts `\p{Letter}`) |
| `[[:alpha:]]` | ASCII class |
| `^`, `$` | start/end of text (of line with flag `m`) |
| `\A`, `\z` | start/end of text, always |
| `\b`, `\B` | ASCII word boundary / not a boundary |
| `x*`, `x+`, `x?` | 0+, 1+, 0-1 (greedy) |
| `x*?`, `x+?`, `x??` | non-greedy |
| `x{n}`, `x{n,}`, `x{n,m}` | repetition (max 1000) |
| `x\|y` | alternation |
| `(re)`, `(?P<name>re)`, `(?:re)` | capture, named capture, non-capturing |
| `(?i)`, `(?m)`, `(?s)`, `(?U)` | flags: case-insensitive, multi-line, `.` matches `\n`, ungreedy |
| `\Q...\E` | literal text |

Not supported (compile error): backreferences `\1`, lookahead `(?=`, `(?!`, lookbehind `(?<=`, `(?<!`, possessive quantifiers, atomic groups.

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	fmt.Println(regexp.MustCompile(`(?i)hello`).MatchString("HeLLo"))

	multi := "line one\nline two\nthird"
	fmt.Printf("%q\n", regexp.MustCompile(`^line`).FindAllString(multi, -1))
	fmt.Printf("%q\n", regexp.MustCompile(`(?m)^line \w+$`).FindAllString(multi, -1))

	html := "<b>bold</b> and <i>it</i>"
	fmt.Println(regexp.MustCompile(`<.+>`).FindString(html))  // greedy: as much as possible
	fmt.Println(regexp.MustCompile(`<.+?>`).FindString(html)) // non-greedy: as little as possible

	fmt.Println(regexp.MustCompile(`\p{Greek}+`).FindString("alpha=α, beta=βγ"))

	_, err := regexp.Compile(`(\w)\1`)
	fmt.Println(err)
	_, err = regexp.Compile(`foo(?=bar)`)
	fmt.Println(err)
}
```

Output:

```text
true
["line"]
["line one" "line two"]
<b>bold</b> and <i>it</i>
<b>
α
error parsing regexp: invalid escape sequence: `\1`
error parsing regexp: invalid or unsupported Perl syntax: `(?=`
```

### 14.6 Anchoring: the validation bug

`MatchString` returns true if the pattern matches **anywhere** in the input. To validate a whole string, anchor the pattern with `^...$` (or better, `\A...\z`).

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	loose := regexp.MustCompile(`\d{3}-\d{4}`)
	strict := regexp.MustCompile(`^\d{3}-\d{4}$`)
	for _, in := range []string{"555-1234", "call 555-1234 now", "555-12345"} {
		fmt.Printf("%-20q loose=%-5v strict=%v\n", in, loose.MatchString(in), strict.MatchString(in))
	}

	// alternation binds loosely: ^a|b$ means (^a)|(b$)
	fmt.Println(regexp.MustCompile(`^cat|dog$`).MatchString("hotdog"))
	fmt.Println(regexp.MustCompile(`^(?:cat|dog)$`).MatchString("hotdog"))
}
```

Output:

```text
"555-1234"           loose=true  strict=true
"call 555-1234 now"  loose=true  strict=false
"555-12345"          loose=true  strict=false
true
false
```

### 14.7 Escaping user input with `QuoteMeta`

When building a pattern from user text, escape it so `.`, `*`, `(` and friends are matched literally.

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	userInput := "1+1=2 (really?)"
	fmt.Println(regexp.QuoteMeta(userInput))

	re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta("c++"))
	fmt.Println(re.FindAllString("I like C++ and c++.", -1))
}
```

Output:

```text
1\+1=2 \(really\?\)
[C++ c++]
```

### 14.8 Performance and when not to use regexp

- **Compile once.** Store compiled patterns in package-level variables. Compiling inside a loop or per request is the most common regexp performance bug.
- A `*regexp.Regexp` is **safe for concurrent use** by many goroutines.
- Go's regexp is linear-time but **slower** than simple string functions. Prefer `strings.Contains`, `HasPrefix`, `Cut`, `Fields` when they do the job; they are often 10 to 100 times faster.
- Use the `[]byte` methods when your data is already bytes to avoid conversions.
- `re.Longest()` switches to leftmost-longest (POSIX) matching. `regexp.CompilePOSIX` compiles with POSIX ERE syntax and semantics.
- Since Go 1.24 `*Regexp` implements `encoding.TextAppender`, so it can be marshalled as its pattern text.

Do not use regular expressions to parse HTML, JSON, CSV or email addresses fully. Use `golang.org/x/net/html`, `encoding/json`, `encoding/csv` and `net/mail.ParseAddress`.

### 14.9 A practical example: parsing log lines

```go
package main

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

var logLine = regexp.MustCompile(
	`^(?P<ip>\S+) \S+ \S+ \[(?P<time>[^\]]+)\] "(?P<method>[A-Z]+) (?P<path>\S+) [^"]*" (?P<status>\d{3}) (?P<size>\d+|-)$`)

func main() {
	logs := `127.0.0.1 - - [14/Dec/2026:16:20:56 +0000] "GET /index.html HTTP/1.1" 200 5120
10.0.0.2 - bob [14/Dec/2026:16:21:03 +0000] "POST /api/login HTTP/1.1" 401 -
garbage line`

	status := logLine.SubexpIndex("status")
	path := logLine.SubexpIndex("path")
	sc := bufio.NewScanner(strings.NewReader(logs))
	for sc.Scan() {
		m := logLine.FindStringSubmatch(sc.Text())
		if m == nil {
			fmt.Println("skip:", sc.Text())
			continue
		}
		fmt.Println(m[status], m[path])
	}
}
```

Output:

```text
200 /index.html
401 /api/login
skip: garbage line
```

### 14.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `regexp.MustCompile` inside a function called often | Package-level variable |
| `MustCompile` on user input | `Compile` and handle the error |
| Pattern in a `"..."` string: `"\d+"` | Raw string: `` `\d+` `` |
| Unanchored validation pattern | `^...$` or `\A...\z` |
| `^a\|b$` expecting both anchors to apply to both | `^(?:a\|b)$` |
| `$1_suffix` in replacements | `${1}_suffix` |
| Expecting backreferences or lookarounds | Not in RE2; restructure, or post-process in Go code |
| Using regexp where `strings` works | `strings.Contains`/`Cut`/`Fields` |
| Concatenating user input into a pattern | `regexp.QuoteMeta` |

### 14.11 Practice

1. Write a validator for Go identifiers: a letter or `_`, then letters, digits or `_`, Unicode letters allowed.
2. Extract every `#hashtag` from a text, lower-cased and without duplicates.
3. Convert `snake_case_names` to `camelCase` with `ReplaceAllStringFunc`.
4. Parse `key="quoted value" other=plain` pairs into a map using named groups.
5. Benchmark `strings.Contains(s, "error")` against `regexp.MustCompile("error").MatchString(s)`.

---

## 15. text/template and html/template

Templates mix fixed text with **actions** in `{{ }}` that insert data. Go has two packages with the **same API**:

| Package | Output | Escaping |
| --- | --- | --- |
| `text/template` | any text: emails, config files, code generation, CLI output | none |
| `html/template` | HTML pages | automatic, **context-aware** escaping that prevents XSS |

Rule: **if the output is HTML, always use `html/template`.** Everything in 15.1 to 15.7 works identically in both.

### 15.1 Parse and execute

```go
package main

import (
	"os"
	"text/template"
)

type Order struct {
	Customer string
	Items    []Item
	Paid     bool
}

type Item struct {
	Name  string
	Price float64
	Qty   int
}

func (i Item) Total() float64 { return i.Price * float64(i.Qty) } // methods can be called

func main() {
	const src = `Hello {{.Customer}}!
{{range .Items}}- {{.Name}}: {{.Qty}} x {{printf "%.2f" .Price}} = {{printf "%.2f" .Total}}
{{end}}{{if .Paid}}Thank you for your payment.{{else}}Payment pending.{{end}}
`
	t := template.Must(template.New("order").Parse(src))

	order := Order{"Ana", []Item{{"Pen", 1.5, 4}, {"Book", 12.0, 1}}, false}
	if err := t.Execute(os.Stdout, order); err != nil {
		panic(err)
	}
}
```

Output:

```text
Hello Ana!
- Pen: 4 x 1.50 = 6.00
- Book: 1 x 12.00 = 12.00
Payment pending.
```

- `.` (dot) is the **current data**. At the top it is the value passed to `Execute`; inside `range` and `with` it changes.
- `.Field` reads a struct field, `.Method` calls a method (it may return `(value)` or `(value, error)`; an error stops execution), `.key` reads a map key.
- `template.Must` panics if parsing fails. Use it for templates known at compile time.

### 15.2 Actions reference

| Action | Meaning |
| --- | --- |
| `{{.}}` | print dot |
| `{{.A.B.C}}` | chained fields, methods, map keys |
| `{{/* comment */}}` | comment |
| `{{if X}} ... {{else if Y}} ... {{else}} ... {{end}}` | conditional. Empty values are false: `false`, `0`, nil, `""`, empty slice/map |
| `{{range X}} ... {{else}} ... {{end}}` | loop; `else` runs if `X` is empty |
| `{{range $i, $v := X}}` | loop with index/key and value variables |
| `{{range 5}}` (Go 1.22+) | loop over an integer |
| `{{range .Seq}}` (Go 1.24+) | loop over an iterator function (`iter.Seq`) |
| `{{break}}`, `{{continue}}` (Go 1.18+) | inside `range` |
| `{{with X}} ... {{else with Y}} ... {{else}} ... {{end}}` | set dot to `X` if not empty (`else with`: Go 1.23+) |
| `{{$x := V}}`, `{{$x = V}}` | declare / assign a variable |
| `{{define "name"}} ... {{end}}` | define a named template |
| `{{template "name" .}}` | execute a named template with data |
| `{{block "name" .}} default {{end}}` | define and execute, overridable |
| `{{- ` and ` -}}` | trim whitespace before / after the action |

### 15.3 Pipelines, functions and comparisons

A **pipeline** passes the result of one command as the **last argument** of the next, like a Unix pipe.

```go
package main

import (
	"os"
	"strings"
	"text/template"
)

func main() {
	funcs := template.FuncMap{
		"upper": strings.ToUpper,
		"join":  strings.Join,
		"add":   func(a, b int) int { return a + b },
	}
	const src = `{{"hello" | upper | printf "%s!"}}
{{len .Tags}} tags: {{join .Tags ", "}}
first: {{index .Tags 0}}, score of bo: {{index .Scores "bo"}}
{{if and (gt .Age 17) (ne .Country "XX")}}adult{{end}} {{if or .Admin (eq .Role "owner" "editor")}}can edit{{end}}
{{range $i, $t := .Tags}}{{if $i}}, {{end}}{{add $i 1}}={{$t}}{{end}}
{{slice "abcdef" 1 3}} {{not .Admin}} {{html "<b>"}} {{urlquery "a b&c"}} {{js "it's"}}
`
	t := template.Must(template.New("x").Funcs(funcs).Parse(src)) // Funcs BEFORE Parse
	t.Execute(os.Stdout, map[string]any{
		"Tags":    []string{"go", "web", "db"},
		"Scores":  map[string]int{"bo": 7},
		"Age":     30,
		"Country": "PT",
		"Admin":   false,
		"Role":    "editor",
	})
}
```

Output:

```text
HELLO!
3 tags: go, web, db
first: go, score of bo: 7
adult can edit
1=go, 2=web, 3=db
bc true &lt;b&gt; a+b%26c it\'s
```

Built-in functions:

| Function | Meaning |
| --- | --- |
| `and`, `or`, `not` | boolean logic; `and`/`or` stop early and return an argument |
| `eq`, `ne`, `lt`, `le`, `gt`, `ge` | comparisons; `eq a b c` means `a == b \|\| a == c` |
| `len`, `index`, `slice` | length, element by index/key, sub-slice |
| `print`, `printf`, `println` | `fmt.Sprint`, `Sprintf`, `Sprintln` |
| `html`, `js`, `urlquery` | escaping (in `html/template` you rarely need them) |
| `call` | call a function value: `{{call .Fn 1 2}}` |

**Edge cases:**

- `eq`/`lt` compare only basic types and fail at **execution time** on incompatible types (`{{lt .Age "x"}}` → error).
- `index` on a missing map key returns the zero value; on an out-of-range slice index it is an execution error.
- A function in a `FuncMap` must return one value, or a value and an `error`. Non-nil error stops execution.
- `Funcs` must be called **before** `Parse`; the parser needs to know the names.

### 15.4 Whitespace control

Every newline and space outside actions is copied to the output. `{{-` trims whitespace (including newlines) **before** the action and `-}}` trims **after**. The space between `-` and the action is required: `{{-3}}` is the number -3.

```go
package main

import (
	"os"
	"text/template"
)

func main() {
	loose := template.Must(template.New("a").Parse(`<ul>
{{range .}}
  <li>{{.}}</li>
{{end}}
</ul>
`))
	tight := template.Must(template.New("b").Parse(`<ul>
{{- range .}}
  <li>{{.}}</li>
{{- end}}
</ul>
`))
	loose.Execute(os.Stdout, []string{"a", "b"})
	tight.Execute(os.Stdout, []string{"a", "b"})
}
```

Output:

```text
<ul>

  <li>a</li>

  <li>b</li>

</ul>
<ul>
  <li>a</li>
  <li>b</li>
</ul>
```

### 15.5 Named templates, layouts and files

```go
package main

import (
	"os"
	"text/template"
)

const layout = `{{define "base"}}== {{block "title" .}}Default title{{end}} ==
{{template "content" .}}
-- footer --
{{end}}`

const page = `{{define "title"}}Profile of {{.Name}}{{end}}
{{define "content"}}Name: {{.Name}}
Langs: {{range .Langs}}[{{.}}]{{end}}{{end}}`

func main() {
	base := template.Must(template.New("layout").Parse(layout))

	// Clone the layout for each page so pages can redefine blocks independently
	profile := template.Must(template.Must(base.Clone()).Parse(page))
	profile.ExecuteTemplate(os.Stdout, "base", map[string]any{"Name": "Ana", "Langs": []string{"Go", "SQL"}})

	// a page that does not define "title" keeps the block's default
	other := template.Must(template.Must(base.Clone()).Parse(`{{define "content"}}Just content{{end}}`))
	other.ExecuteTemplate(os.Stdout, "base", nil)
}
```

Output:

```text
== Profile of Ana ==
Name: Ana
Langs: [Go][SQL]
-- footer --
== Default title ==
Just content
-- footer --
```

Loading templates from files:

| Function | Loads |
| --- | --- |
| `template.ParseFiles("a.tmpl", "b.tmpl")` | listed files; each file becomes a template named after its **base name** |
| `template.ParseGlob("templates/*.tmpl")` | files matching a pattern |
| `template.ParseFS(fsys, "templates/*.tmpl")` | from any `fs.FS`, typically `embed.FS` (see [section 7](#7-paths-and-iofs)) |

Edge case: two files with the same base name in different folders overwrite each other, since the template name is only the base name.

### 15.6 Missing keys and nil values

```go
package main

import (
	"fmt"
	"os"
	"text/template"
)

type User struct{ Name string }

func main() {
	data := map[string]any{"name": "Ana"}

	t := template.Must(template.New("a").Parse("[{{.name}}] [{{.missing}}]\n"))
	t.Execute(os.Stdout, data) // default: missing map key prints <no value>

	t = template.Must(template.New("b").Option("missingkey=zero").Parse("[{{.missing}}]\n"))
	t.Execute(os.Stdout, data) // zero value of the element type: nil for any, which still prints <no value>

	t = template.Must(template.New("c").Option("missingkey=error").Parse("[{{.missing}}]\n"))
	err := t.Execute(os.Stdout, data)
	fmt.Println("\nerror:", err)

	// fields of a struct are checked: an unknown field is always an error
	err = template.Must(template.New("d").Parse("{{.Email}}")).Execute(os.Stdout, User{"Bo"})
	fmt.Println("error:", err)

	// a nil pointer: use {{with}} to guard
	var u *User
	template.Must(template.New("e").Parse("{{with .}}{{.Name}}{{else}}anonymous{{end}}\n")).Execute(os.Stdout, u)
}
```

Output:

```text
[Ana] [<no value>]
[<no value>]
[
error: template: c:1:3: executing "c" at <.missing>: map has no entry for key "missing"
error: template: d:1:2: executing "d" at <.Email>: can't evaluate field Email in type main.User
anonymous
```

With `missingkey=zero` on a `map[string]string` you would get an empty string; for `map[string]any` the zero value is `nil`, which prints as `<no value>` again. `missingkey=error` is the only way to catch typos.

Note the `[` printed before the error: **execution writes output as it goes**, so a failure halfway leaves partial output. In a web handler, execute into a `bytes.Buffer` first, and only copy it to the response if there was no error.

### 15.7 Template data from methods, functions and iterators

```go
package main

import (
	"iter"
	"os"
	"text/template"
)

type Cart struct{ prices []float64 }

func (c Cart) Total() (float64, error) { // (value, error) methods are allowed
	sum := 0.0
	for _, p := range c.prices {
		sum += p
	}
	return sum, nil
}

func (c Cart) Items() iter.Seq[float64] { // Go 1.24+: range over iterators
	return func(yield func(float64) bool) {
		for _, p := range c.prices {
			if !yield(p) {
				return
			}
		}
	}
}

func main() {
	t := template.Must(template.New("c").Parse(
		`{{range .Items}}{{.}} {{end}}| total {{.Total}} | {{range $i := 3}}{{$i}}{{end}}` + "\n"))
	t.Execute(os.Stdout, Cart{[]float64{1.5, 2.5}})
}
```

Output:

```text
1.5 2.5 | total 4 | 012
```

### 15.8 `html/template`: contextual auto-escaping

`html/template` understands HTML, CSS, JavaScript and URLs. It escapes each value **according to where it appears**, so data can never break out of its context and inject code (Cross-Site Scripting, XSS).

```go
package main

import (
	"html/template"
	"os"
)

func main() {
	const page = `<p title="{{.}}">{{.}}</p>
<a href="/search?q={{.}}">search</a>
<a href="{{.}}">link</a>
<script>var data = {{.}};</script>
`
	t := template.Must(template.New("p").Parse(page))
	t.Execute(os.Stdout, `"><script>alert('x')</script>`)
	t.Execute(os.Stdout, "javascript:alert(1)")
}
```

Output:

```text
<p title="&#34;&gt;&lt;script&gt;alert(&#39;x&#39;)&lt;/script&gt;">&#34;&gt;&lt;script&gt;alert(&#39;x&#39;)&lt;/script&gt;</p>
<a href="/search?q=%22%3e%3cscript%3ealert%28%27x%27%29%3c%2fscript%3e">search</a>
<a href="%22%3e%3cscript%3ealert%28%27x%27%29%3c/script%3e">link</a>
<script>var data = "\"\u003e\u003cscript\u003ealert('x')\u003c/script\u003e";</script>
<p title="javascript:alert(1)">javascript:alert(1)</p>
<a href="/search?q=javascript%3aalert%281%29">search</a>
<a href="#ZgotmplZ">link</a>
<script>var data = "javascript:alert(1)";</script>
```

The same value was escaped differently in each context: HTML entities in text and attributes, percent-encoding in the query string, a JSON-style string literal in JavaScript. The `javascript:` URL was replaced with `#ZgotmplZ`, a marker meaning "an unsafe value was blocked here".

What `html/template` escapes automatically:

| Context | Example position | Escaping |
| --- | --- | --- |
| HTML text | `<p>{{.}}</p>` | `<` → `&lt;`, `&` → `&amp;` ... |
| Attribute | `title="{{.}}"` | HTML attribute escaping |
| URL | `href="{{.}}"` | unsafe schemes blocked; normalized |
| URL query | `?q={{.}}` | percent-encoding |
| JavaScript | `<script>x = {{.}}</script>` | JSON encoding of the value |
| CSS | `style="color: {{.}}"` | unsafe values blocked |

#### Trusted content types

When you **know** a value is safe (for example HTML you generated yourself, or sanitized Markdown output), wrap it in a typed string to tell the escaper not to escape it:

| Type | Context |
| --- | --- |
| `template.HTML` | HTML fragment |
| `template.HTMLAttr` | attribute name=value |
| `template.URL` | URL |
| `template.JS` | JavaScript expression |
| `template.CSS` | CSS |
| `template.Srcset` | `srcset` attribute |

```go
package main

import (
	"html/template"
	"os"
)

func main() {
	t := template.Must(template.New("x").Parse("<div>{{.Safe}}</div><div>{{.Unsafe}}</div>\n"))
	t.Execute(os.Stdout, map[string]any{
		"Safe":   template.HTML("<b>trusted</b>"),
		"Unsafe": "<b>user text</b>",
	})
}
```

Output:

```text
<div><b>trusted</b></div><div>&lt;b&gt;user text&lt;/b&gt;</div>
```

**Never wrap user input in `template.HTML`.** It switches off the protection entirely for that value. Converting user input to these types is how XSS bugs get into Go programs.

#### `html/template` rules and edge cases

- Templates are escaped when first executed; after that you cannot add more templates with `Parse` (clone first).
- The template's own text is trusted. Only data (`{{...}}`) is escaped.
- Do not build template **source** from user input; that is template injection.
- Writing `{{.}}` inside a `<script>` block produces a JavaScript value; do not add your own quotes around it (`"{{.}}"` inside JS gives a double-quoted string inside a string).
- `text/template` and `html/template` types are different. Do not mix `text/template.FuncMap` into an `html/template` (it compiles, since both are `map[string]any`, but import the right package to avoid confusion).

### 15.9 Common mistakes

| Mistake | Fix |
| --- | --- |
| `text/template` for HTML | `html/template` |
| `template.HTML(userInput)` | Never; sanitize first, or let it escape |
| Calling `Funcs` after `Parse` | `New(...).Funcs(...).Parse(...)` |
| Executing straight into `http.ResponseWriter` | Execute into a buffer, then write |
| Parsing templates on every request | Parse once at startup |
| Unexpected blank lines in output | `{{-` and `-}}` |
| `{{-3}}` meant as trim | Needs a space: `{{- 3}}` |
| Silent `<no value>` in output | `Option("missingkey=error")` |
| Lowercase struct fields not visible | Only exported fields and methods are accessible |

### 15.10 Practice

1. Generate a Go source file with `text/template` from a list of constant names and values, then run `go/format` on the result.
2. Build an HTML page with a layout, a `title` block and two pages using `Clone`.
3. Add a `FuncMap` with `formatDate` (time to `2006-01-02`) and `plural` (`1 item`, `2 items`).
4. Show what `html/template` produces for a user name `</title><script>alert(1)</script>` in a `<title>` and in an `onclick` attribute.
5. Write an email template with `text/template` that lists overdue invoices and prints `Nothing overdue` when the list is empty (`range ... else`).

---

## 16. log/slog

Go has two logging packages in the standard library:

| Package | Since | Style |
| --- | --- | --- |
| `log` | Go 1.0 | plain text lines with a timestamp: `2026/12/14 16:20:56 user logged in` |
| `log/slog` | Go 1.21 | **structured** logs: a message plus key-value attributes, as text or JSON, with levels |

Structured logs can be searched and aggregated by tools (Loki, Elasticsearch, Datadog, CloudWatch): "all errors where `user_id=42`" is a query instead of a regular expression. Use `slog` for services; `log` is fine for small tools.

### 16.1 The classic `log` package in two minutes

```go
package main

import (
	"log"
	"os"
)

func main() {
	log.SetOutput(os.Stdout) // default is stderr
	log.SetFlags(0)          // no timestamp, so the output is stable here
	log.Println("plain message")

	log.SetPrefix("[app] ")
	log.SetFlags(log.Lmsgprefix | log.Lshortfile)
	log.Printf("with %s", "file and line")

	l := log.New(os.Stdout, "db: ", 0) // an independent logger
	l.Println("connected")

	// log.Fatal* = print + os.Exit(1): deferred functions do NOT run
	// log.Panic* = print + panic: deferred functions DO run
}
```

Output:

```text
plain message
main.go:15: [app] with file and line
db: connected
```

Flags: `Ldate`, `Ltime`, `Lmicroseconds`, `Llongfile`, `Lshortfile`, `LUTC`, `Lmsgprefix`, `LstdFlags` (= `Ldate|Ltime`, the default). A `*log.Logger` is safe for concurrent use.

### 16.2 slog basics

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	// a handler decides the format and destination; Options set the minimum level
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{} // drop the time so the output here is stable
			}
			return a
		},
	}))

	logger.Debug("cache miss", "key", "user:42")
	logger.Info("user logged in", "user_id", 42, "admin", false)
	logger.Warn("slow query", "ms", 812.5, "table", "orders")
	logger.Error("payment failed", "err", os.ErrDeadlineExceeded, "amount", 19.99)
	logger.Info("message with spaces and \"quotes\"", "path", "/a b")
}
```

Output:

```text
level=DEBUG msg="cache miss" key=user:42
level=INFO msg="user logged in" user_id=42 admin=false
level=WARN msg="slow query" ms=812.5 table=orders
level=ERROR msg="payment failed" err="i/o timeout" amount=19.99
level=INFO msg="message with spaces and \"quotes\"" path="/a b"
```

Each call takes a **message** and then **alternating keys and values**. The `TextHandler` writes `key=value` pairs (logfmt style) and quotes values when needed.

### 16.3 JSON output, levels and the default logger

```go
package main

import (
	"log"
	"log/slog"
	"os"
)

func main() {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo, // Debug is dropped
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
	logger := slog.New(h)
	logger.Debug("not shown")
	logger.Info("order created", "id", "o-1", "items", []string{"pen", "ink"}, "total", 12.5)

	// make it the process-wide default: slog.Info and even log.Print now use it
	slog.SetDefault(logger)
	slog.Info("via slog.Info")
	log.Print("via the old log package")
}
```

Output:

```text
{"level":"INFO","msg":"order created","id":"o-1","items":["pen","ink"],"total":12.5}
{"level":"INFO","msg":"via slog.Info"}
{"level":"INFO","msg":"via the old log package"}
```

Levels are integers, so you can define your own between the standard ones:

| Level | Value |
| --- | --- |
| `slog.LevelDebug` | -4 |
| `slog.LevelInfo` | 0 |
| `slog.LevelWarn` | 4 |
| `slog.LevelError` | 8 |
| custom, e.g. `slog.Level(12)` | prints as `ERROR+4` |

Before `SetDefault`, the default slog logger writes through the `log` package, so `slog.Info("x")` looks like `2026/12/14 16:20:56 INFO x`.

### 16.4 Attributes: typed, grouped and reused

The alternating `"key", value` style is convenient, but easy to get wrong. `slog.Attr` constructors are typed and faster.

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(g) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}))

	logger.Info("request",
		slog.String("method", "GET"),
		slog.Int("status", 200),
		slog.Duration("latency", 1500*time.Microsecond),
		slog.Group("user", slog.Int("id", 42), slog.String("role", "admin")),
	)

	// GroupAttrs (Go 1.25+): a group from Attrs only, more efficient
	logger.Info("db", slog.GroupAttrs("conn", slog.String("host", "db1"), slog.Int("pool", 10)))

	// LogAttrs: the fastest form, accepts only Attrs
	logger.LogAttrs(context.Background(), slog.LevelWarn, "disk", slog.Float64("free_pct", 4.5))

	// a missing value: the key becomes !BADKEY
	logger.Info("oops", "lonely")
}
```

Output:

```text
{"level":"INFO","msg":"request","method":"GET","status":200,"latency":1500000,"user":{"id":42,"role":"admin"}}
{"level":"INFO","msg":"db","conn":{"host":"db1","pool":10}}
{"level":"WARN","msg":"disk","free_pct":4.5}
{"level":"INFO","msg":"oops","!BADKEY":"lonely"}
```

The JSON handler writes a `time.Duration` as integer nanoseconds (`1500000`); the text handler writes `1.5ms`. If your log platform needs another unit, convert it in `ReplaceAttr`.

The `!BADKEY` line shows the cost of the key-value style: an odd number of arguments is not a compile error. `go vet` has a `slog` check that catches most of these; run it (it runs as part of `go test`).

### 16.5 Child loggers: `With` and `WithGroup`

`logger.With(attrs...)` returns a new logger that adds those attributes to **every** record. Create one per request, per job or per component. The attributes are formatted once, which also makes it fast.

```go
package main

import (
	"log/slog"
	"os"
)

func handle(logger *slog.Logger, requestID string) {
	log := logger.With("request_id", requestID) // added to every line below
	log.Info("start")
	log.Info("done", "rows", 3)
}

func main() {
	opts := &slog.HandlerOptions{ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey && len(g) == 0 {
			return slog.Attr{}
		}
		return a
	}}
	base := slog.New(slog.NewTextHandler(os.Stdout, opts)).With("service", "api")
	handle(base, "r-1")

	// WithGroup: all following attributes are nested under a group name
	db := base.WithGroup("db")
	db.Info("query", "table", "users", "ms", 3)

	j := slog.New(slog.NewJSONHandler(os.Stdout, opts)).With("service", "api").WithGroup("db")
	j.Info("query", "table", "users", "ms", 3)
}
```

Output:

```text
level=INFO msg=start service=api request_id=r-1
level=INFO msg=done service=api request_id=r-1 rows=3
level=INFO msg=query service=api db.table=users db.ms=3
{"level":"INFO","msg":"query","service":"api","db":{"table":"users","ms":3}}
```

### 16.6 Changing the level at run time: `LevelVar`

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	var level slog.LevelVar // zero value: Info; safe for concurrent use
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &level,
		ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	logger.Debug("hidden")
	level.Set(slog.LevelDebug) // e.g. from an admin endpoint or a signal handler
	logger.Debug("now visible")

	var l slog.Level
	l.UnmarshalText([]byte("warn")) // parse levels from config or env vars
	level.Set(l)
	logger.Info("hidden again")
	logger.Warn("shown", "current_level", level.Level())
}
```

Output:

```text
level=DEBUG msg="now visible"
level=WARN msg=shown current_level=WARN
```

### 16.7 `ReplaceAttr`: rename, redact and reformat

`ReplaceAttr` is called for every attribute (including the built-in `time`, `level`, `msg`, `source`). Return a modified attribute, or the empty `slog.Attr{}` to drop it.

```go
package main

import (
	"log/slog"
	"os"
	"strings"
)

func main() {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch {
			case a.Key == slog.TimeKey && len(groups) == 0:
				return slog.Attr{}
			case a.Key == slog.MessageKey:
				a.Key = "message" // rename for your log platform
			case a.Key == slog.LevelKey:
				a.Value = slog.StringValue(strings.ToLower(a.Value.String()))
			case a.Key == "password" || a.Key == "token":
				a.Value = slog.StringValue("[REDACTED]")
			}
			return a
		},
	})
	slog.New(h).Info("login", "user", "ana", "password", "hunter2")
}
```

Output:

```text
{"level":"info","message":"login","user":"ana","password":"[REDACTED]"}
```

### 16.8 `LogValuer`: types that control how they are logged

A type with a `LogValue() slog.Value` method decides its own log representation. Use it to hide secrets everywhere at once, or to log a large struct as a small group.

```go
package main

import (
	"log/slog"
	"os"
)

type User struct {
	ID       int
	Email    string
	Password string
}

func (u User) LogValue() slog.Value {
	return slog.GroupValue(slog.Int("id", u.ID), slog.String("email", u.Email)) // no password
}

type Token string

func (Token) LogValue() slog.Value { return slog.StringValue("***") }

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("signup", "user", User{7, "ana@example.com", "secret"}, "token", Token("abc"))
}
```

Output:

```text
level=INFO msg=signup user.id=7 user.email=ana@example.com token=***
```

`LogValue` is called lazily, only if the record is actually going to be written, so it is also a good place for expensive formatting.

### 16.9 Source locations, context and multiple handlers

- `HandlerOptions{AddSource: true}` adds `source=file.go:42` (the caller). Since Go 1.25, `Record.Source()` gives custom handlers the same information.
- Every method has a `...Context` variant (`InfoContext(ctx, ...)`). The built-in handlers ignore the context, but custom handlers can read values from it, such as a trace ID, so pass it when you have one.
- `slog.DiscardHandler` (Go 1.24+) throws everything away; use it in tests and benchmarks.
- `slog.NewMultiHandler(h1, h2, ...)` (Go 1.26+) sends each record to several handlers, for example JSON to a file and text to the console, each with its own level.

```go
package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	noTime := func(g []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	var file bytes.Buffer // stands in for a log file

	console := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn, ReplaceAttr: noTime})
	jsonFile := slog.NewJSONHandler(&file, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: noTime})
	logger := slog.New(slog.NewMultiHandler(console, jsonFile)) // Go 1.26+

	logger.Debug("debug detail")
	logger.Warn("disk almost full", "pct", 93)

	fmt.Print("file got:\n", file.String())

	quiet := slog.New(slog.DiscardHandler) // Go 1.24+
	quiet.Error("nobody sees this")
}
```

Output:

```text
level=WARN msg="disk almost full" pct=93
file got:
{"level":"DEBUG","msg":"debug detail"}
{"level":"WARN","msg":"disk almost full","pct":93}
```

### 16.10 Writing a custom handler

A handler implements four methods:

```go
type Handler interface {
	Enabled(context.Context, slog.Level) bool
	Handle(context.Context, slog.Record) error
	WithAttrs(attrs []slog.Attr) slog.Handler
	WithGroup(name string) slog.Handler
}
```

The most common custom handler is a **wrapper** that adds something from the context and delegates the rest:

```go
package main

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{}

// TraceHandler adds trace_id from the context to every record.
type TraceHandler struct{ slog.Handler }

func (h TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		r.AddAttrs(slog.String("trace_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs and WithGroup must return a wrapped handler too, or the wrapper is lost.
func (h TraceHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return TraceHandler{h.Handler.WithAttrs(as)}
}
func (h TraceHandler) WithGroup(name string) slog.Handler {
	return TraceHandler{h.Handler.WithGroup(name)}
}

func main() {
	base := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}})
	logger := slog.New(TraceHandler{base}).With("svc", "api")

	ctx := context.WithValue(context.Background(), ctxKey{}, "abc123")
	logger.InfoContext(ctx, "handled")
	logger.Info("no context, no trace id")
}
```

Output:

```text
level=INFO msg=handled svc=api trace_id=abc123
level=INFO msg="no context, no trace id" svc=api
```

Writing a handler from scratch (one that formats records itself) is harder; read the "guide to writing slog handlers" in the Go repository (`golang.org/x/example/slog-handler-guide`) and test it with `testing/slogtest`.

### 16.11 Performance tips

- If a level is disabled, slog returns early, but the **arguments are still evaluated**. Avoid `logger.Debug("x", "dump", expensive())`. Check `logger.Enabled(ctx, slog.LevelDebug)` first, or use a `LogValuer`.
- `LogAttrs` with typed attrs avoids allocations from the `...any` form.
- Use `With` for attributes shared by many records; they are pre-formatted once.
- The JSON and text handlers are safe for concurrent use and do one `Write` per record.

### 16.12 Common mistakes

| Mistake | Fix |
| --- | --- |
| Odd number of key/value arguments (`!BADKEY`) | Typed attrs (`slog.Int(...)`), and run `go vet` |
| Formatting values into the message: `Info(fmt.Sprintf("user %d", id))` | Keep the message constant: `Info("user", "id", id)` |
| Logging secrets | `LogValuer` on the type, or `ReplaceAttr` redaction |
| `log.Fatal` in library code | Return errors; only `main` decides to exit |
| A wrapper handler not wrapping in `WithAttrs`/`WithGroup` | Return a wrapped handler from both |
| Inconsistent key names (`userId`, `user_id`, `uid`) | Define key constants and stick to one style |
| Expensive arguments to disabled Debug logs | `Enabled` check or `LogValuer` |

### 16.13 Practice

1. Configure a JSON logger whose level comes from the `LOG_LEVEL` environment variable (`debug`, `info`, `warn`, `error`).
2. Write HTTP middleware that logs method, path, status and latency with a per-request logger carrying a `request_id`.
3. Implement `LogValue` for a `CreditCard` type that logs only the last 4 digits.
4. Log to the console at Warn and to a file at Debug with `NewMultiHandler`.
5. Use `testing/slogtest` to test a small handler you write that prints `LEVEL msg k=v` lines.

---

## 17. flag

Package `flag` parses command-line options such as `-port=8080 -verbose`. It is small and covers most CLI tools. (For large CLIs with nested commands, shell completion and POSIX-style `--long`/`-s` short flags, the community uses `github.com/spf13/cobra` or similar, but many of those tools still start with `flag`.)

All examples below use a `flag.FlagSet` with an explicit argument list, so you can run them without typing arguments. In a real program you use the package-level functions and `flag.Parse()`, which reads `os.Args[1:]`.

### 17.1 Defining and parsing flags

```go
package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)

	// each function returns a POINTER that is filled in by Parse
	port := fs.Int("port", 8080, "port to listen on")
	host := fs.String("host", "localhost", "interface to bind")
	verbose := fs.Bool("v", false, "verbose logging")
	timeout := fs.Duration("timeout", 30*time.Second, "request timeout")

	// the Var forms write into a variable you own
	var workers uint
	fs.UintVar(&workers, "workers", 4, "number of workers")

	err := fs.Parse([]string{"-port=9000", "--host", "0.0.0.0", "-v", "-timeout", "1m30s", "file1.txt", "file2.txt"})
	fmt.Println("err:", err)
	fmt.Println(*port, *host, *verbose, *timeout, workers)
	fmt.Println("rest:", fs.Args(), fs.NArg(), fs.Arg(0))
	fmt.Println("flags set:", fs.NFlag())
}
```

Output:

```text
err: <nil>
9000 0.0.0.0 true 1m30s 4
rest: [file1.txt file2.txt] 2 file1.txt
flags set: 4
```

In a real `main`:

```go
var port = flag.Int("port", 8080, "port to listen on")

func main() {
	flag.Parse() // must be called before reading the flags
	fmt.Println(*port, flag.Args())
}
```

Available types: `Bool`, `Int`, `Int64`, `Uint`, `Uint64`, `Float64`, `String`, `Duration`, plus `Func`, `BoolFunc`, `TextVar` and `Var` for custom types (17.4).

### 17.2 Syntax rules and edge cases

| Command line | Meaning |
| --- | --- |
| `-port=9000`, `-port 9000` | set the flag (`--port` works the same: one or two dashes) |
| `-v` | a boolean flag set to `true` |
| `-v=false` | a boolean flag set to `false`. **`-v false` does NOT work**: `false` becomes a positional argument |
| `--` | ends flag parsing: everything after is positional |
| first non-flag argument | ends flag parsing: **flags after it are NOT parsed** |
| `-h`, `-help` | prints usage; `Parse` returns `flag.ErrHelp` |
| unknown flag | error: `flag provided but not defined: -x` |
| a flag given twice | the last one wins (or your `Set` is called twice for custom flags) |

```go
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func parse(args ...string) {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // silence the usage text for this demo
	v := fs.Bool("v", false, "verbose")
	n := fs.Int("n", 1, "count")
	err := fs.Parse(args)
	fmt.Printf("%-26s v=%-5v n=%d rest=%q err=%v help=%v\n", fmt.Sprintf("%q", args), *v, *n, fs.Args(), err, errors.Is(err, flag.ErrHelp))
}

func main() {
	parse("-v", "false") // "false" is positional!
	parse("-v=false")
	parse("file.txt", "-n", "5") // stops at the first positional argument
	parse("-n", "5", "--", "-v") // -- ends flags
	parse("-n", "five")
	parse("-x")
	parse("-h")
	parse("-n=2", "-n=3")
}
```

Output:

```text
["-v" "false"]             v=true  n=1 rest=["false"] err=<nil> help=false
["-v=false"]               v=false n=1 rest=[] err=<nil> help=false
["file.txt" "-n" "5"]      v=false n=1 rest=["file.txt" "-n" "5"] err=<nil> help=false
["-n" "5" "--" "-v"]       v=false n=5 rest=["-v"] err=<nil> help=false
["-n" "five"]              v=false n=0 rest=[] err=invalid value "five" for flag -n: parse error help=false
["-x"]                     v=false n=1 rest=[] err=flag provided but not defined: -x help=false
["-h"]                     v=false n=1 rest=[] err=flag: help requested help=true
["-n=2" "-n=3"]            v=false n=3 rest=[] err=<nil> help=false
```

After a failed parse (`-n five`) the flag's value is not reliable: here it was reset to `0`, not left at its default. Stop on any `Parse` error.

The "flags must come before positional arguments" rule surprises people coming from GNU tools, where `ls dir -l` works. With `flag`, `mytool file.txt -v` treats `-v` as a file name.

### 17.3 Usage and help text

`flag.PrintDefaults` prints every flag with its type and default. Customise the whole help text by assigning `flag.Usage` (or `fs.Usage`).

```go
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	fs := flag.NewFlagSet("resize", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)                      // usage goes to stderr by default
	fs.Int("width", 800, "target `pixels` wide") // backquoted word becomes the value name
	fs.String("format", "png", "output format: png or jpeg")
	fs.Bool("force", false, "overwrite existing files")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: %s [flags] <image>...\n\nFlags:\n", fs.Name())
		fs.PrintDefaults()
	}
	fs.Parse([]string{"-help"})
}
```

Output:

```text
Usage: resize [flags] <image>...

Flags:
  -force
    	overwrite existing files
  -format string
    	output format: png or jpeg (default "png")
  -width pixels
    	target pixels wide (default 800)
```

Note the details: default values are shown only when they are not the zero value (no "(default false)" for `-force`), and a word in backquotes in the usage string (`` `pixels` ``) replaces the type name.

### 17.4 Custom flag types

Four ways to accept something other than the built-in types:

| API | Since | Use for |
| --- | --- | --- |
| `fs.Func(name, usage, func(string) error)` | 1.16 | quick custom parsing with a closure |
| `fs.BoolFunc(name, usage, func(string) error)` | 1.21 | a flag with no value that triggers an action |
| `fs.TextVar(p, name, default, usage)` | 1.19 | any type implementing `encoding.TextUnmarshaler` (`net/netip.Addr`, `slog.Level`, `big.Int`, ...) |
| `fs.Var(value, name, usage)` | 1.0 | your own `flag.Value` (`String()` + `Set(string)`); repeatable flags |

```go
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
)

// stringList collects repeated flags: -tag a -tag b
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	fs := flag.NewFlagSet("app", flag.ContinueOnError)

	var tags stringList
	fs.Var(&tags, "tag", "a tag (repeatable)")

	var mode string
	fs.Func("mode", "dev or prod", func(s string) error {
		if s != "dev" && s != "prod" {
			return fmt.Errorf("must be dev or prod")
		}
		mode = s
		return nil
	})

	var level slog.Level
	fs.TextVar(&level, "log-level", slog.LevelInfo, "log level")

	var addr netip.Addr
	fs.TextVar(&addr, "bind", netip.MustParseAddr("127.0.0.1"), "IP to bind")

	fs.BoolFunc("version", "print version", func(string) error {
		fmt.Println("app v1.2.3")
		return nil
	})

	err := fs.Parse([]string{"-tag", "a", "-tag=b", "-mode", "prod", "-log-level", "debug", "-bind", "::1", "-version"})
	fmt.Println(tags, mode, level, addr, err)

	err = flag.NewFlagSet("x", flag.ContinueOnError).Parse(nil) // nothing: fine
	fmt.Println(err)
}
```

Output:

```text
app v1.2.3
[a b] prod DEBUG ::1 <nil>
<nil>
```

When a custom `Set` or `Func` returns an error, `Parse` reports it as `invalid value "..." for flag -name: <your error>`.

### 17.5 Subcommands with `FlagSet`

Tools like `git` or `go` have subcommands (`go build`, `go test`), each with its own flags. Create one `FlagSet` per subcommand and dispatch on the first argument.

```go
package main

import (
	"flag"
	"fmt"
	"os"
)

func run(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: todo <add|list> [flags]")
	}
	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("add", flag.ContinueOnError)
		prio := fs.Int("p", 0, "priority")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		fmt.Printf("add %q with priority %d\n", fs.Arg(0), *prio)
	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		all := fs.Bool("all", false, "include done items")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		fmt.Println("list, all =", *all)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}

func main() {
	for _, args := range [][]string{{"add", "-p", "2", "buy milk"}, {"list", "-all"}, {"remove"}} {
		if err := run(args); err != nil {
			fmt.Fprintln(os.Stdout, "error:", err)
		}
	}
	// real program: if err := run(os.Args[1:]); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
}
```

Output:

```text
add "buy milk" with priority 2
list, all = true
error: unknown command "remove"
```

Error handling modes for `NewFlagSet`:

| Mode | On a parse error |
| --- | --- |
| `flag.ContinueOnError` | `Parse` returns the error (use in tests and subcommands) |
| `flag.ExitOnError` | prints usage and calls `os.Exit(2)` (`-h` exits with `0`). The global `flag.CommandLine` uses this. |
| `flag.PanicOnError` | panics |

### 17.6 Inspecting flags, defaults from environment, and testing

```go
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	os.Setenv("APP_PORT", "7000")

	fs := flag.NewFlagSet("app", flag.ContinueOnError)
	port := fs.Int("port", 8080, "port (env APP_PORT)")
	debug := fs.Bool("debug", false, "debug mode")
	fs.Parse([]string{"-debug"})

	// which flags were explicitly set?
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	// environment variable as a fallback when the flag was not given
	if !set["port"] {
		if v, ok := os.LookupEnv("APP_PORT"); ok {
			fs.Set("port", v) // goes through the same parsing and validation
		}
	}
	fmt.Println(*port, *debug, set)

	fs.VisitAll(func(f *flag.Flag) { // all flags, set or not
		fmt.Printf("  -%s = %s (default %s)\n", f.Name, f.Value, f.DefValue)
	})
	fmt.Println(fs.Lookup("port").Usage, fs.Lookup("nope") == nil)
}
```

Output:

```text
7000 true map[debug:true]
  -debug = true (default false)
  -port = 7000 (default 8080)
port (env APP_PORT) true
```

Precedence most tools use: **command-line flag > environment variable > config file > default.**

For tests, never parse the global `flag.CommandLine` (the `testing` package registers its own flags there). Put parsing in a function that takes `args []string` and builds its own `FlagSet`, as in 17.5.

### 17.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| Reading flag values before `flag.Parse()` | You get the defaults; call `Parse` first in `main` |
| Forgetting `*` on the returned pointer | `*port`, not `port` |
| `-verbose false` | `-verbose=false` |
| Flags after positional arguments | Put flags first, or parse remaining args again |
| Calling `flag.Parse()` in `init()` or in a library | Only in `main` |
| Defining the same flag name twice | Panics: "flag redefined" |
| `ExitOnError` in tests | `ContinueOnError` and check the error |

### 17.8 Practice

1. Write `wc` with flags `-l`, `-w`, `-c` (any combination) and files as positional arguments, reading stdin when there are none.
2. Add a repeatable `-H "Key: Value"` header flag (like `curl`) using `flag.Var`, storing into an `http.Header`.
3. Build a `kv` tool with subcommands `get <key>`, `set <key> <value> [-ttl 1h]` and `del <key>`.
4. Make every flag fall back to an environment variable `APP_<NAME>` (upper case, `-` replaced by `_`) using `VisitAll`.
5. Test your CLI's `run(args []string, stdout io.Writer) error` function with table-driven tests.

---

## 18. os/exec and signals

`os/exec` runs other programs. `os/signal` lets your program react to signals from the operating system, such as Ctrl+C or a `docker stop`. Together they cover how a Go program interacts with other processes. The examples use standard Unix commands (`echo`, `sh`, `cat`, `sleep`); on Windows, substitute equivalents.

### 18.1 Running a command

```go
package main

import (
	"fmt"
	"os/exec"
)

func main() {
	// Output: run, wait, return stdout
	out, err := exec.Command("echo", "hello", "from", "echo").Output()
	fmt.Printf("%q %v\n", out, err)

	// CombinedOutput: stdout and stderr together (handy for error messages)
	out, err = exec.Command("sh", "-c", "echo to-stdout; echo to-stderr >&2").CombinedOutput()
	fmt.Printf("%q %v\n", out, err)

	// Run: just run and wait; output goes nowhere unless you set Stdout/Stderr
	err = exec.Command("true").Run()
	fmt.Println(err)
}
```

Output:

```text
"hello from echo\n" <nil>
"to-stdout\nto-stderr\n" <nil>
<nil>
```

| Method | Starts | Waits | Returns |
| --- | --- | --- | --- |
| `cmd.Run()` | yes | yes | error |
| `cmd.Output()` | yes | yes | stdout, error (stderr captured into `ExitError.Stderr`) |
| `cmd.CombinedOutput()` | yes | yes | stdout+stderr, error |
| `cmd.Start()` | yes | **no** | error; call `cmd.Wait()` later |

A `Cmd` can be run **only once**. Create a new one for each run.

### 18.2 No shell: arguments are passed as-is

`exec.Command(name, args...)` runs the program **directly**, not through a shell. There is no globbing (`*.txt`), no pipes (`|`), no variables (`$HOME`), no quoting rules. Each argument is passed exactly as given. This is a **security feature**: user input in an argument cannot inject commands.

```go
package main

import (
	"fmt"
	"os/exec"
)

func main() {
	userInput := "world; rm -rf /"

	// SAFE: the whole string is one argument to echo
	out, _ := exec.Command("echo", "hello", userInput).Output()
	fmt.Printf("%s", out)

	// NO globbing or variables without a shell
	out, _ = exec.Command("echo", "*.go", "$HOME").Output()
	fmt.Printf("%s", out)

	// if you really need shell features, call the shell explicitly,
	// and NEVER put untrusted input into the script string.
	out, _ = exec.Command("sh", "-c", `printf "%s\n" a b c | sort -r | head -n 2`).Output()
	fmt.Printf("%s", out)

	// pass data to a shell script as ARGUMENTS ($1, $2), not by concatenation
	out, _ = exec.Command("sh", "-c", `echo "got: $1"`, "sh", userInput).Output()
	fmt.Printf("%s", out)
}
```

Output:

```text
hello world; rm -rf /
*.go $HOME
c
b
got: world; rm -rf /
```

In `sh -c script arg0 arg1`, the word after the script becomes `$0` and the next ones `$1`, `$2`. Passing user data this way is safe; building the script with `fmt.Sprintf` is a command-injection vulnerability.

### 18.3 Exit codes and errors

```go
package main

import (
	"errors"
	"fmt"
	"os/exec"
)

func main() {
	err := exec.Command("sh", "-c", "echo oops >&2; exit 3").Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		fmt.Println("exit code:", exitErr.ExitCode(), "| err:", err)
	}

	// Output() captures stderr into ExitError.Stderr
	_, err = exec.Command("sh", "-c", "echo details >&2; exit 1").Output()
	if errors.As(err, &exitErr) {
		fmt.Printf("stderr: %q\n", exitErr.Stderr)
	}

	// program not found: a different error, not an ExitError
	err = exec.Command("definitely-not-a-program").Run()
	fmt.Println(err, errors.Is(err, exec.ErrNotFound))

	path, err := exec.LookPath("sh")
	fmt.Println(path != "", err)
}
```

Output:

```text
exit code: 3 | err: exit status 3
stderr: "details\n"
exec: "definitely-not-a-program": executable file not found in $PATH true
true <nil>
```

| Situation | Error |
| --- | --- |
| Program exited with non-zero status | `*exec.ExitError` (has `ExitCode()`, `Stderr` when using `Output`) |
| Program not found in `PATH` | `*exec.Error` wrapping `exec.ErrNotFound` |
| Program found only in the current directory via a relative `PATH` entry | `exec.ErrDot` (Go 1.19+: Go refuses to run it, for security) |
| Killed by a signal | `*exec.ExitError` with `ExitCode() == -1` |

### 18.4 Input, output, working directory and environment

```go
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	cmd := exec.Command("sh", "-c", `tr a-z A-Z; echo "dir=$PWD greeting=$GREETING"`)
	cmd.Stdin = strings.NewReader("hello stdin\n") // any io.Reader
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout // any io.Writer
	cmd.Stderr = &stderr
	cmd.Dir = "/"                                             // working directory of the child
	cmd.Env = append(os.Environ(), "GREETING=hi from parent") // nil Env = inherit everything

	err := cmd.Run()
	fmt.Print(stdout.String())
	fmt.Println(err, stderr.Len())

	// connect directly to this process's terminal
	c := exec.Command("echo", "straight to my stdout")
	c.Stdout = os.Stdout
	c.Run()
}
```

Output:

```text
HELLO STDIN
dir=/ greeting=hi from parent
<nil> 0
straight to my stdout
```

- `cmd.Env = nil` (the default) inherits the parent's environment. Setting it to a slice replaces the environment **entirely**, so start from `os.Environ()` to add a variable.
- If the same key appears twice in `Env`, the **last** one wins.
- If `Stdout`/`Stderr` are `nil`, the output is discarded (connected to the null device).

### 18.5 Streaming output with pipes

`StdoutPipe` gives you an `io.ReadCloser` to read the output while the program runs, for long-running commands or huge output.

```go
package main

import (
	"bufio"
	"fmt"
	"os/exec"
)

func main() {
	cmd := exec.Command("sh", "-c", "for i in 1 2 3; do echo line $i; done")
	stdout, err := cmd.StdoutPipe() // must be called BEFORE Start
	if err != nil {
		panic(err)
	}
	if err := cmd.Start(); err != nil {
		panic(err)
	}

	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		fmt.Println("got:", sc.Text())
	}
	// read ALL output first, THEN Wait: Wait closes the pipe
	fmt.Println("wait:", cmd.Wait())
}
```

Output:

```text
got: line 1
got: line 2
got: line 3
wait: <nil>
```

The order matters: calling `Wait` before you finish reading closes the pipe and you lose output; never reading while the child writes a lot fills the OS pipe buffer (about 64 KiB) and the child **blocks forever**. When you need both stdout and stderr, either assign `bytes.Buffer`s (simplest) or read the two pipes in separate goroutines.

### 18.6 Timeouts and cancellation: `CommandContext`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := exec.CommandContext(ctx, "sleep", "5").Run()
	fmt.Println(err, time.Since(start) < time.Second)
	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded))

	// custom cancellation (Go 1.20+): send SIGTERM instead of SIGKILL, then allow a grace period
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()
	cmd := exec.CommandContext(ctx2, "sh", "-c", "trap 'echo got TERM; exit 0' TERM; sleep 5 & wait")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 2 * time.Second // force kill if still running this long after Cancel
	out, err := cmd.Output()
	fmt.Printf("%q %v\n", out, err)
}
```

Output:

```text
signal: killed true
true
"got TERM\n" context deadline exceeded
```

- By default `CommandContext` **kills** the process (`SIGKILL` on Unix) when the context is done. `Run` then returns `signal: killed`.
- `cmd.Cancel` (Go 1.20+) replaces the kill with your own function, typically a gentler `SIGTERM`. Even if the process then exits with status 0, `Wait` returns the context error, so you know it was cancelled.
- `cmd.WaitDelay` (Go 1.20+) bounds how long `Wait` waits after cancellation, and also stops `Wait` from hanging when a **grandchild** process keeps the output pipes open.
- Killing a process does not kill its children. To kill a whole process tree on Unix, start the child in its own process group (`cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}`) and signal the negative PID.

### 18.7 Receiving signals: `os/signal`

Signals are how the OS (or `kill`, Ctrl+C, Docker, Kubernetes, systemd) asks your process to do something, most often **to stop**.

| Signal | Sent by | Can you catch it? |
| --- | --- | --- |
| `SIGINT` (`os.Interrupt`) | Ctrl+C in a terminal | yes |
| `SIGTERM` (`syscall.SIGTERM`) | `kill <pid>`, `docker stop`, Kubernetes, systemd | yes |
| `SIGHUP` | terminal closed; often "reload config" by convention | yes |
| `SIGQUIT` | Ctrl+\\ | yes (by default Go prints all goroutine stacks and exits) |
| `SIGKILL` (`os.Kill`) | `kill -9`, OOM killer, after the grace period | **no**, never |
| `SIGUSR1`, `SIGUSR2` | user-defined | yes |

Without any handling, `SIGINT`/`SIGTERM` stop a Go program immediately: **deferred functions do not run**, buffered output is lost, in-flight requests are dropped.

```go
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	sigs := make(chan os.Signal, 1) // MUST be buffered: delivery never blocks
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	go func() { // simulate Ctrl+C from outside (Unix only)
		time.Sleep(20 * time.Millisecond)
		syscall.Kill(os.Getpid(), syscall.SIGTERM)
	}()

	fmt.Println("working... (press Ctrl+C)")
	sig := <-sigs
	fmt.Println("received:", sig)
	fmt.Println("cleaning up, then exiting normally")

	signal.Stop(sigs) // restore default behaviour for these signals
}
```

Output:

```text
working... (press Ctrl+C)
received: terminated
cleaning up, then exiting normally
```

Rules for `signal.Notify`:

- Use a **buffered** channel (size 1 is enough). The signal package never blocks when sending; with an unbuffered channel you can miss signals.
- With no signals listed, `Notify` relays **all** incoming signals. Always list the ones you want.
- `signal.Ignore(sigs...)` ignores signals; `signal.Reset(sigs...)` restores defaults.
- `os.Interrupt` and `os.Kill` are the only portable signals; `syscall.SIGTERM` exists on Windows too, but is not sent by the system the same way.

### 18.8 Graceful shutdown with `signal.NotifyContext`

`signal.NotifyContext` returns a context that is **cancelled when a signal arrives**. Pass it to everything that should stop, and the whole program shuts down through the normal `context` machinery. Since Go 1.26, `context.Cause(ctx)` tells you which signal it was.

```go
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func worker(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			fmt.Println("worker: stopping after", n-1, "jobs, flushing state")
			return
		case <-ticker.C:
			// do one unit of work
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // stop listening, restore default behaviour (a 2nd Ctrl+C then kills)

	done := make(chan struct{})
	go worker(ctx, done)

	go func() { time.Sleep(35 * time.Millisecond); syscall.Kill(os.Getpid(), syscall.SIGINT) }()

	<-ctx.Done()
	fmt.Println("main: cause =", context.Cause(ctx)) // Go 1.26+: names the signal
	stop()

	// give the work a bounded amount of time to finish
	select {
	case <-done:
		fmt.Println("main: clean exit")
	case <-time.After(5 * time.Second):
		fmt.Println("main: forced exit")
	}
}
```

Example output (the number of jobs depends on timing):

```text
main: cause = interrupt signal received
worker: stopping after 3 jobs, flushing state
main: clean exit
```

The same pattern drives `http.Server.Shutdown`: on the signal, call `srv.Shutdown(ctxWithTimeout)`, which stops accepting new connections and waits for active requests to finish (see [06.concurrency-patterns](../06.concurrency-patterns/README.md)).

Kubernetes sends `SIGTERM`, waits `terminationGracePeriodSeconds` (30 s by default), then sends `SIGKILL`. Your shutdown must finish within that window.

### 18.9 Sending signals and other process control

```go
package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	cmd := exec.Command("sleep", "10")
	cmd.Start()
	fmt.Println("started pid > 0:", cmd.Process.Pid > 0)

	cmd.Process.Signal(syscall.SIGTERM) // ask politely (Unix)
	err := cmd.Wait()
	fmt.Println(err)

	cmd2 := exec.Command("sleep", "10")
	cmd2.Start()
	cmd2.Process.Kill() // SIGKILL: cannot be caught
	fmt.Println(cmd2.Wait())

	p, _ := os.FindProcess(os.Getpid())             // always succeeds on Unix, even for dead PIDs
	fmt.Println(p.Signal(syscall.Signal(0)) == nil) // signal 0: "does this process exist?"
}
```

Output:

```text
started pid > 0: true
signal: terminated
signal: killed
true
```

### 18.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `exec.Command("ls -la")` | Program and arguments are separate: `exec.Command("ls", "-la")` |
| Building `sh -c` scripts with user input | Pass data as separate arguments (`$1`) or avoid the shell |
| Expecting `*.txt` or `$VAR` to expand | No shell; use `filepath.Glob` / `os.Getenv` |
| `Wait` before reading `StdoutPipe` to the end | Read everything, then `Wait` |
| Running a `Cmd` twice | Create a new `Cmd` |
| Setting `cmd.Env` to just your variable | `append(os.Environ(), "K=V")` |
| No timeout on external commands | `exec.CommandContext` with a deadline, plus `WaitDelay` |
| Unbuffered channel for `signal.Notify` | `make(chan os.Signal, 1)` |
| Trying to handle `SIGKILL` | Impossible; make shutdown fast and state crash-safe |
| `os.Exit` in the signal handler | Cancel a context and let `main` return so defers run |

### 18.11 Practice

1. Write `runWithTimeout(name string, args []string, d time.Duration) (stdout, stderr string, code int, err error)`.
2. Run `git log --oneline -n 5` and parse the output into a slice of `{Hash, Subject}`.
3. Pipe two commands together in Go (`ps aux | grep go`) by connecting `cmd1.StdoutPipe()` to `cmd2.Stdin`, without `sh`.
4. Write a server loop that reloads a config file on `SIGHUP` and shuts down gracefully on `SIGINT`/`SIGTERM`.
5. Show what happens when you press Ctrl+C twice with and without calling `stop()` from `NotifyContext` after the first signal.

---

## 19. Crypto essentials

Go's `crypto/...` packages are written and maintained by security specialists, are constant-time where it matters, and are validated for FIPS 140-3. This section covers the tasks every developer meets: random tokens, hashing, message authentication, password storage, encryption and signatures. The golden rule first:

> **Do not invent your own cryptography.** Use the highest-level API that does the job, with the defaults shown here. If you are unsure which algorithm to use, the answer is in the "what to use" table in 19.9.

### 19.1 Secure randomness: `crypto/rand`

`math/rand` is predictable. For anything secret (tokens, keys, password reset links, session IDs, nonces), use `crypto/rand`.

```go
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
)

func main() {
	// a random token as text (Go 1.24+): base32, at least 128 bits of randomness
	token := rand.Text()
	fmt.Println(len(token))

	// random bytes (Go 1.24+: Read never returns an error)
	key := make([]byte, 32)
	rand.Read(key)
	fmt.Println(len(hex.EncodeToString(key)))

	// a uniform random number in [0, 100)
	n, _ := rand.Int(rand.Reader, big.NewInt(100))
	fmt.Println(n.Int64() < 100)
}
```

Output:

```text
26
64
true
```

- Since Go 1.24, `crypto/rand.Read` is **guaranteed not to fail**; if the OS cannot provide randomness, the program crashes rather than continue with weak keys. You can still check the error for older Go versions.
- `rand.Text()` (Go 1.24+) is the easiest way to make a secure token, for example for a password-reset link or an API key.
- Never use `byte % n` to get a random number in a range; it is biased. Use `rand.Int`.

### 19.2 Hash functions: `crypto/sha256` and friends

A **cryptographic hash** maps any input to a fixed-size digest. It is one-way (you cannot recover the input) and collision-resistant (you cannot find two inputs with the same digest). Use it for checksums, content addressing, deduplication and as a building block for signatures.

```go
package main

import (
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"fmt"
	"io"
	"strings"
)

func main() {
	// one-shot
	sum := sha256.Sum256([]byte("hello"))
	fmt.Printf("%x\n", sum)

	// streaming: hash.Hash is an io.Writer; works for files of any size
	h := sha256.New()
	io.Copy(h, strings.NewReader("hel"))
	io.WriteString(h, "lo")
	fmt.Printf("%x\n", h.Sum(nil)) // same digest

	fmt.Println(sha256.Size, sha512.Size, len(sha3.Sum256([]byte("x"))))

	// a tiny change gives a completely different digest
	fmt.Printf("%x\n", sha256.Sum256([]byte("hellp")))
}
```

Output:

```text
2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
32 64 32
fdd7585e08c4e2afd71dcabdb4636c89d557a3f42db9e2040c8bbd1708aa4ce7
```

| Algorithm | Package | Status |
| --- | --- | --- |
| SHA-256, SHA-512 | `crypto/sha256`, `crypto/sha512` | secure, the default choice |
| SHA-3, SHAKE | `crypto/sha3` (Go 1.24+) | secure; different design, used by some standards |
| SHA-1 | `crypto/sha1` | **broken** for collisions; only for legacy formats (git object IDs) |
| MD5 | `crypto/md5` | **broken**; never for security |

`h.Sum(b)` **appends** the digest to `b` and does not reset the hash; call `h.Reset()` to reuse it. Since Go 1.25 all standard hashes implement `hash.Cloner`, so you can snapshot a running hash.

### 19.3 Message authentication: HMAC

A plain hash does not prove **who** created a message: anyone can compute `sha256(message)`. An **HMAC** mixes in a secret key, so only someone who knows the key can produce a valid tag. Use it for webhook signatures, signed cookies and API request signing.

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func sign(key, msg []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(msg)
	return mac.Sum(nil)
}

func verify(key, msg, tag []byte) bool {
	return hmac.Equal(tag, sign(key, msg)) // constant-time comparison
}

func main() {
	key := []byte("server-side secret")
	msg := []byte(`{"order":42,"amount":1999}`)

	tag := sign(key, msg)
	fmt.Println(hex.EncodeToString(tag))
	fmt.Println(verify(key, msg, tag))
	fmt.Println(verify(key, []byte(`{"order":42,"amount":1}`), tag)) // tampered
	fmt.Println(verify([]byte("wrong key"), msg, tag))
}
```

Output:

```text
fb34b4e7cb95a6053578f3dab38127b54173c7335ca3a3dfcd3e7c06ae298197
true
false
false
```

**Always compare secrets with `hmac.Equal` or `crypto/subtle.ConstantTimeCompare`, never with `==` or `bytes.Equal`.** Normal comparison stops at the first different byte, and an attacker can measure that time to guess a valid tag byte by byte (a timing attack).

### 19.4 Storing passwords

Never store passwords in plain text, and never store a plain `sha256(password)`: fast hashes can be brute-forced at billions of guesses per second on a GPU. Use a **slow, salted password hash**:

| Algorithm | Where | Notes |
| --- | --- | --- |
| **Argon2id** | `golang.org/x/crypto/argon2` | the modern recommendation (OWASP) |
| **bcrypt** | `golang.org/x/crypto/bcrypt` | widely used, simple API, 72-byte password limit |
| scrypt | `golang.org/x/crypto/scrypt` | memory-hard |
| PBKDF2 | `crypto/pbkdf2` (standard library since Go 1.24) | needed for FIPS compliance; use ≥ 600 000 iterations with SHA-256 |

With only the standard library, PBKDF2 looks like this:

```go
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
)

const iterations = 600_000

func hashPassword(password string) (salt, hash []byte, err error) {
	salt = make([]byte, 16)
	rand.Read(salt) // a unique random salt per password
	hash, err = pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	return salt, hash, err
}

func checkPassword(password string, salt, want []byte) bool {
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

func main() {
	salt, hash, err := hashPassword("correct horse battery staple")
	fmt.Println(len(salt), len(hash), err)
	fmt.Println(checkPassword("correct horse battery staple", salt, hash))
	fmt.Println(checkPassword("Correct horse battery staple", salt, hash))
}
```

Output:

```text
16 32 <nil>
true
false
```

Store the salt, the iteration count and the hash together (for example as `pbkdf2-sha256$600000$<salt>$<hash>`), so you can raise the iteration count later and rehash users on their next login. With bcrypt the library does this for you: `bcrypt.GenerateFromPassword(pw, bcrypt.DefaultCost)` and `bcrypt.CompareHashAndPassword(hash, pw)`.

### 19.5 Symmetric encryption: AES-GCM

To **encrypt** data with a secret key (both sides know the key), use an **AEAD** cipher: it encrypts and authenticates at the same time, so tampering is detected on decryption. AES-GCM is the standard choice.

```go
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
)

func main() {
	key := make([]byte, 32) // AES-256
	rand.Read(key)

	block, _ := aes.NewCipher(key)

	// Go 1.24+: GCM that generates a random nonce and prepends it to the ciphertext
	aead, _ := cipher.NewGCMWithRandomNonce(block)

	plaintext := []byte("meet at the old bridge at 9")
	additional := []byte("message-id:17") // authenticated but NOT encrypted (optional)

	sealed := aead.Seal(nil, nil, plaintext, additional)
	fmt.Println(len(plaintext), len(sealed), aead.Overhead()) // nonce + tag overhead

	opened, err := aead.Open(nil, nil, sealed, additional)
	fmt.Printf("%s %v\n", opened, err)

	sealed[len(sealed)-1] ^= 1 // flip one bit
	_, err = aead.Open(nil, nil, sealed, additional)
	fmt.Println(err)

	_, err = aead.Open(nil, nil, sealed[:5], additional)
	fmt.Println(err != nil)
}
```

Output:

```text
27 55 28
meet at the old bridge at 9 <nil>
cipher: message authentication failed
true
```

The classic GCM API (`cipher.NewGCM`) requires you to supply a 12-byte **nonce** for each message. **A nonce must never repeat with the same key**: reusing one destroys both confidentiality and authenticity. Random 12-byte nonces are safe for up to about 2^32 messages per key. `NewGCMWithRandomNonce` handles the nonce for you, which removes the most common mistake.

Other rules: the key must be random bytes (from `crypto/rand` or a KDF), not a password; derive keys from passwords with PBKDF2/Argon2, and derive several keys from one secret with HKDF:

```go
package main

import (
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
)

func main() {
	master := []byte("a high-entropy shared secret, e.g. from ECDH")
	encKey, _ := hkdf.Key(sha256.New, master, nil, "app v1 encryption", 32) // Go 1.24+
	macKey, _ := hkdf.Key(sha256.New, master, nil, "app v1 mac", 32)
	fmt.Println(len(encKey), len(macKey), string(encKey) != string(macKey))
}
```

Output:

```text
32 32 true
```

### 19.6 Digital signatures: Ed25519

A **signature** proves that a message was created by the holder of a **private key**, and anyone with the matching **public key** can verify it. Unlike HMAC, verifiers do not need the secret. Ed25519 is fast, has small keys, and has no parameters to get wrong.

```go
package main

import (
	"crypto/ed25519"
	"fmt"
)

func main() {
	pub, priv, _ := ed25519.GenerateKey(nil) // nil: use crypto/rand
	fmt.Println(len(pub), len(priv))

	msg := []byte("release v1.4.0 sha256=ab12...")
	sig := ed25519.Sign(priv, msg)
	fmt.Println(len(sig))

	fmt.Println(ed25519.Verify(pub, msg, sig))
	fmt.Println(ed25519.Verify(pub, []byte("release v1.4.1 sha256=ab12..."), sig))

	// keys can be stored and restored from a 32-byte seed
	again := ed25519.NewKeyFromSeed(priv.Seed())
	fmt.Println(again.Equal(priv))
}
```

Output:

```text
32 64
64
true
false
true
```

For key exchange (two parties agreeing on a shared secret over an insecure channel), use `crypto/ecdh` with X25519, then derive keys with HKDF. In practice, most of this is done for you by **TLS** (`crypto/tls`, used automatically by `net/http` for `https://`). Reach for raw primitives only when TLS does not fit.

### 19.7 Post-quantum cryptography

Large quantum computers would break today's public-key algorithms (RSA, ECDSA, Ed25519, ECDH). Go is adding the new NIST standards:

| Package | Since | What |
| --- | --- | --- |
| `crypto/mlkem` | Go 1.24 | ML-KEM key encapsulation (Kyber); `crypto/tls` uses hybrid X25519MLKEM768 by default |
| `crypto/hpke` | Go 1.26 | Hybrid Public Key Encryption (RFC 9180), with post-quantum hybrid KEMs |
| `crypto/mldsa` | Go 1.27 | ML-DSA signatures (FIPS 204); also supported in `crypto/x509` and TLS 1.3 |

You usually get these protections automatically through `crypto/tls`. Use the packages directly only when designing a protocol.

### 19.8 Constant-time helpers: `crypto/subtle`

```go
package main

import (
	"crypto/subtle"
	"fmt"
)

func main() {
	a, b := []byte("token-123"), []byte("token-124")
	fmt.Println(subtle.ConstantTimeCompare(a, a), subtle.ConstantTimeCompare(a, b))
	fmt.Println(subtle.ConstantTimeCompare(a, []byte("short"))) // different lengths: 0 (length is not secret)
	fmt.Println(subtle.ConstantTimeEq(5, 5), subtle.ConstantTimeSelect(1, 10, 20))
}
```

Output:

```text
1 0
0
1 10
```

### 19.9 What to use

| Task | Use | Avoid |
| --- | --- | --- |
| Random token / ID | `crypto/rand.Text()`, `crypto/rand.Read` | `math/rand`, timestamps |
| Checksum / content hash | SHA-256 | MD5, SHA-1, CRC32 for security |
| Verify message integrity with a shared key | HMAC-SHA256 + `hmac.Equal` | `sha256(key + msg)` |
| Store passwords | Argon2id or bcrypt (`x/crypto`), PBKDF2 (std) | SHA-256, MD5, encryption |
| Encrypt data | AES-256-GCM (`NewGCMWithRandomNonce`), or ChaCha20-Poly1305 (`x/crypto`) | AES-ECB/CBC without MAC, your own scheme |
| Derive keys from a secret | HKDF | using a raw shared secret as a key |
| Sign data | Ed25519 (ECDSA P-256 if required) | RSA PKCS#1 v1.5 for new designs |
| Encrypt in transit | TLS 1.3 (`crypto/tls`, `net/http`) | custom protocols |
| Compare secrets | `subtle.ConstantTimeCompare`, `hmac.Equal` | `==`, `bytes.Equal` |

### 19.10 Common mistakes

| Mistake | Fix |
| --- | --- |
| `math/rand` for secrets | `crypto/rand` |
| `==` to check a token or MAC | `hmac.Equal` / `subtle.ConstantTimeCompare` |
| Fast hash for passwords | Argon2id/bcrypt/PBKDF2 with a salt |
| Reusing a GCM nonce | `NewGCMWithRandomNonce`, or a counter you never reset |
| Using a password directly as an AES key | Derive with PBKDF2/Argon2 |
| Encrypting without authentication (CBC, CTR alone) | An AEAD (GCM) |
| Hard-coding keys in source code | Environment/secret manager; rotate them |
| Logging tokens, keys or passwords | Redact with a `slog.LogValuer` ([section 16.8](#168-logvaluer-types-that-control-how-they-are-logged)) |
| Setting `InsecureSkipVerify: true` in TLS to "fix" an error | Fix the certificate or the `RootCAs` pool |

### 19.11 Practice

1. Write `newAPIKey() string` with a `"sk_"` prefix and `rand.Text()`; store only its SHA-256 hash and write `checkAPIKey`.
2. Verify a GitHub-style webhook: header `X-Hub-Signature-256: sha256=<hex>` over the raw body with HMAC-SHA256.
3. Write `Encrypt(key, plaintext []byte) ([]byte, error)` and `Decrypt` with AES-GCM and test that tampering is detected.
4. Sign a file with Ed25519, store the signature next to it, and write a verifier that takes only the public key.
5. Measure how long one PBKDF2 hash takes with 600 000 iterations on your machine. How many guesses per second could an attacker make?

---

## 20. Compression and archives

**Compression** makes data smaller (`compress/gzip`, `compress/zlib`, `compress/flate`). **Archiving** bundles many files into one (`archive/tar`, `archive/zip`). They are often combined: a `.tar.gz` is a tar archive compressed with gzip, and a `.zip` compresses each file inside it. All of these packages are built on `io.Reader` and `io.Writer`, so they stack like pipes.

| Package | Format | Read | Write |
| --- | --- | --- | --- |
| `compress/gzip` | `.gz`, HTTP `Content-Encoding: gzip` | yes | yes |
| `compress/zlib` | zlib (PNG, some protocols) | yes | yes |
| `compress/flate` | raw DEFLATE (used by gzip, zlib, zip) | yes | yes |
| `compress/bzip2` | `.bz2` | yes | **no** |
| `compress/lzw` | LZW (GIF, TIFF, old `.Z`) | yes | yes |
| `archive/tar` | `.tar` | yes | yes |
| `archive/zip` | `.zip`, `.jar` | yes | yes |

zstd, brotli, xz and lz4 are not in the standard library; use `github.com/klauspost/compress` (zstd, faster gzip) or `github.com/andybalholm/brotli`.

### 20.1 gzip: compress and decompress

```go
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
	"time"
)

func main() {
	original := strings.Repeat("Go is fun. ", 1000)

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Name = "notes.txt" // optional header fields
	zw.ModTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	io.WriteString(zw, original)
	if err := zw.Close(); err != nil { // Close writes the footer: REQUIRED
		panic(err)
	}
	fmt.Println(len(original), "->", buf.Len() < 200)

	zr, err := gzip.NewReader(&buf)
	if err != nil {
		panic(err)
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	fmt.Println(len(out), err, out[0] == 'G', zr.Name, zr.ModTime.Year())

	// not gzip data
	_, err = gzip.NewReader(strings.NewReader("plain text"))
	fmt.Println(err)
}
```

Output:

```text
11000 -> true
11000 <nil> true notes.txt 2026
gzip: invalid header
```

**`Close` is not optional.** The gzip footer (CRC-32 and size) is written by `Close`. Without it the file is truncated and readers report `unexpected EOF`. When writing to a file, close the gzip writer **before** closing the file, and check both errors.

Compression levels (`gzip.NewWriterLevel(w, level)`):

| Level | Value | Use |
| --- | --- | --- |
| `gzip.NoCompression` | 0 | just framing |
| `gzip.BestSpeed` | 1 | fast; good for logs and HTTP responses |
| `gzip.DefaultCompression` | -1 (= 6) | balanced |
| `gzip.BestCompression` | 9 | smallest, slowest |
| `gzip.HuffmanOnly` | -2 | fastest; only entropy coding |

Go 1.27 rewrote the `compress/flate` encoder to compress faster. The **exact compressed bytes** may differ from Go 1.26 (they still decompress to the same data). This also affects `gzip`, `zlib`, `zip` and `image/png`. If you have tests that compare compressed output byte for byte, compare the **decompressed** data instead.

### 20.2 Streaming compression of files

Because gzip is just a `Reader`/`Writer`, compressing a file of any size takes constant memory:

```go
package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func gzipFile(dst, src string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()

	zw, err := gzip.NewWriterLevel(out, gzip.BestSpeed)
	if err != nil {
		return err
	}
	if _, err = io.Copy(zw, in); err != nil {
		zw.Close()
		return err
	}
	return zw.Close() // flush gzip BEFORE the file is closed by the defer
}

func main() {
	dir, _ := os.MkdirTemp("", "gz")
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "big.log")
	os.WriteFile(src, []byte(strings.Repeat("INFO request ok\n", 50_000)), 0o644)

	err := gzipFile(src+".gz", src)
	a, _ := os.Stat(src)
	b, _ := os.Stat(src + ".gz")
	fmt.Println(err, a.Size(), b.Size() < a.Size()/50)
}
```

Output:

```text
<nil> 800000 true
```

### 20.3 Zip bombs: always limit decompressed size

A few kilobytes of compressed data can expand to gigabytes. Never decompress untrusted input without a limit.

```go
package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
)

var ErrTooLarge = errors.New("decompressed data too large")

func gunzipLimited(r io.Reader, max int64) ([]byte, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, max+1)) // read one extra byte to detect overflow
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, ErrTooLarge
	}
	return data, nil
}

func main() {
	var bomb bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&bomb, gzip.BestCompression)
	zw.Write(make([]byte, 10<<20)) // 10 MiB of zeros
	zw.Close()
	fmt.Println("compressed size small:", bomb.Len() < 20_000)

	_, err := gunzipLimited(&bomb, 1<<20) // allow at most 1 MiB
	fmt.Println(err)
}
```

Output:

```text
compressed size small: true
decompressed data too large
```

### 20.4 Creating a zip archive

```go
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"time"
)

func main() {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{"readme.txt": "hello zip", "docs/guide.md": "# Guide"}
	for _, name := range []string{"readme.txt", "docs/guide.md"} {
		w, err := zw.Create(name) // names use forward slashes, relative paths
		if err != nil {
			panic(err)
		}
		w.Write([]byte(files[name]))
	}

	// full control over the header: method, time, permissions
	hdr := &zip.FileHeader{Name: "data/raw.bin", Method: zip.Store, Modified: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	w, _ := zw.CreateHeader(hdr)
	w.Write([]byte{1, 2, 3})

	if err := zw.Close(); err != nil { // writes the central directory: REQUIRED
		panic(err)
	}

	// read it back from memory
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	for _, f := range zr.File {
		fmt.Printf("%-14s %d bytes method=%d\n", f.Name, f.UncompressedSize64, f.Method)
	}
}
```

Output:

```text
readme.txt     9 bytes method=8
docs/guide.md  7 bytes method=8
data/raw.bin   3 bytes method=0
```

- `method=8` is `zip.Deflate` (compressed, the default of `Create`); `method=0` is `zip.Store` (no compression, useful for already-compressed files such as JPEGs).
- The writer returned by `Create` is valid only until the next `Create`/`CreateHeader`/`Close`. Write each file completely before starting the next.
- `zw.AddFS(fsys)` (Go 1.22+) adds a whole `fs.FS`, for example `os.DirFS("site")`, in one call.
- `zw.Close()` writes the central directory at the end; a zip without it cannot be opened.

### 20.5 Reading a zip archive safely

A `zip.Reader` needs an `io.ReaderAt` and the total size (the directory is at the **end** of the file), so you cannot stream a zip from a network connection; download it to a file or memory first. `zip.OpenReader(path)` opens a file directly. A `*zip.Reader` is also an `fs.FS`.

**Zip Slip:** an archive entry can be named `../../.bashrc` or `/etc/cron.d/evil`. Extracting it by naively joining the name to a target directory writes outside that directory. Validate every name.

```go
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func extract(zr *zip.Reader, dest string) error {
	root, err := os.OpenRoot(dest) // Go 1.24+: no writes can escape dest
	if err != nil {
		return err
	}
	defer root.Close()

	for _, f := range zr.File {
		if !filepath.IsLocal(f.Name) { // reject absolute paths and ".." early, with a clear message
			return fmt.Errorf("unsafe path in archive: %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			root.MkdirAll(f.Name, 0o755)
			continue
		}
		if err := root.MkdirAll(filepath.Dir(f.Name), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := root.Create(f.Name)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, 100<<20)) // per-file size limit
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func makeZip(names ...string) *zip.Reader {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		w, _ := zw.Create(n)
		w.Write([]byte("content of " + n))
	}
	zw.Close()
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	return zr
}

func main() {
	dest, _ := os.MkdirTemp("", "unzip")
	defer os.RemoveAll(dest)

	fmt.Println(extract(makeZip("a.txt", "sub/b.txt"), dest))
	b, _ := os.ReadFile(filepath.Join(dest, "sub", "b.txt"))
	fmt.Println(string(b))

	fmt.Println(extract(makeZip("../../evil.sh"), dest))

	// a zip.Reader is an fs.FS
	data, _ := fs.ReadFile(makeZip("x/y.txt"), "x/y.txt")
	fmt.Println(string(data))
}
```

Output:

```text
<nil>
content of sub/b.txt
unsafe path in archive: "../../evil.sh"
content of x/y.txt
```

Two layers of defence: `filepath.IsLocal` rejects bad names with a clear error, and `os.Root` guarantees that even a symlink trick cannot escape. Since Go 1.20 you can also run with `GODEBUG=zipinsecurepath=0` (and `tarinsecurepath=0`), which makes the readers themselves return `zip.ErrInsecurePath` / `tar.ErrInsecurePath` for unsafe names.

### 20.6 tar and `.tar.gz`

A tar archive is a **stream** of (header, content) pairs, so unlike zip it can be read and written sequentially, even over a network. It stores Unix metadata (permissions, owners, symlinks) and has no compression of its own; wrap it in gzip for `.tar.gz`.

```go
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"time"
)

func main() {
	// write: tar -> gzip -> buffer (close in reverse order: tar first, then gzip)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	add := func(name, body string, mode int64) {
		hdr := &tar.Header{
			Name:    name,
			Mode:    mode,
			Size:    int64(len(body)), // Size must be set BEFORE writing the body
			ModTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			panic(err)
		}
		io.WriteString(tw, body)
	}
	add("app/config.yaml", "port: 8080\n", 0o644)
	add("app/run.sh", "#!/bin/sh\necho hi\n", 0o755)
	tw.WriteHeader(&tar.Header{Name: "app/latest", Typeflag: tar.TypeSymlink, Linkname: "run.sh"})

	if err := tw.Close(); err != nil {
		panic(err)
	}
	if err := gz.Close(); err != nil {
		panic(err)
	}

	// read: buffer -> gzip -> tar
	zr, _ := gzip.NewReader(&buf)
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			panic(err)
		}
		switch hdr.Typeflag {
		case tar.TypeReg:
			body, _ := io.ReadAll(tr) // reads only this entry's content
			fmt.Printf("file %-16s %v %q\n", hdr.Name, hdr.FileInfo().Mode(), body)
		case tar.TypeSymlink:
			fmt.Printf("link %-16s -> %s\n", hdr.Name, hdr.Linkname)
		}
	}
}
```

Output:

```text
file app/config.yaml  -rw-r--r-- "port: 8080\n"
file app/run.sh       -rwxr-xr-x "#!/bin/sh\necho hi\n"
link app/latest       -> run.sh
```

Tar edge cases:

- Writing more or fewer bytes than `hdr.Size` is an error (`tar.ErrWriteTooLong`, or a short-write error at the next `WriteHeader`/`Close`).
- `tar.FileInfoHeader(fi, link)` builds a header from an `os.FileInfo`; `tw.AddFS(fsys)` (Go 1.22+) adds a whole tree, and since Go 1.25 also symlinks from file systems implementing `fs.ReadLinkFS`.
- When extracting, check **link targets** too: a symlink entry pointing to `/etc` followed by a file entry `link/passwd` is a known escape trick. `os.Root` blocks it.
- `hdr.Name` for directories ends with `/`, and `Typeflag` is `tar.TypeDir`.

### 20.7 HTTP compression

Go's HTTP **client** asks for gzip and transparently decompresses responses by default (unless you set `Accept-Encoding` yourself). The HTTP **server** does not compress automatically. A minimal middleware wraps the `ResponseWriter` in a `gzip.Writer` when the request's `Accept-Encoding` contains `gzip`, sets `Content-Encoding: gzip`, removes `Content-Length`, and closes the gzip writer at the end. Do not compress already-compressed content (images, zip files).

### 20.8 Common mistakes

| Mistake | Fix |
| --- | --- |
| Not closing the gzip/zip/tar writer | `Close` writes footers and directories; check its error |
| Closing the file before the gzip writer | Close inner (gzip) first, then the file |
| Decompressing untrusted data without a limit | `io.LimitReader` |
| `filepath.Join(dest, entry.Name)` when extracting | Validate with `filepath.IsLocal` and write through `os.Root` |
| Writing a tar body without setting `Size` first | Set `hdr.Size` before `WriteHeader` |
| Trying to stream a zip from an HTTP body | Zip needs random access; save it first, or use tar |
| Comparing compressed bytes in tests | Compare decompressed content (output changed in Go 1.27) |
| Expecting `compress/bzip2` to compress | Read-only in the standard library |

### 20.9 Practice

1. Write `targz(dst string, srcDir string) error` using `filepath.WalkDir` (or `tw.AddFS(os.DirFS(srcDir))`) and gzip.
2. Write an `unzip` command that refuses unsafe paths, limits total extracted size to 1 GiB and preserves file permissions.
3. Compress the same 10 MB log file at levels 1, 6 and 9; print size and time for each.
4. Serve a directory over HTTP with gzip compression for `.html`, `.css` and `.js` files only.
5. Read a `.tar.gz` from standard input and list its entries like `tar -tzvf`.

---

## 21. container/heap, list and ring

Package `container` holds three classic data structures. Slices and maps cover most needs, and generics made custom containers easy, so these are used less than in the past. `container/heap` is the one you will actually reach for: it is the standard way to build a **priority queue**.

| Package | Structure | Typical use |
| --- | --- | --- |
| `container/heap` | binary min-heap over **your** slice | priority queues, top-K, Dijkstra, schedulers, merging sorted streams |
| `container/list` | doubly linked list | LRU caches (with a map), O(1) removal from the middle |
| `container/ring` | circular list | fixed-size round-robin buffers (rarely needed) |

None of them is safe for concurrent use; protect them with a mutex if goroutines share them.

### 21.1 How `container/heap` works

A heap keeps the **smallest** element (by your `Less`) at index 0, and pushing or popping costs `O(log n)`. `container/heap` does not own the data: you provide a type that implements `heap.Interface`, and the package functions keep it ordered.

```go
type Interface interface {
	sort.Interface // Len() int; Less(i, j int) bool; Swap(i, j int)
	Push(x any)     // add x as element Len()
	Pop() any       // remove and return element Len()-1
}
```

**Call `heap.Push(h, x)` and `heap.Pop(h)`, never `h.Push`/`h.Pop` directly.** Your methods only append/remove at the end of the slice; the package functions call them and then restore the heap order.

```go
package main

import (
	"container/heap"
	"fmt"
)

// IntHeap is a min-heap of ints.
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // use > for a max-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	h := &IntHeap{5, 2, 8}
	heap.Init(h) // O(n): arrange existing elements
	heap.Push(h, 3)
	heap.Push(h, 1)

	fmt.Println("min:", (*h)[0]) // peek without removing
	for h.Len() > 0 {
		fmt.Print(heap.Pop(h), " ")
	}
	fmt.Println()
}
```

Output:

```text
min: 1
1 2 3 5 8 
```

### 21.2 A priority queue with updates

Real priority queues need to change an item's priority (for example in Dijkstra's algorithm or a task scheduler). Keep each item's **index** in the heap up to date in `Swap`, then call `heap.Fix(h, i)` after changing its priority, or `heap.Remove(h, i)` to delete it.

```go
package main

import (
	"container/heap"
	"fmt"
)

type Task struct {
	Name     string
	Priority int // higher runs first
	index    int // maintained by the heap methods
}

type PQ []*Task

func (pq PQ) Len() int { return len(pq) }
func (pq PQ) Less(i, j int) bool {
	if pq[i].Priority != pq[j].Priority {
		return pq[i].Priority > pq[j].Priority // max-heap on priority
	}
	return pq[i].Name < pq[j].Name // tie-breaker for a deterministic order
}
func (pq PQ) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *PQ) Push(x any) {
	t := x.(*Task)
	t.index = len(*pq)
	*pq = append(*pq, t)
}
func (pq *PQ) Pop() any {
	old := *pq
	n := len(old)
	t := old[n-1]
	old[n-1] = nil // let the GC free it
	t.index = -1   // for safety
	*pq = old[:n-1]
	return t
}

func main() {
	pq := &PQ{}
	tasks := map[string]*Task{}
	for _, t := range []*Task{{Name: "email", Priority: 1}, {Name: "deploy", Priority: 5}, {Name: "backup", Priority: 3}, {Name: "lint", Priority: 3}} {
		tasks[t.Name] = t
		heap.Push(pq, t)
	}

	tasks["email"].Priority = 10 // became urgent
	heap.Fix(pq, tasks["email"].index)

	heap.Remove(pq, tasks["lint"].index) // cancelled

	for pq.Len() > 0 {
		t := heap.Pop(pq).(*Task)
		fmt.Println(t.Priority, t.Name)
	}
}
```

Output:

```text
10 email
5 deploy
3 backup
```

| Function | Cost | Does |
| --- | --- | --- |
| `heap.Init(h)` | O(n) | heapify an existing slice |
| `heap.Push(h, x)` | O(log n) | add |
| `heap.Pop(h)` | O(log n) | remove and return the minimum |
| `heap.Remove(h, i)` | O(log n) | remove element at index `i` |
| `heap.Fix(h, i)` | O(log n) | restore order after changing element `i` |
| `h[0]` | O(1) | peek at the minimum |

### 21.3 A generic heap wrapper

The `any`-based interface is clumsy. A few lines of generics give you a typed, reusable heap on top of `container/heap`:

```go
package main

import (
	"cmp"
	"container/heap"
	"fmt"
)

type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func NewHeap[T any](less func(a, b T) bool) *Heap[T] { return &Heap[T]{less: less} }

// the heap.Interface methods (exported because container/heap needs them)
func (h *Heap[T]) Len() int           { return len(h.items) }
func (h *Heap[T]) Less(i, j int) bool { return h.less(h.items[i], h.items[j]) }
func (h *Heap[T]) Swap(i, j int)      { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *Heap[T]) Push(x any)         { h.items = append(h.items, x.(T)) }
func (h *Heap[T]) Pop() any {
	n := len(h.items)
	x := h.items[n-1]
	var zero T
	h.items[n-1] = zero
	h.items = h.items[:n-1]
	return x
}

// the typed API callers use
func (h *Heap[T]) PushItem(x T) { heap.Push(h, x) }
func (h *Heap[T]) PopItem() T   { return heap.Pop(h).(T) }
func (h *Heap[T]) Peek() T      { return h.items[0] }

// topK returns the k largest values using a min-heap of size k: O(n log k).
func topK[T cmp.Ordered](xs []T, k int) []T {
	h := NewHeap(func(a, b T) bool { return a < b })
	for _, x := range xs {
		if h.Len() < k {
			h.PushItem(x)
		} else if x > h.Peek() {
			h.PopItem()
			h.PushItem(x)
		}
	}
	out := make([]T, h.Len())
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = h.PopItem()
	}
	return out
}

func main() {
	fmt.Println(topK([]int{5, 1, 9, 3, 7, 2, 8}, 3))
	fmt.Println(topK([]string{"kiwi", "apple", "pear", "fig"}, 2))

	words := NewHeap(func(a, b string) bool { return len(a) < len(b) })
	for _, w := range []string{"banana", "fig", "apple"} {
		words.PushItem(w)
	}
	fmt.Println(words.PopItem(), words.PopItem(), words.PopItem())
}
```

Output:

```text
[9 8 7]
[pear kiwi]
fig apple banana
```

### 21.4 `container/list` and an LRU cache

A `list.List` is a doubly linked list of `*list.Element`s; each element has a `Value any`. Insert and remove are O(1) **when you already hold the element**, which is exactly what an LRU (least recently used) cache needs: a map finds the element, the list keeps the usage order.

```go
package main

import (
	"container/list"
	"fmt"
)

type entry struct {
	key   string
	value int
}

type LRU struct {
	cap   int
	order *list.List               // front = most recently used
	items map[string]*list.Element // key -> element in order
}

func NewLRU(capacity int) *LRU {
	return &LRU{cap: capacity, order: list.New(), items: map[string]*list.Element{}}
}

func (c *LRU) Get(key string) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

func (c *LRU) Put(key string, value int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.order.MoveToFront(el)
		return
	}
	c.items[key] = c.order.PushFront(&entry{key, value})
	if c.order.Len() > c.cap {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}

func (c *LRU) Keys() []string {
	var ks []string
	for el := c.order.Front(); el != nil; el = el.Next() {
		ks = append(ks, el.Value.(*entry).key)
	}
	return ks
}

func main() {
	c := NewLRU(2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // a is now most recent
	c.Put("c", 3) // evicts b
	_, okB := c.Get("b")
	v, okA := c.Get("a")
	fmt.Println(okB, v, okA, c.Keys())
}
```

Output:

```text
false 1 true [a c]
```

`list.List` methods: `PushFront`, `PushBack`, `InsertBefore`, `InsertAfter`, `MoveToFront`, `MoveToBack`, `MoveBefore`, `MoveAfter`, `Remove`, `Front`, `Back`, `Len`, `Init`, `PushBackList`. Edge cases:

- Passing an element that belongs to a **different** list to `Remove` or `Move*` does nothing (the list checks ownership).
- When removing while iterating, save `next := el.Next()` **before** `Remove`; after removal `el.Next()` is `nil`.
- Linked lists are cache-unfriendly. For a plain queue or stack, a slice is faster.

### 21.5 `container/ring`

A `ring.Ring` is a circular list where every element is the "start". It is occasionally handy for a fixed-size round-robin.

```go
package main

import (
	"container/ring"
	"fmt"
)

func main() {
	r := ring.New(3) // 3 elements, Value nil
	for i := 1; i <= 3; i++ {
		r.Value = fmt.Sprintf("server-%d", i)
		r = r.Next()
	}
	for i := 0; i < 5; i++ { // round robin
		fmt.Print(r.Value, " ")
		r = r.Next()
	}
	fmt.Println()

	r.Do(func(v any) { fmt.Print(v, ";") })
	fmt.Println(" len:", r.Len())
}
```

Output:

```text
server-1 server-2 server-3 server-1 server-2 
server-3;server-1;server-2; len: 3
```

In modern Go, a slice with a modulo index (`servers[i%len(servers)]`) is usually clearer.

### 21.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Calling `h.Push(x)` / `h.Pop()` on your type | `heap.Push(h, x)` / `heap.Pop(h)` |
| Value receiver on `Push`/`Pop` | They must be pointer receivers (they change the slice length) |
| Modifying an element's priority without `heap.Fix` | Call `heap.Fix(h, i)` (track `index` in `Swap`) |
| Forgetting `heap.Init` on a pre-filled slice | `heap.Init(h)` once before use |
| Expecting the heap's slice to be sorted | Only `h[0]` is guaranteed to be the minimum |
| Removing from a `list` during iteration without saving `Next` | `next := e.Next(); l.Remove(e); e = next` |
| Sharing these structures between goroutines | Add a `sync.Mutex` |

### 21.7 Practice

1. Merge `k` sorted slices into one sorted slice with a min-heap of `(value, sliceIndex, position)`.
2. Implement a scheduler that always runs the task with the earliest deadline, supporting `Add`, `Cancel(id)` and `Reschedule(id, t)`.
3. Find the running median of a stream of numbers using two heaps (a max-heap and a min-heap).
4. Make the LRU cache from 21.4 generic (`LRU[K comparable, V any]`) and safe for concurrent use.
5. Implement Dijkstra's shortest path on a small weighted graph using the priority queue from 21.2.

---

## 22. The uuid package

> **Requires Go 1.27+.** Before Go 1.27, everyone used `github.com/google/uuid`. The new standard package has the import path `uuid` (no domain, like `fmt`).

A **UUID** (Universally Unique Identifier, RFC 9562) is a 128-bit value written as 32 hex digits in five groups: `f81d4fae-7dec-11d0-a765-00a0c91e6bf6`. You can generate them anywhere, on any machine, without coordination, and practically never get a duplicate. They are used as database primary keys, request IDs, idempotency keys and file names.

### 22.1 The API

| Function / method | Does |
| --- | --- |
| `uuid.New()` | a new UUID with the recommended algorithm (currently v4) |
| `uuid.NewV4()` | random UUID: 122 random bits |
| `uuid.NewV7()` | time-ordered UUID: 48-bit millisecond timestamp + at least 62 random bits |
| `uuid.Parse(s)` | parse text; returns an error for invalid input |
| `uuid.MustParse(s)` | parse or panic (for constants) |
| `uuid.Nil()`, `uuid.Max()` | `00000000-...` and `ffffffff-...` |
| `u.String()` | lowercase canonical form |
| `u.Compare(v)` | `-1`, `0`, `+1` in byte order |
| `MarshalText`, `UnmarshalText`, `AppendText` | so UUIDs work in JSON, XML, flags and logs |

`uuid.UUID` is defined as `[16]byte`, so UUIDs are **comparable** with `==`, usable as **map keys**, and copied by value. Random bits come from a cryptographically secure generator.

```go
package main

import (
	"fmt"
	"uuid"
)

func main() {
	a := uuid.New()
	b := uuid.NewV7()
	fmt.Println(len(a.String()), len(b.String())) // always 36 characters

	// the version is the first hex digit of the third group
	fmt.Println(a.String()[14:15], b.String()[14:15])
	fmt.Println(a[6]>>4, b[6]>>4) // or read it from the bytes

	fmt.Println(a == b, a == a)
	fmt.Println(uuid.Nil(), uuid.Max())

	var zero uuid.UUID
	fmt.Println(zero == uuid.Nil()) // the zero value IS the Nil UUID
}
```

Output:

```text
36 36
4 7
4 7
false true
00000000-0000-0000-0000-000000000000 ffffffff-ffff-ffff-ffff-ffffffffffff
true
```

### 22.2 Parsing and validation

```go
package main

import (
	"fmt"
	"uuid"
)

func main() {
	for _, s := range []string{
		"f81d4fae-7dec-11d0-a765-00a0c91e6bf6",
		"F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6",          // upper case is fine
		"{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}",        // braces (Microsoft style)
		"urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6", // URN
		"f81d4fae7dec11d0a76500a0c91e6bf6",              // no dashes
		"f81d4fae-7dec-11d0-a765-00a0c91e6bf",           // too short
		"not-a-uuid",
	} {
		u, err := uuid.Parse(s)
		if err != nil {
			fmt.Println("invalid:", s)
			continue
		}
		fmt.Println(u) // always printed in canonical lowercase form
	}

	id := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6") // panics if invalid
	fmt.Printf("%x\n", id[:4])
}
```

Output:

```text
f81d4fae-7dec-11d0-a765-00a0c91e6bf6
f81d4fae-7dec-11d0-a765-00a0c91e6bf6
f81d4fae-7dec-11d0-a765-00a0c91e6bf6
f81d4fae-7dec-11d0-a765-00a0c91e6bf6
f81d4fae-7dec-11d0-a765-00a0c91e6bf6
invalid: f81d4fae-7dec-11d0-a765-00a0c91e6bf
invalid: not-a-uuid
f81d4fae
```

Always parse IDs that come from outside (URLs, JSON, headers) with `uuid.Parse` and reject errors **before** using them, for example before a database query. Store and compare the parsed `uuid.UUID`, not the string, so that `F81D...` and `f81d...` are the same ID.

### 22.3 v4 or v7?

| | v4 (`New`, `NewV4`) | v7 (`NewV7`) |
| --- | --- | --- |
| Content | 122 random bits | 48-bit Unix milliseconds + random |
| Sort order | random | **increases over time** |
| Reveals creation time | no | **yes**, to the millisecond |
| As database primary key | scattered inserts: index fragmentation and poor cache locality in B-trees | inserts at the end of the index, like an auto-increment ID |
| Use for | tokens-like IDs, anything that must not leak timing | database keys, log/event IDs, anything you sort by creation |

```go
package main

import (
	"encoding/binary"
	"fmt"
	"slices"
	"time"
	"uuid"
)

// v7Time extracts the creation time from a version 7 UUID.
func v7Time(u uuid.UUID) time.Time {
	ms := binary.BigEndian.Uint64(append([]byte{0, 0}, u[:6]...))
	return time.UnixMilli(int64(ms))
}

func main() {
	var ids []uuid.UUID
	for range 5 {
		ids = append(ids, uuid.NewV7())
	}
	// v7 UUIDs generated in order are already sorted (unless the clock goes backwards)
	fmt.Println(slices.IsSortedFunc(ids, uuid.UUID.Compare))

	created := v7Time(ids[0])
	fmt.Println(time.Since(created) < time.Minute)

	v4s := []uuid.UUID{uuid.NewV4(), uuid.NewV4(), uuid.NewV4(), uuid.NewV4(), uuid.NewV4()}
	fmt.Println(len(v4s)) // v4 order is random: IsSortedFunc would usually be false
}
```

Output:

```text
true
true
5
```

**UUIDs are identifiers, not secrets.** A v4 UUID is hard to guess, but do not rely on it as an access token: it may end up in logs, URLs and referrer headers. For secrets use `crypto/rand.Text()` ([section 19.1](#191-secure-randomness-cryptorand)). A v7 UUID additionally reveals when the record was created.

### 22.4 UUIDs in JSON, maps and databases

```go
package main

import (
	"encoding/json"
	"fmt"
	"uuid"
)

type Order struct {
	ID       uuid.UUID  `json:"id"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"` // optional: pointer
	Ref      uuid.UUID  `json:"ref,omitzero"`        // omitted when Nil
}

func main() {
	o := Order{ID: uuid.MustParse("0192f7a0-7c1e-7cc2-9a8e-3b5f0e5b2c11")}
	b, _ := json.Marshal(o)
	fmt.Println(string(b)) // TextMarshaler: encoded as a string

	var back Order
	err := json.Unmarshal([]byte(`{"id":"0192F7A0-7C1E-7CC2-9A8E-3B5F0E5B2C11"}`), &back)
	fmt.Println(back.ID == o.ID, err)

	err = json.Unmarshal([]byte(`{"id":"bogus"}`), &back)
	fmt.Println(err != nil)

	// as map keys
	seen := map[uuid.UUID]bool{o.ID: true}
	fmt.Println(seen[uuid.MustParse("0192f7a0-7c1e-7cc2-9a8e-3b5f0e5b2c11")])
}
```

Output:

```text
{"id":"0192f7a0-7c1e-7cc2-9a8e-3b5f0e5b2c11"}
true <nil>
true
true
```

**Databases:** the standard `uuid.UUID` does not implement `database/sql`'s `Scanner` and `driver.Valuer`. Pass `u.String()` (for `TEXT`/`UUID` columns in PostgreSQL) or `u[:]` (for `BINARY(16)` columns in MySQL) as query arguments, and parse what you scan back. Many drivers also accept `[16]byte` directly; check your driver's documentation. Store UUIDs in a native 16-byte type rather than a 36-character string where possible.

### 22.5 Migrating from `github.com/google/uuid`

| `github.com/google/uuid` | standard `uuid` (Go 1.27+) |
| --- | --- |
| `uuid.New()` | `uuid.New()` |
| `uuid.NewRandom()` (returns error) | `uuid.NewV4()` (no error) |
| `uuid.NewV7()` (returns error) | `uuid.NewV7()` (no error) |
| `uuid.Parse(s)`, `uuid.MustParse(s)` | same |
| `uuid.Nil` (variable) | `uuid.Nil()` (function) |
| `u.Version()`, `u.Time()`, v1/v3/v5/v6 | not provided; keep the third-party package if you need them |
| `u.Value()`, `u.Scan()` for `database/sql` | not provided; convert to string or bytes |

Both types are `[16]byte`, so you can convert between them directly: `stduuid.UUID(googleID)`.

### 22.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Storing UUIDs as strings and comparing them with `==` | Parse to `uuid.UUID`; case and format differences disappear |
| Using UUIDs as secret tokens | `crypto/rand.Text()` |
| Using v4 as a clustered database primary key on large tables | v7 |
| Exposing v7 IDs where creation time is sensitive | v4 |
| Trusting an ID from a request without `Parse` | Validate first; return 400 on error |
| Writing `uuid.Nil` (the third-party variable) with the std package | `uuid.Nil()` |

### 22.7 Practice

1. Write HTTP middleware that reads `X-Request-ID`, keeps it if it parses as a UUID, otherwise generates a v7, and adds it to the response and to a `slog` logger.
2. Generate 1 000 000 v7 UUIDs and check they are strictly increasing. What happens if you generate them in parallel goroutines?
3. Write `func shortID(u uuid.UUID) string` that encodes the 16 bytes with `base64.RawURLEncoding` (22 characters) and its inverse.
4. Store and load UUIDs with `database/sql` and SQLite using a `BLOB` column.
5. Explain why `uuid.New()` might change from v4 to another version in a future Go release, and when your code should call `NewV4` explicitly instead.

---

## 23. Hashing and hash/maphash

[Section 19](#19-crypto-essentials) covered **cryptographic** hashes (SHA-256), which are designed to resist attackers. This section covers **non-cryptographic** hashes: much faster functions for checksums, hash tables, sharding, caches and Bloom filters, where nobody is trying to forge a collision (or where a random seed protects you).

| Package | Output | Stable across runs and machines? | Use for |
| --- | --- | --- | --- |
| `hash/crc32` | 32 bits | yes (standardized) | detecting accidental corruption: zip, gzip, PNG, network frames |
| `hash/crc64` | 64 bits | yes | corruption checks on large data |
| `hash/adler32` | 32 bits | yes | zlib; faster but weaker than CRC |
| `hash/fnv` | 32, 64, 128 bits | yes | simple, stable hashing of small keys: sharding, IDs |
| `hash/maphash` | 64 bits | **no** (random seed per process) | in-memory hash tables, Bloom filters, dedup within one process |
| `crypto/sha256` | 256 bits | yes | anything adversarial: content IDs, integrity against tampering |

### 23.1 The `hash` interfaces

All hash implementations share small interfaces from package `hash`:

```go
type Hash interface {
	io.Writer              // add more data; never returns an error
	Sum(b []byte) []byte   // append the current digest to b (does not reset)
	Reset()                // back to the initial state
	Size() int             // digest size in bytes
	BlockSize() int
}
type Hash32 interface { Hash; Sum32() uint32 }
type Hash64 interface { Hash; Sum64() uint64 }
type Cloner interface { Hash; Clone() (Cloner, error) } // Go 1.25+
```

Because a hash is an `io.Writer`, you can hash a file with `io.Copy(h, f)`, or hash while copying with `io.MultiWriter(dst, h)`.

### 23.2 Checksums: CRC-32, CRC-64 and Adler-32

```go
package main

import (
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"io"
	"strings"
)

func main() {
	data := []byte("The quick brown fox jumps over the lazy dog")

	fmt.Printf("crc32 IEEE:       %08x\n", crc32.ChecksumIEEE(data))
	castagnoli := crc32.MakeTable(crc32.Castagnoli) // CRC-32C: iSCSI, ext4, hardware accelerated
	fmt.Printf("crc32 Castagnoli: %08x\n", crc32.Checksum(data, castagnoli))
	fmt.Printf("crc64 ECMA:       %016x\n", crc64.Checksum(data, crc64.MakeTable(crc64.ECMA)))
	fmt.Printf("adler32:          %08x\n", adler32.Checksum(data))

	// streaming: same result as one-shot
	h := crc32.NewIEEE()
	io.Copy(h, strings.NewReader(string(data)))
	fmt.Printf("streamed:         %08x\n", h.Sum32())

	// one flipped bit changes the checksum
	data[0] ^= 1
	fmt.Printf("corrupted:        %08x\n", crc32.ChecksumIEEE(data))

	// incremental update without re-reading the old data
	c := crc32.ChecksumIEEE([]byte("hello "))
	c = crc32.Update(c, crc32.IEEETable, []byte("world"))
	fmt.Println(c == crc32.ChecksumIEEE([]byte("hello world")))
}
```

Output:

```text
crc32 IEEE:       414fa339
crc32 Castagnoli: 22620404
crc64 ECMA:       5b5eb8c2e54aa1c4
adler32:          5bdc0fda
streamed:         414fa339
corrupted:        065c55c2
true
```

CRCs are excellent at catching **accidental** errors (bit flips, truncation) and are hardware-accelerated on modern CPUs, but anyone can craft data with a chosen CRC. Never use them to detect **deliberate** tampering; use HMAC or a signature for that.

### 23.3 FNV: a simple stable hash

FNV-1a is tiny, fast for short inputs, and gives the **same result everywhere, forever**. That makes it suitable for things that must agree across processes and restarts, such as choosing a shard for a key.

```go
package main

import (
	"fmt"
	"hash/fnv"
)

func shardFor(key string, shards int) int {
	h := fnv.New32a() // prefer the "a" variants (FNV-1a): better distribution
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(shards))
}

func main() {
	for _, k := range []string{"user:1", "user:2", "user:3", "order:99"} {
		fmt.Println(k, "-> shard", shardFor(k, 4))
	}

	h64 := fnv.New64a()
	h64.Write([]byte("hello"))
	fmt.Printf("%016x\n", h64.Sum64())

	h128 := fnv.New128a()
	h128.Write([]byte("hello"))
	fmt.Printf("%x\n", h128.Sum(nil))
}
```

Output:

```text
user:1 -> shard 3
user:2 -> shard 2
user:3 -> shard 1
order:99 -> shard 1
a430d84680aabd0b
e3e1efd54283d94f7081314b599d31b3
```

**Modulo sharding moves almost every key when the number of shards changes.** If you add a shard to a cache cluster, `hash % 4` and `hash % 5` disagree for about 80% of keys. Use **consistent hashing** or **rendezvous hashing** (hash each `key+server` pair and pick the highest) to move only about 1/n of the keys.

FNV is not seeded, so an attacker who controls the keys can make them collide. For hash tables fed with user input, use `maphash`.

### 23.4 `hash/maphash`: fast, seeded hashing for in-memory structures

`maphash` exposes the same fast hash function that Go's built-in maps use. Every hash is computed with a **seed**. Seeds are random, so:

- results are **consistent within a process** for the same seed, and
- results are **different in every process**, which defeats "hash flooding" attacks (an attacker sending many keys that collide to make your hash table slow).

Never store `maphash` values on disk or send them to another process; they are meaningless there.

```go
package main

import (
	"fmt"
	"hash/maphash"
)

type Point struct{ X, Y int }

func main() {
	seed := maphash.MakeSeed()

	// one-shot functions
	a := maphash.String(seed, "hello")
	b := maphash.Bytes(seed, []byte("hello"))
	fmt.Println(a == b) // same seed, same bytes: same hash

	// any comparable value (Go 1.24+)
	p1 := maphash.Comparable(seed, Point{1, 2})
	p2 := maphash.Comparable(seed, Point{1, 2})
	fmt.Println(p1 == p2)

	// a different seed gives a different hash (with overwhelming probability)
	fmt.Println(maphash.String(maphash.MakeSeed(), "hello") != a)

	// streaming with maphash.Hash
	var h maphash.Hash
	h.SetSeed(seed)
	h.WriteString("hel")
	h.WriteString("lo")
	fmt.Println(h.Sum64() == a)

	// mix several fields into one hash
	h.Reset()
	maphash.WriteComparable(&h, Point{3, 4}) // Go 1.24+
	h.WriteString("label")
	fmt.Println(h.Sum64() != 0)
}
```

Output:

```text
true
true
true
true
true
```

Notes:

- The zero `maphash.Hash` picks a random seed on first use. Call `SetSeed` when several hashes must be comparable.
- `maphash.Comparable` on a value that contains pointers hashes the **pointer address**, not the data pointed to (just like `==`). For floats, `+0` and `-0` hash equally; `NaN`s hash to random values (because `NaN != NaN`).
- A `maphash.Hash` is not safe for concurrent use; seeds and the one-shot functions are.

### 23.5 `maphash.Hasher` and `ComparableHasher` (Go 1.27+)

Go 1.27 added a standard interface that connects **values** to **hash-based data structures** you write yourself (custom hash tables, Bloom filters, caches):

```go
type Hasher[T any] interface {
	Hash(*maphash.Hash, T) // feed the value's identity into the hash
	Equal(x, y T) bool     // must be consistent with Hash
}
```

`maphash.ComparableHasher[T]` implements it for any comparable type using `==`. Write your own `Hasher` when equality should be different, for example case-insensitive strings, or a struct compared by ID only. The invariant: **if `Equal(x, y)` then `x` and `y` must hash the same.**

A Bloom filter that works with any `Hasher`:

```go
package main

import (
	"fmt"
	"hash/maphash"
	"strings"
)

// Bloom answers "definitely not present" or "probably present".
type Bloom[T any, H maphash.Hasher[T]] struct {
	bits   []uint64
	k      int
	seeds  []maphash.Seed
	hasher H
}

func NewBloom[T any, H maphash.Hasher[T]](nbits, k int, hasher H) *Bloom[T, H] {
	seeds := make([]maphash.Seed, k)
	for i := range seeds {
		seeds[i] = maphash.MakeSeed()
	}
	return &Bloom[T, H]{bits: make([]uint64, (nbits+63)/64), k: k, seeds: seeds, hasher: hasher}
}

func (b *Bloom[T, H]) positions(v T) []uint64 {
	pos := make([]uint64, b.k)
	n := uint64(len(b.bits) * 64)
	for i, s := range b.seeds {
		var h maphash.Hash
		h.SetSeed(s)
		b.hasher.Hash(&h, v)
		pos[i] = h.Sum64() % n
	}
	return pos
}

func (b *Bloom[T, H]) Add(v T) {
	for _, p := range b.positions(v) {
		b.bits[p/64] |= 1 << (p % 64)
	}
}

func (b *Bloom[T, H]) MayContain(v T) bool {
	for _, p := range b.positions(v) {
		if b.bits[p/64]&(1<<(p%64)) == 0 {
			return false
		}
	}
	return true
}

// CaseInsensitive treats "Go" and "GO" as the same value.
type CaseInsensitive struct{}

func (CaseInsensitive) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (CaseInsensitive) Equal(x, y string) bool         { return strings.ToLower(x) == strings.ToLower(y) }

func main() {
	ints := NewBloom(1024, 3, maphash.ComparableHasher[int]{})
	ints.Add(42)
	fmt.Println(ints.MayContain(42), ints.MayContain(7))

	words := NewBloom(1024, 3, CaseInsensitive{})
	words.Add("Gopher")
	fmt.Println(words.MayContain("GOPHER"), words.MayContain("rust"))
}
```

Example output (`false` answers are guaranteed; a rare `true` for an absent value is a false positive):

```text
true false
true false
```

### 23.6 Choosing a hash

| Need | Choose |
| --- | --- |
| A map or set in your program | the built-in `map` (it already uses maphash internally) |
| A custom in-memory hash table, Bloom filter, sketch | `hash/maphash` (with `Hasher` in Go 1.27+) |
| Pick a shard/partition consistently across servers | `fnv.New64a` (or xxhash from a library) + consistent hashing |
| Detect accidental corruption in files or packets | `crc32` (Castagnoli if you choose), `crc64` |
| Content-addressed storage, dedup across machines, integrity vs attackers | `crypto/sha256` |
| Authenticate a message | HMAC (section 19.3) |
| Store a password | Argon2id/bcrypt/PBKDF2 (section 19.4) |

### 23.7 Common mistakes

| Mistake | Fix |
| --- | --- |
| Persisting `maphash` values | Use FNV, CRC or SHA-256 for anything stored or shared |
| CRC or FNV to detect tampering | HMAC or a signature |
| `hash % n` sharding with a changing `n` | Consistent or rendezvous hashing |
| Forgetting `Reset` when reusing a `hash.Hash` | `h.Reset()` before the next input |
| Expecting `Sum` to return only the digest | `Sum(b)` appends to `b`; pass `nil` |
| A custom `Hasher` whose `Hash` and `Equal` disagree | Hash exactly the canonical form that `Equal` compares |
| Unseeded hashing of user-controlled keys in a hash table | `maphash` with a random seed |

### 23.8 Practice

1. Write `fileCRC32(path string) (uint32, error)` that streams the file and compare it with the `crc32` stored in a zip archive entry.
2. Implement rendezvous hashing: given a key and a list of servers, pick the server with the highest `fnv64a(key + server)`. Show how many keys move when a server is added.
3. Write a `Hasher` for a `struct{ ID int; Name string }` that compares by `ID` only, and use it with the Bloom filter.
4. Build a simple generic hash set `Set[T any, H maphash.Hasher[T]]` with separate chaining.
5. Measure how often the Bloom filter in 23.5 gives false positives after adding 100, 500 and 1000 random ints.

---

## 24. unique and weak

> **Requires Go 1.23+ for `unique` and Go 1.24+ for `weak` and `runtime.AddCleanup`.**

These two small packages give you control over memory that used to need `unsafe` tricks or third-party code:

| Package | Gives you | Use for |
| --- | --- | --- |
| `unique` (Go 1.23) | **interning**: one canonical copy of each distinct value, and a cheap `Handle` to it | many repeated strings or keys (tags, label names, hostnames, enum-like strings) |
| `weak` (Go 1.24) | **weak pointers**: a pointer that does not keep its target alive | caches and side tables that must not cause memory leaks |
| `runtime.AddCleanup` (Go 1.24) | run a function after an object becomes unreachable | releasing non-memory resources, removing cache entries |

These are advanced tools. Reach for them when profiling shows memory or comparison cost in exactly these patterns.

### 24.1 `unique`: interning values

`unique.Make(v)` returns a `unique.Handle[T]`. Two handles are equal (`==`) **if and only if** the values used to make them are equal. The package keeps one canonical copy of each value in a global, concurrent-safe table.

```go
package main

import (
	"fmt"
	"strings"
	"unique"
)

func main() {
	// two equal strings built separately: different memory
	a := strings.Repeat("us-east-", 2)
	b := "us-east-" + "us-east-"

	ha := unique.Make(a)
	hb := unique.Make(b)
	hc := unique.Make("eu-west-1")

	fmt.Println(ha == hb, ha == hc) // compares a single pointer: O(1), however long the string
	fmt.Println(ha.Value())         // get the canonical value back

	// works for any comparable type
	type key struct {
		Host string
		Port int
	}
	k1 := unique.Make(key{"db", 5432})
	k2 := unique.Make(key{"db", 5432})
	fmt.Println(k1 == k2, k1.Value().Port)

	// handles are comparable, so they make good map keys
	counts := map[unique.Handle[string]]int{}
	for _, region := range []string{"eu-west-1", "us-east-1", "eu-west-1"} {
		counts[unique.Make(region)]++
	}
	fmt.Println(counts[unique.Make("eu-west-1")], len(counts))
}
```

Output:

```text
true false
us-east-us-east-
true 5432
2 2
```

Why it helps:

- **Memory:** a million records that each hold their own copy of `"application/json"` store a million strings. With handles they store a million **pointers** to one string.
- **Speed:** comparing two handles compares one pointer, regardless of the value's size. Map lookups with handle keys hash a pointer instead of a long string.
- **Automatic cleanup:** when no handle to a value remains, the canonical copy can be garbage collected. You never "un-intern". (Go 1.25 made this reclamation more eager and parallel.)

The standard library uses it: `net/netip.Addr` interns its IPv6 zone strings with `unique`.

Rules and edge cases:

- `T` must be **comparable**. Making a handle hashes the value and may allocate; do it once when data enters your program (parsing), not in hot loops.
- A `Handle` is only meaningful **inside one process**. Do not serialize it; serialize `h.Value()`.
- If `T` contains pointers, equality is pointer equality, exactly like `==`.
- The zero `Handle[T]` is not a handle of any value; calling `Value()` on it panics. Treat it as "absent".
- Interning values that are mostly unique (UUIDs, timestamps) wastes time and memory; interning pays off for **repeated** values.

### 24.2 A realistic interning example

```go
package main

import (
	"fmt"
	"strings"
	"unique"
)

type LogLine struct {
	Service unique.Handle[string] // few distinct values, repeated millions of times
	Level   unique.Handle[string]
	Message string // mostly unique: not interned
}

func parse(line string) LogLine {
	parts := strings.SplitN(line, " ", 3)
	return LogLine{
		Service: unique.Make(parts[0]),
		Level:   unique.Make(parts[1]),
		Message: parts[2],
	}
}

func main() {
	input := []string{
		"api ERROR timeout calling db",
		"worker INFO job 17 done",
		"api INFO request ok",
		"api ERROR bad gateway",
	}
	apiErrors := 0
	api, errLevel := unique.Make("api"), unique.Make("ERROR")
	for _, l := range input {
		ll := parse(l)
		if ll.Service == api && ll.Level == errLevel { // pointer comparisons
			apiErrors++
		}
	}
	fmt.Println("api errors:", apiErrors)
}
```

Output:

```text
api errors: 2
```

### 24.3 `weak`: pointers that do not keep objects alive

A normal pointer keeps its target alive: as long as you hold it, the garbage collector cannot free the object. A **weak pointer** (`weak.Pointer[T]`) refers to an object **without** keeping it alive. When the last normal (strong) pointer disappears, the object can be collected, and the weak pointer's `Value()` then returns `nil`.

```go
package main

import (
	"fmt"
	"runtime"
	"weak"
)

type Blob struct{ data [1 << 20]byte } // 1 MiB

func main() {
	strong := &Blob{}
	wp := weak.Make(strong)

	fmt.Println(wp.Value() == strong) // alive: Value returns the original pointer

	runtime.GC()
	fmt.Println(wp.Value() != nil) // still referenced by strong
	runtime.KeepAlive(strong)      // (strong is used up to here)

	strong = nil // drop the only strong reference
	runtime.GC()
	fmt.Println(wp.Value() == nil) // collected: the weak pointer now reports nil

	// weak pointers to the same object are equal
	x := &Blob{}
	fmt.Println(weak.Make(x) == weak.Make(x))
	runtime.KeepAlive(x)
}
```

Output:

```text
true
true
true
true
```

API summary:

| Call | Meaning |
| --- | --- |
| `weak.Make(p *T) weak.Pointer[T]` | create a weak pointer (`weak.Make(nil)` gives a pointer whose `Value` is nil) |
| `wp.Value() *T` | the object if still alive, otherwise `nil`. Store the result in a variable and check it once |
| `wp1 == wp2` | true if made from the same object, even after it was collected |

**Always check `Value()` for nil, every time.** The object may be collected at any moment between two calls. Read it once into a local variable (a strong pointer), use that, and do not call `Value()` again.

### 24.4 `runtime.AddCleanup`: react when an object dies

`runtime.AddCleanup(ptr, fn, arg)` (Go 1.24+) schedules `fn(arg)` to run **after** `ptr`'s object becomes unreachable. It replaces the older, error-prone `runtime.SetFinalizer`:

| | `runtime.SetFinalizer` | `runtime.AddCleanup` (Go 1.24+) |
| --- | --- | --- |
| Number per object | one | many |
| Receives the object | yes (and can resurrect it) | **no**: receives a separate `arg`, so the object cannot be resurrected |
| Delays collection | yes, by at least one GC cycle | no |
| Works with cycles | no (leaks) | yes |

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

type Conn struct {
	fd  int
	buf [64]byte // see the note below about tiny objects
}

func main() {
	done := make(chan int, 1)

	c := &Conn{fd: 7}
	// arg (c.fd) must NOT be or reference c itself, or c can never be collected
	runtime.AddCleanup(c, func(fd int) {
		done <- fd // e.g. close the OS file descriptor
	}, c.fd)

	c = nil // unreachable now
	for i := 0; i < 50; i++ {
		runtime.GC()
		select {
		case fd := <-done:
			fmt.Println("cleanup ran for fd", fd)
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
	fmt.Println("cleanup has not run yet")
}
```

Output:

```text
cleanup ran for fd 7
```

**Tiny objects:** objects of about 16 bytes or less without pointers (like a bare `struct{ fd int }`) may share a memory block with other tiny objects, and then their cleanups may never run. That is why `Conn` above has a buffer. Attach cleanups to real, reasonably sized objects.

Cleanups run on a separate goroutine, at an **unspecified time** after collection, and **may never run** (for example if the program exits first). Never rely on them for correctness: always provide an explicit `Close` method, and use a cleanup only as a safety net, the way `os.File` does.

### 24.5 Putting them together: a cache that never leaks

A common problem: a cache maps keys to large objects, but the cache itself keeps every object alive forever. With `weak` and `AddCleanup` the cache holds entries only while someone else is using them, and removes its own map entry when an object dies.

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"
)

type Image struct {
	Name   string
	Pixels []byte
}

type Cache struct {
	mu sync.Mutex
	m  map[string]weak.Pointer[Image]
}

func NewCache() *Cache { return &Cache{m: map[string]weak.Pointer[Image]{}} }

func (c *Cache) Get(name string, load func(string) *Image) *Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wp, ok := c.m[name]; ok {
		if img := wp.Value(); img != nil { // read ONCE into a strong pointer
			return img
		}
	}
	img := load(name)
	wp := weak.Make(img)
	c.m[name] = wp
	runtime.AddCleanup(img, func(name string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.m[name] == wp { // do not delete a newer entry for the same name
			delete(c.m, name)
		}
	}, name)
	return img
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}

func main() {
	loads := 0
	load := func(name string) *Image {
		loads++
		return &Image{Name: name, Pixels: make([]byte, 1<<20)}
	}

	c := NewCache()
	a := c.Get("cat.png", load)
	b := c.Get("cat.png", load) // served from the cache while a is alive
	fmt.Println(a == b, loads)

	a, b = nil, nil // nobody uses the image any more
	for i := 0; i < 20 && c.Len() > 0; i++ {
		runtime.GC()
		time.Sleep(10 * time.Millisecond) // give the cleanup goroutine time to run
	}
	fmt.Println("entries after GC:", c.Len())

	c.Get("cat.png", load) // loaded again
	fmt.Println("loads:", loads)
}
```

Output:

```text
true 1
entries after GC: 0
loads: 2
```

This is a cache of **live** objects (deduplication: everyone who asks for `cat.png` while it is in use gets the same object). It does not keep unused objects around "just in case"; for that you still need a size- or time-bounded cache (LRU, [section 21.4](#214-containerlist-and-an-lru-cache)).

### 24.6 Common mistakes

| Mistake | Fix |
| --- | --- |
| Interning mostly-unique values | Intern only values that repeat |
| Storing or sending `unique.Handle` values | Store `h.Value()` |
| Calling `wp.Value()` twice and assuming the same result | Read once into a local variable |
| Passing the object itself (or a closure capturing it) to `AddCleanup` | Pass only the data the cleanup needs, as `arg` |
| Relying on cleanups to release resources | Explicit `Close`; cleanup only as a backstop |
| Using `SetFinalizer` in new code | `runtime.AddCleanup` |
| Expecting GC timing in tests to be exact | Loop with `runtime.GC()` and a timeout, as in 24.5 |

### 24.7 Practice

1. Parse a large CSV where one column has only ~50 distinct values. Measure heap usage (`runtime.ReadMemStats`) with and without `unique.Make` on that column.
2. Write a function that groups `[]string` by interned handle and returns the counts, and compare its speed with a `map[string]int` for long strings.
3. Build a `Canonicalizer[T any]` for **non-comparable** types (e.g. structs with slices) using a `map[uint64][]weak.Pointer[T]` keyed by a content hash.
4. Add a `Stats()` method to the cache in 24.5 that reports hits, misses and live entries.
5. Write a test that proves a weak pointer becomes nil after its object is unreachable, without flakiness.

---

## Summary

- **fmt**: verbs, width, precision and flags control output; `%v`/`%+v`/`%#v`/`%T` print anything; types customise output with `String`, `Error`, `GoString` and `Format`; wrap errors with `%w`.
- **strings and bytes**: build with `strings.Builder`, split with `Cut`/`CutLast`/`CutPrefix`/`CutSuffix`, iterate with `Lines`/`SplitSeq`/`FieldsSeq`; remember that `Split("", ",")` is `[""]` and `Trim` takes a set of characters.
- **Unicode**: strings are bytes; count runes with `utf8`, classify with `unicode`, and remember that some characters are several runes.
- **bufio and io**: small interfaces (`Reader`, `Writer`) compose everything; process `n` bytes before `err`; flush buffered writers; raise `Scanner`'s 64 KiB limit for long lines; limit untrusted input.
- **Files**: `os.ReadFile`/`WriteFile` for small files, `OpenFile` flags for control, temp file + `Rename` for atomic writes, and `os.Root` whenever a path comes from outside.
- **Paths**: `filepath` for disk, `path` for URLs and `fs.FS`; write code against `fs.FS` to make it testable.
- **time**: compare with `Equal`, format with the reference time `2006-01-02 15:04:05`, keep UTC, embed `time/tzdata` in containers, and know that a day is not always 24 hours.
- **Numbers**: floats are approximate (NaN, -0, rounding); `math/big` for exact or huge values; `math/rand/v2` for simulations, `crypto/rand` for secrets.
- **Sorting**: `slices.Sort`/`SortFunc` with `cmp.Compare` and `cmp.Or`; stable sorts only when needed; never subtract in a comparator.
- **JSON**: struct tags, `omitzero`, strict decoding and `RawMessage` in v1; v2 (Go 1.27+) adds safer defaults, options per call and caller-supplied marshalers.
- **Other formats**: `encoding/csv` for real CSV, `xml` with tags, `gob` only between Go programs, the right base64 variant, `binary` for fixed-size numbers; implement `TextMarshaler` once to work everywhere.
- **regexp**: RE2 is linear-time but has no backreferences or lookarounds; compile once, anchor validators, escape user text with `QuoteMeta`.
- **Templates**: `html/template` for HTML (contextual escaping), never wrap user input in `template.HTML`, execute into a buffer.
- **slog**: structured key-value logs, `With` for context, `LevelVar` for runtime levels, `LogValuer` and `ReplaceAttr` to redact secrets.
- **flag**: flags before positional arguments, `-b=false` for booleans, `FlagSet` per subcommand, custom types via `Func`, `TextVar` and `Var`.
- **Processes**: no shell by default (safe), `CommandContext` + `WaitDelay` for timeouts, read pipes before `Wait`; handle `SIGINT`/`SIGTERM` with `signal.NotifyContext` for graceful shutdown.
- **Crypto**: `crypto/rand` for secrets, SHA-256 for hashing, HMAC + `hmac.Equal` for authentication, slow salted hashes for passwords, AES-GCM for encryption, Ed25519 for signatures, TLS for transport.
- **Compression**: always `Close` writers, limit decompressed size, validate archive paths (Zip Slip) and extract through `os.Root`.
- **Containers**: `container/heap` for priority queues (call `heap.Push`/`heap.Pop`), `container/list` + map for LRU caches.
- **uuid** (Go 1.27+): `NewV7` for database keys, `New`/`NewV4` otherwise, always `Parse` input, and never use UUIDs as secrets.
- **Hashing**: CRC for corruption, FNV for stable sharding, `maphash` (seeded, per process) for in-memory structures, SHA-256 against attackers.
- **unique and weak**: intern repeated values with `unique.Make`; use `weak.Pointer` and `runtime.AddCleanup` for caches that never leak.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can choose the right package for a task from the quick reference without looking.
- [ ] You can name at least one edge case for each package (for example `Split("", ",")`, `AddDate` on January 31, `omitempty` on `time.Time`).
- [ ] You have solved the practice questions in each section.
- [ ] You can write the examples again without looking.

---

[← 08.modules-in-depth](../08.modules-in-depth/README.md) | [↑ 02.advanced](../README.md) | [10.projects →](../10.projects/README.md)
