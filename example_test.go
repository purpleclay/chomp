package chomp_test

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/purpleclay/chomp"
)

func Example_errorMessages() {
	version := chomp.Label("version", chomp.SepPair(chomp.Digit(), chomp.Tag("."), chomp.Digit()))

	_, _, err := chomp.Preceded(chomp.Tag("version = "), version).Run("version = 1.x")
	fmt.Println(err)

	var pe chomp.CombinatorParseError
	if errors.As(err, &pe) {
		fmt.Println(pe.Snippet())
	}
	// Output:
	// chomp: parse error at line 1, column 13 (offset 12): expected digit while parsing version
	//   |
	// 1 | version = 1.x
	//   |             ^ expected digit while parsing version
}

// sum adds up a list of numbers, where any item can be another list. A function
// with the same signature as a combinator can refer to itself by name.
func sum(s chomp.State) (chomp.State, int, error) {
	return chomp.First(
		chomp.MapRes(chomp.Digit(), strconv.Atoi),
		chomp.Map(
			chomp.Delimited(chomp.Tag("["), chomp.SeparatedList(sum, chomp.Tag(",")), chomp.Tag("]")),
			func(items []int) int {
				total := 0
				for _, item := range items {
					total += item
				}
				return total
			}),
	)(s)
}

func Example_recursion() {
	_, total, err := chomp.Combinator[int](sum).Run("[1,[2,3],[[4]]]")
	fmt.Println(total, err)
	// Output: 10 <nil>
}
