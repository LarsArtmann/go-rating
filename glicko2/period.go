// This file holds the rating period of Glicko-2: a game of a period, the update of one player against the games of a period, and the inactivity between periods.

package glicko2

import (
	"math"

	"github.com/larsartmann/go-rating/internal/duel"
)

// Game is one game of a rating period: Opponent is the other player's skill
// as it was at the end of the previous period, and Outcome is the player's
// result of that game, for example Game{Opponent: other, Outcome: rating.Win}.
type Game = duel.Game[Skill]

// RatePeriod returns the player's skill after one rating period, steps 1 to 8
// of the paper: games are the games the player played in that period, and a
// period without games grows only the deviation, as an idle period does. The
// zero value of a system is an error wrapping ErrInvalidOption, an unusable
// skill one wrapping rating.ErrInvalidSkill and an outcome other than win,
// draw or loss one wrapping rating.ErrUnsupported; the last two name the
// player or the game.
// player is the skill at the END of the previous period and every opponent
// is the skill it had at the end of that same previous period, never
// updated inside the period.
func (g *Glicko2) RatePeriod(player Skill, games ...Game) (Skill, error) {
	if err := duel.CheckSystem(g, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	if err := duel.CheckPeriod(player, games, checkSkill); err != nil {
		return Skill{}, err
	}

	prior := toScale(player)

	varianceSum, deltaSum := opponentSums(prior.mu, games)
	if varianceSum == 0 {
		// No informative games, so only the paper's idle-period rule applies.
		return g.Idle(player, 1)
	}

	v := 1 / varianceSum

	sigma, err := newVolatility(player.Volatility, prior.phi, v, v*deltaSum, g.tau)
	if err != nil {
		return Skill{}, err
	}

	return prior.updated(sigma, v, deltaSum), nil
}

// Idle returns the player's skill after periods rating periods in a row
// without competition: rating and volatility stay unchanged and the deviation
// grows each period per the paper's idle rule, in one step whatever the number
// of periods. The grown deviation is capped at the larger of the player's own
// deviation and the newcomer deviation, so Idle never lowers a deviation. The
// zero value of a system and a negative periods are errors wrapping
// ErrInvalidOption, an unusable player one wrapping rating.ErrInvalidSkill;
// zero periods returns the player unchanged.
func (g *Glicko2) Idle(player Skill, periods int) (Skill, error) {
	if err := duel.CheckSystem(g, ErrInvalidOption); err != nil {
		return Skill{}, err
	}

	return duel.Idle(player, periods, checkSkill, ErrInvalidOption, g.grown)
}

// grown returns the player's skill after periods idle periods: the deviation
// grown in one step by grownDeviation, then kept between the player's own
// deviation and the larger of the player's own and the newcomer's. Glickman's
// step 6 grows the deviation without a cap, so the band is this package's
// extension: an idle player never ends a period with less uncertainty than
// it brought.
func (g *Glicko2) grown(player Skill, periods int) Skill {
	reached := grownDeviation(player, periods)
	limit := math.Max(player.Deviation, g.initial.Deviation)

	idle := player
	idle.Deviation = math.Min(math.Max(reached, player.Deviation), limit)

	return idle
}

// grownDeviation returns the player's deviation after periods idle periods,
// uncapped: step 6 without a game grows phi to sqrt(phi^2 + sigma^2) per
// period, so periods of them grow it to sqrt(phi^2 + periods*sigma^2), which
// one step computes on the Glicko-2 scale for any number of periods.
func grownDeviation(player Skill, periods int) float64 {
	phi := player.Deviation / scaleFactor
	sigma := player.Volatility

	return scaleFactor * math.Sqrt(phi*phi+float64(periods)*sigma*sigma)
}

// opponentSums returns the variance sum of step 3 and the improvement sum of
// steps 4 and 7 over the games of the period; player is the player's mean on
// the Glicko-2 scale.
func opponentSums(player float64, games []Game) (float64, float64) {
	var varianceSum, deltaSum float64

	for _, game := range games {
		opponent := toScale(game.Opponent)
		g := gOf(opponent.phi)
		e := expectedOf(player, opponent.mu, g)
		varianceSum += g * g * e * (1 - e)
		deltaSum += g * (game.Outcome.Points() - e)
	}

	return varianceSum, deltaSum
}
