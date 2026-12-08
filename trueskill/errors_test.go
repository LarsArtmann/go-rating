package trueskill_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/trueskill"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "trueskill",
		errcontract.Rejection("trueskill.invalid_option", trueskill.ErrInvalidOption),
		errcontract.Rejection("trueskill.floating_point", trueskill.ErrFloatingPoint),
	)
}
