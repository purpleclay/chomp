package chomp_test

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/purpleclay/chomp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nonConformingTag behaves like [chomp.Tag], but deliberately violates the
// combinator contract by consuming one byte even when it fails to match.
// Used to prove a combinator is self-defending against badly-behaved inner
// combinators, rather than merely relying on them to conform.
func nonConformingTag(match string) chomp.Combinator[string] {
	return func(s chomp.State) (chomp.State, string, error) {
		rest := s.Rest()
		if strings.HasPrefix(rest, match) {
			return s.Advance(len(match)), match, nil
		}
		if rest == "" {
			return s, "", errors.New("boom")
		}
		return s.Advance(1), "", errors.New("boom")
	}
}

func TestPair(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Pair(chomp.Tag("Hello,"), chomp.Tag(" World")).Run("Hello, World!")

	require.NoError(t, err)
	assert.Equal(t, "!", rem)
	assert.Equal(t, "Hello,", ext.First)
	assert.Equal(t, " World", ext.Second)
}

func TestSepPair(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.SepPair(chomp.Tag("Hello"), chomp.Tag(", "), chomp.Tag("World")).Run("Hello, World!")

	require.NoError(t, err)
	assert.Equal(t, "!", rem)
	assert.Equal(t, "Hello", ext.First)
	assert.Equal(t, "World", ext.Second)
}

func TestRepeat(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Repeat(chomp.QuoteDouble(), 3).Run(`"Batman""ジョーカー""Two Face""ベイン"`)

	require.NoError(t, err)
	assert.Equal(t, `"ベイン"`, rem)
	require.Len(t, ext, 3)
	assert.Equal(t, "Batman", ext[0])
	assert.Equal(t, "ジョーカー", ext[1])
	assert.Equal(t, "Two Face", ext[2])
}

func TestRepeatRange(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.RepeatRange(
		chomp.Pair(chomp.Until(","), chomp.Opt(chomp.Tag(","))), 1, 3).Run("Batman,Joker,")

	require.NoError(t, err)
	assert.Empty(t, rem)
	require.Len(t, ext, 2)
	assert.Equal(t, "Batman", ext[0].First)
	assert.Equal(t, "Joker", ext[1].First)
}

func TestRepeatRangeDoesNotCorruptRemainderOnFailure(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.RepeatRange(chomp.Pair(chomp.Tag("a"), chomp.Tag("b")), 1, 3).Run("abac")

	require.NoError(t, err)
	assert.Equal(t, "ac", rem)
	require.Len(t, ext, 1)
	assert.Equal(t, "a", ext[0].First)
	assert.Equal(t, "b", ext[0].Second)
}

func TestRepeatRangeSelfDefendsAgainstNonConformingInner(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.RepeatRange(nonConformingTag("ab"), 1, 3).Run("abac")

	require.NoError(t, err)
	assert.Equal(t, "ac", rem)
	require.Len(t, ext, 1)
	assert.Equal(t, "ab", ext[0])
}

func TestRepeatSelfDefendsAgainstNonConformingInner(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Repeat(nonConformingTag("ab"), 3).Run("abac")

	require.Error(t, err)
	assert.Equal(t, "abac", rem)
	assert.Nil(t, ext)
}

