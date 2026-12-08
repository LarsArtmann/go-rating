package davidson_test

import (
	"testing"

	"github.com/larsartmann/go-rating/davidson"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "davidson",
		errcontract.Rejection("davidson.invalid_option", davidson.ErrInvalidOption),
		errcontract.Rejection("davidson.self_comparison", davidson.ErrSelfComparison),
		errcontract.Rejection("davidson.no_games", davidson.ErrNoGames),
		errcontract.Rejection("davidson.disconnected", davidson.ErrDisconnected),
		errcontract.Rejection("davidson.missing_skill", davidson.ErrMissingSkill),
		errcontract.Rejection("davidson.no_finite_estimate", davidson.ErrNoFiniteEstimate),
		errcontract.Rejection("davidson.no_convergence", davidson.ErrNoConvergence),
	)
}
