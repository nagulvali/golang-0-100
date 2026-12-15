// Command greeting prints a greeting, in a chosen language, one or more times.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"example.com/greeting/greet"
)

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // the program ran but failed
	exitUsage = 2 // the command line was wrong
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the whole program, with its inputs and outputs passed in, so tests
// can call it without starting a process. It returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("greeting", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: greeting [flags] [name...]")
		fmt.Fprintln(stderr, "Prints a greeting for name (default \"world\").")
		fmt.Fprintln(stderr, "\nFlags:")
		fs.PrintDefaults()
	}
	lang := fs.String("lang", "en", "language code (see -list)")
	times := fs.Int("times", 1, "how many times to print the greeting")
	shout := fs.Bool("shout", false, "print in capital letters")
	list := fs.Bool("list", false, "list supported languages and exit")
	version := fs.Bool("version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) { // -h or -help
			return exitOK
		}
		return exitUsage // flag already printed the message
	}

	if *version {
		fmt.Fprintln(stdout, buildVersion())
		return exitOK
	}
	if *list {
		fmt.Fprintln(stdout, strings.Join(greet.Languages(), "\n"))
		return exitOK
	}
	if *times < 1 || *times > 100 {
		fmt.Fprintf(stderr, "greeting: -times must be between 1 and 100, got %d\n", *times)
		return exitUsage
	}

	name := strings.Join(fs.Args(), " ") // "greeting Ada Lovelace" greets "Ada Lovelace"
	msg, err := greet.Greeting(*lang, name)
	if err != nil {
		fmt.Fprintf(stderr, "greeting: %v\n", err)
		if errors.Is(err, greet.ErrUnknownLanguage) {
			return exitUsage
		}
		return exitError
	}
	if *shout {
		msg = strings.ToUpper(msg)
	}
	for range *times {
		fmt.Fprintln(stdout, msg)
	}
	return exitOK
}

// buildVersion returns the module version stamped into the binary by Go.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return "greeting " + info.Main.Version
	}
	return "greeting (unknown version)"
}
