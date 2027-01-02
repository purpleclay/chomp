# Combinator Reference

Every combinator in `chomp`, grouped by what it does.

Every combinator has the shape `func(chomp.State) (chomp.State, T, error)` - `State` threads the original input plus a cursor, so any point in a parse can recover its absolute byte position. `Run(input string)` is the string-in/string-out entry point used throughout this reference:

```go
chomp.Tag("Hello").Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

- [Character Combinators](#character-combinators)
- [Tag Combinators](#tag-combinators)
- [Sequence Combinators](#sequence-combinators)
- [Control Flow Combinators](#control-flow-combinators)
- [Recursion](#recursion)
- [Predicate Combinators](#predicate-combinators)
- [Convenience Combinators](#convenience-combinators)
- [Number Combinators](#number-combinators)
- [Modifier Combinators](#modifier-combinators)
- [Parsers](#parsers)
- [Predicates](#predicates)
- [Error Reporting](#error-reporting)

---

## Character Combinators

### Char

Matches a specific single character at the beginning of the input text.

```go
chomp.Char(',').Run(",,rest")
// rem: ",rest"
// ext: ","
```

### AnyChar

Matches any single character at the beginning of the input text.

```go
chomp.AnyChar().Run("Hello")
// rem: "ello"
// ext: "H"
```

### Satisfy

Matches a single character that satisfies the given predicate function.

```go
chomp.Satisfy(func(r rune) bool { return r >= 'A' && r <= 'Z' }).Run("Hello")
// rem: "ello"
// ext: "H"
```

### OneOf

Matches a single character from the provided sequence.

```go
chomp.OneOf("!,eH").Run("Hello, World!")
// rem: "ello, World!"
// ext: "H"
```

### NoneOf

Matches a single character NOT in the provided sequence.

```go
chomp.NoneOf("loWrd!e").Run("Hello, World!")
// rem: "ello, World!"
// ext: "H"
```

### IsA

Matches one or more characters from the provided sequence. Stops at the first unmatched character.

```go
chomp.IsA("eH").Run("Hello, World!")
// rem: "llo, World!"
// ext: "He"
```

### IsNot

Matches one or more characters NOT in the provided sequence. Stops at the first matched character.

```go
chomp.IsNot("ol").Run("Hello, World!")
// rem: "llo, World!"
// ext: "He"
```

### Take

Consumes exactly `n` characters. Unicode characters are handled correctly.

```go
chomp.Take(5).Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

---

## Tag Combinators

### Tag

Matches an exact sequence of characters (case-sensitive).

```go
chomp.Tag("Hello").Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

### TagNoCase

Matches a sequence of characters, ignoring case. Returns the original casing from input.

```go
chomp.TagNoCase("hello").Run("HELLO, World!")
// rem: ", World!"
// ext: "HELLO"
```

### Until

Scans until the first occurrence of the given string. Everything before is matched.

```go
chomp.Until("World").Run("Hello, World!")
// rem: "World!"
// ext: "Hello, "
```

### TakeUntil1

Like `Until`, but requires at least one character to be matched before the delimiter.

```go
chomp.TakeUntil1(",").Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

---

## Sequence Combinators

### Pair

Matches two combinators in sequence. Both must match. Returns a `Tuple2`
holding both results, whatever their types — the two combinators need not
return the same type.

```go
chomp.Pair(chomp.Tag("Hello,"), chomp.Tag(" World")).Run("Hello, World!")
// rem: "!"
// ext: Tuple2[string, string]{First: "Hello,", Second: " World"}
```

### SepPair

Matches two combinators separated by a third (separator is discarded).
Returns a `Tuple2` holding both results.

```go
chomp.SepPair(chomp.Tag("Hello"), chomp.Tag(", "), chomp.Tag("World")).Run("Hello, World!")
// rem: "!"
// ext: Tuple2[string, string]{First: "Hello", Second: "World"}
```

### All

Matches all combinators in sequence. All must match in order.

```go
chomp.All(chomp.Tag("Hello"), chomp.Until("W"), chomp.Tag("World!")).Run("Hello, World!")
// rem: ""
// ext: ["Hello", ", ", "World!"]
```

### First

