package chomp

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
)

// Combinator is a higher-order function capable of parsing text under a defined
// condition. Combinators can be combined to form more complex parsers. Upon success,
// a combinator will return both the unparsed and parsed [State]. All combinators are
// strict and must parse its input. Any failure to do so should raise a [CombinatorParseError].
//
// Raw invocation c(state) is the composition surface used by combinators calling
// combinators (and custom drivers); its errors are unfinalised and may still
// reference the live input. Use [Combinator.Run] as the string-in/string-out entry
// point, which finalises any error via [Finalize] before returning it.
type Combinator[T any] func(State) (State, T, error)

// Tuple2 holds the results of two combinators matched by [Pair], [SepPair],
// or [Consumed].
type Tuple2[A, B any] struct {
	First  A
	Second B
}

// run is shared by [Combinator.Run].
func run[T any](c func(State) (State, T, error), input string) (string, T, error) { //nolint:ireturn // T is caller-supplied, not an open interface.
	rem, ext, err := c(NewState(input))
	if err != nil {
		return rem.Rest(), ext, Finalize(err)
	}

	return rem.Rest(), ext, nil
}

// Run applies c against input, the sole string-in/string-out entry point.
// Unlike raw invocation c(state), any returned error is passed through
// [Finalize] first.
func (c Combinator[T]) Run(input string) (string, T, error) { //nolint:ireturn // T is caller-supplied, not an open interface.
	return run[T](c, input)
}

// Finalize prepares an error returned by a raw combinator invocation for use
// outside a parse. It is the boundary [Combinator.Run] applies errors to
// before returning them; custom drivers built on raw c(state) invocation
// should apply it at their own boundary.
//
// For every [CombinatorParseError] reached through err's chain (walking
// down through [ParserError], [RangedParserError], [CutError], and
// [AlternativesError], the only wrapper types this package produces), it
// captures the failure's position once and clones Snippet's bounded
// display window into its own backing array, then drops the reference to
// the original input. An escaped error therefore holds O(1) memory
// regardless of input size, rather than pinning the entire input for as
// long as the error lives. Errors outside this closed set are returned
// unchanged. Applying Finalize more than once is a no-op.
func Finalize(err error) error {
	return mapParseErrors(err, CombinatorParseError.finalize)
}

// mapParseErrors applies fn to every [CombinatorParseError] reached by walking
// down through this package's own wrapper error types (an [AlternativesError]
// fans out to each attempted alternative's own error), rebuilding the same
// chain/slice around the updated leaves so Unwrap and errors.As/errors.Is
// behaviour is unaffected. Errors outside this closed set (e.g. [I]'s
// index-out-of-bounds error) are returned unchanged.
func mapParseErrors(err error, fn func(CombinatorParseError) CombinatorParseError) error {
	switch e := err.(type) { //nolint:errorlint // rebuilds the chain one wrapper at a time, so each level is matched exactly
	case CombinatorParseError:
		return fn(e)
	case ParserError:
		e.Err = mapParseErrors(e.Err, fn)
		return e
	case RangedParserError:
		e.Err = mapParseErrors(e.Err, fn)
		return e
	case CutError:
		e.Err = mapParseErrors(e.Err, fn)
		return e
	case AlternativesError:
		errs := make([]error, len(e.Errs))
		for i := range e.Errs {
			errs[i] = mapParseErrors(e.Errs[i], fn)
		}
		e.Errs = errs
		return e
	default:
		return err
	}
}

// CombinatorParseError defines an error that is raised when a combinator
// fails to parse the input text under its expected condition.
type CombinatorParseError struct {
	// Expected describes, in human terms, what the combinator required to
	// succeed. Empty when no single literal applies, in which case
	// [CombinatorParseError.Error], [CombinatorParseError.Snippet] and
	// [CombinatorParseError.LogValue] report Cause, or a description derived
	// from the combinator when there is no Cause.
	Expected string

	// State at the point of failure, capturing the absolute position
	// within the original input alongside the unparsed suffix. Only
	// meaningful before the error is finalised (see [Finalize]): a
	// finalised error - any error returned by [Combinator.Run] - clears
	// State, since retaining it would keep the entire original input
	// reachable for as long as the error lives. Use
	// [CombinatorParseError.Offset] and [CombinatorParseError.Position]
	// instead, which work correctly either way.
	State State

	// Labels records the chain of grammar-level names (see the future
	// Label combinator) being parsed when the failure occurred, outermost
	// first. Always empty until a caller wraps a combinator with Label.
	Labels []string

	// Cause, when non-nil, is the underlying error a semantic check (see
	// [MapRes]) failed with. Reachable via errors.Is/errors.As through
	// [CombinatorParseError.Unwrap], so a caller can branch on a stdlib
	// sentinel with no chomp-specific vocabulary.
	Cause error

	// kind identifies which combinator produced this error; used
	// internally to derive a fallback for Expected. Not exported: it is
	// deliberately not part of the public error-classification surface.
	kind string

	// finalized caches a bounded, self-contained snapshot of the failure
	// position once Finalize runs, so Error/Snippet/LogValue no longer
	// need State (and the input it retains) to keep working.
	finalized *errSnapshot
}

