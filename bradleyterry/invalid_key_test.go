// This file pins the rejection of a competitor key that does not compare equal to itself, such as a NaN float: Add names the winner or the loser, records nothing, and still records comparisons of well-formed keys afterwards.

package bradleyterry_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/bradleyterry"
)

// keyed is a struct key: comparable, and not equal to itself while its score
// is a NaN.
type keyed struct {
	name  string
	score float64
}

// invalidKey is one comparison TestAdd_RejectsInvalidKey records: its winner
// and loser, and what the error must name.
type invalidKey[K comparable] struct {
	name          string
	winner, loser K
	named         string
}

// TestAdd_RejectsInvalidKey checks that Add rejects a winner or a loser that
// does not compare equal to itself, a NaN float or a struct holding one, the
// winner before the loser, records nothing, and still records comparisons of
// well-formed keys afterwards.
func TestAdd_RejectsInvalidKey(t *testing.T) {
	t.Parallel()

	t.Run("float64", func(t *testing.T) {
		t.Parallel()

		checkInvalidKeys(t, [2]float64{1, 2}, nanComparisons())
	})

	t.Run("struct holding a NaN", func(t *testing.T) {
		t.Parallel()

		well := [2]keyed{{name: "cy", score: 1}, {name: "dan", score: 2}}
		checkInvalidKeys(t, well, structComparisons())
	})
}

// nanComparisons lists the comparisons on float keys that Add must reject with
// ErrInvalidKey, and what each error must name.
func nanComparisons() []invalidKey[float64] {
	nan := math.NaN()

	return []invalidKey[float64]{
		{name: "NaN winner", winner: nan, loser: 1, named: "the winner NaN"},
		{name: "NaN loser", winner: 1, loser: nan, named: "the loser NaN"},
		{name: "NaN against NaN", winner: nan, loser: nan, named: "the winner NaN"},
	}
}

// structComparisons lists the comparisons on struct keys that Add must reject
// with ErrInvalidKey, and what each error must name.
func structComparisons() []invalidKey[keyed] {
	nan := keyed{name: "ada", score: math.NaN()}

	return []invalidKey[keyed]{
		{name: "NaN winner", winner: nan, loser: keyed{name: "bob", score: 1}, named: "the winner {ada NaN}"},
		{name: "NaN loser", winner: keyed{name: "bob", score: 1}, loser: nan, named: "the loser {ada NaN}"},
		{name: "NaN against NaN", winner: nan, loser: nan, named: "the winner {ada NaN}"},
	}
}

// checkInvalidKeys runs one table of TestAdd_RejectsInvalidKey: every
// comparison is rejected with an error wrapping ErrInvalidKey that names what
// its row says, and it leaves the dataset empty; the two well-formed keys are
// then recorded against each other and fit.
func checkInvalidKeys[K comparable](t *testing.T, well [2]K, cases []invalidKey[K]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := bradleyterry.NewDataset[K]()

			err := data.Add(tc.winner, tc.loser)
			if !errors.Is(err, bradleyterry.ErrInvalidKey) {
				t.Fatalf("Add(%v, %v) = %v, want an error wrapping ErrInvalidKey", tc.winner, tc.loser, err)
			}

			if !strings.Contains(err.Error(), tc.named) {
				t.Errorf("Add(%v, %v) says %q, want it to name %q", tc.winner, tc.loser, err, tc.named)
			}

			if games, competitors := data.Games(), data.Competitors(); games != 0 || len(competitors) != 0 {
				t.Fatalf("after the rejected comparison: Games() = %d, Competitors() = %v, want 0 and none",
					games, competitors)
			}

			assertStillRecords(t, data, well)
		})
	}
}

// assertStillRecords checks that data, after a rejected comparison, records
// the two well-formed keys against each other in both directions and fits:
// the rejected key left nothing behind.
func assertStillRecords[K comparable](t *testing.T, data *bradleyterry.Dataset[K], well [2]K) {
	t.Helper()

	for _, game := range [][2]K{well, {well[1], well[0]}} {
		if err := data.Add(game[0], game[1]); err != nil {
			t.Fatalf("Add(%v, %v) after a rejected comparison = %v, want nil", game[0], game[1], err)
		}
	}

	if games, competitors := data.Games(), data.Competitors(); games != 2 || !slices.Equal(competitors, well[:]) {
		t.Errorf("Games(), Competitors() = %d, %v, want 2 and %v", games, competitors, well)
	}

	skills, err := bradleyterry.Fit(data)
	if err != nil {
		t.Fatalf("Fit of the recorded comparisons: %v", err)
	}

	if len(skills) != 2 {
		t.Errorf("len(skills) = %d, want 2", len(skills))
	}
}
