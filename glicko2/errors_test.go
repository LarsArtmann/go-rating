package glicko2_test

import (
	"testing"

	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "glicko2",
		errcontract.Rejection("glicko2.invalid_option", glicko2.ErrInvalidOption),
		errcontract.Rejection("glicko2.mismatched_result", glicko2.ErrMismatchedResult),
		errcontract.Rejection("glicko2.no_convergence", glicko2.ErrNoConvergence),
	)
}