// Unwrap returns Cause. Returns nil when unset, the same as every other
// leaf failure that doesn't wrap an underlying cause.
func (e CombinatorParseError) Unwrap() error {
	return e.Cause
}

// errSnapshot is the O(1), input-independent view [CombinatorParseError]
// renders from: either derived live from State on every call, or computed
// once and cached by [CombinatorParseError.finalize].
type errSnapshot struct {
	offset int
	line   int
	col    int

	// prefix/content/suffix are Snippet's line display, already windowed to
	// snippetMaxWidth; dispCol is the caret column within content (1-based).
	prefix, content, suffix string
	dispCol                 int
}

// snapshot resolves the current, O(1) view of where this error occurred:
// the cached finalized snapshot if one exists, otherwise computed live
// from State (cheap - the input is alive anyway during an in-flight parse).
func (e CombinatorParseError) snapshot() errSnapshot {
	if e.finalized != nil {
		return *e.finalized
	}

	line, col, text := e.State.lineInfo()
	prefix, content, suffix, dispCol := windowLine(text, col)

	return errSnapshot{
		offset:  e.State.Pos(),
		line:    line,
		col:     col,
		prefix:  prefix,
		content: content,
		suffix:  suffix,
		dispCol: dispCol,
	}
}

// windowLine bounds text to a window around col (1-based) once it exceeds
// snippetMaxWidth runes, inserting "… "/" …" ellipsis markers at
// truncation points. Returns the content to display (excluding markers),
// the markers themselves, and a caret column re-based to account for the
// full rendered line (markers + content).
func windowLine(text string, col int) (prefix, content, suffix string, dispCol int) {
	runes := []rune(text)
	col0 := col - 1
	if len(runes) <= snippetMaxWidth {
		return "", text, "", col
	}

	start, end := max(0, col0-snippetContext), min(len(runes), col0+snippetContext)
	if start > 0 {
		prefix = "… "
	}
	if end < len(runes) {
		suffix = " …"
	}
	content = string(runes[start:end])
	dispCol0 := col0 - start + len([]rune(prefix))

	return prefix, content, suffix, dispCol0 + 1
}

// finalize returns a copy of e that no longer references the live input:
// its position and Snippet's bounded display window are captured once and
// cloned into their own backing array, and State is cleared. Applying
// finalize more than once is a no-op.
func (e CombinatorParseError) finalize() CombinatorParseError {
	if e.finalized != nil {
		return e
	}

	snap := e.snapshot()
	snap.content = strings.Clone(snap.content)
	e.finalized = &snap
	e.State = State{}

	return e
}

// typeFallback maps a kind with no natural literal to quote, and no "is_"
// predicate prefix, to a human phrase completing "expected ___".
var typeFallback = map[string]string{
	"satisfy":           "a matching character",
	"any_char":          "any character",
	"take":              "more input",
	"escaped":           "an escape sequence",
	"escaped_transform": "an escape sequence",
	"verify":            "a value satisfying the predicate",
	"eof":               "end of input",
	"all_consuming":     "end of input",
	"peek_not":          "no match",
	"many_n":            "further progress",
	"many_till":         "further progress",
	"many_till_0":       "further progress",
	"fold_many":         "further progress",
	"many_count":        "further progress",
}

// newlineReplacer collapses newlines in caller-supplied text to a space, so it
// can never break Error's single-line guarantee.
var newlineReplacer = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

// reportsCause returns whether Cause describes the failure, as opposed to a
// phrase completing "expected ___".
func (e CombinatorParseError) reportsCause() bool {
	return e.Expected == "" && e.Cause != nil
}

// reason describes the failure on a single line: "expected ___", or Cause's
// own message.
func (e CombinatorParseError) reason() string {
	if e.reportsCause() {
		return newlineReplacer.Replace(e.Cause.Error())
	}
	return "expected " + e.expected()
}

