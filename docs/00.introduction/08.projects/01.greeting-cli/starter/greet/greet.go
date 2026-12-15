// Package greet builds greetings in several languages.
package greet

import "errors"

// ErrUnknownLanguage is returned (wrapped) when a language code is not supported.
var ErrUnknownLanguage = errors.New("unknown language")

// Languages returns the supported language codes in alphabetical order.
func Languages() []string {
	// TODO (milestone 1): return the codes of your templates, sorted.
	return nil
}

// Greeting returns a greeting for name in the language with the given code.
// See the project README for the exact rules.
func Greeting(lang, name string) (string, error) {
	// TODO (milestone 1): look the language up, default the name to "world",
	// and wrap ErrUnknownLanguage with %w for unsupported codes.
	return "", errors.New("not implemented")
}
