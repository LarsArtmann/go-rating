// Package errorcontext holds what the packages of the library share to say
// what is wrong and where: Of states what is wrong in place of the generic
// message of a sentinel, and In puts the place in front of the message of an
// error. Both keep the family and the code of the error they build on, so the
// result prints its code exactly once.
package errorcontext

import (
	"fmt"
	"strconv"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Of returns an error with the family and the code of cause whose message is
// built from format and args: what is wrong, stated completely, with the
// offending value and the requirement, for example "k is -1, it must be
// finite and positive". cause is a sentinel of the library, whose own message
// is the generic statement of its condition; the formatted message replaces
// it. The result still matches cause through errors.Is, which compares the
// code and the family. A cause that is not an Error of go-error-family, nil
// included, is returned unchanged.
func Of(cause error, format string, args ...any) error {
	named, ok := familyError(cause)
	if !ok {
		return cause
	}

	return withMessage(named, fmt.Sprintf(format, args...))
}

// In returns an error with the family and the code of err whose message is
// the text built from format and args, a colon, and the message of err. The
// text names the place where err arose, for example "the duel between sides 0
// and 1: side 0 has rating NaN". An err that is not an Error of
// go-error-family, for example an error of another program, is returned
// unchanged.
func In(err error, format string, args ...any) error {
	named, ok := familyError(err)
	if !ok {
		return err
	}

	return withMessage(named, fmt.Sprintf(format, args...)+": "+named.Message())
}

// NilOption returns, for a package whose invalid-option sentinel is invalid,
// the error for the option at position that is nil: a nil function would
// panic when the package applies it.
func NilOption(invalid error, position int) error {
	return Of(invalid, "option %d is nil, it must be one of the option functions of the package", position+1)
}

// Count names n things for a message: Count(1, "side") is "1 side" and
// Count(2, "side") is "2 sides". Give the noun in its singular form; a noun
// whose plural is not the singular with an s appended goes through Plural.
func Count(n int, noun string) string {
	return Plural(n, Noun{One: noun, Many: noun + "s"})
}

// Noun names one kind of thing in both of its forms: One is the singular and
// Many the plural. The fields are named at every call site, so the two forms
// cannot be swapped by position.
type Noun struct {
	One  string
	Many string
}

// Plural names n things for a message whose plural is irregular, given in
// both forms: Plural(1, Noun{One: "entry", Many: "entries"}) is "1 entry" and
// Plural(2, Noun{One: "entry", Many: "entries"}) is "2 entries". A noun that
// takes an s goes through Count.
func Plural(n int, noun Noun) string {
	if n == 1 {
		return strconv.Itoa(n) + " " + noun.One
	}

	return strconv.Itoa(n) + " " + noun.Many
}

// familyError returns err when err itself is the Error of go-error-family,
// the only kind of error this package rebuilds. An error that only wraps
// one, such as a wrapper of another program, is not one: rebuilding it would
// lose the message of that program. errors.Is cannot tell the two apart,
// because it also matches a wrapped error by code and family; the type
// assertion looks at err itself.
func familyError(err error) (*errorfamily.Error, bool) {
	named, ok := err.(*errorfamily.Error) //nolint:errorlint // err itself must be the Error, not a wrapper of one

	return named, ok
}

// withMessage returns named with another message. Everything else named
// carries stays: its cause, its context, its exit code and its HTTP status.
// Each is copied only when named carries it, because every With method of
// go-error-family clones the error, and a sentinel of the library carries
// none of them.
func withMessage(named *errorfamily.Error, message string) *errorfamily.Error {
	rebuilt := errorfamily.New(named.Family(), named.Code(), message)

	if cause := named.Cause(); cause != nil {
		rebuilt = rebuilt.WithCause(cause)
	}

	if details := named.ErrorContext(); len(details) > 0 {
		rebuilt = rebuilt.WithContextMap(details)
	}

	if code := named.ExitCode(); code != 0 {
		rebuilt = rebuilt.WithExitCode(code)
	}

	if status := named.HTTPStatus(); status != 0 {
		rebuilt = rebuilt.WithHTTPStatus(status)
	}

	return rebuilt
}
