package chomp_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/purpleclay/chomp"
)

func TestMap(t *testing.T) {
	t.Parallel()

	type Coord struct {
		X int
		Y int
	}

	_, out, err := chomp.Map(
		chomp.SepPair(chomp.While(chomp.IsDigit), chomp.Tag(","), chomp.While(chomp.IsDigit)),
		func(in chomp.Tuple2[string, string]) Coord {
			x, _ := strconv.Atoi(in.First)
			y, _ := strconv.Atoi(in.Second)

			return Coord{X: x, Y: y}
		},
	).Run("1,2")

	requireNoError(t, err)
	assertEqual(t, 1, out.X)
	assertEqual(t, 2, out.Y)
}

func TestMapRes(t *testing.T) {
	t.Parallel()

	rem, out, err := chomp.MapRes(chomp.Digit(), strconv.Atoi).Run("123abc")

	requireNoError(t, err)
	assertEqual(t, "abc", rem)
	assertEqual(t, 123, out)
}

func TestMapResMapperFails(t *testing.T) {
	t.Parallel()

	rem, out, err := chomp.MapRes(chomp.Digit(), strconv.Atoi).Run("99999999999999999999")
	requireError(t, err)
	assertEqual(t, "99999999999999999999", rem)
	assertEqualf(t, 0, out, "failure must produce the zero value, not the mapper's partial result")

	var numErr *strconv.NumError
	requireErrorAs(t, err, &numErr)
	requireErrorIs(t, err, strconv.ErrRange)

	var pe chomp.CombinatorParseError
	requireErrorAs(t, err, &pe)
	assertEqual(t, 0, pe.Offset())
	assertNotContains(t, err.Error(), "\n")
}

func TestOpt(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Opt(chomp.Tag("the")).Run("dark knight")

	requireNoError(t, err)
	assertEqual(t, "dark knight", rem)
	assertEqual(t, "", ext)
}

func TestOptNeverTrustsInnerRemOnFailure(t *testing.T) {
	t.Parallel()

	t.Run("ReproducesRoadmapIssue", func(t *testing.T) {
		t.Parallel()

		rem, ext, err := chomp.Opt(chomp.Pair(chomp.Tag("a"), chomp.Tag("b"))).Run("ac")

		requireNoError(t, err)
		assertEqual(t, "ac", rem)
		assertEqual(t, chomp.Tuple2[string, string]{}, ext)
	})

	t.Run("SepPair", func(t *testing.T) {
		t.Parallel()

		rem, ext, err := chomp.Opt(chomp.SepPair(chomp.Tag("Hello"), chomp.Tag(", "), chomp.Tag("World"))).Run("HelloWorld")

		requireNoError(t, err)
		assertEqual(t, "HelloWorld", rem)
		assertEqual(t, chomp.Tuple2[string, string]{}, ext)
	})

	t.Run("Many", func(t *testing.T) {
		t.Parallel()

		rem, ext, err := chomp.Opt(chomp.Many(chomp.Tag("a"))).Run("xyz")

		requireNoError(t, err)
		assertEqual(t, "xyz", rem)
		assertEqual(t, []string(nil), ext)
	})

	t.Run("NonConformingInner", func(t *testing.T) {
		t.Parallel()

		// Deliberately violates the combinator contract by returning a
		// partially-consumed remainder on failure, to prove Opt itself
		// never trusts an inner combinator's rem when it errors, rather
		// than relying on the inner combinator to behave.
		var nonConforming chomp.Combinator[string] = func(s chomp.State) (chomp.State, string, error) {
			return s.Advance(1), "", errors.New("boom")
		}

		rem, ext, err := chomp.Opt(nonConforming).Run("abc")

		requireNoError(t, err)
		assertEqual(t, "abc", rem)
		assertEqual(t, "", ext)
	})
}

func TestS(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.S(chomp.Tag("hello")).Run("hello and good morning")

	requireNoError(t, err)
	assertEqual(t, " and good morning", rem)
	requireLen(t, ext, 1)
	assertEqual(t, "hello", ext[0])
}

func TestI(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.I(
		chomp.Repeat(chomp.Terminated(chomp.Until(" "), chomp.Tag(" ")), 3),
		1).Run("hello and good morning")

	requireNoError(t, err)
	assertEqual(t, "morning", rem)
	assertEqual(t, "and", ext)
}

func TestPeek(t *testing.T) {
	t.Parallel()
	rem, ext, err := chomp.Peek(chomp.Tag("Hello")).Run("Hello and Good Morning!")

	requireNoError(t, err)
	assertEqual(t, "Hello and Good Morning!", rem)
	assertEqual(t, "Hello", ext)
}

func TestPeekUsingSequence(t *testing.T) {
	t.Parallel()
	rem, ext, err := chomp.Peek(
		chomp.Many(chomp.Terminated(chomp.Until(" "), chomp.Tag(" "))),
	).Run("Hello and Good Morning!")

	requireNoError(t, err)
	assertEqual(t, "Hello and Good Morning!", rem)
	assertEqual(t, []string{"Hello", "and", "Good"}, ext)
}

func TestFlatten(t *testing.T) {
	t.Parallel()

	rem, ext, err := chomp.Flatten(
		chomp.Many(chomp.Parentheses()),
	).Run("(H)(el)(lo) and Good Morning!")

	requireNoError(t, err)
	assertEqual(t, " and Good Morning!", rem)
	assertEqual(t, "Hello", ext)
}
