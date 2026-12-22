// This file holds the history behind a fit: the games with their days, winners and losers.

package whr

import (
	"cmp"
	"fmt"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
)

var (
	// ErrNegativeDay is returned when a game is dated before day zero.
	ErrNegativeDay error = errorfamily.NewRejection("whr.negative_day", "a game is dated before day zero")
	// ErrSelfGame is returned when a competitor plays against themselves.
	ErrSelfGame error = errorfamily.NewRejection("whr.self_game", "a competitor plays against themselves")
	// ErrInvalidKey is returned when a competitor does not compare equal to itself, such as a NaN float.
	ErrInvalidKey error = errorfamily.NewRejection("whr.invalid_key", "a competitor does not compare equal to itself")
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames error = errorfamily.NewRejection("whr.no_games", "the dataset holds no games")
)

// Dataset holds the games a fit rates.
type Dataset[K comparable] struct {
	games  []storedGame[K] // games in the order they were added
	roster fit.Roster[K]   // the competitors and their positions
}

// storedGame is one game of a Dataset.
type storedGame[K comparable] struct {
	day           int
	winner, loser K
}

// NewDataset returns an empty Dataset ready to record games. The zero value
// is ready too; the nil pointer is not: recording on it panics.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{games: nil, roster: fit.Roster[K]{}}
}

// AddGame records that winner beat loser on day. A negative day, a competitor
// playing against themselves or a competitor that does not compare equal to
// itself, such as a NaN float, is an error wrapping ErrNegativeDay,
// ErrSelfGame or ErrInvalidKey, checked in that order; the game is not
// recorded in that case. The order of the AddGame calls does not matter: a
// fit depends only on the set of games.
func (d *Dataset[K]) AddGame(day int, winner, loser K) error {
	if day < 0 {
		return errorcontext.Of(ErrNegativeDay, "day is %d, days start at zero", day)
	}

	if winner == loser {
		return errorcontext.Of(
			ErrSelfGame,
			"%v plays against themselves on day %d, but a game needs two competitors",
			winner,
			day,
		)
	}

	if err := checkKeys(day, winner, loser); err != nil {
		return err
	}

	d.roster.Number(winner)
	d.roster.Number(loser)
	d.games = append(d.games, storedGame[K]{day: day, winner: winner, loser: loser})

	return nil
}

// checkKeys rejects a winner or a loser that does not compare equal to
// itself, such as a NaN float, before the roster numbers it: the roster would
// append such a competitor on every call, and no fit could find its node.
// The winner is checked first.
func checkKeys[K comparable](day int, winner, loser K) error {
	if !fit.SelfEqual(winner) {
		return errorcontext.Of(
			ErrInvalidKey,
			"the winner of a game on day %d does not compare equal to itself, so no dataset can count it",
			day,
		)
	}

	if !fit.SelfEqual(loser) {
		return errorcontext.Of(
			ErrInvalidKey,
			"the loser of a game on day %d does not compare equal to itself, so no dataset can count it",
			day,
		)
	}

	return nil
}

// Players returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Players() []K {
	return slices.Clone(d.roster.Competitors())
}

// Games returns the number of games recorded.
func (d *Dataset[K]) Games() int { return len(d.games) }

// orderedGames returns the games sorted by day, then by the printed winner
// and loser. The order depends on the set of games only, so that the order
// of the AddGame calls does not matter.
func (d *Dataset[K]) orderedGames() []storedGame[K] {
	competitors := d.roster.Competitors()

	printed := make(map[K]string, len(competitors))
	for _, competitor := range competitors {
		printed[competitor] = fmt.Sprint(competitor)
	}

	ordered := slices.Clone(d.games)
	slices.SortFunc(ordered, func(one, other storedGame[K]) int {
		return cmp.Or(
			cmp.Compare(one.day, other.day),
			cmp.Compare(printed[one.winner], printed[other.winner]),
			cmp.Compare(printed[one.loser], printed[other.loser]),
		)
	})

	return ordered
}

// orderedCompetitors returns the competitors in order of first appearance in
// orderedGames.
func (d *Dataset[K]) orderedCompetitors() []K {
	var roster fit.Roster[K]

	for _, game := range d.orderedGames() {
		roster.Number(game.winner)
		roster.Number(game.loser)
	}

	return roster.Competitors()
}
