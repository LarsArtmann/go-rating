// This file pins the rejection of a competitor key that does not compare equal to itself, such as a NaN float: Add and AddTie name the competitor, record nothing, and still record games of well-formed keys afterwards.

package davidson_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
)

// keyed is a struct key: comparable, and not equal to itself while its score
// is a NaN.
type keyed struct {
	name  string
	score float64
}

// invalidKey is one game TestDataset_RejectsInvalidKey records: its two keys,
// whether AddTie records it instead of Add, and what the error must name.
type invalidKey[K comparable] struct {
	name          string
	tie           bool
	first, second K
	named         string
}

// TestDataset_RejectsInvalidKey checks that Add and AddTie reject a competitor
// that does not compare equal to itself, a NaN float or a struct holding one,
// the first competitor of a game before the second, record nothing, and still
// record games of well-formed keys afterwards.
func TestDataset_RejectsInvalidKey(t *testing.T) {
	t.Parallel()

	t.Run("float64", func(t *testing.T) {
		t.Parallel()

		checkInvalidKeys(t, [2]float64{1, 2}, nanGames())
	})

	t.Run("struct holding a NaN", func(t *testing.T) {
		t.Parallel()

		well := [2]keyed{{name: "cy", score: 1}, {name: "dan", score: 2}}
		checkInvalidKeys(t, well, structGames())
	})
}

// nanGames lists the games on float keys that Add and AddTie must reject with
// ErrInvalidKey, and what each error must name.
func nanGames() []invalidKey[float64] {
	nan := math.NaN()

	return []invalidKey[float64]{
		{name: "Add with a NaN winner", first: nan, second: 1, named: "the winner NaN"},
		{name: "Add with a NaN loser", first: 1, second: nan, named: "the loser NaN"},
		{name: "Add of NaN against NaN", first: nan, second: nan, named: "the winner NaN"},
		{
			name: "AddTie with a NaN first competitor", tie: true, first: nan, second: 1,
			named: "the first competitor of a tie NaN",
		},
		{
			name: "AddTie with a NaN second competitor", tie: true, first: 1, second: nan,
			named: "the second competitor of a tie NaN",
		},
		{
			name: "AddTie of NaN against NaN", tie: true, first: nan, second: nan,
			named: "the first competitor of a tie NaN",
		},
	}
}

// structGames lists the games on struct keys that Add and AddTie must reject
// with ErrInvalidKey, and what each error must name.
func structGames() []invalidKey[keyed] {
	nan, bob := keyed{name: "ada", score: math.NaN()}, keyed{name: "bob", score: 1}

	return []invalidKey[keyed]{
		{name: "Add with a NaN winner", first: nan, second: bob, named: "the winner {ada NaN}"},
		{name: "Add with a NaN loser", first: bob, second: nan, named: "the loser {ada NaN}"},
		{name: "Add of NaN against NaN", first: nan, second: nan, named: "the winner {ada NaN}"},
		{
			name: "AddTie with a NaN first competitor", tie: true, first: nan, second: bob,
			named: "the first competitor of a tie {ada NaN}",
		},
		{
			name: "AddTie with a NaN second competitor", tie: true, first: bob, second: nan,
			named: "the second competitor of a tie {ada NaN}",
		},
		{
			name: "AddTie of NaN against NaN", tie: true, first: nan, second: nan,
			named: "the first competitor of a tie {ada NaN}",
		},
	}
}

// checkInvalidKeys runs one table of TestDataset_RejectsInvalidKey: every game
// is rejected with an error wrapping ErrInvalidKey that names what its row
// says, and it leaves the dataset empty; the two well-formed keys are then
// recorded against each other and fit.
func checkInvalidKeys[K comparable](t *testing.T, well [2]K, cases []invalidKey[K]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := davidson.NewDataset[K]()

			err := record(data, tc.tie, tc.first, tc.second)
			if !errors.Is(err, davidson.ErrInvalidKey) {
				t.Fatalf("the game (%v, %v) = %v, want an error wrapping ErrInvalidKey", tc.first, tc.second, err)
			}

			if !strings.Contains(err.Error(), tc.named) {
				t.Errorf("the game (%v, %v) says %q, want it to name %q", tc.first, tc.second, err, tc.named)
			}

			if games, competitors := data.Games(), data.Competitors(); games != 0 || len(competitors) != 0 {
				t.Fatalf("after the rejected game: Games() = %d, Competitors() = %v, want 0 and none",
					games, competitors)
			}

			assertStillRecords(t, data, well)
		})
	}
}

// record records the game of first and second on data: with AddTie when tie
// says so, with Add otherwise.
func record[K comparable](data *davidson.Dataset[K], tie bool, first, second K) error {
	if tie {
		return data.AddTie(first, second)
	}

	return data.Add(first, second)
}

// assertStillRecords checks that data, after a rejected game, records the two
// well-formed keys against each other, decided in both directions and tied
// once, and fits: the rejected key left nothing behind.
func assertStillRecords[K comparable](t *testing.T, data *davidson.Dataset[K], well [2]K) {
	t.Helper()

	for _, game := range [][2]K{well, {well[1], well[0]}} {
		if err := data.Add(game[0], game[1]); err != nil {
			t.Fatalf("Add(%v, %v) after a rejected game = %v, want nil", game[0], game[1], err)
		}
	}

	if err := data.AddTie(well[0], well[1]); err != nil {
		t.Fatalf("AddTie(%v, %v) after a rejected game = %v, want nil", well[0], well[1], err)
	}

	if games, competitors := data.Games(), data.Competitors(); games != 3 || !slices.Equal(competitors, well[:]) {
		t.Errorf("Games(), Competitors() = %d, %v, want 3 and %v", games, competitors, well)
	}

	result, err := davidson.Fit(data)
	if err != nil {
		t.Fatalf("Fit of the recorded games: %v", err)
	}

	if len(result.Skills) != 2 || result.Tie <= 0 {
		t.Errorf("Fit returned %d skills and the tie parameter %v, want 2 and a positive one",
			len(result.Skills), result.Tie)
	}
}
