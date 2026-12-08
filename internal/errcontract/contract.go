// Package errcontract states the contract every sentinel error of the library
// keeps. The test of a package imports it to check the sentinels of that
// package, and the test of this package checks every sentinel declaration of
// the module.
package errcontract

import (
	"errors"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// Sentinel is one sentinel error with the code and the family the callers of
// the library may rely on.
type Sentinel struct {
	Err    error
	Code   string
	Family errorfamily.Family
}

// Rejection is a sentinel that rejects the data handed to the library.
func Rejection(code string, err error) Sentinel {
	return Sentinel{Err: err, Code: code, Family: errorfamily.Rejection}
}

// Orchestration is a sentinel that reports the calling program or a system
// breaking the contract of the package.
func Orchestration(code string, err error) Sentinel {
	return Sentinel{Err: err, Code: code, Family: errorfamily.Orchestration}
}

// Assert fails t for every sentinel of want that breaks the contract: it is
// coded with the name of package and its condition, belongs to its family, is
// not retryable, says what is wrong without naming its package, and stays
// reachable through errors.Is once a call site says where it arose. Two
// sentinels of want must not share a code.
func Assert(t *testing.T, pkg string, want ...Sentinel) {
	t.Helper()

	seen := make(map[string]bool, len(want))
	for _, s := range want {
		assertCode(t, pkg, s, seen)
		assertFamily(t, s)
		assertMessage(t, s)
		assertWrapped(t, s)
	}
}

func assertCode(t *testing.T, pkg string, s Sentinel, seen map[string]bool) {
	t.Helper()

	if got := errorfamily.Code(s.Err); got != s.Code {
		t.Errorf("sentinel %q: code is %q, want %q", s.Code, got, s.Code)
	}

	if !strings.HasPrefix(s.Code, pkg+".") {
		t.Errorf("sentinel %q: the code does not start with its package %q", s.Code, pkg)
	}

	if seen[s.Code] {
		t.Errorf("sentinel %q: two sentinels share this code", s.Code)
	}

	seen[s.Code] = true
}

func assertFamily(t *testing.T, s Sentinel) {
	t.Helper()

	if family := errorfamily.Classify(s.Err); family != s.Family {
		t.Errorf("sentinel %q: family is %v, want %v", s.Code, family, s.Family)
	}

	if errorfamily.IsRetryable(s.Err) {
		t.Errorf("sentinel %q: it is retryable, want a sentinel the caller must not retry", s.Code)
	}
}

func assertMessage(t *testing.T, s Sentinel) {
	t.Helper()

	prefix := "[" + s.Family.String() + ":" + s.Code + "] "
	message := s.Err.Error()
	if !strings.HasPrefix(message, prefix) {
		t.Errorf("sentinel %q: message %q does not start with %q", s.Code, message, prefix)
	}

	if said := strings.TrimPrefix(message, prefix); said == "" || strings.Contains(said, s.Code) {
		t.Errorf("sentinel %q: message %q does not say what is wrong in plain words", s.Code, message)
	}
}

func assertWrapped(t *testing.T, s Sentinel) {
	t.Helper()

	wrapped := errorcontext.Of(s.Err, "at the place the test names")
	if !errors.Is(wrapped, s.Err) {
		t.Errorf("sentinel %q: errors.Is does not find it once errorcontext.Of wrapped it: %v", s.Code, wrapped)
	}
}
