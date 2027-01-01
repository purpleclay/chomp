package chomp_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func assertEqual[T any](t *testing.T, want, got T) {
	t.Helper()
	assertEqualf(t, want, got, "not equal")
}

func assertEqualf[T any](t *testing.T, want, got T, format string, args ...any) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Errorf(format+"\nwant: %#v\n got: %#v", append(args, want, got)...)
	}
}

func assertContains(t *testing.T, s, substr string) {
	t.Helper()
	if !strings.Contains(s, substr) {
		t.Errorf("%q does not contain %q", s, substr)
	}
}

func assertNotContains(t *testing.T, s, substr string) {
	t.Helper()
	if strings.Contains(s, substr) {
		t.Errorf("%q must not contain %q", s, substr)
	}
}

func requireLen[T any](t *testing.T, got []T, want int) {
	t.Helper()
	if len(got) != want {
		t.Fatalf("want length %d, got %d: %#v", want, len(got), got)
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func requireErrorIs(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("want an error matching: %v\n got: %v", target, err)
	}
}

func requireErrorAs[T any](t *testing.T, err error, target *T) {
	t.Helper()
	if !errors.As(err, target) {
		t.Fatalf("want an error of type %T\n got: %#v", *target, err)
	}
}
