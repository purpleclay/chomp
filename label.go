package chomp

// Label attaches a grammar-level name to any failure beneath c, so an
// error speaks in terms the grammar's author chose rather than internal
// combinator names.
//
// Nested Labels chain outermost-first: Label("manifest", Label("version",
// c)) records Labels: []string{"manifest", "version"} on the underlying
// [CombinatorParseError], rendered by [CombinatorParseError.Error] and
// [CombinatorParseError.Snippet] as "... while parsing manifest > version",
// and by [CombinatorParseError.LogValue] as the "context" field. Any
// newline in name is collapsed to a space, preserving Error's single-line
// guarantee regardless of what the caller passes.
//
//	chomp.Label("version", chomp.Digit()).Run("abc")
//	// (..., "", chomp.CombinatorParseError{..., Labels: []string{"version"}})
func Label[T any](name string, c Combinator[T]) Combinator[T] {
	name = newlineReplacer.Replace(name)

	return func(s State) (State, T, error) {
		rem, out, err := c(s)
		if err != nil {
			var def T
			return s, def, mapParseErrors(err, func(e CombinatorParseError) CombinatorParseError {
				e.Labels = append([]string{name}, e.Labels...)
				return e
			})
		}

		return rem, out, nil
	}
}

// Expect sets what an error says was expected when c fails at the start of its
// input. It replaces the built-in wording, such as the generic message from
// [Verify], along with any [MapRes] message. The mapper's error is still
// reachable via errors.Is/errors.As. A failure further into the input keeps its
// own message, as that is more precise.
//
//	chomp.Expect("a short word", chomp.Verify(chomp.Alpha(), func(s string) bool {
//		return len(s) <= 3
//	})).Run("Hello")
//	// ("Hello", "", error) - expected a short word
func Expect[T any](expected string, c Combinator[T]) Combinator[T] {
	return func(s State) (State, T, error) {
		rem, out, err := c(s)
		if err != nil {
			var def T
			return s, def, mapParseErrors(err, func(e CombinatorParseError) CombinatorParseError {
				if e.Offset() == s.Pos() {
					e.Expected = expected
				}
				return e
			})
		}

		return rem, out, nil
	}
}