Tries each combinator in order, returning the first successful match. If every alternative fails, the returned error is a `chomp.AlternativesError` holding each alternative's own error in `Errs`, in the order attempted. `Error()`, `LogValue()` and `errors.As` report the alternative that got furthest into the input. If several failed at the same offset, the message lists what each one expected. If the first of those was wrapped by your own combinator, for example with `fmt.Errorf("invalid header: %w", err)`, its message is reported on its own and unchanged.

```go
chomp.First(chomp.Tag("Good Morning"), chomp.Tag("Hello")).Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

### Repeat

Matches a combinator exactly `n` times.

```go
chomp.Repeat(chomp.Parentheses(), 2).Run("(Hello)(World)(!)")
// rem: "(!)"
// ext: ["Hello", "World"]
```

### RepeatRange

Matches a combinator between `n` (minimum) and `m` (maximum) times. `n` must not exceed `m`.

```go
chomp.RepeatRange(chomp.OneOf("Helo"), 1, 8).Run("Hello, World!")
// rem: ", World!"
// ext: ["H", "e", "l", "l", "o"]
```

### Many

Matches a combinator one or more times (greedy). Equivalent to `ManyN(c, 1)`.

```go
chomp.Many(chomp.OneOf("Ho")).Run("Hello, World!")
// rem: "ello, World!"
// ext: ["H"]
```

### ManyN

Matches a combinator at least `n` times (greedy).

```go
chomp.ManyN(chomp.OneOf("Helo"), 0).Run("Hello, World!")
// rem: ", World!"
// ext: ["H", "e", "l", "l", "o"]
```

### Delimited

Matches content between left and right delimiters (delimiters are discarded).

```go
chomp.Delimited(chomp.Tag("'"), chomp.Until("'"), chomp.Tag("'")).Run("'Hello, World!'")
// rem: ""
// ext: "Hello, World!"
```

### Token

Matches a combinator surrounded by optional whitespace, dropping the surrounding
spaces, tabs, newlines and carriage returns but keeping the inner result.
Equivalent to `Delimited(Multispace0(), c, Multispace0())`.

For example, a grammar with optional whitespace around each part of a config
entry can be written explicitly:

```go
ws := chomp.Multispace0()
chomp.SepPair(
    chomp.Delimited(ws, chomp.Alpha(), ws),
    chomp.Delimited(ws, chomp.Tag("="), ws),
    chomp.Delimited(ws, chomp.Digit(), ws)).Run(" port = 80\n")
// rem: ""
// ext: Tuple2[string, string]{First: "port", Second: "80"}
```

Or with `Token`:

```go
chomp.SepPair(
    chomp.Token(chomp.Alpha()),
    chomp.Token(chomp.Tag("=")),
    chomp.Token(chomp.Digit())).Run(" port = 80\n")
// rem: ""
// ext: Tuple2[string, string]{First: "port", Second: "80"}
```

On failure, the input including the leading whitespace is returned unchanged,
with the inner parser's error position retained. To attach a custom expectation,
put [`Expect`](#expect) inside the token (e.g. `Token(Expect("a port", c))`).
Wrapping the token instead keeps the original error if leading whitespace has
moved the failure past the start. Since `Token` also skips line endings, use
`Delimited(Space0(), c, Space0())` when newlines are significant.

### Preceded

Matches a prefix (discarded) followed by content.

```go
chomp.Preceded(chomp.Tag(`"`), chomp.Tag("Hello")).Run(`"Hello, World!"`)
// rem: `, World!"`
// ext: "Hello"
```

### Terminated

Matches content followed by a suffix (discarded).

```go
chomp.Terminated(chomp.Tag("Hello"), chomp.Tag(", ")).Run("Hello, World!")
// rem: "World!"
// ext: "Hello"
```

### QuoteDouble

Matches text up to the next double quote, even after a backslash. For JSON escapes, use [QuotedString](#quotedstring).

```go
chomp.QuoteDouble().Run(`"Hello, World!"`)
// rem: ""
// ext: "Hello, World!"
```

### QuotedString

Decodes a double-quoted string, including the empty string. The JSON escapes
`\"`, `\\`, `\/`, `\b`, `\f`, `\n`, `\r`, `\t` and `\uXXXX` are recognised.
Two escaped UTF-16 code units forming a surrogate pair yield a single rune.
Unpaired surrogates are rejected. Unescaped bytes, including malformed UTF-8,
are preserved except for control characters (U+0000 through U+001F).

