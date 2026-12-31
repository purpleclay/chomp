package chomp_test

import (
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/purpleclay/chomp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLabel_Success(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Label("digits", chomp.Digit()).Run("123abc")
	require.NoError(t, err)
	assert.Equal(t, "abc", rem)
	assert.Equal(t, "123", ext)
}

func TestLabel_SingleLabel(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Label("version", chomp.Digit()).Run("abc")
	require.Error(t, err)

	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, []string{"version"}, pe.Labels)
	assert.Equal(t,
		"chomp: parse error at line 1, column 1 (offset 0): expected digit while parsing version",
		err.Error())
}

func TestLabel_NestedOutermostFirst(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Label("manifest", chomp.Label("version", chomp.Digit())).Run("abc")
	require.Error(t, err)

	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, []string{"manifest", "version"}, pe.Labels)
	assert.Equal(t,
		"chomp: parse error at line 1, column 1 (offset 0): expected digit while parsing manifest > version",
		err.Error())
}

func TestLabel_WrapsAlternativesError(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Label("value",
		chomp.First(chomp.Tag("true"), chomp.Tag("false"))).Run("123")
	require.Error(t, err)

	var altErr chomp.AlternativesError
	require.ErrorAs(t, err, &altErr)
	require.Len(t, altErr.Errs, 2)

	for i, want := range []string{`"true"`, `"false"`} {
		var pe chomp.CombinatorParseError
		require.ErrorAsf(t, altErr.Errs[i], &pe, "alternative %d", i)
		assert.Equalf(t, want, pe.Expected, "alternative %d", i)
		assert.Equalf(t, []string{"value"}, pe.Labels, "alternative %d", i)
	}

	assert.Equal(t,
		`chomp: parse error at line 1, column 1 (offset 0): expected "true" or "false" while parsing value`,
		err.Error())
}

func TestLabel_NameWithNewlineDoesNotBreakSingleLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		label string
		want  string
	}{
		{name: "LF", label: "manifest\nversion", want: "manifest version"},
		{name: "CRLF", label: "manifest\r\nversion", want: "manifest version"},
		{name: "BareCR", label: "manifest\rversion", want: "manifest version"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := chomp.Label(tt.label, chomp.Digit()).Run("abc")
			require.Error(t, err)

			assert.NotContains(t, err.Error(), "\n")
			assert.NotContains(t, err.Error(), "\r")

			var pe chomp.CombinatorParseError
			require.ErrorAs(t, err, &pe)
			assert.Equal(t, []string{tt.want}, pe.Labels)
			assert.Equal(t,
				"chomp: parse error at line 1, column 1 (offset 0): expected digit while parsing "+tt.want,
				err.Error())
		})
	}
}

func TestLabel_SnippetIncludesLabelChain(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Label("manifest", chomp.Label("version", chomp.Digit())).Run("abc")
	require.Error(t, err)

	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t,
		"  |\n1 | abc\n  | ^ expected digit while parsing manifest > version",
		pe.Snippet())
}

func TestLabel_LogValueContext(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Label("manifest", chomp.Label("version", chomp.Digit())).Run("abc")
	require.Error(t, err)

	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)

	attrs := map[string]slog.Value{}
	for _, a := range pe.LogValue().Group() {
		attrs[a.Key] = a.Value
	}
	assert.Equal(t, "manifest > version", attrs["context"].String())
}

func TestLabel_UnwrapChainIntact(t *testing.T) {
	t.Parallel()

	t.Run("ParserError", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Label("greeting",
			chomp.Pair(chomp.Tag("Hello, "), chomp.Tag("World"))).
			Run("Hello, Mars")
		require.Error(t, err)

		var wrapped chomp.ParserError
		require.ErrorAs(t, err, &wrapped)

		var pe chomp.CombinatorParseError
		require.ErrorAs(t, err, &pe)
		assert.Equal(t, []string{"greeting"}, pe.Labels)
	})

	t.Run("RangedParserError", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Label("triple", chomp.Repeat(chomp.Tag("ab"), 3)).Run("abxy")
		require.Error(t, err)

		var wrapped chomp.RangedParserError
		require.ErrorAs(t, err, &wrapped)

		var pe chomp.CombinatorParseError
		require.ErrorAs(t, err, &pe)
		assert.Equal(t, []string{"triple"}, pe.Labels)
	})

	t.Run("CutError", func(t *testing.T) {
		t.Parallel()
		_, _, err := chomp.Label("committed", chomp.Cut(chomp.Tag("Hello"))).Run("World")
		require.Error(t, err)

		var wrapped chomp.CutError
		require.ErrorAs(t, err, &wrapped)

		var pe chomp.CombinatorParseError
		require.ErrorAs(t, err, &pe)
		assert.Equal(t, []string{"committed"}, pe.Labels)
	})
}

