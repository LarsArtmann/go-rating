// This file holds the history behind a fit: the games with their days, winners and losers.

package whr

import (
	"cmp"
	"fmt"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

var (
	// ErrNegativeDay is returned when a game is dated before day zero.
	ErrNegativeDay error = errorfamily.NewRejection("whr.negative_day", "a game is dated before day zero")
	// ErrSelfGame is returned when a competitor plays against themselves.
	ErrSelfGame error = errorfamily.NewRejection("whr.self_game", "a competitor plays against themselves")
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames error = errorfamily.NewRejection("whr.no_games", "the dataset holds no games")
)

// Dataset holds the games a fit rates.
type Dataset[K comparable] struct {
	games       []storedGame[K] // games in the order they were added
	competitors []K             // competitors in first-seen order
	index       map[K]int       // position of every competitor in competitors
}

// storedGame is one game of a Dataset.
type storedGame[K comparable] struct {
	day           int
	winner, loser K
}

// NewDataset returns an empty Dataset ready to record games. The zero value
// is ready too; the nil pointer is not: recording on it panics.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{games: nil, competitors: nil, index: make(map[K]int)}
}

// AddGame records that winner beat loser on day. A negative day or a
// competitor playing against themselves is an error wrapping ErrNegativeDay
// or ErrSelfGame; the game is not recorded in that case. The order of the
// AddGame calls does not matter: a fit depends only on the set of games.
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

	d.firstSeen(winner)
	d.firstSeen(loser)
	d.games = append(d.games, storedGame[K]{day: day, winner: winner, loser: loser})

	return nil
}

// firstSeen gives a competitor its position the first time it turns up.
func (d *Dataset[K]) firstSeen(competitor K) {
	if d.index == nil { // a zero-value Dataset records its first game, too
		d.index = make(map[K]int)
	}

	if _, seen := d.index[competitor]; !seen {
		d.index[competitor] = len(d.competitors)
		d.competitors = append(d.competitors, competitor)
	}
}

// Players returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Players() []K {
	return slices.Clone(d.competitors)
}

// Games returns the number of games recorded.
func (d *Dataset[K]) Games() int { return len(d.games) }

// orderedGames returns the games sorted by day, then by the printed winner
// and loser. The order depends on the set of games only, so that the order
// of the AddGame calls does not matter.
func (d *Dataset[K]) orderedGames() []storedGame[K] {
	printed := make(map[K]string, len(d.competitors))
	for _, competitor := range d.competitors {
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
	competitors := make([]K, 0, len(d.competitors))
	seen := make(map[K]bool, len(d.competitors))

	for _, game := range d.orderedGames() {
		for _, competitor := range []K{game.winner, game.loser} {
			if !seen[competitor] {
				seen[competitor] = true
				competitors = append(competitors, competitor)
			}
		}
	}

	return competitors
}