// expected resolves the human phrase completing "expected ___": Expected
// if set, otherwise a description derived from kind.
func (e CombinatorParseError) expected() string {
	return newlineReplacer.Replace(e.expectedText())
}

func (e CombinatorParseError) expectedText() string {
	if e.Expected != "" {
		return e.Expected
	}
	if after, ok := strings.CutPrefix(e.kind, "is_"); ok {
		return strings.ReplaceAll(after, "_", " ")
	}
	if phrase, ok := typeFallback[e.kind]; ok {
		return phrase
	}
	return strings.ReplaceAll(e.kind, "_", " ")
}

// labelSuffix returns " while parsing A > B" when Labels is non-empty
// (outermost first), otherwise an empty string.
func (e CombinatorParseError) labelSuffix() string {
	if len(e.Labels) == 0 {
		return ""
	}
	return " while parsing " + strings.Join(e.Labels, " > ")
}

// Offset returns the byte offset into the original input where parsing
// failed. Unlike reading [CombinatorParseError.State] directly, this works
// correctly whether or not the error has been finalised (see [Finalize]).
func (e CombinatorParseError) Offset() int {
	if e.finalized != nil {
		return e.finalized.offset
	}
	return e.State.Pos()
}

// Position returns the 1-based line and rune-aware column where parsing
// failed. Unlike reading [CombinatorParseError.State] directly, this works
// correctly whether or not the error has been finalised (see [Finalize]).
func (e CombinatorParseError) Position() (line, col int) {
	s := e.snapshot()
	return s.line, s.col
}

// Error returns a single-line, grep-stable string representation of the
// current error: "chomp: parse error at line %d, column %d (offset %d):
// expected %s". A failure raised by [MapRes] reports Cause's own message in
// place of "expected %s". It never contains a newline. For a human-facing,
// caret-annotated view of the failure, see [CombinatorParseError.Snippet].
func (e CombinatorParseError) Error() string {
	s := e.snapshot()

	return fmt.Sprintf("chomp: parse error at line %d, column %d (offset %d): %s%s",
		s.line, s.col, s.offset, e.reason(), e.labelSuffix())
}

// snippetMaxWidth is the line length, in runes, beyond which [Snippet]
// truncates to a window around the failure column.
const snippetMaxWidth = 100

// snippetContext is the number of runes shown either side of the failure
// column once a line is truncated.
const snippetContext = 40

// Snippet renders a caret-annotated view of the source line containing the
// failure, for human-facing output such as a CLI - reached via [errors.As]
// rather than included in [CombinatorParseError.Error], so multi-line
// output only ever appears because a caller asked for it.
//
// Long lines are truncated to a window around the failure column. Tabs in
// the source line are replicated verbatim in the caret padding, so a
// terminal's own tab-stop expansion keeps both lines aligned. Alignment is
// rune-count based: double-width glyphs (e.g. CJK) may visually drift the
// caret, since that is inherently terminal-display-width dependent.
func (e CombinatorParseError) Snippet() string {
	s := e.snapshot()
	content := []rune(s.content)

	var pad strings.Builder
	for _, r := range content[:min(s.dispCol-1, len(content))] {
		if r == '\t' {
			pad.WriteRune('\t')
		} else {
			pad.WriteRune(' ')
		}
	}

	gutter := strconv.Itoa(s.line)
	blank := strings.Repeat(" ", len(gutter))

	var buf strings.Builder
	fmt.Fprintf(&buf, "%s |\n", blank)
	fmt.Fprintf(&buf, "%s | %s%s%s\n", gutter, s.prefix, s.content, s.suffix)
	fmt.Fprintf(&buf, "%s | %s^ %s%s", blank, pad.String(), e.reason(), e.labelSuffix())

	return buf.String()
}

// LogValue implements [slog.LogValuer], emitting offset/line/column/
// expected (and context, once Labels is non-empty) as structured fields
// instead of a string to be parsed. A failure raised by [MapRes] emits cause
// in place of expected.
func (e CombinatorParseError) LogValue() slog.Value {
	s := e.snapshot()

	attrs := []slog.Attr{
		slog.Int("offset", s.offset),
		slog.Int("line", s.line),
		slog.Int("column", s.col),
	}

	if e.reportsCause() {
		attrs = append(attrs, slog.String("cause", e.reason()))
	} else {
		attrs = append(attrs, slog.String("expected", e.expected()))
	}

	if len(e.Labels) > 0 {
		attrs = append(attrs, slog.String("context", strings.Join(e.Labels, " > ")))
	}

	return slog.GroupValue(attrs...)
}

