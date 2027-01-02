package chomp

// Recursive builds a parser that can refer to itself. It calls f once, passing
// a reference to the resulting parser. Calling that reference before f returns
// panics. Each recursive step must consume input before calling self.
//
// The result can be shared by goroutines if the parsers built by f can be shared.
//
//	value := chomp.Recursive(func(self chomp.Combinator[string]) chomp.Combinator[string] {
//		return chomp.First(
//			chomp.Digit(),
//			chomp.Delimited(chomp.Tag("("), self, chomp.Tag(")")))
//	})
//	value.Run("((42)) rest")
//	// (" rest", "42", nil)
func Recursive[T any](f func(self Combinator[T]) Combinator[T]) Combinator[T] {
	var parser Combinator[T]
	parser = f(func(s State) (State, T, error) {
		if parser == nil {
			panic("chomp: recursive parser called during construction")
		}
		return parser(s)
	})
	return parser
}
