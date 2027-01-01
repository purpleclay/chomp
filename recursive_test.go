package chomp_test

import (
	"testing"

	"github.com/purpleclay/chomp"
)

func nestedDigits(self chomp.Combinator[string]) chomp.Combinator[string] {
	return chomp.First(chomp.Digit(), chomp.Delimited(chomp.Tag("("), self, chomp.Tag(")")))
}

func namedDigits(s chomp.State) (chomp.State, string, error) {
	return nestedDigits(namedDigits)(s)
}

var recursiveDigits = chomp.Recursive(nestedDigits)

func TestRecursive(t *testing.T) {
	t.Parallel()

	calls := 0
	parser := chomp.Recursive(func(self chomp.Combinator[string]) chomp.Combinator[string] {
		calls++
		return nestedDigits(self)
	})
	assertEqual(t, 1, calls)
	for _, input := range []string{"42", "((42)) rest", "(((7)))", "(x)", "((1)", "()", ""} {
		wantRem, wantValue, wantErr := chomp.Combinator[string](namedDigits).Run(input)
		rem, value, err := parser.Run(input)
		assertEqual(t, wantRem, rem)
		assertEqual(t, wantValue, value)
		assertEqual(t, wantErr, err)
	}
	assertEqual(t, 1, calls)
	assertFailureNonConsuming(t, "Recursive", "((42)", parser.Run)
}

func TestRecursiveConstruction(t *testing.T) {
	defer func() {
		assertEqual[any](t, "chomp: recursive parser called during construction", recover())
	}()
	chomp.Recursive(func(self chomp.Combinator[string]) chomp.Combinator[string] {
		_, _, _ = self.Run("42")
		return chomp.Digit()
	})
}

func TestRecursiveConcurrent(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"42!", "(42)!", "((42))!", "(((42)))!"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			rem, value, err := recursiveDigits.Run(input)
			if err != nil {
				t.Fatal(err)
			}
			assertEqual(t, "!", rem)
			assertEqual(t, "42", value)
		})
	}
}

func BenchmarkRecursive(b *testing.B) {
	for name, parser := range map[string]chomp.Combinator[string]{"Named": namedDigits, "Recursive": recursiveDigits} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, _, err := parser.Run("((((42)))) rest"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
