package chomp_test

import (
	"testing"

	"github.com/purpleclay/chomp"
)

func TestCrlf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "CRLF",
			input: "\r\nこんにちは",
			rem:   "こんにちは",
			ext:   "\r\n",
		},
		{
			name:  "CRLFOnly",
			input: "\r\n",
			rem:   "",
			ext:   "\r\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Crlf().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestCrlfRejectsBareLineEndings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "BareLF", input: "\nHello"},
		{name: "BareCR", input: "\rHello"},
		{name: "NoLineEnding", input: "Hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Crlf().Run(tt.input)

			requireError(t, err)
			assertEqual(t, tt.input, rem)
			assertEqual(t, "", ext)
		})
	}
}

func TestLineEnding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "LF",
			input: "\nHello",
			rem:   "Hello",
			ext:   "\n",
		},
		{
			name:  "CRLF",
			input: "\r\nこんにちは",
			rem:   "こんにちは",
			ext:   "\r\n",
		},
		{
			name:  "LFOnly",
			input: "\n",
			rem:   "",
			ext:   "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.LineEnding().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestLineEndingRejectsBareCR(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.LineEnding().Run("\rHello")

	requireError(t, err)
	assertEqual(t, "\rHello", rem)
	assertEqual(t, "", ext)
}

func TestEol(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name: "LF",
			input: `Hello, World!
It's a great day`,
			rem: "It's a great day",
			ext: "Hello, World!",
		},
		{
			name:  "NoLF",
			input: "こんにちは、おはよう",
			rem:   "",
			ext:   "こんにちは、おはよう",
		},
		{
			name:  "MalformedUTF8BeforeCRLF",
			input: "caf\xe9\r\nnext",
			rem:   "next",
			ext:   "caf\xe9",
		},
		{
			name:  "MalformedUTF8AtEnd",
			input: "caf\xe9",
			rem:   "",
			ext:   "caf\xe9",
		},
		{
			name: "EmptyLineBeforeLF",
			input: `
こんにちは、おはよう`,
			rem: "こんにちは、おはよう",
			ext: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Eol().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}
