package all

import "errors"

// Join keeps all errors detectable via errors.Is.
func Join(errs ...error) error {
	var out error
	for _, e := range errs {
		out = errors.Join(out, e)
	}
	return out
}

var ErrA = errors.New("a")
var ErrB = errors.New("b")