An invalid escape fails at its backslash, a raw control character at the
character itself, and a missing closing quote at the end of the input.

```go
chomp.QuotedString().Run(`"a\"b" rest`)
// rem: " rest"
// ext: `a"b`
```

### QuoteSingle

Matches text up to the next single quote, even after a backslash. Escapes are ignored.

```go
chomp.QuoteSingle().Run("'Hello, World!'")
// rem: ""
// ext: "Hello, World!"
```

### BracketSquare

Matches text surrounded by square brackets.

```go
chomp.BracketSquare().Run("[Hello, World!]")
// rem: ""
// ext: "Hello, World!"
```

### Parentheses

Matches text surrounded by parentheses.

```go
chomp.Parentheses().Run("(Hello, World!)")
// rem: ""
// ext: "Hello, World!"
```

### BracketAngled

Matches text surrounded by angled brackets.

```go
chomp.BracketAngled().Run("<Hello, World!>")
// rem: ""
// ext: "Hello, World!"
```

### SeparatedList

Matches elements separated by a delimiter. At least one element must match. The separator is discarded.

```go
chomp.SeparatedList(chomp.Alpha(), chomp.Tag(",")).Run("apple,banana,cherry,")
// rem: ","
// ext: ["apple", "banana", "cherry"]
```

### SeparatedList0

Matches elements separated by a delimiter. Zero or more elements may match. The separator is discarded.

```go
chomp.SeparatedList0(chomp.Alpha(), chomp.Tag(",")).Run("123")
// rem: "123"
// ext: []
```

### ManyTill

Matches elements repeatedly until a terminator is found. The terminator is consumed but not included in the result. At least one element must match.

```go
chomp.ManyTill(chomp.AnyChar(), chomp.Tag("END")).Run("abcEND")
// rem: ""
// ext: ["a", "b", "c"]
```

### ManyTill0

Matches elements repeatedly until a terminator is found. The terminator is consumed but not included in the result. Zero or more elements may match.

```go
chomp.ManyTill0(chomp.AnyChar(), chomp.Tag("END")).Run("END")
// rem: ""
// ext: []
```

### FoldMany

Matches a combinator repeatedly and accumulates results using a reducer function. At least one match is required.

```go
chomp.FoldMany(chomp.OneOf("123"), 0, func(acc int, val string) int {
    return acc + int(val[0]-'0')
}).Run("123abc")
// rem: "abc"
// ext: 6
```

### FoldMany0

Matches a combinator repeatedly and accumulates results using a reducer function. Zero or more matches allowed.

```go
chomp.FoldMany0(chomp.OneOf("123"), 0, func(acc int, val string) int {
    return acc + int(val[0]-'0')
}).Run("abc")
// rem: "abc"
// ext: 0
```

### ManyCount

Counts the number of times a combinator matches without storing results. At least one match is required. Memory efficient for counting.

```go
chomp.ManyCount(chomp.OneOf("abc")).Run("abc123")
// rem: "123"
// ext: 3
```

### ManyCount0

Counts the number of times a combinator matches without storing results. Zero or more matches allowed. Memory efficient for counting.

```go
chomp.ManyCount0(chomp.OneOf("abc")).Run("123")
// rem: "123"
// ext: 0
```

### LengthCount

Parses a length value first, then applies a combinator that exact number of times.

```go
chomp.LengthCount(
    chomp.Map(chomp.OneOf("0123456789"), func(s string) int {
        return int(s[0] - '0')
    }),
    chomp.OneOf("abc"),
).Run("3abcdef")
// rem: "def"
// ext: ["a", "b", "c"]
```

---

## Control Flow Combinators

### Verify

Validates the parsed result against a predicate function without modifying the output. If the predicate returns false, the combinator fails. Wrap it in [`Expect`](#expect) to say what a valid value looks like.

```go
chomp.Verify(chomp.Alpha(), func(s string) bool {
    return len(s) >= 3
}).Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

### Recognize

Returns the text the inner parser consumed, in place of its output. Useful for capturing complex patterns as text.

```go
chomp.Recognize(chomp.SepPair(chomp.Alpha(), chomp.Tag(", "), chomp.Alpha())).Run("Hello, World!")
// rem: "!"
// ext: "Hello, World"
```

### Consumed