// ParserError defines an error that is raised when a parser
// fails to parse the input text due to a failed [Combinator].
type ParserError struct {
	// Err contains the [CombinatorParseError] that caused the parser to fail.
	Err error

	// kind identifies which combinator produced this error. Not exported:
	// deliberately not part of the public error-classification surface.
	kind string
}

// Error delegates to the inner error's Error(). Only the leaf
// [CombinatorParseError] carries a position; ParserError adds no prefix of
// its own so the rendered message stays the single, grep-stable line
// [CombinatorParseError.Error] produces, regardless of wrapping depth.
func (e ParserError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("chomp: %s parser error with no underlying cause", e.kind)
	}
	return e.Err.Error()
}

// Unwrap returns the inner [CombinatorParseError].
func (e ParserError) Unwrap() error {
	return e.Err
}

// LogValue delegates to the inner error's LogValue if it implements
// [slog.LogValuer], otherwise falls back to its Error() string.
func (e ParserError) LogValue() slog.Value {
	if lv, ok := e.Err.(slog.LogValuer); ok {
		return lv.LogValue()
	}
	return slog.StringValue(e.Error())
}

// RangedParserError defines an error that is raised when a ranged parser
// fails to parse the input text due to a failed [Combinator] within the
// expected execution range.
type RangedParserError struct {
	// Err contains the [CombinatorParseError] that caused the parser to fail.
	Err error

	// Range contains the execution details of the ranged parser.
	Exec RangedParserExec

	// kind identifies which combinator produced this error. Not exported:
	// deliberately not part of the public error-classification surface.
	kind string
}

// RangedParserExec details how a ranged [Combinator] was executed.
type RangedParserExec struct {
	// Min is the minimum number of expected executions.
	Min int

	// Max is the maximum number of possible executions.
	Max int

	// Count contains the number of executions.
	Count int
}

// String returns a string representation of a [RangedParserExec].
func (e RangedParserExec) String() string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "[count: %d", e.Count)
	if e.Min > 0 {
		fmt.Fprintf(&buf, " min: %d", e.Min)
	}

	if e.Max > 0 {
		fmt.Fprintf(&buf, " max: %d", e.Max)
	}
	buf.WriteString("]")
	return buf.String()
}

// Error delegates to the inner error's Error(), for the same reason as
// [ParserError.Error]. [RangedParserError.Exec] remains available
// programmatically via [errors.As] for callers that want execution counts.
func (e RangedParserError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("chomp: %s parser error with no underlying cause", e.kind)
	}
	return e.Err.Error()
}

// Unwrap returns the inner [CombinatorParseError].
func (e RangedParserError) Unwrap() error {
	return e.Err
}

// LogValue delegates to the inner error's LogValue if it implements
// [slog.LogValuer], otherwise falls back to its Error() string.
func (e RangedParserError) LogValue() slog.Value {
	if lv, ok := e.Err.(slog.LogValuer); ok {
		return lv.LogValue()
	}
	return slog.StringValue(e.Error())
}

// AlternativesError is returned by [First] when every alternative fails. It
// reports the alternative that failed furthest into the input. If several
// failed at the same offset, it lists what each of them expected. Unwrap
// exposes every alternative's own error via the multi-error form (the same
// shape [errors.Join] uses) so errors.Is can inspect any of them.
type AlternativesError struct {
	// Errs contains each attempted alternative's own error, in the order
	// [First] tried them. Never includes an alternative past a [CutError]:
	// a cut exits immediately rather than continuing to the next
	// alternative.
	Errs []error

	// deepest is the index within Errs of the error to report, and offset
	// is where it occurred. Both are resolved once, by [First]: working them
	// out on demand would repeat the search at every level of a nested First.
	deepest int
	offset  int
}

// newAlternativesError reports the deepest of errs, raised by alternatives
// that were all attempted from start. Errors without a position count as
// failing at start.
func newAlternativesError(errs []error, start int) AlternativesError {
	alt := AlternativesError{Errs: errs, offset: start}
	for i, err := range errs {
		if offset := failureOffset(err); offset > alt.offset {
			alt.deepest, alt.offset = i, offset
		}
	}
	return alt
}

// failureOffset returns the byte offset err occurred at, or zero if it has no
// position.
func failureOffset(err error) int {
	for err != nil {
		switch e := err.(type) { //nolint:errorlint // the loop unwraps the chain itself
		case CombinatorParseError:
			return e.Offset()
		case AlternativesError:
			return e.offset
		}
		err = errors.Unwrap(err)
	}
	return 0
}

