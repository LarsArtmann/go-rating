// Package errorcontext holds what the packages of the library share to say
// where an error arose: a wrap that keeps the family and the code of the
// wrapped error.
package errorcontext

import (
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Of returns cause with a message that says where it arose, built from format
// and args; cause stays reachable through errors.Is. The result keeps the
// family and the code of cause, so errorfamily.Classify and errorfamily.Code
// answer for it as they do for cause. A cause without a code, an error that
// comes from outside the library, is returned unchanged.
func Of(cause error, format string, args ...any) error {
	code := errorfamily.Code(cause)
	if code == "" {
		return cause
	}

	return errorfamily.New(errorfamily.Classify(cause), code, fmt.Sprintf(format, args...)).WithCause(cause)
}
