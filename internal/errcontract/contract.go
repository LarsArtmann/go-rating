// Package errcontract states the contract every sentinel error of the library
// keeps and what an error of the library says. The test of a package imports
// it to check the sentinels of that package and to pin the message of every
// error path of the package, and the test of this package checks every
// sentinel declaration of the module.
package errcontract

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// violationsPerSentinel bounds how many violations one sentinel can have: one
// per rule of the contract.
const violationsPerSentinel = 8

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

// Assert fails t for every sentinel of want that breaks the contract; it
// reports what Violations finds.
func Assert(t *testing.T, pkg string, want ...Sentinel) {
	t.Helper()

	for _, violation := range Violations(pkg, want...) {
		t.Error(violation)
	}
}

// Violations returns how the sentinels of want break the contract: a sentinel
// is coded with the name of pkg and its condition, belongs to its family, is
// not retryable, says what is wrong without repeating its code, and stays
// reachable through errors.Is once a call site says where it arose. Two
// sentinels of want must not share a code.
func Violations(pkg string, want ...Sentinel) []string {
	found := make([]string, 0, violationsPerSentinel*len(want))

	seen := make(map[string]bool, len(want))
	for _, sentinel := range want {
		found = append(found, codeViolations(pkg, sentinel, seen)...)
		found = append(found, familyViolations(sentinel)...)
		found = append(found, messageViolations(sentinel)...)
		found = append(found, wrapViolations(sentinel)...)
	}

	return found
}

func codeViolations(pkg string, sentinel Sentinel, seen map[string]bool) []string {
	var found []string

	if got := errorfamily.Code(sentinel.Err); got != sentinel.Code {
		found = append(found, fmt.Sprintf("sentinel %q: code is %q, want %q", sentinel.Code, got, sentinel.Code))
	}

	if !strings.HasPrefix(sentinel.Code, pkg+".") {
		found = append(
			found,
			fmt.Sprintf("sentinel %q: the code does not start with its package %q", sentinel.Code, pkg),
		)
	}

	if seen[sentinel.Code] {
		found = append(found, fmt.Sprintf("sentinel %q: two sentinels share this code", sentinel.Code))
	}

	seen[sentinel.Code] = true

	return found
}

func familyViolations(sentinel Sentinel) []string {
	var found []string

	if family := errorfamily.Classify(sentinel.Err); family != sentinel.Family {
		found = append(found, fmt.Sprintf("sentinel %q: family is %v, want %v",
			sentinel.Code, family, sentinel.Family))
	}

	if errorfamily.IsRetryable(sentinel.Err) {
		found = append(found, fmt.Sprintf("sentinel %q: it is retryable, want one the caller must not retry",
			sentinel.Code))
	}

	return found
}

func messageViolations(sentinel Sentinel) []string {
	var found []string

	prefix := "[" + sentinel.Family.String() + ":" + sentinel.Code + "] "

	message := sentinel.Err.Error()
	if !strings.HasPrefix(message, prefix) {
		found = append(found, fmt.Sprintf("sentinel %q: message %q does not start with %q",
			sentinel.Code, message, prefix))
	}

	if said := strings.TrimPrefix(message, prefix); said == "" || strings.Contains(said, sentinel.Code) {
		found = append(found, fmt.Sprintf("sentinel %q: message %q does not say what is wrong in plain words",
			sentinel.Code, message))
	}

	return found
}

func wrapViolations(sentinel Sentinel) []string {
	if errors.Is(errorcontext.Of(sentinel.Err, "at the place the test names"), sentinel.Err) {
		return nil
	}

	return []string{fmt.Sprintf("sentinel %q: errors.Is does not find it once errorcontext.Of wrapped it",
		sentinel.Code)}
}
