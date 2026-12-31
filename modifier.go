package chomp

import (
	"fmt"
	"strings"
)

// Map the result of a [Combinator] to any other type
//
//	chomp.Map(
//		chomp.While(chomp.IsDigit),
//		func (in string) int { return len(in) }).Run("123456")
//	// ("", 6, nil)
func Map[S, T any](c Combinator[T], mapper func(in T) S) Combinator[S] {
	return func(s State) (State, S, error) {
		var mapped S

		rem, out, err := c(s)
		if err != nil {
			return s, mapped, err
		}

		mapped = mapper(out)
		return rem, mapped, nil
	}
}

// MapRes maps the result of a [Combinator] through a fallible function -
// like [Map], but the mapper itself can fail. The mapper's error is
// reachable via errors.Is/errors.As on the returned error (through
// [CombinatorParseError.Cause]).
//
//	chomp.MapRes(chomp.Digit(), strconv.Atoi).Run("99999999999999999999")
//	// ("99999999999999999999", 0, error) - errors.Is(err, strconv.ErrRange) is true
func MapRes[S, T any](c Combinator[T], mapper func(in T) (S, error)) Combinator[S] {
	return func(s State) (State, S, error) {
		var mapped S

		rem, out, err := c(s)
		if err != nil {
			return s, mapped, err
		}

		res, mapErr := mapper(out)
		if mapErr != nil {
			return s, mapped, CombinatorParseError{State: s, Cause: mapErr, kind: "map_res"}
		}
		mapped = res

		return rem, mapped, nil
	}
}

// Opt allows a [Combinator] to be optional by discarding its returned
// error and not modifying the input text upon failure. The inner
// combinator's remainder is never trusted on failure, even if it
// partially consumed the input before erroring. A [CutError] is not
// discarded, as it marks the failure as fatal.
//
//	chomp.Opt(chomp.Tag("Hey")).Run("Hello, World!")
//	// ("Hello, World!", "", nil)
func Opt[T any](c Combinator[T]) Combinator[T] {
	return func(s State) (State, T, error) {
		rem, out, err := c(s)
		if err != nil {
			var def T
			if isCut(err) {
				return s, def, err
			}
			return s, def, nil
		}

		return rem, out, nil
	}
}

// S wraps the result of the inner [Combinator] within a string slice.
// Combinators of differing return types can be successfully chained
// together while using this conversion combinator.
//
//	chomp.S(chomp.Until(",")).Run("Hello, World!")
//	// (", World!", []string{"Hello"}, nil)
func S(c Combinator[string]) Combinator[[]string] {
	return func(s State) (State, []string, error) {
		rem, ext, err := c(s)
		if err != nil {
			return s, nil, err
		}

		return rem, []string{ext}, nil
	}
}

// I extracts and returns a single string from the result of the inner
// [Combinator]. Combinators of differing return types can be successfully
// chained together while using this conversion combinator.
//
// The index is checked at runtime, and fails if it is out of range. To pick
// results from a fixed sequence, use [Preceded], [Terminated], [Delimited] or
// [SepPair] instead, which have no index to get wrong.
//
//	chomp.I(chomp.All(
//		chomp.Tag("Hello"),
//		chomp.Tag(", World")), 1).Run("Hello, World!")
//	// ("!", ", World", nil)
func I(c Combinator[[]string], i int) Combinator[string] {
	return func(s State) (State, string, error) {
		rem, ext, err := c(s)
		if err != nil {
			return s, "", err
		}

		if i < 0 || i >= len(ext) {
			return s, "", ParserError{
				Err:  fmt.Errorf("chomp: index %d is out of bounds within string slice of %d elements", i, len(ext)),
				kind: "i",
			}
		}

		return rem, ext[i], nil
	}
}

// Peek will scan the text and apply the [Combinator] without consuming
// any input. Useful if you need to look ahead.
//
//	chomp.Peek(chomp.Tag("Hello")).Run("Hello, World!")
//	// ("Hello, World!", "Hello", nil)
//
//	chomp.Peek(
//		chomp.Many(chomp.Terminated(chomp.Until(" "), chomp.Tag(" "))),
//	).Run("Hello and Good Morning!")
//	// ("Hello and Good Morning!", []string{"Hello", "and", "Good"}, nil)
func Peek[T any](c Combinator[T]) Combinator[T] {
	return func(s State) (State, T, error) {
		_, ext, err := c(s)
		return s, ext, err
	}
}

// Flatten the output from a [Combinator] by joining all extracted values
// into a string.
//
//	chomp.Flatten(
//		chomp.Many(chomp.Parentheses()),
//	).Run("(H)(el)(lo), World!")
//	// (", World!", "Hello", nil)
func Flatten(c Combinator[[]string]) Combinator[string] {
	return func(s State) (State, string, error) {
		rem, ext, err := c(s)
		if err != nil {
			return s, "", ParserError{Err: err, kind: "flatten"}
		}
		return rem, strings.Join(ext, ""), nil
	}
}
