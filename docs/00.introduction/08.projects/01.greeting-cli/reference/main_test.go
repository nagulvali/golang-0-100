package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOut    string // exact stdout
		wantErrSub string // substring of stderr ("" = stderr must be empty)
	}{
		{"default", nil, 0, "Hello, world!\n", ""},
		{"name", []string{"Gopher"}, 0, "Hello, Gopher!\n", ""},
		{"name with several words", []string{"Ada", "Lovelace"}, 0, "Hello, Ada Lovelace!\n", ""},
		{"language", []string{"-lang", "es", "Ana"}, 0, "¡Hola, Ana!\n", ""},
		{"language with =", []string{"-lang=de", "Max"}, 0, "Hallo, Max!\n", ""},
		{"times", []string{"-times", "3", "Go"}, 0, strings.Repeat("Hello, Go!\n", 3), ""},
		{"shout", []string{"-shout", "go"}, 0, "HELLO, GO!\n", ""},
		{"shout false", []string{"-shout=false", "go"}, 0, "Hello, go!\n", ""},
		{"list", []string{"-list"}, 0, "de\nen\nes\nfr\nhi\nja\n", ""},
		{"flags after the name are not flags", []string{"Ada", "-shout"}, 0, "Hello, Ada -shout!\n", ""},
		{"unknown language", []string{"-lang", "xx"}, 2, "", "unknown language"},
		{"times zero", []string{"-times", "0"}, 2, "", "-times must be between 1 and 100"},
		{"times too large", []string{"-times", "1000"}, 2, "", "-times must be between 1 and 100"},
		{"times not a number", []string{"-times", "many"}, 2, "", "invalid value"},
		{"unknown flag", []string{"-nope"}, 2, "", "flag provided but not defined: -nope"},
		{"help", []string{"-h"}, 0, "", "Usage: greeting"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(tt.args, &out, &errOut)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", code, tt.wantCode, errOut.String())
			}
			if out.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), tt.wantOut)
			}
			if tt.wantErrSub == "" && errOut.Len() > 0 {
				t.Errorf("stderr = %q, want empty", errOut.String())
			}
			if !strings.Contains(errOut.String(), tt.wantErrSub) {
				t.Errorf("stderr = %q, want it to contain %q", errOut.String(), tt.wantErrSub)
			}
		})
	}
}
