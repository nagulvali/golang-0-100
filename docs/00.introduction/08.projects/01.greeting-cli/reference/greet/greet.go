// Package greet builds greetings in several languages.
package greet

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ErrUnknownLanguage is returned (wrapped) when a language code is not supported.
var ErrUnknownLanguage = errors.New("unknown language")

// templates maps a language code to a greeting template with one %s verb.
var templates = map[string]string{
	"en": "Hello, %s!",
	"es": "¡Hola, %s!",
	"fr": "Bonjour, %s !",
	"de": "Hallo, %s!",
	"hi": "नमस्ते, %s!",
	"ja": "こんにちは、%sさん！",
}

// Languages returns the supported language codes in alphabetical order.
func Languages() []string {
	return slices.Sorted(maps.Keys(templates))
}

// Greeting returns a greeting for name in the language with the given code.
// The code is case-insensitive. An empty name (or only spaces) greets "world".
// It returns an error wrapping ErrUnknownLanguage for unsupported codes.
func Greeting(lang, name string) (string, error) {
	tmpl, ok := templates[strings.ToLower(strings.TrimSpace(lang))]
	if !ok {
		return "", fmt.Errorf("%w: %q (supported: %s)", ErrUnknownLanguage, lang, strings.Join(Languages(), ", "))
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return fmt.Sprintf(tmpl, name), nil
}
