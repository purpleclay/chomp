package chomp_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/purpleclay/chomp"
)

func TestCombinatorParseError_Error(t *testing.T) {
	t.Parallel()

	t.Run("LiteralQuoting", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Tag("Hello").Run("Goodbye")
		assertEqual(t, `chomp: parse error at line 1, column 1 (offset 0): expected "Hello"`, err.Error())
	})

	t.Run("PredicateDerived", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Digit().Run("abc")
		assertEqual(t, "chomp: parse error at line 1, column 1 (offset 0): expected digit", err.Error())
	})

	t.Run("FallbackMap", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Eof().Run("remaining")
		assertEqual(t, "chomp: parse error at line 1, column 1 (offset 0): expected end of input", err.Error())
	})

	t.Run("SecondLine", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Pair(chomp.Tag("first\n"), chomp.Tag("third")).Run("first\nsecond")
		assertEqual(t, `chomp: parse error at line 2, column 1 (offset 6): expected "third"`, err.Error())
	})

	t.Run("LabelsAppendWhileParsingClause", func(t *testing.T) {
		t.Parallel()
		err := chomp.CombinatorParseError{
			Expected: `"Hello"`,
			State:    chomp.NewState("Goodbye"),
			Labels:   []string{"manifest", "version"},
		}
		assertEqual(t,
			`chomp: parse error at line 1, column 1 (offset 0): expected "Hello" while parsing manifest > version`,
			err.Error())
	})

	t.Run("NeverContainsNewline", func(t *testing.T) {
		t.Parallel()
		err := chomp.CombinatorParseError{
			Expected: "x",
			State:    chomp.NewState("y"),
			Labels:   []string{"a", "b"},
		}
		assertNotContains(t, err.Error(), "\n")
	})
}

func TestCombinatorParseError_Cause(t *testing.T) {
	t.Parallel()

	const want = `strconv.Atoi: parsing "99999999999999999999": value out of range while parsing port`

	_, _, err := chomp.Label("port", chomp.MapRes(chomp.Digit(), strconv.Atoi)).Run("99999999999999999999")
	assertEqual(t, "chomp: parse error at line 1, column 1 (offset 0): "+want, err.Error())
	requireErrorIs(t, err, strconv.ErrRange)

	var pe chomp.CombinatorParseError
	requireErrorAs(t, err, &pe)
	assertEqual(t, "  |\n1 | 99999999999999999999\n  | ^ "+want, pe.Snippet())

	attrs := map[string]string{}
	for _, a := range pe.LogValue().Group() {
		attrs[a.Key] = a.Value.String()
	}
	assertEqual(t, `strconv.Atoi: parsing "99999999999999999999": value out of range`, attrs["cause"])
	if got, ok := attrs["expected"]; ok {
		t.Errorf("expected key must be omitted when Cause is set, got: %q", got)
	}
}

func TestCombinatorParseError_CallerTextStaysOnOneLine(t *testing.T) {
	t.Parallel()

	errLines := errors.New("one\ntwo\r\nthree\rfour")
	never := func(rune) bool { return false }

	tests := []struct {
		name string
		run  func(string) (string, string, error)
		want string
	}{
		{
			"MapRes",
			chomp.MapRes(chomp.Digit(), func(string) (string, error) { return "", errLines }).Run,
			"one two three four",
		},
		{"Named", chomp.While(chomp.Named("one\ntwo\r\nthree\rfour", never)).Run, "expected one two three four"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := tt.run("1")
			requireError(t, err)
			assertEqual(t, "chomp: parse error at line 1, column 1 (offset 0): "+tt.want, err.Error())

			var pe chomp.CombinatorParseError
			requireErrorAs(t, err, &pe)
			assertEqual(t, "  |\n1 | 1\n  | ^ "+tt.want, pe.Snippet())
			if pe.Cause != nil {
				assertEqualf(t, errLines, pe.Cause, "Cause must keep the mapper's own error")
			}
		})
	}
}

