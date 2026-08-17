package all_test

import (
	"errors"
	"testing"
	"example.com/errfirst/internal/all"
)

func TestBoth(t *testing.T) {
	err := all.Join(all.ErrA, all.ErrB)
	if !errors.Is(err, all.ErrA) || !errors.Is(err, all.ErrB) {
		t.Fatalf("got %v", err)
	}
}
