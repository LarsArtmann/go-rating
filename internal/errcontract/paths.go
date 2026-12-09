package errcontract

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// violationsPerPath bounds how many violations one path can have: one per
// rule that can fail at the same time.
const violationsPerPath = 3

// Trigger makes the rejected call whose error a Path pins.
type Trigger func() error

// Path is one way a caller gets an error from the library. Trigger makes the
// rejected call, Sentinel is the sentinel the error must match, and Message
// is what the error must say after its code, for example "the sample is 2,
// it must be 1".
type Path struct {
	Name     string
	Trigger  Trigger
	Sentinel error
	Message  string
}

// AssertPaths fails t for every path of paths that breaks the contract; it
// reports what PathViolations finds.
func AssertPaths(t *testing.T, want []Sentinel, paths ...Path) {
	t.Helper()

	for _, violation := range PathViolations(want, paths...) {
		t.Error(violation)
	}
}

// PathViolations returns how the paths break the contract: the error of a
// path exists, matches its sentinel through errors.Is, and says exactly the
// Message of the path after the code of the sentinel, which it prints once.
// Every sentinel of want must be reached by at least one path.
func PathViolations(want []Sentinel, paths ...Path) []string {
	found := make([]string, 0, violationsPerPath*len(paths)+len(want))

	reached := make(map[string]bool, len(paths))
	for _, entry := range paths {
		found = append(found, pathViolations(entry)...)
		reached[errorfamily.Code(entry.Sentinel)] = true
	}

	return append(found, unreached(want, reached)...)
}

// unreached returns the violation of every sentinel of want that no path
// reaches.
func unreached(want []Sentinel, reached map[string]bool) []string {
	found := make([]string, 0, len(want))

	for _, sentinel := range want {
		if !reached[sentinel.Code] {
			found = append(found, fmt.Sprintf("sentinel %q: no path reaches it", sentinel.Code))
		}
	}

	return found
}

// pathViolations returns how the error of the call of the path breaks the
// contract.
func pathViolations(entry Path) []string {
	if entry.Trigger == nil {
		return []string{fmt.Sprintf("path %q: it has no trigger", entry.Name)}
	}

	err := entry.Trigger()
	if err == nil {
		return []string{fmt.Sprintf("path %q: the call returned no error", entry.Name)}
	}

	found := make([]string, 0, violationsPerPath)
	if !errors.Is(err, entry.Sentinel) {
		found = append(found,
			fmt.Sprintf("path %q: the error does not match its sentinel: %q", entry.Name, err.Error()))
	}

	return append(found, saidViolations(entry, err)...)
}

// saidViolations returns how what the error says differs from what the path
// pins: the code of its sentinel once, in front, and then exactly Message.
func saidViolations(entry Path, err error) []string {
	var found []string

	sentinelCode := errorfamily.Code(entry.Sentinel)
	prefix := "[" + errorfamily.Classify(entry.Sentinel).String() + ":" + sentinelCode + "] "
	message := err.Error()

	if !strings.HasPrefix(message, prefix) {
		found = append(found, fmt.Sprintf("path %q: message %q does not start with %q", entry.Name, message, prefix))

		return found
	}

	statement := strings.TrimPrefix(message, prefix)
	if statement != entry.Message {
		found = append(found, fmt.Sprintf("path %q: message is %q, want %q", entry.Name, message, prefix+entry.Message))
	}

	if strings.Contains(statement, sentinelCode) {
		found = append(found, fmt.Sprintf("path %q: message %q repeats its code %q", entry.Name, message, sentinelCode))
	}

	return found
}
