package all_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/errfirst/internal/all"
)

// TestJoinRegression covers the behavior that the original buggy Join broke:
// when multiple errors are aggregated, every later error must remain
// individually detectable via errors.Is/errors.As (not just the first).
func TestJoinRegression(t *testing.T) {
	sentinel1 := errors.New("sentinel-1")
	sentinel2 := errors.New("sentinel-2")
	sentinel3 := errors.New("sentinel-3")

	// Three distinct errors aggregated; each must be detectable.
	err := all.Join(sentinel1, sentinel2, sentinel3)
	if err == nil {
		t.Fatal("expected non-nil aggregated error")
	}
	for _, want := range []error{sentinel1, sentinel2, sentinel3} {
		if !errors.Is(err, want) {
			t.Errorf("errors.Is(err, %v) = false; later error lost during aggregation", want)
		}
	}
}

// TestJoinNilSkipped ensures nil inputs are dropped and do not affect
// detectability of the remaining errors.
func TestJoinNilSkipped(t *testing.T) {
	err := all.Join(nil, all.ErrA, nil, all.ErrB, nil)
	if !errors.Is(err, all.ErrA) || !errors.Is(err, all.ErrB) {
		t.Fatalf("got %v; expected both ErrA and ErrB detectable", err)
	}
}

// TestJoinEmpty returns nil when given no errors (or only nils).
func TestJoinEmpty(t *testing.T) {
	if got := all.Join(); got != nil {
		t.Fatalf("Join() = %v; want nil", got)
	}
	if got := all.Join(nil, nil); got != nil {
		t.Fatalf("Join(nil, nil) = %v; want nil", got)
	}
}

// TestJoinSingleError returns the single error unchanged (not wrapped) so
// errors.Is/errors.As keep working as before.
func TestJoinSingleError(t *testing.T) {
	err := all.Join(all.ErrA)
	if !errors.Is(err, all.ErrA) {
		t.Fatalf("errors.Is(err, ErrA) = false; want true")
	}
}

// TestJoinAsWrappedError ensures errors.As can reach a wrapped custom error
// type aggregated alongside others.
type myErr struct{ msg string }

func (e *myErr) Error() string { return fmt.Sprintf("myErr: %s", e.msg) }

func TestJoinAsWrappedError(t *testing.T) {
	target := &myErr{msg: "boom"}
	err := all.Join(target, all.ErrA)

	var got *myErr
	if !errors.As(err, &got) {
		t.Fatalf("errors.As(err, *myErr) = false; later/different error type lost")
	}
	if got != target {
		t.Fatalf("errors.As matched wrong value: got %#v want %#v", got, target)
	}
}
