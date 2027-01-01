package chomp_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/purpleclay/chomp"
)

func TestFinalizeDropsOriginalInput(t *testing.T) {
	input := strings.Repeat("x", 8*1024*1024)

	collected := make(chan struct{})
	runtime.SetFinalizer(unsafe.StringData(input), func(*byte) {
		close(collected)
	})

	_, _, err := chomp.Tag("nomatch").Run(input)
	requireError(t, err)

	for range 20 {
		runtime.GC()
		select {
		case <-collected:
			runtime.KeepAlive(err)
			return
		case <-time.After(20 * time.Millisecond):
		}
	}

	t.Fatal("original input's backing array was not collected; the escaped error still retains it")
}

func TestFinalizeIsIdempotent(t *testing.T) {
	t.Parallel()

	_, _, rawErr := chomp.Tag("Hello")(chomp.NewState("Goodbye"))
	requireError(t, rawErr)

	once := chomp.Finalize(rawErr)
	twice := chomp.Finalize(once)

	assertEqualf(t, rawErr.Error(), once.Error(), "finalising must not change the rendered message")
	assertEqual(t, once.Error(), twice.Error())

	var pe1, pe2 chomp.CombinatorParseError
	requireErrorAs(t, once, &pe1)
	requireErrorAs(t, twice, &pe2)
	assertEqualf(t, pe1, pe2, "applying Finalize twice must be a no-op")
	assertEqual(t, pe1.Snippet(), pe2.Snippet())
}

func TestFinalizeAlternativesErrorDoesNotMutateRetainedCopy(t *testing.T) {
	t.Parallel()

	first := chomp.First(chomp.Tag("Light"), chomp.Tag("Dark"))
	_, _, rawErr := first(chomp.NewState("Knight"))
	requireError(t, rawErr)

	var retained chomp.AlternativesError
	requireErrorAs(t, rawErr, &retained)

	var peBefore chomp.CombinatorParseError
	requireErrorAs(t, retained.Errs[0], &peBefore)
	if got := peBefore.State.Rest(); got != "Knight" {
		t.Fatalf("sanity check: State starts live, got: %q", got)
	}

	_ = chomp.Finalize(rawErr)

	var peAfter chomp.CombinatorParseError
	requireErrorAs(t, retained.Errs[0], &peAfter)
	assertEqualf(t, "Knight", peAfter.State.Rest(),
		"finalizing rawErr must not clear State in a separately retained copy's inner errors")
}

// assertSnippetStableAcrossFinalize proves Snippet renders identically
// whether read from a raw, unfinalised error (c invoked directly against a
// State) or from the finalised error Run returns for the same failure.
func assertSnippetStableAcrossFinalize[T any](t *testing.T, input string, c chomp.Combinator[T]) {
	t.Helper()

	_, _, rawErr := c(chomp.NewState(input))
	requireError(t, rawErr)
	var rawPE chomp.CombinatorParseError
	requireErrorAs(t, rawErr, &rawPE)

	_, _, runErr := c.Run(input)
	requireError(t, runErr)
	var finalPE chomp.CombinatorParseError
	requireErrorAs(t, runErr, &finalPE)

	assertEqual(t, rawPE.Error(), finalPE.Error())
	assertEqual(t, rawPE.Snippet(), finalPE.Snippet())
}

func TestSnippetIdenticalBeforeAndAfterFinalize(t *testing.T) {
	t.Parallel()

	t.Run("MidLine", func(t *testing.T) {
		t.Parallel()
		assertSnippetStableAcrossFinalize(t, "version = 1.4.x", chomp.All(
			chomp.Until("."), chomp.Tag("."), chomp.Digit(), chomp.Tag("."), chomp.Digit(),
		))
	})

	t.Run("Tabbed", func(t *testing.T) {
		t.Parallel()
		assertSnippetStableAcrossFinalize(t, "a\tb\tX", chomp.Pair(chomp.Tag("a\tb\t"), chomp.Tag("Y")))
	})

	t.Run("LongLineTruncated", func(t *testing.T) {
		t.Parallel()
		input := strings.Repeat("x", 150) + "!"
		assertSnippetStableAcrossFinalize(t, input, chomp.Pair(chomp.Take(120), chomp.Tag("Y")))
	})

	t.Run("MultiByte", func(t *testing.T) {
		t.Parallel()
		assertSnippetStableAcrossFinalize(t, "こんにちは、World",
			chomp.Pair(chomp.Tag("こんにちは、"), chomp.Tag("Earth")))
	})
}
