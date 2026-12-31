// Package fuzz holds the fuzz targets. ClusterFuzzLite can't build targets that
// share a directory with another package, so they live apart from chomp's tests.
package fuzz

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/purpleclay/chomp"
)

// combinators maps names, used to report a failure, to the combinators that a
// target runs against each input.
type combinators map[string]chomp.Combinator[string]

// assertContract checks every combinator against the combinator contract. The
// text extracted by an exact combinator must be the text it consumed, while a
// transforming combinator is documented as changing or discarding some of it.
// Runes can only be split legitimately if the pattern, or input, is malformed.
func assertContract(t *testing.T, input, pattern string, exact, transforming combinators) {
	t.Helper()

	check := func(name string, c chomp.Combinator[string]) (consumed, ext string) {
		start := chomp.NewState(input)
		rem, ext, err := c(start)
		if err != nil {
			if rem != start || ext != "" {
				t.Fatalf("%s: failed at offset %d with %q, instead of returning its input: pattern=%q input=%q",
					name, rem.Pos(), ext, pattern, input)
			}
			if msg := chomp.Finalize(err).Error(); strings.Contains(msg, "\n") {
				t.Fatalf("%s: error %q spans multiple lines: pattern=%q input=%q", name, msg, pattern, input)
			}
			return "", ""
		}

		if rem.Pos() < 0 || rem.Pos() > len(input) {
			t.Fatalf("%s: offset %d is outside of the input: pattern=%q input=%q", name, rem.Pos(), pattern, input)
		}

		consumed = input[:rem.Pos()]
		if utf8.ValidString(pattern) && utf8.ValidString(input) && !utf8.ValidString(consumed) {
			t.Fatalf("%s: split a rune at offset %d: pattern=%q input=%q", name, rem.Pos(), pattern, input)
		}
		return consumed, ext
	}

	for name, c := range exact {
		if consumed, ext := check(name, c); ext != consumed {
			t.Fatalf("%s: extracted %q but consumed %q: pattern=%q input=%q", name, ext, consumed, pattern, input)
		}
	}
	for name, c := range transforming {
		check(name, c)
	}
}

// inputs are the seeds shared by every target.
var inputs = []string{
	"",
	"Hello, World!",
	"abc123",
	"0b01 0x1F 0o17",
	" \t\r\n",
	"\r",
	"\n",
	"a\rb",
	"a\nb",
	"a\r\nb",
	`"a"`,
	"'a'",
	"[a](b)<c>",
	`a\nb`,
	"γειά",
	"٤٢",
	"\u212a", // Kelvin sign, folds to k
	"\u017f", // long s, folds to s
	"\ufffd", // a genuine replacement character
	"\xff",   // malformed, decodes as a replacement character
	"\xff!x", // malformed, followed by text
	"\xff!!!!",
	"a\xe2\x82",      // truncated in the middle of a rune
	"a\xe2\x82\nb",   // truncated before a line ending
	"\xed\xa0\x80\n", // surrogate half
}