func TestDelimited(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		delim []string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "#Hello and Good Morning@",
			delim: []string{"#", "Hello and Good Morning", "@"},
			rem:   "",
			ext:   "Hello and Good Morning",
		},
		{
			name:  "Unicode",
			input: "┃こんにちは、おはよう║",
			delim: []string{"┃", "こんにちは、おはよう", "║"},
			rem:   "",
			ext:   "こんにちは、おはよう",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Delimited(
				chomp.Tag(tt.delim[0]),
				chomp.Tag(tt.delim[1]),
				chomp.Tag(tt.delim[2])).Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.rem, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestFirst(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.First(chomp.Tag("Light"), chomp.Tag("Dark")).Run("Dark Knight")

	require.NoError(t, err)
	assert.Equal(t, " Knight", rem)
	assert.Equal(t, "Dark", ext)
}

func TestFirstAllAlternativesFail(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.First(chomp.Tag("Light"), chomp.Tag("Dark"), chomp.Tag("Bright")).Run("Knight")
	require.Error(t, err)

	var altErr chomp.AlternativesError
	require.ErrorAs(t, err, &altErr)
	require.Len(t, altErr.Errs, 3)

	for i, want := range []string{`"Light"`, `"Dark"`, `"Bright"`} {
		var pe chomp.CombinatorParseError
		require.ErrorAsf(t, altErr.Errs[i], &pe, "alternative %d", i)
		assert.Equalf(t, want, pe.Expected, "alternative %d", i)
	}

	assert.Equal(t,
		`chomp: parse error at line 1, column 1 (offset 0): expected "Light", "Dark" or "Bright"`,
		err.Error())
	assert.NotContains(t, err.Error(), "\n")
}

func TestFirstReportsDeepestFailure(t *testing.T) {
	t.Parallel()

	semver := chomp.Recognize(chomp.All(
		chomp.Digit(), chomp.Tag("."), chomp.Digit(), chomp.Tag("."), chomp.Digit()))
	latest := chomp.Tag("latest")

	var nested chomp.Combinator[string]
	nested = func(s chomp.State) (chomp.State, string, error) {
		return chomp.First(
			chomp.Digit(),
			chomp.Delimited(chomp.Tag("("), nested, chomp.Tag(")")))(s)
	}
	const depth = 64

	tests := []struct {
		name     string
		parser   chomp.Combinator[string]
		input    string
		offset   int
		expected string
	}{
		{"DeepestAttemptedFirst", chomp.First(semver, latest), "1.4.x", 4, "digit"},
		{"DeepestAttemptedLast", chomp.First(latest, semver), "1.4.x", 4, "digit"},
		{"DeepestInNestedFirst", chomp.First(latest, chomp.First(latest, semver)), "1.4.x", 4, "digit"},
		{"DeepestBeneathLabel", chomp.First(latest, chomp.Label("version", semver)), "1.4.x", 4, "digit"},
		{"TieListsEveryAlternative", chomp.First(chomp.Tag("let"), chomp.Tag("const")), "lex", 0, `"let" or "const"`},
		{"TiePastStartOfInput", chomp.Preceded(chomp.Tag("> "), chomp.First(chomp.Tag("let"), chomp.Tag("const"))), "> lex", 2, `"let" or "const"`},
		{"Recursive", nested, "((42)", 5, `")"`},
		{"RecursiveDeeplyNested", nested, strings.Repeat("(", depth) + "42", depth + 2, `")"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, rawErr := tt.parser(chomp.NewState(tt.input))
			_, _, runErr := tt.parser.Run(tt.input)

			for _, err := range []error{rawErr, runErr} {
				var pe chomp.CombinatorParseError
				require.ErrorAs(t, err, &pe)
				assert.Equal(t, tt.offset, pe.Offset())
				assert.Contains(t, pe.Snippet(), "^ expected "+tt.expected)
				assert.Equal(t, pe.Error(), err.Error(), "Error() must render the error errors.As reaches")

				var lv slog.LogValuer
				require.ErrorAs(t, err, &lv)
				assert.Equal(t, pe.LogValue(), lv.LogValue())
			}
		})
	}
}

type loggedError struct{}

func (loggedError) Error() string        { return "custom" }
func (loggedError) LogValue() slog.Value { return slog.StringValue("logged") }

func TestFirstReportsFailureWithoutPosition(t *testing.T) {
	t.Parallel()

	custom := func(s chomp.State) (chomp.State, string, error) { return s, "", loggedError{} }

	_, _, err := chomp.First(custom, chomp.Tag("let")).Run("fn")
	assert.Equal(t, "custom", err.Error())

	var lv slog.LogValuer
	require.ErrorAs(t, err, &lv)
	assert.Equal(t, "logged", lv.LogValue().String())
}

func TestFirstListsAlternativesTiedForDeepest(t *testing.T) {
	t.Parallel()

	let, constant, variable := chomp.Tag("let"), chomp.Tag("const"), chomp.Tag("var")
	number := chomp.MapRes(chomp.Digit(), strconv.Atoi)
	custom := func(s chomp.State) (chomp.State, string, error) { return s, "", errors.New("custom") }
	const overflow = "99999999999999999999"

	tests := []struct {
		name   string
		parser chomp.Combinator[string]
		input  string
		want   string
	}{
		{"Single", chomp.First(let), "fn", `expected "let"`},
		{"Duplicates", chomp.First(let, constant, let), "fn", `expected "let" or "const"`},
		{"OnlyDuplicates", chomp.First(let, let), "fn", `expected "let"`},
		{"Nested", chomp.First(let, chomp.First(constant, variable)), "fn", `expected "let", "const" or "var"`},
		{"ShallowerIsLeftOut", chomp.First(let, chomp.Preceded(constant, chomp.First(let, variable))), "constx", `expected "let" or "var"`},
		{"WithoutLiteral", chomp.First(chomp.Digit(), chomp.Crlf()), "fn", "expected digit or crlf"},
		{"SharedLabel", chomp.Label("keyword", chomp.First(let, constant)), "fn", `expected "let" or "const" while parsing keyword`},
		{
			"OnlySharedLabelsAreKept",
			chomp.Label("statement", chomp.First(chomp.Label("binding", let), chomp.Label("constant", constant))),
			"fn",
			`expected "let" or "const" while parsing statement`,
		},
		{"WithoutPosition", chomp.First(let, custom, constant), "fn", `expected "let" or "const"`},
		{"CauseIsNotListed", chomp.First(let, discard(number), constant), overflow, `expected "let" or "const"`},
		{
			"CauseIsReportedAlone",
			chomp.First(discard(number), let),
			overflow,
			`strconv.Atoi: parsing "99999999999999999999": value out of range`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, rawErr := tt.parser(chomp.NewState(tt.input))
			_, _, runErr := tt.parser.Run(tt.input)

			for _, err := range []error{rawErr, runErr} {
				_, got, _ := strings.Cut(err.Error(), "): ")
				assert.Equal(t, tt.want, got)

				var pe chomp.CombinatorParseError
				require.ErrorAs(t, err, &pe)
				assert.Equal(t, err.Error(), pe.Error(), "Error() must render the error errors.As reaches")
				assert.Contains(t, pe.Snippet(), "^ "+tt.want)
			}
		})
	}
}

func TestFirstKeepsContextAddedByCaller(t *testing.T) {
	t.Parallel()

	header := func(s chomp.State) (chomp.State, string, error) {
		rem, out, err := chomp.First(chomp.Tag("a"), chomp.Tag("b"))(s)
		if err != nil {
			return s, "", fmt.Errorf("invalid header: %w", err)
		}
		return rem, out, nil
	}
	const want = `invalid header: chomp: parse error at line 1, column 1 (offset 0): expected "a" or "b"`

	tests := []struct {
		name string
		c    chomp.Combinator[string]
	}{
		{name: "OnlyAlternative", c: chomp.First(header)},
		{name: "Tied", c: chomp.First(header, chomp.Tag("c"))},
		{name: "Nested", c: chomp.First(chomp.First(header))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := tt.c.Run("x")
			require.EqualError(t, err, want)

			lv, ok := err.(slog.LogValuer)
			require.True(t, ok)
			assert.Equal(t, want, lv.LogValue().String())

			var pe chomp.CombinatorParseError
			require.ErrorAs(t, err, &pe)
			assert.Equal(t, want, "invalid header: "+pe.Error())
		})
	}
}

func TestFirstDeepestFailureKeepsEveryAlternative(t *testing.T) {
	t.Parallel()

	errCustom := errors.New("custom")
	custom := func(s chomp.State) (chomp.State, string, error) { return s, "", errCustom }

	_, _, err := chomp.First(
		chomp.Tag("latest"),
		custom,
		chomp.Preceded(chomp.Tag("1."), chomp.Tag("5"))).Run("1.4")

	var altErr chomp.AlternativesError
	require.ErrorAs(t, err, &altErr)
	require.Len(t, altErr.Errs, 3)
	assert.Contains(t, altErr.Errs[0].Error(), `expected "latest"`)
	assert.Equal(t, errCustom, altErr.Errs[1])
	assert.Contains(t, altErr.Errs[2].Error(), `expected "5"`)

	assert.Equal(t, []error{altErr.Errs[2], altErr.Errs[0], altErr.Errs[1]}, altErr.Unwrap())
	require.ErrorIs(t, err, errCustom)
	assert.Equal(t, altErr.Errs[2].Error(), err.Error())
}

func TestAll(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.All(
		chomp.QuoteDouble(),
		chomp.Until("("),
		chomp.Parentheses()).Run(`"Hello and Good Morning" (こんにちは、おはよう)`)

	require.NoError(t, err)
	assert.Empty(t, rem)
	require.Len(t, ext, 3)
	assert.Equal(t, "Hello and Good Morning", ext[0])
	assert.Equal(t, " ", ext[1])
	assert.Equal(t, "こんにちは、おはよう", ext[2])
}

func TestMany(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Many(chomp.OneOf("はんにこち")).Run("こんにちは、おはよう")

	require.NoError(t, err)
	assert.Equal(t, "、おはよう", rem)
	require.Len(t, ext, 5)
	assert.Equal(t, "こ", ext[0])
	assert.Equal(t, "ん", ext[1])
	assert.Equal(t, "に", ext[2])
	assert.Equal(t, "ち", ext[3])
	assert.Equal(t, "は", ext[4])
}

func TestManyNoMatches(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Many(chomp.OneOf("eHl")).Run("Good Morning")

	require.EqualError(t, err, `chomp: parse error at line 1, column 1 (offset 0): expected a character in "eHl"`)
}

func TestManyN(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.ManyN(chomp.OneOf("eHl"), 2).Run("Hello and Good Morning")

	require.NoError(t, err)
	assert.Equal(t, "o and Good Morning", rem)
	require.Len(t, ext, 4)
	assert.Equal(t, "H", ext[0])
	assert.Equal(t, "e", ext[1])
	assert.Equal(t, "l", ext[2])
	assert.Equal(t, "l", ext[3])
}

func TestManyNZeroMatches(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.ManyN(chomp.OneOf("eHl"), 0).Run("Good Morning")

	require.NoError(t, err)
	assert.Equal(t, "Good Morning", rem)
	assert.Empty(t, ext)
}

func TestPreceded(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Preceded(chomp.Tag(`"`), chomp.Tag("Hello")).Run(`"Hello, World"`)

	require.NoError(t, err)
	assert.Equal(t, `, World"`, rem)
	assert.Equal(t, "Hello", ext)
}

func TestPrecededTypedOutput(t *testing.T) {
	t.Parallel()

	version := chomp.Preceded(chomp.Many(chomp.Tag("v")), chomp.MapRes(chomp.Digit(), strconv.Atoi))

	rem, ext, err := version.Run("v42!")
	require.NoError(t, err)
	assert.Equal(t, "!", rem)
	assert.Equal(t, 42, ext)

	for _, input := range []string{"42", "vx"} {
		assertFailureNonConsuming(t, "Preceded", input, version.Run)
	}
}

func TestTerminated(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Terminated(chomp.Tag("Hello"), chomp.Tag(",")).Run("Hello, World")

	require.NoError(t, err)
	assert.Equal(t, " World", rem)
	assert.Equal(t, "Hello", ext)
}

func TestTerminatedTypedOutput(t *testing.T) {
	t.Parallel()

	percent := chomp.Terminated(chomp.MapRes(chomp.Digit(), strconv.Atoi), chomp.Many(chomp.Tag("%")))

	rem, ext, err := percent.Run("42%!")
	require.NoError(t, err)
	assert.Equal(t, "!", rem)
	assert.Equal(t, 42, ext)

	for _, input := range []string{"x%", "42"} {
		assertFailureNonConsuming(t, "Terminated", input, percent.Run)
	}
}

func TestSeparatedList(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.SeparatedList(chomp.Alpha(), chomp.Tag(",")).Run("apple,banana,cherry,")

	require.NoError(t, err)
	assert.Equal(t, ",", rem)
	require.Len(t, ext, 3)
	assert.Equal(t, "apple", ext[0])
	assert.Equal(t, "banana", ext[1])
	assert.Equal(t, "cherry", ext[2])
}

func TestSeparatedListSingleElement(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.SeparatedList(chomp.Alpha(), chomp.Tag(",")).Run("apple")

	require.NoError(t, err)
	assert.Empty(t, rem)
	require.Len(t, ext, 1)
	assert.Equal(t, "apple", ext[0])
}

func TestSeparatedListNoMatch(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.SeparatedList(chomp.Alpha(), chomp.Tag(",")).Run("123")

	require.Error(t, err)
}

func TestSeparatedList0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.SeparatedList0(chomp.Alpha(), chomp.Tag(",")).Run("apple,banana")

	require.NoError(t, err)
	assert.Empty(t, rem)
	require.Len(t, ext, 2)
	assert.Equal(t, "apple", ext[0])
	assert.Equal(t, "banana", ext[1])
}

func TestSeparatedList0NoMatch(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.SeparatedList0(chomp.Alpha(), chomp.Tag(",")).Run("123")

	require.NoError(t, err)
	assert.Equal(t, "123", rem)
	assert.Empty(t, ext)
}

func TestManyTill(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.ManyTill(chomp.AnyChar(), chomp.Tag("END")).Run("abcEND rest")

	require.NoError(t, err)
	assert.Equal(t, " rest", rem)
	require.Len(t, ext, 3)
	assert.Equal(t, "a", ext[0])
	assert.Equal(t, "b", ext[1])
	assert.Equal(t, "c", ext[2])
}

func TestManyTillNoElementsBeforeTerminator(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.ManyTill(chomp.AnyChar(), chomp.Tag("END")).Run("END")

	require.Error(t, err)
}

func TestManyTill0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.ManyTill0(chomp.AnyChar(), chomp.Tag("END")).Run("abEND")

	require.NoError(t, err)
	assert.Empty(t, rem)
	require.Len(t, ext, 2)
	assert.Equal(t, "a", ext[0])
	assert.Equal(t, "b", ext[1])
}

func TestManyTill0EmptyBeforeTerminator(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.ManyTill0(chomp.AnyChar(), chomp.Tag("END")).Run("END")

	require.NoError(t, err)
	assert.Empty(t, rem)
	assert.Empty(t, ext)
}

func TestFoldMany(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.FoldMany(chomp.AnyDigit(), 0, func(acc int, val string) int {
		return acc + int(val[0]-'0')
	}).Run("123abc")

	require.NoError(t, err)
	assert.Equal(t, "abc", rem)
	assert.Equal(t, 6, ext)
}

func TestFoldManyNoMatch(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.FoldMany(chomp.AnyDigit(), 0, func(acc int, val string) int {
		return acc + int(val[0]-'0')
	}).Run("abc")

	require.Error(t, err)
}

func TestFoldMany0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.FoldMany0(chomp.AnyDigit(), 0, func(acc int, val string) int {
		return acc + int(val[0]-'0')
	}).Run("12abc")

	require.NoError(t, err)
	assert.Equal(t, "abc", rem)
	assert.Equal(t, 3, ext)
}

