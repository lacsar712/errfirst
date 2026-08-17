package all

import "errors"

// Join returns the first error only.
func Join(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

var ErrA = errors.New("a")
var ErrB = errors.New("b")