func FuzzInput(f *testing.F) {
	for _, input := range inputs {
		f.Add(input)
	}

	exact := combinators{
		"Alpha":           chomp.Alpha(),
		"Alpha0":          chomp.Alpha0(),
		"Alphanumeric":    chomp.Alphanumeric(),
		"Alphanumeric0":   chomp.Alphanumeric0(),
		"AnyAlphanumeric": chomp.AnyAlphanumeric(),
		"AnyBinaryDigit":  chomp.AnyBinaryDigit(),
		"AnyChar":         chomp.AnyChar(),
		"AnyDigit":        chomp.AnyDigit(),
		"AnyHexDigit":     chomp.AnyHexDigit(),
		"AnyLetter":       chomp.AnyLetter(),
		"AnyOctalDigit":   chomp.AnyOctalDigit(),
		"BinaryDigit":     chomp.BinaryDigit(),
		"BinaryDigit0":    chomp.BinaryDigit0(),
		"Crlf":            chomp.Crlf(),
		"Digit":           chomp.Digit(),
		"Digit0":          chomp.Digit0(),
		"Eof":             chomp.Eof(),
		"HexDigit":        chomp.HexDigit(),
		"HexDigit0":       chomp.HexDigit0(),
		"LineEnding":      chomp.LineEnding(),
		"Multispace":      chomp.Multispace(),
		"Multispace0":     chomp.Multispace0(),
		"Newline":         chomp.Newline(),
		"NotLineEnding":   chomp.NotLineEnding(),
		"OctalDigit":      chomp.OctalDigit(),
		"OctalDigit0":     chomp.OctalDigit0(),
		"Rest":            chomp.Rest(),
		"Satisfy":         chomp.Satisfy(unicode.IsLetter),
		"Space":           chomp.Space(),
		"Space0":          chomp.Space0(),
		"Tab":             chomp.Tab(),
		"While":           chomp.While(chomp.IsLetter),
		"WhileNot":        chomp.WhileNot(chomp.IsLetter),
	}
	transforming := combinators{
		"BracketAngled": chomp.BracketAngled(),
		"BracketSquare": chomp.BracketSquare(),
		"Eol":           chomp.Eol(),
		"Parentheses":   chomp.Parentheses(),
		"QuoteDouble":   chomp.QuoteDouble(),
		"QuoteSingle":   chomp.QuoteSingle(),
		"QuotedString":  chomp.QuotedString(),
	}

	f.Fuzz(func(t *testing.T, input string) {
		assertContract(t, input, "", exact, transforming)
	})
}

