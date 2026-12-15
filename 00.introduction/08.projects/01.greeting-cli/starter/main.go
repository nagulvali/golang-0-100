// Command greeting prints a greeting, in a chosen language, one or more times.
package main

import (
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the whole program, with its inputs and outputs passed in, so tests
// can call it without starting a process. It returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	// TODO (milestone 2): parse flags with a flag.FlagSet, call greet.Greeting,
	// print the result and return the right exit code.
	return 1
}