Provides both the raw consumed text and the parsed output as a `Tuple2`: `First` is the raw consumed text, `Second` is the parsed result.

```go
chomp.Consumed(chomp.SepPair(chomp.Alpha(), chomp.Tag(", "), chomp.Alpha())).Run("Hello, World!")
// rem: "!"
// ext: Tuple2[string, Tuple2[string, string]]{
//     First:  "Hello, World",
//     Second: Tuple2[string, string]{First: "Hello", Second: "World"},
// }
```

### Eof

Matches only when at the end of input, returning an empty string on success. Prevents partial parsing.

```go
chomp.Eof().Run("")
// rem: ""
// ext: ""

chomp.Pair(chomp.Tag("Hello"), chomp.Eof()).Run("Hello")
// rem: ""
// ext: Tuple2[string, string]{First: "Hello", Second: ""}
```

### AllConsuming

Ensures the entire input is consumed by the inner parser, failing if any text remains unparsed.

```go
chomp.AllConsuming(chomp.Tag("Hello")).Run("Hello")
// rem: ""
// ext: "Hello"

chomp.AllConsuming(chomp.Tag("Hello")).Run("Hello, World!")
// error: all_consuming failed
```

### Rest

Returns all remaining unconsumed input as a string value. Always succeeds, even with empty input.

```go
chomp.Rest().Run("Hello, World!")
// rem: ""
// ext: "Hello, World!"

chomp.Pair(chomp.Tag("Hello"), chomp.Rest()).Run("Hello, World!")
// rem: ""
// ext: Tuple2[string, string]{First: "Hello", Second: ", World!"}
```

### Value

Returns a fixed value upon parser success, discarding the actual parse result. Useful for assigning semantic meaning to parsed tokens.

```go
chomp.Value(chomp.Tag("true"), true).Run("true")
// rem: ""
// ext: true

chomp.Value(chomp.Tag("null"), nil).Run("null")
// rem: ""
// ext: nil
```

### Cond

Conditionally applies a parser based on a boolean flag. If the condition is true, the parser is applied. Otherwise, returns an empty result without consuming input.

```go
chomp.Cond(true, chomp.Tag("Hello")).Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"

chomp.Cond(false, chomp.Tag("Hello")).Run("Hello, World!")
// rem: "Hello, World!"
// ext: ""
```

### Cut

Makes a failure fatal, so the parser reports it and doesn't try anything else. Any combinator that would normally recover from a failure, such as `First`, `Opt` or `Many`, returns the `CutError` instead.

Place `Cut` after the input that commits to a path. `Many(Cut(c))` fails as soon as `c` stops matching, rather than returning the matches it already has.

```go
// Without Cut, First would try the second alternative and succeed
// With Cut, once "if" matches, failure on "(" is fatal
chomp.First(
    chomp.Flatten(chomp.All(
        chomp.Tag("if"),
        chomp.Cut(chomp.Tag("(")))),
    chomp.Tag("if x")).Run("if x")
// error: CutError (no backtracking to "if x")
```

Without `Cut`, a malformed item in a list ends the list early, and the error points at whatever follows. Placing `Cut` around the value reports the item itself:

```go
list := func(value chomp.Combinator[string]) error {
    pair := chomp.SepPair(chomp.Alpha(), chomp.Tag("="), value)
    _, _, err := chomp.AllConsuming(chomp.SeparatedList(pair, chomp.Tag(","))).Run("a=1,b=x")
    return err
}

fmt.Println(list(chomp.Digit()))
// chomp: parse error at line 1, column 4 (offset 3): expected end of input

fmt.Println(list(chomp.Cut(chomp.Digit())))
// chomp: parse error at line 1, column 7 (offset 6): expected digit
```

### PeekNot

Succeeds when the inner parser fails without consuming input. Implements negative lookahead for validation. Pairs with `Peek` for positive lookahead. A `CutError` from the inner parser is still returned.

```go
chomp.PeekNot(chomp.Tag("Hello")).Run("World!")
// rem: "World!"
// ext: ""

chomp.PeekNot(chomp.Tag("Hello")).Run("Hello, World!")
// error: peek_not failed
```

---

## Recursion

To parse a number or a parenthesized number, the parser must be able to call itself. A named function with the signature of a combinator can do that directly. It builds the alternatives again at each level.