func TestCombinatorParseError_Snippet(t *testing.T) {
	t.Parallel()

	t.Run("MidLine", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.All(
			chomp.Until("."),
			chomp.Tag("."),
			chomp.Digit(),
			chomp.Tag("."),
			chomp.Digit(),
		).Run("version = 1.4.x")
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		want := "  |\n" +
			"1 | version = 1.4.x\n" +
			"  | " + strings.Repeat(" ", 14) + "^ expected digit"
		assertEqual(t, want, pe.Snippet())
	})

	t.Run("EOF", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Pair(chomp.Tag("Hello"), chomp.Tag(", World")).Run("Hello")
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		want := "  |\n" +
			"1 | Hello\n" +
			"  | " + strings.Repeat(" ", 5) + `^ expected ", World"`
		assertEqual(t, want, pe.Snippet())
	})

	t.Run("Tabbed", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Pair(chomp.Tag("a\tb\t"), chomp.Tag("Y")).Run("a\tb\tX")
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		want := "  |\n" +
			"1 | a\tb\tX\n" +
			"  | " + " \t \t" + `^ expected "Y"`
		assertEqual(t, want, pe.Snippet())
	})

	t.Run("LongLineTruncated", func(t *testing.T) {
		t.Parallel()
		input := strings.Repeat("x", 150) + "!"
		_, _, err := chomp.Pair(chomp.Take(120), chomp.Tag("Y")).Run(input)
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		wantLine := "1 | … " + strings.Repeat("x", 70) + "!"
		wantCaret := "  | " + strings.Repeat(" ", 42) + `^ expected "Y"`
		want := "  |\n" + wantLine + "\n" + wantCaret
		assertEqual(t, want, pe.Snippet())
	})

	t.Run("MultiByte", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Pair(chomp.Tag("こんにちは、"), chomp.Tag("Earth")).Run("こんにちは、World")
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		assertEqualf(t, 18, pe.Offset(), "offset must be a byte offset")
		line, col := pe.Position()
		assertEqual(t, 1, line)
		assertEqualf(t, 7, col, "column must be rune-counted, not byte-counted")

		want := "  |\n" +
			"1 | こんにちは、World\n" +
			"  | " + strings.Repeat(" ", 6) + `^ expected "Earth"`
		assertEqual(t, want, pe.Snippet())
	})

	t.Run("BareCRLineBoundary", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.All(chomp.Eol(), chomp.Eol(), chomp.Tag("GOODTAG")).
			Run("line1\rline2\rBADTAG")
		requireError(t, err)

		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		assertEqual(t, 12, pe.Offset())
		line, col := pe.Position()
		assertEqualf(t, 3, line, "two bare-CR line breaks precede the failure")
		assertEqual(t, 1, col)

		want := "  |\n" +
			"3 | BADTAG\n" +
			"  | ^ expected \"GOODTAG\""
		assertEqual(t, want, pe.Snippet())
	})
}

func TestCombinatorParseError_LogValue(t *testing.T) {
	t.Parallel()

	t.Run("GroupContents", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Digit().Run("abc")
		var pe chomp.CombinatorParseError
		requireErrorAs(t, err, &pe)

		v := pe.LogValue()
		if v.Kind() != slog.KindGroup {
			t.Fatalf("want a group, got: %s", v.Kind())
		}

		attrs := map[string]slog.Value{}
		for _, a := range v.Group() {
			attrs[a.Key] = a.Value
		}

		assertEqual(t, int64(0), attrs["offset"].Int64())
		assertEqual(t, int64(1), attrs["line"].Int64())
		assertEqual(t, int64(1), attrs["column"].Int64())
		assertEqual(t, "digit", attrs["expected"].String())
		_, hasContext := attrs["context"]
		assertEqualf(t, false, hasContext, "context key must be omitted when Labels is empty")
	})

	t.Run("ContextPresentWhenLabelsSet", func(t *testing.T) {
		t.Parallel()
		err := chomp.CombinatorParseError{
			Expected: "digit",
			State:    chomp.NewState("version = 1.4.x"),
			Labels:   []string{"version value", "semver"},
		}

		attrs := map[string]slog.Value{}
		for _, a := range err.LogValue().Group() {
			attrs[a.Key] = a.Value
		}
		assertEqual(t, "version value > semver", attrs["context"].String())
	})

	t.Run("JSONHandlerEndToEnd", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Digit().Run("abc")

		var buf bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&buf, nil))
		logger.Error("failed to parse manifest", "err", err)

		var record map[string]any
		requireNoError(t, json.Unmarshal(buf.Bytes(), &record))

		errField, ok := record["err"].(map[string]any)
		if !ok {
			t.Fatalf("err field must be a structured object, got: %#v", record["err"])
		}
		assertEqual(t, 0.0, errField["offset"])
		assertEqual(t, 1.0, errField["line"])
		assertEqual(t, 1.0, errField["column"])
		assertEqual(t, "digit", errField["expected"])
	})
}

