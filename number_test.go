package chomp_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/purpleclay/chomp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type numberTest[T any] struct {
	input string
	rem   string
	ext   T
}

func assertNumbers[T any](t *testing.T, c chomp.Combinator[T], tests []numberTest[T]) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			rem, ext, err := c.Run(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.rem, rem)
			assert.Equal(t, tt.ext, ext)
		})
	}
}

type numberFailure struct {
	input  string
	offset int
	want   string
}

func assertNumberFailures[T any](t *testing.T, c chomp.Combinator[T], tests []numberFailure) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			assertFailureNonConsuming(t, "Number", tt.input, c.Run)

			_, _, err := c.Run(tt.input)
			var pe chomp.CombinatorParseError
			require.ErrorAs(t, err, &pe)
			assert.Equal(t, tt.offset, pe.Offset())
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func assertOutOfRange[T any](t *testing.T, c chomp.Combinator[T], inputs ...string) {
	t.Helper()

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			assertFailureNonConsuming(t, "Number", " "+input, chomp.Preceded(chomp.Space(), c).Run)

			_, _, err := chomp.Preceded(chomp.Space(), c).Run(" " + input)
			require.ErrorIs(t, err, strconv.ErrRange)

			var pe chomp.CombinatorParseError
			require.ErrorAs(t, err, &pe)
			assert.Equal(t, 1, pe.Offset(), "must report the start of the number")
		})
	}
}

func TestInt(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.Int(), []numberTest[int64]{
		{input: "42", ext: 42},
		{input: "-42px", rem: "px", ext: -42},
		{input: "+7", ext: 7},
		{input: "007", ext: 7},
		{input: "1.5", rem: ".5", ext: 1},
		{input: "1_000", rem: "_000", ext: 1},
		{input: "4٢", rem: "٢", ext: 4},
		{input: "9223372036854775807", ext: math.MaxInt64},
		{input: "-9223372036854775808", ext: math.MinInt64},
	})
}

func TestIntFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.Int(), []numberFailure{
		{input: "", want: "expected digit"},
		{input: "abc", want: "expected digit"},
		{input: "٤٢", want: "expected digit"},
		{input: "-", offset: 1, want: "expected digit"},
		{input: "- 1", offset: 1, want: "expected digit"},
		{input: "--1", offset: 1, want: "expected digit"},
	})
}

func TestIntOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.Int(), "9223372036854775808", "-9223372036854775809")
}

func TestUint(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.Uint(), []numberTest[uint64]{
		{input: "0", ext: 0},
		{input: "42px", rem: "px", ext: 42},
		{input: "007", ext: 7},
		{input: "18446744073709551615", ext: math.MaxUint64},
	})
}

func TestUintFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.Uint(), []numberFailure{
		{input: "", want: "expected digit"},
		{input: "٤٢", want: "expected digit"},
		{input: "-1", want: "expected digit"},
		{input: "+1", want: "expected digit"},
	})
}

func TestUintOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.Uint(), "18446744073709551616")
}

func TestFloat(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.Float(), []numberTest[float64]{
		{input: "3.14", ext: 3.14},
		{input: "-1.5e-3", ext: -0.0015},
		{input: "+2.5", ext: 2.5},
		{input: "1", ext: 1},
		{input: "007.50", ext: 7.5},
		{input: "1e3", ext: 1000},
		{input: "1E+3", ext: 1000},
		{input: "5.", rem: ".", ext: 5},
		{input: "1.e3", rem: ".e3", ext: 1},
		{input: "1e", rem: "e", ext: 1},
		{input: "1e+", rem: "e+", ext: 1},
		{input: "1.2.3", rem: ".3", ext: 1.2},
		{input: "1_000", rem: "_000", ext: 1},
		{input: "1.٢", rem: ".٢", ext: 1},
	})
}

func TestFloatFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.Float(), []numberFailure{
		{input: "", want: "expected digit"},
		{input: ".5", want: "expected digit"},
		{input: "-.5", offset: 1, want: "expected digit"},
		{input: "e3", want: "expected digit"},
		{input: "NaN", want: "expected digit"},
		{input: "Inf", want: "expected digit"},
		{input: "-Inf", offset: 1, want: "expected digit"},
	})
}

func TestFloatOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.Float(), "1e999", "-1e999")
}

func TestHexUint(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.HexUint(), []numberTest[uint64]{
		{input: "0xFF", ext: 255},
		{input: "0Xfg", rem: "g", ext: 15},
		{input: "0x00", ext: 0},
		{input: "0xFFFFFFFFFFFFFFFF", ext: math.MaxUint64},
	})
}

func TestHexUintFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.HexUint(), []numberFailure{
		{input: "", want: `expected "0x"`},
		{input: "FF", want: `expected "0x"`},
		{input: "-0xFF", want: `expected "0x"`},
		{input: "0x", offset: 2, want: "expected hex digit"},
		{input: "0xg", offset: 2, want: "expected hex digit"},
	})
}

func TestHexUintOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.HexUint(), "0x10000000000000000")
}

func TestOctUint(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.OctUint(), []numberTest[uint64]{
		{input: "0o17", ext: 15},
		{input: "0O178", rem: "8", ext: 15},
		{input: "0o1777777777777777777777", ext: math.MaxUint64},
	})
}

func TestOctUintFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.OctUint(), []numberFailure{
		{input: "017", want: `expected "0o"`},
		{input: "0o8", offset: 2, want: "expected octal digit"},
	})
}

func TestOctUintOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.OctUint(), "0o2000000000000000000000")
}

func TestBinUint(t *testing.T) {
	t.Parallel()

	assertNumbers(t, chomp.BinUint(), []numberTest[uint64]{
		{input: "0b101", ext: 5},
		{input: "0B102", rem: "2", ext: 2},
		{input: "0b1111111111111111111111111111111111111111111111111111111111111111", ext: math.MaxUint64},
	})
}

func TestBinUintFailure(t *testing.T) {
	t.Parallel()

	assertNumberFailures(t, chomp.BinUint(), []numberFailure{
		{input: "101", want: `expected "0b"`},
		{input: "0b2", offset: 2, want: "expected binary digit"},
	})
}

func TestBinUintOutOfRange(t *testing.T) {
	t.Parallel()

	assertOutOfRange(t, chomp.BinUint(), "0b10000000000000000000000000000000000000000000000000000000000000000")
}
