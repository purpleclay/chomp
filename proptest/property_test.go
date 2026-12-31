// Package proptest checks rules that must hold however combinators are nested. It
// is a separate module to keep rapid out of chomp's go.mod.
package proptest

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/purpleclay/chomp"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// parser is a randomly built combinator. The text it extracts is always the text
// it consumed.
type parser struct {
	name string
	run  chomp.Combinator[string]
}

// GoString has rapid report a failing parser by name.
func (p parser) GoString() string { return p.name }

var leaves = []parser{
	{`Tag("a")`, chomp.Tag("a")},
	{`Tag("b")`, chomp.Tag("b")},
	{`Tag("ab")`, chomp.Tag("ab")},
	{"AnyChar()", chomp.AnyChar()},
	{"Alpha()", chomp.Alpha()},
	{"Digit0()", chomp.Digit0()},
	{"LineEnding()", chomp.LineEnding()},
}

// nested builds a parser from two others, although some only need the first.
var nested = []func(a, b parser) parser{
	func(a, _ parser) parser {
		return parser{"Opt(" + a.name + ")", chomp.Opt(a.run)}
	},
	func(a, _ parser) parser {
		return parser{"Cut(" + a.name + ")", chomp.Cut(a.run)}
	},
	func(a, _ parser) parser {
		return parser{"Label(" + a.name + ")", chomp.Label("label", a.run)}
	},
	func(a, _ parser) parser {
		return parser{"Many(" + a.name + ")", chomp.Flatten(chomp.Many(a.run))}
	},
	func(a, _ parser) parser {
		return parser{"Repeat(" + a.name + ", 2)", chomp.Flatten(chomp.Repeat(a.run, 2))}
	},
	func(a, b parser) parser {
		return parser{"All(" + a.name + ", " + b.name + ")", chomp.Flatten(chomp.All(a.run, b.run))}
	},
	func(a, b parser) parser {
		return parser{"First(" + a.name + ", " + b.name + ")", chomp.First(a.run, b.run)}
	},
	func(a, b parser) parser {
		return parser{"SeparatedList(" + a.name + ", " + b.name + ")", chomp.Recognize(chomp.SeparatedList(a.run, b.run))}
	},
	func(a, b parser) parser {
		return parser{"ManyTill(" + a.name + ", " + b.name + ")", chomp.Recognize(chomp.ManyTill(a.run, b.run))}
	},
}

func parsers(depth int) *rapid.Generator[parser] {
	leaf := rapid.SampledFrom(leaves)
	if depth == 0 {
		return leaf
	}

	return rapid.OneOf(leaf, rapid.Custom(func(t *rapid.T) parser {
		inner := parsers(depth - 1)
		nest := rapid.SampledFrom(nested).Draw(t, "nest")
		return nest(inner.Draw(t, "a"), inner.Draw(t, "b"))
	}))
}

func drawParser(t *rapid.T, label string) parser {
	return parsers(3).Draw(t, label)
}

// drawText draws from a small alphabet, so that parsers often match. It includes
// every line ending, a multi-byte character and malformed UTF-8.
func drawText(t *rapid.T) string {
	part := rapid.SampledFrom([]string{"a", "b", "1", "é", "\n", "\r\n", "\r", "\xee"})
	return rapid.Custom(func(t *rapid.T) string {
		return strings.Join(rapid.SliceOfN(part, 0, 12).Draw(t, "parts"), "")
	}).Draw(t, "text")
}

// drawState starts part way through its input, as a nested parser would.
func drawState(t *rapid.T) chomp.State {
	const parsed = "a\r\n"
	return chomp.NewState(parsed + drawText(t)).Advance(len(parsed))
}

func isCut(err error) bool {
	var cut chomp.CutError
	return errors.As(err, &cut)
}

func offset(t *rapid.T, err error) int {
	t.Helper()

	var pe chomp.CombinatorParseError
	require.ErrorAs(t, err, &pe)
	return pe.Offset()
}

// result is what a parser returned, with its error reduced to a message.
type result struct {
	rem chomp.State
	ext string
	err string
}

func resultOf(rem chomp.State, ext string, err error) result {
	if err != nil {
		return result{rem, ext, err.Error()}
	}
	return result{rem, ext, ""}
}

func TestFailureConsumesNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, a, b := drawState(t), drawParser(t, "a"), drawParser(t, "b")

		requireFailureConsumesNothing(t, a.name, s, a.run)

		// checked directly, as drawn parsers wrap these in Flatten or Recognize
		requireFailureConsumesNothing(t, "All", s, chomp.All(a.run, b.run))
		requireFailureConsumesNothing(t, "Many", s, chomp.Many(a.run))
		requireFailureConsumesNothing(t, "Repeat", s, chomp.Repeat(a.run, 2))
		requireFailureConsumesNothing(t, "SeparatedList", s, chomp.SeparatedList(a.run, b.run))
		requireFailureConsumesNothing(t, "ManyTill", s, chomp.ManyTill(a.run, b.run))
	})
}

func requireFailureConsumesNothing[T any](t *rapid.T, name string, s chomp.State, c chomp.Combinator[T]) {
	t.Helper()

	rem, ext, err := c(s)
	if err != nil {
		require.Equal(t, s, rem, name)
		require.Zero(t, ext, name)
	}
}

func TestOptOnlyFailsWhenCut(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")

		rem, ext, err := p.run(s)
		want := resultOf(rem, ext, err)
		if err != nil && !isCut(err) {
			want = result{rem: s}
		}

		require.Equal(t, want, resultOf(chomp.Opt(p.run)(s)))
	})
}

func TestPeekConsumesNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")

		_, ext, err := p.run(s)
		require.Equal(t, resultOf(s, ext, err), resultOf(chomp.Peek(p.run)(s)))
	})
}

func TestPeekNotSucceedsOnFailure(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")

		_, _, err := p.run(s)
		wantFailed := err == nil || isCut(err)

		rem, ext, err := chomp.PeekNot(p.run)(s)
		require.Equal(t, wantFailed, err != nil, "failed")
		require.Equal(t, s, rem)
		require.Empty(t, ext)
	})
}

func TestFirstTakesTheFirstMatch(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, a, b := drawState(t), drawParser(t, "a"), drawParser(t, "b")

		wantRem, wantExt, wantErr := a.run(s)
		if wantErr != nil && !isCut(wantErr) {
			wantRem, wantExt, wantErr = b.run(s)
		}

		rem, ext, err := chomp.First(a.run, b.run)(s)
		require.Equal(t, wantErr != nil, err != nil, "failed")
		require.Equal(t, isCut(wantErr), isCut(err), "cut")
		require.Equal(t, wantRem, rem)
		require.Equal(t, wantExt, ext)
	})
}

func TestFirstReportsTheFurthestFailure(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, a, b := drawState(t), drawParser(t, "a"), drawParser(t, "b")

		_, _, errA := a.run(s)
		_, _, errB := b.run(s)
		if errA == nil || errB == nil || isCut(errA) || isCut(errB) {
			return
		}

		_, _, err := chomp.First(a.run, b.run)(s)
		require.Equal(t, max(offset(t, errA), offset(t, errB)), offset(t, err))
	})
}

func TestRepeatMatchesRunningInTurn(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")
		n := rapid.IntRange(0, 5).Draw(t, "n")

		wantRem := s
		var wantExt []string
		var wantErr error
		for range n {
			var ext string
			if wantRem, ext, wantErr = p.run(wantRem); wantErr != nil {
				wantRem, wantExt = s, nil
				break
			}
			wantExt = append(wantExt, ext)
		}

		rem, ext, err := chomp.Repeat(p.run, n)(s)
		require.Equal(t, wantErr != nil, err != nil, "failed")
		require.Equal(t, wantRem, rem)
		require.Equal(t, wantExt, ext)
	})
}

func TestManyConsumesAllItCan(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")

		rem, ext, err := chomp.Many(p.run)(s)
		if err != nil {
			return
		}
		require.Equal(t, s.Rest(), strings.Join(ext, "")+rem.Rest())

		if next, _, err := p.run(rem); err == nil {
			require.Equal(t, rem, next, "stopped where the parser still matches")
		}
	})
}

func TestFlattenUndoesS(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s, p := drawState(t), drawParser(t, "p")

		require.Equal(t, resultOf(p.run(s)), resultOf(chomp.Flatten(chomp.S(p.run))(s)))
	})
}

func TestPositionCountsLinesAndCharacters(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		text := drawText(t)
		n := rapid.IntRange(0, len(text)).Draw(t, "n")

		before := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text[:n])
		wantLine := strings.Count(before, "\n") + 1
		wantCol := utf8.RuneCountInString(before[strings.LastIndex(before, "\n")+1:]) + 1

		line, col := chomp.NewState(text).Advance(n).Position()
		require.Equal(t, wantLine, line, "line")
		require.Equal(t, wantCol, col, "column")
	})
}
