# Projects

> **Level:** Beginner · **Lessons:** 3 · Part of [01.basics](../README.md)
>
> Every line of code on this page was built, vetted and tested with **Go 1.27**. The projects need Go 1.22 or newer (`math/rand/v2`, the built-in `max`, per-iteration loop variables).

## Goal

Small programs that combine everything in Basics.

## Contents

- [How to work through a project](#how-to-work-through-a-project)
- [Project 1: Todo CLI](#project-1-todo-cli)
  - [Spec](#spec)
  - [What you will practise](#what-you-will-practise)
  - [Milestone 1: set up the module](#milestone-1-set-up-the-module)
  - [Milestone 2: the data model](#milestone-2-the-data-model)
  - [Milestone 3: saving and loading JSON](#milestone-3-saving-and-loading-json)
  - [Milestone 4: the command line](#milestone-4-the-command-line)
  - [Milestone 5: try it](#milestone-5-try-it)
  - [Milestone 6: tests](#milestone-6-tests)
  - [Edge cases handled](#edge-cases-handled)
  - [Stretch goals](#stretch-goals)
- [Project 2: Number guessing game](#project-2-number-guessing-game)
  - [Spec](#spec-1)
  - [What you will practise](#what-you-will-practise-1)
  - [Milestone 1: set up](#milestone-1-set-up)
  - [Milestone 2: the rules, with no input or output](#milestone-2-the-rules-with-no-input-or-output)
  - [Milestone 3: the terminal interface](#milestone-3-the-terminal-interface)
  - [Milestone 4: play](#milestone-4-play)
  - [Milestone 5: tests](#milestone-5-tests)
  - [Edge cases handled](#edge-cases-handled-1)
  - [Stretch goals](#stretch-goals-1)
- [Project 3: Word counter](#project-3-word-counter)
  - [Spec](#spec-2)
  - [What you will practise](#what-you-will-practise-2)
  - [Milestone 1: set up](#milestone-1-set-up-1)
  - [Milestone 2: counting](#milestone-2-counting)
  - [Milestone 3: the command](#milestone-3-the-command)
  - [Milestone 4: try it](#milestone-4-try-it)
  - [Milestone 5: tests](#milestone-5-tests-1)
  - [Edge cases handled](#edge-cases-handled-2)
  - [Stretch goals](#stretch-goals-2)
- [Summary](#summary)
- [You are ready to move on when](#you-are-ready-to-move-on-when)

## How to work through a project

1. **Read the spec** and the "what you will practise" table. Try to sketch the program yourself before reading the walkthrough.
2. **Follow the milestones in order.** Each milestone ends with something that runs. Do not jump to the final code.
3. **Type the code, do not paste it.** Typing is how the syntax sticks.
4. **Run the tests** after every milestone: `go vet ./... && go test ./...`.
5. **Do the stretch goals.** They are where you stop copying and start designing.

All three projects use the same shape, which is worth learning by heart:

```text
project/
├── go.mod
├── <logic>/            a package with the rules: no fmt.Println, no os.Args, no os.Stdin
│   ├── <logic>.go
│   └── <logic>_test.go
└── cmd/<app>/          package main: only wiring and input/output
    ├── main.go         func main() { ... run(...) ... }
    └── main_test.go    tests call run() with fake input and a buffer for output
```

```go
// The heart of every testable command-line program:
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int { ... }
```

`main` touches the real world (`os.Args`, `os.Stdin`, the clock, randomness, `os.Exit`). `run` receives all of that as **parameters**, so a test can pass fake arguments, a `strings.Reader` for input and a `strings.Builder` for output. You learned the pieces in [13.interfaces](../13.interfaces/README.md) (`io.Reader`, `io.Writer`) and [16.testing-basics](../16.testing-basics/README.md).

---

## Project 1: Todo CLI

### Spec

A command-line todo list that remembers tasks between runs by storing them in a JSON file.

```text
todo [-file path] add <title...>    add a task
todo [-file path] list [-all]       list pending tasks (or all tasks with -all)
todo [-file path] done <id>         mark a task as done
todo [-file path] delete <id>       delete a task
```

| Requirement | Detail |
| --- | --- |
| Storage | a JSON file, `todo.json` in the current directory by default; `$TODO_FILE` or `-file` override it |
| IDs | each task gets a positive ID that **never changes and is never reused**, even after deletions |
| Missing file | means "empty list", not an error |
| Safe saving | a crash while saving must never leave a half-written file |
| Errors | clear messages on stderr, exit code `1`; wrong usage prints the usage text and exits with `2` |
| Output | printed only **after** the change was saved |
| Tests | the list logic and the whole command are tested without touching your real todo file |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| structs, slices, methods with pointer receivers | `List`, `Task`, `Add`, `Delete` | [11](../11.structs/README.md), [12](../12.methods/README.md) |
| struct tags and JSON | `json:"done_at,omitempty"` | [11.structs](../11.structs/README.md) |
| sentinel errors, wrapping, `errors.Is` | `ErrNotFound`, `fmt.Errorf("id %d: %w")` | [14.errors](../14.errors/README.md) |
| packages and modules | `todo/` and `cmd/todo/` | [15](../15.packages-and-modules/README.md) |
| `flag.FlagSet` and subcommands | `run` | [05.input-and-output](../05.input-and-output/README.md) |
| files, `defer`, atomic rename | `Save` | [07.functions](../07.functions/README.md) |
| table tests, helpers, `t.TempDir` | `*_test.go` | [16](../16.testing-basics/README.md) |

### Milestone 1: set up the module

```bash
mkdir todo && cd todo
go mod init example.com/todo
mkdir -p todo cmd/todo
```

```text
todo/
├── go.mod
├── todo/
│   ├── todo.go          package todo: tasks, list, load and save
│   └── todo_test.go
└── cmd/todo/
    ├── main.go          package main: flags, subcommands, output
    └── main_test.go
```

### Milestone 2: the data model

Start with types and the in-memory operations. No files yet.

Design decisions, and why:

| Decision | Why |
| --- | --- |
| `List` stores `NextID` | if IDs were "position + 1", deleting task 1 would renumber everything, and `done 2` would hit the wrong task |
| the zero value `List{}` is usable | `Add` sets `NextID` to 1 on first use, so `var l List` just works |
| `Add` takes `now time.Time` instead of calling `time.Now()` | tests can pass a fixed time |
| `DoneAt` is a `*time.Time` with `omitempty` | a pointer can be `nil`, meaning "not done", and is then left out of the JSON |
| `index` is unexported | an internal helper; callers use `Complete` and `Delete` |
| errors are wrapped with the ID | `id 9: task not found` is more useful than `task not found`, and `errors.Is` still works |

The first part of `todo/todo.go`:

```go
// Package todo manages a list of tasks and stores it as JSON.
package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrNotFound is returned when no task has the given ID.
var ErrNotFound = errors.New("task not found")

// ErrEmptyTitle is returned when a task title is blank.
var ErrEmptyTitle = errors.New("title must not be empty")

// Task is one item on the list.
type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Done      bool       `json:"done"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
}

// List is the whole todo list. The zero value is an empty list, ready to use.
type List struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

// Add appends a new task and returns it.
func (l *List) Add(title string, now time.Time) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	if l.NextID == 0 {
		l.NextID = 1
	}
	t := Task{ID: l.NextID, Title: title, CreatedAt: now}
	l.NextID++
	l.Tasks = append(l.Tasks, t)
	return t, nil
}

// index returns the position of the task with the given id.
func (l *List) index(id int) (int, error) {
	for i, t := range l.Tasks {
		if t.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("id %d: %w", id, ErrNotFound)
}

// Complete marks a task as done. Completing a done task is not an error.
func (l *List) Complete(id int, now time.Time) error {
	i, err := l.index(id)
	if err != nil {
		return err
	}
	if !l.Tasks[i].Done {
		l.Tasks[i].Done = true
		l.Tasks[i].DoneAt = &now
	}
	return nil
}

// Delete removes a task. IDs of other tasks do not change.
func (l *List) Delete(id int) error {
	i, err := l.index(id)
	if err != nil {
		return err
	}
	l.Tasks = append(l.Tasks[:i], l.Tasks[i+1:]...)
	return nil
}

// Pending returns the tasks that are not done yet.
func (l *List) Pending() []Task {
	var out []Task
	for _, t := range l.Tasks {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}
```

The import block already lists the packages that Milestone 3 needs. Until you add that code, the compiler reports them as unused; either add them later or let your editor manage imports.

Things to notice:

- `Delete` uses `append(l.Tasks[:i], l.Tasks[i+1:]...)`, the standard way to remove element `i` while keeping order (see [08.arrays-and-slices](../08.arrays-and-slices/README.md)).
- `Complete` on an already completed task does nothing and is not an error. This is called being **idempotent**: running it twice has the same effect as once.
- `Pending` returns a **new** slice, so the caller cannot accidentally modify `l.Tasks` by appending to the result.

### Milestone 3: saving and loading JSON

Add the rest of `todo/todo.go`:

```go
// Load reads a list from a JSON file. A missing file gives an empty list.
func Load(path string) (*List, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &List{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	var l List
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("load %s: invalid JSON: %w", path, err)
	}
	return &l, nil
}

// Save writes the list to a JSON file. It writes to a temporary file first
// and then renames it, so a crash never leaves a half-written file behind.
func (l *List) Save(path string) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".todo-*.json")
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("save: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return nil
}
```

Why save this way? `os.WriteFile(path, data, 0o644)` would **truncate** the file first and then write. If the program crashed in between, your todo list would be empty or half-written. Writing a temporary file in the **same directory** and then calling `os.Rename` replaces the old file in one step: readers see either the old file or the new one, never a mix. The `defer os.Remove(tmp.Name())` cleans up the temp file if anything fails; after a successful rename it fails harmlessly because the file no longer exists under that name.

The resulting file looks like this:

```json
{
  "tasks": [
    {
      "id": 2,
      "title": "Write Go tests",
      "done": true,
      "created_at": "2026-12-14T16:09:43.471665379Z",
      "done_at": "2026-12-14T16:09:43.482772268Z"
    },
    {
      "id": 3,
      "title": "Call mom",
      "done": false,
      "created_at": "2026-12-14T16:09:43.475199354Z"
    }
  ],
  "next_id": 4
}
```

Notice `done_at` is missing from the second task: that is `omitempty` on a nil pointer.

### Milestone 4: the command line

`cmd/todo/main.go`:

```go
// Command todo is a small todo list manager.
//
// Usage:
//
//	todo [-file path] add <title...>
//	todo [-file path] list [-all]
//	todo [-file path] done <id>
//	todo [-file path] delete <id>
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/todo/todo"
)

// errUsage means the command line was wrong; main prints the usage text.
var errUsage = errors.New("invalid usage")

const usage = `usage:
  todo [-file path] add <title...>   add a task
  todo [-file path] list [-all]      list pending tasks (or all with -all)
  todo [-file path] done <id>        mark a task as done
  todo [-file path] delete <id>      delete a task
`

func main() {
	err := run(os.Args[1:], os.Stdout, time.Now)
	if errors.Is(err, errUsage) {
		if err != errUsage { // there is extra detail, show it
			fmt.Fprintln(os.Stderr, "todo:", err)
		}
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "todo:", err)
		os.Exit(1)
	}
}

// run is the whole program. It takes its inputs as parameters so tests can
// call it directly with fake arguments, a buffer and a fixed clock.
func run(args []string, out io.Writer, now func() time.Time) error {
	fs := flag.NewFlagSet("todo", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // we print our own usage
	file := fs.String("file", defaultFile(), "path of the JSON file")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}
	if fs.NArg() == 0 {
		return errUsage
	}
	cmd, rest := fs.Arg(0), fs.Args()[1:]

	list, err := todo.Load(*file)
	if err != nil {
		return err
	}

	var msg string // printed only after the list is saved successfully
	switch cmd {
	case "add":
		task, err := list.Add(strings.Join(rest, " "), now())
		if err != nil {
			return err
		}
		msg = fmt.Sprintf("added #%d: %s", task.ID, task.Title)

	case "list":
		lfs := flag.NewFlagSet("list", flag.ContinueOnError)
		lfs.SetOutput(io.Discard)
		all := lfs.Bool("all", false, "include completed tasks")
		if err := lfs.Parse(rest); err != nil {
			return errUsage
		}
		printList(out, list, *all)
		return nil // nothing changed, no need to save

	case "done":
		id, err := parseID(rest)
		if err != nil {
			return err
		}
		if err := list.Complete(id, now()); err != nil {
			return err
		}
		msg = fmt.Sprintf("completed #%d", id)

	case "delete":
		id, err := parseID(rest)
		if err != nil {
			return err
		}
		if err := list.Delete(id); err != nil {
			return err
		}
		msg = fmt.Sprintf("deleted #%d", id)

	default:
		return fmt.Errorf("unknown command %q: %w", cmd, errUsage)
	}

	if err := list.Save(*file); err != nil {
		return err
	}
	fmt.Fprintln(out, msg)
	return nil
}

func parseID(args []string) (int, error) {
	if len(args) != 1 {
		return 0, errUsage
	}
	id, err := strconv.Atoi(args[0])
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id %q: must be a positive number", args[0])
	}
	return id, nil
}

func printList(out io.Writer, l *todo.List, all bool) {
	tasks := l.Pending()
	if all {
		tasks = l.Tasks
	}
	if len(tasks) == 0 {
		fmt.Fprintln(out, "nothing to do")
		return
	}
	for _, t := range tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Fprintf(out, "[%s] %3d  %s\n", mark, t.ID, t.Title)
	}
}

// defaultFile is $TODO_FILE, or todo.json in the current directory.
func defaultFile() string {
	if f := os.Getenv("TODO_FILE"); f != "" {
		return f
	}
	return "todo.json"
}
```

Walkthrough:

1. **`main` is five lines.** It calls `run` and turns the result into an exit code: `2` for usage errors (a common Unix convention), `1` for everything else.
2. **`run` takes `args`, `out` and `now` as parameters**, so a test can call it with fake arguments, a buffer and a fixed clock.
3. **`flag.NewFlagSet` with `ContinueOnError`** returns an error instead of calling `os.Exit`, which would kill a test. Flags must come **before** the subcommand: `todo -file x.json list`.
4. **Subcommands are a `switch`** on the first non-flag argument. `list` has its own small `FlagSet` for `-all`.
5. **`errUsage` is a sentinel.** Other errors wrap it with `%w` to add detail (`unknown command "fly": invalid usage`), and `main` detects it with `errors.Is`.
6. **The message is printed after `Save` succeeds.** Otherwise the user could see `added #4` even though nothing was saved.
7. **`list` returns early without saving**, because nothing changed.

### Milestone 5: try it

```bash
go build -o todo ./cmd/todo
./todo add Buy milk
./todo add "Write Go tests"
./todo add Call mom
./todo list
./todo done 2
./todo list
./todo list -all
./todo delete 1
./todo list -all
./todo done 9
```

```text
added #1: Buy milk
added #2: Write Go tests
added #3: Call mom
[ ]   1  Buy milk
[ ]   2  Write Go tests
[ ]   3  Call mom
completed #2
[ ]   1  Buy milk
[ ]   3  Call mom
[ ]   1  Buy milk
[x]   2  Write Go tests
[ ]   3  Call mom
deleted #1
[x]   2  Write Go tests
[ ]   3  Call mom
todo: id 9: task not found
```

Error cases (exit code in brackets):

```text
$ ./todo done abc                      [1]
todo: invalid id "abc": must be a positive number

$ ./todo add "   "                     [1]
todo: title must not be empty

$ ./todo fly                           [2]
todo: unknown command "fly": invalid usage
usage:
  todo [-file path] add <title...>   add a task
  todo [-file path] list [-all]      list pending tasks (or all with -all)
  todo [-file path] done <id>        mark a task as done
  todo [-file path] delete <id>      delete a task

$ ./todo -file /nonexistent/dir/x.json add hi     [1]
todo: save: open /nonexistent/dir/.todo-3340790100.json: no such file or directory
```

The random number in the temporary file name will differ.

### Milestone 6: tests

`todo/todo_test.go` tests the rules directly. Note the helper `newList` with `t.Helper()`, and `t.TempDir()` so the tests never touch a real todo file:

```go
package todo

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestAdd(t *testing.T) {
	var l List // the zero value is ready to use

	tests := []struct {
		name    string
		title   string
		wantID  int
		wantErr error
	}{
		{"first task", "buy milk", 1, nil},
		{"second task", "walk dog", 2, nil},
		{"trims spaces", "  read  ", 3, nil},
		{"empty title", "", 0, ErrEmptyTitle},
		{"blank title", "   ", 0, ErrEmptyTitle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			task, err := l.Add(tc.title, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Add(%q) error = %v; want %v", tc.title, err, tc.wantErr)
			}
			if task.ID != tc.wantID {
				t.Errorf("Add(%q) ID = %d; want %d", tc.title, task.ID, tc.wantID)
			}
		})
	}
	if got := l.Tasks[2].Title; got != "read" {
		t.Errorf("title = %q; want %q", got, "read")
	}
}

// newList is a helper that builds a list with the given titles.
func newList(t *testing.T, titles ...string) *List {
	t.Helper()
	var l List
	for _, title := range titles {
		if _, err := l.Add(title, now); err != nil {
			t.Fatalf("Add(%q): %v", title, err)
		}
	}
	return &l
}

func TestCompleteAndPending(t *testing.T) {
	l := newList(t, "a", "b", "c")

	if err := l.Complete(2, now); err != nil {
		t.Fatalf("Complete(2): %v", err)
	}
	if err := l.Complete(2, now); err != nil { // twice is fine
		t.Fatalf("Complete(2) again: %v", err)
	}
	if !l.Tasks[1].Done || l.Tasks[1].DoneAt == nil {
		t.Errorf("task 2 = %+v; want done with DoneAt set", l.Tasks[1])
	}

	pending := l.Pending()
	if len(pending) != 2 || pending[0].ID != 1 || pending[1].ID != 3 {
		t.Errorf("Pending() = %+v; want tasks 1 and 3", pending)
	}

	if err := l.Complete(99, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("Complete(99) error = %v; want ErrNotFound", err)
	}
}

func TestDeleteKeepsIDs(t *testing.T) {
	l := newList(t, "a", "b", "c")

	if err := l.Delete(1); err != nil {
		t.Fatalf("Delete(1): %v", err)
	}
	if err := l.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Delete(1) error = %v; want ErrNotFound", err)
	}

	// New tasks never reuse an old ID.
	task, _ := l.Add("d", now)
	if task.ID != 4 {
		t.Errorf("new task ID = %d; want 4", task.ID)
	}
	var ids []int
	for _, tk := range l.Tasks {
		ids = append(ids, tk.ID)
	}
	if len(ids) != 3 || ids[0] != 2 || ids[1] != 3 || ids[2] != 4 {
		t.Errorf("ids = %v; want [2 3 4]", ids)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.json")

	// Missing file: empty list, no error.
	l, err := Load(path)
	if err != nil || len(l.Tasks) != 0 {
		t.Fatalf("Load(missing) = %+v, %v; want empty list", l, err)
	}

	l = newList(t, "a", "b")
	l.Complete(1, now)
	if err := l.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(got.Tasks) != 2 || !got.Tasks[0].Done || got.NextID != 3 {
		t.Errorf("loaded %+v; want 2 tasks, first done, NextID 3", got)
	}
	if !got.Tasks[0].CreatedAt.Equal(now) {
		t.Errorf("CreatedAt = %v; want %v", got.Tasks[0].CreatedAt, now)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("Load(invalid) error = nil; want an error")
	}
}
```

`cmd/todo/main_test.go` tests the **whole program** through `run`. `TestScenario` runs a sequence of commands against one temp file, like a user would:

```go
package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedNow() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }

// todoRun runs the program with a temp file and returns what it printed.
func todoRun(t *testing.T, file string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(append([]string{"-file", file}, args...), &out, fixedNow)
	return out.String(), err
}

func TestScenario(t *testing.T) {
	file := filepath.Join(t.TempDir(), "todo.json")

	steps := []struct {
		args []string
		want string
	}{
		{[]string{"list"}, "nothing to do\n"},
		{[]string{"add", "buy", "milk"}, "added #1: buy milk\n"},
		{[]string{"add", "write tests"}, "added #2: write tests\n"},
		{[]string{"done", "1"}, "completed #1\n"},
		{[]string{"list"}, "[ ]   2  write tests\n"},
		{[]string{"list", "-all"}, "[x]   1  buy milk\n[ ]   2  write tests\n"},
		{[]string{"delete", "2"}, "deleted #2\n"},
		{[]string{"list"}, "nothing to do\n"},
	}
	for _, s := range steps {
		got, err := todoRun(t, file, s.args...)
		if err != nil {
			t.Fatalf("todo %s: unexpected error %v", strings.Join(s.args, " "), err)
		}
		if got != s.want {
			t.Errorf("todo %s printed %q; want %q", strings.Join(s.args, " "), got, s.want)
		}
	}
}

func TestErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "todo.json")

	tests := []struct {
		name      string
		args      []string
		wantUsage bool
		wantText  string
	}{
		{"no command", nil, true, ""},
		{"unknown command", []string{"fly"}, true, `unknown command "fly"`},
		{"done without id", []string{"done"}, true, ""},
		{"bad id", []string{"done", "abc"}, false, `invalid id "abc"`},
		{"zero id", []string{"delete", "0"}, false, `invalid id "0"`},
		{"missing id", []string{"done", "42"}, false, "task not found"},
		{"empty title", []string{"add"}, false, "title must not be empty"},
		{"bad flag", []string{"-nope", "list"}, true, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := todoRun(t, file, tc.args...)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if got := errors.Is(err, errUsage); got != tc.wantUsage {
				t.Errorf("usage error = %v; want %v (err: %v)", got, tc.wantUsage, err)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not contain %q", err, tc.wantText)
			}
		})
	}
}
```

```bash
go vet ./... && go test -cover ./...
```

```text
ok  	example.com/todo/cmd/todo	0.009s	coverage: 80.8% of statements
ok  	example.com/todo/todo	0.006s	coverage: 87.5% of statements
```

Use `go test -coverprofile=c.out ./... && go tool cover -html=c.out` to see what is left: mostly `main` itself and error branches for disk failures, which are hard to trigger and simple enough to read.

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| no `todo.json` yet | empty list |
| corrupted JSON | `load todo.json: invalid JSON: ...`, exit 1, file left untouched |
| title with only spaces | `title must not be empty` |
| `done` on a completed task | succeeds, keeps the original `DoneAt` |
| ID `0`, negative or not a number | `invalid id` |
| deleting and adding again | new task gets a new ID, old IDs never come back |
| title made of several words without quotes | `add buy milk` joins the words: `buy milk` |
| directory not writable | `save: ...` error, nothing printed as "added" |

### Stretch goals

1. Add `todo edit <id> <new title...>`.
2. Add `todo clear` that deletes all completed tasks, and print how many were removed.
3. Add priorities (`-p high`) and sort `list` by priority, then by ID, using `slices.SortFunc`.
4. Print how long ago each task was created ("3d ago") using `time.Since`. Keep it testable by using `now`.
5. Store the file in the user's config directory by default: `os.UserConfigDir()`.

---

## Project 2: Number guessing game

### Spec

An interactive terminal game. The computer picks a secret number; the player guesses until they find it or run out of attempts.

| Requirement | Detail |
| --- | --- |
| Difficulty levels | easy 1 to 50 with 10 attempts, medium 1 to 100 with 7, hard 1 to 1000 with 10 |
| Choosing a level | by number (`2`) or name (`medium`, any case); invalid input asks again |
| Hints | "Too low." / "Too high." after each guess |
| Invalid guesses | not a number, or outside the range: a helpful message, and **no attempt is used** |
| Repeated guesses | a warning, and the attempt **is** used |
| Scoring | winning scores `(attempts left + 1) × 10 × level bonus` (bonus 1, 2, 3); losing scores 0 |
| Rounds | after each round, "Play again?"; at the end, print rounds, wins, total and best score |
| Quitting | `q` or `quit` at any prompt, or end of input (Ctrl+D), exits cleanly with the summary |
| Tests | the game rules and complete game sessions are tested with a fixed secret |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| reading lines with `bufio.Scanner` | `prompt` | [05.input-and-output](../05.input-and-output/README.md) |
| `strconv.Atoi` and input validation | `playRound` | [04.strings-runes-bytes](../04.strings-runes-bytes/README.md) |
| `math/rand/v2` | `main` | Go 1.22+ |
| constants with `iota` and a `String` method | `Result` | [02](../02.variables-and-constants/README.md), [13](../13.interfaces/README.md) |
| maps as sets | `previous` | [09.maps](../09.maps/README.md) |
| functions as values (dependency injection) | `pick func(max int) int` | [07.functions](../07.functions/README.md) |
| `defer` for an exit summary | `run` | [07.functions](../07.functions/README.md) |
| testing interactive programs with `strings.Reader` | `main_test.go` | [16](../16.testing-basics/README.md) |

### Milestone 1: set up

```bash
mkdir guess && cd guess
go mod init example.com/guess
mkdir -p game cmd/guess
```

```text
guess/
├── go.mod
├── game/
│   ├── game.go          the rules: no input/output at all
│   └── game_test.go
└── cmd/guess/
    ├── main.go          the terminal interface
    └── main_test.go
```

### Milestone 2: the rules, with no input or output

The key design idea: **randomness and I/O stay out of the `game` package.** `New` receives the secret from the caller. The real program passes a random number; tests pass a number they choose. This makes every rule testable.

`game/game.go`:

```go
// Package game holds the rules of the number guessing game. It does no
// input or output, which makes it easy to test.
package game

import (
	"errors"
	"fmt"
	"strings"
)

// Difficulty describes one level.
type Difficulty struct {
	Name     string
	Max      int // the secret is between 1 and Max
	Attempts int // how many guesses the player gets
	Bonus    int // score multiplier
}

// Levels lists the difficulties, easiest first.
var Levels = []Difficulty{
	{Name: "easy", Max: 50, Attempts: 10, Bonus: 1},
	{Name: "medium", Max: 100, Attempts: 7, Bonus: 2},
	{Name: "hard", Max: 1000, Attempts: 10, Bonus: 3},
}

// ParseLevel accepts a level number ("1") or name ("easy", any case).
func ParseLevel(s string) (Difficulty, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for i, d := range Levels {
		if s == d.Name || s == fmt.Sprint(i+1) {
			return d, nil
		}
	}
	return Difficulty{}, fmt.Errorf("unknown level %q", s)
}

// Result is the outcome of one guess.
type Result int

const (
	TooLow Result = iota + 1
	TooHigh
	Correct
)

func (r Result) String() string {
	switch r {
	case TooLow:
		return "too low"
	case TooHigh:
		return "too high"
	case Correct:
		return "correct"
	}
	return fmt.Sprintf("Result(%d)", int(r))
}

var (
	// ErrOutOfRange is returned for a guess outside 1..Max. It does not use an attempt.
	ErrOutOfRange = errors.New("guess out of range")
	// ErrGameOver is returned when guessing after the game has ended.
	ErrGameOver = errors.New("game is over")
)

// Game is one round.
type Game struct {
	level    Difficulty
	secret   int
	used     int // attempts used so far
	won      bool
	previous map[int]bool
}

// New starts a round with the given secret. The caller picks the secret, so
// tests can choose it and the real program can pick it at random.
func New(level Difficulty, secret int) (*Game, error) {
	if secret < 1 || secret > level.Max {
		return nil, fmt.Errorf("secret %d not in 1..%d", secret, level.Max)
	}
	return &Game{level: level, secret: secret, previous: map[int]bool{}}, nil
}

// Guess checks one guess. Repeating an earlier guess still costs an attempt,
// but the second return value reports it so the UI can warn the player.
func (g *Game) Guess(n int) (res Result, repeated bool, err error) {
	if g.Over() {
		return 0, false, ErrGameOver
	}
	if n < 1 || n > g.level.Max {
		return 0, false, fmt.Errorf("%d is not in 1..%d: %w", n, g.level.Max, ErrOutOfRange)
	}
	repeated = g.previous[n]
	g.previous[n] = true
	g.used++

	switch {
	case n < g.secret:
		return TooLow, repeated, nil
	case n > g.secret:
		return TooHigh, repeated, nil
	default:
		g.won = true
		return Correct, repeated, nil
	}
}

// Over reports whether the round has ended (won or out of attempts).
func (g *Game) Over() bool { return g.won || g.used >= g.level.Attempts }

// Won reports whether the player guessed the secret.
func (g *Game) Won() bool { return g.won }

// Left returns how many attempts remain.
func (g *Game) Left() int { return g.level.Attempts - g.used }

// Used returns how many attempts were used.
func (g *Game) Used() int { return g.used }

// Secret reveals the secret number.
func (g *Game) Secret() int { return g.secret }

// Score is 0 for a loss. For a win it rewards unused attempts and harder levels:
// (attempts left + 1) * 10 * bonus.
func (g *Game) Score() int {
	if !g.won {
		return 0
	}
	return (g.Left() + 1) * 10 * g.level.Bonus
}
```

Notice:

- `Result` uses `iota + 1`, so the zero value `0` is not a valid result. A forgotten assignment shows up as `Result(0)` instead of silently meaning "too low".
- `Guess` returns **three** values: the result, whether the guess was repeated, and an error. Out-of-range guesses return an error wrapping `ErrOutOfRange` **before** `used++`, so they do not cost an attempt.
- `previous` is a `map[int]bool` used as a **set**. Reading a missing key returns `false`, so no extra check is needed.
- Every method is tiny and does one thing. The UI asks questions (`Over`, `Left`, `Won`) instead of reading fields.

### Milestone 3: the terminal interface

`cmd/guess/main.go`:

```go
// Command guess is a number guessing game for the terminal.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"example.com/guess/game"
)

func main() {
	pick := func(max int) int { return rand.IntN(max) + 1 } // 1..max
	if err := run(os.Stdin, os.Stdout, pick); err != nil {
		fmt.Fprintln(os.Stderr, "guess:", err)
		os.Exit(1)
	}
}

// errQuit is returned by prompt when the player types q or input ends.
var errQuit = errors.New("quit")

// ui bundles the input scanner and the output writer.
type ui struct {
	in  *bufio.Scanner
	out io.Writer
}

// prompt prints a question and returns the trimmed answer.
func (u ui) prompt(question string) (string, error) {
	fmt.Fprint(u.out, question)
	if !u.in.Scan() {
		if err := u.in.Err(); err != nil {
			return "", err
		}
		return "", errQuit // end of input (Ctrl+D)
	}
	answer := strings.TrimSpace(u.in.Text())
	if strings.EqualFold(answer, "q") || strings.EqualFold(answer, "quit") {
		return "", errQuit
	}
	return answer, nil
}

// run plays rounds until the player stops. pick chooses the secret.
func run(in io.Reader, out io.Writer, pick func(max int) int) error {
	u := ui{in: bufio.NewScanner(in), out: out}
	fmt.Fprintln(out, "Welcome to Guess the Number! Type q at any time to quit.")

	rounds, wins, total, best := 0, 0, 0, 0
	defer func() {
		fmt.Fprintf(out, "\nYou played %d round(s), won %d, total score %d, best %d. Bye!\n",
			rounds, wins, total, best)
	}()

	for {
		level, err := chooseLevel(u)
		if errors.Is(err, errQuit) {
			return nil
		}
		if err != nil {
			return err
		}

		g, err := game.New(level, pick(level.Max))
		if err != nil {
			return err
		}
		rounds++
		if err := playRound(u, g, level); errors.Is(err, errQuit) {
			return nil
		} else if err != nil {
			return err
		}

		if g.Won() {
			wins++
			total += g.Score()
			best = max(best, g.Score())
		}

		again, err := u.prompt("Play again? (y/n): ")
		if errors.Is(err, errQuit) {
			return nil
		}
		if err != nil {
			return err
		}
		if !strings.HasPrefix(strings.ToLower(again), "y") {
			return nil
		}
	}
}

func chooseLevel(u ui) (game.Difficulty, error) {
	fmt.Fprintln(u.out, "\nChoose a difficulty:")
	for i, d := range game.Levels {
		fmt.Fprintf(u.out, "  %d) %-6s 1-%d, %d attempts\n", i+1, d.Name, d.Max, d.Attempts)
	}
	for {
		answer, err := u.prompt("Level: ")
		if err != nil {
			return game.Difficulty{}, err
		}
		level, err := game.ParseLevel(answer)
		if err == nil {
			return level, nil
		}
		fmt.Fprintln(u.out, "Please type 1, 2, 3 or a level name.")
	}
}

func playRound(u ui, g *game.Game, level game.Difficulty) error {
	fmt.Fprintf(u.out, "I picked a number between 1 and %d. You have %d attempts.\n", level.Max, g.Left())
	for !g.Over() {
		answer, err := u.prompt(fmt.Sprintf("Guess (%d left): ", g.Left()))
		if err != nil {
			return err
		}
		n, err := strconv.Atoi(answer)
		if err != nil {
			fmt.Fprintf(u.out, "%q is not a whole number, try again.\n", answer)
			continue // does not cost an attempt
		}
		res, repeated, err := g.Guess(n)
		if errors.Is(err, game.ErrOutOfRange) {
			fmt.Fprintf(u.out, "Pick a number between 1 and %d.\n", level.Max)
			continue // does not cost an attempt
		}
		if err != nil {
			return err
		}
		if repeated {
			fmt.Fprintln(u.out, "You already tried that one!")
		}
		switch res {
		case game.TooLow:
			fmt.Fprintln(u.out, "Too low.")
		case game.TooHigh:
			fmt.Fprintln(u.out, "Too high.")
		case game.Correct:
			fmt.Fprintf(u.out, "Correct! You got it in %d attempt(s). Score: %d\n", g.Used(), g.Score())
		}
	}
	if !g.Won() {
		fmt.Fprintf(u.out, "Out of attempts! The number was %d.\n", g.Secret())
	}
	return nil
}
```

Walkthrough:

1. **`main` picks the random source.** `rand.IntN(max)` returns `0..max-1`, so `+1` gives `1..max`. Since Go 1.20 the global random generator is seeded automatically; with `math/rand/v2` (Go 1.22+) there is no `Seed` function at all.
2. **`prompt` is the only place that reads input.** It handles three cases: a normal line, `q`/`quit`, and **end of input** (`Scan` returns false). Treating end of input as "quit" means `Ctrl+D` or a finished input file exits cleanly instead of looping forever.
3. **`errQuit` is a sentinel** that travels up through `chooseLevel` and `playRound` to `run`, which turns it into a normal exit (`return nil`).
4. **The summary is printed by a `defer`**, so it appears however `run` returns: quitting, finishing, or even an error.
5. **Invalid input uses `continue`** before calling `g.Guess`, which is why it costs no attempt.
6. `best = max(best, g.Score())` uses the built-in `max` function (Go 1.21+).

### Milestone 4: play

```bash
go run ./cmd/guess
```

A session where the secret happened to be 37 (your typing shown after each prompt):

```text
Welcome to Guess the Number! Type q at any time to quit.

Choose a difficulty:
  1) easy   1-50, 10 attempts
  2) medium 1-100, 7 attempts
  3) hard   1-1000, 10 attempts
Level: 2
I picked a number between 1 and 100. You have 7 attempts.
Guess (7 left): 50
Too high.
Guess (6 left): abc
"abc" is not a whole number, try again.
Guess (6 left): 200
Pick a number between 1 and 100.
Guess (6 left): 25
Too low.
Guess (5 left): 25
You already tried that one!
Too low.
Guess (4 left): 37
Correct! You got it in 4 attempt(s). Score: 80
Play again? (y/n): n

You played 1 round(s), won 1, total score 80, best 80. Bye!
```

Check the score: 7 attempts, 4 used, 3 left. `(3 + 1) × 10 × 2 = 80`.

**Strategy tip:** always guess the middle of the remaining range (binary search). For 1 to 100 you need at most 7 guesses, because 2⁷ = 128 ≥ 100. That is exactly why medium gives 7 attempts.

### Milestone 5: tests

`game/game_test.go` tests every rule with a chosen secret:

```go
package game

import (
	"errors"
	"testing"
)

var medium = Levels[1] // 1..100, 7 attempts, bonus 2

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"1", "easy", false},
		{"2", "medium", false},
		{"3", "hard", false},
		{"easy", "easy", false},
		{"  HARD ", "hard", false},
		{"4", "", true},
		{"", "", true},
		{"expert", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseLevel(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseLevel(%q) error = %v; wantErr %v", tc.in, err, tc.wantErr)
			}
			if got.Name != tc.want {
				t.Errorf("ParseLevel(%q) = %q; want %q", tc.in, got.Name, tc.want)
			}
		})
	}
}

func TestNewRejectsBadSecret(t *testing.T) {
	for _, secret := range []int{0, -5, 101} {
		if _, err := New(medium, secret); err == nil {
			t.Errorf("New(medium, %d) error = nil; want an error", secret)
		}
	}
}

func TestGuessHints(t *testing.T) {
	g, _ := New(medium, 42)
	tests := []struct {
		guess int
		want  Result
	}{
		{1, TooLow},
		{41, TooLow},
		{43, TooHigh},
		{100, TooHigh},
		{42, Correct},
	}
	for _, tc := range tests {
		got, _, err := g.Guess(tc.guess)
		if err != nil {
			t.Fatalf("Guess(%d): %v", tc.guess, err)
		}
		if got != tc.want {
			t.Errorf("Guess(%d) = %v; want %v", tc.guess, got, tc.want)
		}
	}
	if !g.Over() || !g.Won() {
		t.Errorf("after correct guess: Over=%v Won=%v; want true, true", g.Over(), g.Won())
	}
	if got, want := g.Score(), (7-5+1)*10*2; got != want {
		t.Errorf("Score() = %d; want %d", got, want)
	}
}

func TestOutOfRangeDoesNotCostAttempt(t *testing.T) {
	g, _ := New(medium, 50)
	for _, n := range []int{0, -1, 101} {
		if _, _, err := g.Guess(n); !errors.Is(err, ErrOutOfRange) {
			t.Errorf("Guess(%d) error = %v; want ErrOutOfRange", n, err)
		}
	}
	if g.Left() != 7 {
		t.Errorf("Left() = %d; want 7", g.Left())
	}
}

func TestRepeatedGuess(t *testing.T) {
	g, _ := New(medium, 50)
	if _, rep, _ := g.Guess(10); rep {
		t.Error("first guess reported as repeated")
	}
	if _, rep, _ := g.Guess(10); !rep {
		t.Error("second guess of 10 not reported as repeated")
	}
	if g.Used() != 2 {
		t.Errorf("Used() = %d; want 2 (repeats still cost an attempt)", g.Used())
	}
}

func TestLoseAndGameOver(t *testing.T) {
	g, _ := New(medium, 99)
	for i := 1; i <= medium.Attempts; i++ {
		if _, _, err := g.Guess(i); err != nil {
			t.Fatalf("Guess(%d): %v", i, err)
		}
	}
	if !g.Over() || g.Won() || g.Score() != 0 {
		t.Errorf("Over=%v Won=%v Score=%d; want true, false, 0", g.Over(), g.Won(), g.Score())
	}
	if _, _, err := g.Guess(99); !errors.Is(err, ErrGameOver) {
		t.Errorf("Guess after game over: error = %v; want ErrGameOver", err)
	}
}

func TestFirstTryScore(t *testing.T) {
	for _, lvl := range Levels {
		g, _ := New(lvl, 1)
		g.Guess(1)
		want := lvl.Attempts * 10 * lvl.Bonus // (attempts-1 left + 1)
		if got := g.Score(); got != want {
			t.Errorf("%s first-try score = %d; want %d", lvl.Name, got, want)
		}
	}
}

func TestResultString(t *testing.T) {
	if got := Result(9).String(); got != "Result(9)" {
		t.Errorf("Result(9).String() = %q", got)
	}
}
```

`cmd/guess/main_test.go` plays **whole games** by feeding scripted input. `fixed(n)` returns a `pick` function that always picks `n`, so the outcome is known:

```go
package main

import (
	"strings"
	"testing"
)

// fixed returns a pick function that always chooses n.
func fixed(n int) func(int) int { return func(int) int { return n } }

func play(t *testing.T, secret int, input string) string {
	t.Helper()
	var out strings.Builder
	if err := run(strings.NewReader(input), &out, fixed(secret)); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestWinOnMedium(t *testing.T) {
	out := play(t, 37, "2\n50\n25\n37\nn\n")
	for _, want := range []string{
		"Too high.",
		"Too low.",
		"Correct! You got it in 3 attempt(s). Score: 100",
		"You played 1 round(s), won 1, total score 100, best 100. Bye!",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q\n--- output ---\n%s", want, out)
		}
	}
}

func TestInvalidInputIsFree(t *testing.T) {
	out := play(t, 5, "9\neasy\nabc\n0\n51\n5\nn\n")
	for _, want := range []string{
		"Please type 1, 2, 3 or a level name.",
		`"abc" is not a whole number`,
		"Pick a number between 1 and 50.",
		"Correct! You got it in 1 attempt(s)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestLoseThenPlayAgainThenQuit(t *testing.T) {
	input := "1\n" + strings.Repeat("1\n", 10) + "y\n3\nq\n"
	out := play(t, 50, input)
	for _, want := range []string{
		"Out of attempts! The number was 50.",
		"You played 2 round(s), won 0, total score 0, best 0. Bye!",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestEndOfInputQuitsCleanly(t *testing.T) {
	out := play(t, 10, "1\n")
	if !strings.Contains(out, "Bye!") {
		t.Errorf("expected goodbye message, got:\n%s", out)
	}
}

func TestRepeatedGuessWarning(t *testing.T) {
	out := play(t, 30, "2\n10\n10\n30\nn\n")
	if !strings.Contains(out, "You already tried that one!") {
		t.Error("missing repeated-guess warning")
	}
}
```

```bash
go vet ./... && go test -cover ./...
```

```text
ok  	example.com/guess/cmd/guess	0.003s	coverage: 83.1% of statements
ok  	example.com/guess/game	0.003s	coverage: 89.2% of statements
```

### Edge cases handled

| Case | Behaviour |
| --- | --- |
| level `9`, `expert` or empty | "Please type 1, 2, 3 or a level name." and ask again |
| guess `abc`, `3.5` or empty | "is not a whole number", no attempt used |
| guess `0`, `-4`, `101` on medium | "Pick a number between 1 and 100.", no attempt used |
| guess with spaces `"  42 "` | trimmed, accepted |
| same guess twice | warning, attempt used |
| `Q`, `quit` at any prompt | summary and exit |
| input ends (Ctrl+D, or a pipe runs out) | summary and exit, no infinite loop |
| "Play again?" answered `Yes`, `y`, `yeah` | starts with `y`: plays again; anything else stops |

### Stretch goals

1. Add a `custom` level where the player enters the range and the number of attempts. Compute a fair number of attempts with `bits.Len(uint(max))`.
2. Save the best score per level to a JSON file (reuse ideas from Project 1).
3. Add a `-seed` flag that makes the game repeatable: `rand.New(rand.NewPCG(seed, seed))`.
4. Show "warmer"/"colder" compared to the previous guess.
5. Reverse the game: **you** pick the number and the computer guesses with binary search.

---

## Project 3: Word counter

### Spec

A clone of the Unix `wc` tool.

```text
wc [-l] [-w] [-m] [-c] [file ...]
```

| Requirement | Detail |
| --- | --- |
| Columns | `-l` lines, `-w` words, `-m` characters, `-c` bytes. With no flags: lines, words, bytes |
| Column order | always lines, words, chars, bytes, whatever order the flags were given in |
| Inputs | files given as arguments; no arguments or a `-` argument means standard input |
| Several files | one line per file, then a `total` line |
| Definitions | a **line** is a `\n` character (so a last line without `\n` is not counted, like `wc`); a **word** is a maximal run of non-space characters (`unicode.IsSpace`); a **character** is a rune |
| Memory | streams the input: a 10 GB file must not be loaded into memory |
| Errors | a missing or unreadable file prints `wc: <error>` on stderr, the other files are still counted, exit code `1`; bad flags exit with `2` |
| Tests | every counting rule, Unicode, invalid UTF-8, read errors and the command line |

### What you will practise

| Skill | Where | Topic |
| --- | --- | --- |
| `io.Reader`, `bufio.Reader.ReadRune` | `Count` | [13.interfaces](../13.interfaces/README.md) |
| runes vs bytes, UTF-8, `unicode` | `Count` | [04.strings-runes-bytes](../04.strings-runes-bytes/README.md) |
| a small state machine (`inWord`) | `Count` | [06.control-flow](../06.control-flow/README.md) |
| value methods on structs | `Counts.Add` | [12.methods](../12.methods/README.md) |
| `flag` with boolean flags | `run` | [05.input-and-output](../05.input-and-output/README.md) |
| files, `defer f.Close()` | `countFile` | [07.functions](../07.functions/README.md) |
| exit codes, stderr | `run` | [14.errors](../14.errors/README.md) |
| `testing/iotest` for tricky readers | `count_test.go` | [16](../16.testing-basics/README.md) |

### Milestone 1: set up

```bash
mkdir wc && cd wc
go mod init example.com/wc
mkdir -p count cmd/wc
```

```text
wc/
├── go.mod
├── count/
│   ├── count.go         counting logic, works on any io.Reader
│   └── count_test.go
└── cmd/wc/
    ├── main.go          flags, files, output format
    └── main_test.go
```

### Milestone 2: counting

The counter reads **one rune at a time** through a `bufio.Reader`. `bufio` reads the underlying file in big chunks (4 KB by default), so this is fast even though the loop handles one character at a time, and memory use stays constant.

Counting words is a tiny **state machine** with one boolean: are we inside a word? A word starts whenever we see a non-space character while **not** inside a word.

```text
input:    "  hi  there\n"
inWord:    F F T T F F T T T T T F
words:         1         2
```

`count/count.go`:

```go
// Package count counts lines, words, characters and bytes in a stream.
package count

import (
	"bufio"
	"errors"
	"io"
	"unicode"
)

// Counts holds the results for one input.
type Counts struct {
	Lines int64 // number of '\n' characters, like wc
	Words int64 // runs of non-space characters
	Chars int64 // runes (characters); each invalid UTF-8 byte counts as one
	Bytes int64
}

// Add returns the sum of c and o. Used for the "total" line.
func (c Counts) Add(o Counts) Counts {
	return Counts{
		Lines: c.Lines + o.Lines,
		Words: c.Words + o.Words,
		Chars: c.Chars + o.Chars,
		Bytes: c.Bytes + o.Bytes,
	}
}

// Count reads r to the end and counts it. It streams the input, so it uses
// little memory even for huge files.
func Count(r io.Reader) (Counts, error) {
	var c Counts
	br := bufio.NewReader(r)
	inWord := false

	for {
		ch, size, err := br.ReadRune()
		if errors.Is(err, io.EOF) {
			return c, nil
		}
		if err != nil {
			return c, err
		}

		c.Bytes += int64(size)
		c.Chars++
		if ch == '\n' {
			c.Lines++
		}

		if unicode.IsSpace(ch) {
			inWord = false
		} else if !inWord {
			inWord = true // a new word starts here
			c.Words++
		}
	}
}
```

Details worth understanding:

- `ReadRune` returns the rune **and its size in bytes**. Adding `size` to `Bytes` gives the exact byte count, while `Chars++` counts characters. For `"héllo 世界\n"` that is 9 characters but 14 bytes (`é` is 2 bytes, each Chinese character is 3).
- For **invalid UTF-8**, `ReadRune` returns `unicode.ReplacementChar` with size 1. So each bad byte counts as one character and one byte, and the program never crashes on binary files.
- `unicode.IsSpace` knows about Unicode spaces too (non-breaking space `U+00A0`, ideographic space `U+3000`), not just `' '`, `\t` and `\n`.
- `\r` is a space character, so Windows line endings (`\r\n`) do not create extra words.
- On a read error, `Count` returns the **partial** counts together with the error. The caller decides what to do with them.

### Milestone 3: the command

`cmd/wc/main.go`:

```go
// Command wc counts lines, words, characters and bytes, like the Unix tool.
//
// Usage:
//
//	wc [-l] [-w] [-m] [-c] [file ...]
//
// With no flags it prints lines, words and bytes. With no files, or when a
// file is "-", it reads standard input.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/wc/count"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// options says which columns to print.
type options struct {
	lines, words, chars, bytes bool
}

// run is the whole program; it returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("wc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opt options
	fs.BoolVar(&opt.lines, "l", false, "print the line count")
	fs.BoolVar(&opt.words, "w", false, "print the word count")
	fs.BoolVar(&opt.chars, "m", false, "print the character count")
	fs.BoolVar(&opt.bytes, "c", false, "print the byte count")
	if err := fs.Parse(args); err != nil {
		return 2 // flag already printed the error and usage
	}
	if !opt.lines && !opt.words && !opt.chars && !opt.bytes {
		opt.lines, opt.words, opt.bytes = true, true, true // the default
	}

	files := fs.Args()
	if len(files) == 0 {
		files = []string{"-"}
	}

	exit := 0
	var total count.Counts
	for _, name := range files {
		c, err := countFile(name, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "wc: %v\n", err)
			exit = 1 // remember the failure, keep going with the other files
			continue
		}
		total = total.Add(c)
		printCounts(stdout, c, opt, displayName(name, len(fs.Args())))
	}
	if len(files) > 1 {
		printCounts(stdout, total, opt, "total")
	}
	return exit
}

// countFile counts one file; "-" means standard input.
func countFile(name string, stdin io.Reader) (count.Counts, error) {
	if name == "-" {
		return count.Count(stdin)
	}
	f, err := os.Open(name)
	if err != nil {
		return count.Counts{}, err // already contains the file name
	}
	defer f.Close() // read-only, so the Close error does not matter

	return count.Count(f) // read errors from *os.File already name the file
}

// displayName hides "-" when stdin is the only input, like wc does.
func displayName(name string, nargs int) string {
	if name == "-" && nargs == 0 {
		return ""
	}
	return name
}

// printCounts prints the selected columns, each 8 characters wide, in the
// fixed order lines, words, chars, bytes.
func printCounts(w io.Writer, c count.Counts, opt options, name string) {
	cols := []struct {
		on bool
		n  int64
	}{
		{opt.lines, c.Lines},
		{opt.words, c.Words},
		{opt.chars, c.Chars},
		{opt.bytes, c.Bytes},
	}
	for _, col := range cols {
		if col.on {
			fmt.Fprintf(w, "%8d", col.n)
		}
	}
	if name != "" {
		fmt.Fprintf(w, " %s", name)
	}
	fmt.Fprintln(w)
}
```

Walkthrough:

1. **`run` returns an exit code** instead of an error, because `wc` can partly succeed: it prints counts for good files **and** reports bad ones, then exits with `1`.
2. **The flag set writes to `stderr`**, so `flag` prints its own helpful error and usage text. `-h` works for free.
3. **Defaults are applied after parsing**: if no column flag was given, turn on lines, words and bytes.
4. **`-` means standard input**, the Unix convention. `displayName` hides the name when stdin is the only input, like the real `wc`.
5. **The column table** in `printCounts` keeps the order fixed (lines, words, chars, bytes) no matter how the user ordered the flags.
6. **`defer f.Close()`** without checking the error is fine for files opened only for reading (see [14.errors](../14.errors/README.md#18-errors-from-deferred-close)).

### Milestone 4: try it

```bash
go build -o wc ./cmd/wc
printf 'hello world\nGo is fun\n' > a.txt
printf 'héllo 世界\n' > b.txt
```

```text
$ ./wc a.txt
       2       5      22 a.txt

$ ./wc a.txt b.txt
       2       5      22 a.txt
       1       2      14 b.txt
       3       7      36 total

$ ./wc -l -m b.txt
       1       9 b.txt

$ ./wc -c -m b.txt
       9      14 b.txt

$ printf 'one two three' | ./wc
       0       3      13

$ printf 'x\n' | ./wc - a.txt
       1       1       2 -
       2       5      22 a.txt
       3       6      24 total

$ ./wc a.txt nope.txt; echo "exit=$?"
       2       5      22 a.txt
wc: open nope.txt: no such file or directory
       2       5      22 total
exit=1

$ ./wc -x; echo "exit=$?"
flag provided but not defined: -x
Usage of wc:
  -c	print the byte count
  -l	print the line count
  -m	print the character count
  -w	print the word count
exit=2

$ ./wc .
wc: read .: is a directory
```

**Comparing with the system `wc`:** column widths differ between systems, and the system tool's word and character counts for non-ASCII text depend on your **locale**. In the `C` locale, GNU `wc` treats every byte as a character, so `wc -m b.txt` prints 14 there. Our version always decodes UTF-8.

### Milestone 5: tests

`count/count_test.go`. Look at the edge cases in the table, and at the two readers from `testing/iotest`:

- `iotest.OneByteReader` returns one byte per `Read`, which splits every multi-byte character across calls. `bufio.Reader` must reassemble them correctly.
- `iotest.ErrReader` returns an error, to test the error path.

```go
package count

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Counts
	}{
		{"empty", "", Counts{0, 0, 0, 0}},
		{"one word no newline", "hello", Counts{0, 1, 5, 5}},
		{"one line", "hello world\n", Counts{1, 2, 12, 12}},
		{"last line without newline", "a\nb\nc", Counts{2, 3, 5, 5}},
		{"only newlines", "\n\n\n", Counts{3, 0, 3, 3}},
		{"only spaces", "   \t  ", Counts{0, 0, 6, 6}},
		{"extra spaces", "  lots   of   space  \n", Counts{1, 3, 22, 22}},
		{"tabs and newlines", "a\tb\nc", Counts{1, 3, 5, 5}},
		{"windows line endings", "a\r\nb\r\n", Counts{2, 2, 6, 6}},
		{"unicode", "héllo 世界\n", Counts{1, 2, 9, 14}},
		{"unicode spaces", "a b　c", Counts{0, 3, 5, 8}},
		{"invalid utf-8", "a\xffb", Counts{0, 1, 3, 3}},
		{"punctuation is part of words", "don't-stop, ok?", Counts{0, 2, 15, 15}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Count(strings.NewReader(tc.in))
			if err != nil {
				t.Fatalf("Count(%q) error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("Count(%q) = %+v; want %+v", tc.in, got, tc.want)
			}
		})
	}
}

// A big input crosses many internal buffer boundaries; words must not be
// split or double-counted at the edges.
func TestCountLargeInput(t *testing.T) {
	line := "the quick brown fox jumps over the lazy dog\n" // 9 words, 44 bytes
	in := strings.Repeat(line, 10_000)
	got, err := Count(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := Counts{Lines: 10_000, Words: 90_000, Chars: 440_000, Bytes: 440_000}
	if got != want {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

// iotest.OneByteReader returns one byte per Read call: the worst case for
// multi-byte characters.
func TestCountOneByteReads(t *testing.T) {
	got, err := Count(iotest.OneByteReader(strings.NewReader("héllo 世界\n")))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Counts{1, 2, 9, 14}); got != want {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

func TestCountReadError(t *testing.T) {
	boom := errors.New("boom")
	r := io.MultiReader(strings.NewReader("one two "), iotest.ErrReader(boom))
	got, err := Count(r)
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v; want boom", err)
	}
	if got.Words != 2 {
		t.Errorf("partial Words = %d; want 2", got.Words)
	}
}

func TestAdd(t *testing.T) {
	a := Counts{1, 2, 3, 4}
	b := Counts{10, 20, 30, 40}
	if got, want := a.Add(b), (Counts{11, 22, 33, 44}); got != want {
		t.Errorf("Add = %+v; want %+v", got, want)
	}
}
```

`cmd/wc/main_test.go` runs the whole program with temp files:

```go
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile creates a file in a temp dir and returns its path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func wc(t *testing.T, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut strings.Builder
	code = run(args, strings.NewReader(stdin), &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestRun(t *testing.T) {
	a := writeFile(t, "a.txt", "hello world\nGo is fun\n")
	b := writeFile(t, "b.txt", "héllo 世界\n")

	tests := []struct {
		name  string
		stdin string
		args  []string
		want  string
	}{
		{"stdin default columns", "one two three", nil,
			"       0       3      13\n"},
		{"one file", "", []string{a},
			"       2       5      22 " + a + "\n"},
		{"lines only", "", []string{"-l", a},
			"       2 " + a + "\n"},
		{"chars vs bytes", "", []string{"-m", "-c", b},
			"       9      14 " + b + "\n"},
		{"flag order does not change column order", "", []string{"-c", "-l", b},
			"       1      14 " + b + "\n"},
		{"two files and total", "", []string{"-w", a, b},
			"       5 " + a + "\n       2 " + b + "\n       7 total\n"},
		{"dash means stdin", "x y\n", []string{"-w", "-", a},
			"       2 -\n       5 " + a + "\n       7 total\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, errOut, code := wc(t, tc.stdin, tc.args...)
			if code != 0 || errOut != "" {
				t.Fatalf("exit %d, stderr %q", code, errOut)
			}
			if got != tc.want {
				t.Errorf("stdout =\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}

func TestMissingFileContinues(t *testing.T) {
	a := writeFile(t, "a.txt", "one two\n")
	missing := filepath.Join(t.TempDir(), "nope.txt")

	out, errOut, code := wc(t, "", "-w", a, missing)
	if code != 1 {
		t.Errorf("exit code = %d; want 1", code)
	}
	if !strings.Contains(errOut, "nope.txt") {
		t.Errorf("stderr %q should mention the missing file", errOut)
	}
	if want := "       2 " + a + "\n       2 total\n"; out != want {
		t.Errorf("stdout = %q; want %q", out, want)
	}
}

func TestBadFlag(t *testing.T) {
	_, errOut, code := wc(t, "", "-x")
	if code != 2 {
		t.Errorf("exit code = %d; want 2", code)
	}
	if !strings.Contains(errOut, "flag provided but not defined: -x") {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestDirectory(t *testing.T) {
	_, errOut, code := wc(t, "", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "is a directory") {
		t.Errorf("code %d, stderr %q; want 1 and 'is a directory'", code, errOut)
	}
}
```

```bash
go vet ./... && go test -cover ./...
```

```text
ok  	example.com/wc/cmd/wc	0.008s	coverage: 98.0% of statements
ok  	example.com/wc/count	0.008s	coverage: 100.0% of statements
```

### Edge cases handled

| Case | Result |
| --- | --- |
| empty input | `0 0 0` |
| last line without `\n` | not counted as a line (same as `wc`) |
| only spaces or only newlines | 0 words |
| tabs, `\r\n`, Unicode spaces | all separate words correctly |
| multi-byte characters | `-m` counts characters, `-c` counts bytes |
| invalid UTF-8 / binary files | every bad byte counts as one character, no crash |
| huge files | streamed, constant memory |
| missing file among others | error on stderr, other files and total still printed, exit 1 |
| a directory | `read .: is a directory`, exit 1 |
| unknown flag | flag's own message and usage, exit 2 |

### Stretch goals

1. Add `-L`: the length of the longest line in characters.
2. Make the column width adapt to the largest number, like GNU `wc` does.
3. Count several files **concurrently** with goroutines and print results in the original order (after [02.advanced](../../02.advanced/README.md) concurrency topics).
4. Add a `-top N` flag that prints the N most frequent words, using a `map[string]int` and `slices.SortFunc`.
5. Benchmark `Count` with `func BenchmarkCount(b *testing.B)` and `b.Loop()` (Go 1.24+), then try reading bytes with `bufio.Scanner` and `bufio.ScanWords` and compare.

---

## Summary

- Keep **logic** in its own package with no input or output, and keep `main` tiny. A `run` function that receives arguments, readers, writers, the clock and randomness as parameters makes the whole program testable.
- Use sentinel errors and wrapping for errors that the program reacts to (`ErrNotFound`, `errUsage`, `errQuit`).
- Validate every input and decide explicitly what happens on bad input: ask again, skip, or exit with a clear message and code.
- Test the rules with table tests, and test the program end to end through `run`.

## You are ready to move on when

- [ ] You have built all three projects and their tests pass.
- [ ] You can explain why each project separates a logic package from `cmd/`.
- [ ] You have finished at least two stretch goals in total.
- [ ] You can start a new small CLI tool from an empty folder without looking at these notes.

---

[← 16.testing-basics](../16.testing-basics/README.md) | [↑ 01.basics](../README.md)
