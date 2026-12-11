// This file holds the rating period of the original Glicko system: a game of a period, the update of one player against the games of a period, the inactivity between periods, and their validation.

package glicko

import (
	"math"

	"github.com/larsartmann/go-rating/internal/duel"
)

// Game is one game of a rating period: Opponent is the other player's skill
// as it was at the end of the previous period, and Outcome is the player's
// result of that game, for example Game{Opponent: other, Outcome: rating.Win}.
type Game = duel.Game[Skill]

// RatePeriod returns the player's skill after one rating period, steps 1 and
// 2 of the paper: games are the games the player played in that period, all
// simultaneous, and no game means a period without competition. Step 1b first
// grows the deviation by c since the last period, never past an unrated
// player's deviation, then the games shrink it, never under the paper's
// recommended floor. The zero value of a system is an error wrapping
// ErrInvalidOption, an unusable skill one wrapping rating.ErrInvalidSkill and
// an outcome other than win, draw or loss one wrapping rating.ErrUnsupported;
// the last two name the player or the game.
// The period contract is that player is the skill at the end of the previous
// rating period and every opponent is the skill it had at the end of that
// same previous period, never updated inside the period.
func (g *Glicko) RatePeriod(player Skill, games ...Game) (Skill, error) {
	if err := duel.CheckSystem(g, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	if err := duel.CheckPeriod(player, games, checkSkill); err != nil {
		return Skill{}, err
	}

	if len(games) == 0 {
		return g.Idle(player, 1) // step 2 without games reduces to step 1b
	}

	rd := idleDeviation(player.Deviation, g.c, 1)
	deltaSum, dSquared := opponentSums(player.Rating, games)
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
// The zero value of a system and a negative periods are errors wrapping
// ErrInvalidOption, an unusable player one wrapping rating.ErrInvalidSkill;
// zero periods returns the player unchanged.
func (g *Glicko) Idle(player Skill, periods int) (Skill, error) {
	if err := duel.CheckSystem(g, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	return duel.Idle(player, periods, checkSkill, ErrInvalidOption, g.grown)
}

// grown returns the player's skill after periods idle periods: the rating
// unchanged and step 1b applied that many times.
func (g *Glicko) grown(player Skill, periods int) Skill {
	return Skill{
		Rating:    player.Rating,
		Deviation: idleDeviation(player.Deviation, g.c, float64(periods)),
	}
}

// opponentSums returns the sums of step 2 over the games of the period: the
// weighted outcome surprises and the estimated variance of the player's strength.
func opponentSums(playerRating float64, games []Game) (float64, float64) {
	var deltaSum, information float64

	for _, game := range games {
		gJ := gOf(game.Opponent.Deviation)
		e := expectedOf(playerRating, game.Opponent.Rating, gJ)
		deltaSum += gJ * (game.Outcome.Points() - e)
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