func TestLabel_NonCombinatorParseErrorUnaffected(t *testing.T) {
	t.Parallel()

	labelled := chomp.Label("index",
		chomp.I(chomp.All(chomp.Tag("Hello"), chomp.Tag(", World!")), 5))
	unlabelled := chomp.I(chomp.All(chomp.Tag("Hello"), chomp.Tag(", World!")), 5)

	_, _, labelledErr := labelled.Run("Hello, World!")
	_, _, unlabelledErr := unlabelled.Run("Hello, World!")

	require.Error(t, labelledErr)
	require.Error(t, unlabelledErr)
	assert.Equal(t, unlabelledErr.Error(), labelledErr.Error(),
		"Label must not alter an error with no CombinatorParseError to attach to")

	var pe chomp.CombinatorParseError
	assert.NotErrorAs(t, labelledErr, &pe)
}

func TestExpect(t *testing.T) {
	t.Parallel()

	number := chomp.MapRes(chomp.Digit(), strconv.Atoi)
	octet := chomp.Expect("a number from 0 to 255",
		chomp.Verify(number, func(n int) bool { return n < 256 }))
	keyword := chomp.Expect("a keyword", chomp.First(chomp.Tag("let"), chomp.Tag("const")))
	pair := chomp.Expect("a pair", chomp.Recognize(chomp.Pair(chomp.Tag("a"), chomp.Tag("b"))))

	tests := []struct {
		name  string
		run   func(string) (string, string, error)
		input string
		want  string
	}{
		{"Verify", discard(octet).Run, "300", "offset 0): expected a number from 0 to 255"},
		{"InnerParser", discard(octet).Run, "abc", "offset 0): expected a number from 0 to 255"},
		{"Cause", discard(octet).Run, "99999999999999999999", "offset 0): expected a number from 0 to 255"},
		{"PastStartOfInput", chomp.Preceded(chomp.Tag("ip="), discard(octet)).Run, "ip=300", "offset 3): expected a number from 0 to 255"},
		{"First", keyword.Run, "fn", "offset 0): expected a keyword"},
		{"WithinFirst", chomp.First(keyword, discard(octet)).Run, "fn", "offset 0): expected a keyword or a number from 0 to 255"},
		{"DeeperFailureIsKept", pair.Run, "ax", `offset 1): expected "b"`},
		{"OutermostWins", chomp.Expect("anything", keyword).Run, "fn", "offset 0): expected anything"},
		{"Cut", chomp.Expect("a keyword", chomp.Cut(chomp.Tag("let"))).Run, "fn", "offset 0): expected a keyword"},
		{"Label", chomp.Label("host", discard(octet)).Run, "x", "offset 0): expected a number from 0 to 255 while parsing host"},
		{"Newline", chomp.Expect("a\nb\r\nc", chomp.Tag("let")).Run, "fn", "offset 0): expected a b c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := tt.run(tt.input)
			require.Error(t, err)
			_, got, _ := strings.Cut(err.Error(), "(")
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		rem, ext, err := octet.Run("255!")
		require.NoError(t, err)
		assert.Equal(t, "!", rem)
		assert.Equal(t, 255, ext)
	})

	t.Run("CauseIsStillReachable", func(t *testing.T) {
		t.Parallel()

		_, _, err := octet.Run("99999999999999999999")
		require.ErrorIs(t, err, strconv.ErrRange)
	})
}
