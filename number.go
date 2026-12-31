package chomp

import (
	"strconv"
	"strings"
)

// asciiDigits matches only the digits that strconv accepts, unlike [Digit].
var asciiDigits = While(Named("is_digit", func(r rune) bool {
	return r >= '0' && r <= '9'
}))

// sign matches an optional '+' or '-'.
func sign(s State) (State, string, error) {
	rest := s.Rest()
	if rest != "" && (rest[0] == '+' || rest[0] == '-') {
		return s.Advance(1), rest[:1], nil
	}
	return s, "", nil
}

// optional matches one of the lead characters followed by c, or nothing. [Opt]
// would do the same, but creates an error only to discard it.
func optional(lead string, c Combinator[string]) Combinator[string] {
	return func(s State) (State, string, error) {
		rest := s.Rest()
		if rest == "" || strings.IndexByte(lead, rest[0]) == -1 {
			return s, "", nil
		}

		rem, _, err := c(s.Advance(1))
		if err != nil {
			return s, "", nil //nolint:nilerr // an incomplete part is left unread
		}
		return rem, rem.since(s), nil
	}
}

// Int matches a whole number with an optional '+' or '-' sign. Only ASCII
// digits match, and leading zeros are allowed. A number that doesn't fit within
// an int64 is an error, reachable as [strconv.ErrRange] via errors.Is.
//
//	chomp.Int().Run("-42px")
//	// ("px", -42, nil)
func Int() Combinator[int64] {
	return MapRes(Recognize(Preceded(sign, asciiDigits)), func(in string) (int64, error) {
		return strconv.ParseInt(in, 10, 64)
	})
}

// Uint matches a whole number without a sign. Only ASCII digits match, and
// leading zeros are allowed. A number that doesn't fit within a uint64 is an
// error, reachable as [strconv.ErrRange] via errors.Is.
//
//	chomp.Uint().Run("42px")
//	// ("px", 42, nil)
func Uint() Combinator[uint64] {
	return MapRes(asciiDigits, func(in string) (uint64, error) {
		return strconv.ParseUint(in, 10, 64)
	})
}

// Float matches a number with an optional '+' or '-' sign, decimal part and
// exponent. Only ASCII digits match, and leading zeros are allowed. A decimal
// point needs a digit on both sides: ".5" fails, while "5." leaves the point
// unread. An incomplete exponent is also left unread. NaN and Inf don't match. A
// number that doesn't fit within a float64 is an error, reachable as
// [strconv.ErrRange] via errors.Is.
//
//	chomp.Float().Run("-1.5e-3px")
//	// ("px", -0.0015, nil)
func Float() Combinator[float64] {
	number := Pair(
		Preceded(sign, asciiDigits),
		Pair(
			optional(".", asciiDigits),
			optional("eE", Preceded(sign, asciiDigits))))

	return MapRes(Recognize(number), func(in string) (float64, error) {
		return strconv.ParseFloat(in, 64)
	})
}

// HexUint matches a hexadecimal number that starts with "0x" or "0X". A number
// that doesn't fit within a uint64 is an error, reachable as [strconv.ErrRange]
// via errors.Is.
//
//	chomp.HexUint().Run("0xFF")
//	// ("", 255, nil)
func HexUint() Combinator[uint64] {
	return prefixedUint("0x", HexDigit(), 16)
}

// OctUint matches an octal number that starts with "0o" or "0O". A number that
// doesn't fit within a uint64 is an error, reachable as [strconv.ErrRange] via
// errors.Is.
//
//	chomp.OctUint().Run("0o17")
//	// ("", 15, nil)
func OctUint() Combinator[uint64] {
	return prefixedUint("0o", OctalDigit(), 8)
}

// BinUint matches a binary number that starts with "0b" or "0B". A number that
// doesn't fit within a uint64 is an error, reachable as [strconv.ErrRange] via
// errors.Is.
//
//	chomp.BinUint().Run("0b101")
//	// ("", 5, nil)
func BinUint() Combinator[uint64] {
	return prefixedUint("0b", BinaryDigit(), 2)
}

func prefixedUint(prefix string, digits Combinator[string], base int) Combinator[uint64] {
	return MapRes(Preceded(TagNoCase(prefix), digits), func(in string) (uint64, error) {
		return strconv.ParseUint(in, base, 64)
	})
}
