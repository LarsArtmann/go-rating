// This file holds the rating period of the original Glicko system: the update of one player against the opponents of a period, the inactivity between periods, and their validation.

package glicko

import (
	"math"

	"github.com/larsartmann/go-rating/internal/duel"
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// RatePeriod returns the player's skill after one rating period, steps 1 and
// 2 of the paper: outcomes[i] is the player's result against opponents[i],
// all simultaneous. Step 1b first grows the deviation by c since the last
// period, never past an unrated player's deviation, then the games shrink it,
// never under the paper's recommended floor. The slices must have the same
// length and every skill and outcome must be usable; a gameless period applies the growth only.
// The period contract is that player is the skill at the end of the previous
// rating period and opponents are their skills as they were at the end of
// that same previous period, never updated inside the period.
func (g *Glicko) RatePeriod(player Skill, opponents []Skill, outcomes []rating.Outcome) (Skill, error) {
	if len(opponents) != len(outcomes) {
		return Skill{}, errorcontext.Of(ErrMismatchedResult,
			"the period lists %s but %s, and every opponent needs an outcome",
			errorcontext.Count(len(opponents), "opponent"), errorcontext.Count(len(outcomes), "outcome"))
	}

	if err := duel.CheckPlayers(player, opponents, checkSkill); err != nil {
		return Skill{}, err
	}

	if err := duel.CheckOutcomes(outcomes); err != nil {
		return Skill{}, err
	}

	if len(opponents) == 0 {
		return g.Idle(player, 1) // step 2 without games reduces to step 1b
	}

	rd := idleDeviation(player.Deviation, g.c, 1)
	deltaSum, dSquared := opponentSums(player.Rating, opponents, outcomes)
	info := 1/(rd*rd) + 1/dSquared

	return Skill{
		Rating:    player.Rating + qConstant/info*deltaSum,
		Deviation: math.Max(math.Sqrt(1/info), minDeviation),
	}, nil
}

// Idle returns the player's skill after periods rating periods in a row
// without competition, the paper's rule for an idle player applied t times:
// the rating is unchanged and the deviation grows by c each period,
// min(sqrt(RD^2 + c^2*t), 350), never under the paper's recommended floor.
// A negative periods is an error wrapping ErrInvalidOption and zero returns
// the player unchanged.
func (g *Glicko) Idle(player Skill, periods int) (Skill, error) {
	if err := duel.CheckIdle(player, periods, checkSkill, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	if periods == 0 {
		return player, nil
	}

	return Skill{
		Rating:    player.Rating,
		Deviation: idleDeviation(player.Deviation, g.c, float64(periods)),
	}, nil
}

// opponentSums returns the per-opponent sums of step 2: the weighted outcome
// surprises and the estimated variance of the player's strength.
func opponentSums(r float64, opponents []Skill, outcomes []rating.Outcome) (float64, float64) {
	var deltaSum, information float64

	for j, opponent := range opponents {
		gJ := gOf(opponent.Deviation)
		e := expectedOf(r, opponent.Rating, gJ)
		deltaSum += gJ * (outcomes[j].Points() - e)
		information += gJ * gJ * e * (1 - e)
	}

	return deltaSum, 1 / (qConstant * qConstant * information)
}

// idleDeviation applies step 1b over periods rating periods without
// competition: the deviation grows by c each period, never past an unrated
// player's deviation and never under the paper's recommended floor.
func idleDeviation(deviation, c, periods float64) float64 {
	grown := math.Sqrt(deviation*deviation + c*c*periods)

	return math.Min(math.Max(grown, minDeviation), maxDeviation)
}