func FuzzPattern(f *testing.F) {
	for _, input := range inputs {
		for _, pattern := range []string{"", "a", ", ", `\`, "K", "ά", "\ufffd", "\xff", "\xe2"} {
			f.Add(pattern, input)
		}
	}

	f.Fuzz(func(t *testing.T, pattern, input string) {
		r, _ := utf8.DecodeRuneInString(pattern)

		assertContract(t, input, pattern, combinators{
			"Char":       chomp.Char(r),
			"IsA":        chomp.IsA(pattern),
			"IsNot":      chomp.IsNot(pattern),
			"NoneOf":     chomp.NoneOf(pattern),
			"OneOf":      chomp.OneOf(pattern),
			"Tag":        chomp.Tag(pattern),
			"TagNoCase":  chomp.TagNoCase(pattern),
			"TakeUntil1": chomp.TakeUntil1(pattern),
			"Until":      chomp.Until(pattern),
		}, nil)
	})
}

// referenceEscaped is an independent reimplementation of Escaped and
// EscapedTransform, where letters are normal and any character can be escaped.
// The contract alone misses an escape that skips too much of the input.
func referenceEscaped(input string, escape rune) (consumed, transformed string) {
	var out strings.Builder
	pos := 0
	for pos < len(input) {
		start := pos
		r, size := utf8.DecodeRuneInString(input[pos:])
		if !unicode.IsLetter(r) {
			if r != escape || pos+size == len(input) {
				break
			}
			start += size
			_, size = utf8.DecodeRuneInString(input[start:])
		}
		pos = start + size
		out.WriteString(input[start:pos])
	}
	return input[:pos], out.String()
}

func FuzzEscaped(f *testing.F) {
	for _, input := range inputs {
		for _, escape := range []string{`\`, "!", "a", "ά", "\ufffd"} {
			f.Add(escape, input)
		}
	}

	f.Fuzz(func(t *testing.T, escape, input string) {
		r, _ := utf8.DecodeRuneInString(escape)
		letters := chomp.While(chomp.IsLetter)
		consumed, transformed := referenceEscaped(input, r)

		for _, tt := range []struct {
			name string
			c    chomp.Combinator[string]
			want string
		}{
			{"Escaped", chomp.Escaped(letters, r, chomp.AnyChar()), consumed},
			{"EscapedTransform", chomp.EscapedTransform(letters, r, chomp.AnyChar()), transformed},
		} {
			rem, ext, err := tt.c.Run(input)
			if (err != nil) != (consumed == "") || rem != input[len(consumed):] || ext != tt.want {
				t.Fatalf("%s: got (%q, %q, %v), want (%q, %q): escape=%q input=%q",
					tt.name, rem, ext, err, input[len(consumed):], tt.want, r, input)
			}
		}
	})
}

// FuzzCount takes small counts, as ClusterFuzzLite reads an int from 8 raw bytes
// and would rarely pick one within the length of the input.
func FuzzCount(f *testing.F) {
	for _, input := range inputs {
		f.Add(input, int8(0), int8(0))
		f.Add(input, int8(1), int8(3))
		f.Add(input, int8(3), int8(1))
		f.Add(input, int8(-1), int8(-1))
	}

	f.Fuzz(func(t *testing.T, input string, x, y int8) {
		n, m := int(x), int(y)

		assertContract(t, input, "", combinators{
			"Take":       chomp.Take(n),
			"WhileN":     chomp.WhileN(chomp.IsLetter, n),
			"WhileNM":    chomp.WhileNM(chomp.IsLetter, n, m),
			"WhileNotN":  chomp.WhileNotN(chomp.IsLetter, n),
			"WhileNotNM": chomp.WhileNotNM(chomp.IsLetter, n, m),
		}, nil)
	})
}

// referenceTagNoCase is an independent rune-by-rune reimplementation of
// TagNoCase's matching logic, deferring the actual fold-equality check to
// strings.EqualFold (applied per rune) rather than chomp's own foldEqual.
// Used as the oracle for FuzzTagNoCase.
func referenceTagNoCase(tag, input string) (rem, ext string, failed bool) {
	pos, tagPos := 0, 0
	for tagPos < len(tag) {
		want, wantSize := utf8.DecodeRuneInString(tag[tagPos:])
		if pos >= len(input) || (want == utf8.RuneError && wantSize <= 1) {
			return "", "", true
		}

		got, size := utf8.DecodeRuneInString(input[pos:])
		if (got == utf8.RuneError && size <= 1) || !strings.EqualFold(string(got), string(want)) {
			return "", "", true
		}
		pos += size
		tagPos += wantSize
	}

	return input[pos:], input[:pos], false
}

func FuzzTagNoCase(f *testing.F) {
	f.Add("k", "Kelvin sign: Kelvin")
	f.Add("K", "Kelvin")
	f.Add("s", "long s: ſong")
	f.Add("ſ", "Song")
	f.Add("hello", "HELLO, World!")
	f.Add("γεια", "ΓΕΙΑ and good morning")
	f.Add("k", "")
	f.Add("hello", "hell")
	f.Add("�", "\xff")
	f.Add("�", "�x")
	f.Add("\xff", "�x")

	f.Fuzz(func(t *testing.T, tag, input string) {
		if tag == "" {
			t.Skip()
		}

		rem, ext, err := chomp.TagNoCase(tag).Run(input)
		wantRem, wantExt, wantFailed := referenceTagNoCase(tag, input)
		if wantFailed {
			wantRem = input
		}

		if (err != nil) != wantFailed || rem != wantRem || ext != wantExt {
			t.Fatalf("TagNoCase(%q) on %q: got (%q, %q, %v), want (%q, %q, failed=%t)",
				tag, input, rem, ext, err, wantRem, wantExt, wantFailed)
		}
	})
}

// assertNumber checks a number parser against strconv, and a regular expression
// describing the longest text it should consume.
func assertNumber[T comparable](
	t *testing.T,
	name, input string,
	pattern *regexp.Regexp,
	c chomp.Combinator[T],
	parse func(string) (T, error),
) {
	t.Helper()

	var want T
	consumed := pattern.FindString(input)
	failed := consumed == ""
	if !failed {
		var err error
		if want, err = parse(consumed); err != nil {
			var zero T
			consumed, want, failed = "", zero, true
		}
	}

	rem, ext, err := c.Run(input)
	if (err != nil) != failed || rem != input[len(consumed):] || ext != want {
		t.Fatalf("%s: got (%q, %v, %v), want (%q, %v, failed=%t): input=%q",
			name, rem, ext, err, input[len(consumed):], want, failed, input)
	}
}

func FuzzNumber(f *testing.F) {
	for _, input := range inputs {
		f.Add(input)
	}
	for _, input := range []string{
		"-42px", "+7", "007", "- 1", "1_000", "-1.5e-3", ".5", "5.", "1e+", "1e999", "NaN", "Inf",
		"9223372036854775808", "18446744073709551616",
		"0xFF", "0XfF", "0x", "0o17", "0O8", "0b101", "0B2", "0x10000000000000000",
	} {
		f.Add(input)
	}

	// base 0 has strconv work out the base from the prefix
	prefixed := func(s string) (uint64, error) { return strconv.ParseUint(s, 0, 64) }

	integer := regexp.MustCompile(`^[+-]?[0-9]+`)
	unsigned := regexp.MustCompile(`^[0-9]+`)
	float := regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?`)
	hex := regexp.MustCompile(`^0[xX][0-9a-fA-F]+`)
	octal := regexp.MustCompile(`^0[oO][0-7]+`)
	binary := regexp.MustCompile(`^0[bB][01]+`)

	f.Fuzz(func(t *testing.T, input string) {
		assertNumber(t, "Int", input, integer, chomp.Int(),
			func(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) })
		assertNumber(t, "Uint", input, unsigned, chomp.Uint(),
			func(s string) (uint64, error) { return strconv.ParseUint(s, 10, 64) })
		assertNumber(t, "Float", input, float, chomp.Float(),
			func(s string) (float64, error) { return strconv.ParseFloat(s, 64) })
		assertNumber(t, "HexUint", input, hex, chomp.HexUint(), prefixed)
		assertNumber(t, "OctUint", input, octal, chomp.OctUint(), prefixed)
		assertNumber(t, "BinUint", input, binary, chomp.BinUint(), prefixed)
	})
}