func TestFoldMany0NoMatch(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.FoldMany0(chomp.AnyDigit(), 0, func(acc int, val string) int {
		return acc + int(val[0]-'0')
	}).Run("abc")

	require.NoError(t, err)
	assert.Equal(t, "abc", rem)
	assert.Equal(t, 0, ext)
}

func TestManyCount(t *testing.T) {
	t.Parallel()

	rem, count, err := chomp.ManyCount(chomp.AnyLetter()).Run("abc123")

	require.NoError(t, err)
	assert.Equal(t, "123", rem)
	assert.Equal(t, 3, count)
}

func TestManyCountNoMatch(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.ManyCount(chomp.AnyLetter()).Run("123")

	require.Error(t, err)
}

func TestManyCount0(t *testing.T) {
	t.Parallel()

	rem, count, err := chomp.ManyCount0(chomp.AnyLetter()).Run("ab123")

	require.NoError(t, err)
	assert.Equal(t, "123", rem)
	assert.Equal(t, 2, count)
}

func TestManyCount0NoMatch(t *testing.T) {
	t.Parallel()

	rem, count, err := chomp.ManyCount0(chomp.AnyLetter()).Run("123")

	require.NoError(t, err)
	assert.Equal(t, "123", rem)
	assert.Equal(t, 0, count)
}

