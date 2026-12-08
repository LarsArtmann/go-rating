// Package duel holds what the duel systems of the library share: a duel as two
// one-game rating periods, and the checks of the players, the outcomes and the
// sides such a system rates or predicts.
package duel

import (
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// minSides is the fewest sides a predicted match can have.
const minSides = 2

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side: each side is rated in its own rating period
// against the other's pre-match skill by rate, with outcome and its Opposite().
func Duel[S any](a, b S, outcome rating.Outcome, rate func(S, []S, []rating.Outcome) (S, error)) (S, S, error) {
	var zero S

	aSkill, err := rate(a, []S{b}, []rating.Outcome{outcome})
	if err != nil {
		return zero, zero, err
	}

	bSkill, err := rate(b, []S{a}, []rating.Outcome{outcome.Opposite()})
	if err != nil {
		return zero, zero, err
	}

	return aSkill, bSkill, nil
}

// CheckPlayers validates the player and every opponent of a rating period
// with check, naming the player and the offending opponent.
func CheckPlayers[S any](player S, opponents []S, check func(S) error) error {
	if err := check(player); err != nil {
		return errorcontext.In(err, "the player")
	}

	for j, opponent := range opponents {
		if err := check(opponent); err != nil {
			return errorcontext.In(err, "opponent %d", j)
		}
	}

	return nil
}

// CheckOutcomes rejects any outcome other than win, draw or loss, naming it.
func CheckOutcomes(outcomes []rating.Outcome) error {
	for j, outcome := range outcomes {
		switch outcome {
		case rating.Win, rating.Draw, rating.Loss:
		default:
			return errorcontext.Of(rating.ErrUnsupported, "outcome %d is %v, it must be Win, Draw or Loss", j, outcome)
		}
	}

	return nil
}

// CheckIdle rejects a negative number of periods, wrapping invalid, and a
// player that check rejects; zero periods are valid.
func CheckIdle[S any](player S, periods int, check func(S) error, invalid error) error {
	if periods < 0 {
		return errorcontext.Of(invalid, "periods is %d, it must not be negative", periods)
	}

	if err := check(player); err != nil {
		return errorcontext.In(err, "the player")
	}

	return nil
}

// CheckSides requires at least two sides and validates the skill of every side
// with check, naming the side.
func CheckSides[S any](skills []S, check func(S) error) error {
	if len(skills) < minSides {
		return errorcontext.Of(rating.ErrTooFewSides, "the match has %s, it needs at least two",
			errorcontext.Count(len(skills), "side"))
	}

	for side, skill := range skills {
		if err := check(skill); err != nil {
			return errorcontext.In(err, "side %d", side)
		}
	}

	return nil
}