func FuzzQuotedString(f *testing.F) {
	for _, body := range []string{
		"", `a\"b`, `\uD83D\ude00`, `\uDEAD`, `\uFFFD`, `\q`, "\n", `" tail`,
		"\uFFFD", `\uFFFD\uDEAD`, `\\uFFFD\uDEAD`, `\uDEAD"\uFFFD`,
	} {
		f.Add(body)
	}

	replacement := regexp.MustCompile(`(?i)\\ufffd|\x{FFFD}`)
	f.Fuzz(func(t *testing.T, body string) {
		// JSON repairs malformed UTF-8 while chomp keeps the original bytes.
		if !utf8.ValidString(body) {
			return
		}
		input := `"` + body + `"`
		dec := json.NewDecoder(strings.NewReader(input))
		var want string
		jsonErr := dec.Decode(&want)
		rem, got, err := chomp.QuotedString().Run(input)
		if err != nil && (got != "" || rem != input) {
			t.Fatalf("failure consumed input: %q, %q", rem, got)
		}
		if jsonErr != nil {
			if err == nil {
				t.Fatalf("accepted invalid JSON: %v", jsonErr)
			}
			return
		}

		// JSON replaces each lone surrogate with U+FFFD. Count only explicit
		// replacements in the decoded prefix, ignoring escaped backslashes.
		if n := strings.Count(want, "\uFFFD"); n > 0 {
			raw := strings.ReplaceAll(input[:dec.InputOffset()], `\\`, "")
			if n > len(replacement.FindAllStringIndex(raw, -1)) {
				if err == nil {
					t.Fatalf("accepted a lone surrogate: %q", input)
				}
				return
			}
		}
		if err != nil || got != want || rem != input[dec.InputOffset():] {
			t.Fatalf("got (%q, %q, %v), want (%q, %q, nil)", rem, got, err, input[dec.InputOffset():], want)
		}
	})
}
