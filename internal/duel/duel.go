// Package duel holds what the online rating systems of the library share: a
// game of a rating period, a duel as two one-game rating periods, the idle
// time between two periods, the round-robin average of a predictor, and the
// checks of a system, of a period and of the sides of a match.
package duel

import (
	"reflect"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// duelSides is the number of sides of a duel, the fewest a rated or predicted
// match can have.
const duelSides = 2

// Game is one game of a rating period: the opponent's skill as it was at the
// end of the previous period, and the player's result of that game. The
// glicko and glicko2 packages export it as their Game.
type Game[S any] struct {
	Opponent S              `json:"opponent"`
	Outcome  rating.Outcome `json:"outcome"`
}

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side: each side is rated in its own rating period
// against the other's pre-match skill by rate, with outcome and its Opposite().
func Duel[S any](a, b S, outcome rating.Outcome, rate func(S, ...Game[S]) (S, error)) (S, S, error) {
	var zero S

	aSkill, err := rate(a, Game[S]{Opponent: b, Outcome: outcome})
	if err != nil {
		return zero, zero, err
	}

	bSkill, err := rate(b, Game[S]{Opponent: a, Outcome: outcome.Opposite()})
	if err != nil {
		return zero, zero, err
	}

	return aSkill, bSkill, nil
}

// CheckSystem rejects the zero value of a system, whose settings no
// constructor builds, and a nil pointer to one, which is read as the zero
// value before any field is, wrapping invalid: a system comes from its New or
// its Default.
func CheckSystem[S comparable](system *S, invalid error) error {
	var zero S

	if isNil(system) || *system == zero {
		return errorcontext.Of(invalid, "the system is the zero value, build it with New or Default")
	}

	return nil
}

// isNil reports whether value is nil: a nil interface, or a nil pointer, map,
// slice, channel or function stored in one. CheckSystem reads such a system
// as the zero value, because no constructor built it and the first method that
// reads it panics.
func isNil(value any) bool {
	if value == nil {
		return true
	}

	reflected := reflect.ValueOf(value)
	kind := reflected.Kind()
	nilable := kind == reflect.Chan || kind == reflect.Func || kind == reflect.Map ||
		kind == reflect.Pointer || kind == reflect.Slice

	return nilable && reflected.IsNil()
}

// CheckPeriod validates the player and every game of a rating period with
// check, naming the player, the opponent whose skill is unusable and the game
// whose outcome is.
func CheckPeriod[S any](player S, games []Game[S], check func(S) error) error {
	if err := check(player); err != nil {
		return errorcontext.In(err, "the player")
	}

	for index, game := range games {
		if err := check(game.Opponent); err != nil {
			return errorcontext.In(err, "opponent %d", index)
		}

		if err := CheckOutcome(game.Outcome); err != nil {
			return errorcontext.In(err, "game %d", index)
		}
	}

	return nil
}

// CheckOutcome rejects an outcome other than win, draw or loss, naming it.
func CheckOutcome(outcome rating.Outcome) error {
	switch outcome {
	case rating.Win, rating.Draw, rating.Loss:
		return nil
	default:
		return errorcontext.Of(rating.ErrUnsupported, "outcome is %d, it must be Win, Draw or Loss", outcome)
	}
}

// Idle returns the skill of a player after periods rating periods in a row
// without competition: a negative periods is an error wrapping invalid and an
// unusable player the error of check; zero periods return the player
// unchanged, and any other number what grow makes of the player.
func Idle[S any](player S, periods int, check func(S) error, invalid error, grow func(S, int) S) (S, error) {
	var zero S

	if periods < 0 {
		return zero, errorcontext.Of(invalid, "periods is %d, it must not be negative", periods)
	}

	if err := check(player); err != nil {
		return zero, errorcontext.In(err, "the player")
	}

	if periods == 0 {
		return player, nil
	}

	return grow(player, periods), nil
}

// CheckSides requires at least two sides and validates the skill of every side
// with check, naming the side.
func CheckSides[S any](skills []S, check func(S) error) error {
	if len(skills) < duelSides {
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

// ExpectedScores returns, for each side, the expected score that expected
// gives it against every other side, summed and averaged over the side's
// opponents: what a predictor answers for a match in which every side plays
// every other side once. It needs at least two sides, which CheckSides reports.
func ExpectedScores[S any](skills []S, expected func(side, other S) float64) []float64 {
	scores := make([]float64, len(skills))

	opponents := len(skills) - 1 // every side plays every other once
	for i, side := range skills {
		for j, other := range skills {
			if j != i {
				scores[i] += expected(side, other)
			}
		}

		scores[i] /= float64(opponents)
	}

	return scores
}

// RatePairwise rates the sides of a match with a duel system: check rejects
// what the system cannot rate first, an unusable side included, then the
// match is replayed as one duel per ordered pair of sides through
// rating.Pairwise, so matches with any number of sides are rated.
func RatePairwise[S rating.Skill, D rating.Duel[S]](
	system D,
	skills []S,
	m rating.Match,
	check func([]S) error,
) ([]S, error) {
	if err := check(skills); err != nil {
		return nil, err
	}

	return rating.Pairwise(system).Rate(skills, m)
}
