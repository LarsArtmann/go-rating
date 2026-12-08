package openskill_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/openskill"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "openskill",
		errcontract.Rejection("openskill.invalid_option", openskill.ErrInvalidOption),
		errcontract.Rejection("openskill.overflow", openskill.ErrOverflow),
	)
}
