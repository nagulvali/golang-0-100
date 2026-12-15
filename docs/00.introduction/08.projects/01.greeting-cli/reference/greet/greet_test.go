package greet

import (
	"errors"
	"slices"
	"testing"
)

func TestGreeting(t *testing.T) {
	tests := []struct {
		name      string
		lang, who string
		want      string
		wantErrIs error
	}{
		{"english", "en", "Gopher", "Hello, Gopher!", nil},
		{"spanish", "es", "Ana", "¡Hola, Ana!", nil},
		{"hindi", "hi", "Vali", "नमस्ते, Vali!", nil},
		{"upper-case code", "FR", "Zoé", "Bonjour, Zoé !", nil},
		{"code with spaces", "  de ", "Max", "Hallo, Max!", nil},
		{"empty name", "en", "", "Hello, world!", nil},
		{"blank name", "en", "   ", "Hello, world!", nil},
		{"name is trimmed", "en", "  Ada  ", "Hello, Ada!", nil},
		{"percent in name is kept", "en", "100%", "Hello, 100%!", nil},
		{"unknown language", "xx", "Ada", "", ErrUnknownLanguage},
		{"empty language", "", "Ada", "", ErrUnknownLanguage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Greeting(tt.lang, tt.who)
			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Greeting(%q, %q) error = %v, want errors.Is(%v)", tt.lang, tt.who, err, tt.wantErrIs)
			}
			if got != tt.want {
				t.Errorf("Greeting(%q, %q) = %q, want %q", tt.lang, tt.who, got, tt.want)
			}
		})
	}
}

func TestLanguagesSorted(t *testing.T) {
	langs := Languages()
	if !slices.IsSorted(langs) {
		t.Errorf("Languages() = %v, want sorted", langs)
	}
	if !slices.Contains(langs, "en") {
		t.Errorf("Languages() = %v, want it to contain en", langs)
	}
}
