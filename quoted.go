package chomp

import (
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// QuotedString parses a double-quoted string with JSON escapes. It strips the
// quotes and decodes escapes, so its result can differ from the consumed text.
// Unpaired UTF-16 surrogates and raw control characters are errors. Unescaped
// bytes, including malformed UTF-8, are preserved.
//
//	chomp.QuotedString().Run(`"a\"b" rest`)
//	// (" rest", `a"b`, nil)
func QuotedString() Combinator[string] {
	return func(s State) (State, string, error) {
		const quote = `"\""`
		text := s.Rest()
		if len(text) == 0 || text[0] != '"' {
			return s, "", CombinatorParseError{State: s, Expected: quote, kind: "tag"}
		}

		var decoded strings.Builder
		start := 1
		for i := 1; i < len(text); {
			switch text[i] {
			case '"':
				if start == 1 {
					return s.Advance(i + 1), text[start:i], nil
				}
				decoded.WriteString(text[start:i])
				return s.Advance(i + 1), decoded.String(), nil
			case '\\':
				ch, size := quotedEscape(text[i:])
				if size == 0 {
					return s, "", CombinatorParseError{State: s.Advance(i), kind: "escaped"}
				}
				decoded.WriteString(text[start:i])
				decoded.WriteRune(ch)
				i += size
				start = i
			default:
				if text[i] < ' ' {
					return s, "", CombinatorParseError{State: s.Advance(i), Expected: "a non-control character", kind: "quoted_string"}
				}
				i++
			}
		}
		return s, "", CombinatorParseError{State: s.Advance(len(text)), Expected: quote, kind: "tag"}
	}
}

// quotedEscape returns the decoded rune and the number of bytes consumed,
// including the backslash. A zero size indicates an invalid escape.
func quotedEscape(text string) (rune, int) {
	if len(text) < 2 {
		return 0, 0
	}
	switch text[1] {
	case '"', '\\', '/':
		return rune(text[1]), 2
	case 'b':
		return '\b', 2
	case 'f':
		return '\f', 2
	case 'n':
		return '\n', 2
	case 'r':
		return '\r', 2
	case 't':
		return '\t', 2
	case 'u':
		first, ok := quotedCodeUnit(text)
		if !ok {
			return 0, 0
		}
		if !utf16.IsSurrogate(first) {
			return first, 6
		}
		second, ok := quotedCodeUnit(text[6:])
		if !ok {
			return 0, 0
		}
		if pair := utf16.DecodeRune(first, second); pair != utf8.RuneError {
			return pair, 12
		}
	}
	return 0, 0
}

func quotedCodeUnit(text string) (rune, bool) {
	if len(text) < 6 || text[:2] != `\u` {
		return 0, false
	}
	n, err := strconv.ParseUint(text[2:6], 16, 16)
	return rune(n), err == nil
}
