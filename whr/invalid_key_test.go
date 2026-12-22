// This file pins the rejection of a competitor key that does not compare equal to itself, such as a NaN float: the order of the checks of AddGame, that a rejected game leaves nothing in the dataset, and that a fit over what is left has no empty chain to step on.

package whr_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/whr"
)

// invalidKeyGame is one game TestDataset_AddGame_InvalidKey records on float
// keys: the sentinel its error must wrap and what the error must say after
// its code.
type invalidKeyGame struct {
	name          string
	day           int
	winner, loser float64
	wantedErr     error
	message       string
}

// floatGame is one game on float keys.
type floatGame struct {
	winner, loser float64
}

// TestDataset_AddGame_InvalidKey checks the order of the checks of AddGame: a
// negative day comes first, then the self game, which cannot see a NaN
// against NaN because NaN does not equal NaN, then the key check, which names
// the winner before the loser. A rejected game leaves nothing in the dataset.
func TestDataset_AddGame_InvalidKey(t *testing.T) {
	t.Parallel()

	for _, tc := range invalidKeyGames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := whr.NewDataset[float64]()

			err := data.AddGame(tc.day, tc.winner, tc.loser)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("AddGame(%d, %v, %v) = %v, want an error wrapping %v",
					tc.day, tc.winner, tc.loser, err, tc.wantedErr)
			}

			if !strings.HasSuffix(err.Error(), tc.message) {
				t.Errorf("AddGame(%d, %v, %v) says %q, want it to end with %q",
					tc.day, tc.winner, tc.loser, err, tc.message)
			}

			if games, players := data.Games(), data.Players(); games != 0 || len(players) != 0 {
				t.Errorf("Games(), Players() = %d, %v after a rejected game, want 0 and none", games, players)
			}
		})
	}
}

// invalidKeyGames lists the games TestDataset_AddGame_InvalidKey records, all
// rejected, in the order of the checks that reject them.
func invalidKeyGames() []invalidKeyGame {
	return []invalidKeyGame{
		{
			name: "NaN winner", day: 0, winner: math.NaN(), loser: 1, wantedErr: whr.ErrInvalidKey,
			message: "the winner of a game on day 0 does not compare equal to itself, so no dataset can count it",
		},
		{
			name: "NaN loser", day: 5, winner: 1, loser: math.NaN(), wantedErr: whr.ErrInvalidKey,
			message: "the loser of a game on day 5 does not compare equal to itself, so no dataset can count it",
		},
		{
			name: "NaN against NaN", day: 2, winner: math.NaN(), loser: math.NaN(), wantedErr: whr.ErrInvalidKey,
			message: "the winner of a game on day 2 does not compare equal to itself, so no dataset can count it",
		},
		{
			name: "NaN winner on a negative day", day: -1, winner: math.NaN(), loser: 1, wantedErr: whr.ErrNegativeDay,
			message: "day is -1, days start at zero",
		},
		{
			name: "NaN against NaN on a negative day", day: -1, winner: math.NaN(), loser: math.NaN(),
			wantedErr: whr.ErrNegativeDay, message: "day is -1, days start at zero",
		},
		{
			name: "a self game of an ordinary key", day: 3, winner: 1, loser: 1, wantedErr: whr.ErrSelfGame,
			message: "1 plays against themselves on day 3, but a game needs two competitors",
		},
	}
}

// TestFit_AfterRejectedInvalidKey closes the panic: the games with a NaN key
// are rejected, so the dataset holds no player without a node, and a fit over
// it is a fit over the ordinary games only.
func TestFit_AfterRejectedInvalidKey(t *testing.T) {
	t.Parallel()

	data := datasetAfterInvalidKeys(t)
	if games, players := data.Games(), data.Players(); games != 0 || len(players) != 0 {
		t.Fatalf("Games(), Players() = %d, %v after three rejected games, want 0 and none", games, players)
	}

	if _, err := whr.Fit(data); !errors.Is(err, whr.ErrNoGames) {
		t.Fatalf("Fit of a dataset without a recorded game = %v, want an error wrapping ErrNoGames", err)
	}

	if err := data.AddGame(0, 1, 2); err != nil {
		t.Fatalf("AddGame(0, 1, 2) = %v, want nil", err)
	}

	fitted, err := whr.Fit(data)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	if players := data.Players(); !slices.Equal(players, []float64{1, 2}) {
		t.Errorf("Players() = %v, want [1 2]: the rejected keys left no trace", players)
	}

	if days := fitted.Days(1); !slices.Equal(days, []int{0}) {
		t.Errorf("Days(1) = %v, want [0]", days)
	}
}

// datasetAfterInvalidKeys returns a dataset of float keys that rejected the
// three games with a NaN key: NaN against 1, NaN against 2 and 3 against NaN,
// all on day zero.
func datasetAfterInvalidKeys(t *testing.T) *whr.Dataset[float64] {
	t.Helper()

	data := whr.NewDataset[float64]()
	for _, game := range []floatGame{{math.NaN(), 1}, {math.NaN(), 2}, {3, math.NaN()}} {
		if err := data.AddGame(0, game.winner, game.loser); !errors.Is(err, whr.ErrInvalidKey) {
			t.Fatalf("AddGame(0, %v, %v) = %v, want an error wrapping ErrInvalidKey", game.winner, game.loser, err)
		}
	}

	return data
}