func TestLengthCount(t *testing.T) {
	t.Parallel()

	lengthParser := chomp.Map(chomp.AnyDigit(), func(s string) int {
		return int(s[0] - '0')
	})

	rem, ext, err := chomp.LengthCount(lengthParser, chomp.AnyLetter()).Run("3abcdef")

	require.NoError(t, err)
	assert.Equal(t, "def", rem)
	require.Len(t, ext, 3)
	assert.Equal(t, "a", ext[0])
	assert.Equal(t, "b", ext[1])
	assert.Equal(t, "c", ext[2])
}

func TestVerify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello, World!",
			rem:   ", World!",
			ext:   "Hello",
		},
		{
			name:  "Unicode",
			input: "こんにちは、おはよう",
			rem:   "、おはよう",
			ext:   "こんにちは",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Verify(chomp.Alpha(), func(s string) bool {
				return len(s) >= 3
			}).Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.rem, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestVerifyPredicateFails(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.Verify(chomp.Alpha(), func(s string) bool {
		return len(s) >= 10
	}).Run("Hello")

	require.Error(t, err)
}

func TestRecognize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		sep   string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello, World!",
			sep:   ", ",
			rem:   "!",
			ext:   "Hello, World",
		},
		{
			name:  "Unicode",
			input: "こんにちは、世界！",
			sep:   "、",
			rem:   "！",
			ext:   "こんにちは、世界",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Recognize(
				chomp.SepPair(chomp.Alpha(), chomp.Tag(tt.sep), chomp.Alpha())).Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.rem, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestConsumed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		sep   string
		rem   string
		ext   chomp.Tuple2[string, chomp.Tuple2[string, string]]
	}{
		{
			name:  "Ascii",
			input: "Hello, World!",
			sep:   ", ",
			rem:   "!",
			ext: chomp.Tuple2[string, chomp.Tuple2[string, string]]{
				First:  "Hello, World",
				Second: chomp.Tuple2[string, string]{First: "Hello", Second: "World"},
			},
		},
		{
			name:  "Unicode",
			input: "こんにちは、世界！",
			sep:   "、",
			rem:   "！",
			ext: chomp.Tuple2[string, chomp.Tuple2[string, string]]{
				First:  "こんにちは、世界",
				Second: chomp.Tuple2[string, string]{First: "こんにちは", Second: "世界"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Consumed(
				chomp.SepPair(chomp.Alpha(), chomp.Tag(tt.sep), chomp.Alpha())).Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.rem, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestEof(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Eof().Run("")

	require.NoError(t, err)
	assert.Empty(t, rem)
	assert.Empty(t, ext)
}

func TestEofAfterParsing(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Pair(chomp.Tag("Hello"), chomp.Eof()).Run("Hello")

	require.NoError(t, err)
	assert.Empty(t, rem)
	assert.Equal(t, "Hello", ext.First)
	assert.Empty(t, ext.Second)
}

func TestAllConsuming(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello",
			ext:   "Hello",
		},
		{
			name:  "Unicode",
			input: "こんにちは",
			ext:   "こんにちは",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.AllConsuming(chomp.Tag(tt.input)).Run(tt.input)

			require.NoError(t, err)
			assert.Empty(t, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestAllConsumingRemainingInput(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.AllConsuming(chomp.Tag("Hello")).Run("Hello, World!")
	require.Error(t, err)
}

func TestRest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello, World!",
			ext:   "Hello, World!",
		},
		{
			name:  "Unicode",
			input: "こんにちは、世界！",
			ext:   "こんにちは、世界！",
		},
		{
			name:  "Empty",
			input: "",
			ext:   "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Rest().Run(tt.input)

			require.NoError(t, err)
			assert.Empty(t, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

func TestValue(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Value(chomp.Tag("true"), true).Run("true remaining")

	require.NoError(t, err)
	assert.Equal(t, " remaining", rem)
	assert.True(t, ext)
}

func TestCond(t *testing.T) {
	t.Parallel()

	t.Run("True", func(t *testing.T) {
		t.Parallel()
		rem, ext, err := chomp.Cond(true, chomp.Tag("Hello")).Run("Hello, World!")

		require.NoError(t, err)
		assert.Equal(t, ", World!", rem)
		assert.Equal(t, "Hello", ext)
	})

	t.Run("False", func(t *testing.T) {
		t.Parallel()
		rem, ext, err := chomp.Cond(false, chomp.Tag("Hello")).Run("Hello, World!")

		require.NoError(t, err)
		assert.Equal(t, "Hello, World!", rem)
		assert.Empty(t, ext)
	})
}

func TestCut(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Cut(chomp.Tag("Hello")).Run("Hello, World!")

	require.NoError(t, err)
	assert.Equal(t, ", World!", rem)
	assert.Equal(t, "Hello", ext)
}

func TestCutPreventsBacktracking(t *testing.T) {
	t.Parallel()

	// Without Cut, First would try the second alternative and succeed
	// With Cut, once "if" matches, failure on "(" is fatal - no backtracking
	_, _, err := chomp.First(
		chomp.Flatten(chomp.All(
			chomp.Tag("if"),
			chomp.Cut(chomp.Tag("(")))),
		chomp.Tag("if x")).Run("if x")

	require.Error(t, err)

	var cutErr chomp.CutError
	require.ErrorAs(t, err, &cutErr)
}

func TestCutAllowsBacktrackingBeforeCut(t *testing.T) {
	t.Parallel()

	// If the first alternative fails BEFORE the Cut point, backtracking should still work
	rem, ext, err := chomp.First(
		chomp.Flatten(chomp.All(
			chomp.Tag("while"),
			chomp.Cut(chomp.Tag("(")))),
		chomp.Tag("if")).Run("if x")

	require.NoError(t, err)
	assert.Equal(t, " x", rem)
	assert.Equal(t, "if", ext)
}

// discard drops the output of a combinator, so combinators with differing
// return types can share a test table.
func discard[T any](c chomp.Combinator[T]) chomp.Combinator[string] {
	return chomp.Value(c, "")
}

func TestCutIsNeverDiscarded(t *testing.T) {
	t.Parallel()

	// Once "if" matches, a missing "(" is fatal
	stmt := chomp.Flatten(chomp.All(chomp.Tag("if"), chomp.Cut(chomp.Tag("("))))
	count := func(acc int, _ string) int { return acc + 1 }

	tests := []struct {
		name   string
		parser chomp.Combinator[string]
		input  string
		err    string
	}{
		{
			name:   "Opt",
			parser: chomp.Opt(stmt),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "PeekNot",
			parser: chomp.PeekNot(stmt),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "Many",
			parser: discard(chomp.Many(stmt)),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "ManyNZeroMinimum",
			parser: discard(chomp.ManyN(stmt, 0)),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "RepeatRange",
			parser: discard(chomp.RepeatRange(stmt, 1, 3)),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "ManyCount",
			parser: discard(chomp.ManyCount(stmt)),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "ManyCount0",
			parser: discard(chomp.ManyCount0(stmt)),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "FoldMany",
			parser: discard(chomp.FoldMany(stmt, 0, count)),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "FoldMany0",
			parser: discard(chomp.FoldMany0(stmt, 0, count)),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "SeparatedListElement",
			parser: discard(chomp.SeparatedList(stmt, chomp.Tag(","))),
			input:  "if(,if x",
			err:    `chomp: parse error at line 1, column 7 (offset 6): expected "("`,
		},
		{
			name:   "SeparatedListSeparator",
			parser: discard(chomp.SeparatedList(chomp.Tag("a"), stmt)),
			input:  "aif x",
			err:    `chomp: parse error at line 1, column 4 (offset 3): expected "("`,
		},
		{
			name:   "SeparatedList0FirstElement",
			parser: discard(chomp.SeparatedList0(stmt, chomp.Tag(","))),
			input:  "if x",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "SeparatedList0Element",
			parser: discard(chomp.SeparatedList0(stmt, chomp.Tag(","))),
			input:  "if(,if x",
			err:    `chomp: parse error at line 1, column 7 (offset 6): expected "("`,
		},
		{
			name:   "SeparatedList0Separator",
			parser: discard(chomp.SeparatedList0(chomp.Tag("a"), stmt)),
			input:  "aif x",
			err:    `chomp: parse error at line 1, column 4 (offset 3): expected "("`,
		},
		{
			name:   "ManyTillTerminator",
			parser: discard(chomp.ManyTill(chomp.AnyChar(), stmt)),
			input:  "aif xif(",
			err:    `chomp: parse error at line 1, column 4 (offset 3): expected "("`,
		},
		{
			name:   "ManyTill0Terminator",
			parser: discard(chomp.ManyTill0(chomp.AnyChar(), stmt)),
			input:  "if xif(",
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected "("`,
		},
		{
			name:   "EscapedNormal",
			parser: chomp.Escaped(stmt, '\\', chomp.OneOf("n")),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "EscapedEscapable",
			parser: chomp.Escaped(chomp.Alpha(), '\\', chomp.Cut(chomp.Char('n'))),
			input:  `a\z`,
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected 'n'`,
		},
		{
			name:   "EscapedTransformNormal",
			parser: chomp.EscapedTransform(stmt, '\\', chomp.OneOf("n")),
			input:  "if(if x",
			err:    `chomp: parse error at line 1, column 6 (offset 5): expected "("`,
		},
		{
			name:   "EscapedTransformTransform",
			parser: chomp.EscapedTransform(chomp.Alpha(), '\\', chomp.Cut(chomp.Char('n'))),
			input:  `a\z`,
			err:    `chomp: parse error at line 1, column 3 (offset 2): expected 'n'`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rem, ext, err := tt.parser.Run(tt.input)

			var cutErr chomp.CutError
			require.ErrorAs(t, err, &cutErr)
			require.EqualError(t, err, tt.err)
			assert.Equal(t, tt.input, rem)
			assert.Empty(t, ext)
		})
	}
}

func TestCutReportsPriorMatchCount(t *testing.T) {
	t.Parallel()

	stmt := chomp.Flatten(chomp.All(chomp.Tag("if"), chomp.Cut(chomp.Tag("("))))
	count := func(acc int, _ string) int { return acc + 1 }

	tests := []struct {
		name   string
		parser chomp.Combinator[string]
	}{
		{name: "Many", parser: discard(chomp.Many(stmt))},
		{name: "RepeatRange", parser: discard(chomp.RepeatRange(stmt, 1, 3))},
		{name: "ManyCount", parser: discard(chomp.ManyCount(stmt))},
		{name: "FoldMany", parser: discard(chomp.FoldMany(stmt, 0, count))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := tt.parser.Run("if(if(if x")

			var rangedErr chomp.RangedParserError
			require.ErrorAs(t, err, &rangedErr)
			assert.Equal(t, 2, rangedErr.Exec.Count)
		})
	}
}

func TestPeekNot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		tag   string
	}{
		{
			name:  "Ascii",
			input: "World!",
			tag:   "Hello",
		},
		{
			name:  "Unicode",
			input: "おはよう",
			tag:   "こんにちは",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.PeekNot(chomp.Tag(tt.tag)).Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.input, rem)
			assert.Empty(t, ext)
		})
	}
}

func TestPeekNotFails(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.PeekNot(chomp.Tag("Hello")).Run("Hello, World!")
	require.Error(t, err)
}
