// This file fuzzes Fit: every seeded and generated history must fit, reject
// or report sane skills, and never panic.

package whr_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/whr"
)

// FuzzFit feeds arbitrary days and float64 competitors into Fit: the float
// keys let NaN and infinities reach the key checks, and extreme days reach
// the day check. Every input must yield either an error or skills whose
// ratings are finite reals, so the gamma behind every Elo rating stays
// positive and finite, with positive finite deviations, and never a panic.
func FuzzFit(f *testing.F) {
	f.Add(0, 1.0, 2.0)
	f.Add(5, 2.0, 1.0)
	f.Add(-1, 1.0, 2.0)
	f.Add(0, math.NaN(), 2.0)
	f.Add(0, 1.0, math.NaN())
	f.Add(0, 1.0, 1.0)
	f.Add(1<<62, 1.0, 2.0)
	f.Add(0, math.Inf(1), math.Inf(-1))

	f.Fuzz(func(t *testing.T, day int, winner, loser float64) {
		data := whr.NewDataset[float64]()

		if err := data.AddGame(day, winner, loser); err != nil {
			return // any rejection, from a negative day to a NaN key, is acceptable
		}

		if err := data.AddGame(day, loser, winner); err != nil {
			return // the reverse game is rejected only when the first one was not
		}

		ratings, err := whr.Fit(data)
		if err != nil {
			return // any rejection is acceptable
		}

		checkPlayers(t, day, winner, loser, ratings)
	})
}

// checkPlayers asserts the skills the fit reports for the two competitors:
// the played day through On, and the days around it through At where the fit
// has a value.
func checkPlayers(t *testing.T, day int, winner, loser float64, ratings *whr.Ratings[float64]) {
	t.Helper()

	for _, player := range []float64{winner, loser} {
		if skill, played := ratings.On(player, day); played {
			checkSkill(t, day, winner, loser, player, "On", day, skill)
		}

		for _, nearby := range []int{day - 1, day + 1} {
			if skill, known := ratings.At(player, nearby); known {
				checkSkill(t, day, winner, loser, player, "At", nearby, skill)
			}
		}
	}
}

// checkSkill asserts one skill the fit reports: its rating is a finite real,
// so the gamma behind the Elo rating stays positive and finite, and its
// deviation is positive and finite. A violation names every input and the
// offending value.
func checkSkill(
	t *testing.T,
	day int,
	winner, loser, player float64,
	query string,
	queried int,
	skill whr.Skill,
) {
	t.Helper()

	if nonFinite(skill.Rating) {
		t.Fatalf(
			"Fit of the games (%d, %v, %v) and (%d, %v, %v) gives %v on day %d through %s "+
				"the rating %v, want finite",
			day, winner, loser, day, loser, winner, player, queried, query, skill.Rating,
		)
	}

	if nonFinite(skill.Deviation) || skill.Deviation <= 0 {
		t.Fatalf(
			"Fit of the games (%d, %v, %v) and (%d, %v, %v) gives %v on day %d through %s "+
				"the deviation %v, want positive and finite",
			day, winner, loser, day, loser, winner, player, queried, query, skill.Deviation,
		)
	}
}

// nonFinite reports whether x is a NaN or an infinity of either sign.
func nonFinite(x float64) bool {
	return !mathx.Finite(x)
}
