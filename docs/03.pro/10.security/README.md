# Security

> **Level:** Advanced · **Lessons:** 4 · Part of [03.pro](../README.md)
>
> Every program on this page was built, vetted and run with **Go 1.27.5**, and the output shown is the real output. Features that need a newer Go than 1.18 are marked with the version that added them. Third-party packages used: `golang.org/x/crypto` (password hashing) and `modernc.org/sqlite` (a pure-Go SQLite driver, for the SQL injection examples).

## Goal

Secure coding, input validation, secrets and dependency security.

Go gives you a strong starting point: memory safety, bounds checks, a standard library written with security in mind (`html/template` escapes by context, `crypto/tls` has safe defaults, `regexp` cannot be made to run forever), and a module system with a checksum database. None of that stops **logic** mistakes: trusting input, building SQL from strings, logging a password, leaving a server without timeouts, or depending on a compromised package. This topic teaches the habits and the standard-library tools that close those holes.

## Contents

- [Quick reference](#quick-reference)
- [1. Secure coding](#1-secure-coding)
  - [1.1 Think like an attacker first](#11-think-like-an-attacker-first)
  - [1.2 What Go protects you from, and what it does not](#12-what-go-protects-you-from-and-what-it-does-not)
  - [1.3 Data races are security bugs](#13-data-races-are-security-bugs)
  - [1.4 Integer overflow and conversions](#14-integer-overflow-and-conversions)
  - [1.5 Randomness](#15-randomness)
  - [1.6 Compare secrets in constant time](#16-compare-secrets-in-constant-time)
  - [1.7 Passwords: hash slowly, with a salt](#17-passwords-hash-slowly-with-a-salt)
  - [1.8 Cryptography: use the high-level tools](#18-cryptography-use-the-high-level-tools)
  - [1.9 TLS](#19-tls)
  - [1.10 Harden the HTTP server](#110-harden-the-http-server)
  - [1.11 CSRF: cross-site request forgery](#111-csrf-cross-site-request-forgery)
  - [1.12 Cookies and sessions](#112-cookies-and-sessions)
  - [1.13 Errors and logs must not leak](#113-errors-and-logs-must-not-leak)
  - [1.14 Denial of service: every resource needs a limit](#114-denial-of-service-every-resource-needs-a-limit)
  - [1.15 Files and the operating system](#115-files-and-the-operating-system)
  - [1.16 `unsafe`, cgo and reflection](#116-unsafe-cgo-and-reflection)
  - [1.17 Security tooling for your code](#117-security-tooling-for-your-code)
  - [1.18 Common mistakes](#118-common-mistakes)
  - [1.19 Practice](#119-practice)
- [2. Input validation and injection](#2-input-validation-and-injection)
  - [2.1 Validate at the boundary, with allowlists](#21-validate-at-the-boundary-with-allowlists)
  - [2.2 Parse, don't validate](#22-parse-dont-validate)
  - [2.3 Numbers](#23-numbers)
  - [2.4 Text: size, encoding, invisible characters](#24-text-size-encoding-invisible-characters)
  - [2.5 JSON: strict decoding](#25-json-strict-decoding)
  - [2.6 SQL injection](#26-sql-injection)
  - [2.7 Command injection](#27-command-injection)
  - [2.8 Path traversal](#28-path-traversal)
  - [2.9 Cross-site scripting (XSS): use `html/template`](#29-cross-site-scripting-xss-use-htmltemplate)
  - [2.10 Header, log and CRLF injection](#210-header-log-and-crlf-injection)
  - [2.11 URLs, redirects and SSRF](#211-urls-redirects-and-ssrf)
  - [2.12 Other formats](#212-other-formats)
  - [2.13 Fuzz your validators and parsers](#213-fuzz-your-validators-and-parsers)
  - [2.14 Common mistakes](#214-common-mistakes)
  - [2.15 Practice](#215-practice)
- [3. Secrets handling](#3-secrets-handling)
  - [3.1 Where secrets should come from](#31-where-secrets-should-come-from)
  - [3.2 A `Secret` type that cannot leak by accident](#32-a-secret-type-that-cannot-leak-by-accident)
  - [3.3 URLs, DSNs and errors that carry credentials](#33-urls-dsns-and-errors-that-carry-credentials)
  - [3.4 Logging and tracing](#34-logging-and-tracing)
  - [3.5 Panics and crash output](#35-panics-and-crash-output)
  - [3.6 Secrets in memory](#36-secrets-in-memory)
  - [3.7 Leaks through child processes and the environment](#37-leaks-through-child-processes-and-the-environment)
  - [3.8 Secrets in the binary and in the build](#38-secrets-in-the-binary-and-in-the-build)
  - [3.9 Keeping secrets out of git](#39-keeping-secrets-out-of-git)
  - [3.10 Storing and comparing secrets you issue](#310-storing-and-comparing-secrets-you-issue)
  - [3.11 Signing keys and rotation](#311-signing-keys-and-rotation)
  - [3.12 Secrets in tests and CI](#312-secrets-in-tests-and-ci)
  - [3.13 Common mistakes](#313-common-mistakes)
  - [3.14 Practice](#314-practice)
- [4. Dependency security](#4-dependency-security)
  - [4.1 The threats](#41-the-threats)
  - [4.2 `go.mod`, `go.sum` and the checksum database](#42-gomod-gosum-and-the-checksum-database)
  - [4.3 Know what you depend on](#43-know-what-you-depend-on)
  - [4.4 `govulncheck`: known vulnerabilities that you actually call](#44-govulncheck-known-vulnerabilities-that-you-actually-call)
  - [4.5 Updating dependencies safely](#45-updating-dependencies-safely)
  - [4.6 Choosing dependencies](#46-choosing-dependencies)
  - [4.7 Pinning, vendoring and reproducible builds](#47-pinning-vendoring-and-reproducible-builds)
  - [4.8 The toolchain is a dependency too](#48-the-toolchain-is-a-dependency-too)
  - [4.9 A CI pipeline for dependency security](#49-a-ci-pipeline-for-dependency-security)
  - [4.10 When a vulnerability is announced](#410-when-a-vulnerability-is-announced)
  - [4.11 Common mistakes](#411-common-mistakes)
  - [4.12 Practice](#412-practice)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## Quick reference

| You need to... | Use |
| --- | --- |
| Generate a token, key, session ID | `crypto/rand`: `rand.Text()` (Go 1.24+), `rand.Read(b)` |
| Compare secrets (tokens, MACs) | `subtle.ConstantTimeCompare(a, b) == 1`, `hmac.Equal` |
| Store passwords | `golang.org/x/crypto/bcrypt` or `argon2.IDKey`; never plain SHA-256 |
| Encrypt data | AES-GCM (`crypto/cipher.NewGCM`) with a random nonce, or `golang.org/x/crypto/nacl/secretbox` |
| Sign data | `crypto/hmac` with SHA-256; `crypto/ed25519` for public-key signatures |
| Query a database | placeholders: `db.QueryContext(ctx, "... WHERE id = ?", id)` |
| Run a program | `exec.CommandContext(ctx, "git", "log", "--", userArg)`; never `sh -c` with input |
| Open a file under a directory | `os.OpenRoot(dir)` then `root.Open(name)` (Go 1.24+) |
| Render HTML | `html/template`, never `text/template` |
| Limit request size | `http.MaxBytesReader(w, r.Body, n)` |
| Protect forms against CSRF | `http.NewCrossOriginProtection().Handler(mux)` (Go 1.25+) |
| Avoid slow-client attacks | set `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` on `http.Server` |
| Keep secrets out of logs | a `Secret` type with `String`, `LogValue`, `MarshalJSON` that redact |
| Find vulnerable dependencies | `govulncheck ./...` |
| Find security bugs in code | `gosec ./...`, `go vet ./...`, `go test -race ./...`, fuzzing |

---

## 1. Secure coding

### 1.1 Think like an attacker first

Before writing code, spend five minutes on a **threat model**: what are you protecting, from whom, and where does untrusted data enter?

| Question | Example answers for a web API |
| --- | --- |
| What is valuable? | user data, passwords, payment info, the database, the server itself (CPU, disk) |
| Who are the attackers? | anonymous internet users, logged-in users trying to see others' data, a compromised dependency |
| Where does untrusted data enter? (**trust boundaries**) | HTTP requests (path, query, headers, body, cookies), files uploaded, environment, database contents written by users, messages from other services, dependencies |
| What could go wrong? | **STRIDE**: Spoofing (fake identity), Tampering (change data), Repudiation (deny actions), Information disclosure (leaks), Denial of service, Elevation of privilege |

The [OWASP Top 10](https://owasp.org/www-project-top-ten/) lists the most common web risks: broken access control, cryptographic failures, injection, insecure design, misconfiguration, vulnerable components, authentication failures, integrity failures, logging failures and SSRF. Every section of this topic maps to at least one of them.

Principles that apply everywhere:

| Principle | Meaning |
| --- | --- |
| Least privilege | each component gets only the access it needs (DB user without DROP, container without root, file mode 0600) |
| Defense in depth | several layers, so one mistake is not a breach (validate **and** use placeholders **and** limit DB permissions) |
| Fail closed | on error, deny: if the permission check fails, the answer is "no" |
| Secure defaults | the easy way must be the safe way (your config structs too) |
| Minimise attack surface | fewer endpoints, dependencies, open ports, exported debug handlers |
| Do not roll your own crypto | use the standard library and well-reviewed packages |

### 1.2 What Go protects you from, and what it does not

| Class of bug | In C/C++ | In Go |
| --- | --- | --- |
| Buffer overflow, out-of-bounds read/write | memory corruption, code execution | **bounds-checked**: panics with `index out of range` |
| Use after free, double free | memory corruption | **impossible**: garbage collected |
| Uninitialised memory | leaks old data | every variable is **zeroed** |
| Format string attacks (`printf(user)`) | memory read/write | `fmt` never writes memory; `go vet` warns on non-constant format strings |
| Integer overflow | undefined behaviour | **defined**: wraps around silently. Still a logic bug (1.4) |
| Null pointer dereference | crash or exploit | panic (a crash = **denial of service**) |
| Regular expression DoS (catastrophic backtracking) | possible in PCRE | **impossible**: `regexp` is RE2, linear time |
| Data races | undefined behaviour | **can corrupt memory**: Go is only memory-safe for race-free programs (1.3) |
| `unsafe`, cgo, assembly | n/a | all of C's problems come back |
| Injection (SQL, shell, HTML), auth bugs, leaks, logic errors | possible | **just as possible**: the language cannot know your intent |

So in Go, most security bugs are **logic** bugs and **denial of service** bugs. A panic in a request handler is recovered by `net/http` (the connection is closed, the server keeps running), but a panic in a goroutine you started kills the **whole process**.

### 1.3 Data races are security bugs

A data race on a multi-word value (string, slice, interface) can produce a value that never existed: a string header with one goroutine's pointer and another's length. That can read memory out of bounds **even in Go**. Races on plain data cause logic bugs like double spending.

```go
package main

import (
	"fmt"
	"sync"
)

type Wallet struct {
	mu      sync.Mutex
	balance int
}

// Withdraw is a check-then-act: the check and the update must be atomic together.
func (w *Wallet) Withdraw(n int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.balance < n {
		return false
	}
	w.balance -= n
	return true
}

func main() {
	w := &Wallet{balance: 100}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for range 10 {
		wg.Go(func() {
			if w.Withdraw(100) {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("successful withdrawals:", ok, "balance:", w.balance)
}
```

Output:

```text
successful withdrawals: 1 balance: 0
```

Without the mutex, several goroutines can pass the `if` before any of them subtracts: the attacker withdraws 100 several times. Always run tests with `-race`, and remember that check-then-act sequences (`if exists { use }`, `if balance >= n { subtract }`) must be atomic, also in the **database** (use transactions, `UPDATE ... WHERE balance >= ?`, or `SELECT ... FOR UPDATE`).

### 1.4 Integer overflow and conversions

Go integers wrap around silently. Size computations from user input are the classic hole:

```go
package main

import (
	"errors"
	"fmt"
	"math"
)

// Bad: count*size can overflow and become small, passing the check.
func allocBad(count, size int32) (int32, bool) {
	total := count * size
	return total, total <= 1<<20 // "less than 1 MiB, OK"
}

var errTooLarge = errors.New("too large")

// Good: check before multiplying, in a wide type.
func alloc(count, size int32) (int64, error) {
	if count < 0 || size < 0 {
		return 0, errors.New("negative size")
	}
	total := int64(count) * int64(size)
	if total > 1<<20 {
		return 0, errTooLarge
	}
	return total, nil
}

func main() {
	fmt.Println(allocBad(65536, 65537)) // 4295032832 wraps to 65536
	fmt.Println(alloc(65536, 65537))

	// Conversions truncate silently too.
	big := int64(math.MaxInt32) + 2
	fmt.Println(int32(big)) // becomes negative

	var u uint8 = 0
	u--
	fmt.Println(u) // wraps to 255
}
```

Output:

```text
65536 true
0 too large
-2147483647
255
```

Rules:

- Validate ranges **before** arithmetic; compute sizes in `int64`/`uint64` or use `math/bits.Mul64` to detect overflow.
- Parse with the exact bit size you need: `strconv.ParseInt(s, 10, 32)` returns an error (`value out of range`) instead of wrapping.
- Be careful converting between signed and unsigned, and from `int64` to `int` on 32-bit platforms.
- `gosec` rule G115 reports risky integer conversions.

### 1.5 Randomness

There are two kinds of random numbers in Go:

| Package | Predictable? | Use for |
| --- | --- | --- |
| `math/rand/v2` (and old `math/rand`) | **Yes**: an attacker who sees some outputs can predict the rest (or, for seeded generators, all of them) | simulations, shuffling a playlist, jitter, tests, load balancing |
| `crypto/rand` | No: reads from the operating system's secure source | tokens, keys, passwords, session IDs, nonces, salts, password-reset codes, anything an attacker must not guess |

```go
package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
)

func main() {
	// Go 1.24+: a random text string, 26 base32 characters = 130 bits.
	fmt.Println("rand.Text length:", len(rand.Text()))

	// Raw bytes, then encode.
	b := make([]byte, 32)
	rand.Read(b) // Go 1.24+: never returns an error; crashes the program if the OS fails
	fmt.Println("hex length:", len(hex.EncodeToString(b)))
	fmt.Println("base64url length:", len(base64.RawURLEncoding.EncodeToString(b)))

	// A uniform random number in [0, 1000000), e.g. a 6-digit code.
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	fmt.Println("6-digit code length:", len(fmt.Sprintf("%06d", n)))
}
```

Output:

```text
rand.Text length: 26
hex length: 64
base64url length: 43
6-digit code length: 6
```

Edge cases:

- **Modulo bias**: `int(b[0]) % 10` is not uniform (256 is not a multiple of 10). Use `rand.Int` (crypto) as above.
- **Enough bits**: session IDs and API tokens need at least 128 bits of randomness. A 6-digit code has only ~20 bits: OK for a one-time code **with** rate limiting and expiry, never as a long-lived secret.
- Before Go 1.24, `crypto/rand.Read` could return an error; check it if your `go.mod` says an older version.
- Since Go 1.26, the `random io.Reader` argument of many `crypto/...` key-generation functions is **ignored**: they always use the secure source. Tests that need deterministic keys use `testing/cryptotest.SetGlobalRandom`.
- `gosec` rule G404 flags `math/rand` use.

### 1.6 Compare secrets in constant time

`==` on strings or `bytes.Equal` stops at the **first** different byte. An attacker who can measure response time can guess a token byte by byte. Compare secrets with a constant-time function:

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
)

func checkToken(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func sign(key, msg []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(msg)
	return m.Sum(nil)
}

func main() {
	fmt.Println(checkToken("s3cr3t", "s3cr3t"), checkToken("s3cr3x", "s3cr3t"))

	key := []byte("server-side key")
	tag := sign(key, []byte("user=7"))
	fmt.Println(hmac.Equal(tag, sign(key, []byte("user=7")))) // constant time
	fmt.Println(hmac.Equal(tag, sign(key, []byte("user=8"))))
}
```

Output:

```text
true false
true
false
```

Edge case: `ConstantTimeCompare` returns immediately if the **lengths** differ, so the length leaks. For tokens of a fixed length that is fine. For variable-length secrets, compare fixed-length **hashes** of both values (`sha256.Sum256`) in constant time.

Since Go 1.24, `crypto/subtle.WithDataIndependentTiming(f)` additionally asks the CPU (currently arm64 only; a no-op elsewhere) for data-independent instruction timing while `f` runs; you need it only for hand-written cryptographic code.

### 1.7 Passwords: hash slowly, with a salt

Never store passwords in plain text, encrypted (the key will leak), or hashed with a fast hash like SHA-256 (GPUs try billions per second). Use a **slow, salted password hashing function**: bcrypt, scrypt or Argon2id.

```go
package main

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	// The hash contains the algorithm, the cost and the random salt.
	fmt.Println(strings.HasPrefix(string(hash), "$2a$10$"), len(hash))

	err = bcrypt.CompareHashAndPassword(hash, []byte("correct horse battery staple"))
	fmt.Println("right password:", err)

	err = bcrypt.CompareHashAndPassword(hash, []byte("Tr0ub4dor&3"))
	fmt.Println("wrong password:", errors.Is(err, bcrypt.ErrMismatchedHashAndPassword))

	// bcrypt uses at most 72 bytes; longer inputs are rejected by GenerateFromPassword.
	_, err = bcrypt.GenerateFromPassword([]byte(strings.Repeat("a", 73)), bcrypt.DefaultCost)
	fmt.Println(err)
}
```

Output:

```text
true 60
right password: <nil>
wrong password: true
bcrypt: password length exceeds 72 bytes
```

| Algorithm | Package | Notes |
| --- | --- | --- |
| **Argon2id** | `golang.org/x/crypto/argon2` (`argon2.IDKey`) | OWASP's first choice; you store salt and parameters yourself |
| **bcrypt** | `golang.org/x/crypto/bcrypt` | simple API, self-describing hash; 72-byte input limit |
| scrypt | `golang.org/x/crypto/scrypt` | memory-hard; you store salt and parameters |
| PBKDF2 | `crypto/pbkdf2` (Go 1.24+) | needed for FIPS 140 compliance; use ≥ 600,000 iterations with SHA-256 |

Also: rate-limit login attempts, compare usernames and passwords without revealing which one was wrong ("invalid username or password"), and re-hash with a higher cost when a user logs in with an old hash (bcrypt's `Cost(hash)` tells you the cost).

### 1.8 Cryptography: use the high-level tools

| Task | Use | Avoid |
| --- | --- | --- |
| Encrypt + authenticate data | AES-256-GCM (`cipher.NewGCM`), ChaCha20-Poly1305 (`x/crypto/chacha20poly1305`), `x/crypto/nacl/secretbox` | AES-CBC/CTR without a MAC, ECB mode, your own scheme |
| Hash for integrity | SHA-256, SHA-512, SHA-3 (`crypto/sha3`, Go 1.24+) | MD5, SHA-1 (broken for collisions) |
| Message authentication | HMAC-SHA-256 (`crypto/hmac`) | `sha256(key + msg)` (length-extension attack) |
| Signatures | Ed25519 (`crypto/ed25519`), ECDSA P-256; ML-DSA (`crypto/mldsa`, Go 1.27+) for post-quantum | RSA PKCS#1 v1.5 encryption (deprecated in Go 1.26) |
| Key derivation from a key | HKDF (`crypto/hkdf`, Go 1.24+) | using one key for several purposes |
| Key derivation from a password | Argon2id, scrypt, PBKDF2 | SHA-256(password) |
| Key exchange | X25519 (`crypto/ecdh`), ML-KEM (`crypto/mlkem`, Go 1.24+), TLS 1.3 | home-made Diffie-Hellman |

AES-GCM done right:

```go
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// seal encrypts and authenticates plaintext. The random nonce is stored in front.
func seal(key, plaintext, additional []byte) ([]byte, error) {
	block, err := aes.NewCipher(key) // 32-byte key = AES-256
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize()) // 12 bytes
	rand.Read(nonce)                       // a NEW random nonce for every message
	return gcm.Seal(nonce, nonce, plaintext, additional), nil
}

func open(key, sealed, additional []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(sealed) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, additional)
}

func main() {
	key := make([]byte, 32)
	rand.Read(key)

	// "additional data" is authenticated but not encrypted: bind the ciphertext to its owner.
	box, _ := seal(key, []byte("card=4111..."), []byte("user:7"))
	fmt.Println("overhead bytes:", len(box)-len("card=4111..."))

	pt, err := open(key, box, []byte("user:7"))
	fmt.Println(string(pt), err)

	_, err = open(key, box, []byte("user:8")) // moved to another user's record
	fmt.Println(err)

	box[20] ^= 1 // tampering is detected
	_, err = open(key, box, []byte("user:7"))
	fmt.Println(err)
}
```

Output:

```text
overhead bytes: 28
card=4111... <nil>
cipher: message authentication failed
cipher: message authentication failed
```

Critical edge case: **never reuse a nonce with the same key** in GCM; it reveals the XOR of the plaintexts and lets attackers forge messages. Random 96-bit nonces are safe for about 2³² messages per key; rotate keys before that, or use `cipher.NewGCMWithRandomNonce` (Go 1.24+), which generates and prepends the nonce for you.

### 1.9 TLS

`crypto/tls` has safe defaults; most mistakes are **turning them off**.

```go
// Never in production: accepts any certificate, so anyone can impersonate the server.
&tls.Config{InsecureSkipVerify: true}
```

Rules:

- Leave `MinVersion` at the default (TLS 1.2 for both clients and servers since Go 1.22) or raise it to `tls.VersionTLS13` if all your clients support it.
- Do not set `CipherSuites` unless you have a compliance reason; TLS 1.3 suites are not configurable anyway, and the defaults exclude weak ones (3DES and RSA key exchange are gone by default).
- For internal services with a private CA, set `RootCAs` to a pool containing **your** CA instead of skipping verification.
- For mutual TLS, set `ClientAuth: tls.RequireAndVerifyClientCert` and `ClientCAs`.
- Since Go 1.24, post-quantum hybrid key exchange (`X25519MLKEM768`) is on by default.
- Redirect HTTP to HTTPS and send `Strict-Transport-Security` (1.10).
- `golang.org/x/crypto/acme/autocert` gets and renews Let's Encrypt certificates automatically.

### 1.10 Harden the HTTP server

The zero `http.Server` has **no timeouts**. A client that opens connections and sends headers one byte per minute (Slowloris) can exhaust your file descriptors. A client that sends a 10 GB body can exhaust memory.

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'")
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

func upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10) // 1 KiB for this demo
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	}
	fmt.Fprintf(w, "got %d bytes", len(data))
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":8443",
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,  // Slowloris protection
		ReadTimeout:       30 * time.Second, // whole request, including body
		WriteTimeout:      30 * time.Second, // whole response
		IdleTimeout:       2 * time.Minute,  // keep-alive connections
		MaxHeaderBytes:    64 << 10,         // default is 1 MiB
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /upload", upload)
	srv := newServer(securityHeaders(mux))
	fmt.Println("read header timeout:", srv.ReadHeaderTimeout)

	for _, size := range []int{100, 5000} {
		req := httptest.NewRequest("POST", "/upload", strings.NewReader(strings.Repeat("x", size)))
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, req)
		fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()), rec.Header().Get("X-Content-Type-Options"))
	}
}
```

Output:

```text
read header timeout: 5s
200 got 100 bytes nosniff
413 request body too large nosniff
```

Checklist for every server:

| Setting | Why |
| --- | --- |
| `ReadHeaderTimeout` | slow-header attacks (`go vet`-like linters such as `gosec` G112 flag servers without it) |
| `ReadTimeout`, `WriteTimeout` | slow body uploads/downloads. For streaming endpoints, use `http.ResponseController.SetReadDeadline`/`SetWriteDeadline` per request instead |
| `IdleTimeout` | idle keep-alive connections |
| `MaxHeaderBytes` | huge headers |
| `http.MaxBytesReader` on bodies | huge bodies; also limits `ParseForm` (which already caps url-encoded forms at 10 MB) |
| `ParseMultipartForm(maxMemory)` | large uploads spill to temp files; limit the body too |
| Rate limiting per client | brute force, scraping (`golang.org/x/time/rate`) |
| Do not expose `net/http/pprof` publicly | it leaks memory contents and lets anyone run CPU profiles; serve it on a separate localhost-only listener |
| Do not use `http.ListenAndServe` (no timeouts) in production | build an `http.Server` |
| Graceful shutdown | `srv.Shutdown(ctx)` on SIGTERM |

The same applies to **clients**: `http.DefaultClient` has no timeout. Use `&http.Client{Timeout: 10 * time.Second}` and limit response sizes with `io.LimitReader`.

### 1.11 CSRF: cross-site request forgery

If your site uses cookies for login, another site can make the user's browser send a `POST` to your site with those cookies. Go 1.25 added `http.CrossOriginProtection`, which rejects cross-origin non-safe requests using the browser's `Sec-Fetch-Site` and `Origin` headers, with no tokens:

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /transfer", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "transferred")
	})

	cop := http.NewCrossOriginProtection() // Go 1.25+
	if err := cop.AddTrustedOrigin("https://admin.example.com"); err != nil {
		panic(err)
	}
	h := cop.Handler(mux)

	try := func(name, site, origin string) {
		req := httptest.NewRequest("POST", "https://bank.example.com/transfer", nil)
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		fmt.Printf("%-22s %d\n", name, rec.Code)
	}
	try("same origin", "same-origin", "https://bank.example.com")
	try("evil site", "cross-site", "https://evil.example")
	try("trusted admin origin", "cross-site", "https://admin.example.com")
	try("curl (no headers)", "", "")
}
```

Output:

```text
same origin            200
evil site              403
trusted admin origin   200
curl (no headers)      200
```

Rules that go with it:

- **GET, HEAD and OPTIONS must never change state**; they are always allowed.
- Non-browser clients (curl, other services) send no such headers and are allowed, because they do not carry a victim's cookies. Authenticate them another way (API tokens).
- Set cookies with `SameSite=Lax` (or `Strict`) as a second layer.
- For older browsers or special flows, token-based CSRF libraries (`filippo.io/csrf`, `gorilla/csrf`) still exist.

### 1.12 Cookies and sessions

```go
http.SetCookie(w, &http.Cookie{
	Name:     "__Host-session", // __Host- prefix: Secure, Path=/, no Domain enforced by the browser
	Value:    sessionID,         // random, from crypto/rand; never user data
	Path:     "/",
	Secure:   true,               // HTTPS only
	HttpOnly: true,               // not readable from JavaScript (limits XSS damage)
	SameSite: http.SameSiteLaxMode,
	MaxAge:   int((12 * time.Hour).Seconds()),
})
```

- Store session data **on the server**, keyed by the random ID; or sign/encrypt it if you store it in the cookie.
- Create a **new** session ID after login (prevents session fixation) and delete it on logout.
- Check authorisation on **every** request, for **every** object: `GET /invoices/42` must check that invoice 42 belongs to the current user (**IDOR**, the most common real-world bug, OWASP #1).

### 1.13 Errors and logs must not leak

```go
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{} // drop the time so the output is reproducible
		}
		return a
	},
}))

func findUser() error {
	return fmt.Errorf("query users: %w (dsn=postgres://app:hunter2@10.0.0.5/prod)", sql.ErrConnDone)
}

func handler(w http.ResponseWriter, r *http.Request) {
	if err := findUser(); err != nil {
		// Bad: http.Error(w, err.Error(), 500) would send the internal details to the client.
		id := "req-7f3a" // in real code: from a request-ID middleware
		logger.Error("find user", "req", id, "err", errors.Unwrap(err))
		http.Error(w, "internal error (request "+id+")", http.StatusInternalServerError)
		return
	}
}

func main() {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest("GET", "/users/7", nil))
	fmt.Print(rec.Code, " ", rec.Body.String())
}
```

Output:

```text
level=ERROR msg="find user" req=req-7f3a err="sql: connection is already closed"
500 internal error (request req-7f3a)
```

Rules:

- Clients get a **generic** message plus a request ID; logs get the details.
- Logs are also a leak: never log passwords, tokens, session IDs, full credit card numbers, or connection strings with passwords. See [3. Secrets handling](#3-secrets-handling) for a `Secret` type that redacts itself.
- Do not include stack traces or panic values in responses.
- Use **different** errors for "not found" and "forbidden" in logs, but often the **same** response ("not found") to the client, so attackers cannot enumerate which IDs exist.

### 1.14 Denial of service: every resource needs a limit

| Resource | Attack | Limit |
| --- | --- | --- |
| Memory | huge body, huge JSON array, `make([]T, userN)` | `MaxBytesReader`, check `n` before `make`, stream instead of `ReadAll` |
| Decompression | a 10 KB gzip that expands to 10 GB ("zip bomb") | `io.LimitReader` on the **decompressed** stream; check `zip.File.UncompressedSize64` and do not trust it |
| CPU | expensive regexps on huge input, bcrypt cost from user input, deep recursion | input size limits, fixed costs, depth limits |
| Goroutines | one goroutine per request item without a bound | worker pools, semaphores |
| Connections, file descriptors | slow clients, leaked bodies | server timeouts, `resp.Body.Close()` |
| Disk | unlimited uploads, logs | quotas, rotation |
| Panics | nil map write, index out of range in your own goroutines | validate input; `recover` in goroutines you start |

```go
package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
)

var errTooBig = errors.New("decompressed data exceeds limit")

// gunzipLimited stops reading once more than max bytes come out.
func gunzipLimited(compressed []byte, max int64) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, max+1)) // read one extra byte to detect "too big"
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, errTooBig
	}
	return data, nil
}

func main() {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(make([]byte, 10<<20)) // 10 MiB of zeros
	zw.Close()
	fmt.Println("compressed size:", buf.Len())

	_, err := gunzipLimited(buf.Bytes(), 1<<20) // allow 1 MiB
	fmt.Println(err)
}
```

Output:

```text
compressed size: 20550
decompressed data exceeds limit
```

A 20 KB upload would have used 10 MiB of memory (and a real bomb uses gigabytes). The "read `max+1` bytes" trick distinguishes "exactly at the limit" from "over the limit".

### 1.15 Files and the operating system

- **Permissions**: create secrets and private data with `0600` (`os.WriteFile(p, data, 0o600)`), directories with `0700`/`0750`. The process `umask` can only remove bits.
- **Temporary files**: use `os.CreateTemp("", "upload-*")` and `os.MkdirTemp`; they pick unpredictable names and create the file exclusively (`O_EXCL`), which prevents symlink attacks in shared `/tmp`.
- **Path traversal**: never join user input to a directory and open it. Use `os.Root` (Go 1.24+), shown in [2.8](#28-path-traversal).
- **Symlink races** (TOCTOU, time of check to time of use): checking a path with `os.Stat` and then opening it is racy. Open first, then check the opened file with `f.Stat()`; or use `os.Root`.
- **Run as non-root** in containers; drop capabilities; use a read-only root filesystem.
- **Environment variables** are inherited by child processes ([3.7](#37-leaks-through-child-processes-and-the-environment)).

### 1.16 `unsafe`, cgo and reflection

- `unsafe` and cgo bring back C's memory bugs; keep such code small, reviewed, and fuzzed.
- The race detector cannot see inside C code.
- `reflect` cannot break memory safety, but it can call unexported methods' exported wrappers and set exported fields of user-controlled types; do not let input decide which method or field is used (`reflect.Value.MethodByName(userInput)`).
- `encoding/gob` should not decode data from untrusted sources without size limits (it was the source of several DoS CVEs); prefer JSON or protobuf at trust boundaries.
- Go 1.26 randomises the heap base address on 64-bit platforms, which makes memory-corruption exploits in cgo code harder. It does not make such bugs safe.

### 1.17 Security tooling for your code

| Tool | What it does | How |
| --- | --- | --- |
| `go vet` | finds suspicious code, including `printf` with non-constant format strings | `go vet ./...` |
| race detector | finds data races | `go test -race ./...`; also build a race-enabled binary for staging |
| fuzzing (Go 1.18+) | generates inputs that crash parsers and validators | `func FuzzParse(f *testing.F)` + `go test -fuzz=FuzzParse` |
| `gosec` | security linter: hard-coded credentials (G101), SQL string building (G201/G202), `math/rand` (G404), weak crypto (G401/G501), missing `ReadHeaderTimeout` (G112), file permissions (G302/G306), path traversal (G304), integer conversion (G115) | `go run github.com/securego/gosec/v2/cmd/gosec@latest ./...` or via `golangci-lint` |
| `govulncheck` | known vulnerabilities in dependencies **and the Go version** | [4.4](#44-govulncheck-known-vulnerabilities-that-you-actually-call) |
| `staticcheck` | bugs that often have security impact (ignored errors, deprecated crypto) | `staticcheck ./...` |
| CodeQL, Semgrep | data-flow analysis (input reaches SQL) | in CI |

Fuzzing example, a validator that must never panic and never accept something unsafe:

```go
func FuzzSafeName(f *testing.F) {
	for _, seed := range []string{"report.pdf", "../etc/passwd", "a/b", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		if SafeName(name) && !filepath.IsLocal(name) {
			t.Fatalf("SafeName accepted non-local path %q", name)
		}
	})
}
```

### 1.18 Common mistakes

| Mistake | Fix |
| --- | --- |
| `math/rand` for tokens | `crypto/rand` |
| `token == expected` | `subtle.ConstantTimeCompare` |
| SHA-256 for passwords | bcrypt / Argon2id |
| Reusing a GCM nonce | random nonce per message, or `NewGCMWithRandomNonce` |
| `InsecureSkipVerify: true` | trust your CA with `RootCAs` |
| `http.ListenAndServe(":80", mux)` in production | `http.Server` with timeouts |
| `io.ReadAll(r.Body)` with no limit | `http.MaxBytesReader` |
| `http.Error(w, err.Error(), 500)` | generic message, log the details |
| Checking only that a user is logged in | check that **this** user may access **this** object |
| Goroutines without `recover` in servers | recover and log, or use `errgroup` and handle errors |

### 1.19 Practice

1. Write a threat model (one table) for a URL-shortener service. List three trust boundaries and one STRIDE threat for each.
2. Write `func NewSessionID() string` and a test that checks length and that 10,000 IDs are unique.
3. Add the server settings from 1.10 to a server you wrote. Use `curl --limit-rate` or a small Go client to see the timeouts work.
4. Implement `Encrypt/Decrypt` for a `[]byte` field stored in a database, binding each ciphertext to its row ID with additional data. Write a test that moving the ciphertext to another row fails.

---
## 2. Input validation and injection

**Injection** happens when untrusted data is mixed into something that is later **interpreted**: a SQL query, a shell command, an HTML page, a file path, a URL, a log line, a template. The attacker's data escapes its slot and becomes code. The cure has two parts:

1. **Validate** input at the trust boundary: is it the right type, size, format and range?
2. **Keep data and code separate** where it is used: placeholders for SQL, argument lists for commands, context-aware escaping for HTML, `os.Root` for paths.

Validation alone is not enough (a valid name can be `O'Brien`), and separation alone is not enough (a valid SQL parameter can still be a 2 GB string). Do both.

### 2.1 Validate at the boundary, with allowlists

| Approach | Example | Verdict |
| --- | --- | --- |
| **Allowlist**: accept only known-good | username matches `^[a-z0-9_]{3,32}$`; sort column is one of `name`, `created_at` | **preferred** |
| Denylist: reject known-bad | reject input containing `'`, `<script>`, `../` | fragile: attackers find encodings you forgot |
| Sanitise: change the input to make it safe | strip tags, remove `../` | risky: `....//` becomes `../` after one pass |

Validate **once, at the edge**, and convert to a type that carries the guarantee (2.2). Check, in this order: size (cheap, protects the rest), encoding (valid UTF-8), syntax (format), semantics (ranges, existence, permissions).

### 2.2 Parse, don't validate

A validator that returns `bool` lets the caller forget to call it. A **parser** that returns a new type cannot be skipped: functions that need valid data take the type, not a `string`.

```go
package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Username is always valid: the only way to make one is ParseUsername.
type Username struct{ s string }

var usernameRE = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

func ParseUsername(raw string) (Username, error) {
	if len(raw) > 64 { // size first: cheap and protects the rest
		return Username{}, errors.New("username too long")
	}
	if !utf8.ValidString(raw) {
		return Username{}, errors.New("username is not valid UTF-8")
	}
	s := strings.ToLower(strings.TrimSpace(raw))
	if !usernameRE.MatchString(s) {
		return Username{}, fmt.Errorf("username %q: use 3-32 letters, digits or _", s)
	}
	return Username{s: s}, nil
}

func (u Username) String() string { return u.s }

func main() {
	for _, in := range []string{"  Gopher_42 ", "ab", "rm -rf /", "bad\xffutf8", strings.Repeat("a", 100)} {
		u, err := ParseUsername(in)
		fmt.Printf("%-12q -> %q %v\n", in[:min(len(in), 10)], u.String(), err)
	}
}
```

Output:

```text
"  Gopher_4" -> "gopher_42" <nil>
"ab"         -> "" username "ab": use 3-32 letters, digits or _
"rm -rf /"   -> "" username "rm -rf /": use 3-32 letters, digits or _
"bad\xffutf8" -> "" username is not valid UTF-8
"aaaaaaaaaa" -> "" username too long
```

Note the `^...$` anchors. Without them, `MatchString` succeeds if the pattern matches **anywhere**: `[a-z]{3}` matches `"abc; DROP TABLE"`. Go's `regexp` is linear-time (no ReDoS), but an unanchored pattern is still a validation bug.

### 2.3 Numbers

```go
package main

import (
	"fmt"
	"strconv"
)

func parsePageSize(s string) (int, error) {
	n, err := strconv.ParseInt(s, 10, 32) // base 10 only, must fit in 32 bits
	if err != nil {
		return 0, fmt.Errorf("page size %q: %w", s, err)
	}
	if n < 1 || n > 100 { // semantic range
		return 0, fmt.Errorf("page size %d: must be 1-100", n)
	}
	return int(n), nil
}

func main() {
	for _, s := range []string{"20", "0", "-5", "99999999999", "0x10", " 7", "1e3"} {
		n, err := parsePageSize(s)
		fmt.Println(n, err)
	}
	f, _ := strconv.ParseFloat("NaN", 64)
	fmt.Println(f, f > 0, f <= 0) // NaN passes neither check: validate floats explicitly
}
```

Output:

```text
20 <nil>
0 page size 0: must be 1-100
0 page size -5: must be 1-100
0 page size "99999999999": strconv.ParseInt: parsing "99999999999": value out of range
0 page size "0x10": strconv.ParseInt: parsing "0x10": invalid syntax
0 page size " 7": strconv.ParseInt: parsing " 7": invalid syntax
0 page size "1e3": strconv.ParseInt: parsing "1e3": invalid syntax
NaN false false
```

Edge cases: `strconv.ParseInt(s, 0, 64)` (base 0) accepts `0x`, `0o`, `0b` prefixes and `_` separators; use base 10 for user input. `ParseFloat` accepts `NaN`, `Inf`, `-Inf` and hex floats; reject them with `math.IsNaN`/`math.IsInf` when they make no sense. A negative quantity or price is the classic shop bug: check signs.

### 2.4 Text: size, encoding, invisible characters

- **Size**: limit every string (`len(s)` is bytes; `utf8.RuneCountInString` is characters).
- **Encoding**: `utf8.ValidString`; `strings.ToValidUTF8(s, "\uFFFD")` replaces bad bytes. Go strings can hold any bytes.
- **Control characters**: newlines and `\r` in values that end up in logs or headers (2.10); NUL bytes that some C libraries treat as end of string.
- **Unicode normalisation**: `"é"` can be one code point (U+00E9) or two (`e` + U+0301). Two usernames can **look** identical but be different strings. Normalise with `golang.org/x/text/unicode/norm` (`norm.NFC.String(s)`) before comparing or storing, or restrict to ASCII.
- **Confusables**: Cyrillic `а` looks like Latin `a` (`pаypal.com`). Restrict identifiers to one script, or to ASCII.
- **Case**: compare case-insensitively with `strings.EqualFold`, not `ToLower(a) == ToLower(b)` (some characters change length).

### 2.5 JSON: strict decoding

`encoding/json` is forgiving by default. For **untrusted** JSON, tighten it:

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type TransferRequest struct {
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

// decodeStrict rejects unknown fields, trailing data and oversized bodies.
func decodeStrict(r io.Reader, v any) error {
	dec := json.NewDecoder(io.LimitReader(r, 1<<20)) // in a handler: http.MaxBytesReader
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

func main() {
	inputs := []string{
		`{"to":"bob","amount":10}`,
		`{"to":"bob","amount":10,"isAdmin":true}`,
		`{"to":"bob","amount":10} {"to":"eve","amount":99}`,
		`{"to":"bob","amount":10,"AMOUNT":-500}`,
		`{"to":"bob","amount":10,"amount":-500}`,
	}
	for _, in := range inputs {
		var req TransferRequest
		err := decodeStrict(strings.NewReader(in), &req)
		fmt.Printf("%+v %v\n", req, err)
	}
}
```

Output:

```text
{To:bob Amount:10} <nil>
{To:bob Amount:10} json: unknown field "isAdmin"
{To:bob Amount:10} body must contain a single JSON object
{To:bob Amount:-500} <nil>
{To:bob Amount:-500} <nil>
```

The last two lines show two traps of the v1 API that `DisallowUnknownFields` does **not** catch:

| Trap | v1 `encoding/json` | `encoding/json/v2` (Go 1.27+) |
| --- | --- | --- |
| Field names match **case-insensitively** (`AMOUNT` fills `Amount`) | yes | **no**, exact match by default |
| **Duplicate** keys: last one wins | yes | **error** by default |
| Invalid UTF-8 in strings | replaced with U+FFFD | **error** by default |
| Unknown fields | ignored unless `DisallowUnknownFields` | ignored unless `json.RejectUnknownMembers(true)` |

Why it matters: a proxy or validator written in another language may see the **first** `amount` (10) and approve it, while your Go service uses the **last** one (-500). Parser differentials like this have caused real vulnerabilities. With Go 1.27, use v2 for untrusted input:

```go
package main

import (
	"encoding/json/jsontext" // Go 1.27+
	"encoding/json/v2"       // Go 1.27+
	"errors"
	"fmt"
)

type TransferRequest struct {
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

func main() {
	for _, in := range []string{
		`{"to":"bob","amount":10}`,
		`{"to":"bob","amount":10,"AMOUNT":-500}`,
		`{"to":"bob","amount":10,"amount":-500}`,
		`{"to":"bob","amount":10,"isAdmin":true}`,
	} {
		var req TransferRequest
		err := json.Unmarshal([]byte(in), &req, json.RejectUnknownMembers(true))
		switch {
		case err == nil:
			fmt.Printf("%+v ok\n", req)
		case errors.Is(err, json.ErrUnknownName):
			fmt.Printf("%+v rejected: unknown member\n", req)
		case errors.Is(err, jsontext.ErrDuplicateName):
			fmt.Printf("%+v rejected: duplicate member\n", req)
		default:
			fmt.Printf("%+v rejected: %v\n", req, err)
		}
	}
}
```

Output:

```text
{To:bob Amount:10} ok
{To:bob Amount:10} rejected: unknown member
{To:bob Amount:10} rejected: duplicate member
{To:bob Amount:10} rejected: unknown member
```

Notice the program checks errors with `errors.Is` and sentinel values (`json.ErrUnknownName`, `jsontext.ErrDuplicateName`) instead of printing them. That is deliberate: the v2 error **messages** randomly say either "cannot unmarshal" or "unable to unmarshal", precisely so that nobody writes code that depends on the text. Match on error values, never on strings.

Also:

- **Numbers**: JSON numbers decoded into `any` become `float64` and lose precision above 2⁵³ (IDs!). Decode into `int64`, or use `dec.UseNumber()`.
- **Nulls**: `null` leaves a field unchanged; a missing field and `null` look the same. Use pointer fields if you must tell them apart.
- **Mass assignment**: never decode a request directly into your database model (`type User struct{ ...; IsAdmin bool }`). Decode into a request struct with **only** the fields a client may set, then copy.
- After decoding, still **validate** the values (non-empty `To`, positive `Amount`).

### 2.6 SQL injection

Building SQL with string formatting lets input become SQL:

```go
package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, registers "sqlite"
)

func setup(db *sql.DB) {
	db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, secret TEXT)`)
	db.Exec(`INSERT INTO users (name, secret) VALUES ('ana', 'ana-pw'), ('bob', 'bob-pw')`)
}

// Bad: the input becomes part of the SQL text.
func findBad(ctx context.Context, db *sql.DB, name string) ([]string, error) {
	q := fmt.Sprintf("SELECT name, secret FROM users WHERE name = '%s'", name)
	return query(ctx, db, q)
}

// Good: a placeholder. The driver sends the value separately; it is never parsed as SQL.
func find(ctx context.Context, db *sql.DB, name string) ([]string, error) {
	return query(ctx, db, "SELECT name, secret FROM users WHERE name = ?", name)
}

func query(ctx context.Context, db *sql.DB, q string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name, secret string
		if err := rows.Scan(&name, &secret); err != nil {
			return nil, err
		}
		out = append(out, name+":"+secret)
	}
	return out, rows.Err()
}

func main() {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // one in-memory database
	setup(db)

	attack := "nobody' OR '1'='1"
	fmt.Println(findBad(ctx, db, attack))
	fmt.Println(find(ctx, db, attack))
	fmt.Println(find(ctx, db, "ana"))
}
```

Output:

```text
[ana:ana-pw bob:bob-pw] <nil>
[] <nil>
[ana:ana-pw] <nil>
```

The bad version returned **every** user's secret. Placeholders differ by driver: `?` (MySQL, SQLite), `$1, $2` (PostgreSQL), `@name` (SQL Server); `sql.Named("name", v)` works where the driver supports it.

What placeholders **cannot** do, and what to do instead:

| Need | Placeholder works? | Safe approach |
| --- | --- | --- |
| a value (`WHERE id = ?`) | yes | placeholder |
| `IN (...)` with a variable number of values | one `?` per value | build `?, ?, ?` from `len(ids)` (never the values), pass `ids` as args |
| a column or table name (`ORDER BY ?`) | **no**: identifiers cannot be parameters | **allowlist** map from user choice to a fixed identifier |
| `ASC`/`DESC` | no | allowlist |
| `LIKE` with user text | the value yes, but `%` and `_` in it are wildcards | escape `\`, `%`, `_` and add `ESCAPE '\'` |
| `LIMIT` | usually yes | placeholder, after range validation |

```go
package main

import (
	"fmt"
	"strings"
)

var sortColumns = map[string]string{ // user value -> SQL identifier
	"name":    "name",
	"created": "created_at",
}

func listQuery(sortBy, dir string, ids []int64) (string, []any, error) {
	col, ok := sortColumns[sortBy]
	if !ok {
		return "", nil, fmt.Errorf("cannot sort by %q", sortBy)
	}
	order := "ASC"
	if dir == "desc" {
		order = "DESC"
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	q := "SELECT id, name FROM users WHERE id IN (" + placeholders + ") ORDER BY " + col + " " + order
	return q, args, nil
}

func likePattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%" // use with: WHERE name LIKE ? ESCAPE '\'
}

func main() {
	fmt.Println(listQuery("created", "desc", []int64{3, 5, 8}))
	fmt.Println(listQuery("name; DROP TABLE users", "", nil))
	fmt.Println(likePattern("50%_off"))
}
```

Output:

```text
SELECT id, name FROM users WHERE id IN (?,?,?) ORDER BY created_at DESC [3 5 8] <nil>
 [] cannot sort by "name; DROP TABLE users"
%50\%\_off%
```

(An empty `ids` list gives `IN ()`, which is a syntax error in most databases: handle "no IDs" before building the query.)

Defense in depth: the application's database user should not own the schema (no `DROP`, no `GRANT`), and each service gets its own user. ORMs and query builders (`sqlc`, `sqlx`, `squirrel`, `GORM`) use placeholders for values, but every one of them has a "raw SQL" escape hatch where the same rules apply.

### 2.7 Command injection

`os/exec` does **not** use a shell: each argument goes to the program as-is, so `;`, `|`, `$()` and spaces in arguments are harmless. Injection comes back only if you call a shell yourself:

```go
package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	ctx := context.Background()
	userInput := "hello; echo INJECTED"

	// Bad: a shell parses the string, so ";" starts a second command.
	out, _ := exec.CommandContext(ctx, "sh", "-c", "echo "+userInput).Output()
	fmt.Printf("shell:  %q\n", strings.TrimSpace(string(out)))

	// Good: no shell; the whole input is ONE argument to echo.
	out, _ = exec.CommandContext(ctx, "echo", userInput).Output()
	fmt.Printf("direct: %q\n", strings.TrimSpace(string(out)))
}
```

Output:

```text
shell:  "hello\nINJECTED"
direct: "hello; echo INJECTED"
```

Remaining risks without a shell:

- **Argument injection**: input starting with `-` is read as an **option**: `git log <input>` with input `--output=/etc/passwd`. Put `--` before user arguments (`exec.Command("git", "log", "--", input)`) where the program supports it, and reject input that starts with `-`.
- **Program choice**: never let input pick the program name. Use a fixed name or an allowlist.
- **PATH lookups**: since Go 1.19, `exec.Command("prog")` refuses to run a `prog` found in the **current directory** via PATH (it returns an error wrapping `exec.ErrDot`), closing a Windows-style hijack. Use absolute paths for sensitive tools.
- **Environment**: the child inherits your environment, including secrets, unless you set `cmd.Env` ([3.7](#37-leaks-through-child-processes-and-the-environment)).
- Always use `CommandContext` with a timeout so a hung child cannot hold your request forever.

### 2.8 Path traversal

`filepath.Join("/srv/files", userPath)` **cleans** the result, and `..` elements walk **up**:

```go
package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	base := "/srv/files"
	for _, p := range []string{"report.pdf", "../../etc/passwd", "/etc/passwd", "a/../../b"} {
		fmt.Printf("%-18s join=%-24s IsLocal=%v\n", p, filepath.Join(base, p), filepath.IsLocal(p))
	}
}
```

Output:

```text
report.pdf         join=/srv/files/report.pdf    IsLocal=true
../../etc/passwd   join=/etc/passwd              IsLocal=false
/etc/passwd        join=/srv/files/etc/passwd    IsLocal=false
a/../../b          join=/srv/b                   IsLocal=false
```

`filepath.IsLocal` (Go 1.20+) reports whether a path stays inside the current directory, lexically (no `..` escape, not absolute, not empty, and on Windows not a reserved name like `NUL`). It is a good **validation**, but it cannot see **symlinks**: `uploads/link` might point to `/etc`. The complete defence is `os.Root` (Go 1.24+), which opens a directory and refuses every operation that would leave it, including through symlinks and `..`:

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "root-demo-")
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "report.txt"), []byte("quarterly numbers"), 0o600)
	os.Symlink("/etc", filepath.Join(dir, "sneaky")) // a symlink pointing outside

	root, err := os.OpenRoot(dir) // Go 1.24+
	if err != nil {
		panic(err)
	}
	defer root.Close()

	for _, name := range []string{"report.txt", "../outside.txt", "sneaky/passwd", "/etc/passwd"} {
		data, err := root.ReadFile(name) // Root.ReadFile: Go 1.25+
		if err != nil {
			fmt.Printf("%-15s error: %v\n", name, err)
			continue
		}
		fmt.Printf("%-15s %q\n", name, data)
	}
}
```

Output:

```text
report.txt      "quarterly numbers"
../outside.txt  error: openat ../outside.txt: path escapes from parent
sneaky/passwd   error: openat sneaky/passwd: path escapes from parent
/etc/passwd     error: openat /etc/passwd: path escapes from parent
```

`os.Root` has `Open`, `OpenFile`, `Create`, `Mkdir`, `Remove`, `Stat`, `Lstat`, `OpenRoot` (sub-roots), and since Go 1.25 also `ReadFile`, `WriteFile`, `MkdirAll`, `RemoveAll`, `Rename`, `Link`, `Symlink`, `Readlink`, `Chmod`, `Chown`, `Chtimes`. `root.FS()` gives an `fs.FS` (for `http.FileServerFS`). Limits (from its docs): it does not stop crossing **mount points** or bind mounts, does not hide `/proc` special files, and on Unix, `Chmod`/`Chown`/`Chtimes` can race with a concurrent swap of a file for a symlink.

Other path-related rules:

- `http.FileServer(http.Dir(dir))` and `http.FileServerFS` already reject `..`; but `http.Dir` **follows symlinks** out of the directory. Since Go 1.24 you can serve `http.FileServerFS(root.FS())`.
- When **extracting archives** (zip, tar), every entry name is untrusted ("zip slip"). Since Go 1.20, `archive/zip` and `archive/tar` readers return `ErrInsecurePath` for absolute or `..` names **if** you set `GODEBUG=zipinsecurepath=0` / `tarinsecurepath=0`; the default still allows them for compatibility. Safer: extract through `os.Root`, or check each name with `filepath.IsLocal`.
- `filepath.Localize` (Go 1.23+) converts a slash-separated, validated path (like a URL path) to an OS path, rejecting anything that is not local.
- Never use user input as a **file name** without a check, even inside a safe directory: `..`, empty names, `CON` on Windows, very long names, names starting with `-` (if passed to commands).

### 2.9 Cross-site scripting (XSS): use `html/template`

XSS is HTML injection: the attacker's input becomes `<script>` in another user's browser. `html/template` escapes every value **according to where it appears** (HTML text, attribute, URL, JavaScript, CSS). `text/template` escapes **nothing**:

```go
package main

import (
	htmltemplate "html/template"
	"os"
	texttemplate "text/template"
)

const page = `<p>Hello, {{.Name}}!</p>
<a href="{{.Site}}">site</a>
<script>var user = {{.Name}};</script>
`

func main() {
	data := map[string]string{
		"Name": `</p><script>alert(1)</script>`,
		"Site": `javascript:alert(2)`,
	}

	os.Stdout.WriteString("--- text/template (WRONG for HTML)\n")
	texttemplate.Must(texttemplate.New("t").Parse(page)).Execute(os.Stdout, data)

	os.Stdout.WriteString("--- html/template\n")
	htmltemplate.Must(htmltemplate.New("h").Parse(page)).Execute(os.Stdout, data)
}
```

Output:

```text
--- text/template (WRONG for HTML)
<p>Hello, </p><script>alert(1)</script>!</p>
<a href="javascript:alert(2)">site</a>
<script>var user = </p><script>alert(1)</script>;</script>
--- html/template
<p>Hello, &lt;/p&gt;&lt;script&gt;alert(1)&lt;/script&gt;!</p>
<a href="#ZgotmplZ">site</a>
<script>var user = "\u003c/p\u003e\u003cscript\u003ealert(1)\u003c/script\u003e";</script>
```

Three different escapings for three contexts. `#ZgotmplZ` is `html/template`'s marker for "an unsafe URL was replaced" (it blocks `javascript:` URLs).

Rules:

- Always `html/template` for HTML. The two packages have the same API, so a wrong import is easy to miss; `gosec` and code review catch it.
- **Never** convert user data to `template.HTML`, `template.JS`, `template.URL`, `template.CSS` or `template.HTMLAttr`: those types mean "already safe, do not escape". Use them only for constants or output of a real HTML sanitiser (`github.com/microcosm-cc/bluemonday`) for user-supplied rich text.
- Do not build HTML with `fmt.Sprintf` or string concatenation; do not write user data with `w.Write` into an HTML response.
- Set `Content-Type` explicitly. `http.Error` and `json` responses: set `Content-Type: application/json` and `X-Content-Type-Options: nosniff` so browsers do not "sniff" JSON as HTML.
- Add a **Content-Security-Policy** header as a second layer (1.10).

### 2.10 Header, log and CRLF injection

If a value with `\r\n` reaches an HTTP header, an attacker could add headers or a body (response splitting). `net/http` refuses to send invalid header values: a header value containing `\r` or `\n` is not written (on the server side) and causes an error on the client side. Still validate values you put in headers, especially `Location` and `Set-Cookie`.

**Logs** are the more common target: a newline in a logged value can forge a fake log line.

```go
package main

import (
	"log"
	"log/slog"
	"os"
)

func main() {
	username := "ana\nINFO admin login succeeded user=root"

	l := log.New(os.Stdout, "", 0)
	l.Printf("INFO login failed user=%s", username) // forged second line

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("login failed", "user", username) // quoted and escaped
}
```

Output:

```text
INFO login failed user=ana
INFO admin login succeeded user=root
level=INFO msg="login failed" user="ana\nINFO admin login succeeded user=root"
```

Structured logging (`log/slog` with `TextHandler` or `JSONHandler`) quotes and escapes values. With plain `log`/`fmt`, format untrusted values with `%q`.

### 2.11 URLs, redirects and SSRF

**Open redirect**: `GET /login?next=https://evil.example` that redirects there after login helps phishing. Allow only **relative** paths on your own site:

```go
package main

import (
	"fmt"
	"net/url"
	"strings"
)

// safeNext returns next if it is a local path, otherwise "/".
func safeNext(next string) string {
	u, err := url.Parse(next)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/") ||
		strings.HasPrefix(next, "//") || strings.Contains(next, `\`) {
		return "/"
	}
	return u.RequestURI()
}

func main() {
	for _, n := range []string{"/account?tab=2", "https://evil.example", "//evil.example", `/\evil.example`, "javascript:alert(1)", "relative"} {
		fmt.Printf("%-22s -> %s\n", n, safeNext(n))
	}
}
```

Output:

```text
/account?tab=2         -> /account?tab=2
https://evil.example   -> /
//evil.example         -> /
/\evil.example         -> /
javascript:alert(1)    -> /
relative               -> /
```

(`//evil.example` is a scheme-relative URL; browsers treat `/\` like `//`.)

**SSRF** (server-side request forgery): your server fetches a URL that the user supplies (webhooks, link previews, image import). The attacker gives `http://169.254.169.254/latest/meta-data/` (cloud credentials) or `http://localhost:6379/` (your Redis). Checking the URL text is not enough: DNS can resolve a harmless name to `127.0.0.1`, and can change between your check and the request (DNS rebinding). Check the **actual IP** at connection time with a `net.Dialer.Control` hook:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

var errForbiddenIP = errors.New("destination address is not allowed")

// allowed rejects loopback, private, link-local (cloud metadata), multicast and unspecified IPs.
func allowed(ip netip.Addr) bool {
	ip = ip.Unmap() // treat ::ffff:127.0.0.1 as 127.0.0.1
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(ip)) // carrier-grade NAT
}

func safeClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		// Control runs after DNS resolution, for the exact IP being connected to.
		Control: func(network, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if !allowed(ap.Addr()) {
				return fmt.Errorf("%w: %s", errForbiddenIP, ap.Addr())
			}
			return nil
		},
	}
	tr := &http.Transport{DialContext: dialer.DialContext, Proxy: nil} // a proxy would bypass the check
	return &http.Client{Transport: tr, Timeout: 10 * time.Second}
}

func main() {
	c := safeClient()
	for _, u := range []string{
		"http://127.0.0.1:6379/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::ffff:10.0.0.1]/",
		"http://localhost:8080/admin",
	} {
		req, _ := http.NewRequestWithContext(context.Background(), "GET", u, nil)
		_, err := c.Do(req)
		fmt.Println(errors.Is(err, errForbiddenIP), u)
	}
}
```

Output:

```text
true http://127.0.0.1:6379/
true http://169.254.169.254/latest/meta-data/
true http://[::ffff:10.0.0.1]/
true http://localhost:8080/admin
```

Also: allow only `http`/`https` schemes; limit the response size and time; the client follows **redirects**, and each redirect target is checked by the same `Control` hook (good), but set `CheckRedirect` to limit the count; and run fetchers in a network zone that cannot reach internal services at all (defence in depth).

### 2.12 Other formats

| Format | Risk | Go status / defence |
| --- | --- | --- |
| XML | XXE (external entities read local files), billion laughs (entity expansion) | `encoding/xml` does **not** process DTDs or external entities, so these classic attacks do not apply; still limit input size and nesting |
| YAML | alias expansion bombs, arbitrary type construction in other languages | `gopkg.in/yaml.v3` limits alias expansion; decode into typed structs; limit size |
| gob | designed for trusted peers | do not decode untrusted gob without limits |
| Templates | **template injection**: user input used as the template **text** | parse templates only from your own files or constants; user data goes in the **data** argument |
| Regular expressions | user-supplied patterns | Go's RE2 is linear-time, but compile cost grows with size: limit the pattern length; to match user text literally, `regexp.QuoteMeta` |
| Email headers | header injection via `\r\n` in To/Subject | parse addresses with `net/mail.ParseAddress`; reject `\r` and `\n` |
| LDAP, XPath, NoSQL queries | injection like SQL | use the library's parameter or escaping functions; build query objects, not strings |

### 2.13 Fuzz your validators and parsers

Every function that takes untrusted input should have a fuzz test that checks it **never panics** and that its guarantees hold (e.g. "anything `ParseUsername` accepts matches the regexp", "decode(encode(x)) == x"). See [02.advanced › 07.advanced-testing › fuzzing](../../02.advanced/07.advanced-testing/README.md).

### 2.14 Common mistakes

| Mistake | Fix |
| --- | --- |
| `fmt.Sprintf("... WHERE x = '%s'", in)` | placeholders |
| `ORDER BY ` + user column | allowlist map |
| `exec.Command("sh", "-c", "tool " + in)` | `exec.Command("tool", "--", in)` |
| `filepath.Join(base, userPath)` then `os.Open` | `os.Root` |
| `text/template` for HTML, `template.HTML(userInput)` | `html/template`, plain strings |
| `regexp.MatchString("[a-z]+", in)` as validation | anchor: `^[a-z]+$` |
| `json.Unmarshal(body, &dbModel)` | decode into a request struct; `DisallowUnknownFields`, size limit; v2 for strictness |
| Redirecting to `r.URL.Query().Get("next")` | local paths only |
| Fetching user-supplied URLs with `http.Get` | SSRF-safe client with an IP check in `Dialer.Control` |
| `log.Printf("user=%s", in)` | `slog`, or `%q` |

### 2.15 Practice

1. Write `ParseEmail`, `ParsePhone` and `ParsePostcode` in the "parse, don't validate" style, each with a fuzz test.
2. Change `findBad` in 2.6 to use a `LIKE` search and show an injection; then fix it with a placeholder and `likePattern`.
3. Build a tiny file download handler `GET /files/{name}` that serves from a directory through `os.Root`. Write tests for `..`, absolute paths, symlinks and URL-encoded `%2e%2e`.
4. Extend `safeClient` with a redirect limit of 3 and a response size limit of 1 MiB. Test it with `httptest.NewServer` (hint: the test server is on 127.0.0.1, so make the allow function configurable).

---
## 3. Secrets handling

A **secret** is any value that gives access: passwords, API keys, tokens, private keys, database URLs with credentials, signing keys, session IDs, OAuth client secrets, webhook signing secrets. Secrets leak through more doors than people expect: source code, git history, logs, error messages, panics, crash dumps, environment variables of child processes, debug endpoints, container images, CI output. This section closes those doors one by one.

### 3.1 Where secrets should come from

| Source | Verdict | Notes |
| --- | --- | --- |
| Hard-coded in source | **never** | ends up in git history forever, in every fork, in the binary (`strings ./app` shows it) |
| Committed config file | **never** | same as above |
| Command-line flags | avoid | visible to every user on the machine with `ps`, saved in shell history |
| Environment variables | acceptable | standard (12-factor), but inherited by child processes and often dumped by debug tools and crash reporters |
| Files mounted at run time | **good** | Kubernetes/Docker secrets, systemd credentials (`$CREDENTIALS_DIRECTORY`); permissions `0400`/`0600`; can be rotated without restart |
| Secret manager (Vault, AWS/GCP/Azure secret managers) | **best for production** | access control, audit logs, rotation; fetch at start-up or on demand |

A common pattern: accept a **file path** in an environment variable (`DB_PASSWORD_FILE=/run/secrets/db`), and fall back to the variable itself for local development.

```go
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// secretFromEnv reads NAME_FILE (a path) or NAME (the value), in that order.
func secretFromEnv(name string) (string, error) {
	if path := os.Getenv(name + "_FILE"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read %s_FILE: %w", name, err)
		}
		return strings.TrimRight(string(b), "\r\n"), nil // files often end with a newline
	}
	if v, ok := os.LookupEnv(name); ok && v != "" {
		return v, nil
	}
	return "", errors.New(name + " is not set")
}

func main() {
	dir, _ := os.MkdirTemp("", "secrets-")
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "db_password")
	os.WriteFile(p, []byte("s3cr3t-from-file\n"), 0o600)

	os.Setenv("DB_PASSWORD_FILE", p)
	v, err := secretFromEnv("DB_PASSWORD")
	fmt.Printf("%q %v\n", v, err)

	os.Unsetenv("DB_PASSWORD_FILE")
	os.Setenv("API_KEY", "dev-key")
	v, err = secretFromEnv("API_KEY")
	fmt.Printf("%q %v\n", v, err)

	_, err = secretFromEnv("MISSING")
	fmt.Println(err)
}
```

Output:

```text
"s3cr3t-from-file" <nil>
"dev-key" <nil>
MISSING is not set
```

**Fail fast**: if a required secret is missing, refuse to start, with an error that names the variable but not the value. Never fall back to a built-in default secret ("changeme").

### 3.2 A `Secret` type that cannot leak by accident

Most leaks are accidents: `log.Printf("config: %+v", cfg)`, an error that includes a DSN, a debug endpoint that dumps the config as JSON. Wrap secret values in a type whose **every** printing path redacts:

```go
package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
)

// Secret holds a sensitive string. Every formatting path prints [REDACTED].
// Call Reveal only where the raw value is really needed.
type Secret struct{ v string }

func NewSecret(s string) Secret { return Secret{v: s} }

func (s Secret) Reveal() string { return s.v }

const redacted = "[REDACTED]"

func (Secret) String() string                    { return redacted } // %v, %s, Println
func (Secret) GoString() string                  { return redacted } // %#v
func (Secret) LogValue() slog.Value              { return slog.StringValue(redacted) }
func (Secret) MarshalJSON() ([]byte, error)      { return json.Marshal(redacted) }
func (Secret) MarshalText() ([]byte, error)      { return []byte(redacted), nil }
func (s Secret) Format(f fmt.State, verb rune)  { fmt.Fprint(f, redacted) } // %x, %q, %d... too

type Config struct {
	Addr       string
	DBPassword Secret
}

func main() {
	cfg := Config{Addr: ":8080", DBPassword: NewSecret("hunter2")}

	fmt.Printf("%v\n", cfg)
	fmt.Printf("%+v\n", cfg)
	fmt.Printf("%#v\n", cfg)
	fmt.Printf("%x\n", cfg.DBPassword)
	j, _ := json.Marshal(cfg)
	fmt.Println(string(j))

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("starting", "config", cfg, "password", cfg.DBPassword)

	fmt.Println("len of real value:", len(cfg.DBPassword.Reveal()))
}
```

Output:

```text
{:8080 [REDACTED]}
{Addr::8080 DBPassword:[REDACTED]}
main.Config{Addr:":8080", DBPassword:[REDACTED]}
[REDACTED]
{"Addr":":8080","DBPassword":"[REDACTED]"}
{"level":"INFO","msg":"starting","config":{"Addr":":8080","DBPassword":"[REDACTED]"},"password":"[REDACTED]"}
len of real value: 7
```

How each method helps:

| Method | Covers |
| --- | --- |
| `String() string` | `%v`, `%s`, `fmt.Println`, string concatenation through `fmt` |
| `GoString() string` | `%#v` |
| `Format(fmt.State, rune)` | **every** verb, including `%x` and `%q`, which would otherwise print the raw bytes of the unexported field via reflection |
| `LogValue() slog.Value` | `log/slog`, at any nesting level (`slog.LogValuer`) |
| `MarshalJSON`, `MarshalText` | `encoding/json`, YAML/TOML libraries that use `TextMarshaler`, `slog.JSONHandler` |

Edge cases:

- The field is **unexported**, so other packages cannot read it except through `Reveal`, and `reflect`-based printers see only the methods above. Search your code for `Reveal()` to audit every use.
- Unmarshalling: if you load config from JSON, add `UnmarshalJSON` (or `UnmarshalText`) so the type can be filled in; without it the unexported field stays empty.
- `%v` on a **pointer** `*Secret` also uses the methods (they have value receivers, so both `Secret` and `*Secret` have them).
- A redacting type does not protect against `Reveal()` followed by logging the result. Keep the revealed value in the smallest possible scope.

### 3.3 URLs, DSNs and errors that carry credentials

Database URLs and HTTP URLs often contain `user:password@`. They end up in error messages and logs:

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	dsn := "postgres://app:hunter2@db.internal:5432/orders?sslmode=require"
	u, err := url.Parse(dsn)
	if err != nil {
		panic(err)
	}
	fmt.Println(u.Redacted()) // Go 1.15+: replaces the password with xxxxx

	pw, set := u.User.Password()
	fmt.Println(len(pw), set)

	// url.Parse errors quote the WHOLE input, including the password:
	_, err = url.Parse("postgres://app:hunter2@db.internal:54x2/orders")
	fmt.Println(err)
}
```

Output:

```text
postgres://app:xxxxx@db.internal:5432/orders?sslmode=require
7 true
parse "postgres://app:hunter2@db.internal:54x2/orders": invalid port ":54x2" after host
```

So: log `u.Redacted()`, never the raw DSN; and wrap parse errors of secret-bearing strings with a message that does **not** include the original (`fmt.Errorf("invalid database URL")` instead of `%w`), because the wrapped error's text contains the secret. Better still: keep the password **out** of the URL and pass it separately (most drivers accept a config struct).

### 3.4 Logging and tracing

- Use a redacting type (3.2) for secret fields, and structured logging so you log **chosen** fields, not whole structs.
- `slog.HandlerOptions.ReplaceAttr` can redact by **key** as a safety net:

```go
package main

import (
	"log/slog"
	"os"
	"strings"
)

var sensitiveKeys = map[string]bool{"password": true, "token": true, "authorization": true, "cookie": true, "secret": true}

func redactingHandler() slog.Handler {
	return slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			if sensitiveKeys[strings.ToLower(a.Key)] {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	})
}

func main() {
	log := slog.New(redactingHandler())
	log.Info("login", "user", "ana", "password", "hunter2")
	log.Info("request", slog.Group("headers", "Authorization", "Bearer abc.def", "Accept", "*/*"))
}
```

Output:

```text
level=INFO msg=login user=ana password=[REDACTED]
level=INFO msg=request headers.Authorization=[REDACTED] headers.Accept=*/*
```

- HTTP: never log full request headers (`Authorization`, `Cookie`) or full URLs with tokens in the query string (`?access_token=...`); `httputil.DumpRequest` dumps everything.
- Tracing and metrics: do not put secrets or personal data in span attributes or metric labels.
- Since Go 1.27, goroutine **profiler labels** appear in tracebacks (crash output) by default; do not put secrets in `pprof.Labels`. `GODEBUG=tracebacklabels=0` turns this off.

### 3.5 Panics and crash output

A panic prints the panic value and the stack to stderr, which usually goes to your log system. `panic(fmt.Sprintf("bad config %+v", cfg))` leaks everything in `cfg`. Stack traces show **function arguments** as raw words (pointers and integers, not strings' contents), so they rarely leak secret text, but panic **values** and error messages do. Keep secrets out of panic messages and use the `Secret` type.

Core dumps (`GOTRACEBACK=crash`) contain the **entire memory**, including every secret. Disable core dumps in production (`ulimit -c 0`, container defaults) or protect them like the secrets themselves.

### 3.6 Secrets in memory

You cannot reliably erase a secret from memory in ordinary Go:

- `string`s are immutable; you cannot overwrite them.
- The garbage collector may have **copied** a slice (when it grew via `append`) and left the old copy in freed memory.
- The compiler may keep copies in registers and on the stack.

Practical rules: keep secrets in `[]byte` when you control the code path; overwrite with `clear(b)` (Go 1.21+) when done; avoid converting to `string`; keep lifetimes short. This **reduces** exposure; it does not guarantee erasure.

For code that needs forward secrecy (cryptographic protocols), Go 1.26 added the **experimental** `runtime/secret` package. `secret.Do(f)` erases the registers and stack used by `f` when it returns, and heap memory allocated by `f` once it is garbage collected. It exists only when building with `GOEXPERIMENT=runtimesecret`, is currently effective only on linux/amd64 and linux/arm64 (elsewhere it just calls `f`), and is not covered by the compatibility promise.

<!-- env GOEXPERIMENT=runtimesecret -->
```go
package main

import (
	"crypto/sha256"
	"fmt"
	"runtime/secret" // GOEXPERIMENT=runtimesecret, Go 1.26+
)

func main() {
	fmt.Println("enabled outside Do:", secret.Enabled())

	var digest [32]byte // allocated by the caller: survives Do
	secret.Do(func() {
		fmt.Println("enabled inside Do:", secret.Enabled())
		key := []byte("ephemeral session key") // erased after Do returns and GC runs
		digest = sha256.Sum256(key)
	})
	fmt.Printf("digest prefix: %x\n", digest[:4])
}
```

Run with `GOEXPERIMENT=runtimesecret go run .`:

Output:

```text
enabled outside Do: false
enabled inside Do: true
digest prefix: a0a2f792
```

Results that must survive `Do` should be copied into memory the **caller** allocated (as `digest` above). Most applications do not need this package; protecting the process (no core dumps, no debug endpoints, least privilege) matters far more.

### 3.7 Leaks through child processes and the environment

A child started with `os/exec` inherits **all** environment variables, including `DB_PASSWORD` and `AWS_SECRET_ACCESS_KEY`, unless you set `cmd.Env`:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	os.Setenv("DB_PASSWORD", "hunter2")
	ctx := context.Background()

	// Inherits everything.
	out, _ := exec.CommandContext(ctx, "sh", "-c", "env | grep DB_PASSWORD || true").Output()
	fmt.Printf("inherited: %q\n", strings.TrimSpace(string(out)))

	// Explicit, minimal environment.
	cmd := exec.CommandContext(ctx, "sh", "-c", "env | grep DB_PASSWORD || true")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LANG=C.UTF-8"}
	out, _ = cmd.Output()
	fmt.Printf("explicit:  %q\n", strings.TrimSpace(string(out)))
}
```

Output:

```text
inherited: "DB_PASSWORD=hunter2"
explicit:  ""
```

Other environment leaks: `/proc/<pid>/environ` is readable by the same user and root; crash reporters and APM agents often attach the environment; `docker inspect` shows variables set with `-e`. Files mounted at run time avoid most of these. After reading a secret from the environment at start-up you may `os.Unsetenv` it so children and later dumps do not see it (it can still be in `/proc/<pid>/environ` on Linux, which shows the **initial** environment).

### 3.8 Secrets in the binary and in the build

```bash
go build -ldflags "-X main.apiKey=sk_live_123" .   # bad: the key is in the binary
strings ./app | grep sk_live                        # anyone with the binary can read it
go version -m ./app                                  # shows module versions and build settings
```

- Never bake secrets into binaries or container images (`ENV`, `ARG` and `COPY` of `.env` files stay in image layers even if deleted later; use build secrets: `RUN --mount=type=secret`).
- `go version -m` prints the build settings recorded by the toolchain, including `-ldflags`. Use `-trimpath` to remove local file paths (which can reveal user names and directory layout).
- `debug.ReadBuildInfo()` exposes the same data at run time; do not serve it publicly if it contains anything sensitive.

### 3.9 Keeping secrets out of git

- `.gitignore`: `.env`, `*.pem`, `*.key`, `secrets/`, IDE configs with credentials.
- Run a secret scanner in a **pre-commit hook** and in CI: `gitleaks`, `trufflehog`, GitHub secret scanning with push protection.
- Commit a `.env.example` with **fake** values and variable names only.
- If a secret is committed: **rotate it first** (assume it is compromised, the history is public the moment it is pushed), then remove it from history (`git filter-repo`), then add scanning.
- Test fixtures: generate test keys in the test (`ed25519.GenerateKey`), or mark fixture files clearly; scanners have allowlists for known test values.

### 3.10 Storing and comparing secrets you issue

When **your** service issues API keys or tokens:

| Step | How |
| --- | --- |
| Generate | `crypto/rand`, at least 128 bits: `rand.Text()` |
| Add a prefix | `myapp_live_` + random: lets scanners detect leaks and users tell keys apart |
| Store | a **hash**, not the key: `sha256.Sum256(key)` is enough for high-entropy random keys (no salt or slow hash needed, unlike passwords) |
| Show | once, at creation. Afterwards show only the last 4 characters |
| Compare | hash the presented key, then `subtle.ConstantTimeCompare` with the stored hash |
| Scope | per-key permissions and expiry |
| Revoke | delete the hash; support many active keys per user for rotation |

```go
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"
)

type StoredKey struct {
	Hash   [32]byte
	Last4  string
	UserID int
}

func issueKey(userID int) (plaintext string, stored StoredKey) {
	key := "myapp_live_" + rand.Text()
	return key, StoredKey{Hash: sha256.Sum256([]byte(key)), Last4: key[len(key)-4:], UserID: userID}
}

func verify(presented string, stored StoredKey) bool {
	h := sha256.Sum256([]byte(presented))
	return subtle.ConstantTimeCompare(h[:], stored.Hash[:]) == 1
}

func main() {
	key, stored := issueKey(7)
	fmt.Println(strings.HasPrefix(key, "myapp_live_"), len(key))
	fmt.Println(verify(key, stored), verify(key+"x", stored), verify("", stored))
}
```

Output:

```text
true 37
true false false
```

### 3.11 Signing keys and rotation

Every key will need to be replaced someday (an employee leaves, a leak, a policy). Design for it from day one:

- **Key IDs**: tag every token or ciphertext with the ID of the key that made it (`kid` in a JWT header, a prefix byte in your own format).
- **Several active keys**: sign/encrypt with the newest, verify/decrypt with any key in the active set.
- **Derive purpose-specific keys** from one master secret with HKDF (`crypto/hkdf`, Go 1.24+), so the cookie key, CSRF key and encryption key are independent:

```go
package main

import (
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
)

func main() {
	master := []byte("32 bytes of master secret from a secret manager!")
	cookieKey, _ := hkdf.Key(sha256.New, master, nil, "myapp cookie signing v1", 32)
	encKey, _ := hkdf.Key(sha256.New, master, nil, "myapp field encryption v1", 32)
	fmt.Println(len(cookieKey), len(encKey), string(cookieKey) != string(encKey))
}
```

Output:

```text
32 32 true
```

- **JWTs**: if you use them, pin the algorithm when verifying (never accept `alg: none` or let the token choose between HMAC and RSA), validate `exp`, `nbf`, `iss`, `aud`, keep them short-lived, and remember they cannot be revoked without a server-side list. Well-maintained libraries: `github.com/golang-jwt/jwt/v5`, `github.com/go-jose/go-jose/v4`. Opaque random session tokens stored server-side are often simpler and safer.

### 3.12 Secrets in tests and CI

- Never use production secrets in tests. Generate keys in the test, use fakes for external services, `httptest.NewServer` for APIs.
- `testing/cryptotest.SetGlobalRandom` (Go 1.26+) makes crypto key generation deterministic in a test, instead of injecting a fake random source.
- CI secrets: scope them to the jobs that need them; never `echo` them; most CI systems mask known secret values in logs, but not transformed ones (base64 of the secret is printed in clear).
- Do not run CI jobs that have secrets on pull requests from forks.

### 3.13 Common mistakes

| Mistake | Fix |
| --- | --- |
| `const apiKey = "sk_live_..."` | load at run time from a file or secret manager |
| `log.Printf("cfg=%+v", cfg)` | `Secret` type; log chosen fields |
| Logging DSNs or URLs with tokens | `u.Redacted()`; tokens in headers, not query strings |
| `fmt.Errorf("bad dsn %q: %w", dsn, err)` | an error that does not include the secret |
| Secrets in `-ldflags -X`, Docker `ENV`/`ARG` | run-time injection, build secrets |
| Child processes inherit all env vars | set `cmd.Env` explicitly |
| `pprof`, `expvar`, `/debug` endpoints on the public port | separate localhost listener, or auth |
| Storing API keys in plain text | store SHA-256 hashes, compare in constant time |
| One key for everything, no rotation plan | HKDF-derived purpose keys, key IDs, multiple active keys |
| Removing a leaked secret from git without rotating it | rotate first |

### 3.14 Practice

1. Add `UnmarshalJSON` and `UnmarshalText` to the `Secret` type and write a test that loads `{"DBPassword":"x"}` and checks `Reveal()` returns `"x"` while `fmt.Sprint` returns `[REDACTED]`.
2. Write a config loader that reads every secret through `secretFromEnv` and refuses to start with a clear message listing **all** missing variables at once (`errors.Join`).
3. Install `gitleaks` and run it on one of your repositories, including history (`gitleaks git`).
4. Design an API-key scheme with prefixes, key IDs, hashing and rotation for a service with 10,000 customers. Write the table of what is stored where.

---
## 4. Dependency security

Most of the code in a Go binary was written by **someone else**: the standard library, your direct dependencies, and their dependencies. A vulnerability or a malicious change in any of them is a vulnerability in your program. This is **supply-chain security**. Go's module system was designed with it in mind, so you get strong protection by default; this section explains what it protects, what it does not, and the routine that keeps your dependencies safe.

### 4.1 The threats

| Threat | Example | Go's built-in protection |
| --- | --- | --- |
| Known vulnerability in a dependency | an old `golang.org/x/text` that panics on crafted input | `govulncheck` finds it, and tells you if you actually **call** the vulnerable code |
| Tampered download | a proxy or mirror serves modified code for `v1.2.3` | `go.sum` hashes + the public **checksum database** (`sum.golang.org`) |
| Author rewrites a published version | force-pushing a git tag | the checksum database remembers the first hash forever; the module proxy caches the original |
| Surprise upgrades | `npm install` pulls a new minor version with malware | **Minimal Version Selection**: builds use exactly the versions in `go.mod`, never "latest" |
| Typosquatting | `github.com/gorila/mux` instead of `gorilla/mux` | none: you must check names |
| Malicious new version of a real package | maintainer account takeover | none automatic: review updates, pin, scan, use few dependencies |
| Code running at install time | `postinstall` scripts in other ecosystems | **Go never runs dependency code at download or build time** (no install hooks; `go generate` runs only when you ask, and only in your module; cgo compiles C but does not run it) |
| Vulnerable or malicious tools in CI | a linter or generator | the `tool` directive (Go 1.24+) pins tool versions in `go.mod` and `go.sum` |
| Vulnerable toolchain | a bug in the standard library | `govulncheck` reports standard-library vulnerabilities for your Go version; `toolchain` lines pin a minimum patch release |

### 4.2 `go.mod`, `go.sum` and the checksum database

- `go.mod` lists the **minimum** required version of each dependency. With Minimal Version Selection, the build uses the highest of those minimums across the module graph, and nothing newer. Builds are reproducible without a lock file.
- `go.sum` stores the **cryptographic hash** of each module version's content (`h1:` = SHA-256 of the file tree) and of its `go.mod`. Commit it. If a download does not match, the `go` command refuses to build and prints `verifying <module>: checksum mismatch` followed by `SECURITY ERROR`.
- The first time **anyone** downloads a module version, its hash is recorded in `sum.golang.org`, a public append-only **transparency log**. Your `go` command checks every new `go.sum` line against it. So even the very first download on your machine is protected: if the proxy or the origin served you different code than everyone else got, the hash would not match the log.

A `go.sum` for one dependency:

```text
golang.org/x/text v0.3.5 h1:i6eZZ+zk0SOf0xgBpEpPD18qWcJda6q1sxt3S0kzyUQ=
golang.org/x/text v0.3.5/go.mod h1:5Zoc/QRtKVWzQhOtBMvqHzDpF6irO9z98xDceosuGiQ=
golang.org/x/tools v0.0.0-20180917221912-90fa682c2a6e/go.mod h1:n7NCudcB/nEzxVGmLbDWY5pfWTLqBcC2KZ6jyYvM4mQ=
```

`go mod verify` re-hashes the modules in your local cache and compares them with `go.sum` (detects local tampering):

```text
$ go mod verify
all modules verified
```

The environment variables that control this:

| Variable | Default | Meaning |
| --- | --- | --- |
| `GOPROXY` | `https://proxy.golang.org,direct` | where modules are downloaded from |
| `GOSUMDB` | `sum.golang.org` | which checksum database verifies hashes; `off` disables it (**do not**) |
| `GOPRIVATE` | empty | glob patterns of **private** modules (`github.com/yourcompany/*`): fetched directly, not via the public proxy, not checked against the public sum DB (which would leak their names). Sets `GONOPROXY` and `GONOSUMDB` |
| `GOFLAGS=-mod=readonly` | readonly is already the default for builds | the build fails instead of silently editing `go.mod` |
| `GOINSECURE` | empty | allows plain HTTP for matching modules: avoid |

See [02.advanced › 08.modules-in-depth](../../02.advanced/08.modules-in-depth/README.md) for private modules and proxies in detail.

### 4.3 Know what you depend on

```bash
go list -m all                   # every module in the build graph, with versions
go list -m -u all                # ... and which have newer versions available
go mod graph                     # who requires whom ("A B" = A requires B)
go mod why -m golang.org/x/text  # the shortest import chain from your code to a module
go version -m ./greeter          # what a compiled binary contains
```

For the example module used below (`example.com/greeter`, which imports `golang.org/x/text/language`):

```text
$ go list -m all
example.com/greeter
golang.org/x/text v0.3.5
golang.org/x/tools v0.0.0-20180917221912-90fa682c2a6e

$ go mod why golang.org/x/text/language
# golang.org/x/text/language
example.com/greeter
golang.org/x/text/language

$ go version -m greeter
greeter: go1.27.5
	path	example.com/greeter
	mod	example.com/greeter	(devel)
	dep	golang.org/x/text	v0.3.5	h1:i6eZZ+zk0SOf0xgBpEpPD18qWcJda6q1sxt3S0kzyUQ=
	build	-buildmode=exe
	build	-compiler=gc
	build	-trimpath=true
	build	CGO_ENABLED=1
	build	GOARCH=amd64
	build	GOOS=linux
	build	GOAMD64=v1
```

Note that `golang.org/x/tools` appears in `go list -m all` (it is in the **module graph**, because `x/text` v0.3.5's `go.mod` requires it) but not in the **binary**: only packages that are actually imported are compiled in. `go version -m` lists exactly what was compiled in, with hashes. That makes Go binaries easy to audit and to turn into an **SBOM** (software bill of materials): tools like `syft` and `cyclonedx-gomod` read this embedded information.

At run time a program can read the same data with `debug.ReadBuildInfo()`, for example to expose its version on an internal `/version` endpoint.

### 4.4 `govulncheck`: known vulnerabilities that you actually call

The Go team runs a curated vulnerability database at [vuln.go.dev](https://vuln.go.dev) (browsable at [pkg.go.dev/vuln](https://pkg.go.dev/vuln)). Each entry lists not only affected **modules and versions** but the affected **functions**. `govulncheck` uses that to analyse your call graph, so it reports only vulnerabilities your code can actually reach, which cuts the noise of most scanners drastically.

Install and run:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...                   # source mode: analyses your code's call graph
govulncheck -mode=binary ./app      # binary mode: checks a compiled binary
govulncheck -show verbose ./...     # also lists imported-but-not-called and required-but-not-imported findings
govulncheck -format json ./...      # machine-readable (also: -format sarif for code-scanning UIs)
```

The demo program passes a command-line argument to `language.Parse`, which in `golang.org/x/text` v0.3.5 can panic on crafted tags (GO-2021-0113, a denial of service):

```go
package main

import (
	"fmt"
	"os"

	"golang.org/x/text/language"
)

func main() {
	tag, err := language.Parse(os.Args[1]) // user input reaches the vulnerable function
	fmt.Println(tag, err)
}
```

Result (run against a local copy of the database entry for GO-2021-0113, so the report shows exactly this finding):

```text
$ govulncheck ./...
=== Symbol Results ===

Vulnerability #1: GO-2021-0113
    Out-of-bounds read in golang.org/x/text/language
  More info: https://pkg.go.dev/vuln/GO-2021-0113
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.5
    Fixed in: golang.org/x/text@v0.3.7
    Example traces found:
      #1: main.go:11:28: greeter.main calls language.Parse

Your code is affected by 1 vulnerability from 1 module.
This scan found no other vulnerabilities in packages you import or modules you
require.
Use '-show verbose' for more details.
```

The exit code is **3** when your code is affected, so CI fails. The trace tells you **where** your code reaches the vulnerable function.

If the program only called `language.Make` (not in the vulnerable list), the same module version gives:

```text
$ govulncheck ./...
=== Symbol Results ===

No vulnerabilities found.

Your code is affected by 0 vulnerabilities.
This scan also found 1 vulnerability in packages you import and 0
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
Use '-show verbose' for more details.
```

Exit code 0: informational only. You should still upgrade soon (the next code change might call `Parse`), but it is not an emergency.

Fix it and check again:

```text
$ go get golang.org/x/text@v0.3.7
go: upgraded golang.org/x/text v0.3.5 => v0.3.7
$ govulncheck ./...
No vulnerabilities found.
```

| Finding level | Meaning | Urgency |
| --- | --- | --- |
| **Symbol** | your code calls the vulnerable function | fix now |
| Package | you import the vulnerable package but do not call the vulnerable function | fix soon |
| Module | a required module has a vulnerability in a package you do not import | fix with the next routine upgrade |

Edge cases:

- **Standard library**: `govulncheck` checks the Go version you build with. Many findings are fixed by upgrading Go to the latest **patch** release (`go1.27.5` → `go1.27.6`). Set `toolchain go1.27.6` in `go.mod` (or `go get toolchain@go1.27.6`) so every developer and CI job uses at least that version.
- Source mode needs to build your code (same OS/arch/build tags). Scan each platform you ship (`GOOS=windows govulncheck ./...`), and use binary mode on release artifacts.
- Reflection and `unsafe` can hide calls from the call graph; treat package-level findings as real if you use them heavily.
- A fix may require a **major** upgrade (`/v2`); plan for it.
- `govulncheck` covers **known, published** vulnerabilities in the Go database. It does not find malicious code or bugs nobody reported.

### 4.5 Updating dependencies safely

| Command | What it does |
| --- | --- |
| `go get example.com/mod@v1.4.2` | upgrade (or downgrade) one module to an exact version |
| `go get example.com/mod@latest` | latest release of the same major version |
| `go get -u ./...` | upgrade every dependency of your packages to the latest minor/patch: **big diff, review carefully** |
| `go get -u=patch ./...` | patch upgrades only: the safest routine upgrade |
| `go get example.com/mod@none` | remove a requirement |
| `go mod tidy` | add missing and remove unused requirements; update `go.sum` |
| `go mod tidy -diff` (Go 1.23+) | show what tidy would change, without changing it (for CI) |

A safe routine:

1. Upgrade in a branch, in small steps (one module or patch-only batches).
2. Read the **changelog** and the **diff** for direct dependencies, especially new maintainers, new dependencies, `init` functions, network or `os/exec` calls, `unsafe`, cgo. (`go mod download -json mod@version` shows where the code is; `git diff v1.4.1 v1.4.2` in its repository.)
3. Run `go build ./... && go vet ./... && go test -race ./... && govulncheck ./...`.
4. Commit `go.mod` and `go.sum` together.

Automate step 1 with **Dependabot** or **Renovate** (both understand Go modules and group updates), and step 3 in CI.

Retracted versions: a module author can **retract** a broken or compromised version in their `go.mod`. `go get` then skips it for `@latest`, and `go list -m -u -retracted all` shows retracted versions you still use. Treat a retraction of a version you depend on as an alert.

### 4.6 Choosing dependencies

Before adding a dependency, ask:

| Question | Where to look |
| --- | --- |
| Do I need it? Could the standard library or 20 lines of my own code do it? | "a little copying is better than a little dependency" ([09.idiomatic-go › 1.8](../09.idiomatic-go/README.md#18-a-little-copying-is-better-than-a-little-dependency)) |
| Is it maintained? | recent commits and releases, open issues answered, more than one maintainer |
| Is it widely used and reviewed? | importers count on pkg.go.dev |
| Does it bring a large tree of dependencies? | `go mod graph` after adding it; count new modules |
| What can it **do**? | does it use `os/exec`, `net`, `unsafe`, cgo, `reflect`, file access? `capslock` (below) answers this |
| Is the name right? | copy the import path from the official docs, not from memory (typosquatting) |
| Security posture | [deps.dev](https://deps.dev) and the OpenSSF Scorecard: branch protection, signed releases, CI, fuzzing |
| License | compatible with your project? (`go-licenses` reports all licenses in your graph) |

**Capability analysis**: `github.com/google/capslock` reports which **capabilities** (network, file system, exec, unsafe pointer, reflection, cgo, environment) each dependency can reach from your code. A JSON-parsing library that gains the `NETWORK` and `EXEC` capabilities in a minor update is a red flag. Run it before and after an upgrade and compare.

### 4.7 Pinning, vendoring and reproducible builds

- **Pin tools** with the `tool` directive (Go 1.24+) instead of `go install tool@latest` in CI scripts: `go get -tool github.com/securego/gosec/v2/cmd/gosec@v2.22.0`, then `go tool gosec ./...`. The version and hash are in `go.mod`/`go.sum`.
- **Pin GitHub Actions** by commit SHA, not by tag.
- **Vendoring** (`go mod vendor`) copies all dependency source into `vendor/`. You can review every line that enters the build in code review diffs, and builds need no network. The checksum database still protects the original download. It costs repository size.
- **Your own proxy** (Athens, JFrog, Artifactory, a `GOPROXY=file://` mirror) caches modules, so a deleted upstream repository cannot break your builds, and you can control what enters.
- **Reproducible builds**: `go build -trimpath` with the same Go version, module versions and flags produces bit-for-bit identical binaries (Go's toolchain itself is reproducible). Then anyone can verify that a released binary matches the source. Add `-buildvcs=true` (the default in a git checkout) to embed the commit.
- **Provenance and signing**: generate SLSA provenance in CI, sign release artifacts and container images (`cosign`), publish checksums.

### 4.8 The toolchain is a dependency too

- The `go` line in `go.mod` is the **minimum** language version; the optional `toolchain` line names the toolchain to use. With `GOTOOLCHAIN=auto` (the default), an older `go` command **downloads** the required toolchain from the module proxy, verified with the checksum database like any module.
- Stay on a **supported** Go release: each major release is supported until two newer major releases exist (so roughly a year). Security fixes come as **patch** releases (`1.27.x`); upgrade promptly. Subscribe to the [golang-announce](https://groups.google.com/g/golang-announce) list for pre-announcements.
- Build release binaries in CI with a pinned toolchain version, not with whatever happens to be on a developer laptop.

### 4.9 A CI pipeline for dependency security

```yaml
# .github/workflows/security.yml (GitHub Actions example)
name: security
on: [push, pull_request]
jobs:
  vuln:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@<commit-sha>
      - uses: actions/setup-go@<commit-sha>
        with:
          go-version-file: go.mod      # use the toolchain the module asks for
      - run: go mod verify             # cache matches go.sum
      - run: go mod tidy -diff         # go.mod/go.sum are clean (Go 1.23+)
      - run: go vet ./...
      - run: go test -race ./...
      - run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

Add a **scheduled** run (daily) of `govulncheck`: a new vulnerability can be published for code you have not changed in months. The official `golang/govulncheck-action` wraps the last step and can upload SARIF results to GitHub code scanning.

### 4.10 When a vulnerability is announced

1. **Assess**: does `govulncheck` report it at symbol level for your code? Which services and binaries ship the module (`go version -m` on artifacts, or your SBOMs)?
2. **Fix**: upgrade to the fixed version (`go get mod@fixed`), or upgrade Go for standard-library issues. If no fix exists: stop calling the vulnerable function, add input validation in front of it, or fork and patch with a `replace` directive (temporary, documented).
3. **Verify**: tests, `govulncheck` clean.
4. **Release and deploy**, then check what is running in production.
5. **Look back**: were you exploited? Logs, unusual traffic. Should the dependency be replaced?

For your **own** modules: publish a `SECURITY.md` with a contact, use GitHub security advisories, and report Go module vulnerabilities to the Go vulnerability database so `govulncheck` users learn about them.

### 4.11 Common mistakes

| Mistake | Fix |
| --- | --- |
| Not committing `go.sum`, or deleting it to "fix" a checksum error | commit it; a checksum mismatch is a **security** signal, investigate it |
| `GOSUMDB=off` or `GOFLAGS=-insecure` to make a build pass | fix the cause; use `GOPRIVATE` for private modules |
| `go get -u ./...` on Friday afternoon without review | small, reviewed, tested upgrades |
| Only scanning `go.mod` with a generic scanner | `govulncheck` knows which functions are affected |
| Ignoring standard-library findings | upgrade the Go patch version; pin `toolchain` |
| `go install tool@latest` in CI | `tool` directive or a pinned version |
| Adding a dependency for a one-line helper | the standard library, or copy it |
| Never re-scanning old services | scheduled `govulncheck` and SBOM-based monitoring |

### 4.12 Practice

1. Run `go list -m all | wc -l` and `go mod graph | wc -l` on a project of yours. Pick the dependency with the most transitive dependencies and decide whether you could replace it.
2. Run `govulncheck -show verbose ./...` on three of your projects and sort the findings by level.
3. Create a module that requires `golang.org/x/text@v0.3.5` and calls `language.Parse`; run `govulncheck`, then upgrade and run it again.
4. Add the CI workflow in 4.9 to a repository, with a daily scheduled run.
5. Run `capslock` on a project, then upgrade one dependency and compare the capability report.

---

## Summary

- **Secure coding**: threat-model first; Go prevents memory corruption (if race-free) but not logic, injection or DoS bugs. Use `crypto/rand` (`rand.Text`), constant-time comparison, bcrypt/Argon2id for passwords, AES-GCM with unique nonces, TLS defaults, timeouts and size limits on every server, `http.CrossOriginProtection` (Go 1.25+) for CSRF, authorisation per object, generic errors to clients, and limits on every resource.
- **Input validation**: validate at the boundary with allowlists, parse into types, check size → encoding → syntax → semantics. Keep data separate from code: SQL placeholders and identifier allowlists, `exec.Command` without a shell plus `--`, `os.Root` (Go 1.24+) for paths, `html/template` for HTML, `slog` for logs, local-only redirects, IP checks in `Dialer.Control` against SSRF, strict JSON (v2 in Go 1.27+ rejects duplicates and case-insensitive matches).
- **Secrets**: load from files or a secret manager, fail fast when missing, wrap in a `Secret` type that redacts in every format, redact URLs and log keys, set `cmd.Env` for children, never bake secrets into binaries or images, scan git, hash issued API keys, design for rotation with key IDs and HKDF.
- **Dependencies**: `go.sum` + the checksum database stop tampering; MVS stops surprise upgrades; Go runs no code at install time. Use `govulncheck` (symbol-level) in CI and on a schedule, upgrade in small reviewed steps, keep the Go toolchain patched, choose few, well-maintained dependencies, and pin tools.

## You are ready to move on when

- [ ] You can explain every lesson above in your own words.
- [ ] You can list five classes of bugs Go prevents and five it does not.
- [ ] You can write an HTTP server with timeouts, body limits, security headers and CSRF protection without looking.
- [ ] You can show an SQL, command and path injection and fix each one.
- [ ] You can explain why `html/template` output differs between an attribute, a URL and a script.
- [ ] You can build a `Secret` type that is redacted by `fmt`, `slog` and `encoding/json`.
- [ ] You can read a `govulncheck` report and decide what to do about each finding.
- [ ] You have solved the practice questions in each section.

---

[← 09.idiomatic-go](../09.idiomatic-go/README.md) | [↑ 03.pro](../README.md) | [11.projects →](../11.projects/README.md)
