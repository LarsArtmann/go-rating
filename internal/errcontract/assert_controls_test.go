package errcontract

import (
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// fake is the sentinel of a fake package that keeps every rule of the
// contract; the controls assert with it.
var fake = Rejection("fake.condition", errorfamily.NewRejection("fake.condition", "a fake sentinel"))

// TestAssertPassesAFakeSentinel proves the happy path of Assert: a sentinel
// that keeps every rule reports no violation. A sentinel that breaks a rule
// is the negative control of TestViolations.
func TestAssertPassesAFakeSentinel(t *testing.T) {
	t.Parallel()

	Assert(t, "fake", fake)
}

// TestAssertPathsPassAFakePath proves the happy path of AssertPaths: a path
// whose error matches its sentinel and says exactly what the path pins
// reports no violation, and the sentinel of the path counts as reached.
func TestAssertPathsPassAFakePath(t *testing.T) {
	t.Parallel()

	AssertPaths(t, []Sentinel{fake}, Path{
		Name: "the fake place",
		Trigger: func() error {
			return errorcontext.In(fake.Err, "the fake place")
		},
		Sentinel: fake.Err,
		Message:  "the fake place: a fake sentinel",
	})
}
