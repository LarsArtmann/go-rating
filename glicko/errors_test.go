package glicko_test

import (
	"testing"

	"github.com/larsartmann/go-rating/glicko"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "glicko",
		errcontract.Rejection("glicko.invalid_option", glicko.ErrInvalidOption),
		errcontract.Rejection("glicko.mismatched_result", glicko.ErrMismatchedResult),
	)
}
