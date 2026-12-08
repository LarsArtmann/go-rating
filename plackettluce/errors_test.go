package plackettluce_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/plackettluce"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "plackettluce",
		errcontract.Rejection("plackettluce.invalid_option", plackettluce.ErrInvalidOption),
		errcontract.Rejection("plackettluce.invalid_ranking", plackettluce.ErrInvalidRanking),
		errcontract.Rejection("plackettluce.no_rankings", plackettluce.ErrNoRankings),
		errcontract.Rejection("plackettluce.never_first", plackettluce.ErrNeverFirst),
		errcontract.Rejection("plackettluce.missing_skill", plackettluce.ErrMissingSkill),
		errcontract.Rejection("plackettluce.no_finite_estimate", plackettluce.ErrNoFiniteEstimate),
		errcontract.Rejection("plackettluce.no_convergence", plackettluce.ErrNoConvergence),
	)
}