```go
func number(s chomp.State) (chomp.State, string, error) {
    return chomp.First(
        chomp.Digit(),
        chomp.Delimited(chomp.Tag("("), number, chomp.Tag(")")),
    )(s)
}

// In a function:
chomp.Combinator[string](number).Run("((42)) rest")
// rem: " rest"
// ext: "42"
```

### Recursive

To build the alternatives just once, pass a builder to `Recursive`. The builder receives a reference to the finished parser. Pass it to other combinators during construction. Running it before the builder returns panics.

```go
var value = chomp.Recursive(func(self chomp.Combinator[string]) chomp.Combinator[string] {
    return chomp.First(
        chomp.Digit(),
        chomp.Delimited(chomp.Tag("("), self, chomp.Tag(")")),
    )
})

// In a function:
value.Run("((42)) rest")
// rem: " rest"
// ext: "42"
```

Both approaches have two limits.

- **Left recursion.** A rule like `expr = expr "+" term` calls itself before it reads anything. It will overflow the stack. Read a term first, then zero or more pairs of a plus sign and another term. For example, use `chomp.Pair(term, chomp.ManyN(chomp.Preceded(chomp.Tag("+"), term), 0))`.
- **Deep nesting.** Each nested call takes stack space. Go cannot recover from a stack overflow. Limit the size of untrusted input before parsing it.

---

## Predicate Combinators

### While

Matches one or more characters that satisfy a predicate.

```go
chomp.While(chomp.IsLetter).Run("Hello, World!")
// rem: ", World!"
// ext: "Hello"
```

### WhileN

Matches at least `n` characters that satisfy a predicate. If `n` is 0, becomes optional.

```go
chomp.WhileN(chomp.IsDigit, 2).Run("12345abc")
// rem: "abc"
// ext: "12345"
```

### WhileNM

Matches between `n` and `m` characters that satisfy a predicate.

```go
chomp.WhileNM(chomp.IsLetter, 1, 3).Run("Hel1lo")
// rem: "1lo"
// ext: "Hel"
```

### WhileNot

Matches one or more characters that do NOT satisfy a predicate.

```go
chomp.WhileNot(chomp.IsDigit).Run("Hello123")
// rem: "123"
// ext: "Hello"
```

### WhileNotN

Matches at least `n` characters that do NOT satisfy a predicate.

```go
chomp.WhileNotN(chomp.IsDigit, 1).Run("Hello123")
// rem: "123"
// ext: "Hello"
```

### WhileNotNM

Matches between `n` and `m` characters that do NOT satisfy a predicate.

```go
chomp.WhileNotNM(chomp.IsLetter, 1, 9).Run("20240709 was great")
// rem: "was great"
// ext: "20240709 "
```

### Named

Builds a `Predicate` from a plain function and a name, for use with `While` and friends, without hand-writing a struct that implements `Match`/`String`.

```go
chomp.While(chomp.Named("vowel", func(r rune) bool {
    return strings.ContainsRune("aeiouAEIOU", r)
})).Run("aeiou123")
// rem: "123"
// ext: "aeiou"
```

---

## Convenience Combinators

These are shorthand combinators built on predicates.

