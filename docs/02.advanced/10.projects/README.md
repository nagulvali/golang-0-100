# Projects

> **Level:** Intermediate · **Lessons:** 3 · Part of [02.advanced](../README.md)
>
> Every line of code on this page was built, vetted and tested with **Go 1.27.5**, including the race detector (`go test -race`). The minimum Go version of each project is given in its spec; features that need a newer Go are marked.

## Goal

Projects that combine concurrency, generics and the standard library.

## Contents

- [How to work through a project](#how-to-work-through-a-project)
- [Project 1: Concurrent web crawler](#project-1-concurrent-web-crawler)
  - [Spec](#spec)
  - [What you will practise](#what-you-will-practise)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module)
  - [Milestone 2: finding links in a page](#milestone-2-finding-links-in-a-page)
  - [Milestone 3: fetching a page behind an interface](#milestone-3-fetching-a-page-behind-an-interface)
  - [Milestone 4: a rate limiter](#milestone-4-a-rate-limiter)
  - [Milestone 5: the concurrent crawl](#milestone-5-the-concurrent-crawl)
  - [Milestone 6: testing the concurrent part](#milestone-6-testing-the-concurrent-part)
  - [Milestone 7: the command](#milestone-7-the-command)
  - [Milestone 8: try it on a safe site](#milestone-8-try-it-on-a-safe-site)
  - [Edge cases handled](#edge-cases-handled)
  - [Stretch goals](#stretch-goals)
- [Project 2: File sync tool](#project-2-file-sync-tool)
  - [Spec](#spec-1)
  - [What you will practise](#what-you-will-practise-1)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module-1)
  - [Milestone 2: scanning a folder](#milestone-2-scanning-a-folder)
  - [Milestone 3: planning, a pure function](#milestone-3-planning-a-pure-function)
  - [Milestone 4: applying the plan](#milestone-4-applying-the-plan)
  - [Milestone 5: once and forever](#milestone-5-once-and-forever)
  - [Milestone 6: tests with real folders](#milestone-6-tests-with-real-folders)
  - [Milestone 7: the command](#milestone-7-the-command-1)
  - [Milestone 8: try it](#milestone-8-try-it)
  - [Edge cases handled](#edge-cases-handled-1)
  - [Stretch goals](#stretch-goals-1)
- [Project 3: Generic collections library](#project-3-generic-collections-library)
  - [Spec](#spec-2)
  - [What you will practise](#what-you-will-practise-2)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module-2)
  - [Milestone 2: `Set`](#milestone-2-set)
  - [Milestone 3: generic methods, old and new](#milestone-3-generic-methods-old-and-new)
  - [Milestone 4: `omap.Map`, an insertion-ordered map](#milestone-4-omapmap-an-insertion-ordered-map)
  - [Milestone 5: `queue.Queue`, a ring buffer](#milestone-5-queuequeue-a-ring-buffer)
  - [Milestone 6: run every kind of test](#milestone-6-run-every-kind-of-test)
  - [Milestone 7: publish and use it](#milestone-7-publish-and-use-it)
  - [Edge cases handled](#edge-cases-handled-2)
  - [Stretch goals](#stretch-goals-2)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## How to work through a project

1. **Read the spec and the design section first.** Close this page and sketch the packages, types and goroutines yourself. Then compare.
2. **Follow the milestones in order.** Each one ends with something you can build or test.
3. **Type the code.** Copy-pasting teaches nothing. When a line surprises you, find the topic it comes from in the "What you will practise" table.
4. **Run the checks after every milestone:**

   ```bash
   go vet ./... && go test -race ./...
   ```

5. **Break it on purpose.** Remove a `close`, a `select` case or a mutex and watch which test or the race detector catches it. This is the fastest way to understand why each line is there.
6. **Do the stretch goals.** They are where you stop following and start designing.

The projects keep the shape you learned in [01.basics › 17.projects](../../01.basics/17.projects/README.md), with one addition for concurrent programs: the **context** is a parameter too.

```text
project/
├── go.mod
├── <logic>/              the real work, no flags, no os.Args, no printing
│   ├── *.go
│   └── *_test.go         fast unit tests with fakes, synctest, httptest, t.TempDir
└── cmd/<app>/
    ├── main.go           func main() { ctx := signal.NotifyContext(...); os.Exit(run(ctx, ...)) }
    └── main_test.go      tests call run() with a context, arguments and buffers
```

```go
// The heart of every testable, cancellable command-line program:
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int { ... }
```

Ctrl+C cancels `ctx`; everything that does work takes `ctx` and stops when it is cancelled; `run` returns an exit code. Tests pass their own context, so they can cancel a run or give it a deadline.

---

## Project 1: Concurrent web crawler

### Spec

A command-line tool that crawls one web site and reports every page it found and every broken link.

```text
crawl [flags] URL

  -workers int            number of concurrent requests (default 4)
  -depth int              how many links deep to follow (default 2)
  -max-pages int          stop after this many pages, 0 = no limit (default 100)
  -rate float             max requests per second, 0 = no limit (default 5)
  -timeout duration       give up on the whole crawl after this long (default 1m0s)
  -request-timeout dur.   timeout for one request (default 10s)
```

| Requirement | Detail |
| --- | --- |
| Scope | only pages on the **same host** as the start URL are fetched; links to other hosts are counted but not followed |
| Bounded | at most `-workers` requests in flight, at most `-rate` requests started per second, at most `-max-pages` pages |
| Each page once | a page is fetched at most once, even with cycles (`a → b → a`), fragments (`/a#top`), redirects or different spellings of the same URL |
| Cancellation | Ctrl+C or `-timeout` stops the crawl quickly, prints what was found so far and exits with 130 (interrupt) or 1 (timeout); no goroutine is left running |
| Only HTML is parsed | images, JSON and other content types are fetched (to check the link works) but not parsed |
| Report | one line per page, sorted by depth then URL; broken links (status ≥ 400 or network error) show the page that linked to them |
| Exit code | 0 all fine, 1 broken links or timeout, 2 bad usage, 130 interrupted |
| Requires | **Go 1.26+**: the code uses `sync.WaitGroup.Go` (1.25) and `testing/synctest` (1.25), and the current `golang.org/x/net` needs Go 1.26 |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| goroutines, unbuffered channels, `select` | coordinator and workers in `Crawl` | [05.concurrency](../05.concurrency/README.md) |
| the **nil channel** trick to switch a `select` case off | `var send chan<- job` | [05.concurrency › nil channels](../05.concurrency/README.md#8-nil-channels) |
| `sync.WaitGroup.Go` (Go 1.25) | starting workers | [05.concurrency › WaitGroup](../05.concurrency/README.md#3-waitgroup-and-wggo) |
| `context` for timeouts and cancellation | `Crawl`, `Fetch`, `Limiter.Wait`, `signal.NotifyContext` | [05.concurrency › context](../05.concurrency/README.md#13-context) |
| worker pool | `worker` | [06.concurrency-patterns › worker pools](../06.concurrency-patterns/README.md#3-worker-pools) |
| rate limiting | `Limiter` | [06.concurrency-patterns › rate limiting](../06.concurrency-patterns/README.md#5-rate-limiting) |
| interfaces for testability | `Fetcher`, `fakeFetcher` | [04.interfaces-in-depth › interface design](../04.interfaces-in-depth/README.md#3-interface-design) |
| range-over-func iterators | `doc.Descendants()` from `golang.org/x/net/html` | [02.iterators](../02.iterators/README.md) |
| `net/http`, `net/url`, `mime` | `HTTPFetcher`, `Normalize` | [09.standard-library](../09.standard-library/README.md) |
| a third-party module | `golang.org/x/net/html` | [08.modules-in-depth](../08.modules-in-depth/README.md) |
| fakes, `httptest`, `synctest`, the race detector | `*_test.go` | [07.advanced-testing](../07.advanced-testing/README.md) |

### Milestone 1: set up the module

```bash
mkdir crawler && cd crawler
go mod init example.com/crawler
go get golang.org/x/net/html@latest
go get go@1.26.0        # lower the go line to the real minimum (go mod init writes your own version)
mkdir -p crawler cmd/crawl cmd/demosite
```

```text
crawler/
├── go.mod
├── crawler/
│   ├── crawler.go       Config, Result, Crawl: the coordinator and the workers
│   ├── fetch.go         Fetcher interface and the HTTP implementation
│   ├── links.go         ExtractLinks and Normalize
│   ├── limiter.go       a small rate limiter
│   └── *_test.go
└── cmd/
    ├── crawl/           the command
    └── demosite/        a fake site on localhost to crawl safely
```

After `go mod tidy`, `go.mod` looks like this:

```text
module example.com/crawler

go 1.26.0

require golang.org/x/net v0.65.0
```

You cannot go below 1.26.0: `golang.org/x/net v0.65.0` itself requires Go 1.26, and [the `go` line takes part in version selection](../08.modules-in-depth/README.md#27-the-go-line-is-a-requirement-too-go-121), so `go get go@1.25.0` downgrades `x/net` too (to v0.58.0, the newest version that still supports Go 1.25). That is MVS working in reverse.

### Milestone 2: finding links in a page

Start with the part that has no concurrency at all: given an HTML page, which URLs does it link to? Two rules make everything later simpler:

- **Return absolute URLs.** `href="setup.html"` on `https://example.com/docs/intro.html` means `https://example.com/docs/setup.html`. `url.URL.Parse` (a method on the *base* URL) resolves relative references correctly, including `../`, `/root`, `//other-host` and `?query`.
- **Normalise every URL**, so that one page has one spelling: lower-case host, no default port, no `#fragment`, `/` for an empty path. Otherwise `/a`, `/a#top` and `HTTP://Site:80/a` would be crawled three times.

Do not parse HTML with regular expressions: real pages have attributes in any order, single quotes, comments and broken markup. `golang.org/x/net/html` is the parser browsers' rules are written for, maintained by the Go team. Recent versions add `Node.Descendants()`, which returns an `iter.Seq[*html.Node]`, so walking the tree is a plain `for range`.

`crawler/links.go`:

```go
package crawler

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// ExtractLinks parses an HTML document and returns the absolute http and
// https URLs of its <a href="..."> links, in document order, without
// duplicates. Relative links are resolved against base, or against the
// document's <base href> if it has one. Fragments (#section) are removed.
func ExtractLinks(base *url.URL, r io.Reader) ([]string, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	var hrefs []string
	for n := range doc.Descendants() { // golang.org/x/net/html, an iter.Seq
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "base":
			if b, ok := attr(n, "href"); ok {
				if u, err := base.Parse(b); err == nil {
					base = u // later links resolve against <base href>
				}
			}
		case "a":
			if h, ok := attr(n, "href"); ok {
				hrefs = append(hrefs, h)
			}
		}
	}

	seen := make(map[string]bool)
	var links []string
	for _, h := range hrefs {
		u, err := base.Parse(strings.TrimSpace(h))
		if err != nil {
			continue // malformed URL: skip it
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			continue // mailto:, javascript:, tel:, ftp:, ...
		}
		s := Normalize(u)
		if !seen[s] {
			seen[s] = true
			links = append(links, s)
		}
	}
	return links, nil
}

// Normalize returns a canonical form of u, so that equal pages compare
// equal: lower-case scheme and host, no default port, no fragment, and
// "/" instead of an empty path.
func Normalize(u *url.URL) string {
	c := *u // copy: never modify the caller's URL
	c.Scheme = strings.ToLower(c.Scheme)
	c.Host = strings.ToLower(c.Host)
	if (c.Scheme == "http" && c.Port() == "80") || (c.Scheme == "https" && c.Port() == "443") {
		c.Host = c.Hostname()
	}
	c.Fragment = ""
	c.RawFragment = ""
	if c.Path == "" {
		c.Path = "/"
	}
	return c.String()
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}
```

Test it with a table of tricky inputs. This is where most crawler bugs live, and it needs no network:

`crawler/links_test.go`:

```go
package crawler

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	base, _ := url.Parse("https://example.com/docs/intro.html")
	tests := []struct {
		name string
		html string
		want []string
	}{
		{"relative", `<a href="setup.html">`, []string{"https://example.com/docs/setup.html"}},
		{"root relative", `<a href="/about">`, []string{"https://example.com/about"}},
		{"parent", `<a href="../blog/">`, []string{"https://example.com/blog/"}},
		{"absolute other host", `<a href="http://other.org/x">`, []string{"http://other.org/x"}},
		{"protocol relative", `<a href="//cdn.example.com/a">`, []string{"https://cdn.example.com/a"}},
		{"fragment removed", `<a href="setup.html#step-2">`, []string{"https://example.com/docs/setup.html"}},
		{"only fragment means this page", `<a href="#top">`, []string{"https://example.com/docs/intro.html"}},
		{"duplicates removed", `<a href="a"></a><a href="a#x"></a><a href="./a">`, []string{"https://example.com/docs/a"}},
		{"non-http schemes skipped", `<a href="mailto:a@b.c"></a><a href="javascript:void(0)"></a><a href="tel:123">`, nil},
		{"no href", `<a name="anchor">`, nil},
		{"spaces trimmed", `<a href="  setup.html  ">`, []string{"https://example.com/docs/setup.html"}},
		{"upper-case host and default port", `<a href="HTTPS://EXAMPLE.COM:443/X">`, []string{"https://example.com/X"}},
		{"base href", `<base href="https://example.com/v2/"><a href="page">`, []string{"https://example.com/v2/page"}},
		{"malformed skipped", `<a href="http://[::1">`, nil},
		{"broken html still parsed", `<div><p><a href="x">unclosed`, []string{"https://example.com/docs/x"}},
		{"document order", `<a href="b"></a><a href="a">`, []string{"https://example.com/docs/b", "https://example.com/docs/a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractLinks(base, strings.NewReader(tt.html))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := map[string]string{
		"http://Example.COM":              "http://example.com/",
		"http://example.com:80/a":         "http://example.com/a",
		"https://example.com:8443/a#frag": "https://example.com:8443/a",
		"https://example.com/a?q=1":       "https://example.com/a?q=1",
	}
	for in, want := range tests {
		u, err := url.Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := Normalize(u); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}
```

```bash
go test ./crawler -run 'TestExtractLinks|TestNormalize' -v 2>&1 | tail -3
```

### Milestone 3: fetching a page behind an interface

The crawler needs "give me the links of this URL". Hide HTTP behind a one-method interface, so the concurrent part can be tested with a fake that needs no network and no time:

`crawler/fetch.go`:

```go
package crawler

import (
	"context"
	"io"
	"mime"
	"net/http"
)

// Page is what a Fetcher learned about one URL.
type Page struct {
	URL    string   // final URL, after redirects
	Status int      // HTTP status code
	Links  []string // absolute links found on the page (HTML pages only)
}

// Fetcher downloads one page. Crawl calls Fetch from many goroutines at
// once, so implementations must be safe for concurrent use.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (*Page, error)
}

// HTTPFetcher fetches pages over HTTP and extracts links from HTML pages.
type HTTPFetcher struct {
	Client    *http.Client // nil means http.DefaultClient
	UserAgent string       // sent with every request if not empty
	MaxBytes  int64        // read at most this much of a body; 0 means 2 MiB
}

// Fetch implements Fetcher.
func (f *HTTPFetcher) Fetch(ctx context.Context, rawURL string) (*Page, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if f.UserAgent != "" {
		req.Header.Set("User-Agent", f.UserAgent)
	}
	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	limit := f.MaxBytes
	if limit <= 0 {
		limit = 2 << 20
	}
	body := io.LimitReader(resp.Body, limit)

	page := &Page{URL: Normalize(resp.Request.URL), Status: resp.StatusCode}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK || mediaType != "text/html" {
		io.Copy(io.Discard, body) // drain, so the connection can be reused
		return page, nil
	}
	page.Links, err = ExtractLinks(resp.Request.URL, body)
	return page, err
}
```

Details that matter in production:

| Line | Why |
| --- | --- |
| `http.NewRequestWithContext` | cancelling the crawl aborts requests that are in flight |
| `defer resp.Body.Close()` | without it, every request leaks a connection |
| `io.Copy(io.Discard, body)` for non-HTML | draining the body lets the HTTP client reuse the connection |
| `io.LimitReader` | a 5 GB "page" cannot exhaust memory |
| `resp.Request.URL` | after redirects, this is the URL that answered; links are relative to it |
| `mime.ParseMediaType` | `text/html; charset=utf-8` and `TEXT/HTML` are both HTML |
| status ≠ 200 is **not** an error | a 404 is a result to report; `err` is for "no answer at all" |

### Milestone 4: a rate limiter

Being polite matters: hammering a server with 50 parallel requests can get you blocked or take the site down. A **rate limit** spaces out request starts; the **worker count** limits how many run at once. You need both.

The limiter below reserves a time slot under a mutex, then sleeps outside the lock. Many workers can wait at the same time, each for its own slot. A `nil` limiter means "no limit", so callers never need an `if`.

`crawler/limiter.go`:

```go
package crawler

import (
	"context"
	"sync"
	"time"
)

// Limiter spaces out events so that at most perSecond of them start each
// second. It is safe for concurrent use. A nil *Limiter never waits.
type Limiter struct {
	mu       sync.Mutex
	interval time.Duration // time between two events
	next     time.Time     // earliest time the next event may start
}

// NewLimiter returns a Limiter for perSecond events per second.
// perSecond <= 0 means "no limit" and returns nil.
func NewLimiter(perSecond float64) *Limiter {
	if perSecond <= 0 {
		return nil
	}
	return &Limiter{interval: time.Duration(float64(time.Second) / perSecond)}
}

// Wait blocks until the caller may start its event, or until ctx is done.
// It returns ctx.Err() if ctx ended first.
func (l *Limiter) Wait(ctx context.Context) error {
	if l == nil {
		return ctx.Err()
	}

	// Reserve a time slot while holding the lock, then sleep without it.
	l.mu.Lock()
	now := time.Now()
	slot := l.next
	if slot.Before(now) {
		slot = now
	}
	l.next = slot.Add(l.interval)
	l.mu.Unlock()

	wait := time.Until(slot)
	if wait <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
```

Testing timing code with real sleeps is slow and flaky. `testing/synctest` (Go 1.25+) runs the test in a **bubble with a fake clock**: time jumps forward whenever every goroutine in the bubble is blocked. Five events at 10 per second take exactly 400 ms of fake time and a few microseconds of real time:

`crawler/limiter_test.go`:

```go
package crawler

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// synctest (Go 1.25+) gives the test a fake clock: time only moves when
// every goroutine is blocked, so these tests take microseconds, not seconds.

func TestLimiterSpacesEvents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLimiter(10) // one event every 100ms
		start := time.Now()
		for range 5 {
			if err := l.Wait(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		// The first event is immediate, the other four wait 100ms each.
		if got := time.Since(start); got != 400*time.Millisecond {
			t.Errorf("5 events took %v, want 400ms", got)
		}
	})
}

func TestLimiterConcurrentCallers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLimiter(2) // every 500ms
		start := time.Now()
		done := make(chan time.Duration, 3)
		for range 3 {
			go func() {
				l.Wait(context.Background())
				done <- time.Since(start)
			}()
		}
		var latest time.Duration
		for range 3 {
			latest = max(latest, <-done)
		}
		if latest != time.Second {
			t.Errorf("last of 3 callers started after %v, want 1s", latest)
		}
	})
}

func TestLimiterCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLimiter(1)
		l.Wait(context.Background()) // uses the first slot
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		err := l.Wait(ctx) // would have to wait 1s
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want DeadlineExceeded", err)
		}
	})
}

func TestNilLimiterNeverWaits(t *testing.T) {
	var l *Limiter = NewLimiter(0)
	if l != nil {
		t.Fatal("NewLimiter(0) should return nil")
	}
	for range 1000 {
		if err := l.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}
```

> In production, the well-tested [`golang.org/x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate) package does the same job, with bursts. Writing your own once is how you learn what it does.

### Milestone 5: the concurrent crawl

This is the heart of the project. The design:

```text
                       jobs (unbuffered)
            ┌──────────────────────────────────┐
            │                                  ▼
   ┌────────┴────────┐                ┌─────────────────┐
   │   coordinator   │                │ worker 1..N     │  limiter.Wait
   │ (Crawl's own    │                │  Fetch(url)     │  → HTTP GET
   │  goroutine)     │                └────────┬────────┘
   │ owns: queue,    │                         │
   │ seen, out,      │◄────────────────────────┘
   │ inFlight        │       results (unbuffered)
   └─────────────────┘
```

- **One goroutine owns all the state.** The coordinator alone reads and writes `queue`, `seen`, `out` and `inFlight`, so they need **no mutex**. Workers only fetch. This "share memory by communicating" design is easier to get right than a shared `map` with locks, and it makes the end of the crawl easy to detect.
- **Knowing when you are done** is the hard part of every crawler. With a shared queue and a `WaitGroup`, you can deadlock or exit early. Here it is a counter: when nothing is queued and nothing is in flight (`inFlight == 0`), no new links can ever arrive.
- **The nil-channel trick.** In a `select`, a case on a `nil` channel never fires. When there is nothing to send, `send` stays `nil` and the coordinator only waits for results or cancellation.
- **Deduplicate when queueing, not when fetching.** `seen[link] = true` happens before the link enters the queue, so a page linked from 100 pages is queued once.
- **Shut down in the right order:** cancel the workers' context (busy workers give up), close `jobs` (idle workers leave their `range` loop), then `wg.Wait()`. After `Crawl` returns, no goroutine of it is still running.

`crawler/crawler.go`:

```go
// Package crawler crawls the pages of one web site concurrently, with a
// bounded number of workers, an optional rate limit and cancellation.
package crawler

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"slices"
	"sync"
)

// Config controls a crawl. The zero value crawls only the start page with
// one worker and no rate limit.
type Config struct {
	Workers  int     // pages fetched at the same time; < 1 means 1
	MaxDepth int     // follow links this many levels deep; 0 = start page only
	MaxPages int     // stop after this many pages; 0 = no limit
	Rate     float64 // at most this many requests per second; 0 = no limit
}

// Result describes one crawled URL.
type Result struct {
	URL    string   // the URL that was requested
	Final  string   // the URL after redirects ("" on error)
	From   string   // the page where the link was found ("" for the start page)
	Depth  int      // number of links followed from the start page
	Status int      // HTTP status (0 on error)
	Links  []string // links found on the page
	Err    error    // network error, if any
}

// ErrBadStart is returned when the start URL cannot be crawled.
var ErrBadStart = errors.New("crawler: start URL must be an absolute http or https URL")

type job struct {
	url   string
	depth int
	from  string
}

// Crawl fetches start and every page reachable from it on the same host,
// up to cfg.MaxDepth links away. It returns one Result per fetched URL,
// sorted by depth and then URL.
//
// If ctx is cancelled or times out, Crawl stops early and returns the
// results collected so far together with ctx's error.
func Crawl(ctx context.Context, f Fetcher, start string, cfg Config) ([]Result, error) {
	u, err := url.Parse(start)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, ErrBadStart
	}
	start = Normalize(u)
	host := u.Hostname()

	workers := max(cfg.Workers, 1)
	limiter := NewLimiter(cfg.Rate)

	// workCtx lets Crawl stop its workers when it is finished, even if the
	// caller's ctx is still alive.
	workCtx, stop := context.WithCancel(ctx)
	defer stop()

	jobs := make(chan job)
	results := make(chan Result)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() { // Go 1.25+
			worker(workCtx, f, limiter, jobs, results)
		})
	}

	// The coordinator: this goroutine alone owns queue, seen and out,
	// so they need no mutex.
	queue := []job{{url: start}}
	seen := map[string]bool{start: true}
	inFlight := 0
	var out []Result

loop:
	for {
		// Only offer a job when there is one and the page budget allows it.
		// A nil channel blocks forever, which disables that select case.
		var send chan<- job
		var next job
		budget := cfg.MaxPages == 0 || len(out)+inFlight < cfg.MaxPages
		if len(queue) > 0 && budget {
			send, next = jobs, queue[0]
		}
		if send == nil && inFlight == 0 {
			break // nothing queued (or no budget) and nothing running: done
		}

		select {
		case send <- next:
			queue = queue[1:]
			inFlight++
		case r := <-results:
			inFlight--
			out = append(out, r)
			if r.Final != "" {
				seen[r.Final] = true // a redirect target counts as visited
			}
			if r.Depth >= cfg.MaxDepth {
				continue
			}
			for _, link := range r.Links {
				lu, err := url.Parse(link)
				if err != nil || lu.Hostname() != host || seen[link] {
					continue
				}
				seen[link] = true
				queue = append(queue, job{url: link, depth: r.Depth + 1, from: r.URL})
			}
		case <-ctx.Done():
			break loop
		}
	}

	stop()      // tell busy workers to give up
	close(jobs) // tell idle workers there is no more work
	wg.Wait()   // no goroutine outlives Crawl

	slices.SortFunc(out, func(a, b Result) int {
		return cmp.Or(cmp.Compare(a.Depth, b.Depth), cmp.Compare(a.URL, b.URL))
	})
	return out, ctx.Err()
}

func worker(ctx context.Context, f Fetcher, limiter *Limiter, jobs <-chan job, results chan<- Result) {
	for j := range jobs {
		if limiter.Wait(ctx) != nil {
			return // cancelled while waiting for our turn
		}
		r := Result{URL: j.url, From: j.from, Depth: j.depth}
		page, err := f.Fetch(ctx, j.url)
		if err != nil {
			r.Err = err
		} else {
			r.Final, r.Status, r.Links = page.URL, page.Status, page.Links
		}
		select {
		case results <- r:
		case <-ctx.Done():
			return
		}
	}
}
```

Two more points:

- **`cmp.Or` for multi-key sorting**: `cmp.Or(cmp.Compare(a.Depth, b.Depth), cmp.Compare(a.URL, b.URL))` returns the first non-zero comparison. Concurrent crawling finishes pages in random order; sorting makes the output stable.
- **Partial results on cancellation**: returning `out` together with `ctx.Err()` lets the caller print what was found before the timeout.

### Milestone 6: testing the concurrent part

The fake fetcher serves a made-up site from a map, records which URLs it fetched and measures the highest number of concurrent calls. With `synctest`, a test with 50 pages that each "take" 10 ms runs instantly and can assert exact timings:

`crawler/crawler_test.go`:

```go
package crawler

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// fakeFetcher serves a made-up site from a map: URL -> links on that page.
// URLs not in the map are 404s; URLs in errs fail with a network error.
type fakeFetcher struct {
	pages map[string][]string
	errs  map[string]error
	delay time.Duration // simulated network time

	mu      sync.Mutex
	fetched []string
	active  atomic.Int32
	maxSeen atomic.Int32
}

func (f *fakeFetcher) Fetch(ctx context.Context, url string) (*Page, error) {
	n := f.active.Add(1)
	defer f.active.Add(-1)
	for {
		old := f.maxSeen.Load()
		if n <= old || f.maxSeen.CompareAndSwap(old, n) {
			break
		}
	}
	f.mu.Lock()
	f.fetched = append(f.fetched, url)
	f.mu.Unlock()

	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err := f.errs[url]; err != nil {
		return nil, err
	}
	links, ok := f.pages[url]
	if !ok {
		return &Page{URL: url, Status: 404}, nil
	}
	return &Page{URL: url, Status: 200, Links: links}, nil
}

const root = "https://site.test/"

// A small site with a cycle (a <-> b), a broken link, an external link
// and a page that fails with a network error.
func site() *fakeFetcher {
	return &fakeFetcher{
		pages: map[string][]string{
			root:            {root + "a", root + "b", "https://other.test/x"},
			root + "a":      {root + "b", root, root + "deep"},
			root + "b":      {root + "a", root + "missing", root + "flaky"},
			root + "deep":   {root + "deeper"},
			root + "deeper": {},
		},
		errs: map[string]error{root + "flaky": errors.New("connection reset")},
	}
}

func urls(rs []Result) []string {
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("d%d %s %d", r.Depth, r.URL[len(root)-1:], r.Status))
	}
	return out
}

func TestCrawlDepths(t *testing.T) {
	tests := []struct {
		depth int
		want  []string
	}{
		{0, []string{"d0 / 200"}},
		{1, []string{"d0 / 200", "d1 /a 200", "d1 /b 200"}},
		{2, []string{"d0 / 200", "d1 /a 200", "d1 /b 200", "d2 /deep 200", "d2 /flaky 0", "d2 /missing 404"}},
		{9, []string{"d0 / 200", "d1 /a 200", "d1 /b 200", "d2 /deep 200", "d2 /flaky 0", "d2 /missing 404", "d3 /deeper 200"}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint("depth ", tt.depth), func(t *testing.T) {
			got, err := Crawl(context.Background(), site(), root, Config{Workers: 3, MaxDepth: tt.depth})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(urls(got), tt.want) {
				t.Errorf("got  %q\nwant %q", urls(got), tt.want)
			}
		})
	}
}

func TestCrawlVisitsEachPageOnce(t *testing.T) {
	f := site()
	if _, err := Crawl(context.Background(), f, root, Config{Workers: 4, MaxDepth: 10}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(f.fetched)
	if c := slices.Compact(slices.Clone(f.fetched)); len(c) != len(f.fetched) {
		t.Errorf("some pages were fetched twice: %q", f.fetched)
	}
	if slices.Contains(f.fetched, "https://other.test/x") {
		t.Error("followed a link to another host")
	}
}

func TestCrawlReportsErrorsAndParents(t *testing.T) {
	got, _ := Crawl(context.Background(), site(), root, Config{Workers: 2, MaxDepth: 2})
	for _, r := range got {
		if r.URL == root+"flaky" {
			if r.Err == nil || r.From != root+"b" {
				t.Errorf("flaky: Err=%v From=%q", r.Err, r.From)
			}
			return
		}
	}
	t.Error("flaky page missing from results")
}

func TestCrawlMaxPages(t *testing.T) {
	got, err := Crawl(context.Background(), site(), root, Config{Workers: 4, MaxDepth: 10, MaxPages: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Errorf("got %d pages, want 3", len(got))
	}
}

func TestCrawlRespectsWorkerLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pages := map[string][]string{root: nil}
		for i := range 50 {
			u := fmt.Sprintf("%sp%d", root, i)
			pages[root] = append(pages[root], u)
			pages[u] = nil
		}
		f := &fakeFetcher{pages: pages, delay: 10 * time.Millisecond}
		got, err := Crawl(context.Background(), f, root, Config{Workers: 5, MaxDepth: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 51 {
			t.Errorf("got %d results, want 51", len(got))
		}
		if m := f.maxSeen.Load(); m != 5 {
			t.Errorf("max concurrent fetches = %d, want 5", m)
		}
	})
}

func TestCrawlRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		got, _ := Crawl(context.Background(), site(), root, Config{Workers: 8, MaxDepth: 9, Rate: 10})
		// 7 requests at 10 per second: the last starts 600ms after the first.
		if len(got) != 7 {
			t.Fatalf("got %d results, want 7", len(got))
		}
		if d := time.Since(start); d != 600*time.Millisecond {
			t.Errorf("crawl took %v, want 600ms", d)
		}
	})
}

func TestCrawlCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := site()
		f.delay = time.Hour // every request hangs
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		got, err := Crawl(ctx, f, root, Config{Workers: 2, MaxDepth: 5})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want DeadlineExceeded", err)
		}
		if len(got) != 0 {
			t.Errorf("got %d results, want 0", len(got))
		}
		// synctest.Test fails the test if any goroutine started inside it
		// is still running at the end, so this also proves Crawl leaks nothing.
	})
}

func TestCrawlBadStart(t *testing.T) {
	for _, s := range []string{"", "example.com", "ftp://example.com/", "/relative", "http://"} {
		if _, err := Crawl(context.Background(), site(), s, Config{}); !errors.Is(err, ErrBadStart) {
			t.Errorf("Crawl(%q): err = %v, want ErrBadStart", s, err)
		}
	}
}
```

`TestCrawlCancel` is the most valuable test here: every request hangs for an hour, the context times out after one (fake) second, and `synctest.Test` itself **fails the test if any goroutine is still running** when the function returns. That is a goroutine-leak detector for free.

And an end-to-end test against a real HTTP server from `net/http/httptest`, including a redirect, a 404, a JSON file and an external link:

`crawler/fetch_test.go`:

```go
package crawler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newSite starts a real HTTP server with a few pages, redirects and errors.
func newSite(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, body)
		}
	}
	mux.HandleFunc("GET /{$}", page(`<a href="/about">About</a> <a href="/old">Old</a>
		<a href="/missing">Missing</a> <a href="/data.json">Data</a> <a href="https://other.test/">Other</a>`))
	mux.HandleFunc("GET /about", page(`<a href="/">Home</a> <a href="/team#people">Team</a>`))
	mux.HandleFunc("GET /team", page(`no links here`))
	mux.Handle("GET /old", http.RedirectHandler("/team", http.StatusMovedPermanently))
	mux.HandleFunc("GET /data.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"href": "/not-a-link"}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestHTTPFetcher(t *testing.T) {
	srv := newSite(t)
	f := &HTTPFetcher{Client: srv.Client()}

	p, err := f.Fetch(context.Background(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != 200 || len(p.Links) != 5 {
		t.Errorf("home: status %d, %d links: %q", p.Status, len(p.Links), p.Links)
	}

	p, _ = f.Fetch(context.Background(), srv.URL+"/old")
	if p.URL != srv.URL+"/team" || p.Status != 200 {
		t.Errorf("redirect: got URL %q status %d", p.URL, p.Status)
	}

	p, _ = f.Fetch(context.Background(), srv.URL+"/data.json")
	if len(p.Links) != 0 {
		t.Errorf("JSON should have no links, got %q", p.Links)
	}

	p, _ = f.Fetch(context.Background(), srv.URL+"/missing")
	if p.Status != 404 {
		t.Errorf("missing: status %d", p.Status)
	}
}

func TestCrawlRealServer(t *testing.T) {
	srv := newSite(t)
	f := &HTTPFetcher{Client: srv.Client()}
	got, err := Crawl(context.Background(), f, srv.URL, Config{Workers: 3, MaxDepth: 3})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, r := range got {
		lines = append(lines, fmt.Sprintf("d%d %s %d", r.Depth, strings.TrimPrefix(r.URL, srv.URL), r.Status))
	}
	want := []string{
		"d0 / 200",
		"d1 /about 200",
		"d1 /data.json 200",
		"d1 /missing 404",
		"d1 /old 200",
	}
	// /team is reached through the redirect from /old (depth 1) and through
	// /about (depth 2). Whichever comes first wins; the other is skipped
	// because /team is already marked as seen.
	got2 := strings.Join(lines, "\n")
	if !strings.HasPrefix(got2, strings.Join(want, "\n")) {
		t.Errorf("got:\n%s", got2)
	}
	if n := strings.Count(got2, "/team"); n > 1 {
		t.Errorf("/team crawled %d times", n)
	}
}
```

### Milestone 7: the command

`run` owns everything that touches the outside world: flags, the HTTP client with its per-request timeout, the overall timeout, printing and exit codes.

`cmd/crawl/main.go`:

```go
// Command crawl crawls a web site and reports every page and broken link.
//
//	crawl [flags] URL
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/crawler/crawler"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("crawl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	workers := fs.Int("workers", 4, "number of concurrent requests")
	depth := fs.Int("depth", 2, "how many links deep to follow")
	maxPages := fs.Int("max-pages", 100, "stop after this many pages (0 = no limit)")
	rate := fs.Float64("rate", 5, "max requests per second (0 = no limit)")
	timeout := fs.Duration("timeout", time.Minute, "give up on the whole crawl after this long")
	reqTimeout := fs.Duration("request-timeout", 10*time.Second, "timeout for one request")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: crawl [flags] URL")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	fetcher := &crawler.HTTPFetcher{
		Client:    &http.Client{Timeout: *reqTimeout},
		UserAgent: "crawl-tutorial/1.0",
	}
	cfg := crawler.Config{Workers: *workers, MaxDepth: *depth, MaxPages: *maxPages, Rate: *rate}

	start := time.Now()
	results, err := crawler.Crawl(ctx, fetcher, fs.Arg(0), cfg)
	if errors.Is(err, crawler.ErrBadStart) {
		fmt.Fprintln(stderr, "crawl:", err)
		return 2
	}

	broken := 0
	for _, r := range results {
		switch {
		case r.Err != nil:
			broken++
			fmt.Fprintf(stdout, "ERR  d%d %s (linked from %s): %v\n", r.Depth, r.URL, r.From, r.Err)
		case r.Status >= 400:
			broken++
			fmt.Fprintf(stdout, "%d  d%d %s (linked from %s)\n", r.Status, r.Depth, r.URL, r.From)
		default:
			fmt.Fprintf(stdout, "%d  d%d %s (%d links)\n", r.Status, r.Depth, r.URL, len(r.Links))
		}
	}
	fmt.Fprintf(stdout, "\n%d pages, %d broken, %s\n", len(results), broken, time.Since(start).Round(100*time.Millisecond))

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(stderr, "crawl: stopped early: timeout")
		return 1
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(stderr, "crawl: stopped early: interrupted")
		return 130
	case broken > 0:
		return 1
	}
	return 0
}
```

`cmd/crawl/main_test.go`:

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<a href="/ok">ok</a> <a href="/gone">gone</a>`)
	})
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `fine`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var out, errOut strings.Builder
	code := run(context.Background(), []string{"-rate", "0", srv.URL}, &out, &errOut)
	if code != 1 {
		t.Errorf("exit code %d, want 1 (one broken link)\n%s%s", code, out.String(), errOut.String())
	}
	for _, want := range []string{
		"200  d0 " + srv.URL + "/ (2 links)",
		"404  d1 " + srv.URL + "/gone (linked from " + srv.URL + "/)",
		"3 pages, 1 broken",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestRunUsage(t *testing.T) {
	var out, errOut strings.Builder
	if code := run(context.Background(), nil, &out, &errOut); code != 2 {
		t.Errorf("no args: exit code %d, want 2", code)
	}
	if code := run(context.Background(), []string{"not a url"}, &out, &errOut); code != 2 {
		t.Errorf("bad URL: exit code %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "start URL must be") {
		t.Errorf("stderr: %s", errOut.String())
	}
}

func TestRunCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errOut strings.Builder
	if code := run(ctx, []string{"http://127.0.0.1:1/"}, &out, &errOut); code != 130 {
		t.Errorf("exit code %d, want 130", code)
	}
}
```

### Milestone 8: try it on a safe site

Never point a crawler you are developing at someone else's site. This small server is a site you own, with a slow page, a broken link, an image and an external link:

`cmd/demosite/main.go`:

```go
// Command demosite serves a small fake web site on localhost, so you can
// try the crawler without sending requests to anyone else's server.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	flag.Parse()

	pages := map[string]string{
		"/":               `<h1>Home</h1> <a href="/blog/">Blog</a> <a href="/about">About</a> <a href="https://go.dev/">Go</a>`,
		"/about":          `<a href="/">Home</a> <a href="/contact">Contact</a> <a href="mailto:me@example.com">Mail</a>`,
		"/contact":        `<a href="/about">About</a> <a href="/old-page">An old link</a>`,
		"/blog/":          `<a href="post-1">Post 1</a> <a href="post-2">Post 2</a> <a href="/slow">Slow</a>`,
		"/blog/post-1":    `<a href="/blog/">Back</a> <a href="post-1#comments">Comments</a>`,
		"/blog/post-2":    `<a href="/blog/">Back</a> <a href="/images/cat.png">Cat</a>`,
		"/slow":           `This page takes a second.`,
		"/images/cat.png": "",
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/slow" {
			time.Sleep(time.Second)
		}
		if r.URL.Path == "/images/cat.png" {
			w.Header().Set("Content-Type", "image/png")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<!doctype html><title>%s</title>%s", r.URL.Path, body)
	})
	log.Printf("serving the demo site on http://%s/", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
```

In one terminal:

```bash
$ go run ./cmd/demosite
2026/12/14 16:44:07 serving the demo site on http://localhost:8080/
```

In another (output below is from the built binary, so the exit codes are real; `go run` always reports `exit status 1` for any failure):

```bash
$ go build -o crawl ./cmd/crawl
$ ./crawl -depth 3 http://localhost:8080/
200  d0 http://localhost:8080/ (3 links)
200  d1 http://localhost:8080/about (2 links)
200  d1 http://localhost:8080/blog/ (3 links)
200  d2 http://localhost:8080/blog/post-1 (2 links)
200  d2 http://localhost:8080/blog/post-2 (2 links)
200  d2 http://localhost:8080/contact (2 links)
200  d2 http://localhost:8080/slow (0 links)
200  d3 http://localhost:8080/images/cat.png (0 links)
404  d3 http://localhost:8080/old-page (linked from http://localhost:8080/contact)

9 pages, 1 broken, 1.8s
$ echo $?
1
```

`https://go.dev/` was counted as a link on the home page but not fetched (another host), the `mailto:` link was ignored, `post-1#comments` was recognised as `post-1`, and the image was fetched but not parsed.

A timeout stops the crawl and still prints what was found:

```bash
$ ./crawl -timeout 1500ms -rate 2 -depth 5 http://localhost:8080/
200  d0 http://localhost:8080/ (3 links)
200  d1 http://localhost:8080/about (2 links)
200  d1 http://localhost:8080/blog/ (3 links)

3 pages, 0 broken, 1.5s
crawl: stopped early: timeout
$ echo $?
1
```

Ctrl+C after about 2.5 seconds with `-rate 1`:

```bash
$ ./crawl -rate 1 -depth 5 http://localhost:8080/
200  d0 http://localhost:8080/ (3 links)
200  d1 http://localhost:8080/about (2 links)
200  d1 http://localhost:8080/blog/ (3 links)
^C
3 pages, 0 broken, 2.5s
crawl: stopped early: interrupted
$ echo $?
130
```

Bad usage:

```bash
$ ./crawl localhost:8080
crawl: crawler: start URL must be an absolute http or https URL
$ echo $?
2
```

The checks:

```bash
$ go vet ./... && go test -race ./...
ok  	example.com/crawler/cmd/crawl	1.018s
ok  	example.com/crawler/crawler	1.027s
$ go test -cover ./...
ok  	example.com/crawler/cmd/crawl	0.008s	coverage: 79.5% of statements
ok  	example.com/crawler/crawler	0.011s	coverage: 95.8% of statements
```

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| cycles (`a → b → a`), self links, `#fragment` links | each page fetched once (`seen` is set when a link is queued) |
| `HTTP://Site:80/a` vs `http://site/a` | one URL after `Normalize` |
| relative, `../`, root-relative, protocol-relative links, `<base href>` | resolved like a browser does |
| `mailto:`, `javascript:`, `tel:`, malformed URLs | ignored |
| links to other hosts | counted in the page's links, never fetched |
| redirect to a page already seen | the final URL is marked seen, so it is not fetched again later |
| non-HTML (images, JSON, PDFs) | fetched to check the status, body drained, not parsed |
| huge responses | only the first 2 MiB are read |
| 404, 500 | reported as broken with the page that linked to them |
| DNS error, refused connection, request timeout | `ERR` line with the error, counted as broken |
| invalid start URL | exit 2 with a clear message, nothing fetched |
| `-max-pages` reached | no new requests; requests in flight are allowed to finish |
| timeout or Ctrl+C | in-flight requests aborted, partial report, exit 1 or 130, no goroutine leaks (tested with `synctest`) |
| a worker cancelled while waiting for the rate limiter | gives up immediately (`Limiter.Wait` returns `ctx.Err()`) |

Known limitation: with several workers, a page reachable at depth 1 and at depth 2 may be discovered first through the deeper path if that worker happens to finish first, and then its links are followed one level less. A strictly breadth-first crawl (finish all of depth N before starting N+1) fixes this; see the stretch goals.

### Stretch goals

1. **robots.txt**: fetch `/robots.txt` first and skip disallowed paths for your user agent.
2. **Strict breadth-first order**: process the crawl level by level, so every page gets its true minimum depth.
3. **Per-host limits**: allow following other hosts with `-hosts a.com,b.com`, with a separate `Limiter` per host.
4. **Use `golang.org/x/time/rate`** instead of your limiter, with a burst of 3. Compare the code.
5. **Retry with back-off**: retry network errors and 429/503 responses up to 3 times, waiting 1 s, 2 s, 4 s, honouring `Retry-After`. Test it with `synctest`.
6. **JSON output**: add `-json` that prints one JSON object per page (`encoding/json`), for use with `jq`.
7. **Sitemap**: write the discovered pages as a `sitemap.xml` with `encoding/xml`.
8. **errgroup**: rewrite the worker start-up with `golang.org/x/sync/errgroup` and `SetLimit`, and compare it with the coordinator design. Which one makes "done" easier to detect?

---

## Project 2: File sync tool

### Spec

A one-way folder mirror, like a tiny `rsync`: make the destination folder look exactly like the source, once or continuously.

```text
filesync [flags] SRC DST

  -watch              keep running and sync every -interval
  -interval duration  how often to check for changes with -watch (default 2s)
  -delete             delete files in DST that are not in SRC
  -workers int        number of files copied at the same time (default 4)
  -dry-run            only print what would be done
  -modify-window dur. treat modification times this close as equal (2s for FAT)
```

| Requirement | Detail |
| --- | --- |
| What is copied | files that are new, or whose size, modification time or permissions differ; folders are created |
| Unchanged files | not touched: a second run with no changes does nothing and says `already in sync` |
| Deleting | only with `-delete`; removing a folder removes everything in it in one step |
| Type changes | a file that became a folder (or the reverse) is replaced, even without `-delete` |
| Safe writes | a file is written to a temporary name and **renamed** into place: other programs never see half a file |
| Confinement | no write can ever land outside `DST`, even with `../` or symlink tricks (`os.Root`) |
| Special files | symlinks, sockets and devices in `SRC` are skipped and reported, never followed |
| Concurrency | up to `-workers` files are copied at the same time |
| Watch mode | polls every `-interval`; Ctrl+C stops cleanly |
| Safety checks | refuses when one folder is inside the other (that would copy forever) |
| Requires | **Go 1.25+**: `os.Root` methods `MkdirAll`, `RemoveAll`, `Rename`, `Chtimes`, `Chmod` (1.25), `sync.WaitGroup.Go` (1.25), `crypto/rand.Text` (1.24) |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| `io/fs`, `fs.WalkDir`, `fstest.MapFS` | `Scan`, `scan_test.go` | [09.standard-library › paths and io/fs](../09.standard-library/README.md#7-paths-and-iofs) |
| `os.Root`: file access that cannot escape a folder | `Apply`, `SyncOnce` | [09.standard-library › files, os and os.Root](../09.standard-library/README.md#6-files-os-and-osroot) |
| pure functions for the decisions, I/O at the edges | `Plan` vs `Apply` | |
| bounded concurrency with a semaphore channel and `wg.Go` | `Apply` | [06.concurrency-patterns › semaphores](../06.concurrency-patterns/README.md#4-semaphores) |
| collecting many errors with `errors.Join` | `Apply` | [03.advanced-errors › errors.Join](../03.advanced-errors/README.md#2-errorsjoin) |
| atomic file replacement (temp file + rename) | `copyFile` | [09.standard-library › files](../09.standard-library/README.md#6-files-os-and-osroot) |
| a cancellable `io.Reader` wrapper | `ctxReader` | [09.standard-library › io fundamentals](../09.standard-library/README.md#5-io-fundamentals) |
| `time.Ticker`, `context`, graceful shutdown | `Watch` | [06.concurrency-patterns › graceful shutdown](../06.concurrency-patterns/README.md#7-graceful-shutdown) |
| `sync/atomic` counters | `Apply` | [05.concurrency › atomics](../05.concurrency/README.md#12-atomics) |
| table tests, `t.TempDir`, polling for an async result | `*_test.go` | [07.advanced-testing](../07.advanced-testing/README.md) |

### Milestone 1: set up the module

```bash
mkdir filesync && cd filesync
go mod init example.com/filesync
go get go@1.25.0
mkdir -p filesync cmd/filesync
```

```text
filesync/
├── go.mod               module example.com/filesync, go 1.25.0, no dependencies
├── filesync/
│   ├── scan.go          Entry, Snapshot, Scan: what is in a folder?
│   ├── plan.go          Action, Plan: what must change? (pure, no I/O)
│   ├── apply.go         Apply: do it, concurrently and safely
│   ├── syncer.go        Syncer: SyncOnce and Watch tie it together
│   └── *_test.go
└── cmd/filesync/
    ├── main.go
    └── main_test.go
```

The design splits the job into three steps, and that split is the main lesson of this project:

```text
  Scan(src) ─┐
             ├─► Plan(src, dst, options) ─► []Action ─► Apply(actions)
  Scan(dst) ─┘        pure function               concurrent I/O
```

- `Scan` turns a folder into data (a `Snapshot`).
- `Plan` compares two snapshots and returns a list of actions. It does **no I/O**, so every tricky rule (type changes, nested deletes, time windows) is tested with plain table tests in microseconds.
- `Apply` performs the actions. It contains no decisions, only careful I/O.
- `--dry-run` is free: print the plan and skip `Apply`.

### Milestone 2: scanning a folder

`Scan` takes an `fs.FS`, not a path. In production it gets `root.FS()` from an `os.Root`; in tests it gets an in-memory `fstest.MapFS`.

`filesync/scan.go`:

```go
// Package filesync mirrors one folder into another: it copies new and
// changed files, creates folders, and optionally deletes files that no
// longer exist in the source. Copies run concurrently, and every write
// stays inside the destination folder.
package filesync

import (
	"io/fs"
	"strings"
	"time"
)

// TempPrefix starts the name of every temporary file filesync creates.
// Scan ignores such files.
const TempPrefix = ".filesync-"

// Entry describes one file or folder.
type Entry struct {
	Path    string      // slash-separated, relative to the scanned root
	IsDir   bool        // a folder
	Size    int64       // size in bytes (files only)
	ModTime time.Time   // last modification time
	Mode    fs.FileMode // permission bits, such as 0o644
}

// Snapshot is the state of a folder tree: relative path -> Entry.
type Snapshot map[string]Entry

// Scan walks fsys and records every regular file and folder in it.
// Symbolic links and other special files are not followed or copied;
// their paths are returned in skipped.
func Scan(fsys fs.FS) (snap Snapshot, skipped []string, err error) {
	snap = make(Snapshot)
	err = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // for example, a folder we may not read
		}
		if path == "." {
			return nil
		}
		if strings.HasPrefix(d.Name(), TempPrefix) {
			return nil // a leftover from an interrupted copy
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			skipped = append(skipped, path) // symlink, socket, device, ...
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		e := Entry{Path: path, IsDir: d.IsDir(), ModTime: info.ModTime(), Mode: info.Mode().Perm()}
		if !e.IsDir {
			e.Size = info.Size()
		}
		snap[path] = e
		return nil
	})
	return snap, skipped, err
}
```

Why skip symlinks? Following them could copy files from **outside** the source folder (a link to `/etc`), or loop forever (a link to `..`). Copying the link itself is a stretch goal.

### Milestone 3: planning, a pure function

`filesync/plan.go`:

```go
package filesync

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"time"
)

// Op is the kind of an Action.
type Op int

const (
	Remove Op = iota // delete a file or a whole folder from the destination
	Mkdir            // create a folder in the destination
	Copy             // copy a file from the source to the destination
)

// Action is one step that makes the destination look like the source.
type Action struct {
	Op     Op
	Entry  Entry  // the source entry (for Remove: the destination entry)
	Reason string // "new", "changed", "type changed", "deleted in source"
}

func (a Action) String() string {
	switch a.Op {
	case Remove:
		return fmt.Sprintf("remove %s (%s)", a.Entry.Path, a.Reason)
	case Mkdir:
		return fmt.Sprintf("mkdir  %s/", a.Entry.Path)
	default:
		return fmt.Sprintf("copy   %s (%s, %d bytes)", a.Entry.Path, a.Reason, a.Entry.Size)
	}
}

// Options change how Plan compares the two trees.
type Options struct {
	// Delete removes files and folders that exist only in the destination.
	Delete bool
	// ModTimeWindow treats modification times this close together as equal.
	// Use 2*time.Second for FAT file systems; 0 means "exactly equal".
	ModTimeWindow time.Duration
}

// Plan compares a source and a destination snapshot and returns the
// actions that make the destination a mirror of the source. It does no
// I/O, so it is easy to test. Actions come in the order Apply runs them:
// all removals, then folders (parents first), then file copies.
func Plan(src, dst Snapshot, opt Options) []Action {
	var actions []Action
	removing := make(map[string]bool)

	remove := func(e Entry, reason string) {
		actions = append(actions, Action{Op: Remove, Entry: e, Reason: reason})
		removing[e.Path] = true
	}

	for _, s := range sortedEntries(src) {
		d, exists := dst[s.Path]
		if exists && d.IsDir != s.IsDir {
			remove(d, "type changed") // a file became a folder, or the reverse
			exists = false
		}
		switch {
		case s.IsDir && !exists:
			actions = append(actions, Action{Op: Mkdir, Entry: s})
		case s.IsDir:
			// the folder exists already: nothing to do
		case !exists:
			actions = append(actions, Action{Op: Copy, Entry: s, Reason: "new"})
		case s.Size != d.Size || !sameTime(s.ModTime, d.ModTime, opt.ModTimeWindow) || s.Mode != d.Mode:
			actions = append(actions, Action{Op: Copy, Entry: s, Reason: "changed"})
		}
	}

	if opt.Delete {
		for _, d := range sortedEntries(dst) {
			if _, ok := src[d.Path]; !ok && !removing[d.Path] && !underRemoved(d.Path, removing) {
				remove(d, "deleted in source")
			}
		}
	}

	// Stable sort by operation keeps the path order inside each group, and
	// path order puts "a" before "a/b", so parents are created first.
	slices.SortStableFunc(actions, func(a, b Action) int { return cmp.Compare(a.Op, b.Op) })
	return actions
}

func sortedEntries(s Snapshot) []Entry {
	out := make([]Entry, 0, len(s))
	for _, e := range s {
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b Entry) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// underRemoved reports whether one of p's parent folders is being removed:
// removing the parent removes p too.
func underRemoved(p string, removing map[string]bool) bool {
	for dir := path.Dir(p); dir != "."; dir = path.Dir(dir) {
		if removing[dir] {
			return true
		}
	}
	return false
}

func sameTime(a, b time.Time, window time.Duration) bool {
	d := a.Sub(b)
	return d.Abs() <= window
}
```

The ordering rule deserves a second look: `Remove` < `Mkdir` < `Copy` as integers, and a **stable** sort by operation keeps the path order within each group. Path order puts `a` before `a/b`, so parent folders are created before their children, and a file that must make room for a folder (`x` file → `x/` folder) is removed before `mkdir x` runs.

All the decisions are tested without touching the disk:

`filesync/plan_test.go`:

```go
package filesync

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func file(p string, size int64, mod time.Time) Entry {
	return Entry{Path: p, Size: size, ModTime: mod, Mode: 0o644}
}
func dir(p string) Entry { return Entry{Path: p, IsDir: true, ModTime: t0, Mode: 0o755} }

func snap(es ...Entry) Snapshot {
	s := Snapshot{}
	for _, e := range es {
		s[e.Path] = e
	}
	return s
}

func strs(as []Action) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.String())
	}
	return out
}

func TestPlan(t *testing.T) {
	tests := []struct {
		name     string
		src, dst Snapshot
		opt      Options
		want     []string
	}{
		{
			name: "empty source and destination",
			want: nil,
		},
		{
			name: "everything is new",
			src:  snap(dir("docs"), file("docs/a.txt", 3, t0), file("b.txt", 5, t0)),
			want: []string{"mkdir  docs/", "copy   b.txt (new, 5 bytes)", "copy   docs/a.txt (new, 3 bytes)"},
		},
		{
			name: "in sync",
			src:  snap(dir("d"), file("d/a", 1, t0)),
			dst:  snap(dir("d"), file("d/a", 1, t0)),
			want: nil,
		},
		{
			name: "size changed",
			src:  snap(file("a", 2, t0)),
			dst:  snap(file("a", 1, t0)),
			want: []string{"copy   a (changed, 2 bytes)"},
		},
		{
			name: "only the time changed",
			src:  snap(file("a", 1, t0.Add(time.Second))),
			dst:  snap(file("a", 1, t0)),
			want: []string{"copy   a (changed, 1 bytes)"},
		},
		{
			name: "time within the window counts as equal",
			src:  snap(file("a", 1, t0.Add(time.Second))),
			dst:  snap(file("a", 1, t0)),
			opt:  Options{ModTimeWindow: 2 * time.Second},
			want: nil,
		},
		{
			name: "permissions changed",
			src:  snap(Entry{Path: "run.sh", Size: 1, ModTime: t0, Mode: 0o755}),
			dst:  snap(file("run.sh", 1, t0)),
			want: []string{"copy   run.sh (changed, 1 bytes)"},
		},
		{
			name: "extra files are kept without Delete",
			src:  snap(file("a", 1, t0)),
			dst:  snap(file("a", 1, t0), file("old", 1, t0)),
			want: nil,
		},
		{
			name: "extra files are removed with Delete",
			src:  snap(file("a", 1, t0)),
			dst:  snap(file("a", 1, t0), file("old", 1, t0)),
			opt:  Options{Delete: true},
			want: []string{"remove old (deleted in source)"},
		},
		{
			name: "removing a folder covers its contents",
			dst:  snap(dir("old"), dir("old/sub"), file("old/sub/x", 1, t0), file("old/y", 1, t0)),
			opt:  Options{Delete: true},
			want: []string{"remove old (deleted in source)"},
		},
		{
			name: "file became a folder",
			src:  snap(dir("x"), file("x/inner", 1, t0)),
			dst:  snap(file("x", 9, t0)),
			want: []string{"remove x (type changed)", "mkdir  x/", "copy   x/inner (new, 1 bytes)"},
		},
		{
			name: "folder became a file, even without Delete",
			src:  snap(file("x", 1, t0)),
			dst:  snap(dir("x"), file("x/inner", 1, t0)),
			want: []string{"remove x (type changed)", "copy   x (new, 1 bytes)"},
		},
		{
			name: "parents are created before children",
			src:  snap(dir("a/b/c"), dir("a"), dir("a/b")),
			want: []string{"mkdir  a/", "mkdir  a/b/", "mkdir  a/b/c/"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strs(Plan(tt.src, tt.dst, tt.opt))
			if !slices.Equal(got, tt.want) {
				t.Errorf("\ngot  %q\nwant %q", got, tt.want)
			}
		})
	}
}
```

### Milestone 4: applying the plan

`Apply` uses three techniques worth remembering:

1. **`os.Root`** (Go 1.24, with more methods in 1.25): every path is resolved *inside* the root. `dst.Create("../../etc/passwd")` fails, and so does following a symlink that points outside. Even a malicious source tree cannot make the tool write elsewhere.
2. **Temp file + rename**: the copy is written to `.filesync-<random>` in the same folder, its permissions and modification time are set, and only then it is renamed over the real name. A rename within one file system is atomic, so readers see the old file or the new file, never half of one. If anything fails, the temp file is deleted.
3. **Bounded concurrency**: a buffered channel of size `workers` is a **semaphore**. Sending blocks when `workers` copies are running; each copy receives (frees a slot) when it ends. Errors are collected under a mutex and returned together with `errors.Join`, so one unreadable file does not stop the other 999.

`filesync/apply.go`:

```go
package filesync

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"sync"
	"sync/atomic"
)

// Stats counts what Apply did.
type Stats struct {
	Copied, Removed, Dirs int
	Bytes                 int64
}

// Apply performs actions, reading from src and writing to dst. Removals
// and folders are handled first, one by one; then up to workers files are
// copied at the same time. Apply keeps going after a failed copy and
// returns all errors joined together.
//
// Each file is written to a temporary file next to its final name and
// renamed into place, so a reader of dst never sees a half-written file.
func Apply(ctx context.Context, src, dst *os.Root, actions []Action, workers int) (Stats, error) {
	var st Stats
	var copies []Action
	for _, a := range actions {
		if err := ctx.Err(); err != nil {
			return st, err
		}
		switch a.Op {
		case Remove:
			if err := dst.RemoveAll(a.Entry.Path); err != nil {
				return st, err
			}
			st.Removed++
		case Mkdir:
			if err := dst.MkdirAll(a.Entry.Path, 0o755); err != nil {
				return st, err
			}
			if err := dst.Chmod(a.Entry.Path, a.Entry.Mode|0o700); err != nil {
				return st, err
			}
			st.Dirs++
		case Copy:
			copies = append(copies, a)
		}
	}

	var (
		wg     sync.WaitGroup
		sem    = make(chan struct{}, max(workers, 1)) // at most `workers` copies at once
		mu     sync.Mutex
		errs   []error
		copied atomic.Int64
		bytes  atomic.Int64
	)
	for _, a := range copies {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			errs = append(errs, ctx.Err())
		}
		if ctx.Err() != nil {
			break
		}
		wg.Go(func() { // Go 1.25+
			defer func() { <-sem }()
			n, err := copyFile(ctx, src, dst, a.Entry)
			if err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("copy %s: %w", a.Entry.Path, err))
				mu.Unlock()
				return
			}
			copied.Add(1)
			bytes.Add(n)
		})
	}
	wg.Wait()
	st.Copied, st.Bytes = int(copied.Load()), bytes.Load()
	return st, errors.Join(errs...)
}

func copyFile(ctx context.Context, src, dst *os.Root, e Entry) (n int64, err error) {
	in, err := src.Open(e.Path)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	tmp := path.Join(path.Dir(e.Path), TempPrefix+rand.Text())
	out, err := dst.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			out.Close()
			dst.Remove(tmp) // never leave half-written files behind
		}
	}()

	n, err = io.Copy(out, &ctxReader{ctx: ctx, r: in})
	if err != nil {
		return n, err
	}
	if err = out.Close(); err != nil { // Close can report a failed write
		return n, err
	}
	if err = dst.Chmod(tmp, e.Mode); err != nil {
		return n, err
	}
	if err = dst.Chtimes(tmp, e.ModTime, e.ModTime); err != nil {
		return n, err
	}
	return n, dst.Rename(tmp, e.Path) // atomic on the same file system
}

// ctxReader stops a long copy soon after ctx is cancelled.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
```

Setting the modification time on the copy (`Chtimes`) is what makes the **next** run fast: size and time match, so `Plan` skips the file without reading it.

### Milestone 5: once and forever

`filesync/syncer.go`:

```go
package filesync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Syncer mirrors the folder Src into the folder Dst.
type Syncer struct {
	Src, Dst string
	Options
	Workers int  // concurrent copies; < 1 means 1
	DryRun  bool // plan only, change nothing
}

// Result reports one synchronisation.
type Result struct {
	Actions []Action
	Skipped []string // special files in Src that were not copied
	Stats   Stats
}

// ErrOverlap is returned when one folder is inside the other.
var ErrOverlap = errors.New("source and destination folders must not contain each other")

// SyncOnce scans both folders, plans and applies the changes.
// Dst is created if it does not exist (except in a dry run).
func (s *Syncer) SyncOnce(ctx context.Context) (Result, error) {
	var res Result
	if err := checkOverlap(s.Src, s.Dst); err != nil {
		return res, err
	}
	src, err := os.OpenRoot(s.Src)
	if err != nil {
		return res, err
	}
	defer src.Close()
	srcSnap, skipped, err := Scan(src.FS())
	if err != nil {
		return res, fmt.Errorf("scan source: %w", err)
	}
	res.Skipped = skipped

	if s.DryRun {
		// Plan against the destination as it is, without creating it.
		dstSnap := Snapshot{}
		if dst, err := os.OpenRoot(s.Dst); err == nil {
			dstSnap, _, err = Scan(dst.FS())
			dst.Close()
			if err != nil {
				return res, fmt.Errorf("scan destination: %w", err)
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return res, err
		}
		res.Actions = Plan(srcSnap, dstSnap, s.Options)
		return res, nil
	}

	if err := os.MkdirAll(s.Dst, 0o755); err != nil {
		return res, err
	}
	dst, err := os.OpenRoot(s.Dst)
	if err != nil {
		return res, err
	}
	defer dst.Close()
	dstSnap, _, err := Scan(dst.FS())
	if err != nil {
		return res, fmt.Errorf("scan destination: %w", err)
	}
	res.Actions = Plan(srcSnap, dstSnap, s.Options)
	if len(res.Actions) == 0 {
		return res, nil
	}
	res.Stats, err = Apply(ctx, src, dst, res.Actions, s.Workers)
	return res, err
}

// Watch syncs once right away and then every interval, until ctx is done.
// After each run it calls report, which may be nil. Errors of a single run
// are passed to report and do not stop the watch; Watch returns ctx.Err().
func (s *Syncer) Watch(ctx context.Context, interval time.Duration, report func(Result, error)) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		res, err := s.SyncOnce(ctx)
		if report != nil && ctx.Err() == nil {
			report(res, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func checkOverlap(a, b string) error {
	absA, err := filepath.Abs(a)
	if err != nil {
		return err
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		return err
	}
	if inside(absA, absB) || inside(absB, absA) {
		return ErrOverlap
	}
	return nil
}

// inside reports whether path p is dir itself or somewhere below it.
func inside(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
```

`Watch` **polls**: it rescans both folders every interval. That is simple, portable (Linux, macOS, Windows, network drives) and cheap for thousands of files, because scanning only reads metadata. Operating systems also offer change notifications (inotify, FSEvents, ReadDirectoryChangesW, wrapped by [`github.com/fsnotify/fsnotify`](https://github.com/fsnotify/fsnotify)); using them is a stretch goal. Even tools that use notifications usually keep a periodic full scan, because notifications can be lost.

Note `inside`: checking overlap with `strings.HasPrefix(dst, src)` would be a bug, because `/data/a` is a prefix of `/data/ab` but `/data/ab` is not inside `/data/a`. `filepath.Rel` answers the real question.

### Milestone 6: tests with real folders

`filesync/scan_test.go`:

```go
package filesync

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"
)

func TestScanMapFS(t *testing.T) {
	// fstest.MapFS is an in-memory file system: no disk needed.
	fsys := fstest.MapFS{
		"a.txt":                   {Data: []byte("hello"), ModTime: t0, Mode: 0o644},
		"docs/guide.md":           {Data: []byte("# Guide"), Mode: 0o600},
		"docs/.filesync-leftover": {Data: []byte("tmp")},
	}
	snap, skipped, err := Scan(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 0 {
		t.Errorf("skipped %q", skipped)
	}
	want := map[string]Entry{
		"a.txt":         {Path: "a.txt", Size: 5, ModTime: t0, Mode: 0o644},
		"docs":          {Path: "docs", IsDir: true, Mode: 0o555},
		"docs/guide.md": {Path: "docs/guide.md", Size: 7, Mode: 0o600},
	}
	if len(snap) != len(want) {
		t.Fatalf("got %d entries, want %d: %v", len(snap), len(want), snap)
	}
	for p, w := range want {
		g := snap[p]
		if g.Path != w.Path || g.IsDir != w.IsDir || g.Size != w.Size || g.Mode != w.Mode || !g.ModTime.Equal(w.ModTime) {
			t.Errorf("%s: got %+v, want %+v", p, g, w)
		}
	}
}

func TestScanSkipsSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs extra rights on Windows")
	}
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "real.txt"), []byte("x"), 0o644)
	os.Symlink("real.txt", filepath.Join(root, "link.txt"))
	os.Symlink("/etc", filepath.Join(root, "escape"))

	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	snap, skipped, err := Scan(r.FS())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := snap["real.txt"]; !ok || len(snap) != 1 {
		t.Errorf("snapshot = %v", snap)
	}
	if len(skipped) != 2 {
		t.Errorf("skipped = %q, want the two links", skipped)
	}
}
```

`filesync/syncer_test.go`:

```go
package filesync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// write creates the file root/rel (and its folders) with the given content.
func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tree returns "path=content" for every file and "path/" for every folder.
func tree(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == root {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			out = append(out, rel+"/")
			return nil
		}
		b, err := os.ReadFile(p)
		out = append(out, rel+"="+string(b))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSyncOnce(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "backup") // dst does not exist yet
	write(t, src, "notes.txt", "remember the milk")
	write(t, src, "photos/2026/cat.jpg", "meow")
	write(t, src, "empty/.keep", "")
	write(t, src, ".hidden", "dot files are copied too")

	s := &Syncer{Src: src, Dst: dst, Workers: 3}
	res, err := s.SyncOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tree(t, dst), tree(t, src); !slices.Equal(got, want) {
		t.Fatalf("dst = %q\nwant  %q", got, want)
	}
	if res.Stats.Copied != 4 || res.Stats.Dirs != 3 || res.Stats.Bytes != 45 {
		t.Errorf("stats = %+v", res.Stats)
	}

	// A second run finds nothing to do: Apply copied the times and modes.
	res, err = s.SyncOnce(context.Background())
	if err != nil || len(res.Actions) != 0 {
		t.Errorf("second run: %v, %v", res.Actions, err)
	}
}

func TestSyncChangesAndDeletes(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	write(t, src, "a.txt", "v1")
	write(t, src, "old/x.txt", "x")
	s := &Syncer{Src: src, Dst: dst}
	if _, err := s.SyncOnce(context.Background()); err != nil {
		t.Fatal(err)
	}

	write(t, src, "a.txt", "version 2")
	os.RemoveAll(filepath.Join(src, "old"))

	res, _ := s.SyncOnce(context.Background())
	if got := strs(res.Actions); !slices.Equal(got, []string{"copy   a.txt (changed, 9 bytes)"}) {
		t.Errorf("without Delete: %q", got)
	}
	if !slices.Contains(tree(t, dst), "old/x.txt=x") {
		t.Error("old/x.txt was deleted without Delete")
	}

	s.Delete = true
	res, _ = s.SyncOnce(context.Background())
	if got := strs(res.Actions); !slices.Equal(got, []string{"remove old (deleted in source)"}) {
		t.Errorf("with Delete: %q", got)
	}
	if got, want := tree(t, dst), tree(t, src); !slices.Equal(got, want) {
		t.Errorf("dst = %q, want %q", got, want)
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	write(t, src, "a.txt", "a")
	write(t, dst, "extra.txt", "e")
	s := &Syncer{Src: src, Dst: dst, DryRun: true, Options: Options{Delete: true}}
	res, err := s.SyncOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Actions) != 2 {
		t.Errorf("actions = %q", strs(res.Actions))
	}
	if got := tree(t, dst); !slices.Equal(got, []string{"extra.txt=e"}) {
		t.Errorf("dry run changed dst: %q", got)
	}

	// A dry run must not even create a missing destination.
	missing := filepath.Join(t.TempDir(), "new")
	s = &Syncer{Src: src, Dst: missing, DryRun: true}
	res, err = s.SyncOnce(context.Background())
	if err != nil || len(res.Actions) != 1 {
		t.Errorf("dry run into missing folder: %q, %v", strs(res.Actions), err)
	}
	if _, err := os.Stat(missing); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("dry run created %s", missing)
	}
}

func TestManyFilesConcurrently(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	want := map[string]string{}
	for i := range 200 {
		name := fmt.Sprintf("dir%d/file%03d.txt", i%7, i)
		content := strings.Repeat(fmt.Sprint(i), i)
		write(t, src, name, content)
		want[name] = content
	}
	s := &Syncer{Src: src, Dst: dst, Workers: 8}
	res, err := s.SyncOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Stats.Copied != 200 {
		t.Errorf("copied %d files, want 200", res.Stats.Copied)
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		b, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil || string(b) != want[name] {
			t.Fatalf("%s: %q, %v", name, b, err)
		}
	}
}

func TestOverlapIsRefused(t *testing.T) {
	root := t.TempDir()
	for _, c := range [][2]string{
		{root, filepath.Join(root, "backup")},
		{filepath.Join(root, "data"), root},
		{root, root},
	} {
		s := &Syncer{Src: c[0], Dst: c[1]}
		if _, err := s.SyncOnce(context.Background()); !errors.Is(err, ErrOverlap) {
			t.Errorf("%q -> %q: err = %v, want ErrOverlap", c[0], c[1], err)
		}
	}
	// A folder whose name merely starts with the other's name is fine.
	os.Mkdir(filepath.Join(root, "a"), 0o755)
	s := &Syncer{Src: filepath.Join(root, "a"), Dst: filepath.Join(root, "ab")}
	if _, err := s.SyncOnce(context.Background()); err != nil {
		t.Errorf("a -> ab: %v", err)
	}
}

func TestMissingSource(t *testing.T) {
	s := &Syncer{Src: filepath.Join(t.TempDir(), "nope"), Dst: t.TempDir()}
	if _, err := s.SyncOnce(context.Background()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestCancelledSync(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	write(t, src, "a.txt", "a")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &Syncer{Src: src, Dst: dst}
	if _, err := s.SyncOnce(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if got := tree(t, dst); len(got) != 0 {
		t.Errorf("dst = %q, want empty (no temp files left behind)", got)
	}
}

func TestWatch(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	s := &Syncer{Src: src, Dst: dst, Options: Options{Delete: true}}

	ctx, cancel := context.WithCancel(context.Background())
	results := make(chan Result, 100)
	done := make(chan error)
	go func() {
		done <- s.Watch(ctx, 10*time.Millisecond, func(r Result, err error) {
			if err != nil {
				t.Error(err)
			}
			results <- r
		})
	}()

	// waitFor waits until dst looks like want, or fails after 5 seconds.
	waitFor := func(want []string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if slices.Equal(tree(t, dst), want) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("dst = %q, want %q", tree(t, dst), want)
	}

	write(t, src, "first.txt", "1")
	waitFor([]string{"first.txt=1"})
	write(t, src, "sub/second.txt", "2")
	waitFor([]string{"first.txt=1", "sub/", "sub/second.txt=2"})
	os.Remove(filepath.Join(src, "first.txt"))
	waitFor([]string{"sub/", "sub/second.txt=2"})

	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Watch returned %v", err)
	}
}
```

`TestWatch` cannot use `synctest`, because the watcher does real file I/O; time only advances in a bubble when goroutines are blocked on channels, timers and the like, not on the disk. Instead `waitFor` **polls** the destination until it matches or a deadline passes. Never write `time.Sleep(100 * time.Millisecond)` and hope: it is slow on fast machines and flaky on slow ones.

### Milestone 7: the command

`cmd/filesync/main.go`:

```go
// Command filesync mirrors a source folder into a destination folder,
// once or continuously.
//
//	filesync [flags] SRC DST
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"example.com/filesync/filesync"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("filesync", flag.ContinueOnError)
	fs.SetOutput(stderr)
	watch := fs.Bool("watch", false, "keep running and sync every -interval")
	interval := fs.Duration("interval", 2*time.Second, "how often to check for changes with -watch")
	del := fs.Bool("delete", false, "delete files in DST that are not in SRC")
	workers := fs.Int("workers", 4, "number of files copied at the same time")
	dryRun := fs.Bool("dry-run", false, "only print what would be done")
	window := fs.Duration("modify-window", 0, "treat modification times this close as equal (2s for FAT)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: filesync [flags] SRC DST")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fs.Usage()
		return 2
	}
	if *interval <= 0 {
		fmt.Fprintln(stderr, "filesync: -interval must be positive")
		return 2
	}

	s := &filesync.Syncer{
		Src: fs.Arg(0), Dst: fs.Arg(1),
		Options: filesync.Options{Delete: *del, ModTimeWindow: *window},
		Workers: *workers, DryRun: *dryRun,
	}

	if !*watch {
		res, err := s.SyncOnce(ctx)
		report(stdout, stderr, res, err, *dryRun)
		if err != nil {
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "watching %s every %s (Ctrl+C to stop)\n", s.Src, *interval)
	err := s.Watch(ctx, *interval, func(res filesync.Result, err error) {
		if err != nil || len(res.Actions) > 0 {
			fmt.Fprintf(stdout, "[%s]\n", time.Now().Format(time.TimeOnly))
			report(stdout, stderr, res, err, *dryRun)
		}
	})
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(stdout, "stopped")
		return 0
	}
	return 1
}

func report(stdout, stderr io.Writer, res filesync.Result, err error, dryRun bool) {
	for _, a := range res.Actions {
		fmt.Fprintln(stdout, a)
	}
	for _, p := range res.Skipped {
		fmt.Fprintf(stdout, "skip   %s (not a regular file)\n", p)
	}
	switch {
	case err != nil:
		fmt.Fprintln(stderr, "filesync:", err)
	case dryRun:
		fmt.Fprintf(stdout, "dry run: %d actions, nothing changed\n", len(res.Actions))
	case len(res.Actions) == 0:
		fmt.Fprintln(stdout, "already in sync")
	default:
		st := res.Stats
		fmt.Fprintf(stdout, "done: %d copied (%d bytes), %d folders created, %d removed\n",
			st.Copied, st.Bytes, st.Dirs, st.Removed)
	}
}
```

`cmd/filesync/main_test.go`:

```go
package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("hello"), 0o644)

	var out, errOut strings.Builder
	if code := run(context.Background(), []string{"-dry-run", src, dst}, &out, &errOut); code != 0 {
		t.Fatalf("dry run: exit %d: %s", code, errOut.String())
	}
	if want := "copy   a.txt (new, 5 bytes)\ndry run: 1 actions, nothing changed\n"; out.String() != want {
		t.Errorf("dry run output:\n%s", out.String())
	}

	out.Reset()
	if code := run(context.Background(), []string{src, dst}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "done: 1 copied (5 bytes), 0 folders created, 0 removed") {
		t.Errorf("output:\n%s", out.String())
	}

	out.Reset()
	run(context.Background(), []string{src, dst}, &out, &errOut)
	if out.String() != "already in sync\n" {
		t.Errorf("second run:\n%s", out.String())
	}
}

func TestRunErrors(t *testing.T) {
	var out, errOut strings.Builder
	if code := run(context.Background(), []string{"only-one"}, &out, &errOut); code != 2 {
		t.Errorf("one arg: exit %d, want 2", code)
	}
	if code := run(context.Background(), []string{"-interval", "0", "a", "b"}, &out, &errOut); code != 2 {
		t.Errorf("zero interval: exit %d, want 2", code)
	}
	dir := t.TempDir()
	if code := run(context.Background(), []string{dir, filepath.Join(dir, "inside")}, &out, &errOut); code != 1 {
		t.Errorf("overlap: exit %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "must not contain each other") {
		t.Errorf("stderr: %s", errOut.String())
	}
}
```

### Milestone 8: try it

```bash
$ go build -o filesync ./cmd/filesync
$ mkdir -p demo/photos/2026
$ echo "remember the milk" > demo/notes.txt
$ echo meow > demo/photos/2026/cat.jpg
$ ln -s notes.txt demo/link-to-notes
$ ./filesync -dry-run demo backup
mkdir  photos/
mkdir  photos/2026/
copy   notes.txt (new, 18 bytes)
copy   photos/2026/cat.jpg (new, 5 bytes)
skip   link-to-notes (not a regular file)
dry run: 4 actions, nothing changed
$ ls backup
ls: cannot access 'backup': No such file or directory
$ ./filesync demo backup
mkdir  photos/
mkdir  photos/2026/
copy   notes.txt (new, 18 bytes)
copy   photos/2026/cat.jpg (new, 5 bytes)
skip   link-to-notes (not a regular file)
done: 2 copied (23 bytes), 2 folders created, 0 removed
$ ./filesync demo backup
skip   link-to-notes (not a regular file)
already in sync
```

Change one file and delete a folder:

```bash
$ echo "v2 of the notes" > demo/notes.txt
$ rm -rf demo/photos
$ ./filesync demo backup
copy   notes.txt (changed, 16 bytes)
skip   link-to-notes (not a regular file)
done: 1 copied (16 bytes), 0 folders created, 0 removed
$ ./filesync -delete demo backup
remove photos (deleted in source)
skip   link-to-notes (not a regular file)
done: 0 copied (0 bytes), 0 folders created, 1 removed
```

Watch mode (here with a short interval; while it runs, another terminal creates `todo.txt` and deletes `cat.jpg`, then Ctrl+C):

```bash
$ ./filesync -watch -interval 500ms -delete demo backup
watching demo every 500ms (Ctrl+C to stop)
[16:47:12]
mkdir  photos/
mkdir  photos/2026/
copy   notes.txt (new, 18 bytes)
copy   photos/2026/cat.jpg (new, 5 bytes)
skip   link-to-notes (not a regular file)
done: 2 copied (23 bytes), 2 folders created, 0 removed
[16:47:14]
copy   todo.txt (new, 6 bytes)
skip   link-to-notes (not a regular file)
done: 1 copied (6 bytes), 0 folders created, 0 removed
[16:47:15]
remove photos/2026/cat.jpg (deleted in source)
skip   link-to-notes (not a regular file)
done: 0 copied (0 bytes), 0 folders created, 1 removed
^Cstopped
```

Refusals:

```bash
$ ./filesync demo demo/inside
filesync: source and destination folders must not contain each other
$ ./filesync nope backup
filesync: open nope: no such file or directory
```

The checks:

```bash
$ go vet ./... && go test -race ./...
ok  	example.com/filesync/cmd/filesync	1.020s
ok  	example.com/filesync/filesync	1.190s
$ go test -cover ./...
ok  	example.com/filesync/cmd/filesync	0.004s	coverage: 70.8% of statements
ok  	example.com/filesync/filesync	0.050s	coverage: 83.9% of statements
```

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| destination does not exist | created (not in a dry run) |
| nothing changed | no file is opened; `already in sync` |
| only the modification time or permissions changed | copied again (content may differ with the same size) |
| file systems with coarse timestamps (FAT: 2 s) | `-modify-window 2s` |
| a file became a folder, or a folder a file | old one removed first, then created, even without `-delete` |
| folder deleted in the source with `-delete` | one `RemoveAll`, not one action per file inside |
| empty folders, dot files, names with spaces or Unicode | copied like everything else |
| symlinks, sockets, devices | skipped and listed, never followed |
| path tricks (`../`, links pointing outside) | impossible to write outside `DST`: `os.Root` |
| crash or Ctrl+C in the middle of a copy | the real file is untouched; the temp file is deleted (or ignored by `Scan` if the process was killed) |
| one unreadable file | the other files are still copied; all errors are reported together |
| `SRC` inside `DST`, `DST` inside `SRC`, or the same folder | refused with a clear error; `/data/a` vs `/data/ab` is correctly allowed |
| `SRC` missing | `open nope: no such file or directory`, exit 1 |
| `-interval 0` | usage error, exit 2 |

### Stretch goals

1. **Checksums**: add `-checksum` that compares SHA-256 hashes (`crypto/sha256`) instead of size and time, hashing files concurrently with the same worker limit.
2. **Event-based watching** with `github.com/fsnotify/fsnotify`, keeping a full scan every few minutes as a safety net. Debounce bursts of events (an editor saving a file fires several).
3. **Exclude patterns**: `-exclude '*.tmp' -exclude node_modules`, using `path.Match`, applied in `Scan`.
4. **Copy symlinks as symlinks** with `os.Root.Symlink` (refuse targets that leave the tree).
5. **Progress**: print `copied 120/500 files, 1.2 GB` every second from the atomic counters, with a `time.Ticker` in a separate goroutine.
6. **Two-way sync**: detect changes on both sides since the last run (store the last snapshot as JSON) and report conflicts when both sides changed.
7. **Bandwidth limit**: wrap the reader with a rate limiter like the crawler's `Limiter`, counting bytes instead of requests.

---

## Project 3: Generic collections library

### Spec

A small **library** module with three generic data structures, documented, tested, benchmarked and **published** as a module others can `go get`.

| Package | Type | What it is |
| --- | --- | --- |
| `example.com/collections/set` | `Set[T comparable]` | an unordered set of distinct values, with union, intersection, difference, subset checks |
| `example.com/collections/omap` | `Map[K comparable, V any]` | a map that iterates in **insertion order**, with O(1) get, set, delete and move-to-back |
| `example.com/collections/queue` | `Queue[T any]` | a FIFO queue on a growable **ring buffer**, with amortised O(1) push and pop |

| Requirement | Detail |
| --- | --- |
| Zero values | `var s set.Set[int]`, `var m omap.Map[string, int]`, `var q queue.Queue[T]` are ready to use, like `bytes.Buffer` and `sync.Mutex` |
| Iterators | every type offers `iter.Seq`/`iter.Seq2` methods that work with `for range` and with `slices.Collect`, `maps.Collect`, `slices.Sorted` |
| Defined behaviour while iterating | documented and tested: what happens when the loop body adds or removes elements |
| No memory leaks | popped queue slots are cleared; a drained queue shrinks |
| Documentation | doc comments on every exported name, and runnable `Example` functions |
| Tests | table tests, a fuzz test against a simple model, benchmarks with `b.Loop` |
| Requires | **Go 1.24+** (`iter`, `b.Loop`). One optional file uses **generic methods (Go 1.27+)** and is compiled only on Go 1.27 or newer |
| Publishing | tagged `v0.1.0` and consumed from another module through a module proxy |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| type parameters, `comparable`, `any`, `cmp.Ordered` | all three packages | [01.generics](../01.generics/README.md) |
| generic types with methods; making zero values useful | `Set`, `Map`, `Queue` | [01.generics › generic types](../01.generics/README.md#5-generic-types) |
| **generic methods** (Go 1.27) vs generic functions | `Set.Map` vs `MapOf` | [01.generics › generic methods](../01.generics/README.md#6-generic-methods) |
| `iter.Seq`, `iter.Seq2`, early `break`, mutation during iteration | `All`, `Keys`, `Backward`, `Drain` | [02.iterators](../02.iterators/README.md) |
| `slices`, `maps`, `cmp` | `Sorted`, `Clone`, `String` | [09.standard-library › sorting and cmp](../09.standard-library/README.md#10-sorting-and-cmp) |
| linked lists and ring buffers | `omap`, `queue` | [09.standard-library › container/list and ring](../09.standard-library/README.md#21-containerheap-list-and-ring) |
| examples as tests, fuzzing, benchmarks with `b.Loop` | `*_test.go` | [07.advanced-testing](../07.advanced-testing/README.md) |
| build constraints that raise the language version of one file | `map_go127.go` | [08.modules-in-depth › build constraints](../08.modules-in-depth/README.md#86-go1n-constraints-change-the-language-version-of-a-file) |
| publishing and consuming a module | Milestone 7 | [08.modules-in-depth › publishing](../08.modules-in-depth/README.md#11-publishing-a-module) |

### Milestone 1: set up the module

```bash
mkdir collections && cd collections
go mod init example.com/collections
go get go@1.24.0          # the minimum this library needs: keep it low for users
mkdir -p set omap queue
```

```text
collections/
├── go.mod               module example.com/collections, go 1.24.0, no dependencies
├── doc.go               package collections: an overview for pkg.go.dev
├── set/
│   ├── set.go
│   ├── mapof.go         MapOf: a generic function, works on every Go version
│   ├── map_go127.go     Set.Map: a generic method, //go:build go1.27
│   └── *_test.go
├── omap/
│   ├── omap.go
│   └── *_test.go
└── queue/
    ├── queue.go
    └── *_test.go
```

Three packages instead of one: users write `set.New`, `omap.Map`, `queue.Queue`, which read better than `collections.NewSet`, and each package has a small, focused API.

`doc.go` holds only the module overview:

`doc.go`:

```go
// Package collections is the root of a small library of generic,
// iterator-friendly data structures:
//
//   - [example.com/collections/set]: an unordered set of distinct values
//   - [example.com/collections/omap]: a map that remembers insertion order
//   - [example.com/collections/queue]: a first-in, first-out queue
//
// Every type's zero value is ready to use, and every type offers
// iterators (iter.Seq / iter.Seq2) that work with for-range loops and
// with the slices and maps packages. None of the types is safe for
// concurrent use without your own locking.
package collections
```

### Milestone 2: `Set`

Design decisions:

| Decision | Why |
| --- | --- |
| a struct wrapping `map[T]struct{}` | `struct{}` takes no memory; the wrapper hides the map so the API stays small and can change later |
| pointer receivers, lazy `make` in `Add` | the zero value works: `var s Set[int]; s.Add(1)` |
| read methods accept a `nil *Set` | `Len`, `Contains`, `All` on `nil` act like an empty set, so callers need fewer nil checks |
| operations return **new** sets | `a.Union(b)` never changes `a` or `b`; surprising mutation is a classic source of bugs |
| `Intersection` loops over the smaller set | O(min(len a, len b)) instead of O(len a) |
| `Sorted` is a function, not a method | it needs `T cmp.Ordered`, a stricter constraint than the type's `comparable`; methods cannot add constraints to the type's parameters |
| `String` sorts by printed form | map order is random; a stable `String` makes tests and logs readable |

`set/set.go`:

```go
// Package set provides Set, an unordered collection of distinct values.
package set

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

// Set is an unordered collection of distinct values of type T.
// The zero value is an empty set ready to use. A nil *Set behaves like an
// empty set for every method that does not add elements.
type Set[T comparable] struct {
	m map[T]struct{}
}

// New returns a set holding the given items.
func New[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	s.Add(items...)
	return s
}

// Collect returns a set holding every value of seq.
func Collect[T comparable](seq iter.Seq[T]) *Set[T] {
	s := New[T]()
	for v := range seq {
		s.m[v] = struct{}{}
	}
	return s
}

// Add adds items and reports how many were not already present.
func (s *Set[T]) Add(items ...T) int {
	if s.m == nil {
		s.m = make(map[T]struct{}, len(items))
	}
	n := len(s.m)
	for _, v := range items {
		s.m[v] = struct{}{}
	}
	return len(s.m) - n
}

// Remove removes items and reports how many were present.
func (s *Set[T]) Remove(items ...T) int {
	if s == nil {
		return 0
	}
	n := len(s.m)
	for _, v := range items {
		delete(s.m, v)
	}
	return n - len(s.m)
}

// Contains reports whether v is in the set.
func (s *Set[T]) Contains(v T) bool {
	if s == nil {
		return false
	}
	_, ok := s.m[v]
	return ok
}

// Len returns the number of elements.
func (s *Set[T]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.m)
}

// Clear removes every element.
func (s *Set[T]) Clear() {
	if s != nil {
		clear(s.m)
	}
}

// All returns an iterator over the elements, in no particular order.
// Removing elements during the loop is allowed; elements added during the
// loop may or may not be visited (the same rule as for Go maps).
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s == nil {
			return
		}
		for v := range s.m {
			if !yield(v) {
				return
			}
		}
	}
}

// Clone returns a copy of the set. Changing one does not change the other.
func (s *Set[T]) Clone() *Set[T] {
	if s == nil {
		return New[T]()
	}
	return &Set[T]{m: maps.Clone(s.m)}
}

// Union returns a new set with the elements that are in s or o.
func (s *Set[T]) Union(o *Set[T]) *Set[T] {
	out := s.Clone()
	for v := range o.All() {
		out.m[v] = struct{}{}
	}
	return out
}

// Intersection returns a new set with the elements that are in both s and o.
func (s *Set[T]) Intersection(o *Set[T]) *Set[T] {
	small, big := s, o
	if small.Len() > big.Len() {
		small, big = big, small // loop over the smaller set
	}
	out := New[T]()
	for v := range small.All() {
		if big.Contains(v) {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// Difference returns a new set with the elements of s that are not in o.
func (s *Set[T]) Difference(o *Set[T]) *Set[T] {
	out := New[T]()
	for v := range s.All() {
		if !o.Contains(v) {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// SymmetricDifference returns the elements in exactly one of s and o.
func (s *Set[T]) SymmetricDifference(o *Set[T]) *Set[T] {
	return s.Difference(o).Union(o.Difference(s))
}

// IsSubset reports whether every element of s is also in o.
func (s *Set[T]) IsSubset(o *Set[T]) bool {
	if s.Len() > o.Len() {
		return false
	}
	for v := range s.All() {
		if !o.Contains(v) {
			return false
		}
	}
	return true
}

// Equal reports whether s and o have the same elements.
func (s *Set[T]) Equal(o *Set[T]) bool {
	return s.Len() == o.Len() && s.IsSubset(o)
}

// String formats the set like {a b c}, with elements sorted by their
// printed form so the output is stable.
func (s *Set[T]) String() string {
	parts := make([]string, 0, s.Len())
	for v := range s.All() {
		parts = append(parts, fmt.Sprint(v))
	}
	slices.Sort(parts)
	return "{" + strings.Join(parts, " ") + "}"
}

// Sorted returns the elements of s in ascending order.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	return slices.Sorted(s.All())
}
```

### Milestone 3: generic methods, old and new

Before Go 1.27 a **method could not declare its own type parameters**. `Set[T]` could not have a method returning `Set[U]` for a new `U`; you wrote a generic **function** instead:

`set/mapof.go`:

```go
package set

// MapOf returns a new set holding f(v) for every element v of s.
// It works on every Go version; on Go 1.27+ you can also write s.Map(f).
func MapOf[T, U comparable](s *Set[T], f func(T) U) *Set[U] {
	out := New[U]()
	for v := range s.All() {
		out.m[f(v)] = struct{}{}
	}
	return out
}
```

**Go 1.27** added generic methods. The same operation can now be a method, which reads left to right: `words.Map(strings.ToUpper)`. To keep the library usable on Go 1.24 to 1.26, put the method in its own file with a `//go:build go1.27` constraint. That constraint does two things: older Go versions skip the file, and for Go 1.27 it raises the [language version of that file](../08.modules-in-depth/README.md#86-go1n-constraints-change-the-language-version-of-a-file) above the module's `go 1.24.0`, which is what allows the new syntax:

`set/map_go127.go`:

```go
//go:build go1.27

package set

// Map returns a new set holding f(v) for every element v of s.
// Several elements may map to the same result, so the new set can be
// smaller than s.
//
// Map is a generic method: a method with its own type parameter U. Go
// allows that since Go 1.27, so this file is only compiled by Go 1.27
// or newer (see the //go:build line). On older Go, use the function
// version, MapOf.
func (s *Set[T]) Map[U comparable](f func(T) U) *Set[U] {
	return MapOf(s, f)
}
```

Generic methods have one important limit: **interface methods cannot have type parameters**, and a generic method cannot satisfy an interface method. Use them for convenience on concrete types, as here.

Tests for the set, including the nil set, early `break` and removal during iteration:

`set/set_test.go`:

```go
package set

import (
	"maps"
	"slices"
	"testing"
)

func TestBasics(t *testing.T) {
	var s Set[string] // the zero value is ready to use
	if n := s.Add("go", "rust", "go"); n != 2 {
		t.Errorf("Add returned %d, want 2 (duplicates are not counted)", n)
	}
	if !s.Contains("go") || s.Contains("java") || s.Len() != 2 {
		t.Errorf("unexpected contents: %v", s.String())
	}
	if n := s.Remove("rust", "java"); n != 1 {
		t.Errorf("Remove returned %d, want 1", n)
	}
	s.Clear()
	if s.Len() != 0 {
		t.Errorf("Len after Clear = %d", s.Len())
	}
}

func TestNilSet(t *testing.T) {
	var s *Set[int] // nil: reading methods must not panic
	if s.Len() != 0 || s.Contains(1) || s.Remove(1) != 0 {
		t.Error("nil set should behave like an empty set")
	}
	for range s.All() {
		t.Error("nil set yielded a value")
	}
	if got := s.Union(New(1)); !got.Equal(New(1)) {
		t.Errorf("nil ∪ {1} = %v", got)
	}
	s.Clear()
	if s.String() != "{}" {
		t.Errorf("String() = %q", s.String())
	}
}

func TestOperations(t *testing.T) {
	a, b := New(1, 2, 3, 4), New(3, 4, 5)
	tests := []struct {
		name string
		got  *Set[int]
		want []int
	}{
		{"union", a.Union(b), []int{1, 2, 3, 4, 5}},
		{"intersection", a.Intersection(b), []int{3, 4}},
		{"difference a-b", a.Difference(b), []int{1, 2}},
		{"difference b-a", b.Difference(a), []int{5}},
		{"symmetric difference", a.SymmetricDifference(b), []int{1, 2, 5}},
		{"with empty", a.Intersection(New[int]()), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sorted(tt.got); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	// The operations must not change their inputs.
	if !a.Equal(New(1, 2, 3, 4)) || !b.Equal(New(3, 4, 5)) {
		t.Errorf("inputs changed: a=%v b=%v", a, b)
	}
}

func TestSubsetAndEqual(t *testing.T) {
	if !New(1, 2).IsSubset(New(1, 2, 3)) || New(1, 4).IsSubset(New(1, 2, 3)) {
		t.Error("IsSubset is wrong")
	}
	if !New[int]().IsSubset(New(1)) {
		t.Error("the empty set is a subset of every set")
	}
	if !New(1, 2).Equal(New(2, 1)) || New(1).Equal(New(1, 2)) {
		t.Error("Equal is wrong")
	}
}

func TestCloneIsIndependent(t *testing.T) {
	a := New("x")
	b := a.Clone()
	b.Add("y")
	if a.Contains("y") {
		t.Error("changing the clone changed the original")
	}
}

func TestCollectAndIterators(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 1}
	values := Collect(maps.Values(m)) // any iter.Seq works
	if got := Sorted(values); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("got %v", got)
	}
	// Removing during iteration is allowed.
	s := New(1, 2, 3, 4, 5, 6)
	for v := range s.All() {
		if v%2 == 0 {
			s.Remove(v)
		}
	}
	if got := Sorted(s); !slices.Equal(got, []int{1, 3, 5}) {
		t.Errorf("after removing evens: %v", got)
	}
	// Breaking out early stops the iterator.
	count := 0
	for range New(1, 2, 3).All() {
		count++
		break
	}
	if count != 1 {
		t.Errorf("loop ran %d times after break", count)
	}
}

func TestMapOf(t *testing.T) {
	lengths := MapOf(New("go", "rust", "zig", "c"), func(s string) int { return len(s) })
	if got := Sorted(lengths); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("got %v", got)
	}
}

func TestString(t *testing.T) {
	if got := New(10, 9, 100).String(); got != "{10 100 9}" {
		t.Errorf("String() = %q (sorted as text)", got)
	}
}
```

`set/map_go127_test.go`:

```go
//go:build go1.27

package set

import (
	"slices"
	"testing"
)

func TestMapMethod(t *testing.T) {
	even := New(1, 2, 3, 4).Map(func(i int) bool { return i%2 == 0 })
	if !even.Equal(New(true, false)) {
		t.Errorf("got %v", even)
	}
	words := New("go", "Go", "GO").Map(func(s string) int { return len(s) })
	if got := Sorted(words); !slices.Equal(got, []int{2}) {
		t.Errorf("got %v", got)
	}
}
```

Testable examples are documentation that cannot go stale: `go test` runs them and compares the output with the `// Output:` comment, and pkg.go.dev shows them under the package docs.

`set/example_test.go`:

```go
package set_test

import (
	"fmt"

	"example.com/collections/set"
)

func Example() {
	backend := set.New("go", "sql", "docker")
	frontend := set.New("js", "css", "docker")

	fmt.Println(backend.Intersection(frontend))
	fmt.Println(backend.Union(frontend).Len())
	fmt.Println(set.Sorted(backend.Difference(frontend)))
	// Output:
	// {docker}
	// 5
	// [go sql]
}
```

### Milestone 4: `omap.Map`, an insertion-ordered map

A Go map iterates in random order. Many programs need the order in which keys arrived: JSON objects that keep their field order, configuration that is printed back, LRU caches.

The classic structure is a **hash map plus a doubly linked list**: the map finds a key's node in O(1), the list keeps the order and lets a node be removed in O(1) from anywhere.

```text
index: map[K]*node
          │      │       │
          ▼      ▼       ▼
head ─► [b:1] ⇄ [a:2] ⇄ [c:3] ◄─ tail
```

The hard part is **iteration while the map changes**. `container/list` sets `next = nil` on removal, which would end a loop early if the loop body deletes the current element. This implementation:

- keeps a removed node's `next` pointer, so an iterator standing on it can move on;
- marks removed nodes, so an iterator skips nodes deleted ahead of it;
- appends new nodes at the tail, so keys added during a loop are visited at the end of that loop;
- moves a key to the back by appending a **fresh** node, so a loop standing on the old node is not cut off.

`omap/omap.go`:

```go
// Package omap provides Map, a map that remembers the order in which keys
// were first inserted.
package omap

import (
	"fmt"
	"iter"
	"strings"
)

// Map is a map from K to V that iterates in insertion order. Setting an
// existing key changes its value but keeps its position. All operations
// except iteration take constant time.
//
// The zero value is an empty map ready to use.
type Map[K comparable, V any] struct {
	index      map[K]*node[K, V]
	head, tail *node[K, V]
}

type node[K comparable, V any] struct {
	key        K
	val        V
	prev, next *node[K, V]
	removed    bool // set by Delete/Clear, so running iterators skip it
}

// New returns an empty Map. Using the zero value works just as well.
func New[K comparable, V any]() *Map[K, V] { return &Map[K, V]{} }

// Set stores v under k. A new key goes to the end; an existing key keeps
// its position. Set reports whether k was already present.
func (m *Map[K, V]) Set(k K, v V) (replaced bool) {
	if n, ok := m.index[k]; ok {
		n.val = v
		return true
	}
	if m.index == nil {
		m.index = make(map[K]*node[K, V])
	}
	n := &node[K, V]{key: k, val: v, prev: m.tail}
	if m.tail == nil {
		m.head = n
	} else {
		m.tail.next = n
	}
	m.tail = n
	m.index[k] = n
	return false
}

// Get returns the value for k and whether k was present.
func (m *Map[K, V]) Get(k K) (V, bool) {
	if n, ok := m.index[k]; ok {
		return n.val, true
	}
	var zero V
	return zero, false
}

// Has reports whether k is present.
func (m *Map[K, V]) Has(k K) bool {
	_, ok := m.index[k]
	return ok
}

// Len returns the number of keys.
func (m *Map[K, V]) Len() int { return len(m.index) }

// Delete removes k and reports whether it was present.
func (m *Map[K, V]) Delete(k K) bool {
	n, ok := m.index[k]
	if !ok {
		return false
	}
	delete(m.index, k)
	m.unlink(n)
	return true
}

// unlink takes n out of the list. n keeps its next pointer, so an
// iterator that is standing on n can still move on.
func (m *Map[K, V]) unlink(n *node[K, V]) {
	n.removed = true
	if n.prev == nil {
		m.head = n.next
	} else {
		n.prev.next = n.next
	}
	if n.next == nil {
		m.tail = n.prev
	} else {
		n.next.prev = n.prev
	}
}

// Clear removes every key.
func (m *Map[K, V]) Clear() {
	for n := m.head; n != nil; n = n.next {
		n.removed = true
	}
	clear(m.index)
	m.head, m.tail = nil, nil
}

// MoveToBack moves k to the end of the order, as if it had just been
// inserted. It reports whether k was present. Useful for LRU caches.
// Inside an All loop, a moved key counts as newly added: it is visited
// again at the end.
func (m *Map[K, V]) MoveToBack(k K) bool {
	n, ok := m.index[k]
	if !ok {
		return false
	}
	if n == m.tail {
		return true
	}
	// Unlink the old node and append a fresh one, instead of reusing n:
	// a running iterator may be standing on n and needs its next pointer.
	m.unlink(n)
	delete(m.index, k)
	m.Set(k, n.val)
	return true
}

// First returns the oldest key and its value.
func (m *Map[K, V]) First() (k K, v V, ok bool) {
	if m.head == nil {
		return k, v, false
	}
	return m.head.key, m.head.val, true
}

// Last returns the newest key and its value.
func (m *Map[K, V]) Last() (k K, v V, ok bool) {
	if m.tail == nil {
		return k, v, false
	}
	return m.tail.key, m.tail.val, true
}

// All returns an iterator over key/value pairs in insertion order.
//
// The loop body may change the map: deleted keys that were not reached
// yet are not visited, and keys added during the loop are visited at the
// end of the same loop.
func (m *Map[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for n := m.head; n != nil; n = n.next {
			if n.removed {
				continue
			}
			if !yield(n.key, n.val) {
				return
			}
		}
	}
}

// Backward returns an iterator over key/value pairs, newest first.
func (m *Map[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for n := m.tail; n != nil; n = n.prev {
			if n.removed {
				continue
			}
			if !yield(n.key, n.val) {
				return
			}
		}
	}
}

// Keys returns an iterator over the keys in insertion order.
func (m *Map[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// Values returns an iterator over the values in insertion order.
func (m *Map[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range m.All() {
			if !yield(v) {
				return
			}
		}
	}
}

// String formats the map like [a:1 b:2] in insertion order.
func (m *Map[K, V]) String() string {
	var b strings.Builder
	b.WriteByte('[')
	for k, v := range m.All() {
		if b.Len() > 1 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%v:%v", k, v)
	}
	b.WriteByte(']')
	return b.String()
}
```

`omap/omap_test.go`:

```go
package omap

import (
	"maps"
	"slices"
	"testing"
)

func keys[K comparable, V any](m *Map[K, V]) []K { return slices.Collect(m.Keys()) }

func TestOrder(t *testing.T) {
	var m Map[string, int] // zero value
	m.Set("b", 1)
	m.Set("a", 2)
	m.Set("c", 3)
	if replaced := m.Set("b", 10); !replaced {
		t.Error("Set of an existing key should report replaced")
	}
	if got := keys(&m); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Errorf("keys = %v (updating b must keep its position)", got)
	}
	if v, ok := m.Get("b"); v != 10 || !ok {
		t.Errorf("Get(b) = %v, %v", v, ok)
	}
	if got := slices.Collect(m.Values()); !slices.Equal(got, []int{10, 2, 3}) {
		t.Errorf("values = %v", got)
	}
	var back []string
	for k := range m.Backward() {
		back = append(back, k)
	}
	if !slices.Equal(back, []string{"c", "a", "b"}) {
		t.Errorf("backward = %v", back)
	}
	if m.String() != "[b:10 a:2 c:3]" {
		t.Errorf("String() = %q", m.String())
	}
}

func TestDelete(t *testing.T) {
	m := New[int, string]()
	for i := range 5 {
		m.Set(i, "v")
	}
	for _, k := range []int{0, 4, 2} { // head, tail, middle
		if !m.Delete(k) {
			t.Errorf("Delete(%d) = false", k)
		}
	}
	if m.Delete(99) {
		t.Error("Delete of a missing key returned true")
	}
	if got := keys(m); !slices.Equal(got, []int{1, 3}) || m.Len() != 2 {
		t.Errorf("keys = %v, len %d", got, m.Len())
	}
	m.Delete(1)
	m.Delete(3)
	if _, _, ok := m.First(); ok || m.Len() != 0 {
		t.Error("map should be empty")
	}
	m.Set(7, "again") // usable after becoming empty
	if k, _, _ := m.Last(); k != 7 {
		t.Errorf("Last() = %v", k)
	}
}

func TestDeleteDuringIteration(t *testing.T) {
	m := New[int, int]()
	for i := range 6 {
		m.Set(i, i)
	}
	var seen []int
	for k := range m.All() {
		seen = append(seen, k)
		m.Delete(k)     // deleting the current key is fine
		m.Delete(k + 1) // so is deleting one that was not reached yet
	}
	if !slices.Equal(seen, []int{0, 2, 4}) || m.Len() != 0 {
		t.Errorf("seen %v, len %d", seen, m.Len())
	}
}

func TestAddDuringIteration(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	var seen []string
	for k, v := range m.All() {
		seen = append(seen, k)
		if v < 3 {
			m.Set(k+"+", v+1) // added keys are visited later in the same loop
		}
	}
	if !slices.Equal(seen, []string{"a", "a+", "a++"}) {
		t.Errorf("seen %v", seen)
	}
}

func TestMoveToBack(t *testing.T) {
	m := New[string, int]()
	for _, k := range []string{"a", "b", "c"} {
		m.Set(k, 0)
	}
	m.MoveToBack("a")
	m.MoveToBack("a") // already last: nothing changes
	if got := keys(m); !slices.Equal(got, []string{"b", "c", "a"}) {
		t.Errorf("keys = %v", got)
	}
	if m.MoveToBack("zzz") {
		t.Error("MoveToBack of a missing key returned true")
	}
	// Moving the current key inside a loop: the loop goes on, and the key
	// is visited again at the end.
	var seen []string
	for k := range m.All() {
		seen = append(seen, k)
		if k == "b" {
			m.MoveToBack("b")
		}
	}
	if !slices.Equal(seen, []string{"b", "c", "a", "b"}) || !slices.Equal(keys(m), []string{"c", "a", "b"}) {
		t.Errorf("seen %v", seen)
	}
}

func TestClearDuringIteration(t *testing.T) {
	m := New[int, int]()
	for i := range 3 {
		m.Set(i, i)
	}
	n := 0
	for range m.All() {
		n++
		m.Clear()
	}
	if n != 1 || m.Len() != 0 {
		t.Errorf("loop ran %d times, len %d", n, m.Len())
	}
}

func TestWorksWithStdlib(t *testing.T) {
	m := New[string, int]()
	m.Set("x", 1)
	m.Set("y", 2)
	plain := maps.Collect(m.All()) // iter.Seq2 -> map[string]int
	if len(plain) != 2 || plain["y"] != 2 {
		t.Errorf("maps.Collect = %v", plain)
	}
}
```

`MoveToBack` plus `First` and `Delete` is all an LRU cache needs:

`omap/example_test.go`:

```go
package omap_test

import (
	"fmt"

	"example.com/collections/omap"
)

func Example() {
	var stock omap.Map[string, int]
	stock.Set("apples", 5)
	stock.Set("pears", 2)
	stock.Set("plums", 9)
	stock.Set("apples", 4) // keeps its place

	for fruit, n := range stock.All() {
		fmt.Println(fruit, n)
	}
	// Output:
	// apples 4
	// pears 2
	// plums 9
}

// An LRU cache keeps the least recently used key at the front.
func ExampleMap_MoveToBack() {
	var lru omap.Map[string, string]
	const capacity = 2
	get := func(k string) {
		if _, ok := lru.Get(k); ok {
			lru.MoveToBack(k) // recently used
		}
	}
	put := func(k, v string) {
		lru.Set(k, v)
		lru.MoveToBack(k)
		if lru.Len() > capacity {
			oldest, _, _ := lru.First()
			lru.Delete(oldest)
		}
	}
	put("a", "1")
	put("b", "2")
	get("a")
	put("c", "3") // evicts b, the least recently used
	fmt.Println(lru.String())
	// Output: [a:1 c:3]
}
```

### Milestone 5: `queue.Queue`, a ring buffer

The obvious queue is a slice: `append` to push, `q = q[1:]` to pop. It has two problems: popped elements stay in the backing array until the next reallocation (a memory leak for pointers), and the array is reallocated again and again as the window slides forward.

A **ring buffer** reuses one array: `head` moves forward on each pop, the tail is `head + n`, and both wrap around to index 0. When it is full, a twice-as-big array is allocated and the elements are copied in order (unwrapped). When it is three-quarters empty, it is halved, so a burst of a million items does not hold memory forever.

```text
buf (len 8):  [ f  g  _  _  _  c  d  e ]      head = 5, n = 5
                     ▲           ▲
                    tail       head        order: c d e f g
```

Buffer sizes are always powers of two (8, 16, 32, ...), so `i % len(buf)` can be replaced by the much cheaper `i & (len(buf)-1)`.

`queue/queue.go`:

```go
// Package queue provides Queue, a first-in, first-out queue backed by a
// growable ring buffer.
package queue

import "iter"

// minCap is the smallest buffer. Buffer sizes are always powers of two,
// so "i % len(buf)" can be computed as the much cheaper "i & (len(buf)-1)".
const minCap = 8

// Queue is a FIFO queue. Push and Pop take amortised constant time.
// The zero value is an empty queue ready to use.
type Queue[T any] struct {
	buf  []T // ring buffer; len(buf) is the capacity
	head int // index of the front element
	n    int // number of elements
	mods int // changes counter, used to detect changes during All
}

// Push adds values at the back, in order.
func (q *Queue[T]) Push(values ...T) {
	for _, v := range values {
		if q.n == len(q.buf) {
			q.resize(max(minCap, 2*len(q.buf)))
		}
		q.buf[(q.head+q.n)&(len(q.buf)-1)] = v
		q.n++
	}
	q.mods++
}

// Pop removes and returns the front value. ok is false if q is empty.
func (q *Queue[T]) Pop() (v T, ok bool) {
	if q.n == 0 {
		return v, false
	}
	v = q.buf[q.head]
	var zero T
	q.buf[q.head] = zero // drop the reference, so the garbage collector can free it
	q.head = (q.head + 1) & (len(q.buf) - 1)
	q.n--
	q.mods++
	if len(q.buf) > minCap && q.n < len(q.buf)/4 {
		q.resize(len(q.buf) / 2) // give memory back after a burst
	}
	return v, true
}

// Peek returns the front value without removing it.
func (q *Queue[T]) Peek() (v T, ok bool) {
	if q.n == 0 {
		return v, false
	}
	return q.buf[q.head], true
}

// Len returns the number of values in the queue.
func (q *Queue[T]) Len() int { return q.n }

// Clear removes all values and releases the buffer.
func (q *Queue[T]) Clear() {
	*q = Queue[T]{mods: q.mods + 1}
}

// All returns an iterator over the values from front to back, without
// removing them. Changing the queue inside the loop panics, because the
// iterator could no longer tell which values it has already returned.
func (q *Queue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		mods := q.mods
		for i := range q.n {
			if !yield(q.buf[(q.head+i)&(len(q.buf)-1)]) {
				return
			}
			if q.mods != mods {
				panic("queue: modified during iteration; use Drain to remove while looping")
			}
		}
	}
}

// Drain returns an iterator that pops values from the front until the
// queue is empty. Values pushed inside the loop are drained too, which
// makes Drain a natural fit for breadth-first searches. Breaking out of
// the loop leaves the remaining values in the queue.
func (q *Queue[T]) Drain() iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			v, ok := q.Pop()
			if !ok || !yield(v) {
				return
			}
		}
	}
}

func (q *Queue[T]) resize(size int) {
	buf := make([]T, size)
	if q.n > 0 {
		// Copy the (possibly wrapped) contents to the start of buf.
		if q.head+q.n <= len(q.buf) {
			copy(buf, q.buf[q.head:q.head+q.n])
		} else {
			k := copy(buf, q.buf[q.head:])
			copy(buf[k:], q.buf[:q.n-k])
		}
	}
	q.buf, q.head = buf, 0
}
```

`All` panics if the queue changes during the loop (the same idea as Java's `ConcurrentModificationException`): with a ring buffer, an iterator cannot know which elements it has already returned after a pop. `Drain` is the safe way to consume while looping, and it is exactly what a breadth-first search needs.

The tests include an internal check that `Pop` clears its slot (the test is in package `queue`, so it can look at `q.buf`), a **fuzz test** that compares the queue with a plain slice for random sequences of operations, and **benchmarks** against the slice queue:

`queue/queue_test.go`:

```go
package queue

import (
	"slices"
	"testing"
)

func TestFIFO(t *testing.T) {
	var q Queue[string]
	if _, ok := q.Pop(); ok {
		t.Error("Pop on an empty queue returned ok")
	}
	q.Push("a", "b")
	q.Push("c")
	if v, _ := q.Peek(); v != "a" || q.Len() != 3 {
		t.Errorf("Peek = %q, Len = %d", v, q.Len())
	}
	var got []string
	for {
		v, ok := q.Pop()
		if !ok {
			break
		}
		got = append(got, v)
	}
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v", got)
	}
}

func TestWrapAroundAndGrowth(t *testing.T) {
	var q Queue[int]
	next, want := 0, 0
	// Push 5, pop 3, many times: head moves around the ring and the
	// buffer grows while the contents are wrapped.
	for range 100 {
		for range 5 {
			q.Push(next)
			next++
		}
		for range 3 {
			v, _ := q.Pop()
			if v != want {
				t.Fatalf("popped %d, want %d", v, want)
			}
			want++
		}
	}
	if q.Len() != 200 {
		t.Fatalf("Len = %d, want 200", q.Len())
	}
	if got := slices.Collect(q.All()); got[0] != want || got[199] != next-1 {
		t.Errorf("All() from %d to %d", got[0], got[199])
	}
}

func TestShrinks(t *testing.T) {
	var q Queue[int]
	for i := range 1000 {
		q.Push(i)
	}
	big := len(q.buf)
	for range 990 {
		q.Pop()
	}
	if len(q.buf) >= big/4 {
		t.Errorf("buffer still %d after draining from %d", len(q.buf), big)
	}
	if got := slices.Collect(q.All()); !slices.Equal(got, []int{990, 991, 992, 993, 994, 995, 996, 997, 998, 999}) {
		t.Errorf("contents after shrinking: %v", got)
	}
}

func TestPopClearsSlot(t *testing.T) {
	var q Queue[*[1 << 20]byte] // big values: keeping them alive would leak memory
	q.Push(new([1 << 20]byte))
	q.Pop()
	for i, p := range q.buf {
		if p != nil {
			t.Errorf("slot %d still holds a pointer after Pop", i)
		}
	}
}

func TestDrain(t *testing.T) {
	var q Queue[int]
	q.Push(1)
	var got []int
	for v := range q.Drain() {
		got = append(got, v)
		if v < 4 {
			q.Push(v*2, v*2+1) // pushing inside Drain is allowed
		}
	}
	if !slices.Equal(got, []int{1, 2, 3, 4, 5, 6, 7}) || q.Len() != 0 {
		t.Errorf("got %v, len %d", got, q.Len())
	}

	q.Push(1, 2, 3)
	for range q.Drain() {
		break
	}
	if q.Len() != 2 {
		t.Errorf("after break, Len = %d, want 2", q.Len())
	}
}

func TestModifyDuringAllPanics(t *testing.T) {
	var q Queue[int]
	q.Push(1, 2, 3)
	defer func() {
		if recover() == nil {
			t.Error("expected a panic")
		}
	}()
	for range q.All() {
		q.Pop()
	}
}

func TestClear(t *testing.T) {
	var q Queue[int]
	q.Push(1, 2, 3)
	q.Clear()
	if q.Len() != 0 || q.buf != nil {
		t.Error("Clear did not empty the queue")
	}
	q.Push(4)
	if v, _ := q.Pop(); v != 4 {
		t.Errorf("Pop after Clear = %d", v)
	}
}

// FuzzQueue compares Queue with a plain slice, for random operations.
func FuzzQueue(f *testing.F) {
	f.Add([]byte{0, 1, 2, 0, 0, 1, 1, 1})
	f.Fuzz(func(t *testing.T, ops []byte) {
		var q Queue[byte]
		var model []byte
		for i, op := range ops {
			switch op % 3 {
			case 0, 1: // push more often than pop
				q.Push(byte(i))
				model = append(model, byte(i))
			case 2:
				v, ok := q.Pop()
				if ok != (len(model) > 0) {
					t.Fatalf("op %d: Pop ok=%v with model %v", i, ok, model)
				}
				if ok {
					if v != model[0] {
						t.Fatalf("op %d: Pop = %d, want %d", i, v, model[0])
					}
					model = model[1:]
				}
			}
			if q.Len() != len(model) {
				t.Fatalf("op %d: Len = %d, want %d", i, q.Len(), len(model))
			}
		}
		if got := slices.Collect(q.All()); !slices.Equal(got, model) && len(model) > 0 {
			t.Fatalf("All() = %v, want %v", got, model)
		}
	})
}

// sliceQueue is the obvious implementation, for comparison.
type sliceQueue[T any] struct{ items []T }

func (s *sliceQueue[T]) Push(v T) { s.items = append(s.items, v) }
func (s *sliceQueue[T]) Pop() T {
	v := s.items[0]
	s.items = s.items[1:]
	return v
}

func BenchmarkQueue(b *testing.B) {
	var q Queue[int]
	for b.Loop() { // Go 1.24+
		for i := range 1000 {
			q.Push(i)
		}
		for range 1000 {
			q.Pop()
		}
	}
}

func BenchmarkSliceQueue(b *testing.B) {
	var q sliceQueue[int]
	for b.Loop() {
		for i := range 1000 {
			q.Push(i)
		}
		for range 1000 {
			q.Pop()
		}
	}
}

// Steady state: the queue holds about 100 values while values flow
// through it, as in a worker pool or a breadth-first search.
func BenchmarkQueueSteady(b *testing.B) {
	var q Queue[int]
	for i := range 100 {
		q.Push(i)
	}
	for b.Loop() {
		q.Push(1)
		q.Pop()
	}
}

func BenchmarkSliceQueueSteady(b *testing.B) {
	var q sliceQueue[int]
	for i := range 100 {
		q.Push(i)
	}
	for b.Loop() {
		q.Push(1)
		q.Pop()
	}
}
```

`queue/example_test.go`:

```go
package queue_test

import (
	"fmt"

	"example.com/collections/queue"
)

// Breadth-first search over a small graph with Drain.
func ExampleQueue_Drain() {
	graph := map[string][]string{
		"home":  {"blog", "about"},
		"blog":  {"post1", "post2"},
		"about": {"home"},
	}
	seen := map[string]bool{"home": true}
	var q queue.Queue[string]
	q.Push("home")
	for page := range q.Drain() {
		fmt.Print(page, " ")
		for _, next := range graph[page] {
			if !seen[next] {
				seen[next] = true
				q.Push(next)
			}
		}
	}
	fmt.Println()
	// Output: home blog about post1 post2
}
```

### Milestone 6: run every kind of test

```bash
$ go vet ./... && go test -race ./...
?   	example.com/collections	[no test files]
ok  	example.com/collections/omap	1.012s
ok  	example.com/collections/queue	1.017s
ok  	example.com/collections/set	1.015s
$ go test -cover ./...
?   	example.com/collections	[no test files]
ok  	example.com/collections/omap	0.004s	coverage: 87.5% of statements
ok  	example.com/collections/queue	0.004s	coverage: 95.1% of statements
ok  	example.com/collections/set	0.003s	coverage: 98.6% of statements
$ go test -run=NONE -fuzz=FuzzQueue -fuzztime=10s ./queue
fuzz: elapsed: 11s, execs: 512828 (0/sec), new interesting: 33 (total: 34)
PASS
ok  	example.com/collections/queue	11.020s
$ go test -run=NONE -bench=. -benchmem ./queue
BenchmarkQueue-4              	   74382	     15907 ns/op	   24384 B/op	      14 allocs/op
BenchmarkSliceQueue-4         	  169903	      7231 ns/op	   17920 B/op	       3 allocs/op
BenchmarkQueueSteady-4        	273765152	         4.380 ns/op	       0 B/op	       0 allocs/op
BenchmarkSliceQueueSteady-4   	197803758	         6.143 ns/op	      14 B/op	       0 allocs/op
```

Read the benchmarks honestly:

- **Steady state** (values flowing through a queue of about 100, as in a worker pool or a BFS): the ring buffer is faster and allocates **nothing**; the slice queue keeps allocating as its window slides through memory.
- **Burst** (push 1000, then pop 1000, repeated): the slice queue wins, because the ring buffer **shrinks** as it empties and grows again on the next burst. That is the price of giving memory back. If your program always bursts, keep the buffer (remove the shrink) or shrink less eagerly. Measuring, not guessing, is how you make this call.

Your numbers will differ by machine; the shape of the result will not.

Tests also pass on older Go, where the generic-method file is skipped:

```bash
$ GOTOOLCHAIN=go1.26.0 go test ./...
?   	example.com/collections	[no test files]
ok  	example.com/collections/omap	0.004s
ok  	example.com/collections/queue	0.003s
ok  	example.com/collections/set	0.003s
```

### Milestone 7: publish and use it

Publishing for real is: push to a public repository whose path matches the module path, then tag. With `github.com/you/collections` as the module path:

```bash
git init && git add . && git commit -m "collections v0.1.0"
git tag v0.1.0
git push origin main v0.1.0
GOPROXY=https://proxy.golang.org go list -m github.com/you/collections@v0.1.0   # warm the proxy and pkg.go.dev
```

Start at `v0.x`: the API may still change. Tag `v1.0.0` when you promise stability (see [11. Publishing a module](../08.modules-in-depth/README.md#11-publishing-a-module)).

To try the whole cycle **without** a public repository, use the [module lab](../08.modules-in-depth/README.md#the-module-lab-real-modules-on-your-disk) from the modules topic: copy the module into the lab as version v0.1.0 and rebuild the proxy.

```bash
$ source ~/golab/lab.env
$ mkdir -p $LAB/src/collections@v0.1.0 && cp -r ~/collections/. $LAB/src/collections@v0.1.0/
$ rm -rf $LAB/proxy && $LAB/bin/mkproxy $LAB/src $LAB/proxy | grep collections
added example.com/collections@v0.1.0
```

A program in another module uses all three packages, plus the Go 1.27 generic method:

```go
package main

import (
	"fmt"
	"strings"

	"example.com/collections/omap"
	"example.com/collections/queue"
	"example.com/collections/set"
)

func main() {
	words := strings.Fields("the quick brown fox jumps over the lazy dog the end")

	// set: distinct words
	distinct := set.New(words...)
	fmt.Println(distinct.Len(), "distinct words")

	// omap: word counts in order of first appearance
	var counts omap.Map[string, int]
	for _, w := range words {
		n, _ := counts.Get(w)
		counts.Set(w, n+1)
	}
	fmt.Println(counts.String())

	// queue: process words in arrival order
	var q queue.Queue[string]
	q.Push(words[:3]...)
	for w := range q.Drain() {
		fmt.Print(strings.ToUpper(w), " ")
	}
	fmt.Println()

	// Go 1.27+: a generic method
	lengths := distinct.Map(func(s string) int { return len(s) })
	fmt.Println(set.Sorted(lengths))
}
```

```bash
$ cd $LAB/work && mkdir useit && cd useit && go mod init example.com/useit
$ go get example.com/collections@v0.1.0
go: downloading example.com/collections v0.1.0
go: added example.com/collections v0.1.0
$ go mod tidy && cat go.mod
module example.com/useit

go 1.27.5

require example.com/collections v0.1.0
$ go run .
9 distinct words
[the:3 quick:1 brown:1 fox:1 jumps:1 over:1 lazy:1 dog:1 end:1]
THE QUICK BROWN 
[3 4 5]
$ go list -m -versions example.com/collections
example.com/collections v0.1.0
```

A user on Go 1.24 to 1.26 gets a compile error for `distinct.Map(...)` (the method does not exist for them) and uses `set.MapOf(distinct, f)` instead.

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| zero values of all three types | ready to use, no constructor needed |
| `nil *set.Set` | reads like an empty set; `Union` with it works |
| duplicates in `set.New(1, 1, 2)` | stored once; `Add` and `Remove` return how many really changed |
| set operations | never modify their inputs |
| removing from a set inside `All` | allowed (Go map rules) |
| `omap.Set` on an existing key | value replaced, **position kept**; returns `replaced = true` |
| deleting the current, an earlier or a later key inside `omap.All` | allowed; deleted keys that were not reached are skipped |
| adding keys inside `omap.All` | visited at the end of the same loop |
| `MoveToBack` inside a loop | the loop continues; the moved key is visited again at the end |
| `Clear` inside a loop | the loop ends |
| `First`/`Last`/`Pop`/`Peek` on empty | `ok == false`, zero values, no panic |
| queue wrap-around while growing | order kept (tested with push 5 / pop 3 rounds) |
| popped queue slots | cleared, so the garbage collector can free what they pointed to |
| queue emptied after a burst | the buffer shrinks |
| changing a queue inside `All` | panics with a message pointing to `Drain` |
| breaking out of any loop | the iterator stops at once; `Drain` leaves the rest in the queue |
| Go 1.24 to 1.26 users | everything except `Set.Map` works; `MapOf` is the alternative |

### Stretch goals

1. **Thread-safe wrappers**: `syncset.Set[T]` with a `sync.RWMutex`. Why must its `All` either copy the elements or hold the read lock for the whole loop, and what goes wrong with each choice?
2. **Blocking queue**: a `BlockingQueue[T]` whose `Pop(ctx)` waits for a value, built on a channel or on `sync.Cond`. Compare the two.
3. **Priority queue**: `PriorityQueue[T]` with a `less func(a, b T) bool`, built on `container/heap`, with a `Drain` iterator that yields in priority order.
4. **JSON**: make `omap.Map[string, V]` encode as a JSON object **in insertion order** (`MarshalJSON`) and decode keeping the document order (use `json.Decoder.Token`).
5. **`set.Set` with generic methods**: on Go 1.27, add `Filter` and `Reduce[U]` as methods. Which ones actually need generic methods and which do not?
6. **Benchmark-driven tuning**: change the queue's shrink rule to "shrink when an eighth full" and measure both benchmarks again. Add a `-tags noshrink` build that never shrinks.
7. **Publish for real**: put the library on GitHub, tag `v0.1.0`, find it on pkg.go.dev and check that the examples are shown.

---

## Summary

- **Design the concurrency before writing it.** One goroutine owning the state (the crawler's coordinator) avoids most locks and makes "when are we done?" a simple counter.
- **Bound everything**: workers, request rate, pages, bytes read, files copied at once. Unbounded concurrency is a bug waiting for a large input.
- **Every goroutine needs a way to stop**: take a `context`, close channels in the right order, and prove there are no leaks with `synctest` or the race detector.
- **Separate decisions from I/O** (`Plan` vs `Apply`). Pure functions are fast to test thoroughly; I/O code stays small and careful.
- **Write files safely**: temp file, set metadata, rename; confine writes with `os.Root`.
- **Generic types should have useful zero values, iterators with defined behaviour under mutation, and no hidden memory retention.** Measure performance claims with benchmarks, and report trade-offs honestly.
- **Ship a library like a product**: doc comments, examples, fuzz tests, a low `go` line, optional newer features behind `//go:build go1.N`, and semantic version tags.

## You are ready to move on when

- [ ] You have built all three projects and `go test -race ./...` passes for each.
- [ ] You can draw the crawler's coordinator/worker design from memory and explain how it knows it is done.
- [ ] You can explain why `Plan` is a pure function and how that changed the tests.
- [ ] You can explain how `omap` keeps iteration working while keys are deleted.
- [ ] You have finished at least three stretch goals in total.
- [ ] You have published (to the lab or to GitHub) and consumed a module of your own.

---

[← 09.standard-library](../09.standard-library/README.md) | [↑ 02.advanced](../README.md) | [03.pro →](../../03.pro/README.md)
