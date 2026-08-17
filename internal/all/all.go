package all

import (
	"errors"
	"strings"
)

// multiError aggregates multiple errors into a single error while keeping
// each constituent error detectable via errors.Is / errors.As.
//
// It implements the Unwrap() []error convention (see errors.Join), so the
// standard library traverses every aggregated error rather than only the
// first. This is what preserves detectability: the previously lost "later"
// errors remain reachable after aggregation.
type multiError struct{ errs []error }

func (m *multiError) Error() string {
	if len(m.errs) == 0 {
		return ""
	}
	parts := make([]string, len(m.errs))
	for i, e := range m.errs {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "; ")
}

// Unwrap returns the aggregated errors so that errors.Is and errors.As can
// match against each one individually.
func (m *multiError) Unwrap() []error { return m.errs }

// Join aggregates errs into a single error. nil inputs are skipped; if no
// non-nil error remains, Join returns nil. Otherwise it returns a multiError
// that preserves every aggregated error for detection via errors.Is/errors.As.
func Join(errs ...error) error {
	nonNil := errs[:0]
	for _, e := range errs {
		if e != nil {
			nonNil = append(nonNil, e)
		}
	}
	if len(nonNil) == 0 {
		return nil
	}
	if len(nonNil) == 1 {
		return nonNil[0]
	}
	return &multiError{errs: nonNil}
}

var ErrA = errors.New("a")
var ErrB = errors.New("b")
