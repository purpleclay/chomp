package chomp_test

import (
	"testing"

	"github.com/purpleclay/chomp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuotedString(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		input string
		want  string
	}{
		{`""`, ""},
		{`"plain"`, "plain"},
		{`"a\"b"`, `a"b`},
		{`"\"\\\/\b\f\n\r\t"`, "\"\\/\b\f\n\r\t"},
		{`"a\u0000\u00e9\uFFFDz"`, "a\x00é\uFFFDz"},
		{`"\uD83D\ude00"`, "\U0001f600"},
		{`"\uD800\uDC00\udbff\udfff"`, "\U00010000\U0010ffff"},
		{"\"\xff\\t\xfe\"", "\xff\t\xfe"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			rem, got, err := chomp.QuotedString().Run(tt.input + " rest")
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, " rest", rem)
		})
	}
}

func TestQuotedStringErrors(t *testing.T) {
	t.Parallel()

	const (
		escape  = "expected an escape sequence"
		quote   = `expected "\""`
		control = "expected a non-control character"
	)
	for _, tt := range []struct {
		input   string
		offset  int
		message string
	}{
		{"", 0, quote},
		{`'abc'`, 0, quote},
		{`"abc`, 4, quote},
		{`"abc\"`, 6, quote},
		{`"abc\`, 4, escape},
		{`"ab\qc"`, 3, escape},
		{`"\u12"`, 1, escape},
		{`"\u12X4"`, 1, escape},
		{`"\ud800"`, 1, escape},
		{`"\udc00"`, 1, escape},
		{`"\ud800\u0041"`, 1, escape},
		{`"\udc00\ud800"`, 1, escape},
		{`"é\n\x00"`, 5, escape},
		{"\"ab\nc\"", 3, control},
		{"\"\t\"", 1, control},
		{"\"\x00\"", 1, control},
		{"\"\x1f\"", 1, control},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			assertFailureNonConsuming(t, "QuotedString", tt.input, chomp.QuotedString().Run)
			_, _, err := chomp.QuotedString().Run(tt.input)
			var pe chomp.CombinatorParseError
			require.ErrorAs(t, err, &pe)
			assert.Equal(t, tt.offset, pe.Offset())
			assert.Contains(t, err.Error(), tt.message)
		})
	}
}

func TestQuotedStringNested(t *testing.T) {
	t.Parallel()

	start := chomp.NewState("key\n\"é\\z\"").Advance(4)
	rem, _, err := chomp.QuotedString()(start)
	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, start, rem)
	assert.Equal(t, 7, pe.Offset())
	line, col := pe.Position()
	assert.Equal(t, 2, line)
	assert.Equal(t, 3, col)
}
