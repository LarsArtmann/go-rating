package rating_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "rating",
		errcontract.Rejection("rating.too_few_sides", rating.ErrTooFewSides),
		errcontract.Rejection("rating.rank_count", rating.ErrRankCount),
		errcontract.Rejection("rating.negative_rank", rating.ErrNegativeRank),
		errcontract.Rejection("rating.weight_count", rating.ErrWeightCount),
		errcontract.Rejection("rating.invalid_weight", rating.ErrInvalidWeight),
		errcontract.Rejection("rating.non_finite_skill", rating.ErrNonFiniteSkill),
		errcontract.Rejection("rating.unsupported", rating.ErrUnsupported),
		errcontract.Orchestration("rating.skill_type", rating.ErrSkillType),
		errcontract.Rejection("rating.duplicate_key", rating.ErrDuplicateKey),
		errcontract.Orchestration("rating.not_team_system", rating.ErrNotTeamSystem),
		errcontract.Orchestration("rating.result_count", rating.ErrResultCount),
	)
}
