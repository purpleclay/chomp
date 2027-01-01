package chomp_test

import (
	"testing"

	"github.com/purpleclay/chomp"
)

func TestAlpha(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello123",
			rem:   "123",
			ext:   "Hello",
		},
		{
			name:  "Unicode",
			input: "こんにちは123",
			rem:   "123",
			ext:   "こんにちは",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Alpha().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestAlpha0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Alpha0().Run("123Hello")

	requireNoError(t, err)
	assertEqual(t, "123Hello", rem)
	assertEqual(t, "", ext)
}

func TestDigit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "123abc",
			rem:   "abc",
			ext:   "123",
		},
		{
			name:  "Unicode",
			input: "123あいう",
			rem:   "あいう",
			ext:   "123",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Digit().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestDigit0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Digit0().Run("abc123")

	requireNoError(t, err)
	assertEqual(t, "abc123", rem)
	assertEqual(t, "", ext)
}

func TestAlphanumeric(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Hello123!",
			rem:   "!",
			ext:   "Hello123",
		},
		{
			name:  "Unicode",
			input: "こんにちは123!",
			rem:   "!",
			ext:   "こんにちは123",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.Alphanumeric().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestAlphanumeric0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Alphanumeric0().Run("!Hello123")

	requireNoError(t, err)
	assertEqual(t, "!Hello123", rem)
	assertEqual(t, "", ext)
}

func TestSpace(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Space().Run("   \tHello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "   \t", ext)
}

func TestSpace0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Space0().Run("Hello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "", ext)
}

func TestMultispace(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Multispace().Run("  \n\t\rHello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "  \n\t\r", ext)
}

func TestMultispace0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Multispace0().Run("Hello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "", ext)
}

func TestHexDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.HexDigit().Run("1a2B3cFf rest")

	requireNoError(t, err)
	assertEqual(t, " rest", rem)
	assertEqual(t, "1a2B3cFf", ext)
}

func TestHexDigit0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.HexDigit0().Run("xyz")

	requireNoError(t, err)
	assertEqual(t, "xyz", rem)
	assertEqual(t, "", ext)
}

func TestOctalDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.OctalDigit().Run("01onal")

	requireNoError(t, err)
	assertEqual(t, "onal", rem)
	assertEqual(t, "01", ext)
}

func TestOctalDigit0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.OctalDigit0().Run("89")

	requireNoError(t, err)
	assertEqual(t, "89", rem)
	assertEqual(t, "", ext)
}

func TestBinaryDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.BinaryDigit().Run("1010 rest")

	requireNoError(t, err)
	assertEqual(t, " rest", rem)
	assertEqual(t, "1010", ext)
}

func TestBinaryDigit0(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.BinaryDigit0().Run("234")

	requireNoError(t, err)
	assertEqual(t, "234", rem)
	assertEqual(t, "", ext)
}

func TestNewline(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Newline().Run("\nHello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "\n", ext)
}

func TestTab(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Tab().Run("\tHello")

	requireNoError(t, err)
	assertEqual(t, "Hello", rem)
	assertEqual(t, "\t", ext)
}

func TestNotLineEnding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "WithNewline",
			input: "Hello, World!\nNext line",
			rem:   "\nNext line",
			ext:   "Hello, World!",
		},
		{
			name:  "WithCarriageReturn",
			input: "Hello, World!\rNext line",
			rem:   "\rNext line",
			ext:   "Hello, World!",
		},
		{
			name:  "Unicode",
			input: "こんにちは\n次の行",
			rem:   "\n次の行",
			ext:   "こんにちは",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.NotLineEnding().Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Happy New Year. Welcome 2024",
			rem:   " New Year. Welcome 2024",
			ext:   "Happy",
		},
		{
			name:  "Unicode",
			input: "あけましておめでとう。ようこそ 2024 年",
			rem:   "。ようこそ 2024 年",
			ext:   "あけましておめでとう",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.While(chomp.IsLetter).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "2024 adventure awaits",
			rem:   " adventure awaits",
			ext:   "2024",
		},
		{
			name:  "Unicode",
			input: "2024 年の冒険が待っています",
			rem:   " 年の冒険が待っています",
			ext:   "2024",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.WhileN(chomp.IsDigit, 2).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileNM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "2024 adventure awaits",
			rem:   " adventure awaits",
			ext:   "2024",
		},
		{
			name:  "Unicode",
			input: "2024 年の冒険が待っています",
			rem:   " 年の冒険が待っています",
			ext:   "2024",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.WhileNM(chomp.IsDigit, 1, 8).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileNot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "Happy New Year. Welcome 2024",
			rem:   "2024",
			ext:   "Happy New Year. Welcome ",
		},
		{
			name:  "Unicode",
			input: "あけましておめでとう。ようこそ 2024 年",
			rem:   "2024 年",
			ext:   "あけましておめでとう。ようこそ ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.WhileNot(chomp.IsDigit).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileNotN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "2024 adventure awaits",
			rem:   "adventure awaits",
			ext:   "2024 ",
		},
		{
			name:  "Unicode",
			input: "2024 年の冒険が待っています",
			rem:   "年の冒険が待っています",
			ext:   "2024 ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.WhileNotN(chomp.IsLetter, 2).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileNotNM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		rem   string
		ext   string
	}{
		{
			name:  "Ascii",
			input: "2024 adventure awaits",
			rem:   "adventure awaits",
			ext:   "2024 ",
		},
		{
			name:  "Unicode",
			input: "2024 年の冒険が待っています",
			rem:   "年の冒険が待っています",
			ext:   "2024 ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rem, ext, err := chomp.WhileNotNM(chomp.IsLetter, 1, 8).Run(tt.input)

			requireNoError(t, err)
			assertEqual(t, tt.rem, rem)
			assertEqual(t, tt.ext, ext)
		})
	}
}

