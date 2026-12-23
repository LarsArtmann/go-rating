// This file pins the rejection of a competitor key that does not compare equal to itself, such as a NaN float: AddRanking names the competitor's place in the ranking, records nothing, checks a too short or a repeated ranking first, and still records rankings of well-formed keys afterwards.

package plackettluce_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/plackettluce"
)

// keyed is a struct key: comparable, and not equal to itself while its score
// is a NaN.
type keyed struct {
	name  string
	score float64
}

// invalidKey is one ranking TestAddRanking_RejectsInvalidKey records: the
// sentinel its error must wrap, and what the error must say.
type invalidKey[K comparable] struct {
	name   string
	order  []K
	wanted error
	said   string
}

// TestAddRanking_RejectsInvalidKey checks that AddRanking rejects a competitor
// that does not compare equal to itself, a NaN float or a struct holding one,
// naming its place in the ranking, records nothing, keeps a too short or a
// repeated ranking first, and still records rankings of well-formed keys.
func TestAddRanking_RejectsInvalidKey(t *testing.T) {
	t.Parallel()

	t.Run("float64", func(t *testing.T) {
		t.Parallel()

		checkInvalidKeys(t, [2]float64{1, 2}, nanRankings())
	})

	t.Run("struct holding a NaN", func(t *testing.T) {
		t.Parallel()

		well := [2]keyed{{name: "cy", score: 1}, {name: "dan", score: 2}}
		checkInvalidKeys(t, well, structRankings())
	})
}

// nanRankings lists the rankings on float keys that AddRanking must reject:
// the three with a NaN wrap ErrInvalidKey, and the too short and the repeated
// ranking, which are checked first, wrap ErrInvalidRanking.
func nanRankings() []invalidKey[float64] {
	nan := math.NaN()

	return []invalidKey[float64]{
		{
			name: "NaN first", order: []float64{nan, 1}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 1 of the ranking, NaN, does not compare equal to itself",
		},
		{
			name: "NaN second", order: []float64{1, nan}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 2 of the ranking, NaN, does not compare equal to itself",
		},
		{
			name: "NaN against NaN", order: []float64{nan, nan}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 1 of the ranking, NaN, does not compare equal to itself",
		},
		{
			name: "NaN in a ranking of one", order: []float64{nan}, wanted: plackettluce.ErrInvalidRanking,
			said: "the ranking has 1 competitor, it needs at least two",
		},
		{
			name: "a repeated competitor before a NaN", order: []float64{1, 1, nan},
			wanted: plackettluce.ErrInvalidRanking,
			said:   "competitor 1 appears twice in the ranking",
		},
	}
}

// structRankings lists the rankings on struct keys that AddRanking must
// reject with ErrInvalidKey, and what each error must say.
func structRankings() []invalidKey[keyed] {
	nan, bob := keyed{name: "ada", score: math.NaN()}, keyed{name: "bob", score: 1}

	return []invalidKey[keyed]{
		{
			name: "NaN first", order: []keyed{nan, bob}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 1 of the ranking, {ada NaN}, does not compare equal to itself",
		},
		{
			name: "NaN second", order: []keyed{bob, nan}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 2 of the ranking, {ada NaN}, does not compare equal to itself",
		},
		{
			name: "NaN against itself", order: []keyed{nan, nan}, wanted: plackettluce.ErrInvalidKey,
			said: "competitor 1 of the ranking, {ada NaN}, does not compare equal to itself",
		},
	}
}

// checkInvalidKeys runs one table of TestAddRanking_RejectsInvalidKey: every
// ranking is rejected with an error wrapping the sentinel of its row that says
// what the row says, and it leaves the dataset empty; the two well-formed keys
// are then ranked against each other in both orders and fit.
func checkInvalidKeys[K comparable](t *testing.T, well [2]K, cases []invalidKey[K]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := plackettluce.NewDataset[K]()

			err := data.AddRanking(tc.order)
			if !errors.Is(err, tc.wanted) {
				t.Fatalf("AddRanking(%v) = %v, want an error wrapping %v", tc.order, err, tc.wanted)
			}

			if !strings.Contains(err.Error(), tc.said) {
				t.Errorf("AddRanking(%v) says %q, want it to say %q", tc.order, err, tc.said)
			}

			if rankings, competitors := data.Rankings(), data.Competitors(); rankings != 0 || len(competitors) != 0 {
				t.Fatalf("after the rejected ranking: Rankings() = %d, Competitors() = %v, want 0 and none",
					rankings, competitors)
			}

			assertStillRecords(t, data, well)
		})
	}
}

// assertStillRecords checks that data, after a rejected ranking, records the
// two well-formed keys in both orders and fits: the rejected key left nothing
// behind.
func assertStillRecords[K comparable](t *testing.T, data *plackettluce.Dataset[K], well [2]K) {
	t.Helper()

	for _, order := range [][]K{well[:], {well[1], well[0]}} {
		if err := data.AddRanking(order); err != nil {
			t.Fatalf("AddRanking(%v) after a rejected ranking = %v, want nil", order, err)
		}
	}

	if rankings, competitors := data.Rankings(), data.Competitors(); rankings != 2 || !slices.Equal(competitors, well[:]) {
		t.Errorf("Rankings(), Competitors() = %d, %v, want 2 and %v", rankings, competitors, well)
	}

	skills, err := plackettluce.Fit(data)
	if err != nil {
		t.Fatalf("Fit of the recorded rankings: %v", err)
	}

	if len(skills) != 2 {
		t.Errorf("len(skills) = %d, want 2", len(skills))
	}
}
