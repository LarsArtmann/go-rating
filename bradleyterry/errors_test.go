package bradleyterry_test

import (
	"testing"

	"github.com/larsartmann/go-rating/bradleyterry"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "bradleyterry",
		errcontract.Rejection("bradleyterry.invalid_option", bradleyterry.ErrInvalidOption),
		errcontract.Rejection("bradleyterry.self_comparison", bradleyterry.ErrSelfComparison),
		errcontract.Rejection("bradleyterry.no_games", bradleyterry.ErrNoGames),
		errcontract.Rejection("bradleyterry.disconnected", bradleyterry.ErrDisconnected),
		errcontract.Rejection("bradleyterry.missing_skill", bradleyterry.ErrMissingSkill),
		errcontract.Rejection("bradleyterry.no_finite_estimate", bradleyterry.ErrNoFiniteEstimate),
		errcontract.Rejection("bradleyterry.no_convergence", bradleyterry.ErrNoConvergence),
	)
}