func TestWhileNMultiByteBoundary(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.WhileN(chomp.IsLetter, 6).Run("héllo")

	requireError(t, err)

	var rangedErr chomp.RangedParserError
	requireErrorAs(t, err, &rangedErr)
	assertEqualf(t, 5, rangedErr.Exec.Count, "count must report runes, not bytes")
}

func TestWhileNMMultiByteBoundary(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.WhileNM(chomp.IsLetter, 1, 5).Run("héllo")

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, "héllo", ext)
}

func TestWhileNotNMultiByteBoundary(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.WhileNotN(chomp.IsDigit, 6).Run("héllo")

	requireError(t, err)

	var rangedErr chomp.RangedParserError
	requireErrorAs(t, err, &rangedErr)
	assertEqualf(t, 5, rangedErr.Exec.Count, "count must report runes, not bytes")
}

func TestWhileNotNMMultiByteBoundary(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.WhileNotNM(chomp.IsDigit, 1, 5).Run("héllo")

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, "héllo", ext)
}

// matchAllPredicate matches every decoded rune, including the replacement
// character (U+FFFD) that invalid UTF-8 decodes to.
type matchAllPredicate struct{}

func (matchAllPredicate) Match(_ rune) bool { return true }
func (matchAllPredicate) String() string    { return "match_all" }

func TestWhileNInvalidUTF8DoesNotPanic(t *testing.T) {
	t.Parallel()

	invalid := "\xff\xff\xff\xff\xff"

	rem, ext, err := chomp.WhileN(matchAllPredicate{}, 1).Run(invalid)

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, invalid, ext)
}

func TestWhileNMInvalidUTF8DoesNotPanic(t *testing.T) {
	t.Parallel()

	invalid := "\xff\xff\xff\xff\xff"

	rem, ext, err := chomp.WhileNM(matchAllPredicate{}, 1, 10).Run(invalid)

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, invalid, ext)
}

func TestWhileNotNInvalidUTF8DoesNotPanic(t *testing.T) {
	t.Parallel()

	invalid := "\xff\xff\xff\xff\xff"

	rem, ext, err := chomp.WhileNotN(chomp.IsDigit, 1).Run(invalid)

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, invalid, ext)
}

func TestWhileNotNMInvalidUTF8DoesNotPanic(t *testing.T) {
	t.Parallel()

	invalid := "\xff\xff\xff\xff\xff"

	rem, ext, err := chomp.WhileNotNM(chomp.IsDigit, 1, 10).Run(invalid)

	requireNoError(t, err)
	assertEqual(t, "", rem)
	assertEqual(t, invalid, ext)
}

func TestAnyDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyDigit().Run("123")

	requireNoError(t, err)
	assertEqual(t, "23", rem)
	assertEqual(t, "1", ext)
}

func TestAnyDigitNoMatch(t *testing.T) {
	t.Parallel()

	_, _, err := chomp.AnyDigit().Run("abc")

	requireError(t, err)
}

func TestAnyLetter(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyLetter().Run("Hello")

	requireNoError(t, err)
	assertEqual(t, "ello", rem)
	assertEqual(t, "H", ext)
}

func TestAnyLetterUnicode(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyLetter().Run("こんにちは")

	requireNoError(t, err)
	assertEqual(t, "んにちは", rem)
	assertEqual(t, "こ", ext)
}

func TestAnyAlphanumeric(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyAlphanumeric().Run("a1!")

	requireNoError(t, err)
	assertEqual(t, "1!", rem)
	assertEqual(t, "a", ext)
}

func TestAnyHexDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyHexDigit().Run("fF0")

	requireNoError(t, err)
	assertEqual(t, "F0", rem)
	assertEqual(t, "f", ext)
}

func TestAnyOctalDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyOctalDigit().Run("752")

	requireNoError(t, err)
	assertEqual(t, "52", rem)
	assertEqual(t, "7", ext)
}

func TestAnyBinaryDigit(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.AnyBinaryDigit().Run("101")

	requireNoError(t, err)
	assertEqual(t, "01", rem)
	assertEqual(t, "1", ext)
}