// reported returns the deepest failure, expecting whatever any alternative
// expected at that same offset. Labels the alternatives don't share are
// dropped. It returns false if the deepest failure has to speak for itself, see
// [deepestFailure].
//
// This is resolved when an error is inspected and not by [First], as most
// failures are discarded by backtracking.
func (e AlternativesError) reported() (CombinatorParseError, bool) {
	deepest, ok := deepestFailure(e)
	if !ok || deepest.reportsCause() {
		return deepest, ok
	}

	expected := []string{deepest.expected()}
	for _, failure := range failuresAt(e, deepest.Offset(), nil) {
		if failure.reportsCause() {
			continue
		}
		if text := failure.expected(); !slices.Contains(expected, text) {
			expected = append(expected, text)
		}
		deepest.Labels = commonPrefix(deepest.Labels, failure.Labels)
	}

	if last := len(expected) - 1; last > 0 {
		deepest.Expected = strings.Join(expected[:last], ", ") + " or " + expected[last]
	}
	return deepest, true
}

// deepestFailure returns the failure that err reports, or false if it has no
// position, or a caller has wrapped it in an error with a message of its own.
func deepestFailure(err error) (CombinatorParseError, bool) {
	for err != nil {
		switch e := err.(type) { //nolint:errorlint // the loop unwraps the chain itself
		case CombinatorParseError:
			return e, true
		case AlternativesError:
			if len(e.Errs) == 0 {
				return CombinatorParseError{}, false
			}
			err = e.Errs[e.deepest]
		case ParserError, RangedParserError, CutError:
			err = errors.Unwrap(err)
		default:
			return CombinatorParseError{}, false
		}
	}
	return CombinatorParseError{}, false
}

// failuresAt appends every failure beneath err that occurred at offset to
// found, in the order they were attempted.
func failuresAt(err error, offset int, found []CombinatorParseError) []CombinatorParseError {
	for err != nil {
		switch e := err.(type) { //nolint:errorlint // the loop unwraps the chain itself
		case CombinatorParseError:
			if e.Offset() == offset {
				found = append(found, e)
			}
			return found
		case AlternativesError:
			if e.offset == offset {
				for _, alt := range e.Errs {
					found = failuresAt(alt, offset, found)
				}
			}
			return found
		}
		err = errors.Unwrap(err)
	}
	return found
}

// commonPrefix returns the leading elements shared by a and b.
func commonPrefix(a, b []string) []string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return a[:n]
}

// Error renders the deepest failure, listing what every alternative that got
// that far expected. Unlike [errors.Join], this stays single-line: joining
// every alternative's message would break Error's single-line guarantee.
func (e AlternativesError) Error() string {
	if len(e.Errs) == 0 {
		return "chomp: no alternatives matched"
	}
	if failure, ok := e.reported(); ok {
		return failure.Error()
	}
	return e.Errs[e.deepest].Error()
}

// As lets errors.As find the same [CombinatorParseError] that Error renders.
// Each alternative's own error is available from Errs.
func (e AlternativesError) As(target any) bool {
	pe, ok := target.(*CombinatorParseError)
	if !ok {
		return false
	}

	failure, ok := e.reported()
	if ok {
		*pe = failure
	}
	return ok
}

// Unwrap returns every attempted alternative's error, letting
// errors.Is/errors.As reach any of them, deepest first. See
// [AlternativesError.As] for how a [CombinatorParseError] is resolved.
func (e AlternativesError) Unwrap() []error {
	if e.deepest == 0 {
		return e.Errs
	}

	errs := make([]error, 0, len(e.Errs))
	errs = append(errs, e.Errs[e.deepest])
	errs = append(errs, e.Errs[:e.deepest]...)
	return append(errs, e.Errs[e.deepest+1:]...)
}

// LogValue emits the same failure that Error renders. If that has no position,
// or a caller has wrapped it, it delegates to the deepest alternative's LogValue
// if it implements [slog.LogValuer], otherwise falls back to its Error() string.
func (e AlternativesError) LogValue() slog.Value {
	if len(e.Errs) == 0 {
		return slog.StringValue(e.Error())
	}
	if failure, ok := e.reported(); ok {
		return failure.LogValue()
	}
	if lv, ok := e.Errs[e.deepest].(slog.LogValuer); ok {
		return lv.LogValue()
	}
	return slog.StringValue(e.Error())
}