| Combinator          | Equivalent                      | Description                   |
| ------------------- | ------------------------------- | ----------------------------- |
| `Alpha()`           | `While(IsLetter)`               | One or more letters           |
| `Alpha0()`          | `WhileN(IsLetter, 0)`           | Zero or more letters          |
| `Digit()`           | `While(IsDigit)`                | One or more digits            |
| `Digit0()`          | `WhileN(IsDigit, 0)`            | Zero or more digits           |
| `Alphanumeric()`    | `While(IsAlphanumeric)`         | One or more alphanumeric      |
| `Alphanumeric0()`   | `WhileN(IsAlphanumeric, 0)`     | Zero or more alphanumeric     |
| `Space()`           | `While(IsSpace)`                | One or more spaces/tabs       |
| `Space0()`          | `WhileN(IsSpace, 0)`            | Zero or more spaces/tabs      |
| `Multispace()`      | `While(IsMultispace)`           | One or more whitespace        |
| `Multispace0()`     | `WhileN(IsMultispace, 0)`       | Zero or more whitespace       |
| `HexDigit()`        | `While(IsHexDigit)`             | One or more hex digits        |
| `HexDigit0()`       | `WhileN(IsHexDigit, 0)`         | Zero or more hex digits       |
| `OctalDigit()`      | `While(IsOctalDigit)`           | One or more octal digits      |
| `OctalDigit0()`     | `WhileN(IsOctalDigit, 0)`       | Zero or more octal digits     |
| `BinaryDigit()`     | `While(IsBinaryDigit)`          | One or more binary digits     |
| `BinaryDigit0()`    | `WhileN(IsBinaryDigit, 0)`      | Zero or more binary digits    |
| `Newline()`         | -                               | Matches `\n`                  |
| `Tab()`             | -                               | Matches `\t`                  |
| `NotLineEnding()`   | `WhileNot(IsLineEnding)`        | Characters until line ending  |
| `AnyDigit()`        | `Satisfy(IsDigit.Match)`        | Single decimal digit          |
| `AnyLetter()`       | `Satisfy(IsLetter.Match)`       | Single letter                 |
| `AnyAlphanumeric()` | `Satisfy(IsAlphanumeric.Match)` | Single alphanumeric character |
| `AnyHexDigit()`     | `Satisfy(IsHexDigit.Match)`     | Single hexadecimal digit      |
| `AnyOctalDigit()`   | `Satisfy(IsOctalDigit.Match)`   | Single octal digit            |
| `AnyBinaryDigit()`  | `Satisfy(IsBinaryDigit.Match)`  | Single binary digit           |

---

## Number Combinators

These match a number at the beginning of the input text and return it as a Go number, not text.

| Combinator  | Output    | Matches                                                  |
| ----------- | --------- | -------------------------------------------------------- |
| `Int()`     | `int64`   | A whole number, with an optional `+` or `-`              |
| `Uint()`    | `uint64`  | A whole number without a sign                            |
| `Float()`   | `float64` | A number with an optional sign, decimal part or exponent |
| `HexUint()` | `uint64`  | A hexadecimal number that starts with `0x` or `0X`       |
| `OctUint()` | `uint64`  | An octal number that starts with `0o` or `0O`            |
| `BinUint()` | `uint64`  | A binary number that starts with `0b` or `0B`            |

```go
chomp.Int().Run("-42px")
// rem: "px"
// ext: -42

chomp.Float().Run("-1.5e-3px")
// rem: "px"
// ext: -0.0015

chomp.HexUint().Run("0xFF")
// rem: ""
// ext: 255
```

- Only ASCII digits match. `Digit` also accepts other Unicode digits, such as `٤٢`, which `strconv` rejects.
- Leading zeros are allowed, so `007` is `7`. JSON doesn't allow them, or a leading `+`, so a strict JSON parser needs its own check.
- A decimal point needs a digit on both sides. `.5` fails, and `5.` gives `5` with `.` remaining.
- An incomplete exponent is left unread, so `1e+` gives `1` with `e+` remaining.
- `NaN`, `Inf` and underscores aren't supported. `1_000` gives `1` with `_000` remaining.

A number too large for its type is an error at the start of the number:

```go
_, _, err := chomp.Int().Run("9223372036854775808")
fmt.Println(errors.Is(err, strconv.ErrRange)) // true
```

---

## Modifier Combinators

### Map

Transforms the result of a combinator to any other type.

```go
chomp.Map(chomp.While(chomp.IsDigit), func(in string) int {
    n, _ := strconv.Atoi(in)
    return n
}).Run("123abc")
// rem: "abc"
// ext: 123
```

### MapRes

Transforms the result of a combinator through a fallible function - like `Map`, but the mapper can fail. The mapper's error is reachable via `errors.Is`/`errors.As` on the returned error.

```go
chomp.MapRes(chomp.Digit(), strconv.Atoi).Run("99999999999999999999")
// rem: "99999999999999999999"
// ext: 0
// error: errors.Is(err, strconv.ErrRange) is true
```

### S

Wraps a string result in a slice. Useful for chaining combinators with different return types.

```go
chomp.S(chomp.Until(",")).Run("Hello, World!")
// rem: ", World!"
// ext: ["Hello"]
```

### I