func TestWrapperErrors_DelegateRendering(t *testing.T) {
	t.Parallel()

	// Pair wraps its inner failure in a ParserError.
	_, _, pairErr := chomp.Pair(chomp.Tag("Hello, "), chomp.Tag("World")).Run("Hello, Mars")
	var wrappedParserErr chomp.ParserError
	requireErrorAs(t, pairErr, &wrappedParserErr)

	var innerFromPair chomp.CombinatorParseError
	requireErrorAs(t, pairErr, &innerFromPair)
	assertEqualf(t, innerFromPair.Error(), wrappedParserErr.Error(),
		"ParserError.Error() must equal its inner CombinatorParseError.Error()")
	assertEqual(t, innerFromPair.LogValue(), wrappedParserErr.LogValue())

	// Repeat wraps its inner failure in a RangedParserError.
	_, _, repeatErr := chomp.Repeat(chomp.Tag("ab"), 3).Run("abxy")
	var wrappedRangedErr chomp.RangedParserError
	requireErrorAs(t, repeatErr, &wrappedRangedErr)

	var innerFromRepeat chomp.CombinatorParseError
	requireErrorAs(t, repeatErr, &innerFromRepeat)
	assertEqual(t, innerFromRepeat.Error(), wrappedRangedErr.Error())
	assertEqual(t, innerFromRepeat.LogValue(), wrappedRangedErr.LogValue())

	// Cut wraps its inner failure in a CutError.
	_, _, cutErr := chomp.Cut(chomp.Tag("Hello")).Run("World")
	var wrappedCutErr chomp.CutError
	requireErrorAs(t, cutErr, &wrappedCutErr)

	var innerFromCut chomp.CombinatorParseError
	requireErrorAs(t, cutErr, &innerFromCut)
	assertEqual(t, innerFromCut.Error(), wrappedCutErr.Error())
	assertEqual(t, innerFromCut.LogValue(), wrappedCutErr.LogValue())
}

func TestZeroValueWrappersDoNotPanic(t *testing.T) {
	t.Parallel()

	t.Run("ParserError", func(t *testing.T) {
		t.Parallel()
		var e chomp.ParserError

		assertContains(t, e.Error(), "parser error with no underlying cause")
		assertNotContains(t, e.Error(), "\n")

		assertEqual(t, e.Error(), e.LogValue().String())
	})

	t.Run("RangedParserError", func(t *testing.T) {
		t.Parallel()
		var e chomp.RangedParserError

		assertContains(t, e.Error(), "parser error with no underlying cause")
		assertNotContains(t, e.Error(), "\n")

		assertEqual(t, e.Error(), e.LogValue().String())
	})

	t.Run("CutError", func(t *testing.T) {
		t.Parallel()
		var e chomp.CutError

		assertEqual(t, "chomp: cut error with no underlying cause", e.Error())
		assertNotContains(t, e.Error(), "\n")

		assertEqual(t, e.Error(), e.LogValue().String())
	})
}

func TestIOutOfBoundsError(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.I(
		chomp.All(chomp.Tag("Hello"), chomp.Tag(", World!")), 5).
		Run("Hello, World!")
	requireError(t, err)

	if !strings.HasPrefix(err.Error(), "chomp: ") {
		t.Errorf("%q must start with %q", err.Error(), "chomp: ")
	}
	assertNotContains(t, err.Error(), "\n")

	var pe chomp.CombinatorParseError
	if errors.As(err, &pe) {
		t.Errorf("I's out-of-bounds error must not be a CombinatorParseError: %v", err)
	}
}
