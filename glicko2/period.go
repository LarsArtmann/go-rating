// This file holds the rating period of Glicko-2: the update of one player against the opponents of a period, the inactivity between periods, and their validation.

package glicko2

import (
	"math"

	"github.com/larsartmann/go-rating/internal/duel"
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// RatePeriod returns the player's skill after one rating period, steps 1 to 8
// of the paper: outcomes[i] is the player's result against opponents[i]; the
// slices must have the same length and every skill and outcome must be usable.
// player is the skill at the END of the previous period and opponents are
// their skills as they were at the end of that same previous period, never
// updated inside the period.
func (g *Glicko2) RatePeriod(player Skill, opponents []Skill, outcomes []rating.Outcome) (Skill, error) {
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

	playerMu := (player.Rating - scaleCenter) / scaleFactor
	phi := player.Deviation / scaleFactor

	varianceSum, deltaSum := opponentSums(playerMu, opponents, outcomes)
	if varianceSum == 0 {
		// No informative games, so only the paper's idle-period rule applies.
		return g.Idle(player, 1)
	}

	v := 1 / varianceSum

	sigma, err := newVolatility(player.Volatility, phi, v, v*deltaSum, g.tau)
	if err != nil {
		return Skill{}, err
	}

	return newSkill(playerMu, phi, sigma, v, deltaSum), nil
}

// Idle returns the player's skill after periods rating periods in a row
// without competition: rating and volatility stay unchanged and the deviation
// grows each period per the paper's idle rule, capped at the newcomer deviation.
func (g *Glicko2) Idle(player Skill, periods int) (Skill, error) {
	if err := duel.CheckIdle(player, periods, checkSkill, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	if periods == 0 {
		return player, nil
	}

	phi := player.Deviation / scaleFactor
	for range periods {
		// Step 6 without a game: phi grows to sqrt(phi^2 + sigma^2).
		phi = math.Sqrt(phi*phi + player.Volatility*player.Volatility)
	}

	return Skill{
		Rating:     player.Rating,
		Deviation:  math.Min(scaleFactor*phi, g.initial.Deviation),
		Volatility: player.Volatility,
	}, nil
}

// newSkill converts back to the Glicko scale after the paper's steps 6 to 8;
// deltaSum is the sum of step 4, which step 7 reuses for the new rating.
func newSkill(mu, phi, sigma, v, deltaSum float64) Skill {
	phiStar := math.Sqrt(phi*phi + sigma*sigma)
	phiPrime := 1 / math.Sqrt(1/(phiStar*phiStar)+1/v)
	muPrime := mu + phiPrime*phiPrime*deltaSum

	return Skill{
		Rating:     scaleFactor*muPrime + scaleCenter,
		Deviation:  scaleFactor * phiPrime,
		Volatility: sigma,
	}
}

// opponentSums returns the variance sum of step 3 and the improvement sum of
// steps 4 and 7 over the player's opponents; mu is on the Glicko-2 scale.
func opponentSums(mu float64, opponents []Skill, outcomes []rating.Outcome) (float64, float64) {
	var varianceSum, deltaSum float64

	for j, opponent := range opponents {
		g := gOf(opponent.Deviation / scaleFactor)
		e := expectedOf(mu, (opponent.Rating-scaleCenter)/scaleFactor, g)
		varianceSum += g * g * e * (1 - e)
		deltaSum += g * (outcomes[j].Points() - e)
	}

	return varianceSum, deltaSum
}