Extracts a single string from a slice result at index `i`. The index is checked at runtime, and fails if it is out of range. To pick results from a fixed sequence, use [`Preceded`](#preceded), [`Terminated`](#terminated), [`Delimited`](#delimited) or [`SepPair`](#seppair) instead, which have no index to get wrong.

```go
chomp.I(chomp.All(chomp.Tag("Hello"), chomp.Tag(", World")), 1).Run("Hello, World!")
// rem: "!"
// ext: ", World"
```

### Peek

Applies a combinator without consuming input (lookahead).

```go
chomp.Peek(chomp.Tag("Hello")).Run("Hello, World!")
// rem: "Hello, World!"
// ext: "Hello"
```

### Opt

Makes a combinator optional. On failure, returns empty without error, unless the failure is a `CutError`.

```go
chomp.Opt(chomp.Tag("Hey")).Run("Hello, World!")
// rem: "Hello, World!"
// ext: ""
```

### Flatten

Joins all extracted values from a combinator into a single string.

```go
chomp.Flatten(chomp.Many(chomp.Parentheses())).Run("(H)(el)(lo)")
// rem: ""
// ext: "Hello"
```

### Escaped

Parses strings containing escape sequences, preserving them as-is.

```go
chomp.Escaped(chomp.While(chomp.IsLetter), '\\', chomp.OneOf(`"n\`)).Run(`Hello\"World`)
// rem: ""
// ext: `Hello\"World`
```

### EscapedTransform

Parses and transforms escape sequences to their actual values.

```go
transform := func(s chomp.State) (chomp.State, string, error) {
    switch s.Rest()[0] {
    case 'n':
        return s.Advance(1), "\n", nil
    case '"':
        return s.Advance(1), "\"", nil
    }
    return s, "", errors.New("invalid escape")
}
chomp.EscapedTransform(chomp.While(chomp.IsLetter), '\\', transform).Run(`Hello\nWorld`)
// rem: ""
// ext: "Hello\nWorld"  // actual newline character
```

---

## Parsers

### Crlf

Matches a strict CRLF (`\r\n`) line ending only. Does not match a bare LF or bare CR.

```go
chomp.Crlf().Run("\r\nHello")
// rem: "Hello"
// ext: "\r\n"
```

### LineEnding

Matches either `\n` (LF) or `\r\n` (CRLF). Does not match a bare CR; see `Eol` if a bare CR should be treated as a legacy-Mac line terminator.

```go
chomp.LineEnding().Run("\nHello")
// rem: "Hello"
// ext: "\n"
```

### Eol

Scans and returns text before any line ending. The line ending is discarded. Unlike `LineEnding`, a bare CR is also consumed here, treated as a legacy-Mac line terminator.

```go
chomp.Eol().Run("Hello, World!\nNext line")
// rem: "Next line"
// ext: "Hello, World!"
```

---

## Predicates

Predicates are used with `While`, `WhileN`, `WhileNM`, `WhileNot`, `WhileNotN`, and `WhileNotNM`.

| Predicate        | Description                                            |
| ---------------- | ------------------------------------------------------ |
| `IsDigit`        | Decimal digits (0-9) and Unicode Nd category           |
| `IsLetter`       | ASCII letters (a-z, A-Z) and Unicode letter categories |
| `IsAlphanumeric` | Combination of `IsDigit` and `IsLetter`                |
| `IsLineEnding`   | Line ending characters (`\n`, `\r`)                    |
| `IsSpace`        | Space (` `) or tab (`\t`)                              |
| `IsMultispace`   | Space, tab, newline, or carriage return                |
| `IsHexDigit`     | Hexadecimal digits (0-9, a-f, A-F)                     |
| `IsOctalDigit`   | Octal digits (0-7)                                     |
| `IsBinaryDigit`  | Binary digits (0-1)                                    |

---

## Error Reporting

When the input doesn't match, the failure is a `chomp.CombinatorParseError`, reachable via `errors.As` through any wrapping error. Mistakes in the grammar itself, such as an out-of-range index passed to `I` or a negative count passed to `Repeat`, have no position in the input and return a plain error. Rendering is layered:

- **`Error()`** - a single line, safe for any log pipeline (`\n`-delimited collectors treat a newline as a record boundary):

```go
_, _, err := chomp.All(
    chomp.Until("."),
    chomp.Tag("."),
    chomp.Digit(),
    chomp.Tag("."),
    chomp.Digit(),
).Run("version = 1.4.x")
fmt.Println(err)
// chomp: parse error at line 1, column 15 (offset 14): expected digit
```

- **`Snippet()`** - opt-in, reached via `errors.As`, for a human at a terminal:

```go
var pe chomp.CombinatorParseError
errors.As(err, &pe)
fmt.Println(err.Error() + "\n" + pe.Snippet())
// chomp: parse error at line 1, column 15 (offset 14): expected digit
//   |
// 1 | version = 1.4.x
//   |               ^ expected digit
```

- **`LogValue()`** - implements `slog.LogValuer`, so a structured logger gets `offset`/`line`/`column`/`expected` (and `context`, once a failure occurred inside a labelled grammar rule) as fields, not a string to parse:

```go
logger.Error("failed to parse manifest", "err", err)
// {"level":"ERROR","msg":"failed to parse manifest","err":{"offset":14,"line":1,"column":15,"expected":"digit"}}
```

`pe.Offset()` and `pe.Position()` give the byte offset and 1-based, rune-aware line/column directly, and work whether or not the error has escaped `Run` - reading `pe.State` directly only works before that point. An error returned by `Run` (or passed through `chomp.Finalize`) no longer references the original input at all, so holding onto it doesn't pin the whole input in memory, however large.

To tell failures apart, use `errors.As` for the type or `errors.Is` for a wrapped error:

- **`chomp.ParserError`**, **`chomp.RangedParserError`** - internal wrappers most combinators add; `errors.As` still reaches the underlying `chomp.CombinatorParseError` straight through them.
- **`chomp.CutError`** - returned once `Cut` has committed to a parsing path; `errors.As(err, &chomp.CutError{})` distinguishes a fatal failure from a recoverable one.
- **`chomp.AlternativesError`** - returned by `First` when every alternative fails. It reports the alternative that got furthest into the input, and lists what each one expected if several stopped at the same offset, such as `expected "let", "const" or "var"`. `errors.As` finds that same failure, `errors.Is` checks every alternative, and `Errs` holds each alternative's own error.
- **`chomp.CombinatorParseError.Cause`** - set by `MapRes` to the mapper's own error; reachable via `errors.Is`/`errors.As` through `Unwrap`, so a caller can branch on a stdlib sentinel. `Error()` and `Snippet()` show its message in place of `expected ...`, and `LogValue()` emits it as `cause` in place of `expected`.

Combining position, grammar context, and a stdlib sentinel in one grammar:

```go
_, _, err := chomp.Label("port", chomp.MapRes(chomp.Digit(), strconv.Atoi)).Run("99999999999999999999")

var pe chomp.CombinatorParseError
errors.As(err, &pe)
fmt.Println(pe.Position())  // 1 1
fmt.Println(pe.Labels)      // [port]
fmt.Println(errors.Is(err, strconv.ErrRange)) // true
```

### Label

Attaches a grammar-level name to any failure beneath a combinator, so an error speaks in the grammar's own terms rather than internal combinator names. Nested `Label`s chain outermost-first.

```go
chomp.Label("manifest", chomp.Label("version", chomp.All(
    chomp.Until("."),
    chomp.Tag("."),
    chomp.Digit(),
    chomp.Tag("."),
    chomp.Digit(),
))).Run("version = 1.4.x")
fmt.Println(err)
// chomp: parse error at line 1, column 15 (offset 14): expected digit while parsing manifest > version
```

`Snippet()` and `LogValue()`'s `context` field render the same chain.

### Expect

Sets what an error says was expected when a combinator fails at the start of its input. Use it where the built-in wording is too general, such as with `Verify` or `Satisfy`, or to give a group of alternatives one name. A failure further into the input keeps its own message.

```go
octet := chomp.Verify(
    chomp.MapRes(chomp.Digit(), strconv.Atoi),
    func(n int) bool { return n < 256 })

_, _, err := octet.Run("300")
fmt.Println(err)
// chomp: parse error at line 1, column 1 (offset 0): expected a value satisfying the predicate

_, _, err = chomp.Expect("a number from 0 to 255", octet).Run("300")
fmt.Println(err)
// chomp: parse error at line 1, column 1 (offset 0): expected a number from 0 to 255
```

`Label` says where in the grammar a failure happened, and `Expect` says what should have been there. They can be used together.
